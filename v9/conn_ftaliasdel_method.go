package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnFTAliasDelMethod struct {
	source *v9src.Conn
}

func (h *ConnFTAliasDelMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.FTAliasDel(ctx.GoContext(), param1)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ConnFTAliasDelMethod) GetName() string            { return "fTAliasDel" }
func (h *ConnFTAliasDelMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnFTAliasDelMethod) GetIsStatic() bool          { return true }
func (h *ConnFTAliasDelMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnFTAliasDelMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnFTAliasDelMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
