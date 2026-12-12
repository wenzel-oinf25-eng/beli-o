package api

import (
	"net/http"
	"time"

	"belio/internal/concepts/authentication"
	"belio/internal/concepts/chat"
)

type chatLastDTO struct {
	Body      string    `json:"body"`
	Mine      bool      `json:"mine"`
	CreatedAt time.Time `json:"createdAt"`
}

type conversationDTO struct {
	With   string      `json:"with"`
	Name   string      `json:"name"`
	Last   chatLastDTO `json:"last"`
	Unread int         `json:"unread"`
}

type messageDTO struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	Mine      bool      `json:"mine"`
	CreatedAt time.Time `json:"createdAt"`
}

// chatList: GET /chat. Percakapan milik pengguna, yang terbaru dulu, beserta jumlah pesan belum dibaca.
func (s *Server) chatList(w http.ResponseWriter, r *http.Request) error {
	user := userOf(r)
	side := chat.AsBuyer
	if roleOf(r) == authentication.Seller {
		side = chat.AsSeller
	}
	items := []conversationDTO{}
	for _, c := range s.app.C.Chat.Conversations(user, side) {
		other := c.Seller
		if side == chat.AsSeller {
			other = c.Buyer
		}
		name := "Pengguna"
		if p, err := s.app.C.Auth.ProfileOf(other); err == nil {
			name = p.Name
		}
		items = append(items, conversationDTO{other, name, chatLastDTO{c.Last.Body, c.Last.Sender == user, c.Last.CreatedAt}, c.Unread})
	}
	ok(w, map[string]any{"items": items, "unread": s.app.C.Chat.UnreadCount(user)})
	return nil
}

// chatThread: GET /chat/{id}. Membuka percakapan menandai pesan lawan bicara sebagai terbaca.
func (s *Server) chatThread(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	user := userOf(r)
	buyer, seller, other, err := s.app.ChatPeer(user, id)
	if err != nil {
		return err
	}
	s.app.C.Chat.MarkRead(buyer, seller, user)
	items := []messageDTO{}
	for _, m := range s.app.C.Chat.Thread(buyer, seller) {
		items = append(items, messageDTO{m.ID, m.Body, m.Sender == user, m.CreatedAt})
	}
	ok(w, map[string]any{"with": map[string]string{"id": other.ID, "name": other.Name}, "items": items})
	return nil
}

// chatSend: POST /chat/{id} {body}. Pembeli memulai; penjual hanya membalas.
func (s *Server) chatSend(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("body", in.Body, 1, chat.MaxBody)
	if err := v.done(); err != nil {
		return err
	}
	user := userOf(r)
	buyer, seller, _, err := s.app.ChatPeer(user, id)
	if err != nil {
		return err
	}
	m, err := s.app.C.Chat.Send(buyer, seller, user, in.Body)
	if err != nil {
		return err
	}
	created(w, map[string]string{"id": m.ID})
	return nil
}

func (s *Server) chatUnread(w http.ResponseWriter, r *http.Request) error {
	ok(w, map[string]int{"unread": s.app.C.Chat.UnreadCount(userOf(r))})
	return nil
}
