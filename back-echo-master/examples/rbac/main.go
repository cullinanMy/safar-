package main

import "fmt"

type Principal struct {
	Permissions map[string]struct{}
}

type Authorizer struct{}

func (a Authorizer) Can(principal Principal, permission string) bool {
	_, ok := principal.Permissions[permission]
	return ok
}

func main() {
	authz := Authorizer{}
	principal := Principal{
		Permissions: map[string]struct{}{
			"project.read": {},
			"user.manage":  {},
		},
	}

	fmt.Println("project.read allowed:", authz.Can(principal, "project.read"))
	fmt.Println("project.write allowed:", authz.Can(principal, "project.write"))
}
