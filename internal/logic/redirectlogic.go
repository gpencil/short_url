// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"github.com/gpencil/short_url/internal/svc"
	"github.com/gpencil/short_url/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RedirectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRedirectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RedirectLogic {
	return &RedirectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RedirectLogic) Redirect(req *types.RedirectRequest) (string, error) {
	// 调用短链接服务获取长链接
	longURL, err := l.svcCtx.ShortURLService.Expand(req.ShortCode)
	if err != nil {
		l.Errorf("Failed to expand short code: %v", err)
		return "", err
	}

	return longURL, nil
}
