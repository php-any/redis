package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DictBuilderDumpMethod struct {
	source *v9src.DictBuilder
}

func (h *DictBuilderDumpMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Dump()
	return data.NewClassValue(NewDictBuilderClassFrom(ret0), ctx), nil
}

func (h *DictBuilderDumpMethod) GetName() string               { return "dump" }
func (h *DictBuilderDumpMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DictBuilderDumpMethod) GetIsStatic() bool             { return true }
func (h *DictBuilderDumpMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DictBuilderDumpMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DictBuilderDumpMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
