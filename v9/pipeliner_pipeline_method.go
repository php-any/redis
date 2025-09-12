package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerPipelineMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Pipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *PipelinerPipelineMethod) GetName() string               { return "pipeline" }
func (h *PipelinerPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PipelinerPipelineMethod) GetIsStatic() bool             { return true }
func (h *PipelinerPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PipelinerPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PipelinerPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
