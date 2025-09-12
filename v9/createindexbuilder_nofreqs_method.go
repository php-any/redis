package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type CreateIndexBuilderNoFreqsMethod struct {
	source *v9src.CreateIndexBuilder
}

func (h *CreateIndexBuilderNoFreqsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.NoFreqs()
	return data.NewClassValue(NewCreateIndexBuilderClassFrom(ret0), ctx), nil
}

func (h *CreateIndexBuilderNoFreqsMethod) GetName() string               { return "noFreqs" }
func (h *CreateIndexBuilderNoFreqsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *CreateIndexBuilderNoFreqsMethod) GetIsStatic() bool             { return true }
func (h *CreateIndexBuilderNoFreqsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *CreateIndexBuilderNoFreqsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *CreateIndexBuilderNoFreqsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
