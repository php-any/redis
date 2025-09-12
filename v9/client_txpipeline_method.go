package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ClientTxPipelineMethod struct {
	source *v9src.Client
}

func (h *ClientTxPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.TxPipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *ClientTxPipelineMethod) GetName() string               { return "txPipeline" }
func (h *ClientTxPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ClientTxPipelineMethod) GetIsStatic() bool             { return true }
func (h *ClientTxPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ClientTxPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ClientTxPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
