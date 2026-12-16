package notifications

import (
	"context"
	"errors"
	"time"

	"github.com/Thorium234/F-pay/backend/internal/notifications/sms"
)

// RunWorker processes due notifications on a fixed interval until ctx ends.
func (s *Service) RunWorker(ctx context.Context, interval time.Duration) {
	if requeued, err := s.repo.RequeueStale(ctx); err != nil {
		if !errors.Is(err, context.Canceled) {
			s.logger.Error("sms worker could not requeue stale notifications", "error", err)
		}
	} else if requeued > 0 {
		s.logger.Warn("sms worker requeued stale notifications", "count", requeued)
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := s.ProcessDue(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Error("sms worker pass failed", "error", err)
			}
		}
	}
}

// ProcessDue claims and sends due notifications once. It is safe to call from
// tests and from the background worker.
func (s *Service) ProcessDue(ctx context.Context) (int, error) {
	claimed, err := s.repo.ClaimDue(ctx, s.batchSize)
	if err != nil {
		return 0, err
	}
	var errs []error
	for _, n := range claimed {
		if err := s.processOne(ctx, n); err != nil {
			errs = append(errs, err)
			s.logger.Error("sms worker failed to record notification outcome", "notification_id", n.ID, "error", err)
		}
	}
	return len(claimed), errors.Join(errs...)
}

func (s *Service) processOne(ctx context.Context, n Notification) error {
	result, sendErr := s.provider.Send(ctx, sms.Message{
		NotificationID: n.ID,
		To:             n.Recipient,
		Body:           n.Message,
	})
	if sendErr == nil {
		if err := s.repo.MarkSent(ctx, n.ID, result.ProviderReference, s.now().UTC()); err != nil {
			return err
		}
		s.logger.Info("notification accepted by provider",
			"notification_id", n.ID,
			"provider", s.provider.Name(),
			"attempt", n.AttemptCount+1,
		)
		return nil
	}

	reason := truncateReason(sendErr.Error())
	transient := true
	var providerErr *sms.ProviderError
	if errors.As(sendErr, &providerErr) {
		transient = providerErr.Transient
	}
	if transient {
		nextAttempt := s.now().UTC().Add(s.backoff(n.AttemptCount))
		if err := s.repo.MarkTransientFailure(ctx, n.ID, reason, n.MaxAttempts, nextAttempt); err != nil {
			return err
		}
		s.logger.Warn("notification send failed; retry scheduled",
			"notification_id", n.ID,
			"provider", s.provider.Name(),
			"attempt", n.AttemptCount+1,
			"max_attempts", n.MaxAttempts,
		)
		return nil
	}
	if err := s.repo.MarkPermanentFailure(ctx, n.ID, reason); err != nil {
		return err
	}
	s.logger.Warn("notification send permanently failed",
		"notification_id", n.ID,
		"provider", s.provider.Name(),
		"attempt", n.AttemptCount+1,
	)
	return nil
}

func (s *Service) backoff(failedAttempts int) time.Duration {
	delay := s.backoffBase
	for i := 0; i < failedAttempts; i++ {
		delay *= 2
		if delay >= time.Hour {
			return time.Hour
		}
	}
	if delay > time.Hour {
		return time.Hour
	}
	return delay
}

func truncateReason(reason string) string {
	const max = 500
	runes := []rune(reason)
	if len(runes) <= max {
		return reason
	}
	return string(runes[:max])
}
