package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyFlagsCmdResultMethod struct {
	source *v9src.KeyFlagsCmd
}

func (h *KeyFlagsCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *KeyFlagsCmdResultMethod) GetName() string               { return "result" }
func (h *KeyFlagsCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyFlagsCmdResultMethod) GetIsStatic() bool             { return true }
func (h *KeyFlagsCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyFlagsCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyFlagsCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
