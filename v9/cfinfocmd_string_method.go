package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdStringMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *CFInfoCmdStringMethod) GetName() string               { return "string" }
func (h *CFInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
