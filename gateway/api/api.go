package api

import (
	_ "embed"
	"net/http"

	swaggerFiles "github.com/swaggo/files/v2"
)

//go:embed openapi.yaml
var spec []byte

func Register(mux *http.ServeMux) {
	mux.Handle("GET /swagger/assets/", http.StripPrefix("/swagger/assets/", http.FileServerFS(swaggerFiles.FS)))
	mux.HandleFunc("GET /swagger/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Write(spec)
	})
	mux.HandleFunc("GET /swagger/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!doctype html>
<html lang="ru">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>ВышBuild · Swagger UI</title>
  <link rel="stylesheet" href="assets/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="assets/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({url: "openapi.yaml", dom_id: "#swagger-ui", validatorUrl: null, defaultModelsExpandDepth: -1})
  </script>
</body>
</html>`))
	})
}
