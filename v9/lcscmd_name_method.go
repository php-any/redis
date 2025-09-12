package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type LCSCmdNameMethod struct {
	source *v9src.LCSCmd
}

func (h *LCSCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *LCSCmdNameMethod) GetName() string               { return "name" }
func (h *LCSCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *LCSCmdNameMethod) GetIsStatic() bool             { return true }
func (h *LCSCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *LCSCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *LCSCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
