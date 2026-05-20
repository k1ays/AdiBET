package usecase

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
	"text/template"

	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/notificationsvc/domain"
	"github.com/abuka13/adibet/internal/notificationsvc/repository"
	"github.com/abuka13/adibet/internal/shared/metrics"
)

type SMTPConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

type UseCase struct {
	repo    *repository.Repository
	smtp    SMTPConfig
	user    userv1.UserServiceClient
	metrics *metrics.Registry
	log     *slog.Logger
	send    func(SMTPConfig, string, string, string) error
}

func New(repo *repository.Repository, smtpCfg SMTPConfig, userClient userv1.UserServiceClient, m *metrics.Registry, log *slog.Logger) *UseCase {
	return &UseCase{
		repo: repo, smtp: smtpCfg, user: userClient,
		metrics: m, log: log, send: sendSMTP,
	}
}

func (u *UseCase) Enqueue(ctx context.Context, userID, email, nType string, data map[string]any) error {
	tmpl, err := u.repo.FindTemplate(ctx, nType)
	if err != nil {
		return err
	}
	var subject, body string
	if tmpl != nil {
		subject = renderString(tmpl.Subject, data)
		body = renderString(tmpl.Body, data)
	} else {
		subject = defaultSubject(nType)
		body = renderString(defaultBody(nType), data)
	}

	if email == "" && userID != "" && u.user != nil {
		profile, err := u.user.GetProfile(ctx, &userv1.GetProfileRequest{UserId: userID})
		if err == nil {
			email = profile.Email
		}
	}
	if email == "" {
		return fmt.Errorf("no recipient email")
	}

	n := &domain.Notification{
		UserID: userID, Email: email, Type: nType,
		Status: domain.StatusQueued, Subject: subject, Message: body,
	}
	if err := u.repo.Save(ctx, n); err != nil {
		return err
	}
	go u.deliver(*n)
	return nil
}

func (u *UseCase) deliver(n domain.Notification) {
	err := u.send(u.smtp, n.Email, n.Subject, n.Message)
	status := domain.StatusSent
	if err != nil {
		u.log.Warn("smtp send", "error", err, "type", n.Type)
		status = domain.StatusFailed
	}
	_ = u.repo.UpdateStatus(context.Background(), n.ID, status)
	if u.metrics != nil {
		u.metrics.NotificationsSent.WithLabelValues(n.Type, status).Inc()
	}
}

func renderString(tpl string, data map[string]any) string {
	t, err := template.New("e").Parse(tpl)
	if err != nil {
		return tpl
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return tpl
	}
	return buf.String()
}

func defaultSubject(t string) string {
	switch t {
	case domain.TypeRegistration:
		return "Welcome to AdiBET"
	case domain.TypeBetConfirmation:
		return "Your bet is confirmed"
	case domain.TypeWinningNotification:
		return "Congratulations! Your bet won"
	case domain.TypeBetLost:
		return "Your bet did not win"
	case domain.TypePasswordReset:
		return "Password reset"
	}
	return "AdiBET notification"
}

func defaultBody(t string) string {
	switch t {
	case domain.TypeRegistration:
		return "Hi {{.Username}}, welcome to AdiBET! Your account is ready."
	case domain.TypeBetConfirmation:
		return "Your bet {{.BetID}} for amount {{.Stake}} has been accepted. Possible win: {{.PossibleWin}}."
	case domain.TypeWinningNotification:
		return "Your bet {{.BetID}} won! Payout: {{.Payout}}."
	case domain.TypeBetLost:
		return "Your bet {{.BetID}} did not win this time."
	}
	return "AdiBET event."
}

func sendSMTP(cfg SMTPConfig, to, subject, body string) error {
	if cfg.Host == "" {
		return nil
	}
	addr := cfg.Host + ":" + cfg.Port
	from := cfg.From
	if from == "" {
		from = "noreply@adibet.local"
	}
	msg := bytes.Buffer{}
	msg.WriteString("From: " + from + "\r\n")
	msg.WriteString("To: " + to + "\r\n")
	msg.WriteString("Subject: " + subject + "\r\n")
	msg.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=\"utf-8\"\r\n\r\n")
	msg.WriteString(body)

	var auth smtp.Auth
	if cfg.User != "" {
		auth = smtp.PlainAuth("", cfg.User, cfg.Password, cfg.Host)
	}
	return smtp.SendMail(addr, auth, from, []string{to}, msg.Bytes())
}

func (u *UseCase) ListByUser(ctx context.Context, userID string, page, pageSize int32) ([]domain.Notification, int64, error) {
	return u.repo.ListByUser(ctx, userID, page, pageSize)
}
