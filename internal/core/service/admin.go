package service

import (
	"context"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Admin struct {
	content   ports.ContentRepository
	users     ports.UserRepository
	support   ports.SupportRepository
	audit     ports.AuditRepository
	uploads   ports.UploadRepository
	cards     ports.CardRepository
	payments  ports.PaymentRepository
	cipher    ports.CardCipher
	transport ports.TransportGateway
	storage   ports.FileStorage
	clock     ports.Clock
}

type UserDetailFilter struct {
	AuditAction string
	AuditOrder  string
	AuditPage   int
	TxKind      string
	TxCardID    string
	TxOrder     string
	TxID        string
	TxFrom      string
	TxTo        string
	TxPage      int
}

type AuditFilter struct {
	From  string
	To    string
	Order string
	Page  int
}

func NewAdmin(
	content ports.ContentRepository,
	users ports.UserRepository,
	support ports.SupportRepository,
	audit ports.AuditRepository,
	uploads ports.UploadRepository,
	cards ports.CardRepository,
	payments ports.PaymentRepository,
	cipher ports.CardCipher,
	transport ports.TransportGateway,
	storage ports.FileStorage,
	clock ports.Clock,
) *Admin {
	return &Admin{
		content: content, users: users, support: support,
		audit: audit, uploads: uploads, cards: cards, payments: payments,
		cipher: cipher, transport: transport, storage: storage, clock: clock,
	}
}

func (a *Admin) Overview(ctx context.Context, actor domain.User) (domain.AdminOverview, error) {
	return a.Section(ctx, actor, "home", "")
}

func (a *Admin) Section(ctx context.Context, actor domain.User, section, feedbackView string) (domain.AdminOverview, error) {
	if !actor.Role.CanEdit() {
		return domain.AdminOverview{}, domain.ErrForbidden
	}

	var result domain.AdminOverview
	var err error

	switch section {
	case "home":
		result.Pages, err = a.content.ListPages(ctx)
		if err != nil {
			return domain.AdminOverview{}, err
		}
		result.News, _, err = a.content.ListNews(ctx, 100, 0, "", true)
		if err != nil {
			return domain.AdminOverview{}, err
		}
		result.FeedbackCounts, err = a.support.CountFeedback(ctx, actor.ID)
		if err != nil {
			return domain.AdminOverview{}, err
		}
		if actor.Role.IsAdmin() {
			result.Users, err = a.users.ListUsers(ctx, 200)
			if err != nil {
				return domain.AdminOverview{}, err
			}
		}
	case "pages":
		result.Pages, err = a.content.ListPages(ctx)
	case "news":
		result.News, _, err = a.content.ListNews(ctx, 100, 0, "", true)
	case "faqs":
		result.FAQs, err = a.content.ListFAQs(ctx, true)
	case "documents":
		result.Documents, err = a.content.ListDocuments(ctx, true)
	case "cards":
		result.CardProducts, err = a.content.ListAllCardProducts(ctx)
	case "tariffs":
		result.Tariffs, err = a.content.ListAllTariffs(ctx)
	case "offices":
		result.Offices, err = a.content.ListOffices(ctx)
	case "files":
		result.Uploads, err = a.listUploads(ctx)
	case "feedback":
		result, err = a.feedbackInbox(ctx, actor, feedbackView)
		if err != nil {
			return domain.AdminOverview{}, err
		}
		return result, nil
	case "users":
		return a.Users(ctx, actor, domain.UserListFilter{}, 1)
	case "audit":
		return a.Audit(ctx, actor, AuditFilter{Page: 1})
	default:
		return domain.AdminOverview{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminOverview{}, err
	}
	return result, nil
}

const adminUserPageSize = 20

const adminAuditPageSize = 50

func (a *Admin) Audit(ctx context.Context, actor domain.User, input AuditFilter) (domain.AdminOverview, error) {
	if !actor.Role.IsAdmin() {
		return domain.AdminOverview{}, domain.ErrForbidden
	}

	filter, order, from, to, err := normalizeAuditFilter(input)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	total, err := a.audit.CountAudit(ctx, filter)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	currentPage, totalPages := normalizePage(input.Page, total, adminAuditPageSize)
	entries, err := a.audit.ListAuditPage(ctx, filter, adminAuditPageSize, (currentPage-1)*adminAuditPageSize)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	firstPage, lastPage := paginationWindow(currentPage, totalPages)
	result := domain.AdminOverview{
		AuditEntries: entries, AuditOrder: order, AuditPage: currentPage,
		AuditFrom: from, AuditTo: to,
		AuditTotalPages: totalPages, AuditTotal: total,
		AuditFirstPage: firstPage, AuditLastPage: lastPage,
	}
	if currentPage > 1 {
		result.AuditPrevious = currentPage - 1
	}
	if currentPage < totalPages {
		result.AuditNext = currentPage + 1
	}
	return result, nil
}

func normalizeAuditFilter(input AuditFilter) (domain.AuditListFilter, string, string, string, error) {
	fromText := strings.TrimSpace(input.From)
	toText := strings.TrimSpace(input.To)
	order := normalizeAuditOrder(input.Order)
	filter := domain.AuditListFilter{Ascending: order == "oldest"}
	var validation domain.ValidationErrors

	if fromText != "" {
		from, err := time.ParseInLocation("2006-01-02", fromText, time.Local)
		if err != nil {
			validation = append(validation, domain.FieldError{Field: "from", Message: "Укажите корректную дату."})
		} else {
			filter.From = from
		}
	}
	if toText != "" {
		to, err := time.ParseInLocation("2006-01-02", toText, time.Local)
		if err != nil {
			validation = append(validation, domain.FieldError{Field: "to", Message: "Укажите корректную дату."})
		} else {
			filter.To = to.AddDate(0, 0, 1)
		}
	}
	if len(validation) == 0 && !filter.From.IsZero() && !filter.To.IsZero() && !filter.From.Before(filter.To) {
		validation = append(validation, domain.FieldError{Field: "to", Message: "Дата окончания не может быть раньше даты начала."})
	}
	if len(validation) > 0 {
		return domain.AuditListFilter{}, order, fromText, toText, validation
	}
	return filter, order, fromText, toText, nil
}

func normalizeAuditOrder(value string) string {
	switch strings.TrimSpace(value) {
	case "oldest":
		return "oldest"
	case "newest":
		return "newest"
	default:
		return "newest"
	}
}

func normalizePage(page, total, pageSize int) (int, int) {
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	return page, totalPages
}

func paginationWindow(page, totalPages int) (int, int) {
	firstPage, lastPage := page-2, page+2
	if firstPage < 1 {
		lastPage += 1 - firstPage
		firstPage = 1
	}
	if lastPage > totalPages {
		firstPage -= lastPage - totalPages
		lastPage = totalPages
	}
	if firstPage < 1 {
		firstPage = 1
	}
	return firstPage, lastPage
}

func (a *Admin) Users(
	ctx context.Context,
	actor domain.User,
	filter domain.UserListFilter,
	page int,
) (domain.AdminOverview, error) {
	if !actor.Role.IsAdmin() {
		return domain.AdminOverview{}, domain.ErrForbidden
	}

	filter.Search = strings.TrimSpace(filter.Search)
	total, err := a.users.CountUsers(ctx, filter)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	page, totalPages := normalizePage(page, total, adminUserPageSize)

	users, err := a.users.ListUsersPage(ctx, filter, adminUserPageSize, (page-1)*adminUserPageSize)
	if err != nil {
		return domain.AdminOverview{}, err
	}

	firstPage, lastPage := paginationWindow(page, totalPages)

	result := domain.AdminOverview{
		Users: users, UserSearch: filter.Search, UserDeleted: filter.Deleted,
		UserPage: page, UserTotalPages: totalPages, UserTotal: total,
		UserFirstPage: firstPage, UserLastPage: lastPage,
	}
	if filter.Deleted {
		result.UserView = "deleted"
	}
	if page > 1 {
		result.UserPrevious = page - 1
	}
	if page < totalPages {
		result.UserNext = page + 1
	}
	return result, nil
}

func (a *Admin) feedbackInbox(ctx context.Context, actor domain.User, view string) (domain.AdminOverview, error) {
	view = normalizeFeedbackView(view)
	counts, err := a.support.CountFeedback(ctx, actor.ID)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	filter := domain.FeedbackFilter{Limit: 200}
	switch view {
	case "new":
		filter.Status = domain.FeedbackNew
	case "mine":
		filter.Status = domain.FeedbackInProgress
		filter.AssignedTo = actor.ID
	case "in_progress":
		filter.Status = domain.FeedbackInProgress
	case "closed":
		filter.Status = domain.FeedbackClosed
	default:
		filter.OpenOnly = true
		view = "open"
	}
	items, err := a.support.ListFeedback(ctx, filter)
	if err != nil {
		return domain.AdminOverview{}, err
	}
	return domain.AdminOverview{
		Feedback: items, FeedbackView: view, FeedbackCounts: counts,
	}, nil
}

func normalizeFeedbackView(view string) string {
	switch strings.TrimSpace(view) {
	case "new", "mine", "in_progress", "closed":
		return strings.TrimSpace(view)
	default:
		return "open"
	}
}

func (a *Admin) ClaimFeedback(ctx context.Context, actor domain.User, feedbackID, ip string) error {
	if !actor.Role.CanEdit() {
		return domain.ErrForbidden
	}
	item, err := a.support.FeedbackByID(ctx, feedbackID)
	if err != nil {
		return err
	}
	if item.Status == domain.FeedbackClosed {
		return domain.ErrValidation
	}
	now := a.clock.Now()
	if err := a.support.UpdateFeedback(ctx, feedbackID, domain.FeedbackInProgress, actor.ID, now); err != nil {
		return err
	}
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "update", Entity: "feedback", EntityID: feedbackID,
		IP: ip, CreatedAt: now, Metadata: map[string]string{
			"status": string(domain.FeedbackInProgress), "assignee": actor.Login,
		},
	})
	return nil
}

