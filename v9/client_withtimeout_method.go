package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ClientWithTimeoutMethod struct {
	source *v9src.Client
}

func (h *ClientWithTimeoutMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param0 := time.Duration(param0Temp)

	ret0 := h.source.WithTimeout(param0)
	return data.NewClassValue(NewClientClassFrom(ret0), ctx), nil
}

func (h *ClientWithTimeoutMethod) GetName() string            { return "withTimeout" }
func (h *ClientWithTimeoutMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientWithTimeoutMethod) GetIsStatic() bool          { return true }
func (h *ClientWithTimeoutMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ClientWithTimeoutMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ClientWithTimeoutMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
