package signup

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

var errDBDown = errors.New("connection refused")

type fakeAccounts struct {
	rows       map[string]Account
	failCheck  bool
	failInsert bool
}

func newFakeAccounts(existing ...string) *fakeAccounts {
	f := &fakeAccounts{rows: map[string]Account{}}
	for _, e := range existing {
		f.rows[e] = Account{ID: "existing", Email: e}
	}
	return f
}

func (f *fakeAccounts) EmailTaken(_ context.Context, email string) (bool, error) {
	if f.failCheck {
		return false, errDBDown
	}
	_, ok := f.rows[email]
	return ok, nil
}

func (f *fakeAccounts) Insert(_ context.Context, a Account) (Account, error) {
	if f.failInsert {
		return Account{}, errDBDown
	}
	a.ID = fmt.Sprintf("acct_%d", len(f.rows)+1)
	f.rows[a.Email] = a
	return a, nil
}

func fakeHash(p string) (string, error) { return "hashed:" + strconv.Itoa(len(p)), nil }

func fixedNow() time.Time { return time.Date(2026, 10, 4, 9, 0, 0, 0, time.UTC) }
