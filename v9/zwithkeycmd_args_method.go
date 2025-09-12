package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdArgsMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ZWithKeyCmdArgsMethod) GetName() string               { return "args" }
func (h *ZWithKeyCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
