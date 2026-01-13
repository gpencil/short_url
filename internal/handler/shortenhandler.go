// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"github.com/gpencil/short_url/internal/logic"
	"github.com/gpencil/short_url/internal/svc"
	"github.com/gpencil/short_url/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
	"ysgit.lunalabs.cn/products/go-common/errcode"
	"ysgit.lunalabs.cn/products/go-common/response"
)

func ShortenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ShortenRequest
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorf("参数错误,err:%+v", err)
			httpx.OkJsonCtx(r.Context(), w, response.ResponseError(errcode.ErrInvalidParams))
			return
		}

		l := logic.NewShortenLogic(r.Context(), svcCtx)
		resp, err := l.Shorten(&req)
		if err != nil {
			logx.WithContext(r.Context()).Errorf("handler err:%+v", err)
			httpx.OkJsonCtx(r.Context(), w, response.ResponseError(err))
		} else {
			httpx.OkJsonCtx(r.Context(), w, response.ResponseOk(resp))
		}
	}
}
