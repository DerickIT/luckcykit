package generation

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"luckytv/backend/internal/channelurl"
	"luckytv/backend/internal/kernel"
	"luckytv/backend/internal/modelcatalog"
	"luckytv/backend/internal/outbound"
	"luckytv/backend/internal/protocol"
)

// ListDeclarativeProviderModels reads a model catalog declared in a plugin
// manifest. The manifest owns the request and response mapping; the host keeps
// the same address policy, timeout and error classification as generic
// /models catalogs.
func ListDeclarativeProviderModels(ctx context.Context, input ChannelModelsRequest, provider protocol.ModelCatalogAdapter) ([]modelcatalog.ChannelModelCatalogItem, error) {
	baseURL := channelurl.CleanBase(input.BaseURL)
	if _, err := outbound.ValidateOutboundURL(baseURL); err != nil {
		return nil, CatalogError(http.StatusBadRequest, "catalog_address_invalid", err.Error(), err)
	}
	request, err := provider.BuildModelCatalog(ctx)
	if err != nil {
		return nil, CatalogError(http.StatusBadGateway, "catalog_config_invalid", "插件模型目录配置无效", err)
	}
	config := Config{BaseURL: baseURL, APIKey: strings.TrimSpace(input.APIKey), InterfaceType: input.Protocol}
	config.Headers, err = outbound.NormalizeOutboundHeaders(input.Headers)
	if err != nil {
		return nil, err
	}
	catalogCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	body, _, err := ExecuteProtocolBinaryRequest(catalogCtx, config, request)
	if err != nil {
		return nil, MapDeclarativeCatalogError(err)
	}
	listed, err := provider.ParseModelCatalog(ctx, body)
	if err != nil {
		return nil, CatalogError(http.StatusBadGateway, "catalog_response_invalid", "模型服务返回的模型目录格式不兼容", err)
	}
	// Capability fallback and duplicate removal belong to ParseModelCatalog so
	// every catalog consumer sees the same list.
	items := make([]modelcatalog.ChannelModelCatalogItem, 0, len(listed))
	for _, model := range listed {
		id := strings.TrimSpace(model.ID)
		if id == "" {
			continue
		}
		items = append(items, modelcatalog.ChannelModelCatalogItem{
			ID:          id,
			DisplayName: strings.TrimSpace(model.DisplayName),
			ModelType:   modelcatalog.NormalizeCatalogModelType(strings.TrimSpace(string(model.Capability))),
		})
	}
	sort.Slice(items, func(left, right int) bool { return items[left].ID < items[right].ID })
	return items, nil
}

func MapDeclarativeCatalogError(err error) error {
	if err == nil {
		return nil
	}
	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &network) && network.Timeout()) {
		return CatalogError(http.StatusGatewayTimeout, "catalog_timeout", "读取模型目录超时，请检查服务地址和网络后重试", err)
	}
	var appErr *kernel.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	var httpErr HTTPError
	if errors.As(err, &httpErr) {
		return ChannelModelsUpstreamError(err)
	}
	var badRequest *outbound.BadRequestError
	if errors.As(err, &badRequest) {
		return CatalogError(http.StatusBadRequest, "catalog_address_invalid", badRequest.Error(), err)
	}
	var prep RequestPreparationError
	if errors.As(err, &prep) {
		return CatalogError(http.StatusBadRequest, "catalog_address_invalid", "模型目录请求无效", err)
	}
	return CatalogError(http.StatusBadGateway, "catalog_network_failed", "连接模型服务失败，请检查渠道地址和网络", err)
}
