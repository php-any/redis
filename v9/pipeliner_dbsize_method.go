package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerDBSizeMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerDBSizeMethod) Call(ctx data.Context) (data.GetValue, data.Control) {

	ret0 := h.source.DBSize(ctx.GoContext())
	return data.NewClassValue(NewIntCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerDBSizeMethod) GetName() string            { return "dBSize" }
func (h *PipelinerDBSizeMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerDBSizeMethod) GetIsStatic() bool          { return true }
func (h *PipelinerDBSizeMethod) GetParams() []data.GetValue {
	return []data.GetValue{}
}
func (h *PipelinerDBSizeMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *PipelinerDBSizeMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