func (a *Admin) CloseFeedback(ctx context.Context, actor domain.User, feedbackID, ip string) error {
	if !actor.Role.CanEdit() {
		return domain.ErrForbidden
	}
	item, err := a.support.FeedbackByID(ctx, feedbackID)
	if err != nil {
		return err
	}
	assignee := item.AssignedToID
	if assignee == "" {
		assignee = actor.ID
	}
	now := a.clock.Now()
	if err := a.support.UpdateFeedback(ctx, feedbackID, domain.FeedbackClosed, assignee, now); err != nil {
		return err
	}
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "update", Entity: "feedback", EntityID: feedbackID,
		IP: ip, CreatedAt: now, Metadata: map[string]string{
			"status": string(domain.FeedbackClosed),
		},
	})
	return nil
}

func (a *Admin) ReopenFeedback(ctx context.Context, actor domain.User, feedbackID, ip string) error {
	if !actor.Role.CanEdit() {
		return domain.ErrForbidden
	}
	if _, err := a.support.FeedbackByID(ctx, feedbackID); err != nil {
		return err
	}
	now := a.clock.Now()
	if err := a.support.UpdateFeedback(ctx, feedbackID, domain.FeedbackNew, "", now); err != nil {
		return err
	}
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "update", Entity: "feedback", EntityID: feedbackID,
		IP: ip, CreatedAt: now, Metadata: map[string]string{
			"status": string(domain.FeedbackNew),
		},
	})
	return nil
}

