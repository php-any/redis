package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapMapStringInterfaceCmdErrMethod struct {
	source *v9src.MapMapStringInterfaceCmd
}

func (h *MapMapStringInterfaceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MapMapStringInterfaceCmdErrMethod) GetName() string               { return "err" }
func (h *MapMapStringInterfaceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapMapStringInterfaceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *MapMapStringInterfaceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapMapStringInterfaceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapMapStringInterfaceCmdErrMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
