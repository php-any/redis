package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientDBSizeMethod struct {
	source *v9src.Client
}

func (h *ClientDBSizeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.DBSize(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *ClientDBSizeMethod) GetName() string            { return "dBSize" }
func (h *ClientDBSizeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientDBSizeMethod) GetIsStatic() bool          { return true }
func (h *ClientDBSizeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *ClientDBSizeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *ClientDBSizeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
