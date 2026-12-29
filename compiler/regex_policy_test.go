package compiler_test

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"

	"github.com/ory/ladon"
)

// These tests are not in the ladon package because its TestMain does not run any test.
func TestCaseInsensitiveNegatedWordClass(t *testing.T) {
	policy := func(id, resource, effect string) ladon.Policy {
		return &ladon.DefaultPolicy{
			ID: id, Subjects: []string{"peter"}, Actions: []string{"get"},
			Resources: []string{resource}, Effect: effect,
		}
	}
	for _, c := range []struct {
		policies ladon.Policies
		resource string
		expected error
	}{
		{ladon.Policies{policy("1", `role/<(?i)admin\W.*>`, ladon.AllowAccess)}, "role/admins", ladon.ErrRequestDenied},
		{ladon.Policies{policy("1", `role/<(?i)admin\W.*>`, ladon.AllowAccess)}, "role/ADMIN:x", nil},
		{ladon.Policies{policy("1", `<.*>`, ladon.AllowAccess), policy("2", `role/<(?i)[^\W]+>`, ladon.DenyAccess)}, "role/desk", ladon.ErrRequestForcefullyDenied},
	} {
		err := (&ladon.Ladon{}).DoPoliciesAllow(context.Background(), &ladon.Request{Subject: "peter", Action: "get", Resource: c.resource}, c.policies)
		assert.Equal(t, c.expected, errors.Cause(err), "resource %s", c.resource)
	}
}
