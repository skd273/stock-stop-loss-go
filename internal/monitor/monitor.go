package monitor

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"stock-alert-go/internal/config"
	"stock-alert-go/internal/notify"
	"stock-alert-go/internal/yahoo"
)

const (
	marketOpenHour   = 9
	marketOpenMinute = 15
	marketCloseHour  = 15
	marketCloseMin   = 30
)

type Monitor struct {
	config   config.Config
	client   *yahoo.Client
	location *time.Location
	states   map[string]*AlertState
}

type AlertState struct {
	Cooldown       time.Duration
	LastAlertAt    time.Time
	PriceRecovered bool
}

type Result struct {
	Symbol    string
	Price     float64
	Threshold float64
	Alerted   bool
}

func New(cfg config.Config, client *yahoo.Client) (*Monitor, error) {
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("load Asia/Kolkata timezone: %w", err)
	}

	states := make(map[string]*AlertState, len(cfg.Watches))
	for _, watch := range cfg.Watches {
		states[watch.Symbol] = &AlertState{
			Cooldown:       time.Duration(cfg.AlertCooldownMins) * time.Minute,
			PriceRecovered: true,
		}
	}

	return &Monitor{
		config:   cfg,
		client:   client,
		location: location,
		states:   states,
	}, nil
}

func (m *Monitor) Run(ctx context.Context) error {
	log.Printf(
		"Starting monitor for %d watches (interval: %ds)",
		len(m.config.Watches),
		m.config.PollIntervalSeconds,
	)

	if err := m.runTick(ctx); err != nil {
		log.Printf("Initial check failed: %v", err)
	}

	ticker := time.NewTicker(time.Duration(m.config.PollIntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := m.runTick(ctx); err != nil {
				log.Printf("Check failed: %v", err)
			}
		}
	}
}

func (m *Monitor) RunOnce(ctx context.Context) ([]Result, error) {
	return m.checkWatches(ctx, true)
}

func (m *Monitor) TestAlert(ctx context.Context) error {
	if len(m.config.Watches) == 0 {
		return fmt.Errorf("no watches configured")
	}

	watch := m.config.Watches[0]
	price, err := m.client.FetchPrice(ctx, watch.Symbol)
	if err != nil {
		log.Printf("Could not fetch live price for test alert, using sample price: %v", err)
		price = watch.Threshold - 1
	}

	return m.triggerAlert(watch, price)
}

func (m *Monitor) runTick(ctx context.Context) error {
	if m.config.MarketHoursOnly && !m.isMarketOpen(time.Now().In(m.location)) {
		log.Printf("Outside market hours, sleeping...")
		return nil
	}

	_, err := m.checkWatches(ctx, true)
	return err
}

func (m *Monitor) checkWatches(ctx context.Context, allowAlerts bool) ([]Result, error) {
	results := make([]Result, 0, len(m.config.Watches))
	var errors []string

	for _, watch := range m.config.Watches {
		price, err := m.client.FetchPrice(ctx, watch.Symbol)
		if err != nil {
			errors = append(errors, err.Error())
			continue
		}

		result := Result{
			Symbol:    watch.Symbol,
			Price:     price,
			Threshold: watch.Threshold,
		}

		log.Printf(
			"%s current price: %s (threshold: %s)",
			watch.Symbol,
			FormatPrice(price, m.config.CurrencyLabel),
			FormatPrice(watch.Threshold, m.config.CurrencyLabel),
		)

		if allowAlerts && m.shouldAlert(watch.Symbol, price, watch.Threshold, time.Now().In(m.location)) {
			if err := m.triggerAlert(watch, price); err != nil {
				errors = append(errors, err.Error())
				continue
			}
			m.states[watch.Symbol].MarkAlerted(time.Now().In(m.location))
			result.Alerted = true
		}

		results = append(results, result)
	}

	if len(errors) > 0 {
		return results, fmt.Errorf(strings.Join(errors, "; "))
	}
	return results, nil
}

func (m *Monitor) shouldAlert(symbol string, price, threshold float64, now time.Time) bool {
	state := m.states[symbol]
	if price >= threshold {
		state.PriceRecovered = true
		return false
	}

	if !state.PriceRecovered {
		if state.LastAlertAt.IsZero() {
			return true
		}
		return now.Sub(state.LastAlertAt) >= state.Cooldown
	}

	return true
}

func (s *AlertState) MarkAlerted(now time.Time) {
	s.LastAlertAt = now
	s.PriceRecovered = false
}

func (m *Monitor) triggerAlert(watch config.Watch, price float64) error {
	symbolLabel := displaySymbol(watch.Symbol)
	priceText := FormatPrice(price, m.config.CurrencyLabel)
	thresholdText := FormatPrice(watch.Threshold, m.config.CurrencyLabel)

	log.Printf("ALERT: %s is at %s (below %s)", symbolLabel, priceText, thresholdText)

	if err := notify.Notify(
		fmt.Sprintf("%s: %s", symbolLabel, priceText),
		"Stock price alert",
		fmt.Sprintf("Price dropped below your target of %s", thresholdText),
	); err != nil {
		return err
	}

	return notify.PlaySound(m.config.SoundFile)
}

func (m *Monitor) isMarketOpen(now time.Time) bool {
	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return false
	}

	open := time.Date(now.Year(), now.Month(), now.Day(), marketOpenHour, marketOpenMinute, 0, 0, m.location)
	closeAt := time.Date(now.Year(), now.Month(), now.Day(), marketCloseHour, marketCloseMin, 0, 0, m.location)
	return !now.Before(open) && !now.After(closeAt)
}

func FormatPrice(price float64, currencyLabel string) string {
	if currencyLabel == "" {
		return fmt.Sprintf("%.2f", price)
	}
	return fmt.Sprintf("%s %.2f", currencyLabel, price)
}

func displaySymbol(symbol string) string {
	symbol = strings.TrimSuffix(symbol, ".NS")
	return strings.TrimSuffix(symbol, ".BO")
}
