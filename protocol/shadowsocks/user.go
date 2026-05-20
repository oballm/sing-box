package shadowsocks

import (
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common"
)

// Each user carries its own name (upstream b384461e8), so a connection is
// attributed by name rather than by its index in the current list, and a
// reorder or removal cannot shift traffic onto another user.
func (h *MultiInbound) UpdateUsersByOptions(users []option.ShadowsocksUser) error {
	return h.service.UpdateUsersWithPasswords(common.MapIndexed(users, func(index int, user option.ShadowsocksUser) multiUser {
		return multiUser{index: index, name: user.Name}
	}), common.Map(users, func(user option.ShadowsocksUser) string {
		return user.Password
	}))
}
