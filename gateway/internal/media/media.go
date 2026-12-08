// Package media отдаёт фотографии объектов: GET /media/<ключ объекта>.
// Браузер не обращается к MinIO напрямую — хранилище остаётся во
// внутренней сети, а шлюз получает файл у property-service по gRPC.
package media

import (
	"net/http"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	propertyv1 "github.com/FITHI72/rentestate/gen/go/property/v1"
)

func Handler(client propertyv1.PropertyServiceClient) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, "/media/")
		resp, err := client.GetPhoto(r.Context(), &propertyv1.GetPhotoRequest{ObjectKey: key})
		if status.Code(err) == codes.NotFound {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, "storage unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", resp.GetContentType())
		// ключ содержит уникальный идентификатор фото, файл не меняется
		w.Header().Set("Cache-Control", "public, max-age=86400, immutable")
		_, _ = w.Write(resp.GetData())
	})
}
