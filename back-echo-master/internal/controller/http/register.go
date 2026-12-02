package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

func Register[I, O any](api huma.API, op huma.Operation, handler func(context.Context, *I) (*O, error)) {
	if len(op.Tags) == 0 {
		op.Tags = []string{"default"}
	}

	huma.Register(api, op, handler)
}

func BearerOperation(op huma.Operation) huma.Operation {
	op.Security = []map[string][]string{
		{
			"bearerAuth": {},
		},
	}
	return op
}
