package calculator

import (
	"context"
	"sort"

	"github.com/Books-QAQ/ecommerce-ai-agent/internal/logistics/provider"
)

// Recommendation 推荐方案
type Recommendation struct {
	Rank     int     `json:"rank"`
	Provider string  `json:"provider"`
	Name     string  `json:"name"`
	Cost     float64 `json:"cost"`
	Days     int     `json:"estimated_days"`
	Score    float64 `json:"score"`
	Reason   string  `json:"reason"`
}

// Compare 物流比价
func Compare(ctx context.Context, registry *provider.ProviderRegistry, from, to string, weight float64) ([]Recommendation, error) {
	providers := registry.ListAll()
	if len(providers) == 0 {
		return nil, nil
	}

	var recs []Recommendation
	for _, p := range providers {
		est, err := p.EstimateCost(ctx, from, to, weight)
		if err != nil {
			continue
		}
		recs = append(recs, Recommendation{
			Provider: p.Code(),
			Name:     p.Name(),
			Cost:     est.Cost,
			Days:     est.EstimatedDays,
		})
	}

	// 计算评分并排序
	for i := range recs {
		r := &recs[i]
		// 简单评分: 价格权重0.6 + 时效权重0.4
		// 用所有方案中的最小值和最大值做归一化
		maxCost := recs[0].Cost
		minCost := recs[0].Cost
		maxDays := recs[0].Days
		minDays := recs[0].Days
		for _, o := range recs {
			if o.Cost > maxCost {
				maxCost = o.Cost
			}
			if o.Cost < minCost {
				minCost = o.Cost
			}
			if o.Days > maxDays {
				maxDays = o.Days
			}
			if o.Days < minDays {
				minDays = o.Days
			}
		}

		costRange := maxCost - minCost
		daysRange := float64(maxDays - minDays)
		if costRange == 0 {
			costRange = 1
		}
		if daysRange == 0 {
			daysRange = 1
		}

		costScore := (maxCost - r.Cost) / costRange * 60
		daysScore := (float64(maxDays) - float64(r.Days)) / daysRange * 40
		r.Score = costScore + daysScore

		if costScore > 50 {
			r.Reason = "价格最优"
		} else if daysScore > 35 {
			r.Reason = "时效最快"
		} else {
			r.Reason = "综合平衡"
		}
	}

	sort.Slice(recs, func(i, j int) bool { return recs[i].Score > recs[j].Score })
	for i := range recs {
		recs[i].Rank = i + 1
	}

	return recs, nil
}