func (a *Admin) UserDetail(ctx context.Context, actor domain.User, userID string, filter UserDetailFilter) (domain.AdminUserDetail, error) {
	if !actor.Role.IsAdmin() {
		return domain.AdminUserDetail{}, domain.ErrForbidden
	}
	user, err := a.users.UserByID(ctx, userID)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}
	summary, err := a.audit.AuditSummaryByActor(ctx, userID)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}
	actions, err := a.audit.ListAuditActionsByActor(ctx, userID)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}
	auditAction := strings.TrimSpace(filter.AuditAction)
	if auditAction != "" && !containsString(actions, auditAction) {
		auditAction = ""
	}
	auditAscending := strings.EqualFold(strings.TrimSpace(filter.AuditOrder), "asc")
	auditOrder := "desc"
	if auditAscending {
		auditOrder = "asc"
	}
	allEntries, err := a.audit.ListAuditByActor(ctx, userID, 200, auditAction, auditAscending)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}
	auditPage, auditPages, entries := paginateSlice(allEntries, filter.AuditPage, auditPageSize)

	cards, err := a.cards.CardsByUser(ctx, userID)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}
	payments, err := a.payments.PaymentsByUser(ctx, userID, 200)
	if err != nil {
		return domain.AdminUserDetail{}, err
	}

	cardByID := make(map[string]domain.TransportCard, len(cards))
	for index := range cards {
		cardByID[cards[index].ID] = cards[index]
	}

	now := a.clock.Now()
	txFromValue := strings.TrimSpace(filter.TxFrom)
	txToValue := strings.TrimSpace(filter.TxTo)
	fromTime, hasFrom := parseDay(txFromValue)
	toTime, hasTo := parseDay(txToValue)
	snapshotFrom := now.AddDate(0, -1, 0)
	snapshotTo := now
	if hasFrom && fromTime.Before(snapshotFrom) {
		snapshotFrom = fromTime
	}
	if hasTo {
		snapshotTo = endOfDay(toTime)
		if snapshotTo.After(now) {
			snapshotTo = now
		}
	}
	if snapshotFrom.After(snapshotTo) {
		snapshotFrom = snapshotTo.AddDate(0, -1, 0)
	}

	var trips []domain.Trip
	for index := range cards {
		number, decryptErr := a.cipher.Decrypt(cards[index].EncryptedNumber)
		if decryptErr != nil {
			continue
		}
		snapshot, snapErr := a.transport.CardSnapshot(ctx, number, snapshotFrom, snapshotTo)
		if snapErr != nil {
			continue
		}
		cards[index].BalanceKopeks = snapshot.BalanceKopeks
		cards[index].LastSyncedAt = now
		cardByID[cards[index].ID] = cards[index]
		for _, trip := range snapshot.Trips {
			trip.CardID = cards[index].ID
			trips = append(trips, trip)
		}
		_ = a.cards.UpdateCardSnapshot(ctx, cards[index].ID, snapshot.BalanceKopeks, now)
	}

	allTransactions := buildCardTransactions(payments, trips, cardByID)
	var paidTotal, spentTotal int64
	paymentCount, tripCount := 0, 0
	for _, tx := range allTransactions {
		switch tx.Kind {
		case domain.TxKindTopUp:
			paymentCount++
			if tx.Status == domain.PaymentPaid {
				paidTotal += tx.AmountKopeks
			}
		case domain.TxKindTrip:
			tripCount++
			spentTotal += tx.AmountKopeks
		}
	}

	txKind := strings.TrimSpace(filter.TxKind)
	if txKind != domain.TxKindTopUp && txKind != domain.TxKindTrip {
		txKind = ""
	}
	txCardID := strings.TrimSpace(filter.TxCardID)
	if txCardID != "" {
		if _, ok := cardByID[txCardID]; !ok {
			txCardID = ""
		}
	}
	txAscending := strings.EqualFold(strings.TrimSpace(filter.TxOrder), "asc")
	txOrder := "desc"
	if txAscending {
		txOrder = "asc"
	}
	txID := strings.TrimSpace(filter.TxID)
	if !hasFrom {
		txFromValue = ""
	}
	if !hasTo {
		txToValue = ""
	}
	filtered := filterCardTransactions(allTransactions, txFilter{
		Kind:      txKind,
		CardID:    txCardID,
		Query:     txID,
		From:      fromTime,
		To:        toTime,
		HasFrom:   hasFrom,
		HasTo:     hasTo,
		Ascending: txAscending,
	})
	txPage, txPages, transactions := paginateSlice(filtered, filter.TxPage, txPageSize)

	return domain.AdminUserDetail{
		User: user, Summary: summary, AuditEntries: entries,
		AuditActions: actions, AuditAction: auditAction, AuditOrder: auditOrder,
		AuditPage: auditPage, AuditTotalPages: auditPages, AuditTotal: len(allEntries),
		Cards: cards, Payments: payments, Transactions: transactions,
		TxKind: txKind, TxCardID: txCardID, TxOrder: txOrder,
		TxID: txID, TxFrom: txFromValue, TxTo: txToValue,
		TxPage: txPage, TxTotalPages: txPages, TxTotal: len(filtered),
		PaidTotal: paidTotal, SpentTotal: spentTotal,
		PaymentCount: paymentCount, TripCount: tripCount,
	}, nil
}

