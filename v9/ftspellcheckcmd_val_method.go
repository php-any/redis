package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSpellCheckCmdValMethod struct {
	source *v9src.FTSpellCheckCmd
}

func (h *FTSpellCheckCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSpellCheckCmdValMethod) GetName() string               { return "val" }
func (h *FTSpellCheckCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSpellCheckCmdValMethod) GetIsStatic() bool             { return true }
func (h *FTSpellCheckCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSpellCheckCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSpellCheckCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
