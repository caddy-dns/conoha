package conohav3

import (
	"fmt"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/conoha"
)

func TestGoodConfig(t *testing.T) {
	fmt.Println("Testing Good Caddyfile Notation...")

	api_tenant_id := "api_tenant_id"
	api_user_id := "api_user_id"
	api_password := "api_password"

	config := fmt.Sprintf(`conoha {
		api_tenant_id %s
    api_user_id %s
    api_password %s
	}`, api_tenant_id, api_user_id, api_password)

	dispenser := caddyfile.NewTestDispenser(config)
	p := Provider{&conohav3.Provider{}}

	err := p.UnmarshalCaddyfile(dispenser)
	if err != nil {
		t.Errorf("UnmarshalCaddyfile failed with %v", err)
		return
	}

	{
		expected := api_tenant_id
		actual := p.Provider.APITenantID
		if expected != actual {
			t.Errorf("Expected APITenantID to be '%s' but got '%s'", expected, actual)
		}
	}

	{
		expected := api_user_id
		actual := p.Provider.APIUserID
		if expected != actual {
			t.Errorf("Expected APIUserID to be '%s' but got '%s'", expected, actual)
		}
	}

	{
		expected := api_password
		actual := p.Provider.APIPassword
		if expected != actual {
			t.Errorf("Expected APIPassword to be '%s' but got '%s'", expected, actual)
		}
	}
}

func TestBadConfig(t *testing.T) {
	fmt.Println("Testing Bad Caddyfile Notation...")

	tests := []struct{ config, expected string }{
		// invalid syntax
		{"conoha api_tenant_id", "syntax error: unexpected token 'api_tenant_id', expecting '{}'"},
		// missing required credentials
		{`conoha {
      api_tenant_id api_tenant_id
      api_user_id api_user_id
    }`, "missing one or more required api credentials: api_tenant_id, api_user_id, or api_password"},
		// unrecognized subdirective
		{`conoha {
      api_tenant_id api_tenant_id
      api_user_id api_user_id
      api_password api_password
      region c3j1
      another_credencial another_credencial
    }`, "unrecognized subdirective 'another_credencial'"},
	}

	for _, test := range tests {
		dispenser := caddyfile.NewTestDispenser(test.config)
		p := Provider{&conohav3.Provider{}}

		err := p.UnmarshalCaddyfile(dispenser)
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), test.expected) {
			t.Errorf("Expected error message to be '%s' but got '%s'", test.expected, err.Error())
		}
	}

}
