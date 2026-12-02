package memory

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/entity"
	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func (s *Store) Referrals() *ReferralRepository { return &ReferralRepository{s} }

type ReferralRepository struct{ s *Store }

func (r *ReferralRepository) CodeOf(_ context.Context, profileID uuid.UUID) (string, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if c, ok := r.s.refCodes[profileID]; ok {
		return c, nil
	}
	return "", repo.ErrNotFound
}

func (r *ReferralRepository) CreateCode(_ context.Context, profileID uuid.UUID, code string) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.refCodes == nil {
		r.s.refCodes = map[uuid.UUID]string{}
	}
	if _, ok := r.s.refCodes[profileID]; ok {
		return nil
	}
	for _, c := range r.s.refCodes {
		if c == code {
			return errors.New("memory: referral code taken")
		}
	}
	r.s.refCodes[profileID] = code
	return nil
}

func (r *ReferralRepository) InviterByCode(_ context.Context, code string) (uuid.UUID, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	for id, c := range r.s.refCodes {
		if c == code {
			return id, nil
		}
	}
	return uuid.Nil, repo.ErrNotFound
}

func (r *ReferralRepository) Claim(_ context.Context, inviteeID, inviterID uuid.UUID) (bool, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if r.s.invitedBy == nil {
		r.s.invitedBy = map[uuid.UUID]uuid.UUID{}
	}
	if _, ok := r.s.invitedBy[inviteeID]; ok {
		return false, nil
	}
	r.s.invitedBy[inviteeID] = inviterID
	return true, nil
}

func (r *ReferralRepository) CountInvited(_ context.Context, inviterID uuid.UUID) (int64, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	var n int64
	for _, by := range r.s.invitedBy {
		if by == inviterID {
			n++
		}
	}
	return n, nil
}

func (r *ReferralRepository) TopInviters(_ context.Context, limit int) ([]entity.Inviter, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	counts := map[uuid.UUID]int64{}
	for _, by := range r.s.invitedBy {
		counts[by]++
	}
	out := make([]entity.Inviter, 0, len(counts))
	for id, n := range counts {
		p := r.s.profiles[id]
		out = append(out, entity.Inviter{ProfileID: id, FirstName: p.FirstName, LastName: p.LastName, Username: p.Username, Role: p.Role, Invited: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Invited > out[j].Invited })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
