package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type StringCmdErrMethod struct {
	source *v9src.StringCmd
}

func (h *StringCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *StringCmdErrMethod) GetName() string               { return "err" }
func (h *StringCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *StringCmdErrMethod) GetIsStatic() bool             { return true }
func (h *StringCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *StringCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *StringCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
