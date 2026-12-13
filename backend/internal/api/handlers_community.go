package api

import "net/http"

type communityDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

// myCommunities: komunitas yang diikuti pengguna saat ini.
func (s *Server) myCommunities(w http.ResponseWriter, r *http.Request) error {
	out := []communityDTO{}
	for _, c := range s.app.C.Community.CommunityOf(userOf(r)) {
		out = append(out, communityDTO{c.ID, c.Name, c.Location})
	}
	ok(w, out)
	return nil
}

func (s *Server) leaveCommunity(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.C.Community.Leave(userOf(r), id); err != nil {
		return err
	}
	noContent(w)
	return nil
}

// createCommunity: admin membuat komunitas beserta domain email yang otomatis masuk ke dalamnya.
func (s *Server) createCommunity(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Name         string   `json:"name"`
		Location     string   `json:"location"`
		EmailDomains []string `json:"emailDomains"`
	}
	if err := s.decode(w, r, &in); err != nil {
		return err
	}
	v := &validator{}
	v.str("name", in.Name, 1, 80)
	v.str("location", in.Location, 1, 120)
	if len(in.EmailDomains) > 20 {
		v.add("emailDomains", "maksimal 20 domain")
	}
	for _, d := range in.EmailDomains {
		v.str("emailDomains", d, 1, 100)
	}
	if err := v.done(); err != nil {
		return err
	}
	id, err := s.app.C.Community.Create(in.Name, in.Location)
	if err != nil {
		return err
	}
	for _, d := range in.EmailDomains {
		if err := s.app.C.Community.AddDomain(id, d); err != nil {
			return err
		}
	}
	created(w, map[string]string{"id": id})
	return nil
}
