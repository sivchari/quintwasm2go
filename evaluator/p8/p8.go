package p8

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p7"
)

var _consts = [14]uintptr{1082220, 1082212, 1097796, 1097788, 1100252, 1136432, 1136424, 1049519, 1120432, 1108188, 1107140, 1107132, 1107508, 1107500}

func InitElemSeg_8_0(m *base.Module) {
	m.T0[110] = Fn866
	m.T0[295] = Fn705
}
