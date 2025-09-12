package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringIntCmdErrMethod struct {
	source *v9src.MapStringIntCmd
}

func (h *MapStringIntCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringIntCmdErrMethod) GetName() string               { return "err" }
func (h *MapStringIntCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringIntCmdErrMethod) GetIsStatic() bool             { return true }
func (h *MapStringIntCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringIntCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringIntCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
