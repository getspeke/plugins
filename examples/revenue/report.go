package main

import (
	"context"
	"database/sql"
	"errors"

	"github.com/getspeke/plugins/tab"
)

// A single statement gives the tiles, chart and table the same snapshot.
// Include zero-revenue days. Round only for display, after summing cents.
const reportSQL = `
WITH days AS (
  SELECT (now() AT TIME ZONE 'UTC')::date - i AS day
  FROM generate_series(0, $1::int - 1) AS i
), daily AS (
  SELECT d.day, l.plan, count(l.plan) AS payments, coalesce(sum(l.cents),0) AS cents
  FROM days d LEFT JOIN public.ledger l ON l.paid_on = d.day AND l.settled
  GROUP BY d.day, l.plan
)
SELECT coalesce(to_char(day,'YYYY-MM-DD'),''), coalesce(plan,''),
       sum(payments), sum(cents)
FROM daily
GROUP BY GROUPING SETS ((day), (plan))
HAVING day IS NOT NULL OR plan IS NOT NULL
ORDER BY day, sum(cents) DESC, plan
LIMIT 131 -- Up to 30 days, 100 plans and one extra row to detect overflow.
`

func revenue(ctx context.Context, db *sql.DB, period string) (tab.Response, error) {
	days := map[string]int{"7d": 7, "30d": 30}[period]
	if days == 0 {
		return tab.Response{}, errors.New("unsupported period")
	}
	rows, err := db.QueryContext(ctx, reportSQL, days)
	if err != nil {
		return tab.Response{}, err
	}
	defer rows.Close()

	daily, plans := [][]any{}, [][]any{}
	var total, payments int64
	for rows.Next() {
		var date, plan string
		var count, cents int64
		if err := rows.Scan(&date, &plan, &count, &cents); err != nil {
			return tab.Response{}, err
		}
		if date != "" {
			daily = append(daily, []any{date, float64(cents) / 100})
			total += cents
			payments += count
			continue
		}
		// The query returns all dated rows before the plan groups.
		share := 0.0
		if total > 0 {
			share = float64(cents) / float64(total)
		}
		plans = append(plans, []any{plan, count, float64(cents) / 100, share})
	}
	if err := rows.Err(); err != nil {
		return tab.Response{}, err
	}
	average := 0.0
	if payments > 0 {
		average = float64(total) / 100 / float64(payments)
	}
	return tab.Response{
		Version: tab.Version, Period: period,
		Metrics: map[string]float64{"total": float64(total) / 100, "payments": float64(payments), "average": average},
		Tables:  map[string][][]any{"daily": daily, "plans": plans},
	}, nil
}
