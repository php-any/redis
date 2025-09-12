package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnPTTLMethod struct {
	source *v9src.Conn
}

func (h *ConnPTTLMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.PTTL(ctx.GoContext(), param1)
	return data.NewClassValue(NewDurationCmdClassFrom(ret0), ctx), nil
}

func (h *ConnPTTLMethod) GetName() string            { return "pTTL" }
func (h *ConnPTTLMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnPTTLMethod) GetIsStatic() bool          { return true }
func (h *ConnPTTLMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnPTTLMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnPTTLMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
