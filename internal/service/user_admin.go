package service

import (
	"context"
	"strings"

	"github.com/idflxw0/shell-shop-golang/internal/auth"
	"github.com/idflxw0/shell-shop-golang/internal/domain"
)

// UserAdminService implements the user management of an administrator.
// Its routes are protected by RequireAdmin, so it does not check the role of the caller.
type UserAdminService struct {
	users domain.UserRepository
}

// NewUserAdminService builds a UserAdminService from its repository.
func NewUserAdminService(users domain.UserRepository) *UserAdminService {
	return &UserAdminService{users: users}
}

// AdminUserInput describes a user created by an administrator.
type AdminUserInput struct {
	Email     string
	Password  string
	Username  string
	FirstName string
	LastName  string
	Role      string // "client" by default
	Confirmed bool
}

// AdminUserUpdate holds the fields to change; a nil field is left as it is.
type AdminUserUpdate struct {
	Email     *string
	Username  *string
	FirstName *string
	LastName  *string
	Role      *string
	Confirmed *bool
	Password  *string
}

func validRole(role string) bool {
	return role == domain.RoleClient || role == domain.RoleAdmin
}

// List returns users, optionally filtered by a text found in their email, username or names.
func (s *UserAdminService) List(ctx context.Context, q string) ([]domain.User, error) {
	return s.users.List(ctx, q)
}

// Create creates a user with the given role, confirmed or not, without sending any mail.
func (s *UserAdminService) Create(ctx context.Context, in AdminUserInput) (domain.User, error) {
	if in.Role == "" {
		in.Role = domain.RoleClient
	}
	if !validRole(in.Role) {
		return domain.User{}, invalidInput("role must be %q or %q", domain.RoleClient, domain.RoleAdmin)
	}
	clean, err := RegisterInput{
		Email: in.Email, Password: in.Password, Username: in.Username, FirstName: in.FirstName, LastName: in.LastName,
	}.validate()
	if err != nil {
		return domain.User{}, err
	}

	hash, salt, err := auth.HashPassword(clean.Password)
	if err != nil {
		return domain.User{}, err
	}
	user, err := s.users.Create(ctx, domain.NewUser{
		Username: clean.Username, FirstName: clean.FirstName, LastName: clean.LastName, Email: clean.Email,
		Role: in.Role, PasswordHash: hash, PasswordSalt: salt,
	})
	if err != nil {
		return domain.User{}, err
	}
	if in.Confirmed {
		if err := s.users.SetConfirmed(ctx, user.ID); err != nil {
			return domain.User{}, err
		}
		user.Confirmed = true
	}
	return user, nil
}

// Update changes some fields of a user. An administrator cannot remove their own admin role,
// and the last administrator cannot be demoted.
func (s *UserAdminService) Update(ctx context.Context, actor domain.User, id int64, in AdminUserUpdate) (domain.User, error) {
	var upd domain.UserUpdate

	if in.Email != nil {
		email := normalizeEmail(*in.Email)
		if !validEmail(email) {
			return domain.User{}, invalidInput("email is not valid")
		}
		upd.Email = &email
	}
	for _, f := range []struct {
		in   *string
		out  **string
		name string
	}{
		{in.Username, &upd.Username, "username"},
		{in.FirstName, &upd.FirstName, "first_name"},
		{in.LastName, &upd.LastName, "last_name"},
	} {
		if f.in == nil {
			continue
		}
		v := strings.TrimSpace(*f.in)
		if v == "" {
			return domain.User{}, invalidInput("%s must not be empty", f.name)
		}
		*f.out = &v
	}
	if in.Role != nil {
		if !validRole(*in.Role) {
			return domain.User{}, invalidInput("role must be %q or %q", domain.RoleClient, domain.RoleAdmin)
		}
		upd.Role = in.Role
	}
	upd.Confirmed = in.Confirmed
	if in.Password != nil {
		if len(*in.Password) < minPasswordLength {
			return domain.User{}, invalidInput("password must have at least %d characters", minPasswordLength)
		}
		hash, salt, err := auth.HashPassword(*in.Password)
		if err != nil {
			return domain.User{}, err
		}
		upd.PasswordHash, upd.PasswordSalt = hash, salt
	}
	if upd.IsEmpty() {
		return domain.User{}, invalidInput("nothing to update")
	}

	target, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}
	if upd.Role != nil && target.Role == domain.RoleAdmin && *upd.Role != domain.RoleAdmin {
		if target.ID == actor.ID {
			return domain.User{}, invalidInput("you cannot remove your own admin role")
		}
		if err := s.requireAnotherAdmin(ctx); err != nil {
			return domain.User{}, err
		}
	}
	return s.users.Update(ctx, id, upd)
}

// Delete removes a user. Nobody can delete themselves or the last administrator,
// and a user who has orders is refused with ErrConflict.
func (s *UserAdminService) Delete(ctx context.Context, actor domain.User, id int64) error {
	target, err := s.users.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if target.ID == actor.ID {
		return invalidInput("you cannot delete yourself")
	}
	if target.Role == domain.RoleAdmin {
		if err := s.requireAnotherAdmin(ctx); err != nil {
			return err
		}
	}
	return s.users.Delete(ctx, id)
}

// Confirm marks a user's account as confirmed.
func (s *UserAdminService) Confirm(ctx context.Context, id int64) (domain.User, error) {
	if err := s.users.SetConfirmed(ctx, id); err != nil {
		return domain.User{}, err
	}
	return s.users.FindByID(ctx, id)
}

// requireAnotherAdmin fails if the administrator being demoted or deleted is the only one left.
func (s *UserAdminService) requireAnotherAdmin(ctx context.Context) error {
	n, err := s.users.CountAdmins(ctx)
	if err != nil {
		return err
	}
	if n <= 1 {
		return invalidInput("the last administrator cannot be demoted or deleted")
	}
	return nil
}
