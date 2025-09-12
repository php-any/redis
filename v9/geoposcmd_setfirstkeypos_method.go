package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type GeoPosCmdSetFirstKeyPosMethod struct {
	source *v9src.GeoPosCmd
}

func (h *GeoPosCmdSetFirstKeyPosMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[int8](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.SetFirstKeyPos(param0)
	return nil, nil
}

func (h *GeoPosCmdSetFirstKeyPosMethod) GetName() string            { return "setFirstKeyPos" }
func (h *GeoPosCmdSetFirstKeyPosMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *GeoPosCmdSetFirstKeyPosMethod) GetIsStatic() bool          { return true }
func (h *GeoPosCmdSetFirstKeyPosMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *GeoPosCmdSetFirstKeyPosMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *GeoPosCmdSetFirstKeyPosMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
