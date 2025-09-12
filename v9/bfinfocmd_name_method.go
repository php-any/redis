package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdNameMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdNameMethod) GetName() string               { return "name" }
func (h *BFInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
