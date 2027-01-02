package p9

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p8"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var el, y, bt, I, z, aa, bu, bv, bw, bx, em, ab, by, en, bz, bA int32
	var eo, ep, eq, er, es, aB, et, eu, ev, ew, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, c, ch, ac, J, K, b, aC, k, q, ci, L, cj int32
	var aD, ck, cl, cm, cn, co, cp, cq, aE, cr, ad, aF, cs, ct, cu, aG int32
	var cv, cw, aH, cx, cy, cz, aI, ae, af, r, A, N, h, s, l, e int32
	var d, f, cA, ag, ex, ey, aJ, aK, aL, cB, cC, cD, cE, cF, aM, cG int32
	var cH, ez, t, B, cI, cJ, aN, cK, aO, cL, eA, eB, aP, aQ, aR, cM int32
	var cN, cO, cP, cQ, aS, eC, O, eD, eE, cR, eF, ah, eG, ai, eH, u int32
	var aT, cS, eI, cT, aU, eJ, eK, eL, eM, aV, cU, aj, cV, eN, P, eO int32
	var eP, cW, eQ, C, cX, ak, aW, eR, aX, eS, eT, eU, aY, aZ, eV, eW int32
	var a0, eX, eY, eZ, cY, cZ, e0, c0, c1, e1, c2, c3, e2, c4, c5, c6 int32
	var c7, e3, e4, e5, c8, Q, e6, e7, a1, a2, a3, c9, da, db, dc, dd int32
	var a4, de, df, a5, R, e8, e9, fa, fb, fc, fd, fe, ff, fg, dg, dh int32
	var di, dj, fh, fi, fj, fk, dk, fl, fm, fn, n, fo, dl, fp, fq, o int32
	var v, a6, D, al, dm, dn, a7, a8, do, a9, dp, dq, dr, ba, fr, i int32
	var ds, dt, w, S, du, am, an, dv, dw, bb, dx, T, ao, ap, dy, dz int32
	var bc, E, dA, dB, dC, dD, dE, dF, fs, ft, dG, dH, aq, dI, dJ, dK int32
	var bd, dL, dM, dN, be, dO, g, U, fu, fv, fw, bf, bg, V, ar, W int32
	var dP, dQ, dR, dS, dT, dU, fx, fy, dV, dW, dX, bh, fz, j, dY, dZ int32
	var x, X, d0, as, at, d1, d2, bi, d3, Y, au, av, d4, d5, bj, F int32
	var d6, d7, d8, d9, ea, eb, fA, fB, fC, fD, fE, ec, fF, p, bk, bl int32
	var bm, bn, aw, bo, ax, bp, fG, G, ay, az, Z, aA, bq, br, fH, fI int32
	var H int32
	var ed, fJ, ee, ef, eg, eh, bs, ei, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, ej, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var ek int64
	var f7 float32
	_ = fp
	el = m.G0
	y = el - 112
	m.G0 = y
	if l4 == 0 {
		bq = l0
		br = y
		goto c
	}
	bt = 1
	I = 3
	z = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	bv = 12
	bw = aa << (uint(I) % 32)
	bx = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	em = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	ab = 2
	by = *(*int32)(unsafe.Add(a, uint32(l7)))
	en = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ed = base.I64_extend_i32_u(int32(7)) << 32
	bz = z + aa
	bA = int32(uint32(z)>>(uint(ab)%32)) & 67108863
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+9)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	eq = *(*int32)(unsafe.Add(a, uint32(l6)))
	er = *(*int32)(unsafe.Add(a, uint32(l7)+20))
	es = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	aB = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[0]))
	et = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(l5)))
	ew = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bB = l0
	bC = l1
	bD = l2
	bE = l3
	bF = l4
	bG = l8
	bH = l9
	bI = y
	bJ = l2 + bt
	bK = l2 << (uint(I) % 32)
	bL = z
	bM = z << (uint(I) % 32)
	bN = aa
	bO = aa & bt
	bP = z & I
	bQ = bu
	bR = bu + -1
	bS = z * bv
	bT = bw
	bU = bw & 2147483632
	bV = bx
	bW = bx + em<<(uint(ab)%32)
	bX = by
	bY = by + en<<(uint(ab)%32)
	ee = ed
	ef = ed | base.I64_extend_i32_u(y+28)
	bZ = bz
	b0 = bz << (uint(I) % 32)
	b1 = bA << (uint(ab) % 32)
	b2 = bA << 5
	b3 = eo
	b4 = y + bv
	b5 = ep
	b6 = eq
	b7 = y + 61
	b8 = er
	b9 = es
	eg = fJ
	ca = et
	cb = eu
	cc = ev
	cd = ew
	ce = aB
	cf = aB
	cg = aB
E:
	c = bB
	ch = bC
	ac = bD
	J = bG
	K = bH
	b = bI
	aC = bJ
	k = bK
	q = bL
	ci = bM
	L = bN
	cj = bO
	aD = bP
	ck = bQ
	cl = bR
	cm = bS
	cn = bT
	co = bU
	cp = bV
	cq = bW
	aE = bX
	cr = bY
	eh = ee
	bs = ef
	ad = bZ
	aF = b0
	cs = b1
	ct = b2
	cu = b3
	aG = b4
	cv = b5
	cw = b6
	aH = b7
	cx = b8
	cy = b9
	ei = eg
	cz = ca
	aI = cb
	ae = cc
	af = cd
	r = ce
	A = cf
	N = cg
	h = bE
	s = bF
d:
	l = h + 8
	e = s + -1
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == 0 {
		goto j
	}
	cA = cn
	ag = af
F:
	ex = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if ex != d {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ag)))
	aJ = 0
	if d == aJ {
		aM = aJ
		goto k
	}
	aK = ey
	aL = f
	cB = d
H:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cC != cD {
		goto I
	}
	cE = 1
	cF = cB + -1
	if cF != 0 {
		aK = aK + cE
		aL = aL + cE
		cB = cF
		goto H
	}
	aM = aJ
k:
	if aM == 0 {
		goto J
	}
G:
	cG = cA + -8
	if cG != 0 {
		cA = cG
		ag = ag + 8
		goto F
	}
j:
	if d == 0 {
		goto K
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if (base.B2i32(ez != 45)|A)&1 == 0 {
		goto L
	}
K:
	if aE == 0 {
		goto e
	}
	t = cp
	B = aE
l:
	if B == 0 {
		goto m
	}
	if B == cr {
		goto m
	}
	cJ = t
	aN = B + 4
	cK = t
	aO = B
M:
	cL = *(*int32)(unsafe.Add(a, uint32(aO)))
	eA = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if eA != d {
		t = cJ
		B = aN
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cL)))
	aP = 0
	if d == aP {
		aS = aP
		goto n
	}
	aQ = eB
	aR = f
	cM = d
N:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cN != cO {
		goto O
	}
	cP = 1
	cQ = cM + -1
	if cQ != 0 {
		aQ = aQ + cP
		aR = aR + cP
		cM = cQ
		goto N
	}
	aS = aP
n:
	if aS != 0 {
		t = cK
		B = aN
		goto l
	}
	if ac != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 17179869184
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	fK = *(*int64)(unsafe.Add(a, uint32(eG)))
	ai = b + 40
	eH = m.G0
	u = eH - 16
	m.G0 = u
	aT = 4
	cS = *(*int32)(unsafe.Add(a, uint32(ai)))
	eI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cT = cS << 1
	if uint32(aT) < uint32(cT) {
		goto Q
	}
	aU = aT
R:
	Fn49(m, u+aT, cS, eI, aU, 4, 8)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eJ != 1 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, eK, eL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = H + 112
	return
T:
	fH = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.T0[fH].(func(*base.Module, int32, int32))(m, G, ay)
	a = m.M
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(fI)
	H = Z
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(bq))) = -1
	H = br
	goto a
b:
	if aA&1 != 0 {
		goto T
	}
	bq = G
	br = Z
	goto c
U:
	fG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	H = b
	goto a
J:
	if A&1 != 0 {
		goto j
	}
	cH = 1
	if e != 0 {
		r = cH
		A = 0
		h = l
		s = e
		goto d
	}
	G = c
	ay = J
	az = K
	Z = b
	aA = cH
	goto b
I:
	aM = cC - cD
	goto k
L:
	if d != 2 {
		goto p
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if e5 != 11565 {
		goto p
	}
	if e != 0 {
		A = 1
		h = l
		s = e
		goto d
	}
	G = c
	ay = J
	az = K
	Z = b
	aA = r
	goto b
e:
	if uint32(ck) <= uint32(N) {
		goto V
	}
	a0 = cw + N<<4
	eX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	m.T0[eZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+28, eX, 1, 0, f, d)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cY == -1 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1063515
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1063512
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1063498
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 35
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1063516
	fN = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	Fn47(m, b+40, b+56, 7)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(c0)
	if cY != 0 {
		Fn1868(m, cZ)
		a = m.M
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c1 == -1 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = e1
	fO = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(aG))) = fO
	c7 = c1
W:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+13))
	*(*int64)(unsafe.Add(a, uint32(c)+5)) = fP
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	H = b
	goto a
m:
	if t == cq {
		goto e
	}
	cI = t + 4
	cJ = cI
	aN = 0
	cK = cI
	aO = t
	goto M
O:
	aS = cN - cO
	goto n
r:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eV != 0 {
		Fn1868(m, aV)
		a = m.M
	}
	if aX == -1 {
		goto X
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+15))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	fM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+5)) = fM
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	H = b
	goto a
Y:
	Fn1868(m, ak)
	a = m.M
	goto r
s:
	if aZ == 0 {
		goto Z
	}
	Fn34(m, aZ, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn34(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eC = m.G0
	O = eC - 16
	m.G0 = O
	if 4 <= uint32(k) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	eD = Fn1872(m, O+12, 4, k)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if eD != 0 {
		goto ac
	}
	cR = eE
ad:
	ah = cR
ae:
	m.G0 = O + 16
	if ah == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	if k == 0 {
		goto o
	}
	base.MemoryCopy(m, ah, ch, k)
	goto o
ab:
	eF = Fn1864(m, k)
	a = m.M
	ah = eF
	goto ae
ac:
	cR = 0
	goto ad
af:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(aV+k))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	cU = r & 1
	if cU == 0 {
		ak = l
		aW = e
		goto t
	}
	aj = s << 3
	if e == 268435455 {
		aZ = 0
		goto s
	}
	cV = 4
	eN = m.G0
	P = eN - 16
	m.G0 = P
	if uint32(cV) <= uint32(aj) {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	eO = Fn1872(m, P+12, 4, aj)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if eO != 0 {
		goto ah
	}
	cW = eP
ai:
	C = cW
aj:
	m.G0 = P + 16
	if C == 0 {
		aZ = cV
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = ei
	if e != 0 {
		goto ak
	}
	ak = C
	aW = 1
t:
	eR = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	m.T0[eR].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+56, cy, aV, aC, ak, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eS = base.B2i32(aX == -1)
	if eS == 0 {
		goto al
	}
	aY = 1
am:
	if cU != 0 {
		goto Y
	}
	goto r
Q:
	aU = cT
	goto R
S:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = eM
	m.G0 = u + 16
	goto af
ag:
	eQ = Fn1864(m, aj)
	a = m.M
	C = eQ
	goto aj
ah:
	cW = 0
	goto ai
ak:
	cX = e << 3
	if cX == 0 {
		goto an
	}
	base.MemoryCopy(m, C+8, l, cX)
an:
	ak = C
	aW = s
	goto t
al:
	fL = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fL
	eT = *(*int32)(unsafe.Add(a, uint32(aH)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+15)) = eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aY = eU
	goto am
Z:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if aY&1 != 0 {
		bq = c
		br = b
		goto c
	}
	goto e
u:
	if e != 0 {
		bB = c
		bC = ch
		bD = ac
		bE = l
		bF = e
		bG = J
		bH = K
		bI = b
		bJ = aC
		bK = k
		bL = q
		bM = ci
		bN = L
		bO = cj
		bP = aD
		bQ = ck
		bR = cl
		bS = cm
		bT = cn
		bU = co
		bV = cp
		bW = cq
		bX = aE
		bY = cr
		ee = eh
		ef = bs
		bZ = ad
		b0 = aF
		b1 = cs
		b2 = ct
		b3 = cu
		b4 = aG
		b5 = cv
		b6 = cw
		b7 = aH
		b8 = cx
		b9 = cy
		eg = ei
		ca = cz
		cb = aI
		cc = ae
		cd = af
		ce = r
		cf = A | c5
		cg = c6
		goto E
	}
	G = c
	ay = J
	az = K
	Z = b
	aA = r
	goto b
q:
	c4 = base.B2i32(N == cl) & cv
	c5 = c4 & cu
	c6 = N + (c4 ^ 1)
	goto u
V:
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1063515
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 23
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1063568
	Fn47(m, b+8, b+56, 3)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c3 != -1 {
		c7 = c3
		goto W
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	c5 = e2
	c6 = N
	goto u
p:
	if r&1 != 0 {
		goto ao
	}
	if q == 0 {
		goto ap
	}
	c8 = cm
	Q = ae
aq:
	e6 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if e6 != d {
		goto ar
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a1 = 0
	if d == a1 {
		a4 = a1
		goto v
	}
	a2 = e7
	a3 = f
	c9 = d
as:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if da != db {
		goto at
	}
	dc = 1
	dd = c9 + -1
	if dd != 0 {
		a2 = a2 + dc
		a3 = a3 + dc
		c9 = dd
		goto as
	}
	a4 = a1
v:
	if a4 == 0 {
		goto au
	}
ar:
	de = c8 + -12
	if de != 0 {
		c8 = de
		Q = Q + 12
		goto aq
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if uint32(ad) <= 268435455 {
		goto av
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	goto U
f:
	bp = 0
	if ax != 0 {
		r = bp
		A = bp
		h = bo
		s = ax
		goto d
	}
	G = c
	ay = J
	az = K
	Z = b
	aA = bp
	goto b
g:
	if aw != -1 {
		goto aw
	}
	bo = bk
	ax = bl
	goto f
w:
	if q == 0 {
		goto ax
	}
	if uint32(q) < 4 {
		a7 = 0
		goto ay
	}
	a6 = 0
	D = ae
az:
	al = v + a6
	fX = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(al))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(D+12)))
	*(*int64)(unsafe.Add(a, uint32(al+8))) = fY
	dm = 24
	fZ = *(*int64)(unsafe.Add(a, uint32(D+dm)))
	*(*int64)(unsafe.Add(a, uint32(al+16))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(D+36)))
	*(*int64)(unsafe.Add(a, uint32(al+dm))) = f0
	dn = a6 + 32
	if ct != dn {
		a6 = dn
		D = D + 48
		goto az
	}
	if aD == 0 {
		goto aA
	}
	a7 = cs
ay:
	a8 = v + a7<<3
	do = aD
	a9 = ae + a7*12
aB:
	f1 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = f1
	dp = do + -1
	if dp != 0 {
		a8 = a8 + 8
		do = dp
		a9 = a9 + 12
		goto aB
	}
aA:
	if L == 0 {
		g = q
		goto x
	}
aC:
	if L == 1 {
		dN = 0
		be = q
		goto aD
	}
	dG = 0
	dH = dG
	aq = dG
aE:
	dI = v + ci + aq
	dJ = af + aq
	f3 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	*(*int64)(unsafe.Add(a, uint32(dI))) = f3
	dK = 8
	f4 = *(*int64)(unsafe.Add(a, uint32(dJ+dK)))
	*(*int64)(unsafe.Add(a, uint32(dI+dK))) = f4
	bd = dH + -2
	dL = aq + 16
	if co != dL {
		dH = bd
		aq = dL
		goto aE
	}
	dM = q - bd
	if cj == 0 {
		g = dM
		goto x
	}
	dN = 0 - bd
	be = dM
aD:
	dO = 3
	f5 = *(*int64)(unsafe.Add(a, uint32(af+dN<<(uint(dO)%32))))
	*(*int64)(unsafe.Add(a, uint32(v+be<<(uint(dO)%32)))) = f5
	g = be + 1
x:
	U = b + 56
	fu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = m.G0
	bf = fw - 16
	m.G0 = bf
	bg = g * 12
	if uint32(g) <= 178956970 {
		goto aF
	}
	Fn27(m, 0, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn34(m, 1, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	fq = m.G0
	o = fq - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a5
	ej = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ej | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ej | base.I64_extend_i32_u(o+12)
	Fn92(m, 1048832, o+16, 1063668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	n = Fn1865(m, 48)
	a = m.M
	if n == 0 {
		goto aG
	}
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fo)
	dl = 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	fp = 0
	fR = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = fR
	fS = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fS
	fT = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(n))) = fW
	H = b
	goto a
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if uint32(aI) <= uint32(a5) {
		goto aH
	}
	R = cz + a5*12
	e8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if e8 != 0 {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	m.T0[fb].(func(*base.Module, int32, int32, int32))(m, e9, f, d)
	a = m.M
	bo = l
	ax = e
	goto f
at:
	a4 = da - db
	goto v
av:
	if ad == 0 {
		v = 4
		goto w
	}
	df = Fn1865(m, aF)
	a = m.M
	if df != 0 {
		v = df
		goto w
	}
	Fn34(m, 4, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if e == 0 {
		goto aJ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	m.T0[fg].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+8, fc, f, d, fd, fe)
	a = m.M
	dg = h + 16
	dh = s + -2
	di = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if di == -1 {
		bo = dg
		ax = dh
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1063476
	fQ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1063498
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1063515
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1063512
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn47(m, b+40, b+56, 7)
	a = m.M
	if di != 0 {
		Fn1868(m, dj)
		a = m.M
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = dg
	bl = dh
	bm = fj
	bn = fi
	aw = fk
	goto g
aJ:
	dk = 3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1063714
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1063684
	Fn47(m, b+8, b+56, dk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = l
	bl = 0
	bm = fm
	bn = fl
	aw = fn
	goto g
aK:
	ec = 0
	fF = m.G0
	p = fF - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ec
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ec
	ek = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ek | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ek | base.I64_extend_i32_u(p+12)
	Fn92(m, 1048832, p+16, 1063640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = l
	bl = e
	bm = fD
	bn = fE
	aw = fC
	goto g
ax:
	if L != 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	dq = b + 8
	dr = 1062914
	ba = b + 56
	fr = m.G0
	i = fr - 16
	m.G0 = i
	if ba&1 == 0 {
		goto aL
	}
	E = int32(uint32(ba) >> 1)
y:
	if E != 0 {
		goto aM
	}
aN:
	dD = 0
	dE = 1
aO:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	fs = Fn91(m, i, 1063220, dr, ba)
	a = m.M
	if fs == dF {
		goto aP
	}
	Fn131(m, 1063260, 86, i+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	goto h
z:
	Fn27(m, dC, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dA = Fn1864(m, E)
	a = m.M
	if dA != 0 {
		dD = E
		dE = dA
		goto aO
	}
	dB = E
	dC = 1
	goto z
aL:
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ds == 0 {
		goto aN
	}
	dt = 0
	w = ds
	S = dt
	du = dr
	am = dt
aR:
	an = du + 1
	if -1 < base.I32_extend8_s(w) {
		goto aS
	}
	if w&255 != 128 {
		goto aT
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	T = S + dv
	ao = an + dv + 2
	ap = am
A:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if dy != 0 {
		w = dy
		S = T
		du = ao
		am = ap
		goto aR
	}
	if ap&base.B2i32(uint32(T) < 16) != 0 {
		E = 0
		goto y
	}
	dz = 0
	bc = T << 1
	if bc < dz {
		dB = bc
		dC = dz
		goto z
	}
	E = bc
	goto y
aS:
	dx = w & 255
	T = S + dx
	ao = an + dx
	ap = am
	goto A
aT:
	dw = base.I32_rotr(w&3, int32(8))
	bb = 2
	T = S
	ao = an + int32(uint32(dw<<5&1073741824|dw<<7)>>29) + int32(uint32(w)>>1)&bb + int32(uint32(w)>>(uint(bb)%32))&bb
	ap = base.B2i32(S == 0) | am
	goto A
aP:
	ft = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = ft
	f2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(dq))) = f2
	m.G0 = i + 16
	goto aQ
aU:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fx == 0 {
		goto aK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh | base.I64_extend_i32_u(dV)
	dW = b + 8
	dX = 1062753
	bh = b + 56
	fz = m.G0
	j = fz - 16
	m.G0 = j
	if bh&1 == 0 {
		goto aV
	}
	F = int32(uint32(bh) >> 1)
B:
	if F != 0 {
		goto aW
	}
aX:
	d9 = 0
	ea = 1
aY:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	fA = Fn91(m, j, 1063220, dX, bh)
	a = m.M
	if fA == eb {
		goto aZ
	}
	Fn131(m, 1063260, 86, j+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if g != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(U))) = 17179869184
i:
	m.G0 = bf + 16
	goto aU
a0:
	V = Fn1864(m, bg)
	a = m.M
	if V != 0 {
		goto a1
	}
	Fn27(m, 4, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ar = v
	W = V
	dP = g
a2:
	dQ = 8
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	dS = 4
	dT = *(*int32)(unsafe.Add(a, uint32(ar+dS)))
	f7 = Fn1516(m, fu, fv, dR, dT)
	a = m.M
	*(*float32)(unsafe.Add(a, uint32(W+dQ))) = f7
	*(*int32)(unsafe.Add(a, uint32(W+dS))) = dT
	*(*int32)(unsafe.Add(a, uint32(W))) = dR
	dU = dP + -1
	if dU != 0 {
		ar = ar + dQ
		W = W + 12
		dP = dU
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(U))) = g
	if g == 1 {
		goto i
	}
	if !(uint32(g) < 21) {
		Fn1507(m, V, g, bf+12)
		a = m.M
		goto i
	}
	Fn1512(m, V, g)
	a = m.M
	goto i
a3:
	if fy != 0 {
		Fn1868(m, dV)
		a = m.M
	}
	if ad == 0 {
		goto h
	}
	Fn1868(m, v)
	a = m.M
	goto h
C:
	Fn27(m, d8, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d6 = Fn1864(m, F)
	a = m.M
	if d6 != 0 {
		d9 = F
		ea = d6
		goto aY
	}
	d7 = F
	d8 = 1
	goto C
aV:
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if dY == 0 {
		goto aX
	}
	dZ = 0
	x = dY
	X = dZ
	d0 = dX
	as = dZ
a4:
	at = d0 + 1
	if -1 < base.I32_extend8_s(x) {
		goto a5
	}
	if x&255 != 128 {
		goto a6
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	Y = X + d1
	au = at + d1 + 2
	av = as
D:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d4 != 0 {
		x = d4
		X = Y
		d0 = au
		as = av
		goto a4
	}
	if av&base.B2i32(uint32(Y) < 16) != 0 {
		F = 0
		goto B
	}
	d5 = 0
	bj = Y << 1
	if bj < d5 {
		d7 = bj
		d8 = d5
		goto C
	}
	F = bj
	goto B
a5:
	d3 = x & 255
	Y = X + d3
	au = at + d3
	av = as
	goto D
a6:
	d2 = base.I32_rotr(x&3, int32(8))
	bi = 2
	Y = X
	au = at + int32(uint32(d2<<5&1073741824|d2<<7)>>29) + int32(uint32(x)>>1)&bi + int32(uint32(x)>>(uint(bi)%32))&bi
	av = base.B2i32(X == 0) | as
	goto D
aZ:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(dW)+8)) = fB
	f6 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = f6
	m.G0 = j + 16
	goto a3
}
func Fn56(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var df, ht, g, dg, am, hu, dh, L, hv, an, hw, s, bz, di, dj, hx int32
	var dk, bA, dl, bB, hy, hz, hA, hB, bC, bD, bE, ao, q, dm, j, bF int32
	var n, hC, dn, do, dp, dq, bG, ap, hD, aq, hE, hF, hG, bH, bI, dr int32
	var ds, dt, du, bJ, hH, dv, dw, t, dx, dy, hI, hJ, dz, dA, ar, as int32
	var dB, hK, dC, dD, dE, hL, hM, dF, dG, at, dH, hN, u, bK, dI, dJ int32
	var hO, dK, bL, dL, bM, hP, hQ, hR, hS, hT, dM, T, dN, hU, hV, v int32
	var hW, w, bN, dO, dP, hX, dQ, bO, dR, bP, hY, hZ, h0, h1, h2, h3 int32
	var dS, au, dT, h4, x, bQ, dU, dV, h5, dW, bR, dX, bS, h6, h7, h8 int32
	var h9, ia, dY, U, dZ, ib, ic, y, bT, d0, d1, id, d2, bU, d3, bV int32
	var ie, ig, ih, ii, ij, ik, av, d4, bW, il, aw, d5, bX, im, ax, b int32
	var c, ay, f, r, o, V, z, W, az, X, A, N, d6, aA, aB, in int32
	var d7, d8, aC, io, d9, ea, eb, aD, ec, ed, ee, ef, eg, eh, bY, aE int32
	var aF, ip, ei, bZ, aG, Y, iq, O, b0, aH, aI, b1, k, l, b2, p int32
	var ir, ej, ek, el, em, b3, aJ, is, aK, it, iu, iv, b4, b5, en, eo int32
	var ep, eq, b6, iw, er, es, P, et, eu, ix, iy, ev, ew, aL, aM, ex int32
	var iz, ey, ez, eA, iA, iB, eB, iC, aN, aO, iD, B, b7, eC, eD, iE int32
	var eE, b8, eF, b9, iF, iG, iH, iI, iJ, aP, iK, ca, eG, cb, eH, C int32
	var aQ, d, eI, Z, D, Q, aR, iL, eJ, eK, aS, aT, iM, eL, eM, eN int32
	var eO, aU, eP, eQ, eR, eS, eT, eU, cc, aV, aW, iN, eV, cd, aX, aa int32
	var iO, eW, eX, aY, ab, ac, aZ, e, h, ce, cf, cg, eY, ch, eZ, e0 int32
	var e1, e2, e3, ci, a0, iP, a1, iQ, iR, iS, e4, cj, e5, e6, e7, ck int32
	var e8, iT, e9, fa, fb, fc, fd, cl, iU, fe, iV, ff, iW, a2, ad, cm int32
	var ae, fg, af, cn, fh, fi, R, fj, fk, a3, a4, a5, a6, fl, fm, fn int32
	var fo, fp, co, fq, fr, cp, fs, ft, fu, fv, fw, a7, fx, fy, fz, fA int32
	var cq, a8, iX, a9, iY, iZ, i0, cr, cs, fB, fC, ct, fD, fE, i1, fF int32
	var fG, ba, fH, fI, fJ, fK, fL, cu, bb, i2, bc, i3, i4, i5, cv, cw int32
	var fM, fN, cx, fO, fP, i6, fQ, fR, bd, i, cy, cz, cA, fS, cB, fT int32
	var fU, fV, fW, fX, cC, be, i7, bf, i8, i9, ja, fY, cD, fZ, f0, f1 int32
	var cE, f2, jb, f3, f4, f5, f6, f7, cF, jc, f8, jd, f9, je, bg, ag int32
	var cG, ah, ga, ai, cH, gb, gc, S, gd, ge, bh, bi, bj, bk, gf, gg int32
	var gh, gi, gj, cI, gk, gl, cJ, gm, gn, gp, gq, gr, bl, gs, gt, gu int32
	var gv, cK, bm, jf, bn, jg, jh, ji, cL, cM, gw, gx, cN, gy, gz, jj int32
	var gA, gB, bo, gC, gD, gE, gF, gG, cO, bp, jk, bq, jl, jm, jn, cP int32
	var cQ, gH, gI, gJ, cR, gK, jo, gL, gM, br, gN, bs, gO, jp, E, cS int32
	var gP, gQ, jq, gR, cT, gS, cU, jr, js, jt, ju, jv, gT, aj, gU, jw int32
	var jx, F, cV, gV, gW, jy, gX, cW, gY, cX, jz, jA, jB, jC, jD, jE int32
	var bt, gZ, cY, g0, bu, g1, jF, G, cZ, g2, g3, jG, g4, c0, g5, c1 int32
	var jH, jI, jJ, jK, jL, jM, g6, c2, jN, ak, bv, jO, H, c3, g7, g8 int32
	var jP, g9, c4, ha, c5, jQ, jR, jS, jT, jU, jV, bw, hb, c6, hc, hd int32
	var bx, he, jW, I, c7, hf, hg, jX, hh, c8, hi, c9, jY, jZ, j0, j1 int32
	var j2, hj, al, hk, j3, hl, J, j4, K, da, hm, hn, j5, ho, db, hp int32
	var dc, j6, j7, j8, j9, ka, kb, by, hq, dd, kc, hr, hs, de int32
	df = 0
	ht = m.G0
	g = ht - 16
	m.G0 = g
	dg = 2
	am = Fn1865(m, dg)
	a = m.M
	if am == 0 {
		goto V
	}
	hu = 8224
	*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(hu)
	dh = 2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dh
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		bE = dg
		ao = am
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = g + 4
	hw = m.G0
	s = hw - 16
	m.G0 = s
	bz = L + 2
	if uint32(L) <= uint32(bz) {
		goto W
	}
	di = 0
	Fn27(m, di, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = de + 16
	return
v:
	Fn1868(m, hs)
	a = m.M
	de = hr
	goto c
w:
	hd = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hd != bx {
		hj = hd
		goto x
	}
	he = 1
	jW = m.G0
	I = jW - 16
	m.G0 = I
	c7 = he + bx
	if uint32(he) <= uint32(c7) {
		goto X
	}
	hf = 0
	Fn27(m, hf, hf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn34(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = bE + L
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dm == 0 {
		goto Y
	}
	j = g + 4
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(n) < 16 {
		goto Z
	}
	hC = Fn110(m, bF, n)
	a = m.M
	t = hC
d:
	if 19 < uint32(t) {
		goto aa
	}
	dx = 20 - t
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(dx) <= uint32(dy-n) {
		dz = n
		dA = dy
		goto ab
	}
	Fn54(m, j, n, dx)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(j)))
	hJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dz = hJ
	dA = hI
ab:
	ar = dz
	as = dA
	dB = t + -20
ac:
	if ar != as {
		dC = as
		goto ad
	}
	Fn54(m, j, as, 1)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(j)))
	dC = hK
ad:
	dD = 1
	dE = ar + dD
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = 32
	*(*uint8)(unsafe.Add(a, uint32(hL+ar))) = uint8(hM)
	dF = dB + dD
	if dF != 0 {
		ar = dE
		as = dC
		dB = dF
		goto ac
	}
aa:
	if uint32(t) < 20 {
		goto y
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dG != at {
		dM = dG
		goto z
	}
	dH = 1
	hN = m.G0
	u = hN - 16
	m.G0 = u
	bK = dH + at
	if uint32(dH) <= uint32(bK) {
		goto ae
	}
	dI = 0
	Fn27(m, dI, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L == 0 {
		bE = bC
		ao = bD
		goto b
	}
	base.MemoryCopy(m, bD+bC, hv, L)
	bE = bC
	ao = bD
	goto b
W:
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	hx = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dk = dj << 1
	if uint32(bz) < uint32(dk) {
		goto ag
	}
	bA = bz
ah:
	dl = 8
	if uint32(dl) < uint32(bA) {
		goto ai
	}
	bB = dl
aj:
	Fn55(m, s+4, dj, hx, bB)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hy != 1 {
		goto ak
	}
	hz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, hz, hA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bA = dk
	goto ah
ai:
	bB = bA
	goto aj
ak:
	hB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = hB
	m.G0 = s + 16
	goto af
y:
	im = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = 0
	b = l0
	c = g
	ay = ax
	f = dm
	r = im
	o = ax
	V = ax
	z = ax
	W = df
	az = df
e:
	if ay&1 != 0 {
		goto al
	}
	if V&1 != 0 {
		goto w
	}
	if uint32(f) < uint32(z) {
		O = z
		goto a
	}
	X = z
am:
	A = r + X
	N = f - X
	if 7 < uint32(N) {
		goto an
	}
	if f != X {
		goto ao
	}
	O = f
a:
	b0 = 1
	aH = o
	aI = O
	b1 = r + o
	k = f - o
A:
	l = c + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(p) < 16 {
		goto ap
	}
	ir = Fn110(m, b2, p)
	a = m.M
	P = ir
f:
	if 19 < uint32(P) {
		goto aq
	}
	et = 20 - P
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(et) <= uint32(eu-p) {
		ev = p
		ew = eu
		goto ar
	}
	Fn54(m, l, p, et)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(l)))
	iy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ev = iy
	ew = ix
ar:
	aL = ev
	aM = ew
	ex = P + -20
as:
	if aL != aM {
		ey = aM
		goto at
	}
	Fn54(m, l, aM, 1)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(l)))
	ey = iz
at:
	ez = 1
	eA = aL + ez
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eA
	iA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iB = 32
	*(*uint8)(unsafe.Add(a, uint32(iA+aL))) = uint8(iB)
	eB = ex + ez
	if eB != 0 {
		aL = eA
		aM = ey
		ex = eB
		goto as
	}
aq:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) <= uint32(iC-aN) {
		goto au
	}
	aO = c + 4
	iD = m.G0
	B = iD - 16
	m.G0 = B
	b7 = k + aN
	if uint32(k) <= uint32(b7) {
		goto av
	}
	eC = 0
	Fn27(m, eC, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bX + v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto y
B:
	if v == 0 {
		bX = aw
		goto g
	}
	base.MemoryCopy(m, d5+aw, hV, v)
	bX = aw
	goto g
aw:
	if v == 0 {
		bX = T
		goto g
	}
	aw = T
	d5 = dN
	goto B
Y:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dS != au {
		dY = dS
		goto C
	}
	dT = 1
	h4 = m.G0
	x = h4 - 16
	m.G0 = x
	bQ = dT + au
	if uint32(dT) <= uint32(bQ) {
		goto ax
	}
	dU = 0
	Fn27(m, dU, dU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if n == 0 {
		t = 0
		goto d
	}
	dn = n & 3
	do = 0
	if uint32(n) < 4 {
		dr = do
		ds = do
		goto ay
	}
	dp = 0
	dq = dp
	bG = dp
az:
	ap = bF + bG
	hD = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	aq = -65
	hE = int32(*(*int8)(unsafe.Add(a, uint32(ap+1))))
	hF = int32(*(*int8)(unsafe.Add(a, uint32(ap+2))))
	hG = int32(*(*int8)(unsafe.Add(a, uint32(ap+3))))
	bH = dq + base.B2i32(aq < hD) + base.B2i32(aq < hE) + base.B2i32(aq < hF) + base.B2i32(aq < hG)
	bI = bG + 4
	if n&12 != bI {
		dq = bH
		bG = bI
		goto az
	}
	if dn == 0 {
		t = bH
		goto d
	}
	dr = bH
	ds = bI
ay:
	dt = dr
	du = dn
	bJ = bF + ds
aA:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	dv = dt + base.B2i32(-65 < hH)
	dw = du + -1
	if dw != 0 {
		dt = dv
		du = dw
		bJ = bJ + 1
		goto aA
	}
	t = dv
	goto d
z:
	T = at + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hU = 10
	*(*uint8)(unsafe.Add(a, uint32(dN+at))) = uint8(hU)
	hV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(v) <= uint32(dM-T) {
		goto aw
	}
	hW = m.G0
	w = hW - 16
	m.G0 = w
	bN = v + T
	if uint32(v) <= uint32(bN) {
		goto aB
	}
	dO = 0
	Fn27(m, dO, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = hT
	goto z
ae:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = dJ << 1
	if uint32(bK) < uint32(dK) {
		goto aD
	}
	bL = bK
aE:
	dL = 8
	if uint32(dL) < uint32(bL) {
		goto aF
	}
	bM = dL
aG:
	Fn55(m, u+4, dJ, hO, bM)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if hP != 1 {
		goto aH
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, hQ, hR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bL = dK
	goto aE
aF:
	bM = bL
	goto aG
aH:
	hS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hS
	m.G0 = u + 16
	goto aC
aI:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = h3
	d5 = h2
	goto B
aB:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = dP << 1
	if uint32(bN) < uint32(dQ) {
		goto aJ
	}
	bO = bN
aK:
	dR = 8
	if uint32(dR) < uint32(bO) {
		goto aL
	}
	bP = dR
aM:
	Fn55(m, w+4, dP, hX, bP)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hY != 1 {
		goto aN
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, hZ, h0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bO = dQ
	goto aK
aL:
	bP = bO
	goto aM
aN:
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h1
	m.G0 = w + 16
	goto aI
C:
	U = au + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = 10
	*(*uint8)(unsafe.Add(a, uint32(dZ+au))) = uint8(ib)
	if uint32(q) <= uint32(dY-U) {
		goto aO
	}
	ic = m.G0
	y = ic - 16
	m.G0 = y
	bT = q + U
	if uint32(q) <= uint32(bT) {
		goto aP
	}
	d0 = 0
	Fn27(m, d0, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = ia
	goto C
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dW = dV << 1
	if uint32(bQ) < uint32(dW) {
		goto aR
	}
	bR = bQ
aS:
	dX = 8
	if uint32(dX) < uint32(bR) {
		goto aT
	}
	bS = dX
aU:
	Fn55(m, x+4, dV, h5, bS)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if h6 != 1 {
		goto aV
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, h7, h8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bR = dW
	goto aS
aT:
	bS = bR
	goto aU
aV:
	h9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h9
	m.G0 = x + 16
	goto aQ
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW + q
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if il != 0 {
		hr = g
		hs = ao
		goto v
	}
	de = g
	goto c
D:
	if q == 0 {
		bW = av
		goto h
	}
	base.MemoryCopy(m, d4+av, ao, q)
	bW = av
	goto h
aO:
	if q == 0 {
		bW = U
		goto h
	}
	av = U
	d4 = dZ
	goto D
aW:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = ik
	d4 = ij
	goto D
aP:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = d1 << 1
	if uint32(bT) < uint32(d2) {
		goto aX
	}
	bU = bT
aY:
	d3 = 8
	if uint32(d3) < uint32(bU) {
		goto aZ
	}
	bV = d3
a0:
	Fn55(m, y+4, d1, id, bV)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ie != 1 {
		goto a1
	}
	ig = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, ig, ih)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bU = d2
	goto aY
aZ:
	bV = bU
	goto a0
a1:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ii
	m.G0 = y + 16
	goto aW
al:
	if W == 0 {
		goto w
	}
	b0 = V
	aH = o
	aI = z
	b1 = W
	k = az
	goto A
a2:
	O = Y
	goto a
i:
	aG = X + bZ
	Y = aG + 1
	if uint32(f) <= uint32(aG) {
		goto E
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(r+aG))))
	if iq != 32 {
		goto E
	}
	b0 = 0
	aH = Y
	aI = Y
	b1 = r + o
	k = aG - o
	goto A
j:
	if N != aE {
		goto a3
	}
	O = f
	goto a
F:
	aD = ea
a4:
	ec = 16843008
	ed = A + aD
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = 538976288
	eg = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	eh = -2139062144
	if (ec-(ee^ef)|ee)&(ec-(eg^ef)|eg)&eh != eh {
		aE = aD
		goto j
	}
	bY = aD + 8
	if uint32(bY) <= uint32(eb) {
		aD = bY
		goto a4
	}
	aE = bY
	goto j
a5:
	ea = 0
	eb = N + -8
	goto F
ao:
	aC = 0
a6:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(A+aC))))
	if io == 32 {
		bZ = aC
		goto i
	}
	d9 = aC + 1
	if N != d9 {
		aC = d9
		goto a6
	}
	O = f
	goto a
an:
	d6 = (A + 3) & -4
	if d6 == A {
		goto a5
	}
	aA = d6 - A
	aB = 0
a7:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(A+aB))))
	if in == 32 {
		bZ = aB
		goto i
	}
	d7 = aB + 1
	if aA != d7 {
		aB = d7
		goto a7
	}
	d8 = N + -8
	if uint32(d8) < uint32(aA) {
		aE = aA
		goto j
	}
	ea = aA
	eb = d8
	goto F
a3:
	aF = aE
a8:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(A+aF))))
	if ip != 32 {
		goto a9
	}
	bZ = aF
	goto i
ba:
	O = f
	goto a
a9:
	ei = aF + 1
	if N != ei {
		aF = ei
		goto a8
	}
	goto ba
E:
	if uint32(Y) <= uint32(f) {
		X = Y
		goto am
	}
	goto a2
ap:
	if p == 0 {
		P = 0
		goto f
	}
	ej = p & 3
	ek = 0
	if uint32(p) < 4 {
		en = ek
		eo = ek
		goto bb
	}
	el = 0
	em = el
	b3 = el
bc:
	aJ = b2 + b3
	is = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	aK = -65
	it = int32(*(*int8)(unsafe.Add(a, uint32(aJ+1))))
	iu = int32(*(*int8)(unsafe.Add(a, uint32(aJ+2))))
	iv = int32(*(*int8)(unsafe.Add(a, uint32(aJ+3))))
	b4 = em + base.B2i32(aK < is) + base.B2i32(aK < it) + base.B2i32(aK < iu) + base.B2i32(aK < iv)
	b5 = b3 + 4
	if p&12 != b5 {
		em = b4
		b3 = b5
		goto bc
	}
	if ej == 0 {
		P = b4
		goto f
	}
	en = b4
	eo = b5
bb:
	ep = en
	eq = ej
	b6 = b2 + eo
bd:
	iw = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	er = ep + base.B2i32(-65 < iw)
	es = eq + -1
	if es != 0 {
		ep = er
		eq = es
		b6 = b6 + 1
		goto bd
	}
	P = er
	goto f
k:
	eG = ca + k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eG
	cb = 1
	eH = 0
	if b0&cb != 0 {
		ay = cb
		o = aH
		V = cb
		z = aI
		W = eH
		az = k
		goto e
	}
	C = aH
	aQ = aI
	d = eG
be:
	eI = 1
	if uint32(f) < uint32(aQ) {
		eW = aQ
		goto G
	}
	Z = aQ
bf:
	D = r + Z
	Q = f - Z
	if 7 < uint32(Q) {
		goto bg
	}
	if f == Z {
		goto H
	}
	aR = 0
bh:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(D+aR))))
	if iL == 32 {
		cd = aR
		goto l
	}
	eJ = aR + 1
	if Q != eJ {
		aR = eJ
		goto bh
	}
bi:
	eX = 1
bj:
	aY = eX
	ab = f
	ac = C
	aZ = f
I:
	e = aZ - C
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < 16 {
		goto bk
	}
	ce = (h + 3) & -4
	cf = ce - h
	if uint32(d) < uint32(cf) {
		goto J
	}
	cg = d - cf
	eY = int32(uint32(cg) >> 2)
	if eY == 0 {
		goto J
	}
	ch = cg & 3
	eZ = 0
	if ce == h {
		fc = eZ
		goto bl
	}
	e0 = 0
	e1 = h - ce
	if 4294967292 < uint32(e1) {
		e5 = e0
		e6 = e0
		goto bm
	}
	e2 = 0
	e3 = e2
	ci = e2
bn:
	a0 = h + ci
	iP = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	a1 = -65
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(a0+1))))
	iR = int32(*(*int8)(unsafe.Add(a, uint32(a0+2))))
	iS = int32(*(*int8)(unsafe.Add(a, uint32(a0+3))))
	e4 = e3 + base.B2i32(a1 < iP) + base.B2i32(a1 < iQ) + base.B2i32(a1 < iR) + base.B2i32(a1 < iS)
	cj = ci + 4
	if cj != 0 {
		e3 = e4
		ci = cj
		goto bn
	}
	e5 = e4
	e6 = cj
bm:
	e7 = e5
	ck = h + e6
	e8 = e1
bo:
	iT = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	e9 = e7 + base.B2i32(-65 < iT)
	fa = 1
	fb = e8 + fa
	if fb != 0 {
		e7 = e9
		ck = ck + fa
		e8 = fb
		goto bo
	}
	fc = e9
bl:
	fd = h + cf
	if ch == 0 {
		a2 = eZ
		goto m
	}
	cl = fd + cg&2147483644
	iU = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	fe = base.B2i32(-65 < iU)
	if ch == 1 {
		a2 = fe
		goto m
	}
	iV = int32(*(*int8)(unsafe.Add(a, uint32(cl)+1)))
	ff = fe + base.B2i32(-65 < iV)
	if ch == 2 {
		a2 = ff
		goto m
	}
	iW = int32(*(*int8)(unsafe.Add(a, uint32(cl)+2)))
	a2 = ff + base.B2i32(-65 < iW)
m:
	ad = eY
	cm = a2 + fc
	ae = fd
bp:
	if ad == 0 {
		ba = cm
		goto n
	}
	fg = 192
	if uint32(ad) < uint32(fg) {
		goto bq
	}
	af = fg
br:
	cn = af & 3
	fh = af << 2
	fi = fh & 1008
	if fi != 0 {
		goto bs
	}
	co = 0
bt:
	fq = 16711935
	fr = int32(uint32((int32(uint32(co)>>8)&fq+co&fq)*65537)>>16) + cm
	if cn == 0 {
		ad = ad - af
		cm = fr
		ae = ae + fh
		goto bp
	}
	cp = ae + af&252<<2
	fs = *(*int32)(unsafe.Add(a, uint32(cp)))
	ft = (int32(uint32(fs^-1)>>7) | int32(uint32(fs)>>6)) & 16843009
	if cn == 1 {
		a7 = ft
		goto K
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fv = (int32(uint32(fu^-1)>>7)|int32(uint32(fu)>>6))&16843009 + ft
	if cn == 2 {
		a7 = fv
		goto K
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	a7 = (int32(uint32(fw^-1)>>7)|int32(uint32(fw)>>6))&16843009 + fv
K:
	ba = int32(uint32((int32(uint32(a7)>>8)&459007+a7&16711935)*65537)>>16) + fr
n:
	fH = ba
bu:
	bd = fH
o:
	i = r + C
	if uint32(e) < 16 {
		goto bv
	}
	cy = (i + 3) & -4
	cz = cy - i
	if uint32(e) < uint32(cz) {
		goto L
	}
	cA = e - cz
	fS = int32(uint32(cA) >> 2)
	if fS == 0 {
		goto L
	}
	cB = cA & 3
	fT = 0
	if cy == i {
		f6 = fT
		goto bw
	}
	fU = 0
	fV = i - cy
	if 4294967292 < uint32(fV) {
		fZ = fU
		f0 = fU
		goto bx
	}
	fW = 0
	fX = fW
	cC = fW
by:
	be = i + cC
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	bf = -65
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(be+1))))
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(be+2))))
	ja = int32(*(*int8)(unsafe.Add(a, uint32(be+3))))
	fY = fX + base.B2i32(bf < i7) + base.B2i32(bf < i8) + base.B2i32(bf < i9) + base.B2i32(bf < ja)
	cD = cC + 4
	if cD != 0 {
		fX = fY
		cC = cD
		goto by
	}
	fZ = fY
	f0 = cD
bx:
	f1 = fZ
	cE = i + f0
	f2 = fV
bz:
	jb = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	f3 = f1 + base.B2i32(-65 < jb)
	f4 = 1
	f5 = f2 + f4
	if f5 != 0 {
		f1 = f3
		cE = cE + f4
		f2 = f5
		goto bz
	}
	f6 = f3
bw:
	f7 = i + cz
	if cB == 0 {
		bg = fT
		goto p
	}
	cF = f7 + cA&2147483644
	jc = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	f8 = base.B2i32(-65 < jc)
	if cB == 1 {
		bg = f8
		goto p
	}
	jd = int32(*(*int8)(unsafe.Add(a, uint32(cF)+1)))
	f9 = f8 + base.B2i32(-65 < jd)
	if cB == 2 {
		bg = f9
		goto p
	}
	je = int32(*(*int8)(unsafe.Add(a, uint32(cF)+2)))
	bg = f9 + base.B2i32(-65 < je)
p:
	ag = fS
	cG = bg + f6
	ah = f7
bA:
	if ag == 0 {
		bo = cG
		goto q
	}
	ga = 192
	if uint32(ag) < uint32(ga) {
		goto bB
	}
	ai = ga
bC:
	cH = ai & 3
	gb = ai << 2
	gc = gb & 1008
	if gc != 0 {
		goto bD
	}
	cI = 0
bE:
	gk = 16711935
	gl = int32(uint32((int32(uint32(cI)>>8)&gk+cI&gk)*65537)>>16) + cG
	if cH == 0 {
		ag = ag - ai
		cG = gl
		ah = ah + gb
		goto bA
	}
	cJ = ah + ai&252<<2
	gm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gn = (int32(uint32(gm^-1)>>7) | int32(uint32(gm)>>6)) & 16843009
	if cH == 1 {
		bl = gn
		goto M
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	gq = (int32(uint32(gp^-1)>>7)|int32(uint32(gp)>>6))&16843009 + gn
	if cH == 2 {
		bl = gq
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	bl = (int32(uint32(gr^-1)>>7)|int32(uint32(gr)>>6))&16843009 + gq
M:
	bo = int32(uint32((int32(uint32(bl)>>8)&459007+bl&16711935)*65537)>>16) + gl
q:
	gC = bo
bF:
	br = gC
r:
	if 4294967214 < uint32(bd+br+-80) {
		goto bG
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gN != bs {
		gT = gN
		goto N
	}
	gO = 1
	jp = m.G0
	E = jp - 16
	m.G0 = E
	cS = gO + bs
	if uint32(gO) <= uint32(cS) {
		goto bH
	}
	gP = 0
	Fn27(m, gP, gP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if k == 0 {
		ca = aP
		goto k
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, iK+aP, b1, k)
	ca = aP
	goto k
au:
	if k == 0 {
		ca = aN
		goto k
	}
	aP = aN
	goto O
bI:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = iJ
	goto O
av:
	eD = *(*int32)(unsafe.Add(a, uint32(aO)))
	iE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eE = eD << 1
	if uint32(b7) < uint32(eE) {
		goto bJ
	}
	b8 = b7
bK:
	eF = 8
	if uint32(eF) < uint32(b8) {
		goto bL
	}
	b9 = eF
bM:
	Fn55(m, B+4, eD, iE, b9)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if iF != 1 {
		goto bN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, iG, iH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	b8 = eE
	goto bK
bL:
	b9 = b8
	goto bM
bN:
	iI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b9
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = iI
	m.G0 = B + 16
	goto bI
bO:
	ay = 1
	o = ac
	V = 1
	z = ab
	W = eH
	az = e
	goto e
G:
	aY = eI
	ab = eW
	ac = C
	aZ = f
	goto I
bP:
	eW = aa
	goto G
l:
	aX = cd + Z
	aa = aX + 1
	if uint32(f) <= uint32(aX) {
		goto P
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(r+aX))))
	if iO != 32 {
		goto P
	}
	aY = 0
	ab = aa
	ac = aa
	aZ = aX
	goto I
bQ:
	aW = aV
bR:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(D+aW))))
	if iN != 32 {
		goto bS
	}
	cd = aW
	goto l
H:
	eX = eI
	goto bj
bg:
	eK = (D + 3) & -4
	if eK == D {
		goto bT
	}
	aS = eK - D
	aT = 0
bU:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(D+aT))))
	if iM == 32 {
		cd = aT
		goto l
	}
	eL = aT + 1
	if aS != eL {
		aT = eL
		goto bU
	}
	eM = Q + -8
	if uint32(eM) < uint32(aS) {
		aV = aS
		goto Q
	}
	eN = aS
	eO = eM
bV:
	aU = eN
bW:
	eP = 16843008
	eQ = D + aU
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = 538976288
	eT = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	eU = -2139062144
	if (eP-(eR^eS)|eR)&(eP-(eT^eS)|eT)&eU != eU {
		aV = aU
		goto Q
	}
	cc = aU + 8
	if uint32(cc) <= uint32(eO) {
		aU = cc
		goto bW
	}
	aV = cc
Q:
	if Q != aV {
		goto bQ
	}
	goto H
bT:
	eN = 0
	eO = Q + -8
	goto bV
bS:
	eV = aW + 1
	if Q != eV {
		aW = eV
		goto bR
	}
	goto bi
P:
	if uint32(aa) <= uint32(f) {
		Z = aa
		goto bf
	}
	goto bP
bk:
	if d != 0 {
		goto bX
	}
	bd = 0
	goto o
J:
	if d != 0 {
		goto bY
	}
	fH = 0
	goto bu
bq:
	af = ad
	goto br
bs:
	R = ae
	fj = 0
bZ:
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = -1
	a4 = 7
	a5 = 6
	a6 = 16843009
	fl = *(*int32)(unsafe.Add(a, uint32(R+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(R+8)))
	fn = *(*int32)(unsafe.Add(a, uint32(R+12)))
	fo = (int32(uint32(fk^a3)>>(uint(a4)%32))|int32(uint32(fk)>>(uint(a5)%32)))&a6 + fj + (int32(uint32(fl^a3)>>(uint(a4)%32))|int32(uint32(fl)>>(uint(a5)%32)))&a6 + (int32(uint32(fm^a3)>>(uint(a4)%32))|int32(uint32(fm)>>(uint(a5)%32)))&a6 + (int32(uint32(fn^a3)>>(uint(a4)%32))|int32(uint32(fn)>>(uint(a5)%32)))&a6
	fp = R + 16
	if fp != ae+fi {
		R = fp
		fj = fo
		goto bZ
	}
	co = fo
	goto bt
bY:
	fx = d & 3
	fy = 0
	if uint32(d) < 4 {
		fB = fy
		fC = fy
		goto b0
	}
	fz = 0
	fA = fz
	cq = fz
b1:
	a8 = h + cq
	iX = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	a9 = -65
	iY = int32(*(*int8)(unsafe.Add(a, uint32(a8+1))))
	iZ = int32(*(*int8)(unsafe.Add(a, uint32(a8+2))))
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(a8+3))))
	cr = fA + base.B2i32(a9 < iX) + base.B2i32(a9 < iY) + base.B2i32(a9 < iZ) + base.B2i32(a9 < i0)
	cs = cq + 4
	if d&-4 != cs {
		fA = cr
		cq = cs
		goto b1
	}
	if fx == 0 {
		ba = cr
		goto n
	}
	fB = cr
	fC = cs
b0:
	ct = h + fC
	fD = fx
	fE = fB
b2:
	i1 = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	fF = fE + base.B2i32(-65 < i1)
	fG = fD + -1
	if fG != 0 {
		ct = ct + 1
		fD = fG
		fE = fF
		goto b2
	}
	ba = fF
	goto n
bX:
	fI = d & 3
	fJ = 0
	if uint32(d) < 4 {
		fM = fJ
		fN = fJ
		goto b3
	}
	fK = 0
	fL = fK
	cu = fK
b4:
	bb = h + cu
	i2 = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	bc = -65
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(bb+1))))
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(bb+2))))
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(bb+3))))
	cv = fL + base.B2i32(bc < i2) + base.B2i32(bc < i3) + base.B2i32(bc < i4) + base.B2i32(bc < i5)
	cw = cu + 4
	if d&12 != cw {
		fL = cv
		cu = cw
		goto b4
	}
	if fI == 0 {
		bd = cv
		goto o
	}
	fM = cv
	fN = cw
b3:
	cx = h + fN
	fO = fI
	fP = fM
b5:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	fQ = fP + base.B2i32(-65 < i6)
	fR = fO + -1
	if fR != 0 {
		cx = cx + 1
		fO = fR
		fP = fQ
		goto b5
	}
	bd = fQ
	goto o
bv:
	if e != 0 {
		goto b6
	}
	br = 0
	goto r
L:
	if e != 0 {
		goto b7
	}
	gC = 0
	goto bF
bB:
	ai = ag
	goto bC
bD:
	S = ah
	gd = 0
b8:
	ge = *(*int32)(unsafe.Add(a, uint32(S)))
	bh = -1
	bi = 7
	bj = 6
	bk = 16843009
	gf = *(*int32)(unsafe.Add(a, uint32(S+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(S+8)))
	gh = *(*int32)(unsafe.Add(a, uint32(S+12)))
	gi = (int32(uint32(ge^bh)>>(uint(bi)%32))|int32(uint32(ge)>>(uint(bj)%32)))&bk + gd + (int32(uint32(gf^bh)>>(uint(bi)%32))|int32(uint32(gf)>>(uint(bj)%32)))&bk + (int32(uint32(gg^bh)>>(uint(bi)%32))|int32(uint32(gg)>>(uint(bj)%32)))&bk + (int32(uint32(gh^bh)>>(uint(bi)%32))|int32(uint32(gh)>>(uint(bj)%32)))&bk
	gj = S + 16
	if gj != ah+gc {
		S = gj
		gd = gi
		goto b8
	}
	cI = gi
	goto bE
b7:
	gs = e & 3
	gt = 0
	if uint32(e) < 4 {
		gw = gt
		gx = gt
		goto b9
	}
	gu = 0
	gv = gu
	cK = gu
ca:
	bm = i + cK
	jf = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	bn = -65
	jg = int32(*(*int8)(unsafe.Add(a, uint32(bm+1))))
	jh = int32(*(*int8)(unsafe.Add(a, uint32(bm+2))))
	ji = int32(*(*int8)(unsafe.Add(a, uint32(bm+3))))
	cL = gv + base.B2i32(bn < jf) + base.B2i32(bn < jg) + base.B2i32(bn < jh) + base.B2i32(bn < ji)
	cM = cK + 4
	if e&-4 != cM {
		gv = cL
		cK = cM
		goto ca
	}
	if gs == 0 {
		bo = cL
		goto q
	}
	gw = cL
	gx = cM
b9:
	cN = i + gx
	gy = gs
	gz = gw
cb:
	jj = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	gA = gz + base.B2i32(-65 < jj)
	gB = gy + -1
	if gB != 0 {
		cN = cN + 1
		gy = gB
		gz = gA
		goto cb
	}
	bo = gA
	goto q
b6:
	gD = e & 3
	gE = 0
	if 4294967292 < uint32(C-aZ) {
		gH = gE
		gI = gE
		goto cc
	}
	gF = 0
	gG = gF
	cO = gF
cd:
	bp = i + cO
	jk = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	bq = -65
	jl = int32(*(*int8)(unsafe.Add(a, uint32(bp+1))))
	jm = int32(*(*int8)(unsafe.Add(a, uint32(bp+2))))
	jn = int32(*(*int8)(unsafe.Add(a, uint32(bp+3))))
	cP = gG + base.B2i32(bq < jk) + base.B2i32(bq < jl) + base.B2i32(bq < jm) + base.B2i32(bq < jn)
	cQ = cO + 4
	if e&12 != cQ {
		gG = cP
		cO = cQ
		goto cd
	}
	if gD == 0 {
		br = cP
		goto r
	}
	gH = cP
	gI = cQ
cc:
	gJ = gH
	cR = r + (C + gI)
	gK = gD
ce:
	jo = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	gL = gJ + base.B2i32(-65 < jo)
	gM = gK + -1
	if gM != 0 {
		gJ = gL
		cR = cR + 1
		gK = gM
		goto ce
	}
	br = gL
	goto r
bG:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g0 != d {
		g6 = g0
		c2 = h
		goto R
	}
	bu = c + 4
	g1 = 1
	jF = m.G0
	G = jF - 16
	m.G0 = G
	cZ = g1 + d
	if uint32(g1) <= uint32(cZ) {
		goto cf
	}
	g2 = 0
	Fn27(m, g2, g2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aj = bs + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	gU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = 10
	*(*uint8)(unsafe.Add(a, uint32(gU+bs))) = uint8(jw)
	if uint32(d) <= uint32(gT-aj) {
		goto cg
	}
	jx = m.G0
	F = jx - 16
	m.G0 = F
	cV = d + aj
	if uint32(d) <= uint32(cV) {
		goto ch
	}
	gV = 0
	Fn27(m, gV, gV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	jv = *(*int32)(unsafe.Add(a, uint32(b)))
	gT = jv
	goto N
bH:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gR = gQ << 1
	if uint32(cS) < uint32(gR) {
		goto cj
	}
	cT = cS
ck:
	gS = 8
	if uint32(gS) < uint32(cT) {
		goto cl
	}
	cU = gS
cm:
	Fn55(m, E+4, gQ, jq, cU)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if jr != 1 {
		goto cn
	}
	js = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn27(m, js, jt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	cT = gR
	goto ck
cl:
	cU = cT
	goto cm
cn:
	ju = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ju
	m.G0 = E + 16
	goto ci
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cY + d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ay = 1
	o = ac
	V = aY
	z = ab
	W = i
	az = e
	goto e
S:
	if d == 0 {
		cY = bt
		goto s
	}
	base.MemoryCopy(m, gZ+bt, h, d)
	cY = bt
	goto s
cg:
	if d == 0 {
		cY = aj
		goto s
	}
	bt = aj
	gZ = gU
	goto S
co:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = jE
	gZ = jD
	goto S
ch:
	gW = *(*int32)(unsafe.Add(a, uint32(b)))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gX = gW << 1
	if uint32(cV) < uint32(gX) {
		goto cp
	}
	cW = cV
cq:
	gY = 8
	if uint32(gY) < uint32(cW) {
		goto cr
	}
	cX = gY
cs:
	Fn55(m, F+4, gW, jy, cX)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if jz != 1 {
		goto ct
	}
	jA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn27(m, jA, jB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	cW = gX
	goto cq
cr:
	cX = cW
	goto cs
ct:
	jC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	m.G0 = F + 16
	goto co
R:
	jN = 32
	*(*uint8)(unsafe.Add(a, uint32(c2+d))) = uint8(jN)
	ak = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	if uint32(e) <= uint32(g6-ak) {
		goto cu
	}
	bv = c + 4
	jO = m.G0
	H = jO - 16
	m.G0 = H
	c3 = e + ak
	if uint32(e) <= uint32(c3) {
		goto cv
	}
	g7 = 0
	Fn27(m, g7, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = jL
	c2 = jM
	goto R
cf:
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	jG = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g4 = g3 << 1
	if uint32(cZ) < uint32(g4) {
		goto cx
	}
	c0 = cZ
cy:
	g5 = 8
	if uint32(g5) < uint32(c0) {
		goto cz
	}
	c1 = g5
cA:
	Fn55(m, G+4, g3, jG, c1)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if jH != 1 {
		goto cB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn27(m, jI, jJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	c0 = g4
	goto cy
cz:
	c1 = c0
	goto cA
cB:
	jK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(bu))) = c1
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = jK
	m.G0 = G + 16
	goto cw
t:
	hc = c6 + e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hc
	if aY == 0 {
		C = ac
		aQ = ab
		d = hc
		goto be
	}
	goto bO
T:
	if e == 0 {
		c6 = bw
		goto t
	}
	base.MemoryCopy(m, hb+bw, i, e)
	c6 = bw
	goto t
cu:
	if e == 0 {
		c6 = ak
		goto t
	}
	bw = ak
	hb = c2
	goto T
cC:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = jV
	hb = jU
	goto T
cv:
	g8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	jP = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	g9 = g8 << 1
	if uint32(c3) < uint32(g9) {
		goto cD
	}
	c4 = c3
cE:
	ha = 8
	if uint32(ha) < uint32(c4) {
		goto cF
	}
	c5 = ha
cG:
	Fn55(m, H+4, g8, jP, c5)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if jQ != 1 {
		goto cH
	}
	jR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn27(m, jR, jS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	c4 = g9
	goto cE
cF:
	c5 = c4
	goto cG
cH:
	jT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(bv))) = c5
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = jT
	m.G0 = H + 16
	goto cC
x:
	al = bx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j3 = 10
	*(*uint8)(unsafe.Add(a, uint32(hk+bx))) = uint8(j3)
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(J) <= uint32(hj-al) {
		goto cI
	}
	j4 = m.G0
	K = j4 - 16
	m.G0 = K
	da = J + al
	if uint32(J) <= uint32(da) {
		goto cJ
	}
	hm = 0
	Fn27(m, hm, hm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)))
	hj = j2
	goto x
X:
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hh = hg << 1
	if uint32(c7) < uint32(hh) {
		goto cL
	}
	c8 = c7
cM:
	hi = 8
	if uint32(hi) < uint32(c8) {
		goto cN
	}
	c9 = hi
cO:
	Fn55(m, I+4, hg, jX, c9)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if jY != 1 {
		goto cP
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn27(m, jZ, j0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	c8 = hh
	goto cM
cN:
	c9 = c8
	goto cO
cP:
	j1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j1
	m.G0 = I + 16
	goto cK
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd + J
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if kc == 0 {
		de = c
		goto c
	}
	hr = c
	hs = hl
	goto v
U:
	if J == 0 {
		dd = by
		goto u
	}
	base.MemoryCopy(m, hq+by, hl, J)
	dd = by
	goto u
cI:
	if J == 0 {
		dd = al
		goto u
	}
	by = al
	hq = hk
	goto U
cQ:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = kb
	hq = ka
	goto U
cJ:
	hn = *(*int32)(unsafe.Add(a, uint32(b)))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = hn << 1
	if uint32(da) < uint32(ho) {
		goto cR
	}
	db = da
cS:
	hp = 8
	if uint32(hp) < uint32(db) {
		goto cT
	}
	dc = hp
cU:
	Fn55(m, K+4, hn, j5, dc)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if j6 != 1 {
		goto cV
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27(m, j7, j8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	db = ho
	goto cS
cT:
	dc = db
	goto cU
cV:
	j9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j9
	m.G0 = K + 16
	goto cQ
}
func Fn65(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cw, b, cx, cy, cz, cA, cB, cC, al, cD, cE, D, cF, a5, c, a6 int32
	var a7, a8, k, l, cG, K, a9, ba, bb, y, z, cH, cI, cJ, L, N int32
	var cK, n, am, bc, bd, cL, be, bf, an, ao, cM, cN, cO, cP, cQ, ap int32
	var bg, aq, E, cR, A, o, bh, bi, O, bj, cS, g, bk, bl, bm, ar int32
	var P, bn, h, bo, bp, bq, d, br, as, cT, bs, bt, at, bu, au, bv int32
	var cU, bw, B, e, bx, by, av, Q, aw, R, bz, cV, p, ax, bA, bB int32
	var cW, bC, bD, ay, az, cX, cY, cZ, c0, c1, c2, S, T, aA, U, bE int32
	var bF, V, aB, aC, F, c3, c4, bG, bH, bI, bJ, c5, bK, aD, bL, c6 int32
	var bM, aE, f, W, c7, X, Y, bN, c8, q, aF, bO, bP, c9, bQ, bR int32
	var aG, aH, da, db, dc, dd, de, Z, df, aI, C, aJ, aa, ab, dg, r int32
	var aK, bS, bT, dh, bU, bV, aL, aM, di, dj, dk, dl, dm, bW, bX, dn int32
	var bY, bZ, b0, G, b1, do, s, ac, b2, dp, t, aN, b3, b4, dq, b5 int32
	var b6, aO, aP, dr, ds, dt, du, dv, dw, b7, ad, aQ, b8, dx, H, I int32
	var dy, ae, af, dz, u, aR, b9, ca, dA, cb, cc, aS, aT, dB, dC, dD int32
	var dE, dF, cd, ce, dG, cf, dH, i, dI, dJ, j, dK, cg, ch, J, ci int32
	var cj, dL, v, ag, ck, dM, w, aU, cl, cm, dN, cn, co, aV, aW, dO int32
	var dP, dQ, dR, dS, dT, cp, ah, aX, cq, dU, aY, aZ, a0, ai, aj, dV int32
	var x, a1, cr, cs, dW, ct, cu, a2, a3, dX, dY, dZ, d0, ak, a4, d1 int32
	var d2, cv int32
	var d3 int64
	_ = cR
	cw = m.G0
	b = cw - 32
	m.G0 = b
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if cx == 3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1136332
	Fn62(m, b+20)
	a = m.M
C:
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if cy != 0 {
		goto D
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	switch cz {
	case 0:
		goto c
	default:
	case 2:
		goto E
	}
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if al != 255 {
		goto j
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cD != 255 {
		goto j
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if cE&255 == 0 {
		goto c
	}
j:
	D = Fn1865(m, 2)
	a = m.M
	if D == 0 {
		goto F
	}
	cF = 23323
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cF)
	a5 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if c != 0 {
		goto G
	}
	if al == 255 {
		goto H
	}
	bZ = D
	b0 = 2
	G = 2
I:
	Fn66(m, b+20, l1+16)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s) <= uint32(b0-G) {
		goto J
	}
	ac = b + 8
	b2 = 1
	dp = m.G0
	t = dp - 16
	m.G0 = t
	aN = s + G
	if uint32(s) <= uint32(aN) {
		goto K
	}
	b3 = 0
	Fn27(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = cv + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	cv = b
	goto k
D:
	cB = 0
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cC == cB {
		goto c
	}
	goto i
E:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if cA != 0 {
		goto i
	}
	goto c
l:
	d3 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d2 = 109
	*(*uint8)(unsafe.Add(a, uint32(d1+a4))) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4 + 1
	cv = ak
	goto k
m:
	ai = b + 8
	aj = 1
	dV = m.G0
	x = dV - 16
	m.G0 = x
	a1 = aj + a0
	if uint32(aj) <= uint32(a1) {
		goto L
	}
	cr = 0
	Fn27(m, cr, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if aY != aZ {
		ak = b
		a4 = aZ
		goto l
	}
	a0 = aY
	goto m
o:
	Fn67(m, b+20, ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(v) <= uint32(ch-J) {
		goto M
	}
	ag = b + 8
	ck = 1
	dM = m.G0
	w = dM - 16
	m.G0 = w
	aU = v + J
	if uint32(v) <= uint32(aU) {
		goto N
	}
	cl = 0
	Fn27(m, cl, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dJ = m.G0
	j = dJ - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1065932
	dK = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1065680
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dH = m.G0
	i = dH - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1065932
	dI = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1065680
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if dy == 255 {
		aY = H
		aZ = I
		goto n
	}
	if H != I {
		cd = H
		goto q
	}
	ae = b + 8
	af = 1
	dz = m.G0
	u = dz - 16
	m.G0 = u
	aR = af + H
	if uint32(af) <= uint32(aR) {
		goto Q
	}
	b9 = 0
	Fn27(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if E != -1 {
		goto R
	}
	bl = 1
	aE = bl
	f = 0
	W = bl
s:
	if bk != 0 {
		Fn1868(m, g)
		a = m.M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(f) <= uint32(c7-X) {
		goto S
	}
	Y = b + 8
	bN = 1
	c8 = m.G0
	q = c8 - 16
	m.G0 = q
	aF = f + X
	if uint32(f) <= uint32(aF) {
		goto T
	}
	bO = 0
	Fn27(m, bO, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn34(m, 1, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn34(m, 1, 2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bj = 2
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cS == 255 {
		a0 = bj
		goto m
	}
	cg = D
	ch = bj
	J = 2
	ci = l1 + 12
	goto o
G:
	if c&1 == 0 {
		goto V
	}
	k = 1066024
	l = 2
b:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	K = Fn1865(m, 8)
	a = m.M
	if K == 0 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cG)
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8
	ba = l
	bb = K
	y = a9
W:
	z = ba + -16
X:
	if z == 0 {
		goto Y
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))))
	if cH&c == 0 {
		z = z + 2
		goto X
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[15]))))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y != cJ {
		ap = bb
		goto t
	}
	L = b + 20
	N = 1
	cK = m.G0
	n = cK - 16
	m.G0 = n
	am = N + y
	if uint32(N) <= uint32(am) {
		goto Z
	}
	bc = 0
	Fn27(m, bc, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if c&64 != 0 {
		k = 1066026
		l = 4
		goto b
	}
	if c&2 != 0 {
		k = 1066028
		l = 6
		goto b
	}
	if c&4 != 0 {
		k = 1066030
		l = 8
		goto b
	}
	if c&8 != 0 {
		k = 1066032
		l = 10
		goto b
	}
	if c&16 != 0 {
		k = 1066034
		l = 12
		goto b
	}
	a6 = c & 32
	if a6 != 0 {
		goto aa
	}
	a7 = 16
ab:
	if a6 != 0 {
		goto ac
	}
	a8 = 1066038
ad:
	k = a8
	l = a7
	goto b
aa:
	a7 = 14
	goto ab
ac:
	a8 = 1066036
	goto ad
Y:
	aq = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cR = base.B2i32(E == -1)
	if E == -1 {
		goto ae
	}
	A = y
af:
	o = A << 3
	if 536870911 < uint32(A) {
		O = aq
		goto d
	}
	if 2147483644 < uint32(o) {
		O = aq
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto ag
	}
	g = 4
	bk = 0
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(ap+y))) = uint8(cI)
	bg = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	ba = z + 18
	bb = ap
	y = bg
	goto W
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = cQ
	goto t
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	cL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	be = 8
	bf = bd << 1
	if uint32(am) < uint32(bf) {
		goto ai
	}
	an = am
aj:
	if uint32(an) < uint32(be) {
		goto ak
	}
	ao = an
al:
	Fn64(m, n+4, bd, cL, ao, N, N)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cM != 1 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	an = bf
	goto aj
ak:
	ao = be
	goto al
am:
	cP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cP
	m.G0 = n + 16
	goto ah
ae:
	A = aq
	goto af
d:
	if O == 0 {
		goto an
	}
	Fn34(m, O, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	bi = Fn1865(m, o)
	a = m.M
	if bi != 0 {
		g = bi
		bk = A
		goto r
	}
	O = 4
	goto d
an:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if E == -1 {
		goto ao
	}
	bm = bh
ap:
	ar = 0
	P = g
aq:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ar))))
	switch bn {
	default:
		bo = 1
		bp = bn
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bp
	bq = ar + 1
	if A != bq {
		ar = bq
		P = P + 8
		goto aq
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+4)))
	br = o + -8
	as = d + int32(uint32(br)>>3)
	if uint32(as) < uint32(d) {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 8 {
		e = as
		goto v
	}
	bs = as
	bt = br
	at = g + 12
aA:
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bu + bs
	if uint32(au) < uint32(bu) {
		goto u
	}
	bv = bt + -8
	if bv == 0 {
		e = au
		goto v
	}
	bs = au
	bt = bv
	at = at + 8
	goto aA
ao:
	bm = 1
	goto ap
a:
	bo = h
	bp = 1
	goto az
ay:
	h = 1065807
	goto a
ax:
	h = 1065806
	goto a
aw:
	h = 1065805
	goto a
av:
	h = 1065804
	goto a
au:
	h = 1065803
	goto a
at:
	h = 1065802
	goto a
as:
	h = 1065801
	goto a
ar:
	h = 1065800
	goto a
v:
	bx = 0
	if e < bx {
		av = bx
		goto w
	}
	if e != 0 {
		goto aB
	}
	Q = 1
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if uint32(d) <= uint32(e) {
		goto aD
	}
	R = b + 20
	bz = 1
	cV = m.G0
	p = cV - 16
	m.G0 = p
	ax = d + 0
	if uint32(d) <= uint32(ax) {
		goto aE
	}
	bA = 0
	Fn27(m, bA, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cU = m.G0
	bw = 16
	B = cU - bw
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(B))) = 1065696
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(bw)<<32 | base.I64_extend_i32_u(B)
	Fn92(m, 1050220, B+8, 1065752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if av == 0 {
		goto aF
	}
	Fn34(m, av, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	by = Fn1865(m, e)
	a = m.M
	if by != 0 {
		Q = by
		goto aC
	}
	av = 1
	goto w
aF:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bE = aA + d
	bF = e - bE
	if A == 1 {
		bK = bF
		aD = U
		goto aG
	}
	V = g + 8
	aB = bF
	aC = U + bE
aH:
	if aB == 0 {
		goto P
	}
	F = *(*int32)(unsafe.Add(a, uint32(V+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	c4 = 59
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(c4)
	bG = aB + -1
	if uint32(bG) < uint32(F) {
		goto O
	}
	bH = aC + 1
	if F == 0 {
		goto aI
	}
	base.MemoryCopy(m, bH, c3, F)
aI:
	bI = bG - F
	bJ = V + 8
	if bJ != g+o {
		V = bJ
		aB = bI
		aC = bH + F
		goto aH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = bI
	aD = c5
aG:
	bL = e - bK
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = base.B2i32(c6 == 0)
	if uint32(E+1) < 2 {
		aE = bM
		f = bL
		W = aD
		goto s
	}
	Fn1868(m, bh)
	a = m.M
	aE = bM
	f = bL
	W = aD
	goto s
x:
	if d == 0 {
		aA = S
		U = T
		goto e
	}
	base.MemoryCopy(m, T+S, cT, d)
	aA = S
	U = T
	goto e
aD:
	if d == 0 {
		aA = aw
		U = Q
		goto e
	}
	S = aw
	T = Q
	goto x
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = c2
	T = c1
	goto x
aE:
	bB = *(*int32)(unsafe.Add(a, uint32(R)))
	cW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bC = 8
	bD = bB << 1
	if uint32(ax) < uint32(bD) {
		goto aK
	}
	ay = ax
aL:
	if uint32(ay) < uint32(bC) {
		goto aM
	}
	az = ay
aN:
	Fn64(m, p+4, bB, cW, az, bz, bz)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cX != 1 {
		goto aO
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, cY, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ay = bD
	goto aL
aM:
	az = bC
	goto aN
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = az
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c0
	m.G0 = p + 16
	goto aJ
f:
	C = aI + f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	if aE == 0 {
		Fn1868(m, W)
		a = m.M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if al == 255 {
		H = aJ
		I = C
		goto p
	}
	if aJ != C {
		bW = aJ
		goto y
	}
	aa = b + 8
	ab = 1
	dg = m.G0
	r = dg - 16
	m.G0 = r
	aK = ab + C
	if uint32(ab) <= uint32(aK) {
		goto aP
	}
	bS = 0
	Fn27(m, bS, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if f == 0 {
		aI = Z
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, df+Z, W, f)
	aI = Z
	goto f
S:
	if f == 0 {
		aI = X
		goto f
	}
	Z = X
	goto z
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = de
	goto z
T:
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bQ = 8
	bR = bP << 1
	if uint32(aF) < uint32(bR) {
		goto aR
	}
	aG = aF
aS:
	if uint32(aG) < uint32(bQ) {
		goto aT
	}
	aH = aG
aU:
	Fn64(m, q+4, bP, c9, aH, bN, bN)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if da != 1 {
		goto aV
	}
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, db, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aG = bR
	goto aS
aT:
	aH = bQ
	goto aU
aV:
	dd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dd
	m.G0 = q + 16
	goto aQ
y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dn = 59
	*(*uint8)(unsafe.Add(a, uint32(bX+C))) = uint8(dn)
	bY = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = bX
	b0 = bW
	G = bY
	goto I
aW:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = dm
	goto y
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(aa)))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bU = 8
	bV = bT << 1
	if uint32(aK) < uint32(bV) {
		goto aX
	}
	aL = aK
aY:
	if uint32(aL) < uint32(bU) {
		goto aZ
	}
	aM = aL
a0:
	Fn64(m, r+4, bT, dh, aM, ab, ab)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if di != 1 {
		goto a1
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	aL = bV
	goto aY
aZ:
	aM = bU
	goto a0
a1:
	dl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dl
	m.G0 = r + 16
	goto aW
g:
	b8 = aQ + s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	if !(do < 1) {
		Fn1868(m, b1)
		a = m.M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = dx
	I = b8
	goto p
A:
	if s == 0 {
		aQ = ad
		goto g
	}
	base.MemoryCopy(m, b7+ad, b1, s)
	aQ = ad
	goto g
J:
	if s == 0 {
		aQ = G
		goto g
	}
	b7 = bZ
	ad = G
	goto A
a2:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = dv
	ad = dw
	goto A
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	dq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b5 = 8
	b6 = b4 << 1
	if uint32(aN) < uint32(b6) {
		goto a3
	}
	aO = aN
a4:
	if uint32(aO) < uint32(b5) {
		goto a5
	}
	aP = aO
a6:
	Fn64(m, t+4, b4, dq, aP, b2, b2)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dr != 1 {
		goto a7
	}
	ds = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, ds, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aO = b6
	goto a4
a5:
	aP = b5
	goto a6
a7:
	du = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = du
	m.G0 = t + 16
	goto a2
q:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = 59
	*(*uint8)(unsafe.Add(a, uint32(ce+I))) = uint8(dG)
	cf = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = ce
	ch = cd
	J = cf
	ci = l1 + 12
	goto o
a8:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = dF
	goto q
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cb = 8
	cc = ca << 1
	if uint32(aR) < uint32(cc) {
		goto a9
	}
	aS = aR
ba:
	if uint32(aS) < uint32(cb) {
		goto bb
	}
	aT = aS
bc:
	Fn64(m, u+4, ca, dA, aT, af, af)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dB != 1 {
		goto bd
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, dC, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	aS = cc
	goto ba
bb:
	aT = cb
	goto bc
bd:
	dE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dE
	m.G0 = u + 16
	goto a8
h:
	cq = aX + v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	if !(dL < 1) {
		Fn1868(m, cj)
		a = m.M
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = dU
	aZ = cq
	goto n
B:
	if v == 0 {
		aX = ah
		goto h
	}
	base.MemoryCopy(m, cp+ah, cj, v)
	aX = ah
	goto h
M:
	if v == 0 {
		aX = J
		goto h
	}
	cp = cg
	ah = J
	goto B
be:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = dS
	ah = dT
	goto B
N:
	cm = *(*int32)(unsafe.Add(a, uint32(ag)))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cn = 8
	co = cm << 1
	if uint32(aU) < uint32(co) {
		goto bf
	}
	aV = aU
bg:
	if uint32(aV) < uint32(cn) {
		goto bh
	}
	aW = aV
bi:
	Fn64(m, w+4, cm, dN, aW, ck, ck)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dO != 1 {
		goto bj
	}
	dP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, dP, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	aV = co
	goto bg
bh:
	aW = cn
	goto bi
bj:
	dR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dR
	m.G0 = w + 16
	goto be
bk:
	ak = b
	a4 = a0
	goto l
L:
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	dW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ct = 8
	cu = cs << 1
	if uint32(a1) < uint32(cu) {
		goto bl
	}
	a2 = a1
bm:
	if uint32(a2) < uint32(ct) {
		goto bn
	}
	a3 = a2
bo:
	Fn64(m, x+4, cs, dW, a3, aj, aj)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dX != 1 {
		goto bp
	}
	dY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, dY, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	a2 = cu
	goto bm
bn:
	a3 = ct
	goto bo
bp:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d0
	m.G0 = x + 16
	goto bk
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b7, b, aD, aE, B, b8, aF, aG, aH, r, aI, aJ, aK, Y, aL, Z int32
	var aM, v, s, aN, b9, C, aO, aP, aQ, ca, cb, D, cc, i, aR, cd int32
	var aS, aT, aa, ce, cf, cg, ch, ci, aU, c, aV, ab, E, aW, cj, w int32
	var F, aX, G, ac, x, ad, aY, H, ae, aZ, ck, af, cl, a0, a1, cm int32
	var a2, cn, ag, ah, a3, co, a4, cp, cq, cr, ai, aj, cs, ct, cu, e int32
	var cv, cw, ak, al, a5, a6, y, a7, j, a8, a9, ba, bb, am, I, cx int32
	var cy, cz, cA, an, ao, bc, bd, be, ap, bf, cB, bg, bh, bi, bj, J int32
	var cC, k, aq, bk, cD, bl, ar, cE, cF, cG, cH, cI, K, bm, L, N int32
	var O, z, bn, cJ, cK, P, cL, l, as, bo, cM, bp, at, cN, cO, cP int32
	var cQ, cR, bq, br, cS, n, o, t, bs, bt, bu, bv, p, bw, bx, by int32
	var bz, bA, bB, bC, Q, bD, bE, bF, bG, bH, bI, au, R, cT, cU, cV int32
	var cW, av, aw, bJ, bK, bL, ax, bM, cX, bN, bO, bP, bQ, bR, bS, S int32
	var ay, bT, cY, q, u, T, az, cZ, aA, U, c0, bU, bV, c1, f, c2 int32
	var c3, g, c4, d, aB, bW, bX, c5, h, c6, V, W, c7, c8, c9 int32
	var da, aC float64
	var A, bY, db, bZ, dc, X, b0, dd, b1, de, b2, b3, b4, b5, df, b6 int64
	var dg int64
	_ = b8
	b7 = m.G0
	b = b7 - 48
	m.G0 = b
	if 35 <= uint32(l3+-2) {
		goto r
	}
	if l2 == 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aD != 43 {
		aH = l1
		r = l2
		aI = aD
		goto s
	}
	aE = l2 + -1
	if aE == 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	b8 = base.B2i32(B == 43)
	if B == 43 {
		goto t
	}
	aF = l1 + 1
u:
	if B == 43 {
		goto v
	}
	aG = aE
w:
	aH = aF
	r = aG
	aI = B
s:
	if aI&255 == 95 {
		goto x
	}
	aJ = 0
	if r < aJ {
		Y = aJ
		goto y
	}
	aK = Fn1865(m, r)
	a = m.M
	if aK != 0 {
		goto z
	}
	Y = 1
y:
	if Y == 0 {
		goto A
	}
	Fn34(m, Y, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c7
	dg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c8 == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1868(m, c9)
	a = m.M
	goto a
i:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	a6 = l3 << 3
	y = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	if y == a5 {
		goto B
	}
	A = int64(*(*uint32)(unsafe.Add(a, uint32(a6)+uint32(_consts[17]))))
	a7 = base.I32_rem_u_s(c, y)
	if a7 != 0 {
		goto C
	}
	j = y
D:
	if uint32(c) < uint32(j) {
		goto E
	}
	a8 = j & 3
	a9 = 0
	if uint32(j) < 4 {
		bc = a9
		bd = a9
		goto F
	}
	ba = 0
	bb = ba
	am = ba
G:
	I = ab + am
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	an = (((bb*l3+cx)*l3+cy)*l3+cz)*l3 + cA
	ao = am + 4
	if j&-4 != ao {
		bb = an
		am = ao
		goto G
	}
	if a8 == 0 {
		bi = an
		goto H
	}
	bc = an
	bd = ao
F:
	be = bc
	ap = ab + bd
	bf = a8
I:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bg = be*l3 + cB
	bh = bf + -1
	if bh != 0 {
		be = bg
		ap = ap + 1
		bf = bh
		goto I
	}
	bi = bg
H:
	bj = c - j
	if ak != 0 {
		K = al
		goto j
	}
	J = b + 36
	cC = m.G0
	k = cC - 16
	m.G0 = k
	aq = 4
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	cD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bl = bk << 1
	if uint32(aq) < uint32(bl) {
		goto J
	}
	ar = aq
K:
	Fn202(m, k+aq, bk, cD, ar)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cE != 1 {
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, cF, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cw)
	goto a
r:
	cu = m.G0
	e = cu - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 63
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1077452
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1081868
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aF = l1
	goto u
v:
	aG = l2
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ct)
	goto a
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Z = aH
	aM = r
	v = aL
M:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aN = s + -48
	if uint32(aN&255) < 10 {
		C = aN
		goto d
	}
	if uint32((s+-97)&255) < 26 {
		goto N
	}
	if uint32((s+-65)&255) < 26 {
		goto O
	}
	if s&255 == 95 {
		c = v
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = b9
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ca)
	if aQ == 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn1868(m, cb)
	a = m.M
	goto a
A:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if base.I32_popcnt(l3) == 1 {
		goto R
	}
	da = Fn1845(m, base.F64_convert_i32_u(l3))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	aC = base.F64_ceil(base.F64_mul(base.F64_mul(da, base.F64_convert_i32_u(c)), float64(0.03125)))
	if base.F64_gt(aC, float64(-1)) == E {
		w = E
		goto l
	}
	aW = 0
	if base.F64_lt(aC, float64(4.294967296e+09)) == aW {
		w = aW
		goto l
	}
	cj = base.I32_trunc_f64_u(aC)
	w = cj
l:
	F = w << 2
	if 1073741823 < uint32(w) {
		G = E
		goto e
	}
	if 2147483644 < uint32(F) {
		G = E
		goto e
	}
	if F != 0 {
		goto S
	}
	ak = 0
	al = 4
	goto i
k:
	aV = aM + -1
	if aV != 0 {
		Z = Z + 1
		aM = aV
		v = c
		goto M
	}
	goto Q
T:
	if v != aO {
		goto m
	}
	D = b + 12
	cc = m.G0
	i = cc - 16
	m.G0 = i
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aS = aR << 1
	aT = 8
	if uint32(aT) < uint32(aS) {
		goto U
	}
	aa = aT
V:
	Fn28(m, i+4, aR, cd, aa)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ce != 1 {
		goto W
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, cf, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = 255
	if uint32(C&aP) < uint32(l3&aP) {
		goto T
	}
	aQ = aO
	goto P
N:
	C = s + -87
	goto d
O:
	C = s + -55
	goto d
m:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(ci+v))) = uint8(C)
	aU = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	c = aU
	goto k
U:
	aa = aS
	goto V
W:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ch
	m.G0 = i + 16
	goto m
R:
	ac = base.I32_clz(l3) ^ 31
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = int32(uint32(c) >> 1)
	if ad == 0 {
		ai = c
		aj = x
		goto X
	}
	aY = x + c
	if ad == 1 {
		ah = 0
		goto Y
	}
	H = 0
	ae = c + -1
Z:
	aZ = x + ae
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	af = x + H
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ck)
	a0 = -2
	a1 = aY + (H ^ a0)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = af + 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cm)
	ag = H + 2
	if ad&2147483646 != ag {
		H = ag
		ae = ae + a0
		goto Z
	}
	if c&2 == 0 {
		goto aa
	}
	ah = ag
Y:
	a3 = x + ah
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = aY + (ah ^ -1)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(co)
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = cq
	aj = cr
X:
	cs = base.I32_rem_u_s(int32(32), ac)
	if cs != 0 {
		goto ab
	}
	Fn231(m, b+24, aj, ai, ac)
	a = m.M
	goto c
e:
	if G == 0 {
		goto ac
	}
	Fn34(m, G, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aX = Fn1865(m, F)
	a = m.M
	if aX != 0 {
		ak = w
		al = aX
		goto i
	}
	G = 4
	goto e
ac:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn232(m, b+24, aj, ai, ac)
	a = m.M
	goto c
b:
	if uint32(d) < uint32(int32(uint32(T)>>2)) {
		goto ad
	}
	V = T
	W = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	goto c
ae:
	c3 = m.G0
	g = c3 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076704
	c4 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1077516
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn92(m, 1070985, 115, 1077360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c1 = m.G0
	f = c1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1076704
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1077376
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	j = a7
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	if bj == 0 {
		q = K
		u = bm
		goto n
	}
	L = ab + j
	N = K
	O = bj
	z = 1
af:
	bn = z << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(N+bn+-4)))
	if cJ == 0 {
		n = N
		o = z
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != cK {
		bq = N
		goto p
	}
	P = b + 36
	cL = m.G0
	l = cL - 16
	m.G0 = l
	as = 4
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	cM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bp = bo << 1
	if uint32(as) < uint32(bp) {
		goto ag
	}
	at = as
ah:
	Fn202(m, l+as, bo, cM, at)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cN != 1 {
		goto ai
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, cO, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = cI
	goto j
J:
	ar = bl
	goto K
L:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cH
	m.G0 = k + 16
	goto aj
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = u << 2
	cZ = *(*int32)(unsafe.Add(a, uint32(q+az+-4)))
	if cZ != 0 {
		d = u
		goto b
	}
	if az != 0 {
		goto ak
	}
	d = 0
	goto b
al:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = cY
	u = o
	goto n
o:
	if uint32(O) < uint32(y) {
		goto am
	}
	t = y
an:
	bs = o << 2
	if o == 0 {
		goto q
	}
	bt = bs + -4
	bu = int32(uint32(bt)>>2) + 1
	bv = bu & 3
	if uint32(bt) < 12 {
		bC = n
		b4 = 0
		goto ao
	}
	p = n
	bw = bu & 2147483644
	bY = 0
ap:
	db = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	bZ = db*A + bY
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(bZ)
	bx = p + 4
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(bx))))
	X = 32
	b0 = dc*A + int64(uint64(bZ)>>(uint(X)%64))
	*(*uint32)(unsafe.Add(a, uint32(bx))) = uint32(b0)
	by = p + 8
	dd = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	b1 = dd*A + int64(uint64(b0)>>(uint(X)%64))
	*(*uint32)(unsafe.Add(a, uint32(by))) = uint32(b1)
	bz = p + 12
	de = int64(*(*uint32)(unsafe.Add(a, uint32(bz))))
	b2 = de*A + int64(uint64(b1)>>(uint(X)%64))
	*(*uint32)(unsafe.Add(a, uint32(bz))) = uint32(b2)
	b3 = int64(uint64(b2) >> (uint(X) % 64))
	bA = p + 16
	bB = bw + -4
	if bB != 0 {
		p = bA
		bw = bB
		bY = b3
		goto ap
	}
	if bv == 0 {
		goto q
	}
	bC = bA
	b4 = b3
ao:
	Q = bC
	bD = bv << 2
	b5 = b4
aq:
	df = int64(*(*uint32)(unsafe.Add(a, uint32(Q))))
	b6 = df*A + b5
	*(*uint32)(unsafe.Add(a, uint32(Q))) = uint32(b6)
	bE = bD + -4
	if bE != 0 {
		Q = Q + 4
		bD = bE
		b5 = int64(uint64(b6) >> 32)
		goto aq
	}
q:
	bF = t & 3
	bG = 0
	if uint32(t) < 4 {
		bJ = bG
		bK = bG
		goto ar
	}
	bH = 0
	bI = bH
	au = bH
as:
	R = L + au
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	av = (((bI*l3+cT)*l3+cU)*l3+cV)*l3 + cW
	aw = au + 4
	if t&-4 != aw {
		bI = av
		au = aw
		goto as
	}
	if bF == 0 {
		bP = av
		goto at
	}
	bJ = av
	bK = aw
ar:
	bL = bJ
	ax = L + bK
	bM = bF
au:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bN = bL*l3 + cX
	bO = bM + -1
	if bO != 0 {
		bL = bN
		ax = ax + 1
		bM = bO
		goto au
	}
	bP = bN
at:
	if o == 0 {
		goto ae
	}
	bQ = O - t
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	bS = bR + bP
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if uint32(bR) <= uint32(bS) {
		goto g
	}
	if o == 1 {
		goto g
	}
	S = n + 4
	ay = bs + -8
av:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
	if bT != -1 {
		goto g
	}
	if ay != 0 {
		S = S + 4
		ay = ay + -4
		goto av
	}
g:
	if bQ != 0 {
		L = L + t
		N = n
		O = bQ
		z = o
		goto af
	}
	goto al
p:
	*(*int32)(unsafe.Add(a, uint32(bq+bn))) = 0
	br = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = cS
	o = br
	goto o
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = cR
	goto p
ag:
	at = bp
	goto ah
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cQ
	m.G0 = l + 16
	goto aw
am:
	t = O
	goto an
ak:
	aA = az
	U = u & 1073741823
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(q+-4+aA)))
	if c0 != 0 {
		goto ay
	}
	bU = aA + -4
	if bU != 0 {
		aA = bU
		U = U + -1
		goto ax
	}
	d = 0
	goto b
ay:
	if uint32(U) < uint32(u) {
		goto az
	}
	bV = u
aA:
	d = bV
	goto b
az:
	bV = U
	goto aA
ad:
	if uint32(T) < uint32(d) {
		goto aB
	}
	aB = 0
	if T == aB {
		V = aB
		W = q
		goto f
	}
	if d != 0 {
		goto aC
	}
	Fn1868(m, q)
	a = m.M
	V = aB
	W = 4
	goto f
aB:
	c5 = m.G0
	h = c5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076713
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bW = d << 2
	bX = Fn1870(m, q, bW)
	a = m.M
	if bX != 0 {
		V = d
		W = bX
		goto f
	}
	Fn34(m, 4, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn285(m *base.Module, l0 int32) {
	a := m.M
	var f, t, I, u, b, J, K, aV, L, d, N, O, v, P, Q, aW int32
	var aX, R, aY, r, aZ, S, a0, n, T, a1, a2, a3, U, w, a4, o int32
	var V, a5, a6, a7, W, x, a8, X, Y, a9, Z, g, y, aa, z, h int32
	var ab, ac, ba, ad, ae, bb, af, ag, ah, A, i, ai, aj, bc, ak, al int32
	var bd, am, be, an, ao, ap, B, c, aq, ar, bf, as, j, C, at, D int32
	var k, au, av, bg, aw, ax, bh, ay, az, aA, E, l, aB, aC, bi, aD int32
	var aE, bj, aF, bk, aG, bl, s, bm, aH, bn, p, aI, bo, bp, bq, aJ int32
	var F, br, q, aK, bs, bt, bu, aL, G, bv, aM, aN, bw, aO, e, aP int32
	var aQ, H, aR, aS, bx, by, aT, bz, aU int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+1160))
	if t == 0 {
		goto g
	}
	I = f + 8
	u = base.I32_ctz(t)
	b = I + u*36
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch J - base.B2i32(J != 0) {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+1160))
	if y == 0 {
		goto h
	}
	aa = g + 8
	z = base.I32_ctz(y)
	h = aa + z*36
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch ab - base.B2i32(ab != 0) {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto c
	}
	Fn285(m, h)
	a = m.M
c:
	if z == 31 {
		goto h
	}
	ag = z
v:
	ah = int32(-2) << (uint(ag) % 32) & y
	if ah == 0 {
		goto h
	}
	A = base.I32_ctz(ah)
	i = aa + A*36
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch ai - base.B2i32(ai != 0) {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto d
	}
	Fn285(m, i)
	a = m.M
d:
	if A != 31 {
		ag = A
		goto v
	}
h:
	if g == -1 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = be + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = an
	if an != 0 {
		goto a
	}
	Fn1867(m, g)
	a = m.M
a:
	if u == 31 {
		goto g
	}
	ao = u
y:
	ap = int32(-2) << (uint(ao) % 32) & t
	if ap == 0 {
		goto g
	}
	B = base.I32_ctz(ap)
	c = I + B*36
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch aq - base.B2i32(aq != 0) {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+1160))
	if C == 0 {
		goto i
	}
	at = j + 8
	D = base.I32_ctz(C)
	k = at + D*36
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch au - base.B2i32(au != 0) {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto e
	}
	Fn285(m, k)
	a = m.M
e:
	if D == 31 {
		goto i
	}
	az = D
D:
	aA = int32(-2) << (uint(az) % 32) & C
	if aA == 0 {
		goto i
	}
	E = base.I32_ctz(aA)
	l = at + E*36
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch aB - base.B2i32(aB != 0) {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto f
	}
	Fn285(m, l)
	a = m.M
f:
	if E != 31 {
		az = E
		goto D
	}
i:
	if j == -1 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aG
	if aG != 0 {
		goto b
	}
	Fn1867(m, j)
	a = m.M
b:
	if B != 31 {
		ao = B
		goto y
	}
g:
	if f == -1 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	if aU == 0 {
		Fn1868(m, f)
		a = m.M
	}
G:
	return
r:
	aY = m.G0
	r = aY - 16
	m.G0 = r
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = 3
	if aZ&S != S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16843009
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = 72340172838076673
	n = a0 ^ 3
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = T + -1
	if T != 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn1867(m, a2)
	a = m.M
H:
	Fn1867(m, n)
	a = m.M
l:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	U = 3
	if a3&U != U {
		goto m
	}
	w = b + 20
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16843009
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = 72340172838076673
	o = a4 ^ 3
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V + -1
	if V != 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a5 == 0 {
		goto I
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn1867(m, a6)
	a = m.M
I:
	Fn1867(m, o)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a7 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W&7 != 0 {
		goto j
	}
	x = W + -8
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	X = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	if X != 0 {
		goto j
	}
	Fn244(m, r+12)
	a = m.M
j:
	m.G0 = r + 16
	goto a
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if O == 0 {
		goto J
	}
	v = N
	P = O
K:
	Fn286(m, v)
	a = m.M
	Q = P + -1
	if Q != 0 {
		v = v + 32
		P = Q
		goto K
	}
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aW == 0 {
		goto L
	}
	Fn1867(m, N)
	a = m.M
L:
	if d == -1 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	if R != 0 {
		goto n
	}
	Fn1867(m, d)
	a = m.M
n:
	goto a
t:
	Fn286(m, h)
	a = m.M
	goto c
u:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto c
	}
	Fn287(m, h)
	a = m.M
	goto c
x:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto d
	}
	Fn287(m, i)
	a = m.M
	goto d
w:
	Fn286(m, i)
	a = m.M
	goto d
A:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = bw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ == 0 {
		goto M
	}
	H = aP
	aR = aQ
N:
	Fn286(m, H)
	a = m.M
	aS = aR + -1
	if aS != 0 {
		H = H + 32
		aR = aS
		goto N
	}
M:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bx == 0 {
		goto O
	}
	Fn1867(m, aP)
	a = m.M
O:
	if e == -1 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = by + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	if aT != 0 {
		goto o
	}
	Fn1867(m, e)
	a = m.M
o:
	goto b
z:
	bl = m.G0
	s = bl - 16
	m.G0 = s
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aH = 3
	if bm&aH != aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16843009
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 72340172838076673
	p = bn ^ 3
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aI + -1
	if aI != 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bo == 0 {
		goto P
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Fn1867(m, bp)
	a = m.M
P:
	Fn1867(m, p)
	a = m.M
p:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aJ = 3
	if bq&aJ != aJ {
		goto q
	}
	F = c + 20
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 16843009
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = 72340172838076673
	q = br ^ 3
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK + -1
	if aK != 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if bs == 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn1867(m, bt)
	a = m.M
Q:
	Fn1867(m, q)
	a = m.M
q:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aL&7 != 0 {
		goto k
	}
	G = aL + -8
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	aM = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	if aM != 0 {
		goto k
	}
	Fn244(m, s+12)
	a = m.M
k:
	m.G0 = s + 16
	goto b
B:
	Fn286(m, k)
	a = m.M
	goto e
C:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto e
	}
	Fn287(m, k)
	a = m.M
	goto e
F:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		goto f
	}
	Fn287(m, l)
	a = m.M
	goto f
E:
	Fn286(m, l)
	a = m.M
	goto f
}
func Fn306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bq, b, p, A, br, B, bs, as, at, au, C, T, D, q, g, k int32
	var f, r, s, l, t, av, bt, d, u, n, E, aw, v, bu, bv, ax int32
	var bw, bx, w, U, ay, V, az, c, x, y, o, W, F, by, G, aA int32
	var aB, aC, X, Y, aD, Z, aa, aE, aF, H, bz, bA, I, aG, bB, aH int32
	var aI, ab, ac, aJ, aK, bC, aL, bD, aM, bE, aN, bF, aO, bG, aP, bH int32
	var aQ, bI, J, ad, bJ, aR, ae, bK, aS, bL, af, ag, ah, aT, aU, aV int32
	var aW, aX, ai, aj, K, bM, L, aY, aZ, N, h, ak, al, bN, a0, bO int32
	var e, a1, i, a2, z, am, a3, a4, O, j, P, a5, a6, bP, a7, a8 int32
	var bQ, bR, bS, Q, R, an, a9, ba, bb, ao, bc, bd, be, bf, bT, bg int32
	var bh, ap, bi, aq, bj, bU, S, bk, bV, bl, bW, bm, bX, bn, bo, ar int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, bp, ch, ci, cj, ck, cl, cm int64
	bq = m.G0
	b = bq - 112
	m.G0 = b
	p = Fn1865(m, 320)
	a = m.M
	if p == 0 {
		goto g
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+314)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = A
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	as = -2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = B + br<<5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = 4
	C = b + 60
	T = b + 92
	D = b + 80 | au
	q = b + 8 | au
	g = p
	k = p
	f = B
	r = at
	s = A
	l = A
	t = as
a:
	if t == -2 {
		goto h
	}
	d = f
	u = q
	n = t
i:
	if n != -1 {
		goto j
	}
	E = d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2
	if r == E {
		goto l
	}
	aw = int32(uint32(r-E) >> 5)
	v = E
m:
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if bu != 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(v+4)))
		Fn1868(m, bv)
		a = m.M
	}
	Fn307(m, v+16)
	a = m.M
	ax = aw + -1
	if ax != 0 {
		aw = ax
		v = v + 32
		goto m
	}
l:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bw != 0 {
		bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn1868(m, bx)
		a = m.M
	}
	if l == 0 {
		goto b
	}
	w = g
	U = l
n:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(w)+314)))
	if ay == 0 {
		goto o
	}
	V = ay + -1
	az = w + V<<2
	c = *(*int32)(unsafe.Add(a, uint32(az)+324))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+314)))
	if 5 <= uint32(x) {
		goto p
	}
	y = (5 - x) & 65535
	o = *(*int32)(unsafe.Add(a, uint32(az)+320))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(o)+314)))
	if uint32(W) < uint32(y) {
		goto q
	}
	F = W - y
	*(*uint16)(unsafe.Add(a, uint32(o)+314)) = uint16(F)
	by = 5
	*(*uint16)(unsafe.Add(a, uint32(c)+314)) = uint16(by)
	G = c + 180
	aA = x * 12
	if aA == 0 {
		goto r
	}
	base.MemoryCopy(m, G+y*12, G, aA)
r:
	aB = x << 4
	if aB == 0 {
		goto s
	}
	base.MemoryCopy(m, c+y<<4, c, aB)
s:
	aC = 12
	X = o + F*aC
	Y = F + 1
	aD = W - Y
	Z = aD * aC
	if Z == 0 {
		goto t
	}
	base.MemoryCopy(m, G, X+192, Z)
t:
	aa = aD << 4
	if aa == 0 {
		goto u
	}
	base.MemoryCopy(m, c, o+Y<<4, aa)
u:
	aE = 4
	aF = o + F<<(uint(aE)%32)
	bY = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	H = w + V*12
	bz = *(*int32)(unsafe.Add(a, uint32(H)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	b0 = *(*int64)(unsafe.Add(a, uint32(H)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	bA = *(*int32)(unsafe.Add(a, uint32(X+188)))
	b1 = *(*int64)(unsafe.Add(a, uint32(X+180)))
	*(*int64)(unsafe.Add(a, uint32(H)+180)) = b1
	*(*int32)(unsafe.Add(a, uint32(H)+188)) = bA
	I = w + V<<(uint(aE)%32)
	b2 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(I))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b5
	aG = G + Z
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aG))) = b6
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bB
	aH = c + aa
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(aH))) = b8
	if U == 1 {
		goto b
	}
	aI = 2
	ab = y << (uint(aI) % 32)
	ac = c + 320
	aJ = x<<(uint(aI)%32) + 4
	if aJ == 0 {
		goto v
	}
	base.MemoryCopy(m, ac+ab, ac, aJ)
v:
	if ab == 0 {
		goto w
	}
	base.MemoryCopy(m, ac, o+Y<<2+320, ab)
w:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+320))
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(aK)+312)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(aK)+176)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+324))
	bD = 1
	*(*uint16)(unsafe.Add(a, uint32(aL)+312)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(aL)+176)) = c
	aM = *(*int32)(unsafe.Add(a, uint32(c)+328))
	bE = 2
	*(*uint16)(unsafe.Add(a, uint32(aM)+312)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(aM)+176)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bF = 3
	*(*uint16)(unsafe.Add(a, uint32(aN)+312)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(aN)+176)) = c
	aO = *(*int32)(unsafe.Add(a, uint32(c)+336))
	bG = 4
	*(*uint16)(unsafe.Add(a, uint32(aO)+312)) = uint16(bG)
	*(*int32)(unsafe.Add(a, uint32(aO)+176)) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+340))
	bH = 5
	*(*uint16)(unsafe.Add(a, uint32(aP)+312)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(aP)+176)) = c
p:
	aQ = U + -1
	if aQ != 0 {
		w = c
		U = aQ
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 112
	return
g:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bI
	b9 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(D))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if d != r {
		goto x
	}
	aj = d
	K = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	cf = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	bM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bp = *(*int64)(unsafe.Add(a, uint32(b)+84))
	ch = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k)+314)))
	if uint32(L) < 11 {
		goto y
	}
	aY = k
	aZ = 0
z:
	N = *(*int32)(unsafe.Add(a, uint32(aY)+176))
	if N != 0 {
		goto A
	}
	h = Fn1865(m, 368)
	a = m.M
	if h == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = g
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+314)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = ak
	al = l + 1
	if al == ak {
		goto C
	}
	bN = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+312)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = h
	e = h
	a1 = al
	i = al
	a2 = h
D:
	z = Fn1865(m, 320)
	a = m.M
	if z == 0 {
		goto E
	}
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+314)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(z)+176)) = am
	a3 = i + -1
	if a3 == am {
		Q = z
		goto d
	}
	a4 = a3
	O = z
F:
	j = Fn1865(m, 368)
	a = m.M
	if j == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j)+320)) = O
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+314)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = P
	*(*uint16)(unsafe.Add(a, uint32(O)+312)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(O)+176)) = j
	a5 = a4 + -1
	if a5 == P {
		Q = j
		goto d
	}
	a4 = a5
	O = j
	goto F
h:
	if f == r {
		E = f
		goto k
	}
	av = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	d = av
	u = f + 4
	n = bt
	goto i
q:
	Fn92(m, 1093592, 79, 1093632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn92(m, 1093532, 51, 1093560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = d + 32
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int64)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int64)(unsafe.Add(a, uint32(d)+12))
	ce = *(*int64)(unsafe.Add(a, uint32(d)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(q))) = cc
	aR = -1
	if ad == aR {
		aj = J
		K = aR
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ae != bK {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = 0
	if ae == af {
		ai = af
		goto e
	}
	ag = aS
	ah = bL
	aT = ae
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aU != aV {
		goto J
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		ag = ag + aW
		ah = ah + aW
		aT = aX
		goto I
	}
	ai = af
e:
	if ai == 0 {
		if n != 0 {
			Fn1868(m, aS)
			a = m.M
		}
		Fn307(m, b+96)
		a = m.M
		f = J
		t = ad
		goto a
	}
H:
	aj = J
	K = ad
	goto c
J:
	ai = aU - aV
	goto e
d:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+314)))
	if 11 <= uint32(R) {
		goto K
	}
	an = R + 1
	*(*uint16)(unsafe.Add(a, uint32(e)+314)) = uint16(an)
	a9 = e + R*12
	*(*int64)(unsafe.Add(a, uint32(a9)+184)) = bp
	*(*int32)(unsafe.Add(a, uint32(a9)+180)) = n
	ba = e + R<<4
	cl = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = cm
	*(*int32)(unsafe.Add(a, uint32(e+an<<2)+320)) = Q
	*(*uint16)(unsafe.Add(a, uint32(Q)+312)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(Q)+176)) = e
	if i == 0 {
		ar = e
		goto f
	}
	bb = i & 3
	if bb != 0 {
		goto L
	}
	ap = e
	bi = i
M:
	if uint32(i) < 4 {
		ar = ap
		goto f
	}
	aq = ap
	bj = bi
N:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+314)))
	S = 2
	bk = *(*int32)(unsafe.Add(a, uint32(aq+bU<<(uint(S)%32))+320))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+314)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+bV<<(uint(S)%32))+320))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+314)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+bW<<(uint(S)%32))+320))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+314)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+bX<<(uint(S)%32))+320))
	bo = bj + -4
	if bo != 0 {
		aq = bn
		bj = bo
		goto N
	}
	ar = bn
f:
	g = a2
	k = ar
	f = aj
	s = s + 1
	l = a1
	t = K
	goto a
G:
	Fn1632(m, 368, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 320, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn80(m, 1070412, 43, 1082848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn1632(m, 368, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a6 = 1
	bP = L + a6
	*(*uint16)(unsafe.Add(a, uint32(k)+314)) = uint16(bP)
	a7 = k + L*12
	*(*int64)(unsafe.Add(a, uint32(a7)+184)) = bp
	*(*int32)(unsafe.Add(a, uint32(a7)+180)) = n
	a8 = k + L<<4
	cj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(a8))) = ck
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bQ
	r = bR
	s = s + a6
	t = bS
	goto a
O:
	e = N
	a1 = l
	i = a0
	a2 = g
	goto D
A:
	a0 = aZ + 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(N)+314)))
	if 10 < uint32(bO) {
		aY = N
		aZ = a0
		goto z
	}
	goto O
K:
	Fn92(m, 1096578, 65, 1096692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ao = e
	bc = i
	bd = bb
P:
	be = -1
	bf = bc + be
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+314)))
	bg = *(*int32)(unsafe.Add(a, uint32(ao+bT<<2)+320))
	bh = bd + be
	if bh != 0 {
		ao = bg
		bc = bf
		bd = bh
		goto P
	}
	ap = bg
	bi = bf
	goto M
}
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ep, b, eq, er, u, es, d, et, eu, bM, ev, bN, ew, bO, ex, ey int32
	var K, bP, bQ, bR, ez, v, eA, e, eB, eC, bS, eD, bT, eE, bU, eF int32
	var eG, L, eH, aS, bV, bW, bX, bY, bZ, b0, b1, eI, eJ, b2, aT, b3 int32
	var b4, b5, b6, b7, eK, aU, b8, eL, b9, eM, aV, eN, w, eO, f, eP int32
	var eQ, ca, eR, cb, eS, cc, eT, eU, N, aW, cd, ce, cf, cg, ch, ci int32
	var cj, eV, eW, ck, aX, cl, cm, cn, co, cp, eX, aY, cq, eY, cr, eZ int32
	var aZ, cs, e0, a0, e1, x, e2, g, e3, e4, ct, e5, cu, e6, cv, e7 int32
	var e8, O, e9, y, fa, h, fb, fc, cw, fd, cx, fe, cy, ff, fg, P int32
	var cz, fh, fi, z, fj, i, fk, fl, cA, fm, cB, fn, cC, fo, fp, Q int32
	var cD, a1, fq, A, fr, j, fs, ft, cE, fu, cF, fv, cG, fw, fx, R int32
	var cH, cI, a2, cJ, fy, B, fz, k, fA, fB, cK, fC, cL, fD, cM, fE int32
	var fF, S, cN, cO, fG, C, fH, l, fI, fJ, cP, fK, cQ, fL, cR, fM int32
	var fN, T, a3, fO, D, fP, n, fQ, fR, cS, fS, cT, fT, cU, fU, fV int32
	var U, fW, E, fX, o, fY, fZ, cV, f0, cW, f1, cX, f2, f3, V, f4 int32
	var f5, f6, as, a4, cY, f7, W, cZ, c0, a5, t, at, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, a6, db, dc, f8, f9, ga, gb, gc, gd, ge int32
	var dd, de, a7, au, a8, a9, gf, ba, df, av, dg, dh, gg, X, Y, F int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var gh, gi, gj, gk, gl, gm, gn, dy, dz, bb, bc, dA, gp, gq, gr, G int32
	var gs, p, gt, gu, dB, gv, dC, gw, dD, gx, gy, Z, dE, gz, H, gA int32
	var q, gB, gC, dF, gD, dG, gE, dH, gF, gG, aa, dI, dJ, dK, aw, gH int32
	var I, gI, r, gJ, gK, dL, gL, dM, gM, dN, gN, gO, ab, gP, J, gQ int32
	var s, gR, gS, dO, gT, dP, gU, dQ, gV, gW, ac, c int32
	var dR, gX, ad, bd, ax, dS, be, gY, gZ, g0, dT, g1, ae, bf, ay, dU int64
	var bg, g2, g3, g4, bh, az, dV, bi, aA, aB, dW, g5, af, bj, aC, dX int64
	var bk, g6, g7, g8, bl, dY, bm, aD, dZ, bn, aE, aF, d0, g9, ag, bo int64
	var aG, d1, bp, ha, hb, hc, d2, hd, ah, bq, aH, d3, br, he, hf, hg int64
	var d4, hh, ai, bs, aI, d5, bt, hi, hj, hk, d6, hl, aj, bu, aJ, d7 int64
	var bv, hm, hn, ho, d8, hp, ak, bw, aK, d9, bx, hq, hr, hs, ea, ht int64
	var al, by, aL, eb, bz, hu, hv, hw, ec, hx, am, bA, aM, ed, bB, hy int64
	var hz, hA, ee, hB, an, bC, aN, ef, bD, hC, hD, hE, eg, hF, ao, bE int64
	var aO, eh, bF, hG, hH, hI, ei, hJ, ap, bG, aP, ej, bH, hK, hL, hM int64
	var ek, hN, aq, bI, aQ, el, bJ, hO, hP, hQ, em, hR, ar, bK, aR, en int64
	var bL, hS, hT, hU int64
	var eo float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = et, eB, eP, e3, fb, fk, fs, fA, fI, fQ, fY, gt, gB, gJ, gR
	ep = m.G0
	b = ep - 64
	m.G0 = b
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch eq {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	er = m.G0
	u = er - 16
	m.G0 = u
	es = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(es)))
	dR = *(*int64)(unsafe.Add(a, _consts[18]))
	if dR != 0 {
		be = dR
		goto m
	}
	gX = *(*int64)(unsafe.Add(a, _consts[19]))
	ad = gX
n:
	if ad == -1 {
		goto o
	}
	et = 0
	bd = ad + 1
	ax = *(*int64)(unsafe.Add(a, _consts[19]))
	eu = base.B2i32(ax == ad)
	if ax == ad {
		goto p
	}
	dS = ax
q:
	*(*int64)(unsafe.Add(a, _consts[19])) = dS
	if eu == 0 {
		ad = ax
		goto n
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bd
	be = bd
m:
	gY = *(*int64)(unsafe.Add(a, uint32(d)))
	if be == gY {
		goto r
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ev)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(bM)
	if bM != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = be
t:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	Fn1703(m, b+48, u+8, 1088075, 4)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	if bO != 0 {
		goto u
	}
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ex)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
u:
	m.G0 = u + 16
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ey == 255 {
		c = 0
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	K = Fn1864(m, 20)
	a = m.M
	if K != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gP = m.G0
	J = gP - 16
	m.G0 = J
	gQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = *(*int32)(unsafe.Add(a, uint32(gQ)))
	em = *(*int64)(unsafe.Add(a, _consts[18]))
	if em != 0 {
		bL = em
		goto x
	}
	hR = *(*int64)(unsafe.Add(a, _consts[19]))
	ar = hR
y:
	if ar == -1 {
		goto z
	}
	gR = 0
	bK = ar + 1
	aR = *(*int64)(unsafe.Add(a, _consts[19]))
	gS = base.B2i32(aR == ar)
	if aR == ar {
		goto A
	}
	en = aR
B:
	*(*int64)(unsafe.Add(a, _consts[19])) = en
	if gS == 0 {
		ar = aR
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bK
	bL = bK
x:
	hS = *(*int64)(unsafe.Add(a, uint32(s)))
	if bL == hS {
		goto C
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(dO)
	if dO != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = bL
E:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	Fn1703(m, b+48, J+8, 1088097, 1)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dQ = gU + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dQ
	if dQ != 0 {
		goto F
	}
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(gV)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
F:
	m.G0 = J + 16
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gW == 255 {
		goto G
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ac = Fn1864(m, 20)
	a = m.M
	if ac != 0 {
		goto H
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if a3 == 0 {
		aw = as
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4 == 0 {
		aw = as
		goto b
	}
	cY = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = a4
	cZ = base.B2i32(a4 != cY)
	c0 = a3
	a5 = as
	t = f7
	at = cY
I:
	if cZ&1 == 0 {
		goto J
	}
	if at == 0 {
		goto K
	}
	au = at
	a8 = t
	a9 = W
L:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(au)+402)))
	if uint32(gf) <= uint32(a8) {
		goto M
	}
	X = au
	Y = a8
	F = a9
N:
	if F != 0 {
		goto O
	}
	bb = Y + 1
	bc = X
d:
	if a5&1 != 0 {
		goto P
	}
	dA = X + Y*12
	gp = *(*int32)(unsafe.Add(a, uint32(dA+276)))
	gq = *(*int32)(unsafe.Add(a, uint32(dA+272)))
	if a5&65280 == 256 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gr = m.G0
	G = gr - 16
	m.G0 = G
	gs = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(gs)))
	eg = *(*int64)(unsafe.Add(a, _consts[18]))
	if eg != 0 {
		bF = eg
		goto Q
	}
	hF = *(*int64)(unsafe.Add(a, _consts[19]))
	ao = hF
R:
	if ao == -1 {
		goto S
	}
	gt = 0
	bE = ao + 1
	aO = *(*int64)(unsafe.Add(a, _consts[19]))
	gu = base.B2i32(aO == ao)
	if aO == ao {
		goto T
	}
	eh = aO
U:
	*(*int64)(unsafe.Add(a, _consts[19])) = eh
	if gu == 0 {
		ao = aO
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bE
	bF = bE
Q:
	hG = *(*int64)(unsafe.Add(a, uint32(p)))
	if bF == hG {
		goto V
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(dB)
	if dB != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = bF
X:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	Fn1703(m, b+48, G+8, 1088081, 1)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dD = gw + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dD
	if dD != 0 {
		goto Y
	}
	gx = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(gx)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
Y:
	m.G0 = G + 16
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gy == 255 {
		goto e
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b+8)))
	Z = Fn1864(m, 20)
	a = m.M
	if Z != 0 {
		goto Z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	as = 0
	goto c
j:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f6 = Fn441(m, l1, f4, f5)
	a = m.M
	c = f6
	goto a
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	fO = m.G0
	D = fO - 16
	m.G0 = D
	fP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = *(*int32)(unsafe.Add(a, uint32(fP)))
	ec = *(*int64)(unsafe.Add(a, _consts[18]))
	if ec != 0 {
		bB = ec
		goto ab
	}
	hx = *(*int64)(unsafe.Add(a, _consts[19]))
	am = hx
ac:
	if am == -1 {
		goto ad
	}
	fQ = 0
	bA = am + 1
	aM = *(*int64)(unsafe.Add(a, _consts[19]))
	fR = base.B2i32(aM == am)
	if aM == am {
		goto ae
	}
	ed = aM
af:
	*(*int64)(unsafe.Add(a, _consts[19])) = ed
	if fR == 0 {
		am = aM
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bA
	bB = bA
ab:
	hy = *(*int64)(unsafe.Add(a, uint32(n)))
	if bB == hy {
		goto ag
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	fS = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(fS)
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(cS)
	if cS != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = bB
ai:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	Fn1703(m, b+48, D+8, 1088080, 1)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cU
	if cU != 0 {
		goto aj
	}
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
aj:
	m.G0 = D + 16
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fV == 255 {
		goto ak
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b+8)))
	U = Fn1864(m, 20)
	a = m.M
	if U != 0 {
		goto al
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	fq = m.G0
	A = fq - 16
	m.G0 = A
	fr = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = *(*int32)(unsafe.Add(a, uint32(fr)))
	d6 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d6 != 0 {
		bv = d6
		goto am
	}
	hl = *(*int64)(unsafe.Add(a, _consts[19]))
	aj = hl
an:
	if aj == -1 {
		goto ao
	}
	fs = 0
	bu = aj + 1
	aJ = *(*int64)(unsafe.Add(a, _consts[19]))
	ft = base.B2i32(aJ == aj)
	if aJ == aj {
		goto ap
	}
	d7 = aJ
aq:
	*(*int64)(unsafe.Add(a, _consts[19])) = d7
	if ft == 0 {
		aj = aJ
		goto an
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bu
	bv = bu
am:
	hm = *(*int64)(unsafe.Add(a, uint32(j)))
	if bv == hm {
		goto ar
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(cE)
	if cE != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = bv
at:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	Fn1703(m, b+48, A+8, 1088079, 1)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cG = fv + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cG
	if cG != 0 {
		goto au
	}
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(fw)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
au:
	m.G0 = A + 16
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fx == 255 {
		goto av
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b+8)))
	R = Fn1864(m, 20)
	a = m.M
	if R != 0 {
		goto aw
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch eH {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(bh) < 10000 {
		aT = 20
		aA = bh
		goto az
	}
	aS = 20
	az = bh
aA:
	bV = b + 8 + aS
	bW = -4
	dV = 10000
	bi = base.I64_div_u_s(az, dV)
	bX = base.I32_wrap_i64(az - bi*dV)
	bY = 65535
	bZ = 100
	b0 = base.I32_div_u_s(bX&bY, bZ)
	b1 = 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<(uint(b1)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(bV+bW))) = uint16(eI)
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32((bX-b0*bZ)&bY<<(uint(b1)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(bV+-2))) = uint16(eJ)
	b2 = aS + bW
	if 99999999 < uint64(az) {
		aS = b2
		az = bi
		goto aA
	}
	aT = b2
	aA = bi
az:
	if uint64(aA) <= 99 {
		aU = aT
		aB = aA
		goto aB
	}
	b3 = aT + -2
	b4 = base.I32_wrap_i64(aA)
	b5 = 65535
	b6 = 100
	b7 = base.I32_div_u_s(b4&b5, b6)
	eK = int32(*(*uint16)(unsafe.Add(a, uint32((b4-b7*b6)&b5<<1)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+b3))) = uint16(eK)
	aU = b3
	aB = base.I64_extend_i32_u(b7)
aB:
	if uint64(aB) < 10 {
		goto aC
	}
	b8 = aU + -2
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aB)<<1)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+b8))) = uint16(eL)
	aV = b8
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	eN = m.G0
	w = eN - 16
	m.G0 = w
	eO = *(*int32)(unsafe.Add(a, uint32(b+60)))
	f = *(*int32)(unsafe.Add(a, uint32(eO)))
	dW = *(*int64)(unsafe.Add(a, _consts[18]))
	if dW != 0 {
		bk = dW
		goto aE
	}
	g5 = *(*int64)(unsafe.Add(a, _consts[19]))
	af = g5
aF:
	if af == -1 {
		goto aG
	}
	eP = 0
	bj = af + 1
	aC = *(*int64)(unsafe.Add(a, _consts[19]))
	eQ = base.B2i32(aC == af)
	if aC == af {
		goto aH
	}
	dX = aC
aI:
	*(*int64)(unsafe.Add(a, _consts[19])) = dX
	if eQ == 0 {
		af = aC
		goto aF
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bj
	bk = bj
aE:
	g6 = *(*int64)(unsafe.Add(a, uint32(f)))
	if bk == g6 {
		goto aJ
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(eR)
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(ca)
	if ca != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	Fn1703(m, b+48, w+8, b+8+aV, 20-aV)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = eS + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cc
	if cc != 0 {
		goto aM
	}
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(eT)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
aM:
	m.G0 = w + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if eU == 255 {
		c = 0
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	N = Fn1864(m, 20)
	a = m.M
	if N != 0 {
		goto aN
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if bP != 0 {
		goto aO
	}
	bQ = 1088066
aP:
	if bP != 0 {
		goto aQ
	}
	bR = 5
aR:
	ez = m.G0
	v = ez - 16
	m.G0 = v
	eA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(eA)))
	dT = *(*int64)(unsafe.Add(a, _consts[18]))
	if dT != 0 {
		bg = dT
		goto aS
	}
	g1 = *(*int64)(unsafe.Add(a, _consts[19]))
	ae = g1
aT:
	if ae == -1 {
		goto aU
	}
	eB = 0
	bf = ae + 1
	ay = *(*int64)(unsafe.Add(a, _consts[19]))
	eC = base.B2i32(ay == ae)
	if ay == ae {
		goto aV
	}
	dU = ay
aW:
	*(*int64)(unsafe.Add(a, _consts[19])) = dU
	if eC == 0 {
		ae = ay
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bf
	bg = bf
aS:
	g2 = *(*int64)(unsafe.Add(a, uint32(e)))
	if bg == g2 {
		goto aX
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(eD)
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(bS)
	if bS != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = bg
aZ:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	Fn1703(m, b+48, v+8, bQ, bR)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bU
	if bU != 0 {
		goto a0
	}
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(eF)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
a0:
	m.G0 = v + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if eG == 255 {
		c = 0
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	L = Fn1864(m, 20)
	a = m.M
	if L != 0 {
		goto a1
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1598(m, 0, u+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dS = bd
	goto q
r:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == -1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	goto t
a3:
	c = K
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	goto a3
aO:
	bQ = 1088071
	goto aP
aQ:
	bR = 4
	goto aR
a4:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn1598(m, 0, v+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dU = bf
	goto aW
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bT == -1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bT + 1
	goto aZ
a5:
	c = L
	goto a
a1:
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto a5
ay:
	eo = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(base.I64_reinterpret_f64(eo)<<1) < 18437736874454810624 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e9 = m.G0
	y = e9 - 16
	m.G0 = y
	fa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	h = *(*int32)(unsafe.Add(a, uint32(fa)))
	d2 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d2 != 0 {
		br = d2
		goto a7
	}
	hd = *(*int64)(unsafe.Add(a, _consts[19]))
	ah = hd
a8:
	if ah == -1 {
		goto a9
	}
	fb = 0
	bq = ah + 1
	aH = *(*int64)(unsafe.Add(a, _consts[19]))
	fc = base.B2i32(aH == ah)
	if aH == ah {
		goto ba
	}
	d3 = aH
bb:
	*(*int64)(unsafe.Add(a, _consts[19])) = d3
	if fc == 0 {
		ah = aH
		goto a8
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bq
	br = bq
a7:
	he = *(*int64)(unsafe.Add(a, uint32(h)))
	if br == he {
		goto bc
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fd)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(cw)
	if cw != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = br
be:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	Fn1703(m, b+48, y+8, 1088075, 4)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cy = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cy
	if cy != 0 {
		goto bf
	}
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ff)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
bf:
	m.G0 = y + 16
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fg == 255 {
		c = 0
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b+8)))
	P = Fn1864(m, 20)
	a = m.M
	if P != 0 {
		goto bg
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bl = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	dY = bl >> 63
	bm = bl ^ dY - dY
	if uint64(bm) < 10000 {
		aX = 20
		aE = bm
		goto bh
	}
	aW = 20
	aD = bm
bi:
	cd = b + 8 + aW
	ce = -4
	dZ = 10000
	bn = base.I64_div_u_s(aD, dZ)
	cf = base.I32_wrap_i64(aD - bn*dZ)
	cg = 65535
	ch = 100
	ci = base.I32_div_u_s(cf&cg, ch)
	cj = 1
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<(uint(cj)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(cd+ce))) = uint16(eV)
	eW = int32(*(*uint16)(unsafe.Add(a, uint32((cf-ci*ch)&cg<<(uint(cj)%32))+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(cd+-2))) = uint16(eW)
	ck = aW + ce
	if 99999999 < uint64(aD) {
		aW = ck
		aD = bn
		goto bi
	}
	aX = ck
	aE = bn
bh:
	if uint64(aE) <= 99 {
		aY = aX
		aF = aE
		goto bj
	}
	cl = aX + -2
	cm = base.I32_wrap_i64(aE)
	cn = 65535
	co = 100
	cp = base.I32_div_u_s(cm&cn, co)
	eX = int32(*(*uint16)(unsafe.Add(a, uint32((cm-cp*co)&cn<<1)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+cl))) = uint16(eX)
	aY = cl
	aF = base.I64_extend_i32_u(cp)
bj:
	if uint64(aF) < 10 {
		goto bk
	}
	cq = aY + -2
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aF)<<1)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+cq))) = uint16(eY)
	aZ = cq
bl:
	if -1 < bl {
		a0 = aZ
		goto bm
	}
	cs = aZ + -1
	e0 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+cs))) = uint8(e0)
	a0 = cs
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	e1 = m.G0
	x = e1 - 16
	m.G0 = x
	e2 = *(*int32)(unsafe.Add(a, uint32(b+60)))
	g = *(*int32)(unsafe.Add(a, uint32(e2)))
	d0 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d0 != 0 {
		bp = d0
		goto bn
	}
	g9 = *(*int64)(unsafe.Add(a, _consts[19]))
	ag = g9
bo:
	if ag == -1 {
		goto bp
	}
	e3 = 0
	bo = ag + 1
	aG = *(*int64)(unsafe.Add(a, _consts[19]))
	e4 = base.B2i32(aG == ag)
	if aG == ag {
		goto bq
	}
	d1 = aG
br:
	*(*int64)(unsafe.Add(a, _consts[19])) = d1
	if e4 == 0 {
		ag = aG
		goto bo
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bo
	bp = bo
bn:
	ha = *(*int64)(unsafe.Add(a, uint32(g)))
	if bp == ha {
		goto bs
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(ct)
	if ct != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = bp
bu:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	Fn1703(m, b+48, x+8, b+8+a0, 20-a0)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cv
	if cv != 0 {
		goto bv
	}
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
bv:
	m.G0 = x + 16
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if e8 == 255 {
		c = 0
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b+8)))
	O = Fn1864(m, 20)
	a = m.M
	if O != 0 {
		goto bw
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	b9 = aU + -1
	eM = base.I32_wrap_i64(aB) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+b9))) = uint8(eM)
	aV = b9
	goto aD
bx:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn1598(m, 0, w+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dX = bj
	goto aI
aJ:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cb == -1 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cb + 1
	goto aL
by:
	c = N
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto by
bk:
	cr = aY + -1
	eZ = base.I32_wrap_i64(aF) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+cr))) = uint8(eZ)
	aZ = cr
	goto bl
bz:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn1598(m, 0, x+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	d1 = bo
	goto br
bs:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cu == -1 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cu + 1
	goto bu
bA:
	c = O
	goto a
bw:
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = hc
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto bA
a6:
	cz = b + 8
	fh = Fn1521(m, eo, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	fi = m.G0
	z = fi - 16
	m.G0 = z
	fj = *(*int32)(unsafe.Add(a, uint32(b+60)))
	i = *(*int32)(unsafe.Add(a, uint32(fj)))
	d4 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d4 != 0 {
		bt = d4
		goto bB
	}
	hh = *(*int64)(unsafe.Add(a, _consts[19]))
	ai = hh
bC:
	if ai == -1 {
		goto bD
	}
	fk = 0
	bs = ai + 1
	aI = *(*int64)(unsafe.Add(a, _consts[19]))
	fl = base.B2i32(aI == ai)
	if aI == ai {
		goto bE
	}
	d5 = aI
bF:
	*(*int64)(unsafe.Add(a, _consts[19])) = d5
	if fl == 0 {
		ai = aI
		goto bC
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bs
	bt = bs
bB:
	hi = *(*int64)(unsafe.Add(a, uint32(i)))
	if bt == hi {
		goto bG
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(fm)
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(cA)
	if cA != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = bt
bI:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	Fn1703(m, b+48, z+8, cz, fh)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cC = fn + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cC
	if cC != 0 {
		goto bJ
	}
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(fo)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
bJ:
	m.G0 = z + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fp == 255 {
		c = 0
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b+8)))
	Q = Fn1864(m, 20)
	a = m.M
	if Q != 0 {
		goto bK
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn1598(m, 0, y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	d3 = bq
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cx == -1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx + 1
	goto be
bM:
	c = P
	goto a
bg:
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto bM
bN:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn1598(m, 0, z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	d5 = bs
	goto bF
bG:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cB == -1 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cB + 1
	goto bI
bO:
	c = Q
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto bO
bP:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1598(m, 0, A+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d7 = bu
	goto aq
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cF == -1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cF + 1
	goto at
av:
	if a1 == 0 {
		goto w
	}
	cH = Fn440(m, cD, l1)
	a = m.M
	if cH != 0 {
		c = cH
		goto a
	}
	if a1 == 1 {
		goto f
	}
	cI = 24
	a2 = cD + cI
	cJ = a1*cI + -24
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	fy = m.G0
	B = fy - 16
	m.G0 = B
	fz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(fz)))
	d8 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d8 != 0 {
		bx = d8
		goto bR
	}
	hp = *(*int64)(unsafe.Add(a, _consts[19]))
	ak = hp
bS:
	if ak == -1 {
		goto bT
	}
	fA = 0
	bw = ak + 1
	aK = *(*int64)(unsafe.Add(a, _consts[19]))
	fB = base.B2i32(aK == ak)
	if aK == ak {
		goto bU
	}
	d9 = aK
bV:
	*(*int64)(unsafe.Add(a, _consts[19])) = d9
	if fB == 0 {
		ak = aK
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bw
	bx = bw
bR:
	hq = *(*int64)(unsafe.Add(a, uint32(k)))
	if bx == hq {
		goto bW
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(cK)
	if cK != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = bx
bY:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	Fn1703(m, b+48, B+8, 1088081, 1)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cM = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cM
	if cM != 0 {
		goto bZ
	}
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(fE)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
bZ:
	m.G0 = B + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fF == 255 {
		goto b0
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b+8)))
	S = Fn1864(m, 20)
	a = m.M
	if S != 0 {
		goto b1
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	c = R
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	goto b2
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	fG = m.G0
	C = fG - 16
	m.G0 = C
	fH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(fH)))
	ea = *(*int64)(unsafe.Add(a, _consts[18]))
	if ea != 0 {
		bz = ea
		goto b3
	}
	ht = *(*int64)(unsafe.Add(a, _consts[19]))
	al = ht
b4:
	if al == -1 {
		goto b5
	}
	fI = 0
	by = al + 1
	aL = *(*int64)(unsafe.Add(a, _consts[19]))
	fJ = base.B2i32(aL == al)
	if aL == al {
		goto b6
	}
	eb = aL
b7:
	*(*int64)(unsafe.Add(a, _consts[19])) = eb
	if fJ == 0 {
		al = aL
		goto b4
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = by
	bz = by
b3:
	hu = *(*int64)(unsafe.Add(a, uint32(l)))
	if bz == hu {
		goto b8
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	fK = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(fK)
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(cP)
	if cP != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
ca:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	Fn1703(m, b+48, C+8, 1088097, 1)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cR = fL + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cR
	if cR != 0 {
		goto cb
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(fM)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
cb:
	m.G0 = C + 16
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fN == 255 {
		c = 0
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b+8)))
	T = Fn1864(m, 20)
	a = m.M
	if T != 0 {
		goto cc
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	goto f
ce:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn1598(m, 0, B+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	d9 = bw
	goto bV
bW:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cL == -1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cL + 1
	goto bY
b0:
	cN = Fn440(m, a2, l1)
	a = m.M
	if cN != 0 {
		c = cN
		goto a
	}
	cO = cJ + -24
	if cO != 0 {
		a2 = a2 + 24
		cJ = cO
		goto bQ
	}
	goto cd
cf:
	c = S
	goto a
b1:
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	goto cf
cg:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn1598(m, 0, C+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	eb = by
	goto b7
b8:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cQ == -1 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cQ + 1
	goto ca
ch:
	c = T
	goto a
cc:
	*(*int64)(unsafe.Add(a, uint32(T)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	goto ch
ci:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn1598(m, 0, D+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ed = bA
	goto af
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cT == -1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cT + 1
	goto ai
ak:
	if a3 != 0 {
		as = 256
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	fW = m.G0
	E = fW - 16
	m.G0 = E
	fX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = *(*int32)(unsafe.Add(a, uint32(fX)))
	ee = *(*int64)(unsafe.Add(a, _consts[18]))
	if ee != 0 {
		bD = ee
		goto cj
	}
	hB = *(*int64)(unsafe.Add(a, _consts[19]))
	an = hB
ck:
	if an == -1 {
		goto cl
	}
	fY = 0
	bC = an + 1
	aN = *(*int64)(unsafe.Add(a, _consts[19]))
	fZ = base.B2i32(aN == an)
	if aN == an {
		goto cm
	}
	ef = aN
cn:
	*(*int64)(unsafe.Add(a, _consts[19])) = ef
	if fZ == 0 {
		an = aN
		goto ck
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bC
	bD = bC
cj:
	hC = *(*int64)(unsafe.Add(a, uint32(o)))
	if bD == hC {
		goto co
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(f0)
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(cV)
	if cV != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = bD
cq:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	Fn1703(m, b+48, E+8, 1088064, 1)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cX = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cX
	if cX != 0 {
		goto cr
	}
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(f2)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
cr:
	m.G0 = E + 16
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if f3 == 255 {
		goto aa
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b+8)))
	V = Fn1864(m, 20)
	a = m.M
	if V != 0 {
		goto cs
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	c = U
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	goto ct
cu:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn1598(m, 0, E+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	ef = bC
	goto cn
co:
	cW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cW == -1 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cW + 1
	goto cq
cv:
	c = V
	goto a
cs:
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto cv
b:
	if aw&1 != 0 {
		goto cw
	}
	if aw&768 != 0 {
		goto cx
	}
	c = 0
	goto a
cy:
	aw = dJ
	goto b
cz:
	dI = Fn440(m, X+Y*24, l1)
	a = m.M
	if dI != 0 {
		c = dI
		goto a
	}
	dJ = 512
	dK = c0 + -1
	if dK != 0 {
		W = 0
		cZ = 1
		c0 = dK
		a5 = dJ
		t = bb
		at = bc
		goto I
	}
	goto cy
P:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn80(m, 1070412, 43, 1096476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c1 = 0
	if t == c1 {
		a7 = W
		goto g
	}
	c2 = t & 7
	if c2 == 0 {
		da = t
		a6 = W
		goto cA
	}
	c3 = t
	c4 = W
	c5 = c2
cB:
	c6 = -1
	c7 = c3 + c6
	c8 = *(*int32)(unsafe.Add(a, uint32(c4)+408))
	c9 = c5 + c6
	if c9 != 0 {
		c3 = c7
		c4 = c8
		c5 = c9
		goto cB
	}
	da = c7
	a6 = c8
cA:
	if uint32(t) < 8 {
		a7 = a6
		goto g
	}
	db = da
	dc = a6
cC:
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)+408))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+408))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+408))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+408))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+408))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+408))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+408))
	dd = *(*int32)(unsafe.Add(a, uint32(ge)+408))
	de = db + -8
	if de != 0 {
		db = de
		dc = dd
		goto cC
	}
	a7 = dd
g:
	au = a7
	a8 = c1
	a9 = 0
	goto L
cD:
	Fn80(m, 1070412, 43, 1089120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ba = au
	df = a9
cE:
	av = *(*int32)(unsafe.Add(a, uint32(ba)+264))
	if av == 0 {
		goto cD
	}
	dg = df + 1
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+400)))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(av)+402)))
	if uint32(gg) <= uint32(dh) {
		ba = av
		df = dg
		goto cE
	}
	X = av
	Y = dh
	F = dg
	goto N
O:
	di = X + Y<<2 + 412
	dj = F & 7
	if dj != 0 {
		goto cF
	}
	ds = di
	dt = F
	du = at
cG:
	dv = 0
	if uint32(F) < 8 {
		bb = dv
		bc = du
		goto d
	}
	dw = ds
	dx = dt
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(dw)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+408))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+408))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+408))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+408))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+408))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+408))
	dy = *(*int32)(unsafe.Add(a, uint32(gn)+408))
	dz = dx + -8
	if dz != 0 {
		dw = dy + 408
		dx = dz
		goto cH
	}
	bb = dv
	bc = dy
	goto d
cF:
	dk = di
	dl = F
	dm = dj
cI:
	dn = -1
	do = dl + dn
	dp = *(*int32)(unsafe.Add(a, uint32(dk)))
	dq = dp + 408
	dr = dm + dn
	if dr != 0 {
		dk = dq
		dl = do
		dm = dr
		goto cI
	}
	ds = dq
	dt = do
	du = dp
	goto cG
e:
	dE = Fn441(m, l1, gq, gp)
	a = m.M
	if dE != 0 {
		c = dE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gz = m.G0
	H = gz - 16
	m.G0 = H
	gA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = *(*int32)(unsafe.Add(a, uint32(gA)))
	ei = *(*int64)(unsafe.Add(a, _consts[18]))
	if ei != 0 {
		bH = ei
		goto cJ
	}
	hJ = *(*int64)(unsafe.Add(a, _consts[19]))
	ap = hJ
cK:
	if ap == -1 {
		goto cL
	}
	gB = 0
	bG = ap + 1
	aP = *(*int64)(unsafe.Add(a, _consts[19]))
	gC = base.B2i32(aP == ap)
	if aP == ap {
		goto cM
	}
	ej = aP
cN:
	*(*int64)(unsafe.Add(a, _consts[19])) = ej
	if gC == 0 {
		ap = aP
		goto cK
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bG
	bH = bG
cJ:
	hK = *(*int64)(unsafe.Add(a, uint32(q)))
	if bH == hK {
		goto cO
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(gD)
	*(*uint8)(unsafe.Add(a, uint32(H)+15)) = uint8(dF)
	if dF != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = bH
cQ:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q
	Fn1703(m, b+48, H+8, 1088096, 1)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dH = gE + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dH
	if dH != 0 {
		goto cR
	}
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(gF)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
cR:
	m.G0 = H + 16
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gG == 255 {
		goto cz
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aa = Fn1864(m, 20)
	a = m.M
	if aa != 0 {
		goto cS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1598(m, 0, G+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eh = bE
	goto U
V:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dC == -1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dC + 1
	goto X
cU:
	c = Z
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	goto cU
cV:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn1598(m, 0, H+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	ej = bG
	goto cN
cO:
	dG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dG == -1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dG + 1
	goto cQ
cW:
	c = aa
	goto a
cS:
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = hM
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	goto cW
cw:
	Fn92(m, 1083036, 81, 1098300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gH = m.G0
	I = gH - 16
	m.G0 = I
	gI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = *(*int32)(unsafe.Add(a, uint32(gI)))
	ek = *(*int64)(unsafe.Add(a, _consts[18]))
	if ek != 0 {
		bJ = ek
		goto cX
	}
	hN = *(*int64)(unsafe.Add(a, _consts[19]))
	aq = hN
cY:
	if aq == -1 {
		goto cZ
	}
	gJ = 0
	bI = aq + 1
	aQ = *(*int64)(unsafe.Add(a, _consts[19]))
	gK = base.B2i32(aQ == aq)
	if aQ == aq {
		goto c0
	}
	el = aQ
c1:
	*(*int64)(unsafe.Add(a, _consts[19])) = el
	if gK == 0 {
		aq = aQ
		goto cY
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bI
	bJ = bI
cX:
	hO = *(*int64)(unsafe.Add(a, uint32(r)))
	if bJ == hO {
		goto c2
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(gL)
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(dL)
	if dL != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = bJ
c4:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	Fn1703(m, b+48, I+8, 1088064, 1)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dN
	if dN != 0 {
		goto c5
	}
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(gN)
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
c5:
	m.G0 = I + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gO == 255 {
		c = 0
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ab = Fn1864(m, 20)
	a = m.M
	if ab != 0 {
		goto c6
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn1598(m, 0, I+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	el = bI
	goto c1
c2:
	dM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dM == -1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dM + 1
	goto c4
c8:
	c = ab
	goto a
c6:
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	goto c8
c9:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1598(m, 0, J+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	en = bK
	goto B
C:
	dP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dP == -1 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dP + 1
	goto E
G:
	c = 0
	goto a
da:
	c = ac
	goto a
H:
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	goto da
}
func Fn501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, eM, b, eN, z, eO, L, c, eP, eQ, a2, bM, bN, bO, bP, an int32
	var bQ, eR, eS, eT, eU, bR, bS, bT, bU, a3, bV, eV, N, bW, bX, l int32
	var e, d, bY, eW, eX, eY, eZ, bZ, b0, e0, e1, O, b1, b2, ao, b3 int32
	var b4, b5, e2, e3, P, b6, b7, ap, b8, b9, Q, F, e4, q, a4, aq int32
	var ca, cb, a5, cc, a6, cd, ce, cf, a7, cg, e5, ch, G, ar, ci, as int32
	var a8, cj, ck, cl, a9, cm, e6, e7, e8, ba, bb, cn, co, e9, at, cp int32
	var cq, cr, cs, au, r, ct, bc, cu, cv, cw, cx, av, cy, fa, fb, fc int32
	var fd, cz, cA, cB, cC, bd, cD, fe, R, cE, cF, be, ff, aw, ax, bf int32
	var cG, cH, fg, ay, S, cI, fh, cJ, s, bg, cK, cL, cM, cN, az, cO int32
	var fi, fj, fk, fl, cP, cQ, cR, cS, bh, cT, fm, T, cU, fn, cV, y int32
	var fo, t, bi, cW, cX, cY, cZ, aA, c0, fp, fq, fr, fs, c1, c2, c3 int32
	var c4, bj, c5, ft, U, c6, aB, c7, aC, aD, c8, fu, V, fv, fw, c9 int32
	var fx, W, da, db, aE, dc, A, dd, aF, X, B, de, df, bk, u, bl int32
	var dg, dh, di, dj, aG, dk, fy, fz, fA, fB, dl, dm, dn, do, bm, dp int32
	var fC, Y, dq, dr, o, ds, bn, dt, du, dv, dw, aH, dx, fD, fE, fF int32
	var fG, dy, dz, dA, dB, bo, dC, fH, Z, v, bp, dD, dE, dF, dG, aI int32
	var dH, fI, fJ, fK, fL, dI, dJ, dK, dL, bq, dM, fM, aa, dN, dO, dP int32
	var fN, fO, aJ, fP, C, br, dQ, fQ, dR, bs, fR, fS, fT, fU, fV, bt int32
	var H, bu, dS, dT, dU, bv, aK, ab, bw, dV, aL, dW, dX, dY, dZ, bx int32
	var by, bz, aM, bA, d0, p, bB, d1, d2, d3, d4, aN, d5, fW, fX, fY int32
	var fZ, d6, d7, d8, d9, bC, ea, f0, ac, w, bD, eb, ec, ed, ee, aO int32
	var ef, f1, f2, f3, f4, eg, eh, ei, ej, bE, ek, f5, ad, el, em, I int32
	var J, bF, aP, bG, bH, bI, aQ, en, eo, D, f6, aR, ep, f7, aS, ae int32
	var eq, f8, er, aT, es, et, f9, K, ga, eu, x, bJ, ev, ew, ex, ey int32
	var aU, ez, gb, gc, gd, ge, eA, eB, eC, eD, bK, eE, gf, af, aV, aW int32
	var aX, aY, aZ, eF, ag, ah, E, ai, aj, a0, ak, al, a1, am, eG, eH int32
	var f, g, h, i, j, k, eI int32
	var eJ, gg, gh, gi, gj, bL, gk, gl, gm, gn, eK, gp, eL int64
	_, _ = fh, f8
	n = 0
	eM = m.G0
	b = eM - 96
	m.G0 = b
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eN == n {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if z == eO {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z + 32
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if L == -1 {
		goto A
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	c = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eP + 1
	gg = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eQ == -1 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 < 0 {
		goto L
	}
	bM = 21
M:
	switch bM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto N
	case 14:
		goto O
	case 17, 19:
		goto P
	case 20:
		goto Q
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bO == 0 {
		goto R
	}
	bP = bO
	an = bN
S:
	Fn324(m, an)
	a = m.M
	Fn324(m, an+16)
	a = m.M
	bQ = bP + -1
	if bQ != 0 {
		bP = bQ
		an = an + 32
		goto S
	}
R:
	if a2 == 0 {
		goto b
	}
	N = bN
n:
	Fn1867(m, N)
	a = m.M
b:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1))) = gj
	bW = -2147483648
	bX = 8
	l = int32(uint32(c) >> (uint(bX) % 32))
	bL = int64(uint64(eJ) >> 32)
	e = base.I32_wrap_i64(bL)
	d = base.I32_wrap_i64(eJ)
	if L < 0 {
		goto T
	}
	bY = 21
U:
	switch bY {
	default:
		f = bW
		g = d
		h = c
		i = l
		j = e
		k = n
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto ab
	case 8:
		goto ac
	case 9:
		goto ad
	case 10:
		goto ae
	case 11:
		goto af
	case 12:
		goto ag
	case 13:
		goto ah
	case 14:
		goto ai
	case 15:
		goto aj
	case 16:
		goto ak
	case 17:
		goto al
	case 18:
		goto am
	case 19:
		goto an
	case 20:
		goto ao
	case 21:
		goto ap
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	eI = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i&eI<<8 | h&eI | k<<16
B:
	m.G0 = b + 96
	return
C:
	eH = -1
	if c != 0 {
		goto aq
	}
	f = eH
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
D:
	f = -1
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
o:
	if aj == -2 {
		goto ar
	}
	f = aj
	g = a0
	h = ak
	i = al
	j = a1
	k = am
	goto a
d:
	aj = ag
	a0 = ah
	ak = E
	al = int32(uint32(E) >> 8)
	a1 = ai
	am = int32(uint32(E) >> 16)
	goto o
E:
	ag = cq
	ah = eF
	E = cp
	ai = e
	goto d
p:
	aj = aV
	a0 = aW
	ak = aX
	al = aY
	a1 = 0
	am = aZ
	goto o
F:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	en = 16
	eo = 255
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI<<(uint(en)%32) | (bH&eo<<8 | bG&eo)
	D = b + 24
	f6 = m.G0
	aR = f6 - en
	m.G0 = aR
	ep = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ep == aQ {
		K = aQ
		goto G
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eq = int32(uint32(aS-ae) >> 5)
	f8 = base.B2i32(aS == ae)
	if aS == ae {
		goto as
	}
	er = eq
	aT = ae
at:
	Fn324(m, aT)
	a = m.M
	Fn324(m, aT+16)
	a = m.M
	es = er + -1
	if es != 0 {
		er = es
		aT = aT + 32
		goto at
	}
as:
	if f7 == 0 {
		goto au
	}
	Fn1867(m, ep)
	a = m.M
au:
	if aS == ae {
		K = aQ
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = et
	f9 = Fn460(m, et+eq, aR+12, 1093576)
	a = m.M
	K = f9
G:
	ga = *(*int32)(unsafe.Add(a, uint32(D)))
	if ga == -1 {
		goto av
	}
	Fn324(m, D)
	a = m.M
av:
	m.G0 = aR + 16
	if K == 0 {
		aV = bF
		aW = aP
		aX = bG
		aY = bH
		aZ = bI
		goto p
	}
	eu = 8
	x = b + eu
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if bJ < 0 {
		goto aw
	}
	ev = 21
ax:
	switch ev {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto ay
	case 14:
		goto az
	case 17, 19:
		goto aA
	case 20:
		goto aB
	default:
	}
	ew = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ex == 0 {
		goto aC
	}
	ey = ex
	aU = ew
aD:
	Fn324(m, aU)
	a = m.M
	Fn324(m, aU+16)
	a = m.M
	ez = ey + -1
	if ez != 0 {
		ey = ez
		aU = aU + 32
		goto aD
	}
aC:
	if bJ == 0 {
		goto e
	}
	af = ew
q:
	Fn1867(m, af)
	a = m.M
e:
	aV = -2
	aW = aP
	aX = K
	aY = int32(uint32(K) >> (uint(eu) % 32))
	aZ = int32(uint32(K) >> 16)
	goto p
aE:
	Fn34(m, 8, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = I
	g = d
	h = c
	i = l
	j = e
	k = J
	goto a
H:
	I = -2147483635
	J = int32(uint32(c) >> 16)
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto B
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bT == 0 {
		goto aH
	}
	bU = bT
	a3 = bS
aI:
	Fn324(m, a3)
	a = m.M
	bV = bU + -1
	if bV != 0 {
		bU = bV
		a3 = a3 + 16
		goto aI
	}
aH:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eV == 0 {
		goto b
	}
	N = bS
	goto n
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn324(m, bR)
	a = m.M
	N = bR
	goto n
O:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eT == 0 {
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = eU
	goto n
N:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eR == 0 {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = eS
	goto n
L:
	bM = a2 ^ -2147483648
	goto M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	c6 = d << 5
	aB = c + c6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	c7 = 32768
	if uint32(d) < uint32(c7) {
		goto aJ
	}
	aC = c7
aK:
	if d == 0 {
		aE = bX
		goto aL
	}
	aD = aC << 5
	c8 = 8
	fu = m.G0
	V = fu - 16
	m.G0 = V
	if uint32(c8) <= uint32(aD) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 0
	fv = Fn1872(m, V+12, c8, aD)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if fv != 0 {
		goto aN
	}
	c9 = fw
aO:
	W = c9
aP:
	m.G0 = V + 16
	if W == 0 {
		goto aE
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db != -1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + 32
	aE = W
aL:
	bF = aC
	aP = 0
	bG = aE
	bH = int32(uint32(aE) >> 8)
	bI = int32(uint32(aE) >> 16)
	goto F
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + e<<(uint(b9)%32)
	Q = b + 80
	F = b + 24
	e4 = m.G0
	q = e4 - 16
	m.G0 = q
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = int32(uint32(a4-aq) >> (uint(b9) % 32))
	cb = 65536
	if uint32(ca) < uint32(cb) {
		goto aR
	}
	a5 = cb
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	if cc != 0 {
		goto aT
	}
	a6 = 0
aU:
	if a6 != 0 {
		goto aV
	}
	cf = 0
	a7 = 8
aW:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cf
	if cc == cg {
		goto r
	}
	if aq == a4 {
		goto r
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ch = 0
	G = ch
	ar = ch
	ci = a7
aX:
	as = aq + ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a8 == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = e5 + 1 + G
	cj = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if a8 != -2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = -1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if G == 0 {
		goto aZ
	}
	cl = G
	a9 = ck
a0:
	Fn324(m, a9)
	a = m.M
	cm = cl + -1
	if cm != 0 {
		cl = cm
		a9 = a9 + 16
		goto a0
	}
aZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e6 == 0 {
		goto I
	}
	Fn1867(m, ck)
	a = m.M
I:
	m.G0 = q + 16
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at != -1 {
		goto a1
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cq = -2
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cr == 0 {
		eF = d
		goto E
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs == au {
		be = au
		goto a2
	}
	r = au
	ct = int32(uint32(cs-au) >> 4)
a3:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if bc < 0 {
		goto a4
	}
	cu = 21
a5:
	switch cu {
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
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cw == 0 {
		goto ba
	}
	cx = cw
	av = cv
bb:
	Fn324(m, av)
	a = m.M
	Fn324(m, av+16)
	a = m.M
	cy = cx + -1
	if cy != 0 {
		cx = cy
		av = av + 32
		goto bb
	}
ba:
	if bc == 0 {
		goto f
	}
	R = cv
s:
	Fn1867(m, R)
	a = m.M
f:
	cE = r + 16
	cF = ct + -1
	if cF != 0 {
		r = cE
		ct = cF
		goto a3
	}
	be = cE
a2:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ff == 0 {
		eF = be
		goto E
	}
	Fn1868(m, cr)
	a = m.M
	ag = cq
	ah = be
	E = cp
	ai = e
	goto d
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5 != -1 {
		goto bc
	}
	b6 = -2
	b7 = d
	ap = b4
	b8 = e
bd:
	Fn1868(m, c)
	a = m.M
	aj = b6
	a0 = b7
	ak = ap
	al = int32(uint32(ap) >> 8)
	a1 = b8
	am = int32(uint32(ap) >> 16)
	goto o
am:
	f = -2147483630
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 != -1 {
		goto be
	}
	b1 = -2
	b2 = d
	ao = bZ
	b3 = e
bf:
	Fn1868(m, c)
	a = m.M
	aj = b1
	a0 = b2
	ak = ao
	al = int32(uint32(ao) >> 8)
	a1 = b3
	am = int32(uint32(ao) >> 16)
	goto o
ak:
	f = -2147483632
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
aj:
	if d != 4 {
		goto bg
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eZ == 1684957547 {
		goto D
	}
bg:
	I = -2147483633
	J = int32(uint32(c) >> 16)
	goto c
ai:
	if bL != 4 {
		goto bh
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if eY == 1684957547 {
		goto C
	}
bh:
	f = -2147483634
	g = d
	h = c
	i = l
	j = e
	k = int32(uint32(c) >> 16)
	goto a
ah:
	if d != 4 {
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if eX != 1684957547 {
		goto H
	}
	goto D
ag:
	if bL != 4 {
		goto bi
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if eW == 1684957547 {
		goto C
	}
bi:
	f = -2147483636
	g = d
	h = c
	i = l
	j = e
	k = int32(uint32(c) >> 16)
	goto a
af:
	I = -2147483637
	J = int32(uint32(c) >> 16)
	goto c
ae:
	f = -2147483638
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
ad:
	I = -2147483639
	J = int32(uint32(c) >> 16)
	goto c
ac:
	f = -2147483640
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
ab:
	I = -2147483641
	J = int32(uint32(c) >> 16)
	goto c
aa:
	f = -2147483642
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
Z:
	f = -2147483643
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
Y:
	f = -2147483644
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
X:
	I = -2147483645
	J = int32(uint32(c) >> 16)
	goto c
W:
	f = -2147483646
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
V:
	f = -2147483647
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
T:
	bY = L ^ bW
	goto U
be:
	gk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = Fn1865(m, 16)
	a = m.M
	if O == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	b1 = -2147483631
	b2 = e1
	ao = O
	b3 = e0
	goto bf
bc:
	gl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn1865(m, 16)
	a = m.M
	if P == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(P))) = b5
	b6 = -2147483629
	b7 = e3
	ap = P
	b8 = e2
	goto bd
bj:
	Fn27(m, 8, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cd = a6 << 4
	ce = Fn1864(m, cd)
	a = m.M
	if ce == 0 {
		goto bj
	}
	cf = a5
	a7 = ce
	goto aW
aR:
	a5 = ca
	goto aS
aT:
	a6 = a5
	goto aU
r:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = e9
	gn = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(Q))) = -2147483628
	goto I
aY:
	gm = *(*int64)(unsafe.Add(a, uint32(as+8)))
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if G != e7 {
		ba = ci
		goto bk
	}
	Fn632(m, q+4)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ba = e8
bk:
	bb = ba + ar
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int64)(unsafe.Add(a, uint32(bb+8))) = gm
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = cj
	cn = G + 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cn
	co = ar + 16
	if aq+co != a4 {
		G = cn
		ar = co
		ci = ba
		goto aX
	}
	goto r
a1:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	cG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cG == 0 {
		ag = at
		ah = ax
		E = bf
		ai = aw
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cI = int32(uint32(ay-S) >> 4)
	fh = base.B2i32(ay == S)
	if ay == S {
		goto bl
	}
	cJ = cI
	s = S
bm:
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if bg < 0 {
		goto bn
	}
	cK = 21
bo:
	switch cK {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto bp
	case 14:
		goto bq
	case 17, 19:
		goto br
	case 20:
		goto bs
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cM == 0 {
		goto bt
	}
	cN = cM
	az = cL
bu:
	Fn324(m, az)
	a = m.M
	Fn324(m, az+16)
	a = m.M
	cO = cN + -1
	if cO != 0 {
		cN = cO
		az = az + 32
		goto bu
	}
bt:
	if bg == 0 {
		goto g
	}
	T = cL
t:
	Fn1867(m, T)
	a = m.M
g:
	cU = cJ + -1
	if cU != 0 {
		cJ = cU
		s = s + 16
		goto bm
	}
bl:
	if fg != 0 {
		Fn1868(m, cG)
		a = m.M
	}
	if ay == S {
		ag = at
		ah = ax
		E = bf
		ai = aw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH
	fn = m.G0
	cV = 32
	y = fn - cV
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1096492
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cI + cH
	eK = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(eK)%64) | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(eK)%64) | base.I64_extend_i32_u(y+4)
	fo = Fn629(m, 1049375, y+16)
	a = m.M
	m.G0 = y + cV
	t = b + 8
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if bi < 0 {
		goto bv
	}
	cW = 21
bw:
	switch cW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto bx
	case 14:
		goto by
	case 17, 19:
		goto bz
	case 20:
		goto bA
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cY == 0 {
		goto bB
	}
	cZ = cY
	aA = cX
bC:
	Fn324(m, aA)
	a = m.M
	Fn324(m, aA+16)
	a = m.M
	c0 = cZ + -1
	if c0 != 0 {
		cZ = c0
		aA = aA + 32
		goto bC
	}
bB:
	if bi == 0 {
		goto h
	}
	U = cX
u:
	Fn1867(m, U)
	a = m.M
h:
	ag = -2
	ah = ax
	E = fo
	ai = aw
	goto d
a9:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cB == 0 {
		goto bD
	}
	cC = cB
	bd = cA
bE:
	Fn324(m, bd)
	a = m.M
	cD = cC + -1
	if cD != 0 {
		cC = cD
		bd = bd + 16
		goto bE
	}
bD:
	fe = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fe == 0 {
		goto f
	}
	R = cA
	goto s
a8:
	cz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn324(m, cz)
	a = m.M
	R = cz
	goto s
a7:
	fc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fc == 0 {
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = fd
	goto s
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fa == 0 {
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	R = fb
	goto s
a4:
	cu = bc ^ -2147483648
	goto a5
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cR == 0 {
		goto bF
	}
	cS = cR
	bh = cQ
bG:
	Fn324(m, bh)
	a = m.M
	cT = cS + -1
	if cT != 0 {
		cS = cT
		bh = bh + 16
		goto bG
	}
bF:
	fm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fm == 0 {
		goto g
	}
	T = cQ
	goto t
br:
	cP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn324(m, cP)
	a = m.M
	T = cP
	goto t
bq:
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fk == 0 {
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = fl
	goto t
bp:
	fi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fi == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	T = fj
	goto t
bn:
	cK = bg ^ -2147483648
	goto bo
bA:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c3 == 0 {
		goto bH
	}
	c4 = c3
	bj = c2
bI:
	Fn324(m, bj)
	a = m.M
	c5 = c4 + -1
	if c5 != 0 {
		c4 = c5
		bj = bj + 16
		goto bI
	}
bH:
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ft == 0 {
		goto h
	}
	U = c2
	goto u
bz:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn324(m, c1)
	a = m.M
	U = c1
	goto u
by:
	fr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fr == 0 {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	U = fs
	goto u
bx:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fp == 0 {
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	U = fq
	goto u
bv:
	cW = bi ^ -2147483648
	goto bw
aJ:
	aC = d
	goto aK
aQ:
	dc = c6 + -32
	A = da
	dd = W
	aF = db
	X = 0
bJ:
	B = c + X
	gp = *(*int64)(unsafe.Add(a, uint32(B+24)))
	de = *(*int32)(unsafe.Add(a, uint32(B+20)))
	df = *(*int32)(unsafe.Add(a, uint32(B+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(B+4)))
	eL = *(*int64)(unsafe.Add(a, uint32(B+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if df != -1 {
		goto bK
	}
	u = b + 80
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if bl < 0 {
		goto bL
	}
	dg = 21
bM:
	switch dg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto bN
	case 14:
		goto bO
	case 17, 19:
		goto bP
	case 20:
		goto bQ
	default:
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	di = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if di == 0 {
		goto bR
	}
	dj = di
	aG = dh
bS:
	Fn324(m, aG)
	a = m.M
	Fn324(m, aG+16)
	a = m.M
	dk = dj + -1
	if dk != 0 {
		dj = dk
		aG = aG + 32
		goto bS
	}
bR:
	if bl == 0 {
		goto i
	}
	Y = dh
v:
	Fn1867(m, Y)
	a = m.M
i:
	dq = de
bT:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		dP = A
		goto bU
	}
	o = dr
	ds = A
bV:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn < 0 {
		goto bW
	}
	dt = 21
bX:
	switch dt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto bY
	case 14:
		goto bZ
	case 17, 19:
		goto b0
	case 20:
		goto b1
	default:
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dv == 0 {
		goto b2
	}
	dw = dv
	aH = du
b3:
	Fn324(m, aH)
	a = m.M
	Fn324(m, aH+16)
	a = m.M
	dx = dw + -1
	if dx != 0 {
		dw = dx
		aH = aH + 32
		goto b3
	}
b2:
	if bn == 0 {
		goto j
	}
	Z = du
w:
	Fn1867(m, Z)
	a = m.M
j:
	v = o + 16
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if bp < 0 {
		goto b4
	}
	dD = 21
b5:
	switch dD {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto b6
	case 14:
		goto b7
	case 17, 19:
		goto b8
	case 20:
		goto b9
	default:
	}
	dE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dF == 0 {
		goto ca
	}
	dG = dF
	aI = dE
cb:
	Fn324(m, aI)
	a = m.M
	Fn324(m, aI+16)
	a = m.M
	dH = dG + -1
	if dH != 0 {
		dG = dH
		aI = aI + 32
		goto cb
	}
ca:
	if bp == 0 {
		goto k
	}
	aa = dE
x:
	Fn1867(m, aa)
	a = m.M
k:
	dN = o + 32
	dO = ds + -1
	if dO != 0 {
		o = dN
		ds = dO
		goto bV
	}
	dP = dN
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fN != 0 {
		Fn1868(m, dr)
		a = m.M
	}
	dV = dP
	aL = dq
	dW = B + 32
cc:
	bx = dV
	by = aL
	bz = int32(uint32(aL) >> 8)
	aM = dW
	bA = int32(uint32(aL) >> 16)
cd:
	if aB == aM {
		goto ce
	}
	d0 = int32(uint32(aB-aM) >> 5)
	p = aM
cf:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if bB < 0 {
		goto cg
	}
	d1 = 21
ch:
	switch d1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto ci
	case 14:
		goto cj
	case 17, 19:
		goto ck
	case 20:
		goto cl
	default:
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d3 == 0 {
		goto cm
	}
	d4 = d3
	aN = d2
cn:
	Fn324(m, aN)
	a = m.M
	Fn324(m, aN+16)
	a = m.M
	d5 = d4 + -1
	if d5 != 0 {
		d4 = d5
		aN = aN + 32
		goto cn
	}
cm:
	if bB == 0 {
		goto l
	}
	ac = d2
y:
	Fn1867(m, ac)
	a = m.M
l:
	w = p + 16
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if bD < 0 {
		goto co
	}
	eb = 21
cp:
	switch eb {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto cq
	case 14:
		goto cr
	case 17, 19:
		goto cs
	case 20:
		goto ct
	default:
	}
	ec = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ed == 0 {
		goto cu
	}
	ee = ed
	aO = ec
cv:
	Fn324(m, aO)
	a = m.M
	Fn324(m, aO+16)
	a = m.M
	ef = ee + -1
	if ef != 0 {
		ee = ef
		aO = aO + 32
		goto cv
	}
cu:
	if bD == 0 {
		goto m
	}
	ad = ec
z:
	Fn1867(m, ad)
	a = m.M
m:
	el = d0 + -1
	if el != 0 {
		d0 = el
		p = p + 32
		goto cf
	}
ce:
	em = -2
	if L == 0 {
		aV = em
		aW = bx
		aX = by
		aY = bz
		aZ = bA
		goto p
	}
	Fn1868(m, c)
	a = m.M
	aV = em
	aW = bx
	aX = by
	aY = bz
	aZ = bA
	goto p
aM:
	fx = Fn1864(m, aD)
	a = m.M
	W = fx
	goto aP
aN:
	c9 = 0
	goto aO
cw:
	dX = A + 1
	dY = int32(uint32(ab) >> 16)
	dZ = int32(uint32(ab) >> 8)
	if bw != -2 {
		bF = bw
		aP = dX
		bG = ab
		bH = dZ
		bI = dY
		goto F
	}
	bx = dX
	by = ab
	bz = dZ
	aM = aK
	bA = dY
	goto cd
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw != -1 {
		goto cw
	}
	dV = bv
	aL = ab
	dW = aK
	goto cc
cx:
	bv = bu
	aK = c + dT + 32
	goto J
cy:
	bv = int32(uint32(dc)>>5) + 1
	aK = aB
	goto J
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A != fO {
		bt = dd
		goto K
	}
	aJ = b + 68
	fP = m.G0
	C = fP - 16
	m.G0 = C
	br = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dR = dQ << 1
	if uint32(br) < uint32(dR) {
		goto cA
	}
	bs = br
cB:
	Fn433(m, C+br, dQ, fQ, bs, 8, 32)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fR != 1 {
		goto cC
	}
	fS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, fS, fT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	if aF != -2 {
		goto cz
	}
	dq = bk
	goto bT
bQ:
	dm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dn == 0 {
		goto cD
	}
	do = dn
	bm = dm
cE:
	Fn324(m, bm)
	a = m.M
	dp = do + -1
	if dp != 0 {
		do = dp
		bm = bm + 16
		goto cE
	}
cD:
	fC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fC == 0 {
		goto i
	}
	Y = dm
	goto v
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn324(m, dl)
	a = m.M
	Y = dl
	goto v
bO:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fA == 0 {
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Y = fB
	goto v
bN:
	fy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fy == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Y = fz
	goto v
bL:
	dg = bl ^ -2147483648
	goto bM
b1:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dA == 0 {
		goto cF
	}
	dB = dA
	bo = dz
cG:
	Fn324(m, bo)
	a = m.M
	dC = dB + -1
	if dC != 0 {
		dB = dC
		bo = bo + 16
		goto cG
	}
cF:
	fH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fH == 0 {
		goto j
	}
	Z = dz
	goto w
b0:
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn324(m, dy)
	a = m.M
	Z = dy
	goto w
bZ:
	fF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fF == 0 {
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = fG
	goto w
bY:
	fD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fD == 0 {
		goto j
	}
	fE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = fE
	goto w
bW:
	dt = bn ^ -2147483648
	goto bX
b9:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dK == 0 {
		goto cH
	}
	dL = dK
	bq = dJ
cI:
	Fn324(m, bq)
	a = m.M
	dM = dL + -1
	if dM != 0 {
		dL = dM
		bq = bq + 16
		goto cI
	}
cH:
	fM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fM == 0 {
		goto k
	}
	aa = dJ
	goto x
b8:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn324(m, dI)
	a = m.M
	aa = dI
	goto x
b7:
	fK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fK == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = fL
	goto x
b6:
	fI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fI == 0 {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = fJ
	goto x
b4:
	dD = bp ^ -2147483648
	goto b5
K:
	H = bt + X
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	*(*int64)(unsafe.Add(a, uint32(H+24))) = gp
	*(*int32)(unsafe.Add(a, uint32(H+20))) = de
	*(*int32)(unsafe.Add(a, uint32(H+16))) = df
	*(*int64)(unsafe.Add(a, uint32(H+8))) = eL
	*(*int32)(unsafe.Add(a, uint32(H+4))) = bk
	bu = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if dc == X {
		goto cy
	}
	dS = 32
	dT = X + dS
	dU = *(*int32)(unsafe.Add(a, uint32(B+dS)))
	if dU == -1 {
		goto cx
	}
	A = bu
	dd = bt
	aF = dU
	X = dT
	goto bJ
cJ:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bt = fV
	goto K
cA:
	bs = dR
	goto cB
cC:
	fU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fU
	m.G0 = C + 16
	goto cJ
cl:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d8 == 0 {
		goto cK
	}
	d9 = d8
	bC = d7
cL:
	Fn324(m, bC)
	a = m.M
	ea = d9 + -1
	if ea != 0 {
		d9 = ea
		bC = bC + 16
		goto cL
	}
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f0 == 0 {
		goto l
	}
	ac = d7
	goto y
ck:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn324(m, d6)
	a = m.M
	ac = d6
	goto y
cj:
	fY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fY == 0 {
		goto l
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = fZ
	goto y
ci:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fW == 0 {
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = fX
	goto y
cg:
	d1 = bB ^ -2147483648
	goto ch
ct:
	eh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ei == 0 {
		goto cM
	}
	ej = ei
	bE = eh
cN:
	Fn324(m, bE)
	a = m.M
	ek = ej + -1
	if ek != 0 {
		ej = ek
		bE = bE + 16
		goto cN
	}
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f5 == 0 {
		goto m
	}
	ad = eh
	goto z
cs:
	eg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn324(m, eg)
	a = m.M
	ad = eg
	goto z
cr:
	f3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f3 == 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ad = f4
	goto z
cq:
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f1 == 0 {
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ad = f2
	goto z
co:
	eb = bD ^ -2147483648
	goto cp
aB:
	eB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if eC == 0 {
		goto cO
	}
	eD = eC
	bK = eB
cP:
	Fn324(m, bK)
	a = m.M
	eE = eD + -1
	if eE != 0 {
		eD = eE
		bK = bK + 16
		goto cP
	}
cO:
	gf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gf == 0 {
		goto e
	}
	af = eB
	goto q
aA:
	eA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn324(m, eA)
	a = m.M
	af = eA
	goto q
az:
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gd == 0 {
		goto e
	}
	ge = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = ge
	goto q
ay:
	gb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gb == 0 {
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = gc
	goto q
aw:
	ev = bJ ^ -2147483648
	goto ax
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	eG = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am<<16 | (al&eG<<8 | ak&eG)
	goto B
aq:
	Fn1868(m, d)
	a = m.M
	f = eH
	g = d
	h = c
	i = l
	j = e
	k = n
	goto a
}
func Fn618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, eT, b, eU, an, eV, Z, eW, eX, b0, b1, k, bh, ao, b2, bi int32
	var b3, eY, e, l, ap, eZ, c, b4, b5, e0, e1, e2, e3, e4, bj, e5 int32
	var e6, e7, e8, B, bk, e9, fa, fb, b6, bl, b7, fc, fd, fe, I, J int32
	var aL, b8, ff, b9, u, fg, ca, fh, cb, v, fi, cc, fj, aq, aM, h int32
	var cd, bm, ce, cf, cg, ch, aN, ci, fk, fl, fm, fn, cj, ck, cl, cm int32
	var bn, cn, fo, ar, co, cp, fp, i, cq, bo, cr, cs, ct, cu, aO, cv int32
	var fq, fr, fs, ft, cw, cx, cy, cz, bp, cA, fu, as, cB, cC, fv, cD int32
	var w, bq, cE, at, cF, fw, fx, cG, aa, cH, K, cI, D, ab, cJ, j int32
	var x, E, y, z, A, aP, fy, cK, fz, br, fA, fB, fC, aQ, fD, cL int32
	var fE, L, fF, fG, fH, fI, fJ, fK, fL, ac, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, n, bs, cM, cN, cO, cP, aR, cQ, fU, fV, fW, fX, cR, cS int32
	var cT, cU, bt, cV, fY, au, fZ, o, bu, cW, cX, cY, cZ, aS, c0, f0 int32
	var f1, f2, f3, c1, c2, c3, c4, bv, c5, f4, av, c6, c7, f5, c8, aT int32
	var f6, p, bw, c9, da, db, dc, aU, dd, f7, f8, f9, ga, de, df, dg int32
	var dh, bx, di, gb, aw, aV, gc, dj, dk, by, dl, dm, gd, q, bz, dn int32
	var do, dp, dq, aW, dr, ge, gf, gg, gh, ds, dt, du, dv, bA, dw, gi int32
	var ax, bB, gj, dx, N, dy, dz, dA, gk, dB, O, gl, dC, dD, gm, f int32
	var r, ay, gn, d, dE, dF, gp, gq, gr, gs, gt, bC, gu, gv, gw, gx int32
	var C, gy, dG, gz, dH, dI, gA, dJ, dK, gB, gC, gD, gE, gF, gG, dL int32
	var ad, gH, dM, ae, gI, dN, af, aX, aY, aZ, a0, dO, dP, gJ, dQ, a1 int32
	var gK, a2, a3, dR, F, P, Q, bD, gL, dS, R, gM, a4, dT, S, bE int32
	var gN, a5, dU, gO, a6, az, dV, gP, dW, a7, dX, dY, gQ, ag, gR, bF int32
	var dZ, aA, d0, gS, gT, d1, d2, d3, d4, d5, gU, d6, T, gV, aB, aC int32
	var aD, aE, aF, aG, d7, bG, d8, bH, a8, bI, bJ, a9, d9, ea, gW, gX int32
	var G, U, V, W, X, g, eb, bK, ec, ed, ee, ef, ba, eg, gY, gZ int32
	var g0, g1, eh, ei, ej, ek, bL, el, g2, aH, s, bM, em, en, eo, ep int32
	var bb, eq, g3, g4, g5, g6, er, es, et, eu, bN, ev, g7, aI, ew, ex int32
	var g8, t, bO, ey, ez, eA, eB, bc, eC, g9, ha, hb, hc, eD, eE, eF int32
	var eG, bP, eH, hd, aJ, ah, ai, aj, ak, al, am, eI, eJ, bQ, eK, eL int32
	var eM, eN, Y, bR int32
	var bS, he, hf, hg, hh, hi, hj, bT, bU, bV, hk, hl, bd, eO, eP, eQ int64
	var aK, be, hm, hn, ho, eR, hp, hq, hr, hs, ht, hu, bW, bX, bY, hv int64
	var hw, bf, bg, eS, bZ int64
	_ = gP
	H = 0
	bS = 0
	eT = m.G0
	b = eT - 96
	m.G0 = b
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU == H {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an == eV {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an + 16
	Z = *(*int32)(unsafe.Add(a, uint32(an)))
	if Z == -1 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eX
	he = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	b0 = 0
	if Z < b0 {
		goto Y
	}
	b1 = 21
Z:
	switch b1 + -20 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	gJ = m.G0
	dQ = 16
	a1 = gJ - dQ
	m.G0 = a1
	Fn628(m, a1, b)
	a = m.M
	gK = Fn1556(m, a1, b+95, 1087160)
	a = m.M
	Fn324(m, b)
	a = m.M
	m.G0 = a1 + dQ
	Y = gK
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	bR = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 96
	return
J:
	eN = eJ & 255
	if eN == 0 {
		Y = bQ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI<<8 | eN
	bR = 0
	goto I
f:
	eI = ak & 16777215
	eJ = ah
	bQ = ai
	eK = aj
	eL = al
	eM = am
	goto J
g:
	if K == G {
		goto ac
	}
	g = G
	eb = int32(uint32(K-G) >> 5)
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK < 0 {
		goto ae
	}
	ec = 21
af:
	switch ec {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto ag
	case 14:
		goto ah
	case 17, 19:
		goto ai
	case 20:
		goto aj
	default:
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee == 0 {
		goto ak
	}
	ef = ee
	ba = ed
al:
	Fn324(m, ba)
	a = m.M
	Fn324(m, ba+16)
	a = m.M
	eg = ef + -1
	if eg != 0 {
		ef = eg
		ba = ba + 32
		goto al
	}
ak:
	if bK == 0 {
		goto h
	}
	aH = ed
q:
	Fn1867(m, aH)
	a = m.M
h:
	s = g + 16
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if bM < 0 {
		goto am
	}
	em = 21
an:
	switch em {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto ao
	case 14:
		goto ap
	case 17, 19:
		goto aq
	case 20:
		goto ar
	default:
	}
	en = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eo == 0 {
		goto as
	}
	ep = eo
	bb = en
at:
	Fn324(m, bb)
	a = m.M
	Fn324(m, bb+16)
	a = m.M
	eq = ep + -1
	if eq != 0 {
		ep = eq
		bb = bb + 32
		goto at
	}
as:
	if bM == 0 {
		goto i
	}
	aI = en
r:
	Fn1867(m, aI)
	a = m.M
i:
	ew = eb + -1
	if ew != 0 {
		g = g + 32
		eb = ew
		goto ad
	}
ac:
	if Z != 0 {
		Fn1868(m, aa)
		a = m.M
	}
	ex = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g8 != -1 {
		goto au
	}
	ah = ex
	ai = U
	aj = K
	ak = V
	al = W
	am = X
	goto f
K:
	a9 = a8<<8 | d8&252
	d9 = a9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea + -1
	if ea != 0 {
		G = bG
		U = bH
		V = a8
		W = bI
		X = bJ
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if gW != 0 {
		gX = *(*int32)(unsafe.Add(a, uint32(a9+4)))
		Fn1868(m, gX)
		a = m.M
	}
	Fn1868(m, a9)
	a = m.M
	G = bG
	U = bH
	V = a8
	W = bI
	X = bJ
	goto g
s:
	d7 = 3
	if aC&d7 != d7 {
		G = aB
		U = aD
		V = aE
		W = aF
		X = aG
		goto g
	}
	bG = aB
	d8 = aC
	bH = aD
	a8 = aE
	bI = aF
	bJ = aG
	goto K
L:
	gU = m.G0
	d6 = 16
	T = gU - d6
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(T))) = 1084510
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(T)
	gV = Fn629(m, 1060390, T+8)
	a = m.M
	m.G0 = T + d6
	aB = d1
	aC = d2
	aD = gV
	aE = d3
	aF = d4
	aG = d5
	goto s
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if base.I32_wrap_i64(eS)&1 == 0 {
		d1 = a2
		d2 = a3
		d3 = F
		d4 = P
		d5 = Q
		goto L
	}
	bD = a3 & 255
	if bD != 0 {
		goto av
	}
	gL = m.G0
	dS = 16
	R = gL - dS
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = 1084512
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(R)
	gM = Fn629(m, 1060390, R+8)
	a = m.M
	m.G0 = R + dS
	G = a2
	U = gM
	V = F
	W = P
	X = Q
	goto g
E:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(dP)
	bR = dP
	goto I
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	cH = cG << 5
	K = aa + cH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if cG != 0 {
		goto aw
	}
	d1 = aa
	d2 = b0
	d3 = H
	d4 = H
	d5 = H
	goto L
aa:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = k + bh<<4
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bh == 0 {
		ca = k
		goto N
	}
	bi = k + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 == -1 {
		ca = bi
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eY
	hf = *(*int64)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	e = b + 72
	l = b + 16
	ap = 0
	eZ = m.G0
	c = eZ - 32
	m.G0 = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b4 < ap {
		goto ax
	}
	b5 = 21
ay:
	switch b5 + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	default:
	}
	e0 = Fn455(m, l, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e0
aH:
	m.G0 = c + 32
	bk = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e9 == bk {
		cc = bi
		goto O
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b6 = 0
	if bh != 1 {
		goto aI
	}
	I = bi
	J = b6
	aL = bk
	bd = bS
P:
	if J&255 != 0 {
		goto aJ
	}
	b8 = 1
	ff = m.G0
	b9 = 32
	u = ff - b9
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1085936
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b8
	eO = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(eO)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(b8)<<(uint(eO)%64) | base.I64_extend_i32_u(u+4)
	fg = Fn629(m, 1049375, u+16)
	a = m.M
	m.G0 = u + b9
	aq = I
	aM = fg
Q:
	if ao == aq {
		goto aK
	}
	h = aq
	cd = int32(uint32(ao-aq) >> 4)
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if bm < 0 {
		goto aM
	}
	ce = 21
aN:
	switch ce {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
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
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg == 0 {
		goto aS
	}
	ch = cg
	aN = cf
aT:
	Fn324(m, aN)
	a = m.M
	Fn324(m, aN+16)
	a = m.M
	ci = ch + -1
	if ci != 0 {
		ch = ci
		aN = aN + 32
		goto aT
	}
aS:
	if bm == 0 {
		goto j
	}
	ar = cf
t:
	Fn1867(m, ar)
	a = m.M
j:
	co = cd + -1
	if co != 0 {
		h = h + 16
		cd = co
		goto aL
	}
aK:
	if b2 == 0 {
		Y = aM
		goto e
	}
	Fn1868(m, k)
	a = m.M
	Y = aM
	goto e
Y:
	b1 = Z ^ -2147483648
	goto Z
aJ:
	cp = int32(uint32(ao-I) >> 4)
	fp = base.B2i32(ao == I)
	if ao == I {
		goto aU
	}
	i = I
	cq = cp
aV:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo < 0 {
		goto aW
	}
	cr = 21
aX:
	switch cr {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto aY
	case 14:
		goto aZ
	case 17, 19:
		goto a0
	case 20:
		goto a1
	default:
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ct == 0 {
		goto a2
	}
	cu = ct
	aO = cs
a3:
	Fn324(m, aO)
	a = m.M
	Fn324(m, aO+16)
	a = m.M
	cv = cu + -1
	if cv != 0 {
		cu = cv
		aO = aO + 32
		goto a3
	}
a2:
	if bo == 0 {
		goto k
	}
	as = cs
u:
	Fn1867(m, as)
	a = m.M
k:
	cB = cq + -1
	if cB != 0 {
		i = i + 16
		cq = cB
		goto aV
	}
aU:
	if b2 != 0 {
		Fn1868(m, k)
		a = m.M
	}
	if fp == 0 {
		goto a4
	}
	eI = int32(uint32(J) >> 8)
	eJ = J
	bQ = fb
	eK = fa
	eL = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	eM = base.I32_wrap_i64(bd)
	goto J
O:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = cc
	aM = fj
	goto Q
N:
	fh = m.G0
	cb = 32
	v = fh - cb
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1084152
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1085936
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	eP = 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(eP)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(eP)%64) | base.I64_extend_i32_u(v+4)
	fi = Fn629(m, 1049375, v+16)
	a = m.M
	m.G0 = v + cb
	aq = ca
	aM = fi
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	Fn324(m, l)
	a = m.M
	goto aH
v:
	B = 0
	goto b
aG:
	bV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if -1 < bV {
		goto a5
	}
	e7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	e8 = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e8
	B = 1
	goto b
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if -1 < bj {
		goto a6
	}
	e5 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(bj)
	e6 = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e6
	B = 1
	goto b
aE:
	bU = int64(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if -1 < bU {
		goto a7
	}
	e3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e3)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	e4 = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e4
	B = 1
	goto b
aD:
	bT = int64(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if -1 < bT {
		goto a8
	}
	e1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e1)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bT
	e2 = Fn1573(m, c+8, c+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e2
	B = 1
	goto b
aC:
	hj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hj
	B = ap
	goto b
aB:
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hi
	B = ap
	goto b
aA:
	hh = int64(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hh
	B = ap
	goto b
az:
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hg
	B = ap
	goto b
ax:
	b5 = b4 ^ -2147483648
	goto ay
a8:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bT
	goto v
a7:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	goto v
a6:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(bj)
	goto v
a5:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bV
	goto v
aI:
	bl = k + 32
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b7 == -1 {
		I = bl
		J = b6
		aL = bk
		bd = bS
		goto P
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	hk = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	Fn457(m, b+72, b+16)
	a = m.M
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if fd == 0 {
		cc = bl
		goto O
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = bl
	J = fe
	aL = 2
	bd = hl
	goto P
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cl == 0 {
		goto a9
	}
	cm = cl
	bn = ck
ba:
	Fn324(m, bn)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		bn = bn + 16
		goto ba
	}
a9:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fo == 0 {
		goto j
	}
	ar = ck
	goto t
aQ:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn324(m, cj)
	a = m.M
	ar = cj
	goto t
aP:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fm == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = fn
	goto t
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fk == 0 {
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = fl
	goto t
aM:
	ce = bm ^ -2147483648
	goto aN
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cy == 0 {
		goto bb
	}
	cz = cy
	bp = cx
bc:
	Fn324(m, bp)
	a = m.M
	cA = cz + -1
	if cA != 0 {
		cz = cA
		bp = bp + 16
		goto bc
	}
bb:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fu == 0 {
		goto k
	}
	as = cx
	goto u
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn324(m, cw)
	a = m.M
	as = cw
	goto u
aZ:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fs == 0 {
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = ft
	goto u
aY:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fq == 0 {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = fr
	goto u
aW:
	cr = bo ^ -2147483648
	goto aX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	cC = 16
	fv = m.G0
	cD = 32
	w = fv - cD
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1096492
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + cC
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cp + aL
	eQ = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(65))<<(uint(eQ)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(eQ)%64) | base.I64_extend_i32_u(w+4)
	bq = Fn629(m, 1049375, w+cC)
	a = m.M
	m.G0 = w + cD
	cE = 3
	if J&cE != cE {
		Y = bq
		goto e
	}
	at = J & -4
	cF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cF + -1
	if cF != 0 {
		Y = bq
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	if fw != 0 {
		fx = *(*int32)(unsafe.Add(a, uint32(at+4)))
		Fn1868(m, fx)
		a = m.M
	}
	Fn1868(m, at)
	a = m.M
	Y = bq
	goto e
aw:
	cI = 4
	D = b + 72 | cI
	ab = b + 16 | cI
	cJ = 0
	j = aa
	x = cJ
	E = cJ
	aK = 0
	y = H
	z = H
	A = H
	be = bS
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP == -1 {
		goto be
	}
	fy = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fy
	hm = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if aP < 0 {
		goto bf
	}
	cK = 21
bg:
	switch cK + -1 {
	case 0:
		goto bh
	default:
	case 3:
		goto bi
	case 11:
		goto bj
	case 12:
		goto bk
	case 13:
		goto bl
	case 14:
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	c6 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c6
	c7 = b + 72
	f5 = m.G0
	c8 = 16
	aT = f5 - c8
	m.G0 = aT
	Fn628(m, aT, c7)
	a = m.M
	f6 = Fn1556(m, aT, b+95, 1087512)
	a = m.M
	Fn324(m, c7)
	a = m.M
	m.G0 = aT + c8
	aB = c6
	aC = x
	aD = f6
	aE = y
	aF = z
	aG = A
	goto s
bn:
	a2 = K
	a3 = aX
	dR = int32(uint32(cH+-32)>>5) + 1
	eS = bf
	F = aY
	P = aZ
	Q = a0
	bZ = bg
	goto M
F:
	dO = j + 32
	if dO != K {
		j = dO
		x = aX
		E = E + 1
		aK = bf
		y = aY
		z = aZ
		A = a0
		be = bg
		goto bd
	}
	goto bn
bo:
	gI = m.G0
	dN = 16
	af = gI - dN
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(af))) = 1085996
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(dN)<<32 | base.I64_extend_i32_u(af)
	Fn92(m, 1050220, af+8, 1086040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	gH = m.G0
	dM = 16
	ae = gH - dM
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1085996
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(dM)<<32 | base.I64_extend_i32_u(ae)
	Fn92(m, 1050220, ae+8, 1086040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gG = m.G0
	dL = 16
	ad = gG - dL
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1085996
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(dL)<<32 | base.I64_extend_i32_u(ad)
	Fn92(m, 1050220, ad+8, 1086040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dI = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	if dH == dI {
		goto bo
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gA
	hw = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	Fn457(m, b+56, b+72)
	a = m.M
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dJ != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dK = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	gB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = dK
	U = gB
	V = y
	W = z
	X = A
	goto g
R:
	if aK != 1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dA = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA
	gk = m.G0
	dB = 16
	O = gk - dB
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = 1084510
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(O)
	gl = Fn629(m, 1060410, O+8)
	a = m.M
	m.G0 = O + dB
	aB = dA
	aC = x
	aD = gl
	aE = y
	aF = z
	aG = A
	goto s
S:
	if x&255 == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	bB = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	gj = m.G0
	dx = 16
	N = gj - dx
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = 1084512
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(N)
	dy = Fn629(m, 1060410, N+8)
	a = m.M
	m.G0 = N + dx
	dz = 3
	if x&dz == dz {
		bG = bB
		d8 = x
		bH = dy
		a8 = y
		bI = z
		bJ = A
		goto K
	}
	G = bB
	U = dy
	V = y
	W = z
	X = A
	goto g
T:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dm = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm
	if dl == dm {
		goto bq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gd
	hp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	q = b + 72
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if bz < 0 {
		goto bu
	}
	dn = 21
bv:
	switch dn {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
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
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dp == 0 {
		goto bA
	}
	dq = dp
	aW = do
bB:
	Fn324(m, aW)
	a = m.M
	Fn324(m, aW+16)
	a = m.M
	dr = dq + -1
	if dr != 0 {
		dq = dr
		aW = aW + 32
		goto bB
	}
bA:
	if bz == 0 {
		goto l
	}
	ax = do
w:
	Fn1867(m, ax)
	a = m.M
l:
	aX = x
	bf = aK
	aY = y
	aZ = z
	a0 = A
	bg = be
	goto F
G:
	switch by {
	default:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	}
U:
	Fn1868(m, dj)
	a = m.M
	by = dk
	goto G
H:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gc == 0 {
		by = aV
		goto G
	}
	dj = L
	dk = aV
	goto U
d:
	aV = 2
	goto H
a:
	p = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw < 0 {
		goto bC
	}
	c9 = 21
bD:
	switch c9 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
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
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if db == 0 {
		goto bI
	}
	dc = db
	aU = da
bJ:
	Fn324(m, aU)
	a = m.M
	Fn324(m, aU+16)
	a = m.M
	dd = dc + -1
	if dd != 0 {
		dc = dd
		aU = aU + 32
		goto bJ
	}
bI:
	if bw == 0 {
		goto m
	}
	aw = da
x:
	Fn1867(m, aw)
	a = m.M
m:
	goto T
be:
	a2 = j + 32
	a3 = x
	dR = E
	eS = aK
	F = y
	P = z
	Q = A
	bZ = be
	goto M
y:
	o = b + 72
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if bu < 0 {
		goto bK
	}
	cW = 21
bL:
	switch cW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto bM
	case 14:
		goto bN
	case 17, 19:
		goto bO
	case 20:
		goto bP
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cY == 0 {
		goto bQ
	}
	cZ = cY
	aS = cX
bR:
	Fn324(m, aS)
	a = m.M
	Fn324(m, aS+16)
	a = m.M
	c0 = cZ + -1
	if c0 != 0 {
		cZ = c0
		aS = aS + 32
		goto bR
	}
bQ:
	if bu == 0 {
		goto n
	}
	av = cX
z:
	Fn1867(m, av)
	a = m.M
n:
	goto R
bS:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	if fZ != 25705 {
		goto a
	}
	goto y
A:
	n = b + 72
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if bs < 0 {
		goto bT
	}
	cM = 21
bU:
	switch cM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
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
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cO == 0 {
		goto bZ
	}
	cP = cO
	aR = cN
b0:
	Fn324(m, aR)
	a = m.M
	Fn324(m, aR+16)
	a = m.M
	cQ = cP + -1
	if cQ != 0 {
		cP = cQ
		aR = aR + 32
		goto b0
	}
bZ:
	if bs == 0 {
		goto o
	}
	au = cN
B:
	Fn1867(m, au)
	a = m.M
o:
	goto S
b1:
	fT = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fT != 1701667182 {
		goto a
	}
	goto A
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch fM + -2 {
	case 0:
		goto b2
	default:
		goto a
	case 2:
		goto b3
	}
bl:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch fF + -2 {
	case 0:
		goto b4
	default:
		goto d
	case 2:
		goto b5
	}
bk:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch fE + -2 {
	case 0:
		goto bS
	default:
		goto a
	case 2:
		goto b1
	}
bj:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch fA + -2 {
	case 0:
		goto b6
	default:
	case 2:
		goto b7
	}
V:
	aQ = 2
W:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fD != 0 {
		dj = br
		dk = aQ
		goto U
	}
	by = aQ
	goto G
bi:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if 1 < uint64(eR) {
		goto a
	}
	switch base.I32_wrap_i64(eR) {
	default:
		goto y
	case 1:
		goto A
	}
bh:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	switch fz {
	case 0:
		goto y
	case 1:
		goto A
	default:
		goto a
	}
bf:
	cK = aP ^ -2147483648
	goto bg
b7:
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if fC != 1701667182 {
		goto V
	}
	aQ = 1
	goto W
b6:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if fB != 25705 {
		goto V
	}
	aQ = 0
	goto W
b5:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fI != 110 {
		goto d
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if fJ != 97 {
		goto d
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if fK != 109 {
		goto d
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if fL != 101 {
		goto d
	}
	aV = 1
	goto H
b4:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fG != 105 {
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if fH != 100 {
		goto d
	}
	aV = 0
	goto H
b3:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fP != 110 {
		goto a
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fQ != 97 {
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if fR != 109 {
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if fS == 101 {
		goto A
	}
	goto a
b2:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fN != 105 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fO != 100 {
		goto a
	}
	goto y
bY:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cT == 0 {
		goto b8
	}
	cU = cT
	bt = cS
b9:
	Fn324(m, bt)
	a = m.M
	cV = cU + -1
	if cV != 0 {
		cU = cV
		bt = bt + 16
		goto b9
	}
b8:
	fY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fY == 0 {
		goto o
	}
	au = cS
	goto B
bX:
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn324(m, cR)
	a = m.M
	au = cR
	goto B
bW:
	fW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fW == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = fX
	goto B
bV:
	fU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fU == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = fV
	goto B
bT:
	cM = bs ^ -2147483648
	goto bU
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c3 == 0 {
		goto ca
	}
	c4 = c3
	bv = c2
cb:
	Fn324(m, bv)
	a = m.M
	c5 = c4 + -1
	if c5 != 0 {
		c4 = c5
		bv = bv + 16
		goto cb
	}
ca:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f4 == 0 {
		goto n
	}
	av = c2
	goto z
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn324(m, c1)
	a = m.M
	av = c1
	goto z
bN:
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f2 == 0 {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = f3
	goto z
bM:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f0 == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = f1
	goto z
bK:
	cW = bu ^ -2147483648
	goto bL
bH:
	df = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dg == 0 {
		goto cc
	}
	dh = dg
	bx = df
cd:
	Fn324(m, bx)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		bx = bx + 16
		goto cd
	}
cc:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if gb == 0 {
		goto m
	}
	aw = df
	goto x
bG:
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn324(m, de)
	a = m.M
	aw = de
	goto x
bF:
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f9 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = ga
	goto x
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f7 == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = f8
	goto x
bC:
	c9 = bw ^ -2147483648
	goto bD
bz:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	du = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if du == 0 {
		goto ce
	}
	dv = du
	bA = dt
cf:
	Fn324(m, bA)
	a = m.M
	dw = dv + -1
	if dw != 0 {
		dv = dw
		bA = bA + 16
		goto cf
	}
ce:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gi == 0 {
		goto l
	}
	ax = dt
	goto w
by:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn324(m, ds)
	a = m.M
	ax = ds
	goto w
bx:
	gg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gg == 0 {
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = gh
	goto w
bw:
	ge = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ge == 0 {
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = gf
	goto w
bu:
	dn = bz ^ -2147483648
	goto bv
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dD = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dD
	if dC == dD {
		goto bp
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gm
	hq = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	f = b + 56
	r = b + 72
	ay = 0
	gn = m.G0
	d = gn - 32
	m.G0 = d
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE < ay {
		goto cg
	}
	dF = 21
ch:
	switch dF + -1 {
	case 0:
		goto ci
	case 1:
		goto cj
	case 2:
		goto ck
	case 3:
		goto cl
	case 4:
		goto cm
	case 5:
		goto cn
	case 6:
		goto co
	case 7:
		goto cp
	default:
	}
	gp = Fn455(m, r, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gp
cq:
	m.G0 = d + 32
	gy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gy == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dG = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aB = dG
	aC = x
	aD = gz
	aE = y
	aF = z
	aG = A
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	Fn324(m, r)
	a = m.M
	goto cq
C:
	C = 0
	goto c
cp:
	bY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if -1 < bY {
		goto cs
	}
	gw = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gw)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	gx = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gx
	C = 1
	goto c
co:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if -1 < bC {
		goto ct
	}
	gu = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bC)
	gv = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gv
	C = 1
	goto c
cn:
	bX = int64(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if -1 < bX {
		goto cu
	}
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gs)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
	gt = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gt
	C = 1
	goto c
cm:
	bW = int64(*(*int8)(unsafe.Add(a, uint32(r)+4)))
	if -1 < bW {
		goto cv
	}
	gq = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bW
	gr = Fn1573(m, d+8, d+31, 1082920)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gr
	C = 1
	goto c
cl:
	hu = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hu
	C = ay
	goto c
ck:
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ht
	C = ay
	goto c
cj:
	hs = int64(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hs
	C = ay
	goto c
ci:
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hr
	C = ay
	goto c
cg:
	dF = dE ^ -2147483648
	goto ch
cv:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	goto C
cu:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bX
	goto C
ct:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bC)
	goto C
cs:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	goto C
cr:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aX = x
	bf = 1
	aY = y
	aZ = z
	a0 = A
	bg = hv
	goto F
bs:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+57)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX = dJ
	bf = aK
	aY = gC | gD<<16
	aZ = gE
	a0 = gF
	bg = be
	goto F
av:
	a4 = base.I32_wrap_i64(int64(uint64(bZ) >> 32))
	dT = 16
	S = b + dT
	bE = 0
	gN = m.G0
	a5 = gN - dT
	m.G0 = a5
	dU = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if dU == bE {
		ag = bE
		goto X
	}
	gO = *(*int32)(unsafe.Add(a, uint32(S)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	az = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dV = int32(uint32(a6-az) >> 5)
	gP = base.B2i32(a6 == az)
	if a6 == az {
		goto cw
	}
	dW = dV
	a7 = az
cx:
	Fn324(m, a7)
	a = m.M
	Fn324(m, a7+16)
	a = m.M
	dX = dW + -1
	if dX != 0 {
		dW = dX
		a7 = a7 + 32
		goto cx
	}
cw:
	if gO == 0 {
		goto cy
	}
	Fn1867(m, dU)
	a = m.M
cy:
	if a6 == az {
		ag = bE
		goto X
	}
	dY = *(*int32)(unsafe.Add(a, uint32(S)+32))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dY
	gQ = Fn460(m, dY+dV, a5+12, 1093576)
	a = m.M
	ag = gQ
X:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if gR == -1 {
		goto cz
	}
	Fn324(m, S)
	a = m.M
cz:
	m.G0 = a5 + 16
	if ag == 0 {
		goto cA
	}
	bF = 0
	dZ = 3
	if bD&dZ != dZ {
		ah = bF
		ai = ag
		aj = a4
		ak = F
		al = P
		am = Q
		goto f
	}
	aA = (F<<8 | bD) & -4
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d0 + -1
	if d0 != 0 {
		ah = bF
		ai = ag
		aj = a4
		ak = F
		al = P
		am = Q
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gS != 0 {
		gT = *(*int32)(unsafe.Add(a, uint32(aA+4)))
		Fn1868(m, gT)
		a = m.M
	}
	Fn1868(m, aA)
	a = m.M
	ah = bF
	ai = ag
	aj = a4
	ak = F
	al = P
	am = Q
	goto f
cA:
	ah = a3
	ai = base.I32_wrap_i64(bZ)
	aj = a4
	ak = F
	al = P
	am = Q
	goto f
aj:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ej == 0 {
		goto cB
	}
	ek = ej
	bL = ei
cC:
	Fn324(m, bL)
	a = m.M
	el = ek + -1
	if el != 0 {
		ek = el
		bL = bL + 16
		goto cC
	}
cB:
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if g2 == 0 {
		goto h
	}
	aH = ei
	goto q
ai:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn324(m, eh)
	a = m.M
	aH = eh
	goto q
ah:
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if g0 == 0 {
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = g1
	goto q
ag:
	gY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gY == 0 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = gZ
	goto q
ae:
	ec = bK ^ -2147483648
	goto af
ar:
	es = *(*int32)(unsafe.Add(a, uint32(s)+8))
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if et == 0 {
		goto cD
	}
	eu = et
	bN = es
cE:
	Fn324(m, bN)
	a = m.M
	ev = eu + -1
	if ev != 0 {
		eu = ev
		bN = bN + 16
		goto cE
	}
cD:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g7 == 0 {
		goto i
	}
	aI = es
	goto r
aq:
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn324(m, er)
	a = m.M
	aI = er
	goto r
ap:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g5 == 0 {
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = g6
	goto r
ao:
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g3 == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = g4
	goto r
am:
	em = bM ^ -2147483648
	goto an
au:
	t = b + 16
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if bO < 0 {
		goto cF
	}
	ey = 21
cG:
	switch ey {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto cH
	case 14:
		goto cI
	case 17, 19:
		goto cJ
	case 20:
		goto cK
	default:
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eA == 0 {
		goto cL
	}
	eB = eA
	bc = ez
cM:
	Fn324(m, bc)
	a = m.M
	Fn324(m, bc+16)
	a = m.M
	eC = eB + -1
	if eC != 0 {
		eB = eC
		bc = bc + 32
		goto cM
	}
cL:
	if bO == 0 {
		goto p
	}
	aJ = ez
D:
	Fn1867(m, aJ)
	a = m.M
p:
	ah = ex
	ai = U
	aj = K
	ak = V
	al = W
	am = X
	goto f
cK:
	eE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if eF == 0 {
		goto cN
	}
	eG = eF
	bP = eE
cO:
	Fn324(m, bP)
	a = m.M
	eH = eG + -1
	if eH != 0 {
		eG = eH
		bP = bP + 16
		goto cO
	}
cN:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hd == 0 {
		goto p
	}
	aJ = eE
	goto D
cJ:
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn324(m, eD)
	a = m.M
	aJ = eD
	goto D
cI:
	hb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hb == 0 {
		goto p
	}
	hc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = hc
	goto D
cH:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if g9 == 0 {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = ha
	goto D
cF:
	ey = bO ^ -2147483648
	goto cG
}
func Fn741(m *base.Module, l0 int32) int32 {
	a := m.M
	var bs, b, bt, aC, z, bu, H, aa, aD, aE, i, j, bv, I, ab, A int32
	var bw, k, r, aF, aG, aH, ac, aI, bx, J, aJ, ad, ae, by, bz, aK int32
	var bA, bB, K, bC, l, af, aL, bD, aM, ag, bE, bF, bG, bH, bI, ah int32
	var aN, L, aO, bJ, bK, bL, bM, s, aP, e, bN, ai, aQ, N, aj, aR int32
	var aS, O, ak, al, aT, aU, am, aV, aW, an, aX, ao, bO, ap, aY, bP int32
	var aZ, n, bQ, bR, a0, a1, o, f, bS, bT, a2, aq, bU, B, P, a3 int32
	var bV, bW, g, bX, Q, bY, R, t, a4, a5, a6, bZ, a7, b0, b1, a8 int32
	var ar, b2, a9, ba, b3, C, b4, D, bb, u, b5, b6, bc, as, b7, bd int32
	var at, b8, b9, S, d, E, ca, F, be, T, v, cb, w, cc, bf, cd int32
	var bg, au, ce, bh, cf, bi, p, q, bj, cg, c, av, ch, aw, ci, bk int32
	var ax, cj, G, U, bl, ck, cl, h, cm, V, cn, co, cp, cq, W, X int32
	var x, ay, az, Y, bm, cr, bn, cs, ct, bo, aA, cu, bp, y, cv int32
	var cw, cx, aB, cy, bq, br, Z, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK int64
	_, _ = b4, ca
	bs = m.G0
	b = bs - 144
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = Fn1865(m, 56)
	a = m.M
	if z == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+776))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 8
	H = Fn1865(m, 780)
	a = m.M
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H)+776)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	aa = Fn1865(m, 8)
	a = m.M
	if aa == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	i = aE
	j = z
a:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = i
	ab = j
	A = bv
v:
	if A == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 16
	p = I
	q = ab
	bj = A
x:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cg + -1
	c = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2147483647 <= uint32(av) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av + 1
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ch != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	i = p
	j = q
	goto a
b:
	y = Fn1865(m, 56)
	a = m.M
	if y == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	cK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = cK
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cv
	m.G0 = b + 144
	return y + 8
s:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto B
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bJ != 0 {
		bK = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn1868(m, bK)
		a = m.M
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	bL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bM == 0 {
		goto b
	}
	s = Fn1865(m, 56)
	a = m.M
	if s == 0 {
		goto D
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	e = Fn1865(m, 56)
	a = m.M
	if e == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 1701736270
	bN = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int64)(unsafe.Add(a, uint32(ai)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = Fn1865(m, 780)
	a = m.M
	if N == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N)+776)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	aj = Fn1865(m, 8)
	a = m.M
	if aj == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4294967297
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	if aQ == aR {
		goto k
	}
	aS = 8
	O = b + 88 | 1
	ak = ai
	al = ai + aS
	aT = aQ
	aB = (cx ^ -1) & -9187201950435737472
H:
	if aB != 0 {
		an = ak
		aX = al
		Z = aB
		goto I
	}
	aU = ak
	am = al
J:
	aV = am + 8
	aW = aU + -160
	cy = *(*int64)(unsafe.Add(a, uint32(am)))
	bq = -9187201950435737472
	br = cy & bq
	if br == bq {
		aU = aW
		am = aV
		goto J
	}
	an = aW
	aX = aV
	Z = br ^ -9187201950435737472
I:
	ao = an + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(Z)))>>3))*20
	bO = *(*int32)(unsafe.Add(a, uint32(ao+-8)))
	if bO != 1 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao+-4)))
	if ap&7 != 0 {
		goto L
	}
	aY = ap + -8
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ == 0 {
		goto c
	}
L:
	n = Fn1865(m, 56)
	a = m.M
	if n == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n)+17)) = 1701670739
	bQ = 17
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	a1 = n + 8
N:
	o = b + 88
	f = ao + -20
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bS&3 + -1 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bT
	cz = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cz
l:
	cB = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = bZ
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if a7 == 0 {
		goto k
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(O))) = cC
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+135))
	*(*int32)(unsafe.Add(a, uint32(O)+7)) = b0
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(a7)
	Fn742(m, b+24, b+116, b+88, a1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b1 == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8&7 != 0 {
		goto d
	}
	ar = a8 + -8
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	a9 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	if a9 != 0 {
		goto d
	}
	Fn244(m, b+72)
	a = m.M
d:
	ba = aT + -1
	if ba != 0 {
		ak = an
		al = aX
		aT = ba
		aB = (Z + -1) & Z
		goto H
	}
k:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cD
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	C = Fn1865(m, 16)
	a = m.M
	if C == 0 {
		goto Q
	}
	b4 = 0
	cE = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(C))) = cF
	D = Fn1865(m, 16)
	a = m.M
	if D == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D | 3
	u = Fn1865(m, 56)
	a = m.M
	if u == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = cG
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b5
	Fn742(m, b+16, b+40, b+88, u+8)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b6 == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bc&7 != 0 {
		goto e
	}
	as = bc + -8
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	bd = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if bd != 0 {
		goto e
	}
	Fn244(m, b+88)
	a = m.M
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if at != 0 {
		goto T
	}
	S = 1
	d = 0
m:
	E = Fn1865(m, 16)
	a = m.M
	if E == 0 {
		goto U
	}
	ca = 0
	cH = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(E))) = cI
	F = Fn1865(m, 16)
	a = m.M
	if F == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	be = 16
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F | 3
	if d != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 72340172838076673
n:
	w = Fn1865(m, 56)
	a = m.M
	if w == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = cJ
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = cc
	bf = 8
	Fn742(m, b+bf, b+40, b+88, w+bf)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cd == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg&7 != 0 {
		goto f
	}
	au = bg + -8
	ce = *(*int32)(unsafe.Add(a, uint32(au)))
	bh = ce + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	if bh != 0 {
		goto f
	}
	Fn244(m, b+88)
	a = m.M
f:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	if bi != 0 {
		goto b
	}
	Fn244(m, b+88)
	a = m.M
	goto b
j:
	if I == 0 {
		goto o
	}
	k = I
	r = ab
Y:
	aF = k << 3
	aG = r + aF
	aH = aG + -4
	ac = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ac == 0 {
		goto Z
	}
	aI = base.I32_ctz(ac)
	*(*int32)(unsafe.Add(a, uint32(aH))) = ac & base.I32_rotl(int32(-2), aI)
	bx = *(*int32)(unsafe.Add(a, uint32(aG+-8)))
	J = bx + aI*24
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if aJ == 2 {
		goto aa
	}
	switch aJ {
	default:
	case 1:
		goto ab
	}
	p = k
	q = r
	bj = J + 8
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto j
o:
	goto C
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if L != 0 {
		k = L
		r = aO
		goto Y
	}
	goto o
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aK)+776))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != bB {
		ah = r
		goto q
	}
	K = b + 88
	bC = m.G0
	l = bC - 16
	m.G0 = l
	af = 4
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aM = aL << 1
	if uint32(af) < uint32(aM) {
		goto ac
	}
	ag = af
ad:
	Fn433(m, l+af, aL, bD, ag, 4, 8)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bE != 1 {
		goto ae
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, bF, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ad = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	by = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae + bz<<4
	I = k
	ab = r
	A = ae
	goto v
Z:
	L = k + -1
	aO = r
	goto p
q:
	aN = ah + aF
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK + 8
	L = k + 1
	aO = ah
	goto p
af:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ah = bI
	goto q
ac:
	ag = aM
	goto ad
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bH
	m.G0 = l + 16
	goto af
D:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 780, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = bR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		a1 = e + aS
		goto N
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	goto l
g:
	t = Fn1864(m, 16)
	a = m.M
	if t != 0 {
		goto ag
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bY
	cA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cA
	goto l
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = a2 ^ 3
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = bU
ai:
	if 4294967293 < uint32(B) {
		goto aj
	}
	P = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if P == B {
		goto ak
	}
	a3 = P
al:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a3
	if P != B {
		B = P
		goto ai
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = a2
	a5 = bW
	a6 = bV
	goto r
aj:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != 0 {
		goto am
	}
	R = 1
	goto g
ak:
	a3 = B + 1
	goto al
am:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = Fn1864(m, g)
	a = m.M
	if Q == 0 {
		goto ah
	}
	if g == 0 {
		R = Q
		goto g
	}
	base.MemoryCopy(m, Q, bX, g)
	R = Q
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	a4 = t | 3
	a5 = R
	a6 = g
	goto r
X:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn34(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn34(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	switch at&3 + -1 {
	default:
	case 1, 2:
		goto ap
	}
	S = l0 + 33
	d = int32(uint32(at) >> 2)
	goto m
ap:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = b9
	d = b8
	goto m
W:
	if uint32(d) < 12 {
		goto aq
	}
	T = Fn1865(m, d)
	a = m.M
	if T == 0 {
		goto ao
	}
	if d == 0 {
		goto ar
	}
	base.MemoryCopy(m, T, S, d)
ar:
	v = Fn1865(m, 16)
	a = m.M
	if v == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v | 3
	goto n
aq:
	if d == 0 {
		goto as
	}
	base.MemoryCopy(m, b+56|1, S, d)
as:
	cb = d<<2 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(cb)
	goto n
h:
	if aw&7 != 0 {
		goto at
	}
	bm = aw + -8
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = cr + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn == 0 {
		goto c
	}
at:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs + -1
	if Y&255 == 0 {
		i = p
		j = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(az)<<32 | base.I64_extend_i32_u(ay)
	Fn742(m, b+32, b+72, b+116, aw)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ct == 0 {
		i = p
		j = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo&7 != 0 {
		i = p
		j = q
		goto a
	}
	aA = bo + -8
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	bp = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aA
	if bp != 0 {
		i = p
		j = q
		goto a
	}
	Fn244(m, b+128)
	a = m.M
	i = p
	j = q
	goto a
i:
	x = Fn1865(m, 16)
	a = m.M
	if x != 0 {
		goto au
	}
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn34(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cq = m.G0
	W = cq - 16
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(W+15)
	Fn92(m, 1050220, W, 1088704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	switch ci&3 + -1 {
	default:
	case 2:
		goto aw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = co
	az = cn
	Y = cp
	goto h
aw:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = bk ^ 3
	cj = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = cj
ax:
	if 4294967293 < uint32(G) {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if U == G {
		goto az
	}
	bl = U
aA:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bl
	if U != G {
		G = U
		goto ax
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = cl
	az = ck
	Y = bk
	goto h
ay:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto aB
	}
	X = 1
	goto i
az:
	bl = G + 1
	goto aA
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = Fn1865(m, h)
	a = m.M
	if V == 0 {
		goto av
	}
	if h == 0 {
		X = V
		goto i
	}
	base.MemoryCopy(m, V, cm, h)
	X = V
	goto i
au:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	ay = X
	az = h
	Y = x | 3
	goto h
A:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c1, b, c2, c3, bp, bq, br, ao, c4, i, d, c5, c6, I, J, bs int32
	var bt, bu, ap, aq, ar, bv, c7, bw, bx, as, at, c8, by, Z, bz, c9 int32
	var bA, da, aa, bB, c, db, dc, au, dd, j, e, de, df, K, L, bC int32
	var bD, bE, av, aw, ax, bF, dg, bG, bH, ay, az, dh, bI, ab, bJ, di int32
	var bK, dj, ac, bL, z, bM, N, t, bN, A, aA, bO, bP, u, bQ, dk int32
	var dl, B, aB, bR, bS, dm, dn, do, dp, O, ad, aC, aD, aE, bT, bU int32
	var dq, P, C, bV, dr, ds, dt, aF, aG, aH, bW, bX, du, Q, R, D int32
	var dv, dw, S, dx, T, dy, n, dz, ae, dA, bY, bZ, aI, dB, f, E int32
	var dC, dD, aJ, aK, b0, b1, dE, aL, aM, aN, b2, b3, dF, dG, o, dH int32
	var dI, dJ, aO, aP, dK, dL, aQ, dM, b4, dN, af, aR, dO, aS, F, dP int32
	var g, dQ, dR, aT, aU, b5, b6, dS, aV, aW, aX, b7, b8, dT, dU, p int32
	var dV, dW, q, dX, dY, U, dZ, d0, aY, d1, d2, d3, ag, aZ, a0, a1 int32
	var a2, ah, b9, d4, ca, d5, r, d6, cb, cc, cd, a3, ce, cf, d7, cg int32
	var ch, ci, cj, a4, ck, cl, d8, cm, cn, s, a5, d9, ea, co, ai, a6 int32
	var a7, cp, cq, eb, a8, k, cr, v, aj, ec, ed, a9, ba, cs, ct, ee int32
	var ak, bb, bc, cu, cv, ef, l, V, al, bd, be, bf, cw, cx, eg, W int32
	var G, cy, eh, ei, ej, bg, bh, bi, cz, cA, ek, X, Y, H, el, cB int32
	var em, cC, am, en, cD, cE, eo, cF, w, cG, bj, x, cH, bk, cI, cJ int32
	var ep, cK, cL, eq, cM, cN, cO, er, cP, cQ, es, cR, cS, et, cT, eu int32
	var an, y, cU, bl, bm, cV, cW, bn, ev, cX, cY, ew, cZ, ex, ey, bo int32
	var ez, eA, h int32
	var c0, eB, eC, eD int64
	c1 = m.G0
	b = c1 - 816
	m.G0 = b
	switch l3 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(do) < 2 {
		goto F
	}
	dp = m.G0
	O = dp - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1096024
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 38
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1095968
	Fn1601(m, O+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1632(m, 784, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 816
	return
f:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+808))
	h = Fn1865(m, 784)
	a = m.M
	if h == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(h)+776)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ez
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + ak
	goto a
H:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+268))
	ey = *(*int32)(unsafe.Add(a, uint32(k)+264))
	bo = ex - ey
	goto f
g:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if al != 1 {
		goto I
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+264))
	bf = 2
	cw = *(*int32)(unsafe.Add(a, uint32(bd)+268))
	if cw == be {
		goto J
	}
	cx = bd + be<<(uint(bf)%32) + cw<<(uint(bf)%32) + (be^-1)<<(uint(bf)%32) + 8
K:
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	W = Fn1864(m, 272)
	a = m.M
	if W == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(W)+264)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eg
	*(*int64)(unsafe.Add(a, uint32(W))) = 4294967297
	X = W
	Y = 1
b:
	H = Fn1864(m, 784)
	a = m.M
	if H == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(H)+776)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	eD = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = eD
	el = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = el
	switch V - base.B2i32(V != 0) {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto a
	}
m:
	cn = b + 800
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch s - base.B2i32(s != 0) {
	default:
	case 1:
		goto P
	case 2:
		l = cn
		V = s
		goto g
	}
	if s&1 != 0 {
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = co
	k = co
n:
	if a8 == 0 {
		l = cn
		V = s
		goto g
	}
	cr = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+804))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+800))
	switch aj - base.B2i32(aj != cr) {
	default:
	case 1:
		goto R
	case 2:
		ak = cr
		goto h
	}
	if aj&1 == 0 {
		ak = v
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+264))
	ba = 2
	cs = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if cs == a9 {
		goto S
	}
	ct = v + a9<<(uint(ba)%32) + cs<<(uint(ba)%32) + (a9^-1)<<(uint(ba)%32) + 8
T:
	ee = *(*int32)(unsafe.Add(a, uint32(ct)))
	ak = ee
h:
	if 1 < uint32(s) {
		goto H
	}
	if s&1 == 0 {
		bo = k
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+264))
	bc = 2
	cu = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if cu == bb {
		goto U
	}
	cv = k + bb<<(uint(bc)%32) + cu<<(uint(bc)%32) + (bb^-1)<<(uint(bc)%32) + 8
V:
	ef = *(*int32)(unsafe.Add(a, uint32(cv)))
	bo = ef
	goto f
o:
	if u == 0 {
		cm = a4
		goto W
	}
	ck = u << 2
	if ck == 0 {
		goto X
	}
	cl = 2
	base.MemoryCopy(m, c+a4<<(uint(cl)%32), z+N<<(uint(cl)%32), ck)
X:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	cm = d8
W:
	*(*int32)(unsafe.Add(a, uint32(z)+256)) = u + N
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cm + u
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	cj = ch - ci
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cj
	a4 = cj
	goto o
q:
	if bM == N {
		cg = a3
		goto Y
	}
	ce = t << 2
	if ce == 0 {
		goto Z
	}
	cf = 2
	base.MemoryCopy(m, c+a3<<(uint(cf)%32), z+N<<(uint(cf)%32), ce)
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	cg = d7
Y:
	*(*int64)(unsafe.Add(a, uint32(z)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cg + t
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 0
	cd = cb - cc
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = cd
	a3 = cd
	goto q
s:
	Fn821(m, l0, l3, l1, b+12, l2)
	a = m.M
	goto a
F:
	ae = Fn818(m, l1+8)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(ae)+768))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+772))
	if dA == bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+772)) = bZ
	aI = ae + bZ*12
	dB = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	switch E - base.B2i32(E != 0) {
	default:
	case 1:
		goto ab
	case 2:
		goto i
	}
	if E&1 == 0 {
		aL = f
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aK = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if b0 == aJ {
		goto ac
	}
	b1 = f + aJ<<(uint(aK)%32) + b0<<(uint(aK)%32) + (aJ^-1)<<(uint(aK)%32) + 8
ad:
	dE = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = dE
t:
	if aL == 0 {
		goto i
	}
	if 1 < uint32(E) {
		goto ae
	}
	if E&1 == 0 {
		aO = f
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aN = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if b2 == aM {
		goto af
	}
	b3 = f + aM<<(uint(aN)%32) + b2<<(uint(aN)%32) + (aM^-1)<<(uint(aN)%32) + 8
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(b3)))
	aO = dF
u:
	aP = l1 + 4
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dK&1 != 0 {
		goto ah
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dL - aO
i:
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = E
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1 < uint32(dN) {
		goto ai
	}
	af = Fn818(m, l2+8)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(af)+768))
	dO = *(*int32)(unsafe.Add(a, uint32(af)+772))
	if aR == dO {
		goto aj
	}
	aS = af + aR*12
	F = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(af)+768)) = aR + 1
	dP = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	switch F - base.B2i32(F != 0) {
	default:
	case 1:
		goto ak
	case 2:
		goto j
	}
	if F&1 == 0 {
		aV = g
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+264))
	aU = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if b5 == aT {
		goto al
	}
	b6 = g + aT<<(uint(aU)%32) + b5<<(uint(aU)%32) + (aT^-1)<<(uint(aU)%32) + 8
am:
	dS = *(*int32)(unsafe.Add(a, uint32(b6)))
	aV = dS
v:
	if aV == 0 {
		goto j
	}
	if 1 < uint32(F) {
		goto an
	}
	if F&1 == 0 {
		aY = g
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+264))
	aX = 2
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if b7 == aW {
		goto ao
	}
	b8 = g + aW<<(uint(aX)%32) + b7<<(uint(aX)%32) + (aW^-1)<<(uint(aX)%32) + 8
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(b8)))
	aY = dT
w:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d1&1 != 0 {
		goto aq
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d3 = Fn816(m, l3, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
aq:
	ag = Fn819(m, l2+4)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+256))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+260))
	if aZ == a0 {
		goto ar
	}
	a1 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+256)) = a1
	if a1 == a0 {
		goto j
	}
	a2 = 2
	ah = ag + a1<<(uint(a2)%32)
	b9 = a0<<(uint(a2)%32) - aZ<<(uint(a2)%32) + -4
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = d4 - aY
	ca = b9 + -4
	if ca != 0 {
		ah = ah + 4
		b9 = ca
		goto as
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn752(m, b+12, b+800, b+24, l3+-1)
	a = m.M
	goto s
at:
	dy = m.G0
	n = dy - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 69
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1092848
	dz = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1092884
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn92(m, 1092776, 79, 1092832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dx = m.G0
	T = dx - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1094184
	Fn1601(m, T+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dw = m.G0
	S = dw - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1094184
	Fn1601(m, S+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad != 1 {
		goto ay
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+264))
	aE = 2
	bT = *(*int32)(unsafe.Add(a, uint32(aC)+268))
	if bT == aD {
		goto az
	}
	bU = aC + aD<<(uint(aE)%32) + bT<<(uint(aE)%32) + (aD^-1)<<(uint(aE)%32) + 8
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(bU)))
	P = Fn1864(m, 272)
	a = m.M
	if P == 0 {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(P)+264)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967297
	Q = P
	R = 1
c:
	D = Fn1864(m, 784)
	a = m.M
	if D == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(D)+776)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = eC
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dv
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 0
	Fn815(m, b+12, 0, b+24)
	a = m.M
	goto s
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = c2
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c0
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eB
	bp = 3
	bq = base.I32_wrap_i64(c0)
	if bq == bp {
		goto ax
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if br == 3 {
		l = l1
		V = bp
		goto g
	}
	if bq != 2 {
		goto aw
	}
	ao = b + 800 | 4
	c4 = m.G0
	i = c4 - 528
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5 != 1 {
		goto aD
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c6 != 1 {
		goto aE
	}
	bB = d
aF:
	m.G0 = i + 528
	c = bB + 8
	if br != 2 {
		goto av
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+260))
	au = b + 24 | 4
	dd = m.G0
	j = dd - 528
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if de != 1 {
		goto aG
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if df != 1 {
		goto aH
	}
	bL = e
aI:
	m.G0 = j + 528
	z = bL + 8
	bM = *(*int32)(unsafe.Add(a, uint32(z)+260))
	N = *(*int32)(unsafe.Add(a, uint32(z)+256))
	t = bM - N
	bN = dc - db
	if uint32(t+bN) < 65 {
		goto aJ
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bO = A - aA
	bP = 64 - bN
	if uint32(t) < uint32(bP) {
		goto aK
	}
	u = bP
aL:
	if 65 <= uint32(bO+u) {
		goto au
	}
	if uint32(A+u) < 65 {
		a4 = A
		goto o
	}
	if A == aA {
		ch = A
		ci = A
		goto p
	}
	bQ = bO << 2
	if bQ == 0 {
		goto aM
	}
	base.MemoryCopy(m, c, c+aA<<2, bQ)
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ch = dk
	ci = dl
	goto p
aN:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn34(m, 4, 272)
	a = m.M
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aa
	bB = aa
	goto aF
aE:
	Z = Fn1864(m, 272)
	a = m.M
	if Z == 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	bz = 8
	base.MemoryCopy(m, Z+bz, d+bz, int32(264))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + bA
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = da + bA
	aa = Z
	goto k
aD:
	I = Fn1864(m, 272)
	a = m.M
	if I == 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	J = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(i)+524)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+520)) = J
	bs = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if uint32(bs) <= uint32(J) {
		goto aP
	}
	bt = J << 2
	bu = J
	ap = i + 264 + bt
	aq = bt + d + 8
aQ:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar&7 != 0 {
		goto aR
	}
	bv = ar + -8
	c7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw == 0 {
		goto x
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	bx = 4
	as = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i)+524)) = as
	if bs != as {
		bu = as
		ap = ap + bx
		aq = aq + bx
		goto aQ
	}
aP:
	at = 264
	base.MemoryCopy(m, i, i+at, at)
	base.MemoryCopy(m, I+8, i, at)
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	by = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		aa = I
		goto k
	}
	Fn245(m, ao)
	a = m.M
	aa = I
	goto k
aJ:
	B = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+256))
	bR = B - aB
	if 64 < uint32(bR+t) {
		goto at
	}
	if uint32(B+t) <= 64 {
		a3 = B
		goto q
	}
	if B == aB {
		cb = B
		cc = B
		goto r
	}
	bS = bR << 2
	if bS == 0 {
		goto aS
	}
	base.MemoryCopy(m, c, c+aB<<2, bS)
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+260))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+256))
	cb = dm
	cc = dn
	goto r
aT:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn34(m, 4, 272)
	a = m.M
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(au))) = ac
	bL = ac
	goto aI
aH:
	ab = Fn1864(m, 272)
	a = m.M
	if ab == 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967297
	bJ = 8
	base.MemoryCopy(m, ab+bJ, e+bJ, int32(264))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di + bK
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dj + bK
	ac = ab
	goto l
aG:
	K = Fn1864(m, 272)
	a = m.M
	if K == 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 4294967297
	L = *(*int32)(unsafe.Add(a, uint32(e)+264))
	*(*int32)(unsafe.Add(a, uint32(j)+524)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+520)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if uint32(bC) <= uint32(L) {
		goto aV
	}
	bD = L << 2
	bE = L
	av = j + 264 + bD
	aw = bD + e + 8
aW:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax&7 != 0 {
		goto aX
	}
	bF = ax + -8
	dg = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dg + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG == 0 {
		goto y
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
	bH = 4
	ay = bE + 1
	*(*int32)(unsafe.Add(a, uint32(j)+524)) = ay
	if bC != ay {
		bE = ay
		av = av + bH
		aw = aw + bH
		goto aW
	}
aV:
	az = 264
	base.MemoryCopy(m, j, j+az, az)
	base.MemoryCopy(m, K+8, j, az)
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		ac = K
		goto l
	}
	Fn245(m, au)
	a = m.M
	ac = K
	goto l
aK:
	u = t
	goto aL
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+264))
	aH = 2
	bW = *(*int32)(unsafe.Add(a, uint32(aF)+268))
	if bW == aG {
		goto aZ
	}
	bX = aF + aG<<(uint(aH)%32) + bW<<(uint(aH)%32) + (aG^-1)<<(uint(aH)%32) + 8
a0:
	du = *(*int32)(unsafe.Add(a, uint32(bX)))
	Q = du
	R = C
	goto c
aB:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	C = 0
	switch ad - base.B2i32(ad != C) {
	default:
	case 1:
		goto a1
	case 2:
		Q = C
		R = C
		goto c
	}
	if ad&1 != 0 {
		goto aY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = dt
	R = C
	goto c
az:
	bU = 1092152
	goto aA
a1:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bV)+268))
	ds = *(*int32)(unsafe.Add(a, uint32(bV)+264))
	Q = dr - ds
	R = C
	goto c
aZ:
	bX = 1092152
	goto a0
aC:
	Fn34(m, 4, 784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	d5 = m.G0
	r = d5 - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1092656
	d6 = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(d6)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+268))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+264))
	aY = dZ - d0
	goto w
ai:
	dY = m.G0
	U = dY - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 1096008
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 38
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1095968
	Fn1601(m, U+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dW = m.G0
	q = dW - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 89
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1092656
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1092700
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	dU = m.G0
	p = dU - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1092580
	dV = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dI = *(*int32)(unsafe.Add(a, uint32(f)+268))
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aO = dI - dJ
	goto u
aa:
	dG = m.G0
	o = dG - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1092580
	dH = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1092624
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+268))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+264))
	aL = dC - dD
	goto t
ac:
	b1 = 1092152
	goto ad
af:
	b3 = 1092152
	goto ag
ah:
	aQ = Fn819(m, aP)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)+256))
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)+260))
	if dM == b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ)+260)) = b4 + -1
	goto i
ak:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+268))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+264))
	aV = dQ - dR
	goto v
al:
	b6 = 1092152
	goto am
ao:
	b8 = 1092152
	goto ap
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(a5)+268))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+264))
	a8 = d9 - ea
	k = a5
	goto n
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+264))
	a7 = 2
	cp = *(*int32)(unsafe.Add(a, uint32(ai)+268))
	if cp == a6 {
		goto a3
	}
	cq = ai + a6<<(uint(a7)%32) + cp<<(uint(a7)%32) + (a6^-1)<<(uint(a7)%32) + 8
a4:
	eb = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = eb
	k = ai
	goto n
a3:
	cq = 1092152
	goto a4
R:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+268))
	ed = *(*int32)(unsafe.Add(a, uint32(v)+264))
	ak = ec - ed
	goto h
S:
	ct = 1092152
	goto T
U:
	cv = 1092152
	goto V
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+264))
	bi = 2
	cz = *(*int32)(unsafe.Add(a, uint32(bg)+268))
	if cz == bh {
		goto a6
	}
	cA = bg + bh<<(uint(bi)%32) + cz<<(uint(bi)%32) + (bh^-1)<<(uint(bi)%32) + 8
a7:
	ek = *(*int32)(unsafe.Add(a, uint32(cA)))
	X = ek
	Y = G
	goto b
L:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	G = 0
	switch al - base.B2i32(al != G) {
	default:
	case 1:
		goto a8
	case 2:
		X = G
		Y = G
		goto b
	}
	if al&1 != 0 {
		goto a5
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = ej
	Y = G
	goto b
J:
	cx = 1092152
	goto K
a8:
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cy)+268))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)+264))
	X = eh - ei
	Y = G
	goto b
a6:
	cA = 1092152
	goto a7
M:
	Fn34(m, 4, 784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	et = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = et + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cT != 0 {
		goto a
	}
	eu = m.G0
	an = eu - 16
	m.G0 = an
	y = *(*int32)(unsafe.Add(a, uint32(b+24|4)))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+268))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+264))
	if cU == bl {
		goto a9
	}
	bm = y + bl<<2 + 8
	cV = cU - bl
ba:
	cW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cW&7 != 0 {
		goto z
	}
	bn = cW + -8
	ev = *(*int32)(unsafe.Add(a, uint32(bn)))
	cX = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cX
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bn
	if cX != 0 {
		goto z
	}
	Fn244(m, an+12)
	a = m.M
z:
	cY = cV + -1
	if cY != 0 {
		bm = bm + 4
		cV = cY
		goto ba
	}
a9:
	if y == -1 {
		goto A
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cZ
	if cZ != 0 {
		goto A
	}
	Fn1867(m, y)
	a = m.M
A:
	m.G0 = an + 16
	goto a
N:
	if V == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	em = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = em + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	if cC != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+24|4)))
	if am == -1 {
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cD = en + -1
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cD
	if cD != 0 {
		goto d
	}
	Fn1867(m, am)
	a = m.M
d:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eo = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = eo + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+780))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+776))
	if cG == bj {
		goto bb
	}
	x = bj*12 + w + 16
	cH = cG - bj
bc:
	bk = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	switch bk - base.B2i32(bk != 0) {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
e:
	cQ = cH + -1
	if cQ != 0 {
		x = x + 12
		cH = cQ
		goto bc
	}
bb:
	if w == -1 {
		goto B
	}
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = es + -1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cR
	if cR != 0 {
		goto B
	}
	Fn1867(m, w)
	a = m.M
B:
	goto a
be:
	cN = x + -4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	er = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = er + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cP != 0 {
		goto e
	}
	Fn245(m, cN)
	a = m.M
	goto e
bd:
	if bk == 0 {
		goto C
	}
	cI = x + -4
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ep = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = ep + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto C
	}
	Fn250(m, cI)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	eq = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eq + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cM != 0 {
		goto e
	}
	Fn327(m, x)
	a = m.M
	goto e
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d5, l, bo, bp, U, bq, br, bs, bt, aB, C, bu, d6, d7, N, d8 int32
	var bv, ac, aC, bw, aD, ad, d9, bx, by, f, aE, ea, bz, bA, bB, eb int32
	var ec, r, bC, aF, n, ed, bD, bE, bF, V, bG, ee, bH, aG, bI, ef int32
	var eg, eh, ei, s, ej, t, aH, aI, aJ, bJ, bK, ek, O, P, Q, bL int32
	var o, aK, ae, bM, bN, bO, u, aL, bP, el, bQ, af, em, bR, bS, bT int32
	var en, bU, D, bV, aM, E, bW, aN, bX, bY, eo, bZ, b0, ep, b1, b2 int32
	var b3, eq, b4, b5, er, b6, b7, es, b8, et, ag, F, b9, aO, aP, ca int32
	var cb, aQ, eu, cc, cd, ev, ce, cf, ew, p, cg, aR, W, ch, aS, ci int32
	var ex, ey, ez, cj, ah, eA, ck, cl, cm, cn, eB, eC, co, cp, cq, aT int32
	var eD, v, eE, w, eF, x, eG, y, eH, cr, g, eI, aU, R, cs, z int32
	var aV, ct, eJ, cu, ai, eK, cv, cw, cx, eL, cy, G, cz, aW, H, cA int32
	var aX, cB, cC, eM, cD, cE, eN, cF, cG, cH, eO, cI, cJ, eP, cK, cL int32
	var eQ, cM, eR, aj, I, cN, aY, aZ, cO, cP, a0, eS, cQ, cR, eT, cS int32
	var cT, eU, eV, eW, J, eX, eY, a1, cU, a2, cV, eZ, A, ak, al, e0 int32
	var b, cW, e1, cX, am, an, S, cY, a3, a4, cZ, c0, c1, c2, ao, e2 int32
	var c3, ap, aq, e3, c, c4, a5, c5, c6, c7, c8, e4, e5, c9, a6, e6 int32
	var q, j, e7, e8, X, Y, da, db, dc, a7, a8, a9, dd, e9, de, df int32
	var ba, bb, fa, dg, ar, dh, fb, di, fc, as, dj, B, dk, bc, k, dl int32
	var dm, dn, bd, do, be, fd, dp, dq, dr, fe, bf, T, ds, bg, dt, bh int32
	var ff, du, dv, fg, Z, at, fh, d, au, av, fi, e, dw, bi, fj, aa int32
	var bj, bk, dx, dy, dz, fk, dA, aw, fl, dB, bl, dC, fm, dD, K, dE int32
	var bm, L, dF, bn, dG, dH, fn, dI, dJ, fo, dK, dL, dM, fp, dN, dO int32
	var fq, dP, h, i, fr, ab int32
	var dQ, dR, dS, dT, dU, dV, dW, ax, dX, dY, ay, dZ, d0, az, d1, d2 int64
	var aA, d3, d4 int64
	d5 = m.G0
	l = d5 - 16
	m.G0 = l
	if l4 != 0 {
		goto D
	}
	bo = 0
	if l3 != 0 {
		goto E
	}
	h = 0
	i = bo
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = l + 16
	return
F:
	fr = m.G0
	ab = fr - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 1096068
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 28
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 1096040
	Fn1601(m, ab+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 < uint32(dw) {
		goto F
	}
	bi = l1 + 4
	if dw&1 != 0 {
		goto H
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bl = fj
l:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = fm + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	if dD != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(K)+780))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+776))
	if dE == bm {
		goto I
	}
	L = bm*12 + K + 16
	dF = dE - bm
J:
	bn = *(*int32)(unsafe.Add(a, uint32(L+-8)))
	switch bn - base.B2i32(bn != 0) {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
b:
	dO = dF + -1
	if dO != 0 {
		L = L + 12
		dF = dO
		goto J
	}
I:
	if K == -1 {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dP = fq + -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dP
	if dP != 0 {
		goto j
	}
	Fn1867(m, K)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	h = bl
	i = bo
	goto a
m:
	c4 = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch a5 - base.B2i32(a5 != 0) {
	default:
		c5 = 780
		c6 = 776
		c7 = 8
	case 1:
		goto M
	case 2:
		h = l4
		i = c4
		goto a
	}
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+c7)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c8+c5)))
	e5 = *(*int32)(unsafe.Add(a, uint32(c8+c6)))
	c9 = e4 - e5
	if uint32(c9) <= uint32(l4) {
		h = l4
		i = c4
		goto a
	}
	if a5 != 2 {
		goto O
	}
	a6 = l1 + 4
	e6 = m.G0
	q = e6 - 528
	m.G0 = q
	j = *(*int32)(unsafe.Add(a, uint32(a6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if e7 != 1 {
		goto P
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if e8 != 1 {
		goto Q
	}
	dj = j
R:
	m.G0 = q + 528
	B = dj + 8
	if l3 == 0 {
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+260))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+256))
	k = dk - bc
	if l4 == k {
		goto T
	}
	if uint32(k) < uint32(l4) {
		goto U
	}
	dl = 2
	dm = bc + l4
	dn = dm - dk
	bd = B + bc<<(uint(dl)%32) + l4<<(uint(dl)%32)
V:
	do = *(*int32)(unsafe.Add(a, uint32(bd)))
	if do&7 != 0 {
		goto n
	}
	be = do + -8
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	dp = fd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dp
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = be
	if dp != 0 {
		goto n
	}
	Fn244(m, l+8)
	a = m.M
n:
	dq = dn + 1
	if dq != 0 {
		dn = dq
		bd = bd + 4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+260)) = dm
T:
	h = c9 - l4
	i = 0
	goto a
D:
	if l2 == 0 {
		goto m
	}
	bp = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch U - base.B2i32(U != 0) {
	default:
		bq = 776
		br = 780
		bs = 8
	case 1:
		goto W
	case 2:
		h = l4
		i = bp
		goto a
	}
X:
	bt = 6
	aB = l2 * bt
	if uint32(l2) < uint32(bt) {
		goto Y
	}
	C = 0
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+bs)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bu+br)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bu+bq)))
	if uint32(d6-d7) <= uint32(C) {
		h = l4
		i = bp
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U != 1 {
		f = C
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+268))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+264))
	ac = d8 - bv
	if uint32(ac) < uint32(C) {
		goto aa
	}
	aC = ac
ab:
	bw = 2
	aD = C<<(uint(bw)%32) + bv<<(uint(bw)%32) + N + 8
	ad = C
ac:
	if aC == ad {
		goto ad
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(l4) < uint32(d9) {
		f = ad
		goto o
	}
	bx = 1
	by = ad + bx
	if uint32(ac) <= uint32(by) {
		h = l4
		i = bx
		goto a
	}
	aD = aD + 4
	ad = by
	goto ac
E:
	if l2 != 0 {
		goto G
	}
	goto m
W:
	bq = 264
	br = 268
	bs = 4
	goto X
Y:
	C = int32(uint32(l4) >> (uint(aB) % 32))
	goto Z
c:
	P = l1 + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if l3 == 0 {
		goto ae
	}
	bL = f + 1
	if O != 0 {
		goto af
	}
	o = f
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+772))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+768))
	if uint32(aK-ae) <= uint32(o) {
		goto ah
	}
	bM = 12
	bN = o + ae
	bO = bN - aK
	u = o*bM + ae*bM + n + 4
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	switch aL - base.B2i32(aL != 0) {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
d:
	cf = bO + 1
	if cf != 0 {
		bO = cf
		u = u + 12
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n)+772)) = bN
ah:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ew != 1 {
		goto al
	}
	p = Fn819(m, P)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(p)+260))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+256))
	W = cg - aR
	ch = W + -1
	if cg == aR {
		goto am
	}
	if uint32(W) <= uint32(f) {
		goto an
	}
	aS = 2
	ci = p + aR<<(uint(aS)%32)
	ex = *(*int32)(unsafe.Add(a, uint32(ci+f<<(uint(aS)%32))))
	ey = *(*int32)(unsafe.Add(a, uint32(ci+ch<<(uint(aS)%32))))
	if uint32(W) <= uint32(o) {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)+260))
	cj = *(*int32)(unsafe.Add(a, uint32(p)+256))
	ah = ez - cj
	if o == ah {
		goto p
	}
	if uint32(ah) < uint32(o) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p)+260)) = cj + o
p:
	if O == 0 {
		goto ap
	}
	eA = *(*int32)(unsafe.Add(a, uint32(p)+260))
	ck = *(*int32)(unsafe.Add(a, uint32(p)+256))
	cl = eA - ck
	if uint32(cl) <= uint32(f) {
		goto aq
	}
	cm = 2
	cn = p + ck<<(uint(cm)%32) + f<<(uint(cm)%32)
	eB = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eB - Q
ap:
	h = ey + Q - ex
	i = 0
	goto a
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+264))
	aJ = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+268))
	if bJ == aI {
		goto as
	}
	bK = aH + aI<<(uint(aJ)%32) + bJ<<(uint(aJ)%32) + (aI^-1)<<(uint(aJ)%32) + 8
at:
	ek = *(*int32)(unsafe.Add(a, uint32(bK)))
	O = ek
	goto c
au:
	ej = m.G0
	t = ej - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	dS = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = dS | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = dS | base.I64_extend_i32_u(t+12)
	Fn92(m, 1048832, t+16, 1096084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn92(m, 1083036, 81, 1096252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ei = m.G0
	s = ei - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aC
	dR = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dR | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dR | base.I64_extend_i32_u(s+12)
	Fn92(m, 1048832, s+16, 1095772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if 1 < uint32(U) {
		goto av
	}
	if f != 0 {
		goto aw
	}
	aF = 0
q:
	n = Fn818(m, l1+8)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(n)+772))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+768))
	bE = ed - bD
	if uint32(bE) <= uint32(f) {
		goto au
	}
	bF = 12
	V = n + bD*bF + f*bF
	Fn756(m, l, V, l2+-1, l3, l4-aF)
	a = m.M
	bG = 1
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if ee&bG != 0 {
		h = l4
		i = bG
		goto a
	}
	bH = 0
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	switch aG - base.B2i32(aG != bH) {
	default:
	case 1:
		goto ax
	case 2:
		O = bH
		goto c
	}
	if aG&1 != 0 {
		goto ar
	}
	eh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	O = eh
	goto c
aa:
	aC = C
	goto ab
aw:
	if U != 1 {
		goto ay
	}
	aE = f + -1
	ea = *(*int32)(unsafe.Add(a, uint32(N)+268))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+264))
	bA = ea - bz
	if uint32(bA) <= uint32(aE) {
		goto az
	}
	bB = 2
	eb = *(*int32)(unsafe.Add(a, uint32(N+bz<<(uint(bB)%32)+aE<<(uint(bB)%32))+8))
	aF = eb
	goto q
ay:
	if 5 < uint32(l2) {
		goto aA
	}
	bC = int32(1) << (uint(aB) % 32)
aB:
	aF = f * bC
	goto q
az:
	ec = m.G0
	r = ec - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	dQ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dQ | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dQ | base.I64_extend_i32_u(r+12)
	Fn92(m, 1048832, r+16, 1095660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bC = 0
	goto aB
ax:
	bI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(bI)+268))
	eg = *(*int32)(unsafe.Add(a, uint32(bI)+264))
	O = ef - eg
	goto c
as:
	bK = 1092152
	goto at
ae:
	cr = 0
	g = f + base.B2i32(O == cr)
	if g == cr {
		goto aC
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n)+772))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+768))
	R = eI - aU
	if uint32(R) < uint32(g) {
		goto aD
	}
	cs = g
	z = aU*12 + n + 4
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(z+-4)))
	switch aV - base.B2i32(aV != 0) {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
e:
	cT = cs + -1
	if cT != 0 {
		cs = cT
		z = z + 12
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+768)) = aU + g
aC:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU != 0 {
		goto aH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = Fn816(m, l2, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
aH:
	J = Fn819(m, P)
	a = m.M
	if f != 0 {
		goto aI
	}
	eX = *(*int32)(unsafe.Add(a, uint32(J)+260))
	eY = *(*int32)(unsafe.Add(a, uint32(J)+256))
	cX = 0
	am = eX
	an = eY
aJ:
	if g == 0 {
		a3 = an
		goto aK
	}
	S = am - an
	if uint32(S) < uint32(g) {
		goto aL
	}
	cY = an + g
	*(*int32)(unsafe.Add(a, uint32(J)+256)) = cY
	a3 = cY
aK:
	a4 = cX + Q
	cZ = 0
	if a3 == am {
		h = a4
		i = cZ
		goto a
	}
	c0 = 2
	c1 = a3 << (uint(c0) % 32)
	c2 = am<<(uint(c0)%32) - c1
	ao = J + c1
aM:
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2 - a4
	c3 = c2 + -4
	if c3 != 0 {
		c2 = c3
		ao = ao + 4
		goto aM
	}
	h = a4
	i = cZ
	goto a
af:
	o = bL
	goto ag
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	es = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = es + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto d
	}
	et = m.G0
	ag = et - 16
	m.G0 = ag
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+268))
	aO = *(*int32)(unsafe.Add(a, uint32(F)+264))
	if b9 == aO {
		goto aN
	}
	aP = F + aO<<2 + 8
	ca = b9 - aO
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cb&7 != 0 {
		goto r
	}
	aQ = cb + -8
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cc = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aQ
	if cc != 0 {
		goto r
	}
	Fn244(m, ag+12)
	a = m.M
r:
	cd = ca + -1
	if cd != 0 {
		aP = aP + 4
		ca = cd
		goto aO
	}
aN:
	if F == -1 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ce = ev + -1
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ce
	if ce != 0 {
		goto s
	}
	Fn1867(m, F)
	a = m.M
s:
	m.G0 = ag + 16
	goto d
aj:
	if aL == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = el + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == -1 {
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bR = em + -1
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bR
	if bR != 0 {
		goto f
	}
	Fn1867(m, af)
	a = m.M
f:
	bS = u + 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	en = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = en + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+780))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+776))
	if bV == aM {
		goto aP
	}
	E = aM*12 + D + 16
	bW = bV - aM
aQ:
	aN = *(*int32)(unsafe.Add(a, uint32(E+-8)))
	switch aN - base.B2i32(aN != 0) {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
g:
	b5 = bW + -1
	if b5 != 0 {
		E = E + 12
		bW = b5
		goto aQ
	}
aP:
	if D == -1 {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b6 = er + -1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = b6
	if b6 != 0 {
		goto t
	}
	Fn1867(m, D)
	a = m.M
t:
	goto d
aS:
	b2 = E + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	eq = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b4 != 0 {
		goto g
	}
	Fn245(m, b2)
	a = m.M
	goto g
aR:
	if aN == 0 {
		goto u
	}
	bX = E + -4
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto u
	}
	Fn250(m, bX)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = ep + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto g
	}
	Fn327(m, E)
	a = m.M
	goto g
aT:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(61))<<32 | base.I64_extend_i32_u(int32(1096180))
	eG = m.G0
	y = eG - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l + 8
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1050026
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 1096188
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn1631(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eF = m.G0
	x = eF - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	dV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = dV | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = dV | base.I64_extend_i32_u(x+12)
	Fn92(m, 1048832, x+16, 1096236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eE = m.G0
	w = eE - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	dU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dU | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dU | base.I64_extend_i32_u(w+12)
	Fn92(m, 1048832, w+16, 1096220)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	eD = m.G0
	v = eD - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ch
	dT = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dT | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dT | base.I64_extend_i32_u(v+12)
	Fn92(m, 1048832, v+16, 1096204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if f != aK+(ae^-1) {
		goto aU
	}
	eC = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eC - Q
	h = Q
	i = 0
	goto a
ao:
	Fn93(m, o, ah, ah, 1092504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 5 < uint32(l2) {
		goto aV
	}
	cq = int32(1) << (uint(aB) % 32)
aW:
	aT = bL*cq - Q
	if uint32(cp) <= uint32(aT) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT
	h = cp - aT
	i = co
	goto a
aV:
	cq = co
	goto aW
aX:
	cW = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(J+a2<<(uint(cW)%32)+a1<<(uint(cW)%32))))
	cX = e1
	am = cU
	an = a2
	goto aJ
aD:
	ak = 0
	al = 1092640
	e0 = m.G0
	b = e0 - 32
	m.G0 = b
	if uint32(R) < uint32(ak) {
		goto aY
	}
	if uint32(R) < uint32(g) {
		goto aZ
	}
	ax = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ak) <= uint32(g) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	eQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if cM != 0 {
		goto e
	}
	eR = m.G0
	aj = eR - 16
	m.G0 = aj
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+268))
	aY = *(*int32)(unsafe.Add(a, uint32(I)+264))
	if cN == aY {
		goto a1
	}
	aZ = I + aY<<2 + 8
	cO = cN - aY
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cP&7 != 0 {
		goto v
	}
	a0 = cP + -8
	eS = *(*int32)(unsafe.Add(a, uint32(a0)))
	cQ = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cQ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	if cQ != 0 {
		goto v
	}
	Fn244(m, aj+12)
	a = m.M
v:
	cR = cO + -1
	if cR != 0 {
		aZ = aZ + 4
		cO = cR
		goto a2
	}
a1:
	if I == -1 {
		goto w
	}
	eT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cS = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cS
	if cS != 0 {
		goto w
	}
	Fn1867(m, I)
	a = m.M
w:
	m.G0 = aj + 16
	goto e
aF:
	if aV == 0 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai == -1 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cv = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cv
	if cv != 0 {
		goto h
	}
	Fn1867(m, ai)
	a = m.M
h:
	cw = z + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	eL = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = eL + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cy != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(cw)))
	cz = *(*int32)(unsafe.Add(a, uint32(G)+780))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+776))
	if cz == aW {
		goto a3
	}
	H = aW*12 + G + 16
	cA = cz - aW
a4:
	aX = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	switch aX - base.B2i32(aX != 0) {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
i:
	cJ = cA + -1
	if cJ != 0 {
		H = H + 12
		cA = cJ
		goto a4
	}
a3:
	if G == -1 {
		goto x
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cK = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cK
	if cK != 0 {
		goto x
	}
	Fn1867(m, G)
	a = m.M
x:
	goto e
a6:
	cG = H + -4
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	eO = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	if cI != 0 {
		goto i
	}
	Fn245(m, cG)
	a = m.M
	goto i
a5:
	if aX == 0 {
		goto y
	}
	cB = H + -4
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	eM = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto y
	}
	Fn250(m, cB)
	a = m.M
y:
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	eN = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = eN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	if cF != 0 {
		goto i
	}
	Fn327(m, H)
	a = m.M
	goto i
aI:
	a1 = f + -1
	cU = *(*int32)(unsafe.Add(a, uint32(J)+260))
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+256))
	cV = cU - a2
	if uint32(a1) < uint32(cV) {
		goto aX
	}
	eZ = m.G0
	A = eZ - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a1
	dW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = dW | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = dW | base.I64_extend_i32_u(A+12)
	Fn92(m, 1048832, A+16, 1096100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	dY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	dX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ap = 0
	aq = 1092640
	e3 = m.G0
	c = e3 - 32
	m.G0 = c
	if uint32(S) < uint32(ap) {
		goto a7
	}
	if uint32(S) < uint32(g) {
		goto a8
	}
	ay = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ap) <= uint32(g) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	d0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d0 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	dZ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dZ | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c5 = 268
	c6 = 264
	c7 = 4
	goto N
ba:
	au = 0
	av = 1092640
	fi = m.G0
	e = fi - 32
	m.G0 = e
	if uint32(T) < uint32(au) {
		goto bb
	}
	if uint32(T) < uint32(l4) {
		goto bc
	}
	aA = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(au) <= uint32(l4) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	at = 1092504
	fh = m.G0
	d = fh - 32
	m.G0 = d
	if uint32(k) < uint32(l4) {
		goto be
	}
	if uint32(k) < uint32(k) {
		goto bf
	}
	az = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(l4) <= uint32(k) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fg = m.G0
	Z = fg - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1094184
	Fn1601(m, Z+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn34(m, 4, 272)
	a = m.M
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(a6))) = as
	dj = as
	goto R
Q:
	ar = Fn1864(m, 272)
	a = m.M
	if ar == 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(ar))) = 4294967297
	dh = 8
	base.MemoryCopy(m, ar+dh, j+dh, int32(264))
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	di = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb + di
	fc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fc + di
	as = ar
	goto k
P:
	X = Fn1864(m, 272)
	a = m.M
	if X == 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = 4294967297
	Y = *(*int32)(unsafe.Add(a, uint32(j)+264))
	*(*int32)(unsafe.Add(a, uint32(q)+524)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+520)) = Y
	da = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if uint32(da) <= uint32(Y) {
		goto bj
	}
	db = Y << 2
	dc = Y
	a7 = q + 264 + db
	a8 = db + j + 8
bk:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9&7 != 0 {
		goto bl
	}
	dd = a9 + -8
	e9 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	if de == 0 {
		goto z
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9
	df = 4
	ba = dc + 1
	*(*int32)(unsafe.Add(a, uint32(q)+524)) = ba
	if da != ba {
		dc = ba
		a7 = a7 + df
		a8 = a8 + df
		goto bk
	}
bj:
	bb = 264
	base.MemoryCopy(m, q, q+bb, bb)
	base.MemoryCopy(m, X+8, q, bb)
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		as = X
		goto k
	}
	Fn245(m, a6)
	a = m.M
	as = X
	goto k
S:
	dr = 0
	if l4 == 0 {
		h = 0
		i = dr
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(B)+260))
	bf = *(*int32)(unsafe.Add(a, uint32(B)+256))
	T = fe - bf
	if uint32(T) < uint32(l4) {
		goto ba
	}
	ds = l4
	bg = B + bf<<2
bm:
	dt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dt&7 != 0 {
		goto A
	}
	bh = dt + -8
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	du = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = du
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bh
	if du != 0 {
		goto A
	}
	Fn244(m, l+8)
	a = m.M
A:
	dv = ds + -1
	if dv != 0 {
		ds = dv
		bg = bg + 4
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(B)+256)) = bf + l4
	h = l4
	i = dr
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = az | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	d2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d2 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	d1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d1 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d1 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aA | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	d4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d4 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d4 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	d3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d3 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d3 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+264))
	bk = 2
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+268))
	if dx == bj {
		goto bn
	}
	dy = aa + bj<<(uint(bk)%32) + dx<<(uint(bk)%32) + (bj^-1)<<(uint(bk)%32) + 8
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	dA = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dA
	if dA != 0 {
		bl = dz
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if aw == -1 {
		goto B
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dB = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dB
	if dB != 0 {
		goto B
	}
	Fn1867(m, aw)
	a = m.M
B:
	bl = dz
	goto l
bn:
	dy = 1092152
	goto bo
L:
	dL = L + -4
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	fp = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = fp + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto b
	}
	Fn245(m, dL)
	a = m.M
	goto b
K:
	if bn == 0 {
		goto C
	}
	dG = L + -4
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	fn = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = fn + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dI != 0 {
		goto C
	}
	Fn250(m, dG)
	a = m.M
C:
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	fo = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = fo + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		goto b
	}
	Fn327(m, L)
	a = m.M
	goto b
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, el, b, bE, f, em, en, eo, ep, eq, er, es, et, eu, aE, aF int32
	var aG, k, l, j, i, s, h, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var aH, aI, aJ, w, x, y, z, A, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var af, ag, F, ah, ai, L, aj, g, bN, bO, N, eE, O, eF, aK, aL int32
	var aM, aN, bP, eG, bQ, bR, eH, aO, aP, aQ, bS, bT, eI, G, eJ, eK int32
	var bU, eL, eM, eN, aR, e, ak, eO, bV, P, Q, C, aS, bW, eP, eQ int32
	var eR, eS, al, eT, bX, bY, bZ, aT, aU, aV, aW, b0, b1, eU, am, eV int32
	var eW, eX, eY, eZ, b2, e0, e1, e2, b3, e3, b4, aX, e4, b5, aY, e5 int32
	var b6, b7, b8, b9, ca, cb, cc, an, cd, ce, cf, e6, D, R, aZ, e7 int32
	var e8, e9, cg, fa, ch, ci, fb, cj, ck, cl, fc, fd, a0, cm, fe, ff int32
	var fg, fh, cn, fi, co, cp, fj, cq, cr, fk, cs, ct, fl, cu, cv, fm int32
	var cw, E, fn, cx, cy, ao, cz, fo, cA, ap, fp, cB, n, fq, S, fr int32
	var cC, fs, T, a1, cD, cE, cF, a2, cG, ft, cH, a3, cI, cJ, a4, a5 int32
	var fu, fv, cK, fw, fx, cL, cM, cN, a6, cO, cP, fy, aq, cQ, cR, ar int32
	var cS, cT, U, fz, V, fA, a7, a8, a9, ba, cU, fB, cV, cW, fC, bb int32
	var bc, bd, cX, cY, fD, H, be, o, fE, W, fF, cZ, fG, X, bf, c0 int32
	var c1, c2, bg, c3, fH, c4, bh, c5, c6, bi, bj, fI, fJ, c7, fK, fL int32
	var c8, c9, da, bk, db, dc, fM, as, bl, fN, fO, Y, fP, dd, at, fQ int32
	var de, fR, df, fS, au, I, bm, dg, bn, dh, Z, fT, di, fU, dj, dk int32
	var bo, fV, dl, dm, fW, dn, do, fX, dp, fY, dq, av, fZ, bp, dr, aw int32
	var f0, d, ax, ds, bq, dt, f1, du, dv, ay, dw, f2, dx, dy, f3, f4 int32
	var f5, f6, dz, br, f7, dA, dB, f8, f9, ga, v, gb, gc, gd, dC, az int32
	var ge, dD, p, gf, aa, gg, aA, dE, gh, J, dF, dG, dH, dI, bs, dJ int32
	var gi, aB, dK, bt, bu, bv, gj, gk, dL, gl, gm, bw, dM, dN, dO, gn int32
	var ab, dP, dQ, dR, gp, gq, bx, q, gr, ac, gs, aC, dS, gt, K, dT int32
	var dU, dV, dW, by, dX, gu, aD, dY, bz, bA, bB, gv, gw, dZ, gx, gy int32
	var bC, d0, d1, d2, gz, ad, d3, gA, gB, bD, gC, d4, gD, gE, gF, gG int32
	var gH, d5, gI, gJ, ae, gK, d6, gL, d7, d8, gM, d9, ea, gN, eb, ec int32
	var gO, ed, ee, gP, ef, t, gQ, eg, gR, B, gS int32
	var u, gT, r, eh, ei, ej, ek, gU, gV, gW, gX, gY int64
	c = 0
	u = 0
	el = m.G0
	b = el - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	bE = 14
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch f & 7 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		k = bE
		l = c
		j = c
		i = c
		r = u
		goto a
	case 4:
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	switch em {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = 0
	l = en
	j = eo
	i = c
	r = u
a:
	s = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch h & 7 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		ag = s
		F = bE
		ah = s
		ai = s
		L = c
		aj = c
		g = c
		goto l
	case 4:
		goto ac
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ev {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = ew
	bM = ex
aq:
	af = 0
	ag = af
	F = af
	ah = af
	ai = af
	L = bL
	aj = bM
	g = c
l:
	switch k + -3 {
	case 0:
		goto ar
	default:
	case 7:
		goto as
	case 8:
		goto at
	case 9:
		goto au
	case 10:
		goto av
	case 11:
		goto aw
	case 12:
		goto ax
	}
j:
	eg = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+eg)
	gR = m.G0
	B = gR - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1048958
	gS = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(gS)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1095596
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + eg
	Fn1631(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	k = aE
	l = c
	j = aF
	i = aG
	r = u
	goto a
Z:
	aE = 13
	aF = f + 8
	aG = f + 4
	goto m
Y:
	k = 12
	l = c
	j = c
	i = f + 4
	r = u
	goto a
X:
	et = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = 11
	aF = et
	aG = eu
	goto m
W:
	gT = *(*int64)(unsafe.Add(a, uint32(f)+16))
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	es = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = 10
	l = er
	j = es
	i = c
	r = gT
	goto a
V:
	aE = 9
	aF = f + 4
	aG = f + 8
	goto m
U:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = 8
	l = f + 4
	j = ep
	i = eq
	r = u
	goto a
T:
	k = 7
	l = c
	j = c
	i = f + 8
	r = u
	goto a
S:
	k = 6
	l = c
	j = c
	i = f + 4
	r = u
	goto a
R:
	k = 5
	l = c
	j = c
	i = f + 4
	r = u
	goto a
Q:
	k = 4
	l = c
	j = c
	i = f + 8
	r = u
	goto a
P:
	k = 3
	l = c
	j = c
	i = f + 4
	r = u
	goto a
O:
	k = 2
	l = c
	j = c
	i = f + 4
	r = u
	goto a
N:
	k = 16
	l = c
	j = c
	i = f + 4
	r = u
	goto a
M:
	k = 15
	l = c
	j = c
	i = c
	r = u
	goto a
L:
	k = 1
	l = c
	j = c
	i = c
	r = u
	goto a
K:
	k = 0
	l = f >> 31
	j = f >> 3
	i = c
	r = u
	goto a
s:
	ag = bF
	F = bG
	ah = bH
	ai = 0
	L = bI
	aj = bJ
	g = bK
	goto l
c:
	bF = 0
	bG = w
	bH = x
	bI = y
	bJ = z
	bK = A
	goto s
n:
	w = aH
	x = s
	y = c
	z = aI
	A = aJ
	goto c
ap:
	aH = 13
	aI = h + 8
	aJ = h + 4
	goto n
ao:
	w = 12
	x = s
	y = c
	z = c
	A = h + 4
	goto c
an:
	eC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = 11
	aI = eC
	aJ = eD
	goto n
am:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = 10
	x = s
	y = eA
	z = eB
	A = c
	goto c
al:
	aH = 9
	aI = h + 4
	aJ = h + 8
	goto n
ak:
	ey = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = 8
	x = s
	y = h + 4
	z = ey
	A = ez
	goto c
aj:
	w = 7
	x = s
	y = c
	z = c
	A = h + 8
	goto c
ai:
	bF = 1
	bG = 6
	bH = s
	bI = c
	bJ = c
	bK = h + 4
	goto s
ah:
	w = 5
	x = s
	y = c
	z = c
	A = h + 4
	goto c
ag:
	w = 4
	x = 1
	y = c
	z = c
	A = h + 8
	goto c
af:
	ag = 0
	F = 3
	ah = s
	ai = 1
	L = c
	aj = c
	g = h + 4
	goto l
ae:
	w = 2
	x = s
	y = c
	z = c
	A = h + 4
	goto c
ad:
	w = 16
	x = s
	y = c
	z = c
	A = h + 4
	goto c
ac:
	w = 15
	x = s
	y = c
	z = c
	A = c
	goto c
ab:
	w = 1
	x = s
	y = c
	z = c
	A = c
	goto c
aa:
	bL = h >> 31
	bM = h >> 3
	goto aq
d:
	m.G0 = b + 112
	return
b:
	gQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gQ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	goto d
f:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gK == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	gL = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = gL + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	if d7 != 0 {
		goto ay
	}
	Fn245(m, e)
	a = m.M
ay:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = d9
	if d9 != 0 {
		goto az
	}
	Fn245(m, b+28)
	a = m.M
az:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = eb
	if eb != 0 {
		goto aA
	}
	Fn338(m, b+32)
	a = m.M
aA:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	if ed != 0 {
		goto aB
	}
	Fn245(m, b+36)
	a = m.M
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef != 0 {
		goto t
	}
	Fn245(m, b+40)
	a = m.M
t:
	t = ae & 1
	goto b
aC:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	t = base.B2i32(gJ != 0)
	goto b
aH:
	t = int32(uint32(L^-1) >> 31)
	goto b
aI:
	gI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	goto d
aJ:
	fY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	av = Fn1865(m, 56)
	a = m.M
	if av == 0 {
		goto aE
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dq)+520))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(av))) = dq + 8
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	dr = b + 100
	aw = b + 16
	f0 = m.G0
	d = f0 - 64
	m.G0 = d
	ax = Fn1864(m, 396)
	a = m.M
	if ax == bp {
		goto aK
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+392)) = ds
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967297
	bq = Fn1864(m, 8)
	a = m.M
	if bq == ds {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = 4294967297
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bq
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f1
	gU = *(*int64)(unsafe.Add(a, uint32(aw)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gW
	du = Fn313(m, d+24)
	a = m.M
	if du == dt {
		goto aM
	}
	dv = du
aN:
	ay = *(*int32)(unsafe.Add(a, uint32(dv)))
	if ay&7 != 0 {
		goto aO
	}
	dw = ay + -8
	f2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if dx == 0 {
		goto u
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ay
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dy
	Fn268(m, d+56, d+60)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f4 = Fn291(m, d+16)
	a = m.M
	Fn664(m, d, f4, f3, dy, ay)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f5&1 != 0 {
		goto aP
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f6 + 1
o:
	dB = Fn313(m, d+24)
	a = m.M
	if dB != 0 {
		dv = dB
		goto aN
	}
aM:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if f8 == 0 {
		goto aQ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn1867(m, f9)
	a = m.M
aQ:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = ga
	gX = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(dr))) = gX
	m.G0 = d + 64
	v = Fn1865(m, 56)
	a = m.M
	if v == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	gY = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = gY
	gb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v + 8
	gc = Fn269(m, b+96, i)
	a = m.M
	if gc == 0 {
		bD = bp
		goto aR
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	az = Fn1865(m, 56)
	a = m.M
	if az == 0 {
		goto aC
	}
	ge = *(*int32)(unsafe.Add(a, uint32(dC)+520))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(az))) = dC + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gd
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	p = b + 16
	gf = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aa = gf
aS:
	if aa == 0 {
		goto v
	}
	gg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aa == gg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aa + 8
	dO = aa
aU:
	gn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = gn + -1
	ab = dO
p:
	if ab == 0 {
		d3 = dD
		goto aV
	}
	dP = 1
	dQ = ab
aW:
	dR = 0
	if dP&1 == dR {
		bx = dR
		goto aX
	}
	Fn810(m, b+100, j, dQ+4)
	a = m.M
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if gp != 0 {
		goto aY
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	bx = gq
aX:
	q = b + 16
	gr = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ac = gr
aZ:
	if ac == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ac == gs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ac + 8
	d2 = ac
a1:
	gz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gz + -1
	ad = d2
q:
	if ad != 0 {
		dP = bx
		dQ = ad
		goto aW
	}
	d3 = bx
aV:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gA != 0 {
		gB = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, gB)
		a = m.M
	}
	bD = d3 & 1
aR:
	gC = *(*int32)(unsafe.Add(a, uint32(v)))
	d4 = gC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if d4 != 0 {
		t = bD
		goto b
	}
	Fn244(m, b+16)
	a = m.M
	t = bD
	goto b
au:
	if ai == 0 {
		goto j
	}
	Fn248(m, b+16, i)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fn != 0 {
		goto aI
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	cx = b + 104
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = base.I32_wrap_i64(ek)
	if E != 0 {
		goto a2
	}
	cz = ao
a3:
	fo = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if uint32(fo) < uint32(cy) {
		Y = 0
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ap = Fn1865(m, 56)
	a = m.M
	if ap == 0 {
		goto aF
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cA)+392))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	n = b + 16
	fq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	S = fq
a4:
	if S == 0 {
		goto y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if S == fr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = S + 4
	cP = S
a6:
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fy + -1
	aq = cP
z:
	if aq == 0 {
		bl = cB
		goto a7
	}
	if E != 0 {
		goto a8
	}
	cQ = ao + 4
a9:
	cR = 1
	ar = aq
ba:
	cS = 0
	if cR&1 == cS {
		be = cS
		goto bb
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	U = 0
	fz = m.G0
	V = fz - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = U
	Fn268(m, ar, V+12)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(cT)+392))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if int32(uint32(fA)>>(uint(a7)%32))&1 == U {
		H = U
		goto g
	}
	a8 = cT + a7&31*12 + 8
	a9 = 5
bc:
	ba = a8 + 4
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cU == 2 {
		goto bd
	}
	switch cU {
	default:
	case 1:
		goto be
	}
	fB = Fn269(m, ar, ba)
	a = m.M
	H = fB
g:
	m.G0 = V + 16
	be = H
bb:
	o = b + 16
	fE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	W = fE
bf:
	if W == 0 {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if W == fF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W + 4
	dc = W
bh:
	fM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fM + -1
	as = dc
B:
	if as != 0 {
		cR = be
		ar = as
		goto ba
	}
	bl = be
a7:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fN == 0 {
		Y = bl
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1868(m, fO)
	a = m.M
	Y = bl
x:
	if E == 0 {
		t = Y
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(E)))
	dd = fP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+100)))
	if at == -1 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	de = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = de
	if de != 0 {
		goto r
	}
	Fn1867(m, at)
	a = m.M
r:
	fR = *(*int32)(unsafe.Add(a, uint32(ao)))
	df = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		t = Y
		goto b
	}
	fS = m.G0
	au = fS - 16
	m.G0 = au
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	bm = *(*int32)(unsafe.Add(a, uint32(I)+392))
	if bm == 0 {
		goto C
	}
	dg = bm
bi:
	bn = base.I32_ctz(dg)
	dh = I + 8 + bn*12
	Z = dh + 4
	fT = *(*int32)(unsafe.Add(a, uint32(dh)))
	switch fT {
	case 0:
		goto bj
	case 1:
		goto bk
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	fU = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = fU + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj != 0 {
		goto e
	}
	Fn251(m, Z)
	a = m.M
e:
	if bn == 31 {
		goto C
	}
	do = int32(-2) << (uint(bn) % 32) & bm
	if do != 0 {
		dg = do
		goto bi
	}
C:
	if I == -1 {
		goto D
	}
	fX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dp = fX + -1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dp
	if dp != 0 {
		goto D
	}
	Fn1867(m, I)
	a = m.M
D:
	m.G0 = au + 16
	t = Y
	goto b
at:
	if ah == 0 {
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	switch eJ {
	default:
	case 1:
		goto bl
	case 2:
		goto bm
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = eK
E:
	if j == aR {
		goto bn
	}
	t = 0
	goto b
bo:
	eh = 32
	ei = base.I64_extend_i32_u(L)<<(uint(eh)%64) | base.I64_extend_i32_u(aj)
	if ei < base.I64_extend_i32_u(l)<<(uint(eh)%64)|base.I64_extend_i32_u(j) {
		t = bN
		goto b
	}
	t = base.B2i32(ei <= r)
	goto b
ar:
	bO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	N = 0
	eE = m.G0
	O = eE - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	Fn268(m, l2, O+12)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+392))
	aK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if int32(uint32(eF)>>(uint(aK)%32))&1 == N {
		G = N
		goto h
	}
	aL = bO + aK&31*12 + 8
	aM = 5
bp:
	aN = aL + 4
	bP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bP == 2 {
		goto bq
	}
	switch bP {
	default:
	case 1:
		goto br
	}
	eG = Fn269(m, l2, aN)
	a = m.M
	G = eG
h:
	m.G0 = O + 16
	t = G
	goto b
ax:
	switch F {
	case 0:
		goto aH
	default:
		t = 0
		goto b
	case 16:
		goto aG
	}
aw:
	t = base.B2i32(uint32(F+-16) < 4294967281)
	goto b
av:
	if ag != 0 {
		goto aJ
	}
	goto j
as:
	bN = 0
	switch F {
	case 0:
		goto bo
	default:
		goto j
	case 16:
		t = bN
		goto b
	}
bs:
	G = N
	goto h
bq:
	bS = *(*int32)(unsafe.Add(a, uint32(aN)))
	bT = int32(uint32(aK) >> (uint(aM) % 32))
	eI = *(*int32)(unsafe.Add(a, uint32(bS)+392))
	if int32(uint32(eI)>>(uint(bT)%32))&1 != 0 {
		aL = bS + bT&31*12 + 8
		aM = aM + 5
		goto bp
	}
	goto bs
br:
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	if bR == 0 {
		G = N
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aO = eH
	aP = bR<<2 + -4
bt:
	aQ = Fn269(m, l2, aO)
	a = m.M
	if aQ != 0 {
		G = aQ
		goto h
	}
	if aP != 0 {
		aO = aO + 4
		aP = aP + -4
		goto bt
	}
	G = aQ
	goto h
bm:
	eN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = eN
	goto E
bl:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bU)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)+264))
	aR = eL - eM
	goto E
bn:
	e = b + 24
	ak = 0
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	switch eO {
	default:
	case 1:
		goto bu
	case 2:
		goto bv
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = g
	bZ = g + 12
	aT = eS
bw:
	b8 = bY
	b9 = ak
	ca = bZ
	cb = 0
	cc = aT
	an = aT
	cd = ak
	ce = ak
	cf = ak
bx:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + j<<2
	if j == 0 {
		ae = 1
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = e6
	R = 1
	aZ = i
by:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 4
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(e7) <= uint32(D) {
		ae = R
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e8 != 0 {
		goto bz
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(D) < uint32(e9) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 1
	ae = R
	goto f
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eV = *(*int32)(unsafe.Add(a, uint32(P)+264))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+268))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	eZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	b2 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 == 0 {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(P)))
	b3 = e2 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 == 0 {
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	b5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = b5
	if b5 == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b6 = e5 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b6
	if b6 == 0 {
		goto i
	}
	b7 = eW - eV + (eY - eX)
	b8 = aY
	b9 = am + b7
	ca = P
	cb = Q
	cc = C
	an = e1
	cd = aX
	ce = b7
	cf = e0
	goto bx
bB:
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+264))
	aW = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)+268))
	if b0 == aV {
		goto bC
	}
	b1 = aU + aV<<(uint(aW)%32) + b0<<(uint(aW)%32) + (aV^-1)<<(uint(aW)%32) + 8
bD:
	eU = *(*int32)(unsafe.Add(a, uint32(b1)))
	am = eU
	goto k
bu:
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(al)+268))
	bX = *(*int32)(unsafe.Add(a, uint32(al)+264))
	bY = al
	bZ = al + bX<<2 + 8
	aT = eT - bX
	goto bw
bv:
	bV = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	switch aS - base.B2i32(aS != bV) {
	default:
	case 1:
		goto bE
	case 2:
		am = bV
		goto k
	}
	if aS&1 != 0 {
		goto bB
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	am = eR
	goto k
bE:
	bW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(bW)+268))
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)+264))
	am = eP - eQ
	goto k
bC:
	b1 = 1092152
	goto bD
bF:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ff
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fh == 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	fi = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto bG
	}
	Fn245(m, e)
	a = m.M
bG:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fj + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if cq != 0 {
		goto bH
	}
	Fn245(m, b+28)
	a = m.M
bH:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cs != 0 {
		goto bI
	}
	Fn338(m, b+32)
	a = m.M
bI:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if cu != 0 {
		goto bJ
	}
	Fn245(m, b+36)
	a = m.M
bJ:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cw != 0 {
		goto bK
	}
	Fn245(m, b+40)
	a = m.M
bK:
	goto d
F:
	cl = 0
	if R&1 == cl {
		a0 = cl
		goto bL
	}
	Fn810(m, b+100, aZ, ck)
	a = m.M
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if fc != 0 {
		goto bF
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+101)))
	a0 = fd
bL:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cm != fe {
		D = cj
		R = a0
		aZ = cm
		goto by
	}
	ae = a0
	goto f
bA:
	ci = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	fb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cj = ci
	ck = fb + D<<2
	goto F
bz:
	cg = Fn411(m, e, D)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ch = fa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	if cg == 0 {
		ae = R
		goto f
	}
	cj = ch
	ck = cg
	goto F
a2:
	cz = b + 100
	goto a3
bM:
	aq = 0
	goto z
y:
	cC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cC != 0 {
		goto bN
	}
	aq = 0
	goto z
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	goto y
bN:
	fs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = cC
	a1 = fs
bO:
	cD = T << 3
	cE = a1 + cD
	cF = cE + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if a2 == 0 {
		goto bP
	}
	cG = base.I32_ctz(a2)
	*(*int32)(unsafe.Add(a, uint32(cF))) = a2 & base.I32_rotl(int32(-2), cG)
	ft = *(*int32)(unsafe.Add(a, uint32(cE+-8)))
	cH = ft + cG*12
	a3 = cH + 4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 2 {
		goto bQ
	}
	switch cI {
	default:
		cP = a3
		goto a6
	case 1:
		goto bR
	}
bS:
	goto bM
G:
	if a6 != 0 {
		T = a6
		a1 = cO
		goto bO
	}
	goto bS
bQ:
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	fw = *(*int32)(unsafe.Add(a, uint32(cK)+392))
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if T != fx {
		goto bT
	}
	Fn404(m, n)
	a = m.M
bT:
	cL = T + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cN = cM + cD
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(cN))) = cK + 8
	a6 = cL
	cO = cM
	goto G
bR:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = a5
	fu = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = a5 + fv<<2
	S = a5
	goto a4
bP:
	cJ = T + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cJ
	a6 = cJ
	cO = a1
	goto G
a8:
	cQ = cx
	goto a9
bU:
	H = U
	goto g
bd:
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	cY = int32(uint32(a7) >> (uint(a9) % 32))
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+392))
	if int32(uint32(fD)>>(uint(cY)%32))&1 != 0 {
		a8 = cX + cY&31*12 + 8
		a9 = a9 + 5
		goto bc
	}
	goto bU
be:
	cV = *(*int32)(unsafe.Add(a, uint32(ba)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if cW == 0 {
		H = U
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bb = fC
	bc = cW<<2 + -4
bV:
	bd = Fn269(m, ar, bb)
	a = m.M
	if bd != 0 {
		H = bd
		goto g
	}
	if bc != 0 {
		bb = bb + 4
		bc = bc + -4
		goto bV
	}
	H = bd
	goto g
bW:
	as = 0
	goto B
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cZ != 0 {
		goto bX
	}
	as = 0
	goto B
bg:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	goto A
bX:
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = cZ
	bf = fG
bY:
	c0 = X << 3
	c1 = bf + c0
	c2 = c1 + -4
	bg = *(*int32)(unsafe.Add(a, uint32(c2)))
	if bg == 0 {
		goto bZ
	}
	c3 = base.I32_ctz(bg)
	*(*int32)(unsafe.Add(a, uint32(c2))) = bg & base.I32_rotl(int32(-2), c3)
	fH = *(*int32)(unsafe.Add(a, uint32(c1+-8)))
	c4 = fH + c3*12
	bh = c4 + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == 2 {
		goto b0
	}
	switch c5 {
	default:
		dc = bh
		goto bh
	case 1:
		goto b1
	}
b2:
	goto bW
H:
	if bk != 0 {
		X = bk
		bf = db
		goto bY
	}
	goto b2
b0:
	c7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	fK = *(*int32)(unsafe.Add(a, uint32(c7)+392))
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != fL {
		goto b3
	}
	Fn404(m, o)
	a = m.M
b3:
	c8 = X + 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	da = c9 + c0
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(da))) = c7 + 8
	bk = c8
	db = c9
	goto H
b1:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bj
	fI = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bj + fJ<<2
	W = bj
	goto bf
bZ:
	c6 = X + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c6
	bk = c6
	db = bf
	goto H
bk:
	dm = *(*int32)(unsafe.Add(a, uint32(Z)))
	fW = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = fW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dn != 0 {
		goto e
	}
	Fn294(m, Z)
	a = m.M
	goto e
bj:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dk&7 != 0 {
		goto e
	}
	bo = dk + -8
	fV = *(*int32)(unsafe.Add(a, uint32(bo)))
	dl = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dl
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bo
	if dl != 0 {
		goto e
	}
	Fn244(m, au+12)
	a = m.M
	goto e
u:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn34(m, 4, 8)
	a = m.M
	goto u
aK:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dz&7 != 0 {
		goto o
	}
	br = dz + -8
	f7 = *(*int32)(unsafe.Add(a, uint32(br)))
	dA = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = dA
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = br
	if dA != 0 {
		goto o
	}
	Fn244(m, d+60)
	a = m.M
	goto o
aY:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gD
	gF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gF != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, gG)
		a = m.M
	}
	gH = *(*int32)(unsafe.Add(a, uint32(v)))
	d5 = gH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if d5 != 0 {
		goto d
	}
	Fn244(m, b+16)
	a = m.M
	goto d
v:
	aA = 0
	dE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dE == aA {
		ab = aA
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = dE
	dF = gh
I:
	dG = J << 3
	dH = dF + dG
	dI = dH + -4
	bs = *(*int32)(unsafe.Add(a, uint32(dI)))
	if bs == 0 {
		goto b4
	}
	dJ = base.I32_ctz(bs)
	*(*int32)(unsafe.Add(a, uint32(dI))) = bs & base.I32_rotl(int32(-2), dJ)
	gi = *(*int32)(unsafe.Add(a, uint32(dH+-8)))
	aB = gi + dJ<<4
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dK == 2 {
		goto b5
	}
	switch dK {
	default:
	case 1:
		goto b6
	}
	dO = aB + 8
	goto aU
aT:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto v
b5:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(dL)+520))
	gm = *(*int32)(unsafe.Add(a, uint32(p)))
	if J != gm {
		goto b7
	}
	Fn404(m, p)
	a = m.M
b7:
	bw = J + 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bw
	dM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dN = dM + dG
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(dN))) = dL + 8
	if bw == 0 {
		ab = aA
		goto p
	}
	J = bw
	dF = dM
	goto I
b6:
	bu = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bv
	gj = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bv + gk<<3
	aa = bv
	goto aS
b4:
	bt = J + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bt
	if bt == 0 {
		ab = aA
		goto p
	}
	J = bt
	goto I
w:
	aC = 0
	dS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dS == aC {
		ad = aC
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = dS
	dT = gt
J:
	dU = K << 3
	dV = dT + dU
	dW = dV + -4
	by = *(*int32)(unsafe.Add(a, uint32(dW)))
	if by == 0 {
		goto b8
	}
	dX = base.I32_ctz(by)
	*(*int32)(unsafe.Add(a, uint32(dW))) = by & base.I32_rotl(int32(-2), dX)
	gu = *(*int32)(unsafe.Add(a, uint32(dV+-8)))
	aD = gu + dX<<4
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dY == 2 {
		goto b9
	}
	switch dY {
	default:
	case 1:
		goto ca
	}
	d2 = aD + 8
	goto a1
a0:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	goto w
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dZ)+520))
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if K != gy {
		goto cb
	}
	Fn404(m, q)
	a = m.M
cb:
	bC = K + 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bC
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d1 = d0 + dU
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = gx
	*(*int32)(unsafe.Add(a, uint32(d1))) = dZ + 8
	if bC == 0 {
		ad = aC
		goto q
	}
	K = bC
	dT = d0
	goto J
ca:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bB
	gv = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bB + gw<<3
	ac = bB
	goto aZ
b8:
	bz = K + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bz
	if bz == 0 {
		ad = aC
		goto q
	}
	K = bz
	goto J
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aY, cQ, b, A, aZ, o, d, a0, cR, cS, e, cT, v, w, P, Q int32
	var c, R, a1, a2, S, cU, a3, a4, a5, t, cV, cW, f, cX, cY, cZ int32
	var a6, a7, a8, a9, ba, c0, c1, g, c2, c3, c4, bb, bc, x, bd, c5 int32
	var h, c6, be, bf, T, B, U, C, bg, bh, bi, bj, bk, V, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, D, i int32
	var bB, c7, E, p, W, bC, X, bD, Y, bE, c8, bF, bG, y, bH, bI int32
	var bJ, Z, c9, da, F, db, q, aa, bK, dc, bL, ab, dd, de, df, dg int32
	var G, ac, bM, bN, bO, dh, j, di, ad, ae, af, ag, bP, ah, bQ, bR int32
	var bS, bT, ai, bU, H, k, bV, aj, ak, al, am, bW, an, ao, bX, bY int32
	var dj, I, r, bZ, u, ap, aq, b0, ar, b1, dk, b2, b3, z, b4, b5 int32
	var b6, as, dl, dm, J, dn, s, at, b7, do, b8, au, dp, dq, dr, ds int32
	var K, av, b9, ca, cb, cc, cd, dt, l, du, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, dv, dw, dx, dy, dz, L, aG, ce, cf, aH, dA, cg int32
	var ch, aI, ci, cj, ck, cl, N, aJ, aK, aL int32
	var dB, cm, aM, cn, aN, co, dC, dD, dE, dF, cp, aO, cq, cr, cs, ct int64
	var aP, dG, cu, aQ, cv, cw, cx, cy, cz, cA, n, cB, cC, dH, dI, dJ int64
	var aR, cD, dK, dL, cE, dM, cF, aS, cG, dN, cH, aT, cI, cJ, aU, cK int64
	var dO, cL, aV, O, aW, cM, cN, dP, dQ, dR, aX, cO, dS, dT, cP, dU int64
	aY = 0
	cQ = m.G0
	b = cQ - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(A) < 2 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = d & 7
	switch a0 {
	default:
	case 1:
		goto z
	case 2, 3, 4:
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	switch cR {
	default:
	case 1:
		goto m
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto l
	}
	dB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cm = dB
A:
	if base.B2i32(cm == 0) == 0 {
		goto m
	}
	v = 6
	w = 16
	P = Fn1864(m, v)
	a = m.M
	if P != 0 {
		goto B
	}
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	m.G0 = aK + 96
	return
n:
	Fn1868(m, o)
	a = m.M
	N = ci
	aJ = cj
	aK = ck
	aL = cl
	goto d
e:
	aG = o
	ce = A
C:
	cf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cf&7 != 0 {
		goto o
	}
	aH = cf + -8
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	cg = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if cg != 0 {
		goto o
	}
	Fn244(m, b+8)
	a = m.M
o:
	ch = ce + -1
	if ch != 0 {
		aG = aG + 4
		ce = ch
		goto C
	}
	aI = 0
	if aZ == aI {
		N = l0
		aJ = aI
		aK = b
		aL = L
		goto d
	}
	ci = l0
	cj = aI
	ck = b
	cl = L
	goto n
b:
	Fn812(m, b+8, o)
	a = m.M
	Fn812(m, b+24, o+4)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dF
	cp = 0
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	switch c6 {
	default:
	case 1:
		n = cp
		goto f
	case 2:
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bn == 0 {
		cI = 0
		goto E
	}
	bo = bn << 2
	if uint32(bo+-9) < 4294967291 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = bo + -4
	br = int32(uint32(bq)>>2) + 1
	bs = br & 3
	cw = 0
	if 12 <= uint32(bq) {
		goto F
	}
	bP = bp
	cF = 0
G:
	ah = bP
	aS = cF
	bQ = bs << 3
	cG = cw
H:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	cH = dN<<(uint(aS)%64) + cG
	bR = bQ + -8
	if bR != 0 {
		ah = ah + 4
		aS = aS + 32
		bQ = bR
		cG = cH
		goto H
	}
	aT = cH
I:
	if aT < 0 {
		goto a
	}
	cI = aT
E:
	O = 0 - cI
J:
	if 4294967296 <= uint64(O+2147483648) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = H << 2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if H != 0 {
		goto K
	}
	r = 4
p:
	bZ = base.I32_wrap_i64(O)
	if O < 0 {
		goto L
	}
	u = bZ
M:
	if u == 0 {
		goto N
	}
	if uint32(u) < 65536 {
		goto O
	}
	if H == 0 {
		goto g
	}
	aW = base.I64_extend_i32_u(u)
	ap = k + -4
	if ap != 0 {
		goto P
	}
	b6 = r + k
	cO = 0
Q:
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(b6+-4))))
	dT = base.I64_rem_u_s(cO<<32|dS, aW)
	cP = dT
R:
	as = base.I32_wrap_i64(cP)
S:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm
	dU = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	if as == dl {
		ca = r
		goto q
	}
	J = b + 72
	dn = m.G0
	s = dn - 16
	m.G0 = s
	at = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	do = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b8 = b7 << 1
	if uint32(at) < uint32(b8) {
		goto T
	}
	au = at
U:
	Fn202(m, s+at, b7, do, au)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dp != 1 {
		goto V
	}
	dq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, dq, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bd = 1
	c5 = m.G0
	h = c5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bd
	co = base.I64_extend_i32_u(bd) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = co | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = co | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1091160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	switch t & 7 {
	default:
	case 1:
		goto X
	case 2, 3, 4:
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	switch cV {
	default:
	case 1:
		a8 = 0
		a9 = aY
		ba = aY
		goto Y
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a6 = cY
	a7 = cZ
Z:
	a8 = 1
	a9 = a6
	ba = a7
Y:
	if a0 == 1 {
		goto aa
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch c0 {
	default:
	case 1:
		goto b
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto ab
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = c4
	bc = c3
ac:
	if a8 == 0 {
		goto b
	}
	aM = base.I64_extend_i32_u(bc)<<32 | base.I64_extend_i32_u(bb)
	if aM == 0 {
		goto b
	}
	cn = base.I64_extend_i32_u(a9)<<32 | base.I64_extend_i32_u(ba)
	if cn != int64(-9223372036854775807-1) {
		goto ad
	}
	if aM == -1 {
		goto b
	}
ad:
	aN = base.I64_rem_s(cn, aM)
	if uint64(aN+268435456) < 536870912 {
		goto ae
	}
	x = Fn1865(m, 56)
	a = m.M
	if x == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	L = x + 8
	goto e
l:
	cS = m.G0
	e = cS - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1095456
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cm = base.I64_extend_i32_s(d >> 3)
	goto A
af:
	R = o
	a1 = A
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a2&7 != 0 {
		goto s
	}
	S = a2 + -8
	cU = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	if a3 != 0 {
		goto s
	}
	Fn244(m, b+8)
	a = m.M
s:
	a4 = a1 + -1
	if a4 != 0 {
		R = R + 4
		a1 = a4
		goto ag
	}
	a5 = 1
	if aZ != 0 {
		ci = l0
		cj = a5
		ck = b
		cl = c
		goto n
	}
	N = l0
	aJ = a5
	aK = b
	aL = c
	goto d
ah:
	Q = Fn1864(m, w)
	a = m.M
	if Q != 0 {
		goto ai
	}
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.MemoryCopy(m, P, int32(1091136), v)
	goto ah
aj:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto af
ai:
	base.MemoryCopy(m, Q, int32(1091142), w)
	goto aj
ak:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = m.G0
	f = cW - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1095456
	cX = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	a6 = t >> 31
	a7 = t >> 3
	goto Z
ab:
	c1 = m.G0
	g = c1 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1095456
	c2 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(c2)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bb = d >> 3
	bc = d >> 31
	goto ac
ae:
	L = base.I32_wrap_i64(aN)<<3 | 1
	goto e
c:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dv != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, dw)
		a = m.M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dx != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn1868(m, dy)
		a = m.M
	}
	dz = Fn768(m, b+72)
	a = m.M
	L = dz
	goto e
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if aD == 0 {
		goto c
	}
	Fn1868(m, aE)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(az)
	goto c
al:
	aw = av
	ax = 0
	ay = K
	az = 1
	goto i
N:
	dt = m.G0
	l = dt - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1097296
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1097324
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn34(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cc != 0 {
		goto ao
	}
	cd = 1
ap:
	aA = ak
	aB = aj
	aC = cc
	aD = am
	aE = al
	aF = cd
	goto h
K:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = Fn1865(m, k)
	a = m.M
	if I == 0 {
		goto am
	}
	if k == 0 {
		r = I
		goto p
	}
	base.MemoryCopy(m, I, dj, k)
	r = I
	goto p
a:
	Fn230(m, b+72, b+56, b+40)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if bW != 1 {
		goto an
	}
	if uint32(am) < 4 {
		an = am
		ao = al
		goto aq
	}
	Fn1868(m, al)
	a = m.M
	an = 0
	ao = 4
aq:
	bX = 1
	if uint32(ak) < 4 {
		aA = ak
		aB = aj
		aC = 0
		aD = an
		aE = ao
		aF = bX
		goto h
	}
	Fn1868(m, aj)
	a = m.M
	bY = 0
	aA = bY
	aB = 4
	aC = bY
	aD = an
	aE = ao
	aF = bX
	goto h
t:
	if aV <= -1 {
		goto a
	}
	O = aV
	goto J
u:
	bT = U << 3
	aU = cJ
	ai = bS
	cK = cv
ar:
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	cL = dO<<(uint(aU)%64) + cK
	bU = bT + -8
	if bU != 0 {
		bT = bU
		aU = aU + 32
		ai = ai + 4
		cK = cL
		goto ar
	}
	aV = cL
	goto t
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = D << 2
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if D != 0 {
		goto as
	}
	p = 4
v:
	if n == 0 {
		goto at
	}
	if uint64(n) < 65536 {
		goto au
	}
	if D == 0 {
		goto j
	}
	W = i + -4
	if W != 0 {
		goto av
	}
	bJ = p + i
	cD = 0
aw:
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(bJ+-4))))
	dL = base.I64_rem_u_s(cD<<32|dK, n)
	cE = dL
ax:
	Z = base.I32_wrap_i64(cE)
ay:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	dM = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	if Z == c9 {
		bN = p
		goto w
	}
	F = b + 72
	db = m.G0
	q = db - 16
	m.G0 = q
	aa = 4
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = bK << 1
	if uint32(aa) < uint32(bL) {
		goto az
	}
	ab = aa
aA:
	Fn202(m, q+aa, bK, dc, ab)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dd != 1 {
		goto aB
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)+8))
	df = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bx = B & 2147483644
	cz = 0
	by = C
aD:
	cA = cz + 128
	bz = by + 16
	bA = bx + -4
	if bA != 0 {
		bx = bA
		cz = cA
		by = bz
		goto aD
	}
	if B&3 != 0 {
		cJ = cA
		bS = bz
		goto u
	}
	aV = cv
	goto t
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be == 0 {
		n = cp
		goto f
	}
	bf = be << 2
	if uint32(bf+-9) < 4294967291 {
		goto a
	}
	T = bf + -4
	B = int32(uint32(T)>>2) + 1
	U = B & 3
	aO = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(T) < 12 {
		bk = C
		cs = aO
		goto x
	}
	bg = C
	bh = B & 2147483644
	cq = 0
aE:
	cr = cq + 128
	bi = bg + 16
	bj = bh + -4
	if bj != 0 {
		bg = bi
		bh = bj
		cq = cr
		goto aE
	}
	if U != 0 {
		bk = bi
		cs = cr
		goto x
	}
	aQ = aO
aF:
	if uint64(aQ) < 4294967296 {
		n = aQ
		goto f
	}
	cv = 0
	if 12 <= uint32(T) {
		goto aC
	}
	cJ = 0
	bS = C
	goto u
x:
	V = bk
	bl = U << 3
	ct = aO
	aP = cs
aG:
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	cu = dG<<(uint(aP)%64) + ct
	bm = bl + -8
	if bm != 0 {
		V = V + 4
		bl = bm
		ct = cu
		aP = aP + 32
		goto aG
	}
	aQ = cu
	goto aF
F:
	bt = bp
	cx = 0
	bu = br & 2147483644
aH:
	cy = cx + 128
	bv = bt + 16
	bw = bu + -4
	if bw != 0 {
		bt = bv
		cx = cy
		bu = bw
		goto aH
	}
	if bs != 0 {
		bP = bv
		cF = cy
		goto G
	}
	aT = cw
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(ag)
	goto c
aI:
	ad = ac
	ae = G
	af = 0
	ag = 1
	goto k
at:
	dh = m.G0
	j = dh - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1097296
	di = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1097324
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn34(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = Fn1865(m, i)
	a = m.M
	if E == 0 {
		goto aJ
	}
	if i == 0 {
		p = E
		goto v
	}
	base.MemoryCopy(m, E, c7, i)
	p = E
	goto v
j:
	bO = 0
	ad = bO
	ae = 4
	af = bO
	ag = 1
	goto k
av:
	y = p + i + -8
	bH = (int32(uint32(W)>>2) + 1) & 2147483646
	cB = 0
aK:
	cC = 32
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(y+4))))
	dI = base.I64_rem_u_s(cB<<(uint(cC)%64)|dH, n)
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	aR = base.I64_rem_u_s(dI<<(uint(cC)%64)|dJ, n)
	bI = bH + -2
	if bI != 0 {
		y = y + -8
		bH = bI
		cB = aR
		goto aK
	}
	if W&4 != 0 {
		cE = aR
		goto ax
	}
	bJ = y + 0
	cD = aR
	goto aw
au:
	if D == 0 {
		goto j
	}
	bC = base.I32_wrap_i64(n)
	X = i
	bD = 0
aL:
	Y = 16
	bE = *(*int32)(unsafe.Add(a, uint32(p+-4+X)))
	c8 = base.I32_rem_u_s(bD<<(uint(Y)%32)|int32(uint32(bE)>>(uint(Y)%32)), bC)
	bF = base.I32_rem_u_s(c8<<(uint(Y)%32)|bE&65535, bC)
	bG = X + -4
	if bG != 0 {
		X = bG
		bD = bF
		goto aL
	}
	Z = bF
	goto ay
w:
	Fn1868(m, bN)
	a = m.M
	goto j
aM:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1868(m, p)
	a = m.M
	bM = 1
	if bB&255 != bM {
		ad = ac
		ae = G
		af = bM
		ag = bB
		goto k
	}
	if uint32(ac) < 4 {
		goto aI
	}
	bN = G
	goto w
az:
	ab = bL
	goto aA
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dg
	m.G0 = q + 16
	goto aM
L:
	u = 0 - bZ
	goto M
g:
	cb = 0
	aw = cb
	ax = cb
	ay = 4
	az = 1
	goto i
P:
	z = r + k + -8
	cM = 0
	b4 = (int32(uint32(ap)>>2) + 1) & 2147483646
aN:
	cN = 32
	dP = int64(*(*uint32)(unsafe.Add(a, uint32(z+4))))
	dQ = base.I64_rem_u_s(cM<<(uint(cN)%64)|dP, aW)
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	aX = base.I64_rem_u_s(dQ<<(uint(cN)%64)|dR, aW)
	b5 = b4 + -2
	if b5 != 0 {
		z = z + -8
		cM = aX
		b4 = b5
		goto aN
	}
	if ap&4 != 0 {
		cP = aX
		goto R
	}
	b6 = z + 0
	cO = aX
	goto Q
O:
	if H == 0 {
		goto g
	}
	aq = k
	b0 = 0
aO:
	ar = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(r+-4+aq)))
	dk = base.I32_rem_u_s(b0<<(uint(ar)%32)|int32(uint32(b1)>>(uint(ar)%32)), u)
	b2 = base.I32_rem_u_s(dk<<(uint(ar)%32)|b1&65535, u)
	b3 = aq + -4
	if b3 != 0 {
		aq = b3
		b0 = b2
		goto aO
	}
	as = b2
	goto S
q:
	Fn1868(m, ca)
	a = m.M
	goto g
aP:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(K))) = as
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1868(m, r)
	a = m.M
	b9 = 1
	if bV&255 != b9 {
		aw = av
		ax = b9
		ay = K
		az = bV
		goto i
	}
	if uint32(av) < 4 {
		goto al
	}
	ca = K
	goto q
T:
	au = b8
	goto U
V:
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = au
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ds
	m.G0 = s + 16
	goto aP
ao:
	cd = bW
	goto ap
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aZ, cI, b, x, a0, cJ, i, a1, q, K, L, cK, cL, j, cM, N int32
	var cN, cO, k, cP, a2, cQ, s, cR, cS, l, cT, cU, cV, a3, a4, a5 int32
	var a6, a7, t, cW, cX, n, cY, cZ, c0, ab, a8, a9, O, ba, bb, y int32
	var ac, c1, o, z, A, ad, ae, d, B, C, af, ag, e, ah, ai, aj int32
	var ak, al, bc, bd, am, c2, be, bf, an, ao, bg, c3, c4, c5, D, P int32
	var ap, c6, c7, c8, aq, c9, da, db, bh, ar, bi, dc, bj, dd, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, de, df, dg, dh, di, bu, bv, as int32
	var bw, bx, dj, dk, by, bz, bA, at, dl, g, bB, bC, r, E, bD, Q int32
	var R, bE, bF, au, bG, F, S, T, bH, bI, av, u, bJ, bK, bL, bM int32
	var bN, bO, dm, dn, do, G, bP, p, aw, bQ, U, bR, ax, f, ay, az int32
	var aA, dp, c, bS, V, aB, aC, dq, W, X, aD, bT, aE, dr, bU, bV int32
	var ds, dt, Y, du, bW, dv, dw, dx, dy, aF, aG, dz, dA, dB, dC, bX int32
	var dD, dE, aH, dF, dG, dH, aI, aJ, aK, bY, bZ, aL, dI, b0, b1, b2 int32
	var b3, b4, b5, Z, aM, aN, aO int32
	var b6, dJ, b7, dK, b8, h, v, b9, ca, cb, cc, cd, H, ce, cf, cg int64
	var aP, ch, dL, I, ci, aQ, cj, aa, aR, aS, aT, ck, cl, dM, cm, cn int64
	var co, cp, aU, cq, cr, cs, ct, aV, cu, dN, cv, aW, w, aX, cw, cx int64
	var cy, cz, cA, J, cB, cC, cD, aY, cE, dO, dP, cF, cG, cH, dQ, dR int64
	var dS, dT int64
	aZ = 0
	cI = m.G0
	b = cI - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch x {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = q + 4
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	switch L & 7 {
	default:
	case 1:
		goto H
	case 2, 3, 4:
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	switch cK {
	default:
	case 1:
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto k
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	b7 = dJ
I:
	if base.B2i32(b7 == 0) == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	switch N & 7 {
	default:
	case 1:
		goto J
	case 2, 3, 4:
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	switch cN {
	default:
	case 1:
		goto f
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto l
	}
	dK = *(*int64)(unsafe.Add(a, uint32(N)+8))
	b8 = dK
K:
	if b8 == 0 {
		goto L
	}
f:
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	cQ = Fn913(m, K, b+104)
	a = m.M
	if base.I32_extend8_s(cQ) < 0 {
		goto M
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	switch s & 7 {
	default:
	case 1:
		goto N
	case 2, 3, 4:
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	switch cR {
	default:
	case 1:
		a5 = 0
		a6 = aZ
		a7 = aZ
		goto O
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = cU
	a4 = cV
P:
	a5 = 1
	a6 = a3
	a7 = a4
O:
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	switch t & 7 {
	default:
	case 1:
		goto Q
	case 2, 3, 4:
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	switch cW {
	default:
	case 1:
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ab = c0
	a8 = cZ
R:
	a9 = 0
	if a5&base.B2i32(a8 == a9) == a9 {
		goto a
	}
	if ab != 0 {
		goto S
	}
	co = 1
T:
	ah = base.I32_wrap_i64(co)<<3 | 1
U:
	ai = 0
	if x == ai {
		an = ai
		ao = ah
		goto V
	}
	aj = ai
	ak = ah
o:
	al = q
	bc = x
W:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bd&7 != 0 {
		goto p
	}
	am = bd + -8
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	be = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	if be != 0 {
		goto p
	}
	Fn244(m, b+104)
	a = m.M
p:
	bf = bc + -1
	if bf != 0 {
		al = al + 4
		bc = bf
		goto W
	}
	an = aj
	ao = ak
V:
	if a1 != 0 {
		b2 = l0
		b3 = b
		b4 = an
		b5 = ao
		goto q
	}
	Z = l0
	aM = b
	aN = an
	aO = ao
r:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN
	m.G0 = aM + 128
	return
q:
	Fn1868(m, q)
	a = m.M
	Z = b2
	aM = b3
	aN = b4
	aO = b5
	goto r
a:
	Fn812(m, b+60, q)
	a = m.M
	Fn812(m, b+76, K)
	a = m.M
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	switch bg + -1 {
	case 0:
		goto s
	case 1:
		goto X
	default:
	}
t:
	D = Fn1865(m, 4)
	a = m.M
	if D == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg != 0 {
		goto u
	}
	if P != 1 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if c6 == c7 {
		goto Z
	}
u:
	Fn1868(m, D)
	a = m.M
	cp = 0
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch c8 {
	default:
	case 1:
		w = cp
		goto g
	case 2:
		goto aa
	}
b:
	cG = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(17))<<(uint(cG)%64) | base.I64_extend_i32_u(int32(1097088))
	cH = base.I64_extend_i32_u(int32(160)) << (uint(cG) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH | base.I64_extend_i32_u(b+60)
	bz = b + 92
	bA = 1050261
	at = b + 104
	dl = m.G0
	g = dl - 16
	m.G0 = g
	if at&1 == 0 {
		goto ab
	}
	u = int32(uint32(at) >> 1)
v:
	if u != 0 {
		goto ac
	}
ad:
	bM = 0
	bN = 1
ae:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	dm = Fn91(m, g, 1063220, bA, at)
	a = m.M
	if dm == bO {
		goto af
	}
	Fn131(m, 1063260, 86, g+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	B = 6
	C = 26
	af = Fn1864(m, B)
	a = m.M
	if af != 0 {
		goto ah
	}
	Fn27(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	z = 6
	A = 16
	ad = Fn1864(m, z)
	a = m.M
	if ad != 0 {
		goto ai
	}
	Fn27(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ac = 1
	c1 = m.G0
	o = c1 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	cn = base.I64_extend_i32_u(ac) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cn | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cn | base.I64_extend_i32_u(o+12)
	Fn92(m, 1048832, o+16, 1091192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a0 = 0
	cJ = m.G0
	i = cJ - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0
	b6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b6 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b6 | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1091176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cL = m.G0
	j = cL - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1095456
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b7 = base.I64_extend_i32_s(L >> 3)
	goto I
l:
	cO = m.G0
	k = cO - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1095456
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b8 = base.I64_extend_i32_s(N >> 3)
	goto K
m:
	cS = m.G0
	l = cS - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1095456
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a3 = s >> 31
	a4 = s >> 3
	goto P
n:
	cX = m.G0
	n = cX - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1095456
	cY = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ab = t >> 3
	a8 = t >> 31
	goto R
S:
	O = ab
	h = base.I64_extend_i32_u(a6)<<32 | base.I64_extend_i32_u(a7)
	v = 1
aj:
	if O&1 == 0 {
		ci = v
		goto ak
	}
	ba = b + 32
	b9 = 63
	ca = 4294967295
	cb = h & ca
	cc = v & ca
	cd = cb * cc
	H = 32
	ce = int64(uint64(h) >> (uint(H) % 64))
	cf = ce * cc
	cg = int64(uint64(v) >> (uint(H) % 64))
	aP = cf + cb*cg
	ch = cd + aP<<(uint(H)%64)
	*(*int64)(unsafe.Add(a, uint32(ba))) = ch
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = ce*cg + (base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(cf)))<<(uint(H)%64) | int64(uint64(aP)>>(uint(H)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ch) < uint64(cd))) + (h>>(uint(b9)%64)*v + h*(v>>(uint(b9)%64)))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if dL != I>>63 {
		goto a
	}
	if O == 1 {
		goto al
	}
	ci = I
ak:
	bb = b + 16
	aQ = h & 4294967295
	cj = aQ * aQ
	aa = 32
	aR = int64(uint64(h) >> (uint(aa) % 64))
	aS = aR * aQ
	aT = aS + aS
	ck = cj + aT<<(uint(aa)%64)
	*(*int64)(unsafe.Add(a, uint32(bb))) = ck
	cl = h >> 63 * h
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = aR*aR + (base.I64_extend_i32_u(base.B2i32(uint64(aT) < uint64(aS)))<<(uint(aa)%64) | int64(uint64(aT)>>(uint(aa)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(ck) < uint64(cj))) + (cl + cl)
	dM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dM != cm>>63 {
		goto a
	}
	O = int32(uint32(O) >> 1)
	h = cm
	v = ci
	goto aj
al:
	if uint64(I+268435456) < 536870912 {
		co = I
		goto T
	}
	y = Fn1865(m, 56)
	a = m.M
	if y == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	ah = y + 8
	goto U
am:
	aj = 1
	ak = d
	goto o
an:
	ae = Fn1864(m, A)
	a = m.M
	if ae != 0 {
		goto ao
	}
	Fn27(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.MemoryCopy(m, ad, int32(1091136), z)
	goto an
ap:
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	goto am
ao:
	base.MemoryCopy(m, ae, int32(1091234), A)
	goto ap
aq:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aj = a2
	ak = e
	goto o
as:
	ag = Fn1864(m, C)
	a = m.M
	if ag != 0 {
		goto at
	}
	Fn27(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.MemoryCopy(m, af, int32(1091136), B)
	goto as
au:
	e = Fn1864(m, 36)
	a = m.M
	if e == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	goto ar
at:
	base.MemoryCopy(m, ag, int32(1091208), C)
	goto au
av:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dF != -1 {
		goto aw
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = 1
	aJ = dG
ax:
	if x == 0 {
		goto ay
	}
	aK = q
	bY = x
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bZ&7 != 0 {
		goto w
	}
	aL = bZ + -8
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	b0 = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if b0 != 0 {
		goto w
	}
	Fn244(m, b+76)
	a = m.M
w:
	b1 = bY + -1
	if b1 != 0 {
		aK = aK + 4
		bY = b1
		goto az
	}
ay:
	if a1 == 0 {
		Z = l0
		aM = b
		aN = aI
		aO = aJ
		goto r
	}
	b2 = l0
	b3 = b
	b4 = aI
	b5 = aJ
	goto q
h:
	Fn1868(m, aH)
	a = m.M
	goto c
x:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dD == 0 {
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = dE
	goto h
s:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	goto x
X:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c3 != 1 {
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if c5 == 1 {
		goto s
	}
	goto t
d:
	aF = Fn1865(m, 4)
	a = m.M
	if aF == 0 {
		goto aA
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	dA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dA != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(b)+80))
		Fn1868(m, dB)
		a = m.M
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dC != 0 {
		aH = ap
		goto h
	}
	goto c
i:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dv != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(b)+80))
		Fn1868(m, dw)
		a = m.M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dx == 0 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aH = dy
	goto h
aB:
	ay = b + 104
	az = b + 60
	aA = base.I32_wrap_i64(w)
	dp = m.G0
	c = dp - 32
	m.G0 = c
	if aA == 0 {
		goto aC
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(az)+12)))
	V = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if V != 0 {
		goto aD
	}
	aD = 4
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	Fn207(m, c+8, c+20, aA)
	a = m.M
	if aA&1 != 0 {
		goto aE
	}
	bT = 2
aF:
	if bS != 0 {
		goto aG
	}
	aE = bT
aH:
	if aE == 1 {
		goto aI
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dr != 0 {
		goto aJ
	}
	bU = 1
aK:
	Y = bU
j:
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(Y)
	dR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(ay))) = dR
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = du
	m.G0 = c + 32
	goto i
g:
	if P != 0 {
		goto aL
	}
	by = 0
	cF = cp
aM:
	if by&1 != 0 {
		goto b
	}
	if uint64(cF) < 1073741825 {
		goto aB
	}
	goto b
z:
	if 4294967295 < uint64(aW) {
		goto b
	}
	w = aW
	goto g
A:
	as = bv
	bw = bp << 3
	aV = ct
	cu = cq
aN:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	cv = dN<<(uint(aV)%64) + cu
	bx = bw + -8
	if bx != 0 {
		as = as + 4
		bw = bx
		aV = aV + 32
		cu = cv
		goto aN
	}
	aW = cv
	goto z
Y:
	bu = 4
	Fn1632(m, bu, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(b)+117)) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(b)+119)) = uint8(dg)
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	di = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	goto x
aO:
	de = *(*int32)(unsafe.Add(a, uint32(bh)))
	if de&1 != 0 {
		goto d
	}
	goto e
aa:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bk == 0 {
		w = 0
		goto g
	}
	bl = bk << 2
	if uint32(bl+-9) < 4294967291 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bn = bl + -4
	bo = int32(uint32(bn)>>2) + 1
	bp = bo & 3
	cq = 0
	if 12 <= uint32(bn) {
		goto aP
	}
	bv = bm
	ct = 0
	goto A
Z:
	Fn1868(m, D)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if c9 == 0 {
		goto aQ
	}
	if aq == 0 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db&1 != 0 {
		goto e
	}
	goto d
aQ:
	if aq == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ar = 0
	aU = 0
aR:
	bi = bh + ar
	dc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dc != 0 {
		goto aS
	}
	bj = ar + 4
	if aq<<2 != bj {
		ar = bj
		aU = aU + -32
		goto aR
	}
	Fn80(m, 1070412, 43, 1076780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	switch (0 - base.B2i32(base.I64_extend_i32_u(base.I32_ctz(dd))-aU != 0)) & 255 {
	case 0:
		goto e
	case 1:
		goto aO
	default:
		goto d
	}
aP:
	bq = bm
	br = bo & 2147483644
	cr = 0
aT:
	cs = cr + 128
	bs = bq + 16
	bt = br + -4
	if bt != 0 {
		bq = bs
		br = bt
		cr = cs
		goto aT
	}
	if bp != 0 {
		bv = bs
		ct = cs
		goto A
	}
	aW = cq
	goto z
aL:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+P<<2+-4)))
	aX = base.I64_extend_i32_u(P)<<5 - base.I64_extend_i32_u(base.I32_clz(dk))
	cw = 0
	cx = 4294967295
	cy = w & cx
	cz = aX & cx
	cA = cy * cz
	J = 32
	cB = int64(uint64(w) >> (uint(J) % 64))
	cC = cB * cz
	cD = int64(uint64(aX) >> (uint(J) % 64))
	aY = cC + cy*cD
	cE = cA + aY<<(uint(J)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cB*cD + (base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(cC)))<<(uint(J)%64) | int64(uint64(aY)>>(uint(J)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(cE) < uint64(cA))) + (cw*aX + w*cw)
	dO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(b)))
	by = base.B2i32(dO != 0)
	cF = dP
	goto aM
aU:
	do = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = 6
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aw = Fn1864(m, G)
	a = m.M
	if aw != 0 {
		goto aV
	}
	Fn27(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn27(m, bL, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bJ = Fn1864(m, u)
	a = m.M
	if bJ != 0 {
		bM = u
		bN = bJ
		goto ae
	}
	bK = u
	bL = 1
	goto B
ab:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bB == 0 {
		goto ad
	}
	bC = 0
	r = bB
	E = bC
	bD = bA
	Q = bC
aW:
	R = bD + 1
	if -1 < base.I32_extend8_s(r) {
		goto aX
	}
	if r&255 != 128 {
		goto aY
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	F = E + bE
	S = R + bE + 2
	T = Q
C:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bH != 0 {
		r = bH
		E = F
		bD = S
		Q = T
		goto aW
	}
	if T&base.B2i32(uint32(F) < 16) != 0 {
		u = 0
		goto v
	}
	bI = 0
	av = F << 1
	if av < bI {
		bK = av
		bL = bI
		goto B
	}
	u = av
	goto v
aX:
	bG = r & 255
	F = E + bG
	S = R + bG
	T = Q
	goto C
aY:
	bF = base.I32_rotr(r&3, int32(8))
	au = 2
	F = E
	S = R + int32(uint32(bF<<5&1073741824|bF<<7)>>29) + int32(uint32(r)>>1)&au + int32(uint32(r)>>(uint(au)%32))&au
	T = base.B2i32(E == 0) | Q
	goto C
af:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dn
	dQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = dQ
	m.G0 = g + 16
	goto aU
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if do == 0 {
		goto i
	}
	Fn1868(m, bP)
	a = m.M
	goto i
a0:
	bQ = 0
	if p < bQ {
		bR = bQ
		goto D
	}
	if p != 0 {
		goto a1
	}
	ax = 1
E:
	f = Fn1864(m, 36)
	a = m.M
	if f == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto aZ
aV:
	base.MemoryCopy(m, aw, int32(1088664), G)
	goto a0
a3:
	if p == 0 {
		ax = U
		goto E
	}
	base.MemoryCopy(m, U, bP, p)
	ax = U
	goto E
D:
	Fn27(m, bR, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	U = Fn1864(m, p)
	a = m.M
	if U != 0 {
		goto a3
	}
	bR = 1
	goto D
a2:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn27(m, 4, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bW = 4
	Fn34(m, bW, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	W = V << 2
	X = Fn1864(m, W)
	a = m.M
	if X == 0 {
		goto a4
	}
	if W == 0 {
		aD = X
		goto y
	}
	base.MemoryCopy(m, X, dq, W)
	aD = X
	goto y
aC:
	aB = Fn1864(m, 4)
	a = m.M
	if aB == 0 {
		goto a5
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	Y = 2
	goto j
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	bV = 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ds) < 4 {
		Y = bV
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn1867(m, dt)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 17179869184
	Y = bV
	goto j
aE:
	bT = 0
	goto aF
aG:
	aE = bS
	goto aH
aJ:
	bU = aE
	goto aK
aA:
	bX = 4
	Fn1632(m, bX, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dH = Fn768(m, b+104)
	a = m.M
	aI = 0
	aJ = dH
	goto ax
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, aa, cP, y, ab, gl, q, l, j, gm, z, cQ, W, cR, aB int32
	var aC, be, cS, gn, cT, bf, cU, gp, cV, cW, cX, bg, cY, cZ, aD, c0 int32
	var gq, c1, c2, gr, gs, gt, gu, gv, bh, gw, bi, bj, gx, c3, gy, gz int32
	var bk, gA, c4, bl, gB, c5, bm, gC, c6, bn, gD, c7, aE, aF, aG, aH int32
	var aI, aJ, aK, ac, gE, gF, A, gG, gH, bo, gI, c8, gJ, gK, gL, bp int32
	var bq, c9, gM, da, gN, db, n, gO, dc, gP, gQ, gR, br, bs, gS, r int32
	var d, gT, gU, ad, ae, dd, de, df, bt, bu, bv, dg, gV, dh, di, bw int32
	var bx, gW, dj, aL, dk, gX, dl, gY, aM, dm, by, gZ, dn, do, dp, dq int32
	var dr, af, ds, dt, du, aN, dv, aO, ag, bz, g0, g1, dw, bA, g2, s int32
	var e, g3, g4, ah, ai, dx, dy, dz, bB, bC, bD, dA, g5, dB, dC, bE int32
	var bF, g6, dD, aP, dE, g7, dF, g8, aQ, dG, bG, g9, dH, dI, ha, B int32
	var bH, hb, t, f, hc, hd, aj, ak, dJ, dK, dL, bI, bJ, bK, dM, he int32
	var dN, dO, bL, bM, hf, dP, aR, dQ, hg, dR, hh, aS, dS, bN, hi, dT int32
	var dU, hj, C, hk, hl, D, hm, dV, hn, E, bO, ho, F, dW, hp, G int32
	var hq, al, dX, dY, aT, bP, bQ, dZ, d0, hr, H, bR, bS, bT, d1, d2 int32
	var hs, bU, d3, c, ht, hu, R, bV, bW, hv, bX, d4, hw, am, hx, hy int32
	var d5, hz, bY, hA, d6, d7, d8, bZ, hB, d9, b0, b1, b2, hC, ea, aU int32
	var eb, ec, ed, aV, an, ao, X, ee, ef, eg, eh, ei, S, ej, hD, hE int32
	var Y, hF, hG, ek, aW, b3, el, aX, b4, hH, em, T, b5, hI, en, eo int32
	var ep, hJ, hK, I, hL, ap, eq, b6, b7, hM, er, es, et, eu, ev, ew int32
	var hN, J, hO, hP, hQ, K, aY, b8, hR, b9, hS, u, g, hT, hU, aq int32
	var ar, ex, ey, ez, ca, cb, cc, eA, hV, eB, eC, cd, ce, hW, eD, aZ int32
	var eE, hX, eF, hY, a0, eG, cf, hZ, eH, eI, h0, L, eJ, h1, as, a1 int32
	var at, eK, eL, eM, cg, ch, h2, v, h, h3, h4, au, av, eN, eO, eP int32
	var ci, cj, ck, eQ, h5, eR, eS, cl, cm, h6, eT, a2, eU, h7, eV, h8 int32
	var a3, eW, cn, h9, eX, eY, eZ, ia, N, co, ib, w, i, ic, id, aw int32
	var ax, e0, e1, e2, cp, cq, cr, e3, ie, e4, e5, cs, ct, ig, e6, a4 int32
	var e7, ih, e8, ii, a5, e9, cu, ij, fa, fb, ik, O, fc, P, fd, cv int32
	var il, fe, o, im, ff, cw, fg, fh, cx, in, fi, fj, cy, fk, fl, fm int32
	var cz, io, x, fn, fo, U, ay, fp, a6, a7, fq, fr, cA, fs, az, a8 int32
	var a9, ft, fu, cB, Z, fv, fw, fx, fy, fz, fA, ip, iq, ir, aA, fB int32
	var Q, cC, fC, ba, fD, cD, k, is, p, fE, it, fF, fG, iu, fH, fI int32
	var iv, fJ, fK, iw, fL, fM, ix, fN, fO, cE, fP, fQ, cF, iy, fR, fS int32
	var fT, iz, fU, iA, bb, V, fV, cG, cH, fW, fX, cI, iB, fY, fZ, iC int32
	var f0, cJ, f1, f2, cK, iD, f3, f4, f5, f6, f7, cL, cM int32
	var cN, iE, bc, f8, iF, bd, cO, f9, ga, gb, gc, gd, iG, ge, gf, gg int64
	var gh, gi, gj, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int64
	_ = hF
	gk = m.G0
	b = gk - 112
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto S
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab&7 != 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if int32(1)<<(uint(gl)%32)&144 == 0 {
		goto r
	}
	q = b + 24
	l = ab + 8
	j = 0
	cN = 0
	gm = m.G0
	z = gm - 32
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	switch cQ {
	default:
	case 1:
		goto T
	case 2:
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if W != 0 {
		goto V
	}
	aE = W
	aF = j
	aG = j
	aH = j
	aI = j
	aJ = j
	aK = j
	bc = cN
e:
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = bc
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if aa == 1 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y)+4))
	switch ac & 7 {
	default:
	case 1:
		goto X
	case 2, 3, 4:
		goto s
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	switch gE {
	default:
	case 1:
		goto Y
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto s
	}
	iF = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	bd = iF
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	if bd < 0 {
		goto f
	}
	cO = bd
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bo {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bp = gI
t:
	if uint64(base.I64_extend_i32_u(bp)) <= uint64(cO) {
		goto f
	}
	if uint32(aa) < 3 {
		goto ad
	}
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bq&7 != 0 {
		db = bq
		goto ae
	}
	c9 = bq + -8
	gM = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = gM + 1
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	if da == 0 {
		goto af
	}
	gN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	db = gN
ae:
	n = base.I32_wrap_i64(cO)
	switch bo {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	br = gO
u:
	if uint32(br) <= uint32(n) {
		goto g
	}
	switch bo {
	default:
	case 1:
		goto ai
	case 2:
		goto aj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(hk) <= uint32(n) {
		goto g
	}
	P = b + 24 + n<<2 + 12
b:
	fd = *(*int32)(unsafe.Add(a, uint32(P)))
	if fd&7 != 0 {
		goto v
	}
	cv = fd + -8
	il = *(*int32)(unsafe.Add(a, uint32(cv)))
	fe = il + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	if fe != 0 {
		goto v
	}
	Fn244(m, b+64)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	iH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = iL
	o = Fn1865(m, 56)
	a = m.M
	if o == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	iM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(o)+44)) = iQ
	im = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = im
	ff = o + 8
	cw = y
	fg = aa
al:
	fh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if fh&7 != 0 {
		goto w
	}
	cx = fh + -8
	in = *(*int32)(unsafe.Add(a, uint32(cx)))
	fi = in + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cx
	if fi != 0 {
		goto w
	}
	Fn244(m, b+64)
	a = m.M
w:
	fj = fg + -1
	if fj != 0 {
		cw = cw + 4
		fg = fj
		goto al
	}
	cy = 0
	if cP == cy {
		cL = cy
		cM = ff
		goto x
	}
	f6 = cy
	f7 = ff
am:
	Fn1868(m, y)
	a = m.M
	cL = f6
	cM = f7
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0))) = cL
	m.G0 = b + 112
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+8)
	fk = b + 64
	fl = 1060719
	fm = 16
	cz = b + fm
	io = m.G0
	x = io - fm
	m.G0 = x
	if cz&1 == 0 {
		goto an
	}
	Z = int32(uint32(cz) >> 1)
y:
	if Z != 0 {
		goto ao
	}
ap:
	fy = 0
	fz = 1
aq:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = fz
	*(*int32)(unsafe.Add(a, uint32(x))) = fy
	ip = Fn91(m, x, 1063220, fl, cz)
	a = m.M
	if ip == fA {
		goto ar
	}
	Fn131(m, 1063260, 86, x+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = aN - a1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+264))
	if uint32(at) < uint32(eL-eM) {
		goto as
	}
	cg = eM - eL + at
	ch = b + 44
	h2 = m.G0
	v = h2 - 528
	m.G0 = v
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if h3 != 1 {
		goto at
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if h4 != 1 {
		goto au
	}
	eW = h
av:
	m.G0 = v + 528
	cn = eW + 8
	h9 = *(*int32)(unsafe.Add(a, uint32(cn)+260))
	eX = *(*int32)(unsafe.Add(a, uint32(cn)+256))
	eY = h9 - eX
	if uint32(eY) <= uint32(cg) {
		goto aw
	}
	eZ = 2
	P = cn + eX<<(uint(eZ)%32) + cg<<(uint(eZ)%32)
	goto b
h:
	if uint32(aN) < uint32(bR) {
		goto ax
	}
	if 1 < uint32(ag) {
		goto ay
	}
	if ag&1 == 0 {
		a1 = H
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(H)+264))
	bT = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+268))
	if d1 == bS {
		goto az
	}
	d2 = H + bS<<(uint(bT)%32) + d1<<(uint(bT)%32) + (bS^-1)<<(uint(bT)%32) + 8
aA:
	hs = *(*int32)(unsafe.Add(a, uint32(d2)))
	a1 = hs
	goto d
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)+264))
	bQ = 2
	dZ = *(*int32)(unsafe.Add(a, uint32(aT)+268))
	if dZ == bP {
		goto aC
	}
	d0 = aT + bP<<(uint(bQ)%32) + dZ<<(uint(bQ)%32) + (bP^-1)<<(uint(bQ)%32) + 8
aD:
	hr = *(*int32)(unsafe.Add(a, uint32(d0)))
	H = aT
	bR = hr
	goto h
aE:
	dY = 2
	P = bG + dH<<(uint(dY)%32) + af<<(uint(dY)%32)
	goto b
aF:
	dX = 2
	P = bN + dT<<(uint(dX)%32) + n<<(uint(dX)%32)
	goto b
g:
	hq = m.G0
	al = hq - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 1091540
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 38
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 1099677
	Fn1601(m, al+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dW = 2
	hp = m.G0
	G = hp - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dW
	gd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = gd | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = gd | base.I64_extend_i32_u(G+12)
	Fn92(m, 1048832, G+16, 1091524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bO = 1
	ho = m.G0
	F = ho - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bO
	gc = base.I64_extend_i32_u(bO) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gc | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = gc | base.I64_extend_i32_u(F+12)
	Fn92(m, 1048832, F+16, 1091508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	dV = 0
	hn = m.G0
	E = hn - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dV
	gb = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = gb | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = gb | base.I64_extend_i32_u(E+12)
	Fn92(m, 1048832, E+16, 1091492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+24)
	hl = m.G0
	D = hl - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1048681
	hm = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn1631(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	c3 = gx + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c3
	if c3 == 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l)+28))
	gz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bk)))
	c4 = gA + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = c4
	if c4 == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(bl)))
	c5 = gB + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = c5
	if c5 == 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	c6 = gC + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = c6
	if c6 == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(bn)))
	c7 = gD + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = c7
	if c7 == 0 {
		goto a
	}
	aE = bk
	aF = bn
	aG = bj
	aH = gy
	aI = bl
	aJ = bm
	aK = gz
	bc = cN
	goto e
T:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = gw + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi == 0 {
		goto a
	}
	aE = j
	aF = j
	aG = bh
	aH = j
	aI = bi
	aJ = j
	aK = j
	bc = cN
	goto e
V:
	if W == 1 {
		cY = 0
		goto aG
	}
	cR = 0
	aB = ab + 24
	aC = z + 8
aH:
	be = *(*int32)(unsafe.Add(a, uint32(aB+-4)))
	if be&7 != 0 {
		goto aI
	}
	cS = be + -8
	gn = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gn + 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cT == 0 {
		goto a
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(aC+-4))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bf&7 != 0 {
		goto aJ
	}
	cU = bf + -8
	gp = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = gp + 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	if cV == 0 {
		goto a
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf
	cW = 8
	cX = aB + cW
	bg = cR + 2
	if W&-2 != bg {
		cR = bg
		aB = cX
		aC = aC + cW
		goto aH
	}
	if W&1 == 0 {
		c2 = cX
		goto aK
	}
	cY = bg
aG:
	cZ = cY << 2
	aD = *(*int32)(unsafe.Add(a, uint32(ab+20+cZ)))
	if aD&7 != 0 {
		goto aL
	}
	c0 = aD + -8
	gq = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = gq + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	if c1 == 0 {
		goto a
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(z|4+cZ))) = aD
	c2 = aD
aK:
	iE = *(*int64)(unsafe.Add(a, uint32(z)+24))
	gr = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aE = W
	aF = gt
	aG = c2
	aH = gr
	aI = gv
	aJ = gu
	aK = gs
	bc = iE
	goto e
ac:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = gL
	goto t
ab:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(c8)+268))
	gK = *(*int32)(unsafe.Add(a, uint32(c8)+264))
	bp = gJ - gK
	goto t
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(-9223372036854775807 - 1)
	goto f
Y:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if gH == 0 {
		goto aM
	}
	f8 = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f8
	cO = f8
	goto aa
s:
	gF = m.G0
	A = gF - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1095456
	gG = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+28)) = uint16(gG)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = A + 12
	Fn1631(m, A+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bd = base.I64_extend_i32_s(ac >> 3)
	goto Z
ah:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = gR
	goto u
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(dc)+268))
	gQ = *(*int32)(unsafe.Add(a, uint32(dc)+264))
	br = gP - gQ
	goto u
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+268))
	dr = *(*int32)(unsafe.Add(a, uint32(dp)+264))
	if uint32(n) < uint32(dq-dr) {
		goto aN
	}
	af = dr - dq + n
	ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+268))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+264))
	if uint32(af) < uint32(dt-du) {
		goto aO
	}
	aN = du - dt + af
	dv = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	switch ag - base.B2i32(ag != dv) {
	default:
	case 1:
		goto aP
	case 2:
		a1 = dv
		goto d
	}
	if ag&1 != 0 {
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = dw
	bR = dw
	goto h
ai:
	bs = b + 24 | 4
	gS = m.G0
	r = gS - 528
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(bs)))
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if gT != 1 {
		goto aQ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gU != 1 {
		goto aR
	}
	dm = d
aS:
	m.G0 = r + 528
	by = dm + 8
	gZ = *(*int32)(unsafe.Add(a, uint32(by)+260))
	dn = *(*int32)(unsafe.Add(a, uint32(by)+256))
	if uint32(gZ-dn) <= uint32(n) {
		goto g
	}
	do = 2
	P = by + dn<<(uint(do)%32) + n<<(uint(do)%32)
	goto b
aT:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn34(m, 4, 272)
	a = m.M
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(bs))) = aM
	dm = aM
	goto aS
aR:
	aL = Fn1864(m, 272)
	a = m.M
	if aL == 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = 4294967297
	dk = 8
	base.MemoryCopy(m, aL+dk, d+dk, int32(264))
	gX = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX + dl
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = gY + dl
	aM = aL
	goto i
aQ:
	ad = Fn1864(m, 272)
	a = m.M
	if ad == 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = 4294967297
	ae = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(r)+524)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+520)) = ae
	dd = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if uint32(dd) <= uint32(ae) {
		goto aV
	}
	de = ae << 2
	df = ae
	bt = r + 264 + de
	bu = de + d + 8
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv&7 != 0 {
		goto aX
	}
	dg = bv + -8
	gV = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = gV + 1
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	if dh == 0 {
		goto z
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv
	di = 4
	bw = df + 1
	*(*int32)(unsafe.Add(a, uint32(r)+524)) = bw
	if dd != bw {
		df = bw
		bt = bt + di
		bu = bu + di
		goto aW
	}
aV:
	bx = 264
	base.MemoryCopy(m, r, r+bx, bx)
	base.MemoryCopy(m, ad+8, r, bx)
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	dj = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		aM = ad
		goto i
	}
	Fn245(m, bs)
	a = m.M
	aM = ad
	goto i
aN:
	bH = b + 24 | 4
	hb = m.G0
	t = hb - 528
	m.G0 = t
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	if hc != 1 {
		goto aY
	}
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hd != 1 {
		goto aZ
	}
	dS = f
a0:
	m.G0 = t + 528
	bN = dS + 8
	hi = *(*int32)(unsafe.Add(a, uint32(bN)+260))
	dT = *(*int32)(unsafe.Add(a, uint32(bN)+256))
	dU = hi - dT
	if uint32(n) < uint32(dU) {
		goto aF
	}
	hj = m.G0
	C = hj - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	ga = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ga | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ga | base.I64_extend_i32_u(C+12)
	Fn92(m, 1048832, C+16, 1093100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bA = b + 32
	g2 = m.G0
	s = g2 - 528
	m.G0 = s
	e = *(*int32)(unsafe.Add(a, uint32(bA)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g3 != 1 {
		goto a1
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g4 != 1 {
		goto a2
	}
	dG = e
a3:
	m.G0 = s + 528
	bG = dG + 8
	g9 = *(*int32)(unsafe.Add(a, uint32(bG)+260))
	dH = *(*int32)(unsafe.Add(a, uint32(bG)+256))
	dI = g9 - dH
	if uint32(af) < uint32(dI) {
		goto aE
	}
	ha = m.G0
	B = ha - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	f9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = f9 | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = f9 | base.I64_extend_i32_u(B+12)
	Fn92(m, 1048832, B+16, 1093084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)+268))
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)+264))
	H = bz
	bR = g0 - g1
	goto h
a4:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn34(m, 4, 272)
	a = m.M
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(bA))) = aQ
	dG = aQ
	goto a3
a2:
	aP = Fn1864(m, 272)
	a = m.M
	if aP == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(aP))) = 4294967297
	dE = 8
	base.MemoryCopy(m, aP+dE, e+dE, int32(264))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	dF = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g7 + dF
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g8 + dF
	aQ = aP
	goto j
a1:
	ah = Fn1864(m, 272)
	a = m.M
	if ah == 0 {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967297
	ai = *(*int32)(unsafe.Add(a, uint32(e)+264))
	*(*int32)(unsafe.Add(a, uint32(s)+524)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+520)) = ai
	dx = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if uint32(dx) <= uint32(ai) {
		goto a6
	}
	dy = ai << 2
	dz = ai
	bB = s + 264 + dy
	bC = dy + e + 8
a7:
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD&7 != 0 {
		goto a8
	}
	dA = bD + -8
	g5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = g5 + 1
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	if dB == 0 {
		goto A
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD
	dC = 4
	bE = dz + 1
	*(*int32)(unsafe.Add(a, uint32(s)+524)) = bE
	if dx != bE {
		dz = bE
		bB = bB + dC
		bC = bC + dC
		goto a7
	}
a6:
	bF = 264
	base.MemoryCopy(m, s, s+bF, bF)
	base.MemoryCopy(m, ah+8, s, bF)
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dD = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		aQ = ah
		goto j
	}
	Fn245(m, bA)
	a = m.M
	aQ = ah
	goto j
a9:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn34(m, 4, 272)
	a = m.M
	goto B
k:
	*(*int32)(unsafe.Add(a, uint32(bH))) = aS
	dS = aS
	goto a0
aZ:
	aR = Fn1864(m, 272)
	a = m.M
	if aR == 0 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4294967297
	dQ = 8
	base.MemoryCopy(m, aR+dQ, f+dQ, int32(264))
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hg + dR
	hh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = hh + dR
	aS = aR
	goto k
aY:
	aj = Fn1864(m, 272)
	a = m.M
	if aj == 0 {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4294967297
	ak = *(*int32)(unsafe.Add(a, uint32(f)+264))
	*(*int32)(unsafe.Add(a, uint32(t)+524)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+520)) = ak
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if uint32(dJ) <= uint32(ak) {
		goto bb
	}
	dK = ak << 2
	dL = ak
	bI = t + 264 + dK
	bJ = dK + f + 8
bc:
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK&7 != 0 {
		goto bd
	}
	dM = bK + -8
	he = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = he + 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN == 0 {
		goto B
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK
	dO = 4
	bL = dL + 1
	*(*int32)(unsafe.Add(a, uint32(t)+524)) = bL
	if dJ != bL {
		dL = bL
		bI = bI + dO
		bJ = bJ + dO
		goto bc
	}
bb:
	bM = 264
	base.MemoryCopy(m, t, t+bM, bM)
	base.MemoryCopy(m, aj+8, t, bM)
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	dP = hf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		aS = aj
		goto k
	}
	Fn245(m, bH)
	a = m.M
	aS = aj
	goto k
aC:
	d0 = 1092152
	goto aD
C:
	hR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if hR != 2 {
		goto be
	}
	b9 = b8 + 4
	hS = m.G0
	u = hS - 528
	m.G0 = u
	g = *(*int32)(unsafe.Add(a, uint32(b9)))
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if hT != 1 {
		goto bf
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hU != 1 {
		goto bg
	}
	eG = g
bh:
	m.G0 = u + 528
	cf = eG + 8
	hZ = *(*int32)(unsafe.Add(a, uint32(cf)+260))
	eH = *(*int32)(unsafe.Add(a, uint32(cf)+256))
	eI = hZ - eH
	if uint32(aY) < uint32(eI) {
		goto bi
	}
	h0 = m.G0
	L = h0 - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = eI
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aY
	gh = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = gh | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = gh | base.I64_extend_i32_u(L+12)
	Fn92(m, 1048832, L+16, 1096268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	hQ = m.G0
	K = hQ - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b3
	gg = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = gg | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = gg | base.I64_extend_i32_u(K+12)
	Fn92(m, 1048832, K+16, 1095772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	hO = *(*int32)(unsafe.Add(a, uint32(H)+268))
	hP = *(*int32)(unsafe.Add(a, uint32(H)+264))
	a1 = hO - hP
	goto d
ax:
	bU = b + 36
	d3 = 0
	c = *(*int32)(unsafe.Add(a, uint32(bU)))
	ht = *(*int32)(unsafe.Add(a, uint32(c)))
	if ht != 1 {
		goto bk
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hu != 1 {
		goto bl
	}
	eb = c
bm:
	ec = eb + 8
	ed = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ed == 0 {
		aY = aN
		b8 = ec
		goto C
	}
	aV = aN
	an = ec
	ao = ed
bn:
	X = *(*int32)(unsafe.Add(a, uint32(an)))
	switch X - base.B2i32(X != 0) {
	default:
		ee = 776
		ef = 780
		eg = 8
	case 1:
		goto bo
	case 2:
		goto D
	}
bp:
	eh = 6
	ei = ao * eh
	if uint32(ao) < uint32(eh) {
		goto bq
	}
	S = 0
br:
	ej = *(*int32)(unsafe.Add(a, uint32(an+eg)))
	hD = *(*int32)(unsafe.Add(a, uint32(ej+ef)))
	hE = *(*int32)(unsafe.Add(a, uint32(ej+ee)))
	if uint32(hD-hE) <= uint32(S) {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hF = base.B2i32(X != 1)
	if X != 1 {
		T = S
		goto E
	}
	hG = *(*int32)(unsafe.Add(a, uint32(Y)+268))
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+264))
	aW = hG - ek
	if uint32(aW) < uint32(S) {
		goto bs
	}
	b3 = aW
bt:
	el = 2
	aX = S
	b4 = Y + (S<<(uint(el)%32) + ek<<(uint(el)%32)) + 8
bu:
	if b3 == aX {
		goto bj
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(aV) < uint32(hH) {
		T = aX
		goto E
	}
	em = aX + 1
	if uint32(em) < uint32(aW) {
		aX = em
		b4 = b4 + 4
		goto bu
	}
D:
	Fn80(m, 1070412, 43, 1096284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	d2 = 1092152
	goto aA
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(bU))) = aU
	eb = aU
	goto bm
n:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b0
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		aU = R
		goto m
	}
	Fn338(m, bU)
	a = m.M
	aU = R
	goto m
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d9 = hB + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d9
	if d9 == 0 {
		goto l
	}
	b0 = d7
	b1 = d8
	b2 = bZ
	goto n
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(bY)))
	d6 = hA + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = d6
	if d6 == 0 {
		goto l
	}
	d7 = d4
	d8 = bY
	goto F
bw:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	am = Fn1864(m, 20)
	a = m.M
	if am == 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(am))) = 4294967297
	iG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = iG
	hx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + d5
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hz + d5
	aU = am
	goto m
bk:
	R = Fn1864(m, 20)
	a = m.M
	if R == 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch bV - base.B2i32(bV != 0) {
	default:
	case 1:
		goto by
	case 2:
		b0 = 3
		b1 = d3
		b2 = d3
		goto n
	}
	d4 = 1
	if bV&d4 != 0 {
		goto bv
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d7 = 0
	d8 = hw
	goto F
by:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = hv + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX == 0 {
		goto l
	}
	b0 = 2
	b1 = bW
	b2 = bX
	goto n
bz:
	hN = m.G0
	J = hN - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = es
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = T
	gf = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gf | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gf | base.I64_extend_i32_u(J+12)
	Fn92(m, 1048832, J+16, 1096300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if 1 < uint32(X) {
		goto bA
	}
	if T != 0 {
		goto bB
	}
	b6 = 0
G:
	b7 = Fn818(m, an+8)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b7)+772))
	er = *(*int32)(unsafe.Add(a, uint32(b7)+768))
	es = hM - er
	if uint32(es) <= uint32(T) {
		goto bz
	}
	et = 12
	eu = b7 + er*et + T*et
	ev = aV - b6
	ew = ao + -1
	if ew == 0 {
		aY = ev
		b8 = eu
		goto C
	}
	aV = ev
	an = eu
	ao = ew
	goto bn
bo:
	ee = 264
	ef = 268
	eg = 4
	goto bp
bq:
	S = int32(uint32(aV) >> (uint(ei) % 32))
	goto br
bs:
	b3 = S
	goto bt
bC:
	if 5 < uint32(ao) {
		goto bD
	}
	eq = int32(1) << (uint(ei) % 32)
bE:
	b6 = T * eq
	goto G
bA:
	hL = m.G0
	ap = hL - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 1094168
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 58
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1094108
	Fn1601(m, ap+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	if X != 1 {
		goto bC
	}
	b5 = T + -1
	hI = *(*int32)(unsafe.Add(a, uint32(Y)+268))
	en = *(*int32)(unsafe.Add(a, uint32(Y)+264))
	eo = hI - en
	if !(uint32(eo) <= uint32(b5)) {
		ep = 2
		hJ = *(*int32)(unsafe.Add(a, uint32(Y+en<<(uint(ep)%32)+b5<<(uint(ep)%32))+8))
		b6 = hJ
		goto G
	}
	hK = m.G0
	I = hK - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	ge = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = ge | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = ge | base.I64_extend_i32_u(I+12)
	Fn92(m, 1048832, I+16, 1095660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	eq = 0
	goto bE
be:
	h1 = m.G0
	as = h1 - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1094244
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 59
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 1094184
	Fn1601(m, as+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	eJ = 2
	P = cf + eH<<(uint(eJ)%32) + aY<<(uint(eJ)%32)
	goto b
bF:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn34(m, 4, 272)
	a = m.M
	goto H
o:
	*(*int32)(unsafe.Add(a, uint32(b9))) = a0
	eG = a0
	goto bh
bg:
	aZ = Fn1864(m, 272)
	a = m.M
	if aZ == 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 4294967297
	eE = 8
	base.MemoryCopy(m, aZ+eE, g+eE, int32(264))
	hX = *(*int32)(unsafe.Add(a, uint32(g)))
	eF = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hX + eF
	hY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hY + eF
	a0 = aZ
	goto o
bf:
	aq = Fn1864(m, 272)
	a = m.M
	if aq == 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4294967297
	ar = *(*int32)(unsafe.Add(a, uint32(g)+264))
	*(*int32)(unsafe.Add(a, uint32(u)+524)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+520)) = ar
	ex = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if uint32(ex) <= uint32(ar) {
		goto bH
	}
	ey = ar << 2
	ez = ar
	ca = u + 264 + ey
	cb = ey + g + 8
bI:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc&7 != 0 {
		goto bJ
	}
	eA = cc + -8
	hV = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = hV + 1
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	if eB == 0 {
		goto H
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc
	eC = 4
	cd = ez + 1
	*(*int32)(unsafe.Add(a, uint32(u)+524)) = cd
	if ex != cd {
		ez = cd
		ca = ca + eC
		cb = cb + eC
		goto bI
	}
bH:
	ce = 264
	base.MemoryCopy(m, u, u+ce, ce)
	base.MemoryCopy(m, aq+8, u, ce)
	hW = *(*int32)(unsafe.Add(a, uint32(g)))
	eD = hW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	if eD != 0 {
		a0 = aq
		goto o
	}
	Fn245(m, b9)
	a = m.M
	a0 = aq
	goto o
as:
	co = b + 40
	ib = m.G0
	w = ib - 528
	m.G0 = w
	i = *(*int32)(unsafe.Add(a, uint32(co)))
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	if ic != 1 {
		goto bK
	}
	id = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if id != 1 {
		goto bL
	}
	e9 = i
bM:
	m.G0 = w + 528
	cu = e9 + 8
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+260))
	fa = *(*int32)(unsafe.Add(a, uint32(cu)+256))
	fb = ij - fa
	if uint32(at) < uint32(fb) {
		goto bN
	}
	ik = m.G0
	O = ik - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	gj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = gj | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = gj | base.I64_extend_i32_u(O+12)
	Fn92(m, 1048832, O+16, 1093068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ia = m.G0
	N = ia - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = eY
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cg
	gi = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gi | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gi | base.I64_extend_i32_u(N+12)
	Fn92(m, 1048832, N+16, 1093052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn34(m, 4, 272)
	a = m.M
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(ch))) = a3
	eW = a3
	goto av
au:
	a2 = Fn1864(m, 272)
	a = m.M
	if a2 == 0 {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = 4294967297
	eU = 8
	base.MemoryCopy(m, a2+eU, h+eU, int32(264))
	h7 = *(*int32)(unsafe.Add(a, uint32(h)))
	eV = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h7 + eV
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h8 + eV
	a3 = a2
	goto p
at:
	au = Fn1864(m, 272)
	a = m.M
	if au == 0 {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(au))) = 4294967297
	av = *(*int32)(unsafe.Add(a, uint32(h)+264))
	*(*int32)(unsafe.Add(a, uint32(v)+524)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+520)) = av
	eN = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(eN) <= uint32(av) {
		goto bQ
	}
	eO = av << 2
	eP = av
	ci = v + 264 + eO
	cj = eO + h + 8
bR:
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck&7 != 0 {
		goto bS
	}
	eQ = ck + -8
	h5 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = h5 + 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	if eR == 0 {
		goto I
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck
	eS = 4
	cl = eP + 1
	*(*int32)(unsafe.Add(a, uint32(v)+524)) = cl
	if eN != cl {
		eP = cl
		ci = ci + eS
		cj = cj + eS
		goto bR
	}
bQ:
	cm = 264
	base.MemoryCopy(m, v, v+cm, cm)
	base.MemoryCopy(m, au+8, v, cm)
	h6 = *(*int32)(unsafe.Add(a, uint32(h)))
	eT = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eT
	if eT != 0 {
		a3 = au
		goto p
	}
	Fn245(m, ch)
	a = m.M
	a3 = au
	goto p
bN:
	fc = 2
	P = cu + fa<<(uint(fc)%32) + at<<(uint(fc)%32)
	goto b
bT:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn34(m, 4, 272)
	a = m.M
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(co))) = a5
	e9 = a5
	goto bM
bL:
	a4 = Fn1864(m, 272)
	a = m.M
	if a4 == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(a4))) = 4294967297
	e7 = 8
	base.MemoryCopy(m, a4+e7, i+e7, int32(264))
	ih = *(*int32)(unsafe.Add(a, uint32(i)))
	e8 = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ih + e8
	ii = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ii + e8
	a5 = a4
	goto q
bK:
	aw = Fn1864(m, 272)
	a = m.M
	if aw == 0 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967297
	ax = *(*int32)(unsafe.Add(a, uint32(i)+264))
	*(*int32)(unsafe.Add(a, uint32(w)+524)) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+520)) = ax
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if uint32(e0) <= uint32(ax) {
		goto bV
	}
	e1 = ax << 2
	e2 = ax
	cp = w + 264 + e1
	cq = e1 + i + 8
bW:
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr&7 != 0 {
		goto bX
	}
	e3 = cr + -8
	ie = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = ie + 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 == 0 {
		goto J
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr
	e5 = 4
	cs = e2 + 1
	*(*int32)(unsafe.Add(a, uint32(w)+524)) = cs
	if e0 != cs {
		e2 = cs
		cp = cp + e5
		cq = cq + e5
		goto bW
	}
bV:
	ct = 264
	base.MemoryCopy(m, w, w+ct, ct)
	base.MemoryCopy(m, aw+8, w, ct)
	ig = *(*int32)(unsafe.Add(a, uint32(i)))
	e6 = ig + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		a5 = aw
		goto q
	}
	Fn245(m, co)
	a = m.M
	a5 = aw
	goto q
ak:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = 6
	fB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cC = Fn1864(m, aA)
	a = m.M
	if cC != 0 {
		goto bZ
	}
	Fn27(m, 1, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn27(m, fx, fw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fv = Fn1864(m, Z)
	a = m.M
	if fv != 0 {
		fy = Z
		fz = fv
		goto aq
	}
	fw = Z
	fx = 1
	goto K
an:
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fn == 0 {
		goto ap
	}
	fo = 0
	U = fn
	ay = fo
	fp = fl
	a6 = fo
b0:
	a7 = fp + 1
	if -1 < base.I32_extend8_s(U) {
		goto b1
	}
	if U&255 != 128 {
		goto b2
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	az = ay + fq
	a8 = a7 + fq + 2
	a9 = a6
L:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ft != 0 {
		U = ft
		ay = az
		fp = a8
		a6 = a9
		goto b0
	}
	if a9&base.B2i32(uint32(az) < 16) != 0 {
		Z = 0
		goto y
	}
	fu = 0
	cB = az << 1
	if cB < fu {
		fw = cB
		fx = fu
		goto K
	}
	Z = cB
	goto y
b1:
	fs = U & 255
	az = ay + fs
	a8 = a7 + fs
	a9 = a6
	goto L
b2:
	fr = base.I32_rotr(U&3, int32(8))
	cA = 2
	az = ay
	a8 = a7 + int32(uint32(fr<<5&1073741824|fr<<7)>>29) + int32(uint32(U)>>1)&cA + int32(uint32(U)>>(uint(cA)%32))&cA
	a9 = base.B2i32(ay == 0) | a6
	goto L
ar:
	iq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(fk)+8)) = iq
	iR = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(fk))) = iR
	m.G0 = x + 16
	goto bY
b3:
	if ir != 0 {
		Fn1868(m, fB)
		a = m.M
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch is {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	p = b + 24 | 4
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	it = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = it + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		goto b6
	}
	Fn245(m, p)
	a = m.M
b6:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = iu + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	if fH != 0 {
		goto b7
	}
	Fn245(m, p+4)
	a = m.M
b7:
	fI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = iv + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fJ != 0 {
		goto b8
	}
	Fn338(m, p+8)
	a = m.M
b8:
	fK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = iw + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	if fL != 0 {
		goto b9
	}
	Fn245(m, p+12)
	a = m.M
b9:
	fM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = ix + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	if fN != 0 {
		goto c
	}
	Fn245(m, p+16)
	a = m.M
c:
	cJ = y
	f1 = aa
ca:
	f2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if f2&7 != 0 {
		goto M
	}
	cK = f2 + -8
	iD = *(*int32)(unsafe.Add(a, uint32(cK)))
	f3 = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	if f3 != 0 {
		goto M
	}
	Fn244(m, b+64)
	a = m.M
M:
	f4 = f1 + -1
	if f4 != 0 {
		cJ = cJ + 4
		f1 = f4
		goto ca
	}
	f5 = 1
	if cP == 0 {
		cL = f5
		cM = k
		goto x
	}
	f6 = f5
	f7 = k
	goto am
cb:
	fC = 0
	if Q < fC {
		fD = fC
		goto N
	}
	if Q != 0 {
		goto cc
	}
	cD = 1
O:
	k = Fn1864(m, 36)
	a = m.M
	if k == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	goto b3
bZ:
	base.MemoryCopy(m, cC, int32(1091556), aA)
	goto cb
ce:
	if Q == 0 {
		cD = ba
		goto O
	}
	base.MemoryCopy(m, ba, fB, Q)
	cD = ba
	goto O
N:
	Fn27(m, fD, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	ba = Fn1864(m, Q)
	a = m.M
	if ba != 0 {
		goto ce
	}
	fD = 1
	goto N
cd:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = iz + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	if fU != 0 {
		goto c
	}
	iA = m.G0
	bb = iA - 16
	m.G0 = bb
	V = *(*int32)(unsafe.Add(a, uint32(b+24|4)))
	fV = *(*int32)(unsafe.Add(a, uint32(V)+268))
	cG = *(*int32)(unsafe.Add(a, uint32(V)+264))
	if fV == cG {
		goto cf
	}
	cH = V + cG<<2 + 8
	fW = fV - cG
cg:
	fX = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fX&7 != 0 {
		goto P
	}
	cI = fX + -8
	iB = *(*int32)(unsafe.Add(a, uint32(cI)))
	fY = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fY
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cI
	if fY != 0 {
		goto P
	}
	Fn244(m, bb+12)
	a = m.M
P:
	fZ = fW + -1
	if fZ != 0 {
		cH = cH + 4
		fW = fZ
		goto cg
	}
cf:
	if V == -1 {
		goto Q
	}
	iC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	f0 = iC + -1
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = f0
	if f0 != 0 {
		goto Q
	}
	Fn1867(m, V)
	a = m.M
Q:
	m.G0 = bb + 16
	goto c
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fO == 0 {
		goto c
	}
	cE = b + 36
	fP = fO
ch:
	fQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if fQ&7 != 0 {
		goto R
	}
	cF = fQ + -8
	iy = *(*int32)(unsafe.Add(a, uint32(cF)))
	fR = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	if fR != 0 {
		goto R
	}
	Fn244(m, b+64)
	a = m.M
R:
	fS = fP + -1
	if fS != 0 {
		cE = cE + 4
		fP = fS
		goto ch
	}
	goto c
	goto c
}
func Fn930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cU, b, cV, k, r, cW, p, T, a3, a4, A, cX, a5, cY, s, U int32
	var t, B, u, a6, V, W, cZ, c0, c1, X, C, a7, c2, l, Y, a8 int32
	var Z, a9, c3, ba, aa, ab, c4, c5, c6, c7, c8, ac, D, bb, bc, bd int32
	var c9, be, ad, bf, bg, ae, da, bh, E, bi, db, af, f, v, c, w int32
	var x, y, dc, g, bj, bk, bl, ag, h, bm, ah, bn, ai, bo, aj, dd int32
	var bp, bq, de, df, br, ak, bs, al, bt, am, dg, bu, bv, dh, di, bw int32
	var bx, by, bz, bA, an, bB, ao, dj, bC, bD, bE, F, dk, bF, ap, bG int32
	var bH, aq, dl, bI, bJ, e, ar, G, bK, as, at, bL, dm, bM, bN, au int32
	var dn, bO, bP, bQ, H, I, bR, do, n, av, bS, aw, bT, dp, bU, ax int32
	var ay, dq, dr, ds, dt, du, dv, J, bV, bW, az, bX, aA, bY, aB, bZ int32
	var dw, b0, b1, b2, b3, b4, b5, aC, aD, aE, aF, b6, aG, b7, dx, b8 int32
	var b9, ca, aH, aI, aJ, cb, K, L, d, N, cc, O, P, o, cd, dy int32
	var ce, cf, aK, dz, dA, Q, R, cg, ch, aL, ci, dB, cj, ck, dC, dD int32
	var aM, S, q, cl, aN, cm, aO, dE, cn, co, dF, dG, dH, cp, aP, dI int32
	var cq, dJ, cr, aQ, dK, cs, aR, aS, z, ct, aT, cu, dL, cv, cw, dM int32
	var i, cx, cy, cz, aU, j, cA, aV, cB, aW, cC, aX, dN, cD, cE, dO int32
	var dP, cF, aY, cG, aZ, cH, a0, dQ, cI, cJ, dR, dS, cK, cL, cM, cN int32
	var cO, a1, cP, a2, dT, cQ, cR, cS int32
	var cT int64
	cU = m.G0
	b = cU - 16
	m.G0 = b
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cV == -1 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cW == -1 {
		goto A
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(k) < uint32(p) {
		goto B
	}
	T = p
C:
	if T == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cb = T
D:
	K = cb + -1
	L = a3 + K<<2
	d = r + K<<5
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != cc {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+28)))
	P = *(*int32)(unsafe.Add(a, uint32(d+20)))
	o = O - P
	cd = int32(uint32(o) >> 2)
	dy = base.B2i32(O == P)
	if dy == 0 {
		goto F
	}
	aM = cc
	S = N
	q = 4
G:
	if aM == S {
		goto H
	}
	cl = int32(uint32(aM-S) >> 2)
	aN = S
I:
	cm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cm&7 != 0 {
		goto h
	}
	aO = cm + -8
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	cn = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if cn != 0 {
		goto h
	}
	Fn244(m, b+4)
	a = m.M
h:
	co = cl + -1
	if co != 0 {
		cl = co
		aN = aN + 4
		goto I
	}
H:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dF != 0 {
		dG = *(*int32)(unsafe.Add(a, uint32(d)))
		Fn1868(m, dG)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if O == P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q + 4
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	if cp&7 != 0 {
		goto i
	}
	aP = cp + -8
	dI = *(*int32)(unsafe.Add(a, uint32(aP)))
	cq = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if cq != 0 {
		goto i
	}
	Fn244(m, b+4)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if K == 0 {
		goto g
	}
	cb = K
	goto D
b:
	m.G0 = b + 16
	return
g:
	dM = m.G0
	i = dM - 16
	m.G0 = i
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cx == -1 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cz == 0 {
		goto K
	}
	aU = 0
L:
	j = cy + aU<<5
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cA == aV {
		goto M
	}
	cB = int32(uint32(cA-aV) >> 2)
	aW = aV
N:
	cC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cC&7 != 0 {
		goto j
	}
	aX = cC + -8
	dN = *(*int32)(unsafe.Add(a, uint32(aX)))
	cD = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cD
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aX
	if cD != 0 {
		goto j
	}
	Fn244(m, i+4)
	a = m.M
j:
	cE = cB + -1
	if cE != 0 {
		cB = cE
		aW = aW + 4
		goto N
	}
M:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dO == 0 {
		goto O
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn1867(m, dP)
	a = m.M
O:
	cF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cF == aY {
		goto P
	}
	cG = int32(uint32(cF-aY) >> 2)
	aZ = aY
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cH&7 != 0 {
		goto k
	}
	a0 = cH + -8
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	cI = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cI
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0
	if cI != 0 {
		goto k
	}
	Fn244(m, i+8)
	a = m.M
k:
	cJ = cG + -1
	if cJ != 0 {
		cG = cJ
		aZ = aZ + 4
		goto Q
	}
P:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dR == 0 {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn1867(m, dS)
	a = m.M
R:
	cK = aU + 1
	if cK != cz {
		aU = cK
		goto L
	}
K:
	if cx == 0 {
		goto S
	}
	Fn1867(m, cy)
	a = m.M
S:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cL == -1 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cN == 0 {
		goto T
	}
	cO = cN
	a1 = cM
U:
	cP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cP&7 != 0 {
		goto l
	}
	a2 = cP + -8
	dT = *(*int32)(unsafe.Add(a, uint32(a2)))
	cQ = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a2
	if cQ != 0 {
		goto l
	}
	Fn244(m, i+12)
	a = m.M
l:
	cR = cO + -1
	if cR != 0 {
		cO = cR
		a1 = a1 + 4
		goto U
	}
T:
	if cL == 0 {
		goto d
	}
	Fn1867(m, cM)
	a = m.M
d:
	m.G0 = i + 16
	cS = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS
	goto b
V:
	Fn34(m, 4, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	aR = p << 2
	aS = Fn1865(m, aR)
	a = m.M
	if aS == 0 {
		goto V
	}
	z = 0
	ct = p
W:
	if aR == z {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(a3+z)))
	if aT&7 != 0 {
		goto Y
	}
	cu = aT + -8
	dL = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = dL + 1
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	if cv == 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(aS+z))) = aT
	cw = ct + -1
	if cw != 0 {
		z = z + 4
		ct = cw
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto b
m:
	Fn34(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn34(m, 4, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if k != 0 {
		goto ab
	}
	a4 = 0
	af = k
	f = 4
	v = a4
	c = a4
n:
	if af != 0 {
		goto ac
	}
	w = f
	x = v
	y = c
c:
	dc = m.G0
	g = dc - 16
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == -1 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		goto ad
	}
	ag = 0
ae:
	h = bk + ag<<5
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bm == ah {
		goto af
	}
	bn = int32(uint32(bm-ah) >> 2)
	ai = ah
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bo&7 != 0 {
		goto o
	}
	aj = bo + -8
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	bp = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	if bp != 0 {
		goto o
	}
	Fn244(m, g+4)
	a = m.M
o:
	bq = bn + -1
	if bq != 0 {
		bn = bq
		ai = ai + 4
		goto ag
	}
af:
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if de == 0 {
		goto ah
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1867(m, df)
	a = m.M
ah:
	br = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if br == ak {
		goto ai
	}
	bs = int32(uint32(br-ak) >> 2)
	al = ak
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if bt&7 != 0 {
		goto p
	}
	am = bt + -8
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	bu = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	if bu != 0 {
		goto p
	}
	Fn244(m, g+8)
	a = m.M
p:
	bv = bs + -1
	if bv != 0 {
		bs = bv
		al = al + 4
		goto aj
	}
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if dh == 0 {
		goto ak
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, di)
	a = m.M
ak:
	bw = ag + 1
	if bw != bl {
		ag = bw
		goto ae
	}
ad:
	if bj == 0 {
		goto al
	}
	Fn1867(m, bk)
	a = m.M
al:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bx == -1 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bz == 0 {
		goto am
	}
	bA = bz
	an = by
an:
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if bB&7 != 0 {
		goto q
	}
	ao = bB + -8
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bC = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	if bC != 0 {
		goto q
	}
	Fn244(m, g+12)
	a = m.M
q:
	bD = bA + -1
	if bD != 0 {
		bA = bD
		an = an + 4
		goto an
	}
am:
	if bx == 0 {
		goto f
	}
	Fn1867(m, by)
	a = m.M
f:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	aH = w
	aI = x
	aJ = y
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
B:
	T = k
	goto C
ac:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bE == -1 {
		goto ao
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c) <= uint32(F) {
		goto ap
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = F
	ar = dk
aq:
	if e == 0 {
		goto ar
	}
	G = ar
	bK = e
	as = f
as:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at&7 != 0 {
		goto at
	}
	bL = at + -8
	dm = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dm + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM == 0 {
		goto a
	}
at:
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if bN&7 != 0 {
		goto s
	}
	au = bN + -8
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	bO = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if bO != 0 {
		goto s
	}
	Fn244(m, b+4)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	bP = 4
	bQ = bK + -1
	if bQ != 0 {
		G = G + bP
		bK = bQ
		as = as + bP
		goto as
	}
ar:
	H = c - e
	if uint32(H) <= uint32(bE-e) {
		J = e
		bV = ar
		goto t
	}
	I = l1 + 12
	bR = 4
	do = m.G0
	n = do - 16
	m.G0 = n
	av = H + e
	if uint32(H) <= uint32(av) {
		goto au
	}
	bS = 0
	Fn27(m, bS, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if A == cX {
		w = 0
		x = -1
		y = A
		goto c
	}
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A + a5
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	s = Fn1865(m, 16)
	a = m.M
	if s == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if k == U {
		af = k
		f = s
		v = a5
		c = U
		goto n
	}
	t = r + 36
	B = s
	u = 1
	a6 = k<<5 + -32
	V = 4
av:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	cZ = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if W == cZ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 4
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != c1 {
		ac = B
		goto u
	}
	X = 4
	C = b + X
	a7 = 1
	c2 = m.G0
	l = c2 - 16
	m.G0 = l
	Y = a7 + u
	if uint32(a7) <= uint32(Y) {
		goto ax
	}
	a8 = 0
	Fn27(m, a8, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = db
	f = bc
	v = bd
	c = D
	goto n
aw:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = be
	bf = u
az:
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bg&7 != 0 {
		goto v
	}
	ae = bg + -8
	da = *(*int32)(unsafe.Add(a, uint32(ae)))
	bh = da + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if bh != 0 {
		goto v
	}
	Fn244(m, b+4)
	a = m.M
v:
	E = bf + -1
	if E != 0 {
		ad = ad + 4
		bf = E
		goto az
	}
	bi = -1
	if c9 != 0 {
		goto aA
	}
	w = B
	x = bi
	y = E
	goto c
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bd != -1 {
		goto ay
	}
	w = bc
	x = -1
	y = D
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(ac+V))) = c0
	D = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	bb = a6 + -32
	if bb != 0 {
		t = t + 32
		B = ac
		u = D
		a6 = bb
		V = V + 4
		goto av
	}
	goto aB
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = c8
	goto u
ax:
	Z = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = a9 << 1
	if uint32(Y) < uint32(ba) {
		goto aD
	}
	aa = Y
aE:
	if uint32(aa) < uint32(Z) {
		goto aF
	}
	ab = aa
aG:
	Fn433(m, l+Z, a9, c3, ab, X, X)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c4 != 1 {
		goto aH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, c5, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aa = ba
	goto aE
aF:
	ab = Z
	goto aG
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c7
	m.G0 = l + 16
	goto aC
aA:
	Fn1868(m, be)
	a = m.M
	w = B
	x = bi
	y = E
	goto c
ao:
	if c != 0 {
		goto aI
	}
	cT = 4
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = cT | base.I64_extend_i32_u(c)<<32
	aH = f
	aI = v
	aJ = c
	goto r
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F == c {
		goto aK
	}
	ap = bF + c<<2
	bG = F
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bH&7 != 0 {
		goto w
	}
	aq = bH + -8
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	bI = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if bI != 0 {
		goto w
	}
	Fn244(m, b+4)
	a = m.M
w:
	bJ = bG + -1
	if c != bJ {
		ap = ap + 4
		bG = bJ
		goto aL
	}
aK:
	e = c
	ar = bF
	goto aq
t:
	if c == e {
		b4 = J
		goto aM
	}
	bW = 2
	az = f + e<<(uint(bW)%32)
	bX = J
	aA = bV + J<<(uint(bW)%32)
	bY = H
aN:
	aB = *(*int32)(unsafe.Add(a, uint32(az)))
	if aB&7 != 0 {
		goto aO
	}
	bZ = aB + -8
	dw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = dw + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 == 0 {
		goto a
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	b1 = 4
	b2 = bX + 1
	b3 = bY + -1
	if b3 != 0 {
		az = az + b1
		bX = b2
		aA = aA + b1
		bY = b3
		goto aN
	}
	b4 = b2
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b4
	aH = f
	aI = v
	aJ = c
	goto r
aP:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = dv
	bV = du
	goto t
au:
	aw = 4
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	dp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bU = bT << 1
	if uint32(av) < uint32(bU) {
		goto aQ
	}
	ax = av
aR:
	if uint32(ax) < uint32(aw) {
		goto aS
	}
	ay = ax
aT:
	Fn433(m, n+aw, bT, dp, ay, bR, bR)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dq != 1 {
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, dr, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ax = bU
	goto aR
aS:
	ay = aw
	goto aT
aU:
	dt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dt
	m.G0 = n + 16
	goto aP
aI:
	b5 = c << 2
	aC = Fn1865(m, b5)
	a = m.M
	if aC == 0 {
		goto Z
	}
	aD = c << 2
	aE = f
	aF = aC
	b6 = c
aV:
	if aD == 0 {
		goto aW
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aG&7 != 0 {
		goto aX
	}
	b7 = aG + -8
	dx = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = dx + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 == 0 {
		goto a
	}
aX:
	b9 = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	ca = b6 + -1
	if ca != 0 {
		aD = aD + -4
		aE = aE + b9
		aF = aF + b9
		b6 = ca
		goto aV
	}
aW:
	cT = base.I64_extend_i32_u(aC)
	goto aJ
J:
	Fn80(m, 1070412, 43, 1097804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if cr&7 != 0 {
		goto e
	}
	aQ = cr + -8
	dK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if cs != 0 {
		goto e
	}
	Fn244(m, b+4)
	a = m.M
	goto e
F:
	if 3 < uint32(o) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		cf = 28
		goto x
	}
	if uint32(o) <= 4294967228 {
		goto aZ
	}
	aK = 48
y:
	if aK != 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = dz
a0:
	if Q == 0 {
		goto m
	}
	R = 0
	cg = cd
a1:
	ch = P + R
	if ch == O {
		goto a2
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if aL&7 != 0 {
		goto a3
	}
	ci = aL + -8
	dB = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = dB + 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj == 0 {
		goto a
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = aL
	ck = cg + -1
	if ck != 0 {
		R = R + 4
		cg = ck
		goto a1
	}
a2:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = dC
	S = dD
	q = Q
	goto G
aY:
	dA = Fn1865(m, o)
	a = m.M
	Q = dA
	goto a0
x:
	aK = cf
	goto y
a4:
	if ce != 0 {
		goto a5
	}
	aK = 48
	goto y
aZ:
	ce = Fn1873(m, 16, o)
	a = m.M
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ce
	cf = 0
	goto x
}
func Fn1064(m *base.Module, l0 int32) {
	a := m.M
	var C, aS, b, r, D, aT, aU, aV, aW, aX, E, F, G, s, H, aY int32
	var I, J, K, t, L, aZ, d, e, N, g, c, O, i, P, Q, R int32
	var S, T, U, V, W, X, Y, u, Z, aa, a0, a1, a2, a3, a4, a5 int32
	var a6, ab, ac, v, j, w, x, a7, h, ad, k, ae, af, a8, l, n int32
	var f, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, a9, ba, bb, bc, bd, be, bf, aw, ax, y, o, ay, az, aA, z int32
	var aB, aC, bg, A, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, B, aN int32
	var aO, bh, bi, bj, bk, bl, bm, bn, aP, aQ, p, q, aR int32
	C = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r < C {
		goto f
	}
	D = 3
g:
	switch D {
	case 0, 1:
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn1868(m, aU)
		a = m.M
	}
a:
	m.G0 = b + 48
	return
b:
	q = p
o:
	aR = *(*int32)(unsafe.Add(a, uint32(q)+352))
	if aR == 0 {
		goto p
	}
	Fn1868(m, q)
	a = m.M
	q = aR
	goto o
c:
	if e == 0 {
		goto a
	}
	if d != 0 {
		goto q
	}
	p = e
	goto b
n:
	aA = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == aA {
		A = C
		aD = aA
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 1
	aD = bg
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	Fn1090(m, b+12)
	a = m.M
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == 0 {
		goto c
	}
	g = e
	c = d
	O = N
	i = 0
s:
	if i == 0 {
		goto t
	}
	j = i
	w = c
	x = g
u:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+358)))
	if uint32(a7) <= uint32(w) {
		goto v
	}
	l = j
	n = w
	f = x
w:
	if f != 0 {
		goto x
	}
	y = n + 1
	o = l
d:
	ay = l + n<<4
	Fn1064(m, ay)
	a = m.M
	Fn1064(m, ay+176)
	a = m.M
	az = O + -1
	if az != 0 {
		g = 0
		c = y
		O = az
		i = o
		goto s
	}
	p = o
	goto b
l:
	Fn1099(m, l0+4)
	a = m.M
	goto a
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		goto y
	}
	K = J
	t = I
z:
	Fn1064(m, t)
	a = m.M
	L = K + -1
	if L != 0 {
		K = L
		t = t + 16
		goto z
	}
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aZ == 0 {
		goto a
	}
	Fn1868(m, I)
	a = m.M
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto A
	}
	G = F
	s = E
B:
	Fn1064(m, s)
	a = m.M
	H = G + -1
	if H != 0 {
		G = H
		s = s + 16
		goto B
	}
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aY == 0 {
		goto a
	}
	Fn1868(m, E)
	a = m.M
	goto a
i:
	if r == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1868(m, aX)
	a = m.M
	goto a
h:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aV == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1868(m, aW)
	a = m.M
	goto a
f:
	D = r ^ -2147483648
	goto g
t:
	P = 0
	if c == P {
		v = g
		goto e
	}
	Q = c & 7
	if Q == 0 {
		Y = c
		u = g
		goto C
	}
	R = Q
	S = c
	T = g
D:
	U = -1
	V = S + U
	W = *(*int32)(unsafe.Add(a, uint32(T)+360))
	X = R + U
	if X != 0 {
		R = X
		S = V
		T = W
		goto D
	}
	Y = V
	u = W
C:
	if uint32(c) < 8 {
		v = u
		goto e
	}
	Z = Y
	aa = u
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+360))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+360))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+360))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+360))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+360))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+360))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+360))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+360))
	ac = Z + -8
	if ac != 0 {
		Z = ac
		aa = ab
		goto E
	}
	v = ab
e:
	j = v
	w = P
	x = 0
	goto u
v:
	h = j
	ad = x
F:
	k = *(*int32)(unsafe.Add(a, uint32(h)+352))
	if k == 0 {
		goto G
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(h)+356)))
	Fn1868(m, h)
	a = m.M
	af = ad + 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+358)))
	if uint32(ae) < uint32(a8) {
		l = k
		n = ae
		f = af
		goto w
	}
	h = k
	ad = af
	goto F
G:
	Fn1868(m, h)
	a = m.M
	Fn80(m, 1070412, 43, 1100832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = l + n<<2 + 364
	ah = f & 7
	if ah != 0 {
		goto H
	}
	aq = f
	ar = ag
	as = i
I:
	at = 0
	if uint32(f) < 8 {
		y = at
		o = as
		goto d
	}
	au = aq
	av = ar
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+360))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+360))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+360))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+360))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+360))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+360))
	aw = *(*int32)(unsafe.Add(a, uint32(bf)+360))
	ax = au + -8
	if ax != 0 {
		au = ax
		av = aw + 360
		goto J
	}
	y = at
	o = aw
	goto d
H:
	ai = f
	aj = ag
	ak = ah
K:
	al = -1
	am = ai + al
	an = *(*int32)(unsafe.Add(a, uint32(aj)))
	ao = an + 360
	ap = ak + al
	if ap != 0 {
		ai = am
		aj = ao
		ak = ap
		goto K
	}
	aq = am
	ar = ao
	as = an
	goto I
q:
	aE = d & 7
	if aE != 0 {
		goto L
	}
	aM = d
	B = e
M:
	if uint32(d) < 8 {
		p = B
		goto b
	}
	aN = aM
	aO = B
N:
	bh = *(*int32)(unsafe.Add(a, uint32(aO)+360))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+360))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+360))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+360))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+360))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+360))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+360))
	aP = *(*int32)(unsafe.Add(a, uint32(bn)+360))
	aQ = aN + -8
	if aQ != 0 {
		aN = aQ
		aO = aP
		goto N
	}
	p = aP
	goto b
L:
	aF = aE
	aG = d
	aH = e
O:
	aI = -1
	aJ = aG + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aH)+360))
	aL = aF + aI
	if aL != 0 {
		aF = aL
		aG = aJ
		aH = aK
		goto O
	}
	aM = aJ
	B = aK
	goto M
p:
	Fn1868(m, q)
	a = m.M
	goto a
	goto a
}
func Fn1088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d8, k, T, U, V, W, X, Y, E, Z, aa, ab, d9, ac, F, ad int32
	var ae, af, ag, ah, ai, aj, b, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, G, aK, t, c, aL, ea, aM, aN, aO, aP, aQ, aR, eb, ec, aS int32
	var ed, ee, ef, eg, eh, l, aT, aU, aV, u, aW, aX, ei, aY, ej, aZ int32
	var a0, a1, v, a2, a3, ek, a4, el, a5, a6, a7, a8, a9, ba, H, bb int32
	var bc, bd, em, be, I, bf, bg, bh, bi, bj, bk, bl, d, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, J, bM, w, e, bN, en, bO, bP, bQ int32
	var bR, bS, bT, eo, ep, bU, eq, er, es, bV, et, bW, bX, eu, bY, K int32
	var p, bZ, b0, f, b1, b2, b3, L, b4, ev, ew, ex, ey, ez, eA, eB int32
	var eC, N, b5, b6, b7, b8, eD, eE, b9, O, ca, cb, cc, eF, cd, P int32
	var ce, cf, cg, ch, ci, cj, ck, g, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, x, h, cN, eG, cO, cP, cQ, cR, cS, cT, cU, Q int32
	var cV, cW, cX, eH, cY, R, cZ, c0, c1, c2, c3, c4, c5, i, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, y, j, dy, eI, dz, dA int32
	var dB, dC, dD, dE, dF, eJ, eK, n, dG, dH, dI, z, dJ, dK, eL, dL int32
	var eM, dM, dN, dO, A, dP, dQ, eN, dR, eO, eP, q, dS, eQ, r, dT int32
	var eR, s, dU, S, dV, B, o, dW, dX, dY, C, dZ, d0, eS, d1, eT int32
	var d2, d3, d4, D, d5, d6, eU, d7, eV int32
	d8 = m.G0
	k = d8 - 16
	m.G0 = k
	switch l0 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = T + -1
	if T != 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = U | V
	if V&U != 0 {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+160)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+160)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(W)
	if W == X {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if Y == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	Z = 12
	aa = Y * Z
	ab = aa + -12
	d9 = base.I32_div_u_s(ab, Z)
	ac = (d9 + 1) & 7
	if ac == 0 {
		aj = E
		goto q
	}
	F = E
	ad = ac * 12
r:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af != 0 {
		goto s
	}
	ag = 2
t:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ag
	ah = F + 12
	ai = ad + -12
	if ai != 0 {
		F = ah
		ad = ai
		goto r
	}
	aj = ah
q:
	if uint32(ab) < 84 {
		goto g
	}
	b = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if al != 0 {
		goto v
	}
	am = 2
w:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if ao != 0 {
		goto x
	}
	ap = 2
y:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if ar != 0 {
		goto z
	}
	as = 2
A:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b+36)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au != 0 {
		goto B
	}
	av = 2
C:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax != 0 {
		goto D
	}
	ay = 2
E:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b+60)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA != 0 {
		goto F
	}
	aB = 2
G:
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+72)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if aD != 0 {
		goto H
	}
	aE = 2
I:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+84)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aG != 0 {
		goto J
	}
	aH = 2
K:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aH
	aI = b + 96
	if aI != E+aa {
		b = aI
		goto u
	}
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+184)) = G
	if aJ == G {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	t = aK
M:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aL != 0 {
		goto N
	}
	aM = ea
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + -1
	if aN != 1 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + -1
	if aP != 1 {
		goto P
	}
	Fn1648(m, c+8)
	a = m.M
P:
	if c == -1 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ + -1
	if aQ != 1 {
		goto b
	}
	Fn1867(m, c)
	a = m.M
b:
	aR = t + 12
	if aR != aK+aJ*12 {
		t = aR
		goto M
	}
L:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if eb != 0 {
		aS = G
		goto Q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	aS = base.B2i32(ec == 0)
Q:
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+160)) = uint8(ed)
	*(*uint8)(unsafe.Add(a, uint32(l1)+188)) = uint8(aS)
o:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+264)) = uint8(ef)
	if ee == 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if eg != 0 {
		eh = *(*int32)(unsafe.Add(a, uint32(l1)+204))
		Fn1868(m, eh)
		a = m.M
	}
	l = l1 + 132
	aT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aU == 0 {
		goto R
	}
	aV = aU
	u = aT
S:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + -1
	if aX != 1 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn1050(m, ei)
	a = m.M
T:
	aY = aV + -1
	if aY != 0 {
		aV = aY
		u = u + 12
		goto S
	}
R:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if ej == 0 {
		goto U
	}
	Fn1867(m, aT)
	a = m.M
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if a0 == 0 {
		goto V
	}
	a1 = a0
	v = aZ
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + -1
	if a3 != 1 {
		goto X
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn1050(m, ek)
	a = m.M
X:
	a4 = a1 + -1
	if a4 != 0 {
		a1 = a4
		v = v + 12
		goto W
	}
V:
	el = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if el == 0 {
		goto Y
	}
	Fn1867(m, aZ)
	a = m.M
Y:
	B = 164
c:
	o = l1 + B
	dW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dX == 0 {
		goto Z
	}
	dY = dX
	C = dW
aa:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + -1
	if d0 != 1 {
		goto ab
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn1050(m, eS)
	a = m.M
ab:
	d1 = dY + -1
	if d1 != 0 {
		dY = d1
		C = C + 12
		goto aa
	}
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(o)))
	if eT == 0 {
		goto ac
	}
	Fn1867(m, dW)
	a = m.M
ac:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d3 == 0 {
		goto ad
	}
	d4 = d3
	D = d2
ae:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + -1
	if d6 != 1 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn1050(m, eU)
	a = m.M
af:
	d7 = d4 + -1
	if d7 != 0 {
		d4 = d7
		D = D + 12
		goto ae
	}
ad:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eV == 0 {
		goto ag
	}
	Fn1867(m, d2)
	a = m.M
ag:
	Fn1868(m, l1)
	a = m.M
a:
	m.G0 = k + 16
	return
h:
	dV = 132
	if S == 0 {
		B = dV
		goto c
	}
	Fn1868(m, S)
	a = m.M
	B = dV
	goto c
ah:
	eR = m.G0
	s = eR - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k + 15
	dU = 1125320
	Fn77(m, 0, s+8, dU, s+12, dU, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eQ = m.G0
	r = eQ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k + 14
	dT = 1125320
	Fn77(m, 0, r+8, dT, r+12, dT, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eP = m.G0
	q = eP - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k + 13
	dS = 1125320
	Fn77(m, 0, q+8, dS, q+12, dS, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b6 + -1
	if b6 != 1 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(b7)
	if b7 == b8 {
		goto ah
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if eD != 0 {
		goto i
	}
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(eE)
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b9 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = 12
	cb = b9 * ca
	cc = cb + -12
	eF = base.I32_div_u_s(cc, ca)
	cd = (eF + 1) & 7
	if cd == 0 {
		ck = O
		goto aj
	}
	P = O
	ce = cd * 12
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if cg != 0 {
		goto al
	}
	ch = 2
am:
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = ch
	ci = P + 12
	cj = ce + -12
	if cj != 0 {
		P = ci
		ce = cj
		goto ak
	}
	ck = ci
aj:
	if uint32(cc) < 84 {
		goto j
	}
	g = ck
an:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if cm != 0 {
		goto ao
	}
	cn = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if cp != 0 {
		goto aq
	}
	cq = 2
ar:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(g+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if cs != 0 {
		goto as
	}
	ct = 2
at:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(g+36)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if cv != 0 {
		goto au
	}
	cw = 2
av:
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g+48)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if cy != 0 {
		goto aw
	}
	cz = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g+60)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	if cB != 0 {
		goto ay
	}
	cC = 2
az:
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g+72)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if cE != 0 {
		goto aA
	}
	cF = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(g+84)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if cH != 0 {
		goto aC
	}
	cI = 2
aD:
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cI
	cJ = g + 96
	if cJ != O+cb {
		g = cJ
		goto an
	}
j:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = cL
	if cK == cL {
		goto aE
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	x = cM
aF:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cN != 0 {
		goto aG
	}
	cO = eG
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cP + -1
	if cP != 1 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR + -1
	if cR != 1 {
		goto aI
	}
	Fn1648(m, h+8)
	a = m.M
aI:
	if h == -1 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cS + -1
	if cS != 1 {
		goto d
	}
	Fn1867(m, h)
	a = m.M
d:
	cT = x + 12
	if cT != cM+cK*12 {
		x = cT
		goto aF
	}
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if cU == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cV = 12
	cW = cU * cV
	cX = cW + -12
	eH = base.I32_div_u_s(cX, cV)
	cY = (eH + 1) & 7
	if cY == 0 {
		c5 = Q
		goto aJ
	}
	R = Q
	cZ = cY * 12
aK:
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if c1 != 0 {
		goto aL
	}
	c2 = 2
aM:
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = c2
	c3 = R + 12
	c4 = cZ + -12
	if c4 != 0 {
		R = c3
		cZ = c4
		goto aK
	}
	c5 = c3
aJ:
	if uint32(cX) < 84 {
		goto k
	}
	i = c5
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if c7 != 0 {
		goto aO
	}
	c8 = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	if da != 0 {
		goto aQ
	}
	db = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i+24)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if dd != 0 {
		goto aS
	}
	de = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i+36)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if dg != 0 {
		goto aU
	}
	dh = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i+48)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if dj != 0 {
		goto aW
	}
	dk = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(di)+12)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i+60)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if dm != 0 {
		goto aY
	}
	dn = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i+72)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if dp != 0 {
		goto a0
	}
	dq = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i+84)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if ds != 0 {
		goto a2
	}
	dt = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = dt
	du = i + 96
	if du != Q+cW {
		i = du
		goto aN
	}
k:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = dw
	if dv == dw {
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	y = dx
a4:
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dy != 0 {
		goto a5
	}
	dz = eI
a6:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = dA + -1
	if dA != 1 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC + -1
	if dC != 1 {
		goto a7
	}
	Fn1648(m, j+8)
	a = m.M
a7:
	if j == -1 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dD + -1
	if dD != 1 {
		goto e
	}
	Fn1867(m, j)
	a = m.M
e:
	dE = y + 12
	if dE != dx+dv*12 {
		y = dE
		goto a4
	}
i:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dF)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eK)
	if eJ == dF {
		goto a
	}
	n = l1 + 4
	dG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dH == 0 {
		goto a8
	}
	dI = dH
	z = dG
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK + -1
	if dK != 1 {
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn1050(m, eL)
	a = m.M
ba:
	dL = dI + -1
	if dL != 0 {
		dI = dL
		z = z + 12
		goto a9
	}
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(n)))
	if eM == 0 {
		goto bb
	}
	Fn1867(m, dG)
	a = m.M
bb:
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dN == 0 {
		goto bc
	}
	dO = dN
	A = dM
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ + -1
	if dQ != 1 {
		goto be
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn1050(m, eN)
	a = m.M
be:
	dR = dO + -1
	if dR != 0 {
		dO = dR
		A = A + 12
		goto bd
	}
bc:
	eO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if eO == 0 {
		goto bf
	}
	Fn1867(m, dM)
	a = m.M
bf:
	B = 28
	goto c
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = a5 + -1
	if a5 != 1 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = a6 | a7
	if a6&a7 != 0 {
		goto bg
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+128)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(a8)
	if a8 == a9 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ba == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bb = 12
	bc = ba * bb
	bd = bc + -12
	em = base.I32_div_u_s(bd, bb)
	be = (em + 1) & 7
	if be == 0 {
		bl = H
		goto bh
	}
	I = H
	bf = be * 12
bi:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if bh != 0 {
		goto bj
	}
	bi = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = bi
	bj = I + 12
	bk = bf + -12
	if bk != 0 {
		I = bj
		bf = bk
		goto bi
	}
	bl = bj
bh:
	if uint32(bd) < 84 {
		goto l
	}
	d = bl
bl:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if bn != 0 {
		goto bm
	}
	bo = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if bq != 0 {
		goto bo
	}
	br = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if bt != 0 {
		goto bq
	}
	bu = 2
br:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw != 0 {
		goto bs
	}
	bx = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if bz != 0 {
		goto bu
	}
	bA = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d+60)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if bC != 0 {
		goto bw
	}
	bD = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d+72)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if bF != 0 {
		goto by
	}
	bG = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d+84)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if bI != 0 {
		goto bA
	}
	bJ = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bJ
	bK = d + 96
	if bK != H+bc {
		d = bK
		goto bl
	}
l:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+152)) = J
	if bL == J {
		goto bC
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	w = bM
bD:
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	en = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bN != 0 {
		goto bE
	}
	bO = en
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bP + -1
	if bP != 1 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR + -1
	if bR != 1 {
		goto bG
	}
	Fn1648(m, e+8)
	a = m.M
bG:
	if e == -1 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bS + -1
	if bS != 1 {
		goto f
	}
	Fn1867(m, e)
	a = m.M
f:
	bT = w + 12
	if bT != bM+bL*12 {
		w = bT
		goto bD
	}
bC:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if eo != 0 {
		bU = J
		goto bH
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	bU = base.B2i32(ep == 0)
bH:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+128)) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(l1)+156)) = uint8(bU)
bg:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+200)) = uint8(es)
	if er == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = -2
	bX = et & bW
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bY = eu & bW
	if bX == bY {
		S = bV
		goto h
	}
	K = bX
	p = bV
bI:
	bZ = 31
	b0 = int32(uint32(K)>>1) & bZ
	if b0 == bZ {
		goto bJ
	}
	f = p + b0*96
	Fn1075(m, f+16)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b2 == 0 {
		goto bK
	}
	b3 = b2
	L = b1
bL:
	Fn1073(m, L)
	a = m.M
	b4 = b3 + -1
	if b4 != 0 {
		b3 = b4
		L = L + 160
		goto bL
	}
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ev == 0 {
		goto bM
	}
	Fn1867(m, b1)
	a = m.M
bM:
	ew = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if ew == 0 {
		goto bN
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn1867(m, ex)
	a = m.M
bN:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ey == 0 {
		goto bO
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f)+56))
	Fn1867(m, ez)
	a = m.M
bO:
	eA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if eA == 0 {
		goto bP
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Fn1867(m, eB)
	a = m.M
bP:
	N = p
bQ:
	b5 = K + 2
	if bY == b5 {
		S = N
		goto h
	}
	K = b5
	p = N
	goto bI
s:
	ag = af
	goto t
v:
	am = al
	goto w
x:
	ap = ao
	goto y
z:
	as = ar
	goto A
B:
	av = au
	goto C
D:
	ay = ax
	goto E
F:
	aB = aA
	goto G
H:
	aE = aD
	goto I
J:
	aH = aG
	goto K
N:
	aM = aL
	goto O
bj:
	bi = bh
	goto bk
bm:
	bo = bn
	goto bn
bo:
	br = bq
	goto bp
bq:
	bu = bt
	goto br
bs:
	bx = bw
	goto bt
bu:
	bA = bz
	goto bv
bw:
	bD = bC
	goto bx
by:
	bG = bF
	goto bz
bA:
	bJ = bI
	goto bB
bE:
	bO = bN
	goto bF
bJ:
	eC = *(*int32)(unsafe.Add(a, uint32(p)+2976))
	Fn1868(m, p)
	a = m.M
	N = eC
	goto bQ
al:
	ch = cg
	goto am
ao:
	cn = cm
	goto ap
aq:
	cq = cp
	goto ar
as:
	ct = cs
	goto at
au:
	cw = cv
	goto av
aw:
	cz = cy
	goto ax
ay:
	cC = cB
	goto az
aA:
	cF = cE
	goto aB
aC:
	cI = cH
	goto aD
aG:
	cO = cN
	goto aH
aL:
	c2 = c1
	goto aM
aO:
	c8 = c7
	goto aP
aQ:
	db = da
	goto aR
aS:
	de = dd
	goto aT
aU:
	dh = dg
	goto aV
aW:
	dk = dj
	goto aX
aY:
	dn = dm
	goto aZ
a0:
	dq = dp
	goto a1
a2:
	dt = ds
	goto a3
a5:
	dz = dy
	goto a6
}
func Fn1090(m *base.Module, l0 int32) {
	a := m.M
	var p, z, aH, aI, aJ, aK, aL, A, B, b, q, C, aM, r, D, E int32
	var F, G, H, I, J, K, L, s, N, O, aN, aO, aP, aQ, aR, aS int32
	var aT, P, Q, t, R, S, u, v, e, w, aU, f, T, g, U, V int32
	var aV, h, W, c, i, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, aW, aX, aY, aZ, a0, a1, a2, an, ao, j, k int32
	var ap, aq, a3, a4, ar, as, l, d, x, at, au, av, aw, ax, ay, az int32
	var aA, aB, y, aC, aD, a5, a6, a7, a8, a9, ba, bb, aE, aF, n, o int32
	var aG int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = p
	l = aI
	d = aH
	x = aJ
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if as != 1 {
		goto a
	}
	if x != 0 {
		n = x
		goto b
	}
	if d != 0 {
		goto g
	}
	n = l
b:
	o = n
h:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+176))
	if aG == 0 {
		goto i
	}
	Fn1868(m, o)
	a = m.M
	o = aG
	goto h
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = p
	B = z
	b = aK
	q = aL
	C = p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + -1
	if C&1 == 0 {
		goto k
	}
	if q == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = A
	v = b
	e = q
	w = aM
m:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+314)))
	if uint32(aU) <= uint32(v) {
		goto n
	}
	h = e
	W = e
	c = w
	i = v
o:
	if c != 0 {
		goto p
	}
	j = i + 1
	k = h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aq = h + i*12
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+180))
	if a3 != ap {
		a4 = *(*int32)(unsafe.Add(a, uint32(aq+180)+4))
		Fn1868(m, a4)
		a = m.M
	}
	Fn1064(m, h+i<<4)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ar != 0 {
		A = u
		B = ar
		b = j
		q = k
		C = 1
		goto j
	}
	as = u
	l = 0
	d = j
	x = k
	goto f
c:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	S = 0
	u = R
	v = S
	e = t
	w = S
	goto m
k:
	Fn80(m, 1070412, 43, 1106920)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		t = r
		goto c
	}
	D = b & 7
	if D != 0 {
		goto q
	}
	L = b
	s = r
r:
	if uint32(b) < 8 {
		t = s
		goto c
	}
	N = L
	O = s
s:
	aN = *(*int32)(unsafe.Add(a, uint32(O)+320))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+320))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+320))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+320))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+320))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+320))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+320))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+320))
	Q = N + -8
	if Q != 0 {
		N = Q
		O = P
		goto s
	}
	t = P
	goto c
q:
	E = b
	F = r
	G = D
t:
	H = -1
	I = E + H
	J = *(*int32)(unsafe.Add(a, uint32(F)+320))
	K = G + H
	if K != 0 {
		E = I
		F = J
		G = K
		goto t
	}
	L = I
	s = J
	goto r
n:
	f = e
	T = w
u:
	g = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if g == 0 {
		goto v
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+312)))
	Fn1868(m, f)
	a = m.M
	V = T + 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(g)+314)))
	if uint32(U) < uint32(aV) {
		h = g
		W = g
		c = V
		i = U
		goto o
	}
	f = g
	T = V
	goto u
v:
	Fn1868(m, f)
	a = m.M
	Fn80(m, 1070412, 43, 1100832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = h + i<<2 + 324
	Y = c & 7
	if Y != 0 {
		goto w
	}
	ah = W
	ai = X
	aj = c
x:
	ak = 0
	if uint32(c) < 8 {
		j = ak
		k = ah
		goto d
	}
	al = ai
	am = aj
y:
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+320))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+320))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+320))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+320))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+320))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+320))
	an = *(*int32)(unsafe.Add(a, uint32(a2)+320))
	ao = am + -8
	if ao != 0 {
		al = an + 320
		am = ao
		goto y
	}
	j = ak
	k = an
	goto d
w:
	Z = Y
	aa = X
	ab = c
z:
	ac = -1
	ad = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(aa)))
	af = ae + 320
	ag = Z + ac
	if ag != 0 {
		Z = ag
		aa = af
		ab = ad
		goto z
	}
	ah = ae
	ai = af
	aj = ad
	goto x
a:
	return
g:
	at = d & 7
	if at != 0 {
		goto A
	}
	aB = d
	y = l
B:
	if uint32(d) < 8 {
		n = y
		goto b
	}
	aC = aB
	aD = y
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(aD)+320))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+320))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+320))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+320))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+320))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+320))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+320))
	aE = *(*int32)(unsafe.Add(a, uint32(bb)+320))
	aF = aC + -8
	if aF != 0 {
		aC = aF
		aD = aE
		goto C
	}
	n = aE
	goto b
A:
	au = d
	av = l
	aw = at
D:
	ax = -1
	ay = au + ax
	az = *(*int32)(unsafe.Add(a, uint32(av)+320))
	aA = aw + ax
	if aA != 0 {
		au = ay
		av = az
		aw = aA
		goto D
	}
	aB = ay
	y = az
	goto B
i:
	Fn1868(m, o)
	a = m.M
	goto a
	goto a
}
func Fn1099(m *base.Module, l0 int32) {
	a := m.M
	var c, d, w, b, f, x, h, y, z, A, B, C, D, E, F, G int32
	var H, q, I, J, ax, ay, az, aA, aB, aC, aD, K, L, r, i, s int32
	var t, aE, g, N, j, O, P, aF, k, l, e, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aG, aH, aI, aJ, aK int32
	var aL, aM, ag, ah, u, n, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var v, as, at, aN, aO, aP, aQ, aR, aS, aT, au, av, o, p, aw int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto c
	}
	b = c
	f = d
	x = w
	h = 0
f:
	if h == 0 {
		goto g
	}
	i = h
	s = b
	t = f
h:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+182)))
	if uint32(aE) <= uint32(s) {
		goto i
	}
	k = i
	l = s
	e = t
j:
	if e != 0 {
		goto k
	}
	u = l + 1
	n = k
d:
	Fn1064(m, k+l<<4)
	a = m.M
	ai = x + -1
	if ai != 0 {
		b = u
		f = 0
		x = ai
		h = n
		goto f
	}
	o = n
a:
	p = o
l:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+176))
	if aw == 0 {
		goto m
	}
	Fn1868(m, p)
	a = m.M
	p = aw
	goto l
b:
	return
c:
	if d == 0 {
		goto b
	}
	if c != 0 {
		goto n
	}
	o = d
	goto a
g:
	y = 0
	if b == y {
		r = f
		goto e
	}
	z = b & 7
	if z == 0 {
		H = b
		q = f
		goto o
	}
	A = b
	B = f
	C = z
p:
	D = -1
	E = A + D
	F = *(*int32)(unsafe.Add(a, uint32(B)+184))
	G = C + D
	if G != 0 {
		A = E
		B = F
		C = G
		goto p
	}
	H = E
	q = F
o:
	if uint32(b) < 8 {
		r = q
		goto e
	}
	I = H
	J = q
q:
	ax = *(*int32)(unsafe.Add(a, uint32(J)+184))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+184))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+184))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+184))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+184))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+184))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	L = I + -8
	if L != 0 {
		I = L
		J = K
		goto q
	}
	r = K
e:
	i = r
	s = y
	t = 0
	goto h
i:
	g = i
	N = t
r:
	j = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if j == 0 {
		goto s
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+180)))
	Fn1868(m, g)
	a = m.M
	P = N + 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+182)))
	if uint32(O) < uint32(aF) {
		k = j
		l = O
		e = P
		goto j
	}
	g = j
	N = P
	goto r
s:
	Fn1868(m, g)
	a = m.M
	Fn80(m, 1070412, 43, 1100832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = k + l<<2 + 188
	R = e & 7
	if R != 0 {
		goto t
	}
	aa = Q
	ab = h
	ac = e
u:
	ad = 0
	if uint32(e) < 8 {
		u = ad
		n = ab
		goto d
	}
	ae = aa
	af = ac
v:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+184))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+184))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+184))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+184))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+184))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	ag = *(*int32)(unsafe.Add(a, uint32(aM)+184))
	ah = af + -8
	if ah != 0 {
		ae = ag + 184
		af = ah
		goto v
	}
	u = ad
	n = ag
	goto d
t:
	S = R
	T = Q
	U = e
w:
	V = -1
	W = U + V
	X = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = X + 184
	Z = S + V
	if Z != 0 {
		S = Z
		T = Y
		U = W
		goto w
	}
	aa = Y
	ab = X
	ac = W
	goto u
n:
	aj = c & 7
	if aj != 0 {
		goto x
	}
	ar = c
	v = d
y:
	if uint32(c) < 8 {
		o = v
		goto a
	}
	as = ar
	at = v
z:
	aN = *(*int32)(unsafe.Add(a, uint32(at)+184))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+184))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+184))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+184))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+184))
	au = *(*int32)(unsafe.Add(a, uint32(aT)+184))
	av = as + -8
	if av != 0 {
		as = av
		at = au
		goto z
	}
	o = au
	goto a
x:
	ak = aj
	al = c
	am = d
A:
	an = -1
	ao = al + an
	ap = *(*int32)(unsafe.Add(a, uint32(am)+184))
	aq = ak + an
	if aq != 0 {
		ak = aq
		al = ao
		am = ap
		goto A
	}
	ar = ao
	v = ap
	goto y
m:
	Fn1868(m, p)
	a = m.M
	goto b
	goto b
}
func Fn1224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ez, b, eA, A, eB, N, c, eC, eD, aN, bv, bw, bx, by, ai, bz int32
	var eE, eF, eG, eH, bA, bB, bC, bD, aO, bE, eI, O, bF, bG, l, e int32
	var d, aP, eJ, eK, eL, eM, bH, bI, eN, eO, P, bJ, bK, bL, bM, bN int32
	var bO, eP, eQ, Q, bP, bQ, bR, bS, bT, R, G, eR, p, aQ, aj, bU int32
	var bV, aR, bW, aS, bX, bY, bZ, b0, b1, eS, b2, H, ak, al, aT, b3 int32
	var b4, b5, aU, b6, eT, eU, eV, aV, b7, b8, eW, am, b9, ca, cb, cc int32
	var an, q, cd, aW, ce, cf, cg, ch, ao, ci, eX, eY, eZ, e0, cj, ck int32
	var cl, cm, aX, cn, e1, S, co, cp, aY, e2, ap, aq, aZ, cq, cr, e3 int32
	var ar, T, cs, e4, r, ct, a0, cu, cv, cw, cx, as, cy, e5, e6, e7 int32
	var e8, cz, cA, cB, cC, a1, cD, e9, U, cE, fa, cF, x, fb, s, a2 int32
	var cG, cH, cI, cJ, at, cK, fc, fd, fe, ff, cL, cM, cN, cO, a3, cP int32
	var fg, V, cQ, au, cR, av, aw, cS, fh, W, fi, fj, cT, fk, ax, cU int32
	var cV, cW, ay, X, Y, B, cX, cY, a4, t, a5, cZ, c0, c1, c2, az int32
	var c3, fl, fm, fn, fo, c4, c5, c6, c7, a6, c8, fp, Z, fq, c9, a7 int32
	var da, n, db, a8, dc, dd, de, df, aA, dg, fr, fs, ft, fu, dh, di int32
	var dj, dk, a9, dl, fv, aa, u, ba, dm, dn, do, dp, aB, dq, fw, fx int32
	var fy, fz, dr, ds, dt, du, bb, dv, fA, ab, dw, fB, fC, aC, fD, C int32
	var bc, dx, fE, dy, bd, fF, fG, fH, fI, fJ, I, be, dz, dA, dB, dC int32
	var aD, ac, bf, aE, dD, dE, dF, J, K, dG, dH, dI, aF, dJ, o, bg int32
	var dK, dL, dM, dN, aG, dO, fK, fL, fM, fN, dP, dQ, dR, dS, bh, dT int32
	var fO, ad, v, bi, dU, dV, dW, dX, aH, dY, fP, fQ, fR, fS, dZ, d0 int32
	var d1, d2, bj, d3, fT, ae, d4, aI, d5, d6, bk, bl, bm, bn, bo, d7 int32
	var d8, af, d9, ea, D, fU, aJ, eb, fV, aK, ag, ec, fW, ed, aL, ee int32
	var ef, fX, L, fY, w, bp, eg, eh, ei, ej, aM, ek, fZ, f0, f1, f2 int32
	var el, em, en, eo, bq, ep, f3, ah, eq, z, E, y, F, er, es, br int32
	var bs, bt, et, eu, f, g, h, i, j, k, ev int32
	var ew, f4, f5, f6, f7, bu, f8, f9, ga, gb, ex, gc, ey int64
	_, _ = e4, fW
	ez = m.G0
	b = ez - 80
	m.G0 = b
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eA == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if A == eB {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 32
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if N == -1 {
		goto y
	}
	ew = *(*int64)(unsafe.Add(a, uint32(A)+8))
	c = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = eC + 1
	f4 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f5
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eD == -1 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN < 0 {
		goto M
	}
	bv = 21
N:
	switch bv {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto O
	case 14:
		goto P
	case 17, 19:
		goto Q
	case 20:
		goto R
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto S
	}
	by = bx
	ai = bw
T:
	Fn1061(m, ai)
	a = m.M
	Fn1061(m, ai+16)
	a = m.M
	bz = by + -1
	if bz != 0 {
		by = bz
		ai = ai + 32
		goto T
	}
S:
	if aN == 0 {
		goto c
	}
	O = bw
n:
	Fn1867(m, O)
	a = m.M
c:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1))) = f7
	bF = -2147483648
	bG = 8
	l = int32(uint32(c) >> (uint(bG) % 32))
	bu = int64(uint64(ew) >> 32)
	e = base.I32_wrap_i64(bu)
	d = base.I32_wrap_i64(ew)
	if N < 0 {
		goto U
	}
	aP = 21
V:
	switch aP {
	default:
		f = bF
		g = d
		h = c
		i = l
		j = e
		k = aP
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
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	ev = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i&ev<<8 | h&ev | k<<16
A:
	m.G0 = b + 80
	return
B:
	eu = -1
	if c != 0 {
		goto ar
	}
	f = eu
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
C:
	f = -1
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	et = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs&et<<8 | br&et | bt<<16
	goto A
b:
	er = int32(uint32(y) >> 8)
	es = int32(uint32(y) >> 16)
	if z != -2 {
		f = z
		g = E
		h = y
		i = er
		j = F
		k = es
		goto a
	}
	br = y
	bs = er
	bt = es
	goto z
D:
	z = ca
	E = eq
	y = b9
	F = e
	goto b
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	d9 = 16
	ea = 255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo<<(uint(d9)%32) | (bn&ea<<8 | bm&ea)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	D = b + 40
	fU = m.G0
	aJ = fU - d9
	m.G0 = aJ
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if eb == af {
		L = af
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(D)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ec = int32(uint32(aK-ag) >> 5)
	fW = base.B2i32(aK == ag)
	if aK == ag {
		goto as
	}
	ed = ec
	aL = ag
at:
	Fn1061(m, aL)
	a = m.M
	Fn1061(m, aL+16)
	a = m.M
	ee = ed + -1
	if ee != 0 {
		ed = ee
		aL = aL + 32
		goto at
	}
as:
	if fV == 0 {
		goto au
	}
	Fn1867(m, eb)
	a = m.M
au:
	if aK == ag {
		L = af
		goto F
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)+32))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ef
	fX = Fn1184(m, ef+ec, aJ+12, 1106512)
	a = m.M
	L = fX
F:
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	if fY == -1 {
		goto av
	}
	Fn1061(m, D)
	a = m.M
av:
	m.G0 = aJ + 16
	if L == 0 {
		goto aw
	}
	w = b + 24
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if bp < 0 {
		goto ax
	}
	eg = 21
ay:
	switch eg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
	case 12:
		goto az
	case 14:
		goto aA
	case 17, 19:
		goto aB
	case 20:
		goto aC
	default:
	}
	eh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ei == 0 {
		goto aD
	}
	ej = ei
	aM = eh
aE:
	Fn1061(m, aM)
	a = m.M
	Fn1061(m, aM+16)
	a = m.M
	ek = ej + -1
	if ek != 0 {
		ej = ek
		aM = aM + 32
		goto aE
	}
aD:
	if bp == 0 {
		goto e
	}
	ah = eh
o:
	Fn1867(m, ah)
	a = m.M
e:
	br = L
	bs = int32(uint32(L) >> 8)
	bt = int32(uint32(L) >> 16)
	goto z
G:
	d6 = 0
	bk = av
	bl = d6
	bm = aI
	bn = int32(uint32(aI) >> 8)
	bo = int32(uint32(aI) >> 16)
	d7 = d6
	d8 = d5
	goto E
H:
	if au == aF {
		goto aF
	}
	dJ = int32(uint32(au-aF) >> 5)
	o = aF
aG:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg < 0 {
		goto aH
	}
	dK = 21
aI:
	switch dK {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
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
	dL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dM == 0 {
		goto aN
	}
	dN = dM
	aG = dL
aO:
	Fn1061(m, aG)
	a = m.M
	Fn1061(m, aG+16)
	a = m.M
	dO = dN + -1
	if dO != 0 {
		dN = dO
		aG = aG + 32
		goto aO
	}
aN:
	if bg == 0 {
		goto f
	}
	ad = dL
p:
	Fn1867(m, ad)
	a = m.M
f:
	v = o + 16
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if bi < 0 {
		goto aP
	}
	dU = 21
aQ:
	switch dU {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto aR
	case 14:
		goto aS
	case 17, 19:
		goto aT
	case 20:
		goto aU
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dW == 0 {
		goto aV
	}
	dX = dW
	aH = dV
aW:
	Fn1061(m, aH)
	a = m.M
	Fn1061(m, aH+16)
	a = m.M
	dY = dX + -1
	if dY != 0 {
		dX = dY
		aH = aH + 32
		goto aW
	}
aV:
	if bi == 0 {
		goto g
	}
	ae = dV
q:
	Fn1867(m, ae)
	a = m.M
g:
	d4 = dJ + -1
	if d4 != 0 {
		dJ = d4
		o = o + 32
		goto aG
	}
aF:
	if N != 0 {
		Fn1868(m, c)
		a = m.M
	}
	br = dG
	bs = dH
	bt = dI
	goto z
aX:
	Fn34(m, 8, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = J
	g = d
	h = c
	i = l
	j = e
	k = K
	goto a
I:
	J = -2147483635
	K = int32(uint32(c) >> 16)
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto A
R:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bC == 0 {
		goto a0
	}
	bD = bC
	aO = bB
a1:
	Fn1061(m, aO)
	a = m.M
	bE = bD + -1
	if bE != 0 {
		bD = bE
		aO = aO + 16
		goto a1
	}
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eI == 0 {
		goto c
	}
	O = bB
	goto n
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, bA)
	a = m.M
	O = bA
	goto n
P:
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eG == 0 {
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = eH
	goto n
O:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eE == 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = eF
	goto n
M:
	bv = aN ^ -2147483648
	goto N
aq:
	cQ = d << 5
	au = c + cQ
	cR = 32768
	if uint32(d) < uint32(cR) {
		goto a2
	}
	av = cR
a3:
	if d != 0 {
		goto a4
	}
	aI = bG
	d5 = c
	goto G
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + e<<(uint(bT)%32)
	R = b + 24
	G = b + 40
	eR = m.G0
	p = eR - 16
	m.G0 = p
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bU = int32(uint32(aQ-aj) >> (uint(bT) % 32))
	bV = 65536
	if uint32(bU) < uint32(bV) {
		goto a5
	}
	aR = bV
a6:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if bW != 0 {
		goto a7
	}
	aS = 0
a8:
	if aS != 0 {
		goto a9
	}
	bZ = 0
	b0 = 8
ba:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bZ
	if bW == b1 {
		goto r
	}
	if aj == aQ {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b2 = 0
	H = b2
	ak = b2
bb:
	al = aj + ak
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = al + 16
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if aT == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = eS + 1 + H
	b3 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if aT != -2 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if H == 0 {
		goto bd
	}
	b5 = H
	aU = b4
be:
	Fn1061(m, aU)
	a = m.M
	b6 = b5 + -1
	if b6 != 0 {
		b5 = b6
		aU = aU + 16
		goto be
	}
bd:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eT == 0 {
		goto J
	}
	Fn1867(m, b4)
	a = m.M
J:
	m.G0 = p + 16
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if am != -1 {
		goto bf
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = -2
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == 0 {
		eq = d
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cc == an {
		aY = an
		goto bg
	}
	q = an
	cd = int32(uint32(cc-an) >> 4)
bh:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if aW < 0 {
		goto bi
	}
	ce = 21
bj:
	switch ce {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto bk
	case 14:
		goto bl
	case 17, 19:
		goto bm
	case 20:
		goto bn
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cg == 0 {
		goto bo
	}
	ch = cg
	ao = cf
bp:
	Fn1061(m, ao)
	a = m.M
	Fn1061(m, ao+16)
	a = m.M
	ci = ch + -1
	if ci != 0 {
		ch = ci
		ao = ao + 32
		goto bp
	}
bo:
	if aW == 0 {
		goto h
	}
	S = cf
s:
	Fn1867(m, S)
	a = m.M
h:
	co = q + 16
	cp = cd + -1
	if cp != 0 {
		q = co
		cd = cp
		goto bh
	}
	aY = co
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e2 == 0 {
		eq = aY
		goto D
	}
	Fn1868(m, cb)
	a = m.M
	z = ca
	E = aY
	y = b9
	F = e
	goto b
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO != -1 {
		goto bq
	}
	bP = -2
	bQ = d
	bR = bN
	bS = e
br:
	Fn1868(m, c)
	a = m.M
	z = bP
	E = bQ
	y = bR
	F = bS
	goto b
an:
	f = -2147483630
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
am:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI != -1 {
		goto bs
	}
	bJ = -2
	bK = d
	bL = bH
	bM = e
bt:
	Fn1868(m, c)
	a = m.M
	z = bJ
	E = bK
	y = bL
	F = bM
	goto b
al:
	f = -2147483632
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
ak:
	if d != 4 {
		goto bu
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if eM == 1684957547 {
		goto C
	}
bu:
	J = -2147483633
	K = int32(uint32(c) >> 16)
	goto d
aj:
	if bu != 4 {
		goto bv
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if eL == 1684957547 {
		goto B
	}
bv:
	f = -2147483634
	g = d
	h = c
	i = l
	j = e
	k = int32(uint32(c) >> 16)
	goto a
ai:
	if d != 4 {
		goto I
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if eK != 1684957547 {
		goto I
	}
	goto C
ah:
	if bu != 4 {
		goto bw
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eJ == 1684957547 {
		goto B
	}
bw:
	f = -2147483636
	g = d
	h = c
	i = l
	j = e
	k = int32(uint32(c) >> 16)
	goto a
ag:
	J = -2147483637
	K = int32(uint32(c) >> 16)
	goto d
af:
	f = -2147483638
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
ae:
	J = -2147483639
	K = int32(uint32(c) >> 16)
	goto d
ad:
	f = -2147483640
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
ac:
	J = -2147483641
	K = int32(uint32(c) >> 16)
	goto d
ab:
	f = -2147483642
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
aa:
	f = -2147483643
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
Z:
	f = -2147483644
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
Y:
	J = -2147483645
	K = int32(uint32(c) >> 16)
	goto d
X:
	f = -2147483646
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
W:
	f = -2147483647
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
U:
	aP = N ^ bF
	goto V
bs:
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn1865(m, 16)
	a = m.M
	if P == 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = f8
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	bJ = -2147483631
	bK = eO
	bL = P
	bM = eN
	goto bt
bq:
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = Fn1865(m, 16)
	a = m.M
	if Q == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = f9
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	bP = -2147483629
	bQ = eQ
	bR = Q
	bS = eP
	goto br
bx:
	Fn27(m, 8, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	bX = aS << 4
	bY = Fn1864(m, bX)
	a = m.M
	if bY == 0 {
		goto bx
	}
	bZ = aR
	b0 = bY
	goto ba
a5:
	aR = bU
	goto a6
a7:
	aS = aR
	goto a8
r:
	eW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = eW
	gb = *(*int64)(unsafe.Add(a, uint32(p)+4))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = gb
	*(*int32)(unsafe.Add(a, uint32(R))) = -2147483628
	goto J
bc:
	ga = *(*int64)(unsafe.Add(a, uint32(al+8)))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if H != eU {
		goto by
	}
	Fn632(m, p+4)
	a = m.M
by:
	eV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = eV + ak
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	*(*int64)(unsafe.Add(a, uint32(aV+8))) = ga
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = b3
	b7 = H + 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b7
	b8 = ak + 16
	if aj+b8 != aQ {
		H = b7
		ak = b8
		goto bb
	}
	goto r
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		z = am
		E = aq
		y = aZ
		F = ap
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cs = int32(uint32(ar-T) >> 4)
	e4 = base.B2i32(ar == T)
	if ar == T {
		goto bz
	}
	r = T
	ct = cs
bA:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 < 0 {
		goto bB
	}
	cu = 21
bC:
	switch cu {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto bD
	case 14:
		goto bE
	case 17, 19:
		goto bF
	case 20:
		goto bG
	default:
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cw == 0 {
		goto bH
	}
	cx = cw
	as = cv
bI:
	Fn1061(m, as)
	a = m.M
	Fn1061(m, as+16)
	a = m.M
	cy = cx + -1
	if cy != 0 {
		cx = cy
		as = as + 32
		goto bI
	}
bH:
	if a0 == 0 {
		goto i
	}
	U = cv
t:
	Fn1867(m, U)
	a = m.M
i:
	cE = ct + -1
	if cE != 0 {
		r = r + 16
		ct = cE
		goto bA
	}
bz:
	if e3 != 0 {
		Fn1868(m, cq)
		a = m.M
	}
	if ar == T {
		z = am
		E = aq
		y = aZ
		F = ap
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	fa = m.G0
	cF = 32
	x = fa - cF
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cs + cr
	ex = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ex)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ex)%64) | base.I64_extend_i32_u(x+4)
	fb = Fn1273(m, 1049375, x+16)
	a = m.M
	m.G0 = x + cF
	s = b + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a2 < 0 {
		goto bJ
	}
	cG = 21
bK:
	switch cG {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto bL
	case 14:
		goto bM
	case 17, 19:
		goto bN
	case 20:
		goto bO
	default:
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cI == 0 {
		goto bP
	}
	cJ = cI
	at = cH
bQ:
	Fn1061(m, at)
	a = m.M
	Fn1061(m, at+16)
	a = m.M
	cK = cJ + -1
	if cK != 0 {
		cJ = cK
		at = at + 32
		goto bQ
	}
bP:
	if a2 == 0 {
		goto j
	}
	V = cH
u:
	Fn1867(m, V)
	a = m.M
j:
	z = -2
	E = aq
	y = fb
	F = ap
	goto b
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cl == 0 {
		goto bR
	}
	cm = cl
	aX = ck
bS:
	Fn1061(m, aX)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		aX = aX + 16
		goto bS
	}
bR:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if e1 == 0 {
		goto h
	}
	S = ck
	goto s
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn1061(m, cj)
	a = m.M
	S = cj
	goto s
bl:
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eZ == 0 {
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	S = e0
	goto s
bk:
	eX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if eX == 0 {
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	S = eY
	goto s
bi:
	ce = aW ^ -2147483648
	goto bj
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cB == 0 {
		goto bT
	}
	cC = cB
	a1 = cA
bU:
	Fn1061(m, a1)
	a = m.M
	cD = cC + -1
	if cD != 0 {
		cC = cD
		a1 = a1 + 16
		goto bU
	}
bT:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e9 == 0 {
		goto i
	}
	U = cA
	goto t
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1061(m, cz)
	a = m.M
	U = cz
	goto t
bE:
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e7 == 0 {
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = e8
	goto t
bD:
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e5 == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	U = e6
	goto t
bB:
	cu = a0 ^ -2147483648
	goto bC
bO:
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cN == 0 {
		goto bV
	}
	cO = cN
	a3 = cM
bW:
	Fn1061(m, a3)
	a = m.M
	cP = cO + -1
	if cP != 0 {
		cO = cP
		a3 = a3 + 16
		goto bW
	}
bV:
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fg == 0 {
		goto j
	}
	V = cM
	goto u
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn1061(m, cL)
	a = m.M
	V = cL
	goto u
bM:
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fe == 0 {
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(s)+8))
	V = ff
	goto u
bL:
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fc == 0 {
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	V = fd
	goto u
bJ:
	cG = a2 ^ -2147483648
	goto bK
a2:
	av = d
	goto a3
a4:
	aw = av << 5
	cS = 8
	fh = m.G0
	W = fh - 16
	m.G0 = W
	if uint32(cS) <= uint32(aw) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	fi = Fn1872(m, W+12, cS, aw)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if fi != 0 {
		goto bY
	}
	cT = fj
bZ:
	ax = cT
b0:
	m.G0 = W + 16
	if ax == 0 {
		goto aX
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV != -1 {
		goto b1
	}
	aI = ax
	d5 = c + 32
	goto G
bX:
	fk = Fn1864(m, aw)
	a = m.M
	ax = fk
	goto b0
bY:
	cT = 0
	goto bZ
b1:
	cW = cQ + -32
	ay = cV
	X = 0
	Y = cU
b2:
	B = c + X
	gc = *(*int64)(unsafe.Add(a, uint32(B+24)))
	cX = *(*int32)(unsafe.Add(a, uint32(B+20)))
	cY = *(*int32)(unsafe.Add(a, uint32(B+16)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ey = *(*int64)(unsafe.Add(a, uint32(B+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	if cY != -1 {
		goto b3
	}
	t = b + 40
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a5 < 0 {
		goto b4
	}
	cZ = 21
b5:
	switch cZ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto b6
	case 14:
		goto b7
	case 17, 19:
		goto b8
	case 20:
		goto b9
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c1 == 0 {
		goto ca
	}
	c2 = c1
	az = c0
cb:
	Fn1061(m, az)
	a = m.M
	Fn1061(m, az+16)
	a = m.M
	c3 = c2 + -1
	if c3 != 0 {
		c2 = c3
		az = az + 32
		goto cb
	}
ca:
	if a5 == 0 {
		goto k
	}
	Z = c0
v:
	Fn1867(m, Z)
	a = m.M
k:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c9 = cX
	a7 = fq
cc:
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a7 == 0 {
		goto cd
	}
	n = da
	db = a7
ce:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a8 < 0 {
		goto cf
	}
	dc = 21
cg:
	switch dc {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto ch
	case 14:
		goto ci
	case 17, 19:
		goto cj
	case 20:
		goto ck
	default:
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if de == 0 {
		goto cl
	}
	df = de
	aA = dd
cm:
	Fn1061(m, aA)
	a = m.M
	Fn1061(m, aA+16)
	a = m.M
	dg = df + -1
	if dg != 0 {
		df = dg
		aA = aA + 32
		goto cm
	}
cl:
	if a8 == 0 {
		goto l
	}
	aa = dd
w:
	Fn1867(m, aa)
	a = m.M
l:
	u = n + 16
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if ba < 0 {
		goto cn
	}
	dm = 21
co:
	switch dm {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto cp
	case 14:
		goto cq
	case 17, 19:
		goto cr
	case 20:
		goto cs
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	do = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if do == 0 {
		goto ct
	}
	dp = do
	aB = dn
cu:
	Fn1061(m, aB)
	a = m.M
	Fn1061(m, aB+16)
	a = m.M
	dq = dp + -1
	if dq != 0 {
		dp = dq
		aB = aB + 32
		goto cu
	}
ct:
	if ba == 0 {
		goto m
	}
	ab = dn
x:
	Fn1867(m, ab)
	a = m.M
m:
	dw = db + -1
	if dw != 0 {
		n = n + 32
		db = dw
		goto ce
	}
cd:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fB != 0 {
		Fn1868(m, da)
		a = m.M
	}
	aE = c9
	dD = B + 32
cv:
	dG = aE
	dH = int32(uint32(aE) >> 8)
	dI = int32(uint32(aE) >> 16)
	aF = dD
	goto H
cw:
	dE = int32(uint32(ac) >> 16)
	dF = int32(uint32(ac) >> 8)
	if bf == -2 {
		dG = ac
		dH = dF
		dI = dE
		aF = aD
		goto H
	}
	bk = bf
	bl = Y + 1
	bm = ac
	bn = dF
	bo = dE
	d7 = dC
	d8 = aD
	goto E
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != -1 {
		goto cw
	}
	aE = ac
	dD = aD
	goto cv
cx:
	dC = be
	aD = c + dA + 32
	goto K
cy:
	dC = int32(uint32(cW)>>5) + 1
	aD = au
	goto K
cz:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y != fC {
		goto L
	}
	aC = b + 8
	fD = m.G0
	C = fD - 16
	m.G0 = C
	bc = 4
	dx = *(*int32)(unsafe.Add(a, uint32(aC)))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dy = dx << 1
	if uint32(bc) < uint32(dy) {
		goto cA
	}
	bd = bc
cB:
	Fn433(m, C+bc, dx, fE, bd, 8, 32)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fF != 1 {
		goto cC
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn27(m, fG, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	if ay != -2 {
		goto cz
	}
	c9 = a4
	a7 = Y
	goto cc
b9:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c6 == 0 {
		goto cD
	}
	c7 = c6
	a6 = c5
cE:
	Fn1061(m, a6)
	a = m.M
	c8 = c7 + -1
	if c8 != 0 {
		c7 = c8
		a6 = a6 + 16
		goto cE
	}
cD:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fp == 0 {
		goto k
	}
	Z = c5
	goto v
b8:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn1061(m, c4)
	a = m.M
	Z = c4
	goto v
b7:
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fn == 0 {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = fo
	goto v
b6:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fl == 0 {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = fm
	goto v
b4:
	cZ = a5 ^ -2147483648
	goto b5
ck:
	di = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dj == 0 {
		goto cF
	}
	dk = dj
	a9 = di
cG:
	Fn1061(m, a9)
	a = m.M
	dl = dk + -1
	if dl != 0 {
		dk = dl
		a9 = a9 + 16
		goto cG
	}
cF:
	fv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fv == 0 {
		goto l
	}
	aa = di
	goto w
cj:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1061(m, dh)
	a = m.M
	aa = dh
	goto w
ci:
	ft = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ft == 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = fu
	goto w
ch:
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fr == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = fs
	goto w
cf:
	dc = a8 ^ -2147483648
	goto cg
cs:
	ds = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dt == 0 {
		goto cH
	}
	du = dt
	bb = ds
cI:
	Fn1061(m, bb)
	a = m.M
	dv = du + -1
	if dv != 0 {
		du = dv
		bb = bb + 16
		goto cI
	}
cH:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fA == 0 {
		goto m
	}
	ab = ds
	goto x
cr:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1061(m, dr)
	a = m.M
	ab = dr
	goto x
cq:
	fy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fy == 0 {
		goto m
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ab = fz
	goto x
cp:
	fw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fw == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ab = fx
	goto x
cn:
	dm = ba ^ -2147483648
	goto co
L:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = fJ + X
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	*(*int64)(unsafe.Add(a, uint32(I+24))) = gc
	*(*int32)(unsafe.Add(a, uint32(I+20))) = cX
	*(*int32)(unsafe.Add(a, uint32(I+16))) = cY
	*(*int64)(unsafe.Add(a, uint32(I+8))) = ey
	*(*int32)(unsafe.Add(a, uint32(I+4))) = a4
	be = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	if cW == X {
		goto cy
	}
	dz = 32
	dA = X + dz
	dB = *(*int32)(unsafe.Add(a, uint32(B+dz)))
	if dB == -1 {
		goto cx
	}
	ay = dB
	X = dA
	Y = be
	goto b2
cA:
	bd = dy
	goto cB
cC:
	fI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = fI
	m.G0 = C + 16
	goto L
aM:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dR == 0 {
		goto cJ
	}
	dS = dR
	bh = dQ
cK:
	Fn1061(m, bh)
	a = m.M
	dT = dS + -1
	if dT != 0 {
		dS = dT
		bh = bh + 16
		goto cK
	}
cJ:
	fO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fO == 0 {
		goto f
	}
	ad = dQ
	goto p
aL:
	dP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn1061(m, dP)
	a = m.M
	ad = dP
	goto p
aK:
	fM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fM == 0 {
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = fN
	goto p
aJ:
	fK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fK == 0 {
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = fL
	goto p
aH:
	dK = bg ^ -2147483648
	goto aI
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if d1 == 0 {
		goto cL
	}
	d2 = d1
	bj = d0
cM:
	Fn1061(m, bj)
	a = m.M
	d3 = d2 + -1
	if d3 != 0 {
		d2 = d3
		bj = bj + 16
		goto cM
	}
cL:
	fT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fT == 0 {
		goto g
	}
	ae = d0
	goto q
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn1061(m, dZ)
	a = m.M
	ae = dZ
	goto q
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fR == 0 {
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = fS
	goto q
aR:
	fP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fP == 0 {
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ae = fQ
	goto q
aP:
	dU = bi ^ -2147483648
	goto aQ
aw:
	f = bk
	g = bl
	h = bm
	i = bn
	j = af
	k = bo
	goto a
aC:
	em = *(*int32)(unsafe.Add(a, uint32(w)+8))
	en = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if en == 0 {
		goto cN
	}
	eo = en
	bq = em
cO:
	Fn1061(m, bq)
	a = m.M
	ep = eo + -1
	if ep != 0 {
		eo = ep
		bq = bq + 16
		goto cO
	}
cN:
	f3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f3 == 0 {
		goto e
	}
	ah = em
	goto o
aB:
	el = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1061(m, el)
	a = m.M
	ah = el
	goto o
aA:
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if f1 == 0 {
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ah = f2
	goto o
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if fZ == 0 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ah = f0
	goto o
ax:
	eg = bp ^ -2147483648
	goto ay
ar:
	Fn1868(m, d)
	a = m.M
	f = eu
	g = d
	h = c
	i = l
	j = e
	k = 0
	goto a
}
func Fn1254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, eT, b, eU, an, eV, Z, eW, eX, b0, b1, k, bh, ao, b2, bi int32
	var b3, eY, e, l, ap, eZ, c, b4, b5, e0, e1, e2, e3, e4, bj, e5 int32
	var e6, e7, e8, B, bk, e9, fa, fb, b6, bl, b7, fc, fd, fe, I, J int32
	var aL, b8, ff, b9, u, fg, ca, fh, cb, v, fi, cc, fj, aq, aM, h int32
	var cd, bm, ce, cf, cg, ch, aN, ci, fk, fl, fm, fn, cj, ck, cl, cm int32
	var bn, cn, fo, ar, co, cp, fp, i, cq, bo, cr, cs, ct, cu, aO, cv int32
	var fq, fr, fs, ft, cw, cx, cy, cz, bp, cA, fu, as, cB, cC, fv, cD int32
	var w, bq, cE, at, cF, fw, fx, cG, aa, cH, K, cI, D, ab, cJ, j int32
	var x, E, y, z, A, aP, fy, cK, fz, br, fA, fB, fC, aQ, fD, cL int32
	var fE, L, fF, fG, fH, fI, fJ, fK, fL, ac, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, n, bs, cM, cN, cO, cP, aR, cQ, fU, fV, fW, fX, cR, cS int32
	var cT, cU, bt, cV, fY, au, fZ, o, bu, cW, cX, cY, cZ, aS, c0, f0 int32
	var f1, f2, f3, c1, c2, c3, c4, bv, c5, f4, av, c6, c7, f5, c8, aT int32
	var f6, p, bw, c9, da, db, dc, aU, dd, f7, f8, f9, ga, de, df, dg int32
	var dh, bx, di, gb, aw, aV, gc, dj, dk, by, dl, dm, gd, q, bz, dn int32
	var do, dp, dq, aW, dr, ge, gf, gg, gh, ds, dt, du, dv, bA, dw, gi int32
	var ax, bB, gj, dx, N, dy, dz, dA, gk, dB, O, gl, dC, dD, gm, f int32
	var r, ay, gn, d, dE, dF, gp, gq, gr, gs, gt, bC, gu, gv, gw, gx int32
	var C, gy, dG, gz, dH, dI, gA, dJ, dK, gB, gC, gD, gE, gF, gG, dL int32
	var ad, gH, dM, ae, gI, dN, af, aX, aY, aZ, a0, dO, dP, gJ, dQ, a1 int32
	var gK, a2, a3, dR, F, P, Q, bD, gL, dS, R, gM, a4, dT, S, bE int32
	var gN, a5, dU, gO, a6, az, dV, gP, dW, a7, dX, dY, gQ, ag, gR, bF int32
	var dZ, aA, d0, gS, gT, d1, d2, d3, d4, d5, gU, d6, T, gV, aB, aC int32
	var aD, aE, aF, aG, d7, bG, d8, bH, a8, bI, bJ, a9, d9, ea, gW, gX int32
	var G, U, V, W, X, g, eb, bK, ec, ed, ee, ef, ba, eg, gY, gZ int32
	var g0, g1, eh, ei, ej, ek, bL, el, g2, aH, s, bM, em, en, eo, ep int32
	var bb, eq, g3, g4, g5, g6, er, es, et, eu, bN, ev, g7, aI, ew, ex int32
	var g8, t, bO, ey, ez, eA, eB, bc, eC, g9, ha, hb, hc, eD, eE, eF int32
	var eG, bP, eH, hd, aJ, ah, ai, aj, ak, al, am, eI, eJ, bQ, eK, eL int32
	var eM, eN, Y, bR int32
	var bS, he, hf, hg, hh, hi, hj, bT, bU, bV, hk, hl, bd, eO, eP, eQ int64
	var aK, be, hm, hn, ho, eR, hp, hq, hr, hs, ht, hu, bW, bX, bY, hv int64
	var hw, bf, bg, eS, bZ int64
	_ = gP
	H = 0
	bS = 0
	eT = m.G0
	b = eT - 96
	m.G0 = b
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU == H {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an == eV {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an + 16
	Z = *(*int32)(unsafe.Add(a, uint32(an)))
	if Z == -1 {
		goto E
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eX
	he = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = he
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	b0 = 0
	if Z < b0 {
		goto Y
	}
	b1 = 21
Z:
	switch b1 + -20 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	gJ = m.G0
	dQ = 16
	a1 = gJ - dQ
	m.G0 = a1
	Fn1266(m, a1, b)
	a = m.M
	gK = Fn1556(m, a1, b+95, 1104264)
	a = m.M
	Fn1061(m, b)
	a = m.M
	m.G0 = a1 + dQ
	Y = gK
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	bR = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 96
	return
J:
	eN = eJ & 255
	if eN == 0 {
		Y = bQ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI<<8 | eN
	bR = 0
	goto I
f:
	eI = ak & 16777215
	eJ = ah
	bQ = ai
	eK = aj
	eL = al
	eM = am
	goto J
g:
	if K == G {
		goto ac
	}
	g = G
	eb = int32(uint32(K-G) >> 5)
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK < 0 {
		goto ae
	}
	ec = 21
af:
	switch ec {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto ag
	case 14:
		goto ah
	case 17, 19:
		goto ai
	case 20:
		goto aj
	default:
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ee == 0 {
		goto ak
	}
	ef = ee
	ba = ed
al:
	Fn1061(m, ba)
	a = m.M
	Fn1061(m, ba+16)
	a = m.M
	eg = ef + -1
	if eg != 0 {
		ef = eg
		ba = ba + 32
		goto al
	}
ak:
	if bK == 0 {
		goto h
	}
	aH = ed
q:
	Fn1867(m, aH)
	a = m.M
h:
	s = g + 16
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if bM < 0 {
		goto am
	}
	em = 21
an:
	switch em {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto ao
	case 14:
		goto ap
	case 17, 19:
		goto aq
	case 20:
		goto ar
	default:
	}
	en = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eo == 0 {
		goto as
	}
	ep = eo
	bb = en
at:
	Fn1061(m, bb)
	a = m.M
	Fn1061(m, bb+16)
	a = m.M
	eq = ep + -1
	if eq != 0 {
		ep = eq
		bb = bb + 32
		goto at
	}
as:
	if bM == 0 {
		goto i
	}
	aI = en
r:
	Fn1867(m, aI)
	a = m.M
i:
	ew = eb + -1
	if ew != 0 {
		g = g + 32
		eb = ew
		goto ad
	}
ac:
	if Z != 0 {
		Fn1868(m, aa)
		a = m.M
	}
	ex = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g8 != -1 {
		goto au
	}
	ah = ex
	ai = U
	aj = K
	ak = V
	al = W
	am = X
	goto f
K:
	a9 = a8<<8 | d8&252
	d9 = a9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea + -1
	if ea != 0 {
		G = bG
		U = bH
		V = a8
		W = bI
		X = bJ
		goto g
	}
	gW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if gW != 0 {
		gX = *(*int32)(unsafe.Add(a, uint32(a9+4)))
		Fn1868(m, gX)
		a = m.M
	}
	Fn1868(m, a9)
	a = m.M
	G = bG
	U = bH
	V = a8
	W = bI
	X = bJ
	goto g
s:
	d7 = 3
	if aC&d7 != d7 {
		G = aB
		U = aD
		V = aE
		W = aF
		X = aG
		goto g
	}
	bG = aB
	d8 = aC
	bH = aD
	a8 = aE
	bI = aF
	bJ = aG
	goto K
L:
	gU = m.G0
	d6 = 16
	T = gU - d6
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(T))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(T)
	gV = Fn1273(m, 1060390, T+8)
	a = m.M
	m.G0 = T + d6
	aB = d1
	aC = d2
	aD = gV
	aE = d3
	aF = d4
	aG = d5
	goto s
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if base.I32_wrap_i64(eS)&1 == 0 {
		d1 = a2
		d2 = a3
		d3 = F
		d4 = P
		d5 = Q
		goto L
	}
	bD = a3 & 255
	if bD != 0 {
		goto av
	}
	gL = m.G0
	dS = 16
	R = gL - dS
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(R)
	gM = Fn1273(m, 1060390, R+8)
	a = m.M
	m.G0 = R + dS
	G = a2
	U = gM
	V = F
	W = P
	X = Q
	goto g
E:
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(dP)
	bR = dP
	goto I
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	cH = cG << 5
	K = aa + cH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	if cG != 0 {
		goto aw
	}
	d1 = aa
	d2 = b0
	d3 = H
	d4 = H
	d5 = H
	goto L
aa:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = k + bh<<4
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bh == 0 {
		ca = k
		goto N
	}
	bi = k + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 == -1 {
		ca = bi
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eY
	hf = *(*int64)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	e = b + 72
	l = b + 16
	ap = 0
	eZ = m.G0
	c = eZ - 32
	m.G0 = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b4 < ap {
		goto ax
	}
	b5 = 21
ay:
	switch b5 + -1 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	default:
	}
	e0 = Fn1179(m, l, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e0
aH:
	m.G0 = c + 32
	bk = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e9 == bk {
		cc = bi
		goto O
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b6 = 0
	if bh != 1 {
		goto aI
	}
	I = bi
	J = b6
	aL = bk
	bd = bS
P:
	if J&255 != 0 {
		goto aJ
	}
	b8 = 1
	ff = m.G0
	b9 = 32
	u = ff - b9
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1103080
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b8
	eO = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(eO)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(b8)<<(uint(eO)%64) | base.I64_extend_i32_u(u+4)
	fg = Fn1273(m, 1049375, u+16)
	a = m.M
	m.G0 = u + b9
	aq = I
	aM = fg
Q:
	if ao == aq {
		goto aK
	}
	h = aq
	cd = int32(uint32(ao-aq) >> 4)
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if bm < 0 {
		goto aM
	}
	ce = 21
aN:
	switch ce {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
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
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cg == 0 {
		goto aS
	}
	ch = cg
	aN = cf
aT:
	Fn1061(m, aN)
	a = m.M
	Fn1061(m, aN+16)
	a = m.M
	ci = ch + -1
	if ci != 0 {
		ch = ci
		aN = aN + 32
		goto aT
	}
aS:
	if bm == 0 {
		goto j
	}
	ar = cf
t:
	Fn1867(m, ar)
	a = m.M
j:
	co = cd + -1
	if co != 0 {
		h = h + 16
		cd = co
		goto aL
	}
aK:
	if b2 == 0 {
		Y = aM
		goto e
	}
	Fn1868(m, k)
	a = m.M
	Y = aM
	goto e
Y:
	b1 = Z ^ -2147483648
	goto Z
aJ:
	cp = int32(uint32(ao-I) >> 4)
	fp = base.B2i32(ao == I)
	if ao == I {
		goto aU
	}
	i = I
	cq = cp
aV:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if bo < 0 {
		goto aW
	}
	cr = 21
aX:
	switch cr {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto aY
	case 14:
		goto aZ
	case 17, 19:
		goto a0
	case 20:
		goto a1
	default:
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ct == 0 {
		goto a2
	}
	cu = ct
	aO = cs
a3:
	Fn1061(m, aO)
	a = m.M
	Fn1061(m, aO+16)
	a = m.M
	cv = cu + -1
	if cv != 0 {
		cu = cv
		aO = aO + 32
		goto a3
	}
a2:
	if bo == 0 {
		goto k
	}
	as = cs
u:
	Fn1867(m, as)
	a = m.M
k:
	cB = cq + -1
	if cB != 0 {
		i = i + 16
		cq = cB
		goto aV
	}
aU:
	if b2 != 0 {
		Fn1868(m, k)
		a = m.M
	}
	if fp == 0 {
		goto a4
	}
	eI = int32(uint32(J) >> 8)
	eJ = J
	bQ = fb
	eK = fa
	eL = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	eM = base.I32_wrap_i64(bd)
	goto J
O:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = cc
	aM = fj
	goto Q
N:
	fh = m.G0
	cb = 32
	v = fh - cb
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1103080
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	eP = 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(eP)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(eP)%64) | base.I64_extend_i32_u(v+4)
	fi = Fn1273(m, 1049375, v+16)
	a = m.M
	m.G0 = v + cb
	aq = ca
	aM = fi
	goto Q
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	Fn1061(m, l)
	a = m.M
	goto aH
v:
	B = 0
	goto b
aG:
	bV = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if -1 < bV {
		goto a5
	}
	e7 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bV
	e8 = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e8
	B = 1
	goto b
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if -1 < bj {
		goto a6
	}
	e5 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(bj)
	e6 = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e6
	B = 1
	goto b
aE:
	bU = int64(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if -1 < bU {
		goto a7
	}
	e3 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e3)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	e4 = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e4
	B = 1
	goto b
aD:
	bT = int64(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if -1 < bT {
		goto a8
	}
	e1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e1)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bT
	e2 = Fn1573(m, c+8, c+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e2
	B = 1
	goto b
aC:
	hj = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hj
	B = ap
	goto b
aB:
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hi
	B = ap
	goto b
aA:
	hh = int64(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hh
	B = ap
	goto b
az:
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hg
	B = ap
	goto b
ax:
	b5 = b4 ^ -2147483648
	goto ay
a8:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bT
	goto v
a7:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	goto v
a6:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(bj)
	goto v
a5:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bV
	goto v
aI:
	bl = k + 32
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b7 == -1 {
		I = bl
		J = b6
		aL = bk
		bd = bS
		goto P
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	hk = *(*int64)(unsafe.Add(a, uint32(k)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	Fn1181(m, b+72, b+16)
	a = m.M
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if fd == 0 {
		cc = bl
		goto O
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+76))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = bl
	J = fe
	aL = 2
	bd = hl
	goto P
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cl == 0 {
		goto a9
	}
	cm = cl
	bn = ck
ba:
	Fn1061(m, bn)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		bn = bn + 16
		goto ba
	}
a9:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fo == 0 {
		goto j
	}
	ar = ck
	goto t
aQ:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, cj)
	a = m.M
	ar = cj
	goto t
aP:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fm == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = fn
	goto t
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fk == 0 {
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = fl
	goto t
aM:
	ce = bm ^ -2147483648
	goto aN
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cy == 0 {
		goto bb
	}
	cz = cy
	bp = cx
bc:
	Fn1061(m, bp)
	a = m.M
	cA = cz + -1
	if cA != 0 {
		cz = cA
		bp = bp + 16
		goto bc
	}
bb:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fu == 0 {
		goto k
	}
	as = cx
	goto u
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1061(m, cw)
	a = m.M
	as = cw
	goto u
aZ:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fs == 0 {
		goto k
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = ft
	goto u
aY:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fq == 0 {
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = fr
	goto u
aW:
	cr = bo ^ -2147483648
	goto aX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	cC = 16
	fv = m.G0
	cD = 32
	w = fv - cD
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + cC
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cp + aL
	eQ = 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(eQ)%64) | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(eQ)%64) | base.I64_extend_i32_u(w+4)
	bq = Fn1273(m, 1049375, w+cC)
	a = m.M
	m.G0 = w + cD
	cE = 3
	if J&cE != cE {
		Y = bq
		goto e
	}
	at = J & -4
	cF = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cF + -1
	if cF != 0 {
		Y = bq
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	if fw != 0 {
		fx = *(*int32)(unsafe.Add(a, uint32(at+4)))
		Fn1868(m, fx)
		a = m.M
	}
	Fn1868(m, at)
	a = m.M
	Y = bq
	goto e
aw:
	cI = 4
	D = b + 72 | cI
	ab = b + 16 | cI
	cJ = 0
	j = aa
	x = cJ
	E = cJ
	aK = 0
	y = H
	z = H
	A = H
	be = bS
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP == -1 {
		goto be
	}
	fy = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = fy
	hm = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	if aP < 0 {
		goto bf
	}
	cK = 21
bg:
	switch cK + -1 {
	case 0:
		goto bh
	default:
	case 3:
		goto bi
	case 11:
		goto bj
	case 12:
		goto bk
	case 13:
		goto bl
	case 14:
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	c6 = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c6
	c7 = b + 72
	f5 = m.G0
	c8 = 16
	aT = f5 - c8
	m.G0 = aT
	Fn1266(m, aT, c7)
	a = m.M
	f6 = Fn1556(m, aT, b+95, 1104600)
	a = m.M
	Fn1061(m, c7)
	a = m.M
	m.G0 = aT + c8
	aB = c6
	aC = x
	aD = f6
	aE = y
	aF = z
	aG = A
	goto s
bn:
	a2 = K
	a3 = aX
	dR = int32(uint32(cH+-32)>>5) + 1
	eS = bf
	F = aY
	P = aZ
	Q = a0
	bZ = bg
	goto M
F:
	dO = j + 32
	if dO != K {
		j = dO
		x = aX
		E = E + 1
		aK = bf
		y = aY
		z = aZ
		A = a0
		be = bg
		goto bd
	}
	goto bn
bo:
	gI = m.G0
	dN = 16
	af = gI - dN
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(af))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(dN)<<32 | base.I64_extend_i32_u(af)
	Fn92(m, 1050220, af+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	gH = m.G0
	dM = 16
	ae = gH - dM
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(dM)<<32 | base.I64_extend_i32_u(ae)
	Fn92(m, 1050220, ae+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gG = m.G0
	dL = 16
	ad = gG - dL
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = base.I64_extend_i32_u(dL)<<32 | base.I64_extend_i32_u(ad)
	Fn92(m, 1050220, ad+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dI = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	if dH == dI {
		goto bo
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gA
	hw = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	Fn1181(m, b+56, b+72)
	a = m.M
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dJ != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dK = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	gB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = dK
	U = gB
	V = y
	W = z
	X = A
	goto g
R:
	if aK != 1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dA = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA
	gk = m.G0
	dB = 16
	O = gk - dB
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(O))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(O)
	gl = Fn1273(m, 1060410, O+8)
	a = m.M
	m.G0 = O + dB
	aB = dA
	aC = x
	aD = gl
	aE = y
	aF = z
	aG = A
	goto s
S:
	if x&255 == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	bB = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	gj = m.G0
	dx = 16
	N = gj - dx
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(N)
	dy = Fn1273(m, 1060410, N+8)
	a = m.M
	m.G0 = N + dx
	dz = 3
	if x&dz == dz {
		bG = bB
		d8 = x
		bH = dy
		a8 = y
		bI = z
		bJ = A
		goto K
	}
	G = bB
	U = dy
	V = y
	W = z
	X = A
	goto g
T:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dm = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm
	if dl == dm {
		goto bq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gd
	hp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dl
	q = b + 72
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if bz < 0 {
		goto bu
	}
	dn = 21
bv:
	switch dn {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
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
	do = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dp == 0 {
		goto bA
	}
	dq = dp
	aW = do
bB:
	Fn1061(m, aW)
	a = m.M
	Fn1061(m, aW+16)
	a = m.M
	dr = dq + -1
	if dr != 0 {
		dq = dr
		aW = aW + 32
		goto bB
	}
bA:
	if bz == 0 {
		goto l
	}
	ax = do
w:
	Fn1867(m, ax)
	a = m.M
l:
	aX = x
	bf = aK
	aY = y
	aZ = z
	a0 = A
	bg = be
	goto F
G:
	switch by {
	default:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	}
U:
	Fn1868(m, dj)
	a = m.M
	by = dk
	goto G
H:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gc == 0 {
		by = aV
		goto G
	}
	dj = L
	dk = aV
	goto U
d:
	aV = 2
	goto H
a:
	p = b + 72
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw < 0 {
		goto bC
	}
	c9 = 21
bD:
	switch c9 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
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
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if db == 0 {
		goto bI
	}
	dc = db
	aU = da
bJ:
	Fn1061(m, aU)
	a = m.M
	Fn1061(m, aU+16)
	a = m.M
	dd = dc + -1
	if dd != 0 {
		dc = dd
		aU = aU + 32
		goto bJ
	}
bI:
	if bw == 0 {
		goto m
	}
	aw = da
x:
	Fn1867(m, aw)
	a = m.M
m:
	goto T
be:
	a2 = j + 32
	a3 = x
	dR = E
	eS = aK
	F = y
	P = z
	Q = A
	bZ = be
	goto M
y:
	o = b + 72
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if bu < 0 {
		goto bK
	}
	cW = 21
bL:
	switch cW {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto bM
	case 14:
		goto bN
	case 17, 19:
		goto bO
	case 20:
		goto bP
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cY == 0 {
		goto bQ
	}
	cZ = cY
	aS = cX
bR:
	Fn1061(m, aS)
	a = m.M
	Fn1061(m, aS+16)
	a = m.M
	c0 = cZ + -1
	if c0 != 0 {
		cZ = c0
		aS = aS + 32
		goto bR
	}
bQ:
	if bu == 0 {
		goto n
	}
	av = cX
z:
	Fn1867(m, av)
	a = m.M
n:
	goto R
bS:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(cL))))
	if fZ != 25705 {
		goto a
	}
	goto y
A:
	n = b + 72
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if bs < 0 {
		goto bT
	}
	cM = 21
bU:
	switch cM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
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
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cO == 0 {
		goto bZ
	}
	cP = cO
	aR = cN
b0:
	Fn1061(m, aR)
	a = m.M
	Fn1061(m, aR+16)
	a = m.M
	cQ = cP + -1
	if cQ != 0 {
		cP = cQ
		aR = aR + 32
		goto b0
	}
bZ:
	if bs == 0 {
		goto o
	}
	au = cN
B:
	Fn1867(m, au)
	a = m.M
o:
	goto S
b1:
	fT = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fT != 1701667182 {
		goto a
	}
	goto A
bm:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch fM + -2 {
	case 0:
		goto b2
	default:
		goto a
	case 2:
		goto b3
	}
bl:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch fF + -2 {
	case 0:
		goto b4
	default:
		goto d
	case 2:
		goto b5
	}
bk:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch fE + -2 {
	case 0:
		goto bS
	default:
		goto a
	case 2:
		goto b1
	}
bj:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch fA + -2 {
	case 0:
		goto b6
	default:
	case 2:
		goto b7
	}
V:
	aQ = 2
W:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fD != 0 {
		dj = br
		dk = aQ
		goto U
	}
	by = aQ
	goto G
bi:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if 1 < uint64(eR) {
		goto a
	}
	switch base.I32_wrap_i64(eR) {
	default:
		goto y
	case 1:
		goto A
	}
bh:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	switch fz {
	case 0:
		goto y
	case 1:
		goto A
	default:
		goto a
	}
bf:
	cK = aP ^ -2147483648
	goto bg
b7:
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if fC != 1701667182 {
		goto V
	}
	aQ = 1
	goto W
b6:
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if fB != 25705 {
		goto V
	}
	aQ = 0
	goto W
b5:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fI != 110 {
		goto d
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if fJ != 97 {
		goto d
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if fK != 109 {
		goto d
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if fL != 101 {
		goto d
	}
	aV = 1
	goto H
b4:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if fG != 105 {
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if fH != 100 {
		goto d
	}
	aV = 0
	goto H
b3:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fP != 110 {
		goto a
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fQ != 97 {
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if fR != 109 {
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if fS == 101 {
		goto A
	}
	goto a
b2:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fN != 105 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fO != 100 {
		goto a
	}
	goto y
bY:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cT == 0 {
		goto b8
	}
	cU = cT
	bt = cS
b9:
	Fn1061(m, bt)
	a = m.M
	cV = cU + -1
	if cV != 0 {
		cU = cV
		bt = bt + 16
		goto b9
	}
b8:
	fY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fY == 0 {
		goto o
	}
	au = cS
	goto B
bX:
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1061(m, cR)
	a = m.M
	au = cR
	goto B
bW:
	fW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fW == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = fX
	goto B
bV:
	fU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fU == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = fV
	goto B
bT:
	cM = bs ^ -2147483648
	goto bU
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c3 == 0 {
		goto ca
	}
	c4 = c3
	bv = c2
cb:
	Fn1061(m, bv)
	a = m.M
	c5 = c4 + -1
	if c5 != 0 {
		c4 = c5
		bv = bv + 16
		goto cb
	}
ca:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f4 == 0 {
		goto n
	}
	av = c2
	goto z
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn1061(m, c1)
	a = m.M
	av = c1
	goto z
bN:
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f2 == 0 {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = f3
	goto z
bM:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f0 == 0 {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = f1
	goto z
bK:
	cW = bu ^ -2147483648
	goto bL
bH:
	df = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dg == 0 {
		goto cc
	}
	dh = dg
	bx = df
cd:
	Fn1061(m, bx)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		bx = bx + 16
		goto cd
	}
cc:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if gb == 0 {
		goto m
	}
	aw = df
	goto x
bG:
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn1061(m, de)
	a = m.M
	aw = de
	goto x
bF:
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f9 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = ga
	goto x
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f7 == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = f8
	goto x
bC:
	c9 = bw ^ -2147483648
	goto bD
bz:
	dt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	du = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if du == 0 {
		goto ce
	}
	dv = du
	bA = dt
cf:
	Fn1061(m, bA)
	a = m.M
	dw = dv + -1
	if dw != 0 {
		dv = dw
		bA = bA + 16
		goto cf
	}
ce:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gi == 0 {
		goto l
	}
	ax = dt
	goto w
by:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn1061(m, ds)
	a = m.M
	ax = ds
	goto w
bx:
	gg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if gg == 0 {
		goto l
	}
	gh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = gh
	goto w
bw:
	ge = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ge == 0 {
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ax = gf
	goto w
bu:
	dn = bz ^ -2147483648
	goto bv
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dD = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dD
	if dC == dD {
		goto bp
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gm
	hq = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(D))) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
	f = b + 56
	r = b + 72
	ay = 0
	gn = m.G0
	d = gn - 32
	m.G0 = d
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE < ay {
		goto cg
	}
	dF = 21
ch:
	switch dF + -1 {
	case 0:
		goto ci
	case 1:
		goto cj
	case 2:
		goto ck
	case 3:
		goto cl
	case 4:
		goto cm
	case 5:
		goto cn
	case 6:
		goto co
	case 7:
		goto cp
	default:
	}
	gp = Fn1179(m, r, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gp
cq:
	m.G0 = d + 32
	gy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gy == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 1
	dG = j + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aB = dG
	aC = x
	aD = gz
	aE = y
	aF = z
	aG = A
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	Fn1061(m, r)
	a = m.M
	goto cq
C:
	C = 0
	goto c
cp:
	bY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if -1 < bY {
		goto cs
	}
	gw = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gw)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bY
	gx = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gx
	C = 1
	goto c
co:
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if -1 < bC {
		goto ct
	}
	gu = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bC)
	gv = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gv
	C = 1
	goto c
cn:
	bX = int64(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if -1 < bX {
		goto cu
	}
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gs)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
	gt = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gt
	C = 1
	goto c
cm:
	bW = int64(*(*int8)(unsafe.Add(a, uint32(r)+4)))
	if -1 < bW {
		goto cv
	}
	gq = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bW
	gr = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gr
	C = 1
	goto c
cl:
	hu = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hu
	C = ay
	goto c
ck:
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ht
	C = ay
	goto c
cj:
	hs = int64(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hs
	C = ay
	goto c
ci:
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hr
	C = ay
	goto c
cg:
	dF = dE ^ -2147483648
	goto ch
cv:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bW
	goto C
cu:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bX
	goto C
ct:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bC)
	goto C
cs:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	goto C
cr:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aX = x
	bf = 1
	aY = y
	aZ = z
	a0 = A
	bg = hv
	goto F
bs:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+57)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aX = dJ
	bf = aK
	aY = gC | gD<<16
	aZ = gE
	a0 = gF
	bg = be
	goto F
av:
	a4 = base.I32_wrap_i64(int64(uint64(bZ) >> 32))
	dT = 16
	S = b + dT
	bE = 0
	gN = m.G0
	a5 = gN - dT
	m.G0 = a5
	dU = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if dU == bE {
		ag = bE
		goto X
	}
	gO = *(*int32)(unsafe.Add(a, uint32(S)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+28))
	az = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dV = int32(uint32(a6-az) >> 5)
	gP = base.B2i32(a6 == az)
	if a6 == az {
		goto cw
	}
	dW = dV
	a7 = az
cx:
	Fn1061(m, a7)
	a = m.M
	Fn1061(m, a7+16)
	a = m.M
	dX = dW + -1
	if dX != 0 {
		dW = dX
		a7 = a7 + 32
		goto cx
	}
cw:
	if gO == 0 {
		goto cy
	}
	Fn1867(m, dU)
	a = m.M
cy:
	if a6 == az {
		ag = bE
		goto X
	}
	dY = *(*int32)(unsafe.Add(a, uint32(S)+32))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = dY
	gQ = Fn1184(m, dY+dV, a5+12, 1106512)
	a = m.M
	ag = gQ
X:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if gR == -1 {
		goto cz
	}
	Fn1061(m, S)
	a = m.M
cz:
	m.G0 = a5 + 16
	if ag == 0 {
		goto cA
	}
	bF = 0
	dZ = 3
	if bD&dZ != dZ {
		ah = bF
		ai = ag
		aj = a4
		ak = F
		al = P
		am = Q
		goto f
	}
	aA = (F<<8 | bD) & -4
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d0 + -1
	if d0 != 0 {
		ah = bF
		ai = ag
		aj = a4
		ak = F
		al = P
		am = Q
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if gS != 0 {
		gT = *(*int32)(unsafe.Add(a, uint32(aA+4)))
		Fn1868(m, gT)
		a = m.M
	}
	Fn1868(m, aA)
	a = m.M
	ah = bF
	ai = ag
	aj = a4
	ak = F
	al = P
	am = Q
	goto f
cA:
	ah = a3
	ai = base.I32_wrap_i64(bZ)
	aj = a4
	ak = F
	al = P
	am = Q
	goto f
aj:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ej == 0 {
		goto cB
	}
	ek = ej
	bL = ei
cC:
	Fn1061(m, bL)
	a = m.M
	el = ek + -1
	if el != 0 {
		ek = el
		bL = bL + 16
		goto cC
	}
cB:
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if g2 == 0 {
		goto h
	}
	aH = ei
	goto q
ai:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1061(m, eh)
	a = m.M
	aH = eh
	goto q
ah:
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if g0 == 0 {
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = g1
	goto q
ag:
	gY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gY == 0 {
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = gZ
	goto q
ae:
	ec = bK ^ -2147483648
	goto af
ar:
	es = *(*int32)(unsafe.Add(a, uint32(s)+8))
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if et == 0 {
		goto cD
	}
	eu = et
	bN = es
cE:
	Fn1061(m, bN)
	a = m.M
	ev = eu + -1
	if ev != 0 {
		eu = ev
		bN = bN + 16
		goto cE
	}
cD:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g7 == 0 {
		goto i
	}
	aI = es
	goto r
aq:
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn1061(m, er)
	a = m.M
	aI = er
	goto r
ap:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g5 == 0 {
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = g6
	goto r
ao:
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g3 == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = g4
	goto r
am:
	em = bM ^ -2147483648
	goto an
au:
	t = b + 16
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if bO < 0 {
		goto cF
	}
	ey = 21
cG:
	switch ey {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto cH
	case 14:
		goto cI
	case 17, 19:
		goto cJ
	case 20:
		goto cK
	default:
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if eA == 0 {
		goto cL
	}
	eB = eA
	bc = ez
cM:
	Fn1061(m, bc)
	a = m.M
	Fn1061(m, bc+16)
	a = m.M
	eC = eB + -1
	if eC != 0 {
		eB = eC
		bc = bc + 32
		goto cM
	}
cL:
	if bO == 0 {
		goto p
	}
	aJ = ez
D:
	Fn1867(m, aJ)
	a = m.M
p:
	ah = ex
	ai = U
	aj = K
	ak = V
	al = W
	am = X
	goto f
cK:
	eE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if eF == 0 {
		goto cN
	}
	eG = eF
	bP = eE
cO:
	Fn1061(m, bP)
	a = m.M
	eH = eG + -1
	if eH != 0 {
		eG = eH
		bP = bP + 16
		goto cO
	}
cN:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hd == 0 {
		goto p
	}
	aJ = eE
	goto D
cJ:
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn1061(m, eD)
	a = m.M
	aJ = eD
	goto D
cI:
	hb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if hb == 0 {
		goto p
	}
	hc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = hc
	goto D
cH:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if g9 == 0 {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aJ = ha
	goto D
cF:
	ey = bO ^ -2147483648
	goto cG
}
func Fn1263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aC, dd, b, de, df, dg, dh, di, bv, bw, dj, dk, A, dl, bx, dm int32
	var dn, B, do, by, ae, dp, dq, dr, ds, bz, dt, du, L, bA, dv, aD int32
	var dw, v, bB, dx, bC, bD, aE, dy, dz, dA, dB, dC, dD, dE, dF, aF int32
	var bE, dG, c, dH, dI, C, bF, bG, aG, dJ, w, bH, dK, bI, bJ, aH int32
	var dL, dM, dN, dO, dP, N, bK, bL, d, bM, bN, aI, bO, bP, aJ, bQ int32
	var h, bR, bS, bT, af, aK, bU, dQ, bV, bW, bX, dR, dS, dT, dU, dV int32
	var aL, bY, bZ, b0, b1, b2, b3, D, E, F, b4, dW, f, b5, dX, dY int32
	var dZ, d0, d1, d2, i, d3, d4, d5, d6, d7, ag, b6, b7, d8, aM, d9 int32
	var ea, eb, ec, ed, ee, ef, x, aN, b8, aO, O, b9, eg, ca, P, aP int32
	var cb, p, Q, cc, cd, R, S, ce, cf, eh, T, aQ, cg, ei, ch, aR int32
	var ej, U, ci, ek, el, aS, em, q, en, r, aT, V, cj, ck, cl, eo int32
	var cm, W, ep, eq, cn, er, j, es, et, eu, aU, co, X, ah, aV, G int32
	var cp, ev, s, aW, cq, k, ew, aX, cr, ex, ey, ez, eA, ai, aY, cs int32
	var aZ, a0, a1, eB, eC, aj, eD, y, a2, ct, eE, cu, a3, eF, eG, eH int32
	var eI, ak, a4, al, cv, H, cw, eJ, t, cx, l, eK, a5, cy, eL, eM int32
	var eN, eO, am, a6, cz, a7, a8, a9, eP, eQ, eR, Y, ba, eS, cA, eT int32
	var cB, eU, an, bb, bc, ao, ap, bd, eV, cC, be, n, cD, cE, eW, cF int32
	var bf, eX, Z, cG, eY, eZ, cH, bg, cI, cJ, e0, aq, ar, as, bh, z int32
	var e1, cK, e2, e3, g, e4, e5, e6, cL, e7, e8, e9, fa, at, cM, cN int32
	var fb, bi, fc, fd, fe, ff, fg, fh, fi, e, o, cO, cP, fj, cQ, bj int32
	var fk, aa, cR, fl, fm, cS, fn, fo, fp, fq, cT, fr, bk, bl, I, fs int32
	var ft, fu, fv, cU int32
	var cV, fw, fx, fy, fz, u, cW, cX, cY, fA, au, bm, av, cZ, c0, c1 int64
	var aw, c2, c3, bn, c4, fB, ab, bo, J, fC, K, ax, bp, bq, c5, ac int64
	var fD, ay, br, ad, c6, c7, c8, bs, fE, c9, da, az, db, aA, aB, bt int64
	var dc, bu int64
	aC = 0
	cV = 0
	dd = m.G0
	b = dd - 320
	m.G0 = b
	Fn1147(m, b+76, l1)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if de != 1 {
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = df
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
g:
	m.G0 = b + 320
	return
J:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(du)
	if dt != 1 {
		goto m
	}
	L = l1 + 12
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if bA == -1 {
		goto m
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aD != bA {
		goto v
	}
	dw = m.G0
	v = dw - 16
	m.G0 = v
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	dx = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bC = bB << 1
	bD = 8
	if uint32(bD) < uint32(bC) {
		goto K
	}
	aE = bD
L:
	Fn28(m, v+4, bB, dx, aE)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if dy != 1 {
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, dz, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ae = Fn1245(m, l1, b+319, 1103576)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dr == 0 {
		goto O
	}
	bz = ae
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	goto g
H:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if dg != 1 {
		goto Q
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+78)))
	if dh != 123 {
		goto N
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	bv = di + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bv)
	if bv&255 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 24
	bw = b + 184
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = Fn1864(m, 20)
	a = m.M
	if A != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 5
	bx = b + 184
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = Fn1864(m, 20)
	a = m.M
	if B != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dj
	dl = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dl
	fw = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(A))) = fw
	goto T
U:
	by = B
	goto I
S:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dm
	do = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = do
	fx = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(B))) = fx
	goto U
O:
	ds = Fn1544(m, ae, dp, dq)
	a = m.M
	Fn1867(m, ae)
	a = m.M
	bz = ds
	goto P
m:
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 34359738368
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	fy = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = fy
	fz = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = fz
	Fn1148(m, b+184, b+40)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if dF != 0 {
		cA = aC
		db = cV
		goto w
	}
	aF = aC
	u = cV
	bE = aC
V:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if dG != 1 {
		goto W
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(dI)
	C = c + 12
	if dH != 1 {
		N = aF
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if bF == -1 {
		N = aF
		goto n
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aG != bF {
		goto x
	}
	dJ = m.G0
	w = dJ - 16
	m.G0 = w
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	dK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bI = bH << 1
	bJ = 8
	if uint32(bJ) < uint32(bI) {
		goto X
	}
	aH = bJ
Y:
	Fn28(m, w+4, bH, dK, aH)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dL != 1 {
		goto Z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, dM, dN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(dC+aD))) = uint8(dv)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aD + 1
	goto m
K:
	aE = bC
	goto L
M:
	dB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dB
	m.G0 = v + 16
	goto v
y:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cK = 1
	e2 = e1 + cK
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(e2)
	e3 = m.G0
	g = e3 - 32
	m.G0 = g
	Fn1147(m, g+12, l1)
	a = m.M
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if e4 != cK {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = e5
d:
	m.G0 = g + 32
	if ar == -1 {
		goto ab
	}
	if e == 0 {
		goto ac
	}
	if aq != 0 {
		Fn1868(m, bh+(aq^-1)<<2&-8)
		a = m.M
	}
	if as == 0 {
		goto ad
	}
	o = z
	cO = as
ae:
	bu = *(*int64)(unsafe.Add(a, uint32(o)))
	if bu == -1 {
		goto af
	}
	if 1 < uint64(bu) {
		goto ag
	}
	cP = 0
ah:
	switch cP {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	case 4:
		goto al
	}
a:
	cS = cO + -1
	if cS != 0 {
		o = o + 136
		cO = cS
		goto ae
	}
ad:
	if ar != 0 {
		bk = z
		bl = e
		goto o
	}
	I = e
z:
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if fu == 0 {
		goto am
	}
	cU = I
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	goto g
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bd != 0 {
		eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, eV+(bd^-1)<<2&-8)
		a = m.M
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		cI = bd
		cJ = be
		goto ao
	}
	n = cC
	cD = be
ap:
	bt = *(*int64)(unsafe.Add(a, uint32(n)))
	if bt == -1 {
		goto aq
	}
	if 1 < uint64(bt) {
		goto ar
	}
	cE = 0
as:
	switch cE {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
	case 4:
		goto aw
	}
b:
	cH = n + 136
	bg = cD + -1
	if bg != 0 {
		n = cH
		cD = bg
		goto ap
	}
	cI = cH
	cJ = bg
ao:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e0 != 0 {
		Fn1868(m, cC)
		a = m.M
	}
	aq = cI
	ar = -1
	as = cJ
	bh = ao
	z = ap
	dc = aB
	goto y
p:
	if bb == 0 {
		ao = N
		ap = an
		aB = aA
		goto h
	}
	Fn1868(m, bc)
	a = m.M
	ao = N
	ap = an
	aB = aA
	goto h
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cB == 0 {
		goto ay
	}
	Fn34(m, cB, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ao = cA
	ap = eT
	aB = db
	goto h
az:
	cA = O
	db = az
	goto w
q:
	d2 = m.G0
	i = d2 - 32
	m.G0 = i
	Fn1147(m, i+12, c)
	a = m.M
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if d3 != 1 {
		goto aA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	x = d4
f:
	m.G0 = i + 32
	if x != 0 {
		an = x
		bb = d
		bc = h
		aA = ax
		goto p
	}
	Fn1265(m, b+184, c)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if bp == -2 {
		an = aN
		bb = d
		bc = h
		aA = ax
		goto p
	}
	base.MemoryCopy(m, b+76, b+196, int32(108))
	b8 = 656542357
	aO = (base.I32_rotl(base.I32_wrap_i64(K)*b8, int32(5)) ^ base.I32_wrap_i64(int64(uint64(K)>>32))) * b8
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eg != 0 {
		goto aB
	}
	ca = 1
	Fn295(m, b+8, b+60, ca, b9, O, ca)
	a = m.M
aB:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = int32(uint32(aO) >> 25)
	cb = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = P & aO
	cc = cb
	cd = cb
	R = bE
aC:
	bq = *(*int64)(unsafe.Add(a, uint32(p+Q)))
	c5 = bq ^ base.I64_extend_i32_u(aP)*72340172838076673
	ac = (c5 ^ -1) & (c5 + -72340172838076673) & -9187201950435737472
aD:
	if ac == 0 {
		goto aE
	}
	S = *(*int32)(unsafe.Add(a, uint32(p-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(ac)))>>3)+Q)&P<<2+-4)))
	if uint32(O) <= uint32(S) {
		goto aF
	}
	ce = S * 136
	fD = *(*int64)(unsafe.Add(a, uint32(b9+ce)+120))
	if K != fD {
		ac = (ac + -1) & ac
		goto aD
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(cf) <= uint32(S) {
		goto aG
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = eh + ce
	ay = *(*int64)(unsafe.Add(a, uint32(T)))
	base.MemoryCopy(m, b+192, T+8, int32(112))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(T))) = bp
	base.MemoryCopy(m, T+12, b+76, int32(108))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	if ay == -2 {
		az = ay
		ba = R
		goto A
	}
	aQ = b + 184
	br = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if br == -1 {
		goto aH
	}
	if 1 < uint64(br) {
		goto aI
	}
	cg = 0
aJ:
	switch cg {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
	case 4:
		goto aN
	}
c:
	az = ay
	ba = R
A:
	if d != 0 {
		Fn1868(m, h)
		a = m.M
	}
	Fn1148(m, b+184, b+40)
	a = m.M
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if eS == 0 {
		aF = O
		u = az
		bE = ba
		goto V
	}
	goto az
e:
	b4 = 0
	dW = m.G0
	f = dW - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b4
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 1610612768
	b5 = D & 255
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[31]))))
	dY = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = f + 16
	dZ = Fn117(m, f+28, dY, dX)
	a = m.M
	if dZ == b4 {
		goto aO
	}
	Fn131(m, 1107644, 55, f+47, 1107628, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	aL = bT
	bY = af
	au = 0
	bm = u
aQ:
	bZ = b + 16
	av = 0
	cZ = 10
	c0 = au & 4294967295
	c1 = cZ * c0
	aw = 32
	c2 = av * c0
	c3 = int64(uint64(au) >> (uint(aw) % 64))
	bn = c2 + cZ*c3
	c4 = c1 + bn<<(uint(aw)%64)
	*(*int64)(unsafe.Add(a, uint32(bZ))) = c4
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = av*c3 + (base.I64_extend_i32_u(base.B2i32(uint64(bn) < uint64(c2)))<<(uint(aw)%64) | int64(uint64(bn)>>(uint(aw)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(c4) < uint64(c1))) + (av*au + av)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if fB != 0 {
		goto aR
	}
	b1 = b0 + -48
	if uint32(b1) < 10 {
		goto aS
	}
	D = 1
	E = d
	F = h
	J = bm
	goto e
W:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+68))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = dR
	ar = dV
	as = dT
	bh = dS
	z = dU
	dc = fA
	goto y
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn1248(m, b+184, C, c)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bL == 2 {
		ao = N
		ap = bK
		aB = u
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bL != 1 {
		goto aT
	}
	bM = 0
	if d < bM {
		aI = bM
		goto aU
	}
	if d == 0 {
		goto B
	}
	bN = Fn1865(m, d)
	a = m.M
	if bN != 0 {
		h = bN
		goto C
	}
	aI = 1
aU:
	if aI == 0 {
		goto aV
	}
	Fn34(m, aI, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(dP+aG))) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG + 1
	N = bG
	goto n
X:
	aH = bI
	goto Y
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dO
	m.G0 = w + 16
	goto x
C:
	if d == 0 {
		goto aW
	}
	base.MemoryCopy(m, h, bK, d)
aW:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d != 1 {
		goto aX
	}
	switch bR + -43 {
	case 0, 2:
		goto aY
	default:
	}
aX:
	bS = base.B2i32(bR == 43)
	bT = h + bS
	af = d - bS
	if uint32(af) < 17 {
		goto aZ
	}
	goto aP
B:
	bQ = 0
	D = bQ
	E = bQ
	F = 1
	J = u
	goto e
aT:
	bO = 0
	if d < bO {
		aJ = bO
		goto a0
	}
	if d == 0 {
		goto B
	}
	bP = Fn1865(m, d)
	a = m.M
	if bP != 0 {
		h = bP
		goto C
	}
	aJ = 1
a0:
	if aJ == 0 {
		goto a1
	}
	Fn34(m, aJ, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bX = 1
	D = bX
	E = bX
	F = h
	J = u
	goto e
aZ:
	cW = 0
	if af == 0 {
		K = cW
		ax = u
		goto q
	}
	aK = bT
	bU = af
	cX = cW
a2:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bV = dQ + -48
	if !(uint32(bV) <= 9) {
		D = 1
		E = d
		F = h
		J = u
		goto e
	}
	cY = cX*10 + base.I64_extend_i32_u(bV)
	bW = bU + -1
	if bW != 0 {
		aK = aK + 1
		bU = bW
		cX = cY
		goto a2
	}
	K = cY
	ax = u
	goto q
a3:
	D = 2
	E = d
	F = h
	J = ab
	goto e
aS:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bo = ab + base.I64_extend_i32_u(b1)
	if uint64(bo) < uint64(ab) {
		goto a3
	}
	b3 = bY + -1
	if b3 == 0 {
		K = bo
		ax = ab
		goto q
	}
	aL = aL + 1
	bY = b3
	au = bo
	bm = ab
	goto aQ
aR:
	if uint32((b0+-48)&255) < 10 {
		goto a4
	}
	b2 = 1
a5:
	D = b2
	E = d
	F = h
	J = bm
	goto e
a4:
	b2 = 2
	goto a5
a6:
	an = d1
	bb = E
	bc = F
	aA = J
	goto p
aO:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d0
	fC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = fC
	d1 = Fn1554(m, f)
	a = m.M
	m.G0 = f + 48
	goto a6
aA:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	if d5 != 1 {
		goto a7
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if d6 != 58 {
		goto a8
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ag)
	if d7 != 1 {
		x = ag
		goto f
	}
	b6 = c + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == -1 {
		x = ag
		goto f
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM != b7 {
		goto a9
	}
	Fn32(m, b6)
	a = m.M
a9:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(d9+aM))) = uint8(d8)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM + 1
	x = ag
	goto f
a7:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 3
	ed = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ef = Fn1544(m, i+20, ed, ee)
	a = m.M
	x = ef
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 6
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ec = Fn1544(m, i+20, ea, eb)
	a = m.M
	x = ec
	goto f
ba:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(p+V))))
	if ck < 0 {
		cm = ck
		W = V
		goto bb
	}
	fE = *(*int64)(unsafe.Add(a, uint32(p)))
	cl = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fE&-9187201950435737472))) >> 3)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(p+cl))))
	cm = eo
	W = cl
bb:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(p+W))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(p+(W+-8)&P+8))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(p-W<<2+-4))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq + cn
	er = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er - cm&cn
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	es = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != es {
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = et + eu
	co = 15790320
	if uint32(aU) < uint32(co) {
		goto bc
	}
	X = co
bd:
	if uint32(X-j) <= 1 {
		goto r
	}
	if uint32(aU) < uint32(j) {
		goto r
	}
	ah = b + 304
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = 8
	cp = 136
	ev = m.G0
	s = ev - 16
	m.G0 = s
	aW = 1
	cq = 4
	c9 = base.I64_extend_i32_u(cp) * base.I64_extend_i32_u(X)
	if base.I32_wrap_i64(int64(uint64(c9)>>32)) == 0 {
		goto be
	}
	aZ = 0
	a0 = aW
	a1 = cq
D:
	*(*int32)(unsafe.Add(a, uint32(ah+a1))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0
	m.G0 = s + 16
	eB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eB == 1 {
		goto r
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	if X != j {
		goto i
	}
	aj = b + 48
	eD = m.G0
	y = eD - 16
	m.G0 = y
	a2 = 4
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	eE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cu = ct << 1
	if uint32(a2) < uint32(cu) {
		goto bf
	}
	a3 = a2
bg:
	Fn433(m, y+a2, ct, eE, a3, 8, 136)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eF != 1 {
		goto bh
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.B2i32(bs&(bq<<1) == 0) == 0 {
		goto ba
	}
	cj = cd + 8
	Q = (Q + cj) & P
	cc = aT
	cd = cj
	R = V
	goto aC
aG:
	en = m.G0
	r = en - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = S
	c8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = c8 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c8 | base.I64_extend_i32_u(r+12)
	Fn92(m, 1048832, r+16, 1106452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	aT = aS
	bs = ad
	V = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ad)))>>3) + Q) & P
	goto s
aF:
	em = m.G0
	q = em - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	c7 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c7 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c7 | base.I64_extend_i32_u(q+12)
	Fn92(m, 1048832, q+16, 1105392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ad = bq & -9187201950435737472
	aS = 1
	if cc != aS {
		goto bj
	}
	aT = aS
	bs = ad
	V = R
	goto s
aH:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	ch = 3
	if ei&ch != ch {
		goto c
	}
	aR = b + 200
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 16843009
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = 72340172838076673
	U = ej ^ 3
	ci = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ci + -1
	if ci != 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if ek == 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(U+4)))
	Fn1867(m, el)
	a = m.M
bk:
	Fn1867(m, U)
	a = m.M
	goto c
aN:
	Fn1101(m, b+192)
	a = m.M
	goto c
aM:
	Fn1104(m, b+192)
	a = m.M
	goto c
aL:
	Fn1101(m, b+192)
	a = m.M
	goto c
aK:
	Fn1105(m, aQ)
	a = m.M
	goto c
aI:
	cg = base.I32_wrap_i64(br) + -1
	goto aJ
bj:
	c6 = 0
	if ad != c6 {
		goto bi
	}
	aT = 0
	bs = c6
	V = R
	goto s
i:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Y = eR + j*136
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(Y))) = bp
	base.MemoryCopy(m, Y+12, b+76, int32(108))
	*(*int32)(unsafe.Add(a, uint32(Y)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(Y)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j + 1
	az = ad
	ba = W
	goto A
r:
	ak = b + 304
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = 1
	cv = j + al
	H = 8
	cw = 136
	eJ = m.G0
	t = eJ - 16
	m.G0 = t
	cx = 4
	da = base.I64_extend_i32_u(cw) * base.I64_extend_i32_u(cv)
	if base.I32_wrap_i64(int64(uint64(da)>>32)) == 0 {
		goto bl
	}
	a7 = 0
	a8 = al
	a9 = cx
E:
	*(*int32)(unsafe.Add(a, uint32(ak+a9))) = a7
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8
	m.G0 = t + 16
	eP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eP == 1 {
		goto ax
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	goto i
bc:
	X = aU
	goto bd
be:
	k = base.I32_wrap_i64(c9)
	if !(uint32(k) <= 2147483640) {
		aZ = 0
		a0 = aW
		a1 = cq
		goto D
	}
	if j == 0 {
		goto bm
	}
	if uint32(G) <= uint32(k) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	ew = Fn1872(m, s+8, G, k)
	a = m.M
	if ew != 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aX == 0 {
		goto j
	}
	cr = cp * j
	if cr == 0 {
		goto bo
	}
	base.MemoryCopy(m, aX, aV, cr)
bo:
	Fn1867(m, aV)
	a = m.M
	aY = aX
F:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aY
	cs = 0
bp:
	aZ = k
	a0 = cs
	a1 = 8
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = G
	cs = aW
	goto bp
t:
	if ai != 0 {
		aY = ai
		goto F
	}
	goto j
bm:
	if k != 0 {
		goto bq
	}
	aY = G
	goto F
bn:
	ex = Fn1870(m, aV, k)
	a = m.M
	ai = ex
	goto t
bq:
	if uint32(G) <= uint32(k) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ey = Fn1872(m, s+12, G, k)
	a = m.M
	if ey != 0 {
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ai = ez
	goto t
br:
	eA = Fn1864(m, k)
	a = m.M
	ai = eA
	goto t
bf:
	a3 = cu
	goto bg
bh:
	eI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = eI
	m.G0 = y + 16
	goto i
bl:
	l = base.I32_wrap_i64(da)
	if !(uint32(l) <= 2147483640) {
		a7 = 0
		a8 = al
		a9 = cx
		goto E
	}
	if j == 0 {
		goto bs
	}
	if uint32(H) <= uint32(l) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	eK = Fn1872(m, t+8, H, l)
	a = m.M
	if eK != 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a5 == 0 {
		goto k
	}
	cy = cw * j
	if cy == 0 {
		goto bu
	}
	base.MemoryCopy(m, a5, a4, cy)
bu:
	Fn1867(m, a4)
	a = m.M
	a6 = a5
G:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a6
	cz = 0
bv:
	a7 = l
	a8 = cz
	a9 = 8
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = H
	cz = al
	goto bv
u:
	if am != 0 {
		a6 = am
		goto G
	}
	goto k
bs:
	if l != 0 {
		goto bw
	}
	a6 = H
	goto G
bt:
	eL = Fn1870(m, a4, l)
	a = m.M
	am = eL
	goto u
bw:
	if uint32(H) <= uint32(l) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	eM = Fn1872(m, t+12, H, l)
	a = m.M
	if eM != 0 {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	am = eN
	goto u
bx:
	eO = Fn1864(m, l)
	a = m.M
	am = eO
	goto u
ay:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	cF = 3
	if eW&cF != cF {
		goto b
	}
	bf = n + 16
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 16843009
	eX = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = 72340172838076673
	Z = eX ^ 3
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cG + -1
	if cG != 0 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eY == 0 {
		goto by
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	Fn1867(m, eZ)
	a = m.M
by:
	Fn1867(m, Z)
	a = m.M
	goto b
aw:
	Fn1101(m, n+8)
	a = m.M
	goto b
av:
	Fn1104(m, n+8)
	a = m.M
	goto b
au:
	Fn1101(m, n+8)
	a = m.M
	goto b
at:
	Fn1105(m, n)
	a = m.M
	goto b
ar:
	cE = base.I32_wrap_i64(bt) + -1
	goto as
aa:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if e6 != 1 {
		goto bz
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if cL == 125 {
		goto bA
	}
	if cL == 44 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 22
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e9 = Fn1544(m, g+20, e7, e8)
	a = m.M
	e = e9
	goto d
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 3
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fi = Fn1544(m, g+20, fg, fh)
	a = m.M
	e = fi
	goto d
bB:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 21
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ff = Fn1544(m, g+20, fd, fe)
	a = m.M
	e = ff
	goto d
bA:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(at)
	if fa != 1 {
		e = at
		goto d
	}
	cM = l1 + 12
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if cN == -1 {
		e = at
		goto d
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bi != cN {
		goto bC
	}
	Fn32(m, cM)
	a = m.M
bC:
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(fc+bi))) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bi + 1
	e = at
	goto d
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	goto g
o:
	Fn1868(m, bk)
	a = m.M
	I = bl
	goto z
ab:
	if e == 0 {
		I = z
		goto z
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	switch fn {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
		bk = e
		bl = z
		goto o
	}
af:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	cQ = 3
	if fj&cQ != cQ {
		goto a
	}
	bj = o + 16
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = 16843009
	fk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = 72340172838076673
	aa = fk ^ 3
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cR + -1
	if cR != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fl == 0 {
		goto bF
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	Fn1867(m, fm)
	a = m.M
bF:
	Fn1867(m, aa)
	a = m.M
	goto a
al:
	Fn1101(m, o+8)
	a = m.M
	goto a
ak:
	Fn1104(m, o+8)
	a = m.M
	goto a
aj:
	Fn1101(m, o+8)
	a = m.M
	goto a
ai:
	Fn1105(m, o)
	a = m.M
	goto a
ag:
	cP = base.I32_wrap_i64(bu) + -1
	goto ah
l:
	bk = e
	bl = z
	goto o
bE:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if fq != 3 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	m.T0[fr].(func(*base.Module, int32))(m, cT)
	a = m.M
	goto l
bD:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fo == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1868(m, fp)
	a = m.M
	goto l
am:
	fv = Fn1544(m, I, fs, ft)
	a = m.M
	Fn1867(m, I)
	a = m.M
	cU = fv
	goto an
}
func Fn1271(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, a0, c, cx, j, cy, cz, cA, cB, cC, P, a1, a2, cD, ac, cE int32
	var cF, cG, cH, cI, cJ, cK, l, cL, b, ad, ae, cM, Q, a3, a4, cN int32
	var cO, C, cP, cQ, cR, a5, cS, af, cT, n, a6, cU, a7, a8, ag, cV int32
	var cW, cX, cY, cZ, c0, g, R, ah, a9, c1, c2, ai, ba, aj, c3, c4 int32
	var ak, bb, al, c5, S, c6, c7, c8, c9, da, db, dc, dd, bc, L, de int32
	var df, bd, dg, am, dh, o, be, di, bf, bg, an, dj, dk, dl, dm, dn int32
	var do, h, T, ao, bh, dp, dq, ap, bi, aq, dr, ds, ar, bj, as, dt int32
	var U, du, dv, dw, dx, dy, dz, dA, dB, bk, N, dC, dD, bl, dE, at int32
	var dF, p, bm, dG, bn, bo, au, dH, dI, dJ, dK, dL, dM, i, V, av int32
	var bp, dN, dO, aw, bq, ax, dP, dQ, ay, br, az, dR, W, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, bs, O, d0, d1, bt, d2, aA, d3, q, bu, d4 int32
	var bv, bw, aB, d5, d6, d7, d8, d9, ea, eb, bx, ec, aC, ed, r, by int32
	var ee, bz, bA, aD, ef, eg, eh, ei, ej, ek, e, el, aE, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, s, ez, aF, X, bB, eA int32
	var t, aG, bC, bD, eB, bE, bF, aH, aI, eC, eD, eE, eF, eG, Y, eH int32
	var bG, eI, bH, bI, eJ, aJ, eK, u, bJ, eL, bK, bL, aK, eM, eN, eO int32
	var eP, eQ, bM, bN, eR, eS, D, eT, bO, aL, bP, bQ, eU, eV, Z, k int32
	var eW, eX, aM, eY, eZ, bR, e0, aN, e1, v, bS, e2, bT, bU, aO, e3 int32
	var e4, e5, e6, e7, aP, bV, bW, bX, e8, w, e9, fa, aQ, fb, fc, bY int32
	var fd, aR, fe, x, bZ, ff, b0, b1, aS, fg, fh, fi, fj, fk, b2, aa int32
	var fl, fm, b3, fn, aT, fo, y, b4, fp, b5, b6, aU, fq, fr, fs, ft int32
	var fu, b7, b8, b9, ca, cb, fv, fw, E, fx, fy, F, fz, fA, ab, cc int32
	var fB, fC, fD, fE, cd, fF, aV, fG, z, ce, fH, cf, cg, aW, fI, fJ int32
	var fK, fL, fM, fN, f, fO, aX, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, A, f2, f3, f4, f5, f6, f7, ch, f8, aY, f9, B int32
	var ci, ga, cj, ck, aZ, gb, gc, gd, ge, gf, gg, gh, cl, cm, cn, gi int32
	var gj, G, gk, co, cp, gl, gm, H, gn, cq, cr, gp, gq, I, gr, cs int32
	var ct, gs, gt, J, gu, cu, cv, gv, gw, K, gx, d int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	cw = m.G0
	a0 = 32
	c = cw - a0
	m.G0 = c
	cx = m.G0
	j = cx - a0
	m.G0 = j
	Fn1147(m, j+12, l0)
	a = m.M
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cy != 1 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = cz
b:
	m.G0 = j + 32
	if l != 0 {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	Fn1147(m, c+12, l0)
	a = m.M
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cL != 0 {
		goto y
	}
	b = l0 + 12
	ad = 0
	ae = 0
V:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cM != 1 {
		goto W
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	switch Q + -91 {
	case 0, 32:
		goto X
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto Y
	case 11:
		goto Z
	case 19:
		goto aa
	case 25:
		goto ab
	default:
	}
	switch Q + -34 {
	case 0:
		goto ac
	default:
	case 11:
		goto ad
	}
Y:
	if uint32((Q+-48)&255) < 10 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10
	bM = 20
	bN = c + bM
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = Fn1864(m, bM)
	a = m.M
	if D != 0 {
		goto ae
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return d
U:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	if cA != 1 {
		goto af
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if cB != 58 {
		goto ag
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(P)
	if cC != 1 {
		l = P
		goto b
	}
	a1 = l0 + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == -1 {
		l = P
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac != a2 {
		goto ah
	}
	Fn32(m, a1)
	a = m.M
ah:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cE+ac))) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ac + 1
	l = P
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 3
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cK = Fn1544(m, j+20, cI, cJ)
	a = m.M
	l = cK
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 6
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cH = Fn1544(m, j+20, cF, cG)
	a = m.M
	l = cH
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 6
	cu = 20
	cv = c + cu
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = Fn1864(m, cu)
	a = m.M
	if K != 0 {
		goto aj
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	cs = 20
	ct = c + cs
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = Fn1864(m, cs)
	a = m.M
	if J != 0 {
		goto al
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 17
	cq = 20
	cr = c + cq
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = Fn1864(m, cq)
	a = m.M
	if I != 0 {
		goto an
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3
	co = 20
	cp = c + co
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = Fn1864(m, co)
	a = m.M
	if H != 0 {
		goto ap
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl
	cm = 20
	cn = c + cm
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = Fn1864(m, cm)
	a = m.M
	if G != 0 {
		goto aq
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cl = 8
	goto z
y:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = gh
	goto a
j:
	Fn1147(m, c+12, l0)
	a = m.M
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if eW != 0 {
		goto A
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if eX != 1 {
		b7 = k
		goto B
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aM == 44 {
		goto as
	}
	if aM == 93 {
		goto at
	}
	if aM != 125 {
		goto C
	}
	if k&255 == 123 {
		goto D
	}
C:
	if Z != 0 {
		ab = k
		goto g
	}
	F = k
h:
	if F&255 != 123 {
		goto i
	}
	Fn1147(m, c+12, l0)
	a = m.M
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if fz != 1 {
		goto au
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = fA
	goto a
c:
	aL = 1
	if ad&aL != 0 {
		Z = aL
		k = ae
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bP != 0 {
		goto av
	}
	d = 0
	goto a
f:
	bO = Fn1361(m, l0)
	a = m.M
	if bO != 0 {
		d = bO
		goto a
	}
	goto c
X:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = ad & 1
	if uint32(X) <= uint32(ez-aF) {
		Y = aF
		goto E
	}
	bB = 1
	eA = m.G0
	t = eA - 16
	m.G0 = t
	aG = X + aF
	if uint32(X) <= uint32(aG) {
		goto aw
	}
	bC = 0
	Fn27(m, bC, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(eb)
	if ea != 1 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if bx == -1 {
		goto k
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != bx {
		goto F
	}
	ed = m.G0
	r = ed - 16
	m.G0 = r
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = by << 1
	bA = 8
	if uint32(bA) < uint32(bz) {
		goto ax
	}
	aD = bA
ay:
	Fn28(m, r+4, by, ee, aD)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ef != 1 {
		goto az
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, eg, eh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d1)
	if d0 != 1 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	if bt == -1 {
		goto f
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aA != bt {
		goto G
	}
	d3 = m.G0
	q = d3 - 16
	m.G0 = q
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = bu << 1
	bw = 8
	if uint32(bw) < uint32(bv) {
		goto aA
	}
	aB = bw
aB:
	Fn28(m, q+4, bu, d4, aB)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if d5 != 1 {
		goto aC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dD)
	if dC != 1 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl == -1 {
		goto l
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at != bl {
		goto H
	}
	dF = m.G0
	p = dF - 16
	m.G0 = p
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bn = bm << 1
	bo = 8
	if uint32(bo) < uint32(bn) {
		goto aD
	}
	au = bo
aE:
	Fn28(m, p+4, bm, dG, au)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dH != 1 {
		goto aF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(df)
	if de != 1 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd == -1 {
		goto m
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if am != bd {
		goto I
	}
	dh = m.G0
	o = dh - 16
	m.G0 = o
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = be << 1
	bg = 8
	if uint32(bg) < uint32(bf) {
		goto aG
	}
	an = bg
aH:
	Fn28(m, o+4, be, di, an)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dj != 1 {
		goto aI
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, dk, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cR)
	if cQ != 1 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == -1 {
		goto n
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af != a5 {
		goto J
	}
	cT = m.G0
	n = cT - 16
	m.G0 = n
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = a6 << 1
	a8 = 8
	if uint32(a8) < uint32(a7) {
		goto aJ
	}
	ag = a8
aK:
	Fn28(m, n+4, a6, cU, ag)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cV != 1 {
		goto aL
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 5
	a3 = 20
	a4 = c + a3
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = Fn1864(m, a3)
	a = m.M
	if C != 0 {
		goto aM
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	d = C
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cO
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cN
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cP
	gy = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(C))) = gy
	goto aN
n:
	c0 = m.G0
	g = c0 - 32
	m.G0 = g
	R = l0 + 12
	ah = 1103532
	a9 = 3
aO:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c2)
	if c1 != 1 {
		goto aP
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	if ba == -1 {
		S = ai
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj != ba {
		goto aQ
	}
	Fn32(m, R)
	a = m.M
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(c3+aj))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + 1
	S = ai
o:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if S&255 == c6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 9
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c9 = Fn1544(m, g+8, c7, c8)
	a = m.M
	L = c9
p:
	m.G0 = g + 32
	if L == 0 {
		goto c
	}
	d = L
	goto a
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cZ+af))) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af + 1
	goto n
aJ:
	ag = a7
	goto aK
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	m.G0 = n + 16
	goto J
aS:
	L = 0
	goto p
aR:
	bc = a9 + -1
	if bc != 0 {
		ah = ah + 1
		a9 = bc
		goto aO
	}
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 5
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dd = Fn1544(m, g+8, db, dc)
	a = m.M
	L = dd
	goto p
aU:
	gz = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gz
	da = Fn1550(m, g+8)
	a = m.M
	L = da
	goto p
aP:
	Fn1053(m, g+24, l0+24)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	switch c4 + -254 {
	case 0:
		goto aT
	case 1:
	default:
		goto aU
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if bb == -1 {
		S = ak
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != bb {
		goto aV
	}
	Fn32(m, R)
	a = m.M
aV:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(c5+al))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + 1
	S = ak
	goto o
m:
	do = m.G0
	h = do - 32
	m.G0 = h
	T = l0 + 12
	ao = 1103535
	bh = 3
aW:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dq)
	if dp != 1 {
		goto aX
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if bi == -1 {
		U = ap
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aq != bi {
		goto aY
	}
	Fn32(m, T)
	a = m.M
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dr+aq))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
	U = ap
q:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if U&255 == du {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 9
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dx = Fn1544(m, h+8, dv, dw)
	a = m.M
	N = dx
r:
	m.G0 = h + 32
	if N == 0 {
		goto c
	}
	d = N
	goto a
I:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dn+am))) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + 1
	goto m
aG:
	an = bf
	goto aH
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	m.G0 = o + 16
	goto I
a0:
	N = 0
	goto r
aZ:
	bk = bh + -1
	if bk != 0 {
		ao = ao + 1
		bh = bk
		goto aW
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 5
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dB = Fn1544(m, h+8, dz, dA)
	a = m.M
	N = dB
	goto r
a2:
	gA = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gA
	dy = Fn1550(m, h+8)
	a = m.M
	N = dy
	goto r
aX:
	Fn1053(m, h+24, l0+24)
	a = m.M
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	switch ds + -254 {
	case 0:
		goto a1
	case 1:
	default:
		goto a2
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if bj == -1 {
		U = ar
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as != bj {
		goto a3
	}
	Fn32(m, T)
	a = m.M
a3:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dt+as))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + 1
	U = ar
	goto q
l:
	dM = m.G0
	i = dM - 32
	m.G0 = i
	V = l0 + 12
	av = 1103538
	bp = 4
a4:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dO)
	if dN != 1 {
		goto a5
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if bq == -1 {
		W = aw
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ax != bq {
		goto a6
	}
	Fn32(m, V)
	a = m.M
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dP+ax))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + 1
	W = aw
s:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if W&255 == dS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 9
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dV = Fn1544(m, i+8, dT, dU)
	a = m.M
	O = dV
t:
	m.G0 = i + 32
	if O == 0 {
		goto c
	}
	d = O
	goto a
H:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dL+at))) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at + 1
	goto l
aD:
	au = bn
	goto aE
aF:
	dK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	m.G0 = p + 16
	goto H
a8:
	O = 0
	goto t
a7:
	bs = bp + -1
	if bs != 0 {
		av = av + 1
		bp = bs
		goto a4
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 5
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dZ = Fn1544(m, i+8, dX, dY)
	a = m.M
	O = dZ
	goto t
ba:
	gB = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gB
	dW = Fn1550(m, i+8)
	a = m.M
	O = dW
	goto t
a5:
	Fn1053(m, i+24, l0+24)
	a = m.M
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	switch dQ + -254 {
	case 0:
		goto a9
	case 1:
	default:
		goto ba
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if br == -1 {
		W = ay
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az != br {
		goto bb
	}
	Fn32(m, V)
	a = m.M
bb:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dR+az))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + 1
	W = ay
	goto s
G:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(d9+aA))) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA + 1
	goto f
aA:
	aB = bv
	goto aB
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	m.G0 = q + 16
	goto G
k:
	ek = m.G0
	e = ek - 16
	m.G0 = e
	Fn1052(m, e+4, b)
	a = m.M
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if el != 0 {
		goto bc
	}
bd:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aE == 92 {
		goto be
	}
	if aE == 34 {
		goto bf
	}
	if uint32(aE) < 32 {
		goto bg
	}
K:
	Fn1052(m, e+4, b)
	a = m.M
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ex == 0 {
		goto bd
	}
bc:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = ey
d:
	m.G0 = e + 16
	if s != 0 {
		d = s
		goto a
	}
	goto c
F:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(ej+aC))) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + 1
	goto k
ax:
	aD = bz
	goto ay
az:
	ei = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ei
	m.G0 = r + 16
	goto F
bf:
	s = 0
	goto d
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16
	eu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = Fn1544(m, e+4, eu, ev)
	a = m.M
	s = ew
	goto d
be:
	Fn1052(m, e+4, b)
	a = m.M
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if em == 1 {
		en = *(*int32)(unsafe.Add(a, uint32(e)+8))
		s = en
		goto d
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	switch eo + -34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		goto K
	default:
	case 83:
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 12
	ep = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	er = Fn1544(m, e+4, ep, eq)
	a = m.M
	s = er
	goto d
bh:
	Fn1055(m, e+4, b)
	a = m.M
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if es != 1 {
		goto K
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = et
	goto d
E:
	if X == 0 {
		bG = Y
		goto bi
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(eH+Y))) = uint8(ae)
	bG = Y + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bH)
	if eI != 1 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if bI == -1 {
		goto u
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aJ != bI {
		goto L
	}
	eK = m.G0
	u = eK - 16
	m.G0 = u
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = bJ << 1
	bL = 8
	if uint32(bL) < uint32(bK) {
		goto bj
	}
	aK = bL
bk:
	Fn28(m, u+4, bJ, eL, aK)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eM != 1 {
		goto bl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, eN, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = eG
	goto E
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = 8
	bF = bD << 1
	if uint32(aG) < uint32(bF) {
		goto bn
	}
	aH = aG
bo:
	if uint32(aH) < uint32(bE) {
		goto bp
	}
	aI = aH
bq:
	Fn1145(m, t+4, bD, eB, aI, bB, bB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if eC != 1 {
		goto br
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, eD, eE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	aH = bF
	goto bo
bp:
	aI = bE
	goto bq
br:
	eF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF
	m.G0 = t + 16
	goto bm
u:
	Z = bH
	k = Q
	goto j
L:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(eQ+aJ))) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + 1
	goto u
bj:
	aK = bK
	goto bk
bl:
	eP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	m.G0 = u + 16
	goto L
bs:
	d = D
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = eS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eR
	eT = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = eT
	gC = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(D))) = gC
	goto bs
av:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+bQ))))
	Z = aL
	k = eV
	goto j
i:
	Fn1147(m, c+12, l0)
	a = m.M
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if gg == 0 {
		ad = 1
		ae = F
		goto V
	}
	goto y
au:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if fB != 1 {
		goto ao
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if fC != 34 {
		goto am
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(fE)
	if fD != 1 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if cd == -1 {
		goto v
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aV != cd {
		goto M
	}
	fG = m.G0
	z = fG - 16
	m.G0 = z
	ce = *(*int32)(unsafe.Add(a, uint32(b)))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cf = ce << 1
	cg = 8
	if uint32(cg) < uint32(cf) {
		goto bt
	}
	aW = cg
bu:
	Fn28(m, z+4, ce, fH, aW)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fI != 1 {
		goto bv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn27(m, fJ, fK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = ab & 255
	if cc == 91 {
		cl = 7
		goto z
	}
	if cc == 123 {
		goto ar
	}
	Fn92(m, 1100864, 81, 1106648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = fy
	goto a
B:
	b8 = b7 & 255
	if b8 == 91 {
		b9 = 2
		goto bw
	}
	if b8 != 123 {
		goto bx
	}
	b9 = 3
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9
	ca = 20
	cb = c + ca
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = Fn1864(m, ca)
	a = m.M
	if E != 0 {
		goto by
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(fm)
	if fl != 1 {
		F = aa
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b3 == -1 {
		F = aa
		goto h
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aT != b3 {
		goto O
	}
	fo = m.G0
	y = fo - 16
	m.G0 = y
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = b4 << 1
	b6 = 8
	if uint32(b6) < uint32(b5) {
		goto bz
	}
	aU = b6
bA:
	Fn28(m, y+4, b4, fp, aU)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fq != 1 {
		goto bB
	}
	fr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn27(m, fr, fs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if Z == 0 {
		F = k
		goto h
	}
	aa = k
	goto N
D:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(eZ)
	if eY != 1 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if bR == -1 {
		goto w
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aN != bR {
		goto P
	}
	e1 = m.G0
	v = e1 - 16
	m.G0 = v
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = bS << 1
	bU = 8
	if uint32(bU) < uint32(bT) {
		goto bC
	}
	aO = bU
bD:
	Fn28(m, v+4, bS, e2, aO)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if e3 != 1 {
		goto bE
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, e4, e5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if k&255 != 91 {
		goto C
	}
	goto D
w:
	aP = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bV == aP {
		d = aP
		goto a
	}
	bW = bV
bF:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bX
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e8+bX))))
	Fn1147(m, c+12, l0)
	a = m.M
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if e9 == 1 {
		goto A
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if fa != 1 {
		b7 = w
		goto B
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if aQ == 93 {
		goto bG
	}
	if aQ == 125 {
		goto bH
	}
	if aQ == 44 {
		aa = w
		goto N
	}
	ab = w
	goto g
P:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(e7+aN))) = uint8(e0)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + 1
	goto w
bC:
	aO = bT
	goto bD
bE:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	m.G0 = v + 16
	goto P
Q:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(fc)
	if fb != 1 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if bY == -1 {
		goto x
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aR != bY {
		goto R
	}
	fe = m.G0
	x = fe - 16
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = bZ << 1
	b1 = 8
	if uint32(b1) < uint32(b0) {
		goto bI
	}
	aS = b1
bJ:
	Fn28(m, x+4, bZ, ff, aS)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if fg != 1 {
		goto bK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn27(m, fh, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	if w&255 != 91 {
		ab = w
		goto g
	}
	goto Q
bH:
	if w&255 != 123 {
		ab = w
		goto g
	}
	goto Q
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b2 != 0 {
		bW = b2
		goto bF
	}
	d = aP
	goto a
R:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fk+aR))) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aR + 1
	goto x
bI:
	aS = b0
	goto bJ
bK:
	fj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	m.G0 = x + 16
	goto R
O:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fu+aT))) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aT + 1
	F = aa
	goto h
bz:
	aU = b5
	goto bA
bB:
	ft = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	m.G0 = y + 16
	goto O
bx:
	Fn92(m, 1100864, 81, 1106632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	d = E
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fw
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fv
	fx = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fx
	gD = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(E))) = gD
	goto bL
v:
	fN = m.G0
	f = fN - 16
	m.G0 = f
	Fn1052(m, f+4, b)
	a = m.M
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fO != 0 {
		goto bM
	}
bN:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if aX == 92 {
		goto bO
	}
	if aX == 34 {
		goto bP
	}
	if uint32(aX) < 32 {
		goto bQ
	}
S:
	Fn1052(m, f+4, b)
	a = m.M
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if f0 == 0 {
		goto bN
	}
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = f1
e:
	m.G0 = f + 16
	if A != 0 {
		d = A
		goto a
	}
	Fn1147(m, c+12, l0)
	a = m.M
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if f2 != 1 {
		goto bR
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = f3
	goto a
M:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fM+aV))) = uint8(fF)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + 1
	goto v
bt:
	aW = cf
	goto bu
bv:
	fL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	m.G0 = z + 16
	goto M
bP:
	A = 0
	goto e
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16
	fX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fZ = Fn1544(m, f+4, fX, fY)
	a = m.M
	A = fZ
	goto e
bO:
	Fn1052(m, f+4, b)
	a = m.M
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if fP == 1 {
		fQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
		A = fQ
		goto e
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	switch fR + -34 {
	case 0, 13, 58, 64, 68, 76, 80, 82:
		goto S
	default:
	case 83:
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
	fS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fU = Fn1544(m, f+4, fS, fT)
	a = m.M
	A = fU
	goto e
bS:
	Fn1055(m, f+4, b)
	a = m.M
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fV != 1 {
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = fW
	goto e
bR:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if f4 != 1 {
		goto ak
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if f5 != 58 {
		goto ai
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(f7)
	if f6 != 1 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch == -1 {
		goto i
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aY != ch {
		goto T
	}
	f9 = m.G0
	B = f9 - 16
	m.G0 = B
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = ci << 1
	ck = 8
	if uint32(ck) < uint32(cj) {
		goto bT
	}
	aZ = ck
bU:
	Fn28(m, B+4, ci, ga, aZ)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if gb != 1 {
		goto bV
	}
	gc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27(m, gc, gd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gf+aY))) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aY + 1
	goto i
bT:
	aZ = cj
	goto bU
bV:
	ge = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	m.G0 = B + 16
	goto T
bW:
	d = G
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = gi
	gk = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = gk
	gE = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(G))) = gE
	goto bW
bX:
	d = H
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = gm
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = gl
	gn = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gn
	gF = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(H))) = gF
	goto bX
bY:
	d = I
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = gp
	gr = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gr
	gG = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(I))) = gG
	goto bY
bZ:
	d = J
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gs
	gu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gu
	gH = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(J))) = gH
	goto bZ
b0:
	d = K
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = gw
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gv
	gx = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gx
	gI = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(K))) = gI
	goto b0
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eh, b, ei, i, ej, ek, L, el, j, em, en, bW, eo, bX, ep, bY int32
	var eq, er, Z, es, bZ, et, N, eu, k, ev, ew, b0, ex, b1, ey, b2 int32
	var ez, eA, aa, eB, O, eC, l, eD, eE, b3, eF, b4, eG, b5, eH, eI int32
	var ab, eJ, P, eK, n, eL, eM, b6, eN, b7, eO, b8, eP, eQ, ac, b9 int32
	var e, v, eR, Q, eS, o, eT, eU, ca, eV, cb, eW, cc, eX, eY, ad int32
	var eZ, R, e0, p, e1, e2, cd, e3, ce, e4, cf, e5, e6, ae, e7, cg int32
	var e8, S, e9, q, fa, fb, ch, fc, ci, fd, cj, fe, ff, af, fg, T int32
	var fh, r, fi, fj, ck, fk, cl, fl, cm, fm, fn, ag, fo, cn, aD, fp int32
	var d, fq, ah, fr, fs, ft, fu, co, fv, fw, fx, fy, fz, B, cp, cq int32
	var cr, fA, fB, U, fC, s, fD, fE, cs, fF, ct, fG, cu, fH, fI, ai int32
	var cv, cw, a8, a9, fJ, C, D, aE, ba, fK, fL, bb, fM, E, cx, F int32
	var aF, bc, fN, fO, fP, aG, cy, fQ, fR, f, fS, aH, fT, fU, fV, fW int32
	var cz, fX, fY, fZ, aj, f0, bd, f1, G, cA, H, aI, be, f2, ak, cB int32
	var cC, al, cD, cE, cF, bf, cG, w, bg, A, cH, aJ, cI, bh, cJ, bi int32
	var bj, cK, cL, bk, aK, aL, cM, bl, aM, f3, cN, cO, cP, cQ, cR, cS int32
	var f4, f5, bm, cT, cU, cV, f6, bn, cW, cX, cY, f7, f8, cZ, bo, f9 int32
	var ga, bp, bq, c0, am, c1, aN, I, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, br, dc, dd, de, gb, gc, gd, ge, gf, gg, gh, df, dg, bs int32
	var aO, bt, bu, gi, bv, dh, aP, di, dj, gj, an, ao, V, dk, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, gk, gl, gm int32
	var gn, gp, gq, gr, dA, dB, bw, aQ, aR, dC, gs, g, gt, gu, gv, aS int32
	var gw, gx, gy, gz, dD, gA, gB, gC, ap, dE, dF, aT, gD, gE, gF, h int32
	var gG, aU, gH, gI, gJ, gK, dG, gL, gM, gN, aV, x, z, bx, dH, gO int32
	var gP, W, gQ, t, gR, gS, dI, gT, dJ, gU, dK, gV, gW, aq, dL, by int32
	var gX, J, dM, K, aW, bz, gY, dN, gZ, X, g0, u, g1, g2, dO, g3 int32
	var dP, g4, dQ, g5, g6, ar, dR, dS, Y, g7, g8, y, dT, c int32
	var dU, g9, as, bA, aX, dV, bB, ha, hb, hc, dW, hd, at, bC, aY, dX int64
	var bD, he, hf, hg, dY, hh, au, bE, aZ, dZ, bF, hi, hj, hk, d0, hl int64
	var av, bG, a0, d1, bH, hm, hn, ho, d2, hp, aw, bI, a1, d3, bJ, hq int64
	var hr, hs, d4, ht, ax, bK, a2, d5, bL, hu, hv, hw, d6, hx, ay, bM int64
	var a3, d7, bN, hy, hz, hA, d8, hB, az, bO, a4, d9, bP, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, ea, hK, aA, bQ, a5, eb, bR, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, ec, hU, aB, bS, a6, ed, bT, hV, hW, hX, ee int64
	var hY, aC, bU, a7, ef, bV, hZ, h0, h1, h2, eg int64
	_, _, _, _, _, _, _, _, _, _, _ = em, ev, eD, eL, eT, e1, fa, fi, fD, gR, g1
	eh = m.G0
	b = eh - 80
	m.G0 = b
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ei != 0 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ej == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	ek = m.G0
	L = ek - 16
	m.G0 = L
	el = *(*int32)(unsafe.Add(a, uint32(b+40)))
	j = *(*int32)(unsafe.Add(a, uint32(el)))
	dU = *(*int64)(unsafe.Add(a, _consts[18]))
	if dU != 0 {
		bB = dU
		goto x
	}
	g9 = *(*int64)(unsafe.Add(a, _consts[19]))
	as = g9
y:
	if as == -1 {
		goto z
	}
	em = 0
	bA = as + 1
	aX = *(*int64)(unsafe.Add(a, _consts[19]))
	en = base.B2i32(aX == as)
	if aX == as {
		goto A
	}
	dV = aX
B:
	*(*int64)(unsafe.Add(a, _consts[19])) = dV
	if en == 0 {
		as = aX
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bA
	bB = bA
x:
	ha = *(*int64)(unsafe.Add(a, uint32(j)))
	if bB == ha {
		goto C
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(bW)
	if bW != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = bB
E:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	Fn1703(m, b+24, L+8, 1105101, 1)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bY
	if bY != 0 {
		goto F
	}
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(eq)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
F:
	m.G0 = L + 16
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if er == 255 {
		goto h
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b+40)))
	Z = Fn1864(m, 20)
	a = m.M
	if Z != 0 {
		goto G
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return c
H:
	Fn92(m, 1100864, 81, 1107540)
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
	Fn34(m, 4, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	g8 = m.G0
	y = g8 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(y))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 79
	eg = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(eg)%64) | base.I64_extend_i32_u(y+8)
	dT = 16
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(dT)<<(uint(eg)%64) | base.I64_extend_i32_u(y)
	Fn92(m, 1050157, y+dT, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 10
	dR = b + 40
	dS = 0
	Y = Fn1864(m, 20)
	a = m.M
	if Y != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(es)
	bZ = Fn1159(m, i, 1101544, 6)
	a = m.M
	if bZ != 0 {
		c = bZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	et = m.G0
	N = et - 16
	m.G0 = N
	eu = *(*int32)(unsafe.Add(a, uint32(b+40)))
	k = *(*int32)(unsafe.Add(a, uint32(eu)))
	dW = *(*int64)(unsafe.Add(a, _consts[18]))
	if dW != 0 {
		bD = dW
		goto O
	}
	hd = *(*int64)(unsafe.Add(a, _consts[19]))
	at = hd
P:
	if at == -1 {
		goto Q
	}
	ev = 0
	bC = at + 1
	aY = *(*int64)(unsafe.Add(a, _consts[19]))
	ew = base.B2i32(aY == at)
	if aY == at {
		goto R
	}
	dX = aY
S:
	*(*int64)(unsafe.Add(a, _consts[19])) = dX
	if ew == 0 {
		at = aY
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bC
	bD = bC
O:
	he = *(*int64)(unsafe.Add(a, uint32(k)))
	if bD == he {
		goto T
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(N)+15)) = uint8(b0)
	if b0 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = bD
V:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	Fn1703(m, b+24, N+8, 1105116, 1)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b2 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b2
	if b2 != 0 {
		goto W
	}
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(ez)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
W:
	m.G0 = N + 16
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eA == 255 {
		goto X
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b+40)))
	aa = Fn1864(m, 20)
	a = m.M
	if aa != 0 {
		goto Y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1598(m, 0, L+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dV = bA
	goto B
C:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bX == -1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bX + 1
	goto E
aa:
	c = Z
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = hc
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	goto aa
ab:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1598(m, 0, N+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dX = bC
	goto S
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b1 == -1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1 + 1
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	eB = m.G0
	O = eB - 16
	m.G0 = O
	eC = *(*int32)(unsafe.Add(a, uint32(b+40)))
	l = *(*int32)(unsafe.Add(a, uint32(eC)))
	dY = *(*int64)(unsafe.Add(a, _consts[18]))
	if dY != 0 {
		bF = dY
		goto ac
	}
	hh = *(*int64)(unsafe.Add(a, _consts[19]))
	au = hh
ad:
	if au == -1 {
		goto ae
	}
	eD = 0
	bE = au + 1
	aZ = *(*int64)(unsafe.Add(a, _consts[19]))
	eE = base.B2i32(aZ == au)
	if aZ == au {
		goto af
	}
	dZ = aZ
ag:
	*(*int64)(unsafe.Add(a, _consts[19])) = dZ
	if eE == 0 {
		au = aZ
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bE
	bF = bE
ac:
	hi = *(*int64)(unsafe.Add(a, uint32(l)))
	if bF == hi {
		goto ah
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(eF)
	*(*uint8)(unsafe.Add(a, uint32(O)+15)) = uint8(b3)
	if b3 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = bF
aj:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = l
	Fn1703(m, b+24, O+8, 1105099, 1)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b5 = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b5
	if b5 != 0 {
		goto ak
	}
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
ak:
	m.G0 = O + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eI == 255 {
		goto al
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ab = Fn1864(m, 20)
	a = m.M
	if ab != 0 {
		goto am
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	c = aa
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	goto an
ao:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn1598(m, 0, O+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dZ = bE
	goto ag
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b4 == -1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b4 + 1
	goto aj
al:
	if l2 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	eJ = m.G0
	P = eJ - 16
	m.G0 = P
	eK = *(*int32)(unsafe.Add(a, uint32(b+40)))
	n = *(*int32)(unsafe.Add(a, uint32(eK)))
	d0 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d0 != 0 {
		bH = d0
		goto aq
	}
	hl = *(*int64)(unsafe.Add(a, _consts[19]))
	av = hl
ar:
	if av == -1 {
		goto as
	}
	eL = 0
	bG = av + 1
	a0 = *(*int64)(unsafe.Add(a, _consts[19]))
	eM = base.B2i32(a0 == av)
	if a0 == av {
		goto at
	}
	d1 = a0
au:
	*(*int64)(unsafe.Add(a, _consts[19])) = d1
	if eM == 0 {
		av = a0
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bG
	bH = bG
aq:
	hm = *(*int64)(unsafe.Add(a, uint32(n)))
	if bH == hm {
		goto av
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(b6)
	if b6 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = bH
ax:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	Fn1703(m, b+24, P+8, 1105117, 1)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b8 = eO + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b8
	if b8 != 0 {
		goto ay
	}
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
ay:
	m.G0 = P + 16
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eQ == 255 {
		goto az
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ac = Fn1864(m, 20)
	a = m.M
	if ac != 0 {
		goto aA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	c = ab
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = hk
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	goto aB
ap:
	b9 = 1
	e = l1
	v = 0
aC:
	if b9&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	eR = m.G0
	Q = eR - 16
	m.G0 = Q
	eS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	o = *(*int32)(unsafe.Add(a, uint32(eS)))
	d2 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d2 != 0 {
		bJ = d2
		goto aD
	}
	hp = *(*int64)(unsafe.Add(a, _consts[19]))
	aw = hp
aE:
	if aw == -1 {
		goto aF
	}
	eT = 0
	bI = aw + 1
	a1 = *(*int64)(unsafe.Add(a, _consts[19]))
	eU = base.B2i32(a1 == aw)
	if a1 == aw {
		goto aG
	}
	d3 = a1
aH:
	*(*int64)(unsafe.Add(a, _consts[19])) = d3
	if eU == 0 {
		aw = a1
		goto aE
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bI
	bJ = bI
aD:
	hq = *(*int64)(unsafe.Add(a, uint32(o)))
	if bJ == hq {
		goto aI
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(ca)
	if ca != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = bJ
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	Fn1703(m, b+24, Q+8, 1105101, 1)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cc = eW + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cc
	if cc != 0 {
		goto aL
	}
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
aL:
	m.G0 = Q + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if eY == 255 {
		goto i
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ad = Fn1864(m, 20)
	a = m.M
	if ad != 0 {
		goto aM
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, P+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	d1 = bG
	goto au
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if b7 == -1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b7 + 1
	goto ax
az:
	c = 0
	goto a
aO:
	c = ac
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	gZ = m.G0
	X = gZ - 16
	m.G0 = X
	g0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	u = *(*int32)(unsafe.Add(a, uint32(g0)))
	ee = *(*int64)(unsafe.Add(a, _consts[18]))
	if ee != 0 {
		bV = ee
		goto aQ
	}
	hY = *(*int64)(unsafe.Add(a, _consts[19]))
	aC = hY
aR:
	if aC == -1 {
		goto aS
	}
	g1 = 0
	bU = aC + 1
	a7 = *(*int64)(unsafe.Add(a, _consts[19]))
	g2 = base.B2i32(a7 == aC)
	if a7 == aC {
		goto aT
	}
	ef = a7
aU:
	*(*int64)(unsafe.Add(a, _consts[19])) = ef
	if g2 == 0 {
		aC = a7
		goto aR
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bU
	bV = bU
aQ:
	hZ = *(*int64)(unsafe.Add(a, uint32(u)))
	if bV == hZ {
		goto aV
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(g3)
	*(*uint8)(unsafe.Add(a, uint32(X)+15)) = uint8(dO)
	if dO != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(u))) = bV
aX:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = u
	Fn1703(m, b+24, X+8, 1105117, 1)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dQ = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dQ
	if dQ != 0 {
		goto aY
	}
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(g5)
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
aY:
	m.G0 = X + 16
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g6 != 255 {
		goto aZ
	}
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	eZ = m.G0
	R = eZ - 16
	m.G0 = R
	e0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	p = *(*int32)(unsafe.Add(a, uint32(e0)))
	d4 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d4 != 0 {
		bL = d4
		goto a0
	}
	ht = *(*int64)(unsafe.Add(a, _consts[19]))
	ax = ht
a1:
	if ax == -1 {
		goto a2
	}
	e1 = 0
	bK = ax + 1
	a2 = *(*int64)(unsafe.Add(a, _consts[19]))
	e2 = base.B2i32(a2 == ax)
	if a2 == ax {
		goto a3
	}
	d5 = a2
a4:
	*(*int64)(unsafe.Add(a, _consts[19])) = d5
	if e2 == 0 {
		ax = a2
		goto a1
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bK
	bL = bK
a0:
	hu = *(*int64)(unsafe.Add(a, uint32(p)))
	if bL == hu {
		goto a5
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(R)+15)) = uint8(cd)
	if cd != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = bL
a7:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = p
	Fn1703(m, b+24, R+8, 1105100, 1)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cf
	if cf != 0 {
		goto a8
	}
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
a8:
	m.G0 = R + 16
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if e6 == 255 {
		goto a9
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ae = Fn1864(m, 20)
	a = m.M
	if ae != 0 {
		goto ba
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn1598(m, 0, Q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	d3 = bI
	goto aH
aI:
	cb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cb == -1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cb + 1
	goto aK
bc:
	c = ad
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(ad)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	goto bc
bd:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn1598(m, 0, R+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	d5 = bK
	goto a4
a5:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ce == -1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ce + 1
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e7 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e7)
	cg = Fn1159(m, i, 1101649, 5)
	a = m.M
	if cg != 0 {
		c = cg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e8 = m.G0
	S = e8 - 16
	m.G0 = S
	e9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	q = *(*int32)(unsafe.Add(a, uint32(e9)))
	d6 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d6 != 0 {
		bN = d6
		goto be
	}
	hx = *(*int64)(unsafe.Add(a, _consts[19]))
	ay = hx
bf:
	if ay == -1 {
		goto bg
	}
	fa = 0
	bM = ay + 1
	a3 = *(*int64)(unsafe.Add(a, _consts[19]))
	fb = base.B2i32(a3 == ay)
	if a3 == ay {
		goto bh
	}
	d7 = a3
bi:
	*(*int64)(unsafe.Add(a, _consts[19])) = d7
	if fb == 0 {
		ay = a3
		goto bf
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bM
	bN = bM
be:
	hy = *(*int64)(unsafe.Add(a, uint32(q)))
	if bN == hy {
		goto bj
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(fc)
	*(*uint8)(unsafe.Add(a, uint32(S)+15)) = uint8(ch)
	if ch != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = bN
bl:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = q
	Fn1703(m, b+24, S+8, 1105116, 1)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cj = fd + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cj
	if cj != 0 {
		goto bm
	}
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(fe)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
bm:
	m.G0 = S + 16
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ff == 255 {
		goto bn
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b+40)))
	af = Fn1864(m, 20)
	a = m.M
	if af != 0 {
		goto bo
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	c = ae
	goto a
ba:
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = hw
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	goto bp
bq:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn1598(m, 0, S+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	d7 = bM
	goto bi
bj:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ci == -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ci + 1
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	fg = m.G0
	T = fg - 16
	m.G0 = T
	fh = *(*int32)(unsafe.Add(a, uint32(b+40)))
	r = *(*int32)(unsafe.Add(a, uint32(fh)))
	d8 = *(*int64)(unsafe.Add(a, _consts[18]))
	if d8 != 0 {
		bP = d8
		goto br
	}
	hB = *(*int64)(unsafe.Add(a, _consts[19]))
	az = hB
bs:
	if az == -1 {
		goto bt
	}
	fi = 0
	bO = az + 1
	a4 = *(*int64)(unsafe.Add(a, _consts[19]))
	fj = base.B2i32(a4 == az)
	if a4 == az {
		goto bu
	}
	d9 = a4
bv:
	*(*int64)(unsafe.Add(a, _consts[19])) = d9
	if fj == 0 {
		az = a4
		goto bs
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bO
	bP = bO
br:
	hC = *(*int64)(unsafe.Add(a, uint32(r)))
	if bP == hC {
		goto bw
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(T)+15)) = uint8(ck)
	if ck != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = bP
by:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = r
	Fn1703(m, b+24, T+8, 1105100, 1)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cm
	if cm != 0 {
		goto bz
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(fm)
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
bz:
	m.G0 = T + 16
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fn == 255 {
		goto bA
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ag = Fn1864(m, 20)
	a = m.M
	if ag != 0 {
		goto bB
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	c = af
	goto a
bo:
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	goto bC
bD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn1598(m, 0, T+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	d9 = bO
	goto bv
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cl == -1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cl + 1
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	fo = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(fo)
	cn = 16
	aD = b + cn
	hF = *(*int64)(unsafe.Add(a, uint32(e)))
	hG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	fp = m.G0
	d = fp - cn
	m.G0 = d
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if fq == 1 {
		goto bE
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if fr == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	Fn1734(m, d, d+8, 1105101, 1)
	a = m.M
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fs == 255 {
		goto j
	}
	hH = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hH
	ft = Fn1550(m, d+8)
	a = m.M
	B = ft
c:
	m.G0 = d + 16
	if B != 0 {
		c = B
		goto a
	}
	cp = 16
	cq = Fn1288(m, b+cp, e+cp)
	a = m.M
	if cq != 0 {
		c = cq
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr&1 != 0 {
		goto M
	}
	if cr&65280 == 0 {
		goto k
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fA
	fB = m.G0
	U = fB - 16
	m.G0 = U
	fC = *(*int32)(unsafe.Add(a, uint32(b+40)))
	s = *(*int32)(unsafe.Add(a, uint32(fC)))
	ea = *(*int64)(unsafe.Add(a, _consts[18]))
	if ea != 0 {
		bR = ea
		goto bF
	}
	hK = *(*int64)(unsafe.Add(a, _consts[19]))
	aA = hK
bG:
	if aA == -1 {
		goto bH
	}
	fD = 0
	bQ = aA + 1
	a5 = *(*int64)(unsafe.Add(a, _consts[19]))
	fE = base.B2i32(a5 == aA)
	if a5 == aA {
		goto bI
	}
	eb = a5
bJ:
	*(*int64)(unsafe.Add(a, _consts[19])) = eb
	if fE == 0 {
		aA = a5
		goto bG
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bQ
	bR = bQ
bF:
	hL = *(*int64)(unsafe.Add(a, uint32(s)))
	if bR == hL {
		goto bK
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(fF)
	*(*uint8)(unsafe.Add(a, uint32(U)+15)) = uint8(cs)
	if cs != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = bR
bM:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = s
	Fn1703(m, b+24, U+8, 1105084, 1)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = fG + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cu
	if cu != 0 {
		goto bN
	}
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
bN:
	m.G0 = U + 16
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fI == 255 {
		goto k
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ai = Fn1864(m, 20)
	a = m.M
	if ai != 0 {
		goto bO
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	c = ag
	goto a
bB:
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	goto bP
bE:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fu = 2
	*(*uint8)(unsafe.Add(a, uint32(aD)+1)) = uint8(fu)
	co = Fn1159(m, ah, 1101644, 5)
	a = m.M
	if co != 0 {
		B = co
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	Fn1734(m, d, d+8, 1105116, 1)
	a = m.M
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fv != 255 {
		hI = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = hI
		fw = Fn1550(m, d+8)
		a = m.M
		B = fw
		goto c
	}
	if hF == 1 {
		fx = Fn1177(m, ah, hG)
		a = m.M
		B = fx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	Fn1734(m, d, d+8, 1105095, 4)
	a = m.M
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fy == 255 {
		B = 0
		goto c
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hJ
	fz = Fn1550(m, d+8)
	a = m.M
	B = fz
	goto c
k:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cv < 0 {
		goto bQ
	}
	cw = 3
bR:
	switch cw {
	default:
	case 1:
		goto bS
	case 2:
		goto bT
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		goto bW
	case 6:
		goto bX
	case 7:
		goto bY
	case 8:
		goto bZ
	case 9:
		goto b0
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	by = b + 40
	gX = m.G0
	J = gX - 16
	m.G0 = J
	dM = 1
	if by&dM == dL {
		goto b1
	}
	K = int32(uint32(by) >> 1)
	if K == 0 {
		bz = dM
		goto l
	}
	aW = Fn1864(m, K)
	a = m.M
	if aW == 0 {
		goto b2
	}
	if K == 0 {
		bz = aW
		goto l
	}
	base.MemoryCopy(m, aW, int32(1060849), K)
	bz = aW
l:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
b3:
	gY = Fn1554(m, J+4)
	a = m.M
	m.G0 = J + 16
	c = gY
	goto a
b4:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn1598(m, 0, U+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	eb = bQ
	goto bJ
bK:
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ct == -1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ct + 1
	goto bM
b5:
	c = ai
	goto a
bO:
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto b5
m:
	dN = e + 48
	if dN != l1+l2*48 {
		b9 = 0
		e = dN
		v = bx
		goto aC
	}
	goto aP
d:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dH&1 != 0 {
		goto H
	}
	if dH&65280 == 0 {
		goto m
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	gP = m.G0
	W = gP - 16
	m.G0 = W
	gQ = *(*int32)(unsafe.Add(a, uint32(b+40)))
	t = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ec = *(*int64)(unsafe.Add(a, _consts[18]))
	if ec != 0 {
		bT = ec
		goto b6
	}
	hU = *(*int64)(unsafe.Add(a, _consts[19]))
	aB = hU
b7:
	if aB == -1 {
		goto b8
	}
	gR = 0
	bS = aB + 1
	a6 = *(*int64)(unsafe.Add(a, _consts[19]))
	gS = base.B2i32(a6 == aB)
	if a6 == aB {
		goto b9
	}
	ed = a6
ca:
	*(*int64)(unsafe.Add(a, _consts[19])) = ed
	if gS == 0 {
		aB = a6
		goto b7
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = bS
	bT = bS
b6:
	hV = *(*int64)(unsafe.Add(a, uint32(t)))
	if bT == hV {
		goto cb
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(gT)
	*(*uint8)(unsafe.Add(a, uint32(W)+15)) = uint8(dI)
	if dI != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = bT
cd:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = t
	Fn1703(m, b+24, W+8, 1105084, 1)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = gU + -1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dK
	if dK != 0 {
		goto ce
	}
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(gV)
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
ce:
	m.G0 = W + 16
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if gW == 255 {
		goto m
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b+40)))
	aq = Fn1864(m, 20)
	a = m.M
	if aq != 0 {
		goto cf
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if x != 0 {
		c = x
		goto a
	}
	bx = z
	goto d
b0:
	aT = b + 8
	gD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gF = m.G0
	h = gF - 16
	m.G0 = h
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if gG == 1 {
		goto cg
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	if gH == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	Fn1734(m, h, h+8, 1105101, 1)
	a = m.M
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gI == 255 {
		goto n
	}
	hS = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hS
	gJ = Fn1550(m, h+8)
	a = m.M
	aV = gJ
e:
	m.G0 = h + 16
	x = aV
	z = v
	goto b
bZ:
	cZ = 0
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo == cZ {
		bp = v
		bq = cZ
		goto ch
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bp = f9
	bq = ga
ch:
	if bq == 0 {
		bx = bp
		goto d
	}
	c0 = 0
	am = bo
	c1 = base.B2i32(bo != c0)
	aN = c0
	I = bp
	c2 = bq
ci:
	if c1&1 == 0 {
		goto I
	}
	if aN == 0 {
		goto cj
	}
	aO = aN
	bt = I
	bu = am
ck:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+314)))
	if uint32(gi) <= uint32(bt) {
		goto cl
	}
	an = aO
	ao = bt
	V = bu
cm:
	if V != 0 {
		goto cn
	}
	bw = an
	aQ = ao + 1
o:
	aR = b + 8
	dC = an + ao*12 + 180
	gs = m.G0
	g = gs - 16
	m.G0 = g
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if gt == 1 {
		goto co
	}
	gu = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if gw == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aS
	Fn1734(m, g, g+8, 1105101, 1)
	a = m.M
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gx == 255 {
		goto p
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hQ
	gy = Fn1550(m, g+8)
	a = m.M
	ap = gy
f:
	m.G0 = g + 16
	if ap != 0 {
		c = ap
		goto a
	}
	dE = 0
	dF = c2 + -1
	if dF == dE {
		bx = aQ
		goto d
	}
	am = dE
	c1 = 1
	aN = bw
	I = aQ
	c2 = dF
	goto ci
bY:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bm != 0 {
		goto cp
	}
	cT = 0
	bn = cT
	cW = cT
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	cX = b + 24
	Fn1153(m, cX, b+40)
	a = m.M
	cY = Fn1162(m, b+8, cX)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f7 == 0 {
		x = cY
		z = v
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, f8)
	a = m.M
	x = cY
	z = v
	goto b
bX:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aM != 0 {
		goto cr
	}
	cN = bl
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	cP = 0
	cQ = base.B2i32(aM != cP)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	cR = b + 24
	Fn1152(m, cR, b+40)
	a = m.M
	cS = Fn1161(m, b+8, 1102623, cR)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f4 == cP {
		x = cS
		z = v
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1868(m, f5)
	a = m.M
	x = cS
	z = v
	goto b
bW:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ak != 0 {
		goto ct
	}
	bk = 0
	aK = 4
	aL = v
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	cM = Fn1161(m, b+8, 1102627, b+40)
	a = m.M
	if ak == 0 {
		x = cM
		z = aL
		goto b
	}
	Fn1868(m, aK)
	a = m.M
	x = cM
	z = aL
	goto b
bV:
	f0 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f0)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	bd = b + 40
	f1 = m.G0
	G = f1 - 16
	m.G0 = G
	cA = 1
	if bd&cA == 0 {
		goto cu
	}
	H = int32(uint32(bd) >> 1)
	if H == 0 {
		be = cA
		goto r
	}
	aI = Fn1864(m, H)
	a = m.M
	if aI == 0 {
		goto cv
	}
	if H == 0 {
		be = aI
		goto r
	}
	base.MemoryCopy(m, aI, int32(1060849), H)
	be = aI
r:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
cw:
	f2 = Fn1554(m, G+4)
	a = m.M
	m.G0 = G + 16
	c = f2
	goto a
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24
	fO = Fn237(m, e+32, b+40)
	a = m.M
	if fO != 0 {
		goto L
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = b + 8
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fR = m.G0
	f = fR - 16
	m.G0 = f
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if fS == 1 {
		goto cx
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if fT == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aH
	Fn1734(m, f, f+8, 1105101, 1)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fU == 255 {
		goto s
	}
	hO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hO
	fV = Fn1550(m, f+8)
	a = m.M
	aj = fV
g:
	m.G0 = f + 16
	if fP == 0 {
		x = aj
		z = v
		goto b
	}
	Fn1868(m, cy)
	a = m.M
	x = aj
	z = v
	goto b
bT:
	fL = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fL)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	bb = b + 40
	fM = m.G0
	E = fM - 16
	m.G0 = E
	cx = 1
	if bb&cx == 0 {
		goto cy
	}
	F = int32(uint32(bb) >> 1)
	if F == 0 {
		bc = cx
		goto t
	}
	aF = Fn1864(m, F)
	a = m.M
	if aF == 0 {
		goto cz
	}
	if F == 0 {
		bc = aF
		goto t
	}
	base.MemoryCopy(m, aF, int32(1060849), F)
	bc = aF
t:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
cA:
	fN = Fn1554(m, E+4)
	a = m.M
	m.G0 = E + 16
	c = fN
	goto a
bS:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(349))<<32 | base.I64_extend_i32_u(b+24)
	a9 = b + 40
	fJ = m.G0
	C = fJ - 16
	m.G0 = C
	if a9&a8 == 0 {
		goto cB
	}
	D = int32(uint32(a9) >> 1)
	if D == 0 {
		ba = a8
		goto u
	}
	aE = Fn1864(m, D)
	a = m.M
	if aE == 0 {
		goto cC
	}
	if D == 0 {
		ba = aE
		goto u
	}
	base.MemoryCopy(m, aE, int32(1060849), D)
	ba = aE
u:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = D
cD:
	fK = Fn1554(m, C+4)
	a = m.M
	m.G0 = C + 16
	c = fK
	goto a
bQ:
	cw = cv ^ -2147483648
	goto bR
cC:
	Fn27(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn38(m, C+4, 1060849, a9)
	a = m.M
	goto cD
cz:
	Fn27(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn38(m, E+4, 1060849, bb)
	a = m.M
	goto cA
cx:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fW = 2
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(fW)
	cz = Fn1159(m, aH, 1102612, 7)
	a = m.M
	if cz != 0 {
		aj = cz
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aH
	Fn1734(m, f, f+8, 1105116, 1)
	a = m.M
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fX != 255 {
		hP = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = hP
		fY = Fn1550(m, f+8)
		a = m.M
		aj = fY
		goto g
	}
	fZ = Fn1159(m, aH, cy, fQ)
	a = m.M
	aj = fZ
	goto g
cv:
	Fn27(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	Fn38(m, G+4, 1060849, bd)
	a = m.M
	goto cw
ct:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cC = ak << 2
	al = Fn1865(m, cC)
	a = m.M
	if al == 0 {
		goto K
	}
	cD = (ak + -1) & 268435455
	cE = cD + 1
	cF = 7
	bf = cE & cF
	if uint32(cD) < uint32(cF) {
		cI = cB
		bh = 0
		goto cE
	}
	cG = cE & 536870904
	w = cB
	bg = 0
cF:
	A = al + bg<<2
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = w + 112
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = w + 96
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = w + 80
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = w + 64
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w + 48
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = w + 32
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	cH = w + 128
	aJ = bg + 8
	if aJ != cG {
		w = cH
		bg = aJ
		goto cF
	}
	if bf == 0 {
		bk = aJ
		aK = al
		aL = cG
		goto q
	}
	cI = cH
	bh = aJ
cE:
	cJ = bh + bf
	bi = cI
	bj = al + bh<<2
	cK = bf
cG:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi
	cL = cK + -1
	if cL != 0 {
		bi = bi + 16
		bj = bj + 4
		cK = cL
		goto cG
	}
	bk = cJ
	aK = al
	aL = cJ
	goto q
cr:
	cN = f3
	goto cs
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bn = 1
	cW = f6
	goto cq
cj:
	c3 = 0
	if I == c3 {
		bs = am
		goto v
	}
	c4 = I & 7
	if c4 == 0 {
		br = am
		dc = I
		goto cH
	}
	c5 = am
	c6 = I
	c7 = c4
cI:
	c8 = -1
	c9 = c6 + c8
	da = *(*int32)(unsafe.Add(a, uint32(c5)+320))
	db = c7 + c8
	if db != 0 {
		c5 = da
		c6 = c9
		c7 = db
		goto cI
	}
	br = da
	dc = c9
cH:
	if uint32(I) < 8 {
		bs = br
		goto v
	}
	dd = br
	de = dc
cJ:
	gb = *(*int32)(unsafe.Add(a, uint32(dd)+320))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+320))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+320))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+320))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+320))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+320))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+320))
	df = *(*int32)(unsafe.Add(a, uint32(gh)+320))
	dg = de + -8
	if dg != 0 {
		dd = df
		de = dg
		goto cJ
	}
	bs = df
v:
	aO = bs
	bt = c3
	bu = 0
	goto ck
cl:
	bv = aO
	dh = bu
cK:
	aP = *(*int32)(unsafe.Add(a, uint32(bv)+176))
	if aP == 0 {
		goto J
	}
	di = dh + 1
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+312)))
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+314)))
	if uint32(gj) <= uint32(dj) {
		bv = aP
		dh = di
		goto cK
	}
	an = aP
	ao = dj
	V = di
	goto cm
cn:
	dk = an + ao<<2 + 324
	dl = V & 7
	if dl != 0 {
		goto cL
	}
	du = dk
	dv = V
	dw = aN
cM:
	dx = 0
	if uint32(V) < 8 {
		bw = dw
		aQ = dx
		goto o
	}
	dy = du
	dz = dv
cN:
	gk = *(*int32)(unsafe.Add(a, uint32(dy)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+320))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+320))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+320))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+320))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+320))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+320))
	dA = *(*int32)(unsafe.Add(a, uint32(gr)+320))
	dB = dz + -8
	if dB != 0 {
		dy = dA + 320
		dz = dB
		goto cN
	}
	bw = dA
	aQ = dx
	goto o
cL:
	dm = dk
	dn = V
	do = dl
cO:
	dp = -1
	dq = dn + dp
	dr = *(*int32)(unsafe.Add(a, uint32(dm)))
	ds = dr + 320
	dt = do + dp
	if dt != 0 {
		dm = ds
		dn = dq
		do = dt
		goto cO
	}
	du = ds
	dv = dq
	dw = dr
	goto cM
co:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gz = 2
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(gz)
	dD = Fn1159(m, aS, gv, gu)
	a = m.M
	if dD != 0 {
		ap = dD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aS
	Fn1734(m, g, g+8, 1105116, 1)
	a = m.M
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gA != 255 {
		hR = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = hR
		gB = Fn1550(m, g+8)
		a = m.M
		ap = gB
		goto f
	}
	gC = Fn1158(m, an+ao<<4, aS)
	a = m.M
	ap = gC
	goto f
cg:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = 2
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(gK)
	dG = Fn1159(m, aU, 1101356, 15)
	a = m.M
	if dG != 0 {
		aV = dG
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aU
	Fn1734(m, h, h+8, 1105116, 1)
	a = m.M
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gL != 255 {
		hT = *(*int64)(unsafe.Add(a, uint32(h)))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = hT
		gM = Fn1550(m, h+8)
		a = m.M
		aV = gM
		goto e
	}
	gN = Fn1159(m, aU, gD, gE)
	a = m.M
	aV = gN
	goto e
cP:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	Fn1598(m, 0, W+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ed = bS
	goto ca
cb:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dJ == -1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dJ + 1
	goto cd
cQ:
	c = aq
	goto a
cf:
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = hX
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	goto cQ
b2:
	Fn27(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn38(m, J+4, 1060849, by)
	a = m.M
	goto b3
cR:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn1598(m, 0, X+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ef = bU
	goto aU
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dP == -1 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dP + 1
	goto aX
aZ:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b+40)))
	ar = Fn1864(m, 20)
	a = m.M
	if ar != 0 {
		goto cS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	c = ar
	goto a
cS:
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = h1
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto cT
cU:
	c = Y
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dS
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dS
	g7 = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = g7
	h2 = *(*int64)(unsafe.Add(a, uint32(dR)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = h2
	goto cU
}
func Fn1521(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var hj, b, hk, h, C, an, r, cv, D, v, cw, cx, cy, cz, f, cA int32
	var cB, cC, cD, cE, cF, cG, j, cH, cI, cJ, cK, g, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, hl, hm, hn, E, F, G, ao int32
	var H, cY, cZ, a7, c0, a8, c1, a9, c2, ba, c3, c4, c5, c6, c7, c8 int32
	var bb, bc, bd, be, c9, da, db, dc, dd, de, df, dg, dh, ap, di, dj int32
	var dk, dl, aq, bf, dm, dn, do, dp, dq, dr, ds, dt, ar, du, d, i int32
	var k, dv, ho, hp, as, bg, I, dw, dx, bh, dy, dz, at, au, dA, av int32
	var hq, dB, dC, hr, hs, ht, bi, bj, J, aw, bk, dD, dE, dF, dG, hu int32
	var hv, bl, K, dH, dI, dJ, dK, hw, ax, bm, hx, hy, dL, hz, dM, L int32
	var dN, dO, bn, dP, dQ, ay, az, dR, aA, hA, dS, dT, hB, hC, hD, bo int32
	var bp, N, aB, bq, dU, dV, dW, dX, hE, hF, br, O, dY, dZ, d0, d1 int32
	var hG, aC, bs, hH, hI, bt, hJ, d2, hK, bu, d3, d4, d5, d6, P, d7 int32
	var d8, bv, d9, ea, aD, aE, eb, aF, hL, ec, ed, hM, hN, hO, bw, bx int32
	var Q, aG, by, ee, ef, eg, eh, hP, hQ, bz, R, ei, ej, ek, el, hR int32
	var aH, bA, hS, hT, hU, em, s, S, hV, hW, en, w, eo, ep, bB, eq int32
	var er, aI, aJ, es, aK, hX, et, eu, hY, hZ, h0, bC, bD, T, aL, bE int32
	var ev, ew, ex, ey, h1, h2, bF, U, ez, eA, eB, eC, h3, aM, bG, h4 int32
	var h5, bH, h6, h7, h8, aN, bI, eD, eE, h9, ia, ib, eF, t, V, ic int32
	var id, eG, eH, ie, ig, l int32
	var aO, aP, bJ, e, aQ, n, eI, x, eJ, eK, eL, eM, W, eN, eO, eP int64
	var bK, eQ, o, eR, eS, eT, eU, eV, X, eW, eX, eY, bL, eZ, e0, ih int64
	var bM, ii, aR, e1, bN, bO, e2, y, e3, e4, e5, e6, Y, e7, e8, e9 int64
	var bP, fa, fb, fc, fd, fe, ff, Z, fg, fh, fi, bQ, fj, fk, ij, bR int64
	var ik, aS, fl, bS, bT, fm, fn, fo, fp, fq, aa, fr, fs, ft, bU, fu int64
	var fv, fw, fx, fy, fz, ab, fA, fB, fC, bV, fD, fE, il, bW, im, aT int64
	var fF, bX, bY, aU, aV, aW, fG, p, fH, u, fI, fJ, fK, fL, ac, fM int64
	var fN, fO, bZ, fP, q, fQ, fR, fS, fT, fU, ad, fV, fW, fX, b0, fY int64
	var fZ, in, b1, io, aX, f0, b2, b3, f1, z, f2, f3, f4, f5, ae, f6 int64
	var f7, f8, b4, f9, ga, gb, gc, gd, ge, af, gf, gg, gh, b5, gi, gj int64
	var ip, b6, iq, aY, gk, b7, b8, gl, gm, gn, gp, gq, ag, gr, gs, gt int64
	var b9, gu, gv, gw, gx, gy, gz, ah, gA, gB, gC, ca, gD, gE, ir, cb int64
	var is, aZ, gF, cc, cd, a0, a1, a2, it, gG, gH, gI, gJ, gK, gL, ai int64
	var A, aj, a3, gM, gN, gO, gP, ce, gQ, cf, ak, cg, ch, ci, cj, ck int64
	var gR, gS, a4, cl, gT, cm, a5, gU, cn, gV, a6, gW, gX, al, B, am int64
	var gY, gZ, g0, g1, co, g2, cp, g3, g4, g5, cq, g6, cr, cs, ct, g7 int64
	var g8, cu, g9, ha, c, hb, hc, hd, he, hf, hg, hh, hi int64
	_ = hl
	hj = m.G0
	b = hj - 288
	m.G0 = b
	aO = base.I64_reinterpret_f64(l0)
	aP = aO & 4503599627370495
	if 0 <= aO {
		h = 0
		goto o
	}
	hk = 45
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(hk)
	h = 1
o:
	C = base.I32_wrap_i64(int64(uint64(aO)>>52)) & 2047
	if aP != 0 {
		goto p
	}
	if C == 0 {
		goto q
	}
p:
	an = base.B2i32(aP != 0) | base.B2i32(uint32(C) < 2)
	if C != 0 {
		goto r
	}
	bJ = aP
s:
	e = bJ << 2
	aQ = bJ & 1
	if C != 0 {
		goto t
	}
	r = -1076
u:
	if -1 < r {
		goto v
	}
	cv = b + 272
	D = int32(uint32(r*-732923)>>20) - base.B2i32(r != -1)
	v = D + r
	cw = v << 4
	n = *(*int64)(unsafe.Add(a, uint32(1108768-cw)))
	eI = 0
	x = e | 2
	eJ = 4294967295
	eK = x & eJ
	eL = n & eJ
	eM = eK * eL
	W = 32
	eN = int64(uint64(x) >> (uint(W) % 64))
	eO = eN * eL
	eP = int64(uint64(n) >> (uint(W) % 64))
	bK = eO + eK*eP
	eQ = eM + bK<<(uint(W)%64)
	*(*int64)(unsafe.Add(a, uint32(cv))) = eQ
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = eN*eP + (base.I64_extend_i32_u(base.B2i32(uint64(bK) < uint64(eO)))<<(uint(W)%64) | int64(uint64(bK)>>(uint(W)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(eQ) < uint64(eM))) + (eI*n + x*eI)
	cx = b + 256
	o = *(*int64)(unsafe.Add(a, uint32(1108776-cw)))
	eR = 0
	eS = 4294967295
	eT = x & eS
	eU = o & eS
	eV = eT * eU
	X = 32
	eW = int64(uint64(x) >> (uint(X) % 64))
	eX = eW * eU
	eY = int64(uint64(o) >> (uint(X) % 64))
	bL = eX + eT*eY
	eZ = eV + bL<<(uint(X)%64)
	*(*int64)(unsafe.Add(a, uint32(cx))) = eZ
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = eW*eY + (base.I64_extend_i32_u(base.B2i32(uint64(bL) < uint64(eX)))<<(uint(X)%64) | int64(uint64(bL)>>(uint(X)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(eZ) < uint64(eV))) + (eR*o + x*eR)
	cy = b + 240
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+256))
	bM = e0 + ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aR = ii + base.I64_extend_i32_u(base.B2i32(uint64(bM) < uint64(e0)))
	cz = 64
	f = (D-int32(uint32(v*65891505)>>19)+124)&127 ^ cz
	if f&cz != 0 {
		goto w
	}
	if f == 0 {
		bN = bM
		bO = aR
		goto f
	}
	e1 = base.I64_extend_i32_u(f)
	bN = aR<<(uint(base.I64_extend_i32_u(0-f))%64) | int64(uint64(bM)>>(uint(e1)%64))
	bO = int64(uint64(aR) >> (uint(e1) % 64))
f:
	*(*int64)(unsafe.Add(a, uint32(cy))) = bN
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = bO
	cA = b + 176
	e2 = 0
	y = e + base.I64_extend_i32_s(an^-1)
	e3 = 4294967295
	e4 = y & e3
	e5 = n & e3
	e6 = e4 * e5
	Y = 32
	e7 = int64(uint64(y) >> (uint(Y) % 64))
	e8 = e7 * e5
	e9 = int64(uint64(n) >> (uint(Y) % 64))
	bP = e8 + e4*e9
	fa = e6 + bP<<(uint(Y)%64)
	*(*int64)(unsafe.Add(a, uint32(cA))) = fa
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = e7*e9 + (base.I64_extend_i32_u(base.B2i32(uint64(bP) < uint64(e8)))<<(uint(Y)%64) | int64(uint64(bP)>>(uint(Y)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fa) < uint64(e6))) + (e2*n + y*e2)
	cB = b + 160
	fb = 0
	fc = 4294967295
	fd = y & fc
	fe = o & fc
	ff = fd * fe
	Z = 32
	fg = int64(uint64(y) >> (uint(Z) % 64))
	fh = fg * fe
	fi = int64(uint64(o) >> (uint(Z) % 64))
	bQ = fh + fd*fi
	fj = ff + bQ<<(uint(Z)%64)
	*(*int64)(unsafe.Add(a, uint32(cB))) = fj
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = fg*fi + (base.I64_extend_i32_u(base.B2i32(uint64(bQ) < uint64(fh)))<<(uint(Z)%64) | int64(uint64(bQ)>>(uint(Z)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fj) < uint64(ff))) + (fb*o + y*fb)
	cC = b + 144
	fk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bR = fk + ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aS = ik + base.I64_extend_i32_u(base.B2i32(uint64(bR) < uint64(fk)))
	if f&64 != 0 {
		goto x
	}
	if f == 0 {
		bS = bR
		bT = aS
		goto g
	}
	fl = base.I64_extend_i32_u(f)
	bS = aS<<(uint(base.I64_extend_i32_u(0-f))%64) | int64(uint64(bR)>>(uint(fl)%64))
	bT = int64(uint64(aS) >> (uint(fl) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(cC))) = bS
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = bT
	cD = b + 224
	fm = 0
	fn = 4294967295
	fo = e & fn
	fp = n & fn
	fq = fo * fp
	aa = 32
	fr = int64(uint64(e) >> (uint(aa) % 64))
	fs = fr * fp
	ft = int64(uint64(n) >> (uint(aa) % 64))
	bU = fs + fo*ft
	fu = fq + bU<<(uint(aa)%64)
	*(*int64)(unsafe.Add(a, uint32(cD))) = fu
	*(*int64)(unsafe.Add(a, uint32(cD)+8)) = fr*ft + (base.I64_extend_i32_u(base.B2i32(uint64(bU) < uint64(fs)))<<(uint(aa)%64) | int64(uint64(bU)>>(uint(aa)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fu) < uint64(fq))) + (fm*n + e*fm)
	cE = b + 208
	fv = 0
	fw = 4294967295
	fx = e & fw
	fy = o & fw
	fz = fx * fy
	ab = 32
	fA = int64(uint64(e) >> (uint(ab) % 64))
	fB = fA * fy
	fC = int64(uint64(o) >> (uint(ab) % 64))
	bV = fB + fx*fC
	fD = fz + bV<<(uint(ab)%64)
	*(*int64)(unsafe.Add(a, uint32(cE))) = fD
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = fA*fC + (base.I64_extend_i32_u(base.B2i32(uint64(bV) < uint64(fB)))<<(uint(ab)%64) | int64(uint64(bV)>>(uint(ab)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fD) < uint64(fz))) + (fv*o + e*fv)
	cF = b + 192
	fE = *(*int64)(unsafe.Add(a, uint32(b)+232))
	il = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bW = fE + il
	im = *(*int64)(unsafe.Add(a, uint32(b)+216))
	aT = im + base.I64_extend_i32_u(base.B2i32(uint64(bW) < uint64(fE)))
	if f&64 != 0 {
		goto y
	}
	if f == 0 {
		bX = bW
		bY = aT
		goto h
	}
	fF = base.I64_extend_i32_u(f)
	bX = aT<<(uint(base.I64_extend_i32_u(0-f))%64) | int64(uint64(bW)>>(uint(fF)%64))
	bY = int64(uint64(aT) >> (uint(fF) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(cF))) = bX
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = bY
	aU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if uint32(D) < 2 {
		goto z
	}
	if 63 <= uint32(D) {
		al = aV
		aq = v
		B = aU
		am = aW
		goto c
	}
	fG = -1
	if e&(fG<<(uint(base.I64_extend_i32_u(D))%64)^fG) != 0 {
		al = aV
		aq = v
		B = aU
		am = aW
		goto c
	}
	A = aV
	G = 1
	ao = v
	aj = aU
	a3 = aW
	H = 0
d:
	gM = 10
	gN = base.I64_div_u_s(a3, gM)
	gO = base.I64_div_u_s(A, gM)
	if uint64(gO) < uint64(gN) {
		goto A
	}
	a4 = A
	bb = 0
	bc = 0
	bd = G
	cl = aj
	be = H
B:
	if be == 0 {
		goto C
	}
	gT = base.I64_div_u_s(a4, int64(10))
	if base.I32_wrap_i64(gT)*-10 == 0-base.I32_wrap_i64(a4) {
		goto D
	}
C:
	a6 = cl
	gW = a4
	dh = bb
	ap = bc
	di = bd
E:
	gX = 0
	if a6&1 == gX {
		goto F
	}
	dj = 5
G:
	if ap&255 == 5 {
		goto H
	}
	dk = ap
I:
	if di&1 != 0 {
		goto J
	}
	dl = ap
K:
	ha = a6
	dr = dh
	ds = base.B2i32(a6 == gW)&(base.B2i32(aQ == gX)&be^1) | base.B2i32(4 < uint32(dl&255))
	dt = ao
L:
	ar = dt + dr
	c = ha + base.I64_extend_i32_u(ds)&1
	if uint64(c) <= 9999999999999999 {
		goto M
	}
	d = 17
a:
	i = d + ar
	if ar < 0 {
		goto N
	}
	if i < 17 {
		goto O
	}
N:
	k = i + -1
	if uint32(k) < 16 {
		goto P
	}
	if uint32(i+4) < 5 {
		goto Q
	}
	if d != 1 {
		goto R
	}
	dv = l1 + h
	ho = 101
	*(*uint8)(unsafe.Add(a, uint32(dv)+1)) = uint8(ho)
	hp = base.I32_wrap_i64(c) + 48
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(hp)
	as = h | 2
	bg = l1 + as
	if k < 0 {
		goto S
	}
	s = k
	S = bg
T:
	if 99 < s {
		goto U
	}
	if 9 < s {
		goto V
	}
	hV = s + 48
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(hV)
	l = int32(uint32(k)>>31) + 1 + as
b:
	m.G0 = b + 288
	return l
c:
	gY = 100
	gZ = base.I64_div_u_s(am, gY)
	g0 = base.I64_div_u_s(al, gY)
	if uint64(g0) < uint64(gZ) {
		goto W
	}
	co = B
	bf = 0
	dm = 0
	g2 = am
	cp = al
X:
	g3 = 10
	g4 = base.I64_div_u_s(g2, g3)
	g5 = base.I64_div_u_s(cp, g3)
	if uint64(g4) <= uint64(g5) {
		cu = co
		dp = bf
		dq = dm
		g9 = cp
		goto Y
	}
	cq = co
	g6 = g4
	dn = bf
	cr = g5
Z:
	do = dn + 1
	cs = 10
	ct = base.I64_div_u_s(cq, cs)
	g7 = base.I64_div_u_s(g6, cs)
	g8 = base.I64_div_u_s(cr, cs)
	if uint64(g8) < uint64(g7) {
		cq = ct
		g6 = g7
		dn = do
		cr = g8
		goto Z
	}
	cu = ct
	dp = do
	dq = base.B2i32(4 < uint32(base.I32_wrap_i64(ct)*-10+base.I32_wrap_i64(cq)))
	g9 = cr
Y:
	ha = cu
	dr = dp
	ds = base.B2i32(cu == g9) | dq
	dt = aq
	goto L
e:
	if F != 0 {
		A = a1
		G = E
		ao = j
		aj = a0
		a3 = ai
		H = F
		goto d
	}
	if E == 0 {
		al = a1
		aq = j
		B = a0
		am = ai
		goto c
	}
	A = a1
	G = E
	ao = j
	aj = a0
	a3 = ai
	H = F
	goto d
q:
	cX = l1 + h
	hl = 0
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(cX)+2)) = uint8(hm)
	hn = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(hn)
	l = base.I32_wrap_i64(int64(uint64(aO)>>63)) + 3
	goto b
r:
	bJ = aP | 4503599627370496
	goto s
aa:
	it = base.I64_div_u_s(e, int64(5))
	if base.I32_wrap_i64(it)*-5 != 0-base.I32_wrap_i64(e) {
		goto ab
	}
	gG = e
	cQ = -1
ac:
	cR = cQ + 1
	gH = gG * -3689348814741910323
	if uint64(gH) < 3689348814741910324 {
		gG = gH
		cQ = cR
		goto ac
	}
	E = base.B2i32(uint32(j) <= uint32(cR))
	ai = a2
	F = 0
	goto e
z:
	A = aV
	G = 1
	ao = v
	aj = aU
	a3 = aW - aQ
	H = base.B2i32(aQ == 0) & an
	goto d
v:
	cG = b + 128
	j = int32(uint32(r*78913)>>18) - base.B2i32(3 < uint32(r))
	cH = j << 4
	p = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	fH = 0
	u = e | 2
	fI = 4294967295
	fJ = u & fI
	fK = p & fI
	fL = fJ * fK
	ac = 32
	fM = int64(uint64(u) >> (uint(ac) % 64))
	fN = fM * fK
	fO = int64(uint64(p) >> (uint(ac) % 64))
	bZ = fN + fJ*fO
	fP = fL + bZ<<(uint(ac)%64)
	*(*int64)(unsafe.Add(a, uint32(cG))) = fP
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = fM*fO + (base.I64_extend_i32_u(base.B2i32(uint64(bZ) < uint64(fN)))<<(uint(ac)%64) | int64(uint64(bZ)>>(uint(ac)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fP) < uint64(fL))) + (fH*p + u*fH)
	cI = b + 112
	q = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[34])))
	fQ = 0
	fR = 4294967295
	fS = u & fR
	fT = q & fR
	fU = fS * fT
	ad = 32
	fV = int64(uint64(u) >> (uint(ad) % 64))
	fW = fV * fT
	fX = int64(uint64(q) >> (uint(ad) % 64))
	b0 = fW + fS*fX
	fY = fU + b0<<(uint(ad)%64)
	*(*int64)(unsafe.Add(a, uint32(cI))) = fY
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = fV*fX + (base.I64_extend_i32_u(base.B2i32(uint64(b0) < uint64(fW)))<<(uint(ad)%64) | int64(uint64(b0)>>(uint(ad)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(fY) < uint64(fU))) + (fQ*q + u*fQ)
	cJ = b + 96
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	in = *(*int64)(unsafe.Add(a, uint32(b)+112))
	b1 = fZ + in
	io = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aX = io + base.I64_extend_i32_u(base.B2i32(uint64(b1) < uint64(fZ)))
	cK = 64
	g = (j-r+int32(uint32(j*1217359)>>19)+125)&127 ^ cK
	if g&cK != 0 {
		goto ad
	}
	if g == 0 {
		b2 = b1
		b3 = aX
		goto i
	}
	f0 = base.I64_extend_i32_u(g)
	b2 = aX<<(uint(base.I64_extend_i32_u(0-g))%64) | int64(uint64(b1)>>(uint(f0)%64))
	b3 = int64(uint64(aX) >> (uint(f0) % 64))
i:
	*(*int64)(unsafe.Add(a, uint32(cJ))) = b2
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = b3
	cL = b + 32
	f1 = 0
	z = e + base.I64_extend_i32_s(an^-1)
	f2 = 4294967295
	f3 = z & f2
	f4 = p & f2
	f5 = f3 * f4
	ae = 32
	f6 = int64(uint64(z) >> (uint(ae) % 64))
	f7 = f6 * f4
	f8 = int64(uint64(p) >> (uint(ae) % 64))
	b4 = f7 + f3*f8
	f9 = f5 + b4<<(uint(ae)%64)
	*(*int64)(unsafe.Add(a, uint32(cL))) = f9
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = f6*f8 + (base.I64_extend_i32_u(base.B2i32(uint64(b4) < uint64(f7)))<<(uint(ae)%64) | int64(uint64(b4)>>(uint(ae)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(f9) < uint64(f5))) + (f1*p + z*f1)
	cM = b + 16
	ga = 0
	gb = 4294967295
	gc = z & gb
	gd = q & gb
	ge = gc * gd
	af = 32
	gf = int64(uint64(z) >> (uint(af) % 64))
	gg = gf * gd
	gh = int64(uint64(q) >> (uint(af) % 64))
	b5 = gg + gc*gh
	gi = ge + b5<<(uint(af)%64)
	*(*int64)(unsafe.Add(a, uint32(cM))) = gi
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = gf*gh + (base.I64_extend_i32_u(base.B2i32(uint64(b5) < uint64(gg)))<<(uint(af)%64) | int64(uint64(b5)>>(uint(af)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(gi) < uint64(ge))) + (ga*q + z*ga)
	gj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	ip = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b6 = gj + ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aY = iq + base.I64_extend_i32_u(base.B2i32(uint64(b6) < uint64(gj)))
	if g&64 != 0 {
		goto ae
	}
	if g == 0 {
		b7 = b6
		b8 = aY
		goto j
	}
	gk = base.I64_extend_i32_u(g)
	b7 = aY<<(uint(base.I64_extend_i32_u(0-g))%64) | int64(uint64(b6)>>(uint(gk)%64))
	b8 = int64(uint64(aY) >> (uint(gk) % 64))
j:
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	cN = b + 80
	gl = 0
	gm = 4294967295
	gn = e & gm
	gp = p & gm
	gq = gn * gp
	ag = 32
	gr = int64(uint64(e) >> (uint(ag) % 64))
	gs = gr * gp
	gt = int64(uint64(p) >> (uint(ag) % 64))
	b9 = gs + gn*gt
	gu = gq + b9<<(uint(ag)%64)
	*(*int64)(unsafe.Add(a, uint32(cN))) = gu
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = gr*gt + (base.I64_extend_i32_u(base.B2i32(uint64(b9) < uint64(gs)))<<(uint(ag)%64) | int64(uint64(b9)>>(uint(ag)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(gu) < uint64(gq))) + (gl*p + e*gl)
	cO = b + 64
	gv = 0
	gw = 4294967295
	gx = e & gw
	gy = q & gw
	gz = gx * gy
	ah = 32
	gA = int64(uint64(e) >> (uint(ah) % 64))
	gB = gA * gy
	gC = int64(uint64(q) >> (uint(ah) % 64))
	ca = gB + gx*gC
	gD = gz + ca<<(uint(ah)%64)
	*(*int64)(unsafe.Add(a, uint32(cO))) = gD
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = gA*gC + (base.I64_extend_i32_u(base.B2i32(uint64(ca) < uint64(gB)))<<(uint(ah)%64) | int64(uint64(ca)>>(uint(ah)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(gD) < uint64(gz))) + (gv*q + e*gv)
	cP = b + 48
	gE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ir = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cb = gE + ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aZ = is + base.I64_extend_i32_u(base.B2i32(uint64(cb) < uint64(gE)))
	if g&64 != 0 {
		goto af
	}
	if g == 0 {
		cc = cb
		cd = aZ
		goto k
	}
	gF = base.I64_extend_i32_u(g)
	cc = aZ<<(uint(base.I64_extend_i32_u(0-g))%64) | int64(uint64(cb)>>(uint(gF)%64))
	cd = int64(uint64(aZ) >> (uint(gF) % 64))
k:
	*(*int64)(unsafe.Add(a, uint32(cP))) = cc
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = cd
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if uint32(j) < 22 {
		goto aa
	}
	al = a1
	aq = j
	B = a0
	am = a2
	goto c
t:
	r = C + -1077
	goto u
w:
	bN = int64(uint64(aR) >> (uint(base.I64_extend_i32_u(f)) % 64))
	bO = 0
	goto f
x:
	bS = int64(uint64(aS) >> (uint(base.I64_extend_i32_u(f)) % 64))
	bT = 0
	goto g
y:
	bX = int64(uint64(aT) >> (uint(base.I64_extend_i32_u(f)) % 64))
	bY = 0
	goto h
ad:
	b2 = int64(uint64(aX) >> (uint(base.I64_extend_i32_u(g)) % 64))
	b3 = 0
	goto i
ae:
	b7 = int64(uint64(aY) >> (uint(base.I64_extend_i32_u(g)) % 64))
	b8 = 0
	goto j
af:
	cc = int64(uint64(aZ) >> (uint(base.I64_extend_i32_u(g)) % 64))
	cd = 0
	goto k
ab:
	if aQ == 0 {
		goto ag
	}
	cS = -1
	gI = u
ah:
	cT = cS + 1
	gJ = gI * -3689348814741910323
	if uint64(gJ) < 3689348814741910324 {
		cS = cT
		gI = gJ
		goto ah
	}
	cU = 0
	E = cU
	ai = a2 - base.I64_extend_i32_u(base.B2i32(uint32(j) <= uint32(cT)))
	F = cU
	goto e
ag:
	gK = base.I64_extend_i32_u(an) ^ -1 + e
	cV = -1
ai:
	cW = cV + 1
	gL = gK * -3689348814741910323
	if uint64(gL) < 3689348814741910324 {
		gK = gL
		cV = cW
		goto ai
	}
	E = 0
	ai = a2
	F = base.B2i32(uint32(j) <= uint32(cW))
	goto e
A:
	cY = 0
	ce = gN
	cf = A
	a7 = cY
	a8 = cY
	a9 = G
	cg = gO
	ci = aj
	ba = H
	gP = ce
	gQ = cf
	cZ = a7
	c0 = a8
	c1 = a9
	ak = cg
	ch = ci
	c2 = ba
aj:
	c3 = -10
	c4 = 0
	c5 = c2 & base.B2i32(base.I32_wrap_i64(ak)*c3 == c4-base.I32_wrap_i64(gQ))
	c6 = cZ + 1
	c7 = c1 & base.B2i32(c0&255 == c4)
	cj = 10
	ck = base.I64_div_u_s(ch, cj)
	c8 = base.I32_wrap_i64(ck)*c3 + base.I32_wrap_i64(ch)
	gR = base.I64_div_u_s(gP, cj)
	gS = base.I64_div_u_s(ak, cj)
	if uint64(gS) < uint64(gR) {
		ce = gR
		cf = ak
		a7 = c6
		a8 = c8
		a9 = c7
		cg = gS
		ci = ck
		ba = c5
		gP = ce
		gQ = cf
		cZ = a7
		c0 = a8
		c1 = a9
		ak = cg
		ch = ci
		c2 = ba
		goto aj
	}
	a4 = ak
	bb = c6
	bc = c8
	bd = c7
	cl = ck
	be = c5
	goto B
D:
	cm = cl
	c9 = bb
	da = bc
	db = bd
	a5 = gT
ak:
	dc = c9 + 1
	dd = 0
	de = db & base.B2i32(da&255 == dd)
	gU = 10
	cn = base.I64_div_u_s(cm, gU)
	df = -10
	dg = base.I32_wrap_i64(cn)*df + base.I32_wrap_i64(cm)
	gV = base.I64_div_u_s(a5, gU)
	if base.I32_wrap_i64(gV)*df == dd-base.I32_wrap_i64(a5) {
		cm = cn
		c9 = dc
		da = dg
		db = de
		a5 = gV
		goto ak
	}
	a6 = cn
	gW = a5
	dh = dc
	ap = dg
	di = de
	goto E
F:
	dj = 4
	goto G
H:
	dk = dj
	goto I
J:
	dl = dk
	goto K
W:
	g1 = base.I64_div_u_s(B, int64(100))
	co = g1
	bf = 2
	dm = base.B2i32(49 < uint32(base.I32_wrap_i64(g1)*-100+base.I32_wrap_i64(B)))
	g2 = gZ
	cp = g0
	goto X
M:
	if !(uint64(c) <= 999999999999999) {
		d = 16
		goto a
	}
	if !(uint64(c) <= 99999999999999) {
		d = 15
		goto a
	}
	if !(uint64(c) <= 9999999999999) {
		d = 14
		goto a
	}
	if !(uint64(c) <= 999999999999) {
		d = 13
		goto a
	}
	if !(uint64(c) <= 99999999999) {
		d = 12
		goto a
	}
	if !(uint64(c) <= 9999999999) {
		d = 11
		goto a
	}
	if !(uint64(c) <= 999999999) {
		d = 10
		goto a
	}
	if !(uint64(c) <= 99999999) {
		d = 9
		goto a
	}
	if !(uint64(c) <= 9999999) {
		d = 8
		goto a
	}
	if !(uint64(c) <= 999999) {
		d = 7
		goto a
	}
	if !(uint64(c) <= 99999) {
		d = 6
		goto a
	}
	if !(uint64(c) <= 9999) {
		d = 5
		goto a
	}
	if !(uint64(c) <= 999) {
		d = 4
		goto a
	}
	if !(uint64(c) <= 99) {
		d = 3
		goto a
	}
	if 9 < uint64(c) {
		goto al
	}
	du = 1
am:
	d = du
	goto a
al:
	du = 2
	goto am
l:
	if 99 < t {
		goto an
	}
	if 9 < t {
		goto ao
	}
	ic = t + 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ic)
	l = int32(uint32(k)>>31) + 1 + aN
	goto b
ap:
	ib = 45
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(ib)
	eF = 1
	t = eF - i
	V = bI + eF
	goto l
U:
	eD = 100
	eE = base.I32_div_u_s(s, eD)
	h9 = eE + 48
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(h9)
	ia = int32(*(*uint16)(unsafe.Add(a, uint32((s-eE*eD)<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(S)+1)) = uint16(ia)
	l = int32(uint32(k)>>31) + 3 + as
	goto b
R:
	en = d + h
	w = l1 + en
	if 4294967296 <= uint64(c) {
		goto aq
	}
	bC = w + 1
	hi = c
ar:
	bD = base.I32_wrap_i64(hi)
	if uint32(bD) < 10000 {
		bF = bC
		U = bD
		goto as
	}
	T = bC + -4
	aL = bD
at:
	bE = base.I32_div_u_s(aL, int32(10000))
	ev = aL + bE*-10000
	ew = 100
	ex = base.I32_div_u_s(ev, ew)
	ey = 1
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(ex<<(uint(ey)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(h1)
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32((ev-ex*ew)<<(uint(ey)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(T+2))) = uint16(h2)
	if 99999999 < uint32(aL) {
		T = T + -4
		aL = bE
		goto at
	}
	bF = T + 0
	U = bE
as:
	if 99 < uint32(U) {
		goto au
	}
	aM = U
	bG = bF
av:
	if 9 < uint32(aM) {
		goto aw
	}
	h4 = aM | 48
	*(*uint8)(unsafe.Add(a, uint32(bG+-1))) = uint8(h4)
ax:
	bH = l1 + h
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(h6)
	h7 = 46
	*(*uint8)(unsafe.Add(a, uint32(bH)+1)) = uint8(h7)
	h8 = 101
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(h8)
	aN = en + 2
	bI = l1 + aN
	if k < 0 {
		goto ap
	}
	t = k
	V = bI
	goto l
S:
	hU = 45
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(hU)
	em = 1
	s = em - i
	S = bg + em
	goto T
Q:
	d2 = l1 + h
	hK = 11824
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(hK)
	bu = 2 - i
	if -1 < i {
		goto m
	}
	d3 = 3
	if uint32(d3) < uint32(bu) {
		goto ay
	}
	d4 = d3
az:
	d5 = d4 + -2
	if d5 == 0 {
		goto m
	}
	base.MemoryFill(m, d2+2, int32(48), d5)
m:
	d6 = d + h + bu
	P = l1 + d6
	if 4294967296 <= uint64(c) {
		goto aA
	}
	bw = P
	hg = c
aB:
	bx = base.I32_wrap_i64(hg)
	if uint32(bx) < 10000 {
		bz = bw
		R = bx
		goto aC
	}
	Q = bw + -4
	aG = bx
aD:
	by = base.I32_div_u_s(aG, int32(10000))
	ee = aG + by*-10000
	ef = 100
	eg = base.I32_div_u_s(ee, ef)
	eh = 1
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(eg<<(uint(eh)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(hP)
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32((ee-eg*ef)<<(uint(eh)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(Q+2))) = uint16(hQ)
	if 99999999 < uint32(aG) {
		Q = Q + -4
		aG = by
		goto aD
	}
	bz = Q + 0
	R = by
aC:
	if 99 < uint32(R) {
		goto aE
	}
	aH = R
	bA = bz
aF:
	if 9 < uint32(aH) {
		goto aG
	}
	hS = aH | 48
	*(*uint8)(unsafe.Add(a, uint32(bA+-1))) = uint8(hS)
aH:
	l = d6
	goto b
P:
	dM = h + d + 1
	L = l1 + dM
	if 4294967296 <= uint64(c) {
		goto aI
	}
	bo = L
	he = c
aJ:
	bp = base.I32_wrap_i64(he)
	if uint32(bp) < 10000 {
		br = bo
		O = bp
		goto aK
	}
	N = bo + -4
	aB = bp
aL:
	bq = base.I32_div_u_s(aB, int32(10000))
	dU = aB + bq*-10000
	dV = 100
	dW = base.I32_div_u_s(dU, dV)
	dX = 1
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<(uint(dX)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(hE)
	hF = int32(*(*uint16)(unsafe.Add(a, uint32((dU-dW*dV)<<(uint(dX)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(N+2))) = uint16(hF)
	if 99999999 < uint32(aB) {
		N = N + -4
		aB = bq
		goto aL
	}
	br = N + 0
	O = bq
aK:
	if 99 < uint32(O) {
		goto aM
	}
	aC = O
	bs = br
aN:
	if 9 < uint32(aC) {
		goto aO
	}
	hH = aC | 48
	*(*uint8)(unsafe.Add(a, uint32(bs+-1))) = uint8(hH)
aP:
	bt = l1 + h
	if i == 0 {
		goto aQ
	}
	base.MemoryCopy(m, bt, bt+1, i)
aQ:
	hJ = 46
	*(*uint8)(unsafe.Add(a, uint32(bt+i))) = uint8(hJ)
	l = dM
	goto b
O:
	I = l1 + h + d
	if 4294967296 <= uint64(c) {
		goto aR
	}
	bi = I
	hc = c
aS:
	bj = base.I32_wrap_i64(hc)
	if uint32(bj) < 10000 {
		bl = bi
		K = bj
		goto aT
	}
	J = bi + -4
	aw = bj
aU:
	bk = base.I32_div_u_s(aw, int32(10000))
	dD = aw + bk*-10000
	dE = 100
	dF = base.I32_div_u_s(dD, dE)
	dG = 1
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<(uint(dG)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(hu)
	hv = int32(*(*uint16)(unsafe.Add(a, uint32((dD-dF*dE)<<(uint(dG)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(J+2))) = uint16(hv)
	if 99999999 < uint32(aw) {
		J = J + -4
		aw = bk
		goto aU
	}
	bl = J + 0
	K = bk
aT:
	if 99 < uint32(K) {
		goto aV
	}
	ax = K
	bm = bl
aW:
	if 9 < uint32(ax) {
		goto aX
	}
	hx = ax | 48
	*(*uint8)(unsafe.Add(a, uint32(bm+-1))) = uint8(hx)
aY:
	if i <= d {
		goto n
	}
	if ar == 0 {
		goto n
	}
	base.MemoryFill(m, l1+d+h, int32(48), ar)
n:
	dL = i + h
	hz = 12334
	*(*uint16)(unsafe.Add(a, uint32(l1+dL))) = uint16(hz)
	l = dL + 2
	goto b
aR:
	dw = I + -8
	hb = base.I64_div_u_s(c, int64(100000000))
	dx = base.I32_wrap_i64(hb*4194967296 + c)
	bh = 10000
	dy = base.I32_div_u_s(dx, bh)
	dz = base.I32_rem_u_s(dy, bh)
	at = 65535
	au = 100
	dA = base.I32_div_u_s(dz&at, au)
	av = 1
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(dA<<(uint(av)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(hq)
	dB = dx - dy*bh
	dC = base.I32_div_u_s(dB&at, au)
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<(uint(av)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(I+-4))) = uint16(hr)
	hs = int32(*(*uint16)(unsafe.Add(a, uint32((dz-dA*au)&at<<(uint(av)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(I+-6))) = uint16(hs)
	ht = int32(*(*uint16)(unsafe.Add(a, uint32((dB-dC*au)&at<<(uint(av)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(I+-2))) = uint16(ht)
	bi = dw
	hc = hb
	goto aS
aV:
	dH = bl + -2
	dI = 65535
	dJ = 100
	dK = base.I32_div_u_s(K&dI, dJ)
	hw = int32(*(*uint16)(unsafe.Add(a, uint32((K-dK*dJ)&dI<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(dH))) = uint16(hw)
	ax = dK
	bm = dH
	goto aW
aX:
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(bm+-2))) = uint16(hy)
	goto aY
aI:
	dN = L + -8
	hd = base.I64_div_u_s(c, int64(100000000))
	dO = base.I32_wrap_i64(hd*4194967296 + c)
	bn = 10000
	dP = base.I32_div_u_s(dO, bn)
	dQ = base.I32_rem_u_s(dP, bn)
	ay = 65535
	az = 100
	dR = base.I32_div_u_s(dQ&ay, az)
	aA = 1
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(dR<<(uint(aA)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(hA)
	dS = dO - dP*bn
	dT = base.I32_div_u_s(dS&ay, az)
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<(uint(aA)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(L+-4))) = uint16(hB)
	hC = int32(*(*uint16)(unsafe.Add(a, uint32((dQ-dR*az)&ay<<(uint(aA)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(L+-6))) = uint16(hC)
	hD = int32(*(*uint16)(unsafe.Add(a, uint32((dS-dT*az)&ay<<(uint(aA)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(L+-2))) = uint16(hD)
	bo = dN
	he = hd
	goto aJ
aM:
	dY = br + -2
	dZ = 65535
	d0 = 100
	d1 = base.I32_div_u_s(O&dZ, d0)
	hG = int32(*(*uint16)(unsafe.Add(a, uint32((O-d1*d0)&dZ<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(dY))) = uint16(hG)
	aC = d1
	bs = dY
	goto aN
aO:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(bs+-2))) = uint16(hI)
	goto aP
ay:
	d4 = bu
	goto az
aA:
	d7 = P + -8
	hf = base.I64_div_u_s(c, int64(100000000))
	d8 = base.I32_wrap_i64(hf*4194967296 + c)
	bv = 10000
	d9 = base.I32_div_u_s(d8, bv)
	ea = base.I32_rem_u_s(d9, bv)
	aD = 65535
	aE = 100
	eb = base.I32_div_u_s(ea&aD, aE)
	aF = 1
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<(uint(aF)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(hL)
	ec = d8 - d9*bv
	ed = base.I32_div_u_s(ec&aD, aE)
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(ed<<(uint(aF)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(P+-4))) = uint16(hM)
	hN = int32(*(*uint16)(unsafe.Add(a, uint32((ea-eb*aE)&aD<<(uint(aF)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(P+-6))) = uint16(hN)
	hO = int32(*(*uint16)(unsafe.Add(a, uint32((ec-ed*aE)&aD<<(uint(aF)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(P+-2))) = uint16(hO)
	bw = d7
	hg = hf
	goto aB
aE:
	ei = bz + -2
	ej = 65535
	ek = 100
	el = base.I32_div_u_s(R&ej, ek)
	hR = int32(*(*uint16)(unsafe.Add(a, uint32((R-el*ek)&ej<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(hR)
	aH = el
	bA = ei
	goto aF
aG:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(bA+-2))) = uint16(hT)
	goto aH
V:
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(hW)
	l = int32(uint32(k)>>31) | 2 + as
	goto b
aq:
	eo = w + -7
	hh = base.I64_div_u_s(c, int64(100000000))
	ep = base.I32_wrap_i64(hh*4194967296 + c)
	bB = 10000
	eq = base.I32_div_u_s(ep, bB)
	er = base.I32_rem_u_s(eq, bB)
	aI = 65535
	aJ = 100
	es = base.I32_div_u_s(er&aI, aJ)
	aK = 1
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(es<<(uint(aK)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(eo))) = uint16(hX)
	et = ep - eq*bB
	eu = base.I32_div_u_s(et&aI, aJ)
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<(uint(aK)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-3))) = uint16(hY)
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32((er-es*aJ)&aI<<(uint(aK)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-5))) = uint16(hZ)
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32((et-eu*aJ)&aI<<(uint(aK)%32))+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-1))) = uint16(h0)
	bC = eo
	hi = hh
	goto ar
au:
	ez = bF + -2
	eA = 65535
	eB = 100
	eC = base.I32_div_u_s(U&eA, eB)
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32((U-eC*eB)&eA<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(h3)
	aM = eC
	bG = ez
	goto av
aw:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(bG+-2))) = uint16(h5)
	goto ax
an:
	eG = 100
	eH = base.I32_div_u_s(t, eG)
	ie = eH + 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ie)
	ig = int32(*(*uint16)(unsafe.Add(a, uint32((t-eH*eG)<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(V)+1)) = uint16(ig)
	l = int32(uint32(k)>>31) + 3 + aN
	goto b
ao:
	id = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[37]))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(id)
	l = int32(uint32(k)>>31) | 2 + aN
	goto b
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, b, af, bH, bI, bJ, bK, bL, G, aw, H, o, aV, bM, bN, bO int32
	var bP, bQ, bR, ax, bS, bT, I, B, ay, bU, g, bV, bW, bX, bY, bZ int32
	var J, aW, aX, aY, aZ, ag, n, C, a0, az, aA, a1, K, b0, b1, a2 int32
	var k, aB, b2, b3, b4, b5, b6, L, aC, N, p, a3, b7, b8, b9, ca int32
	var cb, cc, aD, cd, ce, q, aE, a4, ah, cf, c, cg, O, a5, a6, ai int32
	var ch, ci, cj, ck, cl, P, aF, Q, r, a7, cm, cn, co, cp, cq, cr int32
	var aG, cs, ct, R, D, aH, cu, h, cv, cw, cx, cy, cz, S, a8, a9 int32
	var cA, ba, i, s, cB, cC, cD, cE, cF, T, aI, U, t, bb, cG, cH int32
	var cI, cJ, cK, cL, aJ, cM, cN, u, aK, aj, cO, d, cP, E, V, W int32
	var bc, bd, cQ, cR, be, l, aL, cS, cT, cU, cV, cW, X, aM, Y, v int32
	var bf, cX, cY, cZ, c0, c1, c2, aN, c3, c4, w, aO, bg, ak, c5, e int32
	var c6, x, bh, j, y, c7, c8, c9, da, db, Z, aP, aa, z, bi, dc int32
	var dd, de, df, dg, dh, aQ, di, dj, A, aR, al, dk, f, dl, F, ab int32
	var ac, ad, am, bj, bk, bl, an, ae, aS int32
	var ao, bm, bn, bo, bp, aT, ap, bq, br, bs, aq, bt, bu, ar, bv, bw int64
	var bx, by, aU, as, bz, bA, at, bB, bC, bD, bE, au, bF, av, dm int64
	bG = m.G0
	b = bG - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(af)))
	bI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, bH, 1120273, 1)
	a = m.M
	if bK == 0 {
		goto p
	}
H:
	bL = 42
	G = 9
	aw = Fn1864(m, G)
	a = m.M
	if aw == 0 {
		goto I
	}
	base.MemoryCopy(m, aw, int32(1124036), G)
	H = Fn1864(m, 12)
	a = m.M
	if H == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	o = Fn1864(m, 20)
	a = m.M
	if o == 0 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(o)<<32 | 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aV == 255 {
		goto L
	}
	switch aV {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, bM)
	a = m.M
	if bP != 0 {
		goto e
	}
	J = b + 8
f:
	bn = *(*int64)(unsafe.Add(a, uint32(J)))
	bo = int64(uint64(bn) >> 8)
	aW = base.I32_wrap_i64(bn)
	aX = 255
	if aW&aX != aX {
		an = aW
		av = bo
		goto g
	}
	bp = bo
P:
	aY = 0
	aZ = l1 + l2
	ag = l1
	aT = bp
	n = aY
Q:
	if ag == aZ {
		goto v
	}
	C = 0
R:
	a0 = ag + C
	az = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[39]))))
	if aA != 0 {
		goto S
	}
	a1 = C + 1
	if ag+a1 == aZ {
		goto v
	}
	C = a1
	goto R
q:
	Fn121(m, l1, l2, n, K, 1120160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 16
	return aS
g:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av<<8 | base.I64_extend_i32_u(an)&255
	dm = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ae = Fn1864(m, 20)
	a = m.M
	if ae != 0 {
		goto T
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bp = 0
	goto P
K:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn27(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	bX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, bW, 1120273, 1)
	a = m.M
	if bZ != 0 {
		goto H
	}
	goto p
U:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	m.T0[bV].(func(*base.Module, int32))(m, ax)
	a = m.M
	goto e
L:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch I {
	case 0:
		J = 1125164
		goto f
	case 1:
		goto p
	default:
	}
	B = 1
	ay = 1125172
	bU = m.G0
	g = bU - 32
	m.G0 = g
	if uint32(B) < uint32(I) {
		goto V
	}
	ao = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(I) <= uint32(B) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ao | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ao | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bT == 35 {
		goto e
	}
	J = b + 8
	goto f
O:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if bS == 35 {
		goto U
	}
	J = b + 8
	goto f
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+8)))
	if bR == 35 {
		goto e
	}
	J = b + 8
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ao | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ao | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	bm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bm | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bm | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049171, g+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	an = bl
	av = bF & 72057594037927935
	goto g
X:
	Fn92(m, 1120176, 81, 1120216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	switch aA + -92 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 23:
		goto x
	case 6:
		goto Z
	case 10:
		goto aa
	case 18:
		goto ab
	case 22:
		goto ac
	case 24:
		goto ad
	case 25:
		goto ae
	default:
	}
	if aA != 34 {
		goto x
	}
	x = 1120287
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 2
	y = x
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	da = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, c7, y, j)
	a = m.M
	if da == 0 {
		aR = j
		goto y
	}
	db = 42
	Z = 9
	aP = Fn1864(m, Z)
	a = m.M
	if aP == 0 {
		goto ag
	}
	base.MemoryCopy(m, aP, int32(1124036), Z)
	aa = Fn1864(m, 12)
	a = m.M
	if aa == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	z = Fn1864(m, 20)
	a = m.M
	if z == 0 {
		goto ai
	}
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(db)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(z)<<32 | 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bi == 255 {
		goto aj
	}
	switch bi {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = *(*int32)(unsafe.Add(a, _consts[38]))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	df = m.T0[de].(func(*base.Module, int32) int32)(m, dc)
	a = m.M
	if df != 0 {
		F = j
		ab = y
		goto b
	}
	ac = b + 8
h:
	bD = *(*int64)(unsafe.Add(a, uint32(ac)))
	am = base.I32_wrap_i64(bD)
	au = int64(uint64(bD) >> 8)
z:
	bj = 1
	bk = 255
	if am&bk == bk {
		ag = a0 + bj
		aT = au
		n = K + bj
		goto Q
	}
	bl = am
	bF = au
	goto w
A:
	if K+(aY-l2) == 0 {
		goto an
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(l1+n+C))))
	if cA <= -65 {
		goto q
	}
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = C
	s = l1 + n
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	cC = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, cB, s, i)
	a = m.M
	if cE == 0 {
		aK = i
		goto B
	}
	cF = 42
	T = 9
	aI = Fn1864(m, T)
	a = m.M
	if aI == 0 {
		goto ap
	}
	base.MemoryCopy(m, aI, int32(1124036), T)
	U = Fn1864(m, 12)
	a = m.M
	if U == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	t = Fn1864(m, 20)
	a = m.M
	if t == 0 {
		goto ar
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(t)<<32 | 3
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bb == 255 {
		goto as
	}
	switch bb {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cH = *(*int32)(unsafe.Add(a, _consts[38]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	cJ = m.T0[cI].(func(*base.Module, int32) int32)(m, cG)
	a = m.M
	if cJ != 0 {
		E = i
		V = s
		goto c
	}
	W = b + 8
i:
	bx = *(*int64)(unsafe.Add(a, uint32(W)))
	by = int64(uint64(bx) >> 8)
	bc = base.I32_wrap_i64(bx)
	bd = 255
	if bc&bd != bd {
		bl = bc
		bF = by
		goto w
	}
	aU = by
	goto s
v:
	if l2 == n {
		goto j
	}
	if n == 0 {
		goto aw
	}
	if uint32(l2) <= uint32(n) {
		goto C
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(l1+n))))
	if b1 <= -65 {
		goto C
	}
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = l2 - n
	aB = l1 + n
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, b2, aB, k)
	a = m.M
	if b5 == 0 {
		aE = k
		goto E
	}
	b6 = 42
	L = 9
	aC = Fn1864(m, L)
	a = m.M
	if aC == 0 {
		goto ax
	}
	base.MemoryCopy(m, aC, int32(1124036), L)
	N = Fn1864(m, 12)
	a = m.M
	if N == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	p = Fn1864(m, 20)
	a = m.M
	if p == 0 {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(p)<<32 | 3
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a3 == 255 {
		goto aA
	}
	switch a3 {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = *(*int32)(unsafe.Add(a, _consts[38]))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	ca = m.T0[b9].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	if ca != 0 {
		goto k
	}
	O = b + 8
l:
	bs = *(*int64)(unsafe.Add(a, uint32(O)))
	a5 = base.I32_wrap_i64(bs)
	a6 = 255
	if a5&a6 == a6 {
		goto j
	}
	an = a5
	av = int64(uint64(bs) >> 8)
	goto g
S:
	K = n + C
	if uint32(K) <= uint32(n) {
		aU = aT
		goto s
	}
	if uint32(l2) < uint32(K) {
		goto q
	}
	if n == 0 {
		goto A
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l1+n))))
	if -65 < b0 {
		goto A
	}
	goto q
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, ch, 1120273, 1)
	a = m.M
	if ck == 0 {
		goto t
	}
aE:
	cl = 42
	P = 9
	aF = Fn1864(m, P)
	a = m.M
	if aF == 0 {
		goto aF
	}
	base.MemoryCopy(m, aF, int32(1124036), P)
	Q = Fn1864(m, 12)
	a = m.M
	if Q == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	r = Fn1864(m, 20)
	a = m.M
	if r == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(r)<<32 | 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7 == 255 {
		goto aI
	}
	switch a7 {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, _consts[38]))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, cm)
	a = m.M
	if cp != 0 {
		goto m
	}
	S = b + 8
n:
	bu = *(*int64)(unsafe.Add(a, uint32(S)))
	a8 = base.I32_wrap_i64(bu)
	a9 = 255
	if a8&a9 == a9 {
		aS = 0
		goto r
	}
	an = a8
	av = int64(uint64(bu) >> 8)
	goto g
C:
	Fn121(m, l1, l2, n, l2, 1120232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k != 0 {
		goto D
	}
	goto j
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	m.T0[cg].(func(*base.Module, int32))(m, aD)
	a = m.M
	goto k
aN:
	ah = 1125172
	cf = m.G0
	c = cf - 32
	m.G0 = c
	if uint32(k) < uint32(q) {
		goto aO
	}
	if uint32(k) < uint32(k) {
		goto aP
	}
	ap = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(q) <= uint32(k) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a4 = k - aE
	if a4 != 0 {
		k = a4
		aB = aB + aE
		goto D
	}
	goto j
az:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn27(m, 1, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto aR
	}
	O = 1125164
	goto l
aB:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ce == 35 {
		goto k
	}
	O = b + 8
	goto l
aD:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if cd == 35 {
		goto aM
	}
	O = b + 8
	goto l
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+8)))
	if cc == 35 {
		goto k
	}
	O = b + 8
	goto l
aR:
	if uint32(k) < uint32(q) {
		goto aN
	}
	aE = q
	goto E
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ap | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	br = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = br | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bq = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bq | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aS = 0
	goto r
aH:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn27(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	cx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cz = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, cw, 1120273, 1)
	a = m.M
	if cz != 0 {
		goto aE
	}
	goto t
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	m.T0[cv].(func(*base.Module, int32))(m, aG)
	a = m.M
	goto m
aI:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch R {
	case 0:
		S = 1125164
		goto n
	case 1:
		goto t
	default:
	}
	D = 1
	aH = 1125172
	cu = m.G0
	h = cu - 32
	m.G0 = h
	if uint32(D) < uint32(R) {
		goto aT
	}
	aq = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(R) <= uint32(D) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aq | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aq | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ct == 35 {
		goto m
	}
	S = b + 8
	goto n
aL:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if cs == 35 {
		goto aS
	}
	S = b + 8
	goto n
aK:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	if cr == 35 {
		goto m
	}
	S = b + 8
	goto n
aU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aq | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aq | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	bt = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bt | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bt | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049171, h+16, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if E != 0 {
		i = E
		s = V
		goto ao
	}
	aU = aT
	goto s
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.T0[cP].(func(*base.Module, int32))(m, aJ)
	a = m.M
	E = i
	V = s
	goto c
aW:
	aj = 1125172
	cO = m.G0
	d = cO - 32
	m.G0 = d
	if uint32(i) < uint32(u) {
		goto aX
	}
	if uint32(i) < uint32(i) {
		goto aY
	}
	ar = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(u) <= uint32(i) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	E = i - aK
	V = s + aK
	goto c
ar:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn27(m, 1, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != 0 {
		goto a0
	}
	W = 1125164
	goto i
at:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if cN == 35 {
		E = i
		V = s
		goto c
	}
	W = b + 8
	goto i
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if cM == 35 {
		goto aV
	}
	W = b + 8
	goto i
au:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+8)))
	if cL == 35 {
		E = i
		V = s
		goto c
	}
	W = b + 8
	goto i
a0:
	if uint32(i) < uint32(u) {
		goto aW
	}
	aK = u
	goto B
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ar | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bw = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bw | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bv = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bv | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto X
d:
	bE = *(*int64)(unsafe.Add(a, uint32(ad)))
	am = base.I32_wrap_i64(bE)
	au = int64(uint64(bE) >> 8)
	goto z
u:
	am = 255
	au = aU
	goto z
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+2)) = 808482140
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(az&15)+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[40]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(cR)
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 6
	aL = b + 2
F:
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	cT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, cS, aL, l)
	a = m.M
	if cV == 0 {
		aO = l
		goto G
	}
	cW = 42
	X = 9
	aM = Fn1864(m, X)
	a = m.M
	if aM == 0 {
		goto a1
	}
	base.MemoryCopy(m, aM, int32(1124036), X)
	Y = Fn1864(m, 12)
	a = m.M
	if Y == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	v = Fn1864(m, 20)
	a = m.M
	if v == 0 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cW)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(v))) = Y
	*(*int64)(unsafe.Add(a, uint32(b+8))) = base.I64_extend_i32_u(v)<<32 | 3
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bf == 255 {
		goto a4
	}
	switch bf {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cY = *(*int32)(unsafe.Add(a, _consts[38]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	c0 = m.T0[cZ].(func(*base.Module, int32) int32)(m, cX)
	a = m.M
	if c0 != 0 {
		goto o
	}
	ad = b + 8
	goto d
ad:
	x = 1120299
	goto a
ac:
	x = 1120297
	goto a
ab:
	x = 1120295
	goto a
aa:
	x = 1120293
	goto a
Z:
	x = 1120291
	goto a
Y:
	x = 1120289
	goto a
o:
	if l != 0 {
		goto F
	}
	goto u
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	m.T0[c6].(func(*base.Module, int32))(m, aN)
	a = m.M
	goto o
a9:
	ak = 1125172
	c5 = m.G0
	e = c5 - 32
	m.G0 = e
	if uint32(l) < uint32(w) {
		goto ba
	}
	if uint32(l) < uint32(l) {
		goto bb
	}
	as = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(w) <= uint32(l) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bg = l - aO
	if bg != 0 {
		l = bg
		aL = aL + aO
		goto F
	}
	goto u
a3:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn27(m, 1, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto bd
	}
	ad = 1125164
	goto d
a5:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if c4 == 35 {
		goto o
	}
	ad = b + 8
	goto d
a7:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if c3 == 35 {
		goto a8
	}
	ad = b + 8
	goto d
a6:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	if c2 == 35 {
		goto o
	}
	ad = b + 8
	goto d
bd:
	if uint32(l) < uint32(w) {
		goto a9
	}
	aO = w
	goto G
bc:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = as | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = as | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bA = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bA | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bA | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	bz = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bz | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bz | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	goto u
b:
	if F != 0 {
		j = F
		y = ab
		goto af
	}
	goto be
bf:
	dl = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	m.T0[dl].(func(*base.Module, int32))(m, aQ)
	a = m.M
	F = j
	ab = y
	goto b
bg:
	al = 1125172
	dk = m.G0
	f = dk - 32
	m.G0 = f
	if uint32(j) < uint32(A) {
		goto bh
	}
	if uint32(j) < uint32(j) {
		goto bi
	}
	at = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(A) <= uint32(j) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F = j - aR
	ab = y + aR
	goto b
ai:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn27(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != 0 {
		goto bk
	}
	ac = 1125164
	goto h
ak:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if dj == 35 {
		F = j
		ab = y
		goto b
	}
	ac = b + 8
	goto h
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	if di == 35 {
		goto bf
	}
	ac = b + 8
	goto h
al:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+8)))
	if dh == 35 {
		F = j
		ab = y
		goto b
	}
	ac = b + 8
	goto h
bk:
	if uint32(j) < uint32(A) {
		goto bg
	}
	aR = A
	goto y
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = at | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = at | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bC = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bC | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	bB = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bB | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bB | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049171, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	aS = ae
	goto r
T:
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	goto bl
}
func Fn1554(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, cs, c, e, b, ct, cu, a9, t, T, U, cv, ac, ba, aK, bb int32
	var bc, bd, be, cw, bf, bg, ad, bh, aL, u, cx, bi, cy, f, V, L int32
	var H, cz, bj, bk, v, ae, aM, cA, bl, N, O, aN, aO, W, bm, X int32
	var cB, cC, bn, bo, cD, C, Y, cE, cF, bp, cG, D, aP, af, bq, g int32
	var ag, ah, E, I, br, ai, bs, P, aQ, aR, bt, aj, ak, cH, cI, bu int32
	var bv, bw, bx, al, cJ, cK, by, am, an, bz, Z, bA, aS, ao, cL, cM int32
	var bB, aT, bC, ap, cN, F, Q, bD, aU, aa, aV, bE, bF, aq, bG, ar int32
	var cO, bH, bI, bJ, w, bK, bL, cP, bM, cQ, bN, bO, bP, as, cR, bQ int32
	var aW, bR, aX, aY, cS, cT, h, l, o, cU, cV, i, cW, at, au, cX int32
	var d, J, bS, G, p, cY, cZ, ab, c0, c1, aZ, bT, bU, c2, bV, bW int32
	var a0, av, R, bX, aw, c3, a1, ax, bY, bZ, ay, b0, a2, c4, b1, b2 int32
	var b3, b4, az, n, c5, a3, b5, b6, c6, b7, b8, b9, aA, aB, a4, aC int32
	var ca, c7, a5, aD, cb, cc, a6, a7, cd, c8, ce, cf, cg, S, aE, c9 int32
	var x, y, z, aF, aG, q, r, j, s, A, B, da, ch, a8, K, ci int32
	var cj, ck, aH int32
	var db, dc, cl, cm, aI, dd, de, df, dg, cn, aJ, co, cp, dh, cq, cr int64
	k = 0
	cs = m.G0
	c = cs - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn119(m, c+16, e, b, 1123928, 9)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	switch ct {
	default:
	case 1:
		goto A
	case 2:
		goto B
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if cu != 0 {
		q = k
		r = k
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+64))
	U = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(t) < uint32(U) {
		goto D
	}
	if t == U {
		goto p
	}
	aH = t
f:
	Fn121(m, T, U, 0, aH, 1125052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn121(m, e, b, o, b, 1123940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(da) <= uint32(j) {
		a8 = e
		goto r
	}
	if j != 0 {
		goto E
	}
	Fn1868(m, e)
	a = m.M
	a8 = 1
r:
	K = Fn1865(m, 20)
	a = m.M
	if K == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a8
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if s != 0 {
		goto G
	}
	cj = ci
H:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = cj
	if s != 0 {
		goto I
	}
	ck = 0
J:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ck
	m.G0 = c + 80
	return K
b:
	j = b
	s = 0
	A = q
	B = r
	goto c
g:
	J = 0
	if uint32(b-i) < 8 {
		x = J
		y = l
		z = i
		goto d
	}
	bS = e + i
	dh = *(*int64)(unsafe.Add(a, uint32(bS)))
	if dh != 2336925607749706528 {
		x = J
		y = l
		z = i
		goto d
	}
	G = i + 8
	p = G
K:
	if p == 0 {
		goto h
	}
	if uint32(p) < uint32(b) {
		goto L
	}
	if b == p {
		goto h
	}
M:
	Fn121(m, e, b, p, b, 1123972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	at = 0
	au = 1125036
	cX = m.G0
	d = cX - 32
	m.G0 = d
	if uint32(Q) < uint32(at) {
		goto O
	}
	if uint32(Q) < uint32(g) {
		goto P
	}
	aJ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(at) <= uint32(g) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aJ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = h + 9
	o = l
R:
	if o == 0 {
		goto i
	}
	if uint32(o) < uint32(b) {
		goto S
	}
	if b == o {
		goto i
	}
	goto q
T:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(Q) < uint32(g) {
		goto N
	}
	bD = c + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = (aa+3)&-4 - aa
	if uint32(g) < uint32(aV) {
		aq = g
		bG = g
		goto U
	}
	bE = (g - aV) & 7
	bF = g - bE
	if uint32(g) < uint32(bE) {
		goto V
	}
	aq = bF
	bG = aV
U:
	if aq == g {
		goto s
	}
	ar = g + -1
W:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ar))))
	if cO == aU&255 {
		bR = ar
		goto t
	}
	bH = -1
	bI = ar + bH
	if 0-aq+bI == bH {
		goto s
	}
	ar = bI
	goto W
X:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ah = ag - f
	if uint32(L) <= uint32(ah) {
		q = k
		r = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(f) < uint32(E) {
		goto Y
	}
	I = f
Z:
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ai = E + -1
	if uint32(f) <= uint32(ai) {
		goto aa
	}
	bs = -1
	P = ah
	aQ = ai
	aR = ag
ab:
	bt = H + P
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if base.B2i32(int64(uint64(aI)>>(uint(dd)%64))&1 == 0) == 0 {
		goto ac
	}
	am = aQ
	an = P
u:
	bz = an - f
	if uint32(bz) < uint32(L) {
		P = bz
		aQ = am
		aR = an
		goto ab
	}
	q = I
	r = am
	goto b
A:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		goto T
	}
	q = k
	r = k
	goto b
B:
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cz == -1 {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bk = bj - f
	if uint32(L) <= uint32(bk) {
		q = k
		r = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(f) < uint32(v) {
		goto ad
	}
	ae = f
ae:
	aM = -1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	db = *(*int64)(unsafe.Add(a, uint32(c)+24))
	N = bk
	O = cA
	aN = bj
af:
	aO = H + N
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(int64(uint64(db)>>(uint(dc)%64))&1 == 0) == 0 {
		goto ag
	}
	aP = f
	af = N
v:
	bq = af - f
	if uint32(bq) < uint32(L) {
		N = bq
		O = aP
		aN = af
		goto af
	}
	q = ae
	r = aO
	goto b
C:
	if a9&1 == 0 {
		q = k
		r = k
		goto b
	}
	h = 0
	goto a
p:
	ac = T + t
	ba = -1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ac+ba))))
	if ba < aK {
		ad = aK
		goto ah
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ac+-2))))
	bc = base.I32_extend8_s(bb)
	if bc <= -65 {
		goto ai
	}
	bg = bb & 31
aj:
	ad = bg<<6 | aK&63
ah:
	if a9&1 != 0 {
		h = t
		goto a
	}
	if 128 <= uint32(ad) {
		goto ak
	}
	aL = -1
w:
	u = aL + t
	if u != 0 {
		goto al
	}
	h = 0
	goto a
D:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(T+t))))
	if cv < -64 {
		aH = t
		goto f
	}
	goto p
ai:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac+-3))))
	be = base.I32_extend8_s(bd)
	if be <= -65 {
		goto am
	}
	bf = bd & 15
an:
	bg = bf<<6 | bc&63
	goto aj
am:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ac+-4))))
	bf = cw&7<<6 | be&63
	goto an
ak:
	if !(2048 <= uint32(ad)) {
		aL = -2
		goto w
	}
	if uint32(ad) < 65536 {
		goto ao
	}
	bh = -4
ap:
	aL = bh
	goto w
ao:
	bh = -3
	goto ap
al:
	if uint32(u) < uint32(U) {
		goto aq
	}
	if u != U {
		aH = u
		goto f
	}
ar:
	bi = -1
	cy = int32(*(*int8)(unsafe.Add(a, uint32(T+u+bi))))
	if bi < cy {
		h = u
		goto a
	}
	h = u
	goto a
aq:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(T+u))))
	if cx < -64 {
		aH = u
		goto f
	}
	goto ar
ad:
	ae = v
	goto ae
ag:
	if uint32(v) < uint32(O) {
		goto as
	}
	W = O
at:
	bm = W + -1
	if uint32(f) <= uint32(bm) {
		goto au
	}
	if W == 0 {
		goto j
	}
	X = W
av:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(V+aM+X))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(H+aM+N+X))))
	if cB != cC {
		goto aw
	}
	bn = X + -1
	if bn == 0 {
		goto j
	}
	X = bn
	goto av
ax:
	Y = v
ay:
	if ae == Y {
		goto az
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(V+Y))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aO+Y))))
	if cE != cF {
		goto aA
	}
	bp = Y + 1
	if bo == bp {
		h = N
		goto a
	}
	Y = bp
	goto ay
aB:
	cD = m.G0
	C = cD - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bm
	cl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cl | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cl | base.I64_extend_i32_u(C+12)
	Fn92(m, 1048832, C+16, 1120144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(O) <= uint32(v) {
		h = N
		goto a
	}
	if uint32(v) < uint32(O) {
		goto aC
	}
	bo = v
aD:
	goto ax
au:
	if W != 0 {
		goto aB
	}
	goto j
as:
	W = v
	goto at
aw:
	aP = f
	af = v ^ aM + aN + X
	goto v
aC:
	bo = O
	goto aD
az:
	cG = m.G0
	D = cG - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	cm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cm | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cm | base.I64_extend_i32_u(D+12)
	Fn92(m, 1048832, D+16, 1120128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aP = bl
	af = aN - bl
	goto v
Y:
	I = E
	goto Z
aa:
	if E != 0 {
		goto aE
	}
	Z = ah
	bA = ag
aF:
	aS = H + Z
	de = int64(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if base.B2i32(int64(uint64(aI)>>(uint(de)%64))&1 == 0) == 0 {
		goto aG
	}
	aT = Z
aH:
	bC = aT - f
	if uint32(bC) < uint32(L) {
		Z = bC
		bA = aT
		goto aF
	}
	q = I
	r = aS
	goto b
ac:
	if E == 0 {
		bx = aQ
		goto x
	}
	aj = E
	ak = aR + -1
aI:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(V+bs+aj))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(H+bs+P+aj))))
	if cH == cI {
		goto aJ
	}
	am = ak
	an = ak
	goto u
x:
	if uint32(f) <= uint32(E) {
		h = P
		goto a
	}
	al = E
aK:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(V+al))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bt+al))))
	if cJ != cK {
		goto aL
	}
	by = al + 1
	if I == by {
		h = P
		goto a
	}
	al = by
	goto aK
aM:
	bx = bv
	goto x
aJ:
	bu = -1
	bv = ak + bu
	bw = aj + bu
	if bw != 0 {
		aj = bw
		ak = bv
		goto aI
	}
	goto aM
aL:
	am = bx
	an = aR - br
	goto u
aE:
	df = int64(*(*uint8)(unsafe.Add(a, uint32(H+ah))))
	if base.I32_wrap_i64(int64(uint64(aI)>>(uint(df)%64)))&1 != 0 {
		goto aN
	}
	ap = ag - f<<1
aO:
	if uint32(L) <= uint32(ap) {
		q = I
		r = ai
		goto b
	}
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(H+ap))))
	if base.I32_wrap_i64(int64(uint64(aI)>>(uint(dg)%64)))&1 == 0 {
		ap = ap - f
		goto aO
	}
aN:
	cN = m.G0
	F = cN - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	cn = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cn | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cn | base.I64_extend_i32_u(F+12)
	Fn92(m, 1048832, F+16, 1120144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if I == 0 {
		h = Z
		goto a
	}
	ao = 0
aP:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(V+ao))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ao))))
	if cL != cM {
		goto aQ
	}
	bB = ao + 1
	if I == bB {
		h = Z
		goto a
	}
	ao = bB
	goto aP
aQ:
	aT = bA - br
	goto aH
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cS&1 == 0 {
		q = k
		r = k
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = cT
	goto a
aS:
	Fn93(m, 0, w, g, 1070928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bD))) = aY
	goto aR
t:
	aX = bR
	aY = 1
	goto k
s:
	bJ = aU & 255 * 16843009
	w = aq
aT:
	if uint32(w) <= uint32(bG) {
		goto aU
	}
	bK = 16843008
	bL = aa + -8 + w
	cP = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = cP ^ bJ
	cQ = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bN = cQ ^ bJ
	bO = -2139062144
	if (bK-bM|bM)&(bK-bN|bN)&bO == bO {
		w = w + -8
		goto aT
	}
aU:
	if uint32(g) < uint32(w) {
		goto aS
	}
	bP = 0
	if w != 0 {
		goto aV
	}
	aX = w
	aY = bP
	goto k
V:
	Fn93(m, bF, g, g, 1070944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	as = w + -1
aW:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aa+as))))
	if cR == aU&255 {
		bR = as
		goto t
	}
	bQ = -1
	aW = as + bQ
	if aW != bQ {
		as = aW
		goto aW
	}
	aX = aW
	aY = bP
	goto k
i:
	if b != o {
		goto aX
	}
	i = b
aY:
	if o == 0 {
		goto g
	}
	if uint32(i) < uint32(b) {
		goto aZ
	}
	if b != i {
		goto y
	}
	goto g
S:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(e+o))))
	if cU < -64 {
		goto q
	}
	goto i
a0:
	o = o + 1
	goto R
aX:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	if uint32((cV+-48)&255) < 10 {
		goto a0
	}
	i = o
	goto aY
y:
	Fn121(m, e, b, i, b, 1123956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(e+i))))
	if -65 < cW {
		goto g
	}
	goto y
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aJ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	cp = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cp | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cp | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	co = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = co | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = co | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = b
	s = 0
	A = aF
	B = aG
	goto c
d:
	j = b
	s = x
	A = y
	B = z
	goto c
a1:
	Fn92(m, 1120320, 97, 1124020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn121(m, e, b, G, ab, 1124004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn121(m, e, b, l, i, 1123988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if b != p {
		goto a3
	}
	ab = b
a4:
	if uint32(i) < uint32(l) {
		goto m
	}
	if l == 0 {
		goto a5
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(e+l))))
	if c0 < -64 {
		goto m
	}
a5:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	if c1 <= -65 {
		goto m
	}
	aZ = e + l
	bT = i - l
	switch bT {
	case 0:
		x = J
		y = l
		z = i
		goto d
	case 1:
		goto a6
	default:
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bV = c2
a7:
	bW = base.B2i32(bV&255 == 43)
	a0 = aZ + bW
	av = bT - bW
	if uint32(av) < 9 {
		goto a8
	}
	R = a0
	bX = av
	aw = 0
a9:
	cq = base.I64_extend_i32_u(aw) * 10
	if base.I32_wrap_i64(int64(uint64(cq)>>32)) != 0 {
		aF = R
		aG = aw
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a1 = c3 + -48
	if 9 < uint32(a1) {
		aF = R
		aG = aw
		goto e
	}
	ax = a1 + base.I32_wrap_i64(cq)
	if uint32(ax) < uint32(a1) {
		aF = R
		aG = ax
		goto e
	}
	bY = R + 1
	bZ = bX + -1
	if bZ == 0 {
		az = bY
		n = ax
		goto n
	}
	R = bY
	bX = bZ
	aw = ax
	goto a9
L:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e+p))))
	if cY < -64 {
		goto M
	}
	goto h
m:
	goto a2
ba:
	p = p + 1
	goto K
a3:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+p))))
	if uint32((cZ+-48)&255) < 10 {
		goto ba
	}
	if uint32(p) < uint32(b) {
		x = J
		y = l
		z = i
		goto d
	}
	ab = p
	goto a4
a6:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	switch bU + -43 {
	case 0, 2:
		j = b
		s = J
		A = l
		B = i
		goto c
	default:
		bV = bU
		goto a7
	}
n:
	if uint32(ab) < uint32(G) {
		goto l
	}
	if uint32(b) < uint32(ab) {
		goto l
	}
	if G == b {
		goto z
	}
	if G == 0 {
		goto z
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(e+G))))
	if c5 <= -65 {
		goto l
	}
z:
	a3 = e + G
	b5 = ab - G
	switch b5 {
	case 0:
		x = J
		y = az
		z = n
		goto d
	case 1:
		goto bb
	default:
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	b7 = c6
bc:
	b8 = base.B2i32(b7&255 == 43)
	b9 = a3 + b8
	aA = b5 - b8
	if uint32(aA) < 9 {
		goto bd
	}
	aB = 0
	a4 = b9
	aC = aB
	ca = aA
be:
	cr = base.I64_extend_i32_u(aC) * 10
	if base.I32_wrap_i64(int64(uint64(cr)>>32)) != 0 {
		x = aB
		y = aC
		z = n
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = c7 + -48
	if 9 < uint32(a5) {
		x = aB
		y = aC
		z = n
		goto d
	}
	aD = a5 + base.I32_wrap_i64(cr)
	if uint32(aD) < uint32(a5) {
		x = aB
		y = aD
		z = n
		goto d
	}
	cb = ca + -1
	if cb == 0 {
		S = aD
		goto o
	}
	a4 = a4 + 1
	aC = aD
	ca = cb
	goto be
bf:
	ay = a0
	b0 = av
	a2 = 0
bg:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	b1 = c4 + -48
	if 9 < uint32(b1) {
		aF = ay
		aG = a2
		goto e
	}
	b2 = ay + 1
	b3 = b1 + a2*10
	b4 = b0 + -1
	if b4 != 0 {
		ay = b2
		b0 = b4
		a2 = b3
		goto bg
	}
	az = b2
	n = b3
	goto n
a8:
	if av != 0 {
		goto bf
	}
	az = a0
	n = 0
	goto n
bb:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	switch b6 + -43 {
	case 0, 2:
		j = b
		s = J
		A = az
		B = n
		goto c
	default:
		b7 = b6
		goto bc
	}
o:
	aE = 1
	if uint32(b) < uint32(h) {
		j = b
		s = aE
		A = S
		B = n
		goto c
	}
	if h != 0 {
		goto bh
	}
	j = h
	s = aE
	A = S
	B = n
	goto c
bi:
	cc = 0
	a6 = b9
	a7 = cc
	cd = aA
bj:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ce = c8 + -48
	if 9 < uint32(ce) {
		x = cc
		y = a7
		z = n
		goto d
	}
	cf = ce + a7*10
	cg = cd + -1
	if cg != 0 {
		a6 = a6 + 1
		a7 = cf
		cd = cg
		goto bj
	}
	S = cf
	goto o
bd:
	if aA != 0 {
		goto bi
	}
	S = 0
	goto o
bh:
	if !(uint32(h) < uint32(b)) {
		j = h
		s = aE
		A = S
		B = n
		goto c
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(e+h))))
	if c9 <= -65 {
		goto a1
	}
	j = h
	s = aE
	A = S
	B = n
	goto c
F:
	Fn1632(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn34(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ch = Fn1870(m, e, j)
	a = m.M
	if ch == 0 {
		goto bk
	}
	a8 = ch
	goto r
G:
	cj = A
	goto H
I:
	ck = B
	goto J
}
