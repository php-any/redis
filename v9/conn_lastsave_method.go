package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnLastSaveMethod struct {
	source *v9src.Conn
}

func (h *ConnLastSaveMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.LastSave(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ConnLastSaveMethod) GetName() string            { return "lastSave" }
func (h *ConnLastSaveMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnLastSaveMethod) GetIsStatic() bool          { return true }
func (h *ConnLastSaveMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ConnLastSaveMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ConnLastSaveMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
