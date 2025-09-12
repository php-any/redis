package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringInterfaceCmdErrMethod struct {
	source *v9src.MapStringInterfaceCmd
}

func (h *MapStringInterfaceCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringInterfaceCmdErrMethod) GetName() string               { return "err" }
func (h *MapStringInterfaceCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringInterfaceCmdErrMethod) GetIsStatic() bool             { return true }
func (h *MapStringInterfaceCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringInterfaceCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringInterfaceCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
