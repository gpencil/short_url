// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"github.com/gpencil/short_url/internal/logic"
	"github.com/gpencil/short_url/internal/svc"
	"github.com/gpencil/short_url/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func RedirectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RedirectRequest
		if err := httpx.Parse(r, &req); err != nil {
			logx.WithContext(r.Context()).Errorf("参数错误,err:%+v", err)
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewRedirectLogic(r.Context(), svcCtx)
		longURL, err := l.Redirect(&req)
		if err != nil {
			logx.WithContext(r.Context()).Errorf("handler err:%+v", err)
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		// 执行 302 重定向
		http.Redirect(w, r, longURL, http.StatusFound)
	}
}
