package middleware

import (
	"fmt"
	"time"

	messagecode "github.com/trungtu0207-collab/fo-utils/config/messagecode"
	"github.com/trungtu0207-collab/fo-utils/gin/response"

	"github.com/gin-gonic/gin"
	"github.com/trungtu0207-collab/fo-utils/net/uthttp"
	"github.com/trungtu0207-collab/fo-utils/sdk/redis"
	"gitlab.com/goxp/cloud0/ginext"
)

func PreventDuplicateReq(cache redis.IRedisRepo, h *response.Handler) gin.HandlerFunc {
	return ginext.WrapHandler(
		func(r *ginext.Request) (*ginext.Response, error) {
			c := r.GinCtx
			clientRequestID, err := uthttp.GetClientRequestIDFromHeader(c.Request)
			if err != nil {
				c.Next()
				return nil, nil
			}

			deviceID, err := uthttp.GetDeviceIDFromHeader(c.Request)
			if err != nil {
				c.Next()
				return nil, nil
			}

			key := makeClientRequestKey(clientRequestID, deviceID)

			found, err := cache.CheckExist(r.Context(), key)
			if err != nil {
				c.Next()
				return nil, nil
			}

			if found {
				c.Abort()
				return h.NewResponse(c, messagecode.GeneralDuplicateRequestCode, nil, nil), nil
			} else {
				_ = cache.SetKey(r.Context(), key, 1, 10*time.Second)
			}
			c.Next()

			return nil, nil
		},
	)
}

func makeClientRequestKey(clientRequestID string, deviceID string) string {
	return fmt.Sprintf("client-request-id:%s:%s", clientRequestID, deviceID)
}
