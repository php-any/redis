package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdStringMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdStringMethod) GetName() string               { return "string" }
func (h *InfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
