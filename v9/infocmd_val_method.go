package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdValMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdValMethod) GetName() string               { return "val" }
func (h *InfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
