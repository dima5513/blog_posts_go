// internal/shared/swagger/swagger.go
package swagger

import (
	"html/template"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/swaggo/swag"
)

// @title           Posts Blog API
// @version         1.0
// @description     RESTful API для блог-платформы

func Register(e *echo.Echo) {
	e.GET("/swagger/*", swaggerHandler)
}

func swaggerHandler(c *echo.Context) error {
	path := c.Request().URL.Path

	switch path {
	case "/swagger/docs":
		return serveSwaggerUI(c)
	case "/swagger/docs.json":
		return serveSwaggerJSON(c)
	default:
		return c.String(http.StatusNotFound, "Not Found")
	}
}

func serveSwaggerUI(c *echo.Context) error {
	tmpl := template.Must(template.New("swagger").Parse(swaggerUITemplate))
	c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
	return tmpl.Execute(c.Response(), nil)
}

func serveSwaggerJSON(c *echo.Context) error {
	doc, err := swag.ReadDoc()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to read swagger documentation",
		})
	}
	c.Response().Header().Set("Content-Type", "application/json")
	return c.String(http.StatusOK, doc)
}

const swaggerUITemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>API Documentation</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "/swagger/docs.json",
                dom_id: '#swagger-ui',
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                layout: "BaseLayout"
            });
        };
    </script>
</body>
</html>`
