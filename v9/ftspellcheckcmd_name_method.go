package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdNameMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdNameMethod) GetName() string               { return "name" }
func (h *FTSpellCheckCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdNameMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