const (
	txPageSize    = 20
	auditPageSize = 25
)

type txFilter struct {
	Kind      string
	CardID    string
	Query     string
	From      time.Time
	To        time.Time
	HasFrom   bool
	HasTo     bool
	Ascending bool
}

func buildCardTransactions(
	payments []domain.Payment,
	trips []domain.Trip,
	cards map[string]domain.TransportCard,
) []domain.CardTransaction {
	items := make([]domain.CardTransaction, 0, len(payments)+len(trips))
	for _, payment := range payments {
		card := cards[payment.CardID]
		occurredAt := payment.CreatedAt
		if payment.PaidAt != nil && !payment.PaidAt.IsZero() {
			occurredAt = *payment.PaidAt
		}
		detail := payment.Provider
		if payment.ProviderPaymentID != "" {
			if detail != "" {
				detail += " · "
			}
			detail += payment.ProviderPaymentID
		}
		if payment.FailureReason != "" {
			if detail != "" {
				detail += " · "
			}
			detail += payment.FailureReason
		}
		items = append(items, domain.CardTransaction{
			Kind: domain.TxKindTopUp, ID: payment.ID, CardID: payment.CardID,
			CardMask: card.MaskedNumber, CardName: card.Name,
			AmountKopeks: payment.AmountKopeks, Status: payment.Status,
			Title: "Пополнение", Detail: detail, Provider: payment.Provider,
			OccurredAt: occurredAt,
		})
	}
	for _, trip := range trips {
		card := cards[trip.CardID]
		detail := trip.Vehicle
		if trip.ID != "" {
			if detail != "" {
				detail += " · "
			}
			detail += trip.ID
		}
		title := strings.TrimSpace(trip.Route)
		if title == "" {
			title = "Поездка"
		}
		items = append(items, domain.CardTransaction{
			Kind: domain.TxKindTrip, ID: trip.ID, CardID: trip.CardID,
			CardMask: card.MaskedNumber, CardName: card.Name,
			AmountKopeks: trip.AmountKopeks, Title: title, Detail: detail,
			OccurredAt: trip.OccurredAt,
		})
	}
	return items
}

