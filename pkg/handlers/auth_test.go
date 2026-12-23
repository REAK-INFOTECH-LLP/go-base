package handlers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"reak/base/ent"
	"reak/base/ent/user"
	"reak/base/pkg/routenames"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testPassword = "correct-horse-battery"

// browserTransport adds the fetch metadata header that all modern browsers send. This matters because Echo's
// CSRF middleware takes a different path, and does not parse the form, when it is present.
type browserTransport struct{}

func (browserTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	return http.DefaultTransport.RoundTrip(r)
}

func createUser(t *testing.T, admin bool) *ent.User {
	u, err := c.ORM.User.
		Create().
		SetName("Test User").
		SetEmail(fmt.Sprintf("user-%d@localhost.localhost", time.Now().UnixNano())).
		SetPassword(testPassword).
		SetAdmin(admin).
		Save(context.Background())
	require.NoError(t, err)
	return u
}

// login logs a user in, and returns the client which holds the session.
func login(t *testing.T, u *ent.User) http.Client {
	req := request(t)
	req.client.Transport = browserTransport{}
	doc := req.
		setRoute(routenames.Login).
		setBody(url.Values{"email": {u.Email}, "password": {testPassword}}).
		post().
		assertStatusCode(http.StatusOK).
		toDoc()
	require.Equal(t, "Home (Logged In)", doc.Find("h1").Text())
	return req.client
}

func TestAuth__Login(t *testing.T) {
	login(t, createUser(t, false))
}

func TestAuth__PasswordChangeRevokesSessions(t *testing.T) {
	u := createUser(t, false)
	client := login(t, u)

	require.NoError(t, u.Update().SetPassword("a-different-password").Exec(context.Background()))

	doc := request(t).setClient(client).setRoute(routenames.Home).get().toDoc()
	assert.Equal(t, "Home (Not Logged In)", doc.Find("h1").Text())
}

func TestAuth__RegisterPasswordLength(t *testing.T) {
	for name, pw := range map[string]string{
		"short": "short",
		// The limit of bcrypt is 72 bytes, not characters.
		"long":           strings.Repeat("a", 73),
		"long multibyte": strings.Repeat("é", 40),
	} {
		t.Run(name, func(t *testing.T) {
			doc := request(t).
				setRoute(routenames.Register).
				setBody(url.Values{
					"name":             {"Test"},
					"email":            {"length@localhost.localhost"},
					"password":         {pw},
					"password-confirm": {pw},
				}).
				post().
				assertStatusCode(http.StatusOK).
				toDoc()
			assert.Equal(t, 1, doc.Find("#register .text-error").Length())
		})
	}
}

func TestAdmin__EditUserKeepsPassword(t *testing.T) {
	client := login(t, createUser(t, true))
	u := createUser(t, false)

	req := request(t).setClient(client)
	req.route = fmt.Sprintf("%s/admin/entity/user/%d/edit", srv.URL, u.ID)
	req.setBody(url.Values{"name": {"Renamed"}, "email": {u.Email}, "password": {""}}).
		post().
		assertStatusCode(http.StatusOK)

	got, err := c.ORM.User.Get(context.Background(), u.ID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", got.Name)
	assert.NoError(t, c.Auth.CheckPassword(testPassword, got.Password))
}

func TestAdmin__AddUserWithBlankDate(t *testing.T) {
	client := login(t, createUser(t, true))
	email := "blank-date@localhost.localhost"

	req := request(t).setClient(client)
	req.route = srv.URL + "/admin/entity/user/add"
	req.setBody(url.Values{"name": {"New"}, "email": {email}, "password": {testPassword}, "created_at": {""}}).
		post().
		assertStatusCode(http.StatusOK)

	exists, err := c.ORM.User.Query().Where(user.Email(email)).Exist(context.Background())
	require.NoError(t, err)
	assert.True(t, exists)
}
