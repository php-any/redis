package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientXAutoClaimJustIDMethod struct {
	source *v9src.Client
}

func (h *ClientXAutoClaimJustIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XAutoClaimArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XAutoClaimJustID(ctx.GoContext(), param1)
	return data.NewClassValue(NewXAutoClaimJustIDCmdClassFrom(ret0), ctx), nil
}

func (h *ClientXAutoClaimJustIDMethod) GetName() string            { return "xAutoClaimJustID" }
func (h *ClientXAutoClaimJustIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientXAutoClaimJustIDMethod) GetIsStatic() bool          { return true }
func (h *ClientXAutoClaimJustIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ClientXAutoClaimJustIDMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ClientXAutoClaimJustIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
