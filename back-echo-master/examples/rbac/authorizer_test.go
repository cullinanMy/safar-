package main

import "testing"

func TestAuthorizerCan(t *testing.T) {
	authz := Authorizer{}
	principal := Principal{Permissions: map[string]struct{}{"project.read": {}}}

	if !authz.Can(principal, "project.read") {
		t.Fatal("expected project.read permission to pass")
	}

	if authz.Can(principal, "project.write") {
		t.Fatal("expected project.write permission to fail")
	}
}
