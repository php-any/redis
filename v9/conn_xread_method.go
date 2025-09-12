package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnXReadMethod struct {
	source *v9src.Conn
}

func (h *ConnXReadMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[*v9src.XReadArgs](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.XRead(ctx.GoContext(), param1)
	return data.NewClassValue(NewXStreamSliceCmdClassFrom(ret0), ctx), nil
}

func (h *ConnXReadMethod) GetName() string            { return "xRead" }
func (h *ConnXReadMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnXReadMethod) GetIsStatic() bool          { return true }
func (h *ConnXReadMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnXReadMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnXReadMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
