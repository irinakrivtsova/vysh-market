package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/irinakrivtsova/vysh-market/internal/events"
)

type Publisher struct {
	url     string
	queue   string
	conn    *amqp.Connection
	channel *amqp.Channel
	returns <-chan amqp.Return
}

func New(url, queue string) *Publisher {
	return &Publisher{url: url, queue: queue}
}

func (p *Publisher) Connect() error {
	if p.channel != nil && !p.channel.IsClosed() && !p.conn.IsClosed() {
		return nil
	}
	p.Close()

	conn, channel, err := openChannel(p.url)
	if err != nil {
		return err
	}
	p.conn = conn
	if err := channel.Confirm(false); err != nil {
		p.Close()
		return fmt.Errorf("enable publisher confirms: %w", err)
	}
	p.channel = channel
	p.returns = channel.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func (p *Publisher) Publish(ctx context.Context, message events.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}

	confirmation, err := p.channel.PublishWithDeferredConfirm("", p.queue, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    message.ID(),
		Body:         body,
	})
	if err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ack, err := confirmation.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait for publisher confirm: %w", err)
	}
	if !ack {
		return errors.New("RabbitMQ did not acknowledge the message")
	}

	select {
	case returned, ok := <-p.returns:
		if !ok {
			return errors.New("RabbitMQ channel closed")
		}
		return fmt.Errorf("RabbitMQ returned message: %s", returned.ReplyText)
	default:
		return nil
	}
}

func (p *Publisher) Close() {
	if p.conn != nil {
		p.conn.CloseDeadline(time.Now().Add(time.Second))
		p.conn = nil
		p.channel = nil
		p.returns = nil
	}
}

func openChannel(url string) (*amqp.Connection, *amqp.Channel, error) {
	conn, err := amqp.DialConfig(url, amqp.Config{
		Dial:      amqp.DefaultDial(5 * time.Second),
		Heartbeat: 10 * time.Second,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("connect to RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.CloseDeadline(time.Now().Add(time.Second))
		return nil, nil, fmt.Errorf("open RabbitMQ channel: %w", err)
	}
	for _, name := range []string{events.RequestQueue, events.ResultQueue} {
		if _, err := channel.QueueDeclare(name, true, false, false, false, nil); err != nil {
			conn.CloseDeadline(time.Now().Add(time.Second))
			return nil, nil, fmt.Errorf("declare queue %s: %w", name, err)
		}
	}
	return conn, channel, nil
}
