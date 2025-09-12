package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type JSONCmdErrMethod struct {
	source *v9src.JSONCmd
}

func (h *JSONCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *JSONCmdErrMethod) GetName() string               { return "err" }
func (h *JSONCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *JSONCmdErrMethod) GetIsStatic() bool             { return true }
func (h *JSONCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *JSONCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *JSONCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
