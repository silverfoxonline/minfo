package screenshot

import "context"

type preserveOversizedPNGKey struct{}

func withPreserveOversizedPNG(ctx context.Context, enabled bool) context.Context {
	if !enabled {
		return ctx
	}
	return context.WithValue(ctx, preserveOversizedPNGKey{}, true)
}

func preserveOversizedPNG(ctx context.Context) bool {
	return ctx != nil && ctx.Value(preserveOversizedPNGKey{}) == true
}
