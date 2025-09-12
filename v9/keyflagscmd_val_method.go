package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdValMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyFlagsCmdValMethod) GetName() string               { return "val" }
func (h *KeyFlagsCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdValMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
