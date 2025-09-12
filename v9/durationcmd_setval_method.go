package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type DurationCmdSetValMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0Temp, err := utils.ConvertFromIndex[int64](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param0 := time.Duration(param0Temp)

	h.source.SetVal(param0)
	return nil, nil
}

func (h *DurationCmdSetValMethod) GetName() string            { return "setVal" }
func (h *DurationCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *DurationCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *DurationCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *DurationCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *DurationCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
