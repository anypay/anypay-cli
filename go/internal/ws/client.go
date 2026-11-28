package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// Client is a websocket client
type Client struct {
	URL       string
	Token     string
	Verbose   bool
	Reconnect bool
}

// Message represents a websocket message
type Message struct {
	Topic   string                 `json:"topic,omitempty"`
	Type    string                 `json:"type,omitempty"`
	Payload map[string]interface{} `json:"payload"`
}

// Connect connects to the websocket and handles messages
func (c *Client) Connect(handler func(Message) error) error {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	for {
		if err := c.connectOnce(handler, interrupt); err != nil {
			if !c.Reconnect {
				return err
			}
			if c.Verbose {
				fmt.Fprintf(os.Stderr, "Connection lost, reconnecting in 5s...\n")
			}
			time.Sleep(5 * time.Second)
			continue
		}
		break
	}

	return nil
}

func (c *Client) connectOnce(handler func(Message) error, interrupt chan os.Signal) error {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+c.Token)
	header.Set("anypay-access-token", c.Token)

	conn, _, err := websocket.DefaultDialer.Dial(c.URL, header)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	// Send authenticate message
	authMsg := Message{
		Type: "authenticate",
		Payload: map[string]interface{}{
			"token": c.Token,
		},
	}
	if err := conn.WriteJSON(authMsg); err != nil {
		if c.Verbose {
			fmt.Fprintf(os.Stderr, "Failed to send auth message: %v\n", err)
		}
	}

	done := make(chan struct{})

	go func() {
		defer close(done)
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if c.Verbose {
					fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
				}
				return
			}

			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to parse message: %v\n", err)
				continue
			}

			// Support both {topic, payload} and {type, payload} formats
			if msg.Topic == "" && msg.Type != "" {
				msg.Topic = msg.Type
			}

			if err := handler(msg); err != nil {
				fmt.Fprintf(os.Stderr, "Handler error: %v\n", err)
			}
		}
	}()

	select {
	case <-done:
		return fmt.Errorf("connection closed")
	case <-interrupt:
		if c.Verbose {
			fmt.Fprintf(os.Stderr, "Interrupt received, closing connection...\n")
		}
		conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		select {
		case <-done:
		case <-time.After(time.Second):
		}
		return nil
	}
}

// ConnectInvoice connects to watch a specific invoice
func (c *Client) ConnectInvoice(invoiceUID string, handler func(Message) error) error {
	header := http.Header{}
	header.Set("anypay-invoice-uid", invoiceUID)
	if c.Token != "" {
		header.Set("Authorization", "Bearer "+c.Token)
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	conn, _, err := websocket.DefaultDialer.Dial(c.URL, header)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	done := make(chan struct{})
	terminal := make(chan struct{})

	go func() {
		defer close(done)
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				if c.Verbose {
					fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
				}
				return
			}

			var msg Message
			if err := json.Unmarshal(message, &msg); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to parse message: %v\n", err)
				continue
			}

			// Support both formats
			if msg.Topic == "" && msg.Type != "" {
				msg.Topic = msg.Type
			}

			if err := handler(msg); err != nil {
				fmt.Fprintf(os.Stderr, "Handler error: %v\n", err)
			}

			// Check for terminal events
			if msg.Topic == "invoice.paid" || msg.Topic == "invoice.cancelled" || msg.Topic == "payment.failed" {
				close(terminal)
				return
			}
		}
	}()

	select {
	case <-terminal:
		return nil
	case <-done:
		return fmt.Errorf("connection closed")
	case <-interrupt:
		if c.Verbose {
			fmt.Fprintf(os.Stderr, "Interrupt received, closing connection...\n")
		}
		conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		select {
		case <-done:
		case <-time.After(time.Second):
		}
		return nil
	}
}
