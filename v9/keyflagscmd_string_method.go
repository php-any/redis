package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdStringMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdStringMethod) GetName() string               { return "string" }
func (h *KeyFlagsCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdStringMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
