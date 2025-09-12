package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ConnTxPipelineMethod struct {
	source *v9src.Conn
}

func (h *ConnTxPipelineMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.TxPipeline()
	return data.NewAnyValue(ret0), nil
}

func (h *ConnTxPipelineMethod) GetName() string               { return "txPipeline" }
func (h *ConnTxPipelineMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ConnTxPipelineMethod) GetIsStatic() bool             { return true }
func (h *ConnTxPipelineMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ConnTxPipelineMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ConnTxPipelineMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
