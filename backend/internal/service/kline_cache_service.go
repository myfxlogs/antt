package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"anttrader/internal/cache"
	"anttrader/pkg/logger"

	"go.uber.org/zap"
)

type KlineCacheService struct {
	cacheService *cache.CacheService
}

func NewKlineCacheService(cacheService *cache.CacheService) *KlineCacheService {
	return &KlineCacheService{cacheService: cacheService}
}

type KlineCacheMetadata struct {
	CacheKey   string    `json:"cache_key"`
	Source     string    `json:"source"`
	Symbol     string    `json:"symbol"`
	Timeframe  string    `json:"timeframe"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Hit        bool      `json:"hit"`
	TTLSeconds int       `json:"ttl_seconds"`
	FetchedAt  time.Time `json:"fetched_at"`
	ExpiredAt  time.Time `json:"expired_at"`
	KlineCount int       `json:"kline_count"`
}

func (s *KlineCacheService) buildCacheKey(accountID, symbol, timeframe, from, to, source string) string {
	key := fmt.Sprintf("%s:%s:%s:%s:%s:%s", accountID, symbol, timeframe, from, to, source)
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

func (s *KlineCacheService) getTTLForTimeframe(timeframe string) time.Duration {
	switch timeframe {
	case "M1", "M5":
		return 5 * time.Minute
	case "M15", "M30":
		return 15 * time.Minute
	case "H1", "H4":
		return 1 * time.Hour
	case "D1":
		return 24 * time.Hour
	case "W1":
		return 7 * 24 * time.Hour
	case "MN1":
		return 30 * 24 * time.Hour
	default:
		return 5 * time.Minute
	}
}

func (s *KlineCacheService) Get(ctx context.Context, accountID, symbol, timeframe, from, to, source string) ([]*KlineResponse, *KlineCacheMetadata, error) {
	cacheKey := s.buildCacheKey(accountID, symbol, timeframe, from, to, source)
	opts := cache.CacheOptions{
		TTL:      s.getTTLForTimeframe(timeframe),
		Category: "kline",
	}

	var cached struct {
		Klines []*KlineResponse    `json:"klines"`
		Meta   *KlineCacheMetadata `json:"meta"`
	}

	err := s.cacheService.Get(ctx, cacheKey, &cached, opts)
	if err == nil && cached.Klines != nil && len(cached.Klines) > 0 {
		logger.Debug("K-line cache hit",
			zap.String("cache_key", cacheKey),
			zap.String("symbol", symbol),
			zap.Int("count", len(cached.Klines)))
		cached.Meta.Hit = true
		return cached.Klines, cached.Meta, nil
	}

	logger.Debug("K-line cache miss",
		zap.String("cache_key", cacheKey),
		zap.String("symbol", symbol),
		zap.Error(err))
	return nil, &KlineCacheMetadata{
		CacheKey:   cacheKey,
		Source:     source,
		Symbol:     symbol,
		Timeframe:  timeframe,
		Hit:        false,
		TTLSeconds: int(s.getTTLForTimeframe(timeframe).Seconds()),
	}, nil
}

func (s *KlineCacheService) Set(ctx context.Context, accountID, symbol, timeframe, from, to, source string, klines []*KlineResponse) (*KlineCacheMetadata, error) {
	if len(klines) == 0 {
		return nil, fmt.Errorf("cannot cache empty klines")
	}

	cacheKey := s.buildCacheKey(accountID, symbol, timeframe, from, to, source)
	ttl := s.getTTLForTimeframe(timeframe)
	now := time.Now().UTC()
	expiredAt := now.Add(ttl)

	startTime := time.Now().UTC()
	endTime := time.Now().UTC()
	if len(klines) > 0 {
		if klines[0].OpenTime != "" {
			startTime, _ = time.Parse(time.RFC3339, klines[0].OpenTime)
		}
		if klines[len(klines)-1].CloseTime != "" {
			endTime, _ = time.Parse(time.RFC3339, klines[len(klines)-1].CloseTime)
		}
	}

	meta := &KlineCacheMetadata{
		CacheKey:   cacheKey,
		Source:     source,
		Symbol:     symbol,
		Timeframe:  timeframe,
		StartTime:  startTime,
		EndTime:    endTime,
		Hit:        true,
		TTLSeconds: int(ttl.Seconds()),
		FetchedAt:  now,
		ExpiredAt:  expiredAt,
		KlineCount: len(klines),
	}

	cached := struct {
		Klines []*KlineResponse    `json:"klines"`
		Meta   *KlineCacheMetadata `json:"meta"`
	}{
		Klines: klines,
		Meta:   meta,
	}

	opts := cache.CacheOptions{
		TTL:      ttl,
		Category: "kline",
	}

	if err := s.cacheService.Set(ctx, cacheKey, cached, opts); err != nil {
		logger.Error("Failed to set kline cache",
			zap.String("cache_key", cacheKey),
			zap.String("symbol", symbol),
			zap.Error(err))
		return nil, err
	}

	logger.Debug("K-line cache set",
		zap.String("cache_key", cacheKey),
		zap.String("symbol", symbol),
		zap.Int("count", len(klines)),
		zap.Duration("ttl", ttl))

	return meta, nil
}

func (s *KlineCacheService) Invalidate(ctx context.Context, accountID, symbol, timeframe string) error {
	pattern := fmt.Sprintf("%s:%s:%s:*:*:*", accountID, symbol, timeframe)
	opts := cache.CacheOptions{
		Category: "kline",
	}

	if err := s.cacheService.DeletePattern(ctx, pattern, opts); err != nil {
		logger.Error("Failed to invalidate kline cache",
			zap.String("account_id", accountID),
			zap.String("symbol", symbol),
			zap.String("timeframe", timeframe),
			zap.Error(err))
		return err
	}

	logger.Info("K-line cache invalidated",
		zap.String("account_id", accountID),
		zap.String("symbol", symbol),
		zap.String("timeframe", timeframe))

	return nil
}
