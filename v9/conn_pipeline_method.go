package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnPipelineMethod struct {
	source *v9src.Conn
}

func (h *ConnPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Pipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *ConnPipelineMethod) GetName() string               { return "pipeline" }
func (h *ConnPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ConnPipelineMethod) GetIsStatic() bool             { return true }
func (h *ConnPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ConnPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ConnPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