func filterCardTransactions(items []domain.CardTransaction, filter txFilter) []domain.CardTransaction {
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	filtered := make([]domain.CardTransaction, 0, len(items))
	for _, item := range items {
		if filter.Kind != "" && item.Kind != filter.Kind {
			continue
		}
		if filter.CardID != "" && item.CardID != filter.CardID {
			continue
		}
		if filter.HasFrom && item.OccurredAt.Before(filter.From) {
			continue
		}
		if filter.HasTo && item.OccurredAt.After(endOfDay(filter.To)) {
			continue
		}
		if query != "" && !transactionMatchesQuery(item, query) {
			continue
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		left, right := filtered[i].OccurredAt, filtered[j].OccurredAt
		if filter.Ascending {
			if left.Equal(right) {
				return filtered[i].ID < filtered[j].ID
			}
			return left.Before(right)
		}
		if left.Equal(right) {
			return filtered[i].ID > filtered[j].ID
		}
		return left.After(right)
	})
	return filtered
}

func transactionMatchesQuery(item domain.CardTransaction, query string) bool {
	candidates := []string{item.ID, item.Provider, item.Detail, item.CardID}
	for _, candidate := range candidates {
		if strings.Contains(strings.ToLower(candidate), query) {
			return true
		}
	}
	return false
}

