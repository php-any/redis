package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnBgSaveMethod struct {
	source *v9src.Conn
}

func (h *ConnBgSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.BgSave(ctx.GoContext())
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnBgSaveMethod) GetName() string            { return "bgSave" }
func (h *ConnBgSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnBgSaveMethod) GetIsStatic() bool          { return true }
func (h *ConnBgSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnBgSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnBgSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
