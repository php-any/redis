package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdStringMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdStringMethod) GetName() string               { return "string" }
func (h *BoolCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdStringMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
