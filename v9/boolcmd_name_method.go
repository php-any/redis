package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdNameMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdNameMethod) GetName() string               { return "name" }
func (h *BoolCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdNameMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
