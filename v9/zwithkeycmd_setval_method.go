package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdSetValMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdSetValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[*v9src.ZWithKey](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetVal(param0)
	return nil, nil
}

func (h *ZWithKeyCmdSetValMethod) GetName() string            { return "setVal" }
func (h *ZWithKeyCmdSetValMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ZWithKeyCmdSetValMethod) GetIsStatic() bool          { return true }
func (h *ZWithKeyCmdSetValMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *ZWithKeyCmdSetValMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *ZWithKeyCmdSetValMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
