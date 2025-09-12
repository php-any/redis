package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTxPipelineMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTxPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.TxPipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *PipelinerTxPipelineMethod) GetName() string               { return "txPipeline" }
func (h *PipelinerTxPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PipelinerTxPipelineMethod) GetIsStatic() bool             { return true }
func (h *PipelinerTxPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PipelinerTxPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PipelinerTxPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
