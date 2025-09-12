package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnXClaimJustIDMethod struct {
	source *v9src.Conn
}

func (h *ConnXClaimJustIDMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XClaimArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XClaimJustID(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnXClaimJustIDMethod) GetName() string            { return "xClaimJustID" }
func (h *ConnXClaimJustIDMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnXClaimJustIDMethod) GetIsStatic() bool          { return true }
func (h *ConnXClaimJustIDMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnXClaimJustIDMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnXClaimJustIDMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
