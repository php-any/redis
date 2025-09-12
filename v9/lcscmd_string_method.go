package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdStringMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *LCSCmdStringMethod) GetName() string               { return "string" }
func (h *LCSCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdStringMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
