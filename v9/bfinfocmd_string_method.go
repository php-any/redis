package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdStringMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdStringMethod) GetName() string               { return "string" }
func (h *BFInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
