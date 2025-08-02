// internal/middleware/tenant.go
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TenantMiddleware extracts tenant information from subdomain or header
func TenantMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var tenantID string

		// Try to get tenant from X-Tenant-ID header first
		if headerTenant := c.GetHeader("X-Tenant-ID"); headerTenant != "" {
			tenantID = headerTenant
		} else {
			// Extract from subdomain (e.g., tenant1.yourapp.com)
			host := c.Request.Host
			parts := strings.Split(host, ".")
			if len(parts) > 2 {
				subdomain := parts[0]
				if subdomain != "www" && subdomain != "api" {
					tenantID = subdomain
				}
			}
		}

		// Validate tenant ID if present
		if tenantID != "" {
			if _, err := uuid.Parse(tenantID); err != nil {
				// If it's not a UUID, it might be a tenant slug
				// You could look up the actual UUID from the database here
				c.Set("tenant_slug", tenantID)
			} else {
				c.Set("tenant_id", tenantID)
			}
		}

		c.Next()
	}
}