func parseDay(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func endOfDay(day time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 23, 59, 59, 999999999, day.Location())
}

func paginateSlice[T any](items []T, page, pageSize int) (currentPage, totalPages int, pageItems []T) {
	if pageSize <= 0 {
		pageSize = 20
	}
	total := len(items)
	totalPages = (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	currentPage = page
	if currentPage < 1 {
		currentPage = 1
	}
	if currentPage > totalPages {
		currentPage = totalPages
	}
	if total == 0 {
		return currentPage, totalPages, items
	}
	start := (currentPage - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	return currentPage, totalPages, items[start:end]
}

func containsString(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func (a *Admin) listUploads(ctx context.Context) ([]domain.Upload, error) {
	known, err := a.uploads.ListUploads(ctx)
	if err != nil {
		return nil, err
	}
	indexed := make(map[string]struct{}, len(known))
	for _, item := range known {
		indexed[item.URL] = struct{}{}
	}
	diskFiles, err := a.storage.List(ctx)
	if err != nil {
		return nil, err
	}
	imported := false
	for _, file := range diskFiles {
		if _, ok := indexed[file.URL]; ok {
			continue
		}
		title := strings.TrimSpace(file.Title)
		if title == "" {
			title = file.Name
		}
		if title == "" {
			title = filepath.Base(file.URL)
		}
		if _, saveErr := a.uploads.SaveUpload(ctx, domain.Upload{
			URL: file.URL, Title: title, Name: file.Name,
			MIMEType: file.MIMEType, Size: file.Size, CreatedAt: file.CreatedAt,
		}); saveErr != nil {
			return nil, saveErr
		}
		imported = true
	}
	if imported {
		return a.uploads.ListUploads(ctx)
	}
	return known, nil
}

func (a *Admin) Upload(
	ctx context.Context,
	actor domain.User,
	file ports.UploadFile,
	title string,
	ip string,
) (domain.Upload, error) {
	if !actor.Role.CanEdit() {
		return domain.Upload{}, domain.ErrForbidden
	}
	stored, err := a.storage.Save(ctx, file)
	if err != nil {
		return domain.Upload{}, err
	}
	displayTitle := normalizeUploadTitle(title, stored.Name, stored.URL)
	record, err := a.uploads.SaveUpload(ctx, domain.Upload{
		URL: stored.URL, Title: displayTitle, Name: stored.Name,
		MIMEType: stored.MIMEType, Size: stored.Size,
		UploaderID: actor.ID, CreatedAt: a.clock.Now(),
	})
	if err != nil {
		return domain.Upload{}, err
	}
	record.UploaderLogin = actor.Login
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "upload", Entity: "file", EntityID: record.URL,
		IP: ip, CreatedAt: a.clock.Now(), Metadata: map[string]string{
			"title": record.Title, "name": record.Name, "mime": record.MIMEType,
		},
	})
	return record, nil
}

func normalizeUploadTitle(title, originalName, url string) string {
	title = strings.TrimSpace(title)
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		title = strings.TrimSpace(originalName)
	}
	if title == "" {
		title = filepath.Base(url)
	}
	if utf8.RuneCountInString(title) > 260 {
		runes := []rune(title)
		title = string(runes[:260])
	}
	return title
}
