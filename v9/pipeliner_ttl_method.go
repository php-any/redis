package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTTLMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTTLMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TTL(ctx.GoContext(), param1)
	return data.NewClassValue(NewDurationCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTTLMethod) GetName() string            { return "tTL" }
func (h *PipelinerTTLMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTTLMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTTLMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerTTLMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerTTLMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
