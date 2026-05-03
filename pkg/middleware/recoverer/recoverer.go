package recoverer

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/koftamainee/search-engine-common/pkg/middleware"
	"github.com/koftamainee/search-engine-common/pkg/response"
)

func Middleware() middleware.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Printf("panic recovered: %v\n%s", err, debug.Stack())
					response.Internal(w)
				}
			}()
			next(w, r)
		}
	}
}
