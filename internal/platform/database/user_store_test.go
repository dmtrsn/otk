package database

import (
	"strings"
	"testing"
)

func TestUserListDeletionPredicatesAreExplicit(t *testing.T) {
	if got := userDeletionPredicate(false); got != "deleted_at IS NULL" {
		t.Fatalf("active predicate = %q", got)
	}
	if got := userDeletionPredicate(true); got != "deleted_at IS NOT NULL" {
		t.Fatalf("deleted predicate = %q", got)
	}
}

func TestUserListSearchAndPaginationSQLContract(t *testing.T) {
	for _, required := range []string{
		"lower(login)", "lower(email)", "lower($1)",
	} {
		if !strings.Contains(userListSearchPredicate, required) {
			t.Errorf("search predicate does not contain %q: %s", required, userListSearchPredicate)
		}
	}
	for _, required := range []string{
		"created_at DESC", "id DESC", "LIMIT $2", "OFFSET $3",
	} {
		if !strings.Contains(userListOrderAndPagination, required) {
			t.Errorf("pagination clause does not contain %q: %s", required, userListOrderAndPagination)
		}
	}
	if strings.Contains(userListSearchPredicate, "%s") {
		t.Fatal("search predicate must not interpolate the search value into SQL")
	}
}

func TestAuditListPaginationSQLContract(t *testing.T) {
	for _, required := range []string{
		"ORDER BY a.created_at %s, a.id %s", "LIMIT $3", "OFFSET $4",
	} {
		if !strings.Contains(auditListOrderAndPagination, required) {
			t.Errorf("audit pagination clause does not contain %q: %s", required, auditListOrderAndPagination)
		}
	}
	for _, required := range []string{
		"a.created_at >= $1", "a.created_at < $2", "$1::timestamptz IS NULL", "$2::timestamptz IS NULL",
	} {
		if !strings.Contains(auditListFilterPredicate, required) {
			t.Errorf("audit date filter does not contain %q: %s", required, auditListFilterPredicate)
		}
	}
	if strings.Contains(auditListFilterPredicate, "%s") {
		t.Fatal("audit date filter must not interpolate request values into SQL")
	}
}
