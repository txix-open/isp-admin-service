package assembly

import (
	"bytes"
	"context"
	"io"
	"net/http"

	isphttp "github.com/txix-open/isp-kit/http"
)

func EmptyJsonBody() isphttp.Middleware {
	return func(next isphttp.HandlerFunc) isphttp.HandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
			if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
				return next(ctx, w, r)
			}

			if r.ContentLength != 0 {
				return next(ctx, w, r)
			}

			r.Body = io.NopCloser(bytes.NewReader([]byte("{}")))
			r.ContentLength = int64(len("{}"))

			return next(ctx, w, r)
		}
	}
}
