package p11

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p10"
	"math"
	"unsafe"
)

func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aF, bX, bY, ad, aG, aH, t, H, u, v, ae, bZ, aI, aJ, aK, w int32
	var b0, aL, aM, aN, b1, f, I, J, K, l, aO, af, aP, aQ, x, L int32
	var y, z, ag, b2, aR, aS, aT, A, b3, aU, aV, b4, g, aW, N, O int32
	var P, n, aX, b5, e, d, o, ah, ai, aj, aY, aZ, a0, a1, a2, ak int32
	var a3, a4, Q, b6, b, al, R, am, a5, a6, an, a7, a8, a9, ba, bb int32
	var bc, bd, B, C, p, q, be, ao, ap, b7, bf, bg, bh, bi, D, b8 int32
	var bj, bk, aq, S, ar, T, as, bl, bm, E, F, r, s, bn, at, au int32
	var b9, bo, bp, bq, br, G, ca, bs, bt, av, U, aw, V, ax, bu, bv int32
	var ay, W, az, bw, bx, aA, by, aB, bz, bA, bB, bC, X, Y, cb, c int32
	var cc, h, cd, i, ce, j, cf, k int32
	var bD, bE, Z, bF, bG, bH, aa, cg, ch, ci, cj, aC, bI, bJ, ck, bK int64
	var bL, bM, ab, cl, cm, cn, co, aD, bN, bO, cp, bP, aE, bQ, ac, bR int64
	var bS, bT, bU, bV, bW int64
	_, _, _, _, _ = b0, b3, b5, b8, ca
	switch l4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	ad = 1
	aG = 0
	aH = ad
	t = ad
	H = aG
	u = ad
	v = aG
j:
	ae = v + H
	if uint32(l4) <= uint32(ae) {
		goto k
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aH))))
	aI = bZ & 255
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ae))))
	if uint32(aI) < uint32(aJ) {
		goto l
	}
	if aI == aJ {
		goto m
	}
	aK = 1
	I = t + aK
	J = 0
	K = aK
	l = t
a:
	aO = I + J
	if uint32(aO) < uint32(l4) {
		aH = aO
		t = I
		H = J
		u = K
		v = l
		goto j
	}
	af = 1
	aP = 0
	aQ = af
	x = af
	L = aP
	y = af
	z = aP
n:
	ag = z + L
	if uint32(l4) <= uint32(ag) {
		goto o
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aQ))))
	aR = b2 & 255
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ag))))
	if uint32(aS) < uint32(aR) {
		goto p
	}
	if aR == aS {
		goto q
	}
	aT = 1
	N = x + aT
	O = 0
	P = aT
	n = x
b:
	aX = N + O
	if uint32(aX) < uint32(l4) {
		aQ = aX
		x = N
		L = O
		y = P
		z = n
		goto n
	}
	b5 = base.B2i32(uint32(n) < uint32(l))
	if uint32(n) < uint32(l) {
		goto r
	}
	e = n
s:
	if uint32(l4) < uint32(e) {
		goto t
	}
	if uint32(n) < uint32(l) {
		goto u
	}
	d = P
v:
	o = d + e
	if uint32(o) < uint32(d) {
		goto c
	}
	if uint32(l4) < uint32(o) {
		goto c
	}
	ah = 0
	if e == ah {
		ak = ah
		goto d
	}
	ai = l3
	aj = l3 + d
	aY = e
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aZ != a0 {
		goto x
	}
	a1 = 1
	a2 = aY + -1
	if a2 != 0 {
		ai = ai + a1
		aj = aj + a1
		aY = a2
		goto w
	}
	ak = ah
d:
	if ak == 0 {
		goto y
	}
	a3 = 3
	a4 = l4 & a3
	if uint32(a3) <= uint32(l4+-1) {
		goto z
	}
	a5 = 0
	bI = 0
A:
	a6 = a4
	an = l3 + a5
	bJ = bI
B:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(an))))
	bK = int64(1)<<(uint(ck)%64) | bJ
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		an = an + 1
		bJ = bK
		goto B
	}
	bL = bK
C:
	a8 = l4 - e
	if uint32(a8) < uint32(e) {
		goto D
	}
	a9 = a8
E:
	ba = -1
	bz = ba
	bA = a9 + 1
	bB = ba
	bC = e
	bQ = bL
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bY)
	return
h:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aF)
	bX = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
k:
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	bD = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bD | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bD | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1070316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = t + H + 1
	I = aN
	J = 0
	K = aN - v
	l = v
	goto a
m:
	w = H + 1
	b0 = base.B2i32(w == u)
	if w == u {
		goto G
	}
	aL = w
H:
	if w == u {
		goto I
	}
	aM = 0
J:
	I = aM + t
	J = aL
	K = u
	l = v
	goto a
G:
	aL = 0
	goto H
I:
	aM = w
	goto J
p:
	aW = x + L + 1
	N = aW
	O = 0
	P = aW - z
	n = z
	goto b
o:
	b4 = m.G0
	g = b4 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	bE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bE | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bE | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1070316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	A = L + 1
	b3 = base.B2i32(A == y)
	if A == y {
		goto K
	}
	aU = A
L:
	if A == y {
		goto M
	}
	aV = 0
N:
	N = aV + x
	O = aU
	P = y
	n = z
	goto b
K:
	aU = 0
	goto L
M:
	aV = A
	goto N
O:
	cf = m.G0
	k = cf - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ao
	bW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bW | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bW | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1070332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ce = m.G0
	j = ce - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	bV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bV | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bV | base.I64_extend_i32_u(j+12)
	Fn92(m, 1048832, j+16, 1070348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cd = m.G0
	i = cd - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	bU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bU | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1070348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cc = m.G0
	h = cc - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	bT = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bT | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1070332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = 0
	Y = 1070380
	cb = m.G0
	c = cb - 32
	m.G0 = c
	if uint32(l4) < uint32(X) {
		goto S
	}
	if uint32(l4) < uint32(e) {
		goto T
	}
	ac = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(X) <= uint32(e) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e = l
	goto s
y:
	bb = l4 + -1
	bc = 1
	bd = 0
	B = bd
	C = bc
	p = bc
	q = bd
V:
	be = p + B
	if uint32(l4) <= uint32(be) {
		as = q
		goto W
	}
	ao = l4 - B + (p ^ -1)
	if uint32(l4) <= uint32(ao) {
		goto O
	}
	ap = bb - (B + q)
	if uint32(l4) <= uint32(ap) {
		goto P
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ao))))
	bf = b7 & 255
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ap))))
	if uint32(bf) < uint32(bg) {
		goto X
	}
	if bf == bg {
		goto Y
	}
	bh = 1
	aq = 0
	S = bh
	ar = p + bh
	T = p
e:
	if S != d {
		B = aq
		C = S
		p = ar
		q = T
		goto V
	}
	as = T
W:
	bl = 1
	bm = 0
	E = bm
	F = bl
	r = bl
	s = bm
Z:
	bn = r + E
	if uint32(l4) <= uint32(bn) {
		ax = s
		goto aa
	}
	at = l4 - E + (r ^ -1)
	if uint32(l4) <= uint32(at) {
		goto R
	}
	au = bb - (E + s)
	if uint32(l4) <= uint32(au) {
		goto Q
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+at))))
	bo = b9 & 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	if uint32(bp) < uint32(bo) {
		goto ab
	}
	if bo == bp {
		goto ac
	}
	bq = 1
	av = 0
	U = bq
	aw = r + bq
	V = r
f:
	if U != d {
		E = av
		F = U
		r = aw
		s = V
		goto Z
	}
	ax = V
aa:
	if uint32(ax) < uint32(as) {
		goto ad
	}
	bu = ax
ae:
	if d != 0 {
		goto af
	}
	aB = 0
	aE = 0
g:
	bz = l4
	bA = aB
	bB = 0
	bC = l4 - bu
	bQ = aE
	goto F
z:
	al = 0
	bH = 0
ag:
	aa = 1
	R = l3 + al
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(R))))
	aC = aa<<(uint(cg)%64) | (aa<<(uint(ch)%64) | (aa<<(uint(ci)%64) | (aa<<(uint(cj)%64) | bH)))
	am = al + 4
	if l4&-4 != am {
		al = am
		bH = aC
		goto ag
	}
	if a4 == 0 {
		bL = aC
		goto C
	}
	a5 = am
	bI = aC
	goto A
c:
	Q = 1070364
	b6 = m.G0
	b = b6 - 32
	m.G0 = b
	if uint32(l4) < uint32(d) {
		goto ah
	}
	if uint32(l4) < uint32(o) {
		goto ai
	}
	Z = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(d) <= uint32(o) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d = K
	goto v
x:
	ak = aZ - a0
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bG = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bG | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bF = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a9 = e
	goto E
Y:
	D = B + 1
	b8 = base.B2i32(D == C)
	if D == C {
		goto ak
	}
	bj = D
al:
	if D == C {
		goto am
	}
	bk = 0
an:
	aq = bj
	S = C
	ar = bk + p
	T = q
	goto e
X:
	bi = be + 1
	aq = 0
	S = bi - q
	ar = bi
	T = q
	goto e
ak:
	bj = 0
	goto al
am:
	bk = D
	goto an
ac:
	G = E + 1
	ca = base.B2i32(G == F)
	if G == F {
		goto ao
	}
	bs = G
ap:
	if G == F {
		goto aq
	}
	bt = 0
ar:
	av = bs
	U = F
	aw = bt + r
	V = s
	goto f
ab:
	br = bn + 1
	av = 0
	U = br - s
	aw = br
	V = s
	goto f
ao:
	bs = 0
	goto ap
aq:
	bt = G
	goto ar
ad:
	bu = as
	goto ae
af:
	bv = d & 3
	if 4 <= uint32(d) {
		goto as
	}
	bw = 0
	bN = 0
at:
	bx = bv
	aA = l3 + bw
	bO = bN
au:
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bP = int64(1)<<(uint(cp)%64) | bO
	by = bx + -1
	if by != 0 {
		bx = by
		aA = aA + 1
		bO = bP
		goto au
	}
	aB = d
	aE = bP
	goto g
as:
	ay = 0
	bM = 0
av:
	ab = 1
	W = l3 + ay
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(W))))
	aD = ab<<(uint(cl)%64) | (ab<<(uint(cm)%64) | (ab<<(uint(cn)%64) | (ab<<(uint(co)%64) | bM)))
	az = ay + 4
	if d&-4 != az {
		ay = az
		bM = aD
		goto av
	}
	if bv == 0 {
		aB = d
		aE = aD
		goto g
	}
	bw = az
	bN = aD
	goto at
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bS = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bS | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bS | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bR = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bR | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bR | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	Fn121(m, l0, l1, l2, l3, l4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, B, ag, C, ah, D, c, p, ai, aj, e, E, F, ak int32
	var f, G, al, g, H, am, h, i, an, ao, t, q, ap, I, x, aq int32
	var J, ar, u, K, L, N, as, j, at, O, au, P, av, Q, d, r int32
	var aw, ax, k, R, l, ay, az, v, s, aA, S, y, aB, T, aC, w int32
	var U, V, W, aD, n, X, aE, o int32
	var Y, Z, aa, ab, z, ac, A, ad int64
	ae = m.G0
	b = ae - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l1) < uint32(l2) {
		goto j
	}
	if uint32(l1) < uint32(l3) {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto l
	}
	if l2 == 0 {
		goto c
	}
	if uint32(l1) <= uint32(l2) {
		goto c
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0+l2))))
	if -65 < af {
		goto c
	}
	B = l2 + -1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0+B))))
	if -65 < ag {
		c = B
		goto m
	}
	C = l2 + -2
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l0+C))))
	if -65 < ah {
		goto n
	}
	D = l2 + -3
o:
	c = D
m:
	p = l2
p:
	if l1 == p {
		goto q
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l0+p))))
	if ai <= -65 {
		goto r
	}
	i = p
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if uint32(i) < uint32(c) {
		goto a
	}
	if uint32(l1) < uint32(i) {
		goto a
	}
	if c == l1 {
		goto g
	}
	if c == 0 {
		goto t
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0+c))))
	if an <= -65 {
		goto a
	}
t:
	if i == l1 {
		goto g
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0+i))))
	if ao <= -65 {
		goto a
	}
g:
	if c == i {
		goto h
	}
	t = l0 + c
	q = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if q <= -1 {
		goto u
	}
	u = q & 255
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	z = 32
	K = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(18))<<(uint(z)%64) | base.I64_extend_i32_u(b+K)
	L = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(19))<<(uint(z)%64) | base.I64_extend_i32_u(b+L)
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(N)<<(uint(z)%64) | base.I64_extend_i32_u(b)
	as = m.G0
	j = as - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1060557
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + K
	Fn1631(m, j+L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	ad = base.I64_extend_i32_u(X) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+4)
	aE = m.G0
	o = aE - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1049112
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn121(m, l0, l1, d, l, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l3 == 0 {
		goto e
	}
	if uint32(l1) <= uint32(l3) {
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(l0+l3))))
	if -65 < at {
		goto e
	}
	O = l3 + -1
	au = int32(*(*int8)(unsafe.Add(a, uint32(l0+O))))
	if -65 < au {
		d = O
		goto v
	}
	P = l3 + -2
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0+P))))
	if -65 < av {
		goto w
	}
	Q = l3 + -3
x:
	d = Q
v:
	r = l3
y:
	if l1 == r {
		goto z
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l0+r))))
	if aw <= -65 {
		goto A
	}
	l = r
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if uint32(l) < uint32(d) {
		goto b
	}
	if uint32(l1) < uint32(l) {
		goto b
	}
	if d == l1 {
		goto i
	}
	if d == 0 {
		goto C
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(l0+d))))
	if ay <= -65 {
		goto b
	}
C:
	if l == l1 {
		goto i
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l0+l))))
	if az <= -65 {
		goto b
	}
i:
	if d == l {
		goto h
	}
	v = l0 + d
	s = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if s <= -1 {
		goto D
	}
	w = s & 255
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	A = 32
	U = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(18))<<(uint(A)%64) | base.I64_extend_i32_u(b+U)
	V = 20
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(19))<<(uint(A)%64) | base.I64_extend_i32_u(b+V)
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(W)<<(uint(A)%64) | base.I64_extend_i32_u(b+4)
	aD = m.G0
	n = aD - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1060639
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + U
	Fn1631(m, n+V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = 1
	ab = base.I64_extend_i32_u(H) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab | base.I64_extend_i32_u(b)
	am = m.G0
	h = am - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1048793
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = 1
	aa = base.I64_extend_i32_u(G) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa | base.I64_extend_i32_u(b+4)
	al = m.G0
	g = al - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1049112
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = 1
	Z = base.I64_extend_i32_u(F) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z | base.I64_extend_i32_u(b)
	ak = m.G0
	f = ak - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1049051
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = C
	goto o
E:
	i = l1
	goto s
r:
	E = p + 1
	if uint32(E) < uint32(l1) {
		p = E
		goto p
	}
	goto E
q:
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	Y = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Y | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1070396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn121(m, l0, l1, c, i, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	I = ap & 63
	x = q & 31
	if !(4294967263 < uint32(q)) {
		u = x<<6 | I
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	J = I<<6 | aq&63
	if !(4294967280 <= uint32(q)) {
		u = J | x<<12
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	u = J<<6 | ar&63 | x<<18&1835008
	goto d
w:
	Q = P
	goto x
F:
	l = l1
	goto B
A:
	R = r + 1
	if uint32(R) < uint32(l1) {
		r = R
		goto y
	}
	goto F
z:
	ax = m.G0
	k = ax - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	ac = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ac | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ac | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1070396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	S = aA & 63
	y = s & 31
	if !(4294967263 < uint32(s)) {
		w = y<<6 | S
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	T = S<<6 | aB&63
	if !(4294967280 <= uint32(s)) {
		w = T | y<<12
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = T<<6 | aC&63 | y<<18&1835008
	goto f
}
func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, B, R, S, T, U, bk, k, V, W, X, Y, Z, aa, ab int32
	var q, ac, ad, ae, f, C, af, ag, ah, ai, l, aj, ak, al, am, an int32
	var ao, ap, r, aq, ar, as, at, D, E, bl, b, au, bm, h, av, F int32
	var G, bn, c, aw, bo, i, g, ax, ay, az, aA, aB, n, aC, aD, aE int32
	var aF, aG, aH, aI, s, aJ, aK, H, bp, bq, br, bs, bt, bu, aL, I int32
	var J, bv, d, aM, bw, j int32
	var o, aN, bx, aO, by, t, aP, bz, aQ, bA, aR, K, aS, aT, bB, aU int64
	var aV, L, p, aW, bC, aX, bD, u, aY, bE, aZ, bF, a0, N, a1, a2 int64
	var bG, a3, a4, O, v, a5, a6, w, a7, a8, a9, bH, x, ba, bI, y int64
	var bb, bJ, bc, bK, bd, P, be, bf, bL, bg, bh, Q, z, bi, bj int64
	_, _, _, _, _, _ = bp, bq, br, bs, bt, bu
	if uint32(l1) < 8 {
		goto c
	}
	A = l1 & 7
	if A == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 40 < uint32(e) {
		goto d
	}
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
a:
	if l1&8 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 40 < uint32(g) {
		goto g
	}
	if g != 0 {
		goto h
	}
	H = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = H
f:
	if l1&16 == 0 {
		goto i
	}
	bp = Fn104(m, l0, 1073924, 2)
	a = m.M
i:
	if l1&32 == 0 {
		goto j
	}
	bq = Fn104(m, l0, 1073932, 3)
	a = m.M
j:
	if l1&64 == 0 {
		goto k
	}
	br = Fn104(m, l0, 1073944, 5)
	a = m.M
k:
	if l1&128 == 0 {
		goto l
	}
	bs = Fn104(m, l0, 1073964, 10)
	a = m.M
l:
	if l1&256 == 0 {
		goto m
	}
	bt = Fn104(m, l0, 1074004, 19)
	a = m.M
m:
	bu = Fn106(m, l0, l1)
	a = m.M
	return l0
n:
	aw = 40
	bo = m.G0
	i = bo - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aw
	a8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a8 | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a8 | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = 0
	F = 40
	G = 1069376
	bn = m.G0
	c = bn - 32
	m.G0 = c
	if uint32(F) < uint32(f) {
		goto p
	}
	w = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(av) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	au = 40
	bm = m.G0
	h = bm - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	a6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a6 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a6 | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 0
	D = 40
	E = 1069376
	bl = m.G0
	b = bl - 32
	m.G0 = b
	if uint32(D) < uint32(e) {
		goto s
	}
	v = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(at) <= uint32(e) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if 40 < uint32(f) {
		goto o
	}
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	return l0
e:
	B = 2
	R = e << (uint(B) % 32)
	S = R + -4
	T = int32(uint32(S)>>(uint(B)%32)) + 1
	U = T & 3
	bk = *(*int32)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[0])))
	o = base.I64_extend_i32_u(int32(uint32(bk) >> (uint(A) % 32)))
	if uint32(S) < 12 {
		ab = l0
		aS = 0
		goto v
	}
	k = l0
	V = T & 2147483644
	aN = 0
w:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aO = bx*o + aN
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aO)
	W = k + 4
	by = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	t = 32
	aP = by*o + int64(uint64(aO)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aP)
	X = k + 8
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	aQ = bz*o + int64(uint64(aP)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(aQ)
	Y = k + 12
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	aR = bA*o + int64(uint64(aQ)>>(uint(t)%64))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(aR)
	K = int64(uint64(aR) >> (uint(t) % 64))
	Z = k + 16
	aa = V + -4
	if aa != 0 {
		k = Z
		V = aa
		aN = K
		goto w
	}
	if U == 0 {
		L = K
		goto x
	}
	ab = Z
	aS = K
v:
	q = ab
	ac = U << 2
	aT = aS
y:
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	aU = bB*o + aT
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(aU)
	aV = int64(uint64(aU) >> 32)
	ad = ac + -4
	if ad != 0 {
		q = q + 4
		ac = ad
		aT = aV
		goto y
	}
	L = aV
x:
	if L == 0 {
		ae = e
		goto z
	}
	if e == 40 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+R))) = base.I32_wrap_i64(L)
	ae = e + 1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ae
	goto a
u:
	C = 2
	p = int64(*(*uint32)(unsafe.Add(a, uint32(l1<<(uint(C)%32))+uint32(_consts[0]))))
	af = f << (uint(C) % 32)
	ag = af + -4
	ah = int32(uint32(ag)>>(uint(C)%32)) + 1
	ai = ah & 3
	if uint32(ag) < 12 {
		ap = l0
		a1 = 0
		goto A
	}
	l = l0
	aj = ah & 2147483644
	aW = 0
B:
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aX = bC*p + aW
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aX)
	ak = l + 4
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	u = 32
	aY = bD*p + int64(uint64(aX)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(aY)
	al = l + 8
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	aZ = bE*p + int64(uint64(aY)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(aZ)
	am = l + 12
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	a0 = bF*p + int64(uint64(aZ)>>(uint(u)%64))
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a0)
	N = int64(uint64(a0) >> (uint(u) % 64))
	an = l + 16
	ao = aj + -4
	if ao != 0 {
		l = an
		aj = ao
		aW = N
		goto B
	}
	if ai == 0 {
		O = N
		goto C
	}
	ap = an
	a1 = N
A:
	r = ap
	aq = ai << 2
	a2 = a1
D:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	a3 = bG*p + a2
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(a3)
	a4 = int64(uint64(a3) >> 32)
	ar = aq + -4
	if ar != 0 {
		r = r + 4
		aq = ar
		a2 = a4
		goto D
	}
	O = a4
C:
	if O == 0 {
		as = f
		goto E
	}
	if f == 40 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+af))) = base.I32_wrap_i64(O)
	as = f + 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = as
	return l0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	a5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5 | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	a7 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 40
	bw = m.G0
	j = bw - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aM
	bj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bj | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bj | base.I64_extend_i32_u(j+12)
	Fn92(m, 1048832, j+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = 0
	I = 40
	J = 1069376
	bv = m.G0
	d = bv - 32
	m.G0 = d
	if uint32(I) < uint32(g) {
		goto G
	}
	z = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aL) <= uint32(g) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = 2
	ay = g << (uint(ax) % 32)
	az = ay + -4
	aA = int32(uint32(az)>>(uint(ax)%32)) + 1
	aB = aA & 3
	if uint32(az) < 12 {
		aI = l0
		be = 0
		goto I
	}
	n = l0
	aC = aA & 2147483644
	a9 = 0
J:
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	x = 390625
	ba = bH*x + a9
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(ba)
	aD = n + 4
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(aD))))
	y = 32
	bb = bI*x + int64(uint64(ba)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aD))) = uint32(bb)
	aE = n + 8
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	bc = bJ*x + int64(uint64(bb)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bc)
	aF = n + 12
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	bd = bK*x + int64(uint64(bc)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(bd)
	P = int64(uint64(bd) >> (uint(y) % 64))
	aG = n + 16
	aH = aC + -4
	if aH != 0 {
		n = aG
		aC = aH
		a9 = P
		goto J
	}
	if aB == 0 {
		Q = P
		goto K
	}
	aI = aG
	be = P
I:
	s = aI
	aJ = aB << 2
	bf = be
L:
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	bg = bL*390625 + bf
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(bg)
	bh = int64(uint64(bg) >> 32)
	aK = aJ + -4
	if aK != 0 {
		s = s + 4
		aJ = aK
		bf = bh
		goto L
	}
	Q = bh
K:
	if Q == 0 {
		H = g
		goto b
	}
	if g == 40 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+ay))) = base.I32_wrap_i64(Q)
	H = g + 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	bi = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bi | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e0, b, ay, aM, e1, cE, az, aN, W, O, e, n, aO, aP, e2, cF int32
	var e3, cG, aQ, cH, bG, bH, cI, e4, bI, cJ, e5, bJ, cK, e6, ai, v int32
	var w, cL, cM, cN, cO, e7, e8, e9, fa, aA, aR, X, P, f, o, aS int32
	var aT, fb, cP, fc, cQ, aU, cR, bK, bL, cS, fd, bM, cT, fe, bN, cU int32
	var ff, aj, x, y, cV, aB, aV, Y, Q, g, p, aW, aX, fg, cW, fh int32
	var cX, aY, cY, bO, bP, cZ, fi, bQ, c0, fj, bR, c1, fk, ak, z, A int32
	var c2, av, aZ, c3, L, c4, fl, N, bS, bT, bU, c5, bV, c6, c7, c8 int32
	var c9, da, bW, a0, fm, a1, fn, fo, fp, db, bX, dc, dd, de, bY, df int32
	var fq, dg, dh, di, dj, dk, bZ, fr, dl, fs, dm, ft, a2, aC, b0, aD int32
	var dn, aE, b1, do, dp, aw, dq, dr, a3, a4, a5, a6, ds, dt, du, dv int32
	var dw, b2, dx, dy, b3, dz, dA, dB, dC, dD, a7, dE, dF, dG, dH, b4 int32
	var a8, fu, a9, fv, fw, fx, b5, b6, dI, dJ, b7, dK, dL, fy, dM, dN int32
	var ba, dO, dP, dQ, dR, dS, b8, bb, fz, bc, fA, fB, fC, b9, ca, dT int32
	var dU, cb, dV, dW, fD, dX, dY, bd, dZ, d0, aF, be, Z, R, h, q int32
	var bf, bg, fE, d1, fF, d2, bh, d3, cc, cd, d4, fG, ce, d5, fH, cf int32
	var d6, fI, al, B, C, d7, aG, bi, aa, S, i, r, bj, bk, fJ, d8 int32
	var fK, d9, bl, ea, cg, ch, eb, fL, ci, ec, fM, cj, ed, fN, am, D int32
	var E, ee, ef, ck, ax, cl, cm, eg, eh, ei, an, ae, cn, co, ej, bm int32
	var ek, el, em, af, bn, bo, fO, c, en, cp, eo, aH, bp, ab, T, j int32
	var s, bq, br, fP, ep, fQ, eq, bs, er, cq, cr, es, fR, cs, et, fS int32
	var ct, eu, fT, ao, F, G, ev, ew, ap, bt, bu, fU, d, aq, ar, ag int32
	var as, ex, ey, aI, aJ, ez, cu, bv, eA, fV, eB, fW, eC, aK, bw, ac int32
	var U, k, t, bx, by, fX, eD, fY, eE, bz, eF, cv, cw, eG, fZ, cx int32
	var eH, f0, cy, eI, f1, at, H, I, eJ, eK, eL, f2, f3, f4, f5, aL int32
	var bA, ad, V, l, u, bB, bC, f6, eM, f7, eN, bD, eO, cz, cA, eP int32
	var f8, cB, eQ, f9, cC, eR, ga, au, J, K, eS, eT, gb, eU, cD, eV int32
	var ah int32
	var bE, eW, eX, bF, eY, eZ int64
	e0 = m.G0
	b = e0 - 32
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay&134217728 == 0 {
		goto R
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+12)))
	if aM != 0 {
		goto S
	}
R:
	if ay&268435456 != 0 {
		av = 0
		goto L
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	az = b + 16
	aN = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if W == 0 {
		goto T
	}
	O = *(*int32)(unsafe.Add(a, uint32(aN)))
	e = 0
U:
	n = e + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O+e))))
	aP = base.I32_extend8_s(aO)
	if aP <= -1 {
		goto V
	}
	ai = n
s:
	if uint32(ai) < uint32(W) {
		e = ai
		goto U
	}
	v = ai
	w = ai
a:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(az))) = O
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = W - w
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + w
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = w - v
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = O + v
W:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	cN = cL
Y:
	cO = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e9 = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, cE, cN, e8)
	a = m.M
	if e9 != 0 {
		ah = cO
		goto i
	}
	if e7 == 0 {
		goto Z
	}
	fa = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, cE, 1074128, 3)
	a = m.M
	if fa != 0 {
		ah = cO
		goto i
	}
Z:
	aA = b + 16
	aR = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if X == 0 {
		goto aa
	}
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = 0
ab:
	o = f + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P+f))))
	aT = base.I32_extend8_s(aS)
	if aT <= -1 {
		goto ac
	}
	aj = o
t:
	if uint32(aj) < uint32(X) {
		f = aj
		goto ab
	}
	x = aj
	y = aj
b:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = X - y
	*(*int32)(unsafe.Add(a, uint32(aR))) = P + y
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = y - x
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = P + x
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cV != 0 {
		cN = cV
		goto Y
	}
X:
	ah = 0
i:
	m.G0 = b + 32
	return ah
j:
	ex = 0
	ey = ag - as
	if uint32(ag) < uint32(ey) {
		goto ae
	}
	aI = ey
af:
	switch int32(uint32(ay)>>29) & 3 {
	default:
		aJ = ex
	case 1:
		goto ag
	case 2:
		goto ah
	}
M:
	ez = ay & 2097151
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	eA = aJ & 65535
	if eA == 0 {
		goto ai
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	eB = 0
aj:
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, bv, ez)
	a = m.M
	if fW != 0 {
		ah = 1
		goto i
	}
	eC = eB + 1
	if uint32(eC&65535) < uint32(eA) {
		eB = eC
		goto aj
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	aK = b + 16
	bw = b + 8
	ac = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ac == 0 {
		goto ak
	}
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	k = 0
al:
	t = k + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U+k))))
	by = base.I32_extend8_s(bx)
	if by <= -1 {
		goto am
	}
	at = t
u:
	if uint32(at) < uint32(ac) {
		k = at
		goto al
	}
	H = at
	I = at
c:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aK))) = U
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ac - I
	*(*int32)(unsafe.Add(a, uint32(bw))) = U + I
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = I - H
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = U + H
an:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eJ == 0 {
		goto ao
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	eL = eJ
ap:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f4 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, bv, eL, f3)
	a = m.M
	if f4 != 0 {
		goto N
	}
	if f2 == 0 {
		goto aq
	}
	f5 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, bv, 1074128, 3)
	a = m.M
	if f5 != 0 {
		goto N
	}
aq:
	aL = b + 16
	bA = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if ad == 0 {
		goto ar
	}
	V = *(*int32)(unsafe.Add(a, uint32(bA)))
	l = 0
as:
	u = l + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(V+l))))
	bC = base.I32_extend8_s(bB)
	if bC <= -1 {
		goto at
	}
	au = u
v:
	if uint32(au) < uint32(ad) {
		l = au
		goto as
	}
	J = au
	K = au
d:
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aL))) = V
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = ad - K
	*(*int32)(unsafe.Add(a, uint32(bA))) = V + K
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = K - J
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = V + J
au:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eS != 0 {
		eL = eS
		goto ap
	}
ao:
	eT = 65535
	if aJ&eT == aI&eT {
		ah = 0
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	eU = 0
av:
	cD = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, bv, ez)
	a = m.M
	if cD != 0 {
		ah = cD
		goto i
	}
	eV = eU + 1
	if uint32(eV&65535) < uint32((aI-aJ)&65535) {
		eU = eV
		goto av
	}
	ah = cD
	goto i
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	aG = b + 16
	bi = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if aa == 0 {
		goto ax
	}
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = 0
ay:
	r = i + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(S+i))))
	bk = base.I32_extend8_s(bj)
	if bk <= -1 {
		goto az
	}
	am = r
w:
	if uint32(am) < uint32(aa) {
		i = am
		goto ay
	}
	D = am
	E = am
e:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(aG))) = S
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aa - E
	*(*int32)(unsafe.Add(a, uint32(bi))) = S + E
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = E - D
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = S + D
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ee != 0 {
		goto aB
	}
	aq = l0
	ar = l1
	ag = av
	as = 0
	goto j
aC:
	L = c2
	c4 = 0
aD:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(N) < 16 {
		goto aE
	}
	bS = (L + 3) & -4
	bT = bS - L
	if uint32(N) < uint32(bT) {
		goto O
	}
	bU = N - bT
	c5 = int32(uint32(bU) >> 2)
	if c5 == 0 {
		goto O
	}
	bV = bU & 3
	c6 = 0
	if bS == L {
		dj = c6
		goto aF
	}
	c7 = 0
	c8 = L - bS
	if 4294967292 < uint32(c8) {
		dc = c7
		dd = c7
		goto aG
	}
	c9 = 0
	da = c9
	bW = c9
aH:
	a0 = L + bW
	fm = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	a1 = -65
	fn = int32(*(*int8)(unsafe.Add(a, uint32(a0+1))))
	fo = int32(*(*int8)(unsafe.Add(a, uint32(a0+2))))
	fp = int32(*(*int8)(unsafe.Add(a, uint32(a0+3))))
	db = da + base.B2i32(a1 < fm) + base.B2i32(a1 < fn) + base.B2i32(a1 < fo) + base.B2i32(a1 < fp)
	bX = bW + 4
	if bX != 0 {
		da = db
		bW = bX
		goto aH
	}
	dc = db
	dd = bX
aG:
	de = dc
	bY = L + dd
	df = c8
aI:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	dg = de + base.B2i32(-65 < fq)
	dh = 1
	di = df + dh
	if di != 0 {
		de = dg
		bY = bY + dh
		df = di
		goto aI
	}
	dj = dg
aF:
	dk = L + bT
	if bV == 0 {
		a2 = c6
		goto x
	}
	bZ = dk + bU&2147483644
	fr = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	dl = base.B2i32(-65 < fr)
	if bV == 1 {
		a2 = dl
		goto x
	}
	fs = int32(*(*int8)(unsafe.Add(a, uint32(bZ)+1)))
	dm = dl + base.B2i32(-65 < fs)
	if bV == 2 {
		a2 = dm
		goto x
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(bZ)+2)))
	a2 = dm + base.B2i32(-65 < ft)
x:
	aC = c5
	b0 = a2 + dj
	aD = dk
aJ:
	if aC == 0 {
		ba = b0
		goto y
	}
	dn = 192
	if uint32(aC) < uint32(dn) {
		goto aK
	}
	aE = dn
aL:
	b1 = aE & 3
	do = aE << 2
	dp = do & 1008
	if dp != 0 {
		goto aM
	}
	b2 = 0
aN:
	dx = 16711935
	dy = int32(uint32((int32(uint32(b2)>>8)&dx+b2&dx)*65537)>>16) + b0
	if b1 == 0 {
		aC = aC - aE
		b0 = dy
		aD = aD + do
		goto aJ
	}
	b3 = aD + aE&252<<2
	dz = *(*int32)(unsafe.Add(a, uint32(b3)))
	dA = (int32(uint32(dz^-1)>>7) | int32(uint32(dz)>>6)) & 16843009
	if b1 == 1 {
		a7 = dA
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dC = (int32(uint32(dB^-1)>>7)|int32(uint32(dB)>>6))&16843009 + dA
	if b1 == 2 {
		a7 = dC
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	a7 = (int32(uint32(dD^-1)>>7)|int32(uint32(dD)>>6))&16843009 + dC
P:
	ba = int32(uint32((int32(uint32(a7)>>8)&459007+a7&16711935)*65537)>>16) + dy
y:
	dO = ba
aO:
	bd = dO
z:
	dZ = 0
	d0 = c4 + base.B2i32(fl != dZ) + bd
	aF = b + 16
	be = b + 8
	Z = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if Z == dZ {
		goto aP
	}
	R = *(*int32)(unsafe.Add(a, uint32(be)))
	h = 0
aQ:
	q = h + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(R+h))))
	bg = base.I32_extend8_s(bf)
	if bg <= -1 {
		goto aR
	}
	al = q
A:
	if uint32(al) < uint32(Z) {
		h = al
		goto aQ
	}
	B = al
	C = al
f:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aF))) = R
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = Z - C
	*(*int32)(unsafe.Add(a, uint32(be))) = R + C
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = C - B
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = R + B
aS:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d7 == 0 {
		aq = l0
		ar = l1
		ag = aM
		as = d0
		goto j
	}
	L = d7
	c4 = d0
	goto aD
L:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	if aZ != 0 {
		goto aw
	}
	c3 = 0
	aq = 1
	ar = c3
	ag = av
	as = c3
	goto j
S:
	if ay&268435456 != 0 {
		av = aM
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	aB = b + 16
	aV = b + 8
	Y = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if Y == 0 {
		goto aT
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = 0
aU:
	p = g + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Q+g))))
	aX = base.I32_extend8_s(aW)
	if aX <= -1 {
		goto aV
	}
	ak = p
B:
	if uint32(ak) < uint32(Y) {
		g = ak
		goto aU
	}
	z = ak
	A = ak
g:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aB))) = Q
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = Y - A
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + A
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = A - z
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = Q + z
aW:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c2 != 0 {
		goto aC
	}
	aq = l0
	ar = l1
	ag = aM
	as = 0
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto W
V:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[1]))))
	switch e2 + -2 {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	default:
		v = e
		w = n
		goto a
	}
k:
	bJ = e + 2
	if uint32(bJ) < uint32(W) {
		goto a0
	}
	cK = 1063164
a1:
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	if -64 <= e6 {
		v = e
		w = bJ
		goto a
	}
	ai = e + 3
	goto s
C:
	bH = e + 2
	if uint32(bH) < uint32(W) {
		goto a2
	}
	cI = 1063164
a3:
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	if -65 < e4 {
		v = e
		w = bH
		goto a
	}
	bI = e + 3
	if uint32(bI) < uint32(W) {
		goto a4
	}
	cJ = 1063164
a5:
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	if -65 < e5 {
		v = e
		w = bI
		goto a
	}
	ai = e + 4
	goto s
a6:
	if -113 < bG {
		v = e
		w = n
		goto a
	}
	goto C
a7:
	if 48 <= uint32((bG+112)&255) {
		v = e
		w = n
		goto a
	}
	goto C
a8:
	if 2 < uint32((aP+15)&255) {
		v = e
		w = n
		goto a
	}
	if -64 <= bG {
		v = e
		w = n
		goto a
	}
	goto C
a9:
	if uint32((aP+31)&255) < 12 {
		goto ba
	}
	if aP&-2 != -18 {
		v = e
		w = n
		goto a
	}
	if -64 <= aQ {
		v = e
		w = n
		goto a
	}
	goto k
bb:
	if -97 < aQ {
		v = e
		w = n
		goto a
	}
	goto k
bc:
	if aQ&-32 != -96 {
		v = e
		w = n
		goto a
	}
	goto k
aZ:
	if uint32(n) < uint32(W) {
		goto bd
	}
	cH = 1063164
be:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	switch aO + -240 {
	case 0:
		goto a7
	default:
		goto a8
	case 4:
		goto a6
	}
aY:
	if uint32(n) < uint32(W) {
		goto bf
	}
	cG = 1063164
bg:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	switch aO + -224 {
	case 0:
		goto bc
	default:
		goto a9
	case 13:
		goto bb
	}
aX:
	if uint32(n) < uint32(W) {
		goto bh
	}
	cF = 1063164
bi:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	if -64 <= e3 {
		v = e
		w = n
		goto a
	}
	ai = e + 2
	goto s
bh:
	cF = O + n
	goto bi
bf:
	cG = O + n
	goto bg
bd:
	cH = O + n
	goto be
ba:
	if -64 <= aQ {
		v = e
		w = n
		goto a
	}
	goto k
a2:
	cI = O + bH
	goto a3
a4:
	cJ = O + bI
	goto a5
a0:
	cK = O + bJ
	goto a1
aa:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	goto ad
ac:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[1]))))
	switch fb + -2 {
	case 0:
		goto bj
	case 1:
		goto bk
	case 2:
		goto bl
	default:
		x = f
		y = o
		goto b
	}
l:
	bN = f + 2
	if uint32(bN) < uint32(X) {
		goto bm
	}
	cU = 1063164
bn:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	if -64 <= ff {
		x = f
		y = bN
		goto b
	}
	aj = f + 3
	goto t
D:
	bL = f + 2
	if uint32(bL) < uint32(X) {
		goto bo
	}
	cS = 1063164
bp:
	fd = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	if -65 < fd {
		x = f
		y = bL
		goto b
	}
	bM = f + 3
	if uint32(bM) < uint32(X) {
		goto bq
	}
	cT = 1063164
br:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	if -65 < fe {
		x = f
		y = bM
		goto b
	}
	aj = f + 4
	goto t
bs:
	if -113 < bK {
		x = f
		y = o
		goto b
	}
	goto D
bt:
	if 48 <= uint32((bK+112)&255) {
		x = f
		y = o
		goto b
	}
	goto D
bu:
	if 2 < uint32((aT+15)&255) {
		x = f
		y = o
		goto b
	}
	if -64 <= bK {
		x = f
		y = o
		goto b
	}
	goto D
bv:
	if uint32((aT+31)&255) < 12 {
		goto bw
	}
	if aT&-2 != -18 {
		x = f
		y = o
		goto b
	}
	if -64 <= aU {
		x = f
		y = o
		goto b
	}
	goto l
bx:
	if -97 < aU {
		x = f
		y = o
		goto b
	}
	goto l
by:
	if aU&-32 != -96 {
		x = f
		y = o
		goto b
	}
	goto l
bl:
	if uint32(o) < uint32(X) {
		goto bz
	}
	cR = 1063164
bA:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(cR))))
	switch aS + -240 {
	case 0:
		goto bt
	default:
		goto bu
	case 4:
		goto bs
	}
bk:
	if uint32(o) < uint32(X) {
		goto bB
	}
	cQ = 1063164
bC:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	switch aS + -224 {
	case 0:
		goto by
	default:
		goto bv
	case 13:
		goto bx
	}
bj:
	if uint32(o) < uint32(X) {
		goto bD
	}
	cP = 1063164
bE:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	if -64 <= fc {
		x = f
		y = o
		goto b
	}
	aj = f + 2
	goto t
bD:
	cP = P + o
	goto bE
bB:
	cQ = P + o
	goto bC
bz:
	cR = P + o
	goto bA
bw:
	if -64 <= aU {
		x = f
		y = o
		goto b
	}
	goto l
bo:
	cS = P + bL
	goto bp
bq:
	cT = P + bM
	goto br
bm:
	cU = P + bN
	goto bn
aT:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	goto aW
aV:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[1]))))
	switch fg + -2 {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2:
		goto bH
	default:
		z = g
		A = p
		goto g
	}
m:
	bR = g + 2
	if uint32(bR) < uint32(Y) {
		goto bI
	}
	c1 = 1063164
bJ:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	if -64 <= fk {
		z = g
		A = bR
		goto g
	}
	ak = g + 3
	goto B
E:
	bP = g + 2
	if uint32(bP) < uint32(Y) {
		goto bK
	}
	cZ = 1063164
bL:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	if -65 < fi {
		z = g
		A = bP
		goto g
	}
	bQ = g + 3
	if uint32(bQ) < uint32(Y) {
		goto bM
	}
	c0 = 1063164
bN:
	fj = int32(*(*int8)(unsafe.Add(a, uint32(c0))))
	if -65 < fj {
		z = g
		A = bQ
		goto g
	}
	ak = g + 4
	goto B
bO:
	if -113 < bO {
		z = g
		A = p
		goto g
	}
	goto E
bP:
	if 48 <= uint32((bO+112)&255) {
		z = g
		A = p
		goto g
	}
	goto E
bQ:
	if 2 < uint32((aX+15)&255) {
		z = g
		A = p
		goto g
	}
	if -64 <= bO {
		z = g
		A = p
		goto g
	}
	goto E
bR:
	if uint32((aX+31)&255) < 12 {
		goto bS
	}
	if aX&-2 != -18 {
		z = g
		A = p
		goto g
	}
	if -64 <= aY {
		z = g
		A = p
		goto g
	}
	goto m
bT:
	if -97 < aY {
		z = g
		A = p
		goto g
	}
	goto m
bU:
	if aY&-32 != -96 {
		z = g
		A = p
		goto g
	}
	goto m
bH:
	if uint32(p) < uint32(Y) {
		goto bV
	}
	cY = 1063164
bW:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	switch aW + -240 {
	case 0:
		goto bP
	default:
		goto bQ
	case 4:
		goto bO
	}
bG:
	if uint32(p) < uint32(Y) {
		goto bX
	}
	cX = 1063164
bY:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	switch aW + -224 {
	case 0:
		goto bU
	default:
		goto bR
	case 13:
		goto bT
	}
bF:
	if uint32(p) < uint32(Y) {
		goto bZ
	}
	cW = 1063164
b0:
	fh = int32(*(*int8)(unsafe.Add(a, uint32(cW))))
	if -64 <= fh {
		z = g
		A = p
		goto g
	}
	ak = g + 2
	goto B
bZ:
	cW = Q + p
	goto b0
bX:
	cX = Q + p
	goto bY
bV:
	cY = Q + p
	goto bW
bS:
	if -64 <= aY {
		z = g
		A = p
		goto g
	}
	goto m
bK:
	cZ = Q + bP
	goto bL
bM:
	c0 = Q + bQ
	goto bN
bI:
	c1 = Q + bR
	goto bJ
aE:
	if N != 0 {
		goto b1
	}
	bd = 0
	goto z
O:
	if N != 0 {
		goto b2
	}
	dO = 0
	goto aO
aK:
	aE = aC
	goto aL
aM:
	aw = aD
	dq = 0
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = -1
	a4 = 7
	a5 = 6
	a6 = 16843009
	ds = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	du = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	dv = (int32(uint32(dr^a3)>>(uint(a4)%32))|int32(uint32(dr)>>(uint(a5)%32)))&a6 + dq + (int32(uint32(ds^a3)>>(uint(a4)%32))|int32(uint32(ds)>>(uint(a5)%32)))&a6 + (int32(uint32(dt^a3)>>(uint(a4)%32))|int32(uint32(dt)>>(uint(a5)%32)))&a6 + (int32(uint32(du^a3)>>(uint(a4)%32))|int32(uint32(du)>>(uint(a5)%32)))&a6
	dw = aw + 16
	if dw != aD+dp {
		aw = dw
		dq = dv
		goto b3
	}
	b2 = dv
	goto aN
b2:
	dE = N & 3
	dF = 0
	if uint32(N) < 4 {
		dI = dF
		dJ = dF
		goto b4
	}
	dG = 0
	dH = dG
	b4 = dG
b5:
	a8 = L + b4
	fu = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	a9 = -65
	fv = int32(*(*int8)(unsafe.Add(a, uint32(a8+1))))
	fw = int32(*(*int8)(unsafe.Add(a, uint32(a8+2))))
	fx = int32(*(*int8)(unsafe.Add(a, uint32(a8+3))))
	b5 = dH + base.B2i32(a9 < fu) + base.B2i32(a9 < fv) + base.B2i32(a9 < fw) + base.B2i32(a9 < fx)
	b6 = b4 + 4
	if N&-4 != b6 {
		dH = b5
		b4 = b6
		goto b5
	}
	if dE == 0 {
		ba = b5
		goto y
	}
	dI = b5
	dJ = b6
b4:
	b7 = L + dJ
	dK = dE
	dL = dI
b6:
	fy = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	dM = dL + base.B2i32(-65 < fy)
	dN = dK + -1
	if dN != 0 {
		b7 = b7 + 1
		dK = dN
		dL = dM
		goto b6
	}
	ba = dM
	goto y
b1:
	dP = N & 3
	dQ = 0
	if uint32(N) < 4 {
		dT = dQ
		dU = dQ
		goto b7
	}
	dR = 0
	dS = dR
	b8 = dR
b8:
	bb = L + b8
	fz = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	bc = -65
	fA = int32(*(*int8)(unsafe.Add(a, uint32(bb+1))))
	fB = int32(*(*int8)(unsafe.Add(a, uint32(bb+2))))
	fC = int32(*(*int8)(unsafe.Add(a, uint32(bb+3))))
	b9 = dS + base.B2i32(bc < fz) + base.B2i32(bc < fA) + base.B2i32(bc < fB) + base.B2i32(bc < fC)
	ca = b8 + 4
	if N&12 != ca {
		dS = b9
		b8 = ca
		goto b8
	}
	if dP == 0 {
		bd = b9
		goto z
	}
	dT = b9
	dU = ca
b7:
	cb = L + dU
	dV = dP
	dW = dT
b9:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	dX = dW + base.B2i32(-65 < fD)
	dY = dV + -1
	if dY != 0 {
		cb = cb + 1
		dV = dY
		dW = dX
		goto b9
	}
	bd = dX
	goto z
aP:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	goto aS
aR:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[1]))))
	switch fE + -2 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	default:
		B = h
		C = q
		goto f
	}
n:
	cf = h + 2
	if uint32(cf) < uint32(Z) {
		goto cd
	}
	d6 = 1063164
ce:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(d6))))
	if -64 <= fI {
		B = h
		C = cf
		goto f
	}
	al = h + 3
	goto A
F:
	cd = h + 2
	if uint32(cd) < uint32(Z) {
		goto cf
	}
	d4 = 1063164
cg:
	fG = int32(*(*int8)(unsafe.Add(a, uint32(d4))))
	if -65 < fG {
		B = h
		C = cd
		goto f
	}
	ce = h + 3
	if uint32(ce) < uint32(Z) {
		goto ch
	}
	d5 = 1063164
ci:
	fH = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	if -65 < fH {
		B = h
		C = ce
		goto f
	}
	al = h + 4
	goto A
cj:
	if -113 < cc {
		B = h
		C = q
		goto f
	}
	goto F
ck:
	if 48 <= uint32((cc+112)&255) {
		B = h
		C = q
		goto f
	}
	goto F
cl:
	if 2 < uint32((bg+15)&255) {
		B = h
		C = q
		goto f
	}
	if -64 <= cc {
		B = h
		C = q
		goto f
	}
	goto F
cm:
	if uint32((bg+31)&255) < 12 {
		goto cn
	}
	if bg&-2 != -18 {
		B = h
		C = q
		goto f
	}
	if -64 <= bh {
		B = h
		C = q
		goto f
	}
	goto n
co:
	if -97 < bh {
		B = h
		C = q
		goto f
	}
	goto n
cp:
	if bh&-32 != -96 {
		B = h
		C = q
		goto f
	}
	goto n
cc:
	if uint32(q) < uint32(Z) {
		goto cq
	}
	d3 = 1063164
cr:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(d3))))
	switch bf + -240 {
	case 0:
		goto ck
	default:
		goto cl
	case 4:
		goto cj
	}
cb:
	if uint32(q) < uint32(Z) {
		goto cs
	}
	d2 = 1063164
ct:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	switch bf + -224 {
	case 0:
		goto cp
	default:
		goto cm
	case 13:
		goto co
	}
ca:
	if uint32(q) < uint32(Z) {
		goto cu
	}
	d1 = 1063164
cv:
	fF = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	if -64 <= fF {
		B = h
		C = q
		goto f
	}
	al = h + 2
	goto A
cu:
	d1 = R + q
	goto cv
cs:
	d2 = R + q
	goto ct
cq:
	d3 = R + q
	goto cr
cn:
	if -64 <= bh {
		B = h
		C = q
		goto f
	}
	goto n
cf:
	d4 = R + cd
	goto cg
ch:
	d5 = R + ce
	goto ci
cd:
	d6 = R + cf
	goto ce
ax:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	goto aA
az:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[1]))))
	switch fJ + -2 {
	case 0:
		goto cw
	case 1:
		goto cx
	case 2:
		goto cy
	default:
		D = i
		E = r
		goto e
	}
o:
	cj = i + 2
	if uint32(cj) < uint32(aa) {
		goto cz
	}
	ed = 1063164
cA:
	fN = int32(*(*int8)(unsafe.Add(a, uint32(ed))))
	if -64 <= fN {
		D = i
		E = cj
		goto e
	}
	am = i + 3
	goto w
G:
	ch = i + 2
	if uint32(ch) < uint32(aa) {
		goto cB
	}
	eb = 1063164
cC:
	fL = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	if -65 < fL {
		D = i
		E = ch
		goto e
	}
	ci = i + 3
	if uint32(ci) < uint32(aa) {
		goto cD
	}
	ec = 1063164
cE:
	fM = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	if -65 < fM {
		D = i
		E = ci
		goto e
	}
	am = i + 4
	goto w
cF:
	if -113 < cg {
		D = i
		E = r
		goto e
	}
	goto G
cG:
	if 48 <= uint32((cg+112)&255) {
		D = i
		E = r
		goto e
	}
	goto G
cH:
	if 2 < uint32((bk+15)&255) {
		D = i
		E = r
		goto e
	}
	if -64 <= cg {
		D = i
		E = r
		goto e
	}
	goto G
cI:
	if uint32((bk+31)&255) < 12 {
		goto cJ
	}
	if bk&-2 != -18 {
		D = i
		E = r
		goto e
	}
	if -64 <= bl {
		D = i
		E = r
		goto e
	}
	goto o
cK:
	if -97 < bl {
		D = i
		E = r
		goto e
	}
	goto o
cL:
	if bl&-32 != -96 {
		D = i
		E = r
		goto e
	}
	goto o
cy:
	if uint32(r) < uint32(aa) {
		goto cM
	}
	ea = 1063164
cN:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	switch bj + -240 {
	case 0:
		goto cG
	default:
		goto cH
	case 4:
		goto cF
	}
cx:
	if uint32(r) < uint32(aa) {
		goto cO
	}
	d9 = 1063164
cP:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	switch bj + -224 {
	case 0:
		goto cL
	default:
		goto cI
	case 13:
		goto cK
	}
cw:
	if uint32(r) < uint32(aa) {
		goto cQ
	}
	d8 = 1063164
cR:
	fK = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	if -64 <= fK {
		D = i
		E = r
		goto e
	}
	am = i + 2
	goto w
cQ:
	d8 = S + r
	goto cR
cO:
	d9 = S + r
	goto cP
cM:
	ea = S + r
	goto cN
cJ:
	if -64 <= bl {
		D = i
		E = r
		goto e
	}
	goto o
cB:
	eb = S + ch
	goto cC
cD:
	ec = S + ci
	goto cE
cz:
	ed = S + cj
	goto cA
aB:
	ef = 0
	ck = ee
	ax = aZ
	cl = ef
	cm = ef
cS:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ei = 0
	an = ck
	ae = ei
	cn = ei
cT:
	if an == ck+eg {
		goto cU
	}
	co = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if co <= -1 {
		goto cV
	}
	bm = an + 1
Q:
	ek = bm - an + cn
	el = ae + 1
	if ax != el {
		an = bm
		ae = el
		cn = ek
		goto cT
	}
	ew = ek
cW:
	ap = ew + cm
	if uint32(l1) < uint32(ap) {
		goto cX
	}
	aq = l0
	ar = ap
	ag = av
	as = aZ
	goto j
cU:
	if ax == ae {
		ew = cn
		goto cW
	}
	em = eg + cm
	if eh != 0 {
		goto cY
	}
	en = ax - ae
	cp = cl + ae
	eo = em
cZ:
	aH = b + 16
	bp = b + 8
	ab = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if ab == 0 {
		goto c0
	}
	T = *(*int32)(unsafe.Add(a, uint32(bp)))
	j = 0
c1:
	s = j + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(T+j))))
	br = base.I32_extend8_s(bq)
	if br <= -1 {
		goto c2
	}
	ao = s
H:
	if uint32(ao) < uint32(ab) {
		j = ao
		goto c1
	}
	F = ao
	G = ao
h:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ab - G
	*(*int32)(unsafe.Add(a, uint32(bp))) = T + G
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = G - F
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = T + F
c3:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ev == 0 {
		aq = l0
		ar = l1
		ag = av
		as = cp
		goto j
	}
	ck = ev
	ax = en
	cl = cp
	cm = eo
	goto cS
cV:
	if !(4294967264 <= uint32(co)) {
		bm = an + 2
		goto Q
	}
	if 4294967279 < uint32(co) {
		goto c4
	}
	ej = 3
c5:
	bm = an + ej
	goto Q
c4:
	ej = 4
	goto c5
cY:
	af = eh + em
	if ax+-1 != ae {
		en = ae ^ -1 + ax
		cp = cl + ae + 1
		eo = af
		goto cZ
	}
	if !(uint32(l1) < uint32(af)) {
		aq = l0
		ar = af
		ag = av
		as = aZ
		goto j
	}
	bn = 0
	bo = 1074244
	fO = m.G0
	c = fO - 32
	m.G0 = c
	if uint32(l1) < uint32(bn) {
		goto c6
	}
	if uint32(l1) < uint32(af) {
		goto c7
	}
	bE = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bn) <= uint32(af) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	eX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eX | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eX | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	eW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eW | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eW | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	goto c3
c2:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[1]))))
	switch fP + -2 {
	case 0:
		goto c9
	case 1:
		goto da
	case 2:
		goto db
	default:
		F = j
		G = s
		goto h
	}
p:
	ct = j + 2
	if uint32(ct) < uint32(ab) {
		goto dc
	}
	eu = 1063164
dd:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	if -64 <= fT {
		F = j
		G = ct
		goto h
	}
	ao = j + 3
	goto H
I:
	cr = j + 2
	if uint32(cr) < uint32(ab) {
		goto de
	}
	es = 1063164
df:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(es))))
	if -65 < fR {
		F = j
		G = cr
		goto h
	}
	cs = j + 3
	if uint32(cs) < uint32(ab) {
		goto dg
	}
	et = 1063164
dh:
	fS = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	if -65 < fS {
		F = j
		G = cs
		goto h
	}
	ao = j + 4
	goto H
di:
	if -113 < cq {
		F = j
		G = s
		goto h
	}
	goto I
dj:
	if 48 <= uint32((cq+112)&255) {
		F = j
		G = s
		goto h
	}
	goto I
dk:
	if 2 < uint32((br+15)&255) {
		F = j
		G = s
		goto h
	}
	if -64 <= cq {
		F = j
		G = s
		goto h
	}
	goto I
dl:
	if uint32((br+31)&255) < 12 {
		goto dm
	}
	if br&-2 != -18 {
		F = j
		G = s
		goto h
	}
	if -64 <= bs {
		F = j
		G = s
		goto h
	}
	goto p
dn:
	if -97 < bs {
		F = j
		G = s
		goto h
	}
	goto p
do:
	if bs&-32 != -96 {
		F = j
		G = s
		goto h
	}
	goto p
db:
	if uint32(s) < uint32(ab) {
		goto dp
	}
	er = 1063164
dq:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	switch bq + -240 {
	case 0:
		goto dj
	default:
		goto dk
	case 4:
		goto di
	}
da:
	if uint32(s) < uint32(ab) {
		goto dr
	}
	eq = 1063164
ds:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	switch bq + -224 {
	case 0:
		goto do
	default:
		goto dl
	case 13:
		goto dn
	}
c9:
	if uint32(s) < uint32(ab) {
		goto dt
	}
	ep = 1063164
du:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(ep))))
	if -64 <= fQ {
		F = j
		G = s
		goto h
	}
	ao = j + 2
	goto H
dt:
	ep = T + s
	goto du
dr:
	eq = T + s
	goto ds
dp:
	er = T + s
	goto dq
dm:
	if -64 <= bs {
		F = j
		G = s
		goto h
	}
	goto p
de:
	es = T + cr
	goto df
dg:
	et = T + cs
	goto dh
dc:
	eu = T + ct
	goto dd
cX:
	bt = 0
	bu = 1074260
	fU = m.G0
	d = fU - 32
	m.G0 = d
	if uint32(l1) < uint32(bt) {
		goto dv
	}
	if uint32(l1) < uint32(ap) {
		goto dw
	}
	bF = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bt) <= uint32(ap) {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bF | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bF | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bF | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bF | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	eZ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eZ | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eZ | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	eY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eY | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eY | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aI = ex
	goto af
ah:
	aJ = int32(uint32(aI&65534) >> 1)
	goto M
ag:
	aJ = aI
	goto M
ak:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	goto an
am:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[1]))))
	switch fX + -2 {
	case 0:
		goto dy
	case 1:
		goto dz
	case 2:
		goto dA
	default:
		H = k
		I = t
		goto c
	}
q:
	cy = k + 2
	if uint32(cy) < uint32(ac) {
		goto dB
	}
	eI = 1063164
dC:
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(eI))))
	if -64 <= f1 {
		H = k
		I = cy
		goto c
	}
	at = k + 3
	goto u
J:
	cw = k + 2
	if uint32(cw) < uint32(ac) {
		goto dD
	}
	eG = 1063164
dE:
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(eG))))
	if -65 < fZ {
		H = k
		I = cw
		goto c
	}
	cx = k + 3
	if uint32(cx) < uint32(ac) {
		goto dF
	}
	eH = 1063164
dG:
	f0 = int32(*(*int8)(unsafe.Add(a, uint32(eH))))
	if -65 < f0 {
		H = k
		I = cx
		goto c
	}
	at = k + 4
	goto u
dH:
	if -113 < cv {
		H = k
		I = t
		goto c
	}
	goto J
dI:
	if 48 <= uint32((cv+112)&255) {
		H = k
		I = t
		goto c
	}
	goto J
dJ:
	if 2 < uint32((by+15)&255) {
		H = k
		I = t
		goto c
	}
	if -64 <= cv {
		H = k
		I = t
		goto c
	}
	goto J
dK:
	if uint32((by+31)&255) < 12 {
		goto dL
	}
	if by&-2 != -18 {
		H = k
		I = t
		goto c
	}
	if -64 <= bz {
		H = k
		I = t
		goto c
	}
	goto q
dM:
	if -97 < bz {
		H = k
		I = t
		goto c
	}
	goto q
dN:
	if bz&-32 != -96 {
		H = k
		I = t
		goto c
	}
	goto q
dA:
	if uint32(t) < uint32(ac) {
		goto dO
	}
	eF = 1063164
dP:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(eF))))
	switch bx + -240 {
	case 0:
		goto dI
	default:
		goto dJ
	case 4:
		goto dH
	}
dz:
	if uint32(t) < uint32(ac) {
		goto dQ
	}
	eE = 1063164
dR:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	switch bx + -224 {
	case 0:
		goto dN
	default:
		goto dK
	case 13:
		goto dM
	}
dy:
	if uint32(t) < uint32(ac) {
		goto dS
	}
	eD = 1063164
dT:
	fY = int32(*(*int8)(unsafe.Add(a, uint32(eD))))
	if -64 <= fY {
		H = k
		I = t
		goto c
	}
	at = k + 2
	goto u
dS:
	eD = U + t
	goto dT
dQ:
	eE = U + t
	goto dR
dO:
	eF = U + t
	goto dP
dL:
	if -64 <= bz {
		H = k
		I = t
		goto c
	}
	goto q
dD:
	eG = U + cw
	goto dE
dF:
	eH = U + cx
	goto dG
dB:
	eI = U + cy
	goto dC
N:
	ah = 1
	goto i
ar:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	goto au
at:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[1]))))
	switch f6 + -2 {
	case 0:
		goto dU
	case 1:
		goto dV
	case 2:
		goto dW
	default:
		J = l
		K = u
		goto d
	}
r:
	cC = l + 2
	if uint32(cC) < uint32(ad) {
		goto dX
	}
	eR = 1063164
dY:
	ga = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	if -64 <= ga {
		J = l
		K = cC
		goto d
	}
	au = l + 3
	goto v
K:
	cA = l + 2
	if uint32(cA) < uint32(ad) {
		goto dZ
	}
	eP = 1063164
d0:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(eP))))
	if -65 < f8 {
		J = l
		K = cA
		goto d
	}
	cB = l + 3
	if uint32(cB) < uint32(ad) {
		goto d1
	}
	eQ = 1063164
d2:
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(eQ))))
	if -65 < f9 {
		J = l
		K = cB
		goto d
	}
	au = l + 4
	goto v
d3:
	if -113 < cz {
		J = l
		K = u
		goto d
	}
	goto K
d4:
	if 48 <= uint32((cz+112)&255) {
		J = l
		K = u
		goto d
	}
	goto K
d5:
	if 2 < uint32((bC+15)&255) {
		J = l
		K = u
		goto d
	}
	if -64 <= cz {
		J = l
		K = u
		goto d
	}
	goto K
d6:
	if uint32((bC+31)&255) < 12 {
		goto d7
	}
	if bC&-2 != -18 {
		J = l
		K = u
		goto d
	}
	if -64 <= bD {
		J = l
		K = u
		goto d
	}
	goto r
d8:
	if -97 < bD {
		J = l
		K = u
		goto d
	}
	goto r
d9:
	if bD&-32 != -96 {
		J = l
		K = u
		goto d
	}
	goto r
dW:
	if uint32(u) < uint32(ad) {
		goto ea
	}
	eO = 1063164
eb:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	switch bB + -240 {
	case 0:
		goto d4
	default:
		goto d5
	case 4:
		goto d3
	}
dV:
	if uint32(u) < uint32(ad) {
		goto ec
	}
	eN = 1063164
ed:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	switch bB + -224 {
	case 0:
		goto d9
	default:
		goto d6
	case 13:
		goto d8
	}
dU:
	if uint32(u) < uint32(ad) {
		goto ee
	}
	eM = 1063164
ef:
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	if -64 <= f7 {
		J = l
		K = u
		goto d
	}
	au = l + 2
	goto v
ee:
	eM = V + u
	goto ef
ec:
	eN = V + u
	goto ed
ea:
	eO = V + u
	goto eb
d7:
	if -64 <= bD {
		J = l
		K = u
		goto d
	}
	goto r
dZ:
	eP = V + cA
	goto d0
d1:
	eQ = V + cB
	goto d2
dX:
	eR = V + cC
	goto dY
}
func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, c, x, y, a7, au, Z, z, a8, av, w, aa, aw, r, A, B int32
	var a9, C, ab, i, h, s, D, ac, ba, ad, E, bb, ax, ay, ae, az int32
	var bc, t, F, bd, p, af, aA, aB, be, aC, ag, aD, ah, bf, bg, bh int32
	var bi, bj, bk, G, aE, aF, ai, bl, aG, d, H, I, u, J, v, aj int32
	var bm, ak, K, bn, aH, aI, L, bo, b, aJ, aK, aL, al, aM, aN, aO int32
	var am, aP, bp, N, bq, q, an, aQ, br, aR, ao, bs, bt, bu, bv, bw int32
	var ap, aS, f, aq, aT, aU, O, P, bx, j, by, k, l, Q, R, ar int32
	var bz, as, S, bA, aV, aW, g, at, aX, aY, bB, n, bC, T, U, aZ int32
	var e, a0, a1, bD, o, bE, a2, a3, V, W, X int32
	var bF, Y, a4, a5 int64
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == -1 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = y
	h = a7
	s = x
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if l3&255 != 0 {
		aG = y
		d = h
		goto j
	}
	D = 0
	if h == D {
		e = D
		goto b
	}
	ac = h << 2
	ba = *(*int32)(unsafe.Add(a, uint32(i+ac+-4)))
	if ba == 0 {
		goto s
	}
	e = h
b:
	if uint32(int32(uint32(s)>>2)) <= uint32(e) {
		V = i
		W = s
		X = e
		goto e
	}
	if uint32(s) < uint32(e) {
		goto t
	}
	if s != 0 {
		goto u
	}
	V = i
	W = 0
	X = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
c:
	m.G0 = c + 32
	return
k:
	a3 = 0
	V = a2
	W = a3
	X = a3
	goto e
l:
	if 4294967293 < uint32(x+-1) {
		goto c
	}
	Fn1868(m, aZ)
	a = m.M
	goto c
f:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == Q {
		g = Q
		goto d
	}
	ar = k << 2
	bz = *(*int32)(unsafe.Add(a, uint32(l+ar+-4)))
	if bz == 0 {
		goto v
	}
	g = k
d:
	if uint32(g) < uint32(int32(uint32(R)>>2)) {
		goto w
	}
	T = R
	U = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	if l2 == 0 {
		goto c
	}
	aZ = aG
	goto l
a:
	if uint32(f) < uint32(int32(uint32(J)>>2)) {
		goto x
	}
	O = J
	P = u
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	aZ = Z
	goto l
y:
	Fn34(m, 4, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	goto c
A:
	aJ = 2
	aK = 31
	aL = 0
	al = l2 << (uint(aJ) % 32)
	aM = aL
B:
	aN = H + al
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = int32(int64(aO<<(uint(l3&aK)%32)) | int64(aM))
	am = int32(uint32(aO) >> (uint((aL-l3)&aK) % 32))
	aP = al + 4
	if d<<(uint(aJ)%32) != aP {
		al = aP
		aM = am
		goto B
	}
	if am == 0 {
		k = d
		l = H
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != bp {
		ap = H
		goto m
	}
	N = c + 8
	bq = m.G0
	q = bq - 16
	m.G0 = q
	an = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aR = aQ << 1
	if uint32(an) < uint32(aR) {
		goto C
	}
	ao = an
D:
	Fn202(m, q+an, aQ, br, ao)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bs != 1 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, bt, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	L = 1077248
	bo = m.G0
	b = bo - 32
	m.G0 = b
	if uint32(d) < uint32(l2) {
		goto G
	}
	if uint32(d) < uint32(d) {
		goto H
	}
	Y = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(l2) <= uint32(d) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	Fn92(m, 1048753, b+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	I = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v == I {
		f = I
		goto a
	}
	aj = v << 2
	bm = *(*int32)(unsafe.Add(a, uint32(u+aj+-4)))
	if bm == 0 {
		goto K
	}
	f = v
	goto a
j:
	if uint32(d) < uint32(l2) {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 != d {
		goto A
	}
	k = l2
	l = H
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	if l2 == 1 {
		az = r
		goto M
	}
	ae = l2<<2 + -4
	if ae == 0 {
		goto N
	}
	base.MemoryFill(m, r, int32(0), ae)
N:
	az = ae + r
M:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	bc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	t = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(t) <= uint32(w-l2) {
		goto O
	}
	F = c + 20
	bd = m.G0
	p = bd - 16
	m.G0 = p
	af = t + l2
	if uint32(t) <= uint32(af) {
		goto P
	}
	aA = 0
	Fn27(m, aA, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if ac == 0 {
		e = D
		goto b
	}
	ad = ac
	E = h & 1073741823
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(i+-4+ad)))
	if bb != 0 {
		goto R
	}
	ax = ad + -4
	if ax == 0 {
		e = D
		goto b
	}
	ad = ax
	E = E + -1
	goto Q
S:
	if l3&255 != 0 {
		goto z
	}
	a2 = 4
	goto k
q:
	B = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if B == 0 {
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	C = B << 2
	ab = Fn1865(m, C)
	a = m.M
	if ab == 0 {
		goto y
	}
	if C == 0 {
		goto T
	}
	base.MemoryCopy(m, ab, a9, C)
T:
	i = ab
	h = B
	s = B
	goto r
p:
	au = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == au {
		goto U
	}
	z = l1
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	av = a8 + l2 + 1
	if uint32(av) < uint32(l2) {
		goto W
	}
	w = av
X:
	aa = w << 2
	aw = 0
	if 1073741823 < uint32(w) {
		A = aw
		goto n
	}
	if 2147483644 < uint32(aa) {
		A = aw
		goto n
	}
	r = Fn1865(m, aa)
	a = m.M
	if r != 0 {
		goto L
	}
	A = 4
n:
	if A == 0 {
		goto Y
	}
	Fn34(m, A, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	z = Z
	goto V
W:
	w = au
	goto X
Y:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(E) < uint32(h) {
		goto Z
	}
	ay = h
aa:
	e = ay
	goto b
Z:
	ay = E
	goto aa
i:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai + t
	if l3&255 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = Z
	d = bl
	goto j
o:
	aF = t << 2
	if aF == 0 {
		ai = G
		goto i
	}
	base.MemoryCopy(m, aE+G<<2, bc, aF)
	ai = G
	goto i
O:
	if t == 0 {
		ai = l2
		goto i
	}
	G = l2
	aE = r
	goto o
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = bk
	aE = bj
	goto o
P:
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	be = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aC = aB << 1
	if uint32(af) < uint32(aC) {
		goto ac
	}
	ag = af
ad:
	aD = 4
	if uint32(aD) < uint32(ag) {
		goto ae
	}
	ah = aD
af:
	Fn202(m, p+4, aB, be, ah)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bf != 1 {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, bg, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ag = aC
	goto ad
ae:
	ah = ag
	goto af
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bi
	m.G0 = p + 16
	goto ab
K:
	if aj == 0 {
		f = I
		goto a
	}
	ak = aj
	K = v & 1073741823
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(u+-4+ak)))
	if bn != 0 {
		goto ai
	}
	aH = ak + -4
	if aH == 0 {
		f = I
		goto a
	}
	ak = aH
	K = K + -1
	goto ah
ai:
	if uint32(K) < uint32(v) {
		goto aj
	}
	aI = v
ak:
	f = aI
	goto a
aj:
	aI = K
	goto ak
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5 | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049228, b+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	a4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4 | base.I64_extend_i32_u(b+8)
	Fn92(m, 1049171, b+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(ap+d<<2))) = am
	aS = d + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS
	k = aS
	l = ap
	goto f
al:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = bw
	goto m
C:
	ao = aR
	goto D
E:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bv
	m.G0 = q + 16
	goto al
am:
	Fn34(m, 4, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bx = m.G0
	j = bx - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076713
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if uint32(J) < uint32(f) {
		goto an
	}
	aq = 0
	if J == aq {
		O = aq
		P = u
		goto h
	}
	if f == 0 {
		Fn1868(m, u)
		a = m.M
		O = aq
		P = 4
		goto h
	}
	aT = f << 2
	aU = Fn1870(m, u, aT)
	a = m.M
	if aU == 0 {
		goto am
	}
	O = f
	P = aU
	goto h
v:
	if ar == 0 {
		g = Q
		goto d
	}
	as = ar
	S = k & 1073741823
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(l+-4+as)))
	if bA != 0 {
		goto ap
	}
	aV = as + -4
	if aV == 0 {
		g = Q
		goto d
	}
	as = aV
	S = S + -1
	goto ao
ap:
	if uint32(S) < uint32(k) {
		goto aq
	}
	aW = k
ar:
	g = aW
	goto d
aq:
	aW = S
	goto ar
w:
	if uint32(R) < uint32(g) {
		goto as
	}
	at = 0
	if R == at {
		T = at
		U = l
		goto g
	}
	if g != 0 {
		goto at
	}
	Fn1868(m, l)
	a = m.M
	T = at
	U = 4
	goto g
as:
	bB = m.G0
	n = bB - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1076713
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aX = g << 2
	aY = Fn1870(m, l, aX)
	a = m.M
	if aY != 0 {
		T = g
		U = aY
		goto g
	}
	Fn34(m, 4, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn34(m, 4, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bD = m.G0
	o = bD - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1076713
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bE)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1076752
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if e == 0 {
		Fn1868(m, i)
		a = m.M
		a2 = 4
		goto k
	}
	a0 = e << 2
	a1 = Fn1870(m, i, a0)
	a = m.M
	if a1 == 0 {
		goto au
	}
	V = a1
	W = e
	X = e
	goto e
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, e, j, k, ao, l, n, A, B, V, d, c, W, o, C int32
	var D, X, Y, g, p, ap, q, E, aq, r, s, F, Z, aa, ar, t int32
	var u, G, H, I, J, ab, ac, h, v, K, as, ad, ae, af, ag, ah int32
	var ai, f, at, i, au, av, aj, aw, w, ax, ak, al, ay, az, L, N int32
	var O, P, am, Q, R, S, T, x, aA, y, z, U, aB int32
	var aC, aD, aE, aF, aG int64
	_ = ar
	an = m.G0
	b = an - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if j != 1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto l
	}
	A = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
a:
	m.G0 = b + 48
	return
k:
	switch e {
	default:
	case 1:
		goto m
	case 2:
		goto n
	}
	if j == 0 {
		goto f
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) <= uint32(g) {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = p << 2
	E = Fn1865(m, q)
	a = m.M
	if E == 0 {
		goto q
	}
	if q == 0 {
		goto r
	}
	base.MemoryCopy(m, E, ap, q)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	Fn223(m, b+12, b+36, l1)
	a = m.M
s:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	if Z != 0 {
		goto t
	}
	aa = 1
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aa)
	goto a
v:
	Fn34(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k << 2
	n = Fn1865(m, l)
	a = m.M
	if n == 0 {
		goto v
	}
	if l == 0 {
		A = n
		goto e
	}
	base.MemoryCopy(m, n, ao, l)
	A = n
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 0 {
		goto w
	}
	U = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	aB = 2 - j
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aB)
	goto a
x:
	Fn34(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn34(m, 4, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn34(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn34(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(S)
	goto a
A:
	if uint32(J) < 4 {
		Q = J
		R = I
		S = H
		T = 0
		goto b
	}
	Fn1868(m, I)
	a = m.M
	am = 0
	Q = am
	R = 4
	S = H
	T = am
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(O)
	goto a
h:
	if c != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 17179869184
C:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	aG = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn224(m, b+24, l1)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak != 0 {
		goto D
	}
	al = 1
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = ay
	N = az
	O = al
	P = ak
	goto c
F:
	ai = 0
	goto h
G:
	h = b + 36
	if c != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 17179869184
I:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	aF = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	Fn224(m, b+24, l1)
	a = m.M
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ad) <= uint32(ag) {
		goto J
	}
	L = ae
	N = ag
	O = af
	P = 0
	goto c
K:
	if d != 0 {
		goto L
	}
	G = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn224(m, b+36, l2)
	a = m.M
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == H {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ab != 0 {
		goto M
	}
	ac = 1
N:
	Q = J
	R = I
	S = ac
	T = ab
	goto b
d:
	ar = 0
	aD = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto a
O:
	switch e {
	default:
		ai = 2
		goto h
	case 1:
		goto G
	case 2:
		goto F
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == c {
		goto P
	}
	Y = base.B2i32(uint32(c) < uint32(d)) - base.B2i32(uint32(d) < uint32(c))
Q:
	switch Y & 255 {
	case 0:
		goto d
	case 1:
		goto K
	default:
		goto O
	}
n:
	if j == 0 {
		goto o
	}
	goto f
P:
	if d == 0 {
		goto d
	}
	W = -4
	o = d << 2
R:
	C = *(*int32)(unsafe.Add(a, uint32(V+W+o)))
	D = *(*int32)(unsafe.Add(a, uint32(B+W+o)))
	if C != D {
		goto S
	}
	X = o + -4
	if X == 0 {
		goto d
	}
	o = X
	goto R
S:
	Y = base.B2i32(uint32(D) < uint32(C)) - base.B2i32(uint32(C) < uint32(D))
	goto Q
p:
	if g != 0 {
		goto T
	}
	F = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	Fn223(m, b+12, b+36, l2)
	a = m.M
	goto s
T:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = g << 2
	s = Fn1865(m, r)
	a = m.M
	if s == 0 {
		goto z
	}
	if r == 0 {
		F = s
		goto j
	}
	base.MemoryCopy(m, s, aq, r)
	F = s
	goto j
t:
	aa = e
	goto u
L:
	t = d << 2
	u = Fn1865(m, t)
	a = m.M
	if u == 0 {
		goto y
	}
	if t == 0 {
		G = u
		goto i
	}
	base.MemoryCopy(m, u, V, t)
	G = u
	goto i
M:
	ac = e
	goto N
H:
	v = c << 2
	K = Fn1864(m, v)
	a = m.M
	if K == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	if v == 0 {
		goto V
	}
	base.MemoryCopy(m, K, B, v)
V:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	goto I
U:
	Fn27(m, 4, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1868(m, ae)
	a = m.M
	ah = 0
	L = ad
	N = ah
	O = af
	P = ah
	goto c
B:
	f = c << 2
	at = m.G0
	i = at - 16
	m.G0 = i
	if 4 <= uint32(f) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	au = Fn1872(m, i+12, 4, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if au != 0 {
		goto X
	}
	aj = av
Y:
	w = aj
Z:
	m.G0 = i + 16
	if w == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if f == 0 {
		goto aa
	}
	base.MemoryCopy(m, w, B, f)
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	goto C
W:
	aw = Fn1864(m, f)
	a = m.M
	w = aw
	goto Z
X:
	aj = 0
	goto Y
D:
	al = ai
	goto E
ab:
	Fn34(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = x << 2
	z = Fn1865(m, y)
	a = m.M
	if z == 0 {
		goto ab
	}
	if y == 0 {
		U = z
		goto g
	}
	base.MemoryCopy(m, z, aA, y)
	U = z
	goto g
}
func Fn252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var br, b, c, bs, aq, bt, k, bu, bv, bw, ar, bx, S, as, by, bz int32
	var s, t, T, U, e, at, au, u, v, V, W, f, w, x, X, Y int32
	var g, bA, av, bB, bC, bD, Z, bE, aw, bF, bG, bH, aa, bI, ax, ay int32
	var ab, bJ, i, az, aA, p, y, aB, G, H, aC, aD, ac, aE, z, I int32
	var J, aF, aG, ad, r, aH, aI, aJ, aK, aL, aM, bK, bL, bM, A, aN int32
	var l, ae, aO, K, aP, af, d, bN, n, bO, aQ, bP, bQ, bR, ag, bS int32
	var bT, bU, L, aR, aS, bV, j, bW, aT, bX, bY, bZ, o, b0, aU, b1 int32
	var b2, aV, b3, B, C, ah, ai, h int32
	var b4, b5, b6, N, aW, aj, aX, aY, aZ, a0, D, a1, a2, a3, ak, a4 int64
	var b7, a5, a6, a7, a8, O, P, b8, a9, Q, q, E, ba, bb, bc, bd int64
	var be, F, bf, bg, bh, al, bi, b9, bj, bk, am, bl, R, an, ao, ap int64
	var bm, bn, ca, cb, bo, bp, bq int64
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c & 7 {
	default:
	case 1, 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bs {
	default:
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	}
l:
	aq = 60
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(aq)<<32 | base.I64_extend_i32_u(b+aq)
	bt = m.G0
	k = bt - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1048887
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1095392
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
b:
	B = 6
	C = 88
	ah = Fn1864(m, B)
	a = m.M
	if ah != 0 {
		goto x
	}
	Fn27(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if O < -1 {
		goto b
	}
	bq = O + 1
	if bq < O {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
w:
	Fn252(m, b+80, c+8)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bS != 0 {
		goto z
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn252(m, b+80, c+4)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bT != 1 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = bU
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV
	goto a
v:
	Fn252(m, b+80, c+4)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bI != 0 {
		goto C
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if 4294967295 < uint64(P) {
		goto D
	}
	if 64 <= uint64(P) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(1) << (uint(P) % 64)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
t:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	O = a7 - a8
	if base.B2i32(a7 < a8)^base.B2i32(O < 0) == 0 {
		goto y
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aa)
	goto a
F:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = bH
	goto c
G:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+268))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)+264))
	aa = bF - bG
	goto c
H:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = bE
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(Z)
	goto a
I:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Z = bD
	goto d
J:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(av)+268))
	bC = *(*int32)(unsafe.Add(a, uint32(av)+264))
	Z = bB - bC
	goto d
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = bA
	goto d
n:
	w = 6
	x = 34
	X = Fn1864(m, w)
	a = m.M
	if X != 0 {
		goto L
	}
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	u = 6
	v = 34
	V = Fn1864(m, u)
	a = m.M
	if V != 0 {
		goto M
	}
	Fn27(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 0 {
		goto N
	}
	a6 = 1
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto a
s:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch bw {
	default:
		goto H
	case 1:
		goto G
	case 2:
		goto F
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	goto a
p:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch bv {
	default:
		goto K
	case 1:
		goto J
	case 2:
		goto I
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	goto a
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = bx
	as = ar << 2
	N = 1
P:
	Fn252(m, b+80, S)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 1 {
		goto Q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	at = bz
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	goto a
S:
	a6 = a5
	goto O
T:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	au = as + -4
	if au != 0 {
		S = S + 4
		as = au
		N = a5
		goto P
	}
	goto S
Q:
	aW = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aX = 4294967295
	aY = aj & aX
	aZ = N & aX
	a0 = aY * aZ
	D = 32
	a1 = int64(uint64(aj) >> (uint(D) % 64))
	a2 = a1 * aZ
	a3 = int64(uint64(N) >> (uint(D) % 64))
	ak = a2 + aY*a3
	a4 = a0 + ak<<(uint(D)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1*a3 + (base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(a2)))<<(uint(D)%64) | int64(uint64(ak)>>(uint(D)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(a0))) + (aW*N + aj*aW)
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if b7 == 0 {
		goto T
	}
	s = 6
	t = 93
	T = Fn1864(m, s)
	a = m.M
	if T != 0 {
		goto U
	}
	Fn27(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	at = e
	goto R
W:
	U = Fn1864(m, t)
	a = m.M
	if U != 0 {
		goto X
	}
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.MemoryCopy(m, T, int32(1088664), s)
	goto W
Y:
	e = Fn1864(m, 36)
	a = m.M
	if e == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto V
X:
	base.MemoryCopy(m, U, int32(1089024), t)
	goto Y
Z:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
ab:
	W = Fn1864(m, v)
	a = m.M
	if W != 0 {
		goto ac
	}
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.MemoryCopy(m, V, int32(1089900), u)
	goto ab
ad:
	f = Fn1864(m, 36)
	a = m.M
	if f == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	goto aa
ac:
	base.MemoryCopy(m, W, int32(1089906), v)
	goto ad
ae:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
ag:
	Y = Fn1864(m, x)
	a = m.M
	if Y != 0 {
		goto ah
	}
	Fn27(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.MemoryCopy(m, X, int32(1089900), w)
	goto ag
ai:
	g = Fn1864(m, 36)
	a = m.M
	if g == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	goto af
ah:
	base.MemoryCopy(m, Y, int32(1089940), x)
	goto ai
aj:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	goto a
C:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ag = bR
	goto e
E:
	bN = m.G0
	n = bN - 32
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b+64)
	Fn38(m, n+12, 1059994, n+24)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bQ = Fn677(m, 1088664, 6, aQ, bP)
	a = m.M
	if bO == 0 {
		goto ak
	}
	Fn1867(m, aQ)
	a = m.M
ak:
	m.G0 = n + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b+64)
	ax = b + 80
	ay = 1059887
	ab = b + 72
	bJ = m.G0
	i = bJ - 16
	m.G0 = i
	if ab&1 == 0 {
		goto al
	}
	r = int32(uint32(ab) >> 1)
f:
	if r != 0 {
		goto am
	}
an:
	aK = 0
	aL = 1
ao:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	bK = Fn91(m, i, 1063220, ay, ab)
	a = m.M
	if bK == aM {
		goto ap
	}
	Fn131(m, 1063260, 86, i+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = 6
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ae = Fn1864(m, A)
	a = m.M
	if ae != 0 {
		goto ar
	}
	Fn27(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn27(m, aJ, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aH = Fn1864(m, r)
	a = m.M
	if aH != 0 {
		aK = r
		aL = aH
		goto ao
	}
	aI = r
	aJ = 1
	goto g
al:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if az == 0 {
		goto an
	}
	aA = 0
	p = az
	y = aA
	aB = ay
	G = aA
as:
	H = aB + 1
	if -1 < base.I32_extend8_s(p) {
		goto at
	}
	if p&255 != 128 {
		goto au
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	z = y + aC
	I = H + aC + 2
	J = G
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aF != 0 {
		p = aF
		y = z
		aB = I
		G = J
		goto as
	}
	if J&base.B2i32(uint32(z) < 16) != 0 {
		r = 0
		goto f
	}
	aG = 0
	ad = z << 1
	if ad < aG {
		aI = ad
		aJ = aG
		goto g
	}
	r = ad
	goto f
at:
	aE = p & 255
	z = y + aE
	I = H + aE
	J = G
	goto h
au:
	aD = base.I32_rotr(p&3, int32(8))
	ac = 2
	z = y
	I = H + int32(uint32(aD<<5&1073741824|aD<<7)>>29) + int32(uint32(p)>>1)&ac + int32(uint32(p)>>(uint(ac)%32))&ac
	J = base.B2i32(y == 0) | G
	goto h
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bL
	b8 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = b8
	m.G0 = i + 16
	goto aq
av:
	if bM == 0 {
		ag = d
		goto e
	}
	Fn1868(m, aN)
	a = m.M
	ag = d
	goto e
aw:
	aO = 0
	if l < aO {
		aP = aO
		goto i
	}
	if l != 0 {
		goto ax
	}
	af = 1
j:
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	goto av
ar:
	base.MemoryCopy(m, ae, int32(1088664), A)
	goto aw
az:
	if l == 0 {
		af = K
		goto j
	}
	base.MemoryCopy(m, K, aN, l)
	af = K
	goto j
i:
	Fn27(m, aP, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	K = Fn1864(m, l)
	a = m.M
	if K != 0 {
		goto az
	}
	aP = 1
	goto i
ay:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
A:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	if 4294967295 < uint64(Q) {
		goto aA
	}
	if base.B2i32(Q == 0) == 0 {
		goto aB
	}
	bp = 1
	goto k
aA:
	bZ = m.G0
	o = bZ - 32
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(17))<<32 | base.I64_extend_i32_u(b+72)
	Fn38(m, o+12, 1059778, o+24)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b2 = Fn677(m, 1088664, 6, aU, b1)
	a = m.M
	if b0 == 0 {
		goto aC
	}
	Fn1867(m, aU)
	a = m.M
aC:
	m.G0 = o + 32
	aV = b2
	goto B
aB:
	L = base.I32_wrap_i64(Q)
	q = a9
	E = 1
aD:
	if L&1 == 0 {
		bk = E
		goto aE
	}
	aR = b + 32
	ba = 0
	bb = 4294967295
	bc = q & bb
	bd = E & bb
	be = bc * bd
	F = 32
	bf = int64(uint64(q) >> (uint(F) % 64))
	bg = bf * bd
	bh = int64(uint64(E) >> (uint(F) % 64))
	al = bg + bc*bh
	bi = be + al<<(uint(F)%64)
	*(*int64)(unsafe.Add(a, uint32(aR))) = bi
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = bf*bh + (base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(bg)))<<(uint(F)%64) | int64(uint64(al)>>(uint(F)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(bi) < uint64(be))) + (ba*E + q*ba)
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if b9 != 0 {
		goto aF
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if L == 1 {
		bp = bj
		goto k
	}
	bk = bj
aE:
	aS = b + 16
	am = q & 4294967295
	bl = am * am
	R = 32
	an = int64(uint64(q) >> (uint(R) % 64))
	ao = an * am
	ap = ao + ao
	bm = bl + ap<<(uint(R)%64)
	*(*int64)(unsafe.Add(a, uint32(aS))) = bm
	bn = 0 * q
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = an*an + (base.I64_extend_i32_u(base.B2i32(uint64(ap) < uint64(ao)))<<(uint(R)%64) | int64(uint64(ap)>>(uint(R)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(bm) < uint64(bl))) + (bn + bn)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ca == 0 {
		cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
		L = int32(uint32(L) >> 1)
		q = cb
		E = bk
		goto aD
	}
aF:
	bV = m.G0
	j = bV - 32
	m.G0 = j
	bo = base.I64_extend_i32_u(int32(17)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bo | base.I64_extend_i32_u(b+72)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bo | base.I64_extend_i32_u(b+64)
	Fn38(m, j+4, 1060094, j+16)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bY = Fn677(m, 1088664, 6, aT, bX)
	a = m.M
	if bW == 0 {
		goto aG
	}
	Fn1867(m, aT)
	a = m.M
aG:
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aI:
	ai = Fn1864(m, C)
	a = m.M
	if ai != 0 {
		goto aJ
	}
	Fn27(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.MemoryCopy(m, ah, int32(1088664), B)
	goto aI
aK:
	h = Fn1864(m, 36)
	a = m.M
	if h == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	goto aH
aJ:
	base.MemoryCopy(m, ai, int32(1095304), C)
	goto aK
aL:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bd, i, u, j, k, I, ae, be, c, bf, af, d, bg, ag, ah, ai int32
	var l, J, K, L, e, aj, b, z, n, ak, v, N, al, O, am, an int32
	var ao, ap, P, Q, aq, ar, as, o, at, bh, bi, bj, bk, w, h, au int32
	var av, aw, ax, p, ay, az, bl, bm, bn, bo, A, B, R, S, T, aA int32
	var aB, aC, aD, aE, aF, U, aG, aH, aI, bp, aJ, aK, x, y, q, aL int32
	var V, aM, aN, aO, bq, aP, aQ, aR, W, r, aS, C, br, D, bs, bt int32
	var bu, aT, aU, X, aV, Y, aW, Z, aa, aX, aY, bv, E, aZ, ab, a0 int32
	var ac, a1, bw, a2, a3, F, bx, f, by, G, bz, g, bA, a4, s, t int32
	var a5, a6 int32
	var a7, bB, ad, bC, a8, a9, H, bD, ba, bE, bb, bc, bF, bG int64
	bd = m.G0
	i = bd - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 8
	j = u + l2
	if uint32(j) < uint32(u) {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(k) < 8 {
		goto h
	}
	I = int32(uint32(k+1)>>3) * 7
i:
	if uint32(int32(uint32(I)>>1)) < uint32(j) {
		goto j
	}
	ae = 12
	Fn302(m, l1, i+ae, 63, ae)
	a = m.M
	s = j
	t = -1
a:
	a5 = s
	a6 = t
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	m.G0 = i + 16
	return
c:
	s = a4
	t = 0
	goto a
j:
	af = I + 1
	if uint32(af) < uint32(j) {
		goto l
	}
	d = af
m:
	if uint32(d) < 15 {
		goto n
	}
	if 536870911 < uint32(d) {
		goto o
	}
	bg = base.I32_div_u_s(d<<3, int32(7))
	l = int32(1) << (uint(32-base.I32_clz(bg+-1)) % 32)
p:
	a7 = base.I64_extend_i32_u(l) * 12
	if base.I32_wrap_i64(int64(uint64(a7)>>32)) != 0 {
		G = d
		goto b
	}
	J = base.I32_wrap_i64(a7)
	if 4294967288 < uint32(J) {
		G = J
		goto b
	}
	K = (J + 4) & -8
	L = l + 8
	e = K + L
	if uint32(e) < uint32(K) {
		G = e
		goto b
	}
	if 2147483640 < uint32(e) {
		G = e
		goto b
	}
	aj = Fn1865(m, e)
	a = m.M
	if aj == 0 {
		goto q
	}
	b = aj + K
	if L == 0 {
		goto r
	}
	base.MemoryFill(m, b, int32(255), L)
r:
	z = -1
	n = l + z
	if uint32(l) < 9 {
		goto s
	}
	ak = int32(uint32(l)>>3) * 7
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		a3 = e
		goto u
	}
	bB = *(*int64)(unsafe.Add(a, uint32(v)))
	ad = (bB ^ -1) & -9187201950435737472
	N = 0
	al = u
	O = v
v:
	if ad != 0 {
		H = ad
		Q = N
		aq = O
		goto w
	}
	am = N
	an = O
x:
	ao = 8
	ap = am + ao
	P = an + ao
	bC = *(*int64)(unsafe.Add(a, uint32(P)))
	a8 = -9187201950435737472
	a9 = bC & a8
	if a9 == a8 {
		am = ap
		an = P
		goto x
	}
	H = a9 ^ -9187201950435737472
	Q = ap
	aq = P
w:
	ar = 3
	as = int32(uint32(base.I32_wrap_i64(base.I64_ctz(H)))>>(uint(ar)%32)) + Q
	o = v + (0-as)*12
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o+-12))))
	switch at&ar + -1 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	}
	w = o + -11
	h = int32(uint32(at) >> 2)
d:
	if uint32(h) < 4 {
		x = 0
		y = w
		q = h
		goto e
	}
	au = h + -4
	av = int32(uint32(au)>>2) + 1
	aw = av & 3
	if uint32(au) < 12 {
		aB = 0
		aC = w
		aD = h
		goto A
	}
	ax = 0
	p = w
	ay = h
	az = av & 2147483644
B:
	bl = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	A = 5
	B = 656542357
	R = (bl ^ base.I32_rotl((bm^base.I32_rotl((bn^base.I32_rotl((bo^base.I32_rotl(ax, A))*B, A))*B, A))*B, A)) * B
	S = ay + -16
	T = p + 16
	aA = az + -4
	if aA != 0 {
		ax = R
		p = T
		ay = S
		az = aA
		goto B
	}
	if aw == 0 {
		x = R
		y = T
		q = S
		goto e
	}
	aB = R
	aC = T
	aD = S
A:
	aE = aw
	aF = aB
	U = aC
	aG = aD
C:
	aH = aG + -4
	aI = U + 4
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	aJ = (bp ^ base.I32_rotl(aF, int32(5))) * 656542357
	aK = aE + -1
	if aK != 0 {
		aE = aK
		aF = aJ
		U = aI
		aG = aH
		goto C
	}
	x = aJ
	y = aI
	q = aH
e:
	if q == 0 {
		X = x
		goto f
	}
	aL = q & 3
	if aL != 0 {
		goto D
	}
	aR = y
	W = x
E:
	if uint32(q) < 4 {
		X = W
		goto f
	}
	r = aR
	aS = W
F:
	C = 5
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	D = 656542357
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	aT = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(aS, C)^br)*D, C)^bs)*D, C)^bt)*D, C) ^ bu) * D
	aU = r + 4
	if aU != y+q {
		r = aU
		aS = aT
		goto F
	}
	X = aT
f:
	aV = (base.I32_rotl(X, int32(5)) ^ 255) * 656542357
	Y = aV & n
	bD = *(*int64)(unsafe.Add(a, uint32(b+Y)))
	ba = bD & -9187201950435737472
	if ba != 0 {
		aX = Y
		bc = ba
		goto G
	}
	aW = Y
	Z = 8
H:
	aa = (aW + Z) & n
	bE = *(*int64)(unsafe.Add(a, uint32(b+aa)))
	bb = bE & -9187201950435737472
	if bb == 0 {
		aW = aa
		Z = Z + 8
		goto H
	}
	aX = aa
	bc = bb
G:
	aY = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bc)))>>3) + aX) & n
	bv = int32(*(*int8)(unsafe.Add(a, uint32(b+aY))))
	if bv < 0 {
		E = aY
		goto I
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)))
	E = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bF&-9187201950435737472))) >> 3)
I:
	aZ = int32(uint32(aV) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b+(E+-8)&n+8))) = uint8(aZ)
	ab = -1
	a0 = 12
	ac = b + (E^ab)*a0
	a1 = v + (as^ab)*a0
	bw = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bw
	bG = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = bG
	a2 = al + ab
	if a2 != 0 {
		ad = (H + -1) & H
		N = Q
		al = a2
		O = aq
		goto v
	}
	a3 = ac
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak - u
	if k == 0 {
		s = a3
		t = z
		goto a
	}
	F = (k*12 + 19) & -8
	if k+F == -9 {
		s = F
		t = z
		goto a
	}
	Fn1868(m, v-F)
	a = m.M
	s = F
	t = z
	goto a
g:
	if l4 == 0 {
		a4 = j
		goto c
	}
	be = m.G0
	c = be - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1076484
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = k
	goto i
b:
	if l4 != 0 {
		goto J
	}
	s = G
	t = 0
	goto a
q:
	if l4 != 0 {
		goto K
	}
	a5 = e
	a6 = 8
	goto k
o:
	if l4 == 0 {
		a4 = d
		goto c
	}
	bx = m.G0
	f = bx - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1076484
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = 4
	ah = 8
	if uint32(d) < uint32(ag) {
		goto L
	}
	ai = d&ah + ah
M:
	l = ai
	goto p
l:
	d = j
	goto m
L:
	ai = ag
	goto M
s:
	ak = n
	goto t
y:
	bj = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	bk = *(*int32)(unsafe.Add(a, uint32(o+-8)))
	w = bk
	h = bj
	goto d
z:
	bh = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	bi = *(*int32)(unsafe.Add(a, uint32(o+-8)))
	w = bi
	h = bh
	goto d
D:
	V = y
	aM = x
	aN = aL
N:
	aO = V + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = (base.I32_rotl(aM, int32(5)) ^ bq) * 656542357
	aQ = aN + -1
	if aQ != 0 {
		V = aO
		aM = aP
		aN = aQ
		goto N
	}
	aR = aO
	W = aP
	goto E
K:
	Fn1632(m, e, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bz = m.G0
	g = bz - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1076484
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bC, b, u, bD, bE, aK, bF, bG, aL, aM, bH, G, v, bI, i, H int32
	var aN, aO, bJ, aP, aQ, I, J, bK, bL, bM, bN, bO, K, bP, bQ, bR int32
	var L, w, bS, j, N, aR, aS, bT, aT, aU, O, P, bU, bV, bW, bX int32
	var bY, Q, bZ, b0, b1, R, x, b2, k, S, aV, aW, b3, aX, aY, T int32
	var U, b4, b5, b6, b7, b8, V, b9, ca, aZ, d, cb, W, y, cc, l int32
	var X, a0, a1, cd, a2, a3, Y, Z, ce, cf, cg, ch, ci, aa, a4, cj int32
	var ck, e, f, cl, ab, z, cm, n, ac, a5, a6, cn, a7, a8, ad, ae int32
	var co, cp, cq, cr, cs, af, ct, cu, c, cv, ag, A, cw, o, ah, a9 int32
	var ba, cx, bb, bc, ai, aj, cy, cz, cA, cB, cC, ak, cD, cE, bd, cF int32
	var cG, be, cH, bf, bg, cI, al, B, cJ, p, am, bh, bi, cK, bj, bk int32
	var an, ao, cL, cM, cN, cO, cP, ap, cQ, cR, cS, aq, C, cT, q, ar int32
	var bl, bm, cU, bn, bo, as, at, cV, cW, cX, cY, cZ, au, c0, c1, c2 int32
	var av, D, c3, r, aw, bp, bq, c4, br, bs, ax, ay, c5, c6, c7, c8 int32
	var c9, az, da, db, bt, g, dc, aA, E, dd, s, aB, bu, bv, de, bw int32
	var bx, aC, aD, df, dg, dh, di, dj, aE, dk, dl, h, dm, aF, F, dn int32
	var t, aG, by, bz, do, bA, bB, aH, aI, dp, dq, dr, ds, dt, aJ, du int32
	var dv, dw, dx int32
	var dy int64
	bC = m.G0
	b = bC - 32
	m.G0 = b
	u = Fn1865(m, 128)
	a = m.M
	if u == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = 128
	bD = 91
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == 0 {
		goto p
	}
	bE = 123
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aK&3 + -1 {
	default:
	case 1, 2:
		goto q
	}
	aL = int32(uint32(aK) >> 2)
	aM = l1 + 1
r:
	Fn316(m, b, 1084416, 5)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH != G {
		K = G
		goto a
	}
	v = 1
	bI = m.G0
	i = bI - 16
	m.G0 = i
	H = v + G
	if uint32(v) <= uint32(H) {
		goto s
	}
	aN = 0
	Fn27(m, aN, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	m.G0 = b + 32
	return
p:
	dw = 93
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto b
o:
	Fn34(m, 1, 128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = bF
	aM = bG
	goto r
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = 58
	*(*uint8)(unsafe.Add(a, uint32(bP+K))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + 1
	Fn316(m, b, aM, aL)
	a = m.M
	Fn310(m, b+16, l1+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bR != L {
		Q = L
		goto c
	}
	w = 1
	bS = m.G0
	j = bS - 16
	m.G0 = j
	N = w + L
	if uint32(w) <= uint32(N) {
		goto t
	}
	aR = 0
	Fn27(m, aR, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bO
	goto a
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = 8
	aQ = aO << 1
	if uint32(H) < uint32(aQ) {
		goto v
	}
	I = H
w:
	if uint32(I) < uint32(aP) {
		goto x
	}
	J = I
y:
	Fn433(m, i+4, aO, bJ, J, v, v)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bK != 1 {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bL, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = aQ
	goto w
x:
	J = aP
	goto y
z:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	m.G0 = i + 16
	goto u
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = 44
	*(*uint8)(unsafe.Add(a, uint32(bZ+Q))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + 1
	Fn316(m, b, 1084421, 5)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b1 != R {
		V = R
		goto d
	}
	x = 1
	b2 = m.G0
	k = b2 - 16
	m.G0 = k
	S = x + R
	if uint32(x) <= uint32(S) {
		goto A
	}
	aV = 0
	Fn27(m, aV, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = bY
	goto c
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = 8
	aU = aS << 1
	if uint32(N) < uint32(aU) {
		goto C
	}
	O = N
D:
	if uint32(O) < uint32(aT) {
		goto E
	}
	P = O
F:
	Fn433(m, j+4, aS, bT, P, w, w)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bU != 1 {
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bV, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	O = aU
	goto D
E:
	P = aT
	goto F
G:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	m.G0 = j + 16
	goto B
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = 58
	*(*uint8)(unsafe.Add(a, uint32(b9+V))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V + 1
	aZ = b + 16
	Fn317(m, aZ, b+12)
	a = m.M
	Fn307(m, aZ)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb != W {
		aa = W
		goto e
	}
	y = 1
	cc = m.G0
	l = cc - 16
	m.G0 = l
	X = y + W
	if uint32(y) <= uint32(X) {
		goto H
	}
	a0 = 0
	Fn27(m, a0, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = b8
	goto d
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = 8
	aY = aW << 1
	if uint32(S) < uint32(aY) {
		goto J
	}
	T = S
K:
	if uint32(T) < uint32(aX) {
		goto L
	}
	U = T
M:
	Fn433(m, k+4, aW, b3, U, x, x)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b4 != 1 {
		goto N
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, b5, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	T = aY
	goto K
L:
	U = aX
	goto M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	m.G0 = k + 16
	goto I
e:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa + a4
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = 125
	*(*uint8)(unsafe.Add(a, uint32(cj+aa))) = uint8(ck)
	if l2 == a4 {
		goto f
	}
	e = l1 + 24
O:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cl != ab {
		af = ab
		goto g
	}
	z = 1
	cm = m.G0
	n = cm - 16
	m.G0 = n
	ac = z + ab
	if uint32(z) <= uint32(ac) {
		goto P
	}
	a5 = 0
	Fn27(m, a5, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = ci
	goto e
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = 8
	a3 = a1 << 1
	if uint32(X) < uint32(a3) {
		goto R
	}
	Y = X
S:
	if uint32(Y) < uint32(a2) {
		goto T
	}
	Z = Y
U:
	Fn433(m, l+4, a1, cd, Z, y, y)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ce != 1 {
		goto V
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, cf, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Y = a3
	goto S
T:
	Z = a2
	goto U
V:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ch
	m.G0 = l + 16
	goto Q
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm != aF {
		aJ = aF
		goto h
	}
	F = 1
	dn = m.G0
	t = dn - 16
	m.G0 = t
	aG = F + aF
	if uint32(F) <= uint32(aG) {
		goto W
	}
	by = 0
	Fn27(m, by, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	goto f
g:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = 44
	*(*uint8)(unsafe.Add(a, uint32(ct+af))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af + 1
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != ag {
		ak = ag
		goto i
	}
	A = 1
	cw = m.G0
	o = cw - 16
	m.G0 = o
	ah = A + ag
	if uint32(A) <= uint32(ah) {
		goto Y
	}
	a9 = 0
	Fn27(m, a9, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = cs
	goto g
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = 8
	a8 = a6 << 1
	if uint32(ac) < uint32(a8) {
		goto aa
	}
	ad = ac
ab:
	if uint32(ad) < uint32(a7) {
		goto ac
	}
	ae = ad
ad:
	Fn433(m, n+4, a6, cn, ae, z, z)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if co != 1 {
		goto ae
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, cp, cq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ad = a8
	goto ab
ac:
	ae = a7
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cr
	m.G0 = n + 16
	goto Z
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak + 1
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = 123
	*(*uint8)(unsafe.Add(a, uint32(cD+ak))) = uint8(cE)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+-8))))
	switch bd&3 + -1 {
	default:
	case 1:
		goto af
	case 2:
		goto ag
	}
	bf = int32(uint32(bd) >> 2)
	bg = e + -7
ah:
	Fn316(m, c, 1084416, 5)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cI != al {
		ap = al
		goto j
	}
	B = 1
	cJ = m.G0
	p = cJ - 16
	m.G0 = p
	am = B + al
	if uint32(B) <= uint32(am) {
		goto ai
	}
	bh = 0
	Fn27(m, bh, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = cC
	goto i
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = 8
	bc = ba << 1
	if uint32(ah) < uint32(bc) {
		goto ak
	}
	ai = ah
al:
	if uint32(ai) < uint32(bb) {
		goto am
	}
	aj = ai
an:
	Fn433(m, o+4, ba, cx, aj, A, A)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cy != 1 {
		goto ao
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, cz, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ai = bc
	goto al
am:
	aj = bb
	goto an
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cB
	m.G0 = o + 16
	goto aj
k:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = cH
	bg = be
	goto ah
af:
	cG = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	be = cG
	goto k
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	be = cF
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = 58
	*(*uint8)(unsafe.Add(a, uint32(cQ+ap))) = uint8(cR)
	Fn316(m, c, bg, bf)
	a = m.M
	Fn310(m, b+16, e+4)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cS != aq {
		au = aq
		goto l
	}
	C = 1
	cT = m.G0
	q = cT - 16
	m.G0 = q
	ar = C + aq
	if uint32(C) <= uint32(ar) {
		goto ap
	}
	bl = 0
	Fn27(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cP
	goto j
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = 8
	bk = bi << 1
	if uint32(am) < uint32(bk) {
		goto ar
	}
	an = am
as:
	if uint32(an) < uint32(bj) {
		goto at
	}
	ao = an
au:
	Fn433(m, p+4, bi, cK, ao, B, B)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cL != 1 {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, cM, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	an = bk
	goto as
at:
	ao = bj
	goto au
av:
	cO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cO
	m.G0 = p + 16
	goto aq
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = 44
	*(*uint8)(unsafe.Add(a, uint32(c0+au))) = uint8(c1)
	Fn316(m, c, 1084421, 5)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c2 != av {
		az = av
		goto m
	}
	D = 1
	c3 = m.G0
	r = c3 - 16
	m.G0 = r
	aw = D + av
	if uint32(D) <= uint32(aw) {
		goto aw
	}
	bp = 0
	Fn27(m, bp, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = cZ
	goto l
ap:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = 8
	bo = bm << 1
	if uint32(ar) < uint32(bo) {
		goto ay
	}
	as = ar
az:
	if uint32(as) < uint32(bn) {
		goto aA
	}
	at = as
aB:
	Fn433(m, q+4, bm, cU, at, C, C)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cV != 1 {
		goto aC
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	as = bo
	goto az
aA:
	at = bn
	goto aB
aC:
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cY
	m.G0 = q + 16
	goto ax
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az + 1
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = 58
	*(*uint8)(unsafe.Add(a, uint32(da+az))) = uint8(db)
	bt = b + 16
	Fn317(m, bt, b+12)
	a = m.M
	Fn307(m, bt)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dc != aA {
		aE = aA
		goto n
	}
	E = 1
	dd = m.G0
	s = dd - 16
	m.G0 = s
	aB = E + aA
	if uint32(E) <= uint32(aB) {
		goto aD
	}
	bu = 0
	Fn27(m, bu, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = c9
	goto m
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = 8
	bs = bq << 1
	if uint32(aw) < uint32(bs) {
		goto aF
	}
	ax = aw
aG:
	if uint32(ax) < uint32(br) {
		goto aH
	}
	ay = ax
aI:
	Fn433(m, r+4, bq, c4, ay, D, D)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c5 != 1 {
		goto aJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, c6, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ax = bs
	goto aG
aH:
	ay = br
	goto aI
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c8
	m.G0 = r + 16
	goto aE
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE + 1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = 125
	*(*uint8)(unsafe.Add(a, uint32(dk+aE))) = uint8(dl)
	if e+8 != l1+l2<<4 {
		e = e + 16
		goto O
	}
	goto X
aK:
	dj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = dj
	goto n
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = 8
	bx = bv << 1
	if uint32(aB) < uint32(bx) {
		goto aL
	}
	aC = aB
aM:
	if uint32(aC) < uint32(bw) {
		goto aN
	}
	aD = aC
aO:
	Fn433(m, s+4, bv, de, aD, E, E)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if df != 1 {
		goto aP
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, dg, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aC = bx
	goto aM
aN:
	aD = bw
	goto aO
aP:
	di = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = di
	m.G0 = s + 16
	goto aK
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ + 1
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dv = 93
	*(*uint8)(unsafe.Add(a, uint32(du+aJ))) = uint8(dv)
	goto b
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = dt
	goto h
W:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = 8
	bB = bz << 1
	if uint32(aG) < uint32(bB) {
		goto aR
	}
	aH = aG
aS:
	if uint32(aH) < uint32(bA) {
		goto aT
	}
	aI = aH
aU:
	Fn433(m, t+4, bz, do, aI, F, F)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dp != 1 {
		goto aV
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, dq, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aH = bB
	goto aS
aT:
	aI = bA
	goto aU
aV:
	ds = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ds
	m.G0 = t + 16
	goto aQ
}
func Fn358(m *base.Module, l0 int32) {
	a := m.M
	var D, b, f, n, o, p, E, g, q, r, h, s, d, t, F, G int32
	var H, i, I, c, j, u, v, w, J, k, x, y, l, z, e, A int32
	var K, L, N, O, P, Q, R, B, S, T, U, V, C int32
	D = m.G0
	b = D - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
		o = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		g = 1
		q = E
	} else {
		n = 0
		g = n
		q = n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn359(m, b+36, b)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
	} else {
		h = r
		for {
			s = *(*int32)(unsafe.Add(a, uint32(b)+44))
			d = h + s*24
			t = h + s*12
			F = *(*int32)(unsafe.Add(a, uint32(t)+268))
			if F == 0 {
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(t+268)+4))
				Fn1868(m, G)
				a = m.M
			}
			H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			switch H {
			case 0, 1, 2:
			case 3:
				S = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if S == 0 {
				} else {
					T = *(*int32)(unsafe.Add(a, uint32(d)+8))
					Fn1868(m, T)
					a = m.M
				}
			case 4:
				Fn360(m, d+4)
				a = m.M
				U = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if U == 0 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(d+8)))
					Fn1868(m, V)
					a = m.M
				}
			default:
				i = d + 4
				I = m.G0
				c = I - 48
				m.G0 = c
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				if j != 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
					v = 0
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
					w = *(*int32)(unsafe.Add(a, uint32(i)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
					J = *(*int32)(unsafe.Add(a, uint32(i)+8))
					k = 1
					x = J
				} else {
					u = 0
					k = u
					x = u
				}
				*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
				*(*int32)(unsafe.Add(a, uint32(c))) = k
				Fn359(m, c+36, c)
				a = m.M
				y = *(*int32)(unsafe.Add(a, uint32(c)+36))
				if y == 0 {
				} else {
					l = y
					for {
						z = *(*int32)(unsafe.Add(a, uint32(c)+44))
						e = l + z*24
						A = l + z*12
						K = *(*int32)(unsafe.Add(a, uint32(A)+268))
						if K == 0 {
						} else {
							L = *(*int32)(unsafe.Add(a, uint32(A+268)+4))
							Fn1867(m, L)
							a = m.M
						}
						N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
						switch N {
						case 0, 1, 2:
						case 3:
							O = *(*int32)(unsafe.Add(a, uint32(e)+4))
							if O == 0 {
							} else {
								P = *(*int32)(unsafe.Add(a, uint32(e)+8))
								Fn1867(m, P)
								a = m.M
							}
						case 4:
							Fn360(m, e+4)
							a = m.M
							Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
							if Q == 0 {
							} else {
								R = *(*int32)(unsafe.Add(a, uint32(e+8)))
								Fn1867(m, R)
								a = m.M
							}
						default:
							Fn358(m, e+4)
							a = m.M
						}
						Fn359(m, c+36, c)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(c)+36))
						if B != 0 {
							l = B
							continue
						}
						break
						break
					}
				}
				m.G0 = c + 48
			}
			Fn359(m, b+36, b)
			a = m.M
			C = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if C != 0 {
				h = C
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 48
	return
}
func Fn360(m *base.Module, l0 int32) {
	a := m.M
	var aU, u, G, aV, v, aW, aX, w, d, aY, i, g, H, j, e, I int32
	var o, J, K, L, N, O, P, Q, R, S, x, T, U, V, aZ, a0 int32
	var a1, a2, a3, a4, a5, W, X, y, p, z, A, a6, k, Y, q, Z int32
	var aa, a7, l, n, h, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, a8, a9, ba, bb, bc, bd, be, ar, as, B, r int32
	var at, bf, bg, bh, b, c, bi, C, au, av, aw, bj, D, ax, ay, E int32
	var az, f, aA, bk, bl, bm, bn, bo, bp, bq, aB, br, bs, bt, bu, aC int32
	var bv, bw, bx, aD, aE, aF, aG, aH, aI, aJ, aK, aL, F, aM, aN, by int32
	var bz, bA, bB, bC, bD, bE, aO, aP, s, t, aQ, aR, aS, aT int32
	aU = m.G0
	u = aU - 16
	m.G0 = u
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		aT = u
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = u
	aW = G
	aX = aV
	w = 0
j:
	d = aX + w*24
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aY {
	case 0, 1, 2:
		goto b
	case 3:
		goto k
	case 4:
		goto l
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H == 0 {
		goto m
	}
	j = i
	e = g
	I = H
	o = 0
n:
	if o == 0 {
		goto o
	}
	p = o
	z = e
	A = j
p:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+402)))
	if uint32(a6) <= uint32(z) {
		goto q
	}
	l = p
	n = z
	h = A
r:
	if h != 0 {
		goto s
	}
	B = n + 1
	r = l
f:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l + n*24
	at = l + n*12
	bf = *(*int32)(unsafe.Add(a, uint32(at)+268))
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(at+268)+4))
		Fn1868(m, bg)
		a = m.M
	}
	bh = m.G0
	b = bh - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bi {
	case 0, 1, 2:
		goto a
	case 3:
		goto t
	case 4:
		goto u
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 0 {
		goto v
	}
	au = 0
	D = au
	ax = au
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn359(m, b+36, b)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay == 0 {
		goto a
	}
	E = ay
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = E + az*24
	aA = E + az*12
	bk = *(*int32)(unsafe.Add(a, uint32(aA)+268))
	if bk == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aA+268)+4))
	Fn1867(m, bl)
	a = m.M
y:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bm {
	case 0, 1, 2:
		goto c
	case 3:
		goto z
	case 4:
		goto A
	default:
	}
	Fn358(m, f+4)
	a = m.M
c:
	Fn359(m, b+36, b)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aB != 0 {
		E = aB
		goto x
	}
a:
	m.G0 = b + 48
	aC = I + -1
	if aC != 0 {
		j = 0
		e = B
		I = aC
		o = r
		goto n
	}
	s = r
d:
	t = s
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+264))
	if aQ == 0 {
		aR = t
		goto g
	}
	Fn1868(m, t)
	a = m.M
	t = aQ
	goto B
e:
	m.G0 = aT + 16
	return
C:
	aT = v
	goto e
b:
	aS = w + 1
	if aS != aW {
		w = aS
		goto j
	}
	goto C
g:
	Fn1868(m, aR)
	a = m.M
	goto b
m:
	if g != 0 {
		goto D
	}
	s = i
	goto d
h:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aR = bx
	goto g
k:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bw == 0 {
		goto b
	}
	goto h
l:
	Fn360(m, d+4)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bv == 0 {
		goto b
	}
	goto h
o:
	J = 0
	if e == J {
		y = j
		goto i
	}
	K = e & 7
	if K == 0 {
		x = j
		T = e
		goto E
	}
	L = j
	N = e
	O = K
F:
	P = -1
	Q = N + P
	R = *(*int32)(unsafe.Add(a, uint32(L)+408))
	S = O + P
	if S != 0 {
		L = R
		N = Q
		O = S
		goto F
	}
	x = R
	T = Q
E:
	if uint32(e) < 8 {
		y = x
		goto i
	}
	U = x
	V = T
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+408))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+408))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+408))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+408))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+408))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+408))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+408))
	W = *(*int32)(unsafe.Add(a, uint32(a5)+408))
	X = V + -8
	if X != 0 {
		U = W
		V = X
		goto G
	}
	y = W
i:
	p = y
	z = J
	A = 0
	goto p
q:
	k = p
	Y = A
H:
	q = *(*int32)(unsafe.Add(a, uint32(k)+264))
	if q == 0 {
		goto I
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+400)))
	Fn1868(m, k)
	a = m.M
	aa = Y + 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+402)))
	if uint32(Z) < uint32(a7) {
		l = q
		n = Z
		h = aa
		goto r
	}
	k = q
	Y = aa
	goto H
I:
	Fn1868(m, k)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = l + n<<2 + 412
	ac = h & 7
	if ac != 0 {
		goto J
	}
	al = ab
	am = o
	an = h
K:
	ao = 0
	if uint32(h) < 8 {
		B = ao
		r = am
		goto f
	}
	ap = al
	aq = an
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+408))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+408))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+408))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+408))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+408))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+408))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+408))
	as = aq + -8
	if as != 0 {
		ap = ar + 408
		aq = as
		goto L
	}
	B = ao
	r = ar
	goto f
J:
	ad = ab
	ae = ac
	af = h
M:
	ag = -1
	ah = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ad)))
	aj = ai + 408
	ak = ae + ag
	if ak != 0 {
		ad = aj
		ae = ak
		af = ah
		goto M
	}
	al = aj
	am = ai
	an = ah
	goto K
u:
	Fn360(m, c+4)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bt == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn1867(m, bu)
	a = m.M
	goto a
t:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn1867(m, bs)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = 1
	ax = bj
	goto w
A:
	Fn360(m, f+4)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bp == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Fn1867(m, bq)
	a = m.M
	goto c
z:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bn == 0 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn1867(m, bo)
	a = m.M
	goto c
D:
	aD = g & 7
	if aD != 0 {
		goto N
	}
	aL = g
	F = i
O:
	if uint32(g) < 8 {
		s = F
		goto d
	}
	aM = aL
	aN = F
P:
	by = *(*int32)(unsafe.Add(a, uint32(aN)+408))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+408))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+408))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+408))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+408))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+408))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+408))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+408))
	aP = aM + -8
	if aP != 0 {
		aM = aP
		aN = aO
		goto P
	}
	s = aO
	goto d
N:
	aE = g
	aF = aD
	aG = i
Q:
	aH = -1
	aI = aE + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aG)+408))
	aK = aF + aH
	if aK != 0 {
		aE = aI
		aF = aK
		aG = aJ
		goto Q
	}
	aL = aI
	F = aJ
	goto O
}
func Fn364(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, a0, c, g, w, ab, J, K, ac, b, ad, ae, e, af, a1, ag int32
	var a2, a3, ah, d, a4, a5, f, a6, l, a7, ai, x, aj, y, q, L int32
	var N, ak, a8, al, am, a9, an, ao, ap, aq, ar, z, O, ba, as, bb int32
	var n, h, at, au, A, av, aw, P, bc, ax, ay, Q, bd, az, aA, be int32
	var bf, aB, r, bg, aC, bh, R, B, aD, i, aE, s, o, aF, bi, S int32
	var aG, bj, C, bk, j, T, aH, bl, aI, U, bm, bn, bo, bp, bq, aJ int32
	var aK, aL, D, aM, aN, aO, V, W, aP, t, aQ, aR, aS, aT, aU, aV int32
	var br, bs, p, k, aW, aX, X, bt, u, bu, aY, bv, Y, E, Z, aa int32
	var bw, aZ, bx, v, F, by, G, H int32
	var bz, bA int64
	I = 0
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	Fn268(m, c+12, c+24)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = Fn782(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	ab = w + g&31<<4
	J = *(*int32)(unsafe.Add(a, uint32(w)+512))
	K = int32(1) << (uint(g) % 32)
	if J&K == I {
		aP = w
		t = ab
		aQ = J
		aR = K
		aS = I
		goto d
	}
	ac = w
	b = ab
	ad = J
	ae = K
	e = 5
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af == 2 {
		goto m
	}
	switch af {
	default:
	case 1:
		goto n
	}
	a1 = Fn269(m, b+8, c+16)
	a = m.M
	if a1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+512)) = ad | ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	switch a3 + 1 {
	case 0:
		F = ag
		goto a
	case 1:
		Y = a2
		E = ag
		goto e
	default:
	}
	bt = m.G0
	u = bt - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1093516
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1093460
	Fn1601(m, u+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = c + 32
	return
a:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = by + 1
	G = 0
	H = F
	goto b
p:
	Fn92(m, 1083036, 81, 1094908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bx = m.G0
	v = bx - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1093516
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 1093460
	Fn1601(m, v+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn34(m, 4, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = 1
	if Y&7 != 0 {
		G = Z
		H = E
		goto b
	}
	aa = Y + -8
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = bw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	if aZ != 0 {
		G = Z
		H = E
		goto b
	}
	Fn244(m, c+24)
	a = m.M
	G = Z
	H = E
	goto b
w:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	aY = o + 4
	bv = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = l3
	Y = bu
	E = bv
	goto e
o:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 31 < uint32(e) {
		goto x
	}
	if aV != 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = Fn783(m, aU, aT, br, l2, l3, g, e)
	a = m.M
	aX = 2
	X = bs
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	F = X
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(aP)+512)) = aR | aQ
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	F = aS
	goto a
z:
	aP = D
	t = aN
	aQ = V
	aR = W
	aS = aO
	goto d
m:
	aL = 4
	D = Fn782(m, b+aL)
	a = m.M
	aM = int32(uint32(g) >> (uint(e) % 32))
	aN = D + aM&31<<(uint(aL)%32)
	aO = e + 5
	V = *(*int32)(unsafe.Add(a, uint32(D)+512))
	W = int32(1) << (uint(aM) % 32)
	if V&W != 0 {
		ac = D
		b = aN
		ad = V
		ae = W
		e = aO
		goto l
	}
	goto z
n:
	ah = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4 != 1 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5 != 1 {
		goto B
	}
	aD = e
	i = d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if s == 0 {
		aG = aD
		goto D
	}
	o = aE
	aF = s << 3
E:
	bi = Fn269(m, c+24, o)
	a = m.M
	if bi != 0 {
		goto w
	}
	S = aF + -8
	if S != 0 {
		o = o + 8
		aF = S
		goto E
	}
	aG = S
D:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if s != bj {
		aJ = aE
		goto g
	}
	C = i + 8
	bk = m.G0
	j = bk - 16
	m.G0 = j
	T = 4
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aI = aH << 1
	if uint32(T) < uint32(aI) {
		goto F
	}
	U = T
G:
	Fn433(m, j+T, aH, bl, U, 4, 8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm != 1 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bn, bo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	aD = R
	i = B
	goto C
B:
	r = Fn1865(m, 24)
	a = m.M
	if r == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967297
	bz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bA
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + aC
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bh + aC
	R = e
	B = r
	goto c
A:
	f = Fn1865(m, 24)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l != 0 {
		goto I
	}
	z = e
	O = 4
h:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	as = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		R = z
		B = f
		goto c
	}
	bb = m.G0
	n = bb - 16
	m.G0 = n
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if au == 0 {
		goto J
	}
	A = at
	av = au
K:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if aw&7 != 0 {
		goto i
	}
	P = aw + -8
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = bc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	if ax != 0 {
		goto i
	}
	Fn244(m, n+8)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ay&7 != 0 {
		goto j
	}
	Q = ay + -8
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	if az != 0 {
		goto j
	}
	Fn244(m, n+12)
	a = m.M
j:
	aA = av + -1
	if aA != 0 {
		A = A + 8
		av = aA
		goto K
	}
J:
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if be == 0 {
		goto L
	}
	Fn1867(m, at)
	a = m.M
L:
	if h == -1 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	if aB != 0 {
		goto k
	}
	Fn1867(m, h)
	a = m.M
k:
	m.G0 = n + 16
	R = z
	B = f
	goto c
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = l << 3
	x = Fn1865(m, ai)
	a = m.M
	if x == 0 {
		goto u
	}
	aj = l
	y = 0
	q = a7
M:
	if l<<3 == y {
		z = q
		O = x
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if N&7 != 0 {
		goto N
	}
	ak = N + -8
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al == 0 {
		goto f
	}
N:
	if L&7 != 0 {
		goto O
	}
	am = L + -8
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an == 0 {
		goto f
	}
O:
	ao = 8
	ap = q + ao
	aq = x + y
	*(*int32)(unsafe.Add(a, uint32(aq))) = N
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = L
	ar = aj + -1
	if ar != 0 {
		aj = ar
		y = y + ao
		q = ap
		goto M
	}
	z = ap
	O = x
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s + 1
	aK = aJ + s<<3
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(aK))) = l2
	F = aG
	goto a
P:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = bq
	goto g
F:
	U = aI
	goto G
H:
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bp
	m.G0 = j + 16
	goto P
x:
	if aV != 0 {
		goto s
	}
	p = Fn1865(m, 16)
	a = m.M
	if p == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	k = Fn1865(m, 24)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	aW = 2
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	aX = 1
	X = k
	goto y
}
func Fn408(m *base.Module, l0 int32) {
	a := m.M
	var bD, b, bE, bF, bG, aa, ab, ac, ad, bH, ae, O, e, bI, bJ, af int32
	var ag, bK, g, bL, ah, bM, bN, bO, d, ai, q, o, aj, r, j, ak int32
	var z, al, am, an, ao, ap, aq, ar, as, at, P, au, av, aw, bP, bQ int32
	var bR, bS, bT, bU, bV, ax, ay, Q, A, R, S, bW, s, az, B, aA int32
	var aB, bX, C, D, k, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, bY, bZ, b0, b1, b2, b3, b4, aS, aT, T, E int32
	var aU, aV, aW, l, aX, b5, b6, b7, b8, b9, ca, cb, aY, cc, cd, ce int32
	var cf, aZ, a0, a1, a2, a3, a4, a5, a6, a7, U, a8, a9, cg, ch, ci int32
	var cj, ck, cl, cm, ba, bb, F, G, bc, h, V, cn, bd, co, c, cp int32
	var be, bf, cq, cr, cs, bg, t, ct, H, bh, cu, u, bi, cv, bj, p int32
	var bk, cw, v, bl int32
	var bm, cx, w, W, I, bn, J, cy, x, X, bo, f, bp, i, y, bq int64
	var Y, n, br, K, bs, bt, Z, bu, bv, bw, bx, by, bz, bA, bB, L int64
	var bC, cz, N int64
	_, _ = bE, bG
	bD = m.G0
	b = bD - 64
	m.G0 = b
	bm = *(*int64)(unsafe.Add(a, _consts[5]))
	if bm != 0 {
		J = bm
		goto j
	}
	cx = *(*int64)(unsafe.Add(a, _consts[9]))
	w = cx
k:
	if w == -1 {
		goto l
	}
	bE = 0
	W = w + 1
	I = *(*int64)(unsafe.Add(a, _consts[9]))
	bF = base.B2i32(I == w)
	if I == w {
		goto m
	}
	bn = I
n:
	*(*int64)(unsafe.Add(a, _consts[9])) = bn
	if bF == 0 {
		w = I
		goto k
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = W
	J = W
j:
	cy = *(*int64)(unsafe.Add(a, _consts[6]))
	if J == cy {
		goto o
	}
	bG = 0
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	ab = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aa)
	if aa != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, _consts[6])) = J
	ad = ab
q:
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1136632
	ae = b + 16
	x = J
	O = bH
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != O {
		goto s
	}
	i = x
	h = O
a:
	y = 0
	V = 100000000
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	bq = 9223372036854775807
	if uint64(y) < uint64(bq) {
		goto t
	}
	Y = bq
u:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	cn = 0
	bd = b + 16
	co = m.G0
	c = co - 112
	m.G0 = c
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(cn)
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cp
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 999999999 < uint32(be) {
		t = 28
		goto v
	}
	br = *(*int64)(unsafe.Add(a, uint32(bd)))
	if br < 0 {
		L = n
		goto d
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bf
	K = 0
	Fn1876(m, c, br, K, 1000000000, K, c+20)
	a = m.M
	bs = -1
	bt = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Z = K - bt&1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(Z^bt != K)|base.B2i32(cq != bf) != 0 {
		L = bs
		goto d
	}
	if Z < 0 {
		L = bs
		goto d
	}
	bu = -1
	bv = *(*int64)(unsafe.Add(a, uint32(c)))
	bw = bv + base.I64_extend_i32_u(be)
	bx = 0
	by = base.I64_extend_i32_u(base.B2i32(uint64(bw) < uint64(bv))) + Z
	bz = bx - by&1
	if bz < bx {
		goto w
	}
	bA = bw
x:
	if bz^by != 0 {
		goto y
	}
	bB = bA
z:
	L = bB
d:
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = L
	cr = Fn1790(m, c+64, c+24, 1, c+60)
	a = m.M
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	if (cr|cs)&65535 != 0 {
		goto A
	}
	bg = 0
B:
	t = bg
v:
	m.G0 = c + 112
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	bC = y - Y
	if t == 0 {
		N = bC
		H = t
		goto C
	}
	if t != 27 {
		goto D
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = cz + bC
	H = ct
C:
	if 0 < H {
		y = N
		V = H
		goto f
	}
	if N != 0 {
		y = N
		V = H
		goto f
	}
	x = i
	O = h
	goto r
l:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = W
	goto n
p:
	bk = 16
	cw = m.G0
	v = cw - bk
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + bk
	bl = 1125320
	Fn77(m, 0, v+8, bl, v+12, bl, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cv = m.G0
	bj = 16
	p = cv - bj
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(p))) = 1126760
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(bj)<<32 | base.I64_extend_i32_u(p)
	Fn92(m, 1050220, p+8, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	if ac == -1 {
		goto E
	}
	ad = ac + 1
	goto q
D:
	bh = 0
	cu = m.G0
	u = cu - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1127928
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 48
	bi = 1125336
	Fn77(m, bh, u+8, bi, u+12, bi, bh, b, 1127932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn409(m, b+16, e, bI)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(64))<<32 | base.I64_extend_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x<<8 | 255
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 12
	bJ = Fn91(m, b+48, 1084168, 1063161, b+40)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bJ == 0 {
		goto F
	}
	ag = 255
	if af&ag != ag {
		goto G
	}
	bK = m.G0
	g = bK - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1084192
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1084280
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = F
H:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+264))
	if bc == 0 {
		goto I
	}
	Fn1868(m, G)
	a = m.M
	G = bc
	goto H
J:
	if o != 0 {
		goto K
	}
	F = q
	goto b
L:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ce == 0 {
		i = f
		h = e
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1868(m, cf)
	a = m.M
	i = f
	h = e
	goto a
M:
	Fn360(m, ae|4)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cc == 0 {
		i = f
		h = e
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1868(m, cd)
	a = m.M
	i = f
	h = e
	goto a
N:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		i = f
		h = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aj == 0 {
		goto J
	}
	r = q
	j = o
	ak = aj
	z = 0
O:
	if z == 0 {
		goto P
	}
	A = z
	R = j
	S = r
Q:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(A)+402)))
	if uint32(bW) <= uint32(R) {
		goto R
	}
	C = A
	D = R
	k = S
S:
	if k != 0 {
		goto T
	}
	T = D + 1
	E = C
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	aU = b + 48
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	l = aV + aW*24
	aX = aV + aW*12
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)+268))
	if b5 == 0 {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aX+268)+4))
	Fn1867(m, b6)
	a = m.M
U:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch b7 {
	case 0, 1, 2:
		goto c
	case 3:
		goto V
	case 4:
		goto W
	default:
	}
	Fn358(m, l+4)
	a = m.M
h:
	aY = ak + -1
	if aY != 0 {
		r = 0
		j = T
		ak = aY
		z = E
		goto O
	}
	F = E
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	bO = m.G0
	d = bO - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(d))) = 1097096
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1096996
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	bp = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(bp)%64) | base.I64_extend_i32_u(d+8)
	ai = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(ai)<<(uint(bp)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+ai, 1097124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bN {
	case 0, 1, 2:
		i = f
		h = e
		goto a
	case 3:
		goto L
	case 4:
		goto M
	default:
		goto N
	}
G:
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bo = 255
	if X&bo != bo {
		goto X
	}
	f = int64(uint64(X) >> 8)
	goto e
F:
	if af&255 != 3 {
		f = x
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	m.T0[bM].(func(*base.Module, int32))(m, ah)
	a = m.M
	f = x
	goto e
P:
	al = 0
	if j == al {
		Q = r
		goto i
	}
	am = j & 7
	if am == 0 {
		P = r
		au = j
		goto Y
	}
	an = r
	ao = j
	ap = am
Z:
	aq = -1
	ar = ao + aq
	as = *(*int32)(unsafe.Add(a, uint32(an)+408))
	at = ap + aq
	if at != 0 {
		an = as
		ao = ar
		ap = at
		goto Z
	}
	P = as
	au = ar
Y:
	if uint32(j) < 8 {
		Q = P
		goto i
	}
	av = P
	aw = au
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(av)+408))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+408))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+408))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+408))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+408))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+408))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+408))
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+408))
	ay = aw + -8
	if ay != 0 {
		av = ax
		aw = ay
		goto aa
	}
	Q = ax
i:
	A = Q
	R = al
	S = 0
	goto Q
R:
	s = A
	az = S
ab:
	B = *(*int32)(unsafe.Add(a, uint32(s)+264))
	if B == 0 {
		goto ac
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(s)+400)))
	Fn1868(m, s)
	a = m.M
	aB = az + 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(B)+402)))
	if uint32(aA) < uint32(bX) {
		C = B
		D = aA
		k = aB
		goto S
	}
	s = B
	az = aB
	goto ab
ac:
	Fn1868(m, s)
	a = m.M
	Fn80(m, 1070412, 43, 1082988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aC = C + D<<2 + 412
	aD = k & 7
	if aD != 0 {
		goto ad
	}
	aM = aC
	aN = z
	aO = k
ae:
	aP = 0
	if uint32(k) < 8 {
		T = aP
		E = aN
		goto g
	}
	aQ = aM
	aR = aO
af:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+408))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+408))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+408))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+408))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+408))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+408))
	aS = *(*int32)(unsafe.Add(a, uint32(b4)+408))
	aT = aR + -8
	if aT != 0 {
		aQ = aS + 408
		aR = aT
		goto af
	}
	T = aP
	E = aS
	goto g
ad:
	aE = aC
	aF = aD
	aG = k
ag:
	aH = -1
	aI = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	aK = aJ + 408
	aL = aF + aH
	if aL != 0 {
		aE = aK
		aF = aL
		aG = aI
		goto ag
	}
	aM = aK
	aN = aJ
	aO = aI
	goto ae
c:
	goto h
W:
	Fn360(m, l+4)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ca == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l+8)))
	Fn1867(m, cb)
	a = m.M
	goto c
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b8 == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn1867(m, b9)
	a = m.M
	goto h
K:
	aZ = o & 7
	if aZ != 0 {
		goto ah
	}
	a7 = o
	U = q
ai:
	if uint32(o) < 8 {
		F = U
		goto b
	}
	a8 = a7
	a9 = U
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(a9)+408))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+408))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+408))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+408))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+408))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+408))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+408))
	ba = *(*int32)(unsafe.Add(a, uint32(cm)+408))
	bb = a8 + -8
	if bb != 0 {
		a8 = bb
		a9 = ba
		goto aj
	}
	F = ba
	goto b
ah:
	a0 = o
	a1 = aZ
	a2 = q
ak:
	a3 = -1
	a4 = a0 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)+408))
	a6 = a1 + a3
	if a6 != 0 {
		a0 = a4
		a1 = a6
		a2 = a5
		goto ak
	}
	a7 = a4
	U = a5
	goto ai
I:
	Fn1868(m, G)
	a = m.M
	i = f
	h = e
	goto a
t:
	Y = y
	goto u
w:
	bA = bu
	goto x
y:
	bB = bu
	goto z
A:
	bg = 58
	goto B
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, R, b, E, F, S, T, U, V, W, X, Y, c, Z, o, y int32
	var d, aa, p, z, A, ab, ac, B, ad, g, e, G, ae, C, af, k int32
	var ag, ah, H, ai, h, l, I, J, K, q, i, f, aj, D, ak, n int32
	var al, am, L, an, j, r, s, N, O, t, P, Q, u, v, w int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay float32
	var az float64
	x = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < x {
		goto h
	}
	F = 21
i:
	switch F {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ab)
a:
	m.G0 = b + 48
	return
b:
	if w == 0 {
		goto E
	}
	Fn34(m, w, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if v == 0 {
		goto F
	}
	Fn34(m, v, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn34(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = i << 5
	if 134217727 < uint32(i) {
		w = x
		goto b
	}
	if 2147483640 < uint32(f) {
		w = x
		goto b
	}
	if f != 0 {
		goto J
	}
	u = 8
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = g << 4
	G = 0
	if 268435455 < uint32(g) {
		v = G
		goto c
	}
	if 2147483640 < uint32(e) {
		v = G
		goto c
	}
	if e != 0 {
		goto K
	}
	q = 8
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto a
B:
	B = Fn1865(m, 16)
	a = m.M
	if B == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn473(m, B, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483629
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483630
	goto a
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn473(m, A, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483631
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto a
z:
	A = Fn1865(m, 16)
	a = m.M
	if A != 0 {
		goto L
	}
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483632
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483633
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	goto a
w:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto M
	}
	z = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483634
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483635
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aq
	goto a
u:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto N
	}
	y = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483636
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483637
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483638
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = az
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483639
	ay = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = ay
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483640
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(W)
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(V)
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483644
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(S)
	goto a
h:
	F = E ^ -2147483648
	goto i
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn1865(m, c)
	a = m.M
	if o == 0 {
		goto I
	}
	if c == 0 {
		y = o
		goto g
	}
	base.MemoryCopy(m, o, Z, c)
	y = o
	goto g
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Fn1865(m, d)
	a = m.M
	if p == 0 {
		goto H
	}
	if d == 0 {
		z = p
		goto f
	}
	base.MemoryCopy(m, p, aa, d)
	z = p
	goto f
K:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = 8
	af = m.G0
	k = af - 16
	m.G0 = k
	if uint32(C) <= uint32(e) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	ag = Fn1872(m, k+12, C, e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ag != 0 {
		goto P
	}
	H = ah
Q:
	h = H
R:
	m.G0 = k + 16
	if h == 0 {
		v = C
		goto c
	}
	if g == 0 {
		q = h
		goto e
	}
	l = 0
	I = g
S:
	if e == l {
		q = h
		goto e
	}
	Fn473(m, b, ae+l)
	a = m.M
	J = h + l
	as = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(J))) = at
	K = I + -1
	if K != 0 {
		l = l + 16
		I = K
		goto S
	}
	q = h
	goto e
O:
	ai = Fn1864(m, e)
	a = m.M
	h = ai
	goto R
P:
	H = 0
	goto Q
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	ak = m.G0
	n = ak - 16
	m.G0 = n
	if uint32(D) <= uint32(f) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	al = Fn1872(m, n+12, D, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al != 0 {
		goto U
	}
	L = am
V:
	j = L
W:
	m.G0 = n + 16
	if j == 0 {
		w = D
		goto b
	}
	if i == 0 {
		u = j
		goto d
	}
	r = aj
	s = 0
	N = i
X:
	if f == s {
		u = j
		goto d
	}
	O = 16
	Fn473(m, b+O, r)
	a = m.M
	Fn473(m, b+32, r+O)
	a = m.M
	t = j + s
	au = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = ax
	P = 32
	Q = N + -1
	if Q != 0 {
		r = r + P
		s = s + P
		N = Q
		goto X
	}
	u = j
	goto d
T:
	an = Fn1864(m, f)
	a = m.M
	j = an
	goto W
U:
	L = 0
	goto V
F:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b6, b, b7, s, b8, b9, aQ, ca, u, cb, h, cc, cd, aR, ce, aS int32
	var cf, aT, cg, ch, F, ci, cj, aU, ck, aV, cl, v, cm, i, cn, co int32
	var aW, cp, aX, cq, aY, cr, cs, G, au, aZ, ct, w, cu, j, cv, cw int32
	var a0, cx, a1, cy, a2, cz, cA, H, a3, cB, x, cC, k, cD, cE, a4 int32
	var cF, a5, cG, a6, cH, cI, I, a7, cJ, y, cK, l, cL, cM, a8, cN int32
	var a9, cO, ba, cP, cQ, cR, bb, cS, cT, bc, bd, ac, cU, c, cV, ad int32
	var cW, cX, cY, cZ, c0, c1, be, c2, c3, c4, c5, c6, J, c7, ae, bf int32
	var c8, d, c9, af, da, db, dc, dd, de, df, bg, dg, dh, di, dj, K int32
	var bh, dk, dl, bi, dm, z, dn, n, do, dp, bj, dq, bk, dr, bl, ds int32
	var dt, t, du, bm, dv, A, dw, o, dx, dy, bn, dz, bo, dA, bp, dB int32
	var dC, L, dD, bq, dE, B, dF, p, dG, dH, br, dI, bs, dJ, bt, dK int32
	var dL, dM, bu, dN, dO, bv, dP, bw, bx, ag, dQ, e, dR, ah, dS, dT int32
	var dU, dV, dW, dX, by, dY, dZ, d0, d1, d2, N, d3, ai, bz, d4, f int32
	var d5, aj, d6, d7, d8, d9, ea, eb, bA, ec, ed, ee, ef, O, bB, eg int32
	var eh, bC, ei, C, ej, q, ek, el, bD, em, bE, en, bF, eo, ep, eq int32
	var bG, er, D, es, r, et, eu, bH, ev, bI, ew, bJ, ex, ey, P, Q int32
	var bK, bL, E, ez, av, R, g int32
	var bM, eA, S, aw, ak, bN, ax, eB, eC, eD, bO, eE, T, ay, al, bP int64
	var az, eF, eG, eH, bQ, eI, U, aA, am, bR, aB, eJ, eK, eL, bS, eM int64
	var V, aC, an, bT, aD, eN, eO, eP, bU, eQ, W, aE, ao, bV, aF, eR int64
	var eS, eT, eU, eV, bW, eW, X, aG, ap, bX, aH, eX, bY, eY, Y, aI int64
	var aq, bZ, aJ, eZ, e0, e1, b0, e2, Z, aK, ar, b1, aL, e3, e4, e5 int64
	var e6, e7, b2, e8, aa, aM, as, b3, aN, e9, b4, fa, ab, aO, at, b5 int64
	var aP, fb, fc, fd, fe, ff, fg, fh, fi int64
	_, _, _, _, _, _, _, _, _, _ = cc, cn, cv, cD, cL, do, dx, dG, ek, et
	b6 = m.G0
	b = b6 - 48
	m.G0 = b
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b7 == 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b8 == 1 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	aQ = 16
	ca = m.G0
	u = ca - aQ
	m.G0 = u
	cb = *(*int32)(unsafe.Add(a, uint32(b+aQ)))
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	bM = *(*int64)(unsafe.Add(a, _consts[5]))
	if bM != 0 {
		ax = bM
		goto t
	}
	eA = *(*int64)(unsafe.Add(a, _consts[9]))
	S = eA
u:
	if S == -1 {
		goto v
	}
	cc = 0
	aw = S + 1
	ak = *(*int64)(unsafe.Add(a, _consts[9]))
	cd = base.B2i32(ak == S)
	if ak == S {
		goto w
	}
	bN = ak
x:
	*(*int64)(unsafe.Add(a, _consts[9])) = bN
	if cd == 0 {
		S = ak
		goto u
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aw
	ax = aw
t:
	eB = *(*int64)(unsafe.Add(a, uint32(h)))
	if ax == eB {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(aR)
	if aR != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = ax
A:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	Fn1703(m, b+32, u+8, 1088081, 1)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	if aT != 0 {
		goto B
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
B:
	m.G0 = u + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ch == 255 {
		goto g
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b+16)))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto C
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return g
h:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b+16)))
	R = Fn1864(m, 20)
	a = m.M
	if R != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn307(m, b+16)
	a = m.M
	g = av
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 10
	bK = b + 32
	bL = 0
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto E
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b+16)))
	Q = Fn1864(m, 20)
	a = m.M
	if Q != 0 {
		goto F
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	g = 0
	goto a
s:
	Fn92(m, 1083036, 81, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = Fn449(m, cj, 1084994, 11)
	a = m.M
	if aU != 0 {
		g = aU
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	aV = 16
	cl = m.G0
	v = cl - aV
	m.G0 = v
	cm = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	i = *(*int32)(unsafe.Add(a, uint32(cm)))
	bO = *(*int64)(unsafe.Add(a, _consts[5]))
	if bO != 0 {
		az = bO
		goto H
	}
	eE = *(*int64)(unsafe.Add(a, _consts[9]))
	T = eE
I:
	if T == -1 {
		goto J
	}
	cn = 0
	ay = T + 1
	al = *(*int64)(unsafe.Add(a, _consts[9]))
	co = base.B2i32(al == T)
	if al == T {
		goto K
	}
	bP = al
L:
	*(*int64)(unsafe.Add(a, _consts[9])) = bP
	if co == 0 {
		T = al
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = ay
	az = ay
H:
	eF = *(*int64)(unsafe.Add(a, uint32(i)))
	if az == eF {
		goto M
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(aW)
	if aW != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = az
O:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	Fn1703(m, b+32, v+8, 1088096, 1)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aY
	if aY != 0 {
		goto P
	}
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cr)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
P:
	m.G0 = v + 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cs == 255 {
		goto Q
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b+16)))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto R
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn1598(m, 0, u+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bN = aw
	goto x
y:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aS == -1 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS + 1
	goto A
T:
	g = F
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto T
U:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1598(m, 0, v+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bP = ay
	goto L
M:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aX == -1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aX + 1
	goto O
Q:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	aZ = 16
	ct = m.G0
	w = ct - aZ
	m.G0 = w
	cu = *(*int32)(unsafe.Add(a, uint32(b+aZ)))
	j = *(*int32)(unsafe.Add(a, uint32(cu)))
	bQ = *(*int64)(unsafe.Add(a, _consts[5]))
	if bQ != 0 {
		aB = bQ
		goto V
	}
	eI = *(*int64)(unsafe.Add(a, _consts[9]))
	U = eI
W:
	if U == -1 {
		goto X
	}
	cv = 0
	aA = U + 1
	am = *(*int64)(unsafe.Add(a, _consts[9]))
	cw = base.B2i32(am == U)
	if am == U {
		goto Y
	}
	bR = am
Z:
	*(*int64)(unsafe.Add(a, _consts[9])) = bR
	if cw == 0 {
		U = am
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aA
	aB = aA
V:
	eJ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aB == eJ {
		goto aa
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(a0)
	if a0 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = aB
ac:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	Fn1703(m, b+32, w+8, 1088079, 1)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	if a2 != 0 {
		goto ad
	}
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cz)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
ad:
	m.G0 = w + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cA == 255 {
		goto ae
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b+16)))
	H = Fn1864(m, 20)
	a = m.M
	if H != 0 {
		goto af
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	g = G
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto ag
ah:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn1598(m, 0, w+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bR = aA
	goto Z
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a1 == -1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a1 + 1
	goto ac
ae:
	if l2 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	a3 = 16
	cB = m.G0
	x = cB - a3
	m.G0 = x
	cC = *(*int32)(unsafe.Add(a, uint32(b+a3)))
	k = *(*int32)(unsafe.Add(a, uint32(cC)))
	bS = *(*int64)(unsafe.Add(a, _consts[5]))
	if bS != 0 {
		aD = bS
		goto aj
	}
	eM = *(*int64)(unsafe.Add(a, _consts[9]))
	V = eM
ak:
	if V == -1 {
		goto al
	}
	cD = 0
	aC = V + 1
	an = *(*int64)(unsafe.Add(a, _consts[9]))
	cE = base.B2i32(an == V)
	if an == V {
		goto am
	}
	bT = an
an:
	*(*int64)(unsafe.Add(a, _consts[9])) = bT
	if cE == 0 {
		V = an
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aC
	aD = aC
aj:
	eN = *(*int64)(unsafe.Add(a, uint32(k)))
	if aD == eN {
		goto ao
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(a4)
	if a4 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	Fn1703(m, b+32, x+8, 1088097, 1)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a6
	if a6 != 0 {
		goto ar
	}
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
ar:
	m.G0 = x + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cI == 255 {
		goto G
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b+16)))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto as
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	g = H
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	a7 = 16
	cJ = m.G0
	y = cJ - a7
	m.G0 = y
	cK = *(*int32)(unsafe.Add(a, uint32(b+a7)))
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	bU = *(*int64)(unsafe.Add(a, _consts[5]))
	if bU != 0 {
		aF = bU
		goto au
	}
	eQ = *(*int64)(unsafe.Add(a, _consts[9]))
	W = eQ
av:
	if W == -1 {
		goto aw
	}
	cL = 0
	aE = W + 1
	ao = *(*int64)(unsafe.Add(a, _consts[9]))
	cM = base.B2i32(ao == W)
	if ao == W {
		goto ax
	}
	bV = ao
ay:
	*(*int64)(unsafe.Add(a, _consts[9])) = bV
	if cM == 0 {
		W = ao
		goto av
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aE
	aF = aE
au:
	eR = *(*int64)(unsafe.Add(a, uint32(l)))
	if aF == eR {
		goto az
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(a8)
	if a8 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = aF
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	Fn1703(m, b+32, y+8, 1088080, 1)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ba
	if ba != 0 {
		goto aC
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(cP)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
aC:
	m.G0 = y + 16
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cQ != 255 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	cR = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(cR)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bb&3 + -1 {
	default:
	case 1, 2:
		goto aD
	}
	bc = int32(uint32(bb) >> 2)
	bd = l1 + 1
aE:
	ac = b + 8
	cU = m.G0
	c = cU - 16
	m.G0 = c
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cV == 1 {
		goto aF
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cW == 1 {
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	Fn1734(m, c, c+8, 1088081, 1)
	a = m.M
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cY == 255 {
		goto k
	}
	eS = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eS
	cZ = Fn1550(m, c+8)
	a = m.M
	J = cZ
c:
	m.G0 = c + 16
	if J != 0 {
		g = J
		goto a
	}
	Fn310(m, b+16, l1+12)
	a = m.M
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if c7 != 0 {
		goto i
	}
	ae = b + 8
	bf = 16
	c8 = m.G0
	d = c8 - bf
	m.G0 = d
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if c9 == 1 {
		goto aG
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if da == 1 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	Fn1734(m, d, d+8, 1088081, 1)
	a = m.M
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dc == 255 {
		goto l
	}
	eU = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eU
	dd = Fn1550(m, d+8)
	a = m.M
	K = dd
d:
	m.G0 = d + 16
	if K != 0 {
		av = K
		goto b
	}
	Fn307(m, b+16)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh&65280 == 0 {
		goto m
	}
	if bh&1 != 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dl
	bi = 16
	dm = m.G0
	z = dm - bi
	m.G0 = z
	dn = *(*int32)(unsafe.Add(a, uint32(b+bi)))
	n = *(*int32)(unsafe.Add(a, uint32(dn)))
	bW = *(*int64)(unsafe.Add(a, _consts[5]))
	if bW != 0 {
		aH = bW
		goto aH
	}
	eW = *(*int64)(unsafe.Add(a, _consts[9]))
	X = eW
aI:
	if X == -1 {
		goto aJ
	}
	do = 0
	aG = X + 1
	ap = *(*int64)(unsafe.Add(a, _consts[9]))
	dp = base.B2i32(ap == X)
	if ap == X {
		goto aK
	}
	bX = ap
aL:
	*(*int64)(unsafe.Add(a, _consts[9])) = bX
	if dp == 0 {
		X = ap
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aG
	aH = aG
aH:
	eX = *(*int64)(unsafe.Add(a, uint32(n)))
	if aH == eX {
		goto aM
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(dq)
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(bj)
	if bj != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = aH
aO:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	Fn1703(m, b+32, z+8, 1088064, 1)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = dr + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bl
	if bl != 0 {
		goto aP
	}
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
aP:
	m.G0 = z + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dt != 255 {
		goto j
	}
m:
	if l2 == 1 {
		goto n
	}
	t = l1 + 24
aQ:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du
	bm = 16
	dv = m.G0
	A = dv - bm
	m.G0 = A
	dw = *(*int32)(unsafe.Add(a, uint32(b+bm)))
	o = *(*int32)(unsafe.Add(a, uint32(dw)))
	bY = *(*int64)(unsafe.Add(a, _consts[5]))
	if bY != 0 {
		aJ = bY
		goto aR
	}
	eY = *(*int64)(unsafe.Add(a, _consts[9]))
	Y = eY
aS:
	if Y == -1 {
		goto aT
	}
	dx = 0
	aI = Y + 1
	aq = *(*int64)(unsafe.Add(a, _consts[9]))
	dy = base.B2i32(aq == Y)
	if aq == Y {
		goto aU
	}
	bZ = aq
aV:
	*(*int64)(unsafe.Add(a, _consts[9])) = bZ
	if dy == 0 {
		Y = aq
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aI
	aJ = aI
aR:
	eZ = *(*int64)(unsafe.Add(a, uint32(o)))
	if aJ == eZ {
		goto aW
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(bn)
	if bn != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = aJ
aY:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	Fn1703(m, b+32, A+8, 1088081, 1)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bp = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bp
	if bp != 0 {
		goto aZ
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
aZ:
	m.G0 = A + 16
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dC == 255 {
		goto a0
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b+16)))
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
ap:
	Fn1598(m, 0, x+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bT = aC
	goto an
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a5 == -1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5 + 1
	goto aq
a3:
	g = I
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto a3
a4:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn1598(m, 0, y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bV = aE
	goto ay
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a9 == -1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a9 + 1
	goto aB
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = cS
	bd = cT
	goto aE
aF:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c0 = 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(c0)
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	be = Fn449(m, c1, 1084416, 5)
	a = m.M
	if be != 0 {
		J = be
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c2
	Fn1734(m, c, c+8, 1088096, 1)
	a = m.M
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c3 != 255 {
		eT = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = eT
		c4 = Fn1550(m, c+8)
		a = m.M
		J = c4
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c6 = Fn449(m, c5, bd, bc)
	a = m.M
	J = c6
	goto c
aG:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(ae)+1)) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	bg = Fn449(m, df, 1084421, 5)
	a = m.M
	if bg != 0 {
		K = bg
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dg
	Fn1734(m, d, d+8, 1088096, 1)
	a = m.M
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dh != 255 {
		eV = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = eV
		di = Fn1550(m, d+8)
		a = m.M
		K = di
		goto d
	}
	dj = Fn448(m, b+bf, af)
	a = m.M
	K = dj
	goto d
a5:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn1598(m, 0, z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bX = aG
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bk == -1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk + 1
	goto aO
n:
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq
	bG = 16
	er = m.G0
	D = er - bG
	m.G0 = D
	es = *(*int32)(unsafe.Add(a, uint32(b+bG)))
	r = *(*int32)(unsafe.Add(a, uint32(es)))
	b4 = *(*int64)(unsafe.Add(a, _consts[5]))
	if b4 != 0 {
		aP = b4
		goto a6
	}
	fa = *(*int64)(unsafe.Add(a, _consts[9]))
	ab = fa
a7:
	if ab == -1 {
		goto a8
	}
	et = 0
	aO = ab + 1
	at = *(*int64)(unsafe.Add(a, _consts[9]))
	eu = base.B2i32(at == ab)
	if at == ab {
		goto a9
	}
	b5 = at
ba:
	*(*int64)(unsafe.Add(a, _consts[9])) = b5
	if eu == 0 {
		ab = at
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aO
	aP = aO
a6:
	fb = *(*int64)(unsafe.Add(a, uint32(r)))
	if aP == fb {
		goto bb
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	ev = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ev)
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(bH)
	if bH != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = aP
bd:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	Fn1703(m, b+32, D+8, 1088097, 1)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bJ = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bJ
	if bJ != 0 {
		goto be
	}
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ex)
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
be:
	m.G0 = D + 16
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ey != 255 {
		goto bf
	}
	g = 0
	goto a
bg:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn1598(m, 0, A+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bZ = aI
	goto aV
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bo == -1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bo + 1
	goto aY
a0:
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dD
	bq = 16
	dE = m.G0
	B = dE - bq
	m.G0 = B
	dF = *(*int32)(unsafe.Add(a, uint32(b+bq)))
	p = *(*int32)(unsafe.Add(a, uint32(dF)))
	b0 = *(*int64)(unsafe.Add(a, _consts[5]))
	if b0 != 0 {
		aL = b0
		goto bh
	}
	e2 = *(*int64)(unsafe.Add(a, _consts[9]))
	Z = e2
bi:
	if Z == -1 {
		goto bj
	}
	dG = 0
	aK = Z + 1
	ar = *(*int64)(unsafe.Add(a, _consts[9]))
	dH = base.B2i32(ar == Z)
	if ar == Z {
		goto bk
	}
	b1 = ar
bl:
	*(*int64)(unsafe.Add(a, _consts[9])) = b1
	if dH == 0 {
		Z = ar
		goto bi
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aK
	aL = aK
bh:
	e3 = *(*int64)(unsafe.Add(a, uint32(p)))
	if aL == e3 {
		goto bm
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(dI)
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(br)
	if br != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = aL
bo:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	Fn1703(m, b+32, B+8, 1088080, 1)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bt = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bt
	if bt != 0 {
		goto bp
	}
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(dK)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
bp:
	m.G0 = B + 16
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dL != 255 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	dM = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(dM)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(t+-8))))
	switch bu&3 + -1 {
	default:
	case 1:
		goto bq
	case 2:
		goto br
	}
	bw = int32(uint32(bu) >> 2)
	bx = t + -7
bs:
	ag = b + 8
	dQ = m.G0
	e = dQ - 16
	m.G0 = e
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dR == 1 {
		goto bt
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if dS == 1 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT
	Fn1734(m, e, e+8, 1088081, 1)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dU == 255 {
		goto o
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = e4
	dV = Fn1550(m, e+8)
	a = m.M
	N = dV
e:
	m.G0 = e + 16
	if N != 0 {
		g = N
		goto a
	}
	Fn310(m, b+16, t+4)
	a = m.M
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d3 == 1 {
		goto i
	}
	ai = b + 8
	bz = 16
	d4 = m.G0
	f = d4 - bz
	m.G0 = f
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if d5 == 1 {
		goto bu
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if d6 == 1 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d7
	Fn1734(m, f, f+8, 1088081, 1)
	a = m.M
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d8 == 255 {
		goto p
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e6
	d9 = Fn1550(m, f+8)
	a = m.M
	O = d9
f:
	m.G0 = f + 16
	if O != 0 {
		av = O
		goto b
	}
	Fn307(m, b+16)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bB&65280 == 0 {
		goto q
	}
	if bB&1 != 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eh
	bC = 16
	ei = m.G0
	C = ei - bC
	m.G0 = C
	ej = *(*int32)(unsafe.Add(a, uint32(b+bC)))
	q = *(*int32)(unsafe.Add(a, uint32(ej)))
	b2 = *(*int64)(unsafe.Add(a, _consts[5]))
	if b2 != 0 {
		aN = b2
		goto bv
	}
	e8 = *(*int64)(unsafe.Add(a, _consts[9]))
	aa = e8
bw:
	if aa == -1 {
		goto bx
	}
	ek = 0
	aM = aa + 1
	as = *(*int64)(unsafe.Add(a, _consts[9]))
	el = base.B2i32(as == aa)
	if as == aa {
		goto by
	}
	b3 = as
bz:
	*(*int64)(unsafe.Add(a, _consts[9])) = b3
	if el == 0 {
		aa = as
		goto bw
	}
	*(*int64)(unsafe.Add(a, _consts[5])) = aM
	aN = aM
bv:
	e9 = *(*int64)(unsafe.Add(a, uint32(q)))
	if aN == e9 {
		goto bA
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(bD)
	if bD != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = aN
bC:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	Fn1703(m, b+32, C+8, 1088064, 1)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = en + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bF
	if bF != 0 {
		goto bD
	}
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
bD:
	m.G0 = C + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ep != 255 {
		goto j
	}
q:
	if t+8 != l1+l2<<4 {
		t = t + 16
		goto aQ
	}
	goto n
bE:
	g = L
	goto a
a1:
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = e1
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto bE
bF:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn1598(m, 0, B+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	b1 = aK
	goto bl
bm:
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bs == -1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bs + 1
	goto bo
r:
	dP = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = dP
	bx = bv
	goto bs
bq:
	dO = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	bv = dO
	goto r
br:
	dN = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	bv = dN
	goto r
bt:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dW = 2
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	by = Fn449(m, dX, 1084416, 5)
	a = m.M
	if by != 0 {
		N = by
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dY
	Fn1734(m, e, e+8, 1088096, 1)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dZ != 255 {
		e5 = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = e5
		d0 = Fn1550(m, e+8)
		a = m.M
		N = d0
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d2 = Fn449(m, d1, bx, bw)
	a = m.M
	N = d2
	goto e
bu:
	Fn80(m, 1083036, 40, 1086616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(ai)+1)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	bA = Fn449(m, eb, 1084421, 5)
	a = m.M
	if bA != 0 {
		O = bA
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ec
	Fn1734(m, f, f+8, 1088096, 1)
	a = m.M
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ed != 255 {
		e7 = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = e7
		ee = Fn1550(m, f+8)
		a = m.M
		O = ee
		goto f
	}
	ef = Fn448(m, b+bz, aj)
	a = m.M
	O = ef
	goto f
bG:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn1598(m, 0, C+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b3 = aM
	goto bz
bA:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bE == -1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bE + 1
	goto bC
bH:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn1598(m, 0, D+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	b5 = aO
	goto ba
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bI == -1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bI + 1
	goto bd
bf:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b+16)))
	P = Fn1864(m, 20)
	a = m.M
	if P != 0 {
		goto bI
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	g = P
	goto a
bI:
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	goto bJ
bK:
	g = Q
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = ff
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto bK
bL:
	av = E
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bL
	ez = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ez
	fg = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(E))) = fg
	goto bL
bM:
	g = R
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = fi
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	goto bM
}
func Fn631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, d, e, c, ac, F, G, aW, H, aX, ah, aY, ad, ai, aZ int32
	var a0, q, a1, I, J, a2, K, a3, aj, a4, ae, ak, a5, a6, r, a7 int32
	var L, N, a8, O, a9, P, ba, al, bb, Q, am, bc, bd, s, be, bf int32
	var an, bg, ao, g, R, bh, w, bi, bj, bk, bl, bm, bn, bo, ap, bp int32
	var aq, bq, ar, h, S, br, x, bs, bt, bu, bv, bw, bx, by, as, bz int32
	var at, bA, au, i, T, bB, y, bC, bD, bE, bF, bG, bH, bI, av, bJ int32
	var aw, bK, ax, j, U, bL, z, bM, bN, bO, bP, bQ, bR, bS, ay, bT int32
	var az, bU, aA, k, V, bV, A, bW, bX, bY, bZ, b0, b1, b2, aB, W int32
	var b3, n, b4, b5, b6, b7, X, b8, B, b9, ca, cb, cc, cd, ce, cf int32
	var aC, aD, cg, ch, ci, aE, cj, aF, l, Y, ck, C, cl, cm, cn, co int32
	var cp, cq, cr, aG, aH, aI, aJ, cs, ct, o, cu, cv, D, cw, cx, cy int32
	var cz, cA, cB, cC, aK, cD, Z, cE, p, cF, cG, cH, cI, aa, cJ, E int32
	var cK, cL, cM, cN, cO, cP, cQ, aL, af, aM, cR, cS, t, cT, ag, aN int32
	var cU, cV, u, cW, ab, aO, cX, cY, v, cZ, c0, f int32
	var c1, c2, c3, c4, c5, aP, c6, c7, aQ, c8, c9, aR, da, db, aS, dc int64
	var dd, aT, de, df, dg, dh, di, aU, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr float64
	aV = m.G0
	b = aV - 128
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c) <= uint32(e) {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	switch ac + -91 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto l
	case 11:
		goto m
	case 19:
		goto n
	case 25:
		goto o
	case 32:
		goto p
	default:
	}
	switch ac + -34 {
	case 0:
		goto q
	default:
	case 11:
		goto r
	}
l:
	if uint32((ac+-48)&255) < 10 {
		goto s
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 10
	aH = e + 1
	if uint32(c) < uint32(aH) {
		goto t
	}
	aI = aH
u:
	Fn1543(m, b+8, d, c, aI)
	a = m.M
	aJ = b + 112
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto v
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 128
	return f
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = c0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 5
	Fn1543(m, b+48, d, c, ab)
	a = m.M
	aO = b + 112
	cX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 5
	Fn1543(m, b+32, d, c, ag)
	a = m.M
	aN = b + 112
	cU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 5
	Fn1543(m, b+16, d, c, af)
	a = m.M
	aM = b + 112
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn541(m, b+80, l0, 1)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if dk != -1 {
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = cD
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	Fn1574(m, b+100, l0+12, l0)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg == 2 {
		f = aD
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	ci = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(ci)
	aE = b + 112
	cj = m.G0
	aF = 48
	l = cj - aF
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	dh = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = di
	aU = 32
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aU)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aU)%64) | base.I64_extend_i32_u(l+16)
	Y = Fn1553(m, 1049437, l+32)
	a = m.M
	m.G0 = l + aF
	ck = m.G0
	C = ck - 16
	m.G0 = C
	cl = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cl == 0 {
		goto B
	}
	aG = Y
C:
	m.G0 = C + 16
	f = aG
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	Fn541(m, b+64, l0, 0)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if de == -1 {
		goto w
	}
	W = b + 64
	b3 = m.G0
	n = b3 - 16
	m.G0 = n
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	switch b4 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	dq = *(*float64)(unsafe.Add(a, uint32(W)+8))
	b5 = 3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = dq
f:
	X = Fn1556(m, n, l1, 1086412)
	a = m.M
	m.G0 = n + 16
	b8 = m.G0
	B = b8 - 16
	m.G0 = B
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if b9 == 0 {
		goto F
	}
	aC = X
G:
	m.G0 = B + 16
	f = aC
	goto a
H:
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(bT)
	az = b + 112
	bU = m.G0
	aA = 48
	k = bU - aA
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	dc = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dd
	aT = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aT)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aT)%64) | base.I64_extend_i32_u(k+16)
	V = Fn1553(m, 1049437, k+32)
	a = m.M
	m.G0 = k + aA
	bV = m.G0
	A = bV - 16
	m.G0 = A
	bW = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bW == 0 {
		goto I
	}
	aB = V
J:
	m.G0 = A + 16
	f = aB
	goto a
K:
	bJ = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(bJ)
	aw = b + 112
	bK = m.G0
	ax = 48
	j = bK - ax
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	da = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = db
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aS)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aS)%64) | base.I64_extend_i32_u(j+16)
	U = Fn1553(m, 1049437, j+32)
	a = m.M
	m.G0 = j + ax
	bL = m.G0
	z = bL - 16
	m.G0 = z
	bM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bM == 0 {
		goto L
	}
	ay = U
M:
	m.G0 = z + 16
	f = ay
	goto a
N:
	bz = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bz)
	at = b + 112
	bA = m.G0
	au = 48
	i = bA - au
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	c8 = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c9
	aR = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aR)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aR)%64) | base.I64_extend_i32_u(i+16)
	T = Fn1553(m, 1049437, i+32)
	a = m.M
	m.G0 = i + au
	bB = m.G0
	y = bB - 16
	m.G0 = y
	bC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bC == 0 {
		goto O
	}
	av = T
P:
	m.G0 = y + 16
	f = av
	goto a
p:
	bp = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bp)
	aq = b + 112
	bq = m.G0
	ar = 48
	h = bq - ar
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	c6 = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = c7
	aQ = 32
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aQ)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aQ)%64) | base.I64_extend_i32_u(h+16)
	S = Fn1553(m, 1049437, h+32)
	a = m.M
	m.G0 = h + ar
	br = m.G0
	x = br - 16
	m.G0 = x
	bs = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bs == 0 {
		goto Q
	}
	as = S
R:
	m.G0 = x + 16
	f = as
	goto a
k:
	bf = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bf)
	an = b + 112
	bg = m.G0
	ao = 48
	g = bg - ao
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1086412
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	c4 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c5
	aP = 32
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(aP)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(aP)%64) | base.I64_extend_i32_u(g+16)
	R = Fn1553(m, 1049437, g+32)
	a = m.M
	m.G0 = g + ao
	bh = m.G0
	w = bh - 16
	m.G0 = w
	bi = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bi == 0 {
		goto S
	}
	ap = R
T:
	m.G0 = w + 16
	f = ap
	goto a
m:
	L = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	if uint32(c) <= uint32(L) {
		ab = L
		goto b
	}
	N = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+L))))
	if a8 != 97 {
		Q = N
		goto e
	}
	if c == N {
		ab = c
		goto b
	}
	O = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+N))))
	if a9 == 108 {
		goto U
	}
	Q = O
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9
	Fn1543(m, b+56, d, c, Q)
	a = m.M
	am = b + 112
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto V
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	if uint32(c) <= uint32(I) {
		ag = I
		goto c
	}
	J = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	if a2 != 114 {
		ae = J
		goto g
	}
	if c == J {
		ag = c
		goto c
	}
	K = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	if a3 == 117 {
		goto W
	}
	ae = K
g:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9
	Fn1543(m, b+40, d, c, ae)
	a = m.M
	ak = b + 112
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto X
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	if uint32(c) <= uint32(F) {
		af = F
		goto d
	}
	G = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	if aW != 117 {
		ad = G
		goto h
	}
	if c == G {
		af = c
		goto d
	}
	H = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+G))))
	if aX == 108 {
		goto Y
	}
	ad = H
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9
	Fn1543(m, b+24, d, c, ad)
	a = m.M
	ai = b + 112
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto Z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if H == c {
		af = c
		goto d
	}
	ah = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	if aY == 108 {
		goto N
	}
	ad = ah
	goto h
aa:
	f = q
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a1
	c1 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(q))) = c1
	goto aa
W:
	if K == c {
		ag = c
		goto c
	}
	aj = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+K))))
	if a4 == 101 {
		goto K
	}
	ae = aj
	goto g
ab:
	f = r
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	c2 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(r))) = c2
	goto ab
U:
	if O == c {
		ab = c
		goto b
	}
	P = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	if ba != 115 {
		Q = P
		goto e
	}
	if P == c {
		ab = c
		goto b
	}
	al = e + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	if bb == 101 {
		goto H
	}
	Q = al
	goto e
ac:
	f = s
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bc
	be = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = be
	c3 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(s))) = c3
	goto ac
S:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, w+8, bj, bk, bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bo = Fn1544(m, R, bm, bn)
	a = m.M
	Fn1867(m, R)
	a = m.M
	ap = bo
	goto T
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, x+8, bt, bu, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	by = Fn1544(m, S, bw, bx)
	a = m.M
	Fn1867(m, S)
	a = m.M
	as = by
	goto R
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, y+8, bD, bE, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bI = Fn1544(m, T, bG, bH)
	a = m.M
	Fn1867(m, T)
	a = m.M
	av = bI
	goto P
L:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, z+8, bN, bO, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bS = Fn1544(m, U, bQ, bR)
	a = m.M
	Fn1867(m, U)
	a = m.M
	ay = bS
	goto M
I:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, A+8, bX, bY, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b2 = Fn1544(m, V, b0, b1)
	a = m.M
	Fn1867(m, V)
	a = m.M
	aB = b2
	goto J
E:
	dg = *(*int64)(unsafe.Add(a, uint32(W)+8))
	b7 = 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dg
	goto f
D:
	df = *(*int64)(unsafe.Add(a, uint32(W)+8))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = df
	goto f
F:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, B+8, ca, cb, cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = Fn1544(m, X, cd, ce)
	a = m.M
	Fn1867(m, X)
	a = m.M
	aC = cf
	goto G
B:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, C+8, cm, cn, co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cr = Fn1544(m, Y, cp, cq)
	a = m.M
	Fn1867(m, Y)
	a = m.M
	aG = cr
	goto C
t:
	aI = c
	goto u
ad:
	cv = m.G0
	D = cv - 16
	m.G0 = D
	cw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cw == 0 {
		goto ae
	}
	aK = o
af:
	m.G0 = D + 16
	f = aK
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cs
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cu
	dj = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dj
	goto ad
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, D+8, cx, cy, cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cC = Fn1544(m, o, cA, cB)
	a = m.M
	Fn1867(m, o)
	a = m.M
	aK = cC
	goto af
A:
	Z = b + 80
	cE = m.G0
	p = cE - 16
	m.G0 = p
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch cF {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	dr = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	cG = 3
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = dr
i:
	aa = Fn1556(m, p, l1, 1086412)
	a = m.M
	m.G0 = p + 16
	cJ = m.G0
	E = cJ - 16
	m.G0 = E
	cK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cK == 0 {
		goto ai
	}
	aL = aa
aj:
	m.G0 = E + 16
	f = aL
	goto a
ah:
	dm = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dm
	goto i
ag:
	dl = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cH)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dl
	goto i
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn1543(m, E+8, cL, cM, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cQ = Fn1544(m, aa, cO, cP)
	a = m.M
	Fn1867(m, aa)
	a = m.M
	aL = cQ
	goto aj
ak:
	f = t
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cR
	cT = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cT
	dn = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dn
	goto ak
al:
	f = u
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cU
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cW
	do = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(u))) = do
	goto al
am:
	f = v
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cX
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cZ
	dp = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(v))) = dp
	goto am
}
func Fn637(m *base.Module, l0 int32) {
	a := m.M
	var E, b, d, F, g, o, p, q, G, h, r, s, i, t, e, u int32
	var H, I, J, j, K, c, k, v, w, x, L, l, y, z, n, A int32
	var f, B, N, O, P, Q, R, S, T, C, U, V, W, X, D, Y int32
	var Z, aa, ab int32
	E = m.G0
	b = E - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch F {
	case 0, 1, 2:
	case 3:
		Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if Y == 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
			Fn1868(m, Z)
			a = m.M
		}
	case 4:
		Fn360(m, d+4)
		a = m.M
		aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if aa == 0 {
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
			Fn1868(m, ab)
			a = m.M
		}
	default:
		g = *(*int32)(unsafe.Add(a, uint32(d)+4))
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
			p = 0
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			q = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
			G = *(*int32)(unsafe.Add(a, uint32(d)+12))
			h = 1
			r = G
		} else {
			o = 0
			h = o
			r = o
		}
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		Fn359(m, b+36, b)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if s == 0 {
		} else {
			i = s
			for {
				t = *(*int32)(unsafe.Add(a, uint32(b)+44))
				e = i + t*24
				u = i + t*12
				H = *(*int32)(unsafe.Add(a, uint32(u)+268))
				if H == 0 {
				} else {
					I = *(*int32)(unsafe.Add(a, uint32(u+268)+4))
					Fn1868(m, I)
					a = m.M
				}
				J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				switch J {
				case 0, 1, 2:
				case 3:
					U = *(*int32)(unsafe.Add(a, uint32(e)+4))
					if U == 0 {
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(e)+8))
						Fn1868(m, V)
						a = m.M
					}
				case 4:
					Fn360(m, e+4)
					a = m.M
					W = *(*int32)(unsafe.Add(a, uint32(e)+4))
					if W == 0 {
					} else {
						X = *(*int32)(unsafe.Add(a, uint32(e+8)))
						Fn1868(m, X)
						a = m.M
					}
				default:
					j = e + 4
					K = m.G0
					c = K - 48
					m.G0 = c
					k = *(*int32)(unsafe.Add(a, uint32(j)))
					if k != 0 {
						*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
						w = 0
						*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
						*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
						x = *(*int32)(unsafe.Add(a, uint32(j)+4))
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
						L = *(*int32)(unsafe.Add(a, uint32(j)+8))
						l = 1
						y = L
					} else {
						v = 0
						l = v
						y = v
					}
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
					*(*int32)(unsafe.Add(a, uint32(c))) = l
					Fn359(m, c+36, c)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(c)+36))
					if z == 0 {
					} else {
						n = z
						for {
							A = *(*int32)(unsafe.Add(a, uint32(c)+44))
							f = n + A*24
							B = n + A*12
							N = *(*int32)(unsafe.Add(a, uint32(B)+268))
							if N == 0 {
							} else {
								O = *(*int32)(unsafe.Add(a, uint32(B+268)+4))
								Fn1867(m, O)
								a = m.M
							}
							P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
							switch P {
							case 0, 1, 2:
							case 3:
								Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
								if Q == 0 {
								} else {
									R = *(*int32)(unsafe.Add(a, uint32(f)+8))
									Fn1867(m, R)
									a = m.M
								}
							case 4:
								Fn360(m, f+4)
								a = m.M
								S = *(*int32)(unsafe.Add(a, uint32(f)+4))
								if S == 0 {
								} else {
									T = *(*int32)(unsafe.Add(a, uint32(f+8)))
									Fn1867(m, T)
									a = m.M
								}
							default:
								Fn358(m, f+4)
								a = m.M
							}
							Fn359(m, c+36, c)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(c)+36))
							if C != 0 {
								n = C
								continue
							}
							break
							break
						}
					}
					m.G0 = c + 48
				}
				Fn359(m, b+36, b)
				a = m.M
				D = *(*int32)(unsafe.Add(a, uint32(b)+36))
				if D != 0 {
					i = D
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 48
	return
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bJ, b, l, C, ar, as, at, au, av, aw, ax, ay, az, aA, bK, c int32
	var n, aB, aC, aD, s, t, bL, aE, P, e, u, aF, bM, Q, D, aG int32
	var E, R, aH, aI, o, aJ, S, aK, aL, aM, aN, aO, aP, aQ, T, F int32
	var bN, aR, f, aS, aT, aU, bO, g, bP, r, v, G, w, aV, aW, aX int32
	var aY, aZ, x, y, bQ, a0, z, a1, bR, U, H, a2, I, V, a3, a4 int32
	var p, a5, W, a6, a7, a8, a9, J, K, L, bS, h, ba, bb, X, bc int32
	var bT, bU, N, Y, bd, Z, O, bV, q, aa, be, bW, bf, ab, bX, bY int32
	var bZ, b0, b1, b2, bg, ac, b3 int32
	var b4, bh, bi, bj, bk, bl, d, ad, ae, i, j, k, af, ag, ah, ai int64
	var bm, aj, ak, al, bn, bo, bp, am, bq, br, bs, bt, bu, bv, bw, an int64
	var bx, b5, by, ao, ap, bz, bA, b6, b7, A, B, bB, bC, bD, bE, bF int64
	var bG, bH, aq, bI, b8 int64
	bJ = m.G0
	b = bJ - 336
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 0 {
		goto o
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = b4 + 1
	if bh == 0 {
		goto p
	}
	bi = bh
q:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bi
r:
	Fn92(m, 1070985, 115, 1096540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = l << 2
	if uint32(ar+-9) < 4294967291 {
		goto s
	}
	as = ar + -4
	at = int32(uint32(as)>>2) + 1
	au = at & 3
	bj = 0
	if 12 <= uint32(as) {
		goto t
	}
	bw = 0
	ba = C
u:
	bb = au << 3
	an = bw
	X = ba
	bx = bj
v:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	by = b5<<(uint(an)%64) + bx
	bc = bb + -8
	if bc != 0 {
		bb = bc
		an = an + 32
		X = X + 4
		bx = by
		goto v
	}
	ao = by
w:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	bz = ap + 1
	if bz == 0 {
		goto x
	}
	bA = bz
y:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bA
	if ao == 0 {
		goto r
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	b7 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b7
	A = ap * b6
	B = 32
	bB = base.I64_rotl((A+1)*A, B)
	bC = A + ap
	bD = base.I64_rotl(bB*bB+bC, B)
	bE = base.I64_rotl(bD*bD+A, B)
	bF = bE*bE + bC
	bG = base.I64_rotl(bF, B)
	bH = base.I64_rem_u_s(int64(uint64(bG*bG+A)>>(uint(B)%64))^bF, ao)
	if bH == 0 {
		goto e
	}
	N = 1
	aq = bH
	Y = 0
	bd = 4
	Z = bT
z:
	if N+-1 != Y {
		bg = Y
		ac = bd
		goto f
	}
	O = b + 24
	bV = m.G0
	q = bV - 16
	m.G0 = q
	aa = 4
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bf = be << 1
	if uint32(aa) < uint32(bf) {
		goto A
	}
	ab = aa
B:
	Fn202(m, q+aa, be, bW, ab)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bX != 1 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, bY, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bi = -1
	goto q
g:
	m.G0 = b + 336
	return
s:
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	az = 0
	base.MemoryFill(m, b+24, az, int32(256))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 64
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	ae = d*-1113230577661674887 + 1044398524373365422
	i = 45
	j = 27
	k = 59
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = base.I32_rotr(base.I32_wrap_i64(int64(uint64(ae)>>(uint(i)%64))^int64(uint64(ae)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(ae)>>(uint(k)%64))))
	af = d*7596774164172298237 + 1025200599803540103
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = base.I32_rotr(base.I32_wrap_i64(int64(uint64(af)>>(uint(i)%64))^int64(uint64(af)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(af)>>(uint(k)%64))))
	ag = d*7520897724310334953 + -2259998930035483990
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = base.I32_rotr(base.I32_wrap_i64(int64(uint64(ag)>>(uint(i)%64))^int64(uint64(ag)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(ag)>>(uint(k)%64))))
	ah = d*6364136223846793005 + -6812164046247290893
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = base.I32_rotr(base.I32_wrap_i64(int64(uint64(ah)>>(uint(i)%64))^int64(uint64(ah)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(ah)>>(uint(k)%64))))
	ai = d*-5359887879000474335 + -2017887258914205432
	bm = 32
	aj = d*8758975453663301189 + -4626916075141361015
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(base.I32_rotr(base.I32_wrap_i64(int64(uint64(ai)>>(uint(i)%64))^int64(uint64(ai)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(ai)>>(uint(k)%64)))))<<(uint(bm)%64) | base.I64_extend_i32_u(base.I32_rotr(base.I32_wrap_i64(int64(uint64(aj)>>(uint(i)%64))^int64(uint64(aj)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(aj)>>(uint(k)%64)))))
	ak = d*-338549647893938671 + -3398641427998916252
	al = d*793875393913628917 + 5507651024068337109
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(base.I32_rotr(base.I32_wrap_i64(int64(uint64(ak)>>(uint(i)%64))^int64(uint64(ak)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(ak)>>(uint(k)%64)))))<<(uint(bm)%64) | base.I64_extend_i32_u(base.I32_rotr(base.I32_wrap_i64(int64(uint64(al)>>(uint(i)%64))^int64(uint64(al)>>(uint(j)%64))), base.I32_wrap_i64(int64(uint64(al)>>(uint(k)%64)))))
	bn = 5
	aA = l << 2
	bK = *(*int32)(unsafe.Add(a, uint32(C+aA+-4)))
	bo = base.I64_extend_i32_u(l)<<(uint(bn)%64) - base.I64_extend_i32_u(base.I32_clz(bK))
	bp = 31
	am = bo & bp
	bq = int64(uint64(bo+bp) >> (uint(bn) % 64))
	c = base.I32_wrap_i64(bq)
	if bq == ad {
		goto D
	}
	n = c << 2
	aB = 1
	if n != 0 {
		goto E
	}
	s = 0
h:
	t = Fn1865(m, s)
	a = m.M
	if t == 0 {
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(t+-4))))
	if bL&3 == 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	base.MemoryFill(m, t, int32(0), s)
b:
	if t == 0 {
		goto i
	}
	aE = 2
	P = c << (uint(aE) % 32)
	e = t
F:
	u = b + 24
	if c == 0 {
		goto G
	}
	aF = c << 2
	bM = *(*int32)(unsafe.Add(a, uint32(u)+256))
	Q = bM
	D = 0
H:
	if uint32(Q) < 64 {
		E = Q
		goto I
	}
	Fn635(m, b+288, u)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(u)+256)) = aG
	E = aG
I:
	R = 64 - E
	aH = R << 2
	aI = aF - D
	if uint32(aH) < uint32(aI) {
		goto J
	}
	o = aI
K:
	aJ = o + 3
	S = int32(uint32(aJ) >> 2)
	if uint32(R) < uint32(S) {
		goto L
	}
	aK = aJ & 1020
	if uint32(aK) < uint32(o) {
		goto M
	}
	if o == 0 {
		goto N
	}
	base.MemoryCopy(m, e+D, u+E<<2, o)
N:
	aL = E + S
	*(*int32)(unsafe.Add(a, uint32(u)+256)) = aL
	aM = o + D
	if uint32(aM) < uint32(aF) {
		Q = aL
		D = aM
		goto H
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	aN = e + P + -4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if am == 0 {
		aQ = aO
		goto O
	}
	aP = int32(uint32(aO) >> (uint(32-base.I32_wrap_i64(am)) % 32))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	aQ = aP
O:
	if aQ != 0 {
		goto j
	}
	if P == 0 {
		goto k
	}
	T = P
	F = c
P:
	bN = *(*int32)(unsafe.Add(a, uint32(e+T+-4)))
	if bN != 0 {
		goto Q
	}
	aR = T + -4
	if aR == 0 {
		goto k
	}
	T = aR
	F = F + -1
	goto P
t:
	av = at & 2147483644
	bk = 0
	aw = C
R:
	bl = bk + 128
	ax = aw + 16
	ay = av + -4
	if ay != 0 {
		av = ay
		bk = bl
		aw = ax
		goto R
	}
	if au != 0 {
		bw = bl
		ba = ax
		goto u
	}
	ao = bj
	goto w
S:
	bS = m.G0
	h = bS - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	bv = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bv | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bv | base.I64_extend_i32_u(h+12)
	Fn92(m, 1048832, h+16, 1083004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	bt = d + 1
	if bt == 0 {
		goto T
	}
	bu = bt
U:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bu
	goto g
D:
	a0 = 4
	z = b + 24
	if c == 0 {
		goto V
	}
	a1 = c << 2
	bR = *(*int32)(unsafe.Add(a, uint32(z)+256))
	U = bR
	H = 0
W:
	if uint32(U) < 64 {
		I = U
		goto X
	}
	Fn635(m, b+288, z)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+256)) = a2
	I = a2
X:
	V = 64 - I
	a3 = V << 2
	a4 = a1 - H
	if uint32(a3) < uint32(a4) {
		goto Y
	}
	p = a4
Z:
	a5 = p + 3
	W = int32(uint32(a5) >> 2)
	if uint32(V) < uint32(W) {
		goto aa
	}
	a6 = a5 & 1020
	if uint32(a6) < uint32(p) {
		goto ab
	}
	if p == 0 {
		goto ac
	}
	base.MemoryCopy(m, a0+H, z+I<<2, p)
ac:
	a7 = I + W
	*(*int32)(unsafe.Add(a, uint32(z)+256)) = a7
	a8 = p + H
	if uint32(a8) < uint32(a1) {
		U = a7
		H = a8
		goto W
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	a9 = 0
	if base.B2i32(am == 0) == a9 {
		goto S
	}
	J = a0
	K = az
	L = a9
	goto a
i:
	Fn34(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	br = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(aB)
	aC = base.I32_wrap_i64(br)
	if uint32(aB|n) < 65536 {
		s = aC
		goto h
	}
	if base.I32_wrap_i64(int64(uint64(br)>>32)) != 0 {
		goto ad
	}
	aD = aC
ae:
	s = aD
	goto h
ad:
	aD = -1
	goto ae
M:
	Fn93(m, 0, o, aK, 1108356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn93(m, 0, S, R, 1108372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = aH
	goto K
c:
	if v == l {
		goto af
	}
	if uint32(v) < uint32(l) {
		J = r
		K = v
		L = G
		goto a
	}
l:
	Fn1868(m, r)
	a = m.M
	aX = 1
	if n != 0 {
		goto ag
	}
	x = 0
m:
	y = Fn1865(m, x)
	a = m.M
	if y == 0 {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+-4))))
	if bQ&3 == 0 {
		goto d
	}
	if x == 0 {
		goto d
	}
	base.MemoryFill(m, y, int32(0), x)
d:
	if y != 0 {
		e = y
		goto F
	}
	goto i
j:
	r = e
	v = c
	G = c
	goto c
n:
	if uint32(f) < uint32(int32(uint32(c)>>(uint(aE)%32))) {
		goto ah
	}
	r = e
	v = f
	G = c
	goto c
k:
	f = 0
	goto n
Q:
	if uint32(c) < uint32(F) {
		goto j
	}
	f = F
	goto n
ah:
	if uint32(c) < uint32(f) {
		goto ai
	}
	if f != 0 {
		goto aj
	}
	Fn1868(m, e)
	a = m.M
	aS = 0
	J = 4
	K = aS
	L = aS
	goto a
ak:
	Fn34(m, 4, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bO = m.G0
	g = bO - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1094940
	bP = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1094976
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn1631(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aT = f << 2
	aU = Fn1870(m, e, aT)
	a = m.M
	if aU == 0 {
		goto ak
	}
	r = aU
	v = f
	G = f
	goto c
af:
	w = aA + -4
al:
	aV = *(*int32)(unsafe.Add(a, uint32(r+w)))
	aW = *(*int32)(unsafe.Add(a, uint32(C+w)))
	if aV != aW {
		goto am
	}
	if w == 0 {
		goto l
	}
	w = w + -4
	goto al
am:
	if uint32(aW) <= uint32(aV) {
		goto l
	}
	J = r
	K = l
	L = G
	goto a
ag:
	bs = base.I64_extend_i32_u(n) * base.I64_extend_i32_u(aX)
	aY = base.I32_wrap_i64(bs)
	if uint32(aX|n) < 65536 {
		x = aY
		goto m
	}
	if base.I32_wrap_i64(int64(uint64(bs)>>32)) != 0 {
		goto an
	}
	aZ = aY
ao:
	x = aZ
	goto m
an:
	aZ = -1
	goto ao
ab:
	Fn93(m, 0, p, a6, 1108356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn93(m, 0, W, V, 1108372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	p = a3
	goto Z
T:
	bu = -1
	goto U
x:
	bA = -1
	goto y
e:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b3
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(ac+Z))) = base.I32_wrap_i64(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bI = int64(uint64(aq) >> 32)
	if base.B2i32(bI == 0) == 0 {
		N = N + 1
		aq = bI
		Y = bg
		bd = ac
		Z = Z + 4
		goto z
	}
	goto e
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = b2
	ac = b1
	goto f
A:
	ab = bf
	goto B
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = ab
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b0
	m.G0 = q + 16
	goto ap
}
func Fn735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b1, b, b2, aE, J, b3, K, ah, aF, c, b4, y, b5, L, aG, b6 int32
	var p, aH, aI, aJ, aK, ai, aL, b7, N, aM, aj, ak, al, b8, b9, aN int32
	var ca, cb, am, aO, aP, aQ, cc, z, aR, e, aS, k, l, cd, ce, aT int32
	var an, cf, A, O, aU, cg, ch, h, ci, P, cj, Q, q, aV, aW, aX int32
	var aY, n, f, ck, cl, aZ, ao, cm, B, R, a0, cn, co, i, cp, S int32
	var cq, T, r, a1, a2, a3, cr, U, a4, a5, cs, a6, ap, V, ct, cu int32
	var a7, cv, a8, cw, cx, s, W, a9, ba, bb, bc, bd, t, be, cy, cz int32
	var cA, cB, X, Y, aq, ar, as, bf, bg, bh, bi, bj, bk, bl, at, bm int32
	var bn, cC, bo, bp, u, C, D, bq, au, br, bs, bt, cD, bu, bv, bw int32
	var av, v, bx, Z, cE, aa, cF, cG, cH, by, bz, aw, cI, cJ, cK, bA int32
	var cL, bB, bC, E, bD, cM, cN, bE, bF, bG, F, bH, cO, cP, ax, cQ int32
	var bI, d, cR, G, cS, ab, bJ, cT, w, bK, bL, bM, bN, ay, bO, cU int32
	var ac, bP, az, aA, aB, cV, cW, bQ, cX, cY, aC, bR, bS, bT, cZ, H int32
	var c0, c1, c2, c3, o, g, c4, c5, bU, aD, c6, I, ad, bV, c7, c8 int32
	var j, c9, ae, da, af, x, bW, bX, bY, db, bZ, dc, dd, de, ag int32
	var df, dg, dh, di, dj, b0, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du int64
	b1 = m.G0
	b = b1 - 160
	m.G0 = b
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	J = Fn1865(m, 56)
	a = m.M
	if J == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+776))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(J))) = aE + 8
	K = Fn1865(m, 1164)
	a = m.M
	if K == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K)+1160)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 4294967297
	ah = Fn1865(m, 8)
	a = m.M
	if ah == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967297
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	c = b + 36
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = b4
y:
	if y == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == b5 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y + 16
	aQ = y
A:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc + -1
	z = aQ
b:
	if z == 0 {
		goto B
	}
	aR = b + 116
	e = z
	aS = 0
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = b + 96
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch cd&3 + -1 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ce
	df = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = df
h:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2147483647 <= uint32(aY) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aY + 1
	n = b + 128
	f = k + 20
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ck&3 + -1 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cl
	dh = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dh
i:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cr == 1 {
		goto I
	}
	ap = 0
	V = aS
j:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cu + a7
	cv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	a8 = base.I32_wrap_i64(b0)
	switch a8&3 + a7 {
	default:
	case 1, 2:
		goto J
	}
	s = int32(uint32(a8&252) >> 2)
	W = b + 64 | 1
K:
	if uint32(s) < 4 {
		u = s
		C = 0
		D = W
		goto k
	}
	a9 = s + -4
	ba = int32(uint32(a9)>>2) + 1
	bb = ba & 3
	if uint32(a9) < 12 {
		bg = s
		bh = 0
		bi = W
		goto L
	}
	bc = s
	bd = 0
	t = W
	be = ba & 2147483644
M:
	cy = *(*int32)(unsafe.Add(a, uint32(t+12)))
	cz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	X = 5
	Y = 656542357
	aq = (cy ^ base.I32_rotl((cz^base.I32_rotl((cA^base.I32_rotl((cB^base.I32_rotl(bd, X))*Y, X))*Y, X))*Y, X)) * Y
	ar = bc + -16
	as = t + 16
	bf = be + -4
	if bf != 0 {
		bc = ar
		bd = aq
		t = as
		be = bf
		goto M
	}
	if bb == 0 {
		u = ar
		C = aq
		D = as
		goto k
	}
	bg = ar
	bh = aq
	bi = as
L:
	bj = bg
	bk = bb
	bl = bh
	at = bi
N:
	bm = bj + -4
	bn = at + 4
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	bo = (cC ^ base.I32_rotl(bl, int32(5))) * 656542357
	bp = bk + -1
	if bp != 0 {
		bj = bm
		bk = bp
		bl = bo
		at = bn
		goto N
	}
	u = bm
	C = bo
	D = bn
k:
	if u == 0 {
		aw = C
		goto l
	}
	bq = u & 3
	if bq != 0 {
		goto O
	}
	bw = D
	av = C
P:
	if uint32(u) < 4 {
		aw = av
		goto l
	}
	v = bw
	bx = av
Q:
	Z = 5
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = 656542357
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	by = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(bx, Z)^cE)*aa, Z)^cF)*aa, Z)^cG)*aa, Z) ^ cH) * aa
	bz = v + 4
	if bz != D+u {
		v = bz
		bx = by
		goto Q
	}
	aw = by
l:
	cI = Fn736(m, b+24)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(aR))) = dk
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	dl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	Fn737(m, b+128, cI, (base.I32_rotl(aw, int32(5))^255)*656542357, 0, b+96)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA != 2 {
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL + 1
a:
	d = b + 36
	cR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = cR
S:
	if G == 0 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G == cS {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G + 16
	bT = G
U:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ + -1
	H = bT
c:
	if H != 0 {
		e = H
		aS = V
		goto C
	}
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c0 != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		Fn1868(m, c1)
		a = m.M
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn738(m, b+128, l1)
	a = m.M
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if c3 != 0 {
		goto V
	}
	bZ = 0
W:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dc
	dp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dt
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bZ)
	du = *(*int64)(unsafe.Add(a, uint32(b)+13))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = du
	dd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dd
	m.G0 = b + 160
	return
X:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	de = m.G0
	ag = de - 16
	m.G0 = ag
	*(*int64)(unsafe.Add(a, uint32(ag))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(ag+15)
	Fn92(m, 1050220, ag, 1088672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 1164, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG == L {
		z = L
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = aG
	aH = b6
n:
	aI = p << 3
	aJ = aH + aI
	aK = aJ + -4
	ai = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ai == 0 {
		goto Y
	}
	aL = base.I32_ctz(ai)
	*(*int32)(unsafe.Add(a, uint32(aK))) = ai & base.I32_rotl(int32(-2), aL)
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	N = b7 + aL*24
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	if aM == 2 {
		goto Z
	}
	switch aM {
	default:
	case 1:
		goto aa
	}
	aQ = N + 8
	goto A
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto g
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+776))
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != cb {
		goto ab
	}
	Fn404(m, c)
	a = m.M
ab:
	am = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aO + aI
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN + 8
	if am == 0 {
		z = L
		goto b
	}
	p = am
	aH = aO
	goto n
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(N)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al + b9<<4
	y = al
	goto y
Y:
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	if aj == 0 {
		z = L
		goto b
	}
	p = aj
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	goto h
d:
	q = Fn1864(m, 16)
	a = m.M
	if q != 0 {
		goto ac
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn27(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cj
	dg = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dg
	goto h
E:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	an = aT ^ 3
	cf = *(*int32)(unsafe.Add(a, uint32(an)+12))
	A = cf
ae:
	if 4294967293 < uint32(A) {
		goto af
	}
	O = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if O == A {
		goto ag
	}
	aU = O
ah:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aU
	if O != A {
		A = O
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = aT
	aW = ch
	aX = cg
	goto o
af:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto ai
	}
	Q = 1
	goto d
ag:
	aU = A + 1
	goto ah
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = Fn1864(m, h)
	a = m.M
	if P == 0 {
		goto ad
	}
	if h == 0 {
		Q = P
		goto d
	}
	base.MemoryCopy(m, P, ci, h)
	Q = P
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	aV = q | 3
	aW = Q
	aX = h
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	goto i
e:
	r = Fn1864(m, 16)
	a = m.M
	if r != 0 {
		goto aj
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cq
	di = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(n))) = di
	goto i
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = aZ ^ 3
	cm = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	B = cm
al:
	if 4294967293 < uint32(B) {
		goto am
	}
	R = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if R == B {
		goto an
	}
	a0 = R
ao:
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a0
	if R != B {
		B = R
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = aZ
	a2 = co
	a3 = cn
	goto p
am:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto ap
	}
	T = 1
	goto e
an:
	a0 = B + 1
	goto ao
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = Fn1864(m, i)
	a = m.M
	if S == 0 {
		goto ak
	}
	if i == 0 {
		T = S
		goto e
	}
	base.MemoryCopy(m, S, cp, i)
	T = S
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	a1 = r | 3
	a2 = T
	a3 = i
	goto p
I:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U&7 != 0 {
		ap = 1
		V = U
		goto j
	}
	a4 = 1
	a5 = U + -8
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cs + a4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 == 0 {
		goto X
	}
	ap = a4
	V = U
	goto j
J:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = cw
	W = cx
	goto K
O:
	au = D
	br = C
	bs = bq
aq:
	bt = au + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bu = (base.I32_rotl(br, int32(5)) ^ cD) * 656542357
	bv = bs + -1
	if bv != 0 {
		au = bt
		br = bu
		bs = bv
		goto aq
	}
	bw = bt
	av = bu
	goto P
R:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bC = 3
	if bB&bC != bC {
		goto q
	}
	E = bB & -4
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bD + -1
	if bD != 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if cM != 0 {
		cN = *(*int32)(unsafe.Add(a, uint32(E+4)))
		Fn1868(m, cN)
		a = m.M
	}
	Fn1868(m, E)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bG = 3
	if bF&bG != bG {
		goto r
	}
	F = bF & -4
	bH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bH + -1
	if bH != 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if cO != 0 {
		cP = *(*int32)(unsafe.Add(a, uint32(F+4)))
		Fn1868(m, cP)
		a = m.M
	}
	Fn1868(m, F)
	a = m.M
r:
	if bA == 0 {
		goto a
	}
	if bE&7 != 0 {
		goto a
	}
	ax = bE + -8
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	bI = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	if bI != 0 {
		goto a
	}
	Fn244(m, b+128)
	a = m.M
	goto a
m:
	ab = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ == ab {
		H = ab
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = bJ
	bK = cT
s:
	bL = w << 3
	bM = bK + bL
	bN = bM + -4
	ay = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ay == 0 {
		goto ar
	}
	bO = base.I32_ctz(ay)
	*(*int32)(unsafe.Add(a, uint32(bN))) = ay & base.I32_rotl(int32(-2), bO)
	cU = *(*int32)(unsafe.Add(a, uint32(bM+-8)))
	ac = cU + bO*24
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bP == 2 {
		goto as
	}
	switch bP {
	default:
	case 1:
		goto at
	}
	bT = ac + 8
	goto U
T:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto m
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bQ)+776))
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != cY {
		goto au
	}
	Fn404(m, d)
	a = m.M
au:
	aC = w + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = bR + bL
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(bS))) = bQ + 8
	if aC == 0 {
		H = ab
		goto c
	}
	w = aC
	bK = bR
	goto s
at:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	cV = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB + cW<<4
	G = aB
	goto S
ar:
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	if az == 0 {
		H = ab
		goto c
	}
	w = az
	goto s
V:
	o = b + 12
	g = l1 + 32
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch c4&3 + -1 {
	default:
	case 1:
		goto av
	case 2:
		goto aw
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c5
	dn = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dn
t:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bZ = db
	goto W
u:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	goto t
f:
	x = Fn1864(m, 16)
	a = m.M
	if x != 0 {
		goto ax
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	da = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = da
	do = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = do
	goto t
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = bU ^ 3
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	I = c6
az:
	if 4294967293 < uint32(I) {
		goto aA
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ad == I {
		goto aB
	}
	bV = ad
aC:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bV
	if ad != I {
		I = ad
		goto az
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = bU
	bX = c8
	bY = c7
	goto u
aA:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j != 0 {
		goto aD
	}
	af = 1
	goto f
aB:
	bV = I + 1
	goto aC
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = Fn1864(m, j)
	a = m.M
	if ae == 0 {
		goto ay
	}
	if j == 0 {
		af = ae
		goto f
	}
	base.MemoryCopy(m, ae, c9, j)
	af = ae
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	bW = x | 3
	bX = af
	bY = j
	goto u
}
func Fn736(m *base.Module, l0 int32) int32 {
	a := m.M
	var ar, ck, b, f, cl, cm, E, F, G, aU, Q, R, aV, aW, d, as int32
	var at, cn, aX, au, co, aY, n, cp, cq, aZ, av, cr, H, S, a0, cs int32
	var ct, i, cu, T, cv, U, t, a1, a2, a3, o, g, cw, cx, a4, aw int32
	var cy, I, V, a5, cz, cA, j, cB, W, cC, X, u, a6, a7, a8, Y int32
	var a9, ba, cD, bb, ax, ay, cE, cF, cG, az, aA, Z, v, aa, bc, aB int32
	var bd, ab, aC, be, e, ac, p, cH, cI, bf, aD, cJ, J, ad, bg, cK int32
	var cL, k, cM, ae, cN, af, w, bh, bi, bj, q, h, cO, cP, bk, aE int32
	var cQ, K, ag, bl, cR, cS, l, cT, ah, cU, ai, x, bm, bn, bo, aj int32
	var bp, bq, cV, br, aF, aG, cW, cX, cY, aH, cZ, bs, aI, c0, bt, ak int32
	var L, al, c, c1, aJ, bu, c2, bv, y, aK, bw, aL, z, bx, by, c3 int32
	var bz, bA, c4, bB, bC, bD, aM, A, bE, bF, c5, bG, bH, c6, bI, c7 int32
	var bJ, r, c8, am, c9, bK, da, N, bL, db, dc, dd, bM, aN, de, O int32
	var bN, df, dg, dh, bO, aO, di, bP, bQ, dj, bR, s, bS, bT, aP, bU int32
	var bV, dk, dl, bW, bX, an, bY, bZ, b0, dm, b1, B, aQ, b2, aR, C int32
	var b3, b4, dn, b5, b6, do, b7, b8, b9, aS, D, ca, cb, dp, cc, cd int32
	var dq, ce, dr, cf, ao, cg, ds, ch, dt, ap, ci int32
	var cj, du, dv, dw, dx, dy, dz, dA, dB, aq, dC, dD, aT, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, P, dM, dN, dO, dP, dQ, dR, dS, dT int64
	ar = 0
	cj = 0
	ck = m.G0
	b = ck - 2384
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if cl != 1 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cm != 1 {
		goto I
	}
	ci = f
J:
	m.G0 = b + 2384
	return ci + 8
K:
	Fn1632(m, 1164, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn80(m, 1070412, 43, 1098964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1632(m, 1164, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	ci = ap
	goto J
I:
	ao = Fn1865(m, 1164)
	a = m.M
	if ao == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4294967297
	cg = 8
	base.MemoryCopy(m, ao+cg, f+cg, int32(1156))
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + ch
	dt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dt + ch
	ap = ao
	goto g
H:
	E = Fn1865(m, 1164)
	a = m.M
	if E == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 4294967297
	F = *(*int32)(unsafe.Add(a, uint32(f)+1160))
	if F != 0 {
		goto M
	}
	an = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = an
	bY = 8
	bZ = b + bY
	b0 = 1156
	base.MemoryCopy(m, bZ, b+1164, b0)
	base.MemoryCopy(m, E+bY, bZ, b0)
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		ap = E
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+1160))
	if aQ == 0 {
		goto i
	}
	b2 = B + 8
	aR = base.I32_ctz(aQ)
	C = b2 + aR*36
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	switch b3 - base.B2i32(b3 != 0) {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	do = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = do + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	if b7 != 0 {
		goto c
	}
	Fn285(m, C)
	a = m.M
c:
	if aR == 31 {
		goto i
	}
	b8 = aR
P:
	b9 = int32(-2) << (uint(b8) % 32) & aQ
	if b9 == 0 {
		goto i
	}
	aS = base.I32_ctz(b9)
	D = b2 + aS*36
	ca = *(*int32)(unsafe.Add(a, uint32(D)+12))
	switch ca - base.B2i32(ca != 0) {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dp + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		goto d
	}
	Fn285(m, D)
	a = m.M
d:
	if aS != 31 {
		b8 = aS
		goto P
	}
i:
	if B == -1 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cf = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cf
	if cf != 0 {
		goto q
	}
	Fn1867(m, B)
	a = m.M
q:
	ap = E
	goto g
M:
	G = base.I32_ctz(F)
	aU = int32(1) << (uint(G) % 32)
	if aU&F == 0 {
		goto p
	}
	Q = b + 2356
	R = b + 2360
	aV = 0
	aW = f + 8
	d = aW + G*36
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch as - base.B2i32(as != aV) {
	default:
	case 1:
		goto S
	case 2:
		goto T
	}
	n = b + 2340
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch cp&3 + -1 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cq
	du = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = du
r:
	o = b + 2372
	g = d + 20
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch cw&3 + -1 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cx
	dw = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dw
s:
	if as != 1 {
		ax = aV
		ay = ar
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y&7 == 0 {
		goto Y
	}
	ax = 1
	ay = Y
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+2380))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cE
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2372))
	*(*int64)(unsafe.Add(a, uint32(R))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+2356)) = ay
	dz = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dA
	cF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+2340))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	az = ax
	aA = cG
	Z = cF
	aq = dB
u:
	v = b + 1164 + G*36
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = Z
	if G != 31 {
		goto Z
	}
	an = -2147483648
	goto h
S:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	aY = co + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = aY
	if aY == 0 {
		goto a
	}
	az = 2
	aA = au
	Z = ar
	aq = cj
	goto u
T:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	aX = cn + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = aX
	if aX == 0 {
		goto a
	}
	az = 3
	aA = at
	Z = ar
	aq = cj
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	goto r
j:
	t = Fn1864(m, 16)
	a = m.M
	if t != 0 {
		goto aa
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn27(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cv
	dv = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dv
	goto r
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	av = aZ ^ 3
	cr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = cr
ac:
	if 4294967293 < uint32(H) {
		goto ad
	}
	S = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if S == H {
		goto ae
	}
	a0 = S
af:
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a0
	if S != H {
		H = S
		goto ac
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = aZ
	a2 = ct
	a3 = cs
	goto v
ad:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto ag
	}
	U = 1
	goto j
ae:
	a0 = H + 1
	goto af
ag:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = Fn1864(m, i)
	a = m.M
	if T == 0 {
		goto ab
	}
	if i == 0 {
		U = T
		goto j
	}
	base.MemoryCopy(m, T, cu, i)
	U = T
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	a1 = t | 3
	a2 = U
	a3 = i
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	goto s
k:
	u = Fn1864(m, 16)
	a = m.M
	if u != 0 {
		goto ah
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cC
	dx = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dx
	goto s
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = a4 ^ 3
	cy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	I = cy
aj:
	if 4294967293 < uint32(I) {
		goto ak
	}
	V = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if V == I {
		goto al
	}
	a5 = V
am:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a5
	if V != I {
		I = V
		goto aj
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = a4
	a7 = cA
	a8 = cz
	goto w
ak:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j != 0 {
		goto an
	}
	X = 1
	goto k
al:
	a5 = I + 1
	goto am
an:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = Fn1864(m, j)
	a = m.M
	if W == 0 {
		goto ai
	}
	if j == 0 {
		X = W
		goto k
	}
	base.MemoryCopy(m, W, cB, j)
	X = W
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	a6 = u | 3
	a7 = X
	a8 = j
	goto w
Y:
	a9 = 1
	ba = Y + -8
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cD + a9
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb == 0 {
		goto a
	}
	ax = a9
	ay = Y
	goto t
Z:
	aa = aU
	bc = G
	aB = Z
	aT = aq
ao:
	bd = int32(-2) << (uint(bc) % 32) & F
	if bd == 0 {
		an = aa
		goto h
	}
	ab = base.I32_ctz(bd)
	aC = int32(1) << (uint(ab) % 32)
	if aC&F == 0 {
		goto p
	}
	be = ab * 36
	e = aW + be
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch ac - base.B2i32(ac != 0) {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	}
	p = b + 2340
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch cH&3 + -1 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cI
	dE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dE
x:
	q = b + 2372
	h = e + 20
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch cO&3 + -1 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cP
	dG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dG
y:
	if ac == 1 {
		goto av
	}
	aF = ac
	aG = 0
z:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+2380))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = cW
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2372))
	*(*int64)(unsafe.Add(a, uint32(R))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+2356)) = aF
	dJ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dK
	cX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+2340))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	ak = cY
	L = cX
	P = dL
	al = aG
A:
	c = b + 1164 + be
	if aC&aa != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
b:
	bX = int32(int64(aC) | int64(aa))
	if ab != 31 {
		aa = bX
		bc = ab
		aB = L
		aT = P
		goto ao
	}
	an = bX
	goto h
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	bt = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt
	if bt == 0 {
		goto a
	}
	ak = aI
	L = aB
	P = aT
	al = 3
	goto A
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bs = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs
	if bs == 0 {
		goto a
	}
	ak = aH
	L = aB
	P = aT
	al = 2
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	goto x
l:
	w = Fn1864(m, 16)
	a = m.M
	if w != 0 {
		goto ax
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cN
	dF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dF
	goto x
as:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = bf ^ 3
	cJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = cJ
az:
	if 4294967293 < uint32(J) {
		goto aA
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if ad == J {
		goto aB
	}
	bg = ad
aC:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bg
	if ad != J {
		J = ad
		goto az
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = bf
	bi = cL
	bj = cK
	goto B
aA:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		goto aD
	}
	af = 1
	goto l
aB:
	bg = J + 1
	goto aC
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = Fn1864(m, k)
	a = m.M
	if ae == 0 {
		goto ay
	}
	if k == 0 {
		af = ae
		goto l
	}
	base.MemoryCopy(m, ae, cM, k)
	af = ae
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	bh = w | 3
	bi = af
	bj = k
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	goto y
m:
	x = Fn1864(m, 16)
	a = m.M
	if x != 0 {
		goto aE
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn27(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cU
	dH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dH
	goto y
au:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = bk ^ 3
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = cQ
aG:
	if 4294967293 < uint32(K) {
		goto aH
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if ag == K {
		goto aI
	}
	bl = ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bl
	if ag != K {
		K = ag
		goto aG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bm = bk
	bn = cS
	bo = cR
	goto C
aH:
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != 0 {
		goto aK
	}
	ai = 1
	goto m
aI:
	bl = K + 1
	goto aJ
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = Fn1864(m, l)
	a = m.M
	if ah == 0 {
		goto aF
	}
	if l == 0 {
		ai = ah
		goto m
	}
	base.MemoryCopy(m, ah, cT, l)
	ai = ah
	goto m
aE:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	bm = x | 3
	bn = ai
	bo = l
	goto C
av:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aj&7 != 0 {
		aF = aj
		aG = 1
		goto z
	}
	bp = 1
	bq = aj + -8
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = cV + bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br == 0 {
		goto a
	}
	aF = aj
	aG = bp
	goto z
aw:
	dO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	dP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dT
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aJ == -1 {
		goto b
	}
	switch aJ - base.B2i32(aJ != 0) {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+1160))
	if aK == 0 {
		goto n
	}
	bw = y + 8
	aL = base.I32_ctz(aK)
	z = bw + aL*36
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch bx - base.B2i32(bx != 0) {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto e
	}
	Fn285(m, z)
	a = m.M
e:
	if aL == 31 {
		goto n
	}
	bC = aL
aP:
	bD = int32(-2) << (uint(bC) % 32) & aK
	if bD == 0 {
		goto n
	}
	aM = base.I32_ctz(bD)
	A = bw + aM*36
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	switch bE - base.B2i32(bE != 0) {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto f
	}
	Fn285(m, A)
	a = m.M
f:
	if aM != 31 {
		bC = aM
		goto aP
	}
n:
	if y == -1 {
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bJ = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bJ
	if bJ != 0 {
		goto D
	}
	Fn1867(m, y)
	a = m.M
D:
	goto b
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bT == 0 {
		goto aS
	}
	aP = bS
	bU = bT
aT:
	Fn286(m, aP)
	a = m.M
	bV = bU + -1
	if bV != 0 {
		aP = aP + 32
		bU = bV
		goto aT
	}
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dk == 0 {
		goto aU
	}
	Fn1867(m, bS)
	a = m.M
aU:
	if s == -1 {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bW
	if bW != 0 {
		goto E
	}
	Fn1867(m, s)
	a = m.M
E:
	goto b
aL:
	r = b + 8
	c8 = m.G0
	am = c8 - 16
	m.G0 = am
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bK = 3
	if c9&bK != bK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16843009
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = 72340172838076673
	N = da ^ 3
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bL + -1
	if bL != 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if db == 0 {
		goto aV
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N+4)))
	Fn1867(m, dc)
	a = m.M
aV:
	Fn1867(m, N)
	a = m.M
F:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	bM = 3
	if dd&bM != bM {
		goto G
	}
	aN = b + 28
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16843009
	de = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = 72340172838076673
	O = de ^ 3
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bN + -1
	if bN != 0 {
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(O)))
	if df == 0 {
		goto aW
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	Fn1867(m, dg)
	a = m.M
aW:
	Fn1867(m, O)
	a = m.M
G:
	dh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dh == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bO&7 != 0 {
		goto o
	}
	aO = bO + -8
	di = *(*int32)(unsafe.Add(a, uint32(aO)))
	bP = di + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aO
	if bP != 0 {
		goto o
	}
	Fn244(m, am+12)
	a = m.M
o:
	m.G0 = am + 16
	goto b
aN:
	Fn286(m, z)
	a = m.M
	goto e
aO:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	c3 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto e
	}
	Fn287(m, z)
	a = m.M
	goto e
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto f
	}
	Fn287(m, A)
	a = m.M
	goto f
aQ:
	Fn286(m, A)
	a = m.M
	goto f
N:
	Fn286(m, C)
	a = m.M
	goto c
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	dn = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b5 != 0 {
		goto c
	}
	Fn287(m, C)
	a = m.M
	goto c
R:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = dq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	if ce != 0 {
		goto d
	}
	Fn287(m, D)
	a = m.M
	goto d
Q:
	Fn286(m, D)
	a = m.M
	goto d
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cp, b, cq, aO, A, cr, aP, aQ, r, cs, B, aR, ct, j, aS, aT int32
	var aU, aV, T, aW, cu, C, aX, U, V, W, cv, cw, aY, cx, cy, X int32
	var aZ, a0, a1, cz, s, c, a2, cA, cB, D, k, a3, a4, a5, l, a6 int32
	var a7, a8, cC, cD, cE, cF, E, F, Y, Z, aa, a9, ba, bb, bc, ab int32
	var bd, be, bf, bg, bh, cG, bi, bj, t, u, n, bk, ac, bl, bm, bn int32
	var cH, bo, bp, bq, ad, o, br, G, cI, H, cJ, cK, cL, bs, bt, ae int32
	var cM, af, h, I, e, ag, bu, bv, bw, cN, ah, f, bx, by, cO, ai int32
	var bz, bA, cP, bB, cQ, aj, cR, ak, cS, al, bC, cT, bD, bE, cU, am int32
	var bF, bG, cV, bH, cW, an, cX, ao, cY, ap, bI, bJ, cZ, bK, bL, aq int32
	var bM, ar, bN, c0, bO, c1, as, at, c2, bP, au, c3, bQ, av, c4, bR int32
	var c5, aw, c6, J, c7, v, c8, K, bS, c9, p, bT, bU, bV, bW, ax int32
	var bX, da, L, bY, ay, az, aA, db, dc, bZ, dd, de, aB, b0, b1, b2 int32
	var df, w, dg, dh, di, N, aC, b3, aD, b4, aE, aF, b5, aG, b6, b7 int32
	var aH, b8, aI, aJ, O, dj, dk, x, b9, dl, dm, dn, ca, aK, do, cb int32
	var cc, cd, dp, dq, i, d, dr, ds, ce, aL, dt, y, P, cf, du, dv int32
	var g, dw, Q, dx, R, q, cg, ch, ci, dy, cj, ck, cl, aM, dz, z int32
	var cm, dA, dB, dC int32
	var dD, aN, dE, cn, co, S, dF, dG, dH, dI, dJ, dK, dL int64
	cp = m.G0
	b = cp - 48
	m.G0 = b
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = Fn1865(m, 56)
	a = m.M
	if A == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aO)+776))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 8
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = aP
w:
	if r == 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == cs {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 16
	a1 = r
y:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz + -1
	s = a1
b:
	if s == 0 {
		goto z
	}
	c = s
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a2&3 + -1 {
	default:
	case 1, 2:
		goto B
	}
	D = c + 1
	k = int32(uint32(a2) >> 2)
C:
	if uint32(k) < 4 {
		t = D
		u = 0
		n = k
		goto h
	}
	a3 = k + -4
	a4 = int32(uint32(a3)>>2) + 1
	a5 = a4 & 3
	if uint32(a3) < 12 {
		ba = D
		bb = 0
		bc = k
		goto D
	}
	l = D
	a6 = 0
	a7 = k
	a8 = a4 & 2147483644
E:
	cC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cD = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	E = 5
	F = 656542357
	Y = (cC ^ base.I32_rotl((cD^base.I32_rotl((cE^base.I32_rotl((cF^base.I32_rotl(a6, E))*F, E))*F, E))*F, E)) * F
	Z = a7 + -16
	aa = l + 16
	a9 = a8 + -4
	if a9 != 0 {
		l = aa
		a6 = Y
		a7 = Z
		a8 = a9
		goto E
	}
	if a5 == 0 {
		t = aa
		u = Y
		n = Z
		goto h
	}
	ba = aa
	bb = Y
	bc = Z
D:
	ab = ba
	bd = a5
	be = bb
	bf = bc
F:
	bg = bf + -4
	bh = ab + 4
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bi = (cG ^ base.I32_rotl(be, int32(5))) * 656542357
	bj = bd + -1
	if bj != 0 {
		ab = bh
		bd = bj
		be = bi
		bf = bg
		goto F
	}
	t = bh
	u = bi
	n = bg
h:
	if n == 0 {
		ae = u
		goto i
	}
	bk = n & 3
	if bk != 0 {
		goto G
	}
	bq = t
	ad = u
H:
	if uint32(n) < 4 {
		ae = ad
		goto i
	}
	o = bq
	br = ad
I:
	G = 5
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = 656542357
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	bs = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(br, G)^cI)*H, G)^cJ)*H, G)^cK)*H, G) ^ cL) * H
	bt = o + 4
	if bt != t+n {
		o = bt
		br = bs
		goto I
	}
	ae = bs
i:
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+1160))
	af = (base.I32_rotl(ae, int32(5)) ^ 255) * 656542357
	if int32(uint32(cM)>>(uint(af)%32))&1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 5
	e = aQ + 8 + af&31*36
J:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = ag - base.B2i32(ag != 0)
	if bu == 2 {
		goto K
	}
	switch bu {
	default:
	case 1:
		goto L
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bE = bD & 3
	switch bE + -1 {
	default:
	case 1, 2:
		goto M
	}
	am = int32(uint32(bD) >> 2)
N:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bG = bF & 3
	switch bG + -1 {
	default:
	case 1, 2:
		goto O
	}
	bH = int32(uint32(bF) >> 2)
P:
	if am == bH {
		goto Q
	}
	ap = 0
j:
	if ap != 0 {
		bK = ag
		bL = I
		aq = e
		goto k
	}
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = c7
R:
	if v == 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == c8 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 16
	b2 = v
T:
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df + -1
	w = b2
c:
	if w != 0 {
		c = w
		goto A
	}
z:
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	if dg != 0 {
		dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn1868(m, dh)
		a = m.M
	}
	Fn738(m, b, l1)
	a = m.M
	di = m.G0
	N = di - 16
	m.G0 = N
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b3 == 0 {
		goto U
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int64)(unsafe.Add(a, uint32(aD)))
	b4 = b3
	aE = aD
	aF = aD + 8
	aN = (dD ^ -1) & -9187201950435737472
V:
	if aN != 0 {
		aH = aE
		b8 = aF
		S = aN
		goto W
	}
	b5 = aE
	aG = aF
X:
	b6 = aG + 8
	b7 = b5 + -160
	dE = *(*int64)(unsafe.Add(a, uint32(aG)))
	cn = -9187201950435737472
	co = dE & cn
	if co == cn {
		b5 = b7
		aG = b6
		goto X
	}
	aH = b7
	b8 = b6
	S = co ^ -9187201950435737472
W:
	aI = 3
	aJ = aH + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(S)))>>(uint(aI)%32)))*20
	O = aJ + -20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dj&aI != aI {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 16843009
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = 72340172838076673
	x = dk ^ 3
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b9 + -1
	if b9 != 0 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if dl == 0 {
		goto Y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Fn1867(m, dm)
	a = m.M
Y:
	Fn1867(m, x)
	a = m.M
n:
	dn = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	if dn == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aJ+-4)))
	if ca&7 != 0 {
		goto d
	}
	aK = ca + -8
	do = *(*int32)(unsafe.Add(a, uint32(aK)))
	cb = do + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cb
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	if cb != 0 {
		goto d
	}
	Fn244(m, N+12)
	a = m.M
d:
	cc = b4 + -1
	if cc != 0 {
		b4 = cc
		aE = aH
		aF = b8
		aN = (S + -1) & S
		goto V
	}
U:
	cd = aC * 20 & -8
	if cd+aC == -33 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1867(m, dp-cd+-24)
	a = m.M
m:
	m.G0 = N + 16
	dF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dI
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dq != 0 {
		goto Z
	}
	cj = 0
aa:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ck == 0 {
		goto e
	}
	cl = 3
	if ck&cl != cl {
		goto e
	}
	aM = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 16843009
	dz = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = 72340172838076673
	z = dz ^ 3
	cm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cm + -1
	if cm != 0 {
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)))
	if dA != 0 {
		dB = *(*int32)(unsafe.Add(a, uint32(z+4)))
		Fn1868(m, dB)
		a = m.M
	}
	Fn1868(m, z)
	a = m.M
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(cj)
	dL = *(*int64)(unsafe.Add(a, uint32(b)+33))
	*(*int64)(unsafe.Add(a, uint32(l0)+33)) = dL
	dC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dC
	m.G0 = b + 48
	return
v:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR == B {
		s = B
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aR
	aS = ct
o:
	aT = j << 3
	aU = aS + aT
	aV = aU + -4
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	if T == 0 {
		goto ab
	}
	aW = base.I32_ctz(T)
	*(*int32)(unsafe.Add(a, uint32(aV))) = T & base.I32_rotl(int32(-2), aW)
	cu = *(*int32)(unsafe.Add(a, uint32(aU+-8)))
	C = cu + aW*24
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if aX == 2 {
		goto ac
	}
	switch aX {
	default:
	case 1:
		goto ad
	}
	a1 = C + 8
	goto y
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto g
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+776))
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != cy {
		goto ae
	}
	Fn404(m, b)
	a = m.M
ae:
	X = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = aZ + aT
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY + 8
	if X == 0 {
		s = B
		goto b
	}
	j = X
	aS = aZ
	goto o
ad:
	V = *(*int32)(unsafe.Add(a, uint32(C)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	cv = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W + cw<<4
	r = W
	goto w
ab:
	U = j + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if U == 0 {
		s = B
		goto b
	}
	j = U
	goto o
B:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = cB
	k = cA
	goto C
G:
	ac = t
	bl = u
	bm = bk
af:
	bn = ac + 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bo = (base.I32_rotl(bl, int32(5)) ^ cH) * 656542357
	bp = bm + -1
	if bp != 0 {
		ac = bn
		bl = bo
		bm = bp
		goto af
	}
	bq = bn
	ad = bo
	goto H
k:
	if bK != 1 {
		as = bL
		at = 0
		goto p
	}
	bM = 1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if ar&7 != 0 {
		as = ar
		at = bM
		goto p
	}
	bN = ar + -8
	c0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO == 0 {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = c1
	at = bM
p:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c2 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	bP = h + 16
	au = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c3 == au {
		aw = au
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ&7 != 0 {
		aw = au
		goto q
	}
	av = bQ + -8
	c4 = *(*int32)(unsafe.Add(a, uint32(av)))
	bR = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if bR != 0 {
		goto ai
	}
	Fn244(m, b+44)
	a = m.M
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = c5 + 1
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(bP))) = as
	goto a
K:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = int32(uint32(af) >> (uint(I) % 32))
	cZ = *(*int32)(unsafe.Add(a, uint32(bI)+1160))
	if int32(uint32(cZ)>>(uint(bJ)%32))&1 != 0 {
		I = I + 5
		e = bI + bJ&31*36 + 8
		goto J
	}
	goto a
L:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	if bw == 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	ah = bw << 5
	f = cN
aj:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	by = bx & 3
	switch by + -1 {
	default:
	case 1, 2:
		goto ak
	}
	ai = int32(uint32(bx) >> 2)
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bA = bz & 3
	switch bA + -1 {
	default:
	case 1, 2:
		goto am
	}
	bB = int32(uint32(bz) >> 2)
an:
	if ai == bB {
		goto ao
	}
	al = 0
r:
	if al != 0 {
		goto ap
	}
	bC = ah + -32
	if bC == 0 {
		goto a
	}
	ah = bC
	f = f + 32
	goto aj
ap:
	cT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bK = cT
	bL = ah
	aq = f
	goto k
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = cO
	goto al
am:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bB = cP
	goto an
ao:
	switch by + -1 {
	default:
	case 1, 2:
		goto aq
	}
	aj = c + 1
ar:
	switch bA + -1 {
	default:
	case 1, 2:
		goto as
	}
	ak = f + 1
at:
	if aj != ak {
		goto au
	}
	al = 1
	goto r
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = cQ
	goto ar
as:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = cR
	goto at
au:
	cS = Fn1848(m, aj, ak, ai)
	a = m.M
	al = base.B2i32(cS == 0)
	goto r
M:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = cU
	goto N
O:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bH = cV
	goto P
Q:
	switch bE + -1 {
	default:
	case 1, 2:
		goto av
	}
	an = c + 1
aw:
	switch bG + -1 {
	default:
	case 1, 2:
		goto ax
	}
	ao = e + 1
ay:
	if an != ao {
		goto az
	}
	ap = 1
	goto j
av:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = cW
	goto aw
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = cX
	goto ay
az:
	cY = Fn1848(m, an, ao, am)
	a = m.M
	ap = base.B2i32(cY == 0)
	goto j
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c6 = m.G0
	J = c6 - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(J+15)
	Fn92(m, 1050220, J, 1088688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	K = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bS == K {
		w = K
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = bS
	bT = c9
s:
	bU = p << 3
	bV = bT + bU
	bW = bV + -4
	ax = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ax == 0 {
		goto aA
	}
	bX = base.I32_ctz(ax)
	*(*int32)(unsafe.Add(a, uint32(bW))) = ax & base.I32_rotl(int32(-2), bX)
	da = *(*int32)(unsafe.Add(a, uint32(bV+-8)))
	L = da + bX*24
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if bY == 2 {
		goto aB
	}
	switch bY {
	default:
	case 1:
		goto aC
	}
	b2 = L + 8
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto l
aB:
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bZ)+776))
	de = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != de {
		goto aD
	}
	Fn404(m, b)
	a = m.M
aD:
	aB = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = b0 + bU
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(b1))) = bZ + 8
	if aB == 0 {
		w = K
		goto c
	}
	p = aB
	bT = b0
	goto s
aC:
	az = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	db = *(*int32)(unsafe.Add(a, uint32(az)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(az)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA + dc<<4
	v = aA
	goto R
aA:
	ay = p + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if ay == 0 {
		w = K
		goto c
	}
	p = ay
	goto s
Z:
	i = b + 32
	d = l1 + 44
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch dr&3 + -1 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ds
	dJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = dJ
t:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	cj = dy
	goto aa
u:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	goto t
f:
	q = Fn1864(m, 16)
	a = m.M
	if q != 0 {
		goto aG
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dx
	dK = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(i))) = dK
	goto t
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = ce ^ 3
	dt = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	y = dt
aI:
	if 4294967293 < uint32(y) {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if P == y {
		goto aK
	}
	cf = P
aL:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cf
	if P != y {
		y = P
		goto aI
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = ce
	ch = dv
	ci = du
	goto u
aJ:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g != 0 {
		goto aM
	}
	R = 1
	goto f
aK:
	cf = y + 1
	goto aL
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = Fn1864(m, g)
	a = m.M
	if Q == 0 {
		goto aH
	}
	if g == 0 {
		R = Q
		goto f
	}
	base.MemoryCopy(m, Q, dw, g)
	R = Q
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	cg = q | 3
	ch = R
	ci = g
	goto u
}
func Fn788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, cp, b, bb, y, i, cq, cr, bc, aM, cs, S, ai, bd, ct, cu int32
	var o, cv, aj, cw, ak, D, be, bf, bg, bh, z, j, cx, cy, bi, aN int32
	var cz, T, al, bj, cA, cB, p, cC, am, cD, an, E, bk, bl, bm, bn int32
	var cE, F, bo, cF, c, U, V, aO, W, ao, bp, q, bq, br, ap, cG int32
	var A, k, cH, cI, bs, aP, cJ, X, aq, bt, cK, cL, r, cM, ar, cN int32
	var as, G, bu, bv, bw, bx, cO, H, by, cP, d, Y, Z, aQ, aa, at int32
	var bz, s, bA, bB, au, cQ, B, l, cR, cS, bC, aR, cT, ab, av, bD int32
	var cU, cV, t, cW, aw, cX, ax, I, bE, bF, bG, bH, cY, J, bI, cZ int32
	var e, ac, ad, aS, ae, ay, bJ, u, bK, bL, az, c0, aT, bM, c1, K int32
	var c2, bN, aU, aA, f, aV, bO, c3, c4, bP, aW, c5, af, aB, bQ, c6 int32
	var c7, v, c8, aC, c9, aD, L, bR, bS, bT, da, bU, bV, bW, db, aX int32
	var bX, dc, N, dd, bY, aY, aE, g, aZ, bZ, de, df, b0, a0, dg, ag int32
	var aF, b1, dh, di, w, dj, aG, dk, aH, O, b2, b3, b4, dl, b5, b6 int32
	var b7, dm, a1, b8, dn, P, do, b9, a2, aI, h, a3, ca, dp, dq, cb int32
	var a4, dr, ah, aJ, cc, ds, dt, x, du, aK, dv, aL, Q, cd, ce, cf int32
	var dw, cg, ch, ci, dx int32
	var R, n, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, a5, a6, el, em, en, cj, ck, eo, a7, a8, ep, eq, er int64
	var cl, cm, es, et, eu, ev, ew, ex, a9, ba, ey, ez, eA, cn, co, eB int64
	C = 0
	R = 0
	cp = m.G0
	b = cp - 176
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n != -1 {
		goto F
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bb = 16
	y = l0 + bb
	i = l1 + bb
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch cq&3 + -1 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cr
	dz = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(y))) = dz
r:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
I:
	m.G0 = b + 176
	return
J:
	Fn34(m, 4, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 1 < uint64(n) {
		goto K
	}
	bh = 0
L:
	switch bh {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	}
	Fn969(m, b, l1)
	a = m.M
a:
	base.MemoryCopy(m, l0, b, int32(120))
	goto I
s:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	goto r
b:
	D = Fn1864(m, 16)
	a = m.M
	if D != 0 {
		goto T
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn27(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cw
	dA = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(y))) = dA
	goto r
H:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = bc ^ 3
	cs = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = cs
V:
	if 4294967293 < uint32(S) {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if ai == S {
		goto X
	}
	bd = ai
Y:
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bd
	if ai != S {
		S = ai
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = bc
	bf = cu
	bg = ct
	goto s
W:
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o != 0 {
		goto Z
	}
	ak = 1
	goto b
X:
	bd = S + 1
	goto Y
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = Fn1864(m, o)
	a = m.M
	if aj == 0 {
		goto U
	}
	if o == 0 {
		ak = aj
		goto b
	}
	base.MemoryCopy(m, aj, cv, o)
	ak = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	be = D | 3
	bf = ak
	bg = o
	goto s
c:
	b8 = -1
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if dn != b8 {
		goto aa
	}
	ci = b8
	co = R
ab:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dx
	eB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(b))) = 2
	goto a
d:
	bX = -1
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if dc != bX {
		goto ac
	}
	b7 = bX
	cm = R
ad:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	es = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(b))) = 3
	goto a
e:
	bM = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c1 != bM {
		goto ae
	}
	bW = bM
	ck = R
af:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	eo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(b))) = 5
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(b))) = 8
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(b))) = 7
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(b))) = 6
	goto a
P:
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	B = b + 136
	l = l1 + 52
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch cR&3 + -1 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cS
	d7 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(B))) = d7
t:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bH + 1 {
	default:
		a5 = n
		a6 = R
		aT = C
		goto e
	case 1, 3:
		goto ai
	case 2:
		goto aj
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = 4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d5
	goto a
N:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	A = b + 124
	k = l1 + 92
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch cH&3 + -1 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cI
	dR = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dR
u:
	Fn279(m, b+136, l1+32)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bx + 1 {
	default:
		a7 = n
		a8 = R
		aX = C
		goto d
	case 1, 3:
		goto am
	case 2:
		goto an
	}
M:
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	z = b + 136
	j = l1 + 52
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch cx&3 + -1 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cy
	dC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(z))) = dC
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bn + 1 {
	default:
		a9 = n
		ba = R
		a1 = C
		goto c
	case 1, 3:
		goto aq
	case 2:
		goto ar
	}
K:
	bh = base.I32_wrap_i64(n) + -1
	goto L
w:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	goto v
f:
	E = Fn1864(m, 16)
	a = m.M
	if E != 0 {
		goto as
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn27(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cD
	dD = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(z))) = dD
	goto v
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = bi ^ 3
	cz = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	T = cz
au:
	if 4294967293 < uint32(T) {
		goto av
	}
	al = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if al == T {
		goto aw
	}
	bj = al
ax:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bj
	if al != T {
		T = al
		goto au
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = bi
	bl = cB
	bm = cA
	goto w
av:
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p != 0 {
		goto ay
	}
	an = 1
	goto f
aw:
	bj = T + 1
	goto ax
ay:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = Fn1864(m, p)
	a = m.M
	if am == 0 {
		goto at
	}
	if p == 0 {
		an = am
		goto f
	}
	base.MemoryCopy(m, am, cC, p)
	an = am
	goto f
as:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	bk = E | 3
	bl = an
	bm = p
	goto w
aq:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a9 = n
	ba = dP
	a1 = C
	goto c
ar:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bo = 0
	cF = m.G0
	c = cF - 64
	m.G0 = c
	U = F << 6
	if 67108863 < uint32(F) {
		aO = bo
		goto g
	}
	if 2147483640 < uint32(U) {
		aO = bo
		goto g
	}
	if U != 0 {
		goto az
	}
	ap = 8
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	m.G0 = c + 64
	dO = *(*int64)(unsafe.Add(a, uint32(b)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = dE
	ba = dO
	a1 = cG
	goto c
aA:
	if F == 0 {
		ap = V
		goto h
	}
	W = cE
	ao = 0
	bp = F
aB:
	if U == ao {
		ap = V
		goto h
	}
	dF = *(*int64)(unsafe.Add(a, uint32(W)))
	Fn276(m, c+8, W+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c))) = dF
	Fn279(m, c+24, W+24)
	a = m.M
	q = V + ao
	dG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dN
	bq = 64
	br = bp + -1
	if br != 0 {
		W = W + bq
		ao = ao + bq
		bp = br
		goto aB
	}
	ap = V
	goto h
g:
	Fn27(m, aO, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	V = Fn1864(m, U)
	a = m.M
	if V != 0 {
		goto aA
	}
	aO = 8
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	goto u
i:
	G = Fn1864(m, 16)
	a = m.M
	if G != 0 {
		goto aC
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn27(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cN
	dS = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = dS
	goto u
al:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = bs ^ 3
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = cJ
aE:
	if 4294967293 < uint32(X) {
		goto aF
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if aq == X {
		goto aG
	}
	bt = aq
aH:
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bt
	if aq != X {
		X = aq
		goto aE
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bu = bs
	bv = cL
	bw = cK
	goto x
aF:
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r != 0 {
		goto aI
	}
	as = 1
	goto i
aG:
	bt = X + 1
	goto aH
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = Fn1864(m, r)
	a = m.M
	if ar == 0 {
		goto aD
	}
	if r == 0 {
		as = ar
		goto i
	}
	base.MemoryCopy(m, ar, cM, r)
	as = ar
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	bu = G | 3
	bv = as
	bw = r
	goto x
am:
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a7 = n
	a8 = d4
	aX = C
	goto d
an:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	by = 0
	cP = m.G0
	d = cP - 64
	m.G0 = d
	Y = H << 6
	if 67108863 < uint32(H) {
		aQ = by
		goto j
	}
	if 2147483640 < uint32(Y) {
		aQ = by
		goto j
	}
	if Y != 0 {
		goto aJ
	}
	au = 8
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	m.G0 = d + 64
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = dT
	a8 = d3
	aX = cQ
	goto d
aK:
	if H == 0 {
		au = Z
		goto k
	}
	aa = cO
	at = 0
	bz = H
aL:
	if Y == at {
		au = Z
		goto k
	}
	dU = *(*int64)(unsafe.Add(a, uint32(aa)))
	Fn276(m, d+8, aa+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d))) = dU
	Fn279(m, d+24, aa+24)
	a = m.M
	s = Z + at
	dV = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(s))) = d2
	bA = 64
	bB = bz + -1
	if bB != 0 {
		aa = aa + bA
		at = at + bA
		bz = bB
		goto aL
	}
	au = Z
	goto k
j:
	Fn27(m, aQ, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Z = Fn1864(m, Y)
	a = m.M
	if Z != 0 {
		goto aK
	}
	aQ = 8
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(B))) = bE
	goto t
l:
	I = Fn1864(m, 16)
	a = m.M
	if I != 0 {
		goto aM
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn27(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cX
	d8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(B))) = d8
	goto t
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = bC ^ 3
	cT = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ab = cT
aO:
	if 4294967293 < uint32(ab) {
		goto aP
	}
	av = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if av == ab {
		goto aQ
	}
	bD = av
aR:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bD
	if av != ab {
		ab = av
		goto aO
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = bC
	bF = cV
	bG = cU
	goto y
aP:
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if t != 0 {
		goto aS
	}
	ax = 1
	goto l
aQ:
	bD = ab + 1
	goto aR
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = Fn1864(m, t)
	a = m.M
	if aw == 0 {
		goto aN
	}
	if t == 0 {
		ax = aw
		goto l
	}
	base.MemoryCopy(m, aw, cW, t)
	ax = aw
	goto l
aM:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	bE = I | 3
	bF = ax
	bG = t
	goto y
ai:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	a5 = n
	a6 = ek
	aT = C
	goto e
aj:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = 0
	cZ = m.G0
	e = cZ - 64
	m.G0 = e
	ac = J << 6
	if 67108863 < uint32(J) {
		aS = bI
		goto m
	}
	if 2147483640 < uint32(ac) {
		aS = bI
		goto m
	}
	if ac != 0 {
		goto aT
	}
	az = 8
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	m.G0 = e + 64
	ej = *(*int64)(unsafe.Add(a, uint32(b)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = d9
	a6 = ej
	aT = c0
	goto e
aU:
	if J == 0 {
		az = ad
		goto n
	}
	ae = cY
	ay = 0
	bJ = J
aV:
	if ac == ay {
		az = ad
		goto n
	}
	ea = *(*int64)(unsafe.Add(a, uint32(ae)))
	Fn276(m, e+8, ae+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e))) = ea
	Fn279(m, e+24, ae+24)
	a = m.M
	u = ad + ay
	eb = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ei
	bK = 64
	bL = bJ + -1
	if bL != 0 {
		ae = ae + bK
		ay = ay + bK
		bJ = bL
		goto aV
	}
	az = ad
	goto n
m:
	Fn27(m, aS, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ad = Fn1864(m, ac)
	a = m.M
	if ad != 0 {
		goto aU
	}
	aS = 8
	goto m
aW:
	Fn34(m, 4, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if K != 0 {
		goto aX
	}
	cj = 4
aY:
	bW = K
	ck = cj | base.I64_extend_i32_u(K)<<32
	goto af
aX:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bN = K * 12
	aU = Fn1865(m, bN)
	a = m.M
	if aU == 0 {
		goto aW
	}
	aA = aU
	f = c2
	aV = K * 12
	bO = K
aZ:
	if aV == 0 {
		goto a0
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch c3&3 + -1 {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	el = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = el
z:
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = da
	en = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = en
	bU = 12
	bV = bO + -1
	if bV != 0 {
		aA = aA + bU
		f = f + bU
		aV = aV + -12
		bO = bV
		goto aZ
	}
a0:
	cj = base.I64_extend_i32_u(aU)
	goto aY
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	goto z
o:
	L = Fn1864(m, 16)
	a = m.M
	if L != 0 {
		goto a3
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn27(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	em = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	goto z
a2:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = bP ^ 3
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	af = c5
a5:
	if 4294967293 < uint32(af) {
		goto a6
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aB == af {
		goto a7
	}
	bQ = aB
a8:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bQ
	if aB != af {
		af = aB
		goto a5
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = bP
	bS = c7
	bT = c6
	goto A
a6:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v != 0 {
		goto a9
	}
	aD = 1
	goto o
a7:
	bQ = af + 1
	goto a8
a9:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = Fn1864(m, v)
	a = m.M
	if aC == 0 {
		goto a4
	}
	if v == 0 {
		aD = aC
		goto o
	}
	base.MemoryCopy(m, aC, c8, v)
	aD = aC
	goto o
a3:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	bR = L | 3
	bS = aD
	bT = v
	goto A
ba:
	Fn34(m, 4, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if N != 0 {
		goto bb
	}
	cl = 4
bc:
	b7 = N
	cm = cl | base.I64_extend_i32_u(N)<<32
	goto ad
bb:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bY = N * 12
	aY = Fn1865(m, bY)
	a = m.M
	if aY == 0 {
		goto ba
	}
	aE = aY
	g = dd
	aZ = N * 12
	bZ = N
bd:
	if aZ == 0 {
		goto be
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch de&3 + -1 {
	default:
	case 1:
		goto bf
	case 2:
		goto bg
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = df
	ep = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
B:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = dl
	er = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = er
	b5 = 12
	b6 = bZ + -1
	if b6 != 0 {
		aE = aE + b5
		g = g + b5
		aZ = aZ + -12
		bZ = b6
		goto bd
	}
be:
	cl = base.I64_extend_i32_u(aY)
	goto bc
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	goto B
p:
	O = Fn1864(m, 16)
	a = m.M
	if O != 0 {
		goto bh
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	eq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eq
	goto B
bg:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = b0 ^ 3
	dg = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ag = dg
bj:
	if 4294967293 < uint32(ag) {
		goto bk
	}
	aF = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if aF == ag {
		goto bl
	}
	b1 = aF
bm:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b1
	if aF != ag {
		ag = aF
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	di = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = b0
	b3 = di
	b4 = dh
	goto C
bk:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != 0 {
		goto bn
	}
	aH = 1
	goto p
bl:
	b1 = ag + 1
	goto bm
bn:
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = Fn1864(m, w)
	a = m.M
	if aG == 0 {
		goto bi
	}
	if w == 0 {
		aH = aG
		goto p
	}
	base.MemoryCopy(m, aG, dj, w)
	aH = aG
	goto p
bh:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	b2 = O | 3
	b3 = aH
	b4 = w
	goto C
aa:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if P != 0 {
		goto bo
	}
	cn = 4
bp:
	ci = P
	co = cn | base.I64_extend_i32_u(P)<<32
	goto ab
bo:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b9 = P * 12
	a2 = Fn1865(m, b9)
	a = m.M
	if a2 == 0 {
		goto J
	}
	aI = a2
	h = do
	a3 = P * 12
	ca = P
bq:
	if a3 == 0 {
		goto br
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch dp&3 + -1 {
	default:
	case 1:
		goto bs
	case 2:
		goto bt
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	ey = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ey
D:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dw
	eA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = eA
	cg = 12
	ch = ca + -1
	if ch != 0 {
		aI = aI + cg
		h = h + cg
		a3 = a3 + -12
		ca = ch
		goto bq
	}
br:
	cn = base.I64_extend_i32_u(a2)
	goto bp
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	goto D
q:
	Q = Fn1864(m, 16)
	a = m.M
	if Q != 0 {
		goto bu
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn27(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dv
	ez = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ez
	goto D
bt:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = cb ^ 3
	dr = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ah = dr
bw:
	if 4294967293 < uint32(ah) {
		goto bx
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if aJ == ah {
		goto by
	}
	cc = aJ
bz:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cc
	if aJ != ah {
		ah = aJ
		goto bw
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = cb
	ce = dt
	cf = ds
	goto E
bx:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x != 0 {
		goto bA
	}
	aL = 1
	goto q
by:
	cc = ah + 1
	goto bz
bA:
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = Fn1864(m, x)
	a = m.M
	if aK == 0 {
		goto bv
	}
	if x == 0 {
		aL = aK
		goto q
	}
	base.MemoryCopy(m, aK, du, x)
	aL = aK
	goto q
bu:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	cd = Q | 3
	ce = aL
	cf = x
	goto E
}
func Fn825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, aZ, ad, a0, a1, a2, z, A, a3, B, a4, ae, af, C, ag, D int32
	var E, F, ah, G, r, ai, n, j, H, a5, a6, aj, ak, al, s, I int32
	var J, am, an, a7, b, K, L, N, ao, ap, a8, aq, ar, t, k, o int32
	var l, as, at, au, av, aw, h, ax, a9, ba, bb, O, bc, ay, u, P int32
	var az, v, Q, bd, aA, i, R, be, aB, aC, S, T, bf, aD, aE, aF int32
	var bg, bh, c, aG, U, aH, V, aI, aJ, bi, d, bj, bk, bl, e, bm int32
	var p, bn, w, aK, aL, W, bo, aM, aN, bp, f, aO, bq, q, x, X int32
	var Y, aP, Z, aQ, aa, ab, br, aR, aS, aT, bs, g, y int32
	var aU, aV, aW, aX, aY int64
	_ = bb
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ac {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = aZ
c:
	A = 0
	if uint32(z) <= uint32(l1) {
		y = A
		goto a
	}
	switch ac {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a3) <= uint32(l1) {
		y = A
		goto a
	}
	y = l0 + l1<<2 + 12
a:
	return y
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = a2
	goto c
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+268))
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)+264))
	z = a0 - a1
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+268))
	D = *(*int32)(unsafe.Add(a, uint32(C)+264))
	if uint32(l1) < uint32(ag-D) {
		goto m
	}
	E = D - ag + l1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+268))
	G = *(*int32)(unsafe.Add(a, uint32(F)+264))
	if uint32(E) < uint32(ah-G) {
		goto n
	}
	r = G - ah + E
	ai = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch j - base.B2i32(j != ai) {
	default:
	case 1:
		goto o
	case 2:
		x = ai
		goto b
	}
	if j&1 != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = aj
	K = aj
d:
	if uint32(r) < uint32(K) {
		goto q
	}
	if 1 < uint32(j) {
		goto r
	}
	if j&1 == 0 {
		x = b
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+264))
	N = 2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ao == L {
		goto s
	}
	ap = b + L<<(uint(N)%32) + ao<<(uint(N)%32) + (L^-1)<<(uint(N)%32) + 8
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	x = a8
b:
	X = r - x
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+268))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+264))
	if uint32(aP-Z) <= uint32(X) {
		goto u
	}
	aQ = 2
	return Y + Z<<(uint(aQ)%32) + X<<(uint(aQ)%32) + 8
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+268))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+264))
	if uint32(a4-ae) <= uint32(l1) {
		y = A
		goto a
	}
	af = 2
	return B + ae<<(uint(af)%32) + l1<<(uint(af)%32) + 8
p:
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	I = *(*int32)(unsafe.Add(a, uint32(s)+264))
	J = 2
	am = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if am == I {
		goto v
	}
	an = s + I<<(uint(J)%32) + am<<(uint(J)%32) + (I^-1)<<(uint(J)%32) + 8
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(an)))
	b = s
	K = a7
	goto d
m:
	al = 2
	return C + D<<(uint(al)%32) + l1<<(uint(al)%32) + 8
n:
	ak = 2
	return F + G<<(uint(ak)%32) + E<<(uint(ak)%32) + 8
o:
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+268))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+264))
	b = H
	K = a5 - a6
	goto d
v:
	an = 1092152
	goto w
e:
	if aK != 2 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(W)+268))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+264))
	aN = bo - aM
	if uint32(w) < uint32(aN) {
		goto y
	}
	bp = m.G0
	f = bp - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	aX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aX | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aX | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1095724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	w = aI
	aK = bn
	aL = V
	goto e
A:
	bm = m.G0
	p = bm - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1093940
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 54
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1093884
	Fn1601(m, p+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bl = m.G0
	e = bl - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	aW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aW | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aW | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1095772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	x = bj - bk
	goto b
q:
	aq = n + 8
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar == 0 {
		w = r
		aK = j
		aL = aq
		goto e
	}
	t = r
	k = aq
	o = ar
C:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	switch l - base.B2i32(l != 0) {
	default:
		as = 776
		at = 8
		au = 780
	case 1:
		goto D
	case 2:
		goto f
	}
E:
	av = 6
	aw = o * av
	if uint32(o) < uint32(av) {
		goto F
	}
	h = 0
G:
	ax = *(*int32)(unsafe.Add(a, uint32(k+at)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ax+au)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax+as)))
	if uint32(a9-ba) <= uint32(h) {
		goto f
	}
	bb = base.B2i32(l != 1)
	if l != 1 {
		i = h
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+268))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+264))
	u = bc - ay
	if uint32(u) < uint32(h) {
		goto H
	}
	P = u
I:
	az = 2
	v = h
	Q = O + (h<<(uint(az)%32) + ay<<(uint(az)%32)) + 8
J:
	if P == v {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(t) < uint32(bd) {
		i = v
		goto g
	}
	aA = v + 1
	if uint32(aA) < uint32(u) {
		v = aA
		Q = Q + 4
		goto J
	}
f:
	Fn80(m, 1070412, 43, 1095740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ap = 1092152
	goto t
K:
	bi = m.G0
	d = bi - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	aV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aV | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1095756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 2 <= uint32(l) {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(R)+780))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+776))
	aC = be - aB
	if uint32(aC) <= uint32(i) {
		goto K
	}
	if i != 0 {
		goto L
	}
	U = 0
h:
	aH = 12
	V = R + aB*aH + i*aH + 8
	aI = t - U
	aJ = o + -1
	if aJ == 0 {
		goto z
	}
	t = aI
	k = V
	o = aJ
	goto C
D:
	as = 264
	at = 4
	au = 268
	goto E
F:
	h = int32(uint32(t) >> (uint(aw) % 32))
	goto G
H:
	P = h
	goto I
L:
	if l != 1 {
		goto M
	}
	S = i + -1
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(T)+268))
	aD = *(*int32)(unsafe.Add(a, uint32(T)+264))
	aE = bf - aD
	if uint32(aE) <= uint32(S) {
		goto N
	}
	aF = 2
	bg = *(*int32)(unsafe.Add(a, uint32(T+aD<<(uint(aF)%32)+S<<(uint(aF)%32))+8))
	U = bg
	goto h
M:
	if 5 < uint32(o) {
		goto O
	}
	aG = int32(1) << (uint(aw) % 32)
P:
	U = i * aG
	goto h
N:
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	aU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1095660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aG = 0
	goto P
x:
	bq = m.G0
	q = bq - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1094012
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 55
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1093956
	Fn1601(m, q+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = 2
	return W + aM<<(uint(aO)%32) + w<<(uint(aO)%32) + 8
u:
	aa = Z - aP + X
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = *(*int32)(unsafe.Add(a, uint32(ab)+268))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+264))
	aS = br - aR
	if !(uint32(aS) <= uint32(aa)) {
		aT = 2
		return ab + aR<<(uint(aT)%32) + aa<<(uint(aT)%32) + 8
	}
	bs = m.G0
	g = bs - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	aY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aY | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aY | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1096524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, b, ay, af, bL, az, bM, bN, aA, f, bO, aB, bP, i, bQ, O int32
	var aC, aD, aE, A, bR, aF, bS, bT, d, bU, bV, aG, t, c, bW, bX int32
	var aH, ag, bY, B, P, aI, bZ, b0, j, b1, Q, b2, R, x, aJ, aK int32
	var aL, ah, aM, aN, b3, ai, aO, aP, b4, aQ, b5, aj, b6, ak, b7, al int32
	var b8, aR, b9, C, aS, ca, cb, cc, u, cd, ce, aT, am, cf, D, S int32
	var aU, cg, ch, k, ci, T, cj, U, y, aV, aW, aX, aY, aZ, ck, cl int32
	var a0, a1, cm, a2, V, cn, E, a3, co, cp, cq, a4, cr, F, a5, cs int32
	var ct, G, an, cu, a6, cv, cw, cx, cy, cz, cA, H, a7, a8, cB, a9 int32
	var cC, cD, l, cE, ao, cF, ba, bb, bc, ap, cG, g, bd, be, v, I int32
	var bf, W, X, bg, bh, aq, bi, J, Y, Z, bj, bk, ar, z, bl, bm int32
	var bn, bo, bp, bq, cH, cI, cJ, K, br, n, as, bs, aa, bt, at, e int32
	var cK, cL, cM, au, bu, cN, bv, cO, bw, w, cP, cQ, bx, by, h, cR int32
	var ab, av, cS, bz, cT, cU, cV, cW, cX, cY, cZ, c0, bA, c1, bB, bC int32
	var c2, aw, bD, bE, c3, bF, c4, o, c5, c6, p, c7, c8, q, c9, da int32
	var r, db, bG, dc, s, dd, ac, L, N, ax, de, bH, ad, ae int32
	var bI, df, dg, dh, di, dj, bJ int64
	bK = m.G0
	b = bK - 64
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	az = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, b+24, bL+(bM+-1)&-8+8, l1)
	a = m.M
	aA = 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO&aA == 0 {
		goto y
	}
	ad = f
	ae = aA
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 64
	return
y:
	if f&7 != 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bQ != 9 {
		goto g
	}
	O = f + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	aC = 1
	aD = (ay<<3 + -8) & -16
	if aD == 0 {
		goto h
	}
	aE = af + 8
	A = aE
z:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	m.T0[bT].(func(*base.Module, int32, int32, int32))(m, b+16, bR+(bS+-1)&-8+8, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bU&1 != 0 {
		goto A
	}
	if d&7 != 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV != 2 {
		goto i
	}
	aG = A + 8
	t = b + 52
	c = d + 4
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bW&3 + -1 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bX
	df = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = df
j:
	ah = b + 52
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aN = aM & 3
	switch aN + -1 {
	default:
	case 1, 2:
		goto D
	}
	ai = int32(uint32(aM) >> 2)
E:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aP = aO & 3
	switch aP + -1 {
	default:
	case 1, 2:
		goto F
	}
	aQ = int32(uint32(aO) >> 2)
G:
	if ai == aQ {
		goto H
	}
	al = 0
k:
	if al != 0 {
		goto I
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aR = 3
	if b8&aR != aR {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = b9 ^ 3
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aS + -1
	if aS != 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(C+4)))
		Fn1868(m, cb)
		a = m.M
	}
	Fn1868(m, C)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if cc != 2 {
		goto J
	}
	u = b + 52
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch cd&3 + -1 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ce
	dh = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = dh
m:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	aZ = aY & 3
	switch aZ + -1 {
	default:
	case 1, 2:
		goto M
	}
	a0 = int32(uint32(aY) >> 2)
	a1 = b + 52 | 1
N:
	if a0 != 1 {
		V = 0
		goto O
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cm == 95 {
		goto P
	}
	a2 = 0
Q:
	V = a2
O:
	if aZ != 3 {
		G = V
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	E = cn ^ 3
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a3 + -1
	if a3 != 0 {
		G = V
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if co != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(E+4)))
		Fn1868(m, cp)
		a = m.M
	}
	Fn1868(m, E)
	a = m.M
	G = V
c:
	an = d + -8
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	a6 = cu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if a6 != 0 {
		H = G
		goto n
	}
	Fn244(m, b+52)
	a = m.M
	H = G
n:
	if H != 0 {
		goto R
	}
	a7 = A + 16
	if a7 == aE+aD {
		goto h
	}
	A = a7
	goto z
x:
	aB = 0
	bP = m.G0
	i = bP - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aB
	bI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bI | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bI | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1089544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = f + -8
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	bH = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	if bH != 0 {
		ad = L
		ae = N
		goto b
	}
	Fn244(m, b+52)
	a = m.M
	ad = L
	ae = N
	goto b
S:
	dd = m.G0
	ac = dd - 16
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ac+15)
	Fn92(m, 1050220, ac, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bG = 0
	dc = m.G0
	s = dc - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bG
	bJ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bJ | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bJ | base.I64_extend_i32_u(s+12)
	Fn92(m, 1048832, s+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	da = m.G0
	r = da - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1094992
	db = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn1631(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c8 = m.G0
	q = c8 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1095516
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn1631(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c6 = m.G0
	p = c6 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1095516
	c7 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1095532
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn1631(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G0
	o = c4 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1095024
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1095040
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l&7 != 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if cK != 8 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au&7 != 0 {
		bw = au
		goto W
	}
	bu = au + -8
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cN + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv == 0 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = cO
W:
	if cL == 0 {
		goto T
	}
	w = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cP != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = -1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = 16
	by = w + bx
	h = *(*int32)(unsafe.Add(a, uint32(by)))
	cR = m.G0
	ab = cR - bx
	m.G0 = ab
	if cQ != 0 {
		goto X
	}
	if h&7 != 0 {
		goto d
	}
	av = h + -8
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	bz = cS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = av
	if bz != 0 {
		goto d
	}
	Fn244(m, ab+12)
	a = m.M
d:
	m.G0 = ab + 16
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cZ + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	bB = -1
	bC = -8
	c2 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	m.T0[c2].(func(*base.Module, int32, int32, int32))(m, b, c0+(c1+bB)&bC+8, l1)
	a = m.M
	aw = l + bC
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = c3 + bB
	*(*int32)(unsafe.Add(a, uint32(aw))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	if bF != 0 {
		L = bD
		N = bE
		goto a
	}
	Fn244(m, b+52)
	a = m.M
	L = bD
	N = bE
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(85))<<32 | base.I64_extend_i32_u(b+36)
	bb = b + 52
	bc = 1048729
	ap = b + 40
	cG = m.G0
	g = cG - 16
	m.G0 = g
	if ap&1 == 0 {
		goto Y
	}
	z = int32(uint32(ap) >> 1)
p:
	if z != 0 {
		goto Z
	}
aa:
	bo = 0
	bp = 1
ab:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	cH = Fn91(m, g, 1063220, bc, ap)
	a = m.M
	if cH == bq {
		goto ac
	}
	Fn131(m, 1063260, 86, g+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a8 = 8
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	m.T0[cD].(func(*base.Module, int32, int32, int32))(m, b+a8, cB+(cC+-1)&-8+a8, l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cE&1 == 0 {
		goto V
	}
	ao = f + -8
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	ba = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if ba != 0 {
		goto ad
	}
	Fn244(m, b+52)
	a = m.M
ad:
	ad = l
	ae = 1
	goto b
A:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv != 0 {
		cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
		Fn1868(m, cw)
		a = m.M
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cx != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(d)+16))
		Fn1868(m, cy)
		a = m.M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cz != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(d)+28))
		Fn1868(m, cA)
		a = m.M
	}
	Fn1868(m, d)
	a = m.M
	H = 0
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	goto j
e:
	x = Fn1864(m, 16)
	a = m.M
	if x != 0 {
		goto ae
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn27(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b2
	dg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dg
	goto j
C:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aH ^ 3
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	B = bY
ag:
	if 4294967293 < uint32(B) {
		goto ah
	}
	P = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if P == B {
		goto ai
	}
	aI = P
aj:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aI
	if P != B {
		B = P
		goto ag
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = aH
	aK = b0
	aL = bZ
	goto q
ah:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto ak
	}
	R = 1
	goto e
ai:
	aI = B + 1
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = Fn1864(m, j)
	a = m.M
	if Q == 0 {
		goto af
	}
	if j == 0 {
		R = Q
		goto e
	}
	base.MemoryCopy(m, Q, b1, j)
	R = Q
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	aJ = x | 3
	aK = R
	aL = j
	goto q
I:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	a4 = 3
	if cq&a4 != a4 {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = cr ^ 3
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a5 + -1
	if a5 != 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)))
	if cs != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(F+4)))
		Fn1868(m, ct)
		a = m.M
	}
	Fn1868(m, F)
	a = m.M
r:
	G = aG
	goto c
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = b3
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aQ = b4
	goto G
H:
	switch aN + -1 {
	default:
	case 1, 2:
		goto al
	}
	aj = b + 53
am:
	switch aP + -1 {
	default:
	case 1, 2:
		goto an
	}
	ak = f + 9
ao:
	if aj != ak {
		goto ap
	}
	al = 1
	goto k
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aj = b5
	goto am
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ak = b6
	goto ao
ap:
	b7 = Fn1848(m, aj, ak, ai)
	a = m.M
	al = base.B2i32(b7 == 0)
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	goto m
f:
	y = Fn1864(m, 16)
	a = m.M
	if y != 0 {
		goto aq
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn27(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cj
	di = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = di
	goto m
L:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	am = aT ^ 3
	cf = *(*int32)(unsafe.Add(a, uint32(am)+12))
	D = cf
as:
	if 4294967293 < uint32(D) {
		goto at
	}
	S = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if S == D {
		goto au
	}
	aU = S
av:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aU
	if S != D {
		D = S
		goto as
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = aT
	aW = ch
	aX = cg
	goto s
at:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto aw
	}
	U = 1
	goto f
au:
	aU = D + 1
	goto av
aw:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = Fn1864(m, k)
	a = m.M
	if T == 0 {
		goto ar
	}
	if k == 0 {
		U = T
		goto f
	}
	base.MemoryCopy(m, T, ci, k)
	U = T
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	aV = y | 3
	aW = U
	aX = k
	goto s
M:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = ck
	a1 = cl
	goto N
P:
	a2 = aG
	goto Q
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = 6
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	as = Fn1864(m, K)
	a = m.M
	if as != 0 {
		goto ay
	}
	Fn27(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn27(m, bn, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bl = Fn1864(m, z)
	a = m.M
	if bl != 0 {
		bo = z
		bp = bl
		goto ab
	}
	bm = z
	bn = 1
	goto t
Y:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if bd == 0 {
		goto aa
	}
	be = 0
	v = bd
	I = be
	bf = bc
	W = be
az:
	X = bf + 1
	if -1 < base.I32_extend8_s(v) {
		goto aA
	}
	if v&255 != 128 {
		goto aB
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	J = I + bg
	Y = X + bg + 2
	Z = W
u:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bj != 0 {
		v = bj
		I = J
		bf = Y
		W = Z
		goto az
	}
	if Z&base.B2i32(uint32(J) < 16) != 0 {
		z = 0
		goto p
	}
	bk = 0
	ar = J << 1
	if ar < bk {
		bm = ar
		bn = bk
		goto t
	}
	z = ar
	goto p
aA:
	bi = v & 255
	J = I + bi
	Y = X + bi
	Z = W
	goto u
aB:
	bh = base.I32_rotr(v&3, int32(8))
	aq = 2
	J = I
	Y = X + int32(uint32(bh<<5&1073741824|bh<<7)>>29) + int32(uint32(v)>>1)&aq + int32(uint32(v)>>(uint(aq)%32))&aq
	Z = base.B2i32(I == 0) | W
	goto u
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = cI
	dj = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = dj
	m.G0 = g + 16
	goto ax
aC:
	if cJ == 0 {
		L = e
		N = aC
		goto a
	}
	Fn1868(m, br)
	a = m.M
	L = e
	N = aC
	goto a
aD:
	bs = 0
	if n < bs {
		bt = bs
		goto v
	}
	if n != 0 {
		goto aE
	}
	at = 1
w:
	e = Fn1864(m, 36)
	a = m.M
	if e == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	goto aC
ay:
	base.MemoryCopy(m, as, int32(1089560), K)
	goto aD
aG:
	if n == 0 {
		at = aa
		goto w
	}
	base.MemoryCopy(m, aa, br, n)
	at = aa
	goto w
v:
	Fn27(m, bt, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aa = Fn1864(m, n)
	a = m.M
	if aa != 0 {
		goto aG
	}
	bt = 1
	goto v
aF:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if cT == 0 {
		goto aH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, cU)
	a = m.M
aH:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cV == 0 {
		goto aI
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, cW)
	a = m.M
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cX == 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, cY)
	a = m.M
aJ:
	Fn1867(m, h)
	a = m.M
	goto d
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, b, bo, av, bp, aw, bq, br, ax, e, bs, ay, bt, f, az, bu int32
	var o, N, bv, bw, h, bx, by, bz, bA, bB, bC, C, bD, D, O, aA int32
	var bE, bF, bG, bH, E, bI, i, P, aB, bJ, aC, Q, bK, bL, bM, bN int32
	var R, aD, S, T, U, V, F, W, aE, w, x, X, Y, d, bO, bP int32
	var bQ, G, bR, j, Z, aF, bS, aG, aa, aH, bT, bU, bV, bW, bX, ab int32
	var ac, aI, aJ, bY, ad, aK, aL, ae, bZ, aM, b0, b1, b2, H, g, b3 int32
	var y, b4, c, aN, aO, aP, aQ, aR, aS, aT, I, b5, aU, aV, af, J int32
	var ag, ah, K, L, aW, b6, ai, b7, b8, aX, aj, aY, aZ, b9, k, p int32
	var ak, al, ca, z, cb, cc, a0, cd, am, q, a1, a2, r, s, a3, a4 int32
	var a5, a6, an, ao, ap, aq, a7, a8, ce, a9, ba, cf, cg, ch, ci, cj int32
	var l, n, ar, ck, bb, t, u, cl, bc, v, as int32
	var bd, cm, at, cn, be, au, bf, bg, co, A, B, bh, bi, bj, bk, bl int64
	var bm, cp, cq, cr, cs, ct, cu, cv int64
	_ = bG
	bn = m.G0
	b = bn - 80
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	m.T0[br].(func(*base.Module, int32, int32, int32))(m, b+24, bp+(bq+-1)&-8+8, l1)
	a = m.M
	ax = 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bs&ax == 0 {
		goto o
	}
	t = e
	u = ax
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = b + 80
	return
d:
	if as == 0 {
		goto p
	}
	Fn34(m, as, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cl = m.G0
	bc = 16
	v = cl - bc
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(v))) = 1082952
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(bc)<<32 | base.I64_extend_i32_u(v)
	Fn92(m, 1050220, v+8, 1083124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	az = 0
	bu = m.G0
	o = bu - 16
	m.G0 = o
	N = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if N&7 != 0 {
		C = az
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)))
	if bv != 12 {
		C = az
		goto c
	}
	Fn252(m, o, N+4)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw != 1 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if bx == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1867(m, by)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bz == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn1867(m, bA)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bB == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn1867(m, bC)
	a = m.M
u:
	Fn1867(m, h)
	a = m.M
	C = 0
c:
	m.G0 = o + 16
	if C == 0 {
		goto e
	}
	if e&7 != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if bD == 12 {
		goto v
	}
e:
	Fn706(m, b+64, b+36)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O != -1 {
		goto w
	}
	l = D
	n = 1
b:
	if e&7 != 0 {
		t = l
		u = n
		goto a
	}
	ar = e + -8
	ck = *(*int32)(unsafe.Add(a, uint32(ar)))
	bb = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if bb != 0 {
		t = l
		u = n
		goto a
	}
	Fn244(m, b+64)
	a = m.M
	t = l
	u = n
	goto a
n:
	ay = 0
	bt = m.G0
	f = bt - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	bd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bd | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bd | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1089568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn709(m, b+52, l1, b+40)
	a = m.M
	H = b + 64
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = g + b3<<2
	b4 = m.G0
	c = b4 - 16
	m.G0 = c
	if g == y {
		goto x
	}
	aN = g + 4
	aO = y - aN
	if aO != -4 {
		goto y
	}
	aP = 0
	Fn27(m, aP, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if 137438953472 <= uint64(at) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	Fn210(m, b+40, b+64, base.I32_wrap_i64(int64(uint64(at)>>5)), base.I32_wrap_i64(at)&31)
	a = m.M
	goto f
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if b2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 17179869184
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 34359738368
	aJ = 0
B:
	if O != 0 {
		Fn1868(m, D)
		a = m.M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + aJ<<3
	Fn241(m, b+16, b+36, b+64)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&7 != 0 {
		goto h
	}
	ae = e + -8
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	aM = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if aM != 0 {
		goto h
	}
	Fn244(m, b+52)
	a = m.M
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b0 == 0 {
		t = aK
		u = aL
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn1868(m, b1)
	a = m.M
	t = aK
	u = aL
	goto a
v:
	Fn252(m, b+64, e+4)
	a = m.M
	aA = 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE != aA {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = bF
	n = aA
	goto b
r:
	cm = *(*int64)(unsafe.Add(a, uint32(o)+8))
	C = base.B2i32(63 < uint64(cm))
	goto c
C:
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	cn = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	E = b + 64
	bI = m.G0
	i = bI - 16
	m.G0 = i
	P = 4
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aC = aB << 1
	if uint32(P) < uint32(aC) {
		goto D
	}
	Q = P
E:
	Fn202(m, i+P, aB, bJ, Q)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bK != 1 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bL, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == -1 {
		goto z
	}
	goto g
D:
	Q = aC
	goto E
F:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bN
	m.G0 = i + 16
	goto G
A:
	T = S << 3
	U = Fn1865(m, T)
	a = m.M
	if U == 0 {
		goto H
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	F = V
	W = V
	aE = U
I:
	be = *(*int64)(unsafe.Add(a, uint32(D+F)))
	if base.B2i32(be == 0) == 0 {
		goto J
	}
	w = 6
	x = 29
	X = Fn1864(m, w)
	a = m.M
	if X != 0 {
		goto K
	}
	Fn27(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn34(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	bf = au + 1
	if bf == 0 {
		goto L
	}
	bg = bf
M:
	*(*int64)(unsafe.Add(a, uint32(l1))) = bg
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = au * co
	B = 32
	bh = base.I64_rotl((A+1)*A, B)
	bi = A + au
	bj = base.I64_rotl(bh*bh+bi, B)
	bk = base.I64_rotl(bj*bj+A, B)
	bl = bk*bk + bi
	bm = base.I64_rotl(bl, B)
	cp = base.I64_rem_u_s(int64(uint64(bm*bm+A)>>(uint(B)%64))^bl, be)
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W != bQ {
		ab = aE
		goto i
	}
	G = b + 52
	bR = m.G0
	j = bR - 16
	m.G0 = j
	Z = 4
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = aF << 1
	if uint32(Z) < uint32(aG) {
		goto N
	}
	aa = Z
O:
	aH = 8
	Fn433(m, j+Z, aF, bS, aa, aH, aH)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bT != 1 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bU, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if O != 0 {
		Fn1868(m, D)
		a = m.M
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
		Fn1868(m, bP)
		a = m.M
	}
	l = d
	n = 1
	goto b
R:
	Y = Fn1864(m, x)
	a = m.M
	if Y != 0 {
		goto S
	}
	Fn27(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.MemoryCopy(m, X, int32(1089584), w)
	goto R
T:
	d = Fn1864(m, 36)
	a = m.M
	if d == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	goto Q
S:
	base.MemoryCopy(m, Y, int32(1089590), x)
	goto T
U:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bg = -1
	goto M
i:
	*(*int64)(unsafe.Add(a, uint32(ab+F))) = cp
	ac = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	aI = F + 8
	if T == aI {
		aJ = ac
		goto B
	}
	F = aI
	W = ac
	aE = ab
	goto I
V:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = bX
	goto i
N:
	aa = aG
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bW
	m.G0 = j + 16
	goto V
W:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = k << 3
	if 2147483640 < uint32(p) {
		as = 0
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p != 0 {
		goto X
	}
	q = 8
	a1 = 0
Y:
	if k == 0 {
		goto j
	}
	a2 = k & 3
	if uint32(k) < 4 {
		ao = 0
		goto Z
	}
	r = ak
	s = q
	a3 = 0
aa:
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(s))) = cr
	a4 = 8
	a5 = 4
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(r+a5))))
	*(*int64)(unsafe.Add(a, uint32(s+a4))) = cs
	a6 = 16
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(r+a4))))
	*(*int64)(unsafe.Add(a, uint32(s+a6))) = ct
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(r+12))))
	*(*int64)(unsafe.Add(a, uint32(s+24))) = cu
	an = a3 + a5
	if k&-4 != an {
		r = r + a6
		s = s + 32
		a3 = an
		goto aa
	}
	if a2 == 0 {
		goto j
	}
	ao = an
Z:
	ap = q + ao<<3
	aq = ak + ao<<2
	a7 = a2
ab:
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	*(*int64)(unsafe.Add(a, uint32(ap))) = cv
	a8 = a7 + -1
	if a8 != 0 {
		ap = ap + 8
		aq = aq + 4
		a7 = a8
		goto ab
	}
j:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ce != 0 {
		Fn1868(m, ak)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + k<<3
	Fn241(m, b+8, b+36, b+64)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
		Fn1868(m, cg)
		a = m.M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ch != 0 {
		Fn1868(m, g)
		a = m.M
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ci == 0 {
		l = a9
		n = ba
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1868(m, cj)
	a = m.M
	l = a9
	n = ba
	goto b
k:
	m.G0 = c + 16
	goto W
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	if aN == y {
		goto ac
	}
	ag = y - g + -8
	ah = 1
	K = 4
	L = af
	aW = J
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+K)))
	if ah != L {
		aX = L
		aj = aW
		goto ae
	}
	ai = 4
	Fn311(m, c+ai, L, int32(uint32(ag)>>2)+1, ai, ai)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = b8
	aj = b7
ae:
	*(*int32)(unsafe.Add(a, uint32(aj+K))) = b6
	aY = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = K + 4
	if g+aZ != y {
		ag = ag + -4
		ah = aY
		K = aZ
		L = aX
		aW = aj
		goto ad
	}
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b9
	cq = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = cq
	goto k
x:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 17179869184
	goto k
y:
	aQ = int32(uint32(aO) >> 2)
	aR = 3
	if uint32(aR) < uint32(aQ) {
		goto af
	}
	aS = aR
ag:
	aT = aS + 1
	I = aT << 2
	if 2147483644 < uint32(I) {
		aV = 0
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if I != 0 {
		goto ah
	}
	af = 0
	J = 4
	goto l
m:
	Fn27(m, aV, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aS = aQ
	goto ag
ah:
	aU = Fn1864(m, I)
	a = m.M
	if aU != 0 {
		af = aT
		J = aU
		goto l
	}
	aV = 4
	goto m
X:
	al = 8
	ca = m.G0
	z = ca - 16
	m.G0 = z
	if uint32(al) <= uint32(p) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	cb = Fn1872(m, z+12, al, p)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if cb != 0 {
		goto aj
	}
	a0 = cc
ak:
	am = a0
al:
	m.G0 = z + 16
	if am == 0 {
		as = al
		goto d
	}
	q = am
	a1 = k
	goto Y
ai:
	cd = Fn1864(m, p)
	a = m.M
	am = cd
	goto al
aj:
	a0 = 0
	goto ak
p:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a2, b, ai, G, a3, aj, a4, a5, ak, p, a6, a7, a8, h, a9, ba int32
	var P, bb, al, Q, bc, i, z, R, bd, am, be, bf, d, bg, bh, bi int32
	var bj, A, an, q, bk, ao, e, bl, S, bm, ap, bn, bo, bp, bq, br int32
	var bs, aq, bt, ar, as, bu, at, bv, bw, s, bx, T, by, au, av, aw int32
	var U, bz, f, ax, ay, r, B, az, H, I, aA, aB, V, aC, C, J int32
	var K, aD, aE, W, t, aF, aG, aH, aI, aJ, aK, bA, bB, bC, D, aL int32
	var j, X, aM, L, aN, Y, c, Z, aa, ab, bD, aO, bE, u, g, bF int32
	var aP, aQ, aR, bG, bH, bI, ac, bJ, bK, v, bL, ad, bM, bN, aS, bO int32
	var ae, bP, aT, aU, bQ, k, bR, l, bS, aV, bT, n, bU, N, bV, o int32
	var bW, E, O, af, ag, bX, aW, w, x int32
	var aX, bY, ah, F, aY, y, bZ, b0, b1, aZ, a0, a1 int64
	a2 = m.G0
	b = a2 - 64
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	m.T0[a5].(func(*base.Module, int32, int32, int32))(m, b+24, a3+(a4+-1)&-8+8, l1)
	a = m.M
	ak = 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6&ak != 0 {
		w = ak
		x = p
		goto a
	}
	switch p & 7 {
	default:
	case 1:
		goto o
	case 2, 3, 4:
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	switch a7 {
	default:
	case 1:
		goto p
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	}
	bY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ah = bY
q:
	P = p + -8
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	al = bb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if al != 0 {
		F = ah
		goto e
	}
	Fn244(m, b+36)
	a = m.M
	F = ah
e:
	if ai == 1 {
		goto r
	}
	if 1 <= F {
		goto s
	}
	w = 0
	x = 10
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 64
	return
b:
	af = 1
	if O&7 != 0 {
		w = af
		x = E
		goto a
	}
	ag = O + -8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	aW = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW
	if aW != 0 {
		w = af
		x = E
		goto a
	}
	Fn244(m, b+36)
	a = m.M
	w = af
	x = E
	goto a
t:
	bV = m.G0
	o = bV - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1095548
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bU = m.G0
	N = bU - 16
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(N+15)
	Fn92(m, 1050220, N, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aV = 0
	bT = m.G0
	n = bT - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aV
	a1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = a1 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = a1 | base.I64_extend_i32_u(n+12)
	Fn92(m, 1048832, n+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bR = m.G0
	l = bR - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1094992
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = 0
	bQ = m.G0
	k = bQ - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aU
	a0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a0 | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a0 | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1089732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	F = base.I64_extend_i32_s(p >> 3)
	goto e
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ba != 0 {
		goto x
	}
	aX = int64(-9223372036854775807 - 1)
y:
	ah = aX
	goto q
d:
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1095456
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aX = 9223372036854775807
	goto y
s:
	z = 10
	y = 0
	R = 1
z:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	am = *(*int32)(unsafe.Add(a, uint32(G)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.T0[bf].(func(*base.Module, int32, int32, int32))(m, b+16, bd+(be+-1)&-8+8, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg&1 == 0 {
		goto A
	}
	E = d
	O = z
	goto b
r:
	Q = 1
	bc = m.G0
	i = bc - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	aY = base.I64_extend_i32_u(Q) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aY | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aY | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1089748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	w = 0
	x = s
	goto a
A:
	if d&7 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 8 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint64(y) < 268435456 {
		goto C
	}
	A = Fn1865(m, 56)
	a = m.M
	if A == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 4294967297
	an = A + 8
D:
	if bi == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bk != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = -1
	ao = q + 16
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bl != 0 {
		goto E
	}
	if e&7 != 0 {
		goto c
	}
	S = e + -8
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	ap = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if ap != 0 {
		goto c
	}
	Fn244(m, b+36)
	a = m.M
c:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + ar
	as = 8
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, b+as, bu+(bv+-1)&-8+as, l1)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx&ar == aq {
		goto F
	}
	Z = s
	aa = z
G:
	ab = d + -8
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	aO = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	if aO != 0 {
		E = Z
		O = aa
		goto b
	}
	Fn244(m, b+36)
	a = m.M
	E = Z
	O = aa
	goto b
C:
	an = R
	goto D
E:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Fn1868(m, bo)
		a = m.M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bp != 0 {
		bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
		Fn1868(m, bq)
		a = m.M
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if br != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
		Fn1868(m, bs)
		a = m.M
	}
	Fn1868(m, e)
	a = m.M
	goto c
H:
	if F+-1 <= y {
		goto g
	}
	bE = m.G0
	u = bE - 16
	m.G0 = u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	aP = g + 16
	Fn733(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	if 2147483647 <= uint32(aR) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aQ + 2
	bG = Fn741(m, aP)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bH + -1
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(u))) = b0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ac != bJ {
		v = g
		goto K
	}
	Fn776(m, l1+20)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = bK
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ac + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = bL + ac<<4
	b1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = b1
	bM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bN == 0 {
		goto L
	}
	Fn126(m, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if z&7 != 0 {
		goto h
	}
	T = z + -8
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	au = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	if au != 0 {
		goto h
	}
	Fn244(m, b+36)
	a = m.M
h:
	if s&7 != 2 {
		goto t
	}
	if 7 < uint32(s) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y + 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+48)
	av = b + 36
	aw = 1060194
	U = b + 56
	bz = m.G0
	f = bz - 16
	m.G0 = f
	if U&1 == 0 {
		goto M
	}
	t = int32(uint32(U) >> 1)
i:
	if t != 0 {
		goto N
	}
O:
	aI = 0
	aJ = 1
P:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	bA = Fn91(m, f, 1063220, aw, U)
	a = m.M
	if bA == aK {
		goto Q
	}
	Fn131(m, 1063260, 86, f+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	D = 6
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn1864(m, D)
	a = m.M
	if X != 0 {
		goto S
	}
	Fn27(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn27(m, aH, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aF = Fn1864(m, t)
	a = m.M
	if aF != 0 {
		aI = t
		aJ = aF
		goto P
	}
	aG = t
	aH = 1
	goto j
M:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if ax == 0 {
		goto O
	}
	ay = 0
	r = ax
	B = ay
	az = aw
	H = ay
T:
	I = az + 1
	if -1 < base.I32_extend8_s(r) {
		goto U
	}
	if r&255 != 128 {
		goto V
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	C = B + aA
	J = I + aA + 2
	K = H
k:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aD != 0 {
		r = aD
		B = C
		az = J
		H = K
		goto T
	}
	if K&base.B2i32(uint32(C) < 16) != 0 {
		t = 0
		goto i
	}
	aE = 0
	W = C << 1
	if W < aE {
		aG = W
		aH = aE
		goto j
	}
	t = W
	goto i
U:
	aC = r & 255
	C = B + aC
	J = I + aC
	K = H
	goto k
V:
	aB = base.I32_rotr(r&3, int32(8))
	V = 2
	C = B
	J = I + int32(uint32(aB<<5&1073741824|aB<<7)>>29) + int32(uint32(r)>>1)&V + int32(uint32(r)>>(uint(V)%32))&V
	K = base.B2i32(B == 0) | H
	goto k
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bB
	bZ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(av))) = bZ
	m.G0 = f + 16
	goto R
W:
	if bC != 0 {
		Fn1868(m, aL)
		a = m.M
	}
	Z = c
	aa = s
	goto G
X:
	aM = 0
	if j < aM {
		aN = aM
		goto l
	}
	if j != 0 {
		goto Y
	}
	Y = 1
m:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	goto W
S:
	base.MemoryCopy(m, X, int32(1088594), D)
	goto X
aa:
	if j == 0 {
		Y = L
		goto m
	}
	base.MemoryCopy(m, L, aL, j)
	Y = L
	goto m
l:
	Fn27(m, aN, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	L = Fn1864(m, j)
	a = m.M
	if L != 0 {
		goto aa
	}
	aN = 1
	goto l
Z:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = d + -8
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	aT = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if aT != 0 {
		goto ab
	}
	Fn244(m, b+36)
	a = m.M
ab:
	aZ = y + 1
	if F != aZ {
		z = s
		y = aZ
		R = R + 8
		goto z
	}
	goto B
L:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = -1
	aS = 16
	Fn696(m, v+aS)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bO + 1
	m.G0 = u + aS
	goto g
I:
	Fn126(m, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn128(m, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, c6, b, aT, aU, c7, s, c8, H, E, c9, da, t, db, dc, dd int32
	var aV, aW, aX, aY, aZ, a0, F, de, df, u, dg, dh, di, a1, a2, I int32
	var ao, dj, v, i, j, G, k, w, Y, ap, dk, aq, dl, dm, c, Z int32
	var dn, l, J, a3, a4, a5, a6, ar, z, a7, a8, a9, ba, bb, bc, bd int32
	var aa, be, bf, do, dp, bg, dq, dr, ds, dt, du, dv, d, ab, dw, n int32
	var K, bh, bi, bj, bk, as, A, bl, bm, bn, bo, bp, bq, br, ac, bs int32
	var bt, dx, dy, bu, dz, dA, dB, dC, dD, dE, at, ad, g, au, o, dF int32
	var av, aw, dG, bv, bw, bx, x, by, bz, bA, L, N, O, bB, dH, bC int32
	var ae, bD, e, dI, p, P, bE, bF, bG, bH, ax, B, bI, bJ, bK, bL int32
	var bM, bN, bO, af, bP, bQ, dJ, dK, bR, dL, dM, dN, dO, dP, dQ, ag int32
	var bS, f, dR, q, Q, bT, bU, bV, bW, ay, C, bX, bY, bZ, b0, b1 int32
	var b2, b3, ah, b4, b5, dS, dT, b6, dU, dV, dW, dX, dY, dZ, az, ai int32
	var h, aA, r, d0, aB, aC, d1, b7, b8, b9, y, ca, cb, cc, R, S int32
	var T, cd, ce, d2, d3, aD, d4, d5, aE, aF, cf, cg, aG, d6, ch, ci int32
	var cj, D, ck, aH, cl, cm, aI, cn, co, cp, cq, cr, cs, ct, aJ, cu int64
	var d7, aj, cv, d8, U, cw, d9, cx, ea, ak, cy, eb, cz, ec, cA, aK int64
	var cB, cC, ed, cD, cE, aL, ee, ef, V, cF, eg, cG, eh, al, cH, ei int64
	var cI, ej, cJ, aM, cK, cL, ek, cM, cN, aN, el, em, W, cO, en, cP int64
	var eo, am, cQ, ep, cR, eq, cS, aO, cT, cU, er, cV, cW, aP, es, et int64
	var eu, X, cX, ev, cY, ew, an, cZ, ex, c0, ey, c1, aQ, c2, c3, ez int64
	var c4, c5, aR, eA, eB, eC, eD int64
	_ = dl
	aS = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aT {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(H)))
	switch E & 7 {
	default:
	case 1:
		goto B
	case 2, 3, 4:
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	switch c9 {
	default:
	case 1:
		aX = 0
		aY = aS
		aZ = aS
		goto C
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aV = dc
	aW = dd
D:
	aX = 1
	aY = aV
	aZ = aW
C:
	a0 = H + 4
	F = *(*int32)(unsafe.Add(a, uint32(a0)))
	switch F & 7 {
	default:
	case 1:
		goto E
	case 2, 3, 4:
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	switch de {
	default:
	case 1:
		goto g
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	di = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a1 = di
	a2 = dh
F:
	if aX == 0 {
		goto g
	}
	D = 32
	ck = base.I64_extend_i32_u(aY) << (uint(D) % 64)
	aH = ck | base.I64_extend_i32_u(aZ)
	cl = 63
	cm = base.I64_extend_i32_u(a2) << (uint(D) % 64)
	aI = cm | base.I64_extend_i32_u(a1)
	cn = 4294967295
	co = aI & cn
	cp = aH & cn
	cq = co * cp
	cr = int64(uint64(aI) >> (uint(D) % 64))
	cs = cr * cp
	ct = int64(uint64(aH) >> (uint(D) % 64))
	aJ = cs + co*ct
	cu = cq + aJ<<(uint(D)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr*ct + (base.I64_extend_i32_u(base.B2i32(uint64(aJ) < uint64(cs)))<<(uint(D)%64) | int64(uint64(aJ)>>(uint(D)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(cu) < uint64(cq))) + (cm>>(uint(cl)%64)*aH + aI*(ck>>(uint(cl)%64)))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	if d7 != aj>>63 {
		goto g
	}
	if uint64(aj+268435456) < 536870912 {
		goto G
	}
	I = Fn1865(m, 56)
	a = m.M
	if I == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	aE = I + 8
j:
	aF = H
	cf = aT
I:
	cg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cg&7 != 0 {
		goto k
	}
	aG = cg + -8
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	ch = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if ch != 0 {
		goto k
	}
	Fn244(m, b+48)
	a = m.M
k:
	ci = cf + -1
	if ci != 0 {
		aF = aF + 4
		cf = ci
		goto I
	}
	if c8 != 0 {
		Fn1868(m, H)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 80
	return
g:
	Fn812(m, b+32, H)
	a = m.M
	Fn812(m, b+48, a0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ap == 1 {
		goto l
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	switch dk {
	default:
	case 1:
		goto l
	case 2:
		goto J
	}
	if ap != 0 {
		goto m
	}
	aq = 2
n:
	if k == 0 {
		goto K
	}
	if i != 0 {
		goto L
	}
K:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	d8 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
M:
	if G != 0 {
		Fn1868(m, j)
		a = m.M
	}
N:
	if Y == 0 {
		goto o
	}
	bB = w
O:
	Fn1868(m, bB)
	a = m.M
o:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dH != 0 {
		goto P
	}
	bC = 1
Q:
	aD = bC
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aD)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d4
	d5 = Fn768(m, b+16)
	a = m.M
	aE = d5
	goto j
A:
	ao = 1
	dj = m.G0
	v = dj - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ao
	cv = base.I64_extend_i32_u(ao) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cv | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cv | base.I64_extend_i32_u(v+12)
	Fn92(m, 1048832, v+16, 1091104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aU = 0
	c7 = m.G0
	s = c7 - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aU
	cj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cj | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cj | base.I64_extend_i32_u(s+12)
	Fn92(m, 1048832, s+16, 1091088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	da = m.G0
	t = da - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1095456
	db = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn1631(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aV = E >> 31
	aW = E >> 3
	goto D
i:
	df = m.G0
	u = df - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1095456
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn1631(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a1 = F >> 3
	a2 = F >> 31
	goto F
H:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aE = base.I32_wrap_i64(aj)<<3 | 1
	goto j
l:
	if k == 0 {
		goto R
	}
	if i != 0 {
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
T:
	if G != 0 {
		Fn1868(m, j)
		a = m.M
	}
U:
	if Y == 0 {
		goto q
	}
	cd = w
V:
	Fn1868(m, cd)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ce = 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(d2) < 4 {
		aD = ce
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1868(m, d3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	aD = ce
	goto p
m:
	aq = 0
	goto n
J:
	if ap == 0 {
		goto m
	}
	aq = 2
	goto n
L:
	if i == 1 {
		goto W
	}
	if k != 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	c = b + 64
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	dn = m.G0
	l = dn - 16
	m.G0 = l
	switch Z {
	case 0:
		goto Y
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(Z) == 1 {
		goto Z
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto a
	}
	a3 = (J + -1) & 1073741823
	a4 = a3 + 1
	a5 = 3
	a6 = a4 & a5
	U = base.I64_extend_i32_u(Z)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a3) < uint32(a5) {
		bd = ar
		cB = 0
		goto aa
	}
	z = ar
	a7 = a4 & 2147483644
	cw = 0
ab:
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cx = d9*U + cw
	*(*uint32)(unsafe.Add(a, uint32(z))) = uint32(cx)
	a8 = z + 4
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(a8))))
	ak = 32
	cy = ea*U + int64(uint64(cx)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(a8))) = uint32(cy)
	a9 = z + 8
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(a9))))
	cz = eb*U + int64(uint64(cy)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(a9))) = uint32(cz)
	ba = z + 12
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(ba))))
	cA = ec*U + int64(uint64(cz)>>(uint(ak)%64))
	*(*uint32)(unsafe.Add(a, uint32(ba))) = uint32(cA)
	aK = int64(uint64(cA) >> (uint(ak) % 64))
	bb = z + 16
	bc = a7 + -4
	if bc != 0 {
		z = bb
		a7 = bc
		cw = aK
		goto ab
	}
	if a6 == 0 {
		aL = aK
		goto ac
	}
	bd = bb
	cB = aK
aa:
	aa = bd
	be = a6
	cC = cB
ad:
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	cD = ed*U + cC
	*(*uint32)(unsafe.Add(a, uint32(aa))) = uint32(cD)
	cE = int64(uint64(cD) >> 32)
	bf = be + -1
	if bf != 0 {
		aa = aa + 4
		be = bf
		cC = cE
		goto ad
	}
	aL = cE
ac:
	if aL == 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != do {
		bg = ar
		goto ae
	}
	Fn204(m, c)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = dp
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(bg+J<<2))) = base.I32_wrap_i64(aL)
a:
	m.G0 = l + 16
	goto N
X:
	at = b + 64
	ad = i + k
	g = ad + 1
	au = g << 2
	if uint32(ad) <= 536870910 {
		goto af
	}
	Fn27(m, 0, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	d = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = m.G0
	n = dw - 16
	m.G0 = n
	switch ab {
	case 0:
		goto ag
	case 1:
		goto b
	default:
	}
	if base.I32_popcnt(ab) == 1 {
		goto ah
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == 0 {
		goto b
	}
	bh = (K + -1) & 1073741823
	bi = bh + 1
	bj = 3
	bk = bi & bj
	V = base.I64_extend_i32_u(ab)
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bh) < uint32(bj) {
		br = as
		cK = 0
		goto ai
	}
	A = as
	bl = bi & 2147483644
	cF = 0
aj:
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	cG = eg*V + cF
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(cG)
	bm = A + 4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(bm))))
	al = 32
	cH = eh*V + int64(uint64(cG)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(bm))) = uint32(cH)
	bn = A + 8
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(bn))))
	cI = ei*V + int64(uint64(cH)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(bn))) = uint32(cI)
	bo = A + 12
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(bo))))
	cJ = ej*V + int64(uint64(cI)>>(uint(al)%64))
	*(*uint32)(unsafe.Add(a, uint32(bo))) = uint32(cJ)
	aM = int64(uint64(cJ) >> (uint(al) % 64))
	bp = A + 16
	bq = bl + -4
	if bq != 0 {
		A = bp
		bl = bq
		cF = aM
		goto aj
	}
	if bk == 0 {
		aN = aM
		goto ak
	}
	br = bp
	cK = aM
ai:
	ac = br
	bs = bk
	cL = cK
al:
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	cM = ek*V + cL
	*(*uint32)(unsafe.Add(a, uint32(ac))) = uint32(cM)
	cN = int64(uint64(cM) >> 32)
	bt = bs + -1
	if bt != 0 {
		ac = ac + 4
		bs = bt
		cL = cN
		goto al
	}
	aN = cN
ak:
	if aN == 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != dx {
		bu = as
		goto am
	}
	Fn204(m, d)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = dy
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(bu+K<<2))) = base.I32_wrap_i64(aN)
b:
	m.G0 = n + 16
	if G == 0 {
		goto o
	}
	bB = j
	goto O
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
Z:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq == -1 {
		goto an
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dr != 0 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ds
	ee = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ee
s:
	dv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dv
	ef = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ef
	goto a
r:
	Fn210(m, l, c, 0, base.I32_ctz(Z))
	a = m.M
	goto s
an:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if du != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869184
	goto s
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if dz == -1 {
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dA != 0 {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dB
	el = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = el
u:
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dE
	em = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d))) = em
	goto b
t:
	Fn210(m, n, d, 0, base.I32_ctz(ab))
	a = m.M
	goto u
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if dD != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 17179869184
	goto u
af:
	o = Fn1869(m, au, 1)
	a = m.M
	if o != 0 {
		goto ap
	}
	Fn27(m, 4, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn212(m, o, g, w, k, j, i)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(o+g<<2+-4)))
	if dF == 0 {
		goto aq
	}
	L = g
	N = g
	O = o
e:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(at))) = N
	goto M
ar:
	Fn27(m, 4, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	av = ad << 2
	aw = ad
at:
	dG = *(*int32)(unsafe.Add(a, uint32(o+av)))
	if dG != 0 {
		goto au
	}
	bv = -4
	bw = av + bv
	if bw != bv {
		av = bw
		aw = aw + -1
		goto at
	}
	x = 0
av:
	if uint32(int32(uint32(g)>>2)) <= uint32(x) {
		L = x
		N = g
		O = o
		goto e
	}
	if uint32(g) < uint32(x) {
		goto as
	}
	if x != 0 {
		goto aw
	}
	Fn1867(m, o)
	a = m.M
	by = 0
	L = by
	N = by
	O = 4
	goto e
au:
	bx = aw + 1
	if uint32(bx) <= uint32(g) {
		x = bx
		goto av
	}
	L = g
	N = g
	O = o
	goto e
aw:
	bz = x << 2
	bA = Fn1870(m, o, bz)
	a = m.M
	if bA == 0 {
		goto ar
	}
	L = x
	N = x
	O = bA
	goto e
P:
	bC = aq
	goto Q
S:
	if i == 1 {
		goto ax
	}
	if k != 1 {
		goto ay
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	bD = 16
	e = b + bD
	dI = m.G0
	p = dI - bD
	m.G0 = p
	switch ae {
	case 0:
		goto az
	case 1:
		goto c
	default:
	}
	if base.I32_popcnt(ae) == 1 {
		goto aA
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto c
	}
	bE = (P + -1) & 1073741823
	bF = bE + 1
	bG = 3
	bH = bF & bG
	W = base.I64_extend_i32_u(ae)
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(bE) < uint32(bG) {
		bO = ax
		cT = 0
		goto aB
	}
	B = ax
	bI = bF & 2147483644
	cO = 0
aC:
	en = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	cP = en*W + cO
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(cP)
	bJ = B + 4
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(bJ))))
	am = 32
	cQ = eo*W + int64(uint64(cP)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(bJ))) = uint32(cQ)
	bK = B + 8
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	cR = ep*W + int64(uint64(cQ)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(bK))) = uint32(cR)
	bL = B + 12
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(bL))))
	cS = eq*W + int64(uint64(cR)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(bL))) = uint32(cS)
	aO = int64(uint64(cS) >> (uint(am) % 64))
	bM = B + 16
	bN = bI + -4
	if bN != 0 {
		B = bM
		bI = bN
		cO = aO
		goto aC
	}
	if bH == 0 {
		aP = aO
		goto aD
	}
	bO = bM
	cT = aO
aB:
	af = bO
	bP = bH
	cU = cT
aE:
	er = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	cV = er*W + cU
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(cV)
	cW = int64(uint64(cV) >> 32)
	bQ = bP + -1
	if bQ != 0 {
		af = af + 4
		bP = bQ
		cU = cW
		goto aE
	}
	aP = cW
aD:
	if aP == 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != dJ {
		bR = ax
		goto aF
	}
	Fn204(m, e)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = dK
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
	*(*int32)(unsafe.Add(a, uint32(bR+P<<2))) = base.I32_wrap_i64(aP)
c:
	m.G0 = p + 16
	eu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	goto U
ay:
	az = b + 64
	ai = i + k
	h = ai + 1
	aA = h << 2
	if uint32(ai) <= 536870910 {
		goto aG
	}
	Fn27(m, 0, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	bS = 16
	f = b + bS
	dR = m.G0
	q = dR - bS
	m.G0 = q
	switch ag {
	case 0:
		goto aH
	case 1:
		goto d
	default:
	}
	if base.I32_popcnt(ag) == 1 {
		goto aI
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Q == 0 {
		goto d
	}
	bT = (Q + -1) & 1073741823
	bU = bT + 1
	bV = 3
	bW = bU & bV
	X = base.I64_extend_i32_u(ag)
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(bT) < uint32(bV) {
		b3 = ay
		c2 = 0
		goto aJ
	}
	C = ay
	bX = bU & 2147483644
	cX = 0
aK:
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	cY = ev*X + cX
	*(*uint32)(unsafe.Add(a, uint32(C))) = uint32(cY)
	bY = C + 4
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(bY))))
	an = 32
	cZ = ew*X + int64(uint64(cY)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(bY))) = uint32(cZ)
	bZ = C + 8
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(bZ))))
	c0 = ex*X + int64(uint64(cZ)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(bZ))) = uint32(c0)
	b0 = C + 12
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(b0))))
	c1 = ey*X + int64(uint64(c0)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(b0))) = uint32(c1)
	aQ = int64(uint64(c1) >> (uint(an) % 64))
	b1 = C + 16
	b2 = bX + -4
	if b2 != 0 {
		C = b1
		bX = b2
		cX = aQ
		goto aK
	}
	if bW == 0 {
		aR = aQ
		goto aL
	}
	b3 = b1
	c2 = aQ
aJ:
	ah = b3
	b4 = bW
	c3 = c2
aM:
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	c4 = ez*X + c3
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(c4)
	c5 = int64(uint64(c4) >> 32)
	b5 = b4 + -1
	if b5 != 0 {
		ah = ah + 4
		b4 = b5
		c3 = c5
		goto aM
	}
	aR = c5
aL:
	if aR == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != dS {
		b6 = ay
		goto aN
	}
	Fn204(m, f)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = dT
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b6+Q<<2))) = base.I32_wrap_i64(aR)
d:
	m.G0 = q + 16
	eC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eC
	if G == 0 {
		goto q
	}
	cd = j
	goto V
az:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto c
aA:
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if dL == -1 {
		goto aO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 0 {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dN
	es = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = es
w:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dQ
	et = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e))) = et
	goto c
v:
	Fn210(m, p, e, 0, base.I32_ctz(ae))
	a = m.M
	goto w
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if dP != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869184
	goto w
aH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto d
aI:
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if dU == -1 {
		goto aP
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dV != 0 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dW
	eA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eA
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dZ
	eB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f))) = eB
	goto d
x:
	Fn210(m, q, f, 0, base.I32_ctz(ag))
	a = m.M
	goto y
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	if dY != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 17179869184
	goto y
aG:
	r = Fn1869(m, aA, 1)
	a = m.M
	if r != 0 {
		goto aQ
	}
	Fn27(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn212(m, r, h, w, k, j, i)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(r+h<<2+-4)))
	if d0 == 0 {
		goto aR
	}
	R = h
	S = h
	T = r
f:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(az))) = S
	goto T
aS:
	Fn27(m, 4, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn92(m, 1076713, 73, 1076752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aB = ai << 2
	aC = ai
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(r+aB)))
	if d1 != 0 {
		goto aV
	}
	b7 = -4
	b8 = aB + b7
	if b8 != b7 {
		aB = b8
		aC = aC + -1
		goto aU
	}
	y = 0
aW:
	if uint32(int32(uint32(h)>>2)) <= uint32(y) {
		R = y
		S = h
		T = r
		goto f
	}
	if uint32(h) < uint32(y) {
		goto aT
	}
	if y != 0 {
		goto aX
	}
	Fn1867(m, r)
	a = m.M
	ca = 0
	R = ca
	S = ca
	T = 4
	goto f
aV:
	b9 = aC + 1
	if uint32(b9) <= uint32(h) {
		y = b9
		goto aW
	}
	R = h
	S = h
	T = r
	goto f
aX:
	cb = y << 2
	cc = Fn1870(m, r, cb)
	a = m.M
	if cc == 0 {
		goto aS
	}
	R = y
	S = y
	T = cc
	goto f
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b5, b, H, b6, v, c, I, b7, y, b8, b9, k, ca, cb, z, cc int32
	var cd, l, ce, cf, A, d, B, cg, aK, ch, ci, cj, ab, C, i, e int32
	var ck, n, aL, w, aM, J, K, ac, aN, cl, aO, ad, aP, cm, aQ, aR int32
	var aS, ae, aT, aU, L, aV, cn, aW, aX, co, cp, cq, cr, cs, af, ct int32
	var ag, ah, cu, aY, cv, cw, ai, cx, aZ, aj, cy, a0, ak, cz, a1, al int32
	var cA, a2, N, O, P, Q, R, S, T, a3, cB, cC, am, cD, cE, cF int32
	var an, ao, a4, a5, a6, cG, cH, cI, ap, aq, ar, f, cJ, cK, h, a7 int32
	var cL, a8, a9, cM, ba, bb, cN, bc, bd, cO, be, bf, cP, bg, bh, as int32
	var bi, bj, at, cQ, bk, bl, bm, cR, bn, bo, cS, U, t, bp, au, av int32
	var bq, br, aw, cT, bs, bt, cU, bu, cV, o, cW, bv, cX, p, ax, cY int32
	var q, bw, cZ, r, c0, bx, c1, c2, c3, ay, by, bz, bA, bB, az, c4 int32
	var j, bC, bD, u, D, bE, V, W, bF, bG, aA, bH, E, X, Y, bI int32
	var bJ, aB, x, bK, bL, bM, bN, bO, bP, c5, c6, c7, bQ, F, bR, s int32
	var aC, bS, Z, bT, aD, g, aE, aF, aG, bU, bV, aH, c8, bW, bX int32
	var c9, bY, G, da, bZ, aI, aJ, db, aa, dc, dd, de, b0, b1, b2, b3 int64
	var b4, df int64
	b5 = m.G0
	b = b5 - 144
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c&7 != 0 {
		goto e
	}
	I = b + 116
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if int32(1)<<(uint(b7)%32)&144 == 0 {
		goto e
	}
	if H == 1 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(v)+4))
	switch y & 7 {
	default:
	case 1:
		goto z
	case 2, 3, 4:
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	switch b8 {
	default:
	case 1:
		goto A
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	G = c9
g:
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	if uint32(H) <= 2 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	switch z & 7 {
	default:
	case 1:
		goto C
	case 2, 3, 4:
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	switch cc {
	default:
	case 1:
		goto D
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto h
	}
	da = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aI = da
i:
	A = base.I32_wrap_i64(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	d = c + 8
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= -1 {
		goto c
	}
	switch B {
	default:
	case 1:
		goto E
	case 2:
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = cg
j:
	if uint32(ab) < uint32(A) {
		goto c
	}
	C = base.I32_wrap_i64(G)
	if uint32(A) < uint32(C) {
		goto c
	}
	i = b + 16
	e = 0
	aJ = 0
	ck = m.G0
	n = ck - 32
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aL {
	default:
	case 1:
		goto G
	case 2:
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		goto I
	}
	N = w
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	aa = aJ
d:
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	a3 = 0
	if uint32(C) < uint32(A) {
		goto J
	}
	ap = a3
	aq = B
	ar = 0
k:
	f = Fn1865(m, 56)
	a = m.M
	if f == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	dc = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = de
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cK {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	h = b + 16 | 4
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	cL = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	if a8 != 0 {
		goto N
	}
	Fn245(m, h)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto O
	}
	Fn245(m, h+4)
	a = m.M
O:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if bc != 0 {
		goto P
	}
	Fn338(m, h+8)
	a = m.M
P:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto Q
	}
	Fn245(m, h+12)
	a = m.M
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bg != 0 {
		goto b
	}
	Fn245(m, h+16)
	a = m.M
b:
	aE = f + 8
	aF = 0
l:
	aG = v
	bU = H
R:
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bV&7 != 0 {
		goto m
	}
	aH = bV + -8
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	bW = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	if bW != 0 {
		goto m
	}
	Fn244(m, b+64)
	a = m.M
m:
	bX = bU + -1
	if bX != 0 {
		aG = aG + 4
		bU = bX
		goto R
	}
	if b6 != 0 {
		Fn1868(m, v)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 144
	return
c:
	switch B {
	default:
	case 1:
		goto S
	case 2:
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = c0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	by = 1
	b3 = 32
	b4 = base.I64_extend_i32_u(by) << (uint(b3) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4 | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4 | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(81))<<(uint(b3)%64) | base.I64_extend_i32_u(b)
	bz = 16
	bA = b + bz
	bB = 1049293
	az = b + 64
	c4 = m.G0
	j = c4 - bz
	m.G0 = j
	if az&by == 0 {
		goto U
	}
	x = int32(uint32(az) >> 1)
o:
	if x != 0 {
		goto V
	}
W:
	bN = 0
	bO = 1
X:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	c5 = Fn91(m, j, 1063220, bB, az)
	a = m.M
	if c5 == bP {
		goto Y
	}
	Fn131(m, 1063260, 86, j+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bw = 2
	cZ = m.G0
	r = cZ - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bw
	b2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b2 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b2 | base.I64_extend_i32_u(r+12)
	Fn92(m, 1048832, r+16, 1091692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ax = 1
	cY = m.G0
	q = cY - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ax
	b1 = base.I64_extend_i32_u(ax) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = b1 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = b1 | base.I64_extend_i32_u(q+12)
	Fn92(m, 1048832, q+16, 1091676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bv = 0
	cX = m.G0
	p = cX - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bv
	b0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = b0 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = b0 | base.I64_extend_i32_u(p+12)
	Fn92(m, 1048832, p+16, 1091660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+16)
	cV = m.G0
	o = cV - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1048681
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if cb != 0 {
		goto Z
	}
	bY = int64(-9223372036854775807 - 1)
aa:
	G = bY
	goto g
f:
	b9 = m.G0
	k = b9 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1095456
	ca = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	G = base.I64_extend_i32_s(y >> 3)
	goto g
Z:
	bY = 9223372036854775807
	goto aa
D:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if cf != 0 {
		goto ab
	}
	bZ = int64(-9223372036854775807 - 1)
ac:
	aI = bZ
	goto i
h:
	cd = m.G0
	l = cd - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1095456
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aI = base.I64_extend_i32_u(z >> 3)
	goto i
ab:
	bZ = 9223372036854775807
	goto ac
F:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = cj
	goto j
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aK)+268))
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+264))
	ab = ch - ci
	goto j
a:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = cu + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	if aY == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	aZ = cx + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	a0 = cy + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0
	if a0 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	a1 = cz + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	if a1 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	if a2 == 0 {
		goto a
	}
	N = ai
	O = al
	P = ah
	Q = cv
	R = aj
	S = ak
	T = cw
	aa = aJ
	goto d
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = ct + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag == 0 {
		goto a
	}
	N = e
	O = e
	P = af
	Q = e
	R = ag
	S = e
	T = e
	aa = aJ
	goto d
I:
	if w == 1 {
		aT = 0
		goto ad
	}
	aM = 0
	J = c + 24
	K = n + 8
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if ac&7 != 0 {
		goto af
	}
	aN = ac + -8
	cl = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cl + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO == 0 {
		goto a
	}
af:
	*(*int32)(unsafe.Add(a, uint32(K+-4))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if ad&7 != 0 {
		goto ag
	}
	aP = ad + -8
	cm = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cm + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ == 0 {
		goto a
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad
	aR = 8
	aS = J + aR
	ae = aM + 2
	if w&-2 != ae {
		aM = ae
		J = aS
		K = K + aR
		goto ae
	}
	if w&1 == 0 {
		aX = aS
		goto ah
	}
	aT = ae
ad:
	aU = aT << 2
	L = *(*int32)(unsafe.Add(a, uint32(c+20+aU)))
	if L&7 != 0 {
		goto ai
	}
	aV = L + -8
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cn + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW == 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(n|4+aU))) = L
	aX = L
ah:
	db = *(*int64)(unsafe.Add(a, uint32(n)+24))
	co = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = w
	O = cq
	P = aX
	Q = co
	R = cs
	S = cr
	T = cp
	aa = db
	goto d
J:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch cB {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = B
	ao = cC
p:
	if uint32(ao) <= uint32(C) {
		ap = a3
		aq = an
		ar = 0
		goto k
	}
	a4 = b + 104
	a5 = b + 16
	Fn754(m, a4, a5, C)
	a = m.M
	a6 = b + 64
	Fn754(m, a6, a4, A-C)
	a = m.M
	Fn745(m, a5, a6)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ap = cG
	aq = cH
	ar = cI
	goto k
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = B
	ao = cF
	goto p
aj:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+268))
	cE = *(*int32)(unsafe.Add(a, uint32(am)+264))
	an = am
	ao = cD - cE
	goto p
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto b
	}
	bo = 16
	cS = m.G0
	U = cS - bo
	m.G0 = U
	t = *(*int32)(unsafe.Add(a, uint32(b+bo|4)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+268))
	au = *(*int32)(unsafe.Add(a, uint32(t)+264))
	if bp == au {
		goto al
	}
	av = t + au<<2 + 8
	bq = bp - au
am:
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	if br&7 != 0 {
		goto q
	}
	aw = br + -8
	cT = *(*int32)(unsafe.Add(a, uint32(aw)))
	bs = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aw
	if bs != 0 {
		goto q
	}
	Fn244(m, U+12)
	a = m.M
q:
	bt = bq + -1
	if bt != 0 {
		av = av + 4
		bq = bt
		goto am
	}
al:
	if t == -1 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bu
	if bu != 0 {
		goto r
	}
	Fn1867(m, t)
	a = m.M
r:
	m.G0 = U + 16
	goto b
L:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bh == 0 {
		goto b
	}
	as = b + 28
	bi = bh
an:
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if bj&7 != 0 {
		goto s
	}
	at = bj + -8
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	bk = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	if bk != 0 {
		goto s
	}
	Fn244(m, b+64)
	a = m.M
s:
	bl = bi + -1
	if bl != 0 {
		as = as + 4
		bi = bl
		goto an
	}
	goto b
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ay = c3
	goto n
S:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)+268))
	c2 = *(*int32)(unsafe.Add(a, uint32(bx)+264))
	ay = c1 - c2
	goto n
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bQ = 1
	F = 6
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = Fn1864(m, F)
	a = m.M
	if aC != 0 {
		goto ap
	}
	Fn27(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn27(m, bM, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bK = Fn1864(m, x)
	a = m.M
	if bK != 0 {
		bN = x
		bO = bK
		goto X
	}
	bL = x
	bM = 1
	goto t
U:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if bC == 0 {
		goto W
	}
	bD = 0
	u = bC
	D = bD
	bE = bB
	V = bD
aq:
	W = bE + 1
	if -1 < base.I32_extend8_s(u) {
		goto ar
	}
	if u&255 != 128 {
		goto as
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	E = D + bF
	X = W + bF + 2
	Y = V
u:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bI != 0 {
		u = bI
		D = E
		bE = X
		V = Y
		goto aq
	}
	if Y&base.B2i32(uint32(E) < 16) != 0 {
		x = 0
		goto o
	}
	bJ = 0
	aB = E << 1
	if aB < bJ {
		bL = aB
		bM = bJ
		goto t
	}
	x = aB
	goto o
ar:
	bH = u & 255
	E = D + bH
	X = W + bH
	Y = V
	goto u
as:
	bG = base.I32_rotr(u&3, int32(8))
	aA = 2
	E = D
	X = W + int32(uint32(bG<<5&1073741824|bG<<7)>>29) + int32(uint32(u)>>1)&aA + int32(uint32(u)>>(uint(aA)%32))&aA
	Y = base.B2i32(D == 0) | V
	goto u
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = c6
	df = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(bA))) = df
	m.G0 = j + 16
	goto ao
at:
	if c7 == 0 {
		aE = g
		aF = bQ
		goto l
	}
	Fn1868(m, bR)
	a = m.M
	aE = g
	aF = bQ
	goto l
au:
	bS = 0
	if s < bS {
		bT = bS
		goto v
	}
	if s != 0 {
		goto av
	}
	aD = 1
w:
	g = Fn1864(m, 36)
	a = m.M
	if g == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	goto at
ap:
	base.MemoryCopy(m, aC, int32(1091708), F)
	goto au
ax:
	if s == 0 {
		aD = Z
		goto w
	}
	base.MemoryCopy(m, Z, bR, s)
	aD = Z
	goto w
v:
	Fn27(m, bT, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Z = Fn1864(m, s)
	a = m.M
	if Z != 0 {
		goto ax
	}
	bT = 1
	goto v
aw:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, b, l, Q, h, n, a6, i, R, a7, S, T, U, a8, V, W int32
	var X, v, Y, w, x, a9, ba, Z, o, bb, aa, bc, ab, bd, p, e int32
	var y, ac, z, ad, j, be, ae, bf, af, ag, A, bg, ah, ai, bh, aj int32
	var ak, bi, al, B, C, am, an, D, bj, ao, ap, aq, k, ar, bk, as int32
	var bl, at, bm, au, av, aw, E, ax, bn, ay, bo, bp, az, aA, F, aB int32
	var bq, aC, q, br, aD, bs, aE, aF, bt, bu, bv, bw, aG, G, bx, aH int32
	var by, f, bz, r, aI, aJ, aK, s, aL, bA, aM, aN, bB, aO, aP, aQ int32
	var aR, H, aS, I, bC, aT, aU, bD, g, bE, aV, J, aW, aX, K, bF int32
	var aY, aZ, L, a0, a1, N, O, a2, bG, c, P, bH, d int32
	var t, u, bI, bJ, bK, bL, bM, a3, a4 int64
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn248(m, b+52, h)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 != 0 {
		B = n
		goto o
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	v = n
	Y = base.I32_wrap_i64(int64(uint64(t) >> 32))
	w = base.I32_wrap_i64(t)
q:
	if l == 1 {
		goto r
	}
	Fn248(m, b+52, h+4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if o == -1 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aa = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	if aa != 0 {
		goto c
	}
	Fn1867(m, o)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		goto t
	}
	bd = m.G0
	p = bd - 16
	m.G0 = p
	e = *(*int32)(unsafe.Add(a, uint32(b+32)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+392))
	if y == 0 {
		goto f
	}
	ac = y
u:
	z = base.I32_ctz(ac)
	ad = e + 8 + z*12
	j = ad + 4
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch be {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto a
	}
	Fn251(m, j)
	a = m.M
a:
	if z == 31 {
		goto f
	}
	ak = int32(-2) << (uint(z) % 32) & y
	if ak != 0 {
		ac = ak
		goto u
	}
f:
	if e == -1 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	if al != 0 {
		goto g
	}
	Fn1867(m, e)
	a = m.M
g:
	m.G0 = p + 16
t:
	B = x
o:
	C = h
	am = l
x:
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if an&7 != 0 {
		goto h
	}
	D = an + -8
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	ao = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	if ao != 0 {
		goto h
	}
	Fn244(m, b+52)
	a = m.M
h:
	ap = am + -1
	if ap != 0 {
		C = C + 4
		am = ap
		goto x
	}
	aq = 1
	if Q != 0 {
		a0 = aq
		a1 = B
		goto i
	}
	N = aq
	O = B
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 112
	return
y:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn34(m, 4, 28)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	P = 1
	bH = m.G0
	d = bH - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	a4 = base.I64_extend_i32_u(P) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4 | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a4 | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1090532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a2 = 0
	bG = m.G0
	c = bG - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	a3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a3 | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3 | base.I64_extend_i32_u(c+12)
	Fn92(m, 1048832, c+16, 1090516)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1868(m, h)
	a = m.M
	N = a0
	O = a1
	goto j
s:
	u = *(*int64)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = u
	E = base.I32_wrap_i64(int64(uint64(u) >> 32))
	ax = base.I32_wrap_i64(u)
B:
	if uint32(E) <= uint32(Y) {
		goto C
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bJ
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = ay
	aA = bo
D:
	F = Fn1865(m, 28)
	a = m.M
	if F == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if q == -1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = br + -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aD
	if aD != 0 {
		goto d
	}
	Fn1867(m, q)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	Fn1022(m, b+84, b+52)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs != 1 {
		goto E
	}
F:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	Fn268(m, b+108, b+84)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bu = Fn291(m, b+96|4)
	a = m.M
	Fn664(m, b+8, bu, bt, aF, aE)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bv&1 != 0 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw + 1
e:
	Fn1022(m, b+84, b+52)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if by != 0 {
		goto F
	}
E:
	f = b + 52
	bz = m.G0
	r = bz - 16
	m.G0 = r
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ == 0 {
		goto H
	}
	aK = aJ
	s = aI
I:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto J
	}
	Fn251(m, s)
	a = m.M
J:
	aN = aK + -1
	if aN != 0 {
		aK = aN
		s = s + 4
		goto I
	}
H:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if bB == 0 {
		goto K
	}
	Fn1867(m, aI)
	a = m.M
K:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aO == -1 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		goto L
	}
	aR = aQ
	H = aP
M:
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if aS&7 != 0 {
		goto l
	}
	I = aS + -8
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	aT = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = I
	if aT != 0 {
		goto l
	}
	Fn244(m, r+12)
	a = m.M
l:
	aU = aR + -1
	if aU != 0 {
		aR = aU
		H = H + 4
		goto M
	}
L:
	if aO == 0 {
		goto k
	}
	Fn1867(m, aP)
	a = m.M
k:
	m.G0 = r + 16
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD
	g = Fn1865(m, 56)
	a = m.M
	if g == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bM
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bE
	aV = g + 8
	J = h
	aW = l
N:
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX&7 != 0 {
		goto m
	}
	K = aX + -8
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	aY = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	if aY != 0 {
		goto m
	}
	Fn244(m, b+52)
	a = m.M
m:
	aZ = aW + -1
	if aZ != 0 {
		J = J + 4
		aW = aZ
		goto N
	}
	L = 0
	if Q == L {
		N = L
		O = aV
		goto j
	}
	a0 = L
	a1 = aV
	goto i
p:
	i = base.I32_wrap_i64(t)
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	v = T
	Y = W
	w = X
	goto q
w:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto a
	}
	Fn294(m, j)
	a = m.M
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag&7 != 0 {
		goto a
	}
	A = ag + -8
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	if ah != 0 {
		goto a
	}
	Fn244(m, p+12)
	a = m.M
	goto a
A:
	k = base.I32_wrap_i64(u)
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bk + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bm + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	E = av
	ax = aw
	goto B
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	bK = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	az = E
	aA = ax
	goto D
G:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aG&7 != 0 {
		goto e
	}
	G = aG + -8
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	if aH != 0 {
		goto e
	}
	Fn244(m, b+84)
	a = m.M
	goto e
}
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, u, ak, l, v, bH, n, al, bI, am, an, ao, bJ, ap, bK int32
	var aq, c, f, w, bL, bM, ar, x, bN, as, bO, at, bP, y, g, G int32
	var au, H, av, o, bQ, aw, bR, ax, ay, I, bS, az, aA, bT, aB, aC int32
	var bU, aD, J, K, aE, aF, L, bV, aG, aH, aI, p, aJ, bW, aK, aL int32
	var aM, bX, aN, aO, aP, N, aQ, aR, z, aS, bY, aT, O, bZ, aU, A int32
	var b0, aV, b1, q, P, r, b2, s, b3, Q, R, S, T, aW, b4, aX int32
	var aY, b5, U, V, W, aZ, a0, b6, h, X, b7, a1, a2, b8, b9, ca int32
	var cb, a3, Y, cc, a4, cd, a5, ce, d, Z, cf, e, i, cg, B, a6 int32
	var a7, a8, C, a9, ch, ba, bb, ci, bc, bd, be, bf, aa, bg, ab, cj int32
	var bh, bi, ck, cl, bj, D, cm, bk, cn, bl, co, E, j, ac, bm, ad int32
	var bn, t, cp, bo, cq, bp, bq, ae, cr, br, bs, cs, bt, bu, ct, bv int32
	var k, cu, bw, af, bx, by, ag, cv, bz, bA, bB, bC, bD, ah, ai int32
	var aj, F, bE, bF, cw, cx int64
	bG = m.G0
	b = bG - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn248(m, b+60, l)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH != 0 {
		J = v
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	c = v
	f = base.I32_wrap_i64(aj)
v:
	if u == 1 {
		goto w
	}
	Fn248(m, b+60, l+4)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if x == -1 {
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	as = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = as
	if as != 0 {
		goto f
	}
	Fn1867(m, x)
	a = m.M
f:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	at = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto y
	}
	bP = m.G0
	y = bP - 16
	m.G0 = y
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+392))
	if G == 0 {
		goto i
	}
	au = G
z:
	H = base.I32_ctz(au)
	av = g + 8 + H*12
	o = av + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	switch bQ {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto a
	}
	Fn251(m, o)
	a = m.M
a:
	if H == 31 {
		goto i
	}
	aC = int32(-2) << (uint(H) % 32) & G
	if aC != 0 {
		au = aC
		goto z
	}
i:
	if g == -1 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD
	if aD != 0 {
		goto j
	}
	Fn1867(m, g)
	a = m.M
j:
	m.G0 = y + 16
y:
	J = w
t:
	K = l
	aE = u
C:
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	if aF&7 != 0 {
		goto k
	}
	L = aF + -8
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if aG != 0 {
		goto k
	}
	Fn244(m, b+60)
	a = m.M
k:
	aH = aE + -1
	if aH != 0 {
		K = K + 4
		aE = aH
		goto C
	}
	aI = 1
	if ak == 0 {
		ah = aI
		ai = J
		goto l
	}
	bC = aI
	bD = J
D:
	Fn1868(m, l)
	a = m.M
	ah = bC
	ai = bD
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 112
	return
m:
	i = b + 60
	cg = m.G0
	B = cg - 16
	m.G0 = B
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a7 == 0 {
		goto E
	}
	a8 = a7
	C = a6
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = ch + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto G
	}
	Fn251(m, C)
	a = m.M
G:
	bb = a8 + -1
	if bb != 0 {
		a8 = bb
		C = C + 4
		goto F
	}
E:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if ci == 0 {
		goto H
	}
	Fn1867(m, a6)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bc == -1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if be == 0 {
		goto I
	}
	bf = be
	aa = bd
J:
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bg&7 != 0 {
		goto o
	}
	ab = bg + -8
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	bh = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bh
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	if bh != 0 {
		goto o
	}
	Fn244(m, B+12)
	a = m.M
o:
	bi = bf + -1
	if bi != 0 {
		bf = bi
		aa = aa + 4
		goto J
	}
I:
	if bc == 0 {
		goto n
	}
	Fn1867(m, bd)
	a = m.M
n:
	m.G0 = B + 16
	cw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	ck = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if D == -1 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = cm + -1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bk
	if bk != 0 {
		goto g
	}
	Fn1867(m, D)
	a = m.M
g:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto K
	}
	co = m.G0
	E = co - 16
	m.G0 = E
	j = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+392))
	if ac == 0 {
		goto p
	}
	bm = ac
L:
	ad = base.I32_ctz(bm)
	bn = j + 8 + ad*12
	t = bn + 4
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	switch cp {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto b
	}
	Fn251(m, t)
	a = m.M
b:
	if ad == 31 {
		goto p
	}
	bu = int32(-2) << (uint(ad) % 32) & ac
	if bu != 0 {
		bm = bu
		goto L
	}
p:
	if j == -1 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bv
	if bv != 0 {
		goto q
	}
	Fn1867(m, j)
	a = m.M
q:
	m.G0 = E + 16
K:
	k = Fn1865(m, 56)
	a = m.M
	if k == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = cx
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cu
	bw = k + 8
	af = l
	bx = u
P:
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	if by&7 != 0 {
		goto r
	}
	ag = by + -8
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	bz = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	if bz != 0 {
		goto r
	}
	Fn244(m, b+60)
	a = m.M
r:
	bA = bx + -1
	if bA != 0 {
		af = af + 4
		bx = bA
		goto P
	}
	bB = 0
	if ak != 0 {
		bC = bB
		bD = bw
		goto D
	}
	ah = bB
	ai = bw
	goto l
Q:
	Fn34(m, 4, 28)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = 1
	cf = m.G0
	e = cf - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	bF = base.I64_extend_i32_u(Z) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bF | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bF | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a5 = 0
	ce = m.G0
	d = ce - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	bE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bE | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bE | base.I64_extend_i32_u(d+12)
	Fn92(m, 1048832, d+16, 1090548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = *(*int64)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	N = w
	aQ = base.I32_wrap_i64(int64(uint64(F) >> 32))
	aR = base.I32_wrap_i64(F)
T:
	z = Fn1865(m, 396)
	a = m.M
	if z == 0 {
		goto R
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(z)+392)) = aS
	*(*int64)(unsafe.Add(a, uint32(z))) = 4294967297
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = bY + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == aS {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	O = Fn1865(m, 28)
	a = m.M
	if O == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	aU = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	if aU != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if A == -1 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aV = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aV
	if aV != 0 {
		goto h
	}
	Fn1867(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 7
	Fn1022(m, b+96, b+60)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b1 != 1 {
		goto m
	}
U:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	P = b + 92
	r = 0
	b2 = m.G0
	s = b2 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	Fn268(m, P, s+12)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+392))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if int32(uint32(b3)>>(uint(Q)%32))&1 == r {
		h = r
		goto e
	}
	R = f + Q&31*12 + 8
	S = 5
V:
	T = R + 4
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if aW == 2 {
		goto W
	}
	switch aW {
	default:
	case 1:
		goto X
	}
	b4 = Fn269(m, P, T)
	a = m.M
	h = b4
e:
	m.G0 = s + 16
	if h != 0 {
		goto Y
	}
	if q&7 != 0 {
		goto c
	}
	X = q + -8
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	a1 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if a1 != 0 {
		goto c
	}
	Fn244(m, b+96)
	a = m.M
c:
	Fn1022(m, b+96, b+60)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cd != 0 {
		goto U
	}
	goto m
u:
	n = base.I32_wrap_i64(aj)
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bI + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	bK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	c = an
	f = aq
	goto v
B:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto a
	}
	Fn294(m, o)
	a = m.M
	goto a
A:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay&7 != 0 {
		goto a
	}
	I = ay + -8
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	az = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	if az != 0 {
		goto a
	}
	Fn244(m, y+12)
	a = m.M
	goto a
S:
	p = base.I32_wrap_i64(F)
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bW + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bX + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	N = aL
	aQ = aO
	aR = aP
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn268(m, b+108, b+96)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = Fn291(m, b+52)
	a = m.M
	Fn664(m, b, b9, b8, a2, q)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if ca&1 != 0 {
		goto Z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb + 1
	goto c
aa:
	h = r
	goto e
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	a0 = int32(uint32(Q) >> (uint(S) % 32))
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+392))
	if int32(uint32(b6)>>(uint(a0)%32))&1 != 0 {
		R = aZ + a0&31*12 + 8
		S = S + 5
		goto V
	}
	goto aa
X:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if aY == 0 {
		h = r
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	U = b5
	V = aY<<2 + -4
ab:
	W = Fn269(m, P, U)
	a = m.M
	if W != 0 {
		h = W
		goto e
	}
	if V != 0 {
		U = U + 4
		V = V + -4
		goto ab
	}
	h = W
	goto e
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a3&7 != 0 {
		goto c
	}
	Y = a3 + -8
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	a4 = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if a4 != 0 {
		goto c
	}
	Fn244(m, b+96)
	a = m.M
	goto c
N:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	cs = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cs + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bt != 0 {
		goto b
	}
	Fn294(m, t)
	a = m.M
	goto b
M:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if bq&7 != 0 {
		goto b
	}
	ae = bq + -8
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = br
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ae
	if br != 0 {
		goto b
	}
	Fn244(m, E+12)
	a = m.M
	goto b
O:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, O, p, u, bq, br, h, bs, bt, i, bu, P, Q, B, bv int32
	var c, d, C, bw, ah, w, x, q, R, ai, bx, by, bz, bA, D, bB int32
	var aj, ak, al, S, T, U, V, am, an, bC, E, bD, bE, bF, bG, bH int32
	var ao, bI, bJ, bK, ap, bL, aq, W, bM, ar, X, bN, as, at, au, av int32
	var aw, ax, ay, F, az, aA, aB, Y, aC, bO, aD, bP, j, aE, bQ, aF int32
	var G, bR, aG, bS, bT, aH, aI, aJ, bU, aK, aL, bV, aM, H, bW, aN int32
	var bX, bY, aO, Z, aP, bZ, aQ, r, b0, b1, aR, aS, e, b2, I, aa int32
	var b3, aT, b4, b5, b6, b7, b8, b9, ca, cb, k, y, cc, aU, J, cd int32
	var ce, aV, cf, aW, ab, aX, cg, aY, s, ch, ci, aZ, a0, f, cj, K int32
	var ac, ck, a1, cl, cm, cn, co, cp, cq, cr, t, cs, ct, a2, a3, g int32
	var cu, L, ad, cv, a4, cw, cx, cy, cz, cA, cB, ae, cC, a5, cD, a6 int32
	var cE, cF, a7, cG, l, n, cH, v, a8, cI, a9, ba, cJ, bb, bc, cK int32
	var bd, be, cL, bf, bg, cM, bh, z, A, af, bi, bj, ag, cN, bk, bl int32
	var cO, o, cP, cQ, N int32
	var bm, bn, cR, cS, cT, cU, cV, cW, cX, cY, bo int64
	bp = m.G0
	b = bp - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(O) < 3 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if u&7 != 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if bq == 8 {
		goto r
	}
q:
	br = m.G0
	h = br - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1094992
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B&7 != 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if int32(1)<<(uint(bv)%32)&144 == 0 {
		goto k
	}
	c = b + 16
	d = B + 8
	C = 0
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bw {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = d
	al = B + 20
	S = bA
u:
	au = ak
	av = C
	aw = al
	ax = 0
	ay = S
	F = S
	az = C
	aA = C
	aB = C
v:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Y&7 != 0 {
		j = Y
		goto w
	}
	aC = Y + -8
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bO + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD == 0 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bP
w:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	switch P {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	y = j
z:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(cc) < uint32(aU) {
		goto A
	}
	l = y
	n = 0
a:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cH == 0 {
		z = l
		A = n
		goto d
	}
	v = b + 80
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cI + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		goto B
	}
	Fn245(m, v)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	if bb != 0 {
		goto C
	}
	Fn245(m, b+84)
	a = m.M
C:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if bd != 0 {
		goto D
	}
	Fn338(m, b+88)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		goto E
	}
	Fn245(m, b+92)
	a = m.M
E:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh != 0 {
		goto F
	}
	Fn245(m, b+96)
	a = m.M
F:
	z = l
	A = n
d:
	af = p
	bi = O
G:
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if bj&7 != 0 {
		goto l
	}
	ag = bj + -8
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	if bk != 0 {
		goto l
	}
	Fn244(m, b+80)
	a = m.M
l:
	bl = bi + -1
	if bl != 0 {
		af = af + 4
		bi = bl
		goto G
	}
	if bu != 0 {
		Fn1868(m, p)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 144
	return
p:
	bt = m.G0
	i = bt - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	bm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bm | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bm | base.I64_extend_i32_u(i+12)
	Fn92(m, 1048832, i+16, 1090660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G0
	N = cQ - 16
	m.G0 = N
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(N+15)
	Fn92(m, 1050220, N, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(b+16)
	cO = m.G0
	o = cO - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1048681
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1095580
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+264))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+268))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+264))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+268))
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = bH + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = bK + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = bL + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = bM + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ar
	if ar == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	as = bN + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = as
	if as == 0 {
		goto b
	}
	at = bE - bD + (bG - bF)
	au = X
	av = E + at
	aw = w
	ax = x
	ay = q
	F = bJ
	az = W
	aA = at
	aB = bI
	goto v
H:
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+264))
	V = 2
	am = *(*int32)(unsafe.Add(a, uint32(T)+268))
	if am == U {
		goto I
	}
	an = T + U<<(uint(V)%32) + am<<(uint(V)%32) + (U^-1)<<(uint(V)%32) + 8
J:
	bC = *(*int32)(unsafe.Add(a, uint32(an)))
	E = bC
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(D)+268))
	aj = *(*int32)(unsafe.Add(a, uint32(D)+264))
	ak = D
	al = D + aj<<2 + 8
	S = bB - aj
	goto u
t:
	ah = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch R - base.B2i32(R != ah) {
	default:
	case 1:
		goto K
	case 2:
		E = ah
		goto e
	}
	if R&1 != 0 {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = bz
	goto e
K:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ai)+268))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+264))
	E = bx - by
	goto e
I:
	an = 1092152
	goto J
g:
	cb = m.G0
	k = cb - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	bo = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bo | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bo | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aL = 0
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(aM) <= uint32(bV) {
		l = j
		n = aL
		goto a
	}
	H = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW == 0 {
		goto L
	}
	aN = Fn411(m, b+80, H)
	a = m.M
	if aN != 0 {
		aO = aN
		goto m
	}
	l = j
	n = aL
	goto a
x:
	aE = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(aF) <= uint32(bQ) {
		l = j
		n = aE
		goto a
	}
	G = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	bR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bR == 0 {
		goto M
	}
	aG = Fn411(m, b+80, G)
	a = m.M
	if aG != 0 {
		aH = aG
		goto n
	}
	l = j
	n = aE
	goto a
n:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI&7 != 0 {
		goto g
	}
	aJ = aI + -8
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bU + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto g
	}
	goto c
M:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(uint32(G) < uint32(bS)) {
		z = j
		A = 0
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aH = bT + G<<2
	goto n
m:
	Z = *(*int32)(unsafe.Add(a, uint32(aO)))
	if Z&7 != 0 {
		goto N
	}
	aP = Z + -8
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	if aQ == 0 {
		goto c
	}
N:
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b0 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aR = 16
	aS = r + aR
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	b2 = m.G0
	I = b2 - aR
	m.G0 = I
	if b1 != 0 {
		goto O
	}
	if e&7 != 0 {
		goto h
	}
	aa = e + -8
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aT = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	if aT != 0 {
		goto h
	}
	Fn244(m, I+12)
	a = m.M
h:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(aS))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ca + 1
	goto g
L:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(uint32(H) < uint32(bX)) {
		z = j
		A = 0
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = bY + H<<2
	goto m
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b4 == 0 {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1867(m, b5)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b6 == 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn1867(m, b7)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b8 == 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn1867(m, b9)
	a = m.M
R:
	Fn1867(m, e)
	a = m.M
	goto h
S:
	l = a7
	n = ae
	goto a
A:
	J = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	cd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cd != 0 {
		goto T
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(J) < uint32(ce) {
		goto U
	}
	z = y
	A = 0
	goto d
o:
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ab&7 != 0 {
		goto V
	}
	aX = ab + -8
	cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cg + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY == 0 {
		goto c
	}
V:
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ch != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = 16
	a0 = s + aZ
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	cj = m.G0
	K = cj - aZ
	m.G0 = K
	if ci != 0 {
		goto W
	}
	if f&7 != 0 {
		goto i
	}
	ac = f + -8
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ac
	if a1 != 0 {
		goto i
	}
	Fn244(m, K+12)
	a = m.M
i:
	m.G0 = K + 16
	*(*int32)(unsafe.Add(a, uint32(a0))) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cr + 1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cs != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = -1
	ct = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a2 = 16
	a3 = t + a2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	cu = m.G0
	L = cu - a2
	m.G0 = L
	if ct != 0 {
		goto X
	}
	if g&7 != 0 {
		goto j
	}
	ad = g + -8
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	a4 = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ad
	if a4 != 0 {
		goto j
	}
	Fn244(m, L+12)
	a = m.M
j:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, uint32(a3))) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	ae = 1
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cC + ae
	a5 = 8
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	m.T0[cF].(func(*base.Module, int32, int32, int32))(m, b+a5, cD+(cE+-1)&-8+a5, l1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cG != ae {
		y = a7
		goto z
	}
	goto S
U:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = cf + J<<2
	goto o
T:
	aV = Fn411(m, b+80, J)
	a = m.M
	if aV != 0 {
		aW = aV
		goto o
	}
	l = y
	n = 0
	goto a
W:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if cl == 0 {
		goto Y
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1867(m, cm)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cn == 0 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn1867(m, co)
	a = m.M
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cp == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn1867(m, cq)
	a = m.M
aa:
	Fn1867(m, f)
	a = m.M
	goto i
X:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if cw == 0 {
		goto ab
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1867(m, cx)
	a = m.M
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cy == 0 {
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn1867(m, cz)
	a = m.M
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cA == 0 {
		goto ad
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+28))
	Fn1867(m, cB)
	a = m.M
ad:
	Fn1867(m, g)
	a = m.M
	goto j
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cu, b, ae, x, y, cv, cw, af, aQ, cx, aR, cy, aS, aT, aU, ag int32
	var ah, cz, z, cA, ai, A, aj, aV, aW, cB, aX, aY, aZ, a0, cC, a1 int32
	var L, cD, a2, a3, a4, cE, s, N, a5, ak, a6, cF, a7, cG, cH, a8 int32
	var O, cI, c, cJ, B, cK, P, a9, cL, t, ba, bb, bc, bd, al, be int32
	var cM, Q, bf, am, an, ao, cN, cO, bg, cP, cQ, ap, bh, bi, bj, cR int32
	var C, cS, bk, bl, bm, cT, D, bn, aq, bo, cU, d, cV, E, cW, R int32
	var bp, cX, u, bq, br, bs, bt, ar, bu, cY, S, bv, as, at, au, cZ int32
	var c0, bw, c1, c2, av, bx, by, bz, c3, F, bA, c4, c5, c6, aw, T int32
	var bB, bC, c7, q, ax, bD, bE, c8, bF, bG, ay, az, c9, da, db, dc int32
	var dd, aA, de, df, dg, dh, di, e, dj, G, dk, U, bH, dl, v, bI int32
	var bJ, bK, bL, aB, bM, dm, V, bN, aC, aD, aE, dn, do, bO, dp, dq int32
	var aF, bP, bQ, bR, dr, H, ds, dt, du, dv, g, bS, bT, bU, bV, aG int32
	var dw, k, bW, bX, r, I, bY, W, X, bZ, b0, aH, b1, J, Y, Z int32
	var b2, b3, aI, w, b4, b5, b6, b7, b8, b9, dx, dy, dz, dA, dB, dC int32
	var dD, ca, K, cb, l, aJ, cc, aa, cd, aK, f, ab, ac, ce, aL, dE int32
	var cf, aM, cg, ch, aN, dF, ci, cj, dG, n, dH, ck, dI, o, aO, dJ int32
	var p, dK, h, cl, dL, i, cm, dM, j, cn int32
	var dN, ad, dO, dP, co, aP, dQ, cp, cq, cr, cs, ct int64
	cu = m.G0
	b = cu - 112
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y&7 != 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if cv != 6 {
		goto g
	}
	if ae == 1 {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if af&7 != 0 {
		aS = af
		goto C
	}
	aQ = af + -8
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = cx + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR == 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS = cy
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = 12
	ag = b + aU
	ah = 0
	cz = m.G0
	z = cz - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	Fn268(m, ag, z+aU)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+520))
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if int32(uint32(cA)>>(uint(ai)%32))&1 == ah {
		s = ah
		goto a
	}
	A = aT + ai&31<<4 + 8
	aj = 5
D:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV == 2 {
		goto E
	}
	switch aV {
	default:
	case 1:
		goto F
	}
	aW = A + 8
	cB = Fn269(m, ag, aW)
	a = m.M
	if cB != 0 {
		goto G
	}
	aX = 0
H:
	s = aX
a:
	m.G0 = z + 16
	if s != 0 {
		goto I
	}
	N = 0
J:
	if N == 0 {
		goto K
	}
	a5 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if ak&7 != 0 {
		ab = a5
		ac = ak
		goto b
	}
	a6 = ak + -8
	cF = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cF + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if a7 == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	ab = a5
	ac = cG
b:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ce&7 != 0 {
		goto i
	}
	aL = ce + -8
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	cf = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	if cf != 0 {
		goto i
	}
	Fn244(m, b+16)
	a = m.M
i:
	aM = x
	cg = ae
L:
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ch&7 != 0 {
		goto j
	}
	aN = ch + -8
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	ci = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	if ci != 0 {
		goto j
	}
	Fn244(m, b+16)
	a = m.M
j:
	cj = cg + -1
	if cj != 0 {
		aM = aM + 4
		cg = cj
		goto L
	}
	if cw != 0 {
		Fn1868(m, x)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 112
	return
M:
	dM = m.G0
	j = dM - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = 1092012
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 111
	ct = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(ct)%64) | base.I64_extend_i32_u(j+8)
	cn = 16
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(cn)<<(uint(ct)%64) | base.I64_extend_i32_u(j)
	Fn92(m, 1050157, j+cn, 1092056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dL = m.G0
	i = dL - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 111
	cs = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(cs)%64) | base.I64_extend_i32_u(i+8)
	cm = 16
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(cm)<<(uint(cs)%64) | base.I64_extend_i32_u(i)
	Fn92(m, 1050157, i+cm, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dK = m.G0
	h = dK - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 111
	cr = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(cr)%64) | base.I64_extend_i32_u(h+8)
	cl = 16
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(cl)<<(uint(cr)%64) | base.I64_extend_i32_u(h)
	Fn92(m, 1050157, h+cl, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aO = 1
	dJ = m.G0
	p = dJ - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aO
	cq = base.I64_extend_i32_u(aO) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cq | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cq | base.I64_extend_i32_u(p+12)
	Fn92(m, 1048832, p+16, 1090708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ck = 0
	dI = m.G0
	o = dI - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ck
	cp = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cp | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cp | base.I64_extend_i32_u(o+12)
	Fn92(m, 1048832, o+16, 1090692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G0
	n = dG - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1095488
	dH = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095500
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	O = Fn1865(m, 56)
	a = m.M
	if O == 0 {
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+520))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	c = b + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = cJ
Q:
	if B == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == cK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B + 8
	bj = B
S:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cR + -1
	C = bj
c:
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 96
	cS = Fn760(m, C, b+80)
	a = m.M
	if cS != 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk == -1 {
		goto l
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	bl = 1
	bm = 0
	cT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = cT << (uint(bl) % 32)
	if D < bm {
		aq = bm
		goto T
	}
	if D == 0 {
		bo = bl
		goto m
	}
	bn = Fn1865(m, D)
	a = m.M
	if bn != 0 {
		bo = bn
		goto m
	}
	aq = 1
T:
	if aq == 0 {
		goto U
	}
	Fn34(m, aq, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = 0
	goto a
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a4 = int32(uint32(ai) >> (uint(aj) % 32))
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+520))
	if int32(uint32(cE)>>(uint(a4)%32))&1 != 0 {
		A = a3 + a4&31<<4 + 8
		aj = aj + 5
		goto D
	}
	goto n
F:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if a0 == aY {
		s = aY
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = a0 << 3
	L = cC
V:
	cD = Fn269(m, ag, L)
	a = m.M
	if cD != 0 {
		s = L
		goto a
	}
	a2 = a1 + -8
	if a2 == 0 {
		goto n
	}
	a1 = a2
	L = L + 8
	goto V
G:
	aX = aW
	goto H
I:
	N = s + 4
	goto J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP | base.I64_extend_i32_u(b+96)
	bT = 80
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(bT)<<32 | base.I64_extend_i32_u(b+12)
	bU = b + 68
	bV = 1049681
	aG = b + bT
	dw = m.G0
	k = dw - 16
	m.G0 = k
	if aG&1 == 0 {
		goto W
	}
	w = int32(uint32(aG) >> 1)
o:
	if w != 0 {
		goto X
	}
Y:
	b7 = 0
	b8 = 1
Z:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	dx = Fn91(m, k, 1063220, bV, aG)
	a = m.M
	if dx == b9 {
		goto aa
	}
	Fn131(m, 1063260, 86, k+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	aP = base.I64_extend_i32_u(int32(79)) << 32
	goto d
k:
	P = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a9 == P {
		C = P
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = a9
	ba = cL
p:
	bb = t << 3
	bc = ba + bb
	bd = bc + -4
	al = *(*int32)(unsafe.Add(a, uint32(bd)))
	if al == 0 {
		goto ab
	}
	be = base.I32_ctz(al)
	*(*int32)(unsafe.Add(a, uint32(bd))) = al & base.I32_rotl(int32(-2), be)
	cM = *(*int32)(unsafe.Add(a, uint32(bc+-8)))
	Q = cM + be<<4
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bf == 2 {
		goto ac
	}
	switch bf {
	default:
	case 1:
		goto ad
	}
	bj = Q + 8
	goto S
R:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto k
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bg)+520))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != cQ {
		goto ae
	}
	Fn404(m, c)
	a = m.M
ae:
	ap = t + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = bh + bb
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bi))) = bg + 8
	if ap == 0 {
		C = P
		goto c
	}
	t = ap
	ba = bh
	goto p
ad:
	an = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	cN = *(*int32)(unsafe.Add(a, uint32(an)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao + cO<<3
	B = ao
	goto Q
ab:
	am = t + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	if am == 0 {
		C = P
		goto c
	}
	t = am
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	ad = base.I64_extend_i32_u(int32(79)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad | base.I64_extend_i32_u(b+44)
	cU = Fn91(m, b+56, 1091972, 1050220, b+80)
	a = m.M
	if cU != 0 {
		goto af
	}
	d = b + 16
	cV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = cV
ag:
	if E == 0 {
		goto q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E == cW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E + 8
	bz = E
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c3 + -1
	F = bz
e:
	if F == 0 {
		goto r
	}
	bA = F
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 68
	c4 = Fn760(m, bA, b+80)
	a = m.M
	if c4 != 0 {
		goto N
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	dO = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 1 < uint32(c6-aw) {
		aA = aw
		goto s
	}
	T = b + 56
	bB = 2
	bC = 1
	c7 = m.G0
	q = c7 - 16
	m.G0 = q
	ax = bB + aw
	if uint32(bB) <= uint32(ax) {
		goto ak
	}
	bD = 0
	Fn27(m, bD, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	dv = m.G0
	g = dv - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 1092012
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 111
	co = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(co)%64) | base.I64_extend_i32_u(g+8)
	bS = 16
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(bS)<<(uint(co)%64) | base.I64_extend_i32_u(g)
	Fn92(m, 1050157, g+bS, 1100164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	dP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dt == 0 {
		aP = ad
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1868(m, du)
	a = m.M
	aP = ad
	goto d
q:
	R = 0
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp == R {
		F = R
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = bp
	bq = cX
t:
	br = u << 3
	bs = bq + br
	bt = bs + -4
	ar = *(*int32)(unsafe.Add(a, uint32(bt)))
	if ar == 0 {
		goto al
	}
	bu = base.I32_ctz(ar)
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar & base.I32_rotl(int32(-2), bu)
	cY = *(*int32)(unsafe.Add(a, uint32(bs+-8)))
	S = cY + bu<<4
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if bv == 2 {
		goto am
	}
	switch bv {
	default:
	case 1:
		goto an
	}
	bz = S + 8
	goto ai
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto q
am:
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)+520))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != c2 {
		goto ao
	}
	Fn404(m, d)
	a = m.M
ao:
	av = u + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = bx + br
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(by))) = bw + 8
	if av == 0 {
		F = R
		goto e
	}
	u = av
	bq = bx
	goto t
an:
	at = *(*int32)(unsafe.Add(a, uint32(S)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = au
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au + c0<<3
	E = au
	goto ag
al:
	as = u + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	if as == 0 {
		F = R
		goto e
	}
	u = as
	goto t
s:
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	df = 8236
	*(*uint16)(unsafe.Add(a, uint32(de+aA))) = uint16(df)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA + 2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad | base.I64_extend_i32_u(b+96)
	dg = Fn91(m, b+56, 1091972, 1050220, b+80)
	a = m.M
	if dg != 0 {
		goto M
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dh != 0 {
		di = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn1868(m, di)
		a = m.M
	}
	e = b + 16
	dj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = dj
ap:
	if G == 0 {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G == dk {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G + 8
	bR = G
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dr + -1
	H = bR
f:
	if H != 0 {
		bA = H
		goto aj
	}
	goto r
as:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = dd
	goto s
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bF = 8
	bG = bE << 1
	if uint32(ax) < uint32(bG) {
		goto at
	}
	ay = ax
au:
	if uint32(ay) < uint32(bF) {
		goto av
	}
	az = ay
aw:
	Fn433(m, q+4, bE, c8, az, bC, bC)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if c9 != 1 {
		goto ax
	}
	da = *(*int32)(unsafe.Add(a, uint32(q)+8))
	db = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, da, db)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ay = bG
	goto au
av:
	az = bF
	goto aw
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dc
	m.G0 = q + 16
	goto as
u:
	U = 0
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bH == U {
		H = U
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = bH
	bI = dl
v:
	bJ = v << 3
	bK = bI + bJ
	bL = bK + -4
	aB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aB == 0 {
		goto ay
	}
	bM = base.I32_ctz(aB)
	*(*int32)(unsafe.Add(a, uint32(bL))) = aB & base.I32_rotl(int32(-2), bM)
	dm = *(*int32)(unsafe.Add(a, uint32(bK+-8)))
	V = dm + bM<<4
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if bN == 2 {
		goto az
	}
	switch bN {
	default:
	case 1:
		goto aA
	}
	bR = V + 8
	goto ar
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto u
az:
	bO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bO)+520))
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != dq {
		goto aB
	}
	Fn404(m, e)
	a = m.M
aB:
	aF = v + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = bP + bJ
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bO + 8
	if aF == 0 {
		H = U
		goto f
	}
	v = aF
	bI = bP
	goto v
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aE + do<<3
	G = aE
	goto ap
ay:
	aC = v + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aC
	if aC == 0 {
		H = U
		goto f
	}
	v = aC
	goto v
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dz != 0 {
		dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
		Fn1868(m, dA)
		a = m.M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dB != 0 {
		dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, dC)
		a = m.M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ca = 1
	K = 6
	cb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = Fn1864(m, K)
	a = m.M
	if aJ != 0 {
		goto aD
	}
	Fn27(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn27(m, b6, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	b4 = Fn1864(m, w)
	a = m.M
	if b4 != 0 {
		b7 = w
		b8 = b4
		goto Z
	}
	b5 = w
	b6 = 1
	goto w
W:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if bW == 0 {
		goto Y
	}
	bX = 0
	r = bW
	I = bX
	bY = bV
	W = bX
aE:
	X = bY + 1
	if -1 < base.I32_extend8_s(r) {
		goto aF
	}
	if r&255 != 128 {
		goto aG
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	J = I + bZ
	Y = X + bZ + 2
	Z = W
x:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if b2 != 0 {
		r = b2
		I = J
		bY = Y
		W = Z
		goto aE
	}
	if Z&base.B2i32(uint32(J) < 16) != 0 {
		w = 0
		goto o
	}
	b3 = 0
	aI = J << 1
	if aI < b3 {
		b5 = aI
		b6 = b3
		goto w
	}
	w = aI
	goto o
aF:
	b1 = r & 255
	J = I + b1
	Y = X + b1
	Z = W
	goto x
aG:
	b0 = base.I32_rotr(r&3, int32(8))
	aH = 2
	J = I
	Y = X + int32(uint32(b0<<5&1073741824|b0<<7)>>29) + int32(uint32(r)>>1)&aH + int32(uint32(r)>>(uint(aH)%32))&aH
	Z = base.B2i32(I == 0) | W
	goto x
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = dy
	dQ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = dQ
	m.G0 = k + 16
	goto aC
aH:
	if dD == 0 {
		ab = ca
		ac = f
		goto b
	}
	Fn1868(m, cb)
	a = m.M
	ab = ca
	ac = f
	goto b
aI:
	cc = 0
	if l < cc {
		cd = cc
		goto y
	}
	if l != 0 {
		goto aJ
	}
	aK = 1
z:
	f = Fn1864(m, 36)
	a = m.M
	if f == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto aH
aD:
	base.MemoryCopy(m, aJ, int32(1090724), K)
	goto aI
aL:
	if l == 0 {
		aK = aa
		goto z
	}
	base.MemoryCopy(m, aa, cb, l)
	aK = aa
	goto z
y:
	Fn27(m, cd, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aa = Fn1864(m, l)
	a = m.M
	if aa != 0 {
		goto aL
	}
	cd = 1
	goto y
aK:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bP, b, y, n, o, bQ, au, av, bR, aw, bS, p, ax, bT, ay, z int32
	var T, az, bU, aA, bV, aB, aC, U, V, bW, A, bX, W, B, X, aD int32
	var aE, bY, aF, aG, aH, aI, bZ, aJ, F, b0, aK, aL, aM, b1, s, G int32
	var t, b2, b3, f, b4, aN, b5, g, aO, aP, Y, b6, d, aQ, aR, q int32
	var C, aS, H, I, aT, aU, Z, aV, D, J, K, aW, aX, aa, u, aY int32
	var aZ, a0, a1, a2, a3, b7, b8, b9, E, a4, h, ab, a5, L, a6, ac int32
	var c, a7, ad, ca, a8, cb, a9, v, ae, ba, af, bb, cc, bc, cd, bd int32
	var be, N, ce, bf, cf, cg, ag, bg, ch, bh, ci, bi, r, cj, ck, bj int32
	var bk, e, cl, O, ah, cm, bl, cn, co, cp, cq, cr, cs, ct, bm, cu int32
	var bn, cv, cw, ai, cx, bo, aj, cy, bp, cz, bq, w, ak, br, al, bs int32
	var cA, bt, cB, bu, P, cC, bv, bw, am, bx, an, cD, by, bz, bA, cE int32
	var cF, bB, ao, cG, bC, x, cH, cI, i, cJ, ap, cK, j, bD, cL, k int32
	var bE, cM, l, cN, Q, R, S, bF, aq, bG, ar, cO, bH, bI, bJ, bK int32
	var as, at int32
	var bL, cP, cQ, bM, bN, bO int64
	bP = m.G0
	b = bP - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o&7 != 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bQ != 6 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bT + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if y == 1 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T&7 != 0 {
		aB = T
		goto A
	}
	az = T + -8
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bU + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = bV
A:
	aC = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	U = b + 28
	V = 0
	bW = m.G0
	A = bW - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = V
	Fn268(m, U, A+12)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(p)+520))
	W = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if int32(uint32(bX)>>(uint(W)%32))&1 == V {
		s = V
		goto b
	}
	B = p + W&31<<4 + 8
	X = 5
B:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 2 {
		goto C
	}
	switch aD {
	default:
	case 1:
		goto D
	}
	aE = B + 8
	bY = Fn269(m, U, aE)
	a = m.M
	if bY != 0 {
		goto E
	}
	aF = 0
F:
	s = aF
b:
	m.G0 = A + 16
	if s != 0 {
		goto G
	}
	G = 0
H:
	if G == 0 {
		goto I
	}
	if uint32(y) <= 2 {
		goto J
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t&7 != 0 {
		goto K
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b2 == 8 {
		goto L
	}
K:
	b3 = m.G0
	f = b3 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1094992
	b4 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn1631(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	m.G0 = b + 64
	return
k:
	Fn1868(m, n)
	a = m.M
	as = bJ
	at = bK
	goto c
d:
	bF = y
	aq = n
M:
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bG&7 != 0 {
		goto l
	}
	ar = bG + -8
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	bH = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	if bH != 0 {
		goto l
	}
	Fn244(m, b+44)
	a = m.M
l:
	bI = bF + -1
	if bI != 0 {
		bF = bI
		aq = aq + 4
		goto M
	}
	if au == 0 {
		as = R
		at = S
		goto c
	}
	bJ = R
	bK = S
	goto k
N:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cN = m.G0
	Q = cN - 16
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(Q+15)
	Fn92(m, 1050220, Q, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bE = 0
	cM = m.G0
	l = cM - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bE
	bO = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bO | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bO | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bD = 2
	cL = m.G0
	k = cL - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bD
	bN = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bN | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bN | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1090896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = 1
	cK = m.G0
	j = cK - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	bM = base.I64_extend_i32_u(ap) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bM | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bM | base.I64_extend_i32_u(j+12)
	Fn92(m, 1048832, j+16, 1090880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cI = m.G0
	i = cI - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1095488
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1095500
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cf = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if ag&7 != 0 {
		bi = ag
		goto Q
	}
	bg = ag + -8
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = ch + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	if bh == 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = ci
Q:
	if cf == 0 {
		goto P
	}
	r = *(*int32)(unsafe.Add(a, uint32(cg)))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cj != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	ck = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = 16
	bk = r + bj
	e = *(*int32)(unsafe.Add(a, uint32(bk)))
	cl = m.G0
	O = cl - bj
	m.G0 = O
	if ck != 0 {
		goto R
	}
	if e&7 != 0 {
		goto e
	}
	ah = e + -8
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	bl = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	if bl != 0 {
		goto e
	}
	Fn244(m, O+12)
	a = m.M
e:
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(bk))) = bi
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ct + bm
	cu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	m.T0[cw].(func(*base.Module, int32, int32, int32))(m, b+16, cu+(cv+-1)&-8+8, l1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cx != bm {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bo&7 != 0 {
		goto m
	}
	aj = bo + -8
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	bp = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	if bp != 0 {
		goto m
	}
	Fn244(m, b+44)
	a = m.M
m:
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = cz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ak = *(*int32)(unsafe.Add(a, uint32(w)+520))
	if ak == 0 {
		goto n
	}
	br = ak
T:
	al = base.I32_ctz(br)
	Fn351(m, w+8+al<<4)
	a = m.M
	if al == 31 {
		goto n
	}
	bs = int32(-2) << (uint(al) % 32) & ak
	if bs != 0 {
		br = bs
		goto T
	}
n:
	if w == -1 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bt
	if bt != 0 {
		goto f
	}
	Fn1867(m, w)
	a = m.M
f:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	bu = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if P == -1 {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bv
	if bv != 0 {
		goto g
	}
	Fn1867(m, P)
	a = m.M
g:
	bw = y
	am = n
U:
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if bx&7 != 0 {
		goto o
	}
	an = bx + -8
	cD = *(*int32)(unsafe.Add(a, uint32(an)))
	by = cD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	if by != 0 {
		goto o
	}
	Fn244(m, b+44)
	a = m.M
o:
	bz = bw + -1
	if bz != 0 {
		bw = bz
		am = am + 4
		goto U
	}
	bA = 1
	if au == 0 {
		as = ai
		at = bA
		goto c
	}
	bJ = ai
	bK = bA
	goto k
I:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(80))<<32 | base.I64_extend_i32_u(b+28)
	aO = b + 44
	aP = 1048638
	Y = b + 56
	b6 = m.G0
	d = b6 - 16
	m.G0 = d
	if Y&1 == 0 {
		goto V
	}
	u = int32(uint32(Y) >> 1)
p:
	if u != 0 {
		goto W
	}
X:
	a1 = 0
	a2 = 1
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	b7 = Fn91(m, d, 1063220, aP, Y)
	a = m.M
	if b7 == a3 {
		goto Z
	}
	Fn131(m, 1063260, 86, d+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aN = 0
	b5 = m.G0
	g = b5 - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	bL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bL | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1090864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = 0
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aM = int32(uint32(W) >> (uint(X) % 32))
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+520))
	if int32(uint32(b1)>>(uint(aM)%32))&1 != 0 {
		B = aL + aM&31<<4 + 8
		X = X + 5
		goto B
	}
	goto q
D:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aI == aG {
		s = aG
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = aI << 3
	F = bZ
aa:
	b0 = Fn269(m, U, F)
	a = m.M
	if b0 != 0 {
		s = F
		goto b
	}
	aK = aJ + -8
	if aK == 0 {
		goto q
	}
	aJ = aK
	F = F + 8
	goto aa
E:
	aF = aE
	goto F
G:
	G = s + 4
	goto H
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = 6
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = Fn1864(m, E)
	a = m.M
	if ab != 0 {
		goto ac
	}
	Fn27(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn27(m, a0, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aY = Fn1864(m, u)
	a = m.M
	if aY != 0 {
		a1 = u
		a2 = aY
		goto Y
	}
	aZ = u
	a0 = 1
	goto r
V:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aQ == 0 {
		goto X
	}
	aR = 0
	q = aQ
	C = aR
	aS = aP
	H = aR
ad:
	I = aS + 1
	if -1 < base.I32_extend8_s(q) {
		goto ae
	}
	if q&255 != 128 {
		goto af
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	D = C + aT
	J = I + aT + 2
	K = H
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aW != 0 {
		q = aW
		C = D
		aS = J
		H = K
		goto ad
	}
	if K&base.B2i32(uint32(D) < 16) != 0 {
		u = 0
		goto p
	}
	aX = 0
	aa = D << 1
	if aa < aX {
		aZ = aa
		a0 = aX
		goto r
	}
	u = aa
	goto p
ae:
	aV = q & 255
	D = C + aV
	J = I + aV
	K = H
	goto s
af:
	aU = base.I32_rotr(q&3, int32(8))
	Z = 2
	D = C
	J = I + int32(uint32(aU<<5&1073741824|aU<<7)>>29) + int32(uint32(q)>>1)&Z + int32(uint32(q)>>(uint(Z)%32))&Z
	K = base.B2i32(C == 0) | H
	goto s
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b8
	cP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = cP
	m.G0 = d + 16
	goto ab
ag:
	if b9 != 0 {
		Fn1868(m, a4)
		a = m.M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a7&7 != 0 {
		goto t
	}
	ad = a7 + -8
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	a8 = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if a8 != 0 {
		goto t
	}
	Fn244(m, b+44)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	a9 = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+520))
	if ae == 0 {
		goto u
	}
	ba = ae
ah:
	af = base.I32_ctz(ba)
	Fn351(m, v+8+af<<4)
	a = m.M
	if af == 31 {
		goto u
	}
	bb = int32(-2) << (uint(af) % 32) & ae
	if bb != 0 {
		ba = bb
		goto ah
	}
u:
	if v == -1 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bc
	if bc != 0 {
		goto h
	}
	Fn1867(m, v)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	be = 1
	if bd != 0 {
		R = c
		S = be
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	if N == -1 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bf
	if bf != 0 {
		goto v
	}
	Fn1867(m, N)
	a = m.M
v:
	R = c
	S = be
	goto d
ai:
	a5 = 0
	if h < a5 {
		a6 = a5
		goto w
	}
	if h != 0 {
		goto aj
	}
	ac = 1
x:
	c = Fn1864(m, 36)
	a = m.M
	if c == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	goto ag
ac:
	base.MemoryCopy(m, ab, int32(1090724), E)
	goto ai
al:
	if h == 0 {
		ac = L
		goto x
	}
	base.MemoryCopy(m, L, a4, h)
	ac = L
	goto x
w:
	Fn27(m, a6, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	L = Fn1864(m, h)
	a = m.M
	if L != 0 {
		goto al
	}
	a6 = 1
	goto w
ak:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == 0 {
		goto am
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1867(m, co)
	a = m.M
am:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cp == 0 {
		goto an
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn1867(m, cq)
	a = m.M
an:
	cr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cr == 0 {
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Fn1867(m, cs)
	a = m.M
ao:
	Fn1867(m, e)
	a = m.M
	goto e
S:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn405(m, b+8, b+32, cE, ai)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cF == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bB&7 != 0 {
		goto i
	}
	ao = bB + -8
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	bC = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	if bC != 0 {
		goto i
	}
	Fn244(m, b+44)
	a = m.M
i:
	x = Fn1865(m, 56)
	a = m.M
	if x == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(x))) = 4294967297
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = cQ
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cH
	R = x + 8
	S = 0
	goto d
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aM, b, o, k, p, aN, aO, d, aP, N, aQ, e, O, P, Q, q int32
	var v, aR, aS, R, w, x, aT, aU, h, aV, aW, aX, S, T, c, aY int32
	var r, y, aZ, U, a0, a1, a2, a3, a4, a5, a6, V, W, a7, X, a8 int32
	var a9, z, ba, f, bb, bc, bd, be, bf, bg, Y, bh, bi, bj, bk, Z int32
	var A, bl, aa, bm, bn, bo, ab, bp, bq, ac, ad, ae, br, af, bs, B int32
	var ag, bt, ah, s, bu, ai, aj, bv, ak, bw, t, j, C, al, D, am int32
	var l, bx, an, by, ao, ap, E, bz, aq, ar, bA, as, at, bB, au, av int32
	var aw, bC, i, ax, F, ay, az, G, bD, aA, aB, H, aC, bE, g, bF int32
	var u, n, I, aD, aE, J, bG, aF, aG, aH, aI, aJ, K, L int32
	var aK, bH, bI, bJ, bK, bL, bM, bN, bO, aL int64
	aM = m.G0
	b = aM - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(o) < 2 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if p&7 != 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if aN == 8 {
		goto o
	}
n:
	aO = m.G0
	d = aO - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1094992
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 4
	bH = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bH
	Fn254(m, b+104, k)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == -1 {
		n = P
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = Fn1865(m, 396)
	a = m.M
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	v = Fn1865(m, 8)
	a = m.M
	if v == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 36
	Fn616(m, b+24, b+104)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR != 1 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = aS
	w = b + 76
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aT == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV != 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = -1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = 16
	T = h + S
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	aY = m.G0
	r = aY - S
	m.G0 = r
	if aX != 0 {
		goto u
	}
	if c&7 != 0 {
		goto c
	}
	y = c + -8
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	U = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = y
	if U != 0 {
		goto c
	}
	Fn244(m, r+12)
	a = m.M
c:
	m.G0 = r + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6 + V
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	m.T0[a9].(func(*base.Module, int32, int32, int32))(m, b+16, a7+(a8+-1)&-8+8, aW)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ba != V {
		goto v
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if bb != 0 {
		bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
		Fn1868(m, bc)
		a = m.M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(f)+16))
		Fn1868(m, be)
		a = m.M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
		Fn1868(m, bg)
		a = m.M
	}
	Fn1868(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = z
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 2 {
		goto x
	}
	if ab != 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = bq
y:
	Fn1868(m, af)
	a = m.M
d:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if s == -1 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ai
	if ai != 0 {
		goto e
	}
	Fn1867(m, s)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		n = B
		goto b
	}
	bw = m.G0
	t = bw - 16
	m.G0 = t
	j = *(*int32)(unsafe.Add(a, uint32(b+80|4)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+392))
	if C == 0 {
		goto h
	}
	al = C
A:
	D = base.I32_ctz(al)
	am = j + 8 + D*12
	l = am + 4
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	switch bx {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = by + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto a
	}
	Fn251(m, l)
	a = m.M
a:
	if D == 31 {
		goto h
	}
	at = int32(-2) << (uint(D) % 32) & C
	if at != 0 {
		al = at
		goto A
	}
h:
	if j == -1 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = au
	if au != 0 {
		goto i
	}
	Fn1867(m, j)
	a = m.M
i:
	m.G0 = t + 16
	n = B
b:
	I = k
	aD = o
D:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if aE&7 != 0 {
		goto j
	}
	J = aE + -8
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	aF = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if aF != 0 {
		goto j
	}
	Fn244(m, b+104)
	a = m.M
j:
	aG = aD + -1
	if aG != 0 {
		I = I + 4
		aD = aG
		goto D
	}
	aH = 1
	if O == 0 {
		K = aH
		L = n
		goto k
	}
	aI = aH
	aJ = n
E:
	Fn1868(m, k)
	a = m.M
	K = aI
	L = aJ
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	m.G0 = b + 160
	return
m:
	N = 1
	aQ = m.G0
	e = aQ - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	aK = base.I64_extend_i32_u(N) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1090960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bF = m.G0
	u = bF - 16
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(u+15)
	Fn92(m, 1050220, u, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = 0
	bE = m.G0
	g = bE - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aC
	aL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aL | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aL | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto g
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 == 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1867(m, a1)
	a = m.M
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1867(m, a3)
	a = m.M
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a4 == 0 {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1867(m, a5)
	a = m.M
J:
	Fn1867(m, c)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	Fn268(m, b+152, b+156)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bi = Fn291(m, b+96)
	a = m.M
	Fn664(m, b+8, bi, bh, Y, z)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj&1 != 0 {
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk + 1
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn616(m, b, b+104)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	if bo&1 != 0 {
		R = bn
		w = bm
		goto r
	}
	goto G
K:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z&7 != 0 {
		goto f
	}
	A = Z + -8
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	if aa != 0 {
		goto f
	}
	Fn244(m, b+156)
	a = m.M
	goto f
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		goto L
	}
	m.T0[ae].(func(*base.Module, int32))(m, ac)
	a = m.M
L:
	br = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if br == 0 {
		goto d
	}
	af = ac
	goto y
z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		n = av
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	ax = i + 8
	F = k
	ay = o
M:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if az&7 != 0 {
		goto l
	}
	G = az + -8
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	aA = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	if aA != 0 {
		goto l
	}
	Fn244(m, b+104)
	a = m.M
l:
	aB = ay + -1
	if aB != 0 {
		F = F + 4
		ay = aB
		goto M
	}
	H = 0
	if O == H {
		K = H
		L = ax
		goto k
	}
	aI = H
	aJ = ax
	goto E
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto a
	}
	Fn294(m, l)
	a = m.M
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if ap&7 != 0 {
		goto a
	}
	E = ap + -8
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	if aq != 0 {
		goto a
	}
	Fn244(m, t+12)
	a = m.M
	goto a
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, z, s, p, a7, a8, e, a9, Z, ba, f, aa, bb, bc, ab int32
	var ac, q, t, F, ad, ae, bd, af, ag, be, g, ah, u, i, j, c int32
	var G, ai, bf, aj, k, bg, bh, ak, al, d, bi, A, H, bj, am, bk int32
	var bl, bm, bn, bo, bp, bq, an, br, ao, bs, bt, B, bu, I, bv, ap int32
	var bw, aq, C, bx, ar, by, as, bz, D, r, J, at, K, au, v, bA int32
	var av, bB, aw, ax, L, bC, ay, az, bD, aA, aB, bE, aC, N, bF, aD int32
	var aE, bG, bH, bI, bJ, aF, O, bK, aG, aH, aI, l, aJ, bL, bM, bN int32
	var w, x, y, bO, bP, P, Q, R, n, aK, bQ, bR, aL, aM, aN, bS int32
	var aO, aP, aQ, bT, aR, aS, S, aT, aU, T, bU, aV, aW, U, bV, E int32
	var bW, h, bX, o, V, aX, aY, W, bY, aZ, a0, a1, a2, a3, X, Y int32
	var a4, bZ, b0, b1, a5 int64
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(z) < 2 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if p&7 != 0 {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a7 == 8 {
		goto s
	}
r:
	a8 = m.G0
	e = a8 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1094992
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn1631(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn254(m, b+72, s)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == -1 {
		o = ab
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	q = Fn1865(m, 396)
	a = m.M
	if q == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967297
	t = Fn1865(m, 8)
	a = m.M
	if t == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	Fn616(m, b+32, b+40)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb == 0 {
		goto v
	}
	if ad == 1 {
		goto w
	}
	P = 0
	Q = q
	R = t
h:
	n = Fn1865(m, 56)
	a = m.M
	if n == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == 2 {
		goto y
	}
	if aK != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bQ == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aR = bR
z:
	Fn1868(m, aR)
	a = m.M
d:
	aS = n + 8
	S = s
	aT = z
A:
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	if aU&7 != 0 {
		goto i
	}
	T = aU + -8
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	aV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	if aV != 0 {
		goto i
	}
	Fn244(m, b+72)
	a = m.M
i:
	aW = aT + -1
	if aW != 0 {
		S = S + 4
		aT = aW
		goto A
	}
	U = 0
	if aa == U {
		X = U
		Y = aS
		goto j
	}
	a2 = U
	a3 = aS
B:
	Fn1868(m, s)
	a = m.M
	X = a2
	Y = a3
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 112
	return
q:
	Z = 1
	ba = m.G0
	f = ba - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	a4 = base.I64_extend_i32_u(Z) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a4 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a4 | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1090976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	V = s
	aX = z
C:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if aY&7 != 0 {
		goto k
	}
	W = aY + -8
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	aZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if aZ != 0 {
		goto k
	}
	Fn244(m, b+72)
	a = m.M
k:
	a0 = aX + -1
	if a0 != 0 {
		V = V + 4
		aX = a0
		goto C
	}
	a1 = 1
	if aa == 0 {
		X = a1
		Y = o
		goto j
	}
	a2 = a1
	a3 = o
	goto B
x:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bW = m.G0
	h = bW - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1095548
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bV = m.G0
	E = bV - 16
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(E+15)
	Fn92(m, 1050220, E, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto F
	}
	m.T0[aQ].(func(*base.Module, int32))(m, aO)
	a = m.M
F:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bT == 0 {
		goto d
	}
	aR = aO
	goto z
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto H
	}
	m.T0[aN].(func(*base.Module, int32))(m, aL)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bS == 0 {
		o = l
		goto a
	}
	Fn1868(m, aL)
	a = m.M
	o = l
	goto a
w:
	ah = b + 76
	u = 0
	i = q
	j = t
	c = F
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	G = c & 7
	if G != 0 {
		goto J
	}
	ai = c + -8
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bf + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj == 0 {
		goto l
	}
J:
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bg != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ak = 16
	al = k + ak
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = m.G0
	A = bi - ak
	m.G0 = A
	if bh != 0 {
		goto K
	}
	if d&7 != 0 {
		goto e
	}
	H = d + -8
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	am = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = H
	if am != 0 {
		goto e
	}
	Fn244(m, A+12)
	a = m.M
e:
	m.G0 = A + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq + an
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, b+24, br+(bs+-1)&-8+8, l1)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bu != an {
		goto L
	}
	if G != 0 {
		goto m
	}
	I = c + -8
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if ap != 0 {
		goto m
	}
	Fn244(m, b+108)
	a = m.M
m:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if C == -1 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ar
	if ar != 0 {
		goto f
	}
	Fn1867(m, C)
	a = m.M
f:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	as = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		l = B
		goto n
	}
	bz = m.G0
	D = bz - 16
	m.G0 = D
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+392))
	if J == 0 {
		goto o
	}
	at = J
M:
	K = base.I32_ctz(at)
	au = r + 8 + K*12
	v = au + 4
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	switch bA {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto b
	}
	Fn251(m, v)
	a = m.M
b:
	if K == 31 {
		goto o
	}
	aB = int32(-2) << (uint(K) % 32) & J
	if aB != 0 {
		at = aB
		goto M
	}
o:
	if r == -1 {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aC
	if aC != 0 {
		goto p
	}
	Fn1867(m, r)
	a = m.M
p:
	m.G0 = D + 16
	l = B
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 2 {
		goto G
	}
	if aJ != 0 {
		o = l
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bL == 0 {
		o = l
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1868(m, bM)
	a = m.M
	o = l
	goto a
v:
	if ad != 1 {
		P = 0
		Q = q
		R = t
		goto h
	}
	if F&7 != 0 {
		goto P
	}
	ae = F + -8
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bd + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af == 0 {
		goto l
	}
P:
	ag = 0
	be = m.G0
	g = be - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	a5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a5 | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a5 | base.I64_extend_i32_u(g+12)
	Fn92(m, 1048832, g+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	P = w
	Q = x
	R = y
	goto h
K:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk == 0 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1867(m, bl)
	a = m.M
R:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bm == 0 {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn1867(m, bn)
	a = m.M
S:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bo == 0 {
		goto T
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn1867(m, bp)
	a = m.M
T:
	Fn1867(m, d)
	a = m.M
	goto e
c:
	Fn616(m, b+8, b+40)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bP&1 != 0 {
		u = w
		i = x
		j = y
		c = bO
		goto I
	}
	goto Q
U:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = bN
	x = aH
	y = aI
	goto c
L:
	if B&7 != 2 {
		goto D
	}
	if 7 < uint32(B) {
		goto V
	}
	if G != 0 {
		w = u
		x = i
		y = j
		goto c
	}
	N = c + -8
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if aD != 0 {
		w = u
		x = i
		y = j
		goto c
	}
	Fn244(m, b+108)
	a = m.M
	w = u
	x = i
	y = j
	goto c
O:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto b
	}
	Fn294(m, v)
	a = m.M
	goto b
N:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax&7 != 0 {
		goto b
	}
	L = ax + -8
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	ay = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ay
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	if ay != 0 {
		goto b
	}
	Fn244(m, D+12)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	Fn268(m, b+104, b+108)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bH = Fn291(m, ah)
	a = m.M
	Fn664(m, b+16, bH, bG, aE, c)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bI&1 != 0 {
		goto W
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ + 1
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI != 0 {
		goto U
	}
	l = aH
	goto n
W:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aF&7 != 0 {
		goto g
	}
	O = aF + -8
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	aG = bK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	if aG != 0 {
		goto g
	}
	Fn244(m, b+108)
	a = m.M
	goto g
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, s, o, j, aO, aP, d, aQ, K, aR, e, L, aS, aT, N int32
	var O, p, t, x, q, r, aU, k, P, Q, aV, R, g, aW, aX, S int32
	var T, c, aY, u, y, aZ, U, a0, a1, a2, a3, a4, a5, a6, V, a7 int32
	var W, a8, a9, X, ba, z, bb, Y, bc, Z, l, A, aa, B, ab, bd int32
	var ac, be, ad, v, bf, ae, bg, af, C, bh, ag, bi, ah, ai, n, aj int32
	var bj, bk, ak, al, am, bl, bm, w, h, D, an, ao, E, bn, ap, aq int32
	var ar, bo, as, at, bp, au, av, bq, f, aw, ax, ay, i, az, br, bs int32
	var aA, aB, aC, bt, aD, aE, F, aF, aG, G, bu, aH, aI, H, aJ, aK int32
	var I, J int32
	var aL, bv, bw, bx, aM int64
	aN = m.G0
	b = aN - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(s) < 2 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if j&7 != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if aO == 8 {
		goto q
	}
p:
	aP = m.G0
	d = aP - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1094992
	aQ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1095008
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn254(m, b+72, o)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == -1 {
		h = N
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	p = Fn1865(m, 524)
	a = m.M
	if p == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	t = Fn1865(m, 8)
	a = m.M
	if t == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	if aS == 0 {
		goto t
	}
	x = 0
	q = t
	r = p
u:
	Fn616(m, b+32, b+40)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aU != 1 {
		aw = x
		ax = q
		ay = r
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	P = k & 7
	if P != 0 {
		goto v
	}
	Q = k + -8
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aV + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R == 0 {
		goto h
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aW != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = 16
	T = g + S
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	aY = m.G0
	u = aY - S
	m.G0 = u
	if aX != 0 {
		goto x
	}
	if c&7 != 0 {
		goto b
	}
	y = c + -8
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	U = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = y
	if U != 0 {
		goto b
	}
	Fn244(m, u+12)
	a = m.M
b:
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a6 + V
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.T0[a9].(func(*base.Module, int32, int32, int32))(m, b+24, a7+(a8+-1)&-8+8, l1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ba != V {
		goto y
	}
	if P != 0 {
		goto i
	}
	z = k + -8
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if Y != 0 {
		goto i
	}
	Fn244(m, b+108)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+72)))
	A = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if A == 0 {
		goto j
	}
	aa = A
z:
	B = base.I32_ctz(aa)
	Fn351(m, l+8+B<<4)
	a = m.M
	if B == 31 {
		goto j
	}
	ab = int32(-2) << (uint(B) % 32) & A
	if ab != 0 {
		aa = ab
		goto z
	}
j:
	if l == -1 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ac
	if ac != 0 {
		goto c
	}
	Fn1867(m, l)
	a = m.M
c:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if v == -1 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ae = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ae
	if ae != 0 {
		goto d
	}
	Fn1867(m, v)
	a = m.M
d:
	n = X
A:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 2 {
		goto B
	}
	if aj != 0 {
		h = n
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bj == 0 {
		h = n
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn1868(m, bk)
	a = m.M
	h = n
a:
	D = o
	an = s
C:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if ao&7 != 0 {
		goto k
	}
	E = ao + -8
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = bn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	if ap != 0 {
		goto k
	}
	Fn244(m, b+72)
	a = m.M
k:
	aq = an + -1
	if aq != 0 {
		D = D + 4
		an = aq
		goto C
	}
	ar = 1
	if L != 0 {
		aJ = ar
		aK = h
		goto l
	}
	I = ar
	J = h
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 112
	return
o:
	K = 1
	aR = m.G0
	e = aR - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	aL = base.I64_extend_i32_u(K) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aL | base.I64_extend_i32_u(e+12)
	Fn92(m, 1048832, e+16, 1091008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1868(m, o)
	a = m.M
	I = aJ
	J = aK
	goto m
g:
	i = Fn1865(m, 56)
	a = m.M
	if i == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az == 2 {
		goto E
	}
	if az != 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if br == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aD = bs
F:
	Fn1868(m, aD)
	a = m.M
e:
	aE = i + 8
	F = o
	aF = s
G:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if aG&7 != 0 {
		goto n
	}
	G = aG + -8
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if aH != 0 {
		goto n
	}
	Fn244(m, b+72)
	a = m.M
n:
	aI = aF + -1
	if aI != 0 {
		F = F + 4
		aF = aI
		goto G
	}
	H = 0
	if L == H {
		I = H
		J = aE
		goto m
	}
	aJ = H
	aK = aE
	goto l
t:
	Fn616(m, b+8, b+40)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bo != 1 {
		aw = 0
		ax = t
		ay = p
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as&7 != 0 {
		goto H
	}
	at = as + -8
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bp + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au == 0 {
		goto h
	}
H:
	av = 0
	bq = m.G0
	f = bq - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	aM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aM | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM | base.I64_extend_i32_u(f+12)
	Fn92(m, 1048832, f+16, 1088632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bm = m.G0
	w = bm - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(w+15)
	Fn92(m, 1050220, w, 1088648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1867(m, a1)
	a = m.M
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1867(m, a3)
	a = m.M
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a4 == 0 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1867(m, a5)
	a = m.M
K:
	Fn1867(m, c)
	a = m.M
	goto b
y:
	Fn405(m, b+16, b+72, k, X)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af&7 != 0 {
		goto f
	}
	C = af + -8
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	if ag != 0 {
		goto f
	}
	Fn244(m, b+108)
	a = m.M
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		x = bi
		q = ah
		r = ai
		goto u
	}
	n = ah
	goto A
B:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto L
	}
	m.T0[am].(func(*base.Module, int32))(m, ak)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bl == 0 {
		h = n
		goto a
	}
	Fn1868(m, ak)
	a = m.M
	h = n
	goto a
E:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto M
	}
	m.T0[aC].(func(*base.Module, int32))(m, aA)
	a = m.M
M:
	bt = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bt == 0 {
		goto e
	}
	aD = aA
	goto F
}
func Fn914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b, n, v, S, T, U, V, q, f, g, W, E, e, w, x int32
	var y, X, aK, aL, F, aM, G, Y, Z, aN, z, H, aa, aO, I, aP int32
	var J, aQ, K, r, A, aR, ab, s, aS, L, ac, ad, aT, ae, af, k int32
	var i, ag, N, ah, aU, O, P, ai, aV, Q, aW, aj, ak, aX, al, am int32
	var aY, an, ao, aZ, ap, aq, a0, ar, as, a1, at, au, a2, av, c, B int32
	var aw, a3, a4, C, l, p, ax, t, a5, ay, az, aA, o, R, aB, a6 int32
	var a7, aC, aD, a8, j, aE, a9 int32
	var ba, bb, h, d, aF, bc, u, aG, D, aH, bd, be, bf, aI, bg int64
	_ = a3
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	n = Fn1865(m, 16)
	a = m.M
	if n == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	v = Fn1865(m, 15)
	a = m.M
	if v == 0 {
		goto m
	}
	S = 0
	ba = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(v)+7)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(v))) = bb
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(S)
	T = 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	if U != 0 {
		goto n
	}
	Fn1666(m, b+52, 1088580, 14)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != -1 {
		goto o
	}
	B = 2097152
h:
	*(*int32)(unsafe.Add(a, _consts[20])) = B + 1
	aw = B
p:
	bc = *(*int64)(unsafe.Add(a, _consts[9]))
	u = bc
q:
	if u == -1 {
		goto r
	}
	a3 = 0
	aG = u + 1
	D = *(*int64)(unsafe.Add(a, _consts[9]))
	a4 = base.B2i32(D == u)
	if D == u {
		goto s
	}
	aH = D
t:
	*(*int64)(unsafe.Add(a, _consts[9])) = aH
	if a4 == 0 {
		u = D
		goto q
	}
	C = Fn1641(m, aG, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn1688(m, b+36, b+32)
	a = m.M
	l = Fn1865(m, 24)
	a = m.M
	if l == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	p = Fn1865(m, 24)
	a = m.M
	if p == 0 {
		goto v
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(p))) = be
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	if ax < 0 {
		goto w
	}
	t = Fn1865(m, 12)
	a = m.M
	if t == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1084296
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	Fn1647(m, b+64, aw, t)
	a = m.M
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if a5 == 255 {
		goto y
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + -1
	if ay != 1 {
		goto z
	}
	Fn370(m, b+52)
	a = m.M
z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + -1
	if aA != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+32)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if R == 0 {
		goto i
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aB)
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if a6 == aB {
		goto i
	}
	Fn1867(m, R)
	a = m.M
i:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+32)))
	if a7 == 2 {
		goto A
	}
	if o == -1 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aC + -1
	if aC != 1 {
		goto e
	}
	Fn1867(m, o)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	aD = 8
	a8 = m.G0
	j = a8 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(j))) = 1097155
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1096996
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + aD
	aI = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(aI)%64) | base.I64_extend_i32_u(j+aD)
	aE = 16
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(aE)<<(uint(aI)%64) | base.I64_extend_i32_u(j)
	Fn92(m, 1050157, j+aE, 1097188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn34(m, 1, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	q = b + 64
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto j
	}
	W = g + -7
	if uint32(g) < uint32(W) {
		goto B
	}
	E = W
C:
	e = 0
D:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	x = base.I32_extend8_s(w)
	if x < 0 {
		goto E
	}
	if ((f+3)&-4-f-e)&3 != 0 {
		goto F
	}
	if uint32(E) <= uint32(e) {
		r = e
		goto k
	}
	y = e
G:
	X = f + y
	aK = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if (aK|aL)&-2139062144 != 0 {
		r = y
		goto k
	}
	F = y + 8
	if uint32(F) < uint32(E) {
		y = F
		goto G
	}
	r = F
k:
	if uint32(g) <= uint32(r) {
		s = r
		goto c
	}
	A = r
H:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if aR < 0 {
		s = A
		goto c
	}
	ab = A + 1
	if g != ab {
		A = ab
		goto H
	}
j:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
I:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS != 1 {
		goto J
	}
	c = 2097152
a:
	if V == 0 {
		B = c
		goto h
	}
	Fn1868(m, f)
	a = m.M
	B = c
	goto h
n:
	aw = U + -1
	goto p
B:
	E = 0
	goto C
c:
	if uint32(s) < uint32(g) {
		e = s
		goto D
	}
	goto j
F:
	s = e + 1
	goto c
E:
	h = 1103806595072
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[1]))))
	switch aM + -2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		d = h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = d | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto I
f:
	s = K + 1
	goto c
d:
	J = e + 2
	if uint32(g) <= uint32(J) {
		d = 0
		goto b
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(f+J))))
	if aQ <= -65 {
		K = J
		goto f
	}
	d = 2203318222848
	goto b
N:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f+Z))))
	switch w + -240 {
	case 0:
		goto O
	default:
	case 4:
		goto P
	}
	if 2 < uint32((x+15)&255) {
		d = h
		goto b
	}
	if H < -64 {
		goto g
	}
	d = h
	goto b
Q:
	z = int32(*(*int8)(unsafe.Add(a, uint32(f+Y))))
	switch w + -224 {
	case 0:
		goto R
	default:
	case 13:
		goto S
	}
	if uint32((x+31)&255) < 12 {
		goto T
	}
	if x&-2 != -18 {
		d = h
		goto b
	}
	if z < -64 {
		goto d
	}
	d = h
	goto b
U:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(f+G))))
	if -65 < aN {
		d = h
		goto b
	}
	K = G
	goto f
M:
	Z = e + 1
	if uint32(Z) < uint32(g) {
		goto N
	}
	d = 0
	goto b
L:
	Y = e + 1
	if uint32(Y) < uint32(g) {
		goto Q
	}
	d = 0
	goto b
K:
	G = e + 1
	if uint32(G) < uint32(g) {
		goto U
	}
	d = 0
	goto b
S:
	if -97 < z {
		d = h
		goto b
	}
	goto d
R:
	if z&-32 == -96 {
		goto d
	}
	d = h
	goto b
T:
	if z < -64 {
		goto d
	}
	d = h
	goto b
g:
	aa = e + 2
	if uint32(aa) < uint32(g) {
		goto V
	}
	d = 0
	goto b
P:
	if -113 < H {
		d = h
		goto b
	}
	goto g
O:
	if uint32((H+112)&255) < 48 {
		goto g
	}
	d = h
	goto b
V:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f+aa))))
	if !(aO <= -65) {
		d = 2203318222848
		goto b
	}
	I = e + 3
	if uint32(g) <= uint32(I) {
		d = 0
		goto b
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(f+I))))
	if aP < -64 {
		K = I
		goto f
	}
	d = 3302829850624
	goto b
J:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch ac {
	case 0:
		c = 2097152
		goto a
	case 1:
		goto W
	default:
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ae = aT
X:
	af = base.B2i32(ae&255 == 43)
	k = L + af
	i = ac - af
	if uint32(i) < 9 {
		goto Y
	}
	ag = 0
	N = k
	ah = i
Z:
	aF = base.I64_extend_i32_u(ag) * 10
	if base.I32_wrap_i64(int64(uint64(aF)>>32)) == 0 {
		goto aa
	}
	c = 2097152
	goto a
W:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch ad + -43 {
	case 0, 2:
		c = 2097152
		goto a
	default:
		ae = ad
		goto X
	}
ab:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Q = aV + -48
	if uint32(Q) <= 9 {
		goto ac
	}
	c = 2097152
	goto a
Y:
	if i != 0 {
		goto ab
	}
	c = 0
	goto a
ad:
	c = 2097152
	goto a
aa:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = aU + -48
	if !(uint32(O) <= 9) {
		c = 2097152
		goto a
	}
	P = O + base.I32_wrap_i64(aF)
	if uint32(P) < uint32(O) {
		goto ad
	}
	ai = ah + -1
	if ai == 0 {
		c = P
		goto a
	}
	ag = P
	N = N + 1
	ah = ai
	goto Z
ac:
	if i == 1 {
		c = Q
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aj = aW + -48
	if !(uint32(aj) <= 9) {
		c = 2097152
		goto a
	}
	ak = aj + Q*10
	if i == 2 {
		c = ak
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	al = aX + -48
	if !(uint32(al) <= 9) {
		c = 2097152
		goto a
	}
	am = al + ak*10
	if i == 3 {
		c = am
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	an = aY + -48
	if !(uint32(an) <= 9) {
		c = 2097152
		goto a
	}
	ao = an + am*10
	if i == 4 {
		c = ao
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	ap = aZ + -48
	if !(uint32(ap) <= 9) {
		c = 2097152
		goto a
	}
	aq = ap + ao*10
	if i == 5 {
		c = aq
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	ar = a0 + -48
	if !(uint32(ar) <= 9) {
		c = 2097152
		goto a
	}
	as = ar + aq*10
	if i == 6 {
		c = as
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	at = a1 + -48
	if !(uint32(at) <= 9) {
		c = 2097152
		goto a
	}
	au = at + as*10
	if i == 7 {
		c = au
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	av = a2 + -48
	if 9 < uint32(av) {
		c = 2097152
		goto a
	}
	c = av + au*10
	goto a
s:
	aH = aG
	goto t
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg<<32 | base.I64_extend_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 80
	return
A:
	Fn92(m, 1126164, 121, 1126224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bz, b, x, ar, S, bA, as, at, bB, y, bC, au, av, aw, c, bD int32
	var ax, p, z, ay, bE, az, bF, aA, bG, aB, bH, A, T, U, V, aC int32
	var aD, B, bI, k, aE, bJ, aF, C, bK, d, bL, q, bM, D, aG, bN int32
	var l, aH, aI, aJ, aK, W, aL, bO, E, aM, X, Y, Z, bP, bQ, aN int32
	var bR, bS, aa, aO, aP, aQ, bT, r, ab, s, aR, i, f, bU, bV, aS int32
	var ac, bW, t, F, aT, bX, bY, g, bZ, G, b0, H, n, aU, aV, aW int32
	var b1, b2, aX, ad, aY, b3, aZ, j, b4, a0, ae, b5, a1, af, b6, a2 int32
	var b7, ag, b8, a3, b9, u, a4, ca, cb, e, cc, v, cd, I, a5, ce int32
	var o, a6, a7, a8, a9, ah, ba, cf, J, bb, ai, aj, ak, cg, ch, bc int32
	var ci, cj, al, bd, be, bf, ck, w, cl, cm, cn, am, K, bg, co, bh int32
	var cp, bi, cq, bj, an, bk, bl, cr, bm, bn, L, cs, N, bo, ct, bp int32
	var bq, br, O, bs, bt, ao, cu, bu, bv, cv, ap, cw, bw, cx, P, cy int32
	var h, cz, cA, Q, cB, R int32
	var cC, bx, cD, by, cE, cF, aq, cG, cH, cI, cJ, cK, cL int64
	bz = m.G0
	b = bz - 240
	m.G0 = b
	x = Fn765(m, l1)
	a = m.M
	ar = b + 144
	Fn693(m, ar, l2)
	a = m.M
	Fn799(m, b+16, ar)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	as = bA + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	if as == 0 {
		goto d
	}
	at = b + 192
	bB = m.G0
	y = bB - 16
	m.G0 = y
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bC == 1 {
		aw = 1136436
		goto s
	}
	au = 0
	av = Fn1496(m, 1136436, au)
	a = m.M
	if av == au {
		goto t
	}
	aw = av
s:
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn34(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cB = m.G0
	R = cB - 16
	m.G0 = R
	*(*int64)(unsafe.Add(a, uint32(R))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(R+15)
	Fn92(m, 1050220, R, 1097264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cA = m.G0
	Q = cA - 16
	m.G0 = Q
	*(*int64)(unsafe.Add(a, uint32(Q))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(Q+15)
	Fn92(m, 1050220, Q, 1097248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G0
	h = cy - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 31
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1095424
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1095440
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn34(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	bH = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 17179869184
	cG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	A = l4 << 3
	if l4 != 0 {
		goto B
	}
	B = 4
C:
	if x&7 != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if bI != 5 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2147483647 <= uint32(aE) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+60))
	C = Fn1865(m, 56)
	a = m.M
	if C == 0 {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aF)+776))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 8
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 7
	d = b + 192
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = bL
D:
	if q == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q == bM {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q + 16
	aQ = q
F:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bT + -1
	r = aQ
a:
	if r == 0 {
		goto G
	}
	ab = r
H:
	s = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 2147483647 <= uint32(aR) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR + 1
	i = b + 224
	f = s + 20
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bU&3 + -1 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bV
	cJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cJ
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b1 + -1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aX = Fn265(m, b2, b+224)
	a = m.M
	if aX == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ad&7 != 0 {
		goto L
	}
	aY = ad + -8
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ == 0 {
		goto d
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b4 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = -1
	a0 = j + 16
	ae = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if b5 == ae {
		ag = ae
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1&7 != 0 {
		ag = ae
		goto h
	}
	af = a1 + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	a2 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af
	if a2 != 0 {
		goto N
	}
	Fn244(m, b+236)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = b7 + 1
h:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(a0))) = ad
K:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	a3 = 3
	if b8&a3 != a3 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	u = b9 ^ 3
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 72340172838076673
	if a4 != 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(u+4)))
		Fn1868(m, cb)
		a = m.M
	}
	Fn1868(m, u)
	a = m.M
i:
	e = b + 192
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = cc
O:
	if v == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v == cd {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v + 16
	bf = v
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ck + -1
	w = bf
b:
	if w != 0 {
		ab = w
		goto H
	}
G:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cl != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(b)+196))
		Fn1868(m, cm)
		a = m.M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cn + -1
	if l4 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
k:
	L = b + 144
	cs = m.G0
	N = cs - 16
	m.G0 = N
	bo = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = ct + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto S
	}
	Fn399(m, b+160)
	a = m.M
S:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+24))
	br = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if br == 0 {
		goto T
	}
	O = bq
	bs = br
U:
	bt = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bt&7 != 0 {
		goto l
	}
	ao = bt + -8
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bu
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	if bu != 0 {
		goto l
	}
	Fn244(m, N+12)
	a = m.M
l:
	Fn330(m, O)
	a = m.M
	bv = bs + -1
	if bv != 0 {
		O = O + 16
		bs = bv
		goto U
	}
T:
	cv = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cv == 0 {
		goto V
	}
	Fn1867(m, bq)
	a = m.M
V:
	Fn330(m, b+176)
	a = m.M
	m.G0 = N + 16
	Fn398(m, b+16)
	a = m.M
	ap = x + -8
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	bw = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	if bw != 0 {
		goto W
	}
	Fn244(m, b+16)
	a = m.M
W:
	m.G0 = b + 240
	return
u:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	p = c + 8
	z = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(z) < 63 {
		goto X
	}
	if z != 63 {
		goto Y
	}
	ay = c + 272
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+260)))
	bx = *(*int64)(unsafe.Add(a, uint32(c)+328))
	if bx < 1 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if bE < 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bx + -256
	Fn635(m, ay, p)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 1
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	aq = cD<<32 | cC
n:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(at))) = aq
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto aa
	}
	Fn1497(m, y+12)
	a = m.M
aa:
	m.G0 = y + 16
	goto A
t:
	Fn1657(m, 1108260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aA = 2
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = z + aA
	cF = *(*int64)(unsafe.Add(a, uint32(p+z<<(uint(aA)%32))))
	aq = cF
	goto n
Y:
	az = c + 272
	by = *(*int64)(unsafe.Add(a, uint32(c)+328))
	if by < 1 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if bF < 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = by + -256
	Fn635(m, az, p)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	cE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aq = cE
	goto n
m:
	Fn1500(m, ay, p, 0)
	a = m.M
	goto Z
o:
	Fn1500(m, az, p, 0)
	a = m.M
	goto ab
B:
	T = Fn1865(m, A)
	a = m.M
	if T == 0 {
		goto z
	}
	U = 0
	V = l3
ac:
	aC = 8
	Fn694(m, b+aC, b+16, V)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(T+U))) = cI
	aD = U + aC
	if l4<<3 != aD {
		U = aD
		V = V + 40
		goto ac
	}
	B = T
	goto C
M:
	cx = m.G0
	P = cx - 16
	m.G0 = P
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(P+15)
	Fn92(m, 1050220, P, 1097280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == D {
		r = D
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = aG
	aH = bN
p:
	aI = l << 3
	aJ = aH + aI
	aK = aJ + -4
	W = *(*int32)(unsafe.Add(a, uint32(aK)))
	if W == 0 {
		goto ad
	}
	aL = base.I32_ctz(W)
	*(*int32)(unsafe.Add(a, uint32(aK))) = W & base.I32_rotl(int32(-2), aL)
	bO = *(*int32)(unsafe.Add(a, uint32(aJ+-8)))
	E = bO + aL*24
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 2 {
		goto ae
	}
	switch aM {
	default:
	case 1:
		goto af
	}
	aQ = E + 8
	goto F
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto f
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aN)+776))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != bS {
		goto ag
	}
	Fn404(m, d)
	a = m.M
ag:
	aa = l + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = aO + aI
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN + 8
	if aa == 0 {
		r = D
		goto a
	}
	l = aa
	aH = aO
	goto p
af:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	bP = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z + bQ<<4
	q = Z
	goto D
ad:
	X = l + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	if X == 0 {
		r = D
		goto a
	}
	l = X
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	goto g
c:
	n = Fn1864(m, 16)
	a = m.M
	if n != 0 {
		goto ah
	}
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b0
	cK = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cK
	goto g
J:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = aS ^ 3
	bW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = bW
aj:
	if 4294967293 < uint32(t) {
		goto ak
	}
	F = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if F == t {
		goto al
	}
	aT = F
am:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aT
	if F != t {
		t = F
		goto aj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = aS
	aV = bY
	aW = bX
	goto q
ak:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != 0 {
		goto an
	}
	H = 1
	goto c
al:
	aT = t + 1
	goto am
an:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = Fn1864(m, g)
	a = m.M
	if G == 0 {
		goto ai
	}
	if g == 0 {
		H = G
		goto c
	}
	base.MemoryCopy(m, G, bZ, g)
	H = G
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	aU = n | 3
	aV = H
	aW = g
	goto q
j:
	I = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == I {
		w = I
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = a5
	a6 = ce
r:
	a7 = o << 3
	a8 = a6 + a7
	a9 = a8 + -4
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ah == 0 {
		goto ao
	}
	ba = base.I32_ctz(ah)
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah & base.I32_rotl(int32(-2), ba)
	cf = *(*int32)(unsafe.Add(a, uint32(a8+-8)))
	J = cf + ba*24
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 2 {
		goto ap
	}
	switch bb {
	default:
	case 1:
		goto aq
	}
	bf = J + 8
	goto Q
P:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto j
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bc)+776))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != cj {
		goto ar
	}
	Fn404(m, e)
	a = m.M
ar:
	al = o + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = bd + a7
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(be))) = bc + 8
	if al == 0 {
		w = I
		goto b
	}
	o = al
	a6 = bd
	goto r
aq:
	aj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	cg = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ak + ch<<4
	v = ak
	goto O
ao:
	ai = o + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	if ai == 0 {
		w = I
		goto b
	}
	o = ai
	goto r
R:
	am = Fn1865(m, A)
	a = m.M
	if am == 0 {
		goto v
	}
	K = 0
as:
	bg = B + K
	co = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	cp = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = 8
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	m.T0[cq].(func(*base.Module, int32, int32, int32))(m, b, co+(cp+-1)&-8+bi, b+144)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(am+K))) = cL
	bj = K + bi
	if l4<<3 != bj {
		K = bj
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	an = 0
at:
	bk = B + an
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	cr = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = cr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	if bm != 0 {
		goto au
	}
	Fn367(m, bk)
	a = m.M
au:
	bn = an + 8
	if l4<<3 != bn {
		an = bn
		goto at
	}
	Fn1868(m, B)
	a = m.M
	goto k
	goto k
}
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, j, k, E, l, F, G, H, n, o, p, d, g, h, e int32
	var f, I, q, J, K, L, N, r, s, t, u, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var v, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, w, x, y, aD, aE, aF, i, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, z, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, c, A, B, bb int32
	var bc, bd, be, C int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	D = m.G0
	b = D - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	E = *(*int32)(unsafe.Add(a, uint32(j+4)))
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 1070668, l)
	a = m.M
	if k == 0 {
		B = n
		goto f
	}
	o = n
	p = k << 6
	d = E
	g = 0
g:
	h = 1
	if o&h != 0 {
		c = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if I&128 != 0 {
		goto h
	}
	if g&1 != 0 {
		goto i
	}
	w = e
	x = f
j:
	y = 0
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, x, 1, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if aE == y {
		goto k
	}
	c = 1
a:
	A = p + -64
	if A != 0 {
		o = c
		p = A
		d = d + 64
		g = h
		goto g
	}
	B = c
f:
	if B != 0 {
		C = l
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, bb, 1069015, 1)
	a = m.M
	C = be
l:
	m.G0 = b + 80
	return C
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, 1069007, 2)
	a = m.M
	c = aC
	goto a
b:
	c = 1
	goto a
c:
	v = d + 24
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if aj&128 != 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 1069000, 2)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = Fn939(m, v, b+28)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, 1069011, 2)
	a = m.M
	if ac != 0 {
		goto b
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ad)
	bg = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1069424
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	ae = Fn941(m, b+44, b+64)
	a = m.M
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 1069007, 2)
	a = m.M
	if ai != 0 {
		goto b
	}
	goto c
i:
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069000, 2)
	a = m.M
	if W != 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = X
	x = Y
	goto j
h:
	if g&1 != 0 {
		r = e
		s = f
		goto p
	}
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, f, 1069014, q)
	a = m.M
	if K != 0 {
		c = q
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = L
	s = N
p:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1069424
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	u = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	O = Fn103(m, u, t, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if P&128 != 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 1069010, 1)
	a = m.M
	if T != 0 {
		goto b
	}
	U = Fn941(m, b+44, b+28)
	a = m.M
	if U == 0 {
		goto c
	}
	goto b
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, 1069009, 1)
	a = m.M
	if ay == 0 {
		goto m
	}
	goto b
n:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ap)
	bi = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1069424
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 63
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 48
	aq = Fn939(m, v, b+64)
	a = m.M
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 1069007, 2)
	a = m.M
	if au != 0 {
		goto b
	}
	goto d
k:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto q
	}
	i = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, aG, 1069010, i)
	a = m.M
	if aJ != 0 {
		c = i
		goto a
	}
	aK = Fn941(m, b+48, l1)
	a = m.M
	if aK != 0 {
		c = i
		goto a
	}
r:
	z = d + 24
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aV&128 != 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, aW, 1069000, 2)
	a = m.M
	if aZ == 0 {
		goto t
	}
	c = 1
	goto a
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, aL, 1069011, 2)
	a = m.M
	if aO != 0 {
		c = 1
		goto a
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1069424
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	aQ = Fn941(m, b+48, b+64)
	a = m.M
	if aQ != 0 {
		c = 1
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 1069007, 2)
	a = m.M
	if aU == 0 {
		goto r
	}
	c = 1
	goto a
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 1069009, 1)
	a = m.M
	c = ba
	goto a
t:
	a6 = Fn939(m, z, l1)
	a = m.M
	if a6 != 0 {
		c = 1
		goto a
	}
	goto e
s:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1069424
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 28
	a1 = Fn939(m, z, b+64)
	a = m.M
	if a1 != 0 {
		c = 1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, 1069007, 2)
	a = m.M
	if a5 == 0 {
		goto e
	}
	c = 1
	goto a
}
func Fn952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, aW, b, aX, c, W, aY, X, n, aZ, Y, o, p, e, B, Z int32
	var a0, a1, a2, a3, s, a4, aa, ab, ac, C, D, E, F, ad, ae, a5 int32
	var t, a6, a7, a8, a9, ba, af, bb, bc, bd, ag, be, ah, G, bf, ai int32
	var H, bg, aj, ak, al, am, an, ao, ap, u, aq, ar, as, at, d, I int32
	var au, J, bh, K, v, av, bi, aw, bj, bk, bl, bm, ax, bn, bo, bp int32
	var bq, br, bs, i, j, ay, az, L, w, bt, aA, bu, aB, bv, aC, N int32
	var bw, O, P, aD, Q, R, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, k, S, q, aE, aF, bJ, aG, bK, aH, bL, bM, bN, bO, bP int32
	var bQ, f, T, x, aI, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, g, aJ, y, z, A, l, h, aK, b3, aL, aM, b4, aN, aO, b5 int32
	var aP, aQ, b6, aR, aS, b7, aT, U, aU, b8, b9, ca, cb, V int32
	var aV, cc, cd, ce, cf, cg, ch, ci, cj int64
	r = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	n = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, 1070668, 1)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aZ {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = c
	ac = c + 12
	C = a3
m:
	al = ab
	am = r
	an = ac
	ao = 0
	ap = C
	u = C
	aq = r
	ar = r
	as = r
n:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(d) < uint32(I) {
		goto o
	}
	l = at
	h = n
a:
	if l == 0 {
		U = h
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	if aL != 0 {
		goto p
	}
	Fn245(m, b)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto q
	}
	Fn245(m, b+4)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto r
	}
	Fn338(m, b+8)
	a = m.M
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto s
	}
	Fn245(m, b+12)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto t
	}
	Fn245(m, b+16)
	a = m.M
t:
	if h&1 != 0 {
		V = 1
		goto j
	}
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, b8, 1069015, 1)
	a = m.M
	V = cb
j:
	m.G0 = b + 96
	return V
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+264))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+268))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+264))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+268))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	af = ba + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = bd + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = be + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = bf + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	if ai == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = bg + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	if aj == 0 {
		goto b
	}
	ak = a7 - a6 + (a9 - a8)
	al = H
	am = t + ak
	an = o
	ao = p
	ap = e
	u = bc
	aq = G
	ar = ak
	as = bb
	goto n
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+264))
	F = 2
	ad = *(*int32)(unsafe.Add(a, uint32(D)+268))
	if ad == E {
		goto w
	}
	ae = D + E<<(uint(F)%32) + ad<<(uint(F)%32) + (E^-1)<<(uint(F)%32) + 8
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = a5
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+268))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+264))
	ab = s
	ac = s + aa<<2 + 8
	C = a4 - aa
	goto m
l:
	Y = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	switch B - base.B2i32(B != Y) {
	default:
	case 1:
		goto y
	case 2:
		t = Y
		goto c
	}
	if B&1 != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = a2
	goto c
y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)+268))
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+264))
	t = a0 - a1
	goto c
w:
	ae = 1092152
	goto x
i:
	aU = 1
	if U&aU != 0 {
		V = aU
		goto j
	}
	goto u
o:
	if at == 0 {
		goto z
	}
	au = 1
	J = Fn411(m, b, d)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = bh + au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 0 {
		goto A
	}
	l = v
	h = n
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y + 1
	l = z
	h = A
	goto a
z:
	S = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d) < uint32(q) {
		goto B
	}
	y = d
	z = S
	A = n
	goto d
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n != 0 {
		i = au
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bi&128 == 0 {
		goto C
	}
	aw = 1
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, bj, 1069014, aw)
	a = m.M
	if bm != 0 {
		i = aw
		goto e
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1069424
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 79
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 64
	bn = Fn932(m, J, b+80)
	a = m.M
	if bn != 0 {
		i = ax
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, 1069007, 2)
	a = m.M
	i = br
e:
	if uint32(av) <= uint32(K) {
		l = v
		h = i
		goto a
	}
	j = K
	ay = av
	az = v
	L = v
	w = i
D:
	if az != 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bt) <= uint32(j) {
		y = j
		z = L
		A = w
		goto d
	}
	aA = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = aA
	P = ay
	aD = 0
	Q = L
	R = bu + j<<2
F:
	if w&1 == 0 {
		goto G
	}
	k = 1
f:
	if uint32(O) < uint32(P) {
		j = O
		ay = P
		az = aD
		L = Q
		w = k
		goto D
	}
	l = Q
	h = k
	goto a
C:
	bs = Fn932(m, J, l1)
	a = m.M
	i = bs
	goto e
E:
	aB = Fn411(m, b, j)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aC = bv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB == 0 {
		l = N
		h = w
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O = aC
	P = bw
	aD = N
	Q = N
	R = aB
	goto F
G:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bx&128 == 0 {
		goto H
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1069424
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 79
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 64
	bz = Fn932(m, R, b+80)
	a = m.M
	if bz == 0 {
		goto I
	}
	k = 1
	goto f
H:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, bE, 1069000, 2)
	a = m.M
	if bH != 0 {
		k = 1
		goto f
	}
	bI = Fn932(m, R, l1)
	a = m.M
	k = bI
	goto f
I:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bA, 1069007, 2)
	a = m.M
	k = bD
	goto f
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		f = 1
		goto g
	}
	aF = aE + d<<2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bJ&128 == 0 {
		goto J
	}
	aG = 1
	bK = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, 1069014, aG)
	a = m.M
	if bK != 0 {
		f = aG
		goto g
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1069424
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 79
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 64
	bL = Fn932(m, aF, b+80)
	a = m.M
	if bL != 0 {
		f = aH
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, bM, 1069007, 2)
	a = m.M
	f = bP
g:
	if d == I+-1 {
		U = f
		goto i
	}
	if d+1 != q {
		goto K
	}
	y = q
	z = S
	A = f
	goto d
J:
	bQ = Fn932(m, aF, l1)
	a = m.M
	f = bQ
	goto g
K:
	T = d
	x = d<<2 + aE + 4
	aI = f
L:
	if aI&1 == 0 {
		goto M
	}
	g = 1
h:
	if I+-2 == T {
		U = g
		goto i
	}
	aJ = T + 1
	if q+-1 != aJ {
		T = aJ
		x = x + 4
		aI = g
		goto L
	}
	y = q
	z = S
	A = g
	goto d
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bR&128 == 0 {
		goto N
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1069424
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 79
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 64
	bT = Fn932(m, x, b+80)
	a = m.M
	if bT == 0 {
		goto O
	}
	g = 1
	goto h
N:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, bY, 1069000, 2)
	a = m.M
	if b1 != 0 {
		g = 1
		goto h
	}
	b2 = Fn932(m, x, l1)
	a = m.M
	g = b2
	goto h
O:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, bU, 1069007, 2)
	a = m.M
	g = bX
	goto h
}
func Fn1039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bk, b, r, A, P, aw, Q, ax, R, ay, S, T, az, bl, bm, aA int32
	var e, B, bn, p, bo, aB, aC, U, C, j, bp, aD, bq, br, s, t int32
	var u, v, aE, aF, bs, aG, aH, V, W, X, Y, Z, aa, ab, bt, aI int32
	var bu, k, bv, ac, bw, i, c, bx, by, w, x, aJ, aK, aL, ad, ae int32
	var af, aM, bz, aN, aO, ag, ah, bA, aP, D, aQ, bB, aR, bC, E, aS int32
	var f, F, G, aT, aU, bD, ai, bE, bF, H, bG, bH, I, bI, l, bJ int32
	var aV, bK, aW, q, aX, d, bL, bM, y, z, aY, aZ, aj, a0, ak, al int32
	var a1, bN, a2, a3, am, a4, a5, bO, a6, bP, J, o, a7, an, ao, a8 int32
	var a9, ap, bQ, ba, bb, bR, bc, K, bd, bS, be, bT, L, g, N, O int32
	var aq, bf, bg, bU, bV, n, bW, ar, as, bX, at, au, bY, bh, bZ, h int32
	var b0, bi, bj, av int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	bk = m.G0
	b = bk - 592
	m.G0 = b
	if l1 != 0 {
		goto s
	}
	av = 0
h:
	m.G0 = b + 592
	return av
s:
	r = b + 332
	A = b + 24 | 4
	P = l1
t:
	Fn930(m, b+12, l0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == -1 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if ax == R {
		goto i
	}
	ay = 0
	S = Q
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	switch ay {
	default:
	case 1:
		goto w
	case 2:
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(aA) <= 5 {
		ac = aA
		goto k
	}
x:
	e = b + 24
	B = 0
	bn = m.G0
	p = bn - 272
	m.G0 = p
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bo {
	default:
	case 1:
		goto y
	case 2:
		goto l
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(p)+264)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+268)) = aC
	U = aC << 2
	if U == aB {
		goto z
	}
	base.MemoryCopy(m, p+8, b+36, U)
z:
	C = Fn1864(m, 272)
	a = m.M
	if C != 0 {
		goto A
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	av = P
	goto h
m:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if aw != 0 {
		Fn1868(m, Q)
		a = m.M
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r))) = b5
	h = Fn1865(m, 56)
	a = m.M
	if h == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 17179869185
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = ca
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b0
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = h
	Fn244(m, b+328)
	a = m.M
	bj = P + -1
	if bj != 0 {
		P = bj
		goto t
	}
	av = bi
	goto h
b:
	bh = S + 4
	if bh == Q+ax<<2 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = bZ
	S = bh
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(f+au<<2))) = T
	bY = *(*int32)(unsafe.Add(a, uint32(f)+260))
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = bY + 1
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+260)) = at
	au = at
	goto c
a:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aV != -1 {
		goto B
	}
	bK = m.G0
	aW = 16
	q = bK - aW
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(q))) = 1093012
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(aW)<<32 | base.I64_extend_i32_u(q)
	Fn92(m, 1050220, q+8, 1094044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bI = m.G0
	l = bI - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1092716
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn1631(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+264))
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+268))
	if bF != 64 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bG = *(*int32)(unsafe.Add(a, uint32(H)+264))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+268))
	if bG == bH {
		goto a
	}
	I = Fn1865(m, 272)
	a = m.M
	if I == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(I)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	Fn750(m, A, 1, H)
	a = m.M
	goto a
d:
	bw = m.G0
	i = bw - 528
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != 1 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if by != 1 {
		goto F
	}
	aS = c
G:
	m.G0 = i + 528
	f = aS + 8
	F = *(*int32)(unsafe.Add(a, uint32(f)+260))
	G = *(*int32)(unsafe.Add(a, uint32(f)+256))
	if G != 0 {
		goto H
	}
	if F == 64 {
		goto D
	}
H:
	if G == F {
		goto I
	}
	if F != 64 {
		au = F
		goto c
	}
	if G == 64 {
		at = 0
		goto n
	}
	aT = G << 2
	aU = 256 - aT
	if aU == 0 {
		goto J
	}
	base.MemoryCopy(m, f, f+aT, aU)
J:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+256))
	at = 64 - bD
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(b+36+ac<<2))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 1
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(az)+264))
	if bl != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(az)+268))
	if bm != 64 {
		goto d
	}
	goto x
K:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bt {
	default:
	case 1:
		goto d
	case 2:
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(aI) < 6 {
		ac = aI
		goto k
	}
	bu = m.G0
	k = bu - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1092156
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1092196
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn1631(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = p + 272
	goto K
e:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	goto l
P:
	aF = br - bq
	*(*int64)(unsafe.Add(a, uint32(v)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = 2
	if aG != 0 {
		V = j
		W = s
		X = aH
		Y = aF
		Z = t
		aa = u
		ab = v
		goto e
	}
	Fn245(m, b+28)
	a = m.M
	V = j
	W = s
	X = aH
	Y = aF
	Z = t
	aa = u
	ab = v
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967297
	aE = 8
	base.MemoryCopy(m, C+aE, p+aE, int32(264))
	V = U
	W = C
	X = 1
	Y = B
	Z = B
	aa = B
	ab = B
	goto e
y:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = bp + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+264))
	br = *(*int32)(unsafe.Add(a, uint32(j)+268))
	s = Fn1864(m, 272)
	a = m.M
	if s == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(s)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	t = Fn1864(m, 20)
	a = m.M
	if t == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	*(*int64)(unsafe.Add(a, uint32(t))) = 4294967297
	u = Fn1864(m, 272)
	a = m.M
	if u == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(u)+264)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967297
	v = Fn1864(m, 272)
	a = m.M
	if v != 0 {
		goto P
	}
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn34(m, 4, 272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn34(m, 4, 272)
	a = m.M
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = E
	aS = E
	goto G
F:
	D = Fn1864(m, 272)
	a = m.M
	if D == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 4294967297
	aQ = 8
	base.MemoryCopy(m, D+aQ, c+aQ, int32(264))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + aR
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC + aR
	E = D
	goto f
E:
	w = Fn1864(m, 272)
	a = m.M
	if w == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967297
	x = *(*int32)(unsafe.Add(a, uint32(c)+264))
	*(*int32)(unsafe.Add(a, uint32(i)+524)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+520)) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if uint32(aJ) <= uint32(x) {
		goto S
	}
	aK = x << 2
	aL = x
	ad = i + 264 + aK
	ae = aK + c + 8
T:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af&7 != 0 {
		goto U
	}
	aM = af + -8
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = bz + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN == 0 {
		goto o
	}
U:
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	aO = 4
	ag = aL + 1
	*(*int32)(unsafe.Add(a, uint32(i)+524)) = ag
	if aJ != ag {
		aL = ag
		ad = ad + aO
		ae = ae + aO
		goto T
	}
S:
	ah = 264
	base.MemoryCopy(m, i, i+ah, ah)
	base.MemoryCopy(m, w+8, i, ah)
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		E = w
		goto f
	}
	Fn245(m, A)
	a = m.M
	E = w
	goto f
I:
	*(*int64)(unsafe.Add(a, uint32(f)+256)) = 0
	au = 0
	goto c
B:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + aX
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL != aX {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bM != 1 {
		goto W
	}
	g = d
X:
	N = *(*int32)(unsafe.Add(a, uint32(g)+268))
	O = *(*int32)(unsafe.Add(a, uint32(g)+264))
	if O != 0 {
		goto Y
	}
	if N == 64 {
		goto Z
	}
Y:
	aq = g + 8
	if O == N {
		goto aa
	}
	if N != 64 {
		as = N
		goto p
	}
	if O == 64 {
		ar = 0
		goto ab
	}
	bf = O << 2
	bg = 256 - bf
	if bg == 0 {
		goto ac
	}
	base.MemoryCopy(m, aq, aq+bf, bg)
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+264))
	ar = 64 - bU
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = ar
	as = ar
p:
	*(*int32)(unsafe.Add(a, uint32(aq+as<<2))) = T
	bX = *(*int32)(unsafe.Add(a, uint32(g)+268))
	*(*int32)(unsafe.Add(a, uint32(g)+268)) = bX + 1
	goto b
Z:
	bV = m.G0
	n = bV - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1092716
	bW = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1092760
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	g = L
	goto X
W:
	K = Fn1865(m, 272)
	a = m.M
	if K == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 4294967297
	bd = 8
	base.MemoryCopy(m, K+bd, d+bd, int32(264))
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	be = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS + be
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bT + be
	L = K
	goto g
V:
	y = Fn1865(m, 272)
	a = m.M
	if y == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = z
	aY = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if uint32(aY) <= uint32(z) {
		goto ag
	}
	aZ = z << 2
	aj = d + aZ + 8
	a0 = z
	ak = b + 328 + aZ
ah:
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	if al&7 != 0 {
		goto ai
	}
	a1 = al + -8
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bN + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if a2 == 0 {
		goto ae
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	a3 = 4
	am = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = am
	if aY != am {
		aj = aj + a3
		a0 = am
		ak = ak + a3
		goto ah
	}
ag:
	a4 = b + 64
	a5 = 264
	base.MemoryCopy(m, a4, b+328, a5)
	base.MemoryCopy(m, y+8, a4, a5)
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		L = y
		goto g
	}
	bP = m.G0
	J = bP - 16
	m.G0 = J
	o = *(*int32)(unsafe.Add(a, uint32(b+44)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+268))
	an = *(*int32)(unsafe.Add(a, uint32(o)+264))
	if a7 == an {
		goto aj
	}
	ao = o + an<<2 + 8
	a8 = a7 - an
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if a9&7 != 0 {
		goto q
	}
	ap = a9 + -8
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	ba = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	if ba != 0 {
		goto q
	}
	Fn244(m, J+12)
	a = m.M
q:
	bb = a8 + -1
	if bb != 0 {
		ao = ao + 4
		a8 = bb
		goto ak
	}
aj:
	if o == -1 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bc = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bc
	if bc != 0 {
		goto r
	}
	Fn1867(m, o)
	a = m.M
r:
	m.G0 = J + 16
	L = y
	goto g
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = 0
	as = 0
	goto p
	goto m
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bb, p, h, b, z, d, ag, ah, A, B, ai, q, C, bc, D, bd int32
	var E, F, aj, ak, r, G, al, be, am, k, an, H, I, ao, J, ap int32
	var bf, bg, aq, K, ar, L, N, as, at, au, av, bh, bi, O, aw, ax int32
	var P, Q, ay, az, R, S, bj, T, bk, U, V, aA, aB, s, W, aC int32
	var bl, aD, t, aE, aF, e, i, l, X, aG, aH, bm, Y, Z, aI, aJ int32
	var u, aK, bn, aa, aL, bo, aM, aN, aO, aP, aQ, v, w, bp, c, x int32
	var bq, br, f, ab, aR, bs, aS, ac, bt, bu, bv, bw, bx, aT, n, aU int32
	var by, ad, aV, aW, aX, j, aY, aZ, ae, bz, a0, bA, y, a1, a2, a3 int32
	var g, bB, a4, bC, o, a5, bD, bE, a6, af, bF, a7, a8, bG, a9 int32
	var ba, bH, bI, bJ int64
	bb = m.G0
	p = bb - 16
	m.G0 = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto w
	}
	x = 0
x:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != bq {
		aT = h
		goto g
	}
	br = m.G0
	f = br - 16
	m.G0 = f
	ab = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = aR << 1
	if uint32(ab) < uint32(aS) {
		goto y
	}
	ac = ab
z:
	Fn433(m, f+ab, aR, bs, ac, 8, 24)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bt != 1 {
		goto A
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27(m, bu, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if b != 1 {
		goto B
	}
	e = 0
	i = z
a:
	l = h + e*24
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if X != 0 {
		goto C
	}
	if i&1 == 0 {
		goto h
	}
D:
	v = 0
c:
	w = e + v
E:
	if uint32(w) <= uint32(b) {
		x = w
		goto x
	}
	bp = m.G0
	c = bp - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	ba = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ba | base.I64_extend_i32_u(c+8)
	Fn92(m, 1060893, c+16, 1101236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l3&255) < 3 {
		goto F
	}
	ag = d << 4
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z&1 != 0 {
		goto G
	}
	A = 0
	B = b
H:
	ai = int32(uint32(B) >> 1)
	q = ai + A
	C = h + q*24
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	if bc != 0 {
		k = q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if D != 0 {
		goto I
	}
	r = 1
i:
	if d == 0 {
		goto j
	}
	G = ah + 8
	al = ag
J:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if be != 0 {
		goto K
	}
	am = al + -16
	if am == 0 {
		goto j
	}
	G = G + 16
	al = am
	goto J
G:
	P = 0
	Q = b
L:
	ay = 1
	az = int32(uint32(Q) >> (uint(ay) % 32))
	R = az + P
	S = h + R*24
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(S)+20)))
	if bj != ay {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if T != 0 {
		goto M
	}
	s = 1
k:
	if d == 0 {
		goto l
	}
	W = ah + 8
	aC = ag
N:
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if bl != 0 {
		goto O
	}
	aD = aC + -16
	if aD == 0 {
		goto l
	}
	W = W + 16
	aC = aD
	goto N
F:
	if z&1 != 0 {
		goto P
	}
	H = 0
	I = b
Q:
	ao = int32(uint32(I) >> 1)
	J = ao + H
	ap = h + J*24
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+20)))
	if bf == 0 {
		goto R
	}
	K = J
S:
	ar = I - ao
	if 1 < uint32(ar) {
		H = K
		I = ar
		goto Q
	}
	e = K
	i = 0
	goto a
T:
	e = k
	i = 0
	goto a
b:
	an = B - ai
	if 1 < uint32(an) {
		A = k
		B = an
		goto H
	}
	goto T
I:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = D<<4 + -16
	F = bd + 8
U:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = base.B2i32(aj == 0)
	if aj != 0 {
		r = ak
		goto i
	}
	if E != 0 {
		E = E + -16
		F = F + 16
		goto U
	}
	r = ak
	goto i
m:
	k = A
	goto b
n:
	if uint32(d) <= uint32(D) {
		k = q
		goto b
	}
	goto m
j:
	if r == 0 {
		k = q
		goto b
	}
	goto n
K:
	if r != 0 {
		goto m
	}
	goto n
P:
	L = b
	N = 0
V:
	as = 1
	at = int32(uint32(L) >> (uint(as) % 32))
	au = at + N
	av = h + au*24
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(av)+20)))
	if bh != as {
		goto W
	}
	bi = *(*int32)(unsafe.Add(a, uint32(av+16)))
	if uint32(bi) <= uint32(d) {
		O = au
		goto X
	}
W:
	O = N
X:
	aw = 1
	ax = L - at
	if uint32(aw) < uint32(ax) {
		L = ax
		N = O
		goto V
	}
	e = O
	i = aw
	goto a
R:
	bg = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	if uint32(bg) < uint32(d) {
		goto Y
	}
	aq = J
Z:
	K = aq
	goto S
Y:
	aq = H
	goto Z
aa:
	e = t
	i = aE
	goto a
e:
	aE = 1
	aF = Q - az
	if uint32(aE) < uint32(aF) {
		P = t
		Q = aF
		goto L
	}
	goto aa
d:
	t = P
	goto e
M:
	bk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = T<<4 + -16
	V = bk + 8
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	aB = base.B2i32(aA == 0)
	if aA != 0 {
		s = aB
		goto k
	}
	if U != 0 {
		U = U + -16
		V = V + 16
		goto ab
	}
	s = aB
	goto k
o:
	if uint32(T) <= uint32(d) {
		t = R
		goto e
	}
	goto d
l:
	if s == 0 {
		t = R
		goto e
	}
	goto o
O:
	if s != 0 {
		goto d
	}
	goto o
f:
	if X != 0 {
		goto ac
	}
	aN = l1
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	if X != 0 {
		goto ae
	}
	aP = l
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	if aO == aQ {
		w = e
		goto E
	}
	v = base.B2i32(uint32(aO) < uint32(aQ))
	goto c
p:
	if u != 0 {
		goto f
	}
	v = 1
	goto c
h:
	if uint32(l3&255) < 3 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aH != 0 {
		goto ag
	}
	u = 1
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aK == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = bn + 8
	aL = aK << 4
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bo != 0 {
		goto ai
	}
	aM = aL + -16
	if aM == 0 {
		goto p
	}
	aa = aa + 16
	aL = aM
	goto ah
C:
	aG = 1
	if i&aG == 0 {
		v = aG
		goto c
	}
	goto h
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = aH<<4 + -16
	Z = bm + 8
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	aJ = base.B2i32(aI == 0)
	if aI != 0 {
		u = aJ
		goto q
	}
	if Y != 0 {
		Y = Y + -16
		Z = Z + 16
		goto aj
	}
	u = aJ
	goto q
ai:
	if u == 0 {
		goto f
	}
	goto D
ac:
	aN = l
	goto ad
ae:
	aP = l1
	goto af
g:
	n = aT + x*24
	if uint32(b) <= uint32(x) {
		goto r
	}
	aU = (b - x) * 24
	if aU == 0 {
		goto r
	}
	base.MemoryCopy(m, n+24, n, aU)
r:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	if uint32(b) < uint32(l2) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = by + b*24
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if aV == -1 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if aX == 0 {
		goto ak
	}
	j = aW
	aY = aX
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aZ&7 != 0 {
		goto t
	}
	ae = aZ + -8
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ae
	bz = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	if a0 != 0 {
		goto t
	}
	Fn244(m, p+12)
	a = m.M
t:
	bA = m.G0
	y = bA - 16
	m.G0 = y
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a2 == 0 {
		goto am
	}
	a3 = a2
	g = a1
an:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a4 = 3
	if bB&a4 != a4 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16843009
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = 72340172838076673
	o = bC ^ 3
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a5 + -1
	if a5 != 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if bD == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn1867(m, bE)
	a = m.M
ao:
	Fn1867(m, o)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a6&7 != 0 {
		goto v
	}
	af = a6 + -8
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = af
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	a7 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a7
	if a7 != 0 {
		goto v
	}
	Fn244(m, y+12)
	a = m.M
v:
	a8 = a3 + -1
	if a8 != 0 {
		a3 = a8
		g = g + 16
		goto an
	}
am:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG == 0 {
		goto ap
	}
	Fn1867(m, a1)
	a = m.M
ap:
	m.G0 = y + 16
	a9 = aY + -1
	if a9 != 0 {
		j = j + 16
		aY = a9
		goto al
	}
ak:
	if aV != 0 {
		Fn1868(m, aW)
		a = m.M
	}
s:
	m.G0 = p + 16
	return
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = bx
	goto g
y:
	ac = aS
	goto z
A:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bw
	m.G0 = f + 16
	goto aq
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, aa, ab, s, ac, i, t, ad, u, v, w, g, ae, x, y int32
	var j, k, af, ag, z, A, ah, l, f, ai, aj, ak, al, B, am, C int32
	var an, D, ao, c, E, n, F, o, e, G, H, ap, p, q, I, J int32
	var r, aq, ar, as, at, au, K, L, av, N, O, P, Q, R, S, aw int32
	var ax, T, ay, az, U, aA, d, V int32
	var aB, aC, aD, h, W, X, aE, aF, aG, aH, aI, aJ, aK, aL, aM, Y int64
	Z = m.G0
	b = Z - 224
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if aa != -1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if s == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = ac + 8
	t = s << 4
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad != 0 {
		goto i
	}
	u = t + -16
	if u == 0 {
		goto b
	}
	i = i + 16
	t = u
	goto h
j:
	aA = m.G0
	d = aA - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 223
	Y = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(Y)%64) | base.I64_extend_i32_u(d+8)
	V = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(V)<<(uint(Y)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+V, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + -1
	if T != 1 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ay == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1867(m, az)
	a = m.M
k:
	if l1 == -1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U + -1
	if U != 1 {
		goto a
	}
	Fn1867(m, l1)
	a = m.M
a:
	m.G0 = b + 224
	return
d:
	if g == 0 {
		Q = 0
		goto l
	}
	o = 0
	e = k
m:
	aE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if H == G {
		r = G
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = H<<4 + -16
	q = ap + 8
n:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = base.B2i32(I != 0)
	if I != 0 {
		r = J
		goto e
	}
	if p != 0 {
		p = p + -16
		q = q + 16
		goto n
	}
	r = J
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	aH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 208
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = Fn117(m, b+8, ar, as)
	a = m.M
	if at != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	aI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 17179869184
	K = b + 8
	Fn759(m, K, b+184, b+168, b+208)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(r)
	L = 1
	av = aq ^ L
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	N = 160
	base.MemoryCopy(m, n+o*N, K, N)
	O = o + L
	P = e + 24
	if P != k+g*24 {
		o = O
		e = P
		goto m
	}
	Q = O
l:
	R = l2 + 44
	S = l2 + 32
	if ag != 0 {
		Fn1868(m, k)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = aB
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aL
	aw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ax
	aM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aM
	goto c
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	l = Fn1865(m, 4)
	a = m.M
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	f = Fn1865(m, 160)
	a = m.M
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 208
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = Fn117(m, b+8, ai, aj)
	a = m.M
	if ak != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	B = b + 8
	Fn759(m, B, l2, b+168, l2+32)
	a = m.M
	base.MemoryCopy(m, f, B, int32(144))
	*(*uint8)(unsafe.Add(a, uint32(f)+153)) = uint8(A)
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(f)+144)) = aC
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	an = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h
	W = 17179869184
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = W
	goto c
b:
	A = base.B2i32(ab != 0)
	goto f
g:
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if ae != v {
		y = v
		goto r
	}
	if w != 0 {
		goto s
	}
	x = 0
t:
	y = x
r:
	j = g * 160
	if uint32(g) <= 13421772 {
		goto u
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	A = 1
	goto f
s:
	x = 2
	goto t
u:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if j == 0 {
		n = 8
		F = 0
		goto d
	}
	z = Fn1865(m, j)
	a = m.M
	if z != 0 {
		n = z
		F = g
		goto d
	}
	Fn34(m, 8, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ao = m.G0
	c = ao - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 223
	X = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(X)%64) | base.I64_extend_i32_u(c+8)
	E = 16
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(E)<<(uint(X)%64) | base.I64_extend_i32_u(c)
	Fn92(m, 1050157, c+E, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1632(m, 160, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	D = 4
	Fn1632(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, b, I, bh, ac, f, J, bi, z, A, bj, l, ad, bk, ae, K int32
	var bl, bm, bn, bo, bp, L, af, ag, ah, B, c, ai, bq, aj, ak, al int32
	var am, an, ao, br, ap, N, aq, ar, O, bs, C, bt, as, at, au, bu int32
	var bv, bw, d, av, P, aw, n, Q, R, bx, o, p, u, ax, by, bz int32
	var ay, S, az, D, aA, q, aB, aC, v, bA, r, E, F, bB, aD, aE int32
	var g, aF, aG, bC, j, s, aH, aI, w, bD, t, G, H, bE, aJ, aK int32
	var h, aL, aM, bF, k, bG, T, aN, bH, bI, i, aO, aP, aQ, U, aR int32
	var bJ, bK, bL, bM, bN, bO, bP, aS, aT, aU, aV, bQ, aW, aX, aY, aZ int32
	var a0, a1, a2, bR, a3, a4, a5, bS, e, a6, bT, x, a7, bU, y, a8 int32
	var V, a9, ba, bb, bV, bW, W, X, Y, Z, bX, bY, bc, aa, bd, be int64
	var bf, bZ, b0, b1, b2, ab int64
	_, _ = bu, bz
	bg = m.G0
	b = bg - 160
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bh = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bh)
	base.MemoryCopy(m, b+8, l1, int32(88))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac + 1
	if ac < 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J != bi {
		goto g
	}
	z = 4
	A = f + z
	bj = m.G0
	l = bj - 16
	m.G0 = l
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = ad << 1
	if uint32(z) < uint32(ae) {
		goto n
	}
	K = z
o:
	Fn1145(m, l+z, ad, bk, K, 4, 12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bl != 1 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn80(m, 1070412, 43, 1105520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn80(m, 1070412, 43, 1105488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bU = m.G0
	y = bU - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 136
	a8 = 1125320
	Fn77(m, 0, y+8, a8, y+12, a8, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bT = m.G0
	x = bT - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 136
	a7 = 1125320
	Fn77(m, 0, x+8, a7, x+12, a7, 1106664, 65, 1106696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(int32(1126344))<<(uint(ab)%64) | 2
	bS = m.G0
	e = bS - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(e))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(ab)%64) | base.I64_extend_i32_u(e+8)
	a6 = 16
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(a6)<<(uint(ab)%64) | base.I64_extend_i32_u(e)
	Fn92(m, 1050157, e+a6, 1126452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = bp + J*12
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(L))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J + 1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 8
	af = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ag
	if af == ag {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+44))
	B = ah
u:
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ai != 0 {
		goto v
	}
	aj = bq
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + -1
	if ak != 1 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + -1
	if am != 1 {
		goto x
	}
	Fn1648(m, c+8)
	a = m.M
x:
	if c == -1 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an + -1
	if an != 1 {
		goto c
	}
	Fn1867(m, c)
	a = m.M
c:
	ao = B + 12
	if ao != ah+af*12 {
		B = ao
		goto u
	}
t:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(br)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if N == -1 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(ap)))
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ar == 0 {
		goto z
	}
	switch ar + -1 {
	case 0:
		goto a
	case 1:
		goto d
	default:
	}
k:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bG != 0 {
		goto A
	}
	T = 0
B:
	if uint32(T) < 7 {
		goto l
	}
	aN = Fn1792(m)
	a = m.M
	if aN != 0 {
		goto C
	}
l:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bH == 0 {
		T = T + 1
		goto B
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bI == -1 {
		goto b
	}
	i = b + 8
	Fn1075(m, b+24)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aP == 0 {
		goto D
	}
	aQ = aP
	U = aO
E:
	Fn1073(m, U)
	a = m.M
	aR = aQ + -1
	if aR != 0 {
		aQ = aR
		U = U + 160
		goto E
	}
D:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bJ == 0 {
		goto F
	}
	Fn1867(m, aO)
	a = m.M
F:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if bK == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn1867(m, bL)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if bM == 0 {
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+56))
	Fn1867(m, bN)
	a = m.M
H:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if bO == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	Fn1867(m, bP)
	a = m.M
b:
	m.G0 = b + 160
	return
n:
	K = ae
	goto o
p:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bo
	m.G0 = l + 16
	goto g
v:
	aj = ai
	goto w
I:
	Fn80(m, 1070412, 43, 1105536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + -1
	if aZ != 1 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + -1
	if a1 != 1 {
		goto K
	}
	Fn1648(m, h+8)
	a = m.M
K:
	if h == -1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a2 + -1
	if a2 != 1 {
		goto e
	}
	Fn1867(m, h)
	a = m.M
e:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bR)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	if a3 == a4 {
		goto I
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	a5 = 28
	base.MemoryCopy(m, l0+a5, b+a5, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
L:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + -1
	if aS != 1 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU + -1
	if aU != 1 {
		goto M
	}
	Fn1648(m, g+8)
	a = m.M
M:
	if g == -1 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aV + -1
	if aV != 1 {
		goto f
	}
	Fn1867(m, g)
	a = m.M
f:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bQ)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	if aW == aX {
		goto N
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	aY = 28
	base.MemoryCopy(m, l0+aY, b+aY, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aH)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aI)
	if aH == aI {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if w == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = bD
	G = w*12 + -12
	H = 0
O:
	bE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bE == I {
		goto P
	}
	aJ = -12
	aK = G + aJ
	if aK == aJ {
		goto h
	}
	t = t + 12
	G = aK
	H = H + 1
	goto O
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aB)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aC)
	if aB == aC {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if v == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = bA
	E = v*12 + -12
	F = 0
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bB == I {
		goto R
	}
	aD = -12
	aE = E + aD
	if aE == aD {
		goto i
	}
	r = r + 12
	E = aE
	F = F + 1
	goto Q
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aq == 0 {
		goto j
	}
	switch aq + -1 {
	case 0:
		goto a
	case 1:
		goto d
	default:
		goto k
	}
S:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if D != 0 {
		goto T
	}
	aA = 1
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aA
	if D == 0 {
		goto a
	}
	switch D {
	case 0:
		goto V
	case 1:
		goto a
	case 2:
		goto d
	default:
		goto k
	}
z:
	O = b + 136
	bs = m.G0
	C = bs - 16
	m.G0 = C
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	as = Fn1778(m, bt, 1, C+8)
	a = m.M
	if as == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = as
	au = -1
X:
	m.G0 = C + 16
	if au != -1 {
		goto Y
	}
	bu = 0
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[22])))
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	if bv == 1126152 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 1126152
Z:
	W = 32
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bW << (uint(W) % 64)
	bw = m.G0
	d = bw - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(d))) = 1126034
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1126436
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 120
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(W)%64) | base.I64_extend_i32_u(d+8)
	av = 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(av)<<(uint(W)%64) | base.I64_extend_i32_u(d)
	Fn92(m, 1050157, d+av, 1126468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	P = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if 1000000000 <= uint32(P) {
		goto s
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if X == V {
		goto aa
	}
	aw = base.B2i32(X < V)
ab:
	if aw == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	n = b + 136
	Q = b + 104
	R = b + 120
	bx = m.G0
	o = bx - 32
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	u = *(*int32)(unsafe.Add(a, uint32(R)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(Q)))
	Z = *(*int64)(unsafe.Add(a, uint32(R)))
	if Y == Z {
		goto ac
	}
	ax = base.B2i32(Z <= Y)
ad:
	if ax != 0 {
		goto ae
	}
	Fn1636(m, o+8, R, Q)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = by
	bX = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = bY ^ 1
af:
	m.G0 = o + 32
	goto y
W:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = at
	a9 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	ba = 1000000000
	bb = base.I64_div_u_s(a9, ba)
	*(*int64)(unsafe.Add(a, uint32(O))) = bb
	bV = a9 - bb*ba
	*(*uint32)(unsafe.Add(a, uint32(O)+8)) = uint32(bV)
	au = at
	goto X
aa:
	aw = base.B2i32(uint32(P) < uint32(N))
	goto ab
ag:
	Fn130(m, 1126077, 25, 1126104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bz = base.B2i32(uint32(p) < uint32(u))
	if uint32(p) < uint32(u) {
		goto ah
	}
	bc = 0
ai:
	aa = bc - Z + Y
	if uint32(p) < uint32(u) {
		goto aj
	}
	ay = p
ak:
	S = ay - u
	if uint32(S) < 1000000000 {
		az = S
		bd = aa
		goto al
	}
	if aa == -1 {
		goto ag
	}
	az = S + -1000000000
	bd = aa + 1
al:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto af
ac:
	ax = base.B2i32(uint32(u) <= uint32(p))
	goto ad
ah:
	bc = -1
	goto ai
aj:
	ay = p + 1000000000
	goto ak
T:
	aA = D
	goto U
V:
	Fn92(m, 1100864, 81, 1105472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if uint32(v) <= uint32(F) {
		aG = v
		goto am
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if E == 0 {
		goto an
	}
	base.MemoryCopy(m, r, r+12, E)
an:
	aF = v + -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aF
	if g != 0 {
		goto L
	}
	aG = aF
am:
	bC = m.G0
	j = bC - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	be = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = be | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = be | base.I64_extend_i32_u(j+8)
	Fn92(m, 1060943, j+16, 1106436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if uint32(w) <= uint32(H) {
		aM = w
		goto ao
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if G == 0 {
		goto ap
	}
	base.MemoryCopy(m, t, t+12, G)
ap:
	aL = w + -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aL
	if h != 0 {
		goto J
	}
	aM = aL
ao:
	bF = m.G0
	k = bF - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	bf = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bf | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bf | base.I64_extend_i32_u(k+8)
	Fn92(m, 1060943, k+16, 1106436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[22])) = aN
	goto l
N:
	Fn80(m, 1070412, 43, 1105504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, R, b, E, F, S, T, U, V, W, X, Y, c, Z, o, y int32
	var d, aa, p, z, A, ab, ac, B, ad, g, e, G, ae, C, af, k int32
	var ag, ah, H, ai, h, l, I, J, K, q, i, f, aj, D, ak, n int32
	var al, am, L, an, j, r, s, N, O, t, P, Q, u, v, w int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay float32
	var az float64
	x = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E < x {
		goto h
	}
	F = 21
i:
	switch F {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ab)
a:
	m.G0 = b + 48
	return
b:
	if w == 0 {
		goto E
	}
	Fn34(m, w, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if v == 0 {
		goto F
	}
	Fn34(m, v, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn34(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn34(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = i << 5
	if 134217727 < uint32(i) {
		w = x
		goto b
	}
	if 2147483640 < uint32(f) {
		w = x
		goto b
	}
	if f != 0 {
		goto J
	}
	u = 8
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = g << 4
	G = 0
	if 268435455 < uint32(g) {
		v = G
		goto c
	}
	if 2147483640 < uint32(e) {
		v = G
		goto c
	}
	if e != 0 {
		goto K
	}
	q = 8
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483628
	goto a
B:
	B = Fn1865(m, 16)
	a = m.M
	if B == 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1165(m, B, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483629
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483630
	goto a
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1165(m, A, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483631
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto a
z:
	A = Fn1865(m, 16)
	a = m.M
	if A != 0 {
		goto L
	}
	Fn1632(m, 16, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483632
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483633
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ar
	goto a
w:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto M
	}
	z = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483634
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483635
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aq
	goto a
u:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto N
	}
	y = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483636
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483637
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483638
	az = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = az
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483639
	ay = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	*(*float32)(unsafe.Add(a, uint32(l0)+4)) = ay
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483640
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483641
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483642
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(W)
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(V)
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483644
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(S)
	goto a
h:
	F = E ^ -2147483648
	goto i
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = Fn1865(m, c)
	a = m.M
	if o == 0 {
		goto I
	}
	if c == 0 {
		y = o
		goto g
	}
	base.MemoryCopy(m, o, Z, c)
	y = o
	goto g
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = Fn1865(m, d)
	a = m.M
	if p == 0 {
		goto H
	}
	if d == 0 {
		z = p
		goto f
	}
	base.MemoryCopy(m, p, aa, d)
	z = p
	goto f
K:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = 8
	af = m.G0
	k = af - 16
	m.G0 = k
	if uint32(C) <= uint32(e) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	ag = Fn1872(m, k+12, C, e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ag != 0 {
		goto P
	}
	H = ah
Q:
	h = H
R:
	m.G0 = k + 16
	if h == 0 {
		v = C
		goto c
	}
	if g == 0 {
		q = h
		goto e
	}
	l = 0
	I = g
S:
	if e == l {
		q = h
		goto e
	}
	Fn1165(m, b, ae+l)
	a = m.M
	J = h + l
	as = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(J))) = at
	K = I + -1
	if K != 0 {
		l = l + 16
		I = K
		goto S
	}
	q = h
	goto e
O:
	ai = Fn1864(m, e)
	a = m.M
	h = ai
	goto R
P:
	H = 0
	goto Q
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = 8
	ak = m.G0
	n = ak - 16
	m.G0 = n
	if uint32(D) <= uint32(f) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	al = Fn1872(m, n+12, D, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al != 0 {
		goto U
	}
	L = am
V:
	j = L
W:
	m.G0 = n + 16
	if j == 0 {
		w = D
		goto b
	}
	if i == 0 {
		u = j
		goto d
	}
	r = aj
	s = 0
	N = i
X:
	if f == s {
		u = j
		goto d
	}
	O = 16
	Fn1165(m, b+O, r)
	a = m.M
	Fn1165(m, b+32, r+O)
	a = m.M
	t = j + s
	au = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(t))) = ax
	P = 32
	Q = N + -1
	if Q != 0 {
		r = r + P
		s = s + P
		N = Q
		goto X
	}
	u = j
	goto d
T:
	an = Fn1864(m, f)
	a = m.M
	j = an
	goto W
U:
	L = 0
	goto V
F:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, b, aI, c, aJ, aK, A, aL, aM, aN, i, aO, P, aP, B, Q int32
	var aQ, aR, aS, aT, r, C, aU, aV, aW, aX, aY, aZ, j, k, s, a0 int32
	var D, a1, a2, a3, l, R, S, n, T, g, U, t, V, W, X, Y int32
	var Z, aa, ab, ac, ad, E, ae, af, ag, a4, a5, a6, a7, a8, a9, ba int32
	var ah, ai, F, u, G, H, bb, I, aj, v, ak, al, bc, w, x, h int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var bd, be, bf, bg, bh, bi, bj, aC, aD, J, K, y, z, bk, d, bl int32
	var e, bm, bn, L, bo, bp, bq, br, bs, bt, bu, aE, bv, N, bw, bx int32
	var by, bz, bA, bB, bC, o, aF, aG, p, bD, O, bE, bF, bG, q, f int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	aH = m.G0
	b = aH - 32
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aI == 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aJ == 1 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK-A) < 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = 44
	*(*uint8)(unsafe.Add(a, uint32(aL+A))) = uint8(aM)
c:
	aO = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aO)
	P = Fn1151(m, c, 1101689, 8)
	a = m.M
	if P != 0 {
		f = P
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aP-B) < 2 {
		goto i
	}
	Q = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = 58
	*(*uint8)(unsafe.Add(a, uint32(aQ+B))) = uint8(aR)
	r = Q
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aW-r) < 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = 123
	*(*uint8)(unsafe.Add(a, uint32(aX+r))) = uint8(aY)
l:
	if C != 0 {
		goto m
	}
	s = 0
n:
	if s != 0 {
		R = 256
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a0-D) < 2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = 125
	*(*uint8)(unsafe.Add(a, uint32(a1+D))) = uint8(a2)
q:
	R = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if s == 0 {
		goto r
	}
	S = 0
	n = C
	T = base.B2i32(C != S)
	g = aV
	U = s
	t = S
s:
	if T&1 == 0 {
		goto t
	}
	if t == 0 {
		goto u
	}
	u = t
	G = g
	H = n
v:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u)+270)))
	if uint32(bb) <= uint32(G) {
		goto w
	}
	w = u
	x = G
	h = H
x:
	if h != 0 {
		goto y
	}
	J = x + 1
	K = w
d:
	y = b + 8
	z = w + x*12
	bk = m.G0
	d = bk - 16
	m.G0 = d
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bl == 1 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if bm == 1 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bn-L) < 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L + 1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = 44
	*(*uint8)(unsafe.Add(a, uint32(bo+L))) = uint8(bp)
e:
	bs = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aE = Fn1151(m, e, bt, bu)
	a = m.M
	if aE != 0 {
		o = aE
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bv-N) < 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N + 1
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bx = 58
	*(*uint8)(unsafe.Add(a, uint32(bw+N))) = uint8(bx)
C:
	bA = *(*int32)(unsafe.Add(a, uint32(z+140)))
	bB = *(*int32)(unsafe.Add(a, uint32(z+144)))
	bC = Fn1151(m, e, bA, bB)
	a = m.M
	o = bC
b:
	m.G0 = d + 16
	if o != 0 {
		f = o
		goto a
	}
	aF = U + -1
	if aF != 0 {
		n = 0
		T = 1
		g = J
		U = aF
		t = K
		goto s
	}
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aG&1 != 0 {
		goto D
	}
	if aG&65280 != 0 {
		goto E
	}
	f = 0
a:
	m.G0 = b + 32
	return f
D:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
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
g:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1150(m, b+16, c, 1105101, 1)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aN == 255 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b+24)))
	i = Fn1864(m, 20)
	a = m.M
	if i != 0 {
		goto G
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f = i
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto H
I:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b+24)))
	k = Fn1864(m, 20)
	a = m.M
	if k != 0 {
		goto J
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1150(m, b+16, c, 1105116, 1)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aS != 255 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = aT
	goto j
k:
	Fn1150(m, b+16, c, 1105100, 1)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aZ == 255 {
		goto l
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b+24)))
	j = Fn1864(m, 20)
	a = m.M
	if j != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	f = j
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto L
M:
	f = k
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto M
m:
	s = aU
	goto n
p:
	Fn1150(m, b+16, c, 1105084, 1)
	a = m.M
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if a3 == 255 {
		goto q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b+24)))
	l = Fn1864(m, 20)
	a = m.M
	if l != 0 {
		goto N
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	f = l
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto O
u:
	V = 0
	if g == V {
		F = n
		goto f
	}
	W = g & 7
	if W == 0 {
		E = n
		ae = g
		goto P
	}
	X = n
	Y = W
	Z = g
Q:
	aa = -1
	ab = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(X)+272))
	ad = Y + aa
	if ad != 0 {
		X = ac
		Y = ad
		Z = ab
		goto Q
	}
	E = ac
	ae = ab
P:
	if uint32(g) < 8 {
		F = E
		goto f
	}
	af = E
	ag = ae
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+272))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+272))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+272))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+272))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+272))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+272))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+272))
	ah = *(*int32)(unsafe.Add(a, uint32(ba)+272))
	ai = ag + -8
	if ai != 0 {
		af = ah
		ag = ai
		goto R
	}
	F = ah
f:
	u = F
	G = V
	H = 0
	goto v
w:
	I = u
	aj = H
S:
	v = *(*int32)(unsafe.Add(a, uint32(I)))
	if v == 0 {
		goto F
	}
	ak = aj + 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(I)+268)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(v)+270)))
	if uint32(bc) <= uint32(al) {
		I = v
		aj = ak
		goto S
	}
	w = v
	x = al
	h = ak
	goto x
y:
	am = w + x<<2 + 276
	an = h & 7
	if an != 0 {
		goto T
	}
	aw = am
	ax = h
	ay = t
U:
	az = 0
	if uint32(h) < 8 {
		J = az
		K = ay
		goto d
	}
	aA = aw
	aB = ax
V:
	bd = *(*int32)(unsafe.Add(a, uint32(aA)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+272))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+272))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+272))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+272))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+272))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+272))
	aC = *(*int32)(unsafe.Add(a, uint32(bj)+272))
	aD = aB + -8
	if aD != 0 {
		aA = aC + 272
		aB = aD
		goto V
	}
	J = az
	K = aC
	goto d
T:
	ao = am
	ap = h
	aq = an
W:
	ar = -1
	as = ap + ar
	at = *(*int32)(unsafe.Add(a, uint32(ao)))
	au = at + 272
	av = aq + ar
	if av != 0 {
		ao = au
		ap = as
		aq = av
		goto W
	}
	aw = au
	ax = as
	ay = at
	goto U
z:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn1150(m, d, e, 1105101, 1)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bq == 255 {
		goto e
	}
	bP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	br = Fn1550(m, d+8)
	a = m.M
	o = br
	goto b
B:
	Fn1150(m, d, e, 1105116, 1)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if by == 255 {
		goto C
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bQ
	bz = Fn1550(m, d+8)
	a = m.M
	o = bz
	goto b
E:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(uint32(bD-O) < 2) {
		*(*int32)(unsafe.Add(a, uint32(p)+8)) = O + 1
		bE = *(*int32)(unsafe.Add(a, uint32(p)+4))
		bF = 125
		*(*uint8)(unsafe.Add(a, uint32(bE+O))) = uint8(bF)
		f = 0
		goto a
	}
	Fn1150(m, b+16, p, 1105084, 1)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bG == 255 {
		f = 0
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b+24)))
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto X
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	f = q
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto Y
}
func Fn1405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var ab, a6, c, a7, b, ac, a8, C, a9, g, ad, ba, ae, af, D, bb int32
	var bc, bd, be, bf, ag, bg, bh, bi, ah, bj, E, bk, bl, F, ai, bm int32
	var G, bn, h, aj, bo, ak, al, H, bp, bq, br, bs, bt, am, bu, w int32
	var an, bv, I, bw, i, ao, bx, ap, aq, J, by, bz, bA, bB, bC, e int32
	var bD, bE, K, ar, L, bF, j, as, bG, at, au, N, bH, bI, bJ, bK int32
	var bL, bM, O, av, P, bN, k, aw, bO, ax, ay, Q, bP, bQ, bR, bS int32
	var bT, x, az, aA, bU, bV, n, bW, aB, bX, bY, o, bZ, f, b0, b1 int32
	var b2, aC, b3, R, S, T, aD, b4, b5, aE, b6, U, b7, l, aF, b8 int32
	var aG, aH, V, b9, ca, cb, cc, cd, W, aI, s, aJ, aK, aL, aM, X int32
	var y, aN, aO, aP, aQ, aR, p, ce, aS, q, cf, cg, d, aT, z, ch int32
	var ci, cj, aU, aV, ck, Y, r, cl, cm, aW, cn, Z, co, cp, cq, cr int32
	var aX, t, u, v, aY, aZ int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int64
	var a0, A, a1, aa, a2, a3, a4, B, a5 float64
	ab = 0
	a6 = m.G0
	c = a6 - 32
	m.G0 = c
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(ab)
	b = l1 + 12
	if a7 != 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == -1 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if C != ac {
		goto i
	}
	a9 = m.G0
	g = a9 - 16
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = ad << 1
	af = 8
	if uint32(af) < uint32(ae) {
		goto v
	}
	D = af
w:
	Fn28(m, g+4, ad, ba, D)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb != 1 {
		goto x
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, bc, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto a
e:
	if l2 != 0 {
		goto y
	}
	a5 = base.F64_neg(B)
z:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a5
	aY = 0
	goto k
A:
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c+16)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto B
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c+16)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(c+16)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto F
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	switch E&255 + -43 {
	case 0:
		goto G
	default:
		e = 1
	case 2:
		goto H
	}
b:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bE)
	if bD != 1 {
		goto I
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if ar == -1 {
		x = K
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L != ar {
		goto l
	}
	bF = m.G0
	j = bF - 16
	m.G0 = j
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = as << 1
	au = 8
	if uint32(au) < uint32(at) {
		goto J
	}
	N = au
K:
	Fn28(m, j+4, as, bG, N)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bH != 1 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, bI, bJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1053(m, c+8, l1+24)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bi + -254 {
	case 0:
		E = ab
		goto f
	case 1:
		goto M
	default:
		goto E
	}
i:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bf+C))) = uint8(a8)
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + ag
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bg != ag {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	E = bh
	goto f
v:
	D = ae
	goto w
x:
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	m.G0 = g + 16
	goto i
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(ah)
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bj)
	E = ah
	goto f
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(w)
	if bu != 1 {
		e = w
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == -1 {
		e = w
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I != an {
		goto m
	}
	bw = m.G0
	i = bw - 16
	m.G0 = i
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = ao << 1
	aq = 8
	if uint32(aq) < uint32(ap) {
		goto N
	}
	J = aq
O:
	Fn28(m, i+4, ao, bx, J)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if by != 1 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bl)
	F = 1
	if bk != F {
		e = F
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == -1 {
		e = F
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if G != ai {
		goto n
	}
	bn = m.G0
	h = bn - 16
	m.G0 = h
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = aj << 1
	al = 8
	if uint32(al) < uint32(ak) {
		goto Q
	}
	H = al
R:
	Fn28(m, h+4, aj, bo, H)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bp != 1 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn27(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bt+G))) = uint8(bm)
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = G + am
	e = am
	goto b
Q:
	H = ak
	goto R
S:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	m.G0 = h + 16
	goto n
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bC+I))) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = I + 1
	e = w
	goto b
N:
	J = ap
	goto O
P:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	m.G0 = i + 16
	goto m
T:
	f = az
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if b0 != 1 {
		goto V
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	R = b1
o:
	S = (R + -48) & 255
	if uint32(S) < 10 {
		goto W
	}
	if e != 0 {
		goto X
	}
	T = l4 - f
	if base.B2i32(l4 < f)^base.B2i32(T < 0) != 0 {
		goto Y
	}
	aD = T
Z:
	s = aD
aa:
	a0 = base.F64_convert_i64_u(l3)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aL = s >> 31
	aM = s ^ aL - aL
	if uint32(aM) < 309 {
		aP = aM
		aQ = s
		aa = a0
		goto ab
	}
	X = s
	A = a0
ac:
	if base.F64_eq(A, float64(0)) != 0 {
		B = A
		goto e
	}
	if -1 < X {
		goto ad
	}
	a1 = base.F64_div(A, float64(1e+308))
	y = X + 308
	aN = y >> 31
	aO = y ^ aN - aN
	if 309 <= uint32(aO) {
		X = y
		A = a1
		goto ac
	}
	aP = aO
	aQ = y
	aa = a1
ab:
	a2 = *(*float64)(unsafe.Add(a, uint32(aP<<3)+uint32(_consts[24])))
	if -1 < aQ {
		goto ae
	}
	B = base.F64_div(aa, a2)
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	aB = c + 16
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = Fn1864(m, 20)
	a = m.M
	if o != 0 {
		goto ag
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = (x + -48) & 255
	if uint32(az) < 10 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 13
	aA = c + 16
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = Fn1864(m, 20)
	a = m.M
	if n != 0 {
		goto ah
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1053(m, c+8, l1+24)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bM + -254 {
	case 0:
		goto af
	case 1:
		goto ai
	default:
		goto C
	}
l:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bL+L))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L + 1
	x = K
	goto c
J:
	N = at
	goto K
L:
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	m.G0 = j + 16
	goto l
ai:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == -1 {
		x = O
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if P != av {
		goto p
	}
	bN = m.G0
	k = bN - 16
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = aw << 1
	ay = 8
	if uint32(ay) < uint32(ax) {
		goto aj
	}
	Q = ay
ak:
	Fn28(m, k+4, aw, bO, Q)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bP != 1 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, bQ, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(bT+P))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = P + 1
	x = O
	goto c
aj:
	Q = ax
	goto ak
al:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	m.G0 = k + 16
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bU
	bW = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bW
	cs = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cs
	goto am
an:
	aZ = o
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bX
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bZ
	ct = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ct
	goto an
q:
	cg = m.G0
	d = cg - 32
	m.G0 = d
	if l3 == 0 {
		goto ao
	}
	if e != 0 {
		goto ap
	}
ao:
	aT = l1 + 12
	z = e
g:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ch != 1 {
		goto aq
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	Y = 1
	r = ci
r:
	if Y == 0 {
		goto ar
	}
	if uint32((r+-48)&255) < 10 {
		goto as
	}
ar:
	if l2 != 0 {
		goto at
	}
	a4 = math.Float64frombits(uint64(0x8000000000000000))
au:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a4
	aX = 0
av:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	m.G0 = d + 32
	goto a
X:
	W = l4 + f
	if base.B2i32(f < 0)^base.B2i32(W < l4) != 0 {
		goto aw
	}
	aI = W
ax:
	s = aI
	goto aa
V:
	Fn1053(m, c+8, l1+24)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch b2 + -254 {
	case 0:
		R = 0
		goto o
	case 1:
	default:
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(aC)
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(b3)
	R = aC
	goto o
W:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(b5)
	if b4 != 1 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE == -1 {
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if U != aE {
		goto s
	}
	b7 = m.G0
	l = b7 - 16
	m.G0 = l
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = aF << 1
	aH = 8
	if uint32(aH) < uint32(aG) {
		goto ay
	}
	V = aH
az:
	Fn28(m, l+4, aF, b8, V)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b9 != 1 {
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, ca, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aD = T>>31 ^ -2147483648
	goto Z
h:
	if f <= 214748363 {
		goto aB
	}
	if f != 214748364 {
		goto q
	}
	if 7 < uint32(S) {
		goto q
	}
aB:
	f = f*10 + S
	goto U
s:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(cd+U))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = U + 1
	goto h
ay:
	V = aG
	goto az
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	m.G0 = l + 16
	goto s
aw:
	aI = W>>31 ^ -2147483648
	goto ax
t:
	aY = 1
	goto k
ae:
	a3 = base.F64_mul(aa, a2)
	if base.F64_ne(base.F64_abs(a3), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		B = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 14
	aS = c + 16
	q = Fn1864(m, 20)
	a = m.M
	if q != 0 {
		goto aC
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 14
	aR = c + 16
	p = Fn1864(m, 20)
	a = m.M
	if p != 0 {
		goto aD
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto t
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aK
	ce = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ce
	cu = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cu
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cf
	cv = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cv
	goto aF
u:
	aX = 1
	goto av
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 14
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cr = Fn1544(m, d+8, cp, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	goto u
aq:
	Fn1053(m, d+24, l1+24)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch cj + -254 {
	case 0:
		Y = 0
		r = z
		goto r
	case 1:
		goto aG
	default:
	}
	cw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cw
	ck = Fn1550(m, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	goto u
aG:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(aU)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(aV)
	Y = aV
	r = aU
	goto r
as:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(cm)
	if cl != 1 {
		z = r
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aW == -1 {
		z = r
		goto g
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Z != aW {
		goto aH
	}
	Fn32(m, aT)
	a = m.M
aH:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(co+Z))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z + 1
	z = r
	goto g
at:
	a4 = float64(0)
	goto au
aI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto aI
aJ:
	aZ = u
	goto j
D:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto aK
y:
	a5 = B
	goto z
}
func Fn1537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, c, h, ac, aW, ad, o, aX, aY, aZ, a0, a1, a2, a3, H int32
	var a4, y, a5, z, a6, a7, a8, a9, ba, bb, bc, ae, bd, af, ag, be int32
	var ah, p, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, g, I, bo, ai int32
	var bp, aj, q, bq, br, bs, bt, bu, bv, bw, bx, by, bz, ak, J, bA int32
	var bB, al, r, bC, bD, bE, bF, bG, bH, am, bI, an, s, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, ao, i, ap, bS, aq, t, bT, bU, bV, bW int32
	var bX, bY, bZ, A, b0, B, b1, b2, b3, b4, b5, b6, b7, ar, b8, as int32
	var at, b9, au, u, ca, cb, cc, cd, ce, cf, cg, ch, ci, K, av, aw int32
	var ax, cj, L, ay, ck, k, N, az, aA, cl, aB, O, aC, P, cm, cn int32
	var co, cp, cq, Q, cr, C, cs, R, S, ct, cu, cv, aD, cw, aE, v int32
	var cx, cy, cz, cA, cB, cC, cD, T, aF, cE, l, U, aG, aH, cF, aI int32
	var V, aJ, W, cG, cH, cI, cJ, cK, X, cL, Y, cM, Z, aK, cN, aa int32
	var cO, cP, n, aL, cQ, aM, aN, ab, cR, cS, cT, cU, cV, D, cW, d int32
	var aO, cX, aP, w, cY, cZ, c0, c1, c2, c3, E, c4, e, c5, aQ, x int32
	var c6, c7, c8, c9, da, db, dc, f int32
	var F, aR, aS, G, aT, aU int64
	aV = m.G0
	b = aV - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < uint32(h) {
		goto g
	}
	if 3 < uint32(c-h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	ac = b + 12
	aW = m.G0
	ad = 16
	o = aW - ad
	m.G0 = o
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, o+8, aX, aY, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = Fn1544(m, b+20, a0, a1)
	a = m.M
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a2
	m.G0 = o + ad
	j = c
b:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if bm != 1 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bn
a:
	m.G0 = b + 32
	return f
j:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = dc
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23
	c5 = m.G0
	aQ = 16
	x = c5 - aQ
	m.G0 = x
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, x+8, c6, c7, c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	da = *(*int32)(unsafe.Add(a, uint32(x)+12))
	db = Fn1544(m, b+20, c9, da)
	a = m.M
	m.G0 = x + aQ
	f = db
	goto a
l:
	E = 1124812
	c4 = m.G0
	e = c4 - 32
	m.G0 = e
	if uint32(c) < uint32(i) {
		goto m
	}
	if uint32(c) < uint32(c) {
		goto n
	}
	G = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(i) <= uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aO = 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	cX = m.G0
	aP = 16
	w = cX - aP
	m.G0 = w
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, w+8, cY, cZ, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c3 = Fn1544(m, b+aO, c1, c2)
	a = m.M
	m.G0 = w + aP
	f = c3
	goto a
g:
	D = 1124812
	cW = m.G0
	d = cW - 32
	m.G0 = d
	if uint32(c) < uint32(h) {
		goto q
	}
	if uint32(c) < uint32(c) {
		goto r
	}
	F = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(h) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = h + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = a4 + h
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	z = 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(z)%32))+uint32(_consts[25]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(z)%32))+uint32(_consts[26]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(a9<<(uint(z)%32))+uint32(_consts[26]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(bb<<(uint(z)%32))+uint32(_consts[25]))))
	ae = base.I32_extend16_s(a6|a8)<<8 | ba | bc
	if !(ae < 0) {
		bd = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bd)
		*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ae)
		j = H
		goto b
	}
	af = 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	ag = b + af
	be = m.G0
	ah = 16
	p = be - ah
	m.G0 = p
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, p+8, bf, bg, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bk = Fn1544(m, b+20, bi, bj)
	a = m.M
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bk
	m.G0 = p + ah
	j = H
	goto b
i:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if g&64512 == 56320 {
		goto p
	}
	if uint32((g+9216)&65535) < 64512 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= uint32(j) {
		goto u
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(I+j))))
	ak = bo
v:
	J = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	if ak&255 != 92 {
		goto w
	}
	if uint32(c) <= uint32(J) {
		goto x
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(I+J))))
	ao = bA
y:
	i = j + 2
	if ao&255 != 117 {
		goto k
	}
	if uint32(c) < uint32(i) {
		goto l
	}
	if 3 < uint32(c-i) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	ap = b + 12
	bS = m.G0
	aq = 16
	t = bS - aq
	m.G0 = t
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, t+8, bT, bU, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bY = Fn1544(m, b+20, bW, bX)
	a = m.M
	bZ = 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bY
	m.G0 = t + aq
c:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if ch == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = ci
	goto a
t:
	if uint32(g) < 128 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(cD-T) {
		X = T
		goto d
	}
	aF = 4
	cE = m.G0
	l = cE - 16
	m.G0 = l
	U = aF + T
	if uint32(aF) <= uint32(U) {
		goto C
	}
	aG = 0
	Fn27(m, aG, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	ai = b + 12
	bp = m.G0
	aj = 16
	q = bp - aj
	m.G0 = q
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, q+8, bq, br, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = Fn1544(m, b+20, bt, bu)
	a = m.M
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bv
	m.G0 = q + aj
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bx == 1 {
		by = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = by
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ak = bz
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	am = b + 12
	bI = m.G0
	an = 16
	s = bI - an
	m.G0 = s
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, s+8, bJ, bK, bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = Fn1544(m, b+20, bM, bN)
	a = m.M
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bO
	m.G0 = s + an
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bQ != 0 {
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ao = bR
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23
	bB = m.G0
	al = 16
	r = bB - al
	m.G0 = r
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, r+8, bC, bD, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = Fn1544(m, b+20, bF, bG)
	a = m.M
	m.G0 = r + al
	f = bH
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 6
	A = I + i
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	B = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(b0<<(uint(B)%32))+uint32(_consts[25]))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<(uint(B)%32))+uint32(_consts[26]))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(b4<<(uint(B)%32))+uint32(_consts[26]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b6<<(uint(B)%32))+uint32(_consts[25]))))
	ar = base.I32_extend16_s(b1|b3)<<8 | b5 | b7
	if !(ar < 0) {
		b8 = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(b8)
		*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ar)
		goto c
	}
	as = 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	at = b + as
	b9 = m.G0
	au = 16
	u = b9 - au
	m.G0 = u
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, u+8, ca, cb, cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cf = Fn1544(m, b+20, cd, ce)
	a = m.M
	cg = 1
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cf
	m.G0 = u + au
	goto c
A:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if uint32((K+8192)&65535) < 64512 {
		goto D
	}
	av = 65535
	aw = (g+10240)&av<<10 | (K+9216)&av
	ax = aw + 65536
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(cj-L) {
		Q = L
		goto e
	}
	ay = 4
	ck = m.G0
	k = ck - 16
	m.G0 = k
	N = ay + L
	if uint32(ay) <= uint32(N) {
		goto E
	}
	az = 0
	Fn27(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aD = 20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	cw = m.G0
	aE = 16
	v = cw - aE
	m.G0 = v
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1543(m, v+8, cx, cy, cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cC = Fn1544(m, b+aD, cA, cB)
	a = m.M
	m.G0 = v + aE
	f = cC
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q + 4
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = cr + Q
	cs = int32(uint32(ax)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cs)
	R = 63
	S = 128
	ct = K&R | S
	*(*uint8)(unsafe.Add(a, uint32(C+3))) = uint8(ct)
	cu = int32(uint32(aw)>>6)&R | S
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(cu)
	cv = int32(uint32(ax)>>12)&R | S
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(cv)
	f = 0
	goto a
F:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = cq
	goto e
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = aA << 1
	if uint32(N) < uint32(aB) {
		goto G
	}
	O = N
H:
	aC = 8
	if uint32(aC) < uint32(O) {
		goto I
	}
	P = aC
J:
	Fn1547(m, k+4, aA, cl, P)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cm != 1 {
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn27(m, cn, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	O = aB
	goto H
I:
	P = O
	goto J
K:
	cp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	m.G0 = k + 16
	goto F
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != cO {
		goto f
	}
	cP = m.G0
	n = cP - 16
	m.G0 = n
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = aL << 1
	aN = 8
	if uint32(aN) < uint32(aM) {
		goto L
	}
	ab = aN
M:
	Fn28(m, n+4, aL, cQ, ab)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cR != 1 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, cS, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = cL + X
	if 2048 <= uint32(g) {
		goto O
	}
	Z = 2
	aK = int32(uint32(g)>>6) | -64
P:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z + X
	cN = g&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+-1))) = uint8(cN)
	f = 0
	goto a
Q:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = cK
	goto d
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = aH << 1
	if uint32(U) < uint32(aI) {
		goto R
	}
	V = U
S:
	aJ = 8
	if uint32(aJ) < uint32(V) {
		goto T
	}
	W = aJ
U:
	Fn1547(m, l+4, aH, cF, W)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cG != 1 {
		goto V
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn27(m, cH, cI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	V = aI
	goto S
T:
	W = V
	goto U
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cJ
	m.G0 = l + 16
	goto Q
O:
	cM = int32(uint32(g)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(cM)
	Z = 3
	aK = int32(uint32(g)>>12) | -32
	goto P
f:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(cV+aa))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa + 1
	f = 0
	goto a
L:
	ab = aM
	goto M
N:
	cU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cU
	m.G0 = n + 16
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aS = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aS | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aR = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = G | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aU | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aT = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aT | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aT | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, i, c, j, aq, R, bo, k, S, ar, as, F, at, au, av, T int32
	var aw, bp, U, V, W, bq, br, ax, h, b, z, ay, X, bs, A, bt int32
	var bu, bv, bw, bx, by, B, x, bz, bA, n, Y, az, aA, bB, aB, Z int32
	var aC, aa, bC, bD, bE, bF, bG, G, bH, ab, aD, aE, bI, y, bJ, H int32
	var bK, o, ac, aF, aG, bL, aH, ad, aI, ae, bM, bN, bO, bP, bQ, I int32
	var bR, af, ag, g, bS, aJ, bT, aK, C, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aL, b3, aM, D, b4, b5, b6, b7, b8, b9, aN, ca, cb, p int32
	var aO, cc, aP, aQ, ah, cd, ce, cf, cg, ch, ci, cj, ck, q, aR, cl int32
	var aS, aT, ai, cm, cn, co, cp, cq, cr, cs, ct, r, aU, cu, aV, aW int32
	var aj, cv, cw, cx, cy, cz, cA, cB, cC, s, aX, cD, aY, aZ, ak, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, t, a0, cM, a1, a2, al, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, u, a3, cV, a4, a5, am, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, v, a6, c4, a7, a8, an, c5, c6, c7, c8, c9, da, db int32
	var dc, w, a9, dd, ba, bb, ao, de, df, dg, dh, di, dj, J, dk, d int32
	var dl, dm, bc, E, dn, do, dp, dq, dr, ds, dt, l, K, du, e, ap int32
	var L, dv, f int32
	var bd, N, be, bf, O, bg, bh, bi, P, bj, bk, Q, bl, bm int64
	bn = m.G0
	i = bn - 32
	m.G0 = i
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == j {
		goto i
	}
	if uint32(j) <= uint32(c) {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aq+c))))
	if R != 34 {
		goto u
	}
	h = j
	b = c
b:
	if b == h {
		goto i
	}
	if uint32(h) <= uint32(b) {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z+b))))
	if ay == 92 {
		goto w
	}
	if ay == 34 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 1
	X = 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = X
	bs = m.G0
	A = bs - X
	m.G0 = A
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1543(m, A+8, bt, bu, bv)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	by = Fn1544(m, i+20, bw, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	m.G0 = A + X
c:
	m.G0 = i + 32
	return
y:
	L = 1120096
	dv = m.G0
	f = dv - 32
	m.G0 = f
	if uint32(h) < uint32(c) {
		goto z
	}
	if uint32(h) < uint32(b) {
		goto A
	}
	Q = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(c) <= uint32(b) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	goto c
a:
	goto h
C:
	K = 1120080
	du = m.G0
	e = du - 32
	m.G0 = e
	if uint32(h) < uint32(c) {
		goto D
	}
	if uint32(h) < uint32(b) {
		goto E
	}
	P = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(c) <= uint32(b) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dt = m.G0
	l = dt - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	bi = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bi | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bi | base.I64_extend_i32_u(l+12)
	Fn92(m, 1048832, l+16, 1120064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	dm = m.G0
	bc = 16
	E = dm - bc
	m.G0 = E
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1543(m, E+8, dn, do, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ds = Fn1544(m, i+20, dq, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ds
	m.G0 = E + bc
	goto c
G:
	if 32 <= uint32(R) {
		goto H
	}
	h = j
	b = c
	goto b
t:
	bo = m.G0
	k = bo - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	bd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bd | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bd | base.I64_extend_i32_u(k+12)
	Fn92(m, 1048832, k+16, 1120368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if R != 92 {
		goto G
	}
	h = j
	b = c
	goto b
H:
	S = c + 1
	ar = j - S
	as = ar & 2147483640
	if as == 0 {
		goto I
	}
	F = S
	at = 0 - as
J:
	N = *(*int64)(unsafe.Add(a, uint32(aq+F)))
	be = -72340172838076673
	bf = (N ^ -1) & (N ^ 2459565876494606882 + be | (N + -2314885530818453536) | (N ^ 6655295901103053916 + be)) & -9187201950435737472
	if base.B2i32(bf == 0) == 0 {
		goto K
	}
	au = 8
	av = at + au
	if av != 0 {
		F = F + au
		at = av
		goto J
	}
I:
	T = ar&-8 + S
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aw) <= uint32(T) {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = T
L:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bp+U))))
	if V == 34 {
		goto d
	}
	if V == 92 {
		goto d
	}
	if uint32(V) < 32 {
		goto d
	}
	W = U + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	if aw != W {
		U = W
		goto L
	}
d:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = bq
	b = br
	goto b
K:
	ax = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bf)))>>3) + F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	h = j
	b = ax
	goto b
w:
	if uint32(b) < uint32(c) {
		goto M
	}
	y = b - c
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(bJ-H) {
		goto N
	}
	bK = m.G0
	o = bK - 16
	m.G0 = o
	ac = y + H
	if uint32(y) <= uint32(ac) {
		goto O
	}
	aF = 0
	Fn27(m, aF, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto P
	}
	if uint32(b) < uint32(c) {
		goto C
	}
	x = b - c
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(x) <= uint32(bz-B) {
		goto Q
	}
	bA = m.G0
	n = bA - 16
	m.G0 = n
	Y = x + B
	if uint32(x) <= uint32(Y) {
		goto R
	}
	az = 0
	Fn27(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if uint32(b) < uint32(c) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 1
	goto c
f:
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + aD
	aE = ab + x
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI
	goto c
j:
	if x == 0 {
		ab = G
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, bH+G, z+c, x)
	ab = G
	goto f
Q:
	if b == c {
		ab = B
		goto f
	}
	G = B
	goto j
S:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = bG
	goto j
R:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = aA << 1
	if uint32(Y) < uint32(aB) {
		goto T
	}
	Z = Y
U:
	aC = 8
	if uint32(aC) < uint32(Z) {
		goto V
	}
	aa = aC
W:
	Fn1547(m, n+4, aA, bB, aa)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bC != 1 {
		goto X
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn27(m, bD, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Z = aB
	goto U
V:
	aa = Z
	goto W
X:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bF
	m.G0 = n + 16
	goto S
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ap = dl
	goto e
M:
	J = 1120112
	dk = m.G0
	d = dk - 32
	m.G0 = d
	if uint32(h) < uint32(c) {
		goto Z
	}
	if uint32(h) < uint32(b) {
		goto aa
	}
	O = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(c) <= uint32(b) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = b + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	g = af + y
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	if uint32(h) <= uint32(ag) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z+ag))))
	aL = bS
ad:
	switch aL&255 + -34 {
	case 0:
		goto ae
	default:
	case 13:
		goto af
	case 58:
		goto ag
	case 64:
		goto ah
	case 68:
		goto ai
	case 76:
		goto aj
	case 80:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 12
	b3 = m.G0
	aM = 16
	D = b3 - aM
	m.G0 = D
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1543(m, D+8, b4, b5, b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b9 = Fn1544(m, i+20, b7, b8)
	a = m.M
	m.G0 = D + aM
	ap = b9
	goto e
k:
	if y == 0 {
		af = I
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, bR+I, z+c, y)
	af = I
	goto g
N:
	if b == c {
		af = H
		goto g
	}
	I = H
	goto k
an:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = bQ
	goto k
O:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = aG << 1
	if uint32(ac) < uint32(aH) {
		goto ao
	}
	ad = ac
ap:
	aI = 8
	if uint32(aI) < uint32(ad) {
		goto aq
	}
	ae = aI
ar:
	Fn1547(m, o+4, aG, bL, ae)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bM != 1 {
		goto as
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ad = aH
	goto ap
aq:
	ae = ad
	goto ar
as:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bP
	m.G0 = o + 16
	goto an
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	aJ = i + 12
	bT = m.G0
	aK = 16
	C = bT - aK
	m.G0 = C
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1543(m, C+8, bU, bV, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bZ = Fn1544(m, i+20, bX, bY)
	a = m.M
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bZ
	m.G0 = C + aK
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if b1 != 0 {
		goto Y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	aL = b2
	goto ad
al:
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != db {
		goto l
	}
	dc = m.G0
	w = dc - 16
	m.G0 = w
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = a9 << 1
	bb = 8
	if uint32(bb) < uint32(ba) {
		goto at
	}
	ao = bb
au:
	Fn28(m, w+4, a9, dd, ao)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if de != 1 {
		goto av
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn27(m, df, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != c2 {
		goto m
	}
	c3 = m.G0
	v = c3 - 16
	m.G0 = v
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = a6 << 1
	a8 = 8
	if uint32(a8) < uint32(a7) {
		goto aw
	}
	an = a8
ax:
	Fn28(m, v+4, a6, c4, an)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if c5 != 1 {
		goto ay
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn27(m, c6, c7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != cT {
		goto n
	}
	cU = m.G0
	u = cU - 16
	m.G0 = u
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a4 = a3 << 1
	a5 = 8
	if uint32(a5) < uint32(a4) {
		goto az
	}
	am = a5
aA:
	Fn28(m, u+4, a3, cV, am)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cW != 1 {
		goto aB
	}
	cX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn27(m, cX, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != cK {
		goto o
	}
	cL = m.G0
	t = cL - 16
	m.G0 = t
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = a0 << 1
	a2 = 8
	if uint32(a2) < uint32(a1) {
		goto aC
	}
	al = a2
aD:
	Fn28(m, t+4, a0, cM, al)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cN != 1 {
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, cO, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != cB {
		goto p
	}
	cC = m.G0
	s = cC - 16
	m.G0 = s
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = aX << 1
	aZ = 8
	if uint32(aZ) < uint32(aY) {
		goto aF
	}
	ak = aZ
aG:
	Fn28(m, s+4, aX, cD, ak)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cE != 1 {
		goto aH
	}
	cF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27(m, cF, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != cs {
		goto q
	}
	ct = m.G0
	r = ct - 16
	m.G0 = r
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = aU << 1
	aW = 8
	if uint32(aW) < uint32(aV) {
		goto aI
	}
	aj = aW
aJ:
	Fn28(m, r+4, aU, cu, aj)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cv != 1 {
		goto aK
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn27(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != cj {
		goto r
	}
	ck = m.G0
	q = ck - 16
	m.G0 = q
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = aR << 1
	aT = 8
	if uint32(aT) < uint32(aS) {
		goto aL
	}
	ai = aT
aM:
	Fn28(m, q+4, aR, cl, ai)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cm != 1 {
		goto aN
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn27(m, cn, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != ca {
		goto s
	}
	cb = m.G0
	p = cb - 16
	m.G0 = p
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = aO << 1
	aQ = 8
	if uint32(aQ) < uint32(aP) {
		goto aO
	}
	ah = aQ
aP:
	Fn28(m, p+4, aO, cc, ah)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cd != 1 {
		goto aQ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn27(m, ce, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aN = Fn1537(m, l1, l2)
	a = m.M
	if aN == 0 {
		goto h
	}
	ap = aN
	goto e
s:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ci = 34
	*(*uint8)(unsafe.Add(a, uint32(ch+g))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aO:
	ah = aP
	goto aP
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cg
	m.G0 = p + 16
	goto s
r:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cr = 92
	*(*uint8)(unsafe.Add(a, uint32(cq+g))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aL:
	ai = aS
	goto aM
aN:
	cp = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cp
	m.G0 = q + 16
	goto r
q:
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cA = 47
	*(*uint8)(unsafe.Add(a, uint32(cz+g))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aI:
	aj = aV
	goto aJ
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cy
	m.G0 = r + 16
	goto q
p:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cJ = 8
	*(*uint8)(unsafe.Add(a, uint32(cI+g))) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aF:
	ak = aY
	goto aG
aH:
	cH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cH
	m.G0 = s + 16
	goto p
o:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cS = 12
	*(*uint8)(unsafe.Add(a, uint32(cR+g))) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aC:
	al = a1
	goto aD
aE:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cQ
	m.G0 = t + 16
	goto o
n:
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c1 = 10
	*(*uint8)(unsafe.Add(a, uint32(c0+g))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
az:
	am = a4
	goto aA
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cZ
	m.G0 = u + 16
	goto n
m:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	da = 13
	*(*uint8)(unsafe.Add(a, uint32(c9+g))) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
aw:
	an = a7
	goto ax
ay:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c8
	m.G0 = v + 16
	goto m
l:
	di = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dj = 9
	*(*uint8)(unsafe.Add(a, uint32(di+g))) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g + 1
	goto a
at:
	ao = ba
	goto au
av:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	m.G0 = w + 16
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	bh = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	bg = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bg | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	bk = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bk | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	bj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bj | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bj | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	bm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bm | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bm | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	bl = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bl | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bl | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049171, f+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
