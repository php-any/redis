package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientPipelineMethod struct {
	source *v9src.Client
}

func (h *ClientPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Pipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientPipelineMethod) GetName() string               { return "pipeline" }
func (h *ClientPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientPipelineMethod) GetIsStatic() bool             { return true }
func (h *ClientPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
