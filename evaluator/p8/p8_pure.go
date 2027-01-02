package p8

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p7"
	"math"
	"unsafe"
)

func Fn534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c3, b, a8, a9, c4, c5, ba, c6, bb, f, c7, bc, c8, c9, da, db int32
	var J, dc, n, ai, bd, dd, be, aj, de, df, dg, dh, di, bf, dj, bg int32
	var bh, dk, dl, dm, dn, K, do, o, ak, bi, dp, bj, al, dq, dr, ds int32
	var dt, du, bk, dv, bl, bm, dw, dx, dy, dz, L, dA, p, am, bn, dB int32
	var bo, an, dC, dD, dE, dF, dG, bp, dH, bq, dI, dJ, br, dK, N, ao int32
	var bs, ap, O, dL, q, aq, bt, dM, bu, ar, dN, dO, dP, dQ, dR, dS int32
	var as, bv, bw, dT, bx, by, P, dU, dV, dW, dX, Q, dY, r, at, bz int32
	var dZ, bA, au, d0, d1, d2, d3, d4, d5, d6, R, d7, s, av, bB, d8 int32
	var bC, aw, d9, ea, eb, ec, ed, ax, ee, bD, bE, S, ef, eg, eh, ei int32
	var T, ej, t, ay, bF, ek, bG, az, el, em, en, eo, ep, eq, er, U int32
	var es, u, aA, bH, et, bI, aB, eu, ev, ew, ex, ey, aC, ez, bJ, bK int32
	var V, eA, eB, eC, eD, W, eE, v, aD, bL, eF, bM, aE, eG, eH, eI int32
	var eJ, eK, eL, eM, X, eN, w, aF, bN, eO, bO, aG, eP, eQ, eR, eS int32
	var eT, aH, eU, bP, bQ, eV, Y, aI, bR, aJ, Z, eW, x, aK, bS, eX int32
	var bT, aL, eY, eZ, e0, e1, e2, e3, aM, bU, e4, e5, bV, e6, aa, aN int32
	var bW, aO, ab, e7, y, aP, bX, e8, bY, aQ, e9, fa, fb, fc, fd, fe int32
	var aR, bZ, aS, ff, b0, fg, b1, fh, b2, g, fi, fj, b3, fk, b4, h int32
	var fl, l, aT, b5, fm, b6, b7, b8, fn, fo, fp, b9, A, B, C, ca int32
	var aU, cb, fq, c, cc, cd, fr, fs, ft, fu, fv, ce, cf, D, cg, aV int32
	var fw, ch, ci, fx, E, cj, ac, fy, ck, cl, fz, ad, ae, af, cm, aW int32
	var cn, fA, d, co, cp, fB, fC, fD, fE, fF, cq, cr, aX, fG, z, cs int32
	var fH, fI, fJ, fK, fL, ct, fM, cu, i, fN, cv, cw, fO, cx, j, fP int32
	var aY, fQ, cy, F, cz, fR, fS, cA, fT, cB, k, fU, aZ, fV, cC, G int32
	var fW, fX, a0, fY, H, fZ, cD, cE, f0, f1, a1, cF, cG, f2, I, f3 int32
	var cH, cI, f4, f5, ag, cJ, cK, cL, a2, a3, a4, f6, cM, cN, cO, f7 int32
	var e, cP, cQ, f8, f9, ga, gb, gc, cR, cS int32
	var gd, ge, cT, gf, gg, gh, gi, gj, gk, gl, gm, gn, cU, gp, gq, a5 int64
	var cV, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, ah, gE int64
	var a6, cW, gF, gG, a7, cX, gH, gI, gJ, cY, gK, gL, cZ, gM, gN, gO int64
	var gP, gQ, c0, gR, gS, c1, gT, gU, gV, gW, c2, gX, gY, gZ int64
	var g0 float32
	var g1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c8, da, dk, dm, dw, dy, dI, dU, dW, d5, ef, eh, eq, eA, eC, eL
	_ = e4
	c3 = m.G0
	b = c3 - 160
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 < 0 {
		goto n
	}
	a9 = 21
o:
	switch a9 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	case 16:
		goto E
	case 17:
		goto F
	case 18:
		goto G
	case 19:
		goto H
	case 20:
		goto I
	case 21:
		goto J
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(b)+137)) = uint8(c4)
	ba = b + 136
	c6 = m.G0
	bb = 48
	f = c6 - bb
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 159
	gd = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ge
	cT = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cT)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cT)%64) | base.I64_extend_i32_u(f+16)
	c7 = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c7
a:
	m.G0 = b + 160
	return
c:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn238(m, b+136, a2, a4, 10)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cN != -1 {
		goto K
	}
	cO = cM & 1
	f7 = m.G0
	e = f7 - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e + 16
	if cO != 0 {
		goto L
	}
	cP = 1081800
M:
	if cO != 0 {
		goto N
	}
	cQ = 38
O:
	f8 = Fn117(m, e+28, cP, cQ)
	a = m.M
	if f8 == 0 {
		goto P
	}
	Fn131(m, 1098632, 55, e+47, 1091996, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = D
	a3 = cL
	a4 = aV
	goto c
J:
	f2 = m.G0
	I = f2 - 32
	m.G0 = I
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = 11
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(f4)
	f5 = Fn1556(m, I+8, I+31, 1088100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f5
	if cH == 0 {
		goto Q
	}
	ag = cI
	cJ = cH
R:
	Fn324(m, ag)
	a = m.M
	Fn324(m, ag+16)
	a = m.M
	cK = cJ + -1
	if cK != 0 {
		ag = ag + 32
		cJ = cK
		goto R
	}
Q:
	if f3 == 0 {
		goto S
	}
	Fn1867(m, cI)
	a = m.M
S:
	m.G0 = I + 32
	goto a
I:
	a0 = l1 + 4
	fY = m.G0
	H = fY - 32
	m.G0 = H
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	cD = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	f0 = 10
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(f0)
	f1 = Fn1556(m, H+8, H+31, 1088100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f1
	if cD == 0 {
		goto T
	}
	a1 = cE
	cF = cD
U:
	Fn324(m, a1)
	a = m.M
	cG = cF + -1
	if cG != 0 {
		a1 = a1 + 16
		cF = cG
		goto U
	}
T:
	if fZ == 0 {
		goto V
	}
	Fn1867(m, cE)
	a = m.M
V:
	m.G0 = H + 32
	goto a
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gX = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gY
	fV = m.G0
	cC = 32
	G = fV - cC
	m.G0 = G
	fW = 9
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(fW)
	fX = Fn1556(m, G+8, G+31, 1088100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fX
	Fn324(m, b+136)
	a = m.M
	m.G0 = G + cC
	Fn1868(m, aZ)
	a = m.M
	goto a
G:
	fS = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(fS)
	cA = b + 136
	fT = m.G0
	cB = 48
	k = fT - cB
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 159
	gV = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gW
	c2 = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(c2)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(c2)%64) | base.I64_extend_i32_u(k+16)
	fU = Fn1553(m, 1049437, k+32)
	a = m.M
	m.G0 = k + cB
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fU
	goto a
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gU
	fQ = m.G0
	cy = 32
	F = fQ - cy
	m.G0 = F
	cz = 8
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(cz)
	fR = Fn1556(m, F+cz, F+31, 1088100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fR
	Fn324(m, b+136)
	a = m.M
	m.G0 = F + cy
	Fn1868(m, aY)
	a = m.M
	goto a
E:
	cv = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(cv)
	cw = b + 136
	fO = m.G0
	cx = 48
	j = fO - cx
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 159
	gR = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gS
	c1 = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(c1)%64) | base.I64_extend_i32_u(j+cv)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(c1)%64) | base.I64_extend_i32_u(j+16)
	fP = Fn1553(m, 1049437, j+32)
	a = m.M
	m.G0 = j + cx
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fP
	goto a
D:
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	fL = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(fL)
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = gO
	ct = b + 136
	fM = m.G0
	cu = 48
	i = fM - cu
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 159
	gP = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gQ
	c0 = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(c0)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(c0)%64) | base.I64_extend_i32_u(i+16)
	fN = Fn1553(m, 1049437, i+32)
	a = m.M
	m.G0 = i + cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fN
	goto a
C:
	aX = l1 + 4
	fG = m.G0
	z = fG - 32
	m.G0 = z
	cs = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fH
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cs
	fI = 6
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fI)
	fJ = Fn1556(m, z+8, z+31, 1088100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fK == 0 {
		goto W
	}
	Fn1867(m, cs)
	a = m.M
W:
	m.G0 = z + 32
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 0 {
		goto X
	}
	ad = 0
	ae = E
	af = cj
d:
	Fn238(m, b+136, ae, ad, 10)
	a = m.M
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != -1 {
		goto Y
	}
	cn = cm & 1
	fA = m.G0
	d = fA - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	if cn != 0 {
		goto Z
	}
	co = 1081800
aa:
	if cn != 0 {
		goto ab
	}
	cp = 38
ac:
	fB = Fn117(m, d+28, co, cp)
	a = m.M
	if fB == 0 {
		goto ad
	}
	Fn131(m, 1098632, 55, d+47, 1091996, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = 2
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV != 0 {
		goto ae
	}
	a2 = D
	a3 = cg
	a4 = 0
	goto c
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if uint32(l) < 128 {
		goto af
	}
	aT = l&63 | -128
	b5 = int32(uint32(l) >> 6)
	if 2047 < uint32(l) {
		goto ag
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(aT)
	fm = b5 | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fm)
	b6 = 2
	A = b + 132
	B = b6
	C = b6
b:
	Fn238(m, b+136, A, B, 10)
	a = m.M
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU != -1 {
		goto ah
	}
	cb = ca & 1
	fq = m.G0
	c = fq - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	if cb != 0 {
		goto ai
	}
	cc = 1081800
aj:
	if cb != 0 {
		goto ak
	}
	cd = 38
al:
	fr = Fn117(m, c+28, cc, cd)
	a = m.M
	if fr == 0 {
		goto am
	}
	Fn131(m, 1098632, 55, c+47, 1091996, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	g1 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	fj = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(fj)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = g1
	b3 = b + 136
	fk = m.G0
	b4 = 48
	h = fk - b4
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 159
	gK = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gL
	cZ = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cZ)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cZ)%64) | base.I64_extend_i32_u(h+16)
	fl = Fn1553(m, 1049437, h+32)
	a = m.M
	m.G0 = h + b4
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fl
	goto a
x:
	g0 = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	fg = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(fg)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_promote_f32(g0)
	b1 = b + 136
	fh = m.G0
	b2 = 48
	g = fh - b2
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1088100
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 159
	gI = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gJ
	cY = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cY)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cY)%64) | base.I64_extend_i32_u(g+16)
	fi = Fn1553(m, 1049437, g+32)
	a = m.M
	m.G0 = g + b2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fi
	goto a
w:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < ah {
		goto an
	}
	bQ = 0
	eV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eV
	gE = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gE
	Y = 1
	aI = bQ
	a6 = 0 - ah
	bR = 4
	aJ = bQ
ao:
	if Y+-1 != aJ {
		aM = bR
		bU = aJ
		goto g
	}
	Z = b + 120
	eW = m.G0
	x = eW - 16
	m.G0 = x
	aK = 4
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bT = bS << 1
	if uint32(aK) < uint32(bT) {
		goto ap
	}
	aL = aK
aq:
	Fn202(m, x+aK, bS, eX, aL)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eY != 1 {
		goto ar
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, eZ, e0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bK = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V < bK {
		goto as
	}
	if V != 0 {
		goto at
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eB
	gA = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gA
	aH = 1
h:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eU
	gD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gD
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bP)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bP)
	goto a
u:
	bE = 0
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if S < bE {
		goto au
	}
	if S != 0 {
		goto av
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eg
	gw = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gw
	aC = 1
i:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ez
	gz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gz
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bJ)
	goto a
t:
	by = 0
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if P < by {
		goto aw
	}
	if P != 0 {
		goto ax
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dV
	gs = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gs
	ax = 1
j:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ee
	gv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bD)
	goto a
s:
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cU != 0 {
		goto ay
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	gp = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gp
	bw = 1
az:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dT
	gr = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gr
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bx)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bx)
	goto a
r:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bm != 0 {
		goto aA
	}
	dw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	gl = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	bp = 1
aB:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dH
	gn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gn
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bq)
	goto a
q:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bh != 0 {
		goto aC
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	gi = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gi
	bk = 1
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv
	gk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gk
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bl)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bl)
	goto a
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bc != 0 {
		goto aE
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	gf = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gf
	bf = 1
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dj
	gh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bg)
	goto a
n:
	a9 = a8 ^ -2147483648
	goto o
aE:
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	gg = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	J = b + 8
	dc = m.G0
	n = dc - 16
	m.G0 = n
	ai = 4
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	dd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	be = bd << 1
	if uint32(ai) < uint32(be) {
		goto aG
	}
	aj = ai
aH:
	Fn202(m, n+ai, bd, dd, aj)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if de != 1 {
		goto aI
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, df, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	bf = 2
	goto aF
aG:
	aj = be
	goto aH
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dh
	m.G0 = n + 16
	goto aJ
aC:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn
	gj = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gj
	K = b + 24
	do = m.G0
	o = do - 16
	m.G0 = o
	ak = 4
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bj = bi << 1
	if uint32(ak) < uint32(bj) {
		goto aK
	}
	al = ak
aL:
	Fn202(m, o+ak, bi, dp, al)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dq != 1 {
		goto aM
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, dr, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	du = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(du))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	bk = 2
	goto aD
aK:
	al = bj
	goto aL
aM:
	dt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dt
	m.G0 = o + 16
	goto aN
aA:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	gm = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gm
	L = b + 40
	dA = m.G0
	p = dA - 16
	m.G0 = p
	am = 4
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	dB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bo = bn << 1
	if uint32(am) < uint32(bo) {
		goto aO
	}
	an = am
aP:
	Fn202(m, p+am, bn, dB, an)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dC != 1 {
		goto aQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, dD, dE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	bp = 2
	goto aB
aO:
	an = bo
	goto aP
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = an
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dF
	m.G0 = p + 16
	goto aR
ay:
	br = 0
	dK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dK
	gq = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gq
	N = 1
	ao = br
	a5 = cU
	bs = 4
	ap = br
aS:
	if N+-1 != ap {
		as = bs
		bv = ap
		goto k
	}
	O = b + 56
	dL = m.G0
	q = dL - 16
	m.G0 = q
	aq = 4
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	dM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bu = bt << 1
	if uint32(aq) < uint32(bu) {
		goto aT
	}
	ar = aq
aU:
	Fn202(m, q+aq, bt, dM, ar)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN != 1 {
		goto aV
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, dO, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bw = 2
	goto az
k:
	*(*int32)(unsafe.Add(a, uint32(as+ao))) = base.I32_wrap_i64(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	cV = int64(uint64(a5) >> 32)
	if cV != 0 {
		N = N + 1
		ao = ao + 4
		a5 = cV
		bs = as
		ap = bv
		goto aS
	}
	goto aW
aX:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as = dR
	bv = dS
	goto k
aT:
	ar = bu
	goto aU
aV:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dQ
	m.G0 = q + 16
	goto aX
aw:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d6
	gu = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gu
	R = b + 72
	d7 = m.G0
	s = d7 - 16
	m.G0 = s
	av = 4
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bC = bB << 1
	if uint32(av) < uint32(bC) {
		goto aY
	}
	aw = av
aZ:
	Fn202(m, s+av, bB, d8, aw)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d9 != 1 {
		goto a0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, ea, eb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dX
	gt = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gt
	Q = b + 72
	dY = m.G0
	r = dY - 16
	m.G0 = r
	at = 4
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bA = bz << 1
	if uint32(at) < uint32(bA) {
		goto a1
	}
	au = at
a2:
	Fn202(m, r+at, bz, dZ, au)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if d0 != 1 {
		goto a3
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(d4))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	ax = 2
	goto j
a1:
	au = bA
	goto a2
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d3
	m.G0 = r + 16
	goto a4
a5:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0 - P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	ax = by
	goto j
aY:
	aw = bC
	goto aZ
a0:
	ec = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ec
	m.G0 = s + 16
	goto a5
au:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	gy = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gy
	U = b + 88
	es = m.G0
	u = es - 16
	m.G0 = u
	aA = 4
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	et = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bI = bH << 1
	if uint32(aA) < uint32(bI) {
		goto a6
	}
	aB = aA
a7:
	Fn202(m, u+aA, bH, et, aB)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eu != 1 {
		goto a8
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, ev, ew)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	gx = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gx
	T = b + 88
	ej = m.G0
	t = ej - 16
	m.G0 = t
	ay = 4
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = bF << 1
	if uint32(ay) < uint32(bG) {
		goto a9
	}
	az = ay
ba:
	Fn202(m, t+ay, bF, ek, az)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if el != 1 {
		goto bb
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	en = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ep))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	aC = 2
	goto i
a9:
	az = bG
	goto ba
bb:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eo
	m.G0 = t + 16
	goto bc
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0 - S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	aC = bE
	goto i
a6:
	aB = bI
	goto a7
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ex
	m.G0 = u + 16
	goto bd
as:
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eM
	gC = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	X = b + 104
	eN = m.G0
	w = eN - 16
	m.G0 = w
	aF = 4
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	eO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bO = bN << 1
	if uint32(aF) < uint32(bO) {
		goto be
	}
	aG = aF
bf:
	Fn202(m, w+aF, bN, eO, aG)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if eP != 1 {
		goto bg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, eQ, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eD
	gB = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gB
	W = b + 104
	eE = m.G0
	v = eE - 16
	m.G0 = v
	aD = 4
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bM = bL << 1
	if uint32(aD) < uint32(bM) {
		goto bh
	}
	aE = aD
bi:
	Fn202(m, v+aD, bL, eF, aE)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eG != 1 {
		goto bj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, eH, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eK))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	aH = 2
	goto h
bh:
	aE = bM
	goto bi
bj:
	eJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eJ
	m.G0 = v + 16
	goto bk
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0 - V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	aH = bK
	goto h
be:
	aG = bO
	goto bf
bg:
	eS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eS
	m.G0 = w + 16
	goto bl
e:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ff
	gH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gH
	b0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(b0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b0)
	goto a
an:
	if ah != 0 {
		goto bm
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e5
	gF = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gF
	aS = 1
	goto e
bn:
	aS = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(aM+aI))) = base.I32_wrap_i64(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	cW = int64(uint64(a6) >> 32)
	if cW != 0 {
		Y = Y + 1
		aI = aI + 4
		a6 = cW
		bR = aM
		aJ = bU
		goto ao
	}
	goto bn
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = e2
	bU = e3
	goto g
ap:
	aL = bT
	goto aq
ar:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e1
	m.G0 = x + 16
	goto bo
bm:
	bV = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e6
	gG = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gG
	aa = 1
	aN = bV
	a7 = ah
	bW = 4
	aO = bV
bp:
	if aa+-1 != aO {
		aR = bW
		bZ = aO
		goto l
	}
	ab = b + 120
	e7 = m.G0
	y = e7 - 16
	m.G0 = y
	aP = 4
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bY = bX << 1
	if uint32(aP) < uint32(bY) {
		goto bq
	}
	aQ = aP
br:
	Fn202(m, y+aP, bX, e8, aQ)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if e9 != 1 {
		goto bs
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, fa, fb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aS = 2
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(aR+aN))) = base.I32_wrap_i64(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	cX = int64(uint64(a7) >> 32)
	if base.B2i32(cX == 0) == 0 {
		aa = aa + 1
		aN = aN + 4
		a7 = cX
		bW = aR
		aO = bZ
		goto bp
	}
	goto bt
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aR = fd
	bZ = fe
	goto l
bq:
	aQ = bY
	goto br
bs:
	fc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = fc
	m.G0 = y + 16
	goto bu
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(l)
	if l == 45 {
		goto bv
	}
	A = b + 132
	B = 1
	C = 2
	goto b
ag:
	b7 = int32(uint32(l) >> 12)
	b8 = b5&63 | -128
	if !(65535 < uint32(l)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(aT)
		*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(b8)
		fn = b7 | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fn)
		A = b + 132
		B = 3
		C = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(b8)
	fo = b7&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(fo)
	fp = int32(uint32(l)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(fp)
	A = b + 132
	B = 4
	C = 2
	goto b
bv:
	b9 = 0
	A = b + 132 | 1
	B = b9
	C = b9
	goto b
ah:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(fu)
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+141)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(fv)
	ce = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce != 0 {
		goto bw
	}
	cf = 1
bx:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	goto a
am:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fs
	gM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = gM
	ft = Fn1554(m, c)
	a = m.M
	m.G0 = c + 48
	goto by
ai:
	cc = 1081838
	goto aj
ak:
	cd = 29
	goto al
bw:
	cf = C
	goto bx
ae:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if fw != 45 {
		cL = cg
		goto f
	}
	ch = D + 1
	ci = aV + -1
	if ci == 0 {
		goto bz
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if fx == 43 {
		cL = 0
		goto f
	}
bz:
	a2 = ch
	a3 = 0
	a4 = ci
	goto c
X:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if fy != 45 {
		ad = ac
		ae = E
		af = cj
		goto d
	}
	ck = E + 1
	cl = ac + -1
	if cl == 0 {
		goto bA
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fz == 43 {
		ad = ac
		ae = E
		af = 0
		goto d
	}
bA:
	ad = cl
	ae = ck
	af = 0
	goto d
Y:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(fE)
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+141)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(fF)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cq != 0 {
		goto bB
	}
	cr = 1
bC:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	goto a
ad:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fC
	gN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gN
	fD = Fn1554(m, d)
	a = m.M
	m.G0 = d + 48
	goto bD
Z:
	co = 1081838
	goto aa
ab:
	cp = 29
	goto ac
bB:
	cr = af
	goto bC
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cN
	if f6 == 0 {
		goto a
	}
	Fn1868(m, D)
	a = m.M
	goto a
K:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+143)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(gb)
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+141)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(gc)
	cR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cR != 0 {
		goto bE
	}
	cS = 1
bF:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cM)
	goto m
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ga
	goto m
P:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f9
	gZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gZ
	ga = Fn1554(m, e)
	a = m.M
	m.G0 = e + 48
	goto bG
L:
	cP = 1081838
	goto M
N:
	cQ = 29
	goto O
bE:
	cS = a3
	goto bF
}
func Fn543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, s, Q, b, R, t, i, f, u, S, T, v, w, U, g, V int32
	var d, j, x, W, y, k, X, Y, Z, aa, ab, l, n, o, ac, z int32
	var ad, ae, p, A, B, c, C, q, D, E, F, G, h, H, af, ag int32
	var ah, ai, I, J, K, L, r, N, aj, e, O, ak int32
	var al, am int64
	P = l2
	s = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	Fn438(m, b+32, b+12)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if R != 0 {
		z = s
		goto d
	}
	t = 8
	i = t
	f = 0
	u = t
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if S != 1 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn545(m, b+32, T)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == -1 {
		p = f
		A = v
		goto e
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+40))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != U {
		l = u
		goto f
	}
	g = b + 20
	V = m.G0
	d = V - 16
	m.G0 = d
	j = 4
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = x << 1
	if uint32(j) < uint32(y) {
		goto i
	}
	k = j
j:
	Fn433(m, d+j, x, W, k, 8, 16)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto l
	}
	c = B
	C = p
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 0 {
		goto n
	}
	D = 21
o:
	switch D {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto p
	case 14:
		goto q
	case 17, 19:
		goto r
	case 20:
		goto s
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto t
	}
	G = F
	h = E
u:
	Fn324(m, h)
	a = m.M
	Fn324(m, h+16)
	a = m.M
	H = G + -1
	if H != 0 {
		G = H
		h = h + 32
		goto u
	}
t:
	if q == 0 {
		goto a
	}
	e = E
b:
	Fn1867(m, e)
	a = m.M
a:
	O = C + -1
	if O != 0 {
		c = c + 16
		C = O
		goto m
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ak == 0 {
		goto c
	}
	Fn1868(m, B)
	a = m.M
	goto c
h:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	am = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto c
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = z
	A = ad
	goto e
v:
	z = o
	goto d
f:
	n = l + i
	*(*int64)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n+-4))) = v
	*(*int32)(unsafe.Add(a, uint32(n+-8))) = w
	o = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	Fn438(m, b+32, b+12)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ac == 0 {
		i = i + 16
		f = o
		u = l
		goto g
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = ab
	goto f
i:
	k = y
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
	m.G0 = d + 16
	goto w
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 0 {
		goto x
	}
	L = K
	r = J
y:
	Fn324(m, r)
	a = m.M
	N = L + -1
	if N != 0 {
		L = N
		r = r + 16
		goto y
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj == 0 {
		goto a
	}
	e = J
	goto b
r:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn324(m, I)
	a = m.M
	e = I
	goto b
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = ai
	goto b
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = ag
	goto b
n:
	D = q ^ -2147483648
	goto o
}
func Fn545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bB, dL, dM, dN, dO, dP, dQ, bC, dR, dS, aG, dT, dU, aH, dV, dW int64
	var bD, dX, bE, aI, B, dY, dZ, d0 int64
	var d1, b, j, aJ, c, am, e, p, aK, bF, bG, bH, bI, bJ, d2, d3 int32
	var E, d4, W, aL, d5, X, aM, d6, aN, d7, aO, bK, d8, d9, F, ea int32
	var Y, aP, eb, Z, aQ, ec, aR, ed, aS, bL, ee, ef, G, eg, aa, aT int32
	var eh, C, aU, ei, an, ej, ek, aV, bM, el, em, H, en, bN, aW, bO int32
	var eo, ep, I, eq, bP, ao, bQ, er, es, J, et, bR, eu, ev, ew, aX int32
	var bS, l, bT, bU, bV, bW, ex, ab, ey, ez, bX, eA, ap, aY, aZ, a0 int32
	var aq, eB, bY, ac, eC, bZ, eD, d, eE, b0, a1, ar, b1, eF, eG, b2 int32
	var b3, eH, eI, a2, a3, a4, eJ, b4, eK, eL, a5, b5, b6, a6, b7, b8 int32
	var eM, eN, eO, h, b9, eP, eQ, eR, a7, a8, eS, q, a9, ca, cb, cc int32
	var cd, as, ce, eT, eU, eV, eW, cf, cg, ch, ci, ba, cj, eX, ad, ck int32
	var cl, eY, eZ, e0, cm, e1, e2, cn, e3, co, e4, K, bb, bc, e5, r int32
	var e6, bd, cp, v, cq, cr, cs, be, bf, at, bg, bh, au, e7, n, bi int32
	var bj, w, ae, e8, bk, ct, cu, cv, e9, fa, fb, cw, cx, fc, fd, fe int32
	var av, ff, fg, cy, s, bl, cz, cA, cB, cC, aw, cD, fh, fi, fj, fk int32
	var cE, cF, cG, cH, bm, cI, fl, af, fm, fn, ax, fo, D, bn, cJ, fp int32
	var cK, bo, fq, fr, fs, ft, fu, bp, ag, bq, fv, cL, fw, cM, cN, cO int32
	var fx, fy, x, fz, fA, ah, fB, fC, fD, fE, fF, fG, fH, cP, fI, fJ int32
	var fK, fL, cQ, br, fM, ay, bs, cR, cS, i, bt, cT, cU, cV, cW, az int32
	var cX, fN, fO, fP, fQ, cY, cZ, c0, c1, bu, c2, fR, ai, t, bv, c3 int32
	var c4, c5, c6, aA, c7, fS, fT, fU, fV, c8, c9, da, db, bw, dc, fW int32
	var aj, dd, fX, L, aB, fY, fZ, f0, f, aC, bx, o, N, de, by, df int32
	var dg, dh, f1, f2, f3, di, dj, f4, f5, f6, dk, dl, f7, f8, f9, g int32
	var aD, ga, u, bz, dm, dn, do, dp, aE, dq, gb, gc, gd, ge, dr, ds int32
	var dt, du, bA, dv, gf, ak, dw, dx, gg, gh, gi, dy, gj, dz, dA, dB int32
	var gk, gl, O, gm, dC, dD, dE, gn, gp, P, gq, z, y, A, k, gr int32
	var al, gs, gt, gu, gv, gw, gx, gy, dF, aF, dG, gz, gA, Q, gB, dH int32
	var dI, dJ, dK, R, S, T, U, V int32
	bB = 0
	d1 = m.G0
	b = d1 - 160
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) <= uint32(aJ) {
		bG = aJ
		goto x
	}
	am = 0 - c
	e = aJ + 5
P:
	p = j + e
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p+-5))))
	switch aK + -9 {
	case 0, 1, 4, 23:
		goto Q
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto R
	case 25:
		goto S
	case 36:
		goto T
	default:
	}
	switch aK + -91 {
	case 0:
		goto U
	default:
	case 11:
		goto V
	case 19:
		goto W
	case 25:
		goto X
	case 32:
		goto Y
	}
R:
	if uint32((aK+-48)&255) < 10 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	cM = e + -4
	if uint32(c) < uint32(cM) {
		goto aa
	}
	cN = cM
ab:
	Fn1543(m, b, j, c, cN)
	a = m.M
	cO = b + 80
	fx = *(*int32)(unsafe.Add(a, uint32(b)))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn1864(m, 20)
	a = m.M
	if x != 0 {
		goto ac
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 160
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U&255 | V
	goto a
y:
	dK = 0
	R = j
	S = dI
	T = dJ
	U = dK
	V = dK
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dH
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9
	Fn1543(m, b+56, j, c, aF)
	a = m.M
	dG = b + 80
	gz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = Fn1864(m, 20)
	a = m.M
	if Q != 0 {
		goto ad
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if y == -1 {
		goto ae
	}
	R = z
	S = y
	T = A
	U = k
	V = k & -256
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24
	dC = e + -4
	if uint32(c) < uint32(dC) {
		goto ah
	}
	dD = dC
ai:
	Fn1543(m, b+64, j, c, dD)
	a = m.M
	dE = b + 80
	gn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = Fn1864(m, 20)
	a = m.M
	if P != 0 {
		goto aj
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24
	dz = e + -4
	if uint32(c) < uint32(dz) {
		goto al
	}
	dA = dz
am:
	Fn1543(m, b+72, j, c, dA)
	a = m.M
	dB = b + 80
	gk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = Fn1864(m, 20)
	a = m.M
	if O != 0 {
		goto an
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	fZ = fY + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(fZ)
	f0 = m.G0
	f = f0 - 48
	m.G0 = f
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(o) <= uint32(bx) {
		df = bx
		goto B
	}
	N = bx
ao:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aC+N))))
	switch de + -9 {
	case 0, 1, 4, 23:
		goto ap
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aq
	case 35:
		goto ar
	default:
	}
	if de == 125 {
		goto as
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 22
	di = N + 1
	if uint32(o) < uint32(di) {
		goto at
	}
	dj = di
au:
	Fn1543(m, f+8, aC, o, dj)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f6 = Fn1544(m, f+36, f4, f5)
	a = m.M
	g = f6
r:
	m.G0 = f + 48
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aD = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	if aB == aD {
		goto av
	}
	if g != 0 {
		goto aw
	}
	z = base.I32_wrap_i64(int64(uint64(B) >> 32))
	y = aB
	A = base.I32_wrap_i64(B)
	k = L
	goto b
s:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto ax
	}
	cS = ay
	i = cR
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt < 0 {
		goto az
	}
	cT = 21
aA:
	switch cT {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
	case 12:
		goto aB
	case 14:
		goto aC
	case 17, 19:
		goto aD
	case 20:
		goto aE
	default:
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cV == 0 {
		goto aF
	}
	cW = cV
	az = cU
aG:
	Fn324(m, az)
	a = m.M
	Fn324(m, az+16)
	a = m.M
	cX = cW + -1
	if cX != 0 {
		cW = cX
		az = az + 32
		goto aG
	}
aF:
	if bt == 0 {
		goto d
	}
	ai = cU
j:
	Fn1867(m, ai)
	a = m.M
d:
	t = i + 16
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if bv < 0 {
		goto aH
	}
	c3 = 21
aI:
	switch c3 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto aJ
	case 14:
		goto aK
	case 17, 19:
		goto aL
	case 20:
		goto aM
	default:
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c5 == 0 {
		goto aN
	}
	c6 = c5
	aA = c4
aO:
	Fn324(m, aA)
	a = m.M
	Fn324(m, aA+16)
	a = m.M
	c7 = c6 + -1
	if c7 != 0 {
		c6 = c7
		aA = aA + 32
		goto aO
	}
aN:
	if bv == 0 {
		goto e
	}
	aj = c4
k:
	Fn1867(m, aj)
	a = m.M
e:
	dd = cS + -1
	if dd != 0 {
		cS = dd
		i = i + 32
		goto ay
	}
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fX != 0 {
		Fn1868(m, cR)
		a = m.M
	}
	L = bs
	aB = -1
	B = aI
	goto A
aP:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
C:
	if br == 0 {
		goto aQ
	}
	Fn34(m, br, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn541(m, b+80, l1, 1)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if bE == -1 {
		goto aP
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bE)<<2)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cQ = 0
	R = fK
	S = fJ
	T = fL
	U = cQ
	V = cQ
	goto c
aR:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Y:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	cn = e2 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(cn)
	if cn&255 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + -4
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	Fn439(m, b+80, b+108)
	a = m.M
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if e4 != 0 {
		cL = co
		bD = bB
		goto D
	}
	K = 0
	bb = 16
	aG = bB
	bc = 8
aS:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if e5 != 1 {
		goto aT
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e6 + 1
	Fn1574(m, b+80, r+12, r)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cp == 2 {
		goto aU
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cp != 1 {
		goto aV
	}
	cq = 0
	if v < cq {
		bf = cq
		goto E
	}
	cr = -2147483636
	if v != 0 {
		goto aW
	}
	cs = 0
	at = cr
	bg = 1
	bh = cs
	au = cs
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = at
	e7 = m.G0
	n = e7 - 32
	m.G0 = n
	bi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	w = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if uint32(w) <= uint32(bj) {
		ct = bj
		goto G
	}
	ae = bj
aX:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+ae))))
	switch e8 + -9 {
	case 0, 1, 4, 23:
		goto aY
	default:
	case 49:
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 6
	cw = ae + 1
	if uint32(w) < uint32(cw) {
		goto a0
	}
	cx = cw
a1:
	Fn1543(m, n, bi, w, cx)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fe = Fn1544(m, n+20, fc, fd)
	a = m.M
	av = fe
H:
	m.G0 = n + 32
	if av != 0 {
		cy = av
		goto a2
	}
	Fn545(m, b+80, r)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ff != -1 {
		goto a3
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cy = fg
a2:
	s = b + 144
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl < 0 {
		goto a4
	}
	cz = 21
a5:
	switch cz {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto a6
	case 14:
		goto a7
	case 17, 19:
		goto a8
	case 20:
		goto a9
	default:
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cB == 0 {
		goto ba
	}
	cC = cB
	aw = cA
bb:
	Fn324(m, aw)
	a = m.M
	Fn324(m, aw+16)
	a = m.M
	cD = cC + -1
	if cD != 0 {
		cC = cD
		aw = aw + 32
		goto bb
	}
ba:
	if bl == 0 {
		goto f
	}
	af = cA
l:
	Fn1867(m, af)
	a = m.M
f:
	ay = K
	bs = cy
	aI = aG
	goto s
U:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bY = eB + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(bY)
	if bY&255 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + -4
	ac = b + 80
	eC = 1
	bZ = 0
	eD = m.G0
	d = eD - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	Fn438(m, d+32, d+12)
	a = m.M
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if eE != 0 {
		b4 = bZ
		goto bc
	}
	b0 = 8
	a1 = b0
	ar = 0
	b1 = b0
bd:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	if eF != 1 {
		goto be
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn545(m, d+32, eG)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if b3 == -1 {
		a5 = ar
		b5 = b2
		goto bf
	}
	dR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	eH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ar != eH {
		a2 = b1
		goto bg
	}
	Fn632(m, d+20)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = eI
bg:
	a3 = a2 + a1
	*(*int64)(unsafe.Add(a, uint32(a3))) = dR
	*(*int32)(unsafe.Add(a, uint32(a3+-4))) = b2
	*(*int32)(unsafe.Add(a, uint32(a3+-8))) = b3
	a4 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a4
	Fn438(m, d+32, d+12)
	a = m.M
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if eJ == 0 {
		a1 = a1 + 16
		ar = a4
		b1 = a2
		goto bd
	}
	b4 = a4
bc:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = b4
	b5 = eK
bf:
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 == 0 {
		goto bh
	}
	a6 = b6
	b7 = a5
bi:
	Fn324(m, a6)
	a = m.M
	b8 = b7 + -1
	if b8 != 0 {
		a6 = a6 + 16
		b7 = b8
		goto bi
	}
bh:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eM == 0 {
		goto I
	}
	Fn1867(m, b6)
	a = m.M
I:
	m.G0 = d + 48
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	eO = eN + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(eO)
	h = Fn547(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b9 == -1 {
		goto bj
	}
	if h != 0 {
		goto bk
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	z = eP
	y = b9
	A = eQ
	k = eR
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + -4
	Fn1574(m, b+80, l1+12, l1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bS == 2 {
		goto af
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bS != 1 {
		goto bl
	}
	bT = 0
	if l < bT {
		br = bT
		goto C
	}
	bU = -2147483636
	if l != 0 {
		goto bm
	}
	bV = 0
	aY = bV
	aZ = bU
	a0 = 1
	aq = bV
J:
	R = aY
	S = aZ
	T = a0
	U = aq
	V = aq & -256
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + -4
	bR = 0
	Fn541(m, b+80, l1, bR)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if bC == -1 {
		goto aR
	}
	eu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bC)<<2)+uint32(_consts[4])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = ev
	S = eu
	T = ew
	U = 0
	V = bR
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	Fn1543(m, b+48, j, c, ao)
	a = m.M
	bQ = b + 80
	er = *(*int32)(unsafe.Add(a, uint32(b)+48))
	es = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto bn
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bP
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	Fn1543(m, b+32, j, c, aW)
	a = m.M
	bO = b + 80
	eo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto bo
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	Fn1543(m, b+16, j, c, aV)
	a = m.M
	bM = b + 80
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = Fn1864(m, 20)
	a = m.M
	if H != 0 {
		goto bp
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aa = e + -4
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aa
	if uint32(c) <= uint32(aa) {
		ao = aa
		goto m
	}
	aT = e + -3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(p+-4))))
	if eh == 97 {
		goto bq
	}
	aF = aT
	goto i
X:
	Y = e + -4
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Y
	if uint32(c) <= uint32(Y) {
		aW = Y
		goto t
	}
	aP = e + -3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aP
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(p+-4))))
	if eb != 114 {
		aS = aP
		goto v
	}
	if uint32(c) < uint32(Y) {
		goto br
	}
	Z = c
bs:
	if aP == Z {
		aW = Z
		goto t
	}
	aQ = e + -2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(p+-3))))
	if ec != 117 {
		aS = aQ
		goto v
	}
	if aQ == Z {
		aW = Z
		goto t
	}
	aR = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aR
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(p+-2))))
	if ed != 101 {
		aS = aR
		goto v
	}
	R = j
	S = -2147483648
	T = aR
	U = 1
	V = 0
	goto c
W:
	W = e + -4
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = W
	if uint32(c) <= uint32(W) {
		aV = W
		goto u
	}
	aL = e + -3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+-4))))
	if d5 != 117 {
		aO = aL
		goto w
	}
	if uint32(c) < uint32(W) {
		goto bt
	}
	X = c
bu:
	if aL == X {
		aV = X
		goto u
	}
	aM = e + -2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aM
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+-3))))
	if d6 != 108 {
		aO = aM
		goto w
	}
	if aM == X {
		aV = X
		goto u
	}
	aN = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aN
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+-2))))
	if d7 != 108 {
		aO = aN
		goto w
	}
	dI = -2147483630
	dJ = aN
	goto y
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	bH = bG + 1
	if uint32(c) < uint32(bH) {
		goto bv
	}
	bI = bH
bw:
	Fn1543(m, b+8, j, c, bI)
	a = m.M
	bJ = b + 80
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto bx
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bG = c
	goto x
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + -4
	bF = e + 1
	if am+bF != 5 {
		e = bF
		goto P
	}
	goto by
bv:
	bI = c
	goto bw
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d3
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d2
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = d4
	dL = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(E))) = dL
	goto bz
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9
	Fn1543(m, b+24, j, c, aO)
	a = m.M
	bK = b + 80
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto bA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	X = W
	goto bu
bB:
	bN = F
	goto L
bA:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = d8
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ea
	dM = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(F))) = dM
	goto bB
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9
	Fn1543(m, b+40, j, c, aS)
	a = m.M
	bL = b + 80
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto bC
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Z = Y
	goto bs
bD:
	bP = G
	goto K
bC:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ee
	eg = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eg
	dN = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dN
	goto bD
bq:
	if uint32(c) < uint32(aa) {
		goto bE
	}
	C = c
bF:
	if aT == C {
		ao = C
		goto m
	}
	aU = e + -2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(p+-3))))
	if ei == 108 {
		goto bG
	}
	aF = aU
	goto i
bE:
	C = aa
	goto bF
bG:
	if aU == C {
		ao = C
		goto m
	}
	an = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = an
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(p+-2))))
	if ej != 115 {
		aF = an
		goto i
	}
	if an == C {
		ao = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p+-1))))
	if ek != 101 {
		aF = e
		goto i
	}
	dI = -2147483648
	dJ = an
	goto y
bH:
	bN = H
	goto L
bp:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = em
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = el
	en = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = en
	dO = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dO
	goto bH
bI:
	bP = I
	goto K
bo:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = eo
	eq = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = eq
	dP = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dP
	goto bI
bJ:
	dH = J
	goto z
bn:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = es
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = er
	et = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = et
	dQ = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(J))) = dQ
	goto bJ
bl:
	aY = l
	aZ = -2147483635
	a0 = l
	aq = aX
	goto J
bm:
	bW = 1
	ex = m.G0
	ab = ex - 16
	m.G0 = ab
	if uint32(bW) <= uint32(l) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	ey = Fn1872(m, ab+12, 4, l)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ey != 0 {
		goto bL
	}
	bX = ez
bM:
	ap = bX
bN:
	m.G0 = ab + 16
	if ap == 0 {
		br = bW
		goto C
	}
	if l == 0 {
		goto bO
	}
	base.MemoryCopy(m, ap, aX, l)
bO:
	aY = l
	aZ = bU
	a0 = ap
	aq = l
	goto J
bK:
	eA = Fn1864(m, l)
	a = m.M
	ap = eA
	goto bN
bL:
	bX = 0
	goto bM
be:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = eL
	dS = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(ac))) = -2147483628
	goto I
n:
	Fn1868(m, h)
	a = m.M
	z = h
	y = a7
	A = am
	k = a8
	goto b
bP:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if e0 != 3 {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	m.T0[e1].(func(*base.Module, int32))(m, cm)
	a = m.M
	goto n
bQ:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eY == 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1868(m, eZ)
	a = m.M
	Fn1868(m, h)
	a = m.M
	z = h
	y = a7
	A = am
	k = a8
	goto b
M:
	z = h
	y = ck
	A = am
	k = cl
	goto b
bk:
	q = b + 80
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 < 0 {
		goto bR
	}
	ca = 21
bS:
	switch ca {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto bT
	case 14:
		goto bU
	case 17, 19:
		goto bV
	case 20:
		goto bW
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cc == 0 {
		goto bX
	}
	cd = cc
	as = cb
bY:
	Fn324(m, as)
	a = m.M
	Fn324(m, as+16)
	a = m.M
	ce = cd + -1
	if ce != 0 {
		cd = ce
		as = as + 32
		goto bY
	}
bX:
	if a9 == 0 {
		goto g
	}
	ad = cb
o:
	Fn1867(m, ad)
	a = m.M
g:
	ck = -1
	cl = h
	goto M
bj:
	a7 = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		ck = a7
		cl = a8
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	switch eS {
	case 0:
		goto bQ
	case 1:
		goto bP
	default:
		goto n
	}
bW:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ch == 0 {
		goto bZ
	}
	ci = ch
	ba = cg
b0:
	Fn324(m, ba)
	a = m.M
	cj = ci + -1
	if cj != 0 {
		ci = cj
		ba = ba + 16
		goto b0
	}
bZ:
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eX == 0 {
		goto g
	}
	ad = cg
	goto o
bV:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn324(m, cf)
	a = m.M
	ad = cf
	goto o
bU:
	eV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eV == 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ad = eW
	goto o
bT:
	eT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eT == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ad = eU
	goto o
bR:
	ca = a9 ^ -2147483648
	goto bS
D:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = cL
	bs = fw
	aI = bD
	goto s
b1:
	cL = bq
	bD = aH
	goto D
a3:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dU
	aH = *(*int64)(unsafe.Add(a, uint32(b)+152))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K != fn {
		bp = bc
		goto N
	}
	ax = b + 116
	fo = m.G0
	D = fo - 16
	m.G0 = D
	bn = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	fp = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cK = cJ << 1
	if uint32(bn) < uint32(cK) {
		goto b2
	}
	bo = bn
b3:
	Fn433(m, D+bn, cJ, fp, bo, 8, 32)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fq != 1 {
		goto b4
	}
	fr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn27(m, fr, fs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	L = bc
	aB = fm
	B = base.I64_extend_i32_u(K)
	goto A
aV:
	at = -2147483635
	bg = v
	bh = v
	au = bd
	goto F
aU:
	ay = K
	bs = bd
	aI = aG
	goto s
b5:
	if v == 0 {
		goto b6
	}
	base.MemoryCopy(m, be, bd, v)
b6:
	at = cr
	bg = be
	bh = v
	au = v
	goto F
E:
	if bf == 0 {
		goto b7
	}
	Fn34(m, bf, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	be = Fn1865(m, v)
	a = m.M
	if be != 0 {
		goto b5
	}
	bf = 1
	goto E
b7:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ae + 1
	av = 0
	goto H
G:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 3
	cu = ct + 1
	if uint32(w) < uint32(cu) {
		goto b8
	}
	cv = cu
b9:
	Fn1543(m, n+8, bi, w, cv)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fb = Fn1544(m, n+20, e9, fa)
	a = m.M
	av = fb
	goto H
ca:
	ct = w
	goto G
aY:
	bk = ae + 1
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bk
	if w != bk {
		ae = bk
		goto aX
	}
	goto ca
b8:
	cv = w
	goto b9
a0:
	cx = w
	goto a1
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cG == 0 {
		goto cb
	}
	cH = cG
	bm = cF
cc:
	Fn324(m, bm)
	a = m.M
	cI = cH + -1
	if cI != 0 {
		cH = cI
		bm = bm + 16
		goto cc
	}
cb:
	fl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fl == 0 {
		goto f
	}
	af = cF
	goto l
a8:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn324(m, cE)
	a = m.M
	af = cE
	goto l
a7:
	fj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fj == 0 {
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = fk
	goto l
a6:
	fh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fh == 0 {
		goto f
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = fi
	goto l
a4:
	cz = bl ^ -2147483648
	goto a5
N:
	ag = bp + bb
	*(*int64)(unsafe.Add(a, uint32(ag+-8))) = aH
	*(*int32)(unsafe.Add(a, uint32(ag+-12))) = au
	*(*int32)(unsafe.Add(a, uint32(ag+-16))) = at
	dV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(ag))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = dW
	bq = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	Fn439(m, b+80, b+108)
	a = m.M
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if fv == 0 {
		K = bq
		bb = bb + 32
		aG = aH
		bc = bp
		goto aS
	}
	goto b1
cd:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bp = fu
	goto N
b2:
	bo = cK
	goto b3
b4:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ft
	m.G0 = D + 16
	goto cd
aa:
	cN = c
	goto ab
ce:
	fA = m.G0
	ah = fA - 16
	m.G0 = ah
	fB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if fB == 0 {
		goto cf
	}
	cP = x
cg:
	m.G0 = ah + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = fy
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = fx
	fz = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fz
	dX = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(x))) = dX
	goto ce
cf:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, ah+8, fC, fD, fE)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fH = Fn1544(m, x, fF, fG)
	a = m.M
	Fn1867(m, x)
	a = m.M
	cP = fH
	goto cg
aQ:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c0 == 0 {
		goto ch
	}
	c1 = c0
	bu = cZ
ci:
	Fn324(m, bu)
	a = m.M
	c2 = c1 + -1
	if c2 != 0 {
		c1 = c2
		bu = bu + 16
		goto ci
	}
ch:
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fR == 0 {
		goto d
	}
	ai = cZ
	goto j
aD:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn324(m, cY)
	a = m.M
	ai = cY
	goto j
aC:
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fP == 0 {
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = fQ
	goto j
aB:
	fN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fN == 0 {
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = fO
	goto j
az:
	cT = bt ^ -2147483648
	goto aA
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	da = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if da == 0 {
		goto cj
	}
	db = da
	bw = c9
ck:
	Fn324(m, bw)
	a = m.M
	dc = db + -1
	if dc != 0 {
		db = dc
		bw = bw + 16
		goto ck
	}
cj:
	fW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fW == 0 {
		goto e
	}
	aj = c9
	goto k
aL:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn324(m, c8)
	a = m.M
	aj = c8
	goto k
aK:
	fU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fU == 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = fV
	goto k
aJ:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fS == 0 {
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aj = fT
	goto k
aH:
	c3 = bv ^ -2147483648
	goto aI
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 21
	dk = N + 1
	if uint32(o) < uint32(dk) {
		goto cl
	}
	dl = dk
cm:
	Fn1543(m, f+24, aC, o, dl)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f9 = Fn1544(m, f+36, f7, f8)
	a = m.M
	g = f9
	goto r
as:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = N + 1
	g = 0
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 3
	dg = df + 1
	if uint32(o) < uint32(dg) {
		goto cn
	}
	dh = dg
co:
	Fn1543(m, f+16, aC, o, dh)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f3 = Fn1544(m, f+36, f1, f2)
	a = m.M
	g = f3
	goto r
cp:
	df = o
	goto B
ap:
	by = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = by
	if o != by {
		N = by
		goto ao
	}
	goto cp
cn:
	dh = o
	goto co
at:
	dj = o
	goto au
cl:
	dl = o
	goto cm
p:
	Fn1868(m, g)
	a = m.M
	z = g
	y = aD
	A = base.I32_wrap_i64(B)
	k = L
	goto b
cq:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if gi != 3 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	m.T0[gj].(func(*base.Module, int32))(m, dy)
	a = m.M
	goto p
cr:
	gg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gg == 0 {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1868(m, gh)
	a = m.M
	Fn1868(m, g)
	a = m.M
	z = g
	y = aD
	A = base.I32_wrap_i64(B)
	k = L
	goto b
O:
	z = g
	y = dw
	A = base.I32_wrap_i64(B)
	k = dx
	goto b
aw:
	u = b + 80
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if bz < 0 {
		goto cs
	}
	dm = 21
ct:
	switch dm {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto cu
	case 14:
		goto cv
	case 17, 19:
		goto cw
	case 20:
		goto cx
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if do == 0 {
		goto cy
	}
	dp = do
	aE = dn
cz:
	Fn324(m, aE)
	a = m.M
	Fn324(m, aE+16)
	a = m.M
	dq = dp + -1
	if dq != 0 {
		dp = dq
		aE = aE + 32
		goto cz
	}
cy:
	if bz == 0 {
		goto h
	}
	ak = dn
q:
	Fn1867(m, ak)
	a = m.M
h:
	dw = -1
	dx = g
	goto O
av:
	if g == 0 {
		dw = aD
		dx = L
		goto O
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	switch ga {
	case 0:
		goto cr
	case 1:
		goto cq
	default:
		goto p
	}
cx:
	ds = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dt == 0 {
		goto cA
	}
	du = dt
	bA = ds
cB:
	Fn324(m, bA)
	a = m.M
	dv = du + -1
	if dv != 0 {
		du = dv
		bA = bA + 16
		goto cB
	}
cA:
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if gf == 0 {
		goto h
	}
	ak = ds
	goto q
cw:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn324(m, dr)
	a = m.M
	ak = dr
	goto q
cv:
	gd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if gd == 0 {
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = ge
	goto q
cu:
	gb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if gb == 0 {
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = gc
	goto q
cs:
	dm = bz ^ -2147483648
	goto ct
al:
	dA = c
	goto am
cC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gk
	gm = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gm
	dY = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(O))) = dY
	goto cC
ah:
	dD = c
	goto ai
cD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = gp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = gn
	gq = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gq
	dZ = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(P))) = dZ
	goto cD
ae:
	gr = m.G0
	al = gr - 16
	m.G0 = al
	gs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if gs == 0 {
		goto cE
	}
	dF = k
cF:
	m.G0 = al + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dF
	goto a
cE:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1543(m, al+8, gt, gu, gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gy = Fn1544(m, k, gw, gx)
	a = m.M
	Fn1867(m, k)
	a = m.M
	dF = gy
	goto cF
cG:
	dH = Q
	goto z
ad:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = gz
	gB = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gB
	d0 = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = d0
	goto cG
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var fk, b, fl, cE, fm, fn, cF, F, fo, cG, fp, U, bx, fq, fr, G int32
	var fs, ft, fu, fv, fw, fx, aG, fy, V, cH, p, d, cI, fz, H, cJ int32
	var cK, cL, by, fA, q, cM, cN, I, ai, cO, aH, aI, cP, cQ, bz, cR int32
	var aj, aJ, aK, cS, cT, bA, W, cU, cV, cW, cX, cY, cZ, fB, fC, fD int32
	var ak, c0, y, bB, c1, aL, c2, bC, k, fE, fF, fG, fH, fI, fJ, c3 int32
	var fK, fL, aM, fM, J, bD, c4, fN, c5, bE, fO, fP, fQ, fR, bF, c6 int32
	var c7, bG, c8, al, aN, c9, da, aO, am, i, fS, fT, e, fU, fV, fW int32
	var aP, fX, db, dc, fY, dd, de, df, aQ, bH, bI, fZ, dg, f0, f1, dh int32
	var bJ, f2, di, dj, f3, f4, bK, dk, dl, dm, f5, bL, dn, f6, do, f7 int32
	var bM, dp, bN, r, f8, aR, bO, f9, dq, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, dr, gk, bP, ds, dt, du, gl, K, z, s, dv, gm, dw int32
	var t, gn, aS, bQ, gp, dx, gq, gr, gs, gt, gu, gv, gw, gx, dy, L int32
	var gy, dz, aT, dA, bR, dB, bS, bT, bU, dC, dD, dE, dF, dG, bV, bW int32
	var bX, bY, dH, dI, dJ, dK, dL, bZ, dM, gz, b0, b1, gA, an, gB, dN int32
	var N, l, gC, gD, dO, b2, gE, ao, aU, dP, gF, gG, A, gH, aV, gI int32
	var aW, X, dQ, dR, dS, ap, dT, gJ, dU, dV, aX, gK, f, gL, b3, gM int32
	var dW, gN, dX, gO, aq, dY, gP, gQ, gR, gS, dZ, b4, gT, d0, gU, gV int32
	var gW, aY, gX, aZ, b5, b6, d1, d2, u, gY, a0, b7, gZ, d3, g0, g1 int32
	var g2, g3, g4, g5, g6, a1, g7, a2, ar, as, B, Y, at, b8, g8, au int32
	var g9, d4, O, n, ha, hb, d5, b9, hc, av, a3, d6, hd, he, C, hf int32
	var a4, hg, a5, Z, d7, d8, d9, aw, ea, hh, eb, ec, a6, hi, g, hj int32
	var ca, hk, ed, hl, ee, hm, ax, ef, hn, ho, hp, hq, eg, cb, hr, eh int32
	var hs, ht, hu, a7, hv, a8, cc, ei, ej, v, hw, a9, cd, hx, ek, hy int32
	var hz, hA, hB, hC, hD, aa, ab, hE, ba, bb, bc, hF, bd, D, hG, ay int32
	var hH, j, el, em, en, eo, ep, eq, er, be, hI, es, et, ce, bf, cf int32
	var cg, bg, bh, eu, hJ, ch, hK, hL, ev, ci, ew, ex, hM, P, ac, cj int32
	var ck, hN, az, hO, hP, ey, hQ, cl, ad, ez, eA, ae, af, eB, eC, eD int32
	var eE, cm, cn, co, eF, cp, eG, hR, eH, hS, hT, hU, hV, hW, c, hX int32
	var w, eI, hY, bi, cq, hZ, eJ, h0, h1, h2, h3, h4, h5, eK, h6, eL int32
	var h7, h8, cr, eM, eN, h9, aA, ia, eO, Q, o, ib, ic, eP, cs, id int32
	var aB, bj, eQ, ie, ig, E, ih, bk, ii, bl, ag, eR, eS, eT, aC, eU int32
	var ij, eV, eW, bm, ik, h, il, ct, im, eX, in, eY, io, aD, eZ, ip int32
	var iq, ir, is, e0, cu, it, e1, iu, iv, iw, bn, ix, e2, ah, cv, iy int32
	var bo, iz, bp, cw, e3, x, iA, bq, cx, iB, e4, iC, iD, iE, iF, iG int32
	var iH, br, bs, iI, iJ, iK, iL, bt, R, S, cy, iM, e5, bu, bv int32
	var iN, iO, cz, iP, iQ, iR, iS, bw, e6, e7, cA, aE, aF, e8, e9, fa int64
	var fb, fc, fd, iT, cB, cC, iU, fe, ff, fg, fh, fi, T, cD, iV, iW int64
	var fj, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc int64
	_, _ = fK, f3
	fk = m.G0
	b = fk - 144
	m.G0 = b
	fl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	m.T0[fn].(func(*base.Module, int32, int32, int32))(m, b+64, fl+(fm+-1)&-8+8, l2)
	a = m.M
	cF = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fo&cF == 0 {
		goto ad
	}
	bu = cF
	bv = F
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu
	m.G0 = b + 144
	return
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	cG = 0
	fp = m.G0
	U = fp - 16
	m.G0 = U
	bx = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if bx&7 != 0 {
		aG = cG
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fq != 12 {
		aG = cG
		goto i
	}
	Fn252(m, U, bx+4)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if fr != 1 {
		goto ae
	}
	G = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(G)))
	if fs == 0 {
		goto af
	}
	ft = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1867(m, ft)
	a = m.M
af:
	fu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if fu == 0 {
		goto ag
	}
	fv = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Fn1867(m, fv)
	a = m.M
ag:
	fw = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if fw == 0 {
		goto ah
	}
	fx = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Fn1867(m, fx)
	a = m.M
ah:
	Fn1867(m, G)
	a = m.M
	aG = 0
i:
	m.G0 = U + 16
	if aG == 0 {
		goto x
	}
	if F&7 != 0 {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if fy == 12 {
		goto ai
	}
x:
	Fn706(m, b+128, b+76)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cH == -1 {
		c3 = V
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = p << 3
	if p != 0 {
		goto aj
	}
	cI = 8
	am = cI
	i = cI
z:
	fS = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if fS == 3 {
		goto ak
	}
	fT = m.G0
	e = fT - 32
	m.G0 = e
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	switch fU {
	default:
	case 2:
		goto al
	case 3:
		goto am
	}
	fV = 2
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(fV)
	Fn1693(m, e+16, 1089312, 31)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fW != 0 {
		goto an
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	db = *(*int32)(unsafe.Add(a, uint32(e)+28))
	switch db {
	case 0:
		T = 100
		goto d
	case 1:
		goto ao
	default:
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	dd = fY
ap:
	de = base.B2i32(dd&255 == 43)
	df = aP + de
	aQ = db - de
	if uint32(aQ) < 17 {
		goto aq
	}
	cB = 0
	bH = aQ
	bI = df
ar:
	if bH == 0 {
		T = cB
		goto d
	}
	cC = 0
	Fn1874(m, e, cB, cC, 10, cC)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if iU != cC {
		goto j
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	dg = fZ + -48
	if 9 < uint32(dg) {
		goto j
	}
	fe = *(*int64)(unsafe.Add(a, uint32(e)))
	ff = fe + base.I64_extend_i32_u(dg)
	if uint64(fe) <= uint64(ff) {
		cB = ff
		bH = bH + -1
		bI = bI + 1
		goto ar
	}
j:
	T = 100
d:
	if fX == 0 {
		cD = T
		goto A
	}
	Fn1867(m, aP)
	a = m.M
	cD = T
A:
	f3 = 0
	f4 = 3
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(f4)
	*(*int64)(unsafe.Add(a, _consts[6])) = cD
am:
	m.G0 = e + 32
ak:
	if p == 0 {
		goto B
	}
	iV = *(*int64)(unsafe.Add(a, _consts[6]))
	bK = V
	dk = d
as:
	iW = *(*int64)(unsafe.Add(a, uint32(bK)))
	if uint64(iV) <= uint64(iW) {
		goto at
	}
	dl = dk + -8
	if dl == 0 {
		goto B
	}
	bK = bK + 8
	dk = dl
	goto as
e:
	if F&7 != 0 {
		bu = R
		bv = S
		goto h
	}
	cy = F + -8
	iM = *(*int32)(unsafe.Add(a, uint32(cy)))
	e5 = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	if e5 != 0 {
		bu = R
		bv = S
		goto h
	}
	Fn244(m, b+128)
	a = m.M
	bu = R
	bv = S
	goto h
au:
	iL = m.G0
	bt = iL - 16
	m.G0 = bt
	*(*int64)(unsafe.Add(a, uint32(bt))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(bt+15)
	Fn92(m, 1050220, bt, 1089168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iI != 0 {
		Fn1868(m, D)
		a = m.M
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iJ == 0 {
		R = br
		S = bs
		goto e
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1868(m, iK)
	a = m.M
	R = br
	S = bs
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw
	if cw != 0 {
		goto au
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 8589934592
	if e3 == 2 {
		br = eN
		bs = eM
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iA = m.G0
	bq = iA - 16
	m.G0 = bq
	if e3 != 0 {
		goto av
	}
	if x&7 != 0 {
		goto l
	}
	cx = x + -8
	iB = *(*int32)(unsafe.Add(a, uint32(cx)))
	e4 = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = e4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cx
	if e4 != 0 {
		goto l
	}
	Fn244(m, bq+12)
	a = m.M
l:
	m.G0 = bq + 16
	br = eN
	bs = eM
	goto k
m:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	iz = m.G0
	bp = iz - 16
	m.G0 = bp
	*(*int64)(unsafe.Add(a, uint32(bp))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(bp+15)
	Fn92(m, 1050220, bp, 1089184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	iy = m.G0
	bo = iy - 16
	m.G0 = bo
	*(*int64)(unsafe.Add(a, uint32(bo))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(bo+15)
	Fn92(m, 1050220, bo, 1089136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if cv == 0 {
		goto ay
	}
	Fn34(m, cv, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ix = m.G0
	e2 = 16
	ah = ix - e2
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1082952
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(e2)<<32 | base.I64_extend_i32_u(ah)
	Fn92(m, 1050220, ah+8, 1083124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn709(m, b+112, l2, b+100)
	a = m.M
	bd = b + 128
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = D + hG<<2
	hH = m.G0
	j = hH - 16
	m.G0 = j
	if D == ay {
		goto aA
	}
	el = D + 4
	em = ay - el
	if em != -4 {
		goto aB
	}
	en = 0
	Fn27(m, en, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 137438953472 <= uint64(cz) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	Fn210(m, b+100, b+128, base.I32_wrap_i64(int64(uint64(cz)>>5)), base.I32_wrap_i64(cz)&31)
	a = m.M
	goto E
aC:
	hF = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if hF != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 17179869184
	goto E
n:
	if cH != 0 {
		goto aD
	}
	R = bb
	S = bc
	goto e
aE:
	hE = m.G0
	ba = hE - 16
	m.G0 = ba
	*(*int64)(unsafe.Add(a, uint32(ba))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ba+15)
	Fn92(m, 1050220, ba, 1089280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if p == 0 {
		bb = aa
		bc = ab
		goto n
	}
	Fn1868(m, i)
	a = m.M
	Fn1868(m, am)
	a = m.M
	bb = aa
	bc = ab
	goto n
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 2147483647 <= uint32(b8) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g8 != 0 {
		cc = b8
		goto aG
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if g9 != 0 {
		goto aH
	}
	d4 = -1
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = d4
	O = b + 128
	n = l1 + 20
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch ha&3 + d4 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = hb
	i1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(O))) = i1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(at)))
	if aw&7 != 0 {
		goto aK
	}
	ea = aw + -8
	hh = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = hh + 1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	if eb == 0 {
		goto m
	}
aK:
	ec = au + 16
	a6 = b + 128
	hi = m.G0
	g = hi - 32
	m.G0 = g
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+80)))
	if hj != 0 {
		goto aL
	}
	if aw&7 != 0 {
		goto H
	}
	ca = aw + -8
	hk = *(*int32)(unsafe.Add(a, uint32(ca)))
	ed = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ed
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ca
	if ed != 0 {
		goto H
	}
	Fn244(m, g+16)
	a = m.M
H:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ee = 3
	if hl&ee != ee {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a6)))
	ax = hm ^ 3
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ef + -1
	if ef != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hn == 0 {
		goto aM
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	Fn1867(m, ho)
	a = m.M
aM:
	Fn1867(m, ax)
	a = m.M
a:
	m.G0 = g + 32
	hs = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = hs + 1
	ht = *(*int32)(unsafe.Add(a, uint32(B)))
	cc = ht + -1
aG:
	*(*int32)(unsafe.Add(a, uint32(B))) = cc
	if cc != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	ej = 2
	*(*int32)(unsafe.Add(a, uint32(Y))) = ej
	if ei == ej {
		aa = ar
		ab = as
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	hw = m.G0
	a9 = hw - 16
	m.G0 = a9
	if ei != 0 {
		goto aN
	}
	if v&7 != 0 {
		goto o
	}
	cd = v + -8
	hx = *(*int32)(unsafe.Add(a, uint32(cd)))
	ek = hx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ek
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cd
	if ek != 0 {
		goto o
	}
	Fn244(m, a9+12)
	a = m.M
o:
	m.G0 = a9 + 16
	aa = ar
	ab = as
	goto f
I:
	g7 = m.G0
	a2 = g7 - 16
	m.G0 = a2
	*(*int64)(unsafe.Add(a, uint32(a2))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(a2+15)
	Fn92(m, 1050220, a2, 1089296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 2147483647 <= uint32(b1) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b1 + 1
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	if gA != 0 {
		b5 = b1
		goto aP
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if gB != 0 {
		goto aQ
	}
	dN = -1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dN
	N = b + 128
	l = l1 + 20
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch gC&3 + dN {
	default:
	case 1:
		goto aR
	case 2:
		goto aS
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gD
	iY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(N))) = iY
K:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if ap&7 != 0 {
		goto aT
	}
	dT = ap + -8
	gJ = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dU == 0 {
		goto m
	}
aT:
	dV = an + 16
	aX = b + 128
	gK = m.G0
	f = gK - 32
	m.G0 = f
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+80)))
	if gL != 0 {
		goto aU
	}
	if ap&7 != 0 {
		goto L
	}
	b3 = ap + -8
	gM = *(*int32)(unsafe.Add(a, uint32(b3)))
	dW = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = dW
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b3
	if dW != 0 {
		goto L
	}
	Fn244(m, f+16)
	a = m.M
L:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dX = 3
	if gN&dX != dX {
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aX)))
	aq = gO ^ 3
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dY + -1
	if dY != 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gP == 0 {
		goto aV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	Fn1867(m, gQ)
	a = m.M
aV:
	Fn1867(m, aq)
	a = m.M
b:
	m.G0 = f + 32
	gU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = gU + 1
	gV = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = gV + -1
aP:
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto aW
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	d2 = 2
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d1 == d2 {
		aa = b6
		ab = L
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	gY = m.G0
	a0 = gY - 16
	m.G0 = a0
	if d1 != 0 {
		goto aX
	}
	if u&7 != 0 {
		goto p
	}
	b7 = u + -8
	gZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	d3 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b7
	if d3 != 0 {
		goto p
	}
	Fn244(m, a0+12)
	a = m.M
p:
	m.G0 = a0 + 16
	aa = b6
	ab = L
	goto f
aY:
	Fn34(m, 8, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn92(m, 1070985, 115, 1096540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn34(m, 8, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = 0
	bG = c7
a1:
	iQ = *(*int64)(unsafe.Add(a, uint32(V+bG)))
	if iQ == 0 {
		goto a2
	}
	c8 = bG + 8
	if d == c8 {
		goto a3
	}
	bG = c8
	goto a1
a4:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fL
	iP = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	aM = b + 128
	fM = m.G0
	J = fM - 16
	m.G0 = J
	bD = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	c5 = c4 << 1
	if uint32(bD) < uint32(c5) {
		goto a5
	}
	bE = bD
a6:
	Fn202(m, J+bD, c4, fN, bE)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fO != 1 {
		goto a7
	}
	fP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn27(m, fP, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	R = 1
	S = c3
	goto e
ai:
	Fn252(m, b+80, F+4)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if fz != 1 {
		goto a4
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cJ = H + 12
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_extend_i32_u(int32(79))<<32 | base.I64_extend_i32_u(cJ)
	cK = b + 128
	cL = 1049519
	by = b + 112
	fA = m.G0
	q = fA - 16
	m.G0 = q
	if by&1 == 0 {
		goto a8
	}
	W = int32(uint32(by) >> 1)
M:
	if W != 0 {
		goto a9
	}
ba:
	cX = 0
	cY = 1
bb:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	fB = Fn91(m, q, 1063220, cL, by)
	a = m.M
	if fB == cZ {
		goto bc
	}
	Fn131(m, 1063260, 86, q+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	iN = *(*int64)(unsafe.Add(a, uint32(U)+8))
	aG = base.B2i32(63 < uint64(iN))
	goto i
bd:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ak = 6
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bB = Fn1864(m, ak)
	a = m.M
	if bB != 0 {
		goto be
	}
	Fn27(m, 1, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn27(m, cW, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	cU = Fn1864(m, W)
	a = m.M
	if cU != 0 {
		cX = W
		cY = cU
		goto bb
	}
	cV = W
	cW = 1
	goto N
a8:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if cM == 0 {
		goto ba
	}
	cN = 0
	I = cM
	ai = cN
	cO = cL
	aH = cN
bf:
	aI = cO + 1
	if -1 < base.I32_extend8_s(I) {
		goto bg
	}
	if I&255 != 128 {
		goto bh
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	aj = ai + cP
	aJ = aI + cP + 2
	aK = aH
O:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cS != 0 {
		I = cS
		ai = aj
		cO = aJ
		aH = aK
		goto bf
	}
	if aK&base.B2i32(uint32(aj) < 16) != 0 {
		W = 0
		goto M
	}
	cT = 0
	bA = aj << 1
	if bA < cT {
		cV = bA
		cW = cT
		goto N
	}
	W = bA
	goto M
bg:
	cR = I & 255
	aj = ai + cR
	aJ = aI + cR
	aK = aH
	goto O
bh:
	cQ = base.I32_rotr(I&3, int32(8))
	bz = 2
	aj = ai
	aJ = aI + int32(uint32(cQ<<5&1073741824|cQ<<7)>>29) + int32(uint32(I)>>1)&bz + int32(uint32(I)>>(uint(bz)%32))&bz
	aK = base.B2i32(ai == 0) | aH
	goto O
bc:
	fC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = fC
	iO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = iO
	m.G0 = q + 16
	goto bd
bi:
	if fD != 0 {
		Fn1868(m, c0)
		a = m.M
	}
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if fE != 0 {
		fF = *(*int32)(unsafe.Add(a, uint32(H)+4))
		Fn1868(m, fF)
		a = m.M
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if fG != 0 {
		fH = *(*int32)(unsafe.Add(a, uint32(H)+16))
		Fn1868(m, fH)
		a = m.M
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if fI != 0 {
		fJ = *(*int32)(unsafe.Add(a, uint32(H)+28))
		Fn1868(m, fJ)
		a = m.M
	}
	Fn1868(m, H)
	a = m.M
	c3 = k
	goto y
bj:
	c1 = 0
	if y < c1 {
		c2 = c1
		goto P
	}
	if y != 0 {
		goto bk
	}
	bC = 1
Q:
	k = Fn1864(m, 36)
	a = m.M
	if k == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	goto bi
be:
	base.MemoryCopy(m, bB, int32(1088664), ak)
	goto bj
bm:
	if y == 0 {
		bC = aL
		goto Q
	}
	base.MemoryCopy(m, aL, c0, y)
	bC = aL
	goto Q
P:
	Fn27(m, c2, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aL = Fn1864(m, y)
	a = m.M
	if aL != 0 {
		goto bm
	}
	c2 = 1
	goto P
bl:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c6 == -1 {
		goto aC
	}
	goto F
a5:
	bE = c5
	goto a6
a7:
	fR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bE
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = fR
	m.G0 = J + 16
	goto bn
a3:
	al = Fn1865(m, d)
	a = m.M
	if al == 0 {
		goto a0
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = 0
	c9 = p
	bw = iR
bo:
	e6 = *(*int64)(unsafe.Add(a, uint32(V+aN)))
	e7 = bw + 1
	if e7 == 0 {
		goto bp
	}
	cA = e7
bq:
	*(*int64)(unsafe.Add(a, uint32(l2))) = cA
	if e6 == 0 {
		goto aZ
	}
	aE = bw * iS
	aF = 32
	e8 = base.I64_rotl((aE+1)*aE, aF)
	e9 = aE + bw
	fa = base.I64_rotl(e8*e8+e9, aF)
	fb = base.I64_rotl(fa*fa+aE, aF)
	fc = fb*fb + e9
	fd = base.I64_rotl(fc, aF)
	iT = base.I64_rem_u_s(int64(uint64(fd*fd+aE)>>(uint(aF)%64))^fc, e6)
	*(*int64)(unsafe.Add(a, uint32(al+aN))) = iT
	da = c9 + -1
	if da != 0 {
		aN = aN + 8
		c9 = da
		bw = cA
		goto bo
	}
	aO = Fn1865(m, d)
	a = m.M
	if aO == 0 {
		goto aY
	}
	if d == 0 {
		am = al
		i = aO
		goto z
	}
	base.MemoryCopy(m, aO, al, d)
	am = al
	i = aO
	goto z
a2:
	bb = c7
	bc = 2
	goto n
bp:
	cA = -1
	goto bq
aq:
	fg = 0
	if aQ == 0 {
		T = fg
		goto d
	}
	fh = fg
	dh = aQ
	bJ = df
br:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	di = f2 + -48
	if 9 < uint32(di) {
		goto j
	}
	fi = fh*10 + base.I64_extend_i32_u(di)
	dj = dh + -1
	if dj != 0 {
		fh = fi
		dh = dj
		bJ = bJ + 1
		goto br
	}
	T = fi
	goto d
al:
	Fn92(m, 1082624, 113, 1082608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f0 < 1 {
		goto bs
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn1867(m, f1)
	a = m.M
bs:
	cD = 100
	goto A
ao:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	switch dc + -43 {
	case 0, 2:
		T = 100
		goto d
	default:
		dd = dc
		goto ap
	}
q:
	aa = 1
	ab = b0
	goto f
B:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	ds = p << 3
	dt = i + ds
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	Fn259(m, b+40, b+76, b+128)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gl&1 != 0 {
		b0 = du
		goto q
	}
	K = bP + 16
	z = bP + 12
	s = bP + 8
	dv = du
bt:
	gm = *(*int32)(unsafe.Add(a, uint32(s)))
	if gm != 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dw == 2 {
		goto bu
	}
	gn = m.G0
	aS = gn - 16
	m.G0 = aS
	if dw != 0 {
		goto bv
	}
	if t&7 != 0 {
		goto r
	}
	bQ = t + -8
	gp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dx = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dx
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bQ
	if dx != 0 {
		goto r
	}
	Fn244(m, aS+12)
	a = m.M
r:
	m.G0 = aS + 16
bu:
	gw = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(dr)+20))
	m.T0[gx].(func(*base.Module, int32, int32, int32))(m, b+32, gk+(gw+-1)&-8+8, l2)
	a = m.M
	dy = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gy&dy != 0 {
		ar = dy
		as = L
		B = s
		Y = z
		at = K
		goto g
	}
	dz = 0
	if L&7 != 2 {
		ar = dz
		as = L
		B = s
		Y = z
		at = K
		goto g
	}
	if 8 <= uint32(L) {
		ar = dz
		as = L
		B = s
		Y = z
		at = K
		goto g
	}
	if p == 0 {
		goto bw
	}
	aT = ds + -8
	dA = p
bx:
	bR = i + aT
	fj = *(*int64)(unsafe.Add(a, uint32(bR)))
	iX = *(*int64)(unsafe.Add(a, uint32(V+aT)))
	if uint64(fj) < uint64(iX+-1) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(bR))) = 0
	dB = dA + -1
	if dB != 0 {
		aT = aT + -8
		dA = dB
		goto bx
	}
bz:
	bS = 0
	if d == bS {
		bV = bS
		goto R
	}
	bT = i
	bU = am
	dC = d
bA:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dD != dE {
		goto bB
	}
	dF = 1
	dG = dC + -1
	if dG != 0 {
		bT = bT + dF
		bU = bU + dF
		dC = dG
		goto bA
	}
	bV = bS
R:
	if bV != 0 {
		goto S
	}
	goto J
at:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i + p<<3
	Fn259(m, b+56, b+76, b+128)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f6&1 != 0 {
		b0 = dn
		goto q
	}
	do = bL + 8
	f7 = *(*int32)(unsafe.Add(a, uint32(do)))
	if f7 != 0 {
		goto I
	}
	bM = bL + 12
	dp = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = bL + 16
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn
	if dp == 2 {
		goto bC
	}
	f8 = m.G0
	aR = f8 - 16
	m.G0 = aR
	if dp != 0 {
		goto bD
	}
	if r&7 != 0 {
		goto s
	}
	bO = r + -8
	f9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	dq = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = dq
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bO
	if dq != 0 {
		goto s
	}
	Fn244(m, aR+12)
	a = m.M
s:
	m.G0 = aR + 16
bC:
	gg = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	m.T0[gh].(func(*base.Module, int32, int32, int32))(m, b+48, f5+(gg+-1)&-8+8, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = gj
	as = gi
	B = do
	Y = bM
	at = bN
	goto g
bD:
	ga = *(*int32)(unsafe.Add(a, uint32(r)))
	if ga == 0 {
		goto bE
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1867(m, gb)
	a = m.M
bE:
	gc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if gc == 0 {
		goto bF
	}
	gd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn1867(m, gd)
	a = m.M
bF:
	ge = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ge == 0 {
		goto bG
	}
	gf = *(*int32)(unsafe.Add(a, uint32(r)+28))
	Fn1867(m, gf)
	a = m.M
bG:
	Fn1867(m, r)
	a = m.M
	goto s
bH:
	b0 = dM
	goto q
bv:
	gq = *(*int32)(unsafe.Add(a, uint32(t)))
	if gq == 0 {
		goto bI
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn1867(m, gr)
	a = m.M
bI:
	gs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if gs == 0 {
		goto bJ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Fn1867(m, gt)
	a = m.M
bJ:
	gu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if gu == 0 {
		goto bK
	}
	gv = *(*int32)(unsafe.Add(a, uint32(t)+28))
	Fn1867(m, gv)
	a = m.M
bK:
	Fn1867(m, t)
	a = m.M
	goto r
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	Fn259(m, b+24, b+76, b+128)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gz&1 == 0 {
		dv = dM
		goto bt
	}
	goto bH
bw:
	bW = 0
	if d == bW {
		bZ = bW
		goto T
	}
	bX = i
	bY = am
	dH = d
bL:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if dI != dJ {
		goto bM
	}
	dK = 1
	dL = dH + -1
	if dL != 0 {
		bX = bX + dK
		bY = bY + dK
		dH = dL
		goto bL
	}
	bZ = bW
T:
	if bZ == 0 {
		goto J
	}
	goto S
by:
	*(*int64)(unsafe.Add(a, uint32(bR))) = fj + 1
	goto bz
bB:
	bV = dD - dE
	goto R
bM:
	bZ = dI - dJ
	goto T
aO:
	gX = m.G0
	aZ = gX - 16
	m.G0 = aZ
	*(*int64)(unsafe.Add(a, uint32(aZ))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(aZ+15)
	Fn92(m, 1050220, aZ, 1089200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	gW = m.G0
	aY = gW - 16
	m.G0 = aY
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(aY+15)
	Fn92(m, 1050220, aY, 1089216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	goto K
t:
	X = Fn1864(m, 16)
	a = m.M
	if X != 0 {
		goto bN
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn27(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	gI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gI
	iZ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(N))) = iZ
	goto K
aS:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = dO ^ 3
	gE = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ao = gE
bP:
	if 4294967293 < uint32(ao) {
		goto bQ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if aU == ao {
		goto bR
	}
	dP = aU
bS:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = dP
	if aU != ao {
		ao = aU
		goto bP
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dQ = dO
	dR = gG
	dS = gF
	goto U
bQ:
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A != 0 {
		goto bT
	}
	aW = 1
	goto t
bR:
	dP = ao + 1
	goto bS
bT:
	gH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = Fn1864(m, A)
	a = m.M
	if aV == 0 {
		goto bO
	}
	if A == 0 {
		aW = aV
		goto t
	}
	base.MemoryCopy(m, aV, gH, A)
	aW = aV
	goto t
bN:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	dQ = X | 3
	dR = aW
	dS = A
	goto U
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = gR
	i0 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i0
	Fn734(m, f+8, dV, f+16, 1, ap)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	switch gS {
	case 0, 2:
		goto b
	default:
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dZ&7 != 0 {
		goto b
	}
	b4 = dZ + -8
	gT = *(*int32)(unsafe.Add(a, uint32(b4)))
	d0 = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = d0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b4
	if d0 != 0 {
		goto b
	}
	Fn244(m, f+16)
	a = m.M
	goto b
aW:
	g6 = m.G0
	a1 = g6 - 16
	m.G0 = a1
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(a1+15)
	Fn92(m, 1050220, a1, 1089232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if g0 == 0 {
		goto bU
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1867(m, g1)
	a = m.M
bU:
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if g2 == 0 {
		goto bV
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Fn1867(m, g3)
	a = m.M
bV:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if g4 == 0 {
		goto bW
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	Fn1867(m, g5)
	a = m.M
bW:
	Fn1867(m, u)
	a = m.M
	goto p
aF:
	hv = m.G0
	a8 = hv - 16
	m.G0 = a8
	*(*int64)(unsafe.Add(a, uint32(a8))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(a8+15)
	Fn92(m, 1050220, a8, 1089248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hu = m.G0
	a7 = hu - 16
	m.G0 = a7
	*(*int64)(unsafe.Add(a, uint32(a7))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(a7+15)
	Fn92(m, 1050220, a7, 1089264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	goto G
u:
	Z = Fn1864(m, 16)
	a = m.M
	if Z != 0 {
		goto bX
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn27(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	hg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = hg
	i2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(O))) = i2
	goto G
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = d5 ^ 3
	hc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = hc
bZ:
	if 4294967293 < uint32(av) {
		goto b0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if a3 == av {
		goto b1
	}
	d6 = a3
b2:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = d6
	if a3 != av {
		av = a3
		goto bZ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	he = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = d5
	d8 = he
	d9 = hd
	goto V
b0:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if C != 0 {
		goto b3
	}
	a5 = 1
	goto u
b1:
	d6 = av + 1
	goto b2
b3:
	hf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = Fn1864(m, C)
	a = m.M
	if a4 == 0 {
		goto bY
	}
	if C == 0 {
		a5 = a4
		goto u
	}
	base.MemoryCopy(m, a4, hf, C)
	a5 = a4
	goto u
bX:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	d7 = Z | 3
	d8 = a5
	d9 = C
	goto V
aL:
	hp = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hp
	i3 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i3
	Fn734(m, g+8, ec, g+16, 1, aw)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch hq {
	case 0, 2:
		goto a
	default:
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eg&7 != 0 {
		goto a
	}
	cb = eg + -8
	hr = *(*int32)(unsafe.Add(a, uint32(cb)))
	eh = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eh
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cb
	if eh != 0 {
		goto a
	}
	Fn244(m, g+16)
	a = m.M
	goto a
aN:
	hy = *(*int32)(unsafe.Add(a, uint32(v)))
	if hy == 0 {
		goto b4
	}
	hz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn1867(m, hz)
	a = m.M
b4:
	hA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if hA == 0 {
		goto b5
	}
	hB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn1867(m, hB)
	a = m.M
b5:
	hC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if hC == 0 {
		goto b6
	}
	hD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	Fn1867(m, hD)
	a = m.M
b6:
	Fn1867(m, v)
	a = m.M
	goto o
aD:
	Fn1868(m, V)
	a = m.M
	R = bb
	S = bc
	goto e
b7:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ac = P << 3
	if 2147483640 < uint32(ac) {
		cv = 0
		goto D
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac != 0 {
		goto b8
	}
	ad = 8
	ez = 0
b9:
	if P == 0 {
		goto W
	}
	eA = P & 3
	if uint32(P) < 4 {
		cn = 0
		goto ca
	}
	ae = ad
	af = cj
	eB = 0
cb:
	i5 = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	*(*int64)(unsafe.Add(a, uint32(ae))) = i5
	eC = 8
	eD = 4
	i6 = int64(*(*uint32)(unsafe.Add(a, uint32(af+eD))))
	*(*int64)(unsafe.Add(a, uint32(ae+eC))) = i6
	eE = 16
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(af+eC))))
	*(*int64)(unsafe.Add(a, uint32(ae+eE))) = i7
	i8 = int64(*(*uint32)(unsafe.Add(a, uint32(af+12))))
	*(*int64)(unsafe.Add(a, uint32(ae+24))) = i8
	cm = eB + eD
	if P&-4 != cm {
		ae = ae + 32
		af = af + eE
		eB = cm
		goto cb
	}
	if eA == 0 {
		goto W
	}
	cn = cm
ca:
	co = cj + cn<<2
	eF = eA
	cp = ad + cn<<3
cc:
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(co))))
	*(*int64)(unsafe.Add(a, uint32(cp))) = i9
	eG = eF + -1
	if eG != 0 {
		co = co + 4
		eF = eG
		cp = cp + 8
		goto cc
	}
W:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hR != 0 {
		Fn1868(m, cj)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad + P<<3
	Fn241(m, b+16, b+76, b+128)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hS != 1 {
		goto cd
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if hT != 0 {
		hU = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn1868(m, hU)
		a = m.M
	}
	br = 1
	bs = eH
	goto k
X:
	m.G0 = j + 16
	goto b7
Y:
	*(*int32)(unsafe.Add(a, uint32(bf))) = hI
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ce
	if el == ay {
		goto ce
	}
	cf = ay - D + -8
	cg = 1
	bg = 4
	bh = ce
	eu = bf
cf:
	hJ = *(*int32)(unsafe.Add(a, uint32(D+bg)))
	if cg != bh {
		ev = bh
		ci = eu
		goto cg
	}
	ch = 4
	Fn311(m, j+ch, bh, int32(uint32(cf)>>2)+1, ch, ch)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = hL
	ci = hK
cg:
	*(*int32)(unsafe.Add(a, uint32(ci+bg))) = hJ
	ew = cg + 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ew
	ex = bg + 4
	if D+ex != ay {
		cf = cf + -4
		cg = ew
		bg = ex
		bh = ev
		eu = ci
		goto cf
	}
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = hM
	i4 = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(bd))) = i4
	goto X
aA:
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bd))) = 17179869184
	goto X
aB:
	eo = int32(uint32(em) >> 2)
	ep = 3
	if uint32(ep) < uint32(eo) {
		goto ch
	}
	eq = ep
ci:
	er = eq + 1
	be = er << 2
	if 2147483644 < uint32(be) {
		et = 0
		goto Z
	}
	hI = *(*int32)(unsafe.Add(a, uint32(D)))
	if be != 0 {
		goto cj
	}
	ce = 0
	bf = 4
	goto Y
Z:
	Fn27(m, et, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	eq = eo
	goto ci
cj:
	es = Fn1864(m, be)
	a = m.M
	if es != 0 {
		ce = er
		bf = es
		goto Y
	}
	et = 4
	goto Z
b8:
	ck = 8
	hN = m.G0
	az = hN - 16
	m.G0 = az
	if uint32(ck) <= uint32(ac) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 0
	hO = Fn1872(m, az+12, ck, ac)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if hO != 0 {
		goto cl
	}
	ey = hP
cm:
	cl = ey
cn:
	m.G0 = az + 16
	if cl == 0 {
		cv = ck
		goto D
	}
	ad = cl
	ez = P
	goto b9
ck:
	hQ = Fn1864(m, ac)
	a = m.M
	cl = hQ
	goto cn
cl:
	ey = 0
	goto cm
cd:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if hV != 0 {
		hW = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn1868(m, hW)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hX != 0 {
		goto aw
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if eI == 2 {
		goto co
	}
	hY = m.G0
	bi = hY - 16
	m.G0 = bi
	if eI != 0 {
		goto cp
	}
	if w&7 != 0 {
		goto v
	}
	cq = w + -8
	hZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	eJ = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = eJ
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cq
	if eJ != 0 {
		goto v
	}
	Fn244(m, bi+12)
	a = m.M
v:
	m.G0 = bi + 16
co:
	eK = 8
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(eL)+20))
	m.T0[h8].(func(*base.Module, int32, int32, int32))(m, b+eK, h6+(h7+-1)&-8+eK, l2)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483647 <= uint32(cr) {
		goto ax
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cr + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h9 != 0 {
		cw = cr
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if ia != 0 {
		goto cq
	}
	eO = -1
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eO
	Q = b + 128
	o = l1 + 20
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ib&3 + eO {
	default:
	case 1:
		goto cr
	case 2:
		goto cs
	}
	ic = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ic
	ja = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ja
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aC&7 != 0 {
		goto ct
	}
	eU = aC + -8
	ij = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = ij + 1
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV
	if eV == 0 {
		goto m
	}
ct:
	eW = aA + 16
	bm = b + 128
	ik = m.G0
	h = ik - 32
	m.G0 = h
	il = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+80)))
	if il != 0 {
		goto cu
	}
	if aC&7 != 0 {
		goto ab
	}
	ct = aC + -8
	im = *(*int32)(unsafe.Add(a, uint32(ct)))
	eX = im + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = eX
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ct
	if eX != 0 {
		goto ab
	}
	Fn244(m, h+16)
	a = m.M
ab:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	eY = 3
	if in&eY != eY {
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(bm)))
	aD = io ^ 3
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eZ + -1
	if eZ != 0 {
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ip == 0 {
		goto cv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	Fn1867(m, iq)
	a = m.M
cv:
	Fn1867(m, aD)
	a = m.M
c:
	m.G0 = h + 32
	iu = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = iu + 1
	iv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = iv + -1
	goto C
cp:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if h0 == 0 {
		goto cw
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1867(m, h1)
	a = m.M
cw:
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h2 == 0 {
		goto cx
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn1867(m, h3)
	a = m.M
cx:
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if h4 == 0 {
		goto cy
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	Fn1867(m, h5)
	a = m.M
cy:
	Fn1867(m, w)
	a = m.M
	goto v
cq:
	iw = m.G0
	bn = iw - 16
	m.G0 = bn
	*(*int64)(unsafe.Add(a, uint32(bn))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(bn+15)
	Fn92(m, 1050220, bn, 1089152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	goto aa
w:
	ag = Fn1864(m, 16)
	a = m.M
	if ag != 0 {
		goto cz
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn27(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	ii = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ii
	jb = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = jb
	goto aa
cs:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	cs = eP ^ 3
	id = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aB = id
cB:
	if 4294967293 < uint32(aB) {
		goto cC
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if bj == aB {
		goto cD
	}
	eQ = bj
cE:
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = eQ
	if bj != aB {
		aB = bj
		goto cB
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eR = eP
	eS = ig
	eT = ie
	goto ac
cC:
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E != 0 {
		goto cF
	}
	bl = 1
	goto w
cD:
	eQ = aB + 1
	goto cE
cF:
	ih = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = Fn1864(m, E)
	a = m.M
	if bk == 0 {
		goto cA
	}
	if E == 0 {
		bl = bk
		goto w
	}
	base.MemoryCopy(m, bk, ih, E)
	bl = bk
	goto w
cz:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	eR = ag | 3
	eS = bl
	eT = E
	goto ac
cu:
	ir = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ir
	jc = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jc
	Fn734(m, h+8, eW, h+16, 1, aC)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch is {
	case 0, 2:
		goto c
	default:
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e0&7 != 0 {
		goto c
	}
	cu = e0 + -8
	it = *(*int32)(unsafe.Add(a, uint32(cu)))
	e1 = it + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = e1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cu
	if e1 != 0 {
		goto c
	}
	Fn244(m, h+16)
	a = m.M
	goto c
ay:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	iC = *(*int32)(unsafe.Add(a, uint32(x)))
	if iC == 0 {
		goto cG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn1867(m, iD)
	a = m.M
cG:
	iE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if iE == 0 {
		goto cH
	}
	iF = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn1867(m, iF)
	a = m.M
cH:
	iG = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if iG == 0 {
		goto cI
	}
	iH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	Fn1867(m, iH)
	a = m.M
cI:
	Fn1867(m, x)
	a = m.M
	goto l
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eF, b, b4, eG, b5, eH, eI, eJ, aV, aW, b6, b7, b8, eK, aX, eL int32
	var j, e, eM, eN, J, K, b9, ca, cb, aY, aZ, a0, cc, eO, cd, ce int32
	var a1, a2, eP, cf, ah, cg, eQ, ch, eR, ai, ci, aj, a3, cj, ck, cl int32
	var cm, ak, cn, co, eS, al, cp, cq, cr, L, cs, ct, cu, am, cv, w int32
	var N, eT, k, f, eU, eV, O, P, cw, cx, cy, a4, a5, a6, cz, eW int32
	var cA, cB, a7, a8, eX, cC, an, cD, eY, cE, eZ, ao, cF, ap, a9, cG int32
	var cH, cI, cJ, aq, cK, cL, e0, ba, e1, e2, cM, bb, e3, l, g, e4 int32
	var e5, Q, R, cN, cO, cP, bc, bd, be, cQ, e6, cR, cS, bf, bg, e7 int32
	var cT, ar, cU, e8, cV, e9, as, cW, at, bh, cX, cY, cZ, c0, au, c1 int32
	var c2, fa, fb, p, fc, fd, q, fe, ff, r, fg, fh, s, fi, c3, c4 int32
	var c5, fj, fk, D, av, aw, fl, ax, fm, ay, fn, fo, az, bi, bj, c6 int32
	var c7, fp, t, bk, bl, bm, c8, c9, fq, fr, da, bn, db, c, fs, ft int32
	var x, bo, bp, fu, bq, dc, fv, S, fw, fx, dd, fy, br, fz, de, df int32
	var dg, bs, fA, dh, bt, bu, bv, fB, di, aA, T, y, bw, dj, d, fC int32
	var fD, z, bx, by, fE, bz, dk, fF, U, fG, fH, dl, fI, bA, fJ, dm int32
	var dn, do, bB, fK, dp, bC, bD, bE, fL, dq, aB, V, A, W, dr, fM int32
	var fN, ds, fO, bF, dt, fP, du, dv, fQ, dw, dx, fR, dy, aC, bG, dz int32
	var fS, bH, dA, fT, dB, dC, fU, dD, dE, fV, dF, aD, bI, fW, aE, fX int32
	var aF, fY, fZ, f0, aG, X, dG, dH, dI, bJ, bK, f1, n, h, f2, f3 int32
	var Y, Z, dJ, dK, dL, bL, bM, bN, dM, f4, dN, dO, bO, bP, f5, dP int32
	var aH, dQ, f6, dR, f7, aI, dS, aJ, bQ, dT, dU, dV, dW, aK, dX, f8 int32
	var u, f9, bR, ga, o, i, gb, gc, aa, ab, dY, dZ, d0, bS, bT, bU int32
	var d1, gd, d2, d3, bV, bW, ge, d4, aL, d5, gf, d6, gg, aM, d7, aN int32
	var bX, d8, d9, ea, eb, aO, ec, ed, gh, gi, v, gj, ee, ef, eg, gk int32
	var ac, gl, E, ad, ae, af, ag, F, gm, aP, B, eh, bY, bZ, ei, ej int32
	var b0, gn, ek, el, gp, em, gq, en, gr, aQ, C, eo, b1, b2, ep, eq int32
	var b3, gs, er, es, gt, et, gu, eu, gv, ev, ew, ex, G, ey, ez, eA int32
	var gw, gx, H, aR, gy, aS, gz, aT, gA, aU, gB, eB, eC, eD, I int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, eE int64
	eF = m.G0
	b = eF - 1680
	m.G0 = b
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch b4 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = eG
q:
	if uint32(aV) < uint32(l2) {
		goto Q
	}
	switch b4 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aW) < uint32(l2) {
		goto T
	}
	if uint32(aW) <= uint32(l2) {
		b8 = 0
		goto U
	}
	b6 = aW - l2
	b7 = b6 << 2
	if b7 == 0 {
		goto V
	}
	base.MemoryCopy(m, b+332, l1+l2<<2+12, b7)
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l2
	b8 = b6
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	gC = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gE
	eK = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eK
a:
	m.G0 = b + 1680
	return
P:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = eJ
	goto q
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(b5)+268))
	eI = *(*int32)(unsafe.Add(a, uint32(b5)+264))
	aV = eH - eI
	goto q
r:
	I = Fn1865(m, 272)
	a = m.M
	if I == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	base.MemoryCopy(m, I+8, b+360, int32(256))
	*(*int32)(unsafe.Add(a, uint32(I)+268)) = eD
	*(*int32)(unsafe.Add(a, uint32(I)+264)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(aj)+260)) = ak
	eC = eB
	eD = cn
	goto r
t:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	H = Fn1865(m, 272)
	a = m.M
	if H == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	base.MemoryCopy(m, H+8, b+624, int32(256))
	*(*int32)(unsafe.Add(a, uint32(H)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(H)+264)) = eA
	aR = Fn1865(m, 272)
	a = m.M
	if aR == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(aR)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4294967297
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aR
	aS = Fn1865(m, 20)
	a = m.M
	if aS == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4294967297
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aS
	aT = Fn1865(m, 272)
	a = m.M
	if aT == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(aT)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = 4294967297
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aT
	aU = Fn1865(m, 272)
	a = m.M
	if aU == 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gx
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gw - l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gB
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ap)+260)) = aq
	ez = cK
	eA = ey
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l2
	G = Fn1865(m, 272)
	a = m.M
	if G == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = 4294967297
	base.MemoryCopy(m, G+8, b+1152, int32(256))
	*(*int32)(unsafe.Add(a, uint32(G)+268)) = ex
	*(*int32)(unsafe.Add(a, uint32(G)+264)) = ew
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(aJ)+260)) = aK
	ew = ev
	ex = dX
	goto v
ad:
	eu = dX << 2
	if eu == 0 {
		goto ae
	}
	base.MemoryCopy(m, b+1152, aJ+aK<<2, eu)
ae:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1408))
	ev = gv
	goto w
af:
	bR = l1 + 16
	ga = m.G0
	o = ga - 528
	m.G0 = o
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	gb = *(*int32)(unsafe.Add(a, uint32(i)))
	if gb != 1 {
		goto ag
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gc != 1 {
		goto ah
	}
	d7 = i
ai:
	m.G0 = o + 528
	aN = d7 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aN)+260))
	d8 = *(*int32)(unsafe.Add(a, uint32(aN)+256))
	d9 = bX - d8
	if uint32(d9) < uint32(X) {
		goto aj
	}
	ea = 0
	if X == d9 {
		ef = ea
		eg = ea
		goto ak
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1672)) = eb
	aO = d8 + X
	ec = bX - aO
	if bX == aO {
		ee = eb
		goto al
	}
	ed = ec << 2
	if ed == 0 {
		goto am
	}
	base.MemoryCopy(m, b+1416, aN+aO<<2, ed)
am:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+1672))
	ee = gh
al:
	*(*int32)(unsafe.Add(a, uint32(aN)+260)) = aO
	ef = ee
	eg = ec
ak:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ac = Fn1865(m, 272)
	a = m.M
	if ac == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(ac)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = 4294967297
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ac
	E = Fn1865(m, 272)
	a = m.M
	if E == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	base.MemoryCopy(m, E+8, b+1416, int32(256))
	*(*int32)(unsafe.Add(a, uint32(E)+268)) = eg
	*(*int32)(unsafe.Add(a, uint32(E)+264)) = ef
	ad = Fn1865(m, 272)
	a = m.M
	if ad == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(ad)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad))) = 4294967297
	ae = Fn1865(m, 272)
	a = m.M
	if ae == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(ae)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 4294967297
	af = Fn1865(m, 20)
	a = m.M
	if af == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(af))) = 4294967297
	ag = Fn1865(m, 272)
	a = m.M
	if ag == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = 4294967297
	F = Fn1865(m, 272)
	a = m.M
	if F == 0 {
		goto at
	}
	eE = 0
	*(*int64)(unsafe.Add(a, uint32(F)+264)) = eE
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	gm = m.G0
	aP = gm - 16
	m.G0 = aP
	B = *(*int32)(unsafe.Add(a, uint32(b+68)))
	eh = *(*int32)(unsafe.Add(a, uint32(B)+268))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+264))
	if eh == bY {
		goto au
	}
	bZ = B + bY<<2 + 8
	ei = eh - bY
av:
	ej = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ej&7 != 0 {
		goto x
	}
	b0 = ej + -8
	gn = *(*int32)(unsafe.Add(a, uint32(b0)))
	ek = gn + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ek
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b0
	if ek != 0 {
		goto x
	}
	Fn244(m, aP+12)
	a = m.M
x:
	el = ei + -1
	if el != 0 {
		bZ = bZ + 4
		ei = el
		goto av
	}
au:
	if B == -1 {
		goto y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	em = gp + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = em
	if em != 0 {
		goto y
	}
	Fn1867(m, B)
	a = m.M
y:
	m.G0 = aP + 16
	gq = *(*int32)(unsafe.Add(a, uint32(F)))
	en = gq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = en
	if en != 0 {
		goto aw
	}
	gr = m.G0
	aQ = gr - 16
	m.G0 = aQ
	C = *(*int32)(unsafe.Add(a, uint32(b+84)))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+268))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+264))
	if eo == b1 {
		goto ax
	}
	b2 = C + b1<<2 + 8
	ep = eo - b1
ay:
	eq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if eq&7 != 0 {
		goto z
	}
	b3 = eq + -8
	gs = *(*int32)(unsafe.Add(a, uint32(b3)))
	er = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = er
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = b3
	if er != 0 {
		goto z
	}
	Fn244(m, aQ+12)
	a = m.M
z:
	es = ep + -1
	if es != 0 {
		b2 = b2 + 4
		ep = es
		goto ay
	}
ax:
	if C == -1 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	et = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = et
	if et != 0 {
		goto A
	}
	Fn1867(m, C)
	a = m.M
A:
	m.G0 = aQ + 16
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gk - l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gl
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = gu
	goto a
az:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn92(m, 1083036, 81, 1093172)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	f8 = m.G0
	u = f8 - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1092900
	f9 = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(f9)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1092940
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn1631(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = am - aG
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+268))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+264))
	if uint32(X) < uint32(dH-dI) {
		goto af
	}
	bJ = dI - dH + X
	bK = l1 + 20
	f1 = m.G0
	n = f1 - 528
	m.G0 = n
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f2 != 1 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f3 != 1 {
		goto aF
	}
	dS = h
aG:
	m.G0 = n + 528
	aJ = dS + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+260))
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+256))
	dU = bQ - dT
	if uint32(dU) < uint32(bJ) {
		goto aC
	}
	dV = 0
	if bJ == dU {
		ew = dV
		ex = dV
		goto v
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = dW
	aK = dT + bJ
	dX = bQ - aK
	if bQ != aK {
		goto ad
	}
	ev = dW
	goto w
e:
	if uint32(am) < uint32(bk) {
		goto aH
	}
	if 1 < uint32(N) {
		goto aI
	}
	if N&1 == 0 {
		aG = t
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)+264))
	bm = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+268))
	if c8 == bl {
		goto aJ
	}
	c9 = t + bl<<(uint(bm)%32) + c8<<(uint(bm)%32) + (bl^-1)<<(uint(bm)%32) + 8
aK:
	fq = *(*int32)(unsafe.Add(a, uint32(c9)))
	aG = fq
	goto b
aL:
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(az)+264))
	bj = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(az)+268))
	if c6 == bi {
		goto aM
	}
	c7 = az + bi<<(uint(bj)%32) + c6<<(uint(bj)%32) + (bi^-1)<<(uint(bj)%32) + 8
aN:
	fp = *(*int32)(unsafe.Add(a, uint32(c7)))
	t = az
	bk = fp
	goto e
B:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	D = Fn1865(m, 272)
	a = m.M
	if D == 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	base.MemoryCopy(m, D+8, b+888, int32(256))
	*(*int32)(unsafe.Add(a, uint32(D)+268)) = c4
	*(*int32)(unsafe.Add(a, uint32(D)+264)) = c5
	av = Fn1865(m, 272)
	a = m.M
	if av == 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(av)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	aw = Fn1865(m, 20)
	a = m.M
	if aw == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967297
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aw
	ax = Fn1865(m, 272)
	a = m.M
	if ax == 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(ax)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ax
	ay = Fn1865(m, 272)
	a = m.M
	if ay == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(ay)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fj - l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = fo
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fn
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(at)+260)) = au
	c4 = c1
	c5 = c3
	goto B
aT:
	fh = m.G0
	s = fh - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1092900
	fi = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(fi)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1092940
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn1631(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ff = m.G0
	r = ff - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1092900
	fg = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(fg)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1092940
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	fd = m.G0
	q = fd - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1092900
	fe = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1092940
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fb = m.G0
	p = fb - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1092212
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1092256
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn92(m, 1093116, 75, 1093156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	al = l1 + 4
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+268))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+264))
	if uint32(l2) < uint32(cq-cr) {
		goto aW
	}
	L = cr - cq + l2
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+268))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+264))
	if uint32(L) < uint32(ct-cu) {
		goto aX
	}
	am = cu - ct + L
	cv = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	switch N - base.B2i32(N != cv) {
	default:
	case 1:
		goto aY
	case 2:
		aG = cv
		goto b
	}
	if N&1 != 0 {
		goto aL
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	t = cM
	bk = cM
	goto e
R:
	aX = l1 + 4
	eL = m.G0
	j = eL - 528
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if eM != 1 {
		goto aZ
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eN != 1 {
		goto a0
	}
	ci = e
a1:
	m.G0 = j + 528
	aj = ci + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)+260))
	cj = *(*int32)(unsafe.Add(a, uint32(aj)+256))
	ck = a3 - cj
	if uint32(ck) < uint32(l2) {
		goto aV
	}
	cl = 0
	if l2 == ck {
		eC = cl
		eD = cl
		goto r
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cm
	ak = cj + l2
	cn = a3 - ak
	if a3 == ak {
		eB = cm
		goto s
	}
	co = cn << 2
	if co == 0 {
		goto a2
	}
	base.MemoryCopy(m, b+360, aj+ak<<2, co)
a2:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+616))
	eB = eS
	goto s
a3:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn34(m, 4, 272)
	a = m.M
	goto D
f:
	*(*int32)(unsafe.Add(a, uint32(aX))) = ai
	ci = ai
	goto a1
a0:
	ah = Fn1864(m, 272)
	a = m.M
	if ah == 0 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967297
	cg = 8
	base.MemoryCopy(m, ah+cg, e+cg, int32(264))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	ch = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ + ch
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eR + ch
	ai = ah
	goto f
aZ:
	J = Fn1864(m, 272)
	a = m.M
	if J == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 4294967297
	K = *(*int32)(unsafe.Add(a, uint32(e)+264))
	*(*int32)(unsafe.Add(a, uint32(j)+524)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+520)) = K
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if uint32(b9) <= uint32(K) {
		goto a5
	}
	ca = K << 2
	cb = K
	aY = j + 264 + ca
	aZ = ca + e + 8
a6:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0&7 != 0 {
		goto a7
	}
	cc = a0 + -8
	eO = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = eO + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd == 0 {
		goto D
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0
	ce = 4
	a1 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(j)+524)) = a1
	if b9 != a1 {
		cb = a1
		aY = aY + ce
		aZ = aZ + ce
		goto a6
	}
a5:
	a2 = 264
	base.MemoryCopy(m, j, j+a2, a2)
	base.MemoryCopy(m, J+8, j, a2)
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		ai = J
		goto f
	}
	Fn245(m, aX)
	a = m.M
	ai = J
	goto f
aX:
	bb = l1 + 8
	e3 = m.G0
	l = e3 - 528
	m.G0 = l
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e4 != 1 {
		goto a8
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e5 != 1 {
		goto a9
	}
	cW = g
ba:
	m.G0 = l + 528
	at = cW + 8
	bh = *(*int32)(unsafe.Add(a, uint32(at)+260))
	cX = *(*int32)(unsafe.Add(a, uint32(at)+256))
	cY = bh - cX
	if uint32(cY) < uint32(L) {
		goto aT
	}
	cZ = 0
	if L == cY {
		c4 = cZ
		c5 = cZ
		goto B
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = c0
	au = cX + L
	c1 = bh - au
	if bh == au {
		c3 = c0
		goto C
	}
	c2 = c1 << 2
	if c2 == 0 {
		goto bb
	}
	base.MemoryCopy(m, b+888, at+au<<2, c2)
bb:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	c3 = fa
	goto C
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ba)+268))
	e2 = *(*int32)(unsafe.Add(a, uint32(ba)+264))
	t = ba
	bk = e1 - e2
	goto e
aW:
	eT = m.G0
	k = eT - 528
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	if eU != 1 {
		goto bc
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eV != 1 {
		goto bd
	}
	cF = f
be:
	m.G0 = k + 528
	ap = cF + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+260))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)+256))
	cH = a9 - cG
	if uint32(cH) < uint32(l2) {
		goto aU
	}
	cI = 0
	if l2 == cH {
		ez = cI
		eA = cI
		goto t
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = cJ
	aq = cG + l2
	cK = a9 - aq
	if a9 == aq {
		ey = cJ
		goto u
	}
	cL = cK << 2
	if cL == 0 {
		goto bf
	}
	base.MemoryCopy(m, b+624, ap+aq<<2, cL)
bf:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+880))
	ey = e0
	goto u
bg:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn34(m, 4, 272)
	a = m.M
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
	cF = ao
	goto be
bd:
	an = Fn1864(m, 272)
	a = m.M
	if an == 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = 4294967297
	cD = 8
	base.MemoryCopy(m, an+cD, f+cD, int32(264))
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eY + cE
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eZ + cE
	ao = an
	goto g
bc:
	O = Fn1864(m, 272)
	a = m.M
	if O == 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 4294967297
	P = *(*int32)(unsafe.Add(a, uint32(f)+264))
	*(*int32)(unsafe.Add(a, uint32(k)+524)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+520)) = P
	cw = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if uint32(cw) <= uint32(P) {
		goto bi
	}
	cx = P << 2
	cy = P
	a4 = k + 264 + cx
	a5 = cx + f + 8
bj:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6&7 != 0 {
		goto bk
	}
	cz = a6 + -8
	eW = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = eW + 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA == 0 {
		goto E
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6
	cB = 4
	a7 = cy + 1
	*(*int32)(unsafe.Add(a, uint32(k)+524)) = a7
	if cw != a7 {
		cy = a7
		a4 = a4 + cB
		a5 = a5 + cB
		goto bj
	}
bi:
	a8 = 264
	base.MemoryCopy(m, k, k+a8, a8)
	base.MemoryCopy(m, O+8, k, a8)
	eX = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = eX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		ao = O
		goto g
	}
	Fn245(m, al)
	a = m.M
	ao = O
	goto g
bl:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn34(m, 4, 272)
	a = m.M
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(bb))) = as
	cW = as
	goto ba
a9:
	ar = Fn1864(m, 272)
	a = m.M
	if ar == 0 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	cU = 8
	base.MemoryCopy(m, ar+cU, g+cU, int32(264))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	cV = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8 + cV
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e9 + cV
	as = ar
	goto h
a8:
	Q = Fn1864(m, 272)
	a = m.M
	if Q == 0 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = 4294967297
	R = *(*int32)(unsafe.Add(a, uint32(g)+264))
	*(*int32)(unsafe.Add(a, uint32(l)+524)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+520)) = R
	cN = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if uint32(cN) <= uint32(R) {
		goto bn
	}
	cO = R << 2
	cP = R
	bc = l + 264 + cO
	bd = cO + g + 8
bo:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be&7 != 0 {
		goto bp
	}
	cQ = be + -8
	e6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cR == 0 {
		goto F
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	cS = 4
	bf = cP + 1
	*(*int32)(unsafe.Add(a, uint32(l)+524)) = bf
	if cN != bf {
		cP = bf
		bc = bc + cS
		bd = bd + cS
		goto bo
	}
bn:
	bg = 264
	base.MemoryCopy(m, l, l+bg, bg)
	base.MemoryCopy(m, Q+8, l, bg)
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	cT = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		as = Q
		goto h
	}
	Fn245(m, bb)
	a = m.M
	as = Q
	goto h
aS:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	c7 = 1092152
	goto aN
aI:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+268))
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aG = fZ - f0
	goto b
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(w)))
	da = fr + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	bn = l1 + 12
	db = 0
	c = *(*int32)(unsafe.Add(a, uint32(bn)))
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if fs != 1 {
		goto bq
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ft != 1 {
		goto br
	}
	T = c
bs:
	y = T + 8
	bw = b + 36
	dj = 0
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC != 1 {
		goto bt
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fD != 1 {
		goto bu
	}
	V = d
bv:
	A = V + 8
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dr = 1
	Fn756(m, b+24, y, W, dr, am)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fM&dr == 0 {
		goto bw
	}
	Fn92(m, 1083036, 81, 1093188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	c9 = 1092152
	goto aK
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(bn))) = aA
	T = aA
	goto bs
k:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bt
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	di = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		aA = x
		goto j
	}
	Fn338(m, bn)
	a = m.M
	aA = x
	goto j
G:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bs)))
	dh = fA + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dh
	if dh == 0 {
		goto i
	}
	bt = df
	bu = dg
	bv = bs
	goto k
bx:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	de = fz + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = de
	if de == 0 {
		goto i
	}
	df = dc
	dg = br
	goto G
by:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	S = Fn1864(m, 20)
	a = m.M
	if S == 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = 4294967297
	gF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = gF
	fw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fx + dd
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fy + dd
	aA = S
	goto j
bq:
	x = Fn1864(m, 20)
	a = m.M
	if x == 0 {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch bo - base.B2i32(bo != 0) {
	default:
	case 1:
		goto bA
	case 2:
		bt = 3
		bu = db
		bv = db
		goto k
	}
	dc = 1
	if bo&dc != 0 {
		goto bx
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = 0
	dg = fv
	goto G
bA:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = fu + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bq == 0 {
		goto i
	}
	bt = 2
	bu = bp
	bv = bq
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(bw))) = aB
	V = aB
	goto bv
n:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bC
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		aB = z
		goto m
	}
	Fn338(m, bw)
	a = m.M
	aB = z
	goto m
H:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(bB)))
	dp = fK + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dp
	if dp == 0 {
		goto l
	}
	bC = dn
	bD = do
	bE = bB
	goto n
bB:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	dm = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dm
	if dm == 0 {
		goto l
	}
	dn = dk
	do = bA
	goto H
bC:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	U = Fn1864(m, 20)
	a = m.M
	if U == 0 {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967297
	gG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = gG
	fG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fH + dl
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fI + dl
	aB = U
	goto m
bt:
	z = Fn1864(m, 20)
	a = m.M
	if z == 0 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 4294967297
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch bx - base.B2i32(bx != 0) {
	default:
	case 1:
		goto bE
	case 2:
		bC = 3
		bD = dj
		bE = dj
		goto n
	}
	dk = 1
	if bx&dk != 0 {
		goto bB
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dn = 0
	do = fF
	goto H
bE:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = fE + 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz == 0 {
		goto l
	}
	bC = 2
	bD = by
	bE = bz
	goto n
bw:
	Fn756(m, b+16, A, W, 0, am)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fN == 1 {
		goto aB
	}
	Fn757(m, b+8, y, W, 1)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch fO {
	default:
		bG = ds
	case 1:
		goto bF
	case 2:
		goto bG
	}
I:
	Fn757(m, b, A, W, 0)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	switch fS {
	default:
		bI = dz
	case 1:
		goto bH
	case 2:
		goto bI
	}
J:
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = Fn1865(m, 272)
	a = m.M
	if aE == 0 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(aE)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aE))) = 4294967297
	fX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = Fn1865(m, 272)
	a = m.M
	if aF == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(aF)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l2
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW - l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = gH
	Fn753(m, al)
	a = m.M
	Fn753(m, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	gI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gK
	fY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fY
	goto a
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
	aC = Fn1864(m, 272)
	a = m.M
	if aC != 0 {
		goto bJ
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	switch bF - base.B2i32(bF != 0) {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = 3
	bG = ds
	goto I
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = fR + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		goto c
	}
	Fn245(m, T+12)
	a = m.M
	goto c
bK:
	if bF == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = fP + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	if du != 0 {
		goto K
	}
	Fn250(m, T+12)
	a = m.M
K:
	dv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	if dw != 0 {
		goto c
	}
	Fn327(m, T+16)
	a = m.M
	goto c
bM:
	bG = aC
	goto I
bJ:
	*(*int64)(unsafe.Add(a, uint32(aC))) = 4294967297
	base.MemoryCopy(m, aC+8, b+68, int32(264))
	goto bM
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 0
	aD = Fn1864(m, 272)
	a = m.M
	if aD != 0 {
		goto bN
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	switch bH - base.B2i32(bH != 0) {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = 3
	bI = dz
	goto J
bP:
	dE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = fV + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	if dF != 0 {
		goto d
	}
	Fn245(m, V+12)
	a = m.M
	goto d
bO:
	if bH == 0 {
		goto L
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = fT + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	if dB != 0 {
		goto L
	}
	Fn250(m, V+12)
	a = m.M
L:
	dC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = fU + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto d
	}
	Fn327(m, V+16)
	a = m.M
	goto d
bQ:
	bI = aD
	goto J
bN:
	*(*int64)(unsafe.Add(a, uint32(aD))) = 4294967297
	base.MemoryCopy(m, aD+8, b+68, int32(264))
	goto bQ
bR:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn34(m, 4, 272)
	a = m.M
	goto M
o:
	*(*int32)(unsafe.Add(a, uint32(bK))) = aI
	dS = aI
	goto aG
aF:
	aH = Fn1864(m, 272)
	a = m.M
	if aH == 0 {
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = 4294967297
	dQ = 8
	base.MemoryCopy(m, aH+dQ, h+dQ, int32(264))
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	dR = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6 + dR
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f7 + dR
	aI = aH
	goto o
aE:
	Y = Fn1864(m, 272)
	a = m.M
	if Y == 0 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4294967297
	Z = *(*int32)(unsafe.Add(a, uint32(h)+264))
	*(*int32)(unsafe.Add(a, uint32(n)+524)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+520)) = Z
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(dJ) <= uint32(Z) {
		goto bT
	}
	dK = Z << 2
	dL = Z
	bL = n + 264 + dK
	bM = dK + h + 8
bU:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN&7 != 0 {
		goto bV
	}
	dM = bN + -8
	f4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN == 0 {
		goto M
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN
	dO = 4
	bO = dL + 1
	*(*int32)(unsafe.Add(a, uint32(n)+524)) = bO
	if dJ != bO {
		dL = bO
		bL = bL + dO
		bM = bM + dO
		goto bU
	}
bT:
	bP = 264
	base.MemoryCopy(m, n, n+bP, bP)
	base.MemoryCopy(m, Y+8, n, bP)
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	dP = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		aI = Y
		goto o
	}
	Fn245(m, bK)
	a = m.M
	aI = Y
	goto o
aj:
	gi = m.G0
	v = gi - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1092900
	gj = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(gj)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1092940
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn1631(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn34(m, 4, 272)
	a = m.M
	goto N
p:
	*(*int32)(unsafe.Add(a, uint32(bR))) = aM
	d7 = aM
	goto ai
ah:
	aL = Fn1864(m, 272)
	a = m.M
	if aL == 0 {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = 4294967297
	d5 = 8
	base.MemoryCopy(m, aL+d5, i+d5, int32(264))
	gf = *(*int32)(unsafe.Add(a, uint32(i)))
	d6 = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gf + d6
	gg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gg + d6
	aM = aL
	goto p
ag:
	aa = Fn1864(m, 272)
	a = m.M
	if aa == 0 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	ab = *(*int32)(unsafe.Add(a, uint32(i)+264))
	*(*int32)(unsafe.Add(a, uint32(o)+524)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+520)) = ab
	dY = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if uint32(dY) <= uint32(ab) {
		goto bY
	}
	dZ = ab << 2
	d0 = ab
	bS = o + 264 + dZ
	bT = dZ + i + 8
bZ:
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU&7 != 0 {
		goto b0
	}
	d1 = bU + -8
	gd = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = gd + 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 == 0 {
		goto N
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU
	d3 = 4
	bV = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(o)+524)) = bV
	if dY != bV {
		d0 = bV
		bS = bS + d3
		bT = bT + d3
		goto bZ
	}
bY:
	bW = 264
	base.MemoryCopy(m, o, o+bW, bW)
	base.MemoryCopy(m, aa+8, o, bW)
	ge = *(*int32)(unsafe.Add(a, uint32(i)))
	d4 = ge + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		aM = aa
		goto p
	}
	Fn245(m, bR)
	a = m.M
	aM = aa
	goto p
at:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cR, b, a2, G, H, cS, h, ak, q, a3, I, al, a4, cT, am, an int32
	var ao, ap, aq, a5, a6, a7, a8, a9, X, ar, ba, bb, bc, l, cU, cV int32
	var as, bd, be, bf, at, au, Y, cW, cX, cY, Z, bg, aa, ab, bh, bi int32
	var J, cZ, bj, bk, c0, c1, r, y, ac, s, c2, t, av, aw, bl, ax int32
	var bm, K, c3, bn, bo, c4, L, bp, ad, ay, az, bq, br, N, c5, bs int32
	var bt, c6, c7, c8, c9, bu, bv, aA, aB, aC, bw, aD, c, aE, O, aF int32
	var j, w, bx, by, bz, P, bA, Q, bB, z, da, db, bC, bD, bE, R int32
	var dc, dd, bF, bG, bH, bI, bJ, bK, bL, aG, bM, aH, bN, bO, bP, aI int32
	var A, B, bQ, bR, de, bS, df, bT, dg, bU, u, n, ae, g, dh, v int32
	var bV, bW, aJ, bX, aK, bY, bZ, di, b0, b1, S, dj, dk, aL, o, b2 int32
	var b3, b4, x, C, b5, dl, b6, dm, b7, dn, b8, b9, aM, aN, ca, aO int32
	var cb, cc, do, i, cd, aP, T, ce, D, U, dp, cf, dq, cg, ch, ci int32
	var V, dr, cj, aQ, ds, ck, cl, cm, cn, co, cp, cq, aR, aS, cr, cs int32
	var ct, cu, aT, E, F, cv, cw, dt, cx, du, cy, dv, cz, dw, cA, dx int32
	var cB, dy, p, cC, dz, dA, cD, aU, aV, dB, d, cE, aW, aX, dC, e int32
	var cF, aY, aZ, dD, f, cG, cH, af, ag, cI, k, a0, cJ, dE, cK, dF int32
	var dG int32
	var dH, dI, dJ, dK, cL, dL, dM, dN, dO, W, a1, dP, dQ, cM, dR, dS int64
	var dT, dU, dV, dW, dX, dY, ah, cN, ai, cO, aj, cP, cQ, dZ int64
	_, _, _, _, _, _ = cZ, c3, c5, dc, dj, dr
	cR = m.G0
	b = cR - 80
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = a2
	ak = cS
p:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+270)))
	if q != 0 {
		goto q
	}
	l = q
e:
	if ak == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h+l<<2)+272))
	h = cU
	ak = ak + -1
	goto p
s:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 320, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 80
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dG + 1
	goto f
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn1865(m, 320)
	a = m.M
	if k == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = ag
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+270)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	cJ = cI + 1
	if cJ == a0 {
		goto s
	}
	dE = 0
	*(*uint16)(unsafe.Add(a, uint32(ag)+268)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(ag))) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if cG == cI {
		goto v
	}
	Fn92(m, 1096628, 97, 1096676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cF = 0
	aY = 12
	aZ = 1082864
	dD = m.G0
	f = dD - 32
	m.G0 = f
	if uint32(aY) < uint32(o) {
		goto y
	}
	aj = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cF) <= uint32(o) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn92(m, 1084312, 81, 1084352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cE = 0
	aW = 11
	aX = 1096508
	dC = m.G0
	e = dC - 32
	m.G0 = e
	if uint32(aW) < uint32(v) {
		goto C
	}
	ai = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cE) <= uint32(v) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 320, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cD = 0
	aU = 11
	aV = 1096508
	dB = m.G0
	d = dB - 32
	m.G0 = d
	if uint32(aU) < uint32(t) {
		goto G
	}
	ah = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cD) <= uint32(t) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = Fn1865(m, 272)
	a = m.M
	if p == 0 {
		goto w
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	dz = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+270)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = be
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(p)+136)) = dY
	dA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = dA
	goto a
K:
	Z = h + 4
	if uint32(q) < 11 {
		goto L
	}
	bg = b + 8
	if uint32(l) < 5 {
		r = l
		y = 4
		ac = bg
		goto b
	}
	switch l + -5 {
	case 0:
		r = l
		y = l
		ac = bg
		goto b
	case 1:
		goto M
	default:
	}
	r = l + -7
	y = 6
	ac = b + 44
b:
	s = Fn1865(m, 272)
	a = m.M
	if s == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+270)))
	t = c2 + (y ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(s)+270)) = uint16(t)
	if 12 <= uint32(t) {
		goto F
	}
	av = 12
	aw = y * av
	bl = Z + aw
	cL = *(*int64)(unsafe.Add(a, uint32(bl)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = aw + av
	K = t * av
	c3 = base.B2i32(K == 0)
	if K == 0 {
		goto N
	}
	base.MemoryCopy(m, s+4, Z+bm, K)
N:
	bn = h + 136
	if K == 0 {
		goto O
	}
	base.MemoryCopy(m, s+136, bn+bm, K)
O:
	*(*uint16)(unsafe.Add(a, uint32(h)+270)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	bo = bn + aw
	dL = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	c4 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c4
	L = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = L + 4
	ad = bp + r*12
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(L)+270)))
	if uint32(ay) <= uint32(r) {
		goto h
	}
	az = 12
	bq = r * az
	br = bq + az
	N = (ay - r) * az
	c5 = base.B2i32(N == 0)
	if N == 0 {
		goto P
	}
	base.MemoryCopy(m, bp+br, ad, N)
P:
	if N == 0 {
		goto h
	}
	bs = L + 136
	base.MemoryCopy(m, bs+br, bs+bq, N)
h:
	*(*int32)(unsafe.Add(a, uint32(ad))) = as
	bt = L + r*12
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(bt)+136)) = dM
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+144)) = c6
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = H
	c7 = ay + 1
	*(*uint16)(unsafe.Add(a, uint32(L)+270)) = uint16(c7)
	dN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	if ax == -1 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	dO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu != 0 {
		goto Q
	}
	cG = 0
	cH = ax
	af = s
	cQ = cL
	goto g
c:
	Y = at + au*12
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	dH = *(*int64)(unsafe.Add(a, uint32(Y)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(Y)+136)) = dI
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = cX
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	goto f
i:
	at = bf
	au = l1
	goto c
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if be != -1 {
		goto J
	}
	bf = bd
	goto i
r:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != -1 {
		goto K
	}
	bf = H
	goto i
R:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cV == 0 {
		at = h
		au = I
		goto c
	}
	Fn1868(m, H)
	a = m.M
	at = h
	au = I
	goto c
q:
	a3 = 0
	I = a3
	al = a3
S:
	a4 = h + al
	cT = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	am = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if uint32(G) < uint32(am) {
		goto T
	}
	an = am
U:
	ao = 0
	if an == ao {
		X = ao
		goto j
	}
	ap = H
	aq = cT
	a5 = an
V:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if a6 != a7 {
		goto W
	}
	a8 = 1
	a9 = a5 + -1
	if a9 != 0 {
		ap = ap + a8
		aq = aq + a8
		a5 = a9
		goto V
	}
	X = ao
j:
	if X != 0 {
		goto X
	}
	ar = G - am
Y:
	ba = 0
	bb = (base.B2i32(ba < ar) - base.B2i32(ar < ba)) & 255
	if bb != 1 {
		goto Z
	}
	bc = al + 12
	if q*12 != bc {
		I = I + 1
		al = bc
		goto S
	}
	l = q
	goto e
Z:
	if bb == 0 {
		goto R
	}
	l = I
	goto e
T:
	an = G
	goto U
W:
	X = a6 - a7
	goto j
X:
	ar = X
	goto Y
M:
	r = 0
	y = 5
	ac = b + 44
	goto b
L:
	aa = l * 12
	ab = Z + aa
	if uint32(q) <= uint32(l) {
		goto k
	}
	bh = 12
	bi = aa + bh
	J = (q - l) * bh
	cZ = base.B2i32(J == 0)
	if J == 0 {
		goto aa
	}
	base.MemoryCopy(m, Z+bi, ab, J)
aa:
	if J == 0 {
		goto k
	}
	bj = h + 136
	base.MemoryCopy(m, bj+bi, bj+aa, J)
k:
	*(*int32)(unsafe.Add(a, uint32(ab))) = as
	bk = h + aa
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(bk)+136)) = dK
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+144)) = c0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	c1 = q + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+270)) = uint16(c1)
	goto a
Q:
	aA = 0
	aC = s
	aD = h
	aE = bu
	aF = ax
	a1 = cL
	bv = aA
	aB = aC
	bw = aD
	c = aE
	O = aF
	W = a1
ab:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(bw)+268)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+270)))
	if uint32(w) < 11 {
		goto ac
	}
	bx = b + 44
	if 5 <= uint32(j) {
		goto ad
	}
	u = 4
	n = j
	ae = bx
d:
	g = Fn1865(m, 320)
	a = m.M
	if g == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+270)))
	v = dh + (u ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(g)+270)) = uint16(v)
	bV = c + 4
	bW = 12
	aJ = u * bW
	bX = bV + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(bX)))
	cM = *(*int64)(unsafe.Add(a, uint32(bX)+4))
	bY = c + 136
	bZ = bY + aJ
	di = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = di
	dR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	if uint32(bW) <= uint32(v) {
		goto B
	}
	b0 = 12
	b1 = aJ + b0
	S = v * b0
	dj = base.B2i32(S == 0)
	if S == 0 {
		goto ae
	}
	base.MemoryCopy(m, g+4, bV+b1, S)
ae:
	if S == 0 {
		goto af
	}
	base.MemoryCopy(m, g+136, bY+b1, S)
af:
	*(*uint16)(unsafe.Add(a, uint32(c)+270)) = uint16(u)
	dS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dS
	dk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(g)+270)))
	o = aL + 1
	if 11 < uint32(aL) {
		goto x
	}
	if w-u != o {
		goto A
	}
	b2 = o << 2
	if b2 == 0 {
		goto ag
	}
	base.MemoryCopy(m, g+272, c+u<<2+276, b2)
ag:
	b3 = 3
	b4 = o & b3
	if uint32(aL) < uint32(b3) {
		aM = 0
		goto ah
	}
	x = 3
	C = g + 284
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(C+-12)))
	dl = x + -3
	*(*uint16)(unsafe.Add(a, uint32(b5)+268)) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(b5))) = g
	b6 = *(*int32)(unsafe.Add(a, uint32(C+-8)))
	dm = x + -2
	*(*uint16)(unsafe.Add(a, uint32(b6)+268)) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(b6))) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(C+-4)))
	dn = x + -1
	*(*uint16)(unsafe.Add(a, uint32(b7)+268)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(b7))) = g
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*uint16)(unsafe.Add(a, uint32(b8)+268)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b8))) = g
	b9 = x + 4
	if 0-o&28+b9 != 3 {
		x = b9
		C = C + 16
		goto ai
	}
	if b4 == 0 {
		goto aj
	}
	aM = x + 1
ah:
	aN = aM
	ca = b4
	aO = g + aM<<2 + 272
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*uint16)(unsafe.Add(a, uint32(cb)+268)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(cb))) = g
	cc = ca + -1
	if cc != 0 {
		aN = aN + 1
		ca = cc
		aO = aO + 4
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	dT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	cd = i + 4
	aP = n * 12
	T = cd + aP
	ce = 1
	D = n + ce
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i)+270)))
	dp = U + ce
	if uint32(n) < uint32(U) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(T))) = O
	cf = i + aP
	dU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(cf)+136)) = dU
	dq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cf)+144)) = dq
l:
	*(*uint16)(unsafe.Add(a, uint32(i)+270)) = uint16(dp)
	cn = 2
	*(*int32)(unsafe.Add(a, uint32(i+D<<(uint(cn)%32))+272)) = aB
	co = U + cn
	if uint32(co) <= uint32(D) {
		goto m
	}
	cp = U - n
	cq = (cp + 1) & 3
	if cq == 0 {
		aT = D
		goto am
	}
	aR = D
	aS = i + n<<2 + 276
	cr = cq
an:
	cs = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*uint16)(unsafe.Add(a, uint32(cs)+268)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(cs))) = i
	ct = aR + 1
	cu = cr + -1
	if cu != 0 {
		aR = ct
		aS = aS + 4
		cr = cu
		goto an
	}
	aT = ct
am:
	if uint32(cp) < 3 {
		goto m
	}
	E = aT
	F = i + aT<<2 + 284
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(F+-12)))
	*(*uint16)(unsafe.Add(a, uint32(cv)+268)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(cv))) = i
	cw = *(*int32)(unsafe.Add(a, uint32(F+-8)))
	dt = E + 1
	*(*uint16)(unsafe.Add(a, uint32(cw)+268)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(cw))) = i
	cx = *(*int32)(unsafe.Add(a, uint32(F+-4)))
	du = E + 2
	*(*uint16)(unsafe.Add(a, uint32(cx)+268)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(cx))) = i
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	dv = E + 3
	*(*uint16)(unsafe.Add(a, uint32(cy)+268)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(cy))) = i
	cz = E + 4
	if co != cz {
		E = cz
		F = F + 16
		goto ao
	}
m:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dw
	dW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	if aK == -1 {
		goto a
	}
	cA = bv + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if cB == 0 {
		cG = cA
		cH = aK
		af = g
		cQ = cM
		goto g
	}
	aA = cA
	aC = g
	aD = c
	aE = cB
	aF = aK
	a1 = cM
	bv = aA
	aB = aC
	bw = aD
	c = aE
	O = aF
	W = a1
	goto ab
ad:
	switch j + -5 {
	case 0:
		u = j
		n = j
		ae = bx
		goto d
	case 1:
		goto ap
	default:
	}
	u = 6
	n = j + -7
	ae = b + 40
	goto d
ac:
	by = c + 136
	bz = j * 12
	P = by + bz
	bA = c + 4
	Q = bA + bz
	bB = 1
	z = j + bB
	da = w + bB
	if uint32(j) < uint32(w) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	dP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(P))) = dP
	db = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = db
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+270)) = uint16(da)
	bI = 2
	*(*int32)(unsafe.Add(a, uint32(c+z<<(uint(bI)%32))+272)) = aB
	bJ = w + bI
	if uint32(bJ) <= uint32(z) {
		goto a
	}
	bK = w - j
	bL = (bK + 1) & 3
	if bL == 0 {
		aI = z
		goto ar
	}
	aG = c + j<<2 + 276
	bM = bL
	aH = z
as:
	bN = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*uint16)(unsafe.Add(a, uint32(bN)+268)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(bN))) = c
	bO = aH + 1
	bP = bM + -1
	if bP != 0 {
		aG = aG + 4
		bM = bP
		aH = bO
		goto as
	}
	aI = bO
ar:
	if uint32(bK) < 3 {
		goto a
	}
	A = aI<<2 + c + 284
	B = aI
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(A+-12)))
	*(*uint16)(unsafe.Add(a, uint32(bQ)+268)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	bR = *(*int32)(unsafe.Add(a, uint32(A+-8)))
	de = B + 1
	*(*uint16)(unsafe.Add(a, uint32(bR)+268)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(bR))) = c
	bS = *(*int32)(unsafe.Add(a, uint32(A+-4)))
	df = B + 2
	*(*uint16)(unsafe.Add(a, uint32(bS)+268)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(bS))) = c
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = B + 3
	*(*uint16)(unsafe.Add(a, uint32(bT)+268)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(bT))) = c
	bU = B + 4
	if bJ != bU {
		A = A + 16
		B = bU
		goto at
	}
	goto a
aq:
	bC = 12
	bD = z * bC
	bE = w - j
	R = bE * bC
	dc = base.B2i32(R == 0)
	if R == 0 {
		goto au
	}
	base.MemoryCopy(m, bA+bD, Q, R)
au:
	if R == 0 {
		goto av
	}
	base.MemoryCopy(m, by+bD, P, R)
av:
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(P))) = dQ
	dd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dd
	bF = bE << 2
	if bF == 0 {
		goto n
	}
	bG = c + 272
	bH = 2
	base.MemoryCopy(m, bG+j<<(uint(bH)%32)+8, bG+z<<(uint(bH)%32), bF)
	goto n
ap:
	u = 5
	n = 0
	ae = b + 40
	goto d
al:
	cg = 12
	ch = D * cg
	ci = U - n
	V = ci * cg
	dr = base.B2i32(V == 0)
	if V == 0 {
		goto aw
	}
	base.MemoryCopy(m, cd+ch, T, V)
aw:
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(T))) = O
	cj = i + 136
	aQ = cj + aP
	if V == 0 {
		goto ax
	}
	base.MemoryCopy(m, cj+ch, aQ, V)
ax:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ds
	dV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = dV
	ck = ci << 2
	if ck == 0 {
		goto l
	}
	cl = i + 272
	cm = 2
	base.MemoryCopy(m, cl+n<<(uint(cm)%32)+8, cl+D<<(uint(cm)%32), ck)
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	cN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cN | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cN | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	cO = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cO | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cO | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	cP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cP | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cP | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cH
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+270)) = uint16(cK)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+136)) = dZ
	dF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = dF
	*(*int32)(unsafe.Add(a, uint32(k)+276)) = af
	*(*uint16)(unsafe.Add(a, uint32(af)+268)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	goto a
u:
	Fn80(m, 1070412, 43, 1088976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bI, ae, bJ, bK, f6, f7, bL, f8, bM, bN, f9, ga, gb, bO, af int32
	var ag, ah, bP, bQ, bR, bS, bT, ai, aj, gc, gd, ge, ak, al, am, an int32
	var bU, z, gf, bV, ao, ap, aq, bW, bX, gg, gh, bY, p, q, bZ, A int32
	var ar, b0, c, d, B, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, as int32
	var cb, cc, gi, gj, gk, gl, gm, gn, gp, cd, ce, at, au, C, av, gq int32
	var aw, cf, D, cg, ch, gr, E, F, i, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, gs, gt, gu, gv, gw, gx, gy int32
	var cy, cz, ax, ay, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, az, cK int32
	var cL, gz, gA, gB, gC, gD, gE, gF, cM, cN, aA, aB, G, aC, gG, aD int32
	var cO, H, cP, cQ, gH, I, J, j, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, gI, gJ, gK, gL, gM, gN, gO, c7 int32
	var c8, aE, aF, gP, c9, aG, aH, da, K, gQ, db, aI, aJ, aK, dc, dd int32
	var gR, gS, de, r, s, e, L, aL, df, f, N, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, aM, dr, ds, gT, gU, gV, gW, gX, gY, gZ int32
	var dt, du, aN, aO, O, aP, g0, aQ, dv, P, dw, dx, g1, Q, R, k int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var g2, g3, g4, g5, g6, g7, g8, dO, dP, aR, aS, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, aT, d0, d1, g9, ha, hb, hc, hd, he, hf, d2 int32
	var d3, aU, aV, S, aW, hg, d4, aX, T, d5, d6, hh, l, U, V, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var hi, hj, hk, hl, hm, hn, ho, eo, ep, aY, aZ, a0, eq, hp, er, hq int32
	var es, a1, a2, et, W, hr, eu, a3, a4, a5, ev, ew, hs, ht, ex, t int32
	var u, ey, X, g, a6, Y, ez, h, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a7, eK, eL, hu, hv, hw, hx, hy, hz, hA, eM, eN, a8, Z int32
	var a9, ba, hB, bb, eO, aa, eP, eQ, hC, v, w, n, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, hD, hE, hF, hG int32
	var hH, hI, hJ, e7, e8, bc, bd, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, be, fj, fk, hK, hL, hM, hN, hO, hP, hQ, fl, fm, bf, bg, ab int32
	var bh, hR, bi, fn, ac, fo, fp, hS, x, y, o, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, hT, hU, hV, hW int32
	var hX, hY, hZ, fH, fI, bj, bk, bl, bm, fJ, h0, h1, h2, bn, bo, bp int32
	var fK, fL, fM, fN, fO, bq, fP, h3, fQ, br, bs, fR, bt, h4, bu, h5 int32
	var h6, h7, bv, bw, bx, fS, fT, fU, fV, fW, by, bz, h8, h9, ia, bA int32
	var bB, bC, bD, fX, fY, ib, ic, bE, bF, bG, fZ, f0, f1, f2, f3, bH int32
	var b, f4, f5 int32
	var id, ie int64
	ad = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bI < ad {
		goto r
	}
	ae = 3
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bJ < 0 {
		goto t
	}
	bK = 3
u:
	if ae != bK {
		b = ad
		goto a
	}
	switch ae {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	return base.B2i32(f6 == f7)
a:
	return b
r:
	ae = bI ^ -2147483648
	goto s
t:
	bK = bJ ^ -2147483648
	goto u
E:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = 0
	if bt == bE {
		bH = bE
		goto b
	}
	bF = ib
	bG = ic
	fZ = bt
R:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if f0 != f1 {
		goto S
	}
	f2 = 1
	f3 = fZ + -1
	if f3 != 0 {
		bF = bF + f2
		bG = bG + f2
		fZ = f3
		goto R
	}
	bH = bE
b:
	return base.B2i32(bH == 0)
y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bz != h8 {
		b = 0
		goto a
	}
	if bz != 0 {
		goto T
	}
	return 1
w:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bu != h5 {
		b = 0
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = 0
	if bu == bv {
		by = bv
		goto c
	}
	bw = h6
	bx = h7
	fS = bu
U:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if fT != fU {
		goto V
	}
	fV = 1
	fW = fS + -1
	if fW != 0 {
		bw = bw + fV
		bx = bx + fV
		fS = fW
		goto U
	}
	by = bv
c:
	return base.B2i32(by == 0)
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bt == h4 {
		goto Q
	}
	b = 0
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W != hr {
		b = 0
		goto a
	}
	eu = 1
	if W == 0 {
		b = eu
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 == 0 {
		b = eu
		goto a
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 != 0 {
		goto W
	}
	ev = a4
X:
	ew = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ex = base.B2i32(a5 != ew)
	t = a3
	u = a5
	ey = base.B2i32(a3 != a4)
	X = a4
	g = hs
	a6 = ev
	Y = ew
	ez = W
	h = ht
Y:
	if ey&1 == 0 {
		goto G
	}
	if Y == 0 {
		goto Z
	}
	Z = Y
	a9 = g
	ba = t
aa:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+314)))
	if uint32(hB) <= uint32(a9) {
		goto ab
	}
	v = Z
	w = a9
	n = ba
ac:
	if n != 0 {
		goto ad
	}
	bc = w + 1
	bd = v
d:
	if a6 != 0 {
		goto ae
	}
	return 1
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K != gQ {
		b = 0
		goto a
	}
	db = 1
	if K == 0 {
		b = db
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		b = db
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aK != 0 {
		goto af
	}
	dc = aJ
ag:
	dd = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = base.B2i32(aI != aJ)
	r = aI
	s = aK
	e = gS
	L = aJ
	aL = dc
	df = K
	f = gR
	N = dd
	dg = base.B2i32(aK != dd)
ah:
	if de&1 == 0 {
		goto K
	}
	if L == 0 {
		goto ai
	}
	aO = f
	O = L
	aP = r
aj:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+358)))
	if uint32(g0) <= uint32(aO) {
		goto ak
	}
	Q = O
	R = aO
	k = aP
al:
	if k != 0 {
		goto am
	}
	aR = Q
	aS = R + 1
e:
	if aL != 0 {
		goto an
	}
	return 1
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != gf {
		b = 0
		goto a
	}
	bV = 1
	if z == 0 {
		b = bV
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao == 0 {
		b = bV
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aq != 0 {
		goto ao
	}
	bW = ap
ap:
	bX = 0
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = base.B2i32(ao != ap)
	p = ao
	q = aq
	bZ = z
	A = ap
	ar = bW
	b0 = base.B2i32(aq != bX)
	c = gg
	d = gh
	B = bX
aq:
	if bY&1 == 0 {
		goto O
	}
	if A == 0 {
		goto ar
	}
	au = c
	C = A
	av = p
as:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(C)+182)))
	if uint32(gq) <= uint32(au) {
		goto at
	}
	E = C
	F = au
	i = av
au:
	if i != 0 {
		goto av
	}
	ax = E
	ay = F + 1
f:
	if ar != 0 {
		goto aw
	}
	return 1
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != gc {
		b = 0
		goto a
	}
	if aj != 0 {
		goto ax
	}
	return 1
x:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bL != f8 {
		b = ad
		goto a
	}
	bM = 1
	if bL == bM {
		b = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bN != f9 {
		b = 0
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = bN << 2
	af = 0
	if bO == af {
		ai = af
		goto g
	}
	ag = ga
	ah = gb
	bP = bO
ay:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bQ != bR {
		goto az
	}
	bS = 1
	bT = bP + -1
	if bT != 0 {
		ag = ag + bS
		ah = ah + bS
		bP = bT
		goto ay
	}
	ai = af
g:
	return base.B2i32(ai == 0)
v:
	id = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(id == ie)
az:
	ai = bQ - bR
	goto g
ax:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = aj + -1
	al = gd
	am = ge
aA:
	an = Fn763(m, al, am)
	a = m.M
	if an == 0 {
		b = an
		goto a
	}
	bU = 16
	if ak != 0 {
		ak = ak + -1
		al = al + bU
		am = am + bU
		goto aA
	}
	b = an
	goto a
ao:
	bW = z
	goto ap
aB:
	return 0
ar:
	b1 = 0
	if c == b1 {
		at = p
		goto h
	}
	b2 = c & 7
	if b2 == 0 {
		ca = c
		as = p
		goto aC
	}
	b3 = c
	b4 = b2
	b5 = p
aD:
	b6 = -1
	b7 = b3 + b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b5)+184))
	b9 = b4 + b6
	if b9 != 0 {
		b3 = b7
		b4 = b9
		b5 = b8
		goto aD
	}
	ca = b7
	as = b8
aC:
	if uint32(c) < 8 {
		at = as
		goto h
	}
	cb = ca
	cc = as
aE:
	gi = *(*int32)(unsafe.Add(a, uint32(cc)+184))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+184))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+184))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+184))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+184))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+184))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+184))
	cd = *(*int32)(unsafe.Add(a, uint32(gp)+184))
	ce = cb + -8
	if ce != 0 {
		cb = ce
		cc = cd
		goto aE
	}
	at = cd
h:
	au = b1
	C = at
	av = 0
	goto as
at:
	aw = C
	cf = av
aF:
	D = *(*int32)(unsafe.Add(a, uint32(aw)+176))
	if D == 0 {
		goto P
	}
	cg = cf + 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+180)))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(D)+182)))
	if uint32(gr) <= uint32(ch) {
		aw = D
		cf = cg
		goto aF
	}
	E = D
	F = ch
	i = cg
	goto au
av:
	ci = E + F<<2 + 188
	cj = i & 7
	if cj != 0 {
		goto aG
	}
	cs = i
	ct = ci
	cu = A
aH:
	cv = 0
	if uint32(i) < 8 {
		ax = cu
		ay = cv
		goto f
	}
	cw = cs
	cx = ct
aI:
	gs = *(*int32)(unsafe.Add(a, uint32(cx)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+184))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+184))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+184))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+184))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+184))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+184))
	cy = *(*int32)(unsafe.Add(a, uint32(gy)+184))
	cz = cw + -8
	if cz != 0 {
		cw = cz
		cx = cy + 184
		goto aI
	}
	ax = cy
	ay = cv
	goto f
aG:
	ck = i
	cl = ci
	cm = cj
aJ:
	cn = -1
	co = ck + cn
	cp = *(*int32)(unsafe.Add(a, uint32(cl)))
	cq = cp + 184
	cr = cm + cn
	if cr != 0 {
		ck = co
		cl = cq
		cm = cr
		goto aJ
	}
	cs = co
	ct = cq
	cu = cp
	goto aH
aw:
	if b0&1 == 0 {
		goto M
	}
	if B == 0 {
		goto aK
	}
	aB = d
	G = B
	aC = q
aL:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(G)+182)))
	if uint32(gG) <= uint32(aB) {
		goto aM
	}
	I = aB
	J = G
	j = aC
aN:
	if j != 0 {
		goto aO
	}
	aE = I + 1
	aF = J
i:
	gP = Fn763(m, E+F<<4, J+I<<4)
	a = m.M
	if gP == 0 {
		goto aB
	}
	c9 = -1
	aG = 0
	aH = 1
	da = bZ + c9
	if da == aG {
		b = aH
		goto a
	}
	bY = aH
	p = aG
	q = aG
	bZ = da
	A = ax
	ar = ar + c9
	b0 = aH
	c = ay
	d = aE
	B = aF
	goto aq
aK:
	cA = 0
	if d == cA {
		aA = q
		goto j
	}
	cB = d & 7
	if cB == 0 {
		cJ = d
		az = q
		goto aP
	}
	cC = d
	cD = q
	cE = cB
aQ:
	cF = -1
	cG = cC + cF
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+184))
	cI = cE + cF
	if cI != 0 {
		cC = cG
		cD = cH
		cE = cI
		goto aQ
	}
	cJ = cG
	az = cH
aP:
	if uint32(d) < 8 {
		aA = az
		goto j
	}
	cK = cJ
	cL = az
aR:
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+184))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+184))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+184))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+184))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+184))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+184))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+184))
	cM = *(*int32)(unsafe.Add(a, uint32(gF)+184))
	cN = cK + -8
	if cN != 0 {
		cK = cN
		cL = cM
		goto aR
	}
	aA = cM
j:
	aB = cA
	G = aA
	aC = 0
	goto aL
aM:
	aD = G
	cO = aC
aS:
	H = *(*int32)(unsafe.Add(a, uint32(aD)+176))
	if H == 0 {
		goto N
	}
	cP = cO + 1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+180)))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(H)+182)))
	if uint32(gH) <= uint32(cQ) {
		aD = H
		cO = cP
		goto aS
	}
	I = cQ
	J = H
	j = cP
	goto aN
aO:
	cR = J + I<<2 + 188
	cS = j & 7
	if cS != 0 {
		goto aT
	}
	c1 = j
	c2 = cR
	c3 = B
aU:
	c4 = 0
	if uint32(j) < 8 {
		aE = c4
		aF = c3
		goto i
	}
	c5 = c1
	c6 = c2
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(c6)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+184))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+184))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+184))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+184))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+184))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+184))
	c7 = *(*int32)(unsafe.Add(a, uint32(gO)+184))
	c8 = c5 + -8
	if c8 != 0 {
		c5 = c8
		c6 = c7 + 184
		goto aV
	}
	aE = c4
	aF = c7
	goto i
aT:
	cT = j
	cU = cS
	cV = cR
aW:
	cW = -1
	cX = cT + cW
	cY = *(*int32)(unsafe.Add(a, uint32(cV)))
	cZ = cY + 184
	c0 = cU + cW
	if c0 != 0 {
		cT = cX
		cU = c0
		cV = cZ
		goto aW
	}
	c1 = cX
	c2 = cZ
	c3 = cY
	goto aU
af:
	dc = K
	goto ag
ai:
	dh = 0
	if f == dh {
		aN = r
		goto k
	}
	di = f & 7
	if di == 0 {
		dq = f
		aM = r
		goto aX
	}
	dj = f
	dk = di
	dl = r
aY:
	dm = -1
	dn = dj + dm
	do = *(*int32)(unsafe.Add(a, uint32(dl)+360))
	dp = dk + dm
	if dp != 0 {
		dj = dn
		dk = dp
		dl = do
		goto aY
	}
	dq = dn
	aM = do
aX:
	if uint32(f) < 8 {
		aN = aM
		goto k
	}
	dr = dq
	ds = aM
aZ:
	gT = *(*int32)(unsafe.Add(a, uint32(ds)+360))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+360))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+360))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+360))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+360))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+360))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+360))
	dt = *(*int32)(unsafe.Add(a, uint32(gZ)+360))
	du = dr + -8
	if du != 0 {
		dr = du
		ds = dt
		goto aZ
	}
	aN = dt
k:
	aO = dh
	O = aN
	aP = 0
	goto aj
ak:
	aQ = O
	dv = aP
a0:
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+352))
	if P == 0 {
		goto L
	}
	dw = dv + 1
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+356)))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+358)))
	if uint32(g1) <= uint32(dx) {
		aQ = P
		dv = dw
		goto a0
	}
	Q = P
	R = dx
	k = dw
	goto al
am:
	dy = Q + R<<2 + 364
	dz = k & 7
	if dz != 0 {
		goto a1
	}
	dI = k
	dJ = dy
	dK = L
a2:
	dL = 0
	if uint32(k) < 8 {
		aR = dK
		aS = dL
		goto e
	}
	dM = dI
	dN = dJ
a3:
	g2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+360))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+360))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+360))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+360))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+360))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+360))
	dO = *(*int32)(unsafe.Add(a, uint32(g8)+360))
	dP = dM + -8
	if dP != 0 {
		dM = dP
		dN = dO + 360
		goto a3
	}
	aR = dO
	aS = dL
	goto e
a1:
	dA = k
	dB = dy
	dC = dz
a4:
	dD = -1
	dE = dA + dD
	dF = *(*int32)(unsafe.Add(a, uint32(dB)))
	dG = dF + 360
	dH = dC + dD
	if dH != 0 {
		dA = dE
		dB = dG
		dC = dH
		goto a4
	}
	dI = dE
	dJ = dG
	dK = dF
	goto a2
an:
	if dg&1 == 0 {
		goto I
	}
	if N == 0 {
		goto a5
	}
	aV = s
	S = N
	aW = e
a6:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(S)+358)))
	if uint32(hg) <= uint32(aW) {
		goto a7
	}
	l = aV
	U = S
	V = aW
a8:
	d7 = Q + R<<4
	if l != 0 {
		goto a9
	}
	aY = V + 1
	aZ = U
l:
	a0 = 0
	eq = U + V<<4
	hp = Fn763(m, d7, eq)
	a = m.M
	if hp == a0 {
		b = a0
		goto a
	}
	er = 176
	hq = Fn763(m, d7+er, eq+er)
	a = m.M
	if hq == 0 {
		b = a0
		goto a
	}
	es = -1
	a1 = 0
	a2 = 1
	et = df + es
	if et == a1 {
		b = a2
		goto a
	}
	de = a2
	r = a1
	s = a1
	e = aY
	L = aR
	aL = aL + es
	df = et
	f = aS
	N = aZ
	dg = a2
	goto ah
a5:
	dQ = 0
	if e == dQ {
		aU = s
		goto m
	}
	dR = e & 7
	if dR == 0 {
		dZ = e
		aT = s
		goto ba
	}
	dS = dR
	dT = e
	dU = s
bb:
	dV = -1
	dW = dT + dV
	dX = *(*int32)(unsafe.Add(a, uint32(dU)+360))
	dY = dS + dV
	if dY != 0 {
		dS = dY
		dT = dW
		dU = dX
		goto bb
	}
	dZ = dW
	aT = dX
ba:
	if uint32(e) < 8 {
		aU = aT
		goto m
	}
	d0 = dZ
	d1 = aT
bc:
	g9 = *(*int32)(unsafe.Add(a, uint32(d1)+360))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+360))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+360))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+360))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+360))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+360))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+360))
	d2 = *(*int32)(unsafe.Add(a, uint32(hf)+360))
	d3 = d0 + -8
	if d3 != 0 {
		d0 = d3
		d1 = d2
		goto bc
	}
	aU = d2
m:
	aV = 0
	S = aU
	aW = dQ
	goto a6
a7:
	d4 = aV
	aX = S
bd:
	T = *(*int32)(unsafe.Add(a, uint32(aX)+352))
	if T == 0 {
		goto J
	}
	d5 = d4 + 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+356)))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(T)+358)))
	if uint32(hh) <= uint32(d6) {
		d4 = d5
		aX = T
		goto bd
	}
	l = d5
	U = T
	V = d6
	goto a8
a9:
	d8 = U + V<<2 + 364
	d9 = l & 7
	if d9 != 0 {
		goto be
	}
	ei = l
	ej = d8
	ek = N
bf:
	el = 0
	if uint32(l) < 8 {
		aY = el
		aZ = ek
		goto l
	}
	em = ei
	en = ej
bg:
	hi = *(*int32)(unsafe.Add(a, uint32(en)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+360))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+360))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+360))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+360))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+360))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+360))
	eo = *(*int32)(unsafe.Add(a, uint32(ho)+360))
	ep = em + -8
	if ep != 0 {
		em = ep
		en = eo + 360
		goto bg
	}
	aY = el
	aZ = eo
	goto l
be:
	ea = l
	eb = d9
	ec = d8
bh:
	ed = -1
	ee = ea + ed
	ef = *(*int32)(unsafe.Add(a, uint32(ec)))
	eg = ef + 360
	eh = eb + ed
	if eh != 0 {
		ea = ee
		eb = eh
		ec = eg
		goto bh
	}
	ei = ee
	ej = eg
	ek = ef
	goto bf
W:
	ev = W
	goto X
Z:
	eA = 0
	if g == eA {
		a8 = t
		goto n
	}
	eB = g & 7
	if eB == 0 {
		eJ = g
		a7 = t
		goto bi
	}
	eC = g
	eD = eB
	eE = t
bj:
	eF = -1
	eG = eC + eF
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+320))
	eI = eD + eF
	if eI != 0 {
		eC = eG
		eD = eI
		eE = eH
		goto bj
	}
	eJ = eG
	a7 = eH
bi:
	if uint32(g) < 8 {
		a8 = a7
		goto n
	}
	eK = eJ
	eL = a7
bk:
	hu = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+320))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+320))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+320))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+320))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+320))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	eM = *(*int32)(unsafe.Add(a, uint32(hA)+320))
	eN = eK + -8
	if eN != 0 {
		eK = eN
		eL = eM
		goto bk
	}
	a8 = eM
n:
	Z = a8
	a9 = eA
	ba = 0
	goto aa
ab:
	bb = Z
	eO = ba
bl:
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+176))
	if aa == 0 {
		goto H
	}
	eP = eO + 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+312)))
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+314)))
	if uint32(hC) <= uint32(eQ) {
		bb = aa
		eO = eP
		goto bl
	}
	v = aa
	w = eQ
	n = eP
	goto ac
ad:
	eR = v + w<<2 + 324
	eS = n & 7
	if eS != 0 {
		goto bm
	}
	e1 = n
	e2 = eR
	e3 = Y
bn:
	e4 = 0
	if uint32(n) < 8 {
		bc = e4
		bd = e3
		goto d
	}
	e5 = e1
	e6 = e2
bo:
	hD = *(*int32)(unsafe.Add(a, uint32(e6)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+320))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+320))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+320))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+320))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+320))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+320))
	e7 = *(*int32)(unsafe.Add(a, uint32(hJ)+320))
	e8 = e5 + -8
	if e8 != 0 {
		e5 = e8
		e6 = e7 + 320
		goto bo
	}
	bc = e4
	bd = e7
	goto d
bm:
	eT = n
	eU = eR
	eV = eS
bp:
	eW = -1
	eX = eT + eW
	eY = *(*int32)(unsafe.Add(a, uint32(eU)))
	eZ = eY + 320
	e0 = eV + eW
	if e0 != 0 {
		eT = eX
		eU = eZ
		eV = e0
		goto bp
	}
	e1 = eX
	e2 = eZ
	e3 = eY
	goto bn
ae:
	if ex&1 == 0 {
		goto E
	}
	if X == 0 {
		goto bq
	}
	bg = h
	ab = X
	bh = u
br:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+314)))
	if uint32(hR) <= uint32(bg) {
		goto bs
	}
	x = bg
	y = ab
	o = bh
bt:
	fq = v + w*12
	if o != 0 {
		goto bu
	}
	bj = y
	bk = x + 1
o:
	bl = 0
	f4 = 188
	bm = *(*int32)(unsafe.Add(a, uint32(fq+f4)))
	fJ = y + x*12
	h0 = *(*int32)(unsafe.Add(a, uint32(fJ+f4)))
	if bm != h0 {
		b = bl
		goto a
	}
	f5 = 184
	h1 = *(*int32)(unsafe.Add(a, uint32(fq+f5)))
	h2 = *(*int32)(unsafe.Add(a, uint32(fJ+f5)))
	bn = 0
	if bm == bn {
		bq = bn
		goto p
	}
	bo = h1
	bp = h2
	fK = bm
bv:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if fL != fM {
		goto bw
	}
	fN = 1
	fO = fK + -1
	if fO != 0 {
		bo = bo + fN
		bp = bp + fN
		fK = fO
		goto bv
	}
	bq = bn
p:
	if bq != 0 {
		b = bl
		goto a
	}
	fP = 4
	h3 = Fn763(m, v+w<<(uint(fP)%32), y+x<<(uint(fP)%32))
	a = m.M
	if h3 == 0 {
		b = bl
		goto a
	}
	fQ = -1
	br = 0
	bs = 1
	fR = ez + fQ
	if fR == br {
		b = bs
		goto a
	}
	ex = bs
	t = br
	u = br
	ey = bs
	X = bj
	g = bc
	a6 = a6 + fQ
	Y = bd
	ez = fR
	h = bk
	goto Y
bq:
	e9 = 0
	if h == e9 {
		bf = u
		goto q
	}
	fa = h & 7
	if fa == 0 {
		fi = h
		be = u
		goto bx
	}
	fb = fa
	fc = h
	fd = u
by:
	fe = -1
	ff = fc + fe
	fg = *(*int32)(unsafe.Add(a, uint32(fd)+320))
	fh = fb + fe
	if fh != 0 {
		fb = fh
		fc = ff
		fd = fg
		goto by
	}
	fi = ff
	be = fg
bx:
	if uint32(h) < 8 {
		bf = be
		goto q
	}
	fj = fi
	fk = be
bz:
	hK = *(*int32)(unsafe.Add(a, uint32(fk)+320))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+320))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+320))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+320))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+320))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+320))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+320))
	fl = *(*int32)(unsafe.Add(a, uint32(hQ)+320))
	fm = fj + -8
	if fm != 0 {
		fj = fm
		fk = fl
		goto bz
	}
	bf = fl
q:
	bg = e9
	ab = bf
	bh = 0
	goto br
bs:
	bi = ab
	fn = bh
bA:
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+176))
	if ac == 0 {
		goto F
	}
	fo = fn + 1
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+312)))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+314)))
	if uint32(hS) <= uint32(fp) {
		bi = ac
		fn = fo
		goto bA
	}
	x = fp
	y = ac
	o = fo
	goto bt
bu:
	fr = y + x<<2 + 324
	fs = o & 7
	if fs != 0 {
		goto bB
	}
	fB = o
	fC = fr
	fD = X
bC:
	fE = 0
	if uint32(o) < 8 {
		bj = fD
		bk = fE
		goto o
	}
	fF = fB
	fG = fC
bD:
	hT = *(*int32)(unsafe.Add(a, uint32(fG)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+320))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+320))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+320))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+320))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+320))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+320))
	fH = *(*int32)(unsafe.Add(a, uint32(hZ)+320))
	fI = fF + -8
	if fI != 0 {
		fF = fI
		fG = fH + 320
		goto bD
	}
	bj = fH
	bk = fE
	goto o
bB:
	ft = o
	fu = fr
	fv = fs
bE:
	fw = -1
	fx = ft + fw
	fy = *(*int32)(unsafe.Add(a, uint32(fu)))
	fz = fy + 320
	fA = fv + fw
	if fA != 0 {
		ft = fx
		fu = fz
		fv = fA
		goto bE
	}
	fB = fx
	fC = fz
	fD = fy
	goto bC
bw:
	bq = fL - fM
	goto p
V:
	by = fT - fU
	goto c
T:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = bz + -1
	bB = h9
	bC = ia
bF:
	bD = Fn763(m, bB, bC)
	a = m.M
	if bD == 0 {
		b = bD
		goto a
	}
	fX = 0
	fY = 16
	if base.B2i32(bA != fX) == fX {
		b = bD
		goto a
	}
	bA = bA + -1
	bB = bB + fY
	bC = bC + fY
	goto bF
S:
	bH = f0 - f1
	goto b
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cO, b, a0, y, z, cP, h, ag, v, a1, N, ah, a2, cQ, ai, aj int32
	var ak, al, am, a3, a4, a5, a6, a7, V, an, a8, a9, ba, k, cR, cS int32
	var O, bb, bc, bd, ao, ap, G, be, bf, w, bg, bh, bi, bj, bk, aq int32
	var cT, W, r, A, x, cU, s, bl, ar, as, bm, bn, X, bo, cV, P int32
	var bp, B, at, bq, br, bs, bt, bu, bv, au, cW, cX, cY, bw, av, n int32
	var bx, aw, c, ax, by, ay, az, aA, Q, aB, i, C, bz, bA, R, bB int32
	var D, cZ, aC, aD, bC, bD, Y, bE, bF, bG, bH, bI, bJ, bK, bL, aE int32
	var bM, aF, bN, bO, bP, aG, H, I, bQ, bR, c0, bS, c1, bT, c2, bU int32
	var p, o, Z, g, c3, t, bV, bW, bX, aH, aI, bY, bZ, b0, aJ, u int32
	var b1, b2, b3, E, J, b4, c4, b5, c5, b6, c6, b7, b8, aK, aL, b9 int32
	var aM, ca, cb, c7, j, cc, S, cd, F, T, c8, aN, aO, ce, cf, aa int32
	var cg, ch, ci, cj, ck, cl, cm, cn, aP, aQ, co, cp, cq, cr, aR, K int32
	var L, cs, ct, c9, cu, da, cv, db, cw, dc, cx, dd, cy, de, q, cz int32
	var df, cA, aS, aT, dg, d, cB, aU, aV, dh, e, cC, aW, aX, di, f int32
	var cD, ab, cE, ac, cF, l, aY, cG, dj, cH, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, cI, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, U, aZ, dN, dO int64
	var dP, dQ, dR, dS, cJ, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, ad, cK, ae int64
	var cL, af, cM, cN, eh, ei, ej int64
	cO = m.G0
	b = cO - 144
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = a0
	ag = cP
p:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h)+402)))
	if v != 0 {
		goto q
	}
	k = v
e:
	if ag == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h+k<<2)+408))
	h = cR
	ag = ag + -1
	goto p
s:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 456, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 144
	return
a:
	dk = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dl + 1
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 0 {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn1865(m, 456)
	a = m.M
	if l == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l)+408)) = ac
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+402)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(l)+264)) = aY
	cG = cF + 1
	if cG == aY {
		goto s
	}
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(ac)+400)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(ac)+264)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if cE == cF {
		goto v
	}
	Fn92(m, 1096628, 97, 1096676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 408, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cC = 0
	aW = 12
	aX = 1082864
	di = m.G0
	f = di - 32
	m.G0 = f
	if uint32(aW) < uint32(u) {
		goto y
	}
	af = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cC) <= uint32(u) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = af | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn92(m, 1084312, 81, 1084352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cB = 0
	aU = 11
	aV = 1096508
	dh = m.G0
	e = dh - 32
	m.G0 = e
	if uint32(aU) < uint32(t) {
		goto C
	}
	ae = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cB) <= uint32(t) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ae | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 456, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cA = 0
	aS = 11
	aT = 1096508
	dg = m.G0
	d = dg - 32
	m.G0 = d
	if uint32(aS) < uint32(s) {
		goto G
	}
	ad = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(cA) <= uint32(s) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1632(m, 408, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = Fn1865(m, 408)
	a = m.M
	if q == 0 {
		goto w
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	*(*int32)(unsafe.Add(a, uint32(q)+264)) = cz
	df = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+402)) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(q)+276)) = de
	*(*int32)(unsafe.Add(a, uint32(q)+272)) = bb
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = bc
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = eg
	goto a
K:
	be = h + 268
	if uint32(v) < 11 {
		goto L
	}
	bf = b + 72
	if uint32(k) < 5 {
		W = bf
		r = k
		A = 4
		goto b
	}
	switch k + -5 {
	case 0:
		W = bf
		r = k
		A = k
		goto b
	case 1:
		goto M
	default:
	}
	W = b + 64
	r = k + -7
	A = 6
b:
	x = Fn1865(m, 408)
	a = m.M
	if x == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x)+264)) = 0
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+402)))
	s = cU + (A ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(x)+402)) = uint16(s)
	if 12 <= uint32(s) {
		goto F
	}
	bl = 12
	ar = be + A*bl
	cI = *(*int64)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bm = s * bl
	if bm == 0 {
		goto N
	}
	base.MemoryCopy(m, x+268, ar+12, bm)
N:
	bn = 24
	X = h + A*bn
	bo = s * bn
	if bo == 0 {
		goto O
	}
	base.MemoryCopy(m, x, X+24, bo)
O:
	*(*uint16)(unsafe.Add(a, uint32(h)+402)) = uint16(A)
	dy = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	dB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	P = *(*int32)(unsafe.Add(a, uint32(W)))
	bp = P + 268
	B = bp + r*12
	at = int32(*(*uint16)(unsafe.Add(a, uint32(P)+402)))
	if uint32(r) < uint32(at) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B))) = O
h:
	au = P + r*24
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(au))) = dG
	cW = at + 1
	*(*uint16)(unsafe.Add(a, uint32(P)+402)) = uint16(cW)
	dH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dJ
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cX
	if as == -1 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	dK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	bw = *(*int32)(unsafe.Add(a, uint32(h)+264))
	if bw != 0 {
		goto Q
	}
	cD = as
	ab = x
	cN = cI
	cE = 0
	goto g
c:
	G = ao + ap*24
	dm = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(G))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto f
i:
	ao = bd
	ap = l1
	goto c
o:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bc != -1 {
		goto J
	}
	bd = bb
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != -1 {
		goto K
	}
	bd = z
	goto i
R:
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == 0 {
		ao = h
		ap = N
		goto c
	}
	Fn1868(m, z)
	a = m.M
	ao = h
	ap = N
	goto c
q:
	a1 = 0
	N = a1
	ah = a1
S:
	a2 = h + ah
	cQ = *(*int32)(unsafe.Add(a, uint32(a2+272)))
	ai = *(*int32)(unsafe.Add(a, uint32(a2+276)))
	if uint32(y) < uint32(ai) {
		goto T
	}
	aj = ai
U:
	ak = 0
	if aj == ak {
		V = ak
		goto j
	}
	al = z
	am = cQ
	a3 = aj
V:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a4 != a5 {
		goto W
	}
	a6 = 1
	a7 = a3 + -1
	if a7 != 0 {
		al = al + a6
		am = am + a6
		a3 = a7
		goto V
	}
	V = ak
j:
	if V != 0 {
		goto X
	}
	an = y - ai
Y:
	a8 = 0
	a9 = (base.B2i32(a8 < an) - base.B2i32(an < a8)) & 255
	if a9 != 1 {
		goto Z
	}
	ba = ah + 12
	if v*12 != ba {
		N = N + 1
		ah = ba
		goto S
	}
	k = v
	goto e
Z:
	if a9 == 0 {
		goto R
	}
	k = N
	goto e
T:
	aj = y
	goto U
W:
	V = a4 - a5
	goto j
X:
	an = V
	goto Y
M:
	W = b + 64
	r = 0
	A = 5
	goto b
L:
	w = be + k*12
	if uint32(k) < uint32(v) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(w))) = O
k:
	aq = h + k*24
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = dx
	cT = v + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+402)) = uint16(cT)
	goto a
aa:
	bg = v - k
	bh = bg * 12
	if bh == 0 {
		goto ab
	}
	base.MemoryCopy(m, w+12, w, bh)
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	bi = bg * 24
	if bi == 0 {
		goto k
	}
	bj = 24
	bk = h + k*bj
	base.MemoryCopy(m, bk+bj, bk, bi)
	goto k
P:
	bq = at - r
	br = bq * 12
	if br == 0 {
		goto ac
	}
	bs = 12
	base.MemoryCopy(m, r*bs+bp+bs, B, br)
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B))) = O
	bt = bq * 24
	if bt == 0 {
		goto h
	}
	bu = 24
	bv = P + r*bu
	base.MemoryCopy(m, bv+bu, bv, bt)
	goto h
Q:
	av = b + 116
	n = b + 32 | 4
	aw = h
	ax = bw
	ay = 0
	aA = x
	aZ = cI
	aB = as
	bx = aw
	c = ax
	by = ay
	az = aA
	U = aZ
	Q = aB
ad:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+400)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+402)))
	if uint32(C) < 11 {
		goto ae
	}
	bz = b + 72
	if 5 <= uint32(i) {
		goto af
	}
	p = 4
	o = i
	Z = bz
d:
	g = Fn1865(m, 456)
	a = m.M
	if g == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = 0
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+402)))
	t = c3 + (p ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(g)+402)) = uint16(t)
	bV = c + 268
	bW = 12
	bX = bV + p*bW
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	cJ = *(*int64)(unsafe.Add(a, uint32(bX)+4))
	aI = c + p*24
	dT = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if uint32(bW) <= uint32(t) {
		goto B
	}
	bY = p + 1
	bZ = t * 12
	if bZ == 0 {
		goto ag
	}
	base.MemoryCopy(m, g+268, bV+bY*12, bZ)
ag:
	b0 = t * 24
	if b0 == 0 {
		goto ah
	}
	base.MemoryCopy(m, g, c+bY*24, b0)
ah:
	*(*uint16)(unsafe.Add(a, uint32(c)+402)) = uint16(p)
	dW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(av))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = dY
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+402)))
	u = aJ + 1
	if 11 < uint32(aJ) {
		goto x
	}
	if C-p != u {
		goto A
	}
	b1 = u << 2
	if b1 == 0 {
		goto ai
	}
	base.MemoryCopy(m, g+408, c+p<<2+412, b1)
ai:
	b2 = 3
	b3 = u & b2
	if uint32(aJ) < uint32(b2) {
		aK = 0
		goto aj
	}
	E = 3
	J = g + 420
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(J+-12)))
	c4 = E + -3
	*(*uint16)(unsafe.Add(a, uint32(b4)+400)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(b4)+264)) = g
	b5 = *(*int32)(unsafe.Add(a, uint32(J+-8)))
	c5 = E + -2
	*(*uint16)(unsafe.Add(a, uint32(b5)+400)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(b5)+264)) = g
	b6 = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	c6 = E + -1
	*(*uint16)(unsafe.Add(a, uint32(b6)+400)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(b6)+264)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(b7)+400)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b7)+264)) = g
	b8 = E + 4
	if 0-u&28+b8 != 3 {
		E = b8
		J = J + 16
		goto ak
	}
	if b3 == 0 {
		goto al
	}
	aK = E + 1
aj:
	aL = aK
	b9 = b3
	aM = g + aK<<2 + 408
am:
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint16)(unsafe.Add(a, uint32(ca)+400)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(ca)+264)) = g
	cb = b9 + -1
	if cb != 0 {
		aL = aL + 1
		b9 = cb
		aM = aM + 4
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	cc = j + 268
	S = cc + o*12
	cd = 1
	F = o + cd
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j)+402)))
	c8 = T + cd
	if uint32(o) < uint32(T) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	aN = j + o*24
	d2 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = d4
l:
	*(*uint16)(unsafe.Add(a, uint32(j)+402)) = uint16(c8)
	ck = 2
	*(*int32)(unsafe.Add(a, uint32(j+F<<(uint(ck)%32))+408)) = az
	cl = T + ck
	if uint32(cl) <= uint32(F) {
		goto m
	}
	cm = T - o
	cn = (cm + 1) & 3
	if cn == 0 {
		aR = F
		goto ao
	}
	aP = F
	aQ = j + o<<2 + 412
	co = cn
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*uint16)(unsafe.Add(a, uint32(cp)+400)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(cp)+264)) = j
	cq = aP + 1
	cr = co + -1
	if cr != 0 {
		aP = cq
		aQ = aQ + 4
		co = cr
		goto ap
	}
	aR = cq
ao:
	if uint32(cm) < 3 {
		goto m
	}
	K = aR
	L = j + aR<<2 + 420
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(L+-12)))
	*(*uint16)(unsafe.Add(a, uint32(cs)+400)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(cs)+264)) = j
	ct = *(*int32)(unsafe.Add(a, uint32(L+-8)))
	c9 = K + 1
	*(*uint16)(unsafe.Add(a, uint32(ct)+400)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(ct)+264)) = j
	cu = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	da = K + 2
	*(*uint16)(unsafe.Add(a, uint32(cu)+400)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(cu)+264)) = j
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	db = K + 3
	*(*uint16)(unsafe.Add(a, uint32(cv)+400)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(cv)+264)) = j
	cw = K + 4
	if cl != cw {
		K = cw
		L = L + 16
		goto aq
	}
m:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	if aH == -1 {
		goto a
	}
	cx = by + 1
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	eb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	cy = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if cy == 0 {
		cD = aH
		ab = g
		cN = cJ
		cE = cx
		goto g
	}
	aw = c
	ax = cy
	ay = cx
	aA = g
	aZ = cJ
	aB = aH
	bx = aw
	c = ax
	by = ay
	az = aA
	U = aZ
	Q = aB
	goto ad
af:
	switch i + -5 {
	case 0:
		p = i
		o = i
		Z = bz
		goto d
	case 1:
		goto ar
	default:
	}
	p = 6
	o = i + -7
	Z = b + 64
	goto d
ae:
	bA = c + 268
	R = bA + i*12
	bB = 1
	D = i + bB
	cZ = C + bB
	if uint32(i) < uint32(C) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	aC = c + i*24
	dN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = dP
n:
	*(*uint16)(unsafe.Add(a, uint32(c)+402)) = uint16(cZ)
	bI = 2
	*(*int32)(unsafe.Add(a, uint32(c+D<<(uint(bI)%32))+408)) = az
	bJ = C + bI
	if uint32(bJ) <= uint32(D) {
		goto a
	}
	bK = C - i
	bL = (bK + 1) & 3
	if bL == 0 {
		aG = D
		goto at
	}
	aE = c + i<<2 + 412
	bM = bL
	aF = D
au:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*uint16)(unsafe.Add(a, uint32(bN)+400)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(bN)+264)) = c
	bO = aF + 1
	bP = bM + -1
	if bP != 0 {
		aE = aE + 4
		bM = bP
		aF = bO
		goto au
	}
	aG = bO
at:
	if uint32(bK) < 3 {
		goto a
	}
	H = aG<<2 + c + 420
	I = aG
av:
	bQ = *(*int32)(unsafe.Add(a, uint32(H+-12)))
	*(*uint16)(unsafe.Add(a, uint32(bQ)+400)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(bQ)+264)) = c
	bR = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	c0 = I + 1
	*(*uint16)(unsafe.Add(a, uint32(bR)+400)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(bR)+264)) = c
	bS = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	c1 = I + 2
	*(*uint16)(unsafe.Add(a, uint32(bS)+400)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(bS)+264)) = c
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	c2 = I + 3
	*(*uint16)(unsafe.Add(a, uint32(bT)+400)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(bT)+264)) = c
	bU = I + 4
	if bJ != bU {
		H = H + 16
		I = bU
		goto av
	}
	goto a
as:
	aD = C - i
	bC = aD * 12
	if bC == 0 {
		goto aw
	}
	base.MemoryCopy(m, bA+D*12, R, bC)
aw:
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	bD = 24
	Y = c + i*bD
	bE = aD * bD
	if bE == 0 {
		goto ax
	}
	base.MemoryCopy(m, c+D*24, Y, bE)
ax:
	dQ = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dS
	bF = aD << 2
	if bF == 0 {
		goto n
	}
	bG = c + 408
	bH = 2
	base.MemoryCopy(m, bG+i<<(uint(bH)%32)+8, bG+D<<(uint(bH)%32), bF)
	goto n
ar:
	p = 5
	o = 0
	Z = b + 64
	goto d
an:
	aO = T - o
	ce = aO * 12
	if ce == 0 {
		goto ay
	}
	base.MemoryCopy(m, cc+F*12, S, ce)
ay:
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	cf = 24
	aa = j + o*cf
	cg = aO * cf
	if cg == 0 {
		goto az
	}
	base.MemoryCopy(m, j+F*24, aa, cg)
az:
	d5 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = d7
	ch = aO << 2
	if ch == 0 {
		goto l
	}
	ci = j + 408
	cj = 2
	base.MemoryCopy(m, ci+o<<(uint(cj)%32)+8, ci+F<<(uint(cj)%32), ch)
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	cK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cK | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cK | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ae | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	cL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cL | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cL | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = af | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aW
	cM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cM | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cM | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l)+272)) = cN
	*(*int32)(unsafe.Add(a, uint32(l)+268)) = cD
	cH = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+402)) = uint16(cH)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(l)+412)) = ab
	*(*uint16)(unsafe.Add(a, uint32(ab)+400)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(ab)+264)) = l
	goto a
u:
	Fn80(m, 1070412, 43, 1088976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var aC, b, g, c, h, z, o, I, d, J, K, L, N, O, P, Q int32
	var aD, aE, i, aF, R, S, T, U, V, W, aG, aH, j, aI, f, p int32
	var aJ, k, X, Y, aK, A, Z, B, aa, ab, C, r, ac, ad, ae, af int32
	var aL, aM, ag, aN, aO, D, q, ah, ai, E, s, aj, ak, al, am, an int32
	var aP, aQ, l, aR, ao, aS, aT, n, aU, aV, aW int32
	var e, aX, ap, aY, F, aq, ar, aZ, a0, a1, t, u int64
	var as, v, at, G, au, av, w, aw, ax, x, ay, H, az, aA, y, aB float64
	aC = m.G0
	b = aC - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(c) <= uint32(g) {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h+g))))
	if z == 46 {
		goto n
	}
	if z == 69 {
		goto d
	}
	if z == 101 {
		goto d
	}
m:
	if l2 == 0 {
		goto o
	}
	t = l3
	u = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
e:
	m.G0 = b + 64
	return
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	t = a1
	u = 0
	goto b
a:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aV == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto e
g:
	ax = base.F64_convert_i64_u(ar)
	ah = q >> 31
	ai = q ^ ah - ah
	if uint32(ai) < 309 {
		al = ai
		am = q
		H = ax
		goto p
	}
	E = q
	x = ax
q:
	if base.F64_eq(x, float64(0)) != 0 {
		y = x
		goto h
	}
	if -1 < E {
		goto r
	}
	ay = base.F64_div(x, float64(1e+308))
	s = E + 308
	aj = s >> 31
	ak = s ^ aj - aj
	if 309 <= uint32(ak) {
		E = s
		x = ay
		goto q
	}
	al = ak
	am = s
	H = ay
p:
	az = *(*float64)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[8])))
	if -1 < am {
		goto s
	}
	y = base.F64_div(H, az)
h:
	if l2 != 0 {
		goto t
	}
	aB = base.F64_neg(y)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto a
o:
	F = 0
	aq = F - l3
	if F <= aq {
		goto v
	}
	t = aq
	u = 2
	goto b
d:
	ag = 0
	Fn786(m, b+32, l1, l2, l3, ag)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aN == ag {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	goto e
n:
	o = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	if uint32(c) <= uint32(o) {
		T = o
		goto i
	}
	I = o - c
	e = l3
	d = 0
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+o+d))))
	K = J + -48
	L = K & 255
	if uint32(L) < 10 {
		goto x
	}
	N = g + d
	if d != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 13
	O = N + 2
	if uint32(c) < uint32(O) {
		goto z
	}
	P = O
A:
	Fn1543(m, b+24, h, c, P)
	a = m.M
	Q = b + 52
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = b + 32
	p = 0 - d
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(Y) <= uint32(X) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = X
C:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aK+A))))
	if 9 < uint32((Z+-48)&255) {
		goto D
	}
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	if Y != B {
		A = B
		goto C
	}
k:
	as = base.F64_convert_i64_u(e)
	aa = p >> 31
	ab = p ^ aa - aa
	if uint32(ab) < 309 {
		ae = p
		af = ab
		G = as
		goto E
	}
	C = p
	v = as
F:
	if base.F64_eq(v, float64(0)) != 0 {
		w = v
		goto l
	}
	if -1 < C {
		goto G
	}
	at = base.F64_div(v, float64(1e+308))
	r = C + 308
	ac = r >> 31
	ad = r ^ ac - ac
	if 309 <= uint32(ad) {
		C = r
		v = at
		goto F
	}
	ae = r
	af = ad
	G = at
E:
	au = *(*float64)(unsafe.Add(a, uint32(af<<3)+uint32(_consts[8])))
	if -1 < ae {
		goto H
	}
	w = base.F64_div(G, au)
l:
	if l2 != 0 {
		goto I
	}
	aw = base.F64_neg(w)
J:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
c:
	m.G0 = k + 16
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 5
	U = T + 1
	if uint32(c) < uint32(U) {
		goto K
	}
	V = U
L:
	Fn1543(m, b, h, c, V)
	a = m.M
	W = b + 52
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto M
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if I != 0 {
		D = c
		ar = ap
		q = I
		goto g
	}
	T = c
	goto i
x:
	if uint64(e) <= 1844674407370955160 {
		goto O
	}
	if e != 1844674407370955161 {
		goto j
	}
	if 5 < uint32(L) {
		goto j
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + d + 2
	ap = e*10 + base.I64_extend_i32_u(K)&255
	S = d + 1
	if g-c+1+S != 0 {
		e = ap
		d = S
		goto w
	}
	goto N
y:
	R = 0 - d
	if J|32 == 101 {
		goto P
	}
	D = N + 1
	ar = e
	q = R
	goto g
z:
	P = c
	goto A
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aF
	aX = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aX
	goto Q
P:
	Fn786(m, b+32, l1, l2, e, R)
	a = m.M
	goto a
K:
	V = c
	goto L
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aI
	aY = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aY
	goto R
S:
	Fn1558(m, f, l1, l2, e, p)
	a = m.M
	goto c
D:
	if Z|32 == 101 {
		goto S
	}
	goto k
H:
	av = base.F64_mul(G, au)
	if base.F64_ne(base.F64_abs(av), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		w = av
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 14
	aM = Fn1559(m, l1, k+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 14
	aL = Fn1559(m, l1, k+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
I:
	aw = w
	goto J
v:
	t = base.I64_reinterpret_f64(base.F64_convert_i64_u(l3)) | int64(-9223372036854775807-1)
	u = F
	goto b
s:
	aA = base.F64_mul(H, az)
	if base.F64_ne(base.F64_abs(aA), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = aA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 14
	Fn1543(m, b+8, h, c, D)
	a = m.M
	ao = b + 52
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto T
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 14
	Fn1543(m, b+16, h, c, D)
	a = m.M
	an = b + 52
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto U
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aR
	aZ = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aZ
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aS
	aU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aU
	a0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a0
	goto W
t:
	aB = y
	goto u
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, d, G, g, H, I, J, K, h, L, N, O, P, Q, i, R int32
	var S, j, T, U, V, W, X, k, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, l, al, am, an, ao, n, ap, aq, o, ar, as int32
	var at, p, au, av, aw, ax, ay, az, aA, q, aB, aC, aD, aE, r, aF int32
	var aG, s, aH, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, aS int32
	var aT, aU, aV, v, aW, aX, w, aY, aZ, a0, a1, x, a2, a3, y, a4 int32
	var a5, a6, z, a7, a8, a9, ba, bb, bc, A, bd, be, bf, bg, bh, bi int32
	var bj, B, bk, e, C, D, bl, bm, bn, bo, E, bp, bq, br, bs, b int32
	var f, bt, c, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	switch l2 + -2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
	case 10:
		goto l
	case 12:
		goto m
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(d)
	bt = m.G0
	c = bt - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1049835
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1097072
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn1865(m, 12)
	a = m.M
	if f != 0 {
		goto n
	}
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bW != 8244227547955553655 {
		goto b
	}
	b = 156
	goto a
p:
	E = 156
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bp^1650552421|(bq^1684368482) == 0 {
		b = E
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if br^1684104556|(bs^1867805540) != 0 {
		goto b
	}
	b = E
	goto a
q:
	D = 156
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bl^1635216481|(bm^29561) == 0 {
		b = D
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if bn^1699443311|(bo^28773) != 0 {
		goto b
	}
	b = D
	goto a
r:
	e = 156
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	bP = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bO^8021866907742201955|(bP^25965) == 0 {
		b = e
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = l1 + 8
	bR = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bQ^7809652371765950053|(bR^31084) == 0 {
		b = e
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	bT = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bS^7953753055838827885|(bT^25959) == 0 {
		b = e
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	bV = int64(*(*uint16)(unsafe.Add(a, uint32(l1+8))))
	if bU^7009403594062591091|(bV^29289) == 0 {
		b = e
		goto a
	}
	goto b
s:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bM != 7454972945794480753 {
		goto t
	}
	b = 154
	goto a
m:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1+6)))
	if base.B2i32(bK^5006151681834247527|(bL^8389754676365247865) == 0) == 0 {
		goto b
	}
	b = 153
	goto a
l:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(bI^8319401307751083105|(bJ^1867804757) == 0) == 0 {
		goto b
	}
	b = 152
	goto a
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = l1 + 4
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bj^1702064993|(bk^29810) != 0 {
		goto q
	}
	b = 151
	goto a
v:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bi != 1818845542 {
		goto b
	}
	b = 150
	goto a
w:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if base.B2i32(bG^8097838706803893619|(bH^115) == 0) == 0 {
		goto b
	}
	b = 149
	goto a
x:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bF != 8097838745542485363 {
		goto s
	}
	b = 148
	goto a
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bg^1114661229|(bh^121) != 0 {
		goto b
	}
	b = 147
	goto a
z:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = l1 + 4
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bc^1953261926|(bd^29285) != 0 {
		goto A
	}
	b = 145
	goto a
B:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if (ba^24941|(bb^112))&65535 != 0 {
		goto b
	}
	b = 144
	goto a
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = l1 + 4
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if a6^1936291941|(a7^29556) != 0 {
		goto D
	}
	b = 142
	goto a
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 != 1937335659 {
		goto v
	}
	b = 141
	goto a
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1 + 4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a3^1114924403|(a4^121) != 0 {
		goto y
	}
	b = 140
	goto a
G:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	w = l1 + 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (aX^25959|(aY^116))&65535 != 0 {
		goto H
	}
	b = 137
	goto a
I:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = l1 + 3
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if aV^1952541798|(aW^1852142708) != 0 {
		goto p
	}
	b = 136
	goto a
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = l1 + 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR^1684828006|(aS^108) != 0 {
		goto K
	}
	b = 134
	goto a
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ != 1684828006 {
		goto E
	}
	b = 133
	goto a
M:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aP != 28532 {
		goto b
	}
	b = 132
	goto a
N:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bE != 7310584018062701417 {
		goto x
	}
	b = 131
	goto a
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aO != 1702521203 {
		goto L
	}
	b = 130
	goto a
P:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(bC^7162257717568237161|(bD^116) == 0) == 0 {
		goto w
	}
	b = 129
	goto a
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aM^1869180533|(aN^110) != 0 {
		goto J
	}
	b = 128
	goto a
R:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if aK^1818458213|(aL^1701082476) != 0 {
		goto I
	}
	b = 127
	goto a
S:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bB != 8171065078009984371 {
		goto N
	}
	b = 126
	goto a
T:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aJ != 28265 {
		goto M
	}
	b = 125
	goto a
i:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bz != 8387236816213208944 {
		goto U
	}
	b = 123
	goto a
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aI != 1752459639 {
		goto O
	}
	b = 122
	goto a
k:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = l1 + 8
	by = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
	if base.B2i32(bx^7881667016097360230|(by^29541) == 0) == 0 {
		goto r
	}
	b = 121
	goto a
W:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = l1 + 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aG^1818585446|(aH^100) != 0 {
		goto Q
	}
	b = 120
	goto a
X:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = l1 + 3
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if aE^1768189545|(aF^1936024425) != 0 {
		goto R
	}
	b = 119
	goto a
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ay^1735288172|(az^26740) != 0 {
		goto Z
	}
	b = 116
	goto a
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw^1667853427|(ax^101) != 0 {
		goto W
	}
	b = 115
	goto a
ab:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au != 1684104552 {
		goto ac
	}
	b = 113
	goto a
j:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = l1 + 8
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(bv^4712281855195374962|(bw^116) == 0) == 0 {
		goto P
	}
	b = 112
	goto a
ad:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if (as^29806|(at^104))&65535 != 0 {
		goto G
	}
	b = 111
	goto a
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l1 + 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq^1735287154|(ar^101) != 0 {
		goto aa
	}
	b = 110
	goto a
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l1 + 4
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ao^1819309428|(ap^29541) != 0 {
		goto Y
	}
	b = 109
	goto a
ae:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if am != 1702127465 {
		goto af
	}
	b = 107
	goto a
ag:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	l = l1 + 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if (ak^26473|(al^116))&65535 != 0 {
		goto ad
	}
	b = 106
	goto a
ah:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj != 1702128745 {
		goto ae
	}
	b = 105
	goto a
ai:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if (ah^27753|(ai^116))&65535 != 0 {
		goto ag
	}
	b = 104
	goto a
aj:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if af^1768781161|(ag^1937075817) != 0 {
		goto X
	}
	b = 103
	goto a
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z != 1684300137 {
		goto al
	}
	b = 97
	goto a
am:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	k = l1 + 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if (X^25966|(Y^113))&65535 != 0 {
		goto ai
	}
	b = 96
	goto a
c:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if W != 29029 {
		goto T
	}
	b = 95
	goto a
an:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j = l1 + 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (S^28526|(T^116))&65535 != 0 {
		goto ao
	}
	b = 93
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = l1 + 3
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q^1769103734|(R^1953390953) != 0 {
		goto aj
	}
	b = 92
	goto a
ap:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (O^24909|(P^112))&65535 != 0 {
		goto an
	}
	b = 91
	goto a
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N != 1953720652 {
		goto ak
	}
	b = 90
	goto a
d:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	g = l1 + 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if (G^25939|(H^116))&65535 == 0 {
		b = 87
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if (I^25938|(J^99))&65535 == 0 {
		b = 88
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	h = l1 + 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (K^30036|(L^112))&65535 != 0 {
		goto ap
	}
	b = 89
	goto a
ao:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (U^26217|(V^102))&65535 != 0 {
		goto am
	}
	b = 94
	goto a
al:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 1651864425 {
		b = 98
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab == 1819635049 {
		b = 99
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac == 1986618473 {
		b = 100
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 1685024105 {
		b = 101
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae != 2003791977 {
		goto ah
	}
	b = 102
	goto a
af:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an != 1835365481 {
		goto ab
	}
	b = 108
	goto a
ac:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av != 1818845556 {
		goto V
	}
	b = 114
	goto a
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = l1 + 4
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aA^1701867617|(aB^25710) == 0 {
		b = 117
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if aC^1668181859|(aD^29793) != 0 {
		goto C
	}
	b = 118
	goto a
U:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bA != 8317701429086023523 {
		goto S
	}
	b = 124
	goto a
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aT^1684828006|(aU^114) != 0 {
		goto F
	}
	b = 135
	goto a
H:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if (aZ^25971|(a0^116))&65535 == 0 {
		b = 138
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	x = l1 + 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if (a1^30064|(a2^116))&65535 != 0 {
		goto B
	}
	b = 139
	goto a
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if a8^1634889574|(a9^27756) != 0 {
		goto z
	}
	b = 143
	goto a
A:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if be^1701602675|(bf^29795) != 0 {
		goto u
	}
	b = 146
	goto a
t:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bN != 8319401307751083105 {
		goto o
	}
	b = 155
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1093420
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = d + 16
	return
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.M
	var c, e, a, f, d int32
	c = 0
	e = m.G0
	a = e - 432
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+44)) = 4294967300
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1128811
	*(*int64)(unsafe.Add(b, uint32(a)+52)) = 25769803776
	*(*uint16)(unsafe.Add(b, uint32(a)+60)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	f = m.G0
	d = f - 16
	m.G0 = d
	Fn1664(m, d+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, ex, c, ao, bn, Y, ag, ey, ez, J, eA, eB, eC, cG, cH, bo int32
	var cI, bp, ah, eD, eE, eF, eG, K, eH, bq, eI, L, cJ, aF, cK, cL int32
	var cM, cN, ai, br, cO, aG, aH, aI, bs, bt, N, bu, eJ, cP, eK, eL int32
	var cQ, eM, cR, bv, x, aJ, aK, cS, cT, eN, bw, bx, eO, cU, eP, O int32
	var aL, aM, r, f, b, s, t, u, e, ap, g, v, cV, y, eQ, h int32
	var w, aN, eR, eS, aO, eT, Z, by, cW, eU, cX, bz, eV, eW, eX, eY int32
	var aq, bA, aP, bB, cY, aQ, eZ, aa, bC, cZ, e0, c0, bD, e1, e2, e3 int32
	var e4, e5, c1, c2, e6, c3, aR, e7, c4, c5, aS, c6, e8, c7, c8, e9 int32
	var fa, bE, fb, aT, fc, ab, bF, c9, fd, da, bG, fe, ff, fg, fh, db int32
	var dc, P, aj, ar, dd, aU, bH, aV, fi, ac, bI, de, fj, df, bJ, fk int32
	var fl, fm, fn, fo, dg, bK, fp, fq, dh, di, dj, bL, fr, dk, fs, Q int32
	var ft, fu, fv, aW, fw, ad, bM, dl, fx, dm, bN, fy, fz, fA, fB, dn int32
	var as, bO, do, bP, fC, dp, ak, bQ, fD, aX, ae, z, dq, dr, ds, dt int32
	var aY, du, dv, dw, bR, fE, dx, dy, bS, fF, bT, aZ, fG, dz, a0, R int32
	var bU, dA, dB, dC, bV, bW, bX, a1, dD, dE, dF, al, at, a2, dG, dH int32
	var dI, S, au, bY, a3, fH, a4, a5, bZ, fI, T, b0, fJ, dJ, fK, fL int32
	var dK, fM, dL, b1, A, a6, a7, dM, dN, fN, b2, b3, fO, af, B, H int32
	var dO, fP, b4, a8, fQ, dP, dQ, I, dR, dS, am, fR, av, b5, fS, b6 int32
	var b7, fT, aw, b8, b9, dT, ca, dU, cb, an, a9, ba, bb, cc, dV, cd int32
	var ce, dW, dX, cf, cg, ch, ci, ax, cj, ck, cl, cm, fU, U, cn, fV int32
	var dY, fW, fX, dZ, fY, d0, co, C, bc, bd, d1, d2, fZ, cp, cq, f0 int32
	var f1, V, f2, be, cr, cs, d3, f3, W, ct, f4, d4, f5, f6, d5, f7 int32
	var d6, cu, D, bf, bg, d7, d8, f8, cv, cw, f9, ay, az, aA, aB, i int32
	var d, j, k, l, n, o, p, q, F, ga, d9, ea, eb, ec, cx, aC int32
	var bh, X, gb, ed, gc, gd, ee, ge, ef, cy, E, bi, bj, eg, eh, gf int32
	var cz, cA, gg, G, gh, bk, aD, cB, cC, bl, cD, cE, ei, ej, cF, gi int32
	var ek, el int32
	var em, en, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, eo, ep int64
	var eq, bm, er, es, et, eu, ev, ew, gw, gx, gy, gz, gA int64
	_, _ = eR, fu
	aE = 0
	ex = m.G0
	c = ex - 128
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao == aE {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch ag & 7 {
	default:
	case 1:
		goto ax
	case 2, 3, 4:
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch ey {
	default:
	case 1:
		bo = 0
		cI = aE
		bp = aE
		goto ay
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cG = eB
	cH = eC
az:
	bo = 1
	cI = cG
	bp = cH
ay:
	if ao == 1 {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	switch ah & 7 {
	default:
	case 1:
		goto aB
	case 2, 3, 4:
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	switch eD {
	default:
	case 1:
		goto h
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto H
	}
	if bo == 0 {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ea = eF
	eb = eE
aC:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ec
	eo = 32
	ep = base.I64_extend_i32_u(cI)<<(uint(eo)%64) | base.I64_extend_i32_u(bp)
	eq = base.I64_extend_i32_u(eb)<<(uint(eo)%64) | base.I64_extend_i32_u(ea)
	if eq <= ep {
		goto I
	}
	cx = bp<<3 | 1
	bm = ep
aD:
	if uint64(bm+268435456) < 536870912 {
		goto aE
	}
	aC = Fn1865(m, 56)
	a = m.M
	if aC == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aC))) = 4294967297
	bh = aC + 8
aG:
	X = c + 80
	gb = *(*int32)(unsafe.Add(a, uint32(X)))
	switch gb {
	default:
	case 1:
		goto aH
	case 2:
		goto J
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(ee) <= 5 {
		cy = ee
		goto K
	}
aI:
	Fn748(m, X)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(X)))
	switch ge {
	default:
	case 1:
		goto i
	case 2:
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(ef) < 6 {
		cy = ef
		goto K
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cE = bl
	ei = cB
aK:
	ej = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ej&7 != 0 {
		goto L
	}
	cF = ej + -8
	gi = *(*int32)(unsafe.Add(a, uint32(cF)))
	ek = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ek
	*(*int32)(unsafe.Add(a, uint32(aD)+80)) = cF
	if ek != 0 {
		goto L
	}
	Fn244(m, aD+80)
	a = m.M
L:
	el = ei + -1
	if el != 0 {
		cE = cE + 4
		ei = el
		goto aK
	}
	if cC != 0 {
		Fn1868(m, bl)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	m.G0 = aD + 128
	return
a:
	gl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = gq
	F = Fn1865(m, 56)
	a = m.M
	if F == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(F))) = 4294967297
	gr = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(F)+36)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(d)+112))
	*(*int64)(unsafe.Add(a, uint32(F)+44)) = gv
	ga = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = ga
	if q != 0 {
		Fn1868(m, p)
		a = m.M
	}
	d9 = F + 8
	if o == 0 {
		bk = i
		aD = d
		cB = j
		cC = k
		bl = l
		cD = d9
		goto j
	}
	Fn1868(m, n)
	a = m.M
	bk = i
	aD = d
	cB = j
	cC = k
	bl = l
	cD = d9
	goto j
M:
	i = r
	d = b
	j = s
	k = t
	l = u
	n = 4
	o = 0
	p = h
	q = w
	goto a
b:
	Fn34(m, 4, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = l0
	f = ai
	b = c
	s = ao
	t = bn
	u = Y
	e = br
	ap = aL
	g = cO
	v = aF
	cV = base.B2i32(uint32(cK) < uint32(aF))
	y = cL
	eQ = cL << (uint(cK) % 32)
	h = cM
	w = cN
	aN = aM
e:
	switch ap {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
	switch v {
	default:
	case 1:
		i = r
		d = b
		j = s
		k = t
		l = u
		n = e
		o = g
		p = h
		q = w
		goto a
	case 2:
		goto aP
	}
	if y == f {
		goto aQ
	}
	S = f
	au = e
	bY = base.B2i32(uint32(y) < uint32(f))
	a3 = g
N:
	if bY&1 == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = au
		o = a3
		p = h
		q = w
		goto a
	}
	fH = base.B2i32(S == 0)
	if S == 0 {
		bZ = 4
		goto O
	}
	a4 = S << 2
	a5 = Fn1865(m, a4)
	a = m.M
	if a5 == 0 {
		aB = a4
		goto b
	}
	if a4 == 0 {
		bZ = a5
		goto O
	}
	base.MemoryCopy(m, a5, au, a4)
	bZ = a5
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(fI)
	T = b + 40
	b0 = Fn768(m, b+80)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(T)))
	switch fJ {
	default:
	case 1:
		goto aR
	case 2:
		goto P
	}
	dK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dK) <= 5 {
		b1 = dK
		goto Q
	}
aS:
	Fn748(m, T)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(T)))
	switch fM {
	default:
	case 1:
		goto k
	case 2:
		goto P
	}
	dL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dL) < 6 {
		b1 = dL
		goto Q
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aL = 3
	aM = aE
	goto d
aU:
	aL = 1
	aM = bt
	goto d
aV:
	aL = 2
	aM = bt
	goto d
aW:
	aL = 0
	aM = bt
	goto d
aw:
	cU = 0
	eP = m.G0
	O = eP - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cU
	en = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = en | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = en | base.I64_extend_i32_u(O+12)
	Fn92(m, 1048832, O+16, 1091428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ez = m.G0
	J = ez - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 1095456
	eA = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+28)) = uint16(eA)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = J + 12
	Fn1631(m, J+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cG = ag >> 31
	cH = ag >> 3
	goto az
h:
	Fn812(m, c+8, Y)
	a = m.M
	Fn812(m, c+24, Y+4)
	a = m.M
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cJ
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	cK = 2
	cL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aG == aF {
		goto aT
	}
	if uint32(aF) <= uint32(aG) {
		i = l0
		d = c
		j = ao
		k = bn
		l = Y
		n = br
		o = cO
		p = cM
		q = cN
		goto a
	}
	if ai != 0 {
		goto aX
	}
	bs = 4
R:
	bt = base.B2i32(ai == 0)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ai
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(aG)
	N = c + 40
	bu = Fn768(m, c+80)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	switch eJ {
	default:
	case 1:
		goto aY
	case 2:
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cQ) <= 5 {
		bv = cQ
		goto T
	}
aZ:
	Fn748(m, N)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(N)))
	switch eM {
	default:
	case 1:
		goto l
	case 2:
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cR) < 6 {
		bv = cR
		goto T
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bq = 1
	eI = m.G0
	L = eI - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bq
	em = base.I64_extend_i32_u(bq) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = em | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = em | base.I64_extend_i32_u(L+12)
	Fn92(m, 1048832, L+16, 1091444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eG = m.G0
	K = eG - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 1095456
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn1631(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if bo == 0 {
		goto h
	}
	ea = ah >> 3
	eb = ah >> 31
	goto aC
aX:
	aH = ai << 2
	aI = Fn1865(m, aH)
	a = m.M
	if aI == 0 {
		aB = aH
		goto b
	}
	if aH == 0 {
		bs = aI
		goto R
	}
	base.MemoryCopy(m, aI, br, aH)
	bs = aI
	goto R
m:
	switch aG {
	default:
		goto aW
	case 1:
		goto aV
	case 2:
		goto aU
	}
n:
	*(*int32)(unsafe.Add(a, uint32(x+bx<<2))) = bu
	eO = *(*int32)(unsafe.Add(a, uint32(x)+260))
	*(*int32)(unsafe.Add(a, uint32(x)+260)) = eO + 1
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(x)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+260)) = bw
	bx = bw
	goto n
a0:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn749(m, c+44, bu)
	a = m.M
	goto m
l:
	x = Fn746(m, c+44)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+260))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+256))
	if aK != 0 {
		goto a1
	}
	if aJ == 64 {
		goto a0
	}
a1:
	if aK == aJ {
		goto a2
	}
	if aJ != 64 {
		bx = aJ
		goto n
	}
	if aK == 64 {
		bw = 0
		goto U
	}
	cS = aK << 2
	cT = 256 - cS
	if cT == 0 {
		goto a3
	}
	base.MemoryCopy(m, x, x+cS, cT)
a3:
	eN = *(*int32)(unsafe.Add(a, uint32(x)+256))
	bw = 64 - eN
	goto U
T:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(N+bv<<2)+12)) = bu
	goto m
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cP)+264))
	if eK != 0 {
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cP)+268))
	if eL != 64 {
		goto l
	}
	goto aZ
a2:
	*(*int64)(unsafe.Add(a, uint32(x)+256)) = 0
	bx = 0
	goto n
c:
	f = ay
	e = az
	ap = 3
	g = aA
	goto e
o:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 17179869184
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(f3)
	W = b + 40
	ct = Fn768(m, b+80)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(W)))
	switch f4 {
	default:
	case 1:
		goto a4
	case 2:
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(d5) <= 5 {
		cu = d5
		goto W
	}
a5:
	Fn748(m, W)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	switch f7 {
	default:
	case 1:
		goto p
	case 2:
		goto V
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(d6) < 6 {
		cu = d6
		goto W
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aP != 0 {
		Fn1868(m, aq)
		a = m.M
	}
	cr = 0
	if v == 1 {
		ay = cr
		az = 4
		aA = cr
		goto c
	}
	if uint32(v) <= 1 {
		goto M
	}
	cs = cr
	goto o
g:
	Fn1868(m, be)
	a = m.M
	goto f
X:
	if H == 0 {
		goto f
	}
	be = B
	goto g
a6:
	if 3 < uint32(H) {
		be = B
		goto g
	}
	goto X
a7:
	f1 = m.G0
	V = f1 - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 1094940
	f2 = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 1094976
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn1631(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	fU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(fU)
	U = b + 40
	cn = Fn768(m, b+80)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(U)))
	switch fV {
	default:
	case 1:
		goto a8
	case 2:
		goto Y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(dZ) <= 5 {
		co = dZ
		goto Z
	}
a9:
	Fn748(m, U)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(U)))
	switch fY {
	default:
	case 1:
		goto r
	case 2:
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(d0) < 6 {
		co = d0
		goto Z
	}
	Fn92(m, 1092156, 77, 1092196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = cf
	cj = cg
	ck = ch
	cl = ci
	cm = 0
	goto q
aa:
	base.MemoryCopy(m, ce, cd, dX)
	cf = dV
	cg = cd
	ch = ce
	ci = dW
	goto s
ab:
	if an == 0 {
		ax = an
		cj = a9
		ck = 4
		cl = ba
		cm = 1
		goto q
	}
	bb = an << 2
	cc = Fn1865(m, bb)
	a = m.M
	if cc == 0 {
		aB = bb
		goto b
	}
	if bb == 0 {
		cf = an
		cg = a9
		ch = cc
		ci = ba
		goto s
	}
	dV = an
	cd = a9
	ce = cc
	dW = ba
	dX = bb
	goto aa
ac:
	if dU == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = ca
		o = cb
		p = h
		q = w
		goto a
	}
	an = dT
	a9 = ca
	ba = cb
	goto ab
t:
	dO = af << 2
	fP = *(*int32)(unsafe.Add(a, uint32(B+dO+-4)))
	if fP != 0 {
		I = af
		goto ad
	}
	b4 = dO
	a8 = af
ba:
	fQ = *(*int32)(unsafe.Add(a, uint32(B+-4+b4)))
	if fQ != 0 {
		goto bb
	}
	dP = b4 + -4
	if dP == 0 {
		goto a6
	}
	b4 = dP
	a8 = a8 + -1
	goto ba
bc:
	Fn92(m, 1076880, 67, 1076916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if 2 <= uint32(v) {
		cs = P
		goto o
	}
	goto M
bd:
	Fn1868(m, aj)
	a = m.M
	goto ae
af:
	if v == 0 {
		ay = bX
		az = bV
		aA = bW
		goto c
	}
	S = bX
	au = bV
	bY = 1
	a3 = bW
	goto N
be:
	Fn1868(m, aq)
	a = m.M
	goto af
bf:
	if bW != 0 {
		be = bV
		goto g
	}
	goto f
ag:
	if y == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = al
		o = at
		p = h
		q = w
		goto a
	}
	a2 = y << 2
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(al+a2+-4)))
	dH = *(*int32)(unsafe.Add(a, uint32(h+-4+a2)))
	if dG != dH {
		goto bh
	}
	dI = a2 + -4
	if dI == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = al
		o = at
		p = h
		q = w
		goto a
	}
	a2 = dI
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	ak = b + 80
	bQ = 1
	fD = m.G0
	aX = fD - 16
	m.G0 = aX
	ae = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bQ
	if z != 0 {
		goto bj
	}
	if z != 0 {
		goto bk
	}
	dq = 0
bl:
	bR = dq
bm:
	fE = *(*int32)(unsafe.Add(a, uint32(aX+12+bR)))
	if fE != 0 {
		goto u
	}
	dx = 4
	dy = bR + dx
	if dy == dx {
		goto v
	}
	bR = dy
	goto bm
ah:
	if aP != 0 {
		Fn1868(m, aq)
		a = m.M
	}
	if g != 0 {
		Fn1868(m, e)
		a = m.M
	}
	dp = 4
	if v != 1 {
		goto bn
	}
	ay = 0
	az = dp
	aA = 0
	goto c
aO:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	gk = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	aW = b + 80
	fw = m.G0
	ad = fw - 16
	m.G0 = ad
	bM = 4
	dl = *(*int32)(unsafe.Add(a, uint32(aW)))
	fx = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dm = dl << 1
	if uint32(bM) < uint32(dm) {
		goto bo
	}
	bN = bM
bp:
	Fn202(m, ad+bM, dl, fx, bN)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if fy != 1 {
		goto bq
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn27(m, fz, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if aN == 0 {
		goto bs
	}
	if g != 0 {
		dg = e
		goto ai
	}
	aV = b + 80
	fi = m.G0
	ac = fi - 16
	m.G0 = ac
	bI = 4
	de = *(*int32)(unsafe.Add(a, uint32(aV)))
	fj = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	df = de << 1
	if uint32(bI) < uint32(df) {
		goto bt
	}
	bJ = bI
bu:
	Fn202(m, ac+bI, de, fj, bJ)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if fk != 1 {
		goto bv
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn27(m, fl, fm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if aN&1 == 0 {
		c3 = f
		aR = e
		goto aj
	}
	if g != 0 {
		c1 = e
		goto ak
	}
	aQ = b + 80
	eZ = m.G0
	aa = eZ - 16
	m.G0 = aa
	bC = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c0 = cZ << 1
	if uint32(bC) < uint32(c0) {
		goto bw
	}
	bD = bC
bx:
	Fn202(m, aa+bC, cZ, e0, bD)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if e1 != 1 {
		goto by
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn27(m, e2, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eS
	gj = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gj
	aO = b + 80
	eT = m.G0
	Z = eT - 16
	m.G0 = Z
	by = 4
	cW = *(*int32)(unsafe.Add(a, uint32(aO)))
	eU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cX = cW << 1
	if uint32(by) < uint32(cX) {
		goto bz
	}
	bz = by
bA:
	Fn202(m, Z+by, cW, eU, bz)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if eV != 1 {
		goto bB
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn27(m, eW, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f != bA {
		cY = base.B2i32(uint32(bA) < uint32(f)) - base.B2i32(f == 0)
		goto bD
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if bB == 1 {
		goto ah
	}
	cY = base.B2i32(1 < uint32(bB)) - base.B2i32(bB == 0)
bD:
	switch cY & 255 {
	case 0:
		goto ah
	case 1:
		goto bi
	default:
		goto br
	}
bz:
	bz = cX
	goto bA
bB:
	eY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = eY
	m.G0 = Z + 16
	goto bC
aj:
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	c4 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c4
	if c4 != 0 {
		goto al
	}
	c5 = c3 << 2
	if c5 == 4 {
		goto am
	}
	aS = aR + 4
	c6 = c5 + -4
bE:
	e8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c7 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7
	if c7 != 0 {
		goto al
	}
	c8 = c6 + -4
	if c8 == 0 {
		goto am
	}
	aS = aS + 4
	c6 = c8
	goto bE
ak:
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = c2
	aR = e6
	goto aj
bF:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c1 = e5
	goto ak
bw:
	bD = c0
	goto bx
by:
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bD
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = e4
	m.G0 = aa + 16
	goto bF
an:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P != 0 {
		goto bG
	}
	if ar != 0 {
		goto bd
	}
	goto ae
am:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE != fb {
		goto ao
	}
	aT = b + 80
	fc = m.G0
	ab = fc - 16
	m.G0 = ab
	bF = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	fd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	da = c9 << 1
	if uint32(bF) < uint32(da) {
		goto bH
	}
	bG = bF
bI:
	Fn202(m, ab+bF, c9, fd, bG)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if fe != 1 {
		goto bJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn27(m, ff, fg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = fa
	aj = e9
	goto an
ao:
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(db+bE<<2))) = dc
	P = bE + dc
	aj = db
	goto an
bH:
	bG = da
	goto bI
bJ:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bG
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = fh
	m.G0 = ab + 16
	goto ao
bG:
	if v != 2 {
		dd = cV
		goto bK
	}
	if P == y {
		al = aj
		at = ar
		goto ag
	}
	dd = base.B2i32(uint32(P) < uint32(y))
bK:
	if dd == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = aj
		o = ar
		p = h
		q = w
		goto a
	}
	aU = P << 2
	bH = Fn1865(m, aU)
	a = m.M
	if bH == 0 {
		aB = aU
		goto b
	}
	if aU == 0 {
		cf = P
		cg = aj
		ch = bH
		ci = ar
		goto s
	}
	dV = P
	cd = aj
	ce = bH
	dW = ar
	dX = aU
	goto aa
bs:
	if f == 0 {
		goto bc
	}
	dh = 1
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dh - di
	if uint32(dh) < uint32(di) {
		goto ap
	}
	if f == 1 {
		af = f
		B = e
		H = g
		goto t
	}
	dj = 2
	bL = base.B2i32(f != 0) << (uint(dj) % 32)
bL:
	fr = *(*int32)(unsafe.Add(a, uint32(e+bL)))
	if fr != 0 {
		goto ap
	}
	dk = bL + 4
	if f<<(uint(dj)%32) == dk {
		af = f
		B = e
		H = g
		goto t
	}
	bL = dk
	goto bL
ai:
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	fp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	af = bK
	B = fq
	H = fp
	goto t
bM:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dg = fo
	goto ai
bt:
	bJ = df
	goto bu
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = fn
	m.G0 = ac + 16
	goto bM
ap:
	fs = m.G0
	Q = fs - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1076812
	ft = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+28)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 1076932
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = Q + 12
	Fn1631(m, Q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	dn = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	bO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		Fn1868(m, e)
		a = m.M
	}
	if v != 2 {
		goto bO
	}
	ay = dn
	az = as
	aA = bO
	goto c
bo:
	bN = dm
	goto bp
bq:
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = fB
	m.G0 = ad + 16
	goto bN
bO:
	if !(2 < uint32(v)) {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = as
		o = bO
		p = h
		q = w
		goto a
	}
	do = 4
	bP = Fn1865(m, do)
	a = m.M
	if bP == 0 {
		aB = do
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = fC
	ax = 1
	cj = as
	ck = bP
	cl = bO
	cm = 0
	goto q
bn:
	if v != 0 {
		cs = f
		goto o
	}
	i = r
	d = b
	j = s
	k = t
	l = u
	n = dp
	o = v
	p = h
	q = w
	goto a
bP:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bX == 0 {
		goto bf
	}
	if aP != 0 {
		goto be
	}
	goto af
v:
	if z != 0 {
		goto bQ
	}
	R = 0
w:
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(int32(uint32(bU)>>2)) <= uint32(R) {
		goto aq
	}
	if uint32(bU) < uint32(R) {
		goto bR
	}
	if bU == 0 {
		goto aq
	}
	if R != 0 {
		goto bS
	}
	Fn1867(m, ae)
	a = m.M
	dC = 4
bT:
	*(*int32)(unsafe.Add(a, uint32(ak))) = R
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dC
aq:
	m.G0 = aX + 16
	goto bP
u:
	Fn92(m, 1076812, 105, 1076864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	dr = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr - bQ
	if uint32(bQ) <= uint32(dr) {
		goto v
	}
	if z == 1 {
		goto u
	}
	ds = 2
	dt = base.B2i32(z != 0) << (uint(ds) % 32)
	aY = ae + dt
	du = z<<(uint(ds)%32) - dt
bU:
	dv = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = dv + -1
	if dv != 0 {
		goto v
	}
	dw = du + -4
	if dw == 0 {
		goto u
	}
	aY = aY + 4
	du = dw
	goto bU
bk:
	dq = 4
	goto bl
bQ:
	bS = z << 2
	fF = *(*int32)(unsafe.Add(a, uint32(ae+bS+-4)))
	if fF != 0 {
		R = z
		goto w
	}
	if bS != 0 {
		goto bV
	}
	a0 = 0
ar:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a0
	R = a0
	goto w
bV:
	bT = bS
	aZ = z & 1073741823
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(ae+-4+bT)))
	if fG != 0 {
		goto bX
	}
	dz = bT + -4
	if dz != 0 {
		bT = dz
		aZ = aZ + -1
		goto bW
	}
	a0 = 0
	goto ar
bX:
	if uint32(z) < uint32(aZ) {
		R = z
		goto w
	}
	a0 = aZ
	goto ar
bR:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	dA = R << 2
	dB = Fn1870(m, ae, dA)
	a = m.M
	if dB != 0 {
		dC = dB
		goto bT
	}
	Fn27(m, 4, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if f != y {
		dT = f
		ca = e
		dU = base.B2i32(uint32(f) < uint32(y))
		cb = g
		goto ac
	}
	al = e
	at = g
	goto ag
aQ:
	if y == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = e
		o = g
		p = h
		q = w
		goto a
	}
	a1 = eQ
bY:
	dD = *(*int32)(unsafe.Add(a, uint32(h+-4+a1)))
	dE = *(*int32)(unsafe.Add(a, uint32(e+a1+-4)))
	if dD != dE {
		goto bZ
	}
	dF = a1 + -4
	if dF == 0 {
		i = r
		d = b
		j = s
		k = t
		l = u
		n = e
		o = g
		p = h
		q = w
		goto a
	}
	a1 = dF
	goto bY
bZ:
	S = y
	au = e
	bY = base.B2i32(uint32(dD) < uint32(dE))
	a3 = g
	goto N
bh:
	if uint32(dG) < uint32(dH) {
		an = y
		a9 = al
		ba = at
		goto ab
	}
	i = r
	d = b
	j = s
	k = t
	l = u
	n = al
	o = at
	p = h
	q = w
	goto a
x:
	f = S
	e = au
	ap = 0
	g = a3
	aN = fH
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(A+b3<<2))) = b0
	fO = *(*int32)(unsafe.Add(a, uint32(A)+260))
	*(*int32)(unsafe.Add(a, uint32(A)+260)) = fO + 1
	goto x
as:
	*(*int32)(unsafe.Add(a, uint32(A)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+260)) = b2
	b3 = b2
	goto y
b0:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn749(m, b+44, b0)
	a = m.M
	goto x
k:
	A = Fn746(m, b+44)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+260))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+256))
	if a7 != 0 {
		goto b1
	}
	if a6 == 64 {
		goto b0
	}
b1:
	if a7 == a6 {
		goto b2
	}
	if a6 != 64 {
		b3 = a6
		goto y
	}
	if a7 == 64 {
		b2 = 0
		goto as
	}
	dM = a7 << 2
	dN = 256 - dM
	if dN == 0 {
		goto b3
	}
	base.MemoryCopy(m, A, A+dM, dN)
b3:
	fN = *(*int32)(unsafe.Add(a, uint32(A)+256))
	b2 = 64 - fN
	goto as
Q:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(T+b1<<2)+12)) = b0
	goto x
aR:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(dJ)+264))
	if fK != 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dJ)+268))
	if fL != 64 {
		goto k
	}
	goto aS
b2:
	*(*int64)(unsafe.Add(a, uint32(A)+256)) = 0
	b3 = 0
	goto y
ad:
	if uint32(int32(uint32(H)>>2)) <= uint32(I) {
		goto b4
	}
	if uint32(H) < uint32(I) {
		goto a7
	}
	if H == 0 {
		goto f
	}
	if I == 0 {
		be = B
		goto g
	}
	dR = 2
	dS = H << (uint(dR) % 32)
	am = I << (uint(dR) % 32)
	fR = m.G0
	av = fR - 16
	m.G0 = av
	if 4 <= uint32(am) {
		goto b5
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b5
	fS = Fn1872(m, av+12, 4, am)
	a = m.M
	if fS != 0 {
		aw = b5
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if b6 == 0 {
		aw = b5
		goto z
	}
	if uint32(dS) < uint32(am) {
		goto b6
	}
	b7 = am
b7:
	if b7 == 0 {
		goto b8
	}
	base.MemoryCopy(m, b6, B, b7)
b8:
	Fn1867(m, B)
	a = m.M
	aw = b6
z:
	m.G0 = av + 16
	if aw == 0 {
		goto b9
	}
	b8 = aw
	b9 = I
ca:
	if aP != 0 {
		Fn1868(m, aq)
		a = m.M
	}
	if v == 2 {
		ay = I
		az = b8
		aA = b9
		goto c
	}
	dT = I
	ca = b8
	dU = cV
	cb = b9
	goto ac
bb:
	if uint32(a8) < uint32(af) {
		goto cb
	}
	dQ = af
cc:
	I = dQ
	goto ad
cb:
	dQ = a8
	goto cc
b4:
	if I == 0 {
		goto X
	}
	b8 = B
	b9 = H
	goto ca
b9:
	Fn34(m, 4, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	fT = Fn1870(m, B, am)
	a = m.M
	aw = fT
	goto z
b6:
	b7 = dS
	goto b7
A:
	f = ax
	e = cj
	ap = 1
	g = cl
	aN = cm
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(C+cq<<2))) = cn
	f0 = *(*int32)(unsafe.Add(a, uint32(C)+260))
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = f0 + 1
	goto A
at:
	*(*int32)(unsafe.Add(a, uint32(C)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+260)) = cp
	cq = cp
	goto B
cd:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn749(m, b+44, cn)
	a = m.M
	goto A
r:
	C = Fn746(m, b+44)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)+260))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+256))
	if bd != 0 {
		goto ce
	}
	if bc == 64 {
		goto cd
	}
ce:
	if bd == bc {
		goto cf
	}
	if bc != 64 {
		cq = bc
		goto B
	}
	if bd == 64 {
		cp = 0
		goto at
	}
	d1 = bd << 2
	d2 = 256 - d1
	if d2 == 0 {
		goto cg
	}
	base.MemoryCopy(m, C, C+d1, d2)
cg:
	fZ = *(*int32)(unsafe.Add(a, uint32(C)+256))
	cp = 64 - fZ
	goto at
Z:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = co + 1
	*(*int32)(unsafe.Add(a, uint32(U+co<<2)+12)) = cn
	goto A
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(dY)+264))
	if fW != 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(dY)+268))
	if fX != 64 {
		goto r
	}
	goto a9
cf:
	*(*int64)(unsafe.Add(a, uint32(C)+256)) = 0
	cq = 0
	goto B
C:
	f = cs
	e = 4
	ap = 2
	g = d3
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(D+cw<<2))) = ct
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+260))
	*(*int32)(unsafe.Add(a, uint32(D)+260)) = f9 + 1
	goto C
au:
	*(*int32)(unsafe.Add(a, uint32(D)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+260)) = cv
	cw = cv
	goto D
ch:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn749(m, b+44, ct)
	a = m.M
	goto C
p:
	D = Fn746(m, b+44)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(D)+260))
	bg = *(*int32)(unsafe.Add(a, uint32(D)+256))
	if bg != 0 {
		goto ci
	}
	if bf == 64 {
		goto ch
	}
ci:
	if bg == bf {
		goto cj
	}
	if bf != 64 {
		cw = bf
		goto D
	}
	if bg == 64 {
		cv = 0
		goto au
	}
	d7 = bg << 2
	d8 = 256 - d7
	if d8 == 0 {
		goto ck
	}
	base.MemoryCopy(m, D, D+d7, d8)
ck:
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+256))
	cv = 64 - f8
	goto au
W:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cu + 1
	*(*int32)(unsafe.Add(a, uint32(W+cu<<2)+12)) = ct
	goto C
a4:
	d4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(d4)+264))
	if f5 != 0 {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d4)+268))
	if f6 != 64 {
		goto p
	}
	goto a5
cj:
	*(*int64)(unsafe.Add(a, uint32(D)+256)) = 0
	cw = 0
	goto D
aL:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	es = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = es
	et = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ew
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = es
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = et
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = eu
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = ev
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ew
	G = Fn1865(m, 56)
	a = m.M
	if G == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(G))) = 4294967297
	gw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(G)+20)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(G)+36)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+44)) = gA
	gh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = gh
	bk = l0
	aD = c
	cB = ao
	cC = bn
	bl = Y
	cD = G + 8
	goto j
aE:
	bh = cx
	goto aG
E:
	er = bm + 1
	if eq != er {
		cx = cx + 8
		bm = er
		goto aD
	}
	goto I
F:
	*(*int32)(unsafe.Add(a, uint32(E+cA<<2))) = bh
	gg = *(*int32)(unsafe.Add(a, uint32(E)+260))
	*(*int32)(unsafe.Add(a, uint32(E)+260)) = gg + 1
	goto E
av:
	*(*int32)(unsafe.Add(a, uint32(E)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+260)) = cz
	cA = cz
	goto F
cl:
	Fn92(m, 1092716, 85, 1092760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn749(m, c+84, bh)
	a = m.M
	goto E
i:
	E = Fn746(m, c+84)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(E)+260))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+256))
	if bj != 0 {
		goto cm
	}
	if bi == 64 {
		goto cl
	}
cm:
	if bj == bi {
		goto cn
	}
	if bi != 64 {
		cA = bi
		goto F
	}
	if bj == 64 {
		cz = 0
		goto av
	}
	eg = bj << 2
	eh = 256 - eg
	if eh == 0 {
		goto co
	}
	base.MemoryCopy(m, E, E+eg, eh)
co:
	gf = *(*int32)(unsafe.Add(a, uint32(E)+256))
	cz = 64 - gf
	goto av
K:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cy + 1
	*(*int32)(unsafe.Add(a, uint32(X+cy<<2)+12)) = bh
	goto E
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ed)+264))
	if gc != 0 {
		goto i
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ed)+268))
	if gd != 64 {
		goto i
	}
	goto aI
cn:
	*(*int64)(unsafe.Add(a, uint32(E)+256)) = 0
	cA = 0
	goto F
}
func Fn1129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cs, eo, bD, ep, ct, cu, aL, cv, cw, i, j, eq, s, er, es, et int64
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, bE, aM, fh, fi, fj, cx, bF, fk, bG, aN, fl, fm, fn, cy, bH int64
	var fo, fp, fq, fr, fs, ft, bI, aO, fu, fv, fw, cz, bJ, fx, t, u int64
	var cA, cB int64
	var fy, b, aP, cC, cD, bK, bL, K, cE, cF, bM, fz, fA, bN, bO, aj int32
	var bP, bQ, bR, cG, cH, bS, cI, cJ, bT, cK, cL, cM, fB, cN, fC, cO int32
	var bU, bV, T, cP, cQ, aQ, ak, aR, fD, al, bW, cR, U, fE, fF, fG int32
	var bX, cS, cT, bY, bZ, b0, fH, fI, fJ, v, fK, am, aS, fL, an, b1 int32
	var cU, V, fM, fN, fO, b2, cV, cW, b3, b4, b5, fP, fQ, cX, fR, b6 int32
	var cY, L, b7, d, cZ, ao, aT, fS, b8, e, c0, c, fT, k, fU, fV int32
	var c1, b9, fW, ap, aU, c2, fX, fY, w, fZ, aV, f0, aW, W, c3, c4 int32
	var c5, c6, N, l, f1, f2, c7, ca, f3, aq, aX, c8, f4, f5, x, f6 int32
	var aY, f7, aZ, X, c9, da, db, dc, Y, ar, dd, f8, as, a0, at, a1 int32
	var de, n, f9, ga, df, cb, gb, au, a2, dg, gc, gd, y, ge, a3, gf int32
	var a4, Z, dh, di, dj, z, dk, dl, a5, O, o, gg, gh, dm, cc, gi int32
	var av, a6, dn, gj, gk, A, gl, a7, gm, a8, aa, do, dp, dq, dr, ab int32
	var aw, ds, gn, ax, a9, ay, ba, dt, p, gp, gq, du, cd, gr, az, bb int32
	var dv, gs, gt, B, gu, bc, gv, bd, ac, dw, dx, dy, C, dz, dA, be int32
	var P, q, gw, gx, dB, ce, gy, aA, bf, dC, gz, gA, D, gB, bg, gC int32
	var bh, ad, dD, dE, dF, dG, ae, aB, dH, gD, aC, bi, aD, bj, dI, r int32
	var gE, gF, dJ, cf, gG, aE, bk, dK, gH, gI, E, gJ, bl, gK, bm, af int32
	var dL, dM, dN, F, dO, dP, bn, bo, dQ, gL, aF, gM, cg, ch, bp, ci int32
	var f, dR, Q, gN, gO, dS, cj, gP, aG, bq, dT, gQ, gR, G, gS, br int32
	var gT, bs, ag, dU, dV, dW, gU, dX, dY, dZ, gV, bt, d0, gW, aH, gX int32
	var ck, cl, bu, cm, g, d1, R, gY, gZ, d2, cn, g0, aI, bv, d3, g1 int32
	var g2, H, g3, bw, g4, bx, ah, d4, d5, d6, g5, d7, d8, d9, g6, by int32
	var ea, g7, aJ, g8, co, cp, bz, cq, h, eb, S, g9, ha, ec, cr, hb int32
	var aK, bA, ed, hc, hd, I, he, bB, hf, bC, ai, ee, ef, eg, hg, eh int32
	var ei, ej, hh, J, ek, el, em, en int32
	cs = 0
	fy = m.G0
	b = fy - 384
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP != 0 {
		goto Z
	}
	cC = 0
	cO = 1102664
	bU = cC
	bV = cC
aa:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T == 0 {
		goto ab
	}
	cP = bV + bU
	cQ = 15790320
	if uint32(cP) < uint32(cQ) {
		goto ac
	}
	aQ = cQ
ad:
	if uint32(aQ) <= uint32(T) {
		goto v
	}
	ak = 8
	aR = b + ak
	fD = m.G0
	al = fD - 16
	m.G0 = al
	bW = 1
	cR = 4
	cv = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(aQ)
	if base.I32_wrap_i64(int64(uint64(cv)>>32)) == 0 {
		goto ae
	}
	bY = 0
	bZ = bW
	b0 = cR
w:
	*(*int32)(unsafe.Add(a, uint32(aR+b0))) = bY
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ
	m.G0 = al + 16
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fH == 1 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = fI
	cY = aQ
af:
	L = b + 24
	b7 = b + 344
	d = b + 328
	cZ = b + 236
	ao = b + 176
	aT = b + 196
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = 0
	e = 0
	i = cs
	j = cs
ag:
	c0 = b8 * 136
	c = fS + c0
	eq = *(*int64)(unsafe.Add(a, uint32(c)+120))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	if s != -1 {
		goto ah
	}
	er = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = c + 16
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch fU&3 + -1 {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	}
	fV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fV
	es = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(L))) = es
x:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = er
	ek = e
	cA = i
	cB = j
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fT
	base.MemoryCopy(m, b6+c0, b+8, int32(136))
	el = b8 + 1
	if el != T {
		b8 = el
		e = ek
		i = cA
		j = cB
		goto ag
	}
	em = b6
	en = cY
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(l0))) = en
	m.G0 = b + 384
	return
am:
	Fn34(m, 4, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = 8
	aS = b + am
	fL = m.G0
	an = fL - 16
	m.G0 = an
	b1 = 1
	cU = 4
	cw = base.I64_extend_i32_u(int32(136)) * base.I64_extend_i32_u(T)
	if base.I32_wrap_i64(int64(uint64(cw)>>32)) == 0 {
		goto an
	}
	b3 = 0
	b4 = b1
	b5 = cU
y:
	*(*int32)(unsafe.Add(a, uint32(aS+b5))) = b3
	*(*int32)(unsafe.Add(a, uint32(aS))) = b4
	m.G0 = an + 16
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fP != 0 {
		goto ao
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = fQ
	cY = T
	goto af
ab:
	em = 8
	en = 0
	goto al
z:
	Fn1632(m, K, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fJ = m.G0
	v = fJ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1076528
	fK = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(fK)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 1076556
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn1631(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cD = aP + 1
	if 1073741822 < uint32(cD) {
		goto b
	}
	bK = (cD<<2 + 4) & -8
	bL = aP + 9
	K = bK + bL
	if uint32(K) < uint32(bK) {
		goto b
	}
	if 2147483640 < uint32(K) {
		goto b
	}
	if 7 < uint32(K) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		cF = 28
		goto A
	}
	if uint32(K) <= 4294967224 {
		goto aq
	}
	bM = 48
B:
	if bM != 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = fz
ar:
	if bN == 0 {
		goto z
	}
	bO = bN + bK
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bL == 0 {
		goto as
	}
	base.MemoryCopy(m, bO, aj, bL)
as:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bP == 0 {
		goto at
	}
	eo = *(*int64)(unsafe.Add(a, uint32(aj)))
	bQ = aj
	bR = aj + 8
	cG = bP
	bD = (eo ^ -1) & -9187201950435737472
au:
	if bD != 0 {
		bT = bQ
		cK = bR
		aL = bD
		goto av
	}
	cH = bQ
	bS = bR
aw:
	cI = bS + 8
	cJ = cH + -32
	ep = *(*int64)(unsafe.Add(a, uint32(bS)))
	ct = -9187201950435737472
	cu = ep & ct
	if cu == ct {
		cH = cJ
		bS = cI
		goto aw
	}
	bT = cJ
	cK = cI
	aL = cu ^ -9187201950435737472
av:
	cL = bT - int32(uint32(base.I32_wrap_i64(base.I64_ctz(aL)))>>1)&60
	cM = -4
	fB = *(*int32)(unsafe.Add(a, uint32(cL+cM)))
	*(*int32)(unsafe.Add(a, uint32(bO+(cL-aj)+cM))) = fB
	cN = cG + -1
	if cN != 0 {
		bQ = bT
		bR = cK
		cG = cN
		bD = (aL + -1) & aL
		goto au
	}
at:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cO = bO
	bU = bP
	bV = fC
	goto aa
ap:
	fA = Fn1865(m, K)
	a = m.M
	bN = fA
	goto ar
A:
	bM = cF
	goto B
ax:
	if cE != 0 {
		goto ay
	}
	bM = 48
	goto B
aq:
	cE = Fn1873(m, 16, K)
	a = m.M
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cE
	cF = 0
	goto A
ac:
	aQ = cP
	goto ad
ae:
	U = base.I32_wrap_i64(cv)
	if !(uint32(U) <= 2147483640) {
		bY = 0
		bZ = bW
		b0 = cR
		goto w
	}
	if U != 0 {
		goto az
	}
	cS = ak
aA:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cS
	cT = 0
aB:
	bY = U
	bZ = cT
	b0 = 8
	goto w
C:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ak
	cT = bW
	goto aB
D:
	if bX != 0 {
		cS = bX
		goto aA
	}
	goto C
az:
	if uint32(ak) <= uint32(U) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	fE = Fn1872(m, al+12, ak, U)
	a = m.M
	if fE != 0 {
		goto C
	}
	fF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bX = fF
	goto D
aC:
	fG = Fn1864(m, U)
	a = m.M
	bX = fG
	goto D
an:
	V = base.I32_wrap_i64(cw)
	if !(uint32(V) <= 2147483640) {
		b3 = 0
		b4 = b1
		b5 = cU
		goto y
	}
	if V != 0 {
		goto aD
	}
	cV = am
aE:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cV
	cW = 0
aF:
	b3 = V
	b4 = cW
	b5 = 8
	goto y
E:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = am
	cW = b1
	goto aF
F:
	if b2 != 0 {
		cV = b2
		goto aE
	}
	goto E
aD:
	if uint32(am) <= uint32(V) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	fM = Fn1872(m, an+12, am, V)
	a = m.M
	if fM != 0 {
		goto E
	}
	fN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	b2 = fN
	goto F
aG:
	fO = Fn1864(m, V)
	a = m.M
	b2 = fO
	goto F
ao:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cX == 0 {
		goto aH
	}
	Fn34(m, cX, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if 1 < uint64(s) {
		goto aI
	}
	c6 = 0
aJ:
	switch c6 {
	default:
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto aM
	case 4:
		goto aN
	case 5:
		goto aO
	case 6:
		goto aP
	case 7:
		goto aQ
	}
	Fn1411(m, b+144, c)
	a = m.M
	J = e
	t = i
	u = j
a:
	base.MemoryCopy(m, b+8, b+144, int32(120))
	ek = J
	cA = t
	cB = u
	goto ak
G:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(L))) = c3
	goto x
c:
	W = Fn1864(m, 16)
	a = m.M
	if W != 0 {
		goto aR
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = f0
	et = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(L))) = et
	goto x
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = c1 ^ 3
	fW = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ap = fW
aT:
	if 4294967293 < uint32(ap) {
		goto aU
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if aU == ap {
		goto aV
	}
	c2 = aU
aW:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = c2
	if aU != ap {
		ap = aU
		goto aT
	}
	fX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c3 = c1
	c4 = fY
	c5 = fX
	goto G
aU:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w != 0 {
		goto aX
	}
	aW = 1
	goto c
aV:
	c2 = ap + 1
	goto aW
aX:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = Fn1864(m, w)
	a = m.M
	if aV == 0 {
		goto aS
	}
	if w == 0 {
		aW = aV
		goto c
	}
	base.MemoryCopy(m, aV, fZ, w)
	aW = aV
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	c3 = W | 3
	c4 = aW
	c5 = w
	goto G
d:
	ea = -1
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g7 == ea {
		ej = ea
		bJ = j
		goto aY
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aJ != 0 {
		goto aZ
	}
	cz = 4
a0:
	ej = aJ
	bJ = cz | base.I64_extend_i32_u(aJ)<<32
aY:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = hh
	fx = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(aT))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2
	J = by
	t = aO
	u = bJ
	goto a
e:
	d0 = -1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if gW == d0 {
		d9 = d0
		bH = j
		goto a1
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aH != 0 {
		goto a2
	}
	cy = 4
a3:
	d9 = aH
	bH = cy | base.I64_extend_i32_u(aH)<<32
a1:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = g6
	fo = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(ao))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 3
	J = bt
	t = aN
	u = bH
	goto a
f:
	dQ = -1
	gL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if gL == dQ {
		dZ = dQ
		bF = j
		goto a4
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aF != 0 {
		goto a5
	}
	cx = 4
a6:
	dZ = aF
	bF = cx | base.I64_extend_i32_u(aF)<<32
a4:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = gV
	fk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(aT))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 5
	J = bo
	t = aM
	u = bF
	goto a
a7:
	fg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bE = s
	bo = e
	aM = fg
	goto f
a8:
	ff = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bG = s
	bt = e
	aN = ff
	goto e
a9:
	fe = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bI = s
	by = e
	aO = fe
	goto d
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8
	J = e
	t = i
	u = j
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 7
	J = e
	t = i
	u = j
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 6
	J = e
	t = i
	u = j
	goto a
aN:
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	P = b + 280
	q = c + 52
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch gw&3 + -1 {
	default:
	case 1:
		goto ba
	case 2:
		goto bb
	}
	gx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gx
	e0 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = e0
H:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dG + 1 {
	default:
		bE = s
		bo = e
		aM = i
		goto f
	case 1, 3:
		goto a7
	case 2:
		goto bc
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4
	eY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eY
	J = e
	t = i
	u = j
	goto a
aL:
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	O = b + 268
	o = c + 92
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch gg&3 + -1 {
	default:
	case 1:
		goto bd
	case 2:
		goto be
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gh
	eK = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(O))) = eK
I:
	Fn1393(m, b+280, c+32)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dr + 1 {
	default:
		bG = s
		bt = e
		aN = i
		goto e
	case 1, 3:
		goto a8
	case 2:
		goto bf
	}
aK:
	eu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	N = b + 280
	l = c + 52
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch f1&3 + -1 {
	default:
	case 1:
		goto bg
	case 2:
		goto bh
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f2
	ev = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ev
J:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dc + 1 {
	default:
		bI = s
		by = e
		aO = i
		goto d
	case 1, 3:
		goto a9
	case 2:
		goto bi
	}
aI:
	c6 = base.I32_wrap_i64(s) + -1
	goto aJ
K:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	goto J
g:
	X = Fn1864(m, 16)
	a = m.M
	if X != 0 {
		goto bj
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn27(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f7
	ew = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(N))) = ew
	goto J
bh:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ca = c7 ^ 3
	f3 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aq = f3
bl:
	if 4294967293 < uint32(aq) {
		goto bm
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if aX == aq {
		goto bn
	}
	c8 = aX
bo:
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = c8
	if aX != aq {
		aq = aX
		goto bl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c9 = c7
	da = f5
	db = f4
	goto K
bm:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x != 0 {
		goto bp
	}
	aZ = 1
	goto g
bn:
	c8 = aq + 1
	goto bo
bp:
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = Fn1864(m, x)
	a = m.M
	if aY == 0 {
		goto bk
	}
	if x == 0 {
		aZ = aY
		goto g
	}
	base.MemoryCopy(m, aY, f6, x)
	aZ = aY
	goto g
bj:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	c9 = X | 3
	da = aZ
	db = x
	goto K
bi:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = Y << 6
	dd = 0
	if 67108863 < uint32(Y) {
		a0 = dd
		goto h
	}
	if 2147483640 < uint32(ar) {
		a0 = dd
		goto h
	}
	ex = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ar != 0 {
		goto bq
	}
	a5 = 8
i:
	bI = ex
	by = Y
	aO = base.I64_extend_i32_u(Y)<<32 | base.I64_extend_i32_u(a5)
	goto d
br:
	if Y == 0 {
		a5 = as
		goto i
	}
	at = f8
	a1 = 0
	de = Y
bs:
	if ar == a1 {
		a5 = as
		goto i
	}
	ey = *(*int64)(unsafe.Add(a, uint32(at)))
	n = at + 8
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch f9&3 + -1 {
	default:
	case 1:
		goto bt
	case 2:
		goto bu
	}
	ga = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ga
	ez = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ez
L:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ey
	Fn1393(m, b7, at+24)
	a = m.M
	z = as + a1
	eB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(z))) = eI
	dk = 64
	dl = de + -1
	if dl != 0 {
		at = at + dk
		a1 = a1 + dk
		de = dl
		goto bs
	}
	a5 = as
	goto i
h:
	if a0 == 0 {
		goto bv
	}
	Fn34(m, a0, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = Fn1865(m, ar)
	a = m.M
	if as != 0 {
		goto br
	}
	a0 = 8
	goto h
bv:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	goto L
j:
	Z = Fn1864(m, 16)
	a = m.M
	if Z != 0 {
		goto bw
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn27(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gf
	eA = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eA
	goto L
bu:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	cb = df ^ 3
	gb = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	au = gb
by:
	if 4294967293 < uint32(au) {
		goto bz
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if a2 == au {
		goto bA
	}
	dg = a2
bB:
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = dg
	if a2 != au {
		au = a2
		goto by
	}
	gc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = df
	di = gd
	dj = gc
	goto M
bz:
	y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if y != 0 {
		goto bC
	}
	a4 = 1
	goto j
bA:
	dg = au + 1
	goto bB
bC:
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = Fn1864(m, y)
	a = m.M
	if a3 == 0 {
		goto bx
	}
	if y == 0 {
		a4 = a3
		goto j
	}
	base.MemoryCopy(m, a3, ge, y)
	a4 = a3
	goto j
bw:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	dh = Z | 3
	di = a4
	dj = y
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	goto I
k:
	aa = Fn1864(m, 16)
	a = m.M
	if aa != 0 {
		goto bD
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn27(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	gm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gm
	eL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(O))) = eL
	goto I
be:
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	cc = dm ^ 3
	gi = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	av = gi
bF:
	if 4294967293 < uint32(av) {
		goto bG
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if a6 == av {
		goto bH
	}
	dn = a6
bI:
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dn
	if a6 != av {
		av = a6
		goto bF
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = dm
	dp = gk
	dq = gj
	goto N
bG:
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A != 0 {
		goto bJ
	}
	a8 = 1
	goto k
bH:
	dn = av + 1
	goto bI
bJ:
	gl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = Fn1864(m, A)
	a = m.M
	if a7 == 0 {
		goto bE
	}
	if A == 0 {
		a8 = a7
		goto k
	}
	base.MemoryCopy(m, a7, gl, A)
	a8 = a7
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	do = aa | 3
	dp = a8
	dq = A
	goto N
bf:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = ab << 6
	ds = 0
	if 67108863 < uint32(ab) {
		a9 = ds
		goto l
	}
	if 2147483640 < uint32(aw) {
		a9 = ds
		goto l
	}
	eM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aw != 0 {
		goto bK
	}
	be = 8
m:
	bG = eM
	bt = ab
	aN = base.I64_extend_i32_u(ab)<<32 | base.I64_extend_i32_u(be)
	goto e
bL:
	if ab == 0 {
		be = ax
		goto m
	}
	ay = gn
	ba = 0
	dt = ab
bM:
	if aw == ba {
		be = ax
		goto m
	}
	eN = *(*int64)(unsafe.Add(a, uint32(ay)))
	p = ay + 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch gp&3 + -1 {
	default:
	case 1:
		goto bN
	case 2:
		goto bO
	}
	gq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gq
	eO = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eO
O:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eN
	Fn1393(m, b7, ay+24)
	a = m.M
	C = ax + ba
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(C))) = eX
	dz = 64
	dA = dt + -1
	if dA != 0 {
		ay = ay + dz
		ba = ba + dz
		dt = dA
		goto bM
	}
	be = ax
	goto m
l:
	if a9 == 0 {
		goto bP
	}
	Fn34(m, a9, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = Fn1865(m, aw)
	a = m.M
	if ax != 0 {
		goto bL
	}
	a9 = 8
	goto l
bP:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	goto O
n:
	ac = Fn1864(m, 16)
	a = m.M
	if ac != 0 {
		goto bQ
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn27(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	gv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gv
	eP = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = eP
	goto O
bO:
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	cd = du ^ 3
	gr = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	az = gr
bS:
	if 4294967293 < uint32(az) {
		goto bT
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if bb == az {
		goto bU
	}
	dv = bb
bV:
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = dv
	if bb != az {
		az = bb
		goto bS
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = du
	dx = gt
	dy = gs
	goto P
bT:
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if B != 0 {
		goto bW
	}
	bd = 1
	goto n
bU:
	dv = az + 1
	goto bV
bW:
	gu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bc = Fn1864(m, B)
	a = m.M
	if bc == 0 {
		goto bR
	}
	if B == 0 {
		bd = bc
		goto n
	}
	base.MemoryCopy(m, bc, gu, B)
	bd = bc
	goto n
bQ:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	dw = ac | 3
	dx = bd
	dy = B
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(P))) = dD
	goto H
o:
	ad = Fn1864(m, 16)
	a = m.M
	if ad != 0 {
		goto bX
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn27(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	gC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = gC
	e1 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = e1
	goto H
bb:
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	ce = dB ^ 3
	gy = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = gy
bZ:
	if 4294967293 < uint32(aA) {
		goto b0
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if bf == aA {
		goto b1
	}
	dC = bf
b2:
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = dC
	if bf != aA {
		aA = bf
		goto bZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dD = dB
	dE = gA
	dF = gz
	goto Q
b0:
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if D != 0 {
		goto b3
	}
	bh = 1
	goto o
b1:
	dC = aA + 1
	goto b2
b3:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = Fn1864(m, D)
	a = m.M
	if bg == 0 {
		goto bY
	}
	if D == 0 {
		bh = bg
		goto o
	}
	base.MemoryCopy(m, bg, gB, D)
	bh = bg
	goto o
bX:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	dD = ad | 3
	dE = bh
	dF = D
	goto Q
bc:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = ae << 6
	dH = 0
	if 67108863 < uint32(ae) {
		bi = dH
		goto p
	}
	if 2147483640 < uint32(aB) {
		bi = dH
		goto p
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aB != 0 {
		goto b4
	}
	bn = 8
q:
	bE = e2
	bo = ae
	aM = base.I64_extend_i32_u(ae)<<32 | base.I64_extend_i32_u(bn)
	goto f
b5:
	if ae == 0 {
		bn = aC
		goto q
	}
	aD = gD
	bj = 0
	dI = ae
b6:
	if aB == bj {
		bn = aC
		goto q
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(aD)))
	r = aD + 8
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch gE&3 + -1 {
	default:
	case 1:
		goto b7
	case 2:
		goto b8
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	e4 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d))) = e4
R:
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e3
	Fn1393(m, b7, aD+24)
	a = m.M
	F = aC + bj
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(F))) = fd
	dO = 64
	dP = dI + -1
	if dP != 0 {
		aD = aD + dO
		bj = bj + dO
		dI = dP
		goto b6
	}
	bn = aC
	goto q
p:
	if bi == 0 {
		goto b9
	}
	Fn34(m, bi, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = Fn1865(m, aB)
	a = m.M
	if aC != 0 {
		goto b5
	}
	bi = 8
	goto p
b9:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	goto R
r:
	af = Fn1864(m, 16)
	a = m.M
	if af != 0 {
		goto ca
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	Fn27(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	gK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gK
	e5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d))) = e5
	goto R
b8:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	cf = dJ ^ 3
	gG = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aE = gG
cc:
	if 4294967293 < uint32(aE) {
		goto cd
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if bk == aE {
		goto ce
	}
	dK = bk
cf:
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dK
	if bk != aE {
		aE = bk
		goto cc
	}
	gH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = dJ
	dM = gI
	dN = gH
	goto S
cd:
	E = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if E != 0 {
		goto cg
	}
	bm = 1
	goto r
ce:
	dK = aE + 1
	goto cf
cg:
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = Fn1864(m, E)
	a = m.M
	if bl == 0 {
		goto cb
	}
	if E == 0 {
		bm = bl
		goto r
	}
	base.MemoryCopy(m, bl, gJ, E)
	bm = bl
	goto r
ca:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	dL = af | 3
	dM = bm
	dN = E
	goto S
ch:
	Fn34(m, 4, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cg = aF * 12
	ch = Fn1865(m, cg)
	a = m.M
	if ch == 0 {
		goto ch
	}
	bp = ch
	ci = cg
	f = gM
	dR = aF
ci:
	if ci == 0 {
		goto cj
	}
	Q = b + 320
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch gN&3 + -1 {
	default:
	case 1:
		goto ck
	case 2:
		goto cl
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gO
	fh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fh
T:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = gU
	fj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(bp))) = fj
	dX = 12
	dY = dR + -1
	if dY != 0 {
		bp = bp + dX
		ci = ci + -12
		f = f + dX
		dR = dY
		goto ci
	}
cj:
	cx = base.I64_extend_i32_u(ch)
	goto a6
U:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	goto T
s:
	ag = Fn1864(m, 16)
	a = m.M
	if ag != 0 {
		goto cm
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn27(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gT
	fi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fi
	goto T
cl:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = dS ^ 3
	gP = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aG = gP
co:
	if 4294967293 < uint32(aG) {
		goto cp
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if bq == aG {
		goto cq
	}
	dT = bq
cr:
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = dT
	if bq != aG {
		aG = bq
		goto co
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = dS
	dV = gR
	dW = gQ
	goto U
cp:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G != 0 {
		goto cs
	}
	bs = 1
	goto s
cq:
	dT = aG + 1
	goto cr
cs:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	br = Fn1864(m, G)
	a = m.M
	if br == 0 {
		goto cn
	}
	if G == 0 {
		bs = br
		goto s
	}
	base.MemoryCopy(m, br, gS, G)
	bs = br
	goto s
cm:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ag))) = G
	dU = ag | 3
	dV = bs
	dW = G
	goto U
ct:
	Fn34(m, 4, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ck = aH * 12
	cl = Fn1865(m, ck)
	a = m.M
	if cl == 0 {
		goto ct
	}
	bu = cl
	cm = ck
	g = gX
	d1 = aH
cu:
	if cm == 0 {
		goto cv
	}
	R = b + 320
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch gY&3 + -1 {
	default:
	case 1:
		goto cw
	case 2:
		goto cx
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gZ
	fl = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(R))) = fl
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = g5
	fn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(bu))) = fn
	d7 = 12
	d8 = d1 + -1
	if d8 != 0 {
		bu = bu + d7
		cm = cm + -12
		g = g + d7
		d1 = d8
		goto cu
	}
cv:
	cy = base.I64_extend_i32_u(cl)
	goto a3
W:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	goto V
t:
	ah = Fn1864(m, 16)
	a = m.M
	if ah != 0 {
		goto cy
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn27(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g4
	fm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(R))) = fm
	goto V
cx:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = d2 ^ 3
	g0 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aI = g0
cA:
	if 4294967293 < uint32(aI) {
		goto cB
	}
	bv = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if bv == aI {
		goto cC
	}
	d3 = bv
cD:
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = d3
	if bv != aI {
		aI = bv
		goto cA
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d4 = d2
	d5 = g2
	d6 = g1
	goto W
cB:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H != 0 {
		goto cE
	}
	bx = 1
	goto t
cC:
	d3 = aI + 1
	goto cD
cE:
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = Fn1864(m, H)
	a = m.M
	if bw == 0 {
		goto cz
	}
	if H == 0 {
		bx = bw
		goto t
	}
	base.MemoryCopy(m, bw, g3, H)
	bx = bw
	goto t
cy:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah))) = H
	d4 = ah | 3
	d5 = bx
	d6 = H
	goto W
aZ:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = aJ * 12
	cp = Fn1865(m, co)
	a = m.M
	if cp == 0 {
		goto am
	}
	bz = cp
	cq = co
	h = g8
	eb = aJ
cF:
	if cq == 0 {
		goto cG
	}
	S = b + 320
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch g9&3 + -1 {
	default:
	case 1:
		goto cH
	case 2:
		goto cI
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ha
	fu = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(S))) = fu
X:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = hg
	fw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(bz))) = fw
	eh = 12
	ei = eb + -1
	if ei != 0 {
		bz = bz + eh
		cq = cq + -12
		h = h + eh
		eb = ei
		goto cF
	}
cG:
	cz = base.I64_extend_i32_u(cp)
	goto a0
Y:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(S))) = ee
	goto X
u:
	ai = Fn1864(m, 16)
	a = m.M
	if ai != 0 {
		goto cJ
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn27(m, 1, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = hf
	fv = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(S))) = fv
	goto X
cI:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	cr = ec ^ 3
	hb = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aK = hb
cL:
	if 4294967293 < uint32(aK) {
		goto cM
	}
	bA = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if bA == aK {
		goto cN
	}
	ed = bA
cO:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = ed
	if bA != aK {
		aK = bA
		goto cL
	}
	hc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = ec
	ef = hd
	eg = hc
	goto Y
cM:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I != 0 {
		goto cP
	}
	bC = 1
	goto u
cN:
	ed = aK + 1
	goto cO
cP:
	he = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = Fn1864(m, I)
	a = m.M
	if bB == 0 {
		goto cK
	}
	if I == 0 {
		bC = bB
		goto u
	}
	base.MemoryCopy(m, bB, he, I)
	bC = bB
	goto u
cJ:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	ee = ai | 3
	ef = bC
	eg = I
	goto Y
}
func Fn1225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, fu, b, aG, cc, fv, fw, bg, cd, fx, n, fy, fz, fA, bh, ce int32
	var fB, o, fC, fD, fE, bi, cf, fF, p, fG, fH, fI, bj, cg, fJ, q int32
	var fK, fL, fM, bk, ch, fN, r, fO, fP, fQ, bl, ci, fR, s, fS, fT int32
	var fU, bm, cj, fV, t, fW, fX, fY, bn, ck, fZ, u, f0, f1, f2, bo int32
	var cl, f3, v, f4, f5, f6, bp, cm, f7, w, f8, f9, ga, bq, cn, gb int32
	var x, gc, gd, R, ge, c, br, co, gf, cp, cq, gg, gh, gi, aH, gj int32
	var gk, gl, bs, gm, X, cr, gn, gp, gq, gr, gs, gt, bt, cs, gu, y int32
	var gv, gw, bu, gx, Y, ct, gy, gz, gA, gB, gC, gD, bv, cu, gE, z int32
	var gF, gG, cv, bw, cw, gH, A, gI, gJ, bx, gK, cx, ao, cy, gL, gM int32
	var gN, by, cz, gO, B, gP, gQ, bz, gR, cA, ap, gS, gT, gU, l, bA int32
	var ag, cB, bB, cC, gV, f, C, aq, gW, d, cD, cE, gX, gY, gZ, g0 int32
	var g1, bC, g2, g3, g4, g5, P, bD, g6, g7, cF, bE, cG, g8, g9, ha int32
	var S, aI, aJ, cH, hb, cI, K, hc, hd, cJ, he, i, cK, bF, cL, cM int32
	var cN, cO, aK, cP, hf, hg, hh, hi, cQ, cR, cS, cT, bG, cU, hj, ar int32
	var cV, cW, hk, cX, L, hl, hm, cY, hn, cZ, N, ho, ah, c0, c1, as int32
	var c2, T, ai, c3, j, O, U, V, aL, aM, aN, hp, c4, hq, bH, hr int32
	var hs, ht, aO, hu, c5, hv, Z, hw, hx, hy, hz, hA, hB, hC, aj, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, D, bI, c6, c7, c8, c9, aP, da, hL int32
	var hM, hN, hO, db, dc, dd, de, bJ, df, hP, at, hQ, E, bK, dg, dh int32
	var di, dj, aQ, dk, hR, hS, hT, hU, dl, dm, dn, do, bL, dp, hV, au int32
	var dq, dr, hW, ds, aR, hX, F, bM, dt, du, dv, dw, aS, dx, hY, hZ int32
	var h0, h1, dy, dz, dA, dB, bN, dC, h2, av, aT, h3, dD, dE, bO, dF int32
	var dG, h4, G, bP, dH, dI, dJ, dK, aU, dL, h5, h6, h7, h8, dM, dN int32
	var dO, dP, bQ, dQ, h9, aw, bR, ia, dR, aa, ib, ic, dS, dT, id, dU int32
	var ab, ie, dV, dW, ig, g, H, ax, ih, e, dX, dY, ii, ij, ik, il int32
	var im, bS, in, io, ip, iq, Q, ir, dZ, is, d0, d1, it, d2, d3, iu int32
	var iv, iw, ix, iy, iz, iA, d4, ak, iB, d5, al, iC, d6, am, aV, aW int32
	var aX, aY, d7, iD, aZ, bT, d8, bU, d9, ea, eb, iE, ec, ac, iF, iG int32
	var a0, ad, iH, a1, ed, iI, a2, ay, ee, iJ, ef, a3, eg, eh, iK, a4 int32
	var iL, iM, ei, ej, ek, iN, el, ae, iO, az, aA, a5, a6, iP, em, bV int32
	var en, eo, a7, ep, eq, iQ, iR, W, h, er, bW, es, et, eu, ev, a8 int32
	var ew, iS, iT, iU, iV, ex, ey, ez, eA, bX, eB, iW, aB, I, bY, eC int32
	var eD, eE, eF, a9, eG, iX, iY, iZ, i0, eH, eI, eJ, eK, bZ, eL, i1 int32
	var aC, eM, i2, J, b0, eN, eO, eP, eQ, ba, eR, i3, i4, i5, i6, eS int32
	var eT, eU, eV, b1, eW, i7, aD, an, i8, k, eX, b2, eY, eZ, e0, e1 int32
	var bb, e2, i9, ja, jb, jc, e3, e4, e5, e6, b3, e7, jd, aE, e8 int32
	var b4, je, jf, e9, jg, jh, ji, fa, jj, jk, jl, fb, jm, jn, jo, fc int64
	var jp, jq, jr, fd, js, jt, ju, fe, jv, jw, jx, ff, jy, jz, jA, fg int64
	var jB, jC, jD, fh, jE, jF, fi, jG, jH, fj, jI, jJ, jK, fk, jL, jM int64
	var jN, fl, jO, jP, fm, jQ, jR, jS, jT, fn, jU, jV, jW, jX, jY, jZ int64
	var j0, b5, b6, b7, fo, j1, j2, bc, fp, j3, j4, j5, fq, fr, aF, bd int64
	var j6, j7, j8, fs, j9, ka, kb, kc, kd, ke, b8, b9, ca, kf, kg, be int64
	var bf, ft, cb, kh, ki, kj, kk int64
	var kl float32
	var km float64
	_, _ = he, iJ
	af = 0
	b4 = 0
	fu = m.G0
	b = fu - 128
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG < af {
		goto U
	}
	cc = 21
V:
	switch cc {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(fv)
	bg = 48
	cd = b + bg
	fx = m.G0
	n = fx - bg
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	je = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = jf
	e9 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e9)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e9)%64) | base.I64_extend_i32_u(n+16)
	fy = Fn1553(m, 1049437, n+32)
	a = m.M
	m.G0 = n + bg
	fz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fy
a:
	m.G0 = b + 128
	return
p:
	i8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i8)
	if ag == an {
		goto ar
	}
	k = an
	eX = int32(uint32(ag-an) >> 4)
as:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b2 < 0 {
		goto at
	}
	eY = 21
au:
	switch eY {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto av
	case 14:
		goto aw
	case 17, 19:
		goto ax
	case 20:
		goto ay
	default:
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e0 == 0 {
		goto az
	}
	e1 = e0
	bb = eZ
aA:
	Fn1061(m, bb)
	a = m.M
	Fn1061(m, bb+16)
	a = m.M
	e2 = e1 + -1
	if e2 != 0 {
		e1 = e2
		bb = bb + 32
		goto aA
	}
az:
	if b2 == 0 {
		goto g
	}
	aE = eZ
q:
	Fn1867(m, aE)
	a = m.M
g:
	e8 = eX + -1
	if e8 != 0 {
		k = k + 16
		eX = e8
		goto as
	}
ar:
	if cB == 0 {
		goto a
	}
	Fn1868(m, l)
	a = m.M
	goto a
f:
	if as == W {
		goto aB
	}
	h = W
	er = int32(uint32(as-W) >> 5)
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if bW < 0 {
		goto aD
	}
	es = 21
aE:
	switch es {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aF
	case 14:
		goto aG
	case 17, 19:
		goto aH
	case 20:
		goto aI
	default:
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eu == 0 {
		goto aJ
	}
	ev = eu
	a8 = et
aK:
	Fn1061(m, a8)
	a = m.M
	Fn1061(m, a8+16)
	a = m.M
	ew = ev + -1
	if ew != 0 {
		ev = ew
		a8 = a8 + 32
		goto aK
	}
aJ:
	if bW == 0 {
		goto h
	}
	aB = et
r:
	Fn1867(m, aB)
	a = m.M
h:
	I = h + 16
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if bY < 0 {
		goto aL
	}
	eC = 21
aM:
	switch eC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aN
	case 14:
		goto aO
	case 17, 19:
		goto aP
	case 20:
		goto aQ
	default:
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if eE == 0 {
		goto aR
	}
	eF = eE
	a9 = eD
aS:
	Fn1061(m, a9)
	a = m.M
	Fn1061(m, a9+16)
	a = m.M
	eG = eF + -1
	if eG != 0 {
		eF = eG
		a9 = a9 + 32
		goto aS
	}
aR:
	if bY == 0 {
		goto i
	}
	aC = eD
s:
	Fn1867(m, aC)
	a = m.M
i:
	eM = er + -1
	if eM != 0 {
		h = h + 32
		er = eM
		goto aC
	}
aB:
	if aG != 0 {
		Fn1868(m, ah)
		a = m.M
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i2 == -1 {
		goto a
	}
	J = b + 48
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b0 < 0 {
		goto aT
	}
	eN = 21
aU:
	switch eN {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto aV
	case 14:
		goto aW
	case 17, 19:
		goto aX
	case 20:
		goto aY
	default:
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if eP == 0 {
		goto aZ
	}
	eQ = eP
	ba = eO
a0:
	Fn1061(m, ba)
	a = m.M
	Fn1061(m, ba+16)
	a = m.M
	eR = eQ + -1
	if eR != 0 {
		eQ = eR
		ba = ba + 32
		goto a0
	}
aZ:
	if b0 == 0 {
		goto j
	}
	aD = eO
t:
	Fn1867(m, aD)
	a = m.M
j:
	goto a
I:
	a7 = eo<<8 | en&252
	ep = a7 + 12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq + -1
	if eq != 0 {
		W = bV
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iQ != 0 {
		iR = *(*int32)(unsafe.Add(a, uint32(a7+4)))
		Fn1868(m, iR)
		a = m.M
	}
	Fn1868(m, a7)
	a = m.M
	W = bV
	goto f
u:
	iP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	em = 3
	if aA&em != em {
		W = az
		goto f
	}
	bV = az
	en = aA
	eo = a6
	goto I
J:
	iN = m.G0
	el = 16
	ae = iN - el
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ae)
	iO = Fn1273(m, 1060390, ae+8)
	a = m.M
	m.G0 = ae + el
	az = ei
	aA = ej
	a5 = iO
	a6 = ek
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	if base.I32_wrap_i64(ft)&1 == 0 {
		ei = aZ
		ej = bT
		ek = bU
		goto J
	}
	eb = bT & 255
	if eb != 0 {
		goto a1
	}
	iE = m.G0
	ec = 16
	ac = iE - ec
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ac)
	iF = Fn1273(m, 1060390, ac+8)
	a = m.M
	m.G0 = ac + ec
	iG = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iF
	W = aZ
	goto f
a2:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iD
	an = bE
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = c0 << 5
	as = ah + c1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if c0 != 0 {
		goto a3
	}
	ei = ah
	ej = af
	ek = af
	goto J
ap:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l + bA<<4
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bA == 0 {
		cY = l
		goto L
	}
	bB = l + 16
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if cC == -1 {
		cY = bB
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	jW = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	f = b + 104
	C = b + 8
	aq = 0
	gW = m.G0
	d = gW - 32
	m.G0 = d
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if cD < aq {
		goto a4
	}
	cE = 21
a5:
	switch cE + -1 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	default:
	}
	gX = Fn1179(m, C, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gX
be:
	m.G0 = d + 32
	bD = 1
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g6 != bD {
		goto bf
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g7
	an = bB
	goto p
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jU = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jV
	gR = m.G0
	cA = 32
	ap = gR - cA
	m.G0 = ap
	gS = 9
	*(*uint8)(unsafe.Add(a, uint32(ap)+8)) = uint8(gS)
	gT = Fn1556(m, ap+8, ap+31, 1105232)
	a = m.M
	gU = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gT
	Fn1061(m, b+48)
	a = m.M
	m.G0 = ap + cA
	Fn1868(m, bz)
	a = m.M
	goto a
an:
	gN = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gN)
	by = 48
	cz = b + by
	gO = m.G0
	B = gO - by
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 127
	jS = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = jT
	fn = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fn)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fn)%64) | base.I64_extend_i32_u(B+16)
	gP = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + by
	gQ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gP
	goto a
am:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jQ = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jR
	gK = m.G0
	cx = 32
	ao = gK - cx
	m.G0 = ao
	cy = 8
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(cy)
	gL = Fn1556(m, ao+cy, ao+31, 1105232)
	a = m.M
	gM = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gL
	Fn1061(m, b+48)
	a = m.M
	m.G0 = ao + cx
	Fn1868(m, bx)
	a = m.M
	goto a
al:
	cv = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(cv)
	bw = 48
	cw = b + bw
	gH = m.G0
	A = gH - bw
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 127
	jO = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = jP
	fm = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fm)%64) | base.I64_extend_i32_u(A+cv)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fm)%64) | base.I64_extend_i32_u(A+16)
	gI = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + bw
	gJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gI
	goto a
ak:
	jL = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gD = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jL
	bv = 48
	cu = b + bv
	gE = m.G0
	z = gE - bv
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 127
	jM = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = jN
	fl = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fl)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fl)%64) | base.I64_extend_i32_u(z+16)
	gF = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + bv
	gG = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gF
	goto a
aj:
	bu = l1 + 4
	gx = m.G0
	Y = gx - 32
	m.G0 = Y
	ct = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ct
	gz = 6
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(gz)
	gA = Fn1556(m, Y+8, Y+31, 1105232)
	a = m.M
	gB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gA
	gC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gC == 0 {
		goto bg
	}
	Fn1867(m, ct)
	a = m.M
bg:
	m.G0 = Y + 32
	goto a
ai:
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gt = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gt)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jI
	bt = 48
	cs = b + bt
	gu = m.G0
	y = gu - bt
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 127
	jJ = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = jK
	fk = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fk)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fk)%64) | base.I64_extend_i32_u(y+16)
	gv = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + bt
	gw = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gv
	goto a
ah:
	bs = l1 + 4
	gm = m.G0
	X = gm - 32
	m.G0 = X
	cr = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cr
	gp = 5
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(gp)
	gq = Fn1556(m, X+8, X+31, 1105232)
	a = m.M
	gr = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gq
	gs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gs == 0 {
		goto bh
	}
	Fn1867(m, cr)
	a = m.M
bh:
	m.G0 = X + 32
	goto a
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ge = m.G0
	c = ge - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(R) < 128 {
		goto bi
	}
	br = R&63 | -128
	co = int32(uint32(R) >> 6)
	if 2048 <= uint32(R) {
		goto bj
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(br)
	gf = co | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gf)
	aH = 2
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	gj = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gk = Fn1556(m, c+8, c+31, 1105232)
	a = m.M
	gl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
	m.G0 = c + 32
	goto a
af:
	km = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ga = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ga)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = km
	bq = 48
	cn = b + bq
	gb = m.G0
	x = gb - bq
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 127
	jG = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = jH
	fj = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fj)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fj)%64) | base.I64_extend_i32_u(x+16)
	gc = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + bq
	gd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gc
	goto a
ae:
	kl = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	f6 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f6)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_promote_f32(kl)
	bp = 48
	cm = b + bp
	f7 = m.G0
	w = f7 - bp
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 127
	jE = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jF
	fi = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fi)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fi)%64) | base.I64_extend_i32_u(w+16)
	f8 = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + bp
	f9 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
ad:
	jB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f2)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	bo = 48
	cl = b + bo
	f3 = m.G0
	v = f3 - bo
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 127
	jC = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jD
	fh = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fh)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fh)%64) | base.I64_extend_i32_u(v+16)
	f4 = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + bo
	f5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f4
	goto a
ac:
	jy = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	fY = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jy
	bn = 48
	ck = b + bn
	fZ = m.G0
	u = fZ - bn
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 127
	jz = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jA
	fg = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fg)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fg)%64) | base.I64_extend_i32_u(u+16)
	f0 = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + bn
	f1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
ab:
	jv = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jv
	bm = 48
	cj = b + bm
	fV = m.G0
	t = fV - bm
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 127
	jw = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jx
	ff = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ff)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ff)%64) | base.I64_extend_i32_u(t+16)
	fW = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + bm
	fX = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fW
	goto a
aa:
	js = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	fQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = js
	bl = 48
	ci = b + bl
	fR = m.G0
	s = fR - bl
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 127
	jt = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ju
	fe = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fe)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fe)%64) | base.I64_extend_i32_u(s+16)
	fS = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + bl
	fT = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
Z:
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fM)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jp
	bk = 48
	ch = b + bk
	fN = m.G0
	r = fN - bk
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	jq = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jr
	fd = 32
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fd)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fd)%64) | base.I64_extend_i32_u(r+16)
	fO = Fn1553(m, 1049437, r+32)
	a = m.M
	m.G0 = r + bk
	fP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fO
	goto a
Y:
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jm
	bj = 48
	cg = b + bj
	fJ = m.G0
	q = fJ - bj
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	jn = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jo
	fc = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fc)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fc)%64) | base.I64_extend_i32_u(q+16)
	fK = Fn1553(m, 1049437, q+32)
	a = m.M
	m.G0 = q + bj
	fL = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
X:
	jj = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jj
	bi = 48
	cf = b + bi
	fF = m.G0
	p = fF - bi
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	jk = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jl
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fb)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fb)%64) | base.I64_extend_i32_u(p+16)
	fG = Fn1553(m, 1049437, p+32)
	a = m.M
	m.G0 = p + bi
	fH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fG
	goto a
W:
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jg
	bh = 48
	ce = b + bh
	fB = m.G0
	o = fB - bh
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1105232
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 127
	jh = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ji
	fa = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fa)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fa)%64) | base.I64_extend_i32_u(o+16)
	fC = Fn1553(m, 1049437, o+32)
	a = m.M
	m.G0 = o + bh
	fD = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fC
	goto a
U:
	cc = aG ^ -2147483648
	goto V
bi:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(R)
	aH = 1
	goto E
bj:
	cp = int32(uint32(R) >> 12)
	cq = co&63 | -128
	if !(65535 < uint32(R)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(br)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cq)
		gg = cp | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gg)
		aH = 3
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cq)
	gh = cp&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gh)
	gi = int32(uint32(R)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gi)
	aH = 4
	goto E
L:
	hn = m.G0
	cZ = 32
	N = hn - cZ
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1103496
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	fr = 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fr)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fr)%64) | base.I64_extend_i32_u(N+4)
	ho = Fn1273(m, 1049375, N+16)
	a = m.M
	m.G0 = N + cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	an = cY
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	Fn1061(m, C)
	a = m.M
	goto be
v:
	P = 0
	goto c
bd:
	b7 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if -1 < b7 {
		goto bk
	}
	g4 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g4)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b7
	g5 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g5
	P = 1
	goto c
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if -1 < bC {
		goto bl
	}
	g2 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g2)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bC)
	g3 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g3
	P = 1
	goto c
bb:
	b6 = int64(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b6 {
		goto bm
	}
	g0 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b6
	g1 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g1
	P = 1
	goto c
ba:
	b5 = int64(*(*int8)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b5 {
		goto bn
	}
	gY = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gY)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b5
	gZ = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gZ
	P = 1
	goto c
a9:
	j0 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j0
	P = aq
	goto c
a8:
	jZ = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jZ
	P = aq
	goto c
a7:
	jY = int64(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jY
	P = aq
	goto c
a6:
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jX
	P = aq
	goto c
a4:
	cE = cD ^ -2147483648
	goto a5
bn:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b5
	goto v
bm:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b6
	goto v
bl:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bC)
	goto v
bk:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b7
	goto v
bf:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	cF = 0
	if bA != 1 {
		goto bo
	}
	S = bB
	aI = bD
	aJ = cF
	bc = b4
M:
	if aJ&255 != 0 {
		goto bp
	}
	cH = 1
	hb = m.G0
	cI = 32
	K = hb - cI
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1103496
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cH
	fp = 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fp)%64) | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(cH)<<(uint(fp)%64) | base.I64_extend_i32_u(K+4)
	hc = Fn1273(m, 1049375, K+16)
	a = m.M
	m.G0 = K + cI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hc
	an = S
	goto p
bo:
	bE = l + 32
	cG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cG == -1 {
		S = bE
		aI = bD
		aJ = cF
		bc = b4
		goto M
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g8
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	Fn1181(m, b+104, b+8)
	a = m.M
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if g9 == 0 {
		goto a2
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = bE
	aI = 2
	aJ = ha
	bc = j2
	goto M
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hd)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	j3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j5
	cJ = int32(uint32(ag-S) >> 4)
	he = base.B2i32(ag == S)
	if ag == S {
		goto bq
	}
	i = S
	cK = cJ
br:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF < 0 {
		goto bs
	}
	cL = 21
bt:
	switch cL {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bu
	case 14:
		goto bv
	case 17, 19:
		goto bw
	case 20:
		goto bx
	default:
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cN == 0 {
		goto by
	}
	cO = cN
	aK = cM
bz:
	Fn1061(m, aK)
	a = m.M
	Fn1061(m, aK+16)
	a = m.M
	cP = cO + -1
	if cP != 0 {
		cO = cP
		aK = aK + 32
		goto bz
	}
by:
	if bF == 0 {
		goto k
	}
	ar = cM
w:
	Fn1867(m, ar)
	a = m.M
k:
	cV = cK + -1
	if cV != 0 {
		i = i + 16
		cK = cV
		goto br
	}
bq:
	if cB != 0 {
		Fn1868(m, l)
		a = m.M
	}
	if ag == S {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	cW = 8
	hk = m.G0
	cX = 32
	L = hk - cX
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + cW
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cJ + aI
	fq = 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fq)%64) | base.I64_extend_i32_u(L+cW)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fq)%64) | base.I64_extend_i32_u(L+4)
	hl = Fn1273(m, 1049375, L+16)
	a = m.M
	m.G0 = L + cX
	hm = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hm)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hl
	Fn1077(m, b+48)
	a = m.M
	goto a
bx:
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cS == 0 {
		goto bA
	}
	cT = cS
	bG = cR
bB:
	Fn1061(m, bG)
	a = m.M
	cU = cT + -1
	if cU != 0 {
		cT = cU
		bG = bG + 16
		goto bB
	}
bA:
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hj == 0 {
		goto k
	}
	ar = cR
	goto w
bw:
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1061(m, cQ)
	a = m.M
	ar = cQ
	goto w
bv:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hh == 0 {
		goto k
	}
	hi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = hi
	goto w
bu:
	hf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hf == 0 {
		goto k
	}
	hg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = hg
	goto w
bs:
	cL = bF ^ -2147483648
	goto bt
a3:
	c2 = 4
	T = b + 104 | c2
	ai = b + 48 | c2
	c3 = 0
	j = ah
	O = c3
	aF = 0
	U = c3
	bd = b4
	V = af
	aL = af
	aM = af
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == -1 {
		goto bD
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hp
	j6 = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(T))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN < 0 {
		goto bE
	}
	c4 = 21
bF:
	switch c4 + -1 {
	case 0:
		goto bG
	default:
	case 3:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 13:
		goto bK
	case 14:
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dq = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	dr = b + 104
	hW = m.G0
	ds = 16
	aR = hW - ds
	m.G0 = aR
	Fn1266(m, aR, dr)
	a = m.M
	hX = Fn1556(m, aR, b+127, 1104584)
	a = m.M
	Fn1061(m, dr)
	a = m.M
	m.G0 = aR + ds
	az = dq
	aA = O
	a5 = hX
	a6 = V
	goto u
bM:
	aZ = as
	bT = aV
	ft = be
	d8 = int32(uint32(c1+-32)>>5) + 1
	cb = bf
	bU = aW
	d9 = aX
	ea = aY
	goto K
F:
	d7 = j + 32
	if d7 != as {
		j = d7
		O = aV
		aF = be
		U = U + 1
		bd = bf
		V = aW
		aL = aX
		aM = aY
		goto bC
	}
	goto bM
bN:
	iC = m.G0
	d6 = 16
	am = iC - d6
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(am))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(d6)<<32 | base.I64_extend_i32_u(am)
	Fn92(m, 1050220, am+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iB = m.G0
	d5 = 16
	al = iB - d5
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(al))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(d5)<<32 | base.I64_extend_i32_u(al)
	Fn92(m, 1050220, al+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iA = m.G0
	d4 = 16
	ak = iA - d4
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(d4)<<32 | base.I64_extend_i32_u(ak)
	Fn92(m, 1050220, ak+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	if d0 == d1 {
		goto bN
	}
	it = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = it
	kg = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(T))) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	Fn1181(m, b+88, b+104)
	a = m.M
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if d2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	d3 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	iu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iv = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iv)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iu
	W = d3
	goto f
N:
	if aF != 1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dT = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	id = m.G0
	dU = 16
	ab = id - dU
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ab)
	ie = Fn1273(m, 1060410, ab+8)
	a = m.M
	m.G0 = ab + dU
	az = dT
	aA = O
	a5 = ie
	a6 = V
	goto u
O:
	if O&255 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	bR = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	ia = m.G0
	dR = 16
	aa = ia - dR
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aa)
	ib = Fn1273(m, 1060410, aa+8)
	a = m.M
	m.G0 = aa + dR
	ic = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ic)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ib
	dS = 3
	if O&dS == dS {
		bV = bR
		en = O
		eo = V
		goto I
	}
	W = bR
	goto f
P:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dG = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	if dF == dG {
		goto bP
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h4
	j9 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(T))) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	G = b + 104
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if bP < 0 {
		goto bT
	}
	dH = 21
bU:
	switch dH {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto bV
	case 14:
		goto bW
	case 17, 19:
		goto bX
	case 20:
		goto bY
	default:
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dJ == 0 {
		goto bZ
	}
	dK = dJ
	aU = dI
b0:
	Fn1061(m, aU)
	a = m.M
	Fn1061(m, aU+16)
	a = m.M
	dL = dK + -1
	if dL != 0 {
		dK = dL
		aU = aU + 32
		goto b0
	}
bZ:
	if bP == 0 {
		goto l
	}
	aw = dI
x:
	Fn1867(m, aw)
	a = m.M
l:
	aV = O
	be = aF
	bf = bd
	aW = V
	aX = aL
	aY = aM
	goto F
G:
	switch bO {
	default:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	}
Q:
	Fn1868(m, dD)
	a = m.M
	bO = dE
	goto G
H:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h3 == 0 {
		bO = aT
		goto G
	}
	dD = Z
	dE = aT
	goto Q
e:
	aT = 2
	goto H
b:
	F = b + 104
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if bM < 0 {
		goto b1
	}
	dt = 21
b2:
	switch dt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto b3
	case 14:
		goto b4
	case 17, 19:
		goto b5
	case 20:
		goto b6
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dv == 0 {
		goto b7
	}
	dw = dv
	aS = du
b8:
	Fn1061(m, aS)
	a = m.M
	Fn1061(m, aS+16)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		aS = aS + 32
		goto b8
	}
b7:
	if bM == 0 {
		goto m
	}
	av = du
y:
	Fn1867(m, av)
	a = m.M
m:
	goto P
bD:
	aZ = j + 32
	bT = O
	ft = aF
	d8 = U
	cb = bd
	bU = V
	d9 = aL
	ea = aM
	goto K
z:
	E = b + 104
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if bK < 0 {
		goto b9
	}
	dg = 21
ca:
	switch dg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto cb
	case 14:
		goto cc
	case 17, 19:
		goto cd
	case 20:
		goto ce
	default:
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	di = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if di == 0 {
		goto cf
	}
	dj = di
	aQ = dh
cg:
	Fn1061(m, aQ)
	a = m.M
	Fn1061(m, aQ+16)
	a = m.M
	dk = dj + -1
	if dk != 0 {
		dj = dk
		aQ = aQ + 32
		goto cg
	}
cf:
	if bK == 0 {
		goto n
	}
	au = dh
A:
	Fn1867(m, au)
	a = m.M
n:
	goto N
ch:
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	if hQ != 25705 {
		goto b
	}
	goto z
B:
	D = b + 104
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI < 0 {
		goto ci
	}
	c6 = 21
cj:
	switch c6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto ck
	case 14:
		goto cl
	case 17, 19:
		goto cm
	case 20:
		goto cn
	default:
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if c8 == 0 {
		goto co
	}
	c9 = c8
	aP = c7
cp:
	Fn1061(m, aP)
	a = m.M
	Fn1061(m, aP+16)
	a = m.M
	da = c9 + -1
	if da != 0 {
		c9 = da
		aP = aP + 32
		goto cp
	}
co:
	if bI == 0 {
		goto o
	}
	at = c7
C:
	Fn1867(m, at)
	a = m.M
o:
	goto O
cq:
	hK = *(*int32)(unsafe.Add(a, uint32(c5)))
	if hK != 1701667182 {
		goto b
	}
	goto B
bL:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hD + -2 {
	case 0:
		goto cr
	default:
		goto b
	case 2:
		goto cs
	}
bK:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hw + -2 {
	case 0:
		goto ct
	default:
		goto e
	case 2:
		goto cu
	}
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hv + -2 {
	case 0:
		goto ch
	default:
		goto b
	case 2:
		goto cq
	}
bI:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hr + -2 {
	case 0:
		goto cv
	default:
	case 2:
		goto cw
	}
R:
	aO = 2
S:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hu != 0 {
		dD = bH
		dE = aO
		goto Q
	}
	bO = aO
	goto G
bH:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if 1 < uint64(fs) {
		goto b
	}
	switch base.I32_wrap_i64(fs) {
	default:
		goto z
	case 1:
		goto B
	}
bG:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	switch hq {
	case 0:
		goto z
	case 1:
		goto B
	default:
		goto b
	}
bE:
	c4 = aN ^ -2147483648
	goto bF
cw:
	ht = *(*int32)(unsafe.Add(a, uint32(bH)))
	if ht != 1701667182 {
		goto R
	}
	aO = 1
	goto S
cv:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if hs != 25705 {
		goto R
	}
	aO = 0
	goto S
cu:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hz != 110 {
		goto e
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if hA != 97 {
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if hB != 109 {
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if hC != 101 {
		goto e
	}
	aT = 1
	goto H
ct:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hx != 105 {
		goto e
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if hy != 100 {
		goto e
	}
	aT = 0
	goto H
cs:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hG != 110 {
		goto b
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if hH != 97 {
		goto b
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	if hI != 109 {
		goto b
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	if hJ == 101 {
		goto B
	}
	goto b
cr:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if hE != 105 {
		goto b
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if hF != 100 {
		goto b
	}
	goto z
cn:
	dc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if dd == 0 {
		goto cx
	}
	de = dd
	bJ = dc
cy:
	Fn1061(m, bJ)
	a = m.M
	df = de + -1
	if df != 0 {
		de = df
		bJ = bJ + 16
		goto cy
	}
cx:
	hP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hP == 0 {
		goto o
	}
	at = dc
	goto C
cm:
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, db)
	a = m.M
	at = db
	goto C
cl:
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hN == 0 {
		goto o
	}
	hO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = hO
	goto C
ck:
	hL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hL == 0 {
		goto o
	}
	hM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = hM
	goto C
ci:
	c6 = bI ^ -2147483648
	goto cj
ce:
	dm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dn == 0 {
		goto cz
	}
	do = dn
	bL = dm
cA:
	Fn1061(m, bL)
	a = m.M
	dp = do + -1
	if dp != 0 {
		do = dp
		bL = bL + 16
		goto cA
	}
cz:
	hV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hV == 0 {
		goto n
	}
	au = dm
	goto A
cd:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, dl)
	a = m.M
	au = dl
	goto A
cc:
	hT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hT == 0 {
		goto n
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = hU
	goto A
cb:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hR == 0 {
		goto n
	}
	hS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = hS
	goto A
b9:
	dg = bK ^ -2147483648
	goto ca
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dA == 0 {
		goto cB
	}
	dB = dA
	bN = dz
cC:
	Fn1061(m, bN)
	a = m.M
	dC = dB + -1
	if dC != 0 {
		dB = dC
		bN = bN + 16
		goto cC
	}
cB:
	h2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h2 == 0 {
		goto m
	}
	av = dz
	goto y
b5:
	dy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn1061(m, dy)
	a = m.M
	av = dy
	goto y
b4:
	h0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h0 == 0 {
		goto m
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = h1
	goto y
b3:
	hY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hY == 0 {
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = hZ
	goto y
b1:
	dt = bM ^ -2147483648
	goto b2
bY:
	dN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dO == 0 {
		goto cD
	}
	dP = dO
	bQ = dN
cE:
	Fn1061(m, bQ)
	a = m.M
	dQ = dP + -1
	if dQ != 0 {
		dP = dQ
		bQ = bQ + 16
		goto cE
	}
cD:
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h9 == 0 {
		goto l
	}
	aw = dN
	goto x
bX:
	dM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1061(m, dM)
	a = m.M
	aw = dM
	goto x
bW:
	h7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h7 == 0 {
		goto l
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = h8
	goto x
bV:
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h5 == 0 {
		goto l
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = h6
	goto x
bT:
	dH = bP ^ -2147483648
	goto bU
bS:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dW = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	if dV == dW {
		goto bO
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ig
	ka = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	g = b + 88
	H = b + 104
	ax = 0
	ih = m.G0
	e = ih - 32
	m.G0 = e
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if dX < ax {
		goto cF
	}
	dY = 21
cG:
	switch dY + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	default:
	}
	ii = Fn1179(m, H, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ii
cP:
	m.G0 = e + 32
	ir = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ir == 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dZ = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	is = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = dZ
	aA = O
	a5 = is
	a6 = V
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	Fn1061(m, H)
	a = m.M
	goto cP
D:
	Q = 0
	goto d
cO:
	ca = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if -1 < ca {
		goto cR
	}
	ip = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	iq = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iq
	Q = 1
	goto d
cN:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < bS {
		goto cS
	}
	in = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bS)
	io = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = io
	Q = 1
	goto d
cM:
	b9 = int64(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b9 {
		goto cT
	}
	il = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(il)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b9
	im = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = im
	Q = 1
	goto d
cL:
	b8 = int64(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b8 {
		goto cU
	}
	ij = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ij)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b8
	ik = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ik
	Q = 1
	goto d
cK:
	ke = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ke
	Q = ax
	goto d
cJ:
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kd
	Q = ax
	goto d
cI:
	kc = int64(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kc
	Q = ax
	goto d
cH:
	kb = int64(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kb
	Q = ax
	goto d
cF:
	dY = dX ^ -2147483648
	goto cG
cU:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b8
	goto D
cT:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b9
	goto D
cS:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bS)
	goto D
cR:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ca
	goto D
cQ:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aV = O
	be = 1
	bf = kf
	aW = V
	aX = aL
	aY = aM
	goto F
bR:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+89)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = d2
	be = aF
	bf = bd
	aW = iw | ix<<16
	aX = iy
	aY = iz
	goto F
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ea
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU<<8 | eb
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cb
	kh = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kk
	ad = b + 48
	iH = m.G0
	a1 = iH - 16
	m.G0 = a1
	ed = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ed == a0 {
		a4 = a0
		goto T
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	ee = int32(uint32(a2-ay) >> 5)
	iJ = base.B2i32(a2 == ay)
	if a2 == ay {
		goto cV
	}
	ef = ee
	a3 = ay
cW:
	Fn1061(m, a3)
	a = m.M
	Fn1061(m, a3+16)
	a = m.M
	eg = ef + -1
	if eg != 0 {
		ef = eg
		a3 = a3 + 32
		goto cW
	}
cV:
	if iI == 0 {
		goto cX
	}
	Fn1867(m, ed)
	a = m.M
cX:
	if a2 == ay {
		a4 = a0
		goto T
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eh
	iK = Fn1184(m, eh+ee, a1+12, 1106512)
	a = m.M
	a4 = iK
T:
	iL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if iL == -1 {
		goto cY
	}
	Fn1061(m, ad)
	a = m.M
cY:
	m.G0 = a1 + 16
	if a4 == 0 {
		goto a
	}
	iM = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	Fn1077(m, b+8)
	a = m.M
	goto a
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ez == 0 {
		goto cZ
	}
	eA = ez
	bX = ey
c0:
	Fn1061(m, bX)
	a = m.M
	eB = eA + -1
	if eB != 0 {
		eA = eB
		bX = bX + 16
		goto c0
	}
cZ:
	iW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iW == 0 {
		goto h
	}
	aB = ey
	goto r
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, ex)
	a = m.M
	aB = ex
	goto r
aG:
	iU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iU == 0 {
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = iV
	goto r
aF:
	iS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iS == 0 {
		goto h
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = iT
	goto r
aD:
	es = bW ^ -2147483648
	goto aE
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eJ == 0 {
		goto c1
	}
	eK = eJ
	bZ = eI
c2:
	Fn1061(m, bZ)
	a = m.M
	eL = eK + -1
	if eL != 0 {
		eK = eL
		bZ = bZ + 16
		goto c2
	}
c1:
	i1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i1 == 0 {
		goto i
	}
	aC = eI
	goto s
aP:
	eH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn1061(m, eH)
	a = m.M
	aC = eH
	goto s
aO:
	iZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iZ == 0 {
		goto i
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aC = i0
	goto s
aN:
	iX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iX == 0 {
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aC = iY
	goto s
aL:
	eC = bY ^ -2147483648
	goto aM
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eU == 0 {
		goto c3
	}
	eV = eU
	b1 = eT
c4:
	Fn1061(m, b1)
	a = m.M
	eW = eV + -1
	if eW != 0 {
		eV = eW
		b1 = b1 + 16
		goto c4
	}
c3:
	i7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i7 == 0 {
		goto j
	}
	aD = eT
	goto t
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, eS)
	a = m.M
	aD = eS
	goto t
aW:
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i5 == 0 {
		goto j
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aD = i6
	goto t
aV:
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i3 == 0 {
		goto j
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aD = i4
	goto t
aT:
	eN = b0 ^ -2147483648
	goto aU
ay:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e5 == 0 {
		goto c5
	}
	e6 = e5
	b3 = e4
c6:
	Fn1061(m, b3)
	a = m.M
	e7 = e6 + -1
	if e7 != 0 {
		e6 = e7
		b3 = b3 + 16
		goto c6
	}
c5:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jd == 0 {
		goto g
	}
	aE = e4
	goto q
ax:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, e3)
	a = m.M
	aE = e3
	goto q
aw:
	jb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jb == 0 {
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = jc
	goto q
av:
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i9 == 0 {
		goto g
	}
	ja = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = ja
	goto q
at:
	eY = b2 ^ -2147483648
	goto au
}
func Fn1226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fC, b, aG, b7, fD, fE, ba, b8, fF, n, fG, fH, fI, bb, b9, fJ int32
	var o, fK, fL, fM, bc, ca, fN, p, fO, fP, fQ, bd, cb, fR, q, fS int32
	var fT, fU, be, cc, fV, r, fW, fX, fY, bf, cd, fZ, s, f0, f1, f2 int32
	var bg, ce, f3, t, f4, f5, f6, bh, cf, f7, u, f8, f9, ga, bi, cg int32
	var gb, v, gc, gd, ge, bj, ch, gf, w, gg, gh, gi, bk, ci, gj, x int32
	var gk, gl, T, gm, c, bl, cj, gn, ck, cl, gp, gq, gr, aH, gs, gt int32
	var gu, bm, gv, X, cm, gw, gx, gy, gz, gA, gB, bn, cn, gC, y, gD int32
	var gE, bo, gF, Y, co, gG, gH, gI, gJ, gK, gL, bp, cp, gM, z, gN int32
	var gO, cq, bq, cr, gP, A, gQ, gR, br, gS, cs, am, ct, gT, gU, gV int32
	var bs, cu, gW, B, gX, gY, bt, gZ, cv, an, g0, g1, g2, ao, cw, cx int32
	var l, bu, cy, g3, f, C, ap, g4, d, cz, cA, g5, g6, g7, g8, g9 int32
	var bv, ha, hb, hc, hd, Q, he, hf, bw, bx, hg, cB, hh, cC, aI, hi int32
	var cD, cE, hj, cF, N, hk, hl, D, by, cG, cH, cI, cJ, aJ, cK, hm int32
	var hn, ho, hp, cL, cM, cN, cO, bz, cP, hq, aq, hr, cQ, i, cR, bA int32
	var cS, cT, cU, cV, aK, cW, hs, ht, hu, hv, cX, cY, cZ, c0, bB, c1 int32
	var hw, ar, c2, c3, c4, hx, c5, O, hy, hz, c6, ag, c7, c8, as, c9 int32
	var U, ah, j, V, at, aL, hA, da, hB, aM, hC, hD, hE, hF, aN, hG int32
	var bC, hH, W, hI, hJ, hK, hL, hM, hN, hO, hP, Z, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, db, dc, hY, dd, aO, hZ, h0, h1, E, bD, de, df int32
	var dg, dh, aP, di, h2, h3, h4, h5, dj, dk, dl, dm, bE, dn, h6, au int32
	var h7, F, bF, do, dp, dq, dr, aQ, ds, h8, h9, ia, ib, dt, du, dv int32
	var dw, bG, dx, ic, av, G, bH, dy, dz, dA, dB, aR, dC, id, ie, ig int32
	var ih, dD, dE, dF, dG, bI, dH, ii, aw, aS, ij, dI, dJ, bJ, dK, dL int32
	var ik, H, bK, dM, dN, dO, dP, aT, dQ, il, im, in, io, dR, dS, dT int32
	var dU, bL, dV, ip, ax, dW, iq, dX, aa, ir, dY, is, dZ, ab, it, d0 int32
	var d1, iu, g, I, ay, iv, e, d2, d3, iw, ix, iy, iz, iA, bM, iB int32
	var iC, iD, iE, R, iF, d4, iG, bN, d5, iH, d6, d7, iI, d8, aU, iJ int32
	var iK, d9, ai, iL, J, bO, ea, eb, ec, ed, aV, ee, iM, iN, iO, iP int32
	var ef, eg, eh, ei, bP, ej, iQ, az, iR, ek, aj, iS, el, ak, aW, em int32
	var en, iT, eo, P, iU, aX, ep, bQ, iV, eq, ac, iW, er, iX, es, ad int32
	var iY, S, ae, iZ, h, et, bR, eu, ev, ew, ex, aY, ey, i0, i1, i2 int32
	var i3, ez, eA, eB, eC, bS, eD, i4, aA, K, bT, eE, eF, eG, eH, aZ int32
	var eI, i5, i6, i7, i8, eJ, eK, eL, eM, bU, eN, i9, aB, eO, ja, L int32
	var bV, eP, eQ, eR, eS, a0, eT, jb, jc, jd, je, eU, eV, eW, eX, bW int32
	var eY, jf, aC, jg, af, bX, jh, a1, eZ, ji, a2, aD, e0, jj, e1, a3 int32
	var e2, e3, jk, a4, jl, jm, al, a5, jn, e4, k, e5, bY, e6, e7, e8 int32
	var e9, a6, fa, jo, jp, jq, jr, fb, fc, fd, fe, bZ, ff, js, aE, fg int32
	var jt, ju, fh, jv, jw, jx, fi, jy, jz, jA, fj, jB, jC, jD, fk, jE int64
	var jF, jG, fl, jH, jI, jJ, fm, jK, jL, jM, fn, jN, jO, jP, fo, jQ int64
	var jR, jS, fp, jT, jU, fq, jV, jW, fr, jX, jY, jZ, fs, j0, j1, j2 int64
	var ft, j3, j4, fu, j5, j6, j7, j8, fv, j9, ka, kb, kc, kd, ke, kf int64
	var b0, b1, b2, fw, kg, fx, kh, ki, kj, kk, fy, aF, a7, kl, km, kn int64
	var fz, ko, kp, kq, kr, ks, kt, b3, b4, b5, ku, kv, a8, a9, fA, fB int64
	var b6, kw, kx, ky, kz int64
	var kA float32
	var kB float64
	_ = jj
	fC = m.G0
	b = fC - 128
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG < 0 {
		goto W
	}
	b7 = 21
X:
	switch b7 {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	case 10:
		goto ah
	case 11:
		goto ai
	case 12:
		goto aj
	case 13:
		goto ak
	case 14:
		goto al
	case 15:
		goto am
	case 16:
		goto an
	case 17:
		goto ao
	case 18:
		goto ap
	case 19:
		goto aq
	case 20:
		goto ar
	case 21:
		goto as
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fE)
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(fD)
	ba = 48
	b8 = b + ba
	fF = m.G0
	n = fF - ba
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	jt = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ju
	fh = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fh)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fh)%64) | base.I64_extend_i32_u(n+16)
	fG = Fn1553(m, 1049437, n+32)
	a = m.M
	m.G0 = n + ba
	fH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fG
a:
	m.G0 = b + 128
	return
r:
	jn = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jn)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	e4 = l + cw
	if e4 == al {
		goto at
	}
	k = al
	e5 = int32(uint32(e4-al) >> 4)
au:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY < 0 {
		goto av
	}
	e6 = 21
aw:
	switch e6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto ax
	case 14:
		goto ay
	case 17, 19:
		goto az
	case 20:
		goto aA
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e8 == 0 {
		goto aB
	}
	e9 = e8
	a6 = e7
aC:
	Fn1061(m, a6)
	a = m.M
	Fn1061(m, a6+16)
	a = m.M
	fa = e9 + -1
	if fa != 0 {
		e9 = fa
		a6 = a6 + 32
		goto aC
	}
aB:
	if bY == 0 {
		goto g
	}
	aE = e7
s:
	Fn1867(m, aE)
	a = m.M
g:
	fg = e5 + -1
	if fg != 0 {
		k = k + 16
		e5 = fg
		goto au
	}
at:
	if cx == 0 {
		goto a
	}
	Fn1868(m, l)
	a = m.M
	goto a
aD:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	jg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jg)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	kw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kz
	af = b + 48
	bX = 0
	jh = m.G0
	a1 = jh - 16
	m.G0 = a1
	eZ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if eZ == bX {
		a4 = bX
		goto L
	}
	ji = *(*int32)(unsafe.Add(a, uint32(af)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(af)+20))
	e0 = int32(uint32(a2-aD) >> 5)
	jj = base.B2i32(a2 == aD)
	if a2 == aD {
		goto aE
	}
	e1 = e0
	a3 = aD
aF:
	Fn1061(m, a3)
	a = m.M
	Fn1061(m, a3+16)
	a = m.M
	e2 = e1 + -1
	if e2 != 0 {
		e1 = e2
		a3 = a3 + 32
		goto aF
	}
aE:
	if ji == 0 {
		goto aG
	}
	Fn1867(m, eZ)
	a = m.M
aG:
	if a2 == aD {
		a4 = bX
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = e3
	jk = Fn1184(m, e3+e0, a1+12, 1106512)
	a = m.M
	a4 = jk
L:
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if jl == -1 {
		goto aH
	}
	Fn1061(m, af)
	a = m.M
aH:
	m.G0 = a1 + 16
	if a4 == 0 {
		goto a
	}
	jm = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jm)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	Fn1077(m, b+8)
	a = m.M
	goto a
f:
	iZ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	if as == S {
		goto aI
	}
	h = S
	et = int32(uint32(as-S) >> 5)
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if bR < 0 {
		goto aK
	}
	eu = 21
aL:
	switch eu {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aM
	case 14:
		goto aN
	case 17, 19:
		goto aO
	case 20:
		goto aP
	default:
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ew == 0 {
		goto aQ
	}
	ex = ew
	aY = ev
aR:
	Fn1061(m, aY)
	a = m.M
	Fn1061(m, aY+16)
	a = m.M
	ey = ex + -1
	if ey != 0 {
		ex = ey
		aY = aY + 32
		goto aR
	}
aQ:
	if bR == 0 {
		goto h
	}
	aA = ev
t:
	Fn1867(m, aA)
	a = m.M
h:
	K = h + 16
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if bT < 0 {
		goto aS
	}
	eE = 21
aT:
	switch eE {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aU
	case 14:
		goto aV
	case 17, 19:
		goto aW
	case 20:
		goto aX
	default:
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if eG == 0 {
		goto aY
	}
	eH = eG
	aZ = eF
aZ:
	Fn1061(m, aZ)
	a = m.M
	Fn1061(m, aZ+16)
	a = m.M
	eI = eH + -1
	if eI != 0 {
		eH = eI
		aZ = aZ + 32
		goto aZ
	}
aY:
	if bT == 0 {
		goto i
	}
	aB = eF
u:
	Fn1867(m, aB)
	a = m.M
i:
	eO = et + -1
	if eO != 0 {
		h = h + 32
		et = eO
		goto aJ
	}
aI:
	if aG != 0 {
		Fn1868(m, ag)
		a = m.M
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ja == -1 {
		goto a
	}
	L = b + 48
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if bV < 0 {
		goto a0
	}
	eP = 21
a1:
	switch eP {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto a2
	case 14:
		goto a3
	case 17, 19:
		goto a4
	case 20:
		goto a5
	default:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eR == 0 {
		goto a6
	}
	eS = eR
	a0 = eQ
a7:
	Fn1061(m, a0)
	a = m.M
	Fn1061(m, a0+16)
	a = m.M
	eT = eS + -1
	if eT != 0 {
		eS = eT
		a0 = a0 + 32
		goto a7
	}
a6:
	if bV == 0 {
		goto j
	}
	aC = eQ
v:
	Fn1867(m, aC)
	a = m.M
j:
	goto a
M:
	iX = m.G0
	es = 16
	ad = iX - es
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ad)
	iY = Fn1273(m, 1060390, ad+8)
	a = m.M
	m.G0 = ad + es
	S = er
	ae = iY
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if base.I32_wrap_i64(fB)&1 == 0 {
		er = aX
		goto M
	}
	if bQ&255 != 2 {
		goto aD
	}
	iV = m.G0
	eq = 16
	ac = iV - eq
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ac)
	iW = Fn1273(m, 1060390, ac+8)
	a = m.M
	m.G0 = ac + eq
	S = aX
	ae = iW
	goto f
O:
	iT = m.G0
	eo = 32
	P = iT - eo
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1103836
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	fA = 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fA)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fA)%64) | base.I64_extend_i32_u(P+4)
	iU = Fn1273(m, 1049375, P+16)
	a = m.M
	m.G0 = P + eo
	al = en
	a5 = iU
	goto r
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c8 = c7 << 5
	as = ag + c8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if c7 == c6 {
		er = ag
		goto M
	}
	c9 = 4
	U = b + 104 | c9
	ah = b + 48 | c9
	j = ag
	aF = 0
	V = 0
	at = 2
	a7 = 0
a8:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aL == -1 {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hA
	kl = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(U))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	if aL < 0 {
		goto ba
	}
	da = 21
bb:
	switch da + -1 {
	case 0:
		goto bc
	default:
	case 3:
		goto bd
	case 11:
		goto be
	case 12:
		goto bf
	case 13:
		goto bg
	case 14:
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 1
	db = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	dc = b + 104
	hY = m.G0
	dd = 16
	aO = hY - dd
	m.G0 = aO
	Fn1266(m, aO, dc)
	a = m.M
	hZ = Fn1556(m, aO, b+127, 1104488)
	a = m.M
	Fn1061(m, dc)
	a = m.M
	m.G0 = aO + dd
	S = db
	ae = hZ
	goto f
ar:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cw = ao << 4
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ao == 0 {
		en = l
		goto O
	}
	bu = l + 16
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if cy == -1 {
		en = bu
		goto O
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g3
	kb = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	f = b + 104
	C = b + 8
	ap = 0
	g4 = m.G0
	d = g4 - 32
	m.G0 = d
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if cz < ap {
		goto bi
	}
	cA = 21
bj:
	switch cA + -1 {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	default:
	}
	g5 = Fn1179(m, C, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g5
bs:
	m.G0 = d + 32
	he = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if he != 1 {
		goto bt
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	al = bu
	a5 = hf
	goto r
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ka
	gZ = m.G0
	cv = 32
	an = gZ - cv
	m.G0 = an
	g0 = 9
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(g0)
	g1 = Fn1556(m, an+8, an+31, 1105328)
	a = m.M
	g2 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g1
	Fn1061(m, b+48)
	a = m.M
	m.G0 = an + cv
	Fn1868(m, bt)
	a = m.M
	goto a
ap:
	gV = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gV)
	bs = 48
	cu = b + bs
	gW = m.G0
	B = gW - bs
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 127
	j7 = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = j8
	fv = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fv)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fv)%64) | base.I64_extend_i32_u(B+16)
	gX = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + bs
	gY = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gX
	goto a
ao:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j5 = *(*int64)(unsafe.Add(a, uint32(br)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j6
	gS = m.G0
	cs = 32
	am = gS - cs
	m.G0 = am
	ct = 8
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(ct)
	gT = Fn1556(m, am+ct, am+31, 1105328)
	a = m.M
	gU = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gT
	Fn1061(m, b+48)
	a = m.M
	m.G0 = am + cs
	Fn1868(m, br)
	a = m.M
	goto a
an:
	cq = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(cq)
	bq = 48
	cr = b + bq
	gP = m.G0
	A = gP - bq
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 127
	j3 = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = j4
	fu = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fu)%64) | base.I64_extend_i32_u(A+cq)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fu)%64) | base.I64_extend_i32_u(A+16)
	gQ = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + bq
	gR = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gQ
	goto a
am:
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gL = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gL)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = j0
	bp = 48
	cp = b + bp
	gM = m.G0
	z = gM - bp
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 127
	j1 = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = j2
	ft = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ft)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ft)%64) | base.I64_extend_i32_u(z+16)
	gN = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + bp
	gO = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gN
	goto a
al:
	bo = l1 + 4
	gF = m.G0
	Y = gF - 32
	m.G0 = Y
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = co
	gH = 6
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(gH)
	gI = Fn1556(m, Y+8, Y+31, 1105328)
	a = m.M
	gJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gI
	gK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if gK == 0 {
		goto bu
	}
	Fn1867(m, co)
	a = m.M
bu:
	m.G0 = Y + 32
	goto a
ak:
	jX = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gB = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gB)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jX
	bn = 48
	cn = b + bn
	gC = m.G0
	y = gC - bn
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 127
	jY = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = jZ
	fs = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fs)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fs)%64) | base.I64_extend_i32_u(y+16)
	gD = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + bn
	gE = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gD
	goto a
aj:
	bm = l1 + 4
	gv = m.G0
	X = gv - 32
	m.G0 = X
	cm = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = gw
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cm
	gx = 5
	*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(gx)
	gy = Fn1556(m, X+8, X+31, 1105328)
	a = m.M
	gz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gy
	gA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gA == 0 {
		goto bv
	}
	Fn1867(m, cm)
	a = m.M
bv:
	m.G0 = X + 32
	goto a
ai:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gm = m.G0
	c = gm - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(T) < 128 {
		goto bw
	}
	bl = T&63 | -128
	cj = int32(uint32(T) >> 6)
	if 2048 <= uint32(T) {
		goto bx
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bl)
	gn = cj | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gn)
	aH = 2
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	gs = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gt = Fn1556(m, c+8, c+31, 1105328)
	a = m.M
	gu = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	m.G0 = c + 32
	goto a
ah:
	kB = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	gi = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gi)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = kB
	bk = 48
	ci = b + bk
	gj = m.G0
	x = gj - bk
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 127
	jV = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = jW
	fr = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fr)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fr)%64) | base.I64_extend_i32_u(x+16)
	gk = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + bk
	gl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
	goto a
ag:
	kA = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	ge = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ge)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_promote_f32(kA)
	bj = 48
	ch = b + bj
	gf = m.G0
	w = gf - bj
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 127
	jT = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jU
	fq = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fq)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fq)%64) | base.I64_extend_i32_u(w+16)
	gg = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + bj
	gh = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg
	goto a
af:
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ga = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ga)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jQ
	bi = 48
	cg = b + bi
	gb = m.G0
	v = gb - bi
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 127
	jR = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jS
	fp = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fp)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fp)%64) | base.I64_extend_i32_u(v+16)
	gc = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + bi
	gd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gc
	goto a
ae:
	jN = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	f6 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f6)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jN
	bh = 48
	cf = b + bh
	f7 = m.G0
	u = f7 - bh
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 127
	jO = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jP
	fo = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fo)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fo)%64) | base.I64_extend_i32_u(u+16)
	f8 = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + bh
	f9 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
ad:
	jK = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	f2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f2)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jK
	bg = 48
	ce = b + bg
	f3 = m.G0
	t = f3 - bg
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 127
	jL = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jM
	fn = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fn)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fn)%64) | base.I64_extend_i32_u(t+16)
	f4 = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + bg
	f5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f4
	goto a
ac:
	jH = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	fY = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	bf = 48
	cd = b + bf
	fZ = m.G0
	s = fZ - bf
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 127
	jI = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jJ
	fm = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fm)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fm)%64) | base.I64_extend_i32_u(s+16)
	f0 = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + bf
	f1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
ab:
	jE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jE
	be = 48
	cc = b + be
	fV = m.G0
	r = fV - be
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	jF = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jG
	fl = 32
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fl)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fl)%64) | base.I64_extend_i32_u(r+16)
	fW = Fn1553(m, 1049437, r+32)
	a = m.M
	m.G0 = r + be
	fX = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fW
	goto a
aa:
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	bd = 48
	cb = b + bd
	fR = m.G0
	q = fR - bd
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	jC = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jD
	fk = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fk)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fk)%64) | base.I64_extend_i32_u(q+16)
	fS = Fn1553(m, 1049437, q+32)
	a = m.M
	m.G0 = q + bd
	fT = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
Z:
	jy = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fM)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jy
	bc = 48
	ca = b + bc
	fN = m.G0
	p = fN - bc
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	jz = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jA
	fj = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fj)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fj)%64) | base.I64_extend_i32_u(p+16)
	fO = Fn1553(m, 1049437, p+32)
	a = m.M
	m.G0 = p + bc
	fP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fO
	goto a
Y:
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jv
	bb = 48
	b9 = b + bb
	fJ = m.G0
	o = fJ - bb
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1105328
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 127
	jw = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jx
	fi = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fi)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fi)%64) | base.I64_extend_i32_u(o+16)
	fK = Fn1553(m, 1049437, o+32)
	a = m.M
	m.G0 = o + bb
	fL = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
W:
	b7 = aG ^ -2147483648
	goto X
bw:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(T)
	aH = 1
	goto H
bx:
	ck = int32(uint32(T) >> 12)
	cl = cj&63 | -128
	if !(65535 < uint32(T)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bl)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cl)
		gp = ck | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gp)
		aH = 3
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cl)
	gq = ck&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gq)
	gr = int32(uint32(T)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gr)
	aH = 4
	goto H
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	Fn1061(m, C)
	a = m.M
	goto bs
w:
	Q = 0
	goto c
br:
	b2 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if -1 < b2 {
		goto by
	}
	hc = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hc)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b2
	hd = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hd
	Q = 1
	goto c
bq:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if -1 < bv {
		goto bz
	}
	ha = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ha)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bv)
	hb = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hb
	Q = 1
	goto c
bp:
	b1 = int64(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b1 {
		goto bA
	}
	g8 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b1
	g9 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g9
	Q = 1
	goto c
bo:
	b0 = int64(*(*int8)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b0 {
		goto bB
	}
	g6 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g6)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b0
	g7 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g7
	Q = 1
	goto c
bn:
	kf = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kf
	Q = ap
	goto c
bm:
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ke
	Q = ap
	goto c
bl:
	kd = int64(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kd
	Q = ap
	goto c
bk:
	kc = int64(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kc
	Q = ap
	goto c
bi:
	cA = cz ^ -2147483648
	goto bj
bB:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b0
	goto w
bA:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b1
	goto w
bz:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bv)
	goto w
by:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b2
	goto w
bt:
	if ao == 1 {
		cD = bu
		goto P
	}
	bw = l + 32
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bx == -1 {
		cD = bw
		goto P
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	hg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	kg = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	if bx != -2147483648 {
		cB = b + 8
		hh = m.G0
		cC = 16
		aI = hh - cC
		m.G0 = aI
		Fn1266(m, aI, cB)
		a = m.M
		hi = Fn1556(m, aI, b+127, 1103640)
		a = m.M
		Fn1061(m, cB)
		a = m.M
		m.G0 = aI + cC
		al = bw
		a5 = hi
		goto r
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	D = b + 8
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if by < 0 {
		goto bC
	}
	cG = 21
bD:
	switch cG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bE
	case 14:
		goto bF
	case 17, 19:
		goto bG
	case 20:
		goto bH
	default:
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cI == 0 {
		goto bI
	}
	cJ = cI
	aJ = cH
bJ:
	Fn1061(m, aJ)
	a = m.M
	Fn1061(m, aJ+16)
	a = m.M
	cK = cJ + -1
	if cK != 0 {
		cJ = cK
		aJ = aJ + 32
		goto bJ
	}
bI:
	if by == 0 {
		goto k
	}
	aq = cH
x:
	Fn1867(m, aq)
	a = m.M
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(hl)
	hr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hr)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	kh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kk
	cQ = int32(uint32(cw+-32) >> 4)
	if ao == 2 {
		goto bK
	}
	i = bw
	cR = cQ
bL:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if bA < 0 {
		goto bM
	}
	cS = 21
bN:
	switch cS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto bO
	case 14:
		goto bP
	case 17, 19:
		goto bQ
	case 20:
		goto bR
	default:
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cU == 0 {
		goto bS
	}
	cV = cU
	aK = cT
bT:
	Fn1061(m, aK)
	a = m.M
	Fn1061(m, aK+16)
	a = m.M
	cW = cV + -1
	if cW != 0 {
		cV = cW
		aK = aK + 32
		goto bT
	}
bS:
	if bA == 0 {
		goto l
	}
	ar = cT
y:
	Fn1867(m, ar)
	a = m.M
l:
	c2 = cR + -1
	if c2 != 0 {
		i = i + 16
		cR = c2
		goto bL
	}
bK:
	if cx != 0 {
		Fn1868(m, l)
		a = m.M
	}
	if ao == 2 {
		goto a
	}
	c3 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	c4 = 8
	hx = m.G0
	c5 = 32
	O = hx - c5
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b + c4
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cQ + c3
	fy = 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fy)%64) | base.I64_extend_i32_u(O+c4)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fy)%64) | base.I64_extend_i32_u(O+4)
	hy = Fn1273(m, 1049375, O+16)
	a = m.M
	m.G0 = O + c5
	hz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hy
	Fn1077(m, b+48)
	a = m.M
	goto a
P:
	cE = 1
	hj = m.G0
	cF = 32
	N = hj - cF
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1103836
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cE
	fx = 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fx)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(cE)<<(uint(fx)%64) | base.I64_extend_i32_u(N+4)
	hk = Fn1273(m, 1049375, N+16)
	a = m.M
	m.G0 = N + cF
	al = cD
	a5 = hk
	goto r
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cN == 0 {
		goto bU
	}
	cO = cN
	bz = cM
bV:
	Fn1061(m, bz)
	a = m.M
	cP = cO + -1
	if cP != 0 {
		cO = cP
		bz = bz + 16
		goto bV
	}
bU:
	hq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hq == 0 {
		goto k
	}
	aq = cM
	goto x
bG:
	cL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, cL)
	a = m.M
	aq = cL
	goto x
bF:
	ho = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ho == 0 {
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aq = hp
	goto x
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hm == 0 {
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aq = hn
	goto x
bC:
	cG = by ^ -2147483648
	goto bD
bR:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cZ == 0 {
		goto bW
	}
	c0 = cZ
	bB = cY
bX:
	Fn1061(m, bB)
	a = m.M
	c1 = c0 + -1
	if c1 != 0 {
		c0 = c1
		bB = bB + 16
		goto bX
	}
bW:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hw == 0 {
		goto l
	}
	ar = cY
	goto y
bQ:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1061(m, cX)
	a = m.M
	ar = cX
	goto y
bP:
	hu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hu == 0 {
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = hv
	goto y
bO:
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hs == 0 {
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = ht
	goto y
bM:
	cS = bA ^ -2147483648
	goto bN
bY:
	aX = as
	fB = a8
	ep = int32(uint32(c8+-32)>>5) + 1
	bQ = aW
	b6 = a9
	goto N
I:
	em = j + 32
	if em != as {
		j = em
		aF = a8
		V = V + 1
		at = aW
		a7 = a9
		goto a8
	}
	goto bY
bZ:
	iS = m.G0
	el = 16
	ak = iS - el
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(el)<<32 | base.I64_extend_i32_u(ak)
	Fn92(m, 1050220, ak+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	iR = m.G0
	ek = 16
	aj = iR - ek
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(ek)<<32 | base.I64_extend_i32_u(aj)
	Fn92(m, 1050220, aj+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d5 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	if bN == d5 {
		goto b2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = iH
	kv = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(U))) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if bN == -2147483648 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 1
	d6 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = b + 104
	iI = m.G0
	d8 = 16
	aU = iI - d8
	m.G0 = aU
	Fn1266(m, aU, d7)
	a = m.M
	iJ = Fn1556(m, aU, b+127, 1103640)
	a = m.M
	Fn1061(m, d7)
	a = m.M
	m.G0 = aU + d8
	S = d6
	ae = iJ
	goto f
Q:
	if aF != 1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 1
	dY = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	is = m.G0
	dZ = 16
	ab = is - dZ
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ab)
	it = Fn1273(m, 1060410, ab+8)
	a = m.M
	m.G0 = ab + dZ
	S = dY
	ae = it
	goto f
R:
	if at&255 == 2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 1
	dW = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	iq = m.G0
	dX = 16
	aa = iq - dX
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aa)
	ir = Fn1273(m, 1060410, aa+8)
	a = m.M
	m.G0 = aa + dX
	S = dW
	ae = ir
	goto f
S:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dL = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	if dK == dL {
		goto b0
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ik
	ko = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(U))) = ko
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	H = b + 104
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if bK < 0 {
		goto b5
	}
	dM = 21
b6:
	switch dM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto b7
	case 14:
		goto b8
	case 17, 19:
		goto b9
	case 20:
		goto ca
	default:
	}
	dN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dO == 0 {
		goto cb
	}
	dP = dO
	aT = dN
cc:
	Fn1061(m, aT)
	a = m.M
	Fn1061(m, aT+16)
	a = m.M
	dQ = dP + -1
	if dQ != 0 {
		dP = dQ
		aT = aT + 32
		goto cc
	}
cb:
	if bK == 0 {
		goto m
	}
	ax = dN
z:
	Fn1867(m, ax)
	a = m.M
m:
	a8 = aF
	aW = at
	a9 = a7
	goto I
J:
	switch bJ {
	default:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	}
T:
	Fn1868(m, dI)
	a = m.M
	bJ = dJ
	goto J
K:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ij == 0 {
		bJ = aS
		goto J
	}
	dI = W
	dJ = aS
	goto T
e:
	aS = 2
	goto K
b:
	G = b + 104
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if bH < 0 {
		goto cd
	}
	dy = 21
ce:
	switch dy {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto cf
	case 14:
		goto cg
	case 17, 19:
		goto ch
	case 20:
		goto ci
	default:
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dA == 0 {
		goto cj
	}
	dB = dA
	aR = dz
ck:
	Fn1061(m, aR)
	a = m.M
	Fn1061(m, aR+16)
	a = m.M
	dC = dB + -1
	if dC != 0 {
		dB = dC
		aR = aR + 32
		goto ck
	}
cj:
	if bH == 0 {
		goto n
	}
	aw = dz
A:
	Fn1867(m, aw)
	a = m.M
n:
	goto S
a9:
	aX = j + 32
	fB = aF
	ep = V
	bQ = at
	b6 = a7
	goto N
B:
	F = b + 104
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if bF < 0 {
		goto cl
	}
	do = 21
cm:
	switch do {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto cn
	case 14:
		goto co
	case 17, 19:
		goto cp
	case 20:
		goto cq
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dq == 0 {
		goto cr
	}
	dr = dq
	aQ = dp
cs:
	Fn1061(m, aQ)
	a = m.M
	Fn1061(m, aQ+16)
	a = m.M
	ds = dr + -1
	if ds != 0 {
		dr = ds
		aQ = aQ + 32
		goto cs
	}
cr:
	if bF == 0 {
		goto o
	}
	av = dp
C:
	Fn1867(m, av)
	a = m.M
o:
	goto Q
ct:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	if h7 != 25705 {
		goto b
	}
	goto B
D:
	E = b + 104
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD < 0 {
		goto cu
	}
	de = 21
cv:
	switch de {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto cw
	case 14:
		goto cx
	case 17, 19:
		goto cy
	case 20:
		goto cz
	default:
	}
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dg == 0 {
		goto cA
	}
	dh = dg
	aP = df
cB:
	Fn1061(m, aP)
	a = m.M
	Fn1061(m, aP+16)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		aP = aP + 32
		goto cB
	}
cA:
	if bD == 0 {
		goto p
	}
	au = df
E:
	Fn1867(m, au)
	a = m.M
p:
	goto R
cC:
	h0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bC+4))))
	if h0^1970037110|(h1^101) != 0 {
		goto b
	}
	goto D
bh:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hQ + -2 {
	case 0:
		goto cD
	default:
		goto b
	case 3:
		goto cE
	}
bg:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hI + -2 {
	case 0:
		goto cF
	default:
		goto e
	case 3:
		goto cG
	}
bf:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hH + -2 {
	case 0:
		goto ct
	default:
		goto b
	case 3:
		goto cC
	}
be:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hC + -2 {
	case 0:
		goto cH
	default:
	case 3:
		goto cI
	}
U:
	aN = 2
V:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hG != 0 {
		dI = aM
		dJ = aN
		goto T
	}
	bJ = aN
	goto J
bd:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if 1 < uint64(fz) {
		goto b
	}
	switch base.I32_wrap_i64(fz) {
	default:
		goto B
	case 1:
		goto D
	}
bc:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	switch hB {
	case 0:
		goto B
	case 1:
		goto D
	default:
		goto b
	}
ba:
	da = aL ^ -2147483648
	goto bb
cI:
	hE = *(*int32)(unsafe.Add(a, uint32(aM)))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aM+4))))
	if hE^1970037110|(hF^101) != 0 {
		goto U
	}
	aN = 1
	goto V
cH:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if hD != 25705 {
		goto U
	}
	aN = 0
	goto V
cG:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if hL != 118 {
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if hM != 97 {
		goto e
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if hN != 108 {
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if hO != 117 {
		goto e
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if hP != 101 {
		goto e
	}
	aS = 1
	goto K
cF:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if hJ != 105 {
		goto e
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if hK != 100 {
		goto e
	}
	aS = 0
	goto K
cE:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hT != 118 {
		goto b
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if hU != 97 {
		goto b
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if hV != 108 {
		goto b
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if hW != 117 {
		goto b
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if hX == 101 {
		goto D
	}
	goto b
cD:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if hR != 105 {
		goto b
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if hS != 100 {
		goto b
	}
	goto B
cz:
	dk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dl == 0 {
		goto cJ
	}
	dm = dl
	bE = dk
cK:
	Fn1061(m, bE)
	a = m.M
	dn = dm + -1
	if dn != 0 {
		dm = dn
		bE = bE + 16
		goto cK
	}
cJ:
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if h6 == 0 {
		goto p
	}
	au = dk
	goto E
cy:
	dj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, dj)
	a = m.M
	au = dj
	goto E
cx:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if h4 == 0 {
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = h5
	goto E
cw:
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if h2 == 0 {
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = h3
	goto E
cu:
	de = bD ^ -2147483648
	goto cv
cq:
	du = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dv == 0 {
		goto cL
	}
	dw = dv
	bG = du
cM:
	Fn1061(m, bG)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		bG = bG + 16
		goto cM
	}
cL:
	ic = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ic == 0 {
		goto o
	}
	av = du
	goto C
cp:
	dt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn1061(m, dt)
	a = m.M
	av = dt
	goto C
co:
	ia = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ia == 0 {
		goto o
	}
	ib = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = ib
	goto C
cn:
	h8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h8 == 0 {
		goto o
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = h9
	goto C
cl:
	do = bF ^ -2147483648
	goto cm
ci:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dF == 0 {
		goto cN
	}
	dG = dF
	bI = dE
cO:
	Fn1061(m, bI)
	a = m.M
	dH = dG + -1
	if dH != 0 {
		dG = dH
		bI = bI + 16
		goto cO
	}
cN:
	ii = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ii == 0 {
		goto n
	}
	aw = dE
	goto A
ch:
	dD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1061(m, dD)
	a = m.M
	aw = dD
	goto A
cg:
	ig = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ig == 0 {
		goto n
	}
	ih = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = ih
	goto A
cf:
	id = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if id == 0 {
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = ie
	goto A
cd:
	dy = bH ^ -2147483648
	goto ce
ca:
	dS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if dT == 0 {
		goto cP
	}
	dU = dT
	bL = dS
cQ:
	Fn1061(m, bL)
	a = m.M
	dV = dU + -1
	if dV != 0 {
		dU = dV
		bL = bL + 16
		goto cQ
	}
cP:
	ip = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ip == 0 {
		goto m
	}
	ax = dS
	goto z
b9:
	dR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fn1061(m, dR)
	a = m.M
	ax = dR
	goto z
b8:
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if in == 0 {
		goto m
	}
	io = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ax = io
	goto z
b7:
	il = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if il == 0 {
		goto m
	}
	im = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ax = im
	goto z
b5:
	dM = bK ^ -2147483648
	goto b6
b4:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	if d0 == d1 {
		goto bZ
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = iu
	kp = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(U))) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	g = b + 88
	I = b + 104
	ay = 0
	iv = m.G0
	e = iv - 32
	m.G0 = e
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if d2 < ay {
		goto cR
	}
	d3 = 21
cS:
	switch d3 + -1 {
	case 0:
		goto cT
	case 1:
		goto cU
	case 2:
		goto cV
	case 3:
		goto cW
	case 4:
		goto cX
	case 5:
		goto cY
	case 6:
		goto cZ
	case 7:
		goto c0
	default:
	}
	iw = Fn1179(m, I, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iw
c1:
	m.G0 = e + 32
	iF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if iF == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 1
	d4 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d4
	iG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = d4
	ae = iG
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	Fn1061(m, I)
	a = m.M
	goto c1
F:
	R = 0
	goto d
c0:
	b5 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if -1 < b5 {
		goto c3
	}
	iD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(iD)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b5
	iE = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iE
	R = 1
	goto d
cZ:
	bM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if -1 < bM {
		goto c4
	}
	iB = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(iB)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bM)
	iC = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iC
	R = 1
	goto d
cY:
	b4 = int64(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if -1 < b4 {
		goto c5
	}
	iz = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(iz)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b4
	iA = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iA
	R = 1
	goto d
cX:
	b3 = int64(*(*int8)(unsafe.Add(a, uint32(I)+4)))
	if -1 < b3 {
		goto c6
	}
	ix = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ix)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	iy = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iy
	R = 1
	goto d
cW:
	kt = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kt
	R = ay
	goto d
cV:
	ks = int64(*(*uint32)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ks
	R = ay
	goto d
cU:
	kr = int64(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kr
	R = ay
	goto d
cT:
	kq = int64(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kq
	R = ay
	goto d
cR:
	d3 = d2 ^ -2147483648
	goto cS
c6:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b3
	goto F
c5:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b4
	goto F
c4:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bM)
	goto F
c3:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b5
	goto F
c2:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a8 = 1
	aW = at
	a9 = ku
	goto I
b3:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	J = b + 104
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if bO < 0 {
		goto c7
	}
	ea = 21
c8:
	switch ea {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto q
	case 12:
		goto c9
	case 14:
		goto da
	case 17, 19:
		goto db
	case 20:
		goto dc
	default:
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ec == 0 {
		goto dd
	}
	ed = ec
	aV = eb
de:
	Fn1061(m, aV)
	a = m.M
	Fn1061(m, aV+16)
	a = m.M
	ee = ed + -1
	if ee != 0 {
		ed = ee
		aV = aV + 32
		goto de
	}
dd:
	if bO == 0 {
		goto q
	}
	az = eb
G:
	Fn1867(m, az)
	a = m.M
q:
	a8 = aF
	aW = iL
	a9 = a7
	goto I
b2:
	iK = m.G0
	d9 = 16
	ai = iK - d9
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(d9)<<32 | base.I64_extend_i32_u(ai)
	Fn92(m, 1050220, ai+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	eg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eh == 0 {
		goto df
	}
	ei = eh
	bP = eg
dg:
	Fn1061(m, bP)
	a = m.M
	ej = ei + -1
	if ej != 0 {
		ei = ej
		bP = bP + 16
		goto dg
	}
df:
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iQ == 0 {
		goto q
	}
	az = eg
	goto G
db:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, ef)
	a = m.M
	az = ef
	goto G
da:
	iO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iO == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	az = iP
	goto G
c9:
	iM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iM == 0 {
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	az = iN
	goto G
c7:
	ea = bO ^ -2147483648
	goto c8
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eB == 0 {
		goto dh
	}
	eC = eB
	bS = eA
di:
	Fn1061(m, bS)
	a = m.M
	eD = eC + -1
	if eD != 0 {
		eC = eD
		bS = bS + 16
		goto di
	}
dh:
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i4 == 0 {
		goto h
	}
	aA = eA
	goto t
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, ez)
	a = m.M
	aA = ez
	goto t
aN:
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i2 == 0 {
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = i3
	goto t
aM:
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i0 == 0 {
		goto h
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = i1
	goto t
aK:
	eu = bR ^ -2147483648
	goto aL
aX:
	eK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eL == 0 {
		goto dj
	}
	eM = eL
	bU = eK
dk:
	Fn1061(m, bU)
	a = m.M
	eN = eM + -1
	if eN != 0 {
		eM = eN
		bU = bU + 16
		goto dk
	}
dj:
	i9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if i9 == 0 {
		goto i
	}
	aB = eK
	goto u
aW:
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Fn1061(m, eJ)
	a = m.M
	aB = eJ
	goto u
aV:
	i7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if i7 == 0 {
		goto i
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aB = i8
	goto u
aU:
	i5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if i5 == 0 {
		goto i
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aB = i6
	goto u
aS:
	eE = bT ^ -2147483648
	goto aT
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if eW == 0 {
		goto dl
	}
	eX = eW
	bW = eV
dm:
	Fn1061(m, bW)
	a = m.M
	eY = eX + -1
	if eY != 0 {
		eX = eY
		bW = bW + 16
		goto dm
	}
dl:
	jf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jf == 0 {
		goto j
	}
	aC = eV
	goto v
a4:
	eU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn1061(m, eU)
	a = m.M
	aC = eU
	goto v
a3:
	jd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jd == 0 {
		goto j
	}
	je = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aC = je
	goto v
a2:
	jb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if jb == 0 {
		goto j
	}
	jc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aC = jc
	goto v
a0:
	eP = bV ^ -2147483648
	goto a1
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fd == 0 {
		goto dn
	}
	fe = fd
	bZ = fc
do:
	Fn1061(m, bZ)
	a = m.M
	ff = fe + -1
	if ff != 0 {
		fe = ff
		bZ = bZ + 16
		goto do
	}
dn:
	js = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if js == 0 {
		goto g
	}
	aE = fc
	goto s
az:
	fb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, fb)
	a = m.M
	aE = fb
	goto s
ay:
	jq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jq == 0 {
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = jr
	goto s
ax:
	jo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jo == 0 {
		goto g
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = jp
	goto s
av:
	e6 = bY ^ -2147483648
	goto aw
}
func Fn1227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ba, fq, b, aD, b5, fr, fs, bb, b6, ft, n, fu, fv, fw, bc, b7 int32
	var fx, o, fy, fz, fA, bd, b8, fB, p, fC, fD, fE, be, b9, fF, q int32
	var fG, fH, fI, bf, ca, fJ, r, fK, fL, fM, bg, cb, fN, s, fO, fP int32
	var fQ, bh, cc, fR, t, fS, fT, fU, bi, cd, fV, u, fW, fX, fY, bj int32
	var ce, fZ, v, f0, f1, f2, bk, cf, f3, w, f4, f5, f6, bl, cg, f7 int32
	var x, f8, f9, R, ga, c, bm, ch, gb, ci, cj, gc, gd, ge, aE, gf int32
	var gg, gh, bn, gi, V, ck, gj, gk, gl, gm, gn, gp, bo, cl, gq, y int32
	var gr, gs, bp, gt, W, cm, gu, gv, gw, gx, gy, gz, bq, cn, gA, z int32
	var gB, gC, co, br, cp, gD, A, gE, gF, bs, gG, cq, al, cr, gH, gI int32
	var gJ, bt, cs, gK, B, gL, gM, bu, gN, ct, am, gO, gP, gQ, an, cu int32
	var cv, l, bv, cw, gR, f, C, ao, gS, d, cx, cy, gT, gU, gV, gW int32
	var gX, bw, gY, gZ, g0, g1, O, g2, g3, bx, cz, g4, cA, cB, cC, cD int32
	var i, cE, by, cF, cG, cH, cI, aF, cJ, g5, g6, g7, g8, cK, cL, cM int32
	var cN, bz, cO, g9, ap, cP, cQ, cR, ha, cS, K, hb, hc, cT, cU, hd int32
	var cV, L, he, cW, ad, cX, cY, aq, bA, ae, cZ, af, j, S, P, T int32
	var aG, hf, c0, hg, aH, hh, hi, hj, hk, aI, hl, bB, hm, U, hn, ho int32
	var hp, hq, hr, hs, ht, hu, X, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, D, bC, c1, c2, c3, c4, aJ, c5, hF, hG, hH, hI, c6, c7, c8 int32
	var c9, bD, da, hJ, ar, hK, E, bE, db, dc, dd, de, aK, df, hL, hM int32
	var hN, hO, dg, dh, di, dj, bF, dk, hP, as, dl, dm, hQ, dn, aL, hR int32
	var F, bG, do, dp, dq, dr, aM, ds, hS, hT, hU, hV, dt, du, dv, dw int32
	var bH, dx, hW, at, aN, hX, dy, dz, bI, dA, dB, hY, G, bJ, dC, dD int32
	var dE, dF, aO, dG, hZ, h0, h1, h2, dH, dI, dJ, dK, bK, dL, h3, au int32
	var bL, h4, dM, Y, h5, h6, dN, h7, dO, Z, h8, dP, dQ, h9, g, H int32
	var av, ia, e, dR, dS, ib, ic, id, ie, ig, bM, ih, ii, ij, ik, Q int32
	var il, dT, im, dU, dV, in, dW, dX, dY, io, dZ, ag, ip, d0, ah, iq int32
	var d1, ai, aP, aQ, d2, d3, ir, d4, N, is, aR, d5, aS, bN, it, d6 int32
	var aa, iu, d7, d8, iv, iw, ab, bO, ix, aT, d9, iy, aU, aw, ea, iz int32
	var eb, aV, ec, ed, iA, aW, iB, iC, ee, ef, eg, iD, eh, ac, iE, ax int32
	var aX, aY, aZ, iF, ei, ej, aj, h, ek, bP, el, em, en, eo, a0, ep int32
	var iG, iH, iI, iJ, eq, er, es, et, bQ, eu, iK, ay, I, bR, ev, ew int32
	var ex, ey, a1, ez, iL, iM, iN, iO, eA, eB, eC, eD, bS, eE, iP, az int32
	var eF, iQ, J, bT, eG, eH, eI, eJ, a2, eK, iR, iS, iT, iU, eL, eM int32
	var eN, eO, bU, eP, iV, aA, ak, a3, iW, eQ, k, eR, bV, eS, eT, eU int32
	var eV, a4, eW, iX, iY, iZ, i0, eX, eY, eZ, e0, bW, e1, i1, aB, e2 int32
	var e3, i2, i3, e4, i4, i5, i6, e5, i7, i8, i9, e6, ja, jb, jc, e7 int64
	var jd, je, jf, e8, jg, jh, ji, e9, jj, jk, jl, fa, jm, jn, jo, fb int64
	var jp, jq, jr, fc, js, jt, fd, ju, jv, fe, jw, jx, jy, ff, jz, jA int64
	var jB, fg, jC, jD, fh, jE, jF, jG, jH, fi, jI, jJ, jK, jL, jM, jN int64
	var jO, bX, bY, bZ, fj, jP, fk, jQ, jR, jS, fl, fm, aC, a5, a6, jT int64
	var jU, jV, fn, jW, jX, jY, jZ, j0, j1, b0, b1, b2, j2, j3, j4, a7 int64
	var a8, a9, fo, fp, b3, b4, j5, j6, j7 int64
	var j8 float32
	var j9 float64
	_ = iz
	ba = 0
	e3 = 0
	fq = m.G0
	b = fq - 128
	m.G0 = b
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD < ba {
		goto V
	}
	b5 = 21
W:
	switch b5 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	case 11:
		goto ah
	case 12:
		goto ai
	case 13:
		goto aj
	case 14:
		goto ak
	case 15:
		goto al
	case 16:
		goto am
	case 17:
		goto an
	case 18:
		goto ao
	case 19:
		goto ap
	case 20:
		goto aq
	case 21:
		goto ar
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(fr)
	bb = 48
	b6 = b + bb
	ft = m.G0
	n = ft - bb
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	i2 = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = i3
	e4 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e4)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e4)%64) | base.I64_extend_i32_u(n+16)
	fu = Fn1553(m, 1049437, n+32)
	a = m.M
	m.G0 = n + bb
	fv = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fu
a:
	m.G0 = b + 128
	return
o:
	iW = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iW)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	eQ = l + cu
	if eQ == ak {
		goto as
	}
	k = ak
	eR = int32(uint32(eQ-ak) >> 4)
at:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if bV < 0 {
		goto au
	}
	eS = 21
av:
	switch eS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto aw
	case 14:
		goto ax
	case 17, 19:
		goto ay
	case 20:
		goto az
	default:
	}
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eU == 0 {
		goto aA
	}
	eV = eU
	a4 = eT
aB:
	Fn1061(m, a4)
	a = m.M
	Fn1061(m, a4+16)
	a = m.M
	eW = eV + -1
	if eW != 0 {
		eV = eW
		a4 = a4 + 32
		goto aB
	}
aA:
	if bV == 0 {
		goto f
	}
	aB = eT
p:
	Fn1867(m, aB)
	a = m.M
f:
	e2 = eR + -1
	if e2 != 0 {
		k = k + 16
		eR = e2
		goto at
	}
as:
	if cv == 0 {
		goto a
	}
	Fn1868(m, l)
	a = m.M
	goto a
q:
	if aq == aj {
		goto aC
	}
	h = aj
	ek = int32(uint32(aq-aj) >> 5)
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if bP < 0 {
		goto aE
	}
	el = 21
aF:
	switch el {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto aG
	case 14:
		goto aH
	case 17, 19:
		goto aI
	case 20:
		goto aJ
	default:
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	en = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if en == 0 {
		goto aK
	}
	eo = en
	a0 = em
aL:
	Fn1061(m, a0)
	a = m.M
	Fn1061(m, a0+16)
	a = m.M
	ep = eo + -1
	if ep != 0 {
		eo = ep
		a0 = a0 + 32
		goto aL
	}
aK:
	if bP == 0 {
		goto g
	}
	ay = em
r:
	Fn1867(m, ay)
	a = m.M
g:
	I = h + 16
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if bR < 0 {
		goto aM
	}
	ev = 21
aN:
	switch ev {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aO
	case 14:
		goto aP
	case 17, 19:
		goto aQ
	case 20:
		goto aR
	default:
	}
	ew = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ex == 0 {
		goto aS
	}
	ey = ex
	a1 = ew
aT:
	Fn1061(m, a1)
	a = m.M
	Fn1061(m, a1+16)
	a = m.M
	ez = ey + -1
	if ez != 0 {
		ey = ez
		a1 = a1 + 32
		goto aT
	}
aS:
	if bR == 0 {
		goto h
	}
	az = ew
s:
	Fn1867(m, az)
	a = m.M
h:
	eF = ek + -1
	if eF != 0 {
		h = h + 32
		ek = eF
		goto aD
	}
aC:
	if aD != 0 {
		Fn1868(m, ad)
		a = m.M
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if iQ == -1 {
		goto a
	}
	J = b + 48
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if bT < 0 {
		goto aU
	}
	eG = 21
aV:
	switch eG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aW
	case 14:
		goto aX
	case 17, 19:
		goto aY
	case 20:
		goto aZ
	default:
	}
	eH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if eI == 0 {
		goto a0
	}
	eJ = eI
	a2 = eH
a1:
	Fn1061(m, a2)
	a = m.M
	Fn1061(m, a2+16)
	a = m.M
	eK = eJ + -1
	if eK != 0 {
		eJ = eK
		a2 = a2 + 32
		goto a1
	}
a0:
	if bT == 0 {
		goto i
	}
	aA = eH
t:
	Fn1867(m, aA)
	a = m.M
i:
	goto a
I:
	Fn1868(m, ej)
	a = m.M
	aj = ei
	goto q
u:
	iF = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	if aY <= 0 {
		aj = ax
		goto q
	}
	ei = ax
	ej = aZ
	goto I
J:
	iD = m.G0
	eh = 16
	ac = iD - eh
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ac)
	iE = Fn1273(m, 1060390, ac+8)
	a = m.M
	m.G0 = ac + eh
	ax = ee
	aX = iE
	aY = ef
	aZ = eg
	goto u
a2:
	iw = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iw)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	j5 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j7
	ab = b + 48
	bO = 0
	ix = m.G0
	aT = ix - 16
	m.G0 = aT
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if d9 == bO {
		aW = bO
		goto K
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	ea = int32(uint32(aU-aw) >> 5)
	iz = base.B2i32(aU == aw)
	if aU == aw {
		goto a3
	}
	eb = ea
	aV = aw
a4:
	Fn1061(m, aV)
	a = m.M
	Fn1061(m, aV+16)
	a = m.M
	ec = eb + -1
	if ec != 0 {
		eb = ec
		aV = aV + 32
		goto a4
	}
a3:
	if iy == 0 {
		goto a5
	}
	Fn1867(m, d9)
	a = m.M
a5:
	if aU == aw {
		aW = bO
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ed
	iA = Fn1184(m, ed+ea, aT+12, 1106512)
	a = m.M
	aW = iA
K:
	iB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if iB == -1 {
		goto a6
	}
	Fn1061(m, ab)
	a = m.M
a6:
	m.G0 = aT + 16
	if aW == 0 {
		goto a
	}
	iC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	Fn1077(m, b+8)
	a = m.M
	goto a
L:
	iv = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iv)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d8
	aj = d7
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	if base.I32_wrap_i64(fp)&1 == 0 {
		ee = aR
		ef = aS
		eg = bN
		goto J
	}
	if aS != -1 {
		goto a2
	}
	it = m.G0
	d6 = 16
	aa = it - d6
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aa)
	iu = Fn1273(m, 1060390, aa+8)
	a = m.M
	m.G0 = aa + d6
	d7 = aR
	d8 = iu
	goto L
N:
	ir = m.G0
	d4 = 32
	N = ir - d4
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1103972
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	fo = 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fo)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fo)%64) | base.I64_extend_i32_u(N+4)
	is = Fn1273(m, 1049375, N+16)
	a = m.M
	m.G0 = N + d4
	ak = d3
	a3 = is
	goto o
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cW = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = cX << 5
	aq = ad + cY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if cX != 0 {
		goto a7
	}
	ee = ad
	ef = cW
	eg = ba
	goto J
aq:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = an << 4
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == 0 {
		d3 = l
		goto N
	}
	bv = l + 16
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if cw == -1 {
		d3 = bv
		goto N
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gR
	jK = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cw
	f = b + 104
	C = b + 8
	ao = 0
	gS = m.G0
	d = gS - 32
	m.G0 = d
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if cx < ao {
		goto a8
	}
	cy = 21
a9:
	switch cy + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	case 4:
		goto be
	case 5:
		goto bf
	case 6:
		goto bg
	case 7:
		goto bh
	default:
	}
	gT = Fn1179(m, C, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gT
bi:
	m.G0 = d + 32
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 != 1 {
		goto bj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = bv
	a3 = g3
	goto o
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jI = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jJ
	gN = m.G0
	ct = 32
	am = gN - ct
	m.G0 = am
	gO = 9
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(gO)
	gP = Fn1556(m, am+8, am+31, 1105248)
	a = m.M
	gQ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gP
	Fn1061(m, b+48)
	a = m.M
	m.G0 = am + ct
	Fn1868(m, bu)
	a = m.M
	goto a
ao:
	gJ = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gJ)
	bt = 48
	cs = b + bt
	gK = m.G0
	B = gK - bt
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 127
	jG = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = jH
	fi = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fi)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fi)%64) | base.I64_extend_i32_u(B+16)
	gL = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + bt
	gM = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gL
	goto a
an:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jF
	gG = m.G0
	cq = 32
	al = gG - cq
	m.G0 = al
	cr = 8
	*(*uint8)(unsafe.Add(a, uint32(al)+8)) = uint8(cr)
	gH = Fn1556(m, al+cr, al+31, 1105248)
	a = m.M
	gI = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gH
	Fn1061(m, b+48)
	a = m.M
	m.G0 = al + cq
	Fn1868(m, bs)
	a = m.M
	goto a
am:
	co = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(co)
	br = 48
	cp = b + br
	gD = m.G0
	A = gD - br
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 127
	jC = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = jD
	fh = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fh)%64) | base.I64_extend_i32_u(A+co)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fh)%64) | base.I64_extend_i32_u(A+16)
	gE = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + br
	gF = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gE
	goto a
al:
	jz = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gz = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gz)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jz
	bq = 48
	cn = b + bq
	gA = m.G0
	z = gA - bq
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 127
	jA = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = jB
	fg = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fg)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fg)%64) | base.I64_extend_i32_u(z+16)
	gB = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + bq
	gC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gB
	goto a
ak:
	bp = l1 + 4
	gt = m.G0
	W = gt - 32
	m.G0 = W
	cm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cm
	gv = 6
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(gv)
	gw = Fn1556(m, W+8, W+31, 1105248)
	a = m.M
	gx = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gx)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gw
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if gy == 0 {
		goto bk
	}
	Fn1867(m, cm)
	a = m.M
bk:
	m.G0 = W + 32
	goto a
aj:
	jw = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gp = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gp)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jw
	bo = 48
	cl = b + bo
	gq = m.G0
	y = gq - bo
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 127
	jx = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = jy
	ff = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ff)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ff)%64) | base.I64_extend_i32_u(y+16)
	gr = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + bo
	gs = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gr
	goto a
ai:
	bn = l1 + 4
	gi = m.G0
	V = gi - 32
	m.G0 = V
	ck = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ck
	gk = 5
	*(*uint8)(unsafe.Add(a, uint32(V)+8)) = uint8(gk)
	gl = Fn1556(m, V+8, V+31, 1105248)
	a = m.M
	gm = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gm)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gl
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gn == 0 {
		goto bl
	}
	Fn1867(m, ck)
	a = m.M
bl:
	m.G0 = V + 32
	goto a
ah:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ga = m.G0
	c = ga - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(R) < 128 {
		goto bm
	}
	bm = R&63 | -128
	ch = int32(uint32(R) >> 6)
	if 2048 <= uint32(R) {
		goto bn
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bm)
	gb = ch | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gb)
	aE = 2
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	gf = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gg = Fn1556(m, c+8, c+31, 1105248)
	a = m.M
	gh = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg
	m.G0 = c + 32
	goto a
ag:
	j9 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	f6 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f6)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = j9
	bl = 48
	cg = b + bl
	f7 = m.G0
	x = f7 - bl
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 127
	ju = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = jv
	fe = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fe)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fe)%64) | base.I64_extend_i32_u(x+16)
	f8 = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + bl
	f9 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
af:
	j8 = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	f2 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f2)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_promote_f32(j8)
	bk = 48
	cf = b + bk
	f3 = m.G0
	w = f3 - bk
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 127
	js = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jt
	fd = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fd)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fd)%64) | base.I64_extend_i32_u(w+16)
	f4 = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + bk
	f5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f4
	goto a
ae:
	jp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fY = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jp
	bj = 48
	ce = b + bj
	fZ = m.G0
	v = fZ - bj
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 127
	jq = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jr
	fc = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fc)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fc)%64) | base.I64_extend_i32_u(v+16)
	f0 = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + bj
	f1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
ad:
	jm = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	fU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jm
	bi = 48
	cd = b + bi
	fV = m.G0
	u = fV - bi
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 127
	jn = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jo
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fb)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fb)%64) | base.I64_extend_i32_u(u+16)
	fW = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + bi
	fX = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fW
	goto a
ac:
	jj = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jj
	bh = 48
	cc = b + bh
	fR = m.G0
	t = fR - bh
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 127
	jk = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jl
	fa = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fa)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fa)%64) | base.I64_extend_i32_u(t+16)
	fS = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + bh
	fT = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
ab:
	jg = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	fM = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fM)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jg
	bg = 48
	cb = b + bg
	fN = m.G0
	s = fN - bg
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 127
	jh = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ji
	e9 = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e9)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e9)%64) | base.I64_extend_i32_u(s+16)
	fO = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + bg
	fP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fO
	goto a
aa:
	jd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jd
	bf = 48
	ca = b + bf
	fJ = m.G0
	r = fJ - bf
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	je = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jf
	e8 = 32
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e8)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e8)%64) | base.I64_extend_i32_u(r+16)
	fK = Fn1553(m, 1049437, r+32)
	a = m.M
	m.G0 = r + bf
	fL = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
Z:
	ja = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ja
	be = 48
	b9 = b + be
	fF = m.G0
	q = fF - be
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	jb = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jc
	e7 = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e7)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e7)%64) | base.I64_extend_i32_u(q+16)
	fG = Fn1553(m, 1049437, q+32)
	a = m.M
	m.G0 = q + be
	fH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fG
	goto a
Y:
	i7 = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i7
	bd = 48
	b8 = b + bd
	fB = m.G0
	p = fB - bd
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	i8 = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = i9
	e6 = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e6)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e6)%64) | base.I64_extend_i32_u(p+16)
	fC = Fn1553(m, 1049437, p+32)
	a = m.M
	m.G0 = p + bd
	fD = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fC
	goto a
X:
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fw)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i4
	bc = 48
	b7 = b + bc
	fx = m.G0
	o = fx - bc
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1105248
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 127
	i5 = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = i6
	e5 = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e5)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e5)%64) | base.I64_extend_i32_u(o+16)
	fy = Fn1553(m, 1049437, o+32)
	a = m.M
	m.G0 = o + bc
	fz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fy
	goto a
V:
	b5 = aD ^ -2147483648
	goto W
bm:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(R)
	aE = 1
	goto E
bn:
	ci = int32(uint32(R) >> 12)
	cj = ch&63 | -128
	if !(65535 < uint32(R)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bm)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cj)
		gc = ci | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gc)
		aE = 3
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cj)
	gd = ci&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gd)
	ge = int32(uint32(R)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ge)
	aE = 4
	goto E
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	Fn1061(m, C)
	a = m.M
	goto bi
v:
	O = 0
	goto c
bh:
	bZ = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if -1 < bZ {
		goto bo
	}
	g0 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bZ
	g1 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g1
	O = 1
	goto c
bg:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if -1 < bw {
		goto bp
	}
	gY = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gY)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bw)
	gZ = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gZ
	O = 1
	goto c
bf:
	bY = int64(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if -1 < bY {
		goto bq
	}
	gW = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gW)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	gX = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gX
	O = 1
	goto c
be:
	bX = int64(*(*int8)(unsafe.Add(a, uint32(C)+4)))
	if -1 < bX {
		goto br
	}
	gU = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gU)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
	gV = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gV
	O = 1
	goto c
bd:
	jO = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jO
	O = ao
	goto c
bc:
	jN = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jN
	O = ao
	goto c
bb:
	jM = int64(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jM
	O = ao
	goto c
ba:
	jL = int64(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = jL
	O = ao
	goto c
a8:
	cy = cx ^ -2147483648
	goto a9
br:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bX
	goto v
bq:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	goto v
bp:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bw)
	goto v
bo:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bZ
	goto v
bj:
	if an == 1 {
		cT = bv
		goto O
	}
	bx = l + 32
	cz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cz == -1 {
		cT = bx
		goto O
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g4
	jP = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = jP
	Fn1319(m, b+8, b+104)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cB == -1 {
		ak = bx
		a3 = cA
		goto o
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fk
	jQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	cD = int32(uint32(cu+-32) >> 4)
	if an == cC {
		goto bs
	}
	i = bx
	cE = cD
bt:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if by < 0 {
		goto bu
	}
	cF = 21
bv:
	switch cF {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto bw
	case 14:
		goto bx
	case 17, 19:
		goto by
	case 20:
		goto bz
	default:
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cH == 0 {
		goto bA
	}
	cI = cH
	aF = cG
bB:
	Fn1061(m, aF)
	a = m.M
	Fn1061(m, aF+16)
	a = m.M
	cJ = cI + -1
	if cJ != 0 {
		cI = cJ
		aF = aF + 32
		goto bB
	}
bA:
	if by == 0 {
		goto j
	}
	ap = cG
w:
	Fn1867(m, ap)
	a = m.M
j:
	cP = cE + -1
	if cP != 0 {
		i = i + 16
		cE = cP
		goto bt
	}
bs:
	if cv != 0 {
		Fn1868(m, l)
		a = m.M
	}
	if an == 2 {
		goto a
	}
	cQ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	cR = 8
	ha = m.G0
	cS = 32
	K = ha - cS
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b + cR
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cD + cQ
	fl = 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fl)%64) | base.I64_extend_i32_u(K+cR)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fl)%64) | base.I64_extend_i32_u(K+4)
	hb = Fn1273(m, 1049375, K+16)
	a = m.M
	m.G0 = K + cS
	hc = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hb
	Fn1077(m, b+48)
	a = m.M
	goto a
O:
	cU = 1
	hd = m.G0
	cV = 32
	L = hd - cV
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 1103972
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cU
	fm = 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fm)%64) | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(cU)<<(uint(fm)%64) | base.I64_extend_i32_u(L+4)
	he = Fn1273(m, 1049375, L+16)
	a = m.M
	m.G0 = L + cV
	ak = cT
	a3 = he
	goto o
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cM == 0 {
		goto bC
	}
	cN = cM
	bz = cL
bD:
	Fn1061(m, bz)
	a = m.M
	cO = cN + -1
	if cO != 0 {
		cN = cO
		bz = bz + 16
		goto bD
	}
bC:
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g9 == 0 {
		goto j
	}
	ap = cL
	goto w
by:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1061(m, cK)
	a = m.M
	ap = cK
	goto w
bx:
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g7 == 0 {
		goto j
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = g8
	goto w
bw:
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g5 == 0 {
		goto j
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = g6
	goto w
bu:
	cF = by ^ -2147483648
	goto bv
a7:
	bA = 4
	ae = b + 104 | bA
	cZ = b + 88 | bA
	af = b + 48 | bA
	j = ad
	aC = 0
	S = 0
	P = -1
	a5 = e3
	T = ba
	a6 = e3
bE:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG == -1 {
		goto bF
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = hf
	jT = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jV
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	if aG < 0 {
		goto bG
	}
	c0 = 21
bH:
	switch c0 + -1 {
	case 0:
		goto bI
	default:
	case 3:
		goto bJ
	case 11:
		goto bK
	case 12:
		goto bL
	case 13:
		goto bM
	case 14:
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S + 1
	dl = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	dm = b + 104
	hQ = m.G0
	dn = 16
	aL = hQ - dn
	m.G0 = aL
	Fn1266(m, aL, dm)
	a = m.M
	hR = Fn1556(m, aL, b+127, 1104504)
	a = m.M
	Fn1061(m, dm)
	a = m.M
	m.G0 = aL + dn
	ax = dl
	aX = hR
	aY = P
	aZ = T
	goto u
bO:
	aR = aq
	fp = a7
	d5 = int32(uint32(cY+-32)>>5) + 1
	aS = aP
	b3 = a8
	bN = aQ
	b4 = a9
	goto M
F:
	d2 = j + 32
	if d2 != aq {
		j = d2
		aC = a7
		S = S + 1
		P = aP
		a5 = a8
		T = aQ
		a6 = a9
		goto bE
	}
	goto bO
bP:
	iq = m.G0
	d1 = 16
	ai = iq - d1
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(d1)<<32 | base.I64_extend_i32_u(ai)
	Fn92(m, 1050220, ai+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	ip = m.G0
	d0 = 16
	ah = ip - d0
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(d0)<<32 | base.I64_extend_i32_u(ah)
	Fn92(m, 1050220, ah+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dV = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	if dU == dV {
		goto bS
	}
	in = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = in
	j3 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = j3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	Fn1319(m, b+104, b+88)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dX != -1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S + 1
	dY = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	d7 = dY
	d8 = dW
	goto L
P:
	if aC != 1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S + 1
	dN = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	h7 = m.G0
	dO = 16
	Z = h7 - dO
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(Z)
	h8 = Fn1273(m, 1060410, Z+8)
	a = m.M
	m.G0 = Z + dO
	ax = dN
	aX = h8
	aY = P
	aZ = T
	goto u
Q:
	if P == -1 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S + 1
	bL = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	h4 = m.G0
	dM = 16
	Y = h4 - dM
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(Y)
	h5 = Fn1273(m, 1060410, Y+8)
	a = m.M
	m.G0 = Y + dM
	h6 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h6)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h5
	if P != 0 {
		ei = bL
		ej = T
		goto I
	}
	aj = bL
	goto q
R:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dB = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dB
	if dA == dB {
		goto bQ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = hY
	jW = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dA
	G = b + 104
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if bJ < 0 {
		goto bV
	}
	dC = 21
bW:
	switch dC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bX
	case 14:
		goto bY
	case 17, 19:
		goto bZ
	case 20:
		goto b0
	default:
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dE == 0 {
		goto b1
	}
	dF = dE
	aO = dD
b2:
	Fn1061(m, aO)
	a = m.M
	Fn1061(m, aO+16)
	a = m.M
	dG = dF + -1
	if dG != 0 {
		dF = dG
		aO = aO + 32
		goto b2
	}
b1:
	if bJ == 0 {
		goto k
	}
	au = dD
x:
	Fn1867(m, au)
	a = m.M
k:
	a7 = aC
	aP = P
	a8 = a5
	aQ = T
	a9 = a6
	goto F
G:
	switch bI {
	default:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	}
S:
	Fn1868(m, dy)
	a = m.M
	bI = dz
	goto G
H:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hX == 0 {
		bI = aN
		goto G
	}
	dy = U
	dz = aN
	goto S
e:
	aN = 2
	goto H
b:
	F = b + 104
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG < 0 {
		goto b3
	}
	do = 21
b4:
	switch do {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto b5
	case 14:
		goto b6
	case 17, 19:
		goto b7
	case 20:
		goto b8
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dq == 0 {
		goto b9
	}
	dr = dq
	aM = dp
ca:
	Fn1061(m, aM)
	a = m.M
	Fn1061(m, aM+16)
	a = m.M
	ds = dr + -1
	if ds != 0 {
		dr = ds
		aM = aM + 32
		goto ca
	}
b9:
	if bG == 0 {
		goto l
	}
	at = dp
y:
	Fn1867(m, at)
	a = m.M
l:
	goto R
bF:
	aR = j + 32
	fp = aC
	d5 = S
	aS = P
	b3 = a5
	bN = T
	b4 = a6
	goto M
z:
	E = b + 104
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if bE < 0 {
		goto cb
	}
	db = 21
cc:
	switch db {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto cd
	case 14:
		goto ce
	case 17, 19:
		goto cf
	case 20:
		goto cg
	default:
	}
	dc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dd == 0 {
		goto ch
	}
	de = dd
	aK = dc
ci:
	Fn1061(m, aK)
	a = m.M
	Fn1061(m, aK+16)
	a = m.M
	df = de + -1
	if df != 0 {
		de = df
		aK = aK + 32
		goto ci
	}
ch:
	if bE == 0 {
		goto m
	}
	as = dc
A:
	Fn1867(m, as)
	a = m.M
m:
	goto P
cj:
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if hK != 25705 {
		goto b
	}
	goto z
B:
	D = b + 104
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if bC < 0 {
		goto ck
	}
	c1 = 21
cl:
	switch c1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto cm
	case 14:
		goto cn
	case 17, 19:
		goto co
	case 20:
		goto cp
	default:
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if c3 == 0 {
		goto cq
	}
	c4 = c3
	aJ = c2
cr:
	Fn1061(m, aJ)
	a = m.M
	Fn1061(m, aJ+16)
	a = m.M
	c5 = c4 + -1
	if c5 != 0 {
		c4 = c5
		aJ = aJ + 32
		goto cr
	}
cq:
	if bC == 0 {
		goto n
	}
	ar = c2
C:
	Fn1867(m, ar)
	a = m.M
n:
	goto Q
cs:
	hD = *(*int32)(unsafe.Add(a, uint32(bB)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bB+4))))
	if hD^1970037110|(hE^101) != 0 {
		goto b
	}
	goto B
bN:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hv + -2 {
	case 0:
		goto ct
	default:
		goto b
	case 3:
		goto cu
	}
bM:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hn + -2 {
	case 0:
		goto cv
	default:
		goto e
	case 3:
		goto cw
	}
bL:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hm + -2 {
	case 0:
		goto cj
	default:
		goto b
	case 3:
		goto cs
	}
bK:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hh + -2 {
	case 0:
		goto cx
	default:
	case 3:
		goto cy
	}
T:
	aI = 2
U:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hl != 0 {
		dy = aH
		dz = aI
		goto S
	}
	bI = aI
	goto G
bJ:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if 1 < uint64(fn) {
		goto b
	}
	switch base.I32_wrap_i64(fn) {
	default:
		goto z
	case 1:
		goto B
	}
bI:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	switch hg {
	case 0:
		goto z
	case 1:
		goto B
	default:
		goto b
	}
bG:
	c0 = aG ^ -2147483648
	goto bH
cy:
	hj = *(*int32)(unsafe.Add(a, uint32(aH)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aH+4))))
	if hj^1970037110|(hk^101) != 0 {
		goto T
	}
	aI = 1
	goto U
cx:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if hi != 25705 {
		goto T
	}
	aI = 0
	goto U
cw:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if hq != 118 {
		goto e
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if hr != 97 {
		goto e
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if hs != 108 {
		goto e
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	if ht != 117 {
		goto e
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if hu != 101 {
		goto e
	}
	aN = 1
	goto H
cv:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ho != 105 {
		goto e
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if hp != 100 {
		goto e
	}
	aN = 0
	goto H
cu:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if hy != 118 {
		goto b
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if hz != 97 {
		goto b
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if hA != 108 {
		goto b
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if hB != 117 {
		goto b
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hC == 101 {
		goto B
	}
	goto b
ct:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if hw != 105 {
		goto b
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if hx != 100 {
		goto b
	}
	goto z
cp:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if c8 == 0 {
		goto cz
	}
	c9 = c8
	bD = c7
cA:
	Fn1061(m, bD)
	a = m.M
	da = c9 + -1
	if da != 0 {
		c9 = da
		bD = bD + 16
		goto cA
	}
cz:
	hJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hJ == 0 {
		goto n
	}
	ar = c7
	goto C
co:
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, c6)
	a = m.M
	ar = c6
	goto C
cn:
	hH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hH == 0 {
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ar = hI
	goto C
cm:
	hF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hF == 0 {
		goto n
	}
	hG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ar = hG
	goto C
ck:
	c1 = bC ^ -2147483648
	goto cl
cg:
	dh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if di == 0 {
		goto cB
	}
	dj = di
	bF = dh
cC:
	Fn1061(m, bF)
	a = m.M
	dk = dj + -1
	if dk != 0 {
		dj = dk
		bF = bF + 16
		goto cC
	}
cB:
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hP == 0 {
		goto m
	}
	as = dh
	goto A
cf:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, dg)
	a = m.M
	as = dg
	goto A
ce:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hN == 0 {
		goto m
	}
	hO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = hO
	goto A
cd:
	hL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hL == 0 {
		goto m
	}
	hM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = hM
	goto A
cb:
	db = bE ^ -2147483648
	goto cc
b8:
	du = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dv == 0 {
		goto cD
	}
	dw = dv
	bH = du
cE:
	Fn1061(m, bH)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		bH = bH + 16
		goto cE
	}
cD:
	hW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hW == 0 {
		goto l
	}
	at = du
	goto y
b7:
	dt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn1061(m, dt)
	a = m.M
	at = dt
	goto y
b6:
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hU == 0 {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	at = hV
	goto y
b5:
	hS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hS == 0 {
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	at = hT
	goto y
b3:
	do = bG ^ -2147483648
	goto b4
b0:
	dI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dJ == 0 {
		goto cF
	}
	dK = dJ
	bK = dI
cG:
	Fn1061(m, bK)
	a = m.M
	dL = dK + -1
	if dL != 0 {
		dK = dL
		bK = bK + 16
		goto cG
	}
cF:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h3 == 0 {
		goto k
	}
	au = dI
	goto x
bZ:
	dH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1061(m, dH)
	a = m.M
	au = dH
	goto x
bY:
	h1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h1 == 0 {
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	au = h2
	goto x
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if hZ == 0 {
		goto k
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	au = h0
	goto x
bV:
	dC = bJ ^ -2147483648
	goto bW
bU:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dQ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dQ
	if dP == dQ {
		goto bP
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = h9
	jX = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	g = b + 88
	H = b + 104
	av = 0
	ia = m.G0
	e = ia - 32
	m.G0 = e
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if dR < av {
		goto cH
	}
	dS = 21
cI:
	switch dS + -1 {
	case 0:
		goto cJ
	case 1:
		goto cK
	case 2:
		goto cL
	case 3:
		goto cM
	case 4:
		goto cN
	case 5:
		goto cO
	case 6:
		goto cP
	case 7:
		goto cQ
	default:
	}
	ib = Fn1179(m, H, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ib
cR:
	m.G0 = e + 32
	il = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if il == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S + 1
	dT = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	im = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ax = dT
	aX = im
	aY = P
	aZ = T
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	Fn1061(m, H)
	a = m.M
	goto cR
D:
	Q = 0
	goto d
cQ:
	b2 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if -1 < b2 {
		goto cT
	}
	ij = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ij)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b2
	ik = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ik
	Q = 1
	goto d
cP:
	bM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < bM {
		goto cU
	}
	ih = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ih)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bM)
	ii = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ii
	Q = 1
	goto d
cO:
	b1 = int64(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b1 {
		goto cV
	}
	ie = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ie)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b1
	ig = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ig
	Q = 1
	goto d
cN:
	b0 = int64(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b0 {
		goto cW
	}
	ic = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ic)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b0
	id = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = id
	Q = 1
	goto d
cM:
	j1 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = j1
	Q = av
	goto d
cL:
	j0 = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = j0
	Q = av
	goto d
cK:
	jZ = int64(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jZ
	Q = av
	goto d
cJ:
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jY
	Q = av
	goto d
cH:
	dS = dR ^ -2147483648
	goto cI
cW:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b0
	goto D
cV:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b1
	goto D
cU:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bM)
	goto D
cT:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b2
	goto D
cS:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	a7 = 1
	aP = P
	a8 = j2
	aQ = T
	a9 = a6
	goto F
bT:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	a7 = aC
	aP = dX
	a8 = a5
	aQ = dW
	a9 = j4
	goto F
bS:
	io = m.G0
	dZ = 16
	ag = io - dZ
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(dZ)<<32 | base.I64_extend_i32_u(ag)
	Fn92(m, 1050220, ag+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	er = *(*int32)(unsafe.Add(a, uint32(h)+8))
	es = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if es == 0 {
		goto cX
	}
	et = es
	bQ = er
cY:
	Fn1061(m, bQ)
	a = m.M
	eu = et + -1
	if eu != 0 {
		et = eu
		bQ = bQ + 16
		goto cY
	}
cX:
	iK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iK == 0 {
		goto g
	}
	ay = er
	goto r
aI:
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, eq)
	a = m.M
	ay = eq
	goto r
aH:
	iI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iI == 0 {
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = iJ
	goto r
aG:
	iG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iG == 0 {
		goto g
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = iH
	goto r
aE:
	el = bP ^ -2147483648
	goto aF
aR:
	eB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eC == 0 {
		goto cZ
	}
	eD = eC
	bS = eB
c0:
	Fn1061(m, bS)
	a = m.M
	eE = eD + -1
	if eE != 0 {
		eD = eE
		bS = bS + 16
		goto c0
	}
cZ:
	iP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iP == 0 {
		goto h
	}
	az = eB
	goto s
aQ:
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn1061(m, eA)
	a = m.M
	az = eA
	goto s
aP:
	iN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iN == 0 {
		goto h
	}
	iO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	az = iO
	goto s
aO:
	iL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if iL == 0 {
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	az = iM
	goto s
aM:
	ev = bR ^ -2147483648
	goto aN
aZ:
	eM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eN == 0 {
		goto c1
	}
	eO = eN
	bU = eM
c2:
	Fn1061(m, bU)
	a = m.M
	eP = eO + -1
	if eP != 0 {
		eO = eP
		bU = bU + 16
		goto c2
	}
c1:
	iV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iV == 0 {
		goto i
	}
	aA = eM
	goto t
aY:
	eL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, eL)
	a = m.M
	aA = eL
	goto t
aX:
	iT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iT == 0 {
		goto i
	}
	iU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aA = iU
	goto t
aW:
	iR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iR == 0 {
		goto i
	}
	iS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aA = iS
	goto t
aU:
	eG = bT ^ -2147483648
	goto aV
az:
	eY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eZ == 0 {
		goto c3
	}
	e0 = eZ
	bW = eY
c4:
	Fn1061(m, bW)
	a = m.M
	e1 = e0 + -1
	if e1 != 0 {
		e0 = e1
		bW = bW + 16
		goto c4
	}
c3:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i1 == 0 {
		goto f
	}
	aB = eY
	goto p
ay:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, eX)
	a = m.M
	aB = eX
	goto p
ax:
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iZ == 0 {
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = i0
	goto p
aw:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if iX == 0 {
		goto f
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = iY
	goto p
au:
	eS = bV ^ -2147483648
	goto av
}
func Fn1228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, fu, b, aG, cd, fv, fw, bg, ce, fx, n, fy, fz, fA, bh, cf int32
	var fB, o, fC, fD, fE, bi, cg, fF, p, fG, fH, fI, bj, ch, fJ, q int32
	var fK, fL, fM, bk, ci, fN, r, fO, fP, fQ, bl, cj, fR, s, fS, fT int32
	var fU, bm, ck, fV, t, fW, fX, fY, bn, cl, fZ, u, f0, f1, f2, bo int32
	var cm, f3, v, f4, f5, f6, bp, cn, f7, w, f8, f9, ga, bq, co, gb int32
	var x, gc, gd, R, ge, c, br, cp, gf, cq, cr, gg, gh, gi, aH, gj int32
	var gk, gl, bs, gm, Y, cs, gn, gp, gq, gr, gs, gt, bt, ct, gu, y int32
	var gv, gw, bu, gx, Z, cu, gy, gz, gA, gB, gC, gD, bv, cv, gE, z int32
	var gF, gG, cw, bw, cx, gH, A, gI, gJ, bx, gK, cy, ao, cz, gL, gM int32
	var gN, by, cA, gO, B, gP, gQ, bz, gR, cB, ap, gS, gT, gU, l, bA int32
	var ah, cC, bB, cD, gV, f, C, aq, gW, d, cE, cF, gX, gY, gZ, g0 int32
	var g1, bC, g2, g3, g4, g5, P, bD, g6, g7, cG, bE, cH, g8, g9, ha int32
	var S, aI, aJ, cI, hb, cJ, K, hc, hd, cK, he, i, cL, bF, cM, cN int32
	var cO, cP, aK, cQ, hf, hg, hh, hi, cR, cS, cT, cU, bG, cV, hj, ar int32
	var cW, cX, hk, cY, L, hl, hm, cZ, hn, c0, N, ho, ai, c1, c2, as int32
	var c3, T, aj, c4, j, O, U, V, aL, aM, aN, hp, c5, hq, aO, hr int32
	var hs, ht, hu, aP, hv, bH, hw, W, hx, hy, hz, hA, hB, hC, hD, hE int32
	var aa, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, D, bI, c6, c7, c8 int32
	var c9, aQ, da, hP, hQ, hR, hS, db, dc, dd, de, bJ, df, hT, at, hU int32
	var E, bK, dg, dh, di, dj, aR, dk, hV, hW, hX, hY, dl, dm, dn, do int32
	var bL, dp, hZ, au, dq, dr, h0, ds, aS, h1, F, bM, dt, du, dv, dw int32
	var aT, dx, h2, h3, h4, h5, dy, dz, dA, dB, bN, dC, h6, av, aU, h7 int32
	var dD, dE, bO, dF, dG, h8, G, bP, dH, dI, dJ, dK, aV, dL, h9, ia int32
	var ib, ic, dM, dN, dO, dP, bQ, dQ, id, aw, bR, ie, dR, ab, ig, ih int32
	var dS, dT, ii, dU, ac, ij, dV, dW, ik, g, H, ax, il, e, dX, dY int32
	var im, in, io, ip, iq, bS, ir, is, it, iu, Q, iv, dZ, iw, d0, d1 int32
	var ix, d2, d3, iy, iz, iA, iB, iC, iD, iE, d4, ak, iF, d5, al, iG int32
	var d6, am, aW, aX, aY, aZ, d7, iH, a0, bT, d8, bU, d9, ea, eb, iI int32
	var ec, ad, iJ, iK, iL, ae, bV, iM, a1, ed, iN, a2, ay, ee, iO, ef int32
	var a3, eg, eh, iP, a4, iQ, iR, ei, ej, ek, iS, el, af, iT, az, aA int32
	var a5, a6, iU, em, bW, en, eo, a7, ep, eq, iV, iW, X, h, er, bX int32
	var es, et, eu, ev, a8, ew, iX, iY, iZ, i0, ex, ey, ez, eA, bY, eB int32
	var i1, aB, I, bZ, eC, eD, eE, eF, a9, eG, i2, i3, i4, i5, eH, eI int32
	var eJ, eK, b0, eL, i6, aC, eM, i7, J, b1, eN, eO, eP, eQ, ba, eR int32
	var i8, i9, ja, jb, eS, eT, eU, eV, b2, eW, jc, aD, an, jd, k, eX int32
	var b3, eY, eZ, e0, e1, bb, e2, je, jf, jg, jh, e3, e4, e5, e6, b4 int32
	var e7, ji, aE, e8 int32
	var b5, jj, jk, e9, jl, jm, jn, fa, jo, jp, jq, fb, jr, js, jt, fc int64
	var ju, jv, jw, fd, jx, jy, jz, fe, jA, jB, jC, ff, jD, jE, jF, fg int64
	var jG, jH, jI, fh, jJ, jK, fi, jL, jM, fj, jN, jO, jP, fk, jQ, jR int64
	var jS, fl, jT, jU, fm, jV, jW, jX, jY, fn, jZ, j0, j1, j2, j3, j4 int64
	var j5, b6, b7, b8, fo, j6, j7, bc, fp, j8, j9, ka, fq, fr, aF, bd int64
	var kb, kc, kd, fs, ke, kf, kg, kh, ki, kj, b9, ca, cb, kk, kl, be int64
	var bf, ft, cc, km, kn, ko, kp int64
	var kq float32
	var kr float64
	_, _ = he, iO
	ag = 0
	b5 = 0
	fu = m.G0
	b = fu - 128
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG < ag {
		goto U
	}
	cd = 21
V:
	switch cd {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	case 9:
		goto ae
	case 10:
		goto af
	case 11:
		goto ag
	case 12:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 18:
		goto an
	case 19:
		goto ao
	case 20:
		goto ap
	case 21:
		goto aq
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fw)
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(fv)
	bg = 48
	ce = b + bg
	fx = m.G0
	n = fx - bg
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 127
	jj = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = jk
	e9 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e9)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e9)%64) | base.I64_extend_i32_u(n+16)
	fy = Fn1553(m, 1049437, n+32)
	a = m.M
	m.G0 = n + bg
	fz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fy
a:
	m.G0 = b + 128
	return
p:
	jd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jd)
	if ah == an {
		goto ar
	}
	k = an
	eX = int32(uint32(ah-an) >> 4)
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 < 0 {
		goto at
	}
	eY = 21
au:
	switch eY {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto av
	case 14:
		goto aw
	case 17, 19:
		goto ax
	case 20:
		goto ay
	default:
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e0 == 0 {
		goto az
	}
	e1 = e0
	bb = eZ
aA:
	Fn1061(m, bb)
	a = m.M
	Fn1061(m, bb+16)
	a = m.M
	e2 = e1 + -1
	if e2 != 0 {
		e1 = e2
		bb = bb + 32
		goto aA
	}
az:
	if b3 == 0 {
		goto g
	}
	aE = eZ
q:
	Fn1867(m, aE)
	a = m.M
g:
	e8 = eX + -1
	if e8 != 0 {
		k = k + 16
		eX = e8
		goto as
	}
ar:
	if cC == 0 {
		goto a
	}
	Fn1868(m, l)
	a = m.M
	goto a
f:
	if as == X {
		goto aB
	}
	h = X
	er = int32(uint32(as-X) >> 5)
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX < 0 {
		goto aD
	}
	es = 21
aE:
	switch es {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aF
	case 14:
		goto aG
	case 17, 19:
		goto aH
	case 20:
		goto aI
	default:
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eu == 0 {
		goto aJ
	}
	ev = eu
	a8 = et
aK:
	Fn1061(m, a8)
	a = m.M
	Fn1061(m, a8+16)
	a = m.M
	ew = ev + -1
	if ew != 0 {
		ev = ew
		a8 = a8 + 32
		goto aK
	}
aJ:
	if bX == 0 {
		goto h
	}
	aB = et
r:
	Fn1867(m, aB)
	a = m.M
h:
	I = h + 16
	bZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if bZ < 0 {
		goto aL
	}
	eC = 21
aM:
	switch eC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aN
	case 14:
		goto aO
	case 17, 19:
		goto aP
	case 20:
		goto aQ
	default:
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if eE == 0 {
		goto aR
	}
	eF = eE
	a9 = eD
aS:
	Fn1061(m, a9)
	a = m.M
	Fn1061(m, a9+16)
	a = m.M
	eG = eF + -1
	if eG != 0 {
		eF = eG
		a9 = a9 + 32
		goto aS
	}
aR:
	if bZ == 0 {
		goto i
	}
	aC = eD
s:
	Fn1867(m, aC)
	a = m.M
i:
	eM = er + -1
	if eM != 0 {
		h = h + 32
		er = eM
		goto aC
	}
aB:
	if aG != 0 {
		Fn1868(m, ai)
		a = m.M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i7 == -1 {
		goto a
	}
	J = b + 48
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b1 < 0 {
		goto aT
	}
	eN = 21
aU:
	switch eN {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto aV
	case 14:
		goto aW
	case 17, 19:
		goto aX
	case 20:
		goto aY
	default:
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if eP == 0 {
		goto aZ
	}
	eQ = eP
	ba = eO
a0:
	Fn1061(m, ba)
	a = m.M
	Fn1061(m, ba+16)
	a = m.M
	eR = eQ + -1
	if eR != 0 {
		eQ = eR
		ba = ba + 32
		goto a0
	}
aZ:
	if b1 == 0 {
		goto j
	}
	aD = eO
t:
	Fn1867(m, aD)
	a = m.M
j:
	goto a
I:
	a7 = eo<<8 | en&252
	ep = a7 + 12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq + -1
	if eq != 0 {
		X = bW
		goto f
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iV != 0 {
		iW = *(*int32)(unsafe.Add(a, uint32(a7+4)))
		Fn1868(m, iW)
		a = m.M
	}
	Fn1868(m, a7)
	a = m.M
	X = bW
	goto f
u:
	iU = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iU)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	em = 3
	if aA&em != em {
		X = az
		goto f
	}
	bW = az
	en = aA
	eo = a6
	goto I
J:
	iS = m.G0
	el = 16
	af = iS - el
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(af))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(af)
	iT = Fn1273(m, 1060390, af+8)
	a = m.M
	m.G0 = af + el
	az = ei
	aA = ej
	a5 = iT
	a6 = ek
	goto u
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if base.I32_wrap_i64(ft)&1 == 0 {
		ei = a0
		ej = bT
		ek = bU
		goto J
	}
	eb = bT & 255
	if eb != 0 {
		goto a1
	}
	iI = m.G0
	ec = 16
	ad = iI - ec
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ad)
	iJ = Fn1273(m, 1060390, ad+8)
	a = m.M
	m.G0 = ad + ec
	iK = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iK)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iJ
	X = a0
	goto f
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iH
	an = bE
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = c1 << 5
	as = ai + c2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if c1 != 0 {
		goto a3
	}
	ei = ai
	ej = ag
	ek = ag
	goto J
ap:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l + bA<<4
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bA == 0 {
		cZ = l
		goto L
	}
	bB = l + 16
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if cD == -1 {
		cZ = bB
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	j1 = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	f = b + 104
	C = b + 8
	aq = 0
	gW = m.G0
	d = gW - 32
	m.G0 = d
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if cE < aq {
		goto a4
	}
	cF = 21
a5:
	switch cF + -1 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	case 7:
		goto bd
	default:
	}
	gX = Fn1179(m, C, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gX
be:
	m.G0 = d + 32
	bD = 1
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g6 != bD {
		goto bf
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g7
	an = bB
	goto p
ao:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jZ = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j0
	gR = m.G0
	cB = 32
	ap = gR - cB
	m.G0 = ap
	gS = 9
	*(*uint8)(unsafe.Add(a, uint32(ap)+8)) = uint8(gS)
	gT = Fn1556(m, ap+8, ap+31, 1105264)
	a = m.M
	gU = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gU)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gT
	Fn1061(m, b+48)
	a = m.M
	m.G0 = ap + cB
	Fn1868(m, bz)
	a = m.M
	goto a
an:
	gN = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gN)
	by = 48
	cA = b + by
	gO = m.G0
	B = gO - by
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 127
	jX = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = jY
	fn = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fn)%64) | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fn)%64) | base.I64_extend_i32_u(B+16)
	gP = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + by
	gQ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gP
	goto a
am:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jV = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jW
	gK = m.G0
	cy = 32
	ao = gK - cy
	m.G0 = ao
	cz = 8
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(cz)
	gL = Fn1556(m, ao+cz, ao+31, 1105264)
	a = m.M
	gM = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gL
	Fn1061(m, b+48)
	a = m.M
	m.G0 = ao + cy
	Fn1868(m, bx)
	a = m.M
	goto a
al:
	cw = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(cw)
	bw = 48
	cx = b + bw
	gH = m.G0
	A = gH - bw
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 127
	jT = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = jU
	fm = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fm)%64) | base.I64_extend_i32_u(A+cw)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fm)%64) | base.I64_extend_i32_u(A+16)
	gI = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + bw
	gJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gI
	goto a
ak:
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gD = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jQ
	bv = 48
	cv = b + bv
	gE = m.G0
	z = gE - bv
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 127
	jR = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = jS
	fl = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fl)%64) | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fl)%64) | base.I64_extend_i32_u(z+16)
	gF = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + bv
	gG = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gF
	goto a
aj:
	bu = l1 + 4
	gx = m.G0
	Z = gx - 32
	m.G0 = Z
	cu = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cu
	gz = 6
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(gz)
	gA = Fn1556(m, Z+8, Z+31, 1105264)
	a = m.M
	gB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gA
	gC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gC == 0 {
		goto bg
	}
	Fn1867(m, cu)
	a = m.M
bg:
	m.G0 = Z + 32
	goto a
ai:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	gt = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gt)
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = jN
	bt = 48
	ct = b + bt
	gu = m.G0
	y = gu - bt
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 127
	jO = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = jP
	fk = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fk)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fk)%64) | base.I64_extend_i32_u(y+16)
	gv = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + bt
	gw = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gv
	goto a
ah:
	bs = l1 + 4
	gm = m.G0
	Y = gm - 32
	m.G0 = Y
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cs
	gp = 5
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(gp)
	gq = Fn1556(m, Y+8, Y+31, 1105264)
	a = m.M
	gr = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gq
	gs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gs == 0 {
		goto bh
	}
	Fn1867(m, cs)
	a = m.M
bh:
	m.G0 = Y + 32
	goto a
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ge = m.G0
	c = ge - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(R) < 128 {
		goto bi
	}
	br = R&63 | -128
	cp = int32(uint32(R) >> 6)
	if 2048 <= uint32(R) {
		goto bj
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(br)
	gf = cp | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gf)
	aH = 2
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	gj = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gk = Fn1556(m, c+8, c+31, 1105264)
	a = m.M
	gl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
	m.G0 = c + 32
	goto a
af:
	kr = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ga = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ga)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = kr
	bq = 48
	co = b + bq
	gb = m.G0
	x = gb - bq
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 127
	jL = *(*int64)(unsafe.Add(a, uint32(co)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = jM
	fj = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fj)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fj)%64) | base.I64_extend_i32_u(x+16)
	gc = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + bq
	gd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gc
	goto a
ae:
	kq = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	f6 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f6)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_promote_f32(kq)
	bp = 48
	cn = b + bp
	f7 = m.G0
	w = f7 - bp
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 127
	jJ = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = jK
	fi = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fi)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fi)%64) | base.I64_extend_i32_u(w+16)
	f8 = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + bp
	f9 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f8
	goto a
ad:
	jG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f2 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(f2)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jG
	bo = 48
	cm = b + bo
	f3 = m.G0
	v = f3 - bo
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 127
	jH = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = jI
	fh = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fh)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fh)%64) | base.I64_extend_i32_u(v+16)
	f4 = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + bo
	f5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f4
	goto a
ac:
	jD = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	fY = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jD
	bn = 48
	cl = b + bn
	fZ = m.G0
	u = fZ - bn
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 127
	jE = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jF
	fg = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fg)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fg)%64) | base.I64_extend_i32_u(u+16)
	f0 = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + bn
	f1 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
ab:
	jA = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jA
	bm = 48
	ck = b + bm
	fV = m.G0
	t = fV - bm
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 127
	jB = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = jC
	ff = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ff)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ff)%64) | base.I64_extend_i32_u(t+16)
	fW = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + bm
	fX = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fW
	goto a
aa:
	jx = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	fQ = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jx
	bl = 48
	cj = b + bl
	fR = m.G0
	s = fR - bl
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 127
	jy = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jz
	fe = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fe)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fe)%64) | base.I64_extend_i32_u(s+16)
	fS = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + bl
	fT = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fT)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
Z:
	ju = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fM)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ju
	bk = 48
	ci = b + bk
	fN = m.G0
	r = fN - bk
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	jv = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jw
	fd = 32
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fd)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fd)%64) | base.I64_extend_i32_u(r+16)
	fO = Fn1553(m, 1049437, r+32)
	a = m.M
	m.G0 = r + bk
	fP = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fO
	goto a
Y:
	jr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fI)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jr
	bj = 48
	ch = b + bj
	fJ = m.G0
	q = fJ - bj
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	js = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jt
	fc = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fc)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fc)%64) | base.I64_extend_i32_u(q+16)
	fK = Fn1553(m, 1049437, q+32)
	a = m.M
	m.G0 = q + bj
	fL = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fK
	goto a
X:
	jo = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jo
	bi = 48
	cg = b + bi
	fF = m.G0
	p = fF - bi
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	jp = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(cg)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jq
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fb)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fb)%64) | base.I64_extend_i32_u(p+16)
	fG = Fn1553(m, 1049437, p+32)
	a = m.M
	m.G0 = p + bi
	fH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fH)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fG
	goto a
W:
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jl
	bh = 48
	cf = b + bh
	fB = m.G0
	o = fB - bh
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1105264
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 127
	jm = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jn
	fa = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fa)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fa)%64) | base.I64_extend_i32_u(o+16)
	fC = Fn1553(m, 1049437, o+32)
	a = m.M
	m.G0 = o + bh
	fD = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fC
	goto a
U:
	cd = aG ^ -2147483648
	goto V
bi:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(R)
	aH = 1
	goto E
bj:
	cq = int32(uint32(R) >> 12)
	cr = cp&63 | -128
	if !(65535 < uint32(R)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(br)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cr)
		gg = cq | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gg)
		aH = 3
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cr)
	gh = cq&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gh)
	gi = int32(uint32(R)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gi)
	aH = 4
	goto E
L:
	hn = m.G0
	c0 = 32
	N = hn - c0
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1104044
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	fr = 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fr)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fr)%64) | base.I64_extend_i32_u(N+4)
	ho = Fn1273(m, 1049375, N+16)
	a = m.M
	m.G0 = N + c0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	an = cZ
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	Fn1061(m, C)
	a = m.M
	goto be
v:
	P = 0
	goto c
bd:
	b8 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if -1 < b8 {
		goto bk
	}
	g4 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g4)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b8
	g5 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g5
	P = 1
	goto c
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if -1 < bC {
		goto bl
	}
	g2 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g2)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bC)
	g3 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g3
	P = 1
	goto c
bb:
	b7 = int64(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b7 {
		goto bm
	}
	g0 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b7
	g1 = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g1
	P = 1
	goto c
ba:
	b6 = int64(*(*int8)(unsafe.Add(a, uint32(C)+4)))
	if -1 < b6 {
		goto bn
	}
	gY = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gY)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b6
	gZ = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gZ
	P = 1
	goto c
a9:
	j5 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j5
	P = aq
	goto c
a8:
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j4
	P = aq
	goto c
a7:
	j3 = int64(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j3
	P = aq
	goto c
a6:
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j2
	P = aq
	goto c
a4:
	cF = cE ^ -2147483648
	goto a5
bn:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b6
	goto v
bm:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b7
	goto v
bl:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bC)
	goto v
bk:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	goto v
bf:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	cG = 0
	if bA != 1 {
		goto bo
	}
	S = bB
	aI = bD
	aJ = cG
	bc = b5
M:
	if aJ&255 != 0 {
		goto bp
	}
	cI = 1
	hb = m.G0
	cJ = 32
	K = hb - cJ
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 1104044
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cI
	fp = 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fp)%64) | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(cI)<<(uint(fp)%64) | base.I64_extend_i32_u(K+4)
	hc = Fn1273(m, 1049375, K+16)
	a = m.M
	m.G0 = K + cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hc
	an = S
	goto p
bo:
	bE = l + 32
	cH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cH == -1 {
		S = bE
		aI = bD
		aJ = cG
		bc = b5
		goto M
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g8
	j6 = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn1181(m, b+104, b+8)
	a = m.M
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if g9 == 0 {
		goto a2
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = bE
	aI = 2
	aJ = ha
	bc = j7
	goto M
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	hd = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hd)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	j8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ka
	cK = int32(uint32(ah-S) >> 4)
	he = base.B2i32(ah == S)
	if ah == S {
		goto bq
	}
	i = S
	cL = cK
br:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF < 0 {
		goto bs
	}
	cM = 21
bt:
	switch cM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bu
	case 14:
		goto bv
	case 17, 19:
		goto bw
	case 20:
		goto bx
	default:
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cO == 0 {
		goto by
	}
	cP = cO
	aK = cN
bz:
	Fn1061(m, aK)
	a = m.M
	Fn1061(m, aK+16)
	a = m.M
	cQ = cP + -1
	if cQ != 0 {
		cP = cQ
		aK = aK + 32
		goto bz
	}
by:
	if bF == 0 {
		goto k
	}
	ar = cN
w:
	Fn1867(m, ar)
	a = m.M
k:
	cW = cL + -1
	if cW != 0 {
		i = i + 16
		cL = cW
		goto br
	}
bq:
	if cC != 0 {
		Fn1868(m, l)
		a = m.M
	}
	if ah == S {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	cX = 8
	hk = m.G0
	cY = 32
	L = hk - cY
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + cX
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cK + aI
	fq = 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fq)%64) | base.I64_extend_i32_u(L+cX)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fq)%64) | base.I64_extend_i32_u(L+4)
	hl = Fn1273(m, 1049375, L+16)
	a = m.M
	m.G0 = L + cY
	hm = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hm)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hl
	Fn1077(m, b+48)
	a = m.M
	goto a
bx:
	cS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cT == 0 {
		goto bA
	}
	cU = cT
	bG = cS
bB:
	Fn1061(m, bG)
	a = m.M
	cV = cU + -1
	if cV != 0 {
		cU = cV
		bG = bG + 16
		goto bB
	}
bA:
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hj == 0 {
		goto k
	}
	ar = cS
	goto w
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1061(m, cR)
	a = m.M
	ar = cR
	goto w
bv:
	hh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hh == 0 {
		goto k
	}
	hi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = hi
	goto w
bu:
	hf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hf == 0 {
		goto k
	}
	hg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = hg
	goto w
bs:
	cM = bF ^ -2147483648
	goto bt
a3:
	c3 = 4
	T = b + 104 | c3
	aj = b + 48 | c3
	c4 = 0
	j = ai
	O = c4
	aF = 0
	U = c4
	bd = b5
	V = ag
	aL = ag
	aM = ag
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN == -1 {
		goto bD
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hp
	kb = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(T))) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN < 0 {
		goto bE
	}
	c5 = 21
bF:
	switch c5 + -1 {
	case 0:
		goto bG
	default:
	case 3:
		goto bH
	case 11:
		goto bI
	case 12:
		goto bJ
	case 13:
		goto bK
	case 14:
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dq = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	dr = b + 104
	h0 = m.G0
	ds = 16
	aS = h0 - ds
	m.G0 = aS
	Fn1266(m, aS, dr)
	a = m.M
	h1 = Fn1556(m, aS, b+127, 1104520)
	a = m.M
	Fn1061(m, dr)
	a = m.M
	m.G0 = aS + ds
	az = dq
	aA = O
	a5 = h1
	a6 = V
	goto u
bM:
	a0 = as
	bT = aW
	ft = be
	d8 = int32(uint32(c2+-32)>>5) + 1
	cc = bf
	bU = aX
	d9 = aY
	ea = aZ
	goto K
F:
	d7 = j + 32
	if d7 != as {
		j = d7
		O = aW
		aF = be
		U = U + 1
		bd = bf
		V = aX
		aL = aY
		aM = aZ
		goto bC
	}
	goto bM
bN:
	iG = m.G0
	d6 = 16
	am = iG - d6
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(am))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(d6)<<32 | base.I64_extend_i32_u(am)
	Fn92(m, 1050220, am+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iF = m.G0
	d5 = 16
	al = iF - d5
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(al))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(d5)<<32 | base.I64_extend_i32_u(al)
	Fn92(m, 1050220, al+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iE = m.G0
	d4 = 16
	ak = iE - d4
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(d4)<<32 | base.I64_extend_i32_u(ak)
	Fn92(m, 1050220, ak+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	if d0 == d1 {
		goto bN
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ix
	kl = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(T))) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	Fn1181(m, b+88, b+104)
	a = m.M
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if d2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	d3 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	iy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iz = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iz)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iy
	X = d3
	goto f
N:
	if aF != 1 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dT = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	ii = m.G0
	dU = 16
	ac = ii - dU
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ac)
	ij = Fn1273(m, 1060410, ac+8)
	a = m.M
	m.G0 = ac + dU
	az = dT
	aA = O
	a5 = ij
	a6 = V
	goto u
O:
	if O&255 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	bR = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	ie = m.G0
	dR = 16
	ab = ie - dR
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1101601
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ab)
	ig = Fn1273(m, 1060410, ab+8)
	a = m.M
	m.G0 = ab + dR
	ih = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ig
	dS = 3
	if O&dS == dS {
		bW = bR
		en = O
		eo = V
		goto I
	}
	X = bR
	goto f
P:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dG = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	if dF == dG {
		goto bP
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h8
	ke = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	G = b + 104
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if bP < 0 {
		goto bT
	}
	dH = 21
bU:
	switch dH {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto bV
	case 14:
		goto bW
	case 17, 19:
		goto bX
	case 20:
		goto bY
	default:
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dJ == 0 {
		goto bZ
	}
	dK = dJ
	aV = dI
b0:
	Fn1061(m, aV)
	a = m.M
	Fn1061(m, aV+16)
	a = m.M
	dL = dK + -1
	if dL != 0 {
		dK = dL
		aV = aV + 32
		goto b0
	}
bZ:
	if bP == 0 {
		goto l
	}
	aw = dI
x:
	Fn1867(m, aw)
	a = m.M
l:
	aW = O
	be = aF
	bf = bd
	aX = V
	aY = aL
	aZ = aM
	goto F
G:
	switch bO {
	default:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	}
Q:
	Fn1868(m, dD)
	a = m.M
	bO = dE
	goto G
H:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h7 == 0 {
		bO = aU
		goto G
	}
	dD = W
	dE = aU
	goto Q
e:
	aU = 2
	goto H
b:
	F = b + 104
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	if bM < 0 {
		goto b1
	}
	dt = 21
b2:
	switch dt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto b3
	case 14:
		goto b4
	case 17, 19:
		goto b5
	case 20:
		goto b6
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dv == 0 {
		goto b7
	}
	dw = dv
	aT = du
b8:
	Fn1061(m, aT)
	a = m.M
	Fn1061(m, aT+16)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		aT = aT + 32
		goto b8
	}
b7:
	if bM == 0 {
		goto m
	}
	av = du
y:
	Fn1867(m, av)
	a = m.M
m:
	goto P
bD:
	a0 = j + 32
	bT = O
	ft = aF
	d8 = U
	cc = bd
	bU = V
	d9 = aL
	ea = aM
	goto K
z:
	E = b + 104
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if bK < 0 {
		goto b9
	}
	dg = 21
ca:
	switch dg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto cb
	case 14:
		goto cc
	case 17, 19:
		goto cd
	case 20:
		goto ce
	default:
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	di = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if di == 0 {
		goto cf
	}
	dj = di
	aR = dh
cg:
	Fn1061(m, aR)
	a = m.M
	Fn1061(m, aR+16)
	a = m.M
	dk = dj + -1
	if dk != 0 {
		dj = dk
		aR = aR + 32
		goto cg
	}
cf:
	if bK == 0 {
		goto n
	}
	au = dh
A:
	Fn1867(m, au)
	a = m.M
n:
	goto N
ch:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if hU != 25705 {
		goto b
	}
	goto z
B:
	D = b + 104
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if bI < 0 {
		goto ci
	}
	c6 = 21
cj:
	switch c6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto ck
	case 14:
		goto cl
	case 17, 19:
		goto cm
	case 20:
		goto cn
	default:
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if c8 == 0 {
		goto co
	}
	c9 = c8
	aQ = c7
cp:
	Fn1061(m, aQ)
	a = m.M
	Fn1061(m, aQ+16)
	a = m.M
	da = c9 + -1
	if da != 0 {
		c9 = da
		aQ = aQ + 32
		goto cp
	}
co:
	if bI == 0 {
		goto o
	}
	at = c7
C:
	Fn1867(m, at)
	a = m.M
o:
	goto O
cq:
	hN = *(*int32)(unsafe.Add(a, uint32(bH)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bH+4))))
	if hN^1970037110|(hO^101) != 0 {
		goto b
	}
	goto B
bL:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hF + -2 {
	case 0:
		goto cr
	default:
		goto b
	case 3:
		goto cs
	}
bK:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hx + -2 {
	case 0:
		goto ct
	default:
		goto e
	case 3:
		goto cu
	}
bJ:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch hw + -2 {
	case 0:
		goto ch
	default:
		goto b
	case 3:
		goto cq
	}
bI:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch hr + -2 {
	case 0:
		goto cv
	default:
	case 3:
		goto cw
	}
R:
	aP = 2
S:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hv != 0 {
		dD = aO
		dE = aP
		goto Q
	}
	bO = aP
	goto G
bH:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if 1 < uint64(fs) {
		goto b
	}
	switch base.I32_wrap_i64(fs) {
	default:
		goto z
	case 1:
		goto B
	}
bG:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	switch hq {
	case 0:
		goto z
	case 1:
		goto B
	default:
		goto b
	}
bE:
	c5 = aN ^ -2147483648
	goto bF
cw:
	ht = *(*int32)(unsafe.Add(a, uint32(aO)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aO+4))))
	if ht^1970037110|(hu^101) != 0 {
		goto R
	}
	aP = 1
	goto S
cv:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if hs != 25705 {
		goto R
	}
	aP = 0
	goto S
cu:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if hA != 118 {
		goto e
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if hB != 97 {
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if hC != 108 {
		goto e
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	if hD != 117 {
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if hE != 101 {
		goto e
	}
	aU = 1
	goto H
ct:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if hy != 105 {
		goto e
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if hz != 100 {
		goto e
	}
	aU = 0
	goto H
cs:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if hI != 118 {
		goto b
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if hJ != 97 {
		goto b
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	if hK != 108 {
		goto b
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	if hL != 117 {
		goto b
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if hM == 101 {
		goto B
	}
	goto b
cr:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if hG != 105 {
		goto b
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if hH != 100 {
		goto b
	}
	goto z
cn:
	dc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if dd == 0 {
		goto cx
	}
	de = dd
	bJ = dc
cy:
	Fn1061(m, bJ)
	a = m.M
	df = de + -1
	if df != 0 {
		de = df
		bJ = bJ + 16
		goto cy
	}
cx:
	hT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hT == 0 {
		goto o
	}
	at = dc
	goto C
cm:
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, db)
	a = m.M
	at = db
	goto C
cl:
	hR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hR == 0 {
		goto o
	}
	hS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = hS
	goto C
ck:
	hP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hP == 0 {
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	at = hQ
	goto C
ci:
	c6 = bI ^ -2147483648
	goto cj
ce:
	dm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if dn == 0 {
		goto cz
	}
	do = dn
	bL = dm
cA:
	Fn1061(m, bL)
	a = m.M
	dp = do + -1
	if dp != 0 {
		do = dp
		bL = bL + 16
		goto cA
	}
cz:
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hZ == 0 {
		goto n
	}
	au = dm
	goto A
cd:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, dl)
	a = m.M
	au = dl
	goto A
cc:
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hX == 0 {
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = hY
	goto A
cb:
	hV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hV == 0 {
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	au = hW
	goto A
b9:
	dg = bK ^ -2147483648
	goto ca
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dA == 0 {
		goto cB
	}
	dB = dA
	bN = dz
cC:
	Fn1061(m, bN)
	a = m.M
	dC = dB + -1
	if dC != 0 {
		dB = dC
		bN = bN + 16
		goto cC
	}
cB:
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h6 == 0 {
		goto m
	}
	av = dz
	goto y
b5:
	dy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn1061(m, dy)
	a = m.M
	av = dy
	goto y
b4:
	h4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h4 == 0 {
		goto m
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = h5
	goto y
b3:
	h2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if h2 == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	av = h3
	goto y
b1:
	dt = bM ^ -2147483648
	goto b2
bY:
	dN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dO == 0 {
		goto cD
	}
	dP = dO
	bQ = dN
cE:
	Fn1061(m, bQ)
	a = m.M
	dQ = dP + -1
	if dQ != 0 {
		dP = dQ
		bQ = bQ + 16
		goto cE
	}
cD:
	id = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if id == 0 {
		goto l
	}
	aw = dN
	goto x
bX:
	dM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1061(m, dM)
	a = m.M
	aw = dM
	goto x
bW:
	ib = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ib == 0 {
		goto l
	}
	ic = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = ic
	goto x
bV:
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if h9 == 0 {
		goto l
	}
	ia = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aw = ia
	goto x
bT:
	dH = bP ^ -2147483648
	goto bU
bS:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dW = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dW
	if dV == dW {
		goto bO
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ik
	kf = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(T))) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	g = b + 88
	H = b + 104
	ax = 0
	il = m.G0
	e = il - 32
	m.G0 = e
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if dX < ax {
		goto cF
	}
	dY = 21
cG:
	switch dY + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	default:
	}
	im = Fn1179(m, H, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = im
cP:
	m.G0 = e + 32
	iv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if iv == 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U + 1
	dZ = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	iw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = dZ
	aA = O
	a5 = iw
	a6 = V
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	Fn1061(m, H)
	a = m.M
	goto cP
D:
	Q = 0
	goto d
cO:
	cb = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if -1 < cb {
		goto cR
	}
	it = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(it)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cb
	iu = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iu
	Q = 1
	goto d
cN:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < bS {
		goto cS
	}
	ir = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ir)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bS)
	is = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = is
	Q = 1
	goto d
cM:
	ca = int64(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if -1 < ca {
		goto cT
	}
	ip = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ip)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	iq = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = iq
	Q = 1
	goto d
cL:
	b9 = int64(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b9 {
		goto cU
	}
	in = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(in)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b9
	io = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = io
	Q = 1
	goto d
cK:
	kj = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kj
	Q = ax
	goto d
cJ:
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ki
	Q = ax
	goto d
cI:
	kh = int64(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kh
	Q = ax
	goto d
cH:
	kg = int64(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kg
	Q = ax
	goto d
cF:
	dY = dX ^ -2147483648
	goto cG
cU:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b9
	goto D
cT:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ca
	goto D
cS:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bS)
	goto D
cR:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cb
	goto D
cQ:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aW = O
	be = 1
	bf = kk
	aX = V
	aY = aL
	aZ = aM
	goto F
bR:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+89)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+91)))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = d2
	be = aF
	bf = bd
	aX = iA | iB<<16
	aY = iC
	aZ = iD
	goto F
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ea
	iL = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU<<8 | eb
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	km = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kp
	ae = b + 48
	bV = 0
	iM = m.G0
	a1 = iM - 16
	m.G0 = a1
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if ed == bV {
		a4 = bV
		goto T
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ee = int32(uint32(a2-ay) >> 5)
	iO = base.B2i32(a2 == ay)
	if a2 == ay {
		goto cV
	}
	ef = ee
	a3 = ay
cW:
	Fn1061(m, a3)
	a = m.M
	Fn1061(m, a3+16)
	a = m.M
	eg = ef + -1
	if eg != 0 {
		ef = eg
		a3 = a3 + 32
		goto cW
	}
cV:
	if iN == 0 {
		goto cX
	}
	Fn1867(m, ed)
	a = m.M
cX:
	if a2 == ay {
		a4 = bV
		goto T
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eh
	iP = Fn1184(m, eh+ee, a1+12, 1106512)
	a = m.M
	a4 = iP
T:
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if iQ == -1 {
		goto cY
	}
	Fn1061(m, ae)
	a = m.M
cY:
	m.G0 = a1 + 16
	if a4 == 0 {
		goto a
	}
	iR = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(iR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	Fn1077(m, b+8)
	a = m.M
	goto a
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ez == 0 {
		goto cZ
	}
	eA = ez
	bY = ey
c0:
	Fn1061(m, bY)
	a = m.M
	eB = eA + -1
	if eB != 0 {
		eA = eB
		bY = bY + 16
		goto c0
	}
cZ:
	i1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i1 == 0 {
		goto h
	}
	aB = ey
	goto r
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, ex)
	a = m.M
	aB = ex
	goto r
aG:
	iZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iZ == 0 {
		goto h
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = i0
	goto r
aF:
	iX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iX == 0 {
		goto h
	}
	iY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = iY
	goto r
aD:
	es = bX ^ -2147483648
	goto aE
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eJ == 0 {
		goto c1
	}
	eK = eJ
	b0 = eI
c2:
	Fn1061(m, b0)
	a = m.M
	eL = eK + -1
	if eL != 0 {
		eK = eL
		b0 = b0 + 16
		goto c2
	}
c1:
	i6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i6 == 0 {
		goto i
	}
	aC = eI
	goto s
aP:
	eH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn1061(m, eH)
	a = m.M
	aC = eH
	goto s
aO:
	i4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i4 == 0 {
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aC = i5
	goto s
aN:
	i2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if i2 == 0 {
		goto i
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aC = i3
	goto s
aL:
	eC = bZ ^ -2147483648
	goto aM
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eU == 0 {
		goto c3
	}
	eV = eU
	b2 = eT
c4:
	Fn1061(m, b2)
	a = m.M
	eW = eV + -1
	if eW != 0 {
		eV = eW
		b2 = b2 + 16
		goto c4
	}
c3:
	jc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if jc == 0 {
		goto j
	}
	aD = eT
	goto t
aX:
	eS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, eS)
	a = m.M
	aD = eS
	goto t
aW:
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ja == 0 {
		goto j
	}
	jb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aD = jb
	goto t
aV:
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i8 == 0 {
		goto j
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aD = i9
	goto t
aT:
	eN = b1 ^ -2147483648
	goto aU
ay:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e5 == 0 {
		goto c5
	}
	e6 = e5
	b4 = e4
c6:
	Fn1061(m, b4)
	a = m.M
	e7 = e6 + -1
	if e7 != 0 {
		e6 = e7
		b4 = b4 + 16
		goto c6
	}
c5:
	ji = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ji == 0 {
		goto g
	}
	aE = e4
	goto q
ax:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, e3)
	a = m.M
	aE = e3
	goto q
aw:
	jg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jg == 0 {
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = jh
	goto q
av:
	je = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if je == 0 {
		goto g
	}
	jf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = jf
	goto q
at:
	eY = b3 ^ -2147483648
	goto au
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bw, dQ, dR, dS, dT, bx, dU, dV, dW, dX, dY, au, dZ, d0, d1, av int64
	var d2, d3, by, d4, d5, bz, d6, aw, bA, d7, d8, d9, ea, eb int64
	var ec, b, ed, ee, ef, ax, bB, eg, eh, F, ei, bC, ej, ek, K, bD int32
	var el, ay, em, v, bE, en, bF, bG, az, eo, ep, eq, er, es, et, j int32
	var ab, aA, bH, eu, ev, aB, bI, aC, ew, ex, aD, bJ, aE, ey, ac, ez int32
	var eA, eB, eC, eD, eE, eF, eG, bK, L, eH, eI, N, bL, eJ, aF, eK int32
	var w, bM, eL, bN, bO, aG, eM, eN, eO, eP, eQ, eR, k, ad, aH, bP int32
	var eS, eT, aI, bQ, aJ, eU, eV, aK, bR, aL, eW, ae, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, bS, O, e5, e6, P, bT, e7, aM, e8, x, bU, e9 int32
	var bV, bW, aN, fa, fb, fc, fd, fe, ff, l, af, aO, bX, fg, fh, aP int32
	var bY, aQ, fi, fj, aR, bZ, aS, fk, ag, fl, fm, fn, fo, fp, fq, fr int32
	var fs, b0, Q, ft, fu, R, b1, fv, aT, fw, y, b2, fx, b3, b4, aU int32
	var fy, fz, fA, fB, fC, fD, fE, fF, G, b5, fG, aV, fH, z, b6, fI int32
	var b7, b8, aW, fJ, fK, fL, fM, fN, aX, b9, fO, fP, fQ, t, ca, ah int32
	var cb, aY, fR, cc, fS, fT, S, cd, fU, aZ, fV, A, ce, fW, cf, cg int32
	var a0, fX, fY, fZ, f0, f1, T, f2, f3, c, f4, f5, f6, ch, ci, a1 int32
	var f7, f8, a2, f9, ga, gb, cj, ck, cl, cm, a3, cn, gc, gd, co, ge int32
	var gf, e, gg, gh, gi, cp, gj, gk, gl, gm, ai, cq, cr, gn, a4, gp int32
	var cs, ct, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cu, gB, f int32
	var gC, n, a5, cv, cw, cx, cy, aj, cz, gD, gE, gF, gG, cA, cB, cC int32
	var cD, a6, cE, gH, U, gI, gJ, gK, gL, gM, cF, gN, gO, cG, gP, gQ int32
	var V, cH, gR, a7, gS, B, cI, gT, cJ, cK, a8, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, d, g2, g3, H, cL, g4, a9, g5, C, cM, g6, cN, cO int32
	var ba, g7, g8, g9, ha, hb, bb, cP, s, cQ, cR, cS, bc, bd, ak, be int32
	var al, bf, hc, o, hd, he, hf, hg, hh, am, cT, cU, hi, bg, hj, hk int32
	var hl, hm, hn, ho, hp, D, hq, hr, cV, p, bh, cW, cX, cY, cZ, an int32
	var c0, hs, ht, hu, hv, c1, c2, c3, c4, bi, c5, hw, W, hx, hy, bj int32
	var hz, ao, hA, E, bk, c6, hB, c7, bl, hC, hD, hE, hF, hG, X, hH int32
	var hI, c8, hJ, hK, u, hL, hM, hN, hO, hP, c9, da, hQ, hR, I, hS int32
	var hT, hU, bm, db, dc, h, dd, bn, de, df, dg, dh, ap, di, hV, hW int32
	var hX, hY, dj, dk, dl, dm, bo, dn, hZ, Y, q, bp, do, dp, dq, dr int32
	var aq, ds, h0, h1, h2, h3, dt, du, dv, dw, bq, dx, h4, Z, dy, h5 int32
	var br, bs, h6, dz, h7, h8, i, h9, ia, ib, dA, ic, id, ie, ig, ar int32
	var dB, dC, ih, bt, ii, ij, ik, il, im, in, io, g, r, bu, dD, dE int32
	var dF, dG, as, dH, ip, iq, ir, is, dI, dJ, dK, dL, bv, dM, it, aa int32
	var iu, iv, iw, ix, dN, iy, iz, at, iA, iB, iC, iD, dO, dP, iE, iF int32
	var J, iG int32
	bw = 0
	ec = m.G0
	b = ec - 96
	m.G0 = b
	Fn1147(m, b+80, l1)
	a = m.M
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ed != 1 {
		goto aa
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bC = ee
ab:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
b:
	m.G0 = b + 96
	return
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24
	dP = b + 16
	iE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto ad
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto b
a:
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	if iz != -1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if iC == 0 {
		goto ae
	}
	dO = at
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dO
	goto b
I:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	dz = 1
	h7 = h6 + dz
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(h7)
	h8 = m.G0
	i = h8 - 32
	m.G0 = i
	Fn1147(m, i+12, l1)
	a = m.M
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if h9 != dz {
		goto ag
	}
	ia = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g = ia
d:
	m.G0 = i + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	if br == -1 {
		goto ah
	}
	if g != 0 {
		goto ai
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	goto a
q:
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dc == 0 {
		goto aj
	}
	h = db
	dd = dc
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if bn < 0 {
		goto al
	}
	de = 21
am:
	switch de {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto an
	case 14:
		goto ao
	case 17, 19:
		goto ap
	case 20:
		goto aq
	default:
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg == 0 {
		goto ar
	}
	dh = dg
	ap = df
as:
	Fn1061(m, ap)
	a = m.M
	Fn1061(m, ap+16)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		ap = ap + 32
		goto as
	}
ar:
	if bn == 0 {
		goto f
	}
	Y = df
l:
	Fn1867(m, Y)
	a = m.M
f:
	q = h + 16
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if bp < 0 {
		goto at
	}
	do = 21
au:
	switch do {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto av
	case 14:
		goto aw
	case 17, 19:
		goto ax
	case 20:
		goto ay
	default:
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dq == 0 {
		goto az
	}
	dr = dq
	aq = dp
aA:
	Fn1061(m, aq)
	a = m.M
	Fn1061(m, aq+16)
	a = m.M
	ds = dr + -1
	if ds != 0 {
		dr = ds
		aq = aq + 32
		goto aA
	}
az:
	if bp == 0 {
		goto g
	}
	Z = dp
m:
	Fn1867(m, Z)
	a = m.M
g:
	dy = dd + -1
	if dy != 0 {
		h = h + 32
		dd = dy
		goto ak
	}
aj:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h5 != 0 {
		Fn1868(m, db)
		a = m.M
	}
	br = -1
	bA = aw
	bs = bm
	goto I
aB:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483630
	goto c
aD:
	Fn1244(m, b+16, l1, 1)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bz == -1 {
		goto aB
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	hT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bz)<<2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24
	da = b + 16
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto aF
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if uint32((ax+-48)&255) < 10 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10
	c8 = b + 16
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto aG
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cG = gO + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(cG)
	if cG&255 == 0 {
		goto ac
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(gQ)
	if gP != 1 {
		goto r
	}
	V = l1 + 12
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if cH == -1 {
		goto r
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a7 != cH {
		goto K
	}
	gS = m.G0
	B = gS - 16
	m.G0 = B
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	gT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cJ = cI << 1
	cK = 8
	if uint32(cK) < uint32(cJ) {
		goto aI
	}
	a8 = cK
aJ:
	Fn28(m, B+4, cI, gT, a8)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gU != 1 {
		goto aK
	}
	gV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, gV, gW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cc = fR + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(cc)
	if cc&255 == 0 {
		goto aE
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fT)
	if fS != 1 {
		goto s
	}
	S = l1 + 12
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if cd == -1 {
		goto s
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aZ != cd {
		goto L
	}
	fV = m.G0
	A = fV - 16
	m.G0 = A
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	fW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cf = ce << 1
	cg = 8
	if uint32(cg) < uint32(cf) {
		goto aM
	}
	a0 = cg
aN:
	Fn28(m, A+4, ce, fW, a0)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fX != 1 {
		goto aO
	}
	fY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn27(m, fY, fZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b9 != 1 {
		goto aQ
	}
	ca = 0
	if t < ca {
		cb = ca
		goto M
	}
	if t != 0 {
		goto aR
	}
	aY = 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483636
	goto a
aS:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	fQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bx)<<2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	goto c
aT:
	fP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(fP)
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
	goto c
aU:
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(fO)
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
	goto c
aV:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fF)
	G = l1 + 12
	if fE != 1 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b5 == -1 {
		goto t
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aV != b5 {
		goto O
	}
	fH = m.G0
	z = fH - 16
	m.G0 = z
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	fI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b7 = b6 << 1
	b8 = 8
	if uint32(b8) < uint32(b7) {
		goto aW
	}
	aW = b8
aX:
	Fn28(m, z+4, b6, fI, aW)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fJ != 1 {
		goto aY
	}
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn27(m, fK, fL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fu)
	if ft != 1 {
		goto u
	}
	R = l1 + 12
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b1 == -1 {
		goto u
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aT != b1 {
		goto P
	}
	fw = m.G0
	y = fw - 16
	m.G0 = y
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	fx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b3 = b2 << 1
	b4 = 8
	if uint32(b4) < uint32(b3) {
		goto a0
	}
	aU = b4
a1:
	Fn28(m, y+4, b2, fx, aU)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fy != 1 {
		goto a2
	}
	fz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, fz, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(e6)
	if e5 != 1 {
		goto v
	}
	P = l1 + 12
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if bT == -1 {
		goto v
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aM != bT {
		goto Q
	}
	e8 = m.G0
	x = e8 - 16
	m.G0 = x
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bV = bU << 1
	bW = 8
	if uint32(bW) < uint32(bV) {
		goto a4
	}
	aN = bW
a5:
	Fn28(m, x+4, bU, e9, aN)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if fa != 1 {
		goto a6
	}
	fb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, fb, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(eI)
	if eH != 1 {
		goto w
	}
	N = l1 + 12
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if bL == -1 {
		goto w
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aF != bL {
		goto R
	}
	eK = m.G0
	w = eK - 16
	m.G0 = w
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	eL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bN = bM << 1
	bO = 8
	if uint32(bO) < uint32(bN) {
		goto a8
	}
	aG = bO
a9:
	Fn28(m, w+4, bM, eL, aG)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if eM != 1 {
		goto ba
	}
	eN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ek)
	if ej != 1 {
		goto x
	}
	K = l1 + 12
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if bD == -1 {
		goto x
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ay != bD {
		goto S
	}
	em = m.G0
	v = em - 16
	m.G0 = v
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	en = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bF = bE << 1
	bG = 8
	if uint32(bG) < uint32(bF) {
		goto bc
	}
	az = bG
bd:
	Fn28(m, v+4, bE, en, az)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eo != 1 {
		goto be
	}
	ep = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, ep, eq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ef != 1 {
		goto bf
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	switch ax + -91 {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto J
	case 11:
		goto a3
	case 19:
		goto bb
	case 25:
		goto a7
	case 32:
		goto aH
	default:
	}
	switch ax + -34 {
	case 0:
		goto aV
	default:
		goto J
	case 11:
		goto aZ
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	bB = b + 16
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto bg
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bC = F
	goto ab
bg:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = eh
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eg
	ei = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ei
	dQ = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(F))) = dQ
	goto bh
x:
	et = m.G0
	j = et - 32
	m.G0 = j
	ab = l1 + 12
	aA = 1103532
	bH = 3
bi:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ev)
	if eu != 1 {
		goto bj
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bI == -1 {
		ac = aB
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aC != bI {
		goto bk
	}
	Fn32(m, ab)
	a = m.M
bk:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ew+aC))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aC + 1
	ac = aB
y:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if ac&255 == ez {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 9
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eC = Fn1544(m, j+8, eA, eB)
	a = m.M
	L = eC
z:
	m.G0 = j + 32
	if L == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto b
S:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(es+ay))) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ay + 1
	goto x
bc:
	az = bF
	goto bd
be:
	er = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = er
	m.G0 = v + 16
	goto S
bm:
	L = 0
	goto z
bl:
	bK = bH + -1
	if bK != 0 {
		aA = aA + 1
		bH = bK
		goto bi
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 5
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eG = Fn1544(m, j+8, eE, eF)
	a = m.M
	L = eG
	goto z
bo:
	dR = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dR
	eD = Fn1550(m, j+8)
	a = m.M
	L = eD
	goto z
bj:
	Fn1053(m, j+24, l1+24)
	a = m.M
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	switch ex + -254 {
	case 0:
		goto bn
	case 1:
	default:
		goto bo
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bJ == -1 {
		ac = aD
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aE != bJ {
		goto bp
	}
	Fn32(m, ab)
	a = m.M
bp:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ey+aE))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aE + 1
	ac = aD
	goto y
w:
	eR = m.G0
	k = eR - 32
	m.G0 = k
	ad = l1 + 12
	aH = 1103535
	bP = 3
bq:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(eT)
	if eS != 1 {
		goto br
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ == -1 {
		ae = aI
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aJ != bQ {
		goto bs
	}
	Fn32(m, ad)
	a = m.M
bs:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(eU+aJ))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aJ + 1
	ae = aI
A:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if ae&255 == eX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 9
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e0 = Fn1544(m, k+8, eY, eZ)
	a = m.M
	O = e0
B:
	m.G0 = k + 32
	if O == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	goto b
R:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(eQ+aF))) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aF + 1
	goto w
a8:
	aG = bN
	goto a9
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = eP
	m.G0 = w + 16
	goto R
bu:
	O = 0
	goto B
bt:
	bS = bP + -1
	if bS != 0 {
		aH = aH + 1
		bP = bS
		goto bq
	}
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 5
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e4 = Fn1544(m, k+8, e2, e3)
	a = m.M
	O = e4
	goto B
bw:
	dS = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dS
	e1 = Fn1550(m, k+8)
	a = m.M
	O = e1
	goto B
br:
	Fn1053(m, k+24, l1+24)
	a = m.M
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	switch eV + -254 {
	case 0:
		goto bv
	case 1:
	default:
		goto bw
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+25)))
	bR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bR == -1 {
		ae = aK
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aL != bR {
		goto bx
	}
	Fn32(m, ad)
	a = m.M
bx:
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(eW+aL))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL + 1
	ae = aK
	goto A
v:
	ff = m.G0
	l = ff - 32
	m.G0 = l
	af = l1 + 12
	aO = 1103538
	bX = 4
by:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fh)
	if fg != 1 {
		goto bz
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == -1 {
		ag = aP
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aQ != bY {
		goto bA
	}
	Fn32(m, af)
	a = m.M
bA:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fi+aQ))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ + 1
	ag = aP
C:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ag&255 == fl {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 9
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fo = Fn1544(m, l+8, fm, fn)
	a = m.M
	Q = fo
D:
	m.G0 = l + 32
	if Q == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	goto b
Q:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fe+aM))) = uint8(e7)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aM + 1
	goto v
a4:
	aN = bV
	goto a5
a6:
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aN
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fd
	m.G0 = x + 16
	goto Q
bC:
	Q = 0
	goto D
bB:
	b0 = bX + -1
	if b0 != 0 {
		aO = aO + 1
		bX = b0
		goto by
	}
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fs = Fn1544(m, l+8, fq, fr)
	a = m.M
	Q = fs
	goto D
bE:
	dT = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dT
	fp = Fn1550(m, l+8)
	a = m.M
	Q = fp
	goto D
bz:
	Fn1053(m, l+24, l1+24)
	a = m.M
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	switch fj + -254 {
	case 0:
		goto bD
	case 1:
	default:
		goto bE
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+25)))
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == -1 {
		ag = aR
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aS != bZ {
		goto bF
	}
	Fn32(m, af)
	a = m.M
bF:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fk+aS))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aS + 1
	ag = aR
	goto C
u:
	Fn1244(m, b+16, l1, 0)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bx != -1 {
		goto aS
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
P:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fC+aT))) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT + 1
	goto u
a0:
	aU = b3
	goto a1
a2:
	fB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = fB
	m.G0 = y + 16
	goto P
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	Fn1248(m, b+16, G, l1)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b9 != 2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aX
	goto b
O:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fN+aV))) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV + 1
	goto t
aW:
	aW = b7
	goto aX
aY:
	fM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fM
	m.G0 = z + 16
	goto O
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483635
	goto a
bG:
	if t == 0 {
		aY = ah
		goto N
	}
	base.MemoryCopy(m, ah, aX, t)
	aY = ah
	goto N
M:
	Fn27(m, cb, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ah = Fn1864(m, t)
	a = m.M
	if ah != 0 {
		goto bG
	}
	cb = 1
	goto M
s:
	T = b + 16
	f2 = 1
	f3 = m.G0
	c = f3 - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 34359738368
	Fn1146(m, c+32, c+12)
	a = m.M
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if f4 != 0 {
		goto bH
	}
bI:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if f5 != 1 {
		goto bJ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn1250(m, c+32, f6)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ci == -1 {
		cj = ch
		goto bK
	}
	dV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a1 != f7 {
		goto bL
	}
	Fn632(m, c+20)
	a = m.M
bL:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = f8 + a1<<4
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a1 + 1
	Fn1146(m, c+32, c+12)
	a = m.M
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if f9 == 0 {
		goto bI
	}
bH:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cj = ga
bK:
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cl == 0 {
		goto bM
	}
	cm = cl
	a3 = ck
bN:
	Fn1061(m, a3)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		a3 = a3 + 16
		goto bN
	}
bM:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gc == 0 {
		goto T
	}
	Fn1867(m, ck)
	a = m.M
T:
	m.G0 = c + 48
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	co = 1
	ge = gd + co
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(ge)
	gf = m.G0
	e = gf - 32
	m.G0 = e
	Fn1147(m, e+4, l1)
	a = m.M
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gg != co {
		goto bO
	}
	gh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = gh
e:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	gC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gC == -1 {
		goto bP
	}
	if f != 0 {
		goto bQ
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	goto a
L:
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(f1+aZ))) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aZ + 1
	goto s
aM:
	a0 = cf
	goto aN
aO:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = a0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f0
	m.G0 = A + 16
	goto L
bJ:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = gb
	dW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(T))) = -2147483628
	goto T
bO:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if gi != 1 {
		goto bR
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if cp == 93 {
		goto bS
	}
	if cp == 44 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 22
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gl = Fn1544(m, e+20, gj, gk)
	a = m.M
	f = gl
	goto e
U:
	gB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn1062(m, ct, gB)
	a = m.M
	f = cu
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 22
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gA = Fn1544(m, e+20, gy, gz)
	a = m.M
	cu = gA
	goto U
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 2
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gx = Fn1544(m, e+20, gv, gw)
	a = m.M
	f = gx
	goto e
bT:
	cs = 12
	Fn1056(m, l1+cs)
	a = m.M
	Fn1147(m, e+cs, l1)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ct == 1 {
		goto E
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if gq != 1 {
		goto E
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if gr&255 != 93 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 21
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gu = Fn1544(m, e+20, gs, gt)
	a = m.M
	cu = gu
	goto U
bS:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ai)
	if gm != 1 {
		f = ai
		goto e
	}
	cq = l1 + 12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr == -1 {
		f = ai
		goto e
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a4 != cr {
		goto bU
	}
	Fn32(m, cq)
	a = m.M
bU:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gp+a4))) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a4 + 1
	f = ai
	goto e
bP:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	if f == 0 {
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	switch gJ {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
	}
F:
	Fn1868(m, f)
	a = m.M
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	n = b + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a5 < 0 {
		goto bX
	}
	cv = 21
bY:
	switch cv {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto bZ
	case 14:
		goto b0
	case 17, 19:
		goto b1
	case 20:
		goto b2
	default:
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cx == 0 {
		goto b3
	}
	cy = cx
	aj = cw
b4:
	Fn1061(m, aj)
	a = m.M
	Fn1061(m, aj+16)
	a = m.M
	cz = cy + -1
	if cz != 0 {
		cy = cz
		aj = aj + 32
		goto b4
	}
b3:
	if a5 == 0 {
		goto h
	}
	U = cw
n:
	Fn1867(m, U)
	a = m.M
h:
	goto a
b2:
	cB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cC == 0 {
		goto b5
	}
	cD = cC
	a6 = cB
b6:
	Fn1061(m, a6)
	a = m.M
	cE = cD + -1
	if cE != 0 {
		cD = cE
		a6 = a6 + 16
		goto b6
	}
b5:
	gH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gH == 0 {
		goto h
	}
	U = cB
	goto n
b1:
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1061(m, cA)
	a = m.M
	U = cA
	goto n
b0:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gF == 0 {
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = gG
	goto n
bZ:
	gD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gD == 0 {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = gE
	goto n
bX:
	cv = a5 ^ -2147483648
	goto bY
bW:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if gM != 3 {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	m.T0[gN].(func(*base.Module, int32))(m, cF)
	a = m.M
	goto F
bV:
	gK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gK == 0 {
		goto F
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1868(m, gL)
	a = m.M
	Fn1868(m, f)
	a = m.M
	goto a
r:
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 34359738368
	Fn1148(m, b+16, b+44)
	a = m.M
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if g0 != 0 {
		by = bw
		goto V
	}
	au = bw
b7:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g1 != 1 {
		goto b8
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(g3)
	H = d + 12
	if g2 != 1 {
		goto G
	}
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL == -1 {
		goto G
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a9 != cL {
		goto W
	}
	g5 = m.G0
	C = g5 - 16
	m.G0 = C
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cN = cM << 1
	cO = 8
	if uint32(cO) < uint32(cN) {
		goto b9
	}
	ba = cO
ca:
	Fn28(m, C+4, cM, g6, ba)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g7 != 1 {
		goto cb
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, g8, g9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(gY+a7))) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7 + 1
	goto r
aI:
	a8 = cJ
	goto aJ
aK:
	gX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = a8
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gX
	m.G0 = B + 16
	goto K
V:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = by
	bm = hI
	goto q
cc:
	by = av
	goto V
cd:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	av = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj != hz {
		goto X
	}
	ao = b + 52
	hA = m.G0
	E = hA - 16
	m.G0 = E
	bk = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	hB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = c6 << 1
	if uint32(bk) < uint32(c7) {
		goto ce
	}
	bl = bk
cf:
	Fn433(m, E+bk, c6, hB, bl, 8, 32)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hC != 1 {
		goto cg
	}
	hD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn27(m, hD, hE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+60)))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = hy
	bA = dZ
	bs = hx
	goto I
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	Fn1248(m, b+16, H, d)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cP == 2 {
		goto ch
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cP != 1 {
		goto ci
	}
	cQ = 0
	if s < cQ {
		bd = cQ
		goto Y
	}
	cR = -2147483636
	if s != 0 {
		goto cj
	}
	cS = 0
	ak = cS
	be = cS
	al = cR
	bf = 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	hc = m.G0
	o = hc - 32
	m.G0 = o
	Fn1147(m, o+12, d)
	a = m.M
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if hd != 1 {
		goto ck
	}
	he = *(*int32)(unsafe.Add(a, uint32(o)+16))
	D = he
i:
	m.G0 = o + 32
	if D != 0 {
		cV = D
		goto cl
	}
	Fn1250(m, b+16, d)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hq != -1 {
		goto cd
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = hr
cl:
	p = b + 80
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if bh < 0 {
		goto cm
	}
	cW = 21
cn:
	switch cW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto co
	case 14:
		goto cp
	case 17, 19:
		goto cq
	case 20:
		goto cr
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cY == 0 {
		goto cs
	}
	cZ = cY
	an = cX
ct:
	Fn1061(m, an)
	a = m.M
	Fn1061(m, an+16)
	a = m.M
	c0 = cZ + -1
	if c0 != 0 {
		cZ = c0
		an = an + 32
		goto ct
	}
cs:
	if bh == 0 {
		goto j
	}
	W = cX
o:
	Fn1867(m, W)
	a = m.M
j:
	aw = au
	bm = cV
	goto q
W:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(hb+a9))) = uint8(g4)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a9 + 1
	goto G
b9:
	ba = cN
	goto ca
cb:
	ha = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ha
	m.G0 = C + 16
	goto W
ci:
	ak = bb
	be = s
	al = -2147483635
	bf = s
	goto Z
ch:
	aw = au
	bm = bb
	goto q
cu:
	if s == 0 {
		goto cv
	}
	base.MemoryCopy(m, bc, bb, s)
cv:
	ak = s
	be = s
	al = cR
	bf = bc
	goto Z
Y:
	if bd == 0 {
		goto cw
	}
	Fn34(m, bd, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	bc = Fn1865(m, s)
	a = m.M
	if bc != 0 {
		goto cu
	}
	bd = 1
	goto Y
cw:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+13)))
	if hf != 1 {
		goto cx
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+14)))
	if hg != 58 {
		goto cy
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(am)
	if hh != 1 {
		D = am
		goto i
	}
	cT = d + 12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == -1 {
		D = am
		goto i
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bg != cU {
		goto cz
	}
	Fn32(m, cT)
	a = m.M
cz:
	hj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(hj+bg))) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg + 1
	D = am
	goto i
cx:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 3
	hn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hp = Fn1544(m, o+20, hn, ho)
	a = m.M
	D = hp
	goto i
cy:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 6
	hk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hm = Fn1544(m, o+20, hk, hl)
	a = m.M
	D = hm
	goto i
cr:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c3 == 0 {
		goto cA
	}
	c4 = c3
	bi = c2
cB:
	Fn1061(m, bi)
	a = m.M
	c5 = c4 + -1
	if c5 != 0 {
		c4 = c5
		bi = bi + 16
		goto cB
	}
cA:
	hw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hw == 0 {
		goto j
	}
	W = c2
	goto o
cq:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn1061(m, c1)
	a = m.M
	W = c1
	goto o
cp:
	hu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hu == 0 {
		goto j
	}
	hv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = hv
	goto o
co:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hs == 0 {
		goto j
	}
	ht = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = ht
	goto o
cm:
	cW = bh ^ -2147483648
	goto cn
X:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = hG + bj<<5
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(X))) = al
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj + 1
	Fn1148(m, b+16, b+44)
	a = m.M
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if hH == 0 {
		au = av
		goto b7
	}
	goto cc
ce:
	bl = c7
	goto cf
cg:
	hF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bl
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = hF
	m.G0 = E + 16
	goto X
cC:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	hO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if hO == 0 {
		goto cD
	}
	c9 = u
cE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c9
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = hK
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hJ
	hL = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = hL
	d4 = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(u))) = d4
	goto cC
cD:
	hP = Fn1544(m, u, hM, hN)
	a = m.M
	Fn1867(m, u)
	a = m.M
	c9 = hP
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = hQ
	hS = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = hS
	d5 = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(I))) = d5
	goto cF
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if dl == 0 {
		goto cG
	}
	dm = dl
	bo = dk
cH:
	Fn1061(m, bo)
	a = m.M
	dn = dm + -1
	if dn != 0 {
		dm = dn
		bo = bo + 16
		goto cH
	}
cG:
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hZ == 0 {
		goto f
	}
	Y = dk
	goto l
ap:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, dj)
	a = m.M
	Y = dj
	goto l
ao:
	hX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hX == 0 {
		goto f
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = hY
	goto l
an:
	hV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hV == 0 {
		goto f
	}
	hW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = hW
	goto l
al:
	de = bn ^ -2147483648
	goto am
ay:
	du = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dv == 0 {
		goto cI
	}
	dw = dv
	bq = du
cJ:
	Fn1061(m, bq)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		bq = bq + 16
		goto cJ
	}
cI:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if h4 == 0 {
		goto g
	}
	Z = du
	goto m
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn1061(m, dt)
	a = m.M
	Z = dt
	goto m
aw:
	h2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if h2 == 0 {
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Z = h3
	goto m
av:
	h0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if h0 == 0 {
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Z = h1
	goto m
at:
	do = bp ^ -2147483648
	goto au
ag:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if ib != 1 {
		goto cK
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if dA == 125 {
		goto cL
	}
	if dA == 44 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 22
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	id = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ie = Fn1544(m, i+20, ic, id)
	a = m.M
	g = ie
	goto d
cK:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 3
	im = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	in = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	io = Fn1544(m, i+20, im, in)
	a = m.M
	g = io
	goto d
cM:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 21
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	il = Fn1544(m, i+20, ij, ik)
	a = m.M
	g = il
	goto d
cL:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ar)
	if ig != 1 {
		g = ar
		goto d
	}
	dB = l1 + 12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == -1 {
		g = ar
		goto d
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bt != dC {
		goto cN
	}
	Fn32(m, dB)
	a = m.M
cN:
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(ii+bt))) = uint8(ih)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bt + 1
	g = ar
	goto d
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if g == 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(g)))
	switch iu {
	case 0:
		goto cO
	case 1:
		goto cP
	default:
	}
H:
	Fn1868(m, g)
	a = m.M
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	r = b + 16
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if bu < 0 {
		goto cQ
	}
	dD = 21
cR:
	switch dD {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto cS
	case 14:
		goto cT
	case 17, 19:
		goto cU
	case 20:
		goto cV
	default:
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dF == 0 {
		goto cW
	}
	dG = dF
	as = dE
cX:
	Fn1061(m, as)
	a = m.M
	Fn1061(m, as+16)
	a = m.M
	dH = dG + -1
	if dH != 0 {
		dG = dH
		as = as + 32
		goto cX
	}
cW:
	if bu == 0 {
		goto k
	}
	aa = dE
p:
	Fn1867(m, aa)
	a = m.M
k:
	goto a
cV:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dK == 0 {
		goto cY
	}
	dL = dK
	bv = dJ
cZ:
	Fn1061(m, bv)
	a = m.M
	dM = dL + -1
	if dM != 0 {
		dL = dM
		bv = bv + 16
		goto cZ
	}
cY:
	it = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if it == 0 {
		goto k
	}
	aa = dJ
	goto p
cU:
	dI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1061(m, dI)
	a = m.M
	aa = dI
	goto p
cT:
	ir = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ir == 0 {
		goto k
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aa = is
	goto p
cS:
	ip = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ip == 0 {
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aa = iq
	goto p
cQ:
	dD = bu ^ -2147483648
	goto cR
cP:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ix != 3 {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	m.T0[iy].(func(*base.Module, int32))(m, dN)
	a = m.M
	goto H
cO:
	iv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iv == 0 {
		goto H
	}
	iw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1868(m, iw)
	a = m.M
	Fn1868(m, g)
	a = m.M
	goto a
ae:
	iD = Fn1544(m, at, iA, iB)
	a = m.M
	Fn1867(m, at)
	a = m.M
	dO = iD
	goto af
c0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = iF
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = iE
	iG = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = iG
	eb = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(J))) = eb
	goto c0
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, I, b, J, K, L, o, p, h, N, f, O, d, i, q, P int32
	var r, j, Q, R, S, T, U, k, V, W, X, s, t, u, v, c int32
	var l, w, x, y, z, g, A, Y, Z, aa, ab, B, C, D, E, n int32
	var F, ac, e, G, ad int32
	var ae, af int64
	H = l2
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	Fn1146(m, b+32, b+12)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if J != 0 {
		goto d
	}
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if K != 1 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn1250(m, b+32, L)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p == -1 {
		s = o
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != N {
		goto f
	}
	f = b + 20
	O = m.G0
	d = O - 16
	m.G0 = d
	i = 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = q << 1
	if uint32(i) < uint32(r) {
		goto i
	}
	j = i
j:
	Fn433(m, d+i, q, P, j, 8, 16)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto l
	}
	v = u
	c = t
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < 0 {
		goto n
	}
	w = 21
o:
	switch w {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto p
	case 14:
		goto q
	case 17, 19:
		goto r
	case 20:
		goto s
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto t
	}
	z = y
	g = x
u:
	Fn1061(m, g)
	a = m.M
	Fn1061(m, g+16)
	a = m.M
	A = z + -1
	if A != 0 {
		z = A
		g = g + 32
		goto u
	}
t:
	if l == 0 {
		goto a
	}
	e = x
b:
	Fn1867(m, e)
	a = m.M
a:
	G = v + -1
	if G != 0 {
		v = G
		c = c + 16
		goto m
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == 0 {
		goto c
	}
	Fn1868(m, t)
	a = m.M
	goto c
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	af = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto c
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = W
	goto e
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = U + h<<4
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 1
	Fn1146(m, b+32, b+12)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if V == 0 {
		goto g
	}
	goto d
i:
	j = r
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	m.G0 = d + 16
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto v
	}
	E = D
	n = C
w:
	Fn1061(m, n)
	a = m.M
	F = E + -1
	if F != 0 {
		E = F
		n = n + 16
		goto w
	}
v:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto a
	}
	e = C
	goto b
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, B)
	a = m.M
	e = B
	goto b
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = ab
	goto b
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = Z
	goto b
n:
	w = l ^ -2147483648
	goto o
}
func Fn1278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bI, ae, bJ, bK, f6, f7, bL, f8, bM, bN, f9, ga, gb, bO, af int32
	var ag, ah, bP, bQ, bR, bS, bT, ai, aj, gc, gd, ge, ak, al, am, an int32
	var bU, z, gf, bV, ao, ap, aq, bW, bX, gg, gh, bY, p, q, bZ, A int32
	var ar, b0, c, d, B, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, as int32
	var cb, cc, gi, gj, gk, gl, gm, gn, gp, cd, ce, at, au, C, av, gq int32
	var aw, cf, D, cg, ch, gr, E, F, i, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, gs, gt, gu, gv, gw, gx, gy int32
	var cy, cz, ax, ay, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, az, cK int32
	var cL, gz, gA, gB, gC, gD, gE, gF, cM, cN, aA, aB, G, aC, gG, aD int32
	var cO, H, cP, cQ, gH, I, J, j, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, gI, gJ, gK, gL, gM, gN, gO, c7 int32
	var c8, aE, aF, gP, c9, aG, aH, da, K, gQ, db, aI, aJ, aK, dc, dd int32
	var gR, gS, de, r, s, e, L, aL, df, f, N, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, aM, dr, ds, gT, gU, gV, gW, gX, gY, gZ int32
	var dt, du, aN, aO, O, aP, g0, aQ, dv, P, dw, dx, g1, Q, R, k int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var g2, g3, g4, g5, g6, g7, g8, dO, dP, aR, aS, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, aT, d0, d1, g9, ha, hb, hc, hd, he, hf, d2 int32
	var d3, aU, aV, S, aW, hg, d4, aX, T, d5, d6, hh, l, U, V, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int32
	var hi, hj, hk, hl, hm, hn, ho, eo, ep, aY, aZ, a0, eq, hp, er, hq int32
	var es, a1, a2, et, W, hr, eu, a3, a4, a5, ev, ew, hs, ht, ex, t int32
	var u, ey, X, g, a6, Y, ez, h, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a7, eK, eL, hu, hv, hw, hx, hy, hz, hA, eM, eN, a8, Z int32
	var a9, ba, hB, bb, eO, aa, eP, eQ, hC, v, w, n, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, hD, hE, hF, hG int32
	var hH, hI, hJ, e7, e8, bc, bd, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, be, fj, fk, hK, hL, hM, hN, hO, hP, hQ, fl, fm, bf, bg, ab int32
	var bh, hR, bi, fn, ac, fo, fp, hS, x, y, o, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, hT, hU, hV, hW int32
	var hX, hY, hZ, fH, fI, bj, bk, bl, bm, fJ, h0, h1, h2, bn, bo, bp int32
	var fK, fL, fM, fN, fO, bq, fP, h3, fQ, br, bs, fR, bt, h4, bu, h5 int32
	var h6, h7, bv, bw, bx, fS, fT, fU, fV, fW, by, bz, h8, h9, ia, bA int32
	var bB, bC, bD, fX, fY, ib, ic, bE, bF, bG, fZ, f0, f1, f2, f3, bH int32
	var b, f4, f5 int32
	var id, ie int64
	ad = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bI < ad {
		goto r
	}
	ae = 3
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bJ < 0 {
		goto t
	}
	bK = 3
u:
	if ae != bK {
		b = ad
		goto a
	}
	switch ae {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	return base.B2i32(f6 == f7)
a:
	return b
r:
	ae = bI ^ -2147483648
	goto s
t:
	bK = bJ ^ -2147483648
	goto u
E:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = 0
	if bt == bE {
		bH = bE
		goto b
	}
	bF = ib
	bG = ic
	fZ = bt
R:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if f0 != f1 {
		goto S
	}
	f2 = 1
	f3 = fZ + -1
	if f3 != 0 {
		bF = bF + f2
		bG = bG + f2
		fZ = f3
		goto R
	}
	bH = bE
b:
	return base.B2i32(bH == 0)
y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bz != h8 {
		b = 0
		goto a
	}
	if bz != 0 {
		goto T
	}
	return 1
w:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bu != h5 {
		b = 0
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = 0
	if bu == bv {
		by = bv
		goto c
	}
	bw = h6
	bx = h7
	fS = bu
U:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if fT != fU {
		goto V
	}
	fV = 1
	fW = fS + -1
	if fW != 0 {
		bw = bw + fV
		bx = bx + fV
		fS = fW
		goto U
	}
	by = bv
c:
	return base.B2i32(by == 0)
D:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bt == h4 {
		goto Q
	}
	b = 0
	goto a
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W != hr {
		b = 0
		goto a
	}
	eu = 1
	if W == 0 {
		b = eu
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 == 0 {
		b = eu
		goto a
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 != 0 {
		goto W
	}
	ev = a4
X:
	ew = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ex = base.B2i32(a5 != ew)
	t = a3
	u = a5
	ey = base.B2i32(a3 != a4)
	X = a4
	g = hs
	a6 = ev
	Y = ew
	ez = W
	h = ht
Y:
	if ey&1 == 0 {
		goto G
	}
	if Y == 0 {
		goto Z
	}
	Z = Y
	a9 = g
	ba = t
aa:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+314)))
	if uint32(hB) <= uint32(a9) {
		goto ab
	}
	v = Z
	w = a9
	n = ba
ac:
	if n != 0 {
		goto ad
	}
	bc = w + 1
	bd = v
d:
	if a6 != 0 {
		goto ae
	}
	return 1
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K != gQ {
		b = 0
		goto a
	}
	db = 1
	if K == 0 {
		b = db
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		b = db
		goto a
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aK != 0 {
		goto af
	}
	dc = aJ
ag:
	dd = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = base.B2i32(aI != aJ)
	r = aI
	s = aK
	e = gS
	L = aJ
	aL = dc
	df = K
	f = gR
	N = dd
	dg = base.B2i32(aK != dd)
ah:
	if de&1 == 0 {
		goto K
	}
	if L == 0 {
		goto ai
	}
	aO = f
	O = L
	aP = r
aj:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+358)))
	if uint32(g0) <= uint32(aO) {
		goto ak
	}
	Q = O
	R = aO
	k = aP
al:
	if k != 0 {
		goto am
	}
	aR = Q
	aS = R + 1
e:
	if aL != 0 {
		goto an
	}
	return 1
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != gf {
		b = 0
		goto a
	}
	bV = 1
	if z == 0 {
		b = bV
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao == 0 {
		b = bV
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aq != 0 {
		goto ao
	}
	bW = ap
ap:
	bX = 0
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = base.B2i32(ao != ap)
	p = ao
	q = aq
	bZ = z
	A = ap
	ar = bW
	b0 = base.B2i32(aq != bX)
	c = gg
	d = gh
	B = bX
aq:
	if bY&1 == 0 {
		goto O
	}
	if A == 0 {
		goto ar
	}
	au = c
	C = A
	av = p
as:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(C)+182)))
	if uint32(gq) <= uint32(au) {
		goto at
	}
	E = C
	F = au
	i = av
au:
	if i != 0 {
		goto av
	}
	ax = E
	ay = F + 1
f:
	if ar != 0 {
		goto aw
	}
	return 1
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != gc {
		b = 0
		goto a
	}
	if aj != 0 {
		goto ax
	}
	return 1
x:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bL != f8 {
		b = ad
		goto a
	}
	bM = 1
	if bL == bM {
		b = bM
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bN != f9 {
		b = 0
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = bN << 2
	af = 0
	if bO == af {
		ai = af
		goto g
	}
	ag = ga
	ah = gb
	bP = bO
ay:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bQ != bR {
		goto az
	}
	bS = 1
	bT = bP + -1
	if bT != 0 {
		ag = ag + bS
		ah = ah + bS
		bP = bT
		goto ay
	}
	ai = af
g:
	return base.B2i32(ai == 0)
v:
	id = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(id == ie)
az:
	ai = bQ - bR
	goto g
ax:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = aj + -1
	al = gd
	am = ge
aA:
	an = Fn1278(m, al, am)
	a = m.M
	if an == 0 {
		b = an
		goto a
	}
	bU = 16
	if ak != 0 {
		ak = ak + -1
		al = al + bU
		am = am + bU
		goto aA
	}
	b = an
	goto a
ao:
	bW = z
	goto ap
aB:
	return 0
ar:
	b1 = 0
	if c == b1 {
		at = p
		goto h
	}
	b2 = c & 7
	if b2 == 0 {
		ca = c
		as = p
		goto aC
	}
	b3 = c
	b4 = b2
	b5 = p
aD:
	b6 = -1
	b7 = b3 + b6
	b8 = *(*int32)(unsafe.Add(a, uint32(b5)+184))
	b9 = b4 + b6
	if b9 != 0 {
		b3 = b7
		b4 = b9
		b5 = b8
		goto aD
	}
	ca = b7
	as = b8
aC:
	if uint32(c) < 8 {
		at = as
		goto h
	}
	cb = ca
	cc = as
aE:
	gi = *(*int32)(unsafe.Add(a, uint32(cc)+184))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+184))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+184))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+184))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+184))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+184))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+184))
	cd = *(*int32)(unsafe.Add(a, uint32(gp)+184))
	ce = cb + -8
	if ce != 0 {
		cb = ce
		cc = cd
		goto aE
	}
	at = cd
h:
	au = b1
	C = at
	av = 0
	goto as
at:
	aw = C
	cf = av
aF:
	D = *(*int32)(unsafe.Add(a, uint32(aw)+176))
	if D == 0 {
		goto P
	}
	cg = cf + 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+180)))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(D)+182)))
	if uint32(gr) <= uint32(ch) {
		aw = D
		cf = cg
		goto aF
	}
	E = D
	F = ch
	i = cg
	goto au
av:
	ci = E + F<<2 + 188
	cj = i & 7
	if cj != 0 {
		goto aG
	}
	cs = i
	ct = ci
	cu = A
aH:
	cv = 0
	if uint32(i) < 8 {
		ax = cu
		ay = cv
		goto f
	}
	cw = cs
	cx = ct
aI:
	gs = *(*int32)(unsafe.Add(a, uint32(cx)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+184))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+184))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+184))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+184))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+184))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+184))
	cy = *(*int32)(unsafe.Add(a, uint32(gy)+184))
	cz = cw + -8
	if cz != 0 {
		cw = cz
		cx = cy + 184
		goto aI
	}
	ax = cy
	ay = cv
	goto f
aG:
	ck = i
	cl = ci
	cm = cj
aJ:
	cn = -1
	co = ck + cn
	cp = *(*int32)(unsafe.Add(a, uint32(cl)))
	cq = cp + 184
	cr = cm + cn
	if cr != 0 {
		ck = co
		cl = cq
		cm = cr
		goto aJ
	}
	cs = co
	ct = cq
	cu = cp
	goto aH
aw:
	if b0&1 == 0 {
		goto M
	}
	if B == 0 {
		goto aK
	}
	aB = d
	G = B
	aC = q
aL:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(G)+182)))
	if uint32(gG) <= uint32(aB) {
		goto aM
	}
	I = aB
	J = G
	j = aC
aN:
	if j != 0 {
		goto aO
	}
	aE = I + 1
	aF = J
i:
	gP = Fn1278(m, E+F<<4, J+I<<4)
	a = m.M
	if gP == 0 {
		goto aB
	}
	c9 = -1
	aG = 0
	aH = 1
	da = bZ + c9
	if da == aG {
		b = aH
		goto a
	}
	bY = aH
	p = aG
	q = aG
	bZ = da
	A = ax
	ar = ar + c9
	b0 = aH
	c = ay
	d = aE
	B = aF
	goto aq
aK:
	cA = 0
	if d == cA {
		aA = q
		goto j
	}
	cB = d & 7
	if cB == 0 {
		cJ = d
		az = q
		goto aP
	}
	cC = d
	cD = q
	cE = cB
aQ:
	cF = -1
	cG = cC + cF
	cH = *(*int32)(unsafe.Add(a, uint32(cD)+184))
	cI = cE + cF
	if cI != 0 {
		cC = cG
		cD = cH
		cE = cI
		goto aQ
	}
	cJ = cG
	az = cH
aP:
	if uint32(d) < 8 {
		aA = az
		goto j
	}
	cK = cJ
	cL = az
aR:
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+184))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+184))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+184))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+184))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+184))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+184))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+184))
	cM = *(*int32)(unsafe.Add(a, uint32(gF)+184))
	cN = cK + -8
	if cN != 0 {
		cK = cN
		cL = cM
		goto aR
	}
	aA = cM
j:
	aB = cA
	G = aA
	aC = 0
	goto aL
aM:
	aD = G
	cO = aC
aS:
	H = *(*int32)(unsafe.Add(a, uint32(aD)+176))
	if H == 0 {
		goto N
	}
	cP = cO + 1
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+180)))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(H)+182)))
	if uint32(gH) <= uint32(cQ) {
		aD = H
		cO = cP
		goto aS
	}
	I = cQ
	J = H
	j = cP
	goto aN
aO:
	cR = J + I<<2 + 188
	cS = j & 7
	if cS != 0 {
		goto aT
	}
	c1 = j
	c2 = cR
	c3 = B
aU:
	c4 = 0
	if uint32(j) < 8 {
		aE = c4
		aF = c3
		goto i
	}
	c5 = c1
	c6 = c2
aV:
	gI = *(*int32)(unsafe.Add(a, uint32(c6)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+184))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+184))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+184))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+184))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+184))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+184))
	c7 = *(*int32)(unsafe.Add(a, uint32(gO)+184))
	c8 = c5 + -8
	if c8 != 0 {
		c5 = c8
		c6 = c7 + 184
		goto aV
	}
	aE = c4
	aF = c7
	goto i
aT:
	cT = j
	cU = cS
	cV = cR
aW:
	cW = -1
	cX = cT + cW
	cY = *(*int32)(unsafe.Add(a, uint32(cV)))
	cZ = cY + 184
	c0 = cU + cW
	if c0 != 0 {
		cT = cX
		cU = c0
		cV = cZ
		goto aW
	}
	c1 = cX
	c2 = cZ
	c3 = cY
	goto aU
af:
	dc = K
	goto ag
ai:
	dh = 0
	if f == dh {
		aN = r
		goto k
	}
	di = f & 7
	if di == 0 {
		dq = f
		aM = r
		goto aX
	}
	dj = f
	dk = di
	dl = r
aY:
	dm = -1
	dn = dj + dm
	do = *(*int32)(unsafe.Add(a, uint32(dl)+360))
	dp = dk + dm
	if dp != 0 {
		dj = dn
		dk = dp
		dl = do
		goto aY
	}
	dq = dn
	aM = do
aX:
	if uint32(f) < 8 {
		aN = aM
		goto k
	}
	dr = dq
	ds = aM
aZ:
	gT = *(*int32)(unsafe.Add(a, uint32(ds)+360))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+360))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+360))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+360))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+360))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+360))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+360))
	dt = *(*int32)(unsafe.Add(a, uint32(gZ)+360))
	du = dr + -8
	if du != 0 {
		dr = du
		ds = dt
		goto aZ
	}
	aN = dt
k:
	aO = dh
	O = aN
	aP = 0
	goto aj
ak:
	aQ = O
	dv = aP
a0:
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+352))
	if P == 0 {
		goto L
	}
	dw = dv + 1
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+356)))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+358)))
	if uint32(g1) <= uint32(dx) {
		aQ = P
		dv = dw
		goto a0
	}
	Q = P
	R = dx
	k = dw
	goto al
am:
	dy = Q + R<<2 + 364
	dz = k & 7
	if dz != 0 {
		goto a1
	}
	dI = k
	dJ = dy
	dK = L
a2:
	dL = 0
	if uint32(k) < 8 {
		aR = dK
		aS = dL
		goto e
	}
	dM = dI
	dN = dJ
a3:
	g2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+360))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+360))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+360))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+360))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+360))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+360))
	dO = *(*int32)(unsafe.Add(a, uint32(g8)+360))
	dP = dM + -8
	if dP != 0 {
		dM = dP
		dN = dO + 360
		goto a3
	}
	aR = dO
	aS = dL
	goto e
a1:
	dA = k
	dB = dy
	dC = dz
a4:
	dD = -1
	dE = dA + dD
	dF = *(*int32)(unsafe.Add(a, uint32(dB)))
	dG = dF + 360
	dH = dC + dD
	if dH != 0 {
		dA = dE
		dB = dG
		dC = dH
		goto a4
	}
	dI = dE
	dJ = dG
	dK = dF
	goto a2
an:
	if dg&1 == 0 {
		goto I
	}
	if N == 0 {
		goto a5
	}
	aV = s
	S = N
	aW = e
a6:
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(S)+358)))
	if uint32(hg) <= uint32(aW) {
		goto a7
	}
	l = aV
	U = S
	V = aW
a8:
	d7 = Q + R<<4
	if l != 0 {
		goto a9
	}
	aY = V + 1
	aZ = U
l:
	a0 = 0
	eq = U + V<<4
	hp = Fn1278(m, d7, eq)
	a = m.M
	if hp == a0 {
		b = a0
		goto a
	}
	er = 176
	hq = Fn1278(m, d7+er, eq+er)
	a = m.M
	if hq == 0 {
		b = a0
		goto a
	}
	es = -1
	a1 = 0
	a2 = 1
	et = df + es
	if et == a1 {
		b = a2
		goto a
	}
	de = a2
	r = a1
	s = a1
	e = aY
	L = aR
	aL = aL + es
	df = et
	f = aS
	N = aZ
	dg = a2
	goto ah
a5:
	dQ = 0
	if e == dQ {
		aU = s
		goto m
	}
	dR = e & 7
	if dR == 0 {
		dZ = e
		aT = s
		goto ba
	}
	dS = dR
	dT = e
	dU = s
bb:
	dV = -1
	dW = dT + dV
	dX = *(*int32)(unsafe.Add(a, uint32(dU)+360))
	dY = dS + dV
	if dY != 0 {
		dS = dY
		dT = dW
		dU = dX
		goto bb
	}
	dZ = dW
	aT = dX
ba:
	if uint32(e) < 8 {
		aU = aT
		goto m
	}
	d0 = dZ
	d1 = aT
bc:
	g9 = *(*int32)(unsafe.Add(a, uint32(d1)+360))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+360))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+360))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+360))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+360))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+360))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+360))
	d2 = *(*int32)(unsafe.Add(a, uint32(hf)+360))
	d3 = d0 + -8
	if d3 != 0 {
		d0 = d3
		d1 = d2
		goto bc
	}
	aU = d2
m:
	aV = 0
	S = aU
	aW = dQ
	goto a6
a7:
	d4 = aV
	aX = S
bd:
	T = *(*int32)(unsafe.Add(a, uint32(aX)+352))
	if T == 0 {
		goto J
	}
	d5 = d4 + 1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+356)))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(T)+358)))
	if uint32(hh) <= uint32(d6) {
		d4 = d5
		aX = T
		goto bd
	}
	l = d5
	U = T
	V = d6
	goto a8
a9:
	d8 = U + V<<2 + 364
	d9 = l & 7
	if d9 != 0 {
		goto be
	}
	ei = l
	ej = d8
	ek = N
bf:
	el = 0
	if uint32(l) < 8 {
		aY = el
		aZ = ek
		goto l
	}
	em = ei
	en = ej
bg:
	hi = *(*int32)(unsafe.Add(a, uint32(en)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+360))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+360))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+360))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+360))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+360))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+360))
	eo = *(*int32)(unsafe.Add(a, uint32(ho)+360))
	ep = em + -8
	if ep != 0 {
		em = ep
		en = eo + 360
		goto bg
	}
	aY = el
	aZ = eo
	goto l
be:
	ea = l
	eb = d9
	ec = d8
bh:
	ed = -1
	ee = ea + ed
	ef = *(*int32)(unsafe.Add(a, uint32(ec)))
	eg = ef + 360
	eh = eb + ed
	if eh != 0 {
		ea = ee
		eb = eh
		ec = eg
		goto bh
	}
	ei = ee
	ej = eg
	ek = ef
	goto bf
W:
	ev = W
	goto X
Z:
	eA = 0
	if g == eA {
		a8 = t
		goto n
	}
	eB = g & 7
	if eB == 0 {
		eJ = g
		a7 = t
		goto bi
	}
	eC = g
	eD = eB
	eE = t
bj:
	eF = -1
	eG = eC + eF
	eH = *(*int32)(unsafe.Add(a, uint32(eE)+320))
	eI = eD + eF
	if eI != 0 {
		eC = eG
		eD = eI
		eE = eH
		goto bj
	}
	eJ = eG
	a7 = eH
bi:
	if uint32(g) < 8 {
		a8 = a7
		goto n
	}
	eK = eJ
	eL = a7
bk:
	hu = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+320))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+320))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+320))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+320))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+320))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	eM = *(*int32)(unsafe.Add(a, uint32(hA)+320))
	eN = eK + -8
	if eN != 0 {
		eK = eN
		eL = eM
		goto bk
	}
	a8 = eM
n:
	Z = a8
	a9 = eA
	ba = 0
	goto aa
ab:
	bb = Z
	eO = ba
bl:
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+176))
	if aa == 0 {
		goto H
	}
	eP = eO + 1
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+312)))
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+314)))
	if uint32(hC) <= uint32(eQ) {
		bb = aa
		eO = eP
		goto bl
	}
	v = aa
	w = eQ
	n = eP
	goto ac
ad:
	eR = v + w<<2 + 324
	eS = n & 7
	if eS != 0 {
		goto bm
	}
	e1 = n
	e2 = eR
	e3 = Y
bn:
	e4 = 0
	if uint32(n) < 8 {
		bc = e4
		bd = e3
		goto d
	}
	e5 = e1
	e6 = e2
bo:
	hD = *(*int32)(unsafe.Add(a, uint32(e6)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+320))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+320))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+320))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+320))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+320))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+320))
	e7 = *(*int32)(unsafe.Add(a, uint32(hJ)+320))
	e8 = e5 + -8
	if e8 != 0 {
		e5 = e8
		e6 = e7 + 320
		goto bo
	}
	bc = e4
	bd = e7
	goto d
bm:
	eT = n
	eU = eR
	eV = eS
bp:
	eW = -1
	eX = eT + eW
	eY = *(*int32)(unsafe.Add(a, uint32(eU)))
	eZ = eY + 320
	e0 = eV + eW
	if e0 != 0 {
		eT = eX
		eU = eZ
		eV = e0
		goto bp
	}
	e1 = eX
	e2 = eZ
	e3 = eY
	goto bn
ae:
	if ex&1 == 0 {
		goto E
	}
	if X == 0 {
		goto bq
	}
	bg = h
	ab = X
	bh = u
br:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+314)))
	if uint32(hR) <= uint32(bg) {
		goto bs
	}
	x = bg
	y = ab
	o = bh
bt:
	fq = v + w*12
	if o != 0 {
		goto bu
	}
	bj = y
	bk = x + 1
o:
	bl = 0
	f4 = 188
	bm = *(*int32)(unsafe.Add(a, uint32(fq+f4)))
	fJ = y + x*12
	h0 = *(*int32)(unsafe.Add(a, uint32(fJ+f4)))
	if bm != h0 {
		b = bl
		goto a
	}
	f5 = 184
	h1 = *(*int32)(unsafe.Add(a, uint32(fq+f5)))
	h2 = *(*int32)(unsafe.Add(a, uint32(fJ+f5)))
	bn = 0
	if bm == bn {
		bq = bn
		goto p
	}
	bo = h1
	bp = h2
	fK = bm
bv:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if fL != fM {
		goto bw
	}
	fN = 1
	fO = fK + -1
	if fO != 0 {
		bo = bo + fN
		bp = bp + fN
		fK = fO
		goto bv
	}
	bq = bn
p:
	if bq != 0 {
		b = bl
		goto a
	}
	fP = 4
	h3 = Fn1278(m, v+w<<(uint(fP)%32), y+x<<(uint(fP)%32))
	a = m.M
	if h3 == 0 {
		b = bl
		goto a
	}
	fQ = -1
	br = 0
	bs = 1
	fR = ez + fQ
	if fR == br {
		b = bs
		goto a
	}
	ex = bs
	t = br
	u = br
	ey = bs
	X = bj
	g = bc
	a6 = a6 + fQ
	Y = bd
	ez = fR
	h = bk
	goto Y
bq:
	e9 = 0
	if h == e9 {
		bf = u
		goto q
	}
	fa = h & 7
	if fa == 0 {
		fi = h
		be = u
		goto bx
	}
	fb = fa
	fc = h
	fd = u
by:
	fe = -1
	ff = fc + fe
	fg = *(*int32)(unsafe.Add(a, uint32(fd)+320))
	fh = fb + fe
	if fh != 0 {
		fb = fh
		fc = ff
		fd = fg
		goto by
	}
	fi = ff
	be = fg
bx:
	if uint32(h) < 8 {
		bf = be
		goto q
	}
	fj = fi
	fk = be
bz:
	hK = *(*int32)(unsafe.Add(a, uint32(fk)+320))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+320))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+320))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+320))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+320))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+320))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+320))
	fl = *(*int32)(unsafe.Add(a, uint32(hQ)+320))
	fm = fj + -8
	if fm != 0 {
		fj = fm
		fk = fl
		goto bz
	}
	bf = fl
q:
	bg = e9
	ab = bf
	bh = 0
	goto br
bs:
	bi = ab
	fn = bh
bA:
	ac = *(*int32)(unsafe.Add(a, uint32(bi)+176))
	if ac == 0 {
		goto F
	}
	fo = fn + 1
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+312)))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+314)))
	if uint32(hS) <= uint32(fp) {
		bi = ac
		fn = fo
		goto bA
	}
	x = fp
	y = ac
	o = fo
	goto bt
bu:
	fr = y + x<<2 + 324
	fs = o & 7
	if fs != 0 {
		goto bB
	}
	fB = o
	fC = fr
	fD = X
bC:
	fE = 0
	if uint32(o) < 8 {
		bj = fD
		bk = fE
		goto o
	}
	fF = fB
	fG = fC
bD:
	hT = *(*int32)(unsafe.Add(a, uint32(fG)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+320))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+320))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+320))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+320))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+320))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+320))
	fH = *(*int32)(unsafe.Add(a, uint32(hZ)+320))
	fI = fF + -8
	if fI != 0 {
		fF = fI
		fG = fH + 320
		goto bD
	}
	bj = fH
	bk = fE
	goto o
bB:
	ft = o
	fu = fr
	fv = fs
bE:
	fw = -1
	fx = ft + fw
	fy = *(*int32)(unsafe.Add(a, uint32(fu)))
	fz = fy + 320
	fA = fv + fw
	if fA != 0 {
		ft = fx
		fu = fz
		fv = fA
		goto bE
	}
	fB = fx
	fC = fz
	fD = fy
	goto bC
bw:
	bq = fL - fM
	goto p
V:
	by = fT - fU
	goto c
T:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = bz + -1
	bB = h9
	bC = ia
bF:
	bD = Fn1278(m, bB, bC)
	a = m.M
	if bD == 0 {
		b = bD
		goto a
	}
	fX = 0
	fY = 16
	if base.B2i32(bA != fX) == fX {
		b = bD
		goto a
	}
	bA = bA + -1
	bB = bB + fY
	bC = bC + fY
	goto bF
S:
	bH = f0 - f1
	goto b
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cB, b, cC, c, cD, cE, as, cF, cG, cH, D, a7, a8, B, cI, cJ int32
	var a9, cK, at, ba, cL, cM, cN, cO, Z, cP, cQ, cR, cS, E, F, cT int32
	var au, cU, cV, cW, G, bb, e, l, aa, cX, bc, cY, cZ, c0, c1, H int32
	var c2, c3, c4, c5, I, J, c6, bd, c7, av, be, c8, c9, da, db, ab int32
	var dc, dd, de, df, K, L, dg, bf, bg, bh, bi, N, dh, aw, di, dj int32
	var dk, O, bj, bk, bl, ax, dl, s, bm, t, ac, ay, dm, az, aA, dn int32
	var u, v, ad, aB, do, dp, aC, dq, w, bn, x, ae, aD, dr, ds, dt int32
	var af, bo, du, dv, f, dw, g, dx, dy, aE, dz, dA, dB, dC, dD, bp int32
	var dE, aF, dF, dG, dH, dI, dJ, P, dK, aG, dL, y, bq, z, ag, aH int32
	var dM, Q, br, bs, R, bt, bu, bv, aI, bw, n, aJ, r, bx, ah, by int32
	var aK, bz, aL, aM, bA, bB, aN, ai, aj, bC, aO, ak, dN, bD, bE, bF int32
	var bG, bH, bI, dO, dP, aP, bJ, bK, bL, dQ, aQ, bM, bN, bO, dR, dS int32
	var bP, aR, dT, dU, aS, aT, bQ, S, bR, al, A, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, aU, b2, b3, b4, dV, dW, dX, dY, dZ, d0, d1 int32
	var b5, b6, aV, am, aW, aX, d2, aY, b7, an, b8, b9, d3, T, U, C int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var d4, d5, d6, d7, d8, d9, ea, cq, cr, aZ, ao, ap, cs, eb, h, ec int32
	var ed, ee, i, ef, eg, a0, eh, ei, ej, ek, el, ct, em, a1, en, eo int32
	var ep, eq, er, V, cu, cv, aq, es, et, eu, j, ev, k, ew, ex, a2 int32
	var ey, ez, eA, eB, eC, cw, eD, a3, eE, eF, eG, eH, eI, ar, o, q int32
	var a4, cx, W, eJ, a5, eK, eL, eM, X, eN, p, cy, cz, eO, a6, eP int32
	var eQ, eR, Y, d int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, cA, fl, fm int64
	cB = m.G0
	b = cB - 80
	m.G0 = b
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cC != 0 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cD == 1 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cE-as) < 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 1
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = 44
	*(*uint8)(unsafe.Add(a, uint32(cF+as))) = uint8(cG)
h:
	cJ = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(cJ)
	a9 = Fn1151(m, c, 1101544, 6)
	a = m.M
	if a9 != 0 {
		d = a9
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cK-at) < 2 {
		goto w
	}
	ba = at + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = 58
	*(*uint8)(unsafe.Add(a, uint32(cL+at))) = uint8(cM)
	Z = ba
x:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cP-Z) < 2 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = 91
	*(*uint8)(unsafe.Add(a, uint32(cQ+Z))) = uint8(cR)
z:
	if l2 != 0 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cT-au) < 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = 93
	*(*uint8)(unsafe.Add(a, uint32(cU+au))) = uint8(cV)
C:
	d = 0
a:
	m.G0 = b + 80
	return d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 10
	a7 = b + 40
	a8 = 0
	B = Fn1864(m, 20)
	a = m.M
	if B != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1150(m, b+24, c, 1105101, 1)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cH == 255 {
		goto h
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b+40)))
	D = Fn1864(m, 20)
	a = m.M
	if D != 0 {
		goto E
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d = D
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto F
G:
	d = B
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a8
	cI = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cI
	eU = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(B))) = eU
	goto G
H:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b+40)))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto I
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1150(m, b+24, c, 1105116, 1)
	a = m.M
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cN != 255 {
		goto H
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = cO
	goto x
y:
	Fn1150(m, b+24, c, 1105099, 1)
	a = m.M
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cS == 255 {
		goto z
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b+40)))
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto J
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	d = E
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto K
L:
	d = F
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto L
A:
	bb = 1
	e = l1
	l = 0
M:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb&1 == 0 {
		goto N
	}
	H = aa
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(c2-H) < 2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = 123
	*(*uint8)(unsafe.Add(a, uint32(c3+H))) = uint8(c4)
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	c6 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c6)
	bd = Fn1151(m, c, 1101649, 5)
	a = m.M
	if bd != 0 {
		d = bd
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(c7-av) < 2 {
		goto Q
	}
	be = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = 58
	*(*uint8)(unsafe.Add(a, uint32(c8+av))) = uint8(c9)
	ab = be
R:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dc-ab) < 2 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab + 1
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = 123
	*(*uint8)(unsafe.Add(a, uint32(dd+ab))) = uint8(de)
T:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	dg = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dg)
	e9 = *(*int64)(unsafe.Add(a, uint32(e)))
	fa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bf = Fn1280(m, b+16, 1101644, 5, e9, fa)
	a = m.M
	if bf != 0 {
		d = bf
		goto a
	}
	bg = 16
	bh = Fn1281(m, b+bg, e+bg)
	a = m.M
	if bh != 0 {
		d = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bi&1 != 0 {
		goto U
	}
	if bi&65280 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dh-aw) < 2 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aw + 1
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dj = 125
	*(*uint8)(unsafe.Add(a, uint32(di+aw))) = uint8(dj)
j:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bj < 0 {
		goto W
	}
	bk = 3
X:
	switch bk {
	default:
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto ae
	case 8:
		goto af
	case 9:
		goto ag
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	ax = b + 40
	dl = m.G0
	s = dl - 16
	m.G0 = s
	bm = 1
	if ax&bm == bl {
		goto ah
	}
	t = int32(uint32(ax) >> 1)
	if t == 0 {
		ay = bm
		goto k
	}
	ac = Fn1864(m, t)
	a = m.M
	if ac == 0 {
		goto ai
	}
	if t == 0 {
		ay = ac
		goto k
	}
	base.MemoryCopy(m, ac, int32(1060849), t)
	ay = ac
k:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
aj:
	dm = Fn1554(m, s+4)
	a = m.M
	m.G0 = s + 16
	d = dm
	goto a
B:
	Fn1150(m, b+24, c, 1105117, 1)
	a = m.M
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if cW == 255 {
		goto C
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto ak
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	d = G
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto al
am:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(eO-a6) < 2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6 + 1
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eQ = 93
	*(*uint8)(unsafe.Add(a, uint32(eP+a6))) = uint8(eQ)
	d = 0
	goto a
ao:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto ap
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(uint32(cX-aa) < 2) {
		bc = aa + 1
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
		cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
		cZ = 44
		*(*uint8)(unsafe.Add(a, uint32(cY+aa))) = uint8(cZ)
		H = bc
		goto i
	}
	Fn1150(m, b+24, c, 1105101, 1)
	a = m.M
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c0 != 255 {
		goto ao
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = c1
	goto i
O:
	Fn1150(m, b+24, c, 1105100, 1)
	a = m.M
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c5 == 255 {
		goto P
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto aq
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	d = I
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto ar
as:
	d = J
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto as
at:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	L = Fn1864(m, 20)
	a = m.M
	if L != 0 {
		goto au
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1150(m, b+24, c, 1105116, 1)
	a = m.M
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if da != 255 {
		goto at
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = db
	goto R
S:
	Fn1150(m, b+24, c, 1105100, 1)
	a = m.M
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if df == 255 {
		goto T
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	K = Fn1864(m, 20)
	a = m.M
	if K != 0 {
		goto av
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d = K
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	goto aw
ax:
	d = L
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto ax
U:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1150(m, b+24, N, 1105084, 1)
	a = m.M
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if dk == 255 {
		goto j
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b+40)))
	O = Fn1864(m, 20)
	a = m.M
	if O != 0 {
		goto ay
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d = O
	goto a
ay:
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto az
c:
	cz = e + 48
	if cz != l1+l2*48 {
		bb = 0
		e = cz
		l = a4
		goto M
	}
	goto am
aA:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn34(m, 4, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	eN = m.G0
	p = eN - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 79
	cA = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(cA)%64) | base.I64_extend_i32_u(p+8)
	cy = 16
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(cy)<<(uint(cA)%64) | base.I64_extend_i32_u(p)
	Fn92(m, 1050157, p+cy, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cx&1 != 0 {
		goto aA
	}
	if cx&65280 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(eJ-a5) < 2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a5 + 1
	eK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eL = 125
	*(*uint8)(unsafe.Add(a, uint32(eK+a5))) = uint8(eL)
	goto c
b:
	if o != 0 {
		d = o
		goto a
	}
	a4 = q
	goto d
ag:
	aq = b + 8
	es = *(*int32)(unsafe.Add(a, uint32(e)+40))
	et = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eu = m.G0
	j = eu - 16
	m.G0 = j
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ev == 1 {
		goto aG
	}
	k = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if ew == 1 {
		goto l
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ex-a2) < 2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a2 + 1
	ey = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ez = 44
	*(*uint8)(unsafe.Add(a, uint32(ey+a2))) = uint8(ez)
l:
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(aq)+1)) = uint8(eC)
	cw = Fn1151(m, k, 1101356, 15)
	a = m.M
	if cw != 0 {
		ar = cw
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(eD-a3) < 2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a3 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = 58
	*(*uint8)(unsafe.Add(a, uint32(eE+a3))) = uint8(eF)
aJ:
	eI = Fn1151(m, k, es, et)
	a = m.M
	ar = eI
e:
	m.G0 = j + 16
	o = ar
	q = l
	goto b
af:
	bP = 0
	aR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aR == bP {
		aS = l
		aT = bP
		goto aK
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aS = dT
	aT = dU
aK:
	if aT == 0 {
		a4 = aS
		goto d
	}
	bQ = 0
	S = aR
	bR = base.B2i32(aR != bQ)
	al = bQ
	A = aS
	bS = aT
aL:
	if bR&1 == 0 {
		goto aB
	}
	if al == 0 {
		goto aM
	}
	am = al
	aW = A
	aX = S
aN:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(am)+314)))
	if uint32(d2) <= uint32(aW) {
		goto aO
	}
	T = am
	U = aW
	C = aX
aP:
	if C != 0 {
		goto aQ
	}
	aZ = T
	ao = U + 1
m:
	ap = b + 8
	cs = T + U*12 + 180
	eb = m.G0
	h = eb - 16
	m.G0 = h
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ec == 1 {
		goto aR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	i = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if ef == 1 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(eg-a0) < 2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0 + 1
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ei = 44
	*(*uint8)(unsafe.Add(a, uint32(eh+a0))) = uint8(ei)
n:
	el = 2
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(el)
	ct = Fn1151(m, i, ee, ed)
	a = m.M
	if ct != 0 {
		V = ct
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(em-a1) < 2 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1 + 1
	en = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eo = 58
	*(*uint8)(unsafe.Add(a, uint32(en+a1))) = uint8(eo)
aU:
	er = Fn1149(m, T+U<<4, i)
	a = m.M
	V = er
f:
	m.G0 = h + 16
	if V != 0 {
		d = V
		goto a
	}
	cu = 0
	cv = bS + -1
	if cv == cu {
		a4 = ao
		goto d
	}
	S = cu
	bR = 1
	al = aZ
	A = ao
	bS = cv
	goto aL
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aP != 0 {
		goto aV
	}
	bJ = 0
	aQ = bJ
	bM = bJ
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	bN = b + 24
	Fn1153(m, bN, b+40)
	a = m.M
	bO = Fn1156(m, b+8, bN)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR == 0 {
		o = bO
		q = l
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, dS)
	a = m.M
	o = bO
	q = l
	goto b
ad:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	ak = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	dN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ak != 0 {
		goto aX
	}
	bD = aO
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = 0
	bG = base.B2i32(ak != bF)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = b + 24
	Fn1152(m, bH, b+40)
	a = m.M
	bI = Fn1157(m, b+8, 1102623, bH)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dO == bF {
		o = bI
		q = l
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, dP)
	a = m.M
	o = bI
	q = l
	goto b
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if Q != 0 {
		goto aZ
	}
	aN = 0
	ai = 4
	aj = l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	bC = Fn1157(m, b+8, 1102627, b+40)
	a = m.M
	if Q == 0 {
		o = bC
		q = aj
		goto b
	}
	Fn1868(m, ai)
	a = m.M
	o = bC
	q = aj
	goto b
ab:
	dK = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	aG = b + 40
	dL = m.G0
	y = dL - 16
	m.G0 = y
	bq = 1
	if aG&bq == 0 {
		goto a0
	}
	z = int32(uint32(aG) >> 1)
	if z == 0 {
		aH = bq
		goto p
	}
	ag = Fn1864(m, z)
	a = m.M
	if ag == 0 {
		goto a1
	}
	if z == 0 {
		aH = ag
		goto p
	}
	base.MemoryCopy(m, ag, int32(1060849), z)
	aH = ag
p:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
a2:
	dM = Fn1554(m, y+4)
	a = m.M
	m.G0 = y + 16
	d = dM
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24
	ds = Fn237(m, e+32, b+40)
	a = m.M
	if ds != 0 {
		goto aE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = b + 8
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dv = m.G0
	f = dv - 16
	m.G0 = f
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if dw == 1 {
		goto a3
	}
	g = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if dx == 1 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dy-aE) < 2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE + 1
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = 44
	*(*uint8)(unsafe.Add(a, uint32(dz+aE))) = uint8(dA)
q:
	dD = 2
	*(*uint8)(unsafe.Add(a, uint32(af)+1)) = uint8(dD)
	bp = Fn1151(m, g, 1102612, 7)
	a = m.M
	if bp != 0 {
		P = bp
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(dE-aF) < 2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF + 1
	dF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dG = 58
	*(*uint8)(unsafe.Add(a, uint32(dF+aF))) = uint8(dG)
a6:
	dJ = Fn1151(m, g, bo, du)
	a = m.M
	P = dJ
g:
	m.G0 = f + 16
	if dt == 0 {
		o = P
		q = l
		goto b
	}
	Fn1868(m, bo)
	a = m.M
	o = P
	q = l
	goto b
Z:
	dp = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dp)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	aC = b + 40
	dq = m.G0
	w = dq - 16
	m.G0 = w
	bn = 1
	if aC&bn == 0 {
		goto a7
	}
	x = int32(uint32(aC) >> 1)
	if x == 0 {
		aD = bn
		goto r
	}
	ae = Fn1864(m, x)
	a = m.M
	if ae == 0 {
		goto a8
	}
	if x == 0 {
		aD = ae
		goto r
	}
	base.MemoryCopy(m, ae, int32(1060849), x)
	aD = ae
r:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
a9:
	dr = Fn1554(m, w+4)
	a = m.M
	m.G0 = w + 16
	d = dr
	goto a
Y:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	aA = b + 40
	dn = m.G0
	u = dn - 16
	m.G0 = u
	if aA&az == 0 {
		goto ba
	}
	v = int32(uint32(aA) >> 1)
	if v == 0 {
		aB = az
		goto s
	}
	ad = Fn1864(m, v)
	a = m.M
	if ad == 0 {
		goto bb
	}
	if v == 0 {
		aB = ad
		goto s
	}
	base.MemoryCopy(m, ad, int32(1060849), v)
	aB = ad
s:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v
bc:
	do = Fn1554(m, u+4)
	a = m.M
	m.G0 = u + 16
	d = do
	goto a
W:
	bk = bj ^ -2147483648
	goto X
ai:
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn38(m, s+4, 1060849, ax)
	a = m.M
	goto aj
bb:
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn38(m, u+4, 1060849, aA)
	a = m.M
	goto bc
a8:
	Fn27(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn38(m, w+4, 1060849, aC)
	a = m.M
	goto a9
a3:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1150(m, f, g, 1105101, 1)
	a = m.M
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dB == 255 {
		goto q
	}
	fd = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fd
	dC = Fn1550(m, f+8)
	a = m.M
	P = dC
	goto g
a5:
	Fn1150(m, f, g, 1105116, 1)
	a = m.M
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dH == 255 {
		goto a6
	}
	fe = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	dI = Fn1550(m, f+8)
	a = m.M
	P = dI
	goto g
a1:
	Fn27(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn38(m, y+4, 1060849, aG)
	a = m.M
	goto a2
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bs = Q << 2
	R = Fn1865(m, bs)
	a = m.M
	if R == 0 {
		goto aD
	}
	bt = (Q + -1) & 268435455
	bu = bt + 1
	bv = 7
	aI = bu & bv
	if uint32(bt) < uint32(bv) {
		by = br
		aK = 0
		goto bd
	}
	bw = bu & 536870904
	n = br
	aJ = 0
be:
	r = R + aJ<<2
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = n + 112
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n + 96
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n + 80
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n + 64
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n + 48
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n + 32
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	bx = n + 128
	ah = aJ + 8
	if ah != bw {
		n = bx
		aJ = ah
		goto be
	}
	if aI == 0 {
		aN = ah
		ai = R
		aj = bw
		goto o
	}
	by = bx
	aK = ah
bd:
	bz = aK + aI
	aL = by
	aM = R + aK<<2
	bA = aI
bf:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	bB = bA + -1
	if bB != 0 {
		aL = aL + 16
		aM = aM + 4
		bA = bB
		goto bf
	}
	aN = bz
	ai = R
	aj = bz
	goto o
aX:
	bD = dN
	goto aY
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aQ = 1
	bM = dQ
	goto aW
aM:
	bT = 0
	if A == bT {
		aV = S
		goto t
	}
	bU = A & 7
	if bU == 0 {
		aU = S
		b2 = A
		goto bg
	}
	bV = S
	bW = A
	bX = bU
bh:
	bY = -1
	bZ = bW + bY
	b0 = *(*int32)(unsafe.Add(a, uint32(bV)+320))
	b1 = bX + bY
	if b1 != 0 {
		bV = b0
		bW = bZ
		bX = b1
		goto bh
	}
	aU = b0
	b2 = bZ
bg:
	if uint32(A) < 8 {
		aV = aU
		goto t
	}
	b3 = aU
	b4 = b2
bi:
	dV = *(*int32)(unsafe.Add(a, uint32(b3)+320))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+320))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+320))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+320))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+320))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+320))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+320))
	b5 = *(*int32)(unsafe.Add(a, uint32(d1)+320))
	b6 = b4 + -8
	if b6 != 0 {
		b3 = b5
		b4 = b6
		goto bi
	}
	aV = b5
t:
	am = aV
	aW = bT
	aX = 0
	goto aN
aO:
	aY = am
	b7 = aX
bj:
	an = *(*int32)(unsafe.Add(a, uint32(aY)+176))
	if an == 0 {
		goto aC
	}
	b8 = b7 + 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+312)))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+314)))
	if uint32(d3) <= uint32(b9) {
		aY = an
		b7 = b8
		goto bj
	}
	T = an
	U = b9
	C = b8
	goto aP
aQ:
	ca = T + U<<2 + 324
	cb = C & 7
	if cb != 0 {
		goto bk
	}
	ck = ca
	cl = C
	cm = al
bl:
	cn = 0
	if uint32(C) < 8 {
		aZ = cm
		ao = cn
		goto m
	}
	co = ck
	cp = cl
bm:
	d4 = *(*int32)(unsafe.Add(a, uint32(co)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+320))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+320))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+320))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+320))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+320))
	cq = *(*int32)(unsafe.Add(a, uint32(ea)+320))
	cr = cp + -8
	if cr != 0 {
		co = cq + 320
		cp = cr
		goto bm
	}
	aZ = cq
	ao = cn
	goto m
bk:
	cc = ca
	cd = C
	ce = cb
bn:
	cf = -1
	cg = cd + cf
	ch = *(*int32)(unsafe.Add(a, uint32(cc)))
	ci = ch + 320
	cj = ce + cf
	if cj != 0 {
		cc = ci
		cd = cg
		ce = cj
		goto bn
	}
	ck = ci
	cl = cg
	cm = ch
	goto bl
aR:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn1150(m, h, i, 1105101, 1)
	a = m.M
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ej == 255 {
		goto n
	}
	ff = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ff
	ek = Fn1550(m, h+8)
	a = m.M
	V = ek
	goto f
aT:
	Fn1150(m, h, i, 1105116, 1)
	a = m.M
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ep == 255 {
		goto aU
	}
	fg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fg
	eq = Fn1550(m, h+8)
	a = m.M
	V = eq
	goto f
aG:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn1150(m, j, k, 1105101, 1)
	a = m.M
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eA == 255 {
		goto l
	}
	fh = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fh
	eB = Fn1550(m, j+8)
	a = m.M
	ar = eB
	goto e
aI:
	Fn1150(m, j, k, 1105116, 1)
	a = m.M
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eG == 255 {
		goto aJ
	}
	fi = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fi
	eH = Fn1550(m, j+8)
	a = m.M
	ar = eH
	goto e
aF:
	Fn1150(m, b+24, W, 1105084, 1)
	a = m.M
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eM == 255 {
		goto c
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b+40)))
	X = Fn1864(m, 20)
	a = m.M
	if X != 0 {
		goto bo
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	d = X
	goto a
bo:
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	goto bp
an:
	Fn1150(m, b+24, c, 1105117, 1)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eR == 255 {
		d = 0
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b+40)))
	Y = Fn1864(m, 20)
	a = m.M
	if Y != 0 {
		goto bq
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	d = Y
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(Y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto br
}
func Fn1319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a4, cW, b, a5, a6, cX, cY, a7, cZ, a8, f, c0, a9, c1, c2, c3 int32
	var c4, J, c5, n, am, ba, c6, bb, an, c7, c8, c9, da, db, bc, dc int32
	var bd, be, dd, de, df, dg, K, dh, o, ao, bf, di, bg, ap, dj, dk int32
	var dl, dm, dn, bh, do, bi, bj, dp, dq, dr, ds, L, dt, p, aq, bk int32
	var du, bl, ar, dv, dw, dx, dy, dz, bm, dA, bn, dB, dC, dD, dE, N int32
	var as, dF, O, dG, q, at, bo, dH, bp, au, dI, dJ, dK, dL, dM, dN int32
	var bq, dO, br, bs, P, dP, dQ, dR, dS, Q, dT, r, av, bt, dU, bu int32
	var aw, dV, dW, dX, dY, dZ, d0, d1, R, d2, s, ax, bv, d3, bw, ay int32
	var d4, d5, d6, d7, d8, az, d9, bx, by, S, ea, eb, ec, ed, T, ee int32
	var t, aA, bz, ef, bA, aB, eg, eh, ei, ej, ek, el, em, U, en, u int32
	var aC, bB, eo, bC, aD, ep, eq, er, es, et, aE, eu, bD, bE, V, ev int32
	var ew, ex, ey, W, ez, v, aF, bF, eA, bG, aG, eB, eC, eD, eE, eF int32
	var eG, eH, X, eI, w, aH, bH, eJ, bI, aI, eK, eL, eM, eN, eO, aJ int32
	var eP, bJ, eQ, eR, Y, aK, eS, Z, eT, x, aL, bK, eU, bL, aM, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, aa, aN, e5, ab, e6, y, aO int32
	var bM, e7, bN, aP, e8, e9, fa, fb, fc, fd, aQ, fe, bO, ff, bP, fg int32
	var bQ, g, fh, fi, bR, fj, bS, h, fk, l, aR, bT, fl, bU, bV, bW int32
	var fm, fn, fo, bX, C, D, E, bY, aS, bZ, fp, c, b0, b1, fq, fr int32
	var fs, ft, fu, b2, b3, z, b4, ac, fv, b5, b6, b7, aT, fw, b8, b9 int32
	var ad, ae, af, fx, ca, cb, cc, fy, d, cd, ce, fz, fA, fB, fC, fD int32
	var cf, cg, B, ch, ag, fE, ci, cj, ck, aU, fF, cl, cm, ah, ai, aj int32
	var cn, aV, co, fG, e, cp, cq, fH, fI, fJ, fK, fL, cr, cs, aW, fM int32
	var A, ct, fN, fO, fP, fQ, fR, cu, fS, cv, i, fT, cw, cx, fU, cy int32
	var j, fV, aX, fW, cz, F, cA, fX, fY, cB, fZ, cC, k, f0, aY, f1 int32
	var cD, G, f2, f3, aZ, f4, H, f5, cE, cF, f6, f7, a0, cG, cH, f8 int32
	var I, f9, cI, cJ, ga, gb, ak, cK, cL int32
	var gc, gd, cM, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, cN int64
	var gr, gs, a1, cO, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, al, gN, a2, cP, gO, gP, gQ, a3 int64
	var cQ, gR, gS, gT, gU, cR, gV, gW, cS, gX, gY, gZ, g0, g1, g2, cT int64
	var g3, g4, cU, g5, g6, g7, g8, cV, g9, ha int64
	var hb float32
	var hc float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c1, c3, dd, df, dp, dr, dB, dP, dR, d0, ea, ec, el, ev, ex, eG
	_, _, _ = e1, fw, fF
	a4 = 0
	cW = m.G0
	b = cW - 48
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a5 < a4 {
		goto m
	}
	a6 = 21
n:
	switch a6 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	case 18:
		goto F
	case 19:
		goto G
	case 20:
		goto H
	case 21:
		goto I
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(cX)
	a7 = b + 24
	cZ = m.G0
	a8 = 48
	f = cZ - a8
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 47
	gc = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gd
	cM = 32
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cM)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cM)%64) | base.I64_extend_i32_u(f+16)
	c0 = Fn1553(m, 1049437, f+32)
	a = m.M
	m.G0 = f + a8
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c0
a:
	m.G0 = b + 48
	return
I:
	f8 = m.G0
	I = f8 - 32
	m.G0 = I
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ga = 11
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(ga)
	gb = Fn1556(m, I+8, I+31, 1105120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gb
	if cI == 0 {
		goto J
	}
	ak = cJ
	cK = cI
K:
	Fn1061(m, ak)
	a = m.M
	Fn1061(m, ak+16)
	a = m.M
	cL = cK + -1
	if cL != 0 {
		ak = ak + 32
		cK = cL
		goto K
	}
J:
	if f9 == 0 {
		goto L
	}
	Fn1867(m, cJ)
	a = m.M
L:
	m.G0 = I + 32
	goto a
H:
	aZ = l1 + 4
	f4 = m.G0
	H = f4 - 32
	m.G0 = H
	f5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	f6 = 10
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(f6)
	f7 = Fn1556(m, H+8, H+31, 1105120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f7
	if cE == 0 {
		goto M
	}
	a0 = cF
	cG = cE
N:
	Fn1061(m, a0)
	a = m.M
	cH = cG + -1
	if cH != 0 {
		a0 = a0 + 16
		cG = cH
		goto N
	}
M:
	if f5 == 0 {
		goto O
	}
	Fn1867(m, cF)
	a = m.M
O:
	m.G0 = H + 32
	goto a
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g9 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ha
	f1 = m.G0
	cD = 32
	G = f1 - cD
	m.G0 = G
	f2 = 9
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(f2)
	f3 = Fn1556(m, G+8, G+31, 1105120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f3
	Fn1061(m, b+24)
	a = m.M
	m.G0 = G + cD
	Fn1868(m, aY)
	a = m.M
	goto a
F:
	fY = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fY)
	cB = b + 24
	fZ = m.G0
	cC = 48
	k = fZ - cC
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 47
	g7 = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = g8
	cV = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cV)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cV)%64) | base.I64_extend_i32_u(k+16)
	f0 = Fn1553(m, 1049437, k+32)
	a = m.M
	m.G0 = k + cC
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f0
	goto a
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g5 = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g6
	fW = m.G0
	cz = 32
	F = fW - cz
	m.G0 = F
	cA = 8
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(cA)
	fX = Fn1556(m, F+cA, F+31, 1105120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fX
	Fn1061(m, b+24)
	a = m.M
	m.G0 = F + cz
	Fn1868(m, aX)
	a = m.M
	goto a
D:
	cw = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(cw)
	cx = b + 24
	fU = m.G0
	cy = 48
	j = fU - cy
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 47
	g3 = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = g4
	cU = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cU)%64) | base.I64_extend_i32_u(j+cw)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cU)%64) | base.I64_extend_i32_u(j+16)
	fV = Fn1553(m, 1049437, j+32)
	a = m.M
	m.G0 = j + cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fV
	goto a
C:
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	fR = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g0
	cu = b + 24
	fS = m.G0
	cv = 48
	i = fS - cv
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 47
	g1 = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = g2
	cT = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cT)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cT)%64) | base.I64_extend_i32_u(i+16)
	fT = Fn1553(m, 1049437, i+32)
	a = m.M
	m.G0 = i + cv
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fT
	goto a
B:
	aW = l1 + 4
	fM = m.G0
	A = fM - 32
	m.G0 = A
	ct = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ct
	fO = 6
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(fO)
	fP = Fn1556(m, A+8, A+31, 1105120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fQ == 0 {
		goto P
	}
	Fn1867(m, ct)
	a = m.M
P:
	m.G0 = A + 32
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = 2
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		goto Q
	}
	ah = B
	ai = a4
	aj = ch
c:
	Fn238(m, b+24, ah, ai, 10)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV != -1 {
		goto R
	}
	co = cn & 1
	fG = m.G0
	e = fG - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e + 16
	if co != 0 {
		goto S
	}
	cp = 1081800
T:
	if co != 0 {
		goto U
	}
	cq = 38
V:
	fH = Fn117(m, e+28, cp, cq)
	a = m.M
	if fH == 0 {
		goto W
	}
	Fn131(m, 1107644, 55, e+47, 1107628, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac != 0 {
		goto X
	}
	ad = 0
	ae = z
	af = b4
d:
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn238(m, b+24, ae, ad, 10)
	a = m.M
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb != -1 {
		goto Y
	}
	cc = ca & 1
	fy = m.G0
	d = fy - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	if cc != 0 {
		goto Z
	}
	cd = 1081800
aa:
	if cc != 0 {
		goto ab
	}
	ce = 38
ac:
	fz = Fn117(m, d+28, cd, ce)
	a = m.M
	if fz == 0 {
		goto ad
	}
	Fn131(m, 1107644, 55, d+47, 1107628, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if uint32(l) < 128 {
		goto ae
	}
	aR = l&63 | -128
	bT = int32(uint32(l) >> 6)
	if 2047 < uint32(l) {
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aR)
	fl = bT | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fl)
	bU = 2
	C = b + 8
	D = bU
	E = bU
b:
	Fn238(m, b+24, C, E, 10)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aS != -1 {
		goto ag
	}
	bZ = bY & 1
	fp = m.G0
	c = fp - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	if bZ != 0 {
		goto ah
	}
	b0 = 1081800
ai:
	if bZ != 0 {
		goto aj
	}
	b1 = 38
ak:
	fq = Fn117(m, c+28, b0, b1)
	a = m.M
	if fq == 0 {
		goto al
	}
	Fn131(m, 1107644, 55, c+47, 1107628, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hc = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	fi = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fi)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = hc
	bR = b + 24
	fj = m.G0
	bS = 48
	h = fj - bS
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 47
	gV = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(bR)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gW
	cS = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cS)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cS)%64) | base.I64_extend_i32_u(h+16)
	fk = Fn1553(m, 1049437, h+32)
	a = m.M
	m.G0 = h + bS
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fk
	goto a
w:
	hb = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	ff = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ff)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_promote_f32(hb)
	bP = b + 24
	fg = m.G0
	bQ = 48
	g = fg - bQ
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1105120
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 47
	gT = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(bP)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gU
	cR = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(cR)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(cR)%64) | base.I64_extend_i32_u(g+16)
	fh = Fn1553(m, 1049437, g+32)
	a = m.M
	m.G0 = g + bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fh
	goto a
v:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < al {
		goto am
	}
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eR
	gN = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gN
	Y = 1
	aK = eQ
	a2 = 0 - al
an:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y+-1 != eS {
		goto f
	}
	Z = b + 24
	eT = m.G0
	x = eT - 16
	m.G0 = x
	aL = 4
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bL = bK << 1
	if uint32(aL) < uint32(bL) {
		goto ao
	}
	aM = aL
ap:
	Fn202(m, x+aL, bK, eU, aM)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eV != 1 {
		goto aq
	}
	eW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, eW, eX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bE = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V < bE {
		goto ar
	}
	if V != 0 {
		goto as
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ew
	gH = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gH
	aJ = 1
g:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eP
	gM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	bJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bJ)
	goto a
t:
	by = 0
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if S < by {
		goto at
	}
	if S != 0 {
		goto au
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eb
	gB = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	aE = 1
h:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eu
	gG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	bD = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bD)
	goto a
s:
	bs = 0
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	if P < bs {
		goto av
	}
	if P != 0 {
		goto aw
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dQ
	gv = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gv
	az = 1
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d9
	gA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bx)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bx)
	goto a
r:
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN != 0 {
		goto ax
	}
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dC
	gr = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gr
	bq = 1
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dO
	gu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(br)
	goto a
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bj != 0 {
		goto az
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	gm = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gm
	bm = 1
aA:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dA
	gq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gq
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bm)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bn)
	goto a
p:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if be != 0 {
		goto aB
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
	gi = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gi
	bh = 1
aC:
	do = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = do
	gl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gl
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bi)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bi)
	goto a
o:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a9 != 0 {
		goto aD
	}
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	ge = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ge
	bc = 1
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dc
	gh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gh
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bd)
	goto a
m:
	a6 = a5 ^ -2147483648
	goto n
aD:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4
	gf = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gf
	J = b + 24
	c5 = m.G0
	n = c5 - 16
	m.G0 = n
	am = 4
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	c6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bb = ba << 1
	if uint32(am) < uint32(bb) {
		goto aF
	}
	an = am
aG:
	Fn202(m, n+am, ba, c6, an)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c7 != 1 {
		goto aH
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, c8, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	db = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(db))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	bc = 2
	goto aE
aF:
	an = bb
	goto aG
aH:
	da = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = da
	m.G0 = n + 16
	goto aI
aB:
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dg
	gj = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gj
	K = b + 24
	dh = m.G0
	o = dh - 16
	m.G0 = o
	ao = 4
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	di = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bg = bf << 1
	if uint32(ao) < uint32(bg) {
		goto aJ
	}
	ap = ao
aK:
	Fn202(m, o+ao, bf, di, ap)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dj != 1 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, dk, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dn))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gk
	bh = 2
	goto aC
aJ:
	ap = bg
	goto aK
aL:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dm
	m.G0 = o + 16
	goto aM
az:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ds
	gn = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gn
	L = b + 24
	dt = m.G0
	p = dt - 16
	m.G0 = p
	aq = 4
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	du = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bl = bk << 1
	if uint32(aq) < uint32(bl) {
		goto aN
	}
	ar = aq
aO:
	Fn202(m, p+aq, bk, du, ar)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dv != 1 {
		goto aP
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, dw, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	bm = 2
	goto aA
aN:
	ar = bl
	goto aO
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dy
	m.G0 = p + 16
	goto aQ
ax:
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dE
	gs = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gs
	N = 1
	as = dD
	a1 = cN
aR:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N+-1 != dF {
		goto j
	}
	O = b + 24
	dG = m.G0
	q = dG - 16
	m.G0 = q
	at = 4
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bp = bo << 1
	if uint32(at) < uint32(bp) {
		goto aS
	}
	au = at
aT:
	Fn202(m, q+at, bo, dH, au)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dI != 1 {
		goto aU
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, dJ, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	gt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gt
	bq = 2
	goto ay
j:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dM+as))) = base.I32_wrap_i64(a1)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	cO = int64(uint64(a1) >> 32)
	if base.B2i32(cO == 0) == 0 {
		N = N + 1
		as = as + 4
		a1 = cO
		goto aR
	}
	goto aV
aS:
	au = bp
	goto aT
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = au
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dL
	m.G0 = q + 16
	goto j
av:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1
	gy = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	R = b + 24
	d2 = m.G0
	s = d2 - 16
	m.G0 = s
	ax = 4
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bw = bv << 1
	if uint32(ax) < uint32(bw) {
		goto aW
	}
	ay = ax
aX:
	Fn202(m, s+ax, bv, d3, ay)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d4 != 1 {
		goto aY
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, d5, d6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	gw = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gw
	Q = b + 24
	dT = m.G0
	r = dT - 16
	m.G0 = r
	av = 4
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bu = bt << 1
	if uint32(av) < uint32(bu) {
		goto aZ
	}
	aw = av
a0:
	Fn202(m, r+av, bt, dU, aw)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dV != 1 {
		goto a1
	}
	dW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gx
	az = 2
	goto i
aZ:
	aw = bu
	goto a0
a1:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dY
	m.G0 = r + 16
	goto a2
a3:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0 - P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gz
	az = bs
	goto i
aW:
	ay = bw
	goto aX
aY:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d7
	m.G0 = s + 16
	goto a3
at:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	gE = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gE
	U = b + 24
	en = m.G0
	u = en - 16
	m.G0 = u
	aC = 4
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bC = bB << 1
	if uint32(aC) < uint32(bC) {
		goto a4
	}
	aD = aC
a5:
	Fn202(m, u+aC, bB, eo, aD)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ep != 1 {
		goto a6
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	er = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, eq, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	gC = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gC
	T = b + 24
	ee = m.G0
	t = ee - 16
	m.G0 = t
	aA = 4
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	ef = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bA = bz << 1
	if uint32(aA) < uint32(bA) {
		goto a7
	}
	aB = aA
a8:
	Fn202(m, t+aA, bz, ef, aB)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eg != 1 {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, eh, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ek))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gD
	aE = 2
	goto h
a7:
	aB = bA
	goto a8
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aB
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ej
	m.G0 = t + 16
	goto ba
bb:
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0 - S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gF
	aE = by
	goto h
a4:
	aD = bC
	goto a5
a6:
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = es
	m.G0 = u + 16
	goto bb
ar:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eH
	gK = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gK
	X = b + 24
	eI = m.G0
	w = eI - 16
	m.G0 = w
	aH = 4
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bI = bH << 1
	if uint32(aH) < uint32(bI) {
		goto bc
	}
	aI = aH
bd:
	Fn202(m, w+aH, bH, eJ, aI)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if eK != 1 {
		goto be
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	gI = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	W = b + 24
	ez = m.G0
	v = ez - 16
	m.G0 = v
	aF = 4
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bG = bF << 1
	if uint32(aF) < uint32(bG) {
		goto bf
	}
	aG = aF
bg:
	Fn202(m, v+aF, bF, eA, aG)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eB != 1 {
		goto bh
	}
	eC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, eC, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(eF))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gJ
	aJ = 2
	goto g
bf:
	aG = bG
	goto bg
bh:
	eE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eE
	m.G0 = v + 16
	goto bi
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0 - V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	gL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gL
	aJ = bE
	goto g
bc:
	aI = bI
	goto bd
be:
	eN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eN
	m.G0 = w + 16
	goto bj
e:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fe
	gS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gS
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bO)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bO)
	goto a
am:
	if al != 0 {
		goto bk
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e2
	gP = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gP
	aQ = 1
	goto e
bl:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e0
	gO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gO
	aQ = 0
	goto e
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(eZ+aK))) = base.I32_wrap_i64(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	cP = int64(uint64(a2) >> 32)
	if base.B2i32(cP == 0) == 0 {
		Y = Y + 1
		aK = aK + 4
		a2 = cP
		goto an
	}
	goto bl
ao:
	aM = bL
	goto ap
aq:
	eY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eY
	m.G0 = x + 16
	goto f
bk:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e4
	gQ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gQ
	aa = 1
	aN = e3
	a3 = al
bm:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa+-1 != e5 {
		goto k
	}
	ab = b + 24
	e6 = m.G0
	y = e6 - 16
	m.G0 = y
	aO = 4
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bN = bM << 1
	if uint32(aO) < uint32(bN) {
		goto bn
	}
	aP = aO
bo:
	Fn202(m, y+aO, bM, e7, aP)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if e8 != 1 {
		goto bp
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, e9, fa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fd
	gR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gR
	aQ = 2
	goto e
k:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(fc+aN))) = base.I32_wrap_i64(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	cQ = int64(uint64(a3) >> 32)
	if base.B2i32(cQ == 0) == 0 {
		aa = aa + 1
		aN = aN + 4
		a3 = cQ
		goto bm
	}
	goto bq
bn:
	aP = bN
	goto bo
bp:
	fb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = fb
	m.G0 = y + 16
	goto k
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	if l == 45 {
		goto br
	}
	C = b + 8
	D = 2
	E = 1
	goto b
af:
	bV = int32(uint32(l) >> 12)
	bW = bT&63 | -128
	if !(65535 < uint32(l)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aR)
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bW)
		fm = bV | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fm)
		C = b + 8
		D = 2
		E = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bW)
	fn = bV&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(fn)
	fo = int32(uint32(l)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(fo)
	C = b + 8
	D = 2
	E = 4
	goto b
br:
	bX = 0
	C = b + 8 | 1
	D = bX
	E = bX
	goto b
ag:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ft)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(fu)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 != 0 {
		goto bs
	}
	b3 = 1
bt:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fs
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	goto a
al:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fr
	gX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = gX
	fs = Fn1554(m, c)
	a = m.M
	m.G0 = c + 48
	goto bu
ah:
	b0 = 1081838
	goto ai
aj:
	b1 = 29
	goto ak
bs:
	b3 = D
	goto bt
X:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if fv != 45 {
		ad = ac
		ae = z
		af = b4
		goto d
	}
	b5 = z + 1
	b6 = ac + -1
	if b6 == 0 {
		b7 = 0
		ad = b7
		ae = b5
		af = b7
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	fw = base.B2i32(aT == 43)
	if aT == 43 {
		goto bv
	}
	b8 = b5
bw:
	if aT == 43 {
		goto bx
	}
	b9 = b6
by:
	ad = b9
	ae = b8
	af = 0
	goto d
bv:
	b8 = z
	goto bw
bx:
	b9 = ac
	goto by
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb
	if fx == 0 {
		goto a
	}
	Fn1868(m, z)
	a = m.M
	goto a
Y:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(fC)
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(fD)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cf != 0 {
		goto bz
	}
	cg = 1
bA:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ca)
	goto l
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fB
	goto l
ad:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fA
	gY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = gY
	fB = Fn1554(m, d)
	a = m.M
	m.G0 = d + 48
	goto bB
Z:
	cd = 1081838
	goto aa
ab:
	ce = 29
	goto ac
bz:
	cg = af
	goto bA
Q:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if fE != 45 {
		ah = B
		ai = ag
		aj = ch
		goto c
	}
	ci = B + 1
	cj = ag + -1
	if cj == 0 {
		ck = 0
		ah = ci
		ai = ck
		aj = ck
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	fF = base.B2i32(aU == 43)
	if aU == 43 {
		goto bC
	}
	cl = ci
bD:
	if aU == 43 {
		goto bE
	}
	cm = cj
bF:
	ah = cl
	ai = cm
	aj = 0
	goto c
bC:
	cl = B
	goto bD
bE:
	cm = ag
	goto bF
R:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(fK)
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(fL)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cr != 0 {
		goto bG
	}
	cs = 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	goto a
W:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fI
	gZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gZ
	fJ = Fn1554(m, e)
	a = m.M
	m.G0 = e + 48
	goto bI
S:
	cp = 1081838
	goto T
U:
	cq = 29
	goto V
bG:
	cs = aj
	goto bH
}
