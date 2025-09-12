package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type KeyValuesCmdArgsMethod struct {
	source *v9src.KeyValuesCmd
}

func (h *KeyValuesCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *KeyValuesCmdArgsMethod) GetName() string               { return "args" }
func (h *KeyValuesCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *KeyValuesCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *KeyValuesCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *KeyValuesCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *KeyValuesCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
