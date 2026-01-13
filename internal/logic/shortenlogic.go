// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"fmt"

	"github.com/gpencil/short_url/internal/svc"
	"github.com/gpencil/short_url/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ShortenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShortenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShortenLogic {
	return &ShortenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShortenLogic) Shorten(req *types.ShortenRequest) (resp *types.ShortenResponse, err error) {
	// 调用短链接服务生成短码
	shortCode, err := l.svcCtx.ShortURLService.Shorten(req.Url)
	if err != nil {
		l.Errorf("Failed to shorten URL: %v", err)
		return nil, err
	}

	// 构建完整的短链接 URL
	shortURL := fmt.Sprintf("%s/%s", l.svcCtx.Config.ShortURL.Domain, shortCode)

	return &types.ShortenResponse{
		ShortUrl:  shortURL,
		ShortCode: shortCode,
		LongUrl:   req.Url,
	}, nil
}
