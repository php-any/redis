package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdNameMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdNameMethod) GetName() string               { return "name" }
func (h *InfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
