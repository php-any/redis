package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MapStringStringCmdErrMethod struct {
	source *v9src.MapStringStringCmd
}

func (h *MapStringStringCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *MapStringStringCmdErrMethod) GetName() string               { return "err" }
func (h *MapStringStringCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MapStringStringCmdErrMethod) GetIsStatic() bool             { return true }
func (h *MapStringStringCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MapStringStringCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MapStringStringCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
