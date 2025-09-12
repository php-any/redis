package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CFInfoCmdNameMethod struct {
	source *v9src.CFInfoCmd
}

func (h *CFInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *CFInfoCmdNameMethod) GetName() string               { return "name" }
func (h *CFInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CFInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *CFInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CFInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CFInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
