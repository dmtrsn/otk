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
		"ORDER BY a.created_at %s, a.id %s", "LIMIT $1", "OFFSET $2",
	} {
		if !strings.Contains(auditListOrderAndPagination, required) {
			t.Errorf("audit pagination clause does not contain %q: %s", required, auditListOrderAndPagination)
		}
	}
	if strings.Contains(auditListOrderAndPagination, "$3") {
		t.Fatal("audit pagination must use only limit and offset parameters")
	}
}
