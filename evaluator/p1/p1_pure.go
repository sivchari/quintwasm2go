package p1

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p0"
	"unsafe"
)

func Fn20(m *base.Module) {
	return
}
func Fn248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, k, T, l, u, U, V, v, w, f, g, n, o, p, d int32
	var q, x, W, X, Y, Z, y, r, aa, z, ab, ac, ad, A, h, ae int32
	var c, i, B, s, C, af, D, E, j, F, ag, G, H, ah, ai, aj int32
	var ak, I, t, al, J, K, am, an, ao, ap, aq, ar, L, N, O int32
	var P, Q, e, R, as, at, au, av, aw int64
	S = m.G0
	b = S - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&7 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 3 {
		goto c
	}
	L = k + 4
	N = 0
	O = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 80
	return
c:
	Fn254(m, b+32, l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == -1 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+57))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+67)) = V
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	g = Fn1865(m, 396)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	n = Fn1865(m, 8)
	a = m.M
	if n == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if v&1 != 0 {
		goto d
	}
	o = f
	p = f<<3 | 1
	Q = base.I64_extend_i32_u(w)
n:
	e = Q<<32 | base.I64_extend_i32_u(o)
	if P < e {
		goto d
	}
	if uint64(e+268435456) < 536870912 {
		goto o
	}
	d = Fn1865(m, 56)
	a = m.M
	if d == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	q = d + 8
q:
	R = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Fn268(m, b+72, b+76)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = Fn291(m, b+36)
	a = m.M
	Fn664(m, b+8, X, W, x, q)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y&1 != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z + 1
a:
	if base.B2i32(R < e) == 0 {
		o = o + 1
		p = p + 8
		Q = int64(uint64(R) >> 32)
		goto n
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = aq
	N = ar
	O = ap
	goto g
p:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto h
j:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+53)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+67))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	A = b + 16
	h = b + 32
	ae = m.G0
	c = ae - 64
	m.G0 = c
	i = Fn1864(m, 396)
	a = m.M
	if i == 0 {
		goto s
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i)+392)) = B
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	s = Fn1864(m, 8)
	a = m.M
	if s == B {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967297
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	af = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	at = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = av
	D = Fn246(m, c+24)
	a = m.M
	if D == C {
		goto u
	}
	E = D
v:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j&7 != 0 {
		goto w
	}
	F = j + -8
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ag + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto f
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	Fn268(m, c+56, c+60)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = Fn291(m, c+16)
	a = m.M
	Fn664(m, c, ai, ah, H, j)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&1 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak + 1
b:
	K = Fn246(m, c+24)
	a = m.M
	if K != 0 {
		E = K
		goto v
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if am == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1867(m, an)
	a = m.M
y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ao
	aw = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(A))) = aw
	m.G0 = c + 64
	goto e
k:
	Fn663(m, b+16, l, f)
	a = m.M
	goto e
o:
	q = p
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y&7 != 0 {
		goto a
	}
	r = y + -8
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	z = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if z != 0 {
		goto a
	}
	Fn244(m, b+76)
	a = m.M
	goto a
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn34(m, 4, 8)
	a = m.M
	goto f
s:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I&7 != 0 {
		goto b
	}
	t = I + -8
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	J = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	if J != 0 {
		goto b
	}
	Fn244(m, c+60)
	a = m.M
	goto b
}
func Fn254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c6, b, e, c7, c8, n, c9, da, br, R, db, dc, au, dd, av, bs int32
	var de, aw, df, bt, ax, dg, d, S, bu, ay, dh, az, B, aA, bv, di int32
	var dj, dk, dl, bw, aB, dm, bx, dn, do, by, T, dp, c, U, bz, aC int32
	var bA, dq, bB, bC, V, bD, dr, bE, bF, ds, dt, du, dv, bG, aD, dw int32
	var bH, bI, dx, dy, dz, dA, dB, dC, C, W, bJ, dD, dE, dF, bK, X int32
	var dG, bL, dH, bM, dI, Y, w, aE, bN, aF, bO, D, dJ, bP, dK, bQ int32
	var bR, aG, dL, bS, bT, dM, bU, bV, dN, bW, E, F, aH, aI, f, G int32
	var H, aJ, aK, g, dO, bX, dP, bY, Z, aa, dQ, h, dR, dS, bZ, ab int32
	var b0, dT, dU, aL, b1, b2, o, dV, dW, dX, dY, dZ, d0, d1, d2, s int32
	var d3, aM, d4, ac, ad, d5, i, d6, d7, b3, ae, b4, d8, d9, aN, b5 int32
	var b6, p, ea, eb, ec, ed, ee, ef, eg, eh, aO, af, b7, ei, ag, b8 int32
	var ej, t, aP, b9, aQ, ca, ek, cb, aR, aS, el, em, en, eo, ep, aT int32
	var cc, eq, ah, ai, aj, er, j, es, et, cd, ak, ce, eu, ev, aU, cf int32
	var cg, q, ew, ex, ey, ez, eA, eB, eC, eD, aV, aW, ch, ci, cj, ck int32
	var aX, cl, cm, aY, aZ, cn, co, a0, cp, cq, a1, eE, cr, cs, eF, ct int32
	var cu, u, I, a2, x, cv, cw, eG, J, eH, eI, cx, eJ, a3, a4, cy int32
	var K, a5, a6, y, al, eK, am, L, a7, cz, eL, cA, cB, N, r, cC int32
	var cD, cE, z, A, eM, cF, eN, an, a8, v, ao, cG, eO, eP, cH, cI int32
	var cJ, cK, cL, a9, cM, ba, ap, aq, cN, cO, bb, cP, bc, bd, eQ, eR int32
	var eS, eT, l, O, P, be, bf, k, bg, eU, ar, cQ, cR, cS, bh, cT int32
	var bi, eV, cU, cV, eW, bj, eX, as, cW, cX, cY, bk, cZ, bl, eY, c0 int32
	var c1, eZ, at, e0, bm, bn, bo, e1 int32
	var e2, e3, e4, e5, e6, e7, bp, c2, Q, bq, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, c3 int64
	var c4, c5, ft, fu, fv, fw, fx int64
	c6 = m.G0
	b = c6 - 208
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch e & 7 {
	default:
	case 1, 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch c7 {
	default:
	case 3:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	}
x:
	c8 = m.G0
	n = c8 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 25
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1095276
	c9 = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1095288
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn1631(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 208
	return
F:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e0
	goto a
H:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1632(m, 524, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1632(m, 32, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn34(m, 4, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if at == 0 {
		goto P
	}
	Fn34(m, at, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn34(m, 4, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cF = e + 4
	Fn252(m, b+112, cF)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eN != 0 {
		goto G
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if fl != 0 {
		goto S
	}
	an = Fn1865(m, 524)
	a = m.M
	if an == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(an)+520)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 4294967297
	a8 = Fn1865(m, 8)
	a = m.M
	if a8 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(a8))) = 4294967297
	v = Fn1865(m, 56)
	a = m.M
	if v == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967297
	ao = Fn1865(m, 8)
	a = m.M
	if ao == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = v + 8
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1095140
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
T:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	A = Fn1865(m, 32)
	a = m.M
	if A == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	fk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = fk
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = eM
	bm = A
	bn = 1095112
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	goto a
C:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn252(m, b+112, l1)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dP != 0 {
		goto F
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if ff != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1095056
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
z:
	G = 6
	H = 34
	aJ = Fn1864(m, G)
	a = m.M
	if aJ != 0 {
		goto W
	}
	Fn27(m, 1, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	E = 6
	F = 34
	aH = Fn1864(m, E)
	a = m.M
	if aH != 0 {
		goto X
	}
	Fn27(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au&7 != 0 {
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(au)))
	if dd != 3 {
		goto j
	}
	C = 0
	W = au + 4
	bJ = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	Fn252(m, b+112, l1)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dD != 1 {
		goto T
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dE
	if C == 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	bK = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if X == -1 {
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = dG + -1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bL
	if bL != 0 {
		goto f
	}
	Fn1867(m, X)
	a = m.M
f:
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	bM = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto a
	}
	dI = m.G0
	Y = dI - 16
	m.G0 = Y
	w = *(*int32)(unsafe.Add(a, uint32(b+8|4)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+392))
	if aE == 0 {
		goto k
	}
	bN = aE
Z:
	aF = base.I32_ctz(bN)
	bO = w + 8 + aF*12
	D = bO + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	switch dJ {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto b
	}
	Fn251(m, D)
	a = m.M
b:
	if aF == 31 {
		goto k
	}
	bV = int32(-2) << (uint(aF) % 32) & aE
	if bV != 0 {
		bN = bV
		goto Z
	}
k:
	if w == -1 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bW = dN + -1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bW
	if bW != 0 {
		goto l
	}
	Fn1867(m, w)
	a = m.M
l:
	m.G0 = Y + 16
	goto a
B:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	goto a
A:
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	br = *(*int32)(unsafe.Add(a, uint32(e+8)))
	R = Fn1865(m, 56)
	a = m.M
	if R == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = 30064771072
	db = *(*int32)(unsafe.Add(a, uint32(br)+392))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(R))) = br + 8
	goto a
j:
	Fn254(m, b+112, e+4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs == -1 {
		goto U
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e5
	de = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bs {
	case 0:
		goto ac
	default:
	case 2:
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = e7
	df = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	bt = b + 172
	ax = b + 112
	dg = m.G0
	d = dg - 32
	m.G0 = d
	S = Fn1864(m, 396)
	a = m.M
	if S == 0 {
		goto ae
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(S)+392)) = bu
	*(*int64)(unsafe.Add(a, uint32(S))) = 4294967297
	ay = Fn1864(m, 8)
	a = m.M
	if ay == bu {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(ay))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if dh&1 != 0 {
		goto m
	}
	bp = *(*int64)(unsafe.Add(a, uint32(ax)))
	c2 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if c2 < bp {
		goto m
	}
	az = base.I32_wrap_i64(bp)<<3 | 1
	Q = bp
ag:
	if uint64(Q+268435456) < 536870912 {
		goto ah
	}
	B = Fn1864(m, 56)
	a = m.M
	if B == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967297
	aA = B + 8
aj:
	bq = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	Fn268(m, d+24, d+28)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dj = Fn291(m, d+16)
	a = m.M
	Fn664(m, d, dj, di, bv, aA)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if dk&1 != 0 {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dl + 1
g:
	if base.B2i32(bq < Q)|base.B2i32(c2 < bq) != 1 {
		az = az + 8
		Q = bq
		goto ag
	}
m:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = dn
	e8 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(bt))) = e8
	m.G0 = d + 32
n:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = dC
	W = dB
	bJ = dA
	goto Y
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fa
	do = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = do
	by = b + 172
	T = b + 112
	dp = m.G0
	c = dp - 64
	m.G0 = c
	U = Fn1864(m, 396)
	a = m.M
	if U == 0 {
		goto al
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(U)+392)) = bz
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967297
	aC = Fn1864(m, 8)
	a = m.M
	if aC == bz {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(aC))) = 4294967297
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	dq = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	fb = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fd
	bB = Fn246(m, c+24)
	a = m.M
	if bB == bA {
		goto an
	}
	bC = bB
ao:
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	if V&7 != 0 {
		goto ap
	}
	bD = V + -8
	dr = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dr + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if bE == 0 {
		goto o
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bF
	Fn268(m, c+56, c+60)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dt = Fn291(m, c+16)
	a = m.M
	Fn664(m, c, dt, ds, bF, V)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if du&1 != 0 {
		goto aq
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + 1
h:
	bI = Fn246(m, c+24)
	a = m.M
	if bI != 0 {
		bC = bI
		goto ao
	}
an:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dx == 0 {
		goto ar
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn1867(m, dy)
	a = m.M
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = dz
	fe = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(by))) = fe
	m.G0 = c + 64
	goto n
ad:
	Fn663(m, b+172, av, aw)
	a = m.M
	goto n
ai:
	Fn34(m, 8, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn34(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aA = az
	goto aj
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bw&7 != 0 {
		goto g
	}
	aB = bw + -8
	dm = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	if bx != 0 {
		goto g
	}
	Fn244(m, d+28)
	a = m.M
	goto g
o:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn34(m, 4, 8)
	a = m.M
	goto o
al:
	Fn34(m, 4, 396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bG&7 != 0 {
		goto h
	}
	aD = bG + -8
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	bH = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	if bH != 0 {
		goto h
	}
	Fn244(m, c+60)
	a = m.M
	goto h
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto b
	}
	Fn294(m, D)
	a = m.M
	goto b
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if bR&7 != 0 {
		goto b
	}
	aG = bR + -8
	dL = *(*int32)(unsafe.Add(a, uint32(aG)))
	bS = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bS
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aG
	if bS != 0 {
		goto b
	}
	Fn244(m, Y+12)
	a = m.M
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
at:
	aI = Fn1864(m, F)
	a = m.M
	if aI != 0 {
		goto au
	}
	Fn27(m, 1, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.MemoryCopy(m, aH, int32(1089900), E)
	goto at
av:
	f = Fn1864(m, 36)
	a = m.M
	if f == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	goto as
au:
	base.MemoryCopy(m, aI, int32(1089906), F)
	goto av
aw:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto a
ay:
	aK = Fn1864(m, H)
	a = m.M
	if aK != 0 {
		goto az
	}
	Fn27(m, 1, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.MemoryCopy(m, aJ, int32(1089900), G)
	goto ay
aA:
	g = Fn1864(m, 36)
	a = m.M
	if g == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	goto ax
az:
	base.MemoryCopy(m, aK, int32(1089940), H)
	goto aA
aB:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX + dO<<2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b + 168
	Z = b + 184
	aa = b + 172
	dQ = m.G0
	h = dQ - 48
	m.G0 = h
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = dR
aC:
	if ab == dS {
		goto aD
	}
	b0 = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0
	Fn254(m, h, ab)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if dT != -1 {
		goto aE
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = dU
aF:
	o = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if o == 0 {
		goto aG
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if dV == 0 {
		goto aH
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn1867(m, dW)
	a = m.M
aH:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if dX == 0 {
		goto aI
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Fn1867(m, dY)
	a = m.M
aI:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if dZ == 0 {
		goto aJ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	Fn1867(m, d0)
	a = m.M
aJ:
	Fn1867(m, o)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b2
aD:
	*(*int32)(unsafe.Add(a, uint32(Z))) = -1
aK:
	m.G0 = h + 48
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 == -1 {
		goto aL
	}
	s = Fn1865(m, 48)
	a = m.M
	if s == 0 {
		goto Q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d3
	fg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(s))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	fh = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	ac = b + 196
	ad = b + 112
	d5 = m.G0
	i = d5 - 48
	m.G0 = i
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = d6
aM:
	if ae == d7 {
		goto aN
	}
	b4 = ae + 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = b4
	Fn254(m, i, ae)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d8 != -1 {
		goto aO
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = d9
aP:
	p = *(*int32)(unsafe.Add(a, uint32(b3)))
	if p == 0 {
		goto aQ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if ea == 0 {
		goto aR
	}
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn1867(m, eb)
	a = m.M
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ec == 0 {
		goto aS
	}
	ed = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn1867(m, ed)
	a = m.M
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ee == 0 {
		goto aT
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)+28))
	Fn1867(m, ef)
	a = m.M
aT:
	Fn1867(m, p)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b6
aN:
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
aU:
	m.G0 = i + 48
	eh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if eh == -1 {
		goto aV
	}
	aO = 12
	af = 1
	b7 = s
aW:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if af != ei {
		aT = b7
		goto p
	}
	ag = b + 144
	b8 = 1
	ej = m.G0
	t = ej - 16
	m.G0 = t
	aP = b8 + af
	if uint32(b8) <= uint32(aP) {
		goto aX
	}
	b9 = 0
	Fn27(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	goto aK
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aL != -1 {
		goto aY
	}
	b2 = b1
	goto aF
aE:
	Fn613(m, h+36, h)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aL == -2 {
		ab = b0
		goto aC
	}
	goto aZ
i:
	x = u << 5
	cv = 0
	if 134217727 < uint32(u) {
		at = cv
		goto e
	}
	if 2147483644 < uint32(x) {
		at = cv
		goto e
	}
	if x != 0 {
		goto a0
	}
	a4 = 4
	cy = 0
a1:
	if u == 0 {
		cE = 0
		goto a2
	}
	K = I
	a5 = 0
a3:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	y = a6 << 2
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(K)))
	if a6 == 0 {
		N = 4
		goto q
	}
	am = Fn1865(m, y)
	a = m.M
	if am == 0 {
		goto O
	}
	L = 0
a4:
	if y == L {
		N = am
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(al+L)))
	if a7&7 != 0 {
		goto a5
	}
	cz = a7 + -8
	eL = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = eL + 1
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if cA == 0 {
		goto N
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(am+L))) = a7
	cB = L + 4
	if y != cB {
		L = cB
		goto a4
	}
	N = am
q:
	r = a4 + a5<<5
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = al + y
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = eK
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N + y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	cC = a5 + 1
	cD = K + 12
	if cD != I+u*12 {
		K = cD
		a5 = cC
		goto a3
	}
	cE = cC
a2:
	if a2 != 0 {
		Fn1868(m, I)
		a = m.M
	}
	z = Fn1865(m, 24)
	a = m.M
	if z == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	bm = z
	bn = 1095084
	goto d
aL:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cu != 0 {
		bo = cu
		goto c
	}
	u = bY
	I = 4
	a2 = 0
	goto i
a6:
	eg = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN
	goto aU
a7:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if aN != -1 {
		goto a6
	}
	b6 = b5
	goto aP
aO:
	Fn613(m, i+36, i)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aN == -2 {
		ae = b4
		goto aM
	}
	goto a7
r:
	aY = 0
a8:
	aZ = aX + aY*12
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if co == 0 {
		goto a9
	}
	a0 = cn
	cp = co
ba:
	cq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cq&7 != 0 {
		goto s
	}
	a1 = cq + -8
	eE = *(*int32)(unsafe.Add(a, uint32(a1)))
	cr = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	if cr != 0 {
		goto s
	}
	Fn244(m, b+112)
	a = m.M
s:
	cs = cp + -1
	if cs != 0 {
		a0 = a0 + 4
		cp = cs
		goto ba
	}
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eF != 0 {
		Fn1868(m, cn)
		a = m.M
	}
	ct = aY + 1
	if ct != ck {
		aY = ct
		goto a8
	}
	if cl != 0 {
		Fn1868(m, aX)
		a = m.M
	}
	bo = cm
	goto c
aV:
	ci = 1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cj == 0 {
		u = ci
		I = s
		a2 = aM
		goto i
	}
	ck = ci
	aX = s
	cl = aM
	cm = cj
	goto r
bb:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ch != 0 {
		ck = ah
		aX = aV
		cl = aW
		cm = ch
		goto r
	}
	if aW != -1 {
		u = ah
		I = aV
		a2 = aW
		goto i
	}
	bo = aV
	goto c
p:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+196))
	cc = aT + aO
	eq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = eq
	*(*int64)(unsafe.Add(a, uint32(cc))) = fi
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = b + 196
	aj = b + 112
	er = m.G0
	j = er - 48
	m.G0 = j
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	et = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = es
bc:
	if ak == et {
		goto bd
	}
	ce = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = ce
	Fn254(m, j, ak)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if eu != -1 {
		goto be
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cg = ev
bf:
	q = *(*int32)(unsafe.Add(a, uint32(cd)))
	if q == 0 {
		goto bg
	}
	ew = *(*int32)(unsafe.Add(a, uint32(q)))
	if ew == 0 {
		goto bh
	}
	ex = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn1867(m, ex)
	a = m.M
bh:
	ey = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ey == 0 {
		goto bi
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Fn1867(m, ez)
	a = m.M
bi:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if eA == 0 {
		goto bj
	}
	eB = *(*int32)(unsafe.Add(a, uint32(q)+28))
	Fn1867(m, eB)
	a = m.M
bj:
	Fn1867(m, q)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(cd))) = cg
bd:
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
bk:
	m.G0 = j + 48
	eD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if eD != -1 {
		aO = aO + 12
		af = ah
		b7 = aT
		goto aW
	}
	goto bb
bl:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aT = ep
	goto p
aX:
	aQ = 4
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	ek = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cb = ca << 1
	if uint32(aP) < uint32(cb) {
		goto bm
	}
	aR = aP
bn:
	if uint32(aR) < uint32(aQ) {
		goto bo
	}
	aS = aR
bp:
	Fn433(m, t+aQ, ca, ek, aS, 4, 12)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if el != 1 {
		goto bq
	}
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	en = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn27(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	aR = cb
	goto bn
bo:
	aS = aQ
	goto bp
bq:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = eo
	m.G0 = t + 16
	goto bl
br:
	eC = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	goto bk
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if aU != -1 {
		goto br
	}
	cg = cf
	goto bf
be:
	Fn613(m, j+36, j)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if aU == -2 {
		ak = ce
		goto bc
	}
	goto bs
a0:
	cw = 4
	eG = m.G0
	J = eG - 16
	m.G0 = J
	if uint32(cw) <= uint32(x) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	eH = Fn1872(m, J+12, 4, x)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eH != 0 {
		goto bu
	}
	cx = eI
bv:
	a3 = cx
bw:
	m.G0 = J + 16
	if a3 == 0 {
		at = cw
		goto e
	}
	a4 = a3
	cy = u
	goto a1
bt:
	eJ = Fn1864(m, x)
	a = m.M
	a3 = eJ
	goto bw
bu:
	cx = 0
	goto bv
S:
	cG = e + 8
	Fn252(m, b+112, cG)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eO == 1 {
		eP = *(*int32)(unsafe.Add(a, uint32(b)+116))
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eP
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if fm == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1095056
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
		goto a
	}
	Fn254(m, b+112, cF)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cI == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cI
	Fn613(m, b+172, b+24)
	a = m.M
	Fn254(m, b+112, cG)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cK != -1 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
by:
	bj = b + 172
	eX = m.G0
	as = eX - 16
	m.G0 = as
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if cX == 0 {
		goto bz
	}
	cY = cX
	bk = cW
bA:
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cZ&7 != 0 {
		goto t
	}
	bl = cZ + -8
	eY = *(*int32)(unsafe.Add(a, uint32(bl)))
	c0 = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = c0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bl
	if c0 != 0 {
		goto t
	}
	Fn244(m, as+12)
	a = m.M
t:
	c1 = cY + -1
	if c1 != 0 {
		cY = c1
		bk = bk + 4
		goto bA
	}
bz:
	eZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if eZ == 0 {
		goto bB
	}
	Fn1867(m, cW)
	a = m.M
bB:
	m.G0 = as + 16
	goto a
bx:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	Fn613(m, b+144, b+56)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 != 0 {
		goto bC
	}
	cM = 1
	bc = cM
	bd = cM
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	eQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if eQ != 1 {
		goto bD
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	ft = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = fu
	eT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eT
	l = Fn1864(m, 40)
	a = m.M
	if l != 0 {
		goto bE
	}
	Fn34(m, 4, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ba = cL
	ap = a9
	aq = 1
bF:
	if ap&1 == 0 {
		bb = aq
		goto bG
	}
	c3 = base.I64_extend_i32_u(aq) * base.I64_extend_i32_u(ba)
	if base.I32_wrap_i64(int64(uint64(c3)>>32)) != 0 {
		cP = aq
		goto v
	}
	cN = base.I32_wrap_i64(c3)
	cO = 1
	if ap == cO {
		bc = cN
		bd = cO
		goto u
	}
	bb = cN
bG:
	c4 = base.I64_extend_i32_u(ba)
	c5 = c4 * c4
	if base.I32_wrap_i64(int64(uint64(c5)>>32)) != 0 {
		cP = bb
		goto v
	}
	ba = base.I32_wrap_i64(c5)
	ap = int32(uint32(ap) >> 1)
	aq = bb
	goto bF
v:
	bc = cP
	bd = 0
	goto u
bD:
	O = 6
	P = 79
	be = Fn1864(m, O)
	a = m.M
	if be != 0 {
		goto bH
	}
	Fn27(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = eR
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = a9
	fv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l))) = fx
	bm = l
	bn = 1095248
	goto d
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	bg = b + 144
	eU = m.G0
	ar = eU - 16
	m.G0 = ar
	cQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if cR == 0 {
		goto bJ
	}
	cS = cR
	bh = cQ
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cT&7 != 0 {
		goto w
	}
	bi = cT + -8
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	cU = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cU
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bi
	if cU != 0 {
		goto w
	}
	Fn244(m, ar+12)
	a = m.M
w:
	cV = cS + -1
	if cV != 0 {
		cS = cV
		bh = bh + 4
		goto bK
	}
bJ:
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if eW == 0 {
		goto bL
	}
	Fn1867(m, cQ)
	a = m.M
bL:
	m.G0 = ar + 16
	goto by
bM:
	bf = Fn1864(m, P)
	a = m.M
	if bf != 0 {
		goto bN
	}
	Fn27(m, 1, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	base.MemoryCopy(m, be, int32(1088664), O)
	goto bM
bO:
	k = Fn1864(m, 36)
	a = m.M
	if k == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	goto bI
bN:
	base.MemoryCopy(m, bf, int32(1095168), P)
	goto bO
bP:
	Fn34(m, 4, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var gR, b, gS, a2, j, c, cq, cr, gT, gU, cs, ct, a3, a4, cu, cv int32
	var ag, cw, gV, gW, ah, r, cx, cy, cz, cA, a5, cB, cC, cD, gX, cE int32
	var cF, a6, a7, a8, cG, s, cH, gY, gZ, g0, g1, ai, aj, cI, cJ, a9 int32
	var O, P, t, cK, ba, cL, cM, cN, g2, cO, cP, cQ, bb, u, cR, ak int32
	var g3, al, g4, g5, g6, cS, cT, bc, h, k, am, g7, cU, Q, R, p int32
	var bd, cV, g8, g9, ha, hb, an, hc, cW, cX, cY, be, bf, bg, bh, cZ int32
	var c0, hd, ao, he, hf, hg, hh, hi, c1, hj, hk, hl, c2, hm, c3, bi int32
	var hn, c4, bj, ho, c5, c6, c7, c8, c9, da, db, ap, dc, dd, de, bk int32
	var df, dg, v, dh, di, bl, hp, dj, hq, dk, hr, dl, bm, hs, bn, dm int32
	var dn, bo, bp, aq, w, do, ht, dp, dq, hu, dr, ds, hv, dt, du, hw int32
	var dv, dw, hx, dx, ar, as, hy, hz, hA, at, bq, hB, dy, hC, hD, dz int32
	var hE, hF, dA, dB, dC, hG, dD, hH, au, av, hI, hJ, n, dE, dF, dG int32
	var dH, dI, dJ, br, bs, dK, dL, bt, dM, dN, bu, dO, dP, dQ, dR, dS int32
	var hK, dT, dU, dV, bv, dW, x, dX, dY, hL, hM, hN, hO, aw, ax, dZ int32
	var d0, bw, d1, ay, d2, hP, hQ, az, y, d3, d4, d5, d6, bx, d7, d8 int32
	var d9, hR, ea, eb, by, bz, bA, ec, z, ed, hS, hT, hU, hV, aA, aB int32
	var ee, ef, bB, S, T, A, eg, bC, eh, ei, ej, hW, ek, el, em, bD int32
	var B, en, aC, hX, aD, hY, hZ, h0, eo, ep, bE, eq, h1, o, h2, i int32
	var l, aE, h3, er, U, V, q, bF, es, h4, h5, h6, h7, aF, h8, et int32
	var eu, ev, bG, bH, bI, bJ, ew, ex, h9, aG, ia, ib, ic, id, ie, ey int32
	var ig, ih, ii, ez, ij, eA, bK, ik, eB, bL, il, eC, eD, eE, eF, eG int32
	var eH, eI, aH, eJ, eK, eL, bM, eM, eN, C, eO, eP, bN, im, eQ, in int32
	var eR, io, eS, bO, ip, bP, eT, eU, bQ, bR, aI, D, eV, iq, eW, eX int32
	var ir, eY, eZ, is, e0, e1, it, e2, e3, iu, e4, iv, e5, aJ, iw, d int32
	var ix, W, iy, aK, e6, iz, E, e7, e8, e9, fa, bS, fb, iA, aL, fc int32
	var bT, bU, bV, iB, iC, fd, iD, iE, bW, fe, ff, fg, iF, X, bX, fh int32
	var e, iG, Y, iH, aM, fi, iI, F, fj, fk, fl, fm, bY, fn, iJ, aN int32
	var fo, bZ, b0, b1, iK, iL, fp, iM, iN, b2, fq, fr, fs, iO, Z, iP int32
	var iQ, iR, aO, aP, ft, iS, fu, aQ, iT, f, iU, aa, iV, aR, fv, iW int32
	var G, fw, fx, fy, fz, b3, fA, iX, aS, fB, b4, b5, b6, iY, iZ, fC int32
	var i0, i1, b7, fD, fE, fF, i2, ab, H, fG, i3, i4, aT, I, fH, fI int32
	var fJ, fK, J, fL, fM, i5, i6, i7, i8, aU, aV, b8, b9, ca, fN, fO int32
	var fP, fQ, fR, fS, cb, fT, fU, fV, i9, fW, fX, ac, ad, K, fY, fZ int32
	var cc, f0, f1, ja, f2, f3, cd, f4, f5, L, aW, jb, aX, jc, jd, je int32
	var f6, f7, ce, g, jf, ae, jg, aY, f8, jh, N, f9, ga, gb, gc, cf int32
	var gd, ji, aZ, ge, cg, ch, ci, jj, jk, gf, jl, jm, cj, gg, gh, gi int32
	var jn, af, jo, jp, jq, a0, a1 int32
	var gj, jr, js, jt, ju, gk, gl, gm, gn, jv, gp, gq, gr, gs, gt, ck int64
	var cl, gu, gv, gw, gx, gy, gz, gA, jw, gB, gC, gD, gE, gF, cm, cn int64
	var gG, gH, gI, gJ, gK, jx, gL, gM, gN, gO, gP, co, cp, gQ int64
	gR = m.G0
	b = gR - 128
	m.G0 = b
	gS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = l0
	j = gS
F:
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	cq = c & 7
	if cq == 0 {
		goto G
	}
	switch cq + -1 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	cs = c >> 31
	ct = c >> 3
K:
	a3 = 5
	a4 = 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((ct^base.I32_rotl(base.I32_rotl(j, a3)*a4, a3))*a4, a3) ^ cs) * a4
a:
	m.G0 = b + 128
	return
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ft = 5
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl(j, ft) ^ ft) * 656542357
	iS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = Fn1865(m, 56)
	a = m.M
	if aQ == 0 {
		goto M
	}
	iT = *(*int32)(unsafe.Add(a, uint32(fu)+776))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fu + 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	f = b + 56
	iU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aa = iU
O:
	if aa == 0 {
		goto m
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aa == iV {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa + 16
	fF = aa
Q:
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i2 + -1
	ab = fF
f:
	if ab != 0 {
		goto R
	}
	gH = 0
	co = gH
	cp = gH
S:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if jo != 0 {
		jp = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, jp)
		a = m.M
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = 5
	a1 = 656542357
	gQ = 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(jq, a0)^base.I32_wrap_i64(cp))*a1, a0)^base.I32_wrap_i64(int64(uint64(cp)>>(uint(gQ)%64))))*a1, a0)^base.I32_wrap_i64(co))*a1, a0) ^ base.I32_wrap_i64(int64(uint64(co)>>(uint(gQ)%64)))) * a1
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl(j, int32(5)) ^ 6) * 656542357
	iv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = Fn1865(m, 56)
	a = m.M
	if aJ == 0 {
		goto U
	}
	iw = *(*int32)(unsafe.Add(a, uint32(e5)+520))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	d = b + 56
	ix = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = ix
V:
	if W == 0 {
		goto n
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W == iy {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W + 8
	fg = W
X:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iF + -1
	X = fg
g:
	if X != 0 {
		goto Y
	}
	gx = 0
	cm = gx
	cn = gx
Z:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iP != 0 {
		iQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, iQ)
		a = m.M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = 5
	aP = 656542357
	gG = 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(iR, aO)^base.I32_wrap_i64(cn))*aP, aO)^base.I32_wrap_i64(int64(uint64(cn)>>(uint(gG)%64))))*aP, aO)^base.I32_wrap_i64(cm))*aP, aO) ^ base.I32_wrap_i64(int64(uint64(cm)>>(uint(gG)%64)))) * aP
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl(j, int32(5)) ^ 7) * 656542357
	i = b + 56
	l = c + 8
	aE = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(l)))
	switch h3 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eu = l
	ev = c + 20
	bG = h7
ad:
	eE = eu
	eF = aE
	eG = ev
	eH = 0
	eI = bG
	aH = bG
	eJ = aE
	eK = aE
	eL = aE
ae:
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = gw
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = eF
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = eK
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = eL
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = eE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = gw
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aH
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(eN) <= uint32(eM) {
		aI = bM
		goto h
	}
	C = eM
	eO = bM
	eP = eN
	bN = bM
af:
	if eO != 0 {
		goto ag
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(C) < uint32(im) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C + 1
	aI = bN
h:
	if aI == 0 {
		goto a
	}
	D = b + 56
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	iq = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = iq + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	if eW != 0 {
		goto ai
	}
	Fn245(m, D)
	a = m.M
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = ir + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	if eY != 0 {
		goto aj
	}
	Fn245(m, b+60)
	a = m.M
aj:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	is = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = is + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	if e0 != 0 {
		goto ak
	}
	Fn338(m, b+64)
	a = m.M
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	it = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = it + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	if e2 != 0 {
		goto al
	}
	Fn245(m, b+68)
	a = m.M
al:
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iu = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = iu + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 != 0 {
		goto am
	}
	Fn245(m, b+72)
	a = m.M
am:
	goto a
an:
	h1 = m.G0
	o = h1 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1086101
	h2 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(h2)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 1086120
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn1631(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ay = (base.I32_rotl(j, int32(5)) ^ 9) * 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch d2&3 + -1 {
	default:
	case 1, 2:
		goto ap
	}
	az = c + 9
	y = int32(uint32(d2) >> 2)
aq:
	if uint32(y) < 4 {
		S = ay
		T = az
		A = y
		goto o
	}
	d3 = y + -4
	d4 = (int32(uint32(d3)>>2) + 1) & 3
	if d4 == 0 {
		by = ay
		bz = az
		bA = y
		goto ar
	}
	d5 = d4
	d6 = ay
	bx = az
	d7 = y
as:
	d8 = d7 + -4
	d9 = bx + 4
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	ea = (hR ^ base.I32_rotl(d6, int32(5))) * 656542357
	eb = d5 + -1
	if eb != 0 {
		d5 = eb
		d6 = ea
		bx = d9
		d7 = d8
		goto as
	}
	by = ea
	bz = d9
	bA = d8
ar:
	if uint32(d3) < 12 {
		S = by
		T = bz
		A = bA
		goto o
	}
	ec = by
	z = bz
	ed = bA
at:
	hS = *(*int32)(unsafe.Add(a, uint32(z+12)))
	hT = *(*int32)(unsafe.Add(a, uint32(z+8)))
	hU = *(*int32)(unsafe.Add(a, uint32(z+4)))
	hV = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = 5
	aB = 656542357
	ee = (hS ^ base.I32_rotl((hT^base.I32_rotl((hU^base.I32_rotl((hV^base.I32_rotl(ec, aA))*aB, aA))*aB, aA))*aB, aA)) * aB
	ef = z + 16
	bB = ed + -16
	if 3 < uint32(bB) {
		ec = ee
		z = ef
		ed = bB
		goto at
	}
	S = ee
	T = ef
	A = bB
o:
	if A == 0 {
		bE = S
		goto p
	}
	eg = A & 3
	if eg != 0 {
		goto au
	}
	em = T
	bD = S
av:
	if uint32(A) < 4 {
		bE = bD
		goto p
	}
	B = em
	en = bD
aw:
	aC = 5
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aD = 656542357
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	eo = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(en, aC)^hX)*aD, aC)^hY)*aD, aC)^hZ)*aD, aC) ^ h0) * aD
	ep = B + 4
	if ep != T+A {
		B = ep
		en = eo
		goto aw
	}
	bE = eo
p:
	eq = (base.I32_rotl(bE, int32(5)) ^ 255) * 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = eq
	a2 = c + 4
	j = eq
	goto F
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (d1 ^ base.I32_rotl(j, int32(5))) * 656542357
	goto a
J:
	d1 = 15
	goto q
I:
	d1 = 14
	goto q
ax:
	dF = 5
	dG = 656542357
	dH = (base.I32_rotl(j, dF) ^ 16) * dG
	*(*int32)(unsafe.Add(a, uint32(l1))) = dH
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dJ = (base.I32_rotl(dH, dF) ^ dI) * dG
	*(*int32)(unsafe.Add(a, uint32(l1))) = dJ
	if dI == 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = (br ^ base.I32_rotl(dJ, int32(5))) * 656542357
	if br == 0 {
		bw = bs
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = 2
	bt = br << (uint(dL) % 32)
	dM = bt + -4
	dN = (int32(uint32(dM)>>(uint(dL)%32)) + 1) & 3
	if dN == 0 {
		dV = dK
		bv = bs
		dW = bt
		goto ay
	}
	bu = dK
	dO = bs
	dP = bt
	dQ = 0 - dN
az:
	dR = dP + -4
	dS = bu + 4
	hK = *(*int32)(unsafe.Add(a, uint32(bu)))
	dT = (hK ^ base.I32_rotl(dO, int32(5))) * 656542357
	dU = dQ + 1
	if dU != 0 {
		bu = dS
		dO = dT
		dP = dR
		dQ = dU
		goto az
	}
	dV = dS
	bv = dT
	dW = dR
ay:
	if uint32(dM) < 12 {
		bw = bv
		goto r
	}
	x = dV
	dX = bv
	dY = dW
aA:
	hL = *(*int32)(unsafe.Add(a, uint32(x+12)))
	hM = *(*int32)(unsafe.Add(a, uint32(x+8)))
	hN = *(*int32)(unsafe.Add(a, uint32(x+4)))
	hO = *(*int32)(unsafe.Add(a, uint32(x)))
	aw = 5
	ax = 656542357
	dZ = (hL ^ base.I32_rotl((hM^base.I32_rotl((hN^base.I32_rotl((hO^base.I32_rotl(dX, aw))*ax, aw))*ax, aw))*ax, aw)) * ax
	d0 = dY + -16
	if d0 != 0 {
		x = x + 16
		dX = dZ
		dY = d0
		goto aA
	}
	bw = dZ
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bw
	goto a
aB:
	ar = 5
	as = 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(j, ar)^83)*as, ar)^101)*as, ar)^116)*as, ar) ^ 255) * as
	Fn254(m, b+24, a2)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hy == -1 {
		goto aC
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ju
	Fn616(m, b+16, b+56)
	a = m.M
	gk = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hz != 1 {
		ck = gk
		cl = gk
		goto aD
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gl = 0
	at = hA
	gm = gl
	gn = gl
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn268(m, b+124, b+24)
	a = m.M
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gp = jv * -49064778989728563
	gq = 33
	gr = (int64(uint64(gp)>>(uint(gq)%64)) ^ gp) * -4265267296055464877
	if at&7 != 0 {
		goto s
	}
	bq = at + -8
	hB = *(*int32)(unsafe.Add(a, uint32(bq)))
	dy = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	if dy != 0 {
		goto s
	}
	Fn244(m, b+24)
	a = m.M
s:
	gs = int64(uint64(gr)>>(uint(gq)%64)) ^ gr + gm
	gt = gn + 1
	Fn616(m, b+8, b+56)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if hD&1 != 0 {
		at = hC
		gm = gs
		gn = gt
		goto aE
	}
	ck = gs
	cl = gt
aD:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dz == 2 {
		goto aF
	}
	if dz != 0 {
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hE == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dD = hF
aG:
	Fn1868(m, dD)
	a = m.M
i:
	hH = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = 5
	av = 656542357
	gu = 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(hH, au)^base.I32_wrap_i64(cl))*av, au)^base.I32_wrap_i64(int64(uint64(cl)>>(uint(gu)%64))))*av, au)^base.I32_wrap_i64(ck))*av, au) ^ base.I32_wrap_i64(int64(uint64(ck)>>(uint(gu)%64)))) * av
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl(j, int32(5)) ^ 4) * 656542357
	h = b + 56
	k = c + 8
	am = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	switch g7 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cX = k
	cY = c + 20
	be = hb
aK:
	c7 = cX
	c8 = am
	c9 = cY
	da = 0
	db = be
	ap = be
	dc = am
	dd = am
	de = am
aL:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = gj
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dd
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = de
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = gj
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ap
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(dg) <= uint32(df) {
		aq = bk
		goto j
	}
	v = df
	dh = bk
	di = dg
	bl = bk
aM:
	if dh != 0 {
		goto aN
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(v) < uint32(hp) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v + 1
	aq = bl
j:
	if aq == 0 {
		goto a
	}
	w = b + 56
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	ht = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = ht + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if dp != 0 {
		goto aP
	}
	Fn245(m, w)
	a = m.M
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	if dr != 0 {
		goto aQ
	}
	Fn245(m, b+60)
	a = m.M
aQ:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	if dt != 0 {
		goto aR
	}
	Fn338(m, b+64)
	a = m.M
aR:
	du = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = hw + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto aS
	}
	Fn245(m, b+68)
	a = m.M
aS:
	dw = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if dx != 0 {
		goto aT
	}
	Fn245(m, b+72)
	a = m.M
aT:
	goto a
aU:
	ag = (base.I32_rotl(j, int32(5)) ^ 2) * 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch cw&3 + -1 {
	default:
	case 1, 2:
		goto aV
	}
	ah = c + 5
	r = int32(uint32(cw) >> 2)
aW:
	if uint32(r) < 4 {
		O = ag
		P = ah
		t = r
		goto t
	}
	cx = r + -4
	cy = (int32(uint32(cx)>>2) + 1) & 3
	if cy == 0 {
		a6 = ag
		a7 = ah
		a8 = r
		goto aX
	}
	cz = cy
	cA = ag
	a5 = ah
	cB = r
aY:
	cC = cB + -4
	cD = a5 + 4
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	cE = (gX ^ base.I32_rotl(cA, int32(5))) * 656542357
	cF = cz + -1
	if cF != 0 {
		cz = cF
		cA = cE
		a5 = cD
		cB = cC
		goto aY
	}
	a6 = cE
	a7 = cD
	a8 = cC
aX:
	if uint32(cx) < 12 {
		O = a6
		P = a7
		t = a8
		goto t
	}
	cG = a6
	s = a7
	cH = a8
aZ:
	gY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	gZ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	g0 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 5
	aj = 656542357
	cI = (gY ^ base.I32_rotl((gZ^base.I32_rotl((g0^base.I32_rotl((g1^base.I32_rotl(cG, ai))*aj, ai))*aj, ai))*aj, ai)) * aj
	cJ = s + 16
	a9 = cH + -16
	if 3 < uint32(a9) {
		cG = cI
		s = cJ
		cH = a9
		goto aZ
	}
	O = cI
	P = cJ
	t = a9
t:
	if t == 0 {
		bc = O
		goto u
	}
	cK = t & 3
	if cK != 0 {
		goto a0
	}
	cQ = P
	bb = O
a1:
	if uint32(t) < 4 {
		bc = bb
		goto u
	}
	u = cQ
	cR = bb
a2:
	ak = 5
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	al = 656542357
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	cS = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(cR, ak)^g3)*al, ak)^g4)*al, ak)^g5)*al, ak) ^ g6) * al
	cT = u + 4
	if cT != P+t {
		u = cT
		cR = cS
		goto a2
	}
	bc = cS
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl(bc, int32(5)) ^ 255) * 656542357
	goto a
H:
	cu = 5
	cv = 656542357
	*(*int32)(unsafe.Add(a, uint32(l1))) = (base.I32_rotl((base.I32_rotl(j, cu)^1)*cv, cu) ^ base.B2i32(7 < uint32(c))) * cv
	goto a
a3:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = gT
	ct = gU
	goto K
G:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr == 9 {
		goto ao
	}
	switch cr {
	default:
		goto a3
	case 1:
		goto ax
	case 2:
		goto aU
	case 3, 10, 11, 12, 13:
		goto aB
	case 4:
		goto aH
	case 5:
		goto N
	case 6:
		goto T
	case 7:
		goto aa
	case 8:
		goto an
	case 9:
		goto L
	}
aV:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = gW
	r = gV
	goto aW
a0:
	ba = P
	cL = O
	cM = cK
a4:
	cN = ba + 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cO = (base.I32_rotl(cL, int32(5)) ^ g2) * 656542357
	cP = cM + -1
	if cP != 0 {
		ba = cN
		cL = cO
		cM = cP
		goto a4
	}
	cQ = cN
	bb = cO
	goto a1
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	he = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	hg = *(*int32)(unsafe.Add(a, uint32(R)+264))
	hh = *(*int32)(unsafe.Add(a, uint32(R)+268))
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	c1 = hi + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 == 0 {
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hl = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = hl + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 == 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(p)))
	c3 = hm + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(bi)))
	c4 = hn + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = c4
	if c4 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(bj)))
	c5 = ho + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c5
	if c5 == 0 {
		goto b
	}
	c6 = hf - he + (hh - hg)
	c7 = bj
	c8 = ao + c6
	c9 = Q
	da = R
	db = p
	ap = hk
	dc = bi
	dd = c6
	de = hj
	goto aL
a5:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+264))
	bh = 2
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)+268))
	if cZ == bg {
		goto a6
	}
	c0 = bf + bg<<(uint(bh)%32) + cZ<<(uint(bh)%32) + (bg^-1)<<(uint(bh)%32) + 8
a7:
	hd = *(*int32)(unsafe.Add(a, uint32(c0)))
	ao = hd
	goto d
aI:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(an)+268))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+264))
	cX = an
	cY = an + cW<<2 + 8
	be = hc - cW
	goto aK
aJ:
	cU = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch bd - base.B2i32(bd != cU) {
	default:
	case 1:
		goto a8
	case 2:
		ao = cU
		goto d
	}
	if bd&1 != 0 {
		goto a5
	}
	ha = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = ha
	goto d
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(cV)+268))
	g9 = *(*int32)(unsafe.Add(a, uint32(cV)+264))
	ao = g8 - g9
	goto d
a6:
	c0 = 1092152
	goto a7
a9:
	aq = bp
	goto j
v:
	Fn268(m, dm, l1)
	a = m.M
	if uint32(bn) < uint32(bo) {
		v = bn
		dh = dn
		di = bo
		bl = bp
		goto aM
	}
	goto a9
aN:
	dk = Fn411(m, b+56, v)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dl = hr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dk == 0 {
		aq = bm
		goto j
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = dl
	dm = dk
	dn = bm
	bo = hs
	bp = bm
	goto v
aO:
	dj = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dj
	hq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bn = dj
	dm = hq + v<<2
	dn = 0
	bo = di
	bp = bl
	goto v
aC:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	hJ = m.G0
	n = hJ - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(n))) = 1086156
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1086140
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 56
	gv = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(gv)%64) | base.I64_extend_i32_u(n+8)
	dE = 16
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(dE)<<(uint(gv)%64) | base.I64_extend_i32_u(n)
	Fn92(m, 1050157, n+dE, 1086188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == 0 {
		goto ba
	}
	m.T0[dC].(func(*base.Module, int32))(m, dA)
	a = m.M
ba:
	hG = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if hG == 0 {
		goto i
	}
	dD = dA
	goto aG
ap:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = hQ
	y = hP
	goto aq
au:
	bC = T
	eh = S
	ei = eg
bb:
	ej = bC + 1
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ek = (base.I32_rotl(eh, int32(5)) ^ hW) * 656542357
	el = ei + -1
	if el != 0 {
		bC = ej
		eh = ek
		ei = el
		goto bb
	}
	em = ej
	bD = ek
	goto av
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ia = *(*int32)(unsafe.Add(a, uint32(U)+264))
	ib = *(*int32)(unsafe.Add(a, uint32(U)+268))
	ic = *(*int32)(unsafe.Add(a, uint32(V)+264))
	id = *(*int32)(unsafe.Add(a, uint32(V)+268))
	ie = *(*int32)(unsafe.Add(a, uint32(V)))
	ey = ie + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	if ey == 0 {
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ii = *(*int32)(unsafe.Add(a, uint32(U)))
	ez = ii + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez == 0 {
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(q)))
	eA = ij + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eA
	if eA == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ik = *(*int32)(unsafe.Add(a, uint32(bK)))
	eB = ik + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eB
	if eB == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	il = *(*int32)(unsafe.Add(a, uint32(bL)))
	eC = il + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eC
	if eC == 0 {
		goto c
	}
	eD = ib - ia + (id - ic)
	eE = bL
	eF = aG + eD
	eG = U
	eH = V
	eI = q
	aH = ih
	eJ = bK
	eK = eD
	eL = ig
	goto ae
bc:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+264))
	bJ = 2
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+268))
	if ew == bI {
		goto bd
	}
	ex = bH + bI<<(uint(bJ)%32) + ew<<(uint(bJ)%32) + (bI^-1)<<(uint(bJ)%32) + 8
be:
	h9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	aG = h9
	goto e
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)+268))
	et = *(*int32)(unsafe.Add(a, uint32(aF)+264))
	eu = aF
	ev = aF + et<<2 + 8
	bG = h8 - et
	goto ad
ac:
	er = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch bF - base.B2i32(bF != er) {
	default:
	case 1:
		goto bf
	case 2:
		aG = er
		goto e
	}
	if bF&1 != 0 {
		goto bc
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = h6
	goto e
bf:
	es = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(es)+268))
	h5 = *(*int32)(unsafe.Add(a, uint32(es)+264))
	aG = h4 - h5
	goto e
bd:
	ex = 1092152
	goto be
bg:
	aI = bR
	goto h
w:
	Fn268(m, eT, l1)
	a = m.M
	if uint32(bP) < uint32(bQ) {
		C = bP
		eO = eU
		eP = bQ
		bN = bR
		goto af
	}
	goto bg
ag:
	eR = Fn411(m, b+56, C)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eS = io + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eR == 0 {
		aI = bO
		goto h
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bP = eS
	eT = eR
	eU = bO
	bQ = ip
	bR = bO
	goto w
ah:
	eQ = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eQ
	in = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bP = eQ
	eT = in + C<<2
	eU = 0
	bQ = eP
	bR = bN
	goto w
U:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	gy = 0
	bX = X
	gz = gy
	gA = gy
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fh = b + 24
	Fn268(m, bX, fh)
	a = m.M
	Fn268(m, bX+4, fh)
	a = m.M
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gB = jw * -49064778989728563
	gC = 33
	gD = (int64(uint64(gB)>>(uint(gC)%64)) ^ gB) * -4265267296055464877
	gE = int64(uint64(gD)>>(uint(gC)%64)) ^ gD + gz
	gF = gA + 1
	e = b + 56
	iG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = iG
bi:
	if Y == 0 {
		goto x
	}
	iH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Y == iH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y + 8
	fs = Y
bk:
	iO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = iO + -1
	Z = fs
k:
	if Z != 0 {
		bX = Z
		gz = gE
		gA = gF
		goto bh
	}
	cm = gE
	cn = gF
	goto Z
n:
	aK = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e6 == aK {
		X = aK
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = e6
	e7 = iz
y:
	e8 = E << 3
	e9 = e7 + e8
	fa = e9 + -4
	bS = *(*int32)(unsafe.Add(a, uint32(fa)))
	if bS == 0 {
		goto bl
	}
	fb = base.I32_ctz(bS)
	*(*int32)(unsafe.Add(a, uint32(fa))) = bS & base.I32_rotl(int32(-2), fb)
	iA = *(*int32)(unsafe.Add(a, uint32(e9+-8)))
	aL = iA + fb<<4
	fc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fc == 2 {
		goto bm
	}
	switch fc {
	default:
	case 1:
		goto bn
	}
	fg = aL + 8
	goto X
W:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto n
bm:
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(fd)+520))
	iE = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != iE {
		goto bo
	}
	Fn404(m, d)
	a = m.M
bo:
	bW = E + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bW
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = fe + e8
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = iD
	*(*int32)(unsafe.Add(a, uint32(ff))) = fd + 8
	if bW == 0 {
		X = aK
		goto g
	}
	E = bW
	e7 = fe
	goto y
bn:
	bU = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bV
	iB = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bV + iC<<3
	W = bV
	goto V
bl:
	bT = E + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT
	if bT == 0 {
		X = aK
		goto g
	}
	E = bT
	goto y
x:
	aM = 0
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi == aM {
		Z = aM
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = fi
	fj = iI
z:
	fk = F << 3
	fl = fj + fk
	fm = fl + -4
	bY = *(*int32)(unsafe.Add(a, uint32(fm)))
	if bY == 0 {
		goto bp
	}
	fn = base.I32_ctz(bY)
	*(*int32)(unsafe.Add(a, uint32(fm))) = bY & base.I32_rotl(int32(-2), fn)
	iJ = *(*int32)(unsafe.Add(a, uint32(fl+-8)))
	aN = iJ + fn<<4
	fo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fo == 2 {
		goto bq
	}
	switch fo {
	default:
	case 1:
		goto br
	}
	fs = aN + 8
	goto bk
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto x
bq:
	fp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(fp)+520))
	iN = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != iN {
		goto bs
	}
	Fn404(m, e)
	a = m.M
bs:
	b2 = F + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b2
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fr = fq + fk
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = iM
	*(*int32)(unsafe.Add(a, uint32(fr))) = fp + 8
	if b2 == 0 {
		Z = aM
		goto k
	}
	F = b2
	fj = fq
	goto z
br:
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b1
	iK = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b1 + iL<<3
	Y = b1
	goto bi
bp:
	bZ = F + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	if bZ == 0 {
		Z = aM
		goto k
	}
	F = bZ
	goto z
R:
	gI = 0
	H = ab
	gJ = gI
	gK = gI
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch fG&3 + -1 {
	default:
	case 1, 2:
		goto bu
	}
	aT = H + 1
	I = int32(uint32(fG) >> 2)
bv:
	if uint32(I) < 4 {
		ac = 0
		ad = aT
		K = I
		goto A
	}
	fH = I + -4
	fI = int32(uint32(fH)>>2) + 1
	fJ = fI & 3
	if uint32(fH) < 12 {
		fO = 0
		fP = aT
		fQ = I
		goto bw
	}
	fK = 0
	J = aT
	fL = I
	fM = fI & 2147483644
bx:
	i5 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	i6 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	i7 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	i8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aU = 5
	aV = 656542357
	b8 = (i5 ^ base.I32_rotl((i6^base.I32_rotl((i7^base.I32_rotl((i8^base.I32_rotl(fK, aU))*aV, aU))*aV, aU))*aV, aU)) * aV
	b9 = fL + -16
	ca = J + 16
	fN = fM + -4
	if fN != 0 {
		fK = b8
		J = ca
		fL = b9
		fM = fN
		goto bx
	}
	if fJ == 0 {
		ac = b8
		ad = ca
		K = b9
		goto A
	}
	fO = b8
	fP = ca
	fQ = b9
bw:
	fR = fO
	fS = fJ
	cb = fP
	fT = fQ
by:
	fU = fT + -4
	fV = cb + 4
	i9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	fW = (i9 ^ base.I32_rotl(fR, int32(5))) * 656542357
	fX = fS + -1
	if fX != 0 {
		fR = fW
		fS = fX
		cb = fV
		fT = fU
		goto by
	}
	ac = fW
	ad = fV
	K = fU
A:
	if K == 0 {
		ce = ac
		goto B
	}
	fY = K & 3
	if fY != 0 {
		goto bz
	}
	cd = ac
	f4 = ad
bA:
	if uint32(K) < 4 {
		ce = cd
		goto B
	}
	f5 = cd
	L = f4
bB:
	aW = 5
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aX = 656542357
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	f6 = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(f5, aW)^jb)*aX, aW)^jc)*aX, aW)^jd)*aX, aW) ^ je) * aX
	f7 = L + 4
	if f7 != ad+K {
		f5 = f6
		L = f7
		goto bB
	}
	ce = f6
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_rotl(ce, int32(5)) ^ 255) * 656542357
	Fn268(m, H+12, b+24)
	a = m.M
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gL = jx * -49064778989728563
	gM = 33
	gN = (int64(uint64(gL)>>(uint(gM)%64)) ^ gL) * -4265267296055464877
	gO = int64(uint64(gN)>>(uint(gM)%64)) ^ gN + gJ
	gP = gK + 1
	g = b + 56
	jf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = jf
bC:
	if ae == 0 {
		goto C
	}
	jg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ae == jg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae + 16
	gi = ae
bE:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = jn + -1
	af = gi
l:
	if af != 0 {
		H = af
		gJ = gO
		gK = gP
		goto bt
	}
	co = gO
	cp = gP
	goto S
m:
	aR = 0
	fv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fv == aR {
		ab = aR
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = fv
	fw = iW
D:
	fx = G << 3
	fy = fw + fx
	fz = fy + -4
	b3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if b3 == 0 {
		goto bF
	}
	fA = base.I32_ctz(b3)
	*(*int32)(unsafe.Add(a, uint32(fz))) = b3 & base.I32_rotl(int32(-2), fA)
	iX = *(*int32)(unsafe.Add(a, uint32(fy+-8)))
	aS = iX + fA*24
	fB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fB == 2 {
		goto bG
	}
	switch fB {
	default:
	case 1:
		goto bH
	}
	fF = aS + 8
	goto Q
P:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto m
bG:
	fC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(fC)+776))
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if G != i1 {
		goto bI
	}
	Fn404(m, f)
	a = m.M
bI:
	b7 = G + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b7
	fD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fE = fD + fx
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(fE))) = fC + 8
	if b7 == 0 {
		ab = aR
		goto f
	}
	G = b7
	fw = fD
	goto D
bH:
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b6
	iY = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b6 + iZ<<4
	aa = b6
	goto O
bF:
	b4 = G + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b4
	if b4 == 0 {
		ab = aR
		goto f
	}
	G = b4
	goto D
bu:
	i3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aT = i4
	I = i3
	goto bv
bz:
	fZ = ac
	cc = ad
	f0 = fY
bJ:
	f1 = cc + 1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	f2 = (base.I32_rotl(fZ, int32(5)) ^ ja) * 656542357
	f3 = f0 + -1
	if f3 != 0 {
		fZ = f2
		cc = f1
		f0 = f3
		goto bJ
	}
	cd = f2
	f4 = f1
	goto bA
C:
	aY = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f8 == aY {
		af = aY
		goto l
	}
	jh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = f8
	f9 = jh
E:
	ga = N << 3
	gb = f9 + ga
	gc = gb + -4
	cf = *(*int32)(unsafe.Add(a, uint32(gc)))
	if cf == 0 {
		goto bK
	}
	gd = base.I32_ctz(cf)
	*(*int32)(unsafe.Add(a, uint32(gc))) = cf & base.I32_rotl(int32(-2), gd)
	ji = *(*int32)(unsafe.Add(a, uint32(gb+-8)))
	aZ = ji + gd*24
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ge == 2 {
		goto bL
	}
	switch ge {
	default:
	case 1:
		goto bM
	}
	gi = aZ + 8
	goto bE
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto C
bL:
	gf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(gf)+776))
	jm = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != jm {
		goto bN
	}
	Fn404(m, g)
	a = m.M
bN:
	cj = N + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cj
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = gg + ga
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(gh))) = gf + 8
	if cj == 0 {
		af = aY
		goto l
	}
	N = cj
	f9 = gg
	goto E
bM:
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ci
	jj = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ci + jk<<4
	ae = ci
	goto bC
bK:
	cg = N + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cg
	if cg == 0 {
		af = aY
		goto l
	}
	N = cg
	goto E
}
func Fn269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, pD, b, H, L, u, I, bU, N, J, a4, v, fR, f, fS, pE int32
	var pF, pG, pH, pI, pJ, pK, pL, pM, df, dg, dh, w, x, y, z, d int32
	var di, aE, O, a5, A, g, fT, pN, fU, B, fV, pO, pP, dj, K, P int32
	var S, T, Z, aj, pQ, pR, au, aF, pS, pT, a6, pU, pV, bV, dk, fW int32
	var dl, dm, dn, do, dp, dq, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, k, c int32
	var aG, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var av, U, aH, aI, ir, is, pW, dr, it, iu, pX, iv, pY, ds, pZ, dt int32
	var p0, du, p1, p2, p3, iw, p4, p5, p6, dv, p7, p8, ix, p9, qa, qb int32
	var dw, C, cb, qc, iy, a7, a8, aw, dx, iz, qd, qe, qf, qg, cc, qh int32
	var iA, iB, iC, dy, dz, dA, dB, iD, iE, qi, cd, qj, qk, ql, qm, qn int32
	var iF, qo, qp, qq, iG, qr, iH, dC, qs, iI, dD, qt, iJ, iK, iL, iM int32
	var iN, iO, iP, ce, iQ, iR, iS, D, cf, qu, iT, a9, ba, ax, dE, iU int32
	var qv, qw, qx, qy, cg, qz, iV, iW, iX, dF, dG, dH, dI, iY, iZ, qA int32
	var ch, qB, qC, qD, qE, qF, i0, qG, qH, qI, i1, qJ, i2, dJ, qK, i3 int32
	var dK, qL, i4, i5, i6, i7, i8, i9, ja, ci, jb, jc, jd, Q, h, qM int32
	var ay, qN, qO, qP, je, qQ, jf, qR, jg, jh, ji, aJ, qS, qT, qU, jj int32
	var qV, jk, jl, qW, jm, qX, cj, qY, qZ, q0, q1, q2, jn, jo, jp, bb int32
	var q3, q4, jq, q5, jr, q6, bc, q7, q8, q9, ra, rb, bd, rc, js, ck int32
	var rd, l, re, be, rf, cl, jt, rg, aK, ju, jv, jw, jx, dL, jy, rh int32
	var cm, jz, dM, dN, dO, ri, rj, jA, rk, rl, dP, jB, jC, jD, rm, bf int32
	var aa, jE, jF, rn, jG, ro, rp, rq, rr, jH, rs, V, bg, jI, bh, cn int32
	var jJ, jK, jL, co, jM, jN, rt, dQ, jO, jP, ru, jQ, rv, dR, rw, dS int32
	var rx, dT, cp, jR, jS, ry, jT, bi, jU, rz, jV, rA, jW, n, rB, bj int32
	var rC, cq, jX, rD, aL, jY, jZ, j0, j1, dU, j2, rE, cr, j3, dV, dW int32
	var dX, rF, rG, j4, rH, rI, dY, j5, j6, j7, rJ, bk, j8, j9, ka, kb int32
	var rK, kc, kd, rL, rM, rN, ke, dZ, d0, d1, kf, kg, kh, ki, kj, d2 int32
	var rO, kk, rP, rQ, aM, d3, bl, ab, kl, km, rR, kn, rS, d4, d5, d6 int32
	var rT, ak, rU, aN, d7, bm, ac, ko, kp, rV, kq, rW, d8, d9, ea, rX int32
	var al, rY, aO, eb, bn, ad, kr, ks, rZ, kt, r0, ec, ed, ee, r1, am int32
	var ku, ef, eg, kv, r2, kw, kx, r3, aP, eh, bo, ae, ky, kz, r4, kA int32
	var r5, ei, ej, ek, r6, an, r7, aQ, el, bp, af, kB, kC, r8, kD, r9 int32
	var em, en, eo, sa, ao, sb, aR, ep, bq, ag, kE, kF, sc, kG, sd, eq int32
	var er, es, se, ap, sf, aS, et, br, ah, kH, kI, sg, kJ, sh, eu, ev int32
	var ew, si, aq, kK, kL, sj, ex, kM, kN, sk, kO, sl, ey, sm, ez, sn int32
	var eA, so, ar, sp, sq, sr, kP, ss, st, su, eB, sv, sw, kQ, sx, sy int32
	var sz, eC, E, cs, sA, kR, bs, bt, az, eD, kS, sB, sC, sD, sE, ct int32
	var sF, kT, kU, kV, eE, eF, eG, eH, kW, kX, sG, cu, sH, sI, sJ, sK int32
	var sL, kY, sM, sN, sO, kZ, sP, k0, eI, sQ, k1, eJ, sR, k2, k3, k4 int32
	var k5, k6, k7, k8, cv, k9, la, lb, F, cw, sS, lc, bu, bv, aA, eK int32
	var ld, sT, sU, sV, sW, cx, sX, le, lf, lg, eL, eM, eN, eO, lh, li int32
	var sY, cy, sZ, s0, s1, s2, s3, lj, s4, s5, s6, lk, s7, ll, eP, s8 int32
	var lm, eQ, s9, ln, lo, lp, lq, lr, ls, lt, cz, lu, lv, lw, R, i int32
	var ta, aB, tb, tc, td, lx, te, ly, tf, lz, lA, lB, aT, tg, th, ti int32
	var lC, tj, lD, lE, tk, lF, tl, cA, tm, tn, to, tp, tq, lG, lH, lI int32
	var bw, tr, ts, lJ, tt, lK, tu, bx, tv, tw, tx, ty, tz, by, tA, lL int32
	var cB, tB, o, tC, bz, tD, cC, lM, tE, aU, lN, lO, lP, lQ, eR, lR int32
	var tF, cD, lS, eS, eT, eU, tG, tH, lT, tI, tJ, eV, lU, lV, lW, tK int32
	var bA, lX, as, lY, lZ, l2, tL, eW, bB, cE, l3, l4, l5, tM, cF, eX int32
	var tN, l6, l7, l8, tO, l9, tP, ma, mb, mc, tQ, tR, tS, md, tT, eY int32
	var me, tU, mf, tV, W, bC, mg, bD, eZ, mh, mi, tW, tX, cG, mj, mk int32
	var tY, ml, cH, mm, tZ, mn, t0, p, t1, bE, t2, cI, mo, t3, aV, mp int32
	var mq, mr, ms, e0, mt, t4, cJ, mu, e1, e2, e3, t5, t6, mv, t7, t8 int32
	var e4, mw, mx, my, t9, bF, mz, mA, mB, ua, ub, bG, uc, mC, ud, cK int32
	var ue, cL, ai, uf, q, ug, bH, uh, cM, mD, ui, aW, mE, mF, mG, mH int32
	var e5, mI, uj, cN, mJ, e6, e7, e8, uk, ul, mK, um, un, e9, mL, mM int32
	var mN, uo, aX, mO, fa, cO, mP, up, uq, mQ, r, ur, bI, us, cP, mR int32
	var ut, aY, mS, mT, mU, mV, fb, mW, uu, cQ, mX, fc, fd, fe, uv, uw int32
	var mY, ux, uy, ff, mZ, m0, m1, uz, bJ, uA, uB, m2, m3, uC, uD, m4 int32
	var uE, uF, bK, uG, m5, uH, cR, uI, s, uJ, bL, uK, cS, m6, uL, aZ int32
	var m7, m8, m9, na, fg, nb, uM, cT, nc, fh, fi, fj, uN, uO, nd, uP int32
	var uQ, fk, ne, nf, ng, uR, bM, uS, nh, fl, a0, cU, ni, nj, cV, nk int32
	var nl, uT, fm, nm, nn, uU, no, uV, fn, uW, fo, uX, fp, np, t, uY int32
	var bN, uZ, cW, nq, u0, a1, nr, ns, nt, nu, fq, nv, u1, cX, nw, fr int32
	var fs, ft, u2, u3, nx, u4, u5, fu, ny, nz, nA, u6, bO, u7, u8, u9 int32
	var va, nB, vb, fv, nC, bP, vc, vd, ve, vf, vg, vh, fw, cY, fx, fy int32
	var vi, vj, nD, vk, nE, cZ, vl, nF, nG, vm, nH, vn, c0, a2, fz, nI int32
	var fA, nJ, bQ, vo, nK, vp, nL, nM, fB, vq, nN, nO, vr, nP, nQ, vs int32
	var nR, bR, vt, nS, c1, vu, nT, vv, nU, nV, vw, c2, a3, fC, nW, fD int32
	var nX, bS, vx, nY, vy, nZ, n0, fE, vz, n1, n2, vA, n3, n4, vB, n5 int32
	var vC, vD, X, n6, vE, vF, Y, n7, e int32
	var j, vG, G, bT, vH, n8, n9, oa, vI, vJ, ob, vK, oc, fF, vL, vM int64
	var vN, vO, vP, vQ, od, oe, fG, of, og, c3, oh, fH, vR, vS, vT, vU int64
	var vV, vW, vX, vY, vZ, v0, v1, oi, v2, v3, v4, v5, oj, ok, v6, v7 int64
	var ol, v8, om, fI, v9, wa, wb, wc, on, fJ, fK, wd, we, oo, wf, op int64
	var c4, wg, oq, or, c5, os, wh, ot, aC, ou, ov, c6, ow, ox, oy, oz int64
	var c7, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, oQ, oR, oS, oT, fL, oU, oV, c8, oW, fM, wi, fN, fO, oX, wj int64
	var wk, oY, wl, oZ, c9, wm, o0, o1, da, o2, wn, o3, aD, o4, o5, db int64
	var o6, o7, o8, o9, dc, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int64
	var pl, pm, pn, po, pp, pq, pr, ps, fP, pt, pu, dd, pv, wo, wp, pw int64
	var fQ, px, py, de, pz, wq, pA, pB, pC int64
	_, _, _, _, _, _ = q8, q9, rb, tw, tx, tz
	at = 0
	pD = m.G0
	b = pD - 176
	m.G0 = b
	H = l0
	L = l1
	u = at
	I = at
	bU = at
	j = 0
	N = at
	J = at
	a4 = at
	v = at
M:
	fR = 14
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	fS = f & 7
	switch fS {
	default:
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		d = H
		di = fR
		aE = u
		O = I
		a5 = bU
		bT = j
		goto N
	case 4:
		goto aZ
	}
	pE = *(*int32)(unsafe.Add(a, uint32(f)))
	switch pE {
	default:
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	case 4:
		goto a3
	case 5:
		goto a4
	case 6:
		goto a5
	case 7:
		goto a6
	case 8:
		goto a7
	case 9:
		goto a8
	case 10:
		goto a9
	case 11:
		goto ba
	case 12:
		goto bb
	case 13:
		goto bc
	}
	pF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = H
	x = 0
	y = pF
	z = pG
	G = j
c:
	d = w
	di = x
	aE = y
	O = z
	a5 = bU
	bT = G
N:
	A = 0
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	fT = g & 7
	switch fT {
	default:
	case 1:
		goto bd
	case 2:
		goto be
	case 3:
		c = L
		aG = fR
		bW = 1
		bX = A
		bY = A
		bZ = A
		b0 = A
		b1 = A
		b2 = A
		b3 = A
		b4 = A
		b5 = A
		b6 = A
		b7 = A
		b8 = A
		b9 = A
		ca = A
		av = N
		U = J
		aH = a4
		aI = v
		goto y
	case 4:
		goto bf
	}
	pN = *(*int32)(unsafe.Add(a, uint32(g)))
	switch pN {
	default:
	case 1:
		goto bg
	case 2:
		goto bh
	case 3:
		goto bi
	case 4:
		goto bj
	case 5:
		goto bk
	case 6:
		goto bl
	case 7:
		goto bm
	case 8:
		goto bn
	case 9:
		goto bo
	case 10:
		goto bp
	case 11:
		goto bq
	case 12:
		goto br
	case 13:
		goto bs
	}
	pO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ip = pO
	iq = pP
bt:
	k = 0
	c = L
	aG = k
	bW = k
	bX = k
	bY = k
	bZ = k
	b0 = k
	b1 = k
	b2 = k
	b3 = k
	b4 = k
	b5 = k
	b6 = k
	b7 = k
	b8 = k
	b9 = k
	ca = k
	av = ip
	U = iq
	aH = a4
	aI = v
y:
	switch di {
	default:
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
		goto bw
	case 4:
		goto bx
	case 5:
		goto by
	case 6:
		goto bz
	case 7:
		goto bA
	case 8:
		goto bB
	case 9:
		goto bC
	case 10:
		goto bD
	case 11:
		goto bE
	case 12:
		goto bF
	case 13:
		goto bG
	case 14:
		goto bH
	case 15:
		e = bX
		goto a
	case 16:
		goto bI
	}
	switch aG {
	case 0:
		goto bJ
	default:
	case 16:
		e = 0
		goto a
	}
b:
	bP = 0
	if aG&30 == 14 {
		e = bP
		goto a
	}
	switch fS {
	default:
	case 1, 2:
		e = bP
		goto a
	case 3, 4:
		goto bK
	}
	vc = *(*int32)(unsafe.Add(a, uint32(f)))
	if int32(1)<<(uint(vc)%32)&1015 != 0 {
		e = bP
		goto a
	}
bK:
	switch fT {
	default:
	case 1, 2:
		e = bP
		goto a
	case 3, 4:
		goto bL
	}
	vd = *(*int32)(unsafe.Add(a, uint32(g)))
	if int32(1)<<(uint(vd)%32)&1015 != 0 {
		e = bP
		goto a
	}
bL:
	Fn248(m, b+112, H)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ve == 1 {
		goto bM
	}
	vf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = vf
	wq = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = wq
	Fn248(m, b+112, L)
	a = m.M
	vg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if vg == 1 {
		goto bN
	}
	vh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vh
	pA = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pA
	fw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cY != 0 {
		goto bO
	}
	fx = fw
bP:
	fy = base.I32_wrap_i64(pA)
	if fy != 0 {
		goto bQ
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vj = Fn270(m, fx, vi)
	a = m.M
	bR = vj
O:
	if cY == 0 {
		e = bR
		goto a
	}
	vt = *(*int32)(unsafe.Add(a, uint32(cY)))
	nS = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nS
	if nS != 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if c1 == -1 {
		goto z
	}
	vu = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nT = vu + -1
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = nT
	if nT != 0 {
		goto z
	}
	Fn1867(m, c1)
	a = m.M
z:
	vv = *(*int32)(unsafe.Add(a, uint32(fw)))
	nU = vv + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = nU
	if nU != 0 {
		e = bR
		goto a
	}
	nV = 16
	vw = m.G0
	c2 = vw - nV
	m.G0 = c2
	a3 = *(*int32)(unsafe.Add(a, uint32(b+nV|4)))
	fC = *(*int32)(unsafe.Add(a, uint32(a3)+392))
	if fC == 0 {
		goto P
	}
	nW = fC
bR:
	fD = base.I32_ctz(nW)
	nX = a3 + 8 + fD*12
	bS = nX + 4
	vx = *(*int32)(unsafe.Add(a, uint32(nX)))
	switch vx {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bS)))
	vy = *(*int32)(unsafe.Add(a, uint32(nY)))
	nZ = vy + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = nZ
	if nZ != 0 {
		goto k
	}
	Fn251(m, bS)
	a = m.M
k:
	if fD == 31 {
		goto P
	}
	n4 = int32(-2) << (uint(fD) % 32) & fC
	if n4 != 0 {
		nW = n4
		goto bR
	}
P:
	if a3 == -1 {
		goto Q
	}
	vB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	n5 = vB + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = n5
	if n5 != 0 {
		goto Q
	}
	Fn1867(m, a3)
	a = m.M
Q:
	m.G0 = c2 + 16
	e = bR
a:
	m.G0 = b + 176
	return e & 1
R:
	vb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if fv == 0 {
		goto S
	}
	nC = fv << 2 & -8
	if nC+fv == -17 {
		goto S
	}
	Fn1867(m, vb-nC+-8)
	a = m.M
S:
	e = nB
	goto a
r:
	nB = 0
	goto R
T:
	uE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uE != 0 {
		uF = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, uF)
		a = m.M
	}
	bK = b + 48
	uG = *(*int32)(unsafe.Add(a, uint32(c)))
	m5 = uG + 8
	uH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = Fn1864(m, 56)
	a = m.M
	if cR != 0 {
		goto bU
	}
	Fn27(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if b5 == 0 {
		goto b
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	tt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lJ == tt {
		goto bV
	}
	e = 0
	goto a
bA:
	if b4 == 0 {
		goto b
	}
	sq = *(*int32)(unsafe.Add(a, uint32(d)))
	switch sq {
	default:
	case 1:
		goto bW
	case 2:
		goto bX
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eB = sr
U:
	sv = *(*int32)(unsafe.Add(a, uint32(c)))
	switch sv {
	default:
	case 1:
		goto bY
	case 2:
		goto bZ
	}
	sw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = sw
V:
	if eB == eC {
		goto b0
	}
	e = 0
	goto a
bB:
	if b3 == 0 {
		goto b
	}
	so = m.G0
	ar = so - 32
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 45
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1097986
	sp = 1
	*(*uint16)(unsafe.Add(a, uint32(ar)+28)) = uint16(sp)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 1098008
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = ar + 12
	Fn1631(m, ar+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	w = df
	x = dg
	y = u
	z = dh
	G = j
	goto c
bc:
	df = f + 4
	dg = 13
	dh = f + 8
	goto A
bb:
	w = f + 4
	x = 12
	y = u
	z = I
	G = j
	goto c
ba:
	pL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	df = pM
	dg = 11
	dh = pL
	goto A
a9:
	vG = *(*int64)(unsafe.Add(a, uint32(f)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = H
	x = 10
	y = pJ
	z = pK
	G = vG
	goto c
a8:
	df = f + 8
	dg = 9
	dh = f + 4
	goto A
a7:
	pH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	pI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = pI
	x = 8
	y = f + 4
	z = pH
	G = j
	goto c
a6:
	w = f + 8
	x = 7
	y = u
	z = I
	G = j
	goto c
a5:
	w = f + 4
	x = 6
	y = u
	z = I
	G = j
	goto c
a4:
	w = f + 4
	x = 5
	y = u
	z = I
	G = j
	goto c
a3:
	w = f + 8
	x = 4
	y = u
	z = I
	G = j
	goto c
a2:
	w = f + 4
	x = 3
	y = u
	z = I
	G = j
	goto c
a1:
	w = f + 4
	x = 2
	y = u
	z = I
	G = j
	goto c
a0:
	w = f + 4
	x = 16
	y = u
	z = I
	G = j
	goto c
aZ:
	w = H
	x = 15
	y = u
	z = I
	G = j
	goto c
aY:
	d = H
	di = 1
	aE = u
	O = I
	a5 = base.B2i32(7 < uint32(f))
	bT = j
	goto N
aX:
	w = H
	x = 0
	y = f >> 31
	z = f >> 3
	G = j
	goto c
W:
	c = h5
	aG = h6
	bW = h7
	bX = h8
	bY = h9
	bZ = ia
	b0 = ib
	b1 = ic
	b2 = id
	b3 = ie
	b4 = ig
	b5 = ih
	b6 = ii
	b7 = ij
	b8 = ik
	b9 = il
	ca = 0
	av = im
	U = in
	aH = a4
	aI = io
	goto y
X:
	h5 = hN
	h6 = hO
	h7 = hP
	h8 = hQ
	h9 = hR
	ia = hS
	ib = hT
	ic = hU
	id = hV
	ie = hW
	ig = hX
	ih = hY
	ii = hZ
	ij = h0
	ik = h1
	il = 0
	im = h2
	in = h3
	io = h4
	goto W
Y:
	hN = hw
	hO = hx
	hP = hy
	hQ = hz
	hR = hA
	hS = hB
	hT = hC
	hU = hD
	hV = hE
	hW = hF
	hX = hG
	hY = hH
	hZ = hI
	h0 = hJ
	h1 = 0
	h2 = hK
	h3 = hL
	h4 = hM
	goto X
Z:
	hw = hg
	hx = hh
	hy = hi
	hz = hj
	hA = hk
	hB = hl
	hC = hm
	hD = hn
	hE = ho
	hF = hp
	hG = hq
	hH = hr
	hI = hs
	hJ = 0
	hK = ht
	hL = hu
	hM = hv
	goto Y
aa:
	hg = g1
	hh = g2
	hi = g3
	hj = g4
	hk = g5
	hl = g6
	hm = g7
	hn = g8
	ho = g9
	hp = ha
	hq = hb
	hr = hc
	hs = 0
	ht = hd
	hu = he
	hv = hf
	goto Z
ab:
	g1 = gN
	g2 = gO
	g3 = gP
	g4 = gQ
	g5 = gR
	g6 = gS
	g7 = gT
	g8 = gU
	g9 = gV
	ha = gW
	hb = gX
	hc = 0
	hd = gY
	he = gZ
	hf = g0
	goto aa
ac:
	gN = gA
	gO = gB
	gP = gC
	gQ = gD
	gR = gE
	gS = gF
	gT = gG
	gU = gH
	gV = gI
	gW = gJ
	gX = 0
	gY = gK
	gZ = gL
	g0 = gM
	goto ab
ad:
	gA = gn
	gB = gp
	gC = gq
	gD = gr
	gE = gs
	gF = gt
	gG = gu
	gH = gv
	gI = gw
	gJ = 0
	gK = gx
	gL = gy
	gM = gz
	goto ac
ae:
	gn = gc
	gp = gd
	gq = ge
	gr = gf
	gs = gg
	gt = gh
	gu = gi
	gv = gj
	gw = 0
	gx = gk
	gy = gl
	gz = gm
	goto ad
af:
	gc = f4
	gd = f5
	ge = f6
	gf = f7
	gg = f8
	gh = f9
	gi = ga
	gj = 0
	gk = N
	gl = gb
	gm = v
	goto ae
ag:
	f4 = fX
	f5 = fY
	f6 = fZ
	f7 = f0
	f8 = f1
	f9 = f2
	ga = 0
	gb = f3
	goto af
B:
	fX = dl
	fY = dm
	fZ = dn
	f0 = do
	f1 = dp
	f2 = 0
	f3 = dq
	goto ag
bs:
	fW = 0
	dl = g + 4
	dm = 13
	dn = fW
	do = fW
	dp = 1
	dq = g + 8
	goto B
br:
	dk = 0
	fX = g + 4
	fY = 12
	fZ = dk
	f0 = dk
	f1 = dk
	f2 = 1
	f3 = J
	goto ag
bq:
	pU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bV = 0
	f4 = pV
	f5 = 11
	f6 = bV
	f7 = bV
	f8 = bV
	f9 = bV
	ga = 1
	gb = pU
	goto af
bp:
	vH = *(*int64)(unsafe.Add(a, uint32(g)+16))
	pS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	pT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = 0
	gc = L
	gd = 10
	ge = a6
	gf = a6
	gg = a6
	gh = a6
	gi = a6
	gj = 1
	gk = pS
	gl = pT
	gm = base.B2i32(bT == vH)
	goto ae
bo:
	aF = 0
	gn = g + 8
	gp = 9
	gq = aF
	gr = aF
	gs = aF
	gt = aF
	gu = aF
	gv = aF
	gw = 1
	gx = N
	gy = g + 4
	gz = v
	goto ad
bn:
	pQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	pR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = 0
	gA = pR
	gB = 8
	gC = au
	gD = au
	gE = au
	gF = au
	gG = au
	gH = au
	gI = au
	gJ = 1
	gK = g + 4
	gL = pQ
	gM = v
	goto ac
bm:
	aj = 0
	gN = g + 8
	gO = 7
	gP = aj
	gQ = aj
	gR = aj
	gS = aj
	gT = aj
	gU = aj
	gV = aj
	gW = aj
	gX = 1
	gY = N
	gZ = J
	g0 = v
	goto ab
bl:
	Z = 0
	g1 = g + 4
	g2 = 6
	g3 = Z
	g4 = Z
	g5 = Z
	g6 = Z
	g7 = Z
	g8 = Z
	g9 = Z
	ha = Z
	hb = Z
	hc = 1
	hd = N
	he = J
	hf = v
	goto aa
bk:
	T = 0
	hg = g + 4
	hh = 5
	hi = T
	hj = T
	hk = T
	hl = T
	hm = T
	hn = T
	ho = T
	hp = T
	hq = T
	hr = T
	hs = 1
	ht = N
	hu = J
	hv = v
	goto Z
bj:
	S = 0
	hw = g + 8
	hx = 4
	hy = S
	hz = S
	hA = S
	hB = S
	hC = S
	hD = S
	hE = S
	hF = S
	hG = S
	hH = S
	hI = S
	hJ = 1
	hK = N
	hL = J
	hM = v
	goto Y
bi:
	P = 0
	hN = g + 4
	hO = 3
	hP = P
	hQ = P
	hR = P
	hS = P
	hT = P
	hU = P
	hV = P
	hW = P
	hX = P
	hY = P
	hZ = P
	h0 = P
	h1 = 1
	h2 = N
	h3 = J
	h4 = v
	goto X
bh:
	K = 0
	h5 = g + 4
	h6 = 2
	h7 = K
	h8 = K
	h9 = K
	ia = K
	ib = K
	ic = K
	id = K
	ie = K
	ig = K
	ih = K
	ii = K
	ij = K
	ik = K
	il = 1
	im = N
	in = J
	io = v
	goto W
bg:
	dj = 0
	dl = g + 4
	dm = 16
	dn = dj
	do = dj
	dp = dj
	dq = J
	goto B
bf:
	fV = 0
	dl = L
	dm = 15
	dn = fV
	do = 1
	dp = fV
	dq = J
	goto B
be:
	fU = 1
	B = 0
	c = L
	aG = fU
	bW = B
	bX = B
	bY = B
	bZ = B
	b0 = B
	b1 = B
	b2 = B
	b3 = B
	b4 = B
	b5 = B
	b6 = B
	b7 = B
	b8 = B
	b9 = B
	ca = fU
	av = N
	U = J
	aH = base.B2i32(a5&255 == base.B2i32(7 < uint32(g)))
	aI = v
	goto y
bd:
	ip = g >> 31
	iq = g >> 3
	goto bt
bC:
	if b2 == 0 {
		goto b
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kL = kK & 3
	switch kL + -1 {
	default:
	case 1, 2:
		goto b1
	}
	ex = int32(uint32(kK) >> 2)
b2:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kN = kM & 3
	switch kN + -1 {
	default:
	case 1, 2:
		goto b3
	}
	kO = int32(uint32(kM) >> 2)
b4:
	if ex == kO {
		goto b5
	}
	eA = 0
ah:
	if eA != 0 {
		goto b6
	}
	e = 0
	goto a
bD:
	if b1 == 0 {
		goto b
	}
	oi = 32
	if aI&base.B2i32(base.I64_extend_i32_u(aE)<<(uint(oi)%64)|base.I64_extend_i32_u(O) == base.I64_extend_i32_u(av)<<(uint(oi)%64)|base.I64_extend_i32_u(U)) == 0 {
		goto b7
	}
	e = 1
	goto a
bE:
	if b0 == 0 {
		goto b
	}
	if O != U {
		goto ai
	}
	ku = 1
	if O == 0 {
		e = ku
		goto a
	}
	ef = d
	eg = c
	kv = O
b8:
	r2 = Fn269(m, ef, eg)
	a = m.M
	if r2 == 0 {
		goto ai
	}
	kw = 4
	kx = kv + -1
	if kx == 0 {
		e = ku
		goto a
	}
	ef = ef + kw
	eg = eg + kw
	kv = kx
	goto b8
bG:
	if bY == 0 {
		goto b
	}
	rO = Fn269(m, d, c)
	a = m.M
	if rO == 0 {
		goto aj
	}
	kk = 1
	rP = Fn269(m, O, U)
	a = m.M
	if rP != 0 {
		e = kk
		goto a
	}
	rQ = m.G0
	aM = rQ - 16
	m.G0 = aM
	d3 = d
b9:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d3
	bl = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d3)))
	kl = ab & 7
	if kl == bl {
		goto ca
	}
	switch kl + -1 {
	default:
	case 2, 3:
		ak = bl
		goto d
	}
cb:
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aM+4)
	Fn92(m, 1048922, aM+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if kb == rK {
		goto cd
	}
	e = 0
	goto a
by:
	if b6 == 0 {
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jq == q5 {
		goto ce
	}
	e = 0
	goto a
bx:
	if b7 == 0 {
		goto b
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch p2 {
	default:
	case 1:
		goto cf
	case 2:
		goto cg
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dv = p3
ak:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch p7 {
	default:
	case 1:
		goto ch
	case 2:
		goto ci
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = p8
al:
	if dv == dw {
		goto cj
	}
	e = 0
	goto a
bw:
	if b8 == 0 {
		goto b
	}
	p1 = Fn270(m, d, c)
	a = m.M
	e = p1
	goto a
bv:
	if b9 == 0 {
		goto b
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	is = ir & 3
	switch is + -1 {
	default:
	case 1, 2:
		goto ck
	}
	dr = int32(uint32(ir) >> 2)
cl:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	iu = it & 3
	switch iu + -1 {
	default:
	case 1, 2:
		goto cm
	}
	iv = int32(uint32(it) >> 2)
cn:
	if dr == iv {
		goto co
	}
	du = 0
am:
	e = du
	goto a
bH:
	e = bW
	goto a
bJ:
	n8 = 32
	e = base.B2i32(base.I64_extend_i32_u(aE)<<(uint(n8)%64)|base.I64_extend_i32_u(O) == base.I64_extend_i32_u(av)<<(uint(n8)%64)|base.I64_extend_i32_u(U))
	goto a
bu:
	if ca != 0 {
		e = aH
		goto a
	}
	goto b
bI:
	switch aG {
	case 0:
		e = 0
		goto a
	default:
		goto b
	case 16:
		goto cc
	}
bF:
	if bZ != 0 {
		H = d
		L = c
		u = aE
		I = O
		bU = a5
		j = bT
		N = av
		J = U
		a4 = aH
		v = aI
		goto M
	}
	goto b
ck:
	pW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dr = pW
	goto cl
cm:
	pX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iv = pX
	goto cn
co:
	switch is + -1 {
	default:
	case 1, 2:
		goto cp
	}
	ds = d + 1
cq:
	switch iu + -1 {
	default:
	case 1, 2:
		goto cr
	}
	dt = c + 1
cs:
	if ds != dt {
		goto ct
	}
	du = 1
	goto am
cp:
	pY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = pY
	goto cq
cr:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = pZ
	goto cs
ct:
	p0 = Fn1848(m, ds, dt, dr)
	a = m.M
	du = base.B2i32(p0 == 0)
	goto am
cg:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dv = p6
	goto ak
cf:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(iw)+268))
	p5 = *(*int32)(unsafe.Add(a, uint32(iw)+264))
	dv = p4 - p5
	goto ak
ci:
	qb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dw = qb
	goto al
ch:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(ix)+268))
	qa = *(*int32)(unsafe.Add(a, uint32(ix)+264))
	dw = p9 - qa
	goto al
cj:
	C = b + 48
	cb = 0
	qc = *(*int32)(unsafe.Add(a, uint32(d)))
	switch qc {
	default:
	case 1:
		goto cu
	case 2:
		goto cv
	}
	qg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iB = d
	iC = d + 12
	dy = qg
cw:
	iL = iB
	iM = cb
	iN = iC
	iO = 0
	iP = dy
	ce = dy
	iQ = cb
	iR = cb
	iS = cb
cx:
	n9 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+44)) = n9
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = iM
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = iR
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = iS
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = iL
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = iQ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = iP
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = iN
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	*(*int64)(unsafe.Add(a, uint32(C)+52)) = n9
	*(*int32)(unsafe.Add(a, uint32(C)+60)) = ce
	D = b + 112
	cf = 0
	qu = *(*int32)(unsafe.Add(a, uint32(c)))
	switch qu {
	default:
	case 1:
		goto cy
	case 2:
		goto cz
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iW = c
	iX = c + 12
	dF = qy
cA:
	i6 = iW
	i7 = cf
	i8 = iX
	i9 = 0
	ja = dF
	ci = dF
	jb = cf
	jc = cf
	jd = cf
cB:
	oa = 0
	*(*int64)(unsafe.Add(a, uint32(D)+44)) = oa
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = i7
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = jc
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = jd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ci
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i6
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = jb
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ja
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = i8
	*(*int32)(unsafe.Add(a, uint32(D))) = i9
	*(*int64)(unsafe.Add(a, uint32(D)+52)) = oa
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = ci
	Q = b + 48
	h = b + 112
	qM = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	ay = qM
cC:
	qN = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	if uint32(qN) <= uint32(ay) {
		goto an
	}
	qO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if qO != 0 {
		goto cD
	}
	qP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(ay) < uint32(qP) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = ay + 1
an:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+56))
	qY = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(qY) <= uint32(cj) {
		jp = 0
		goto cF
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if qZ == 0 {
		goto cG
	}
	q0 = Fn411(m, h, cj)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	jn = base.B2i32(q0 != 0)
	jo = q1
cH:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = jo + 1
	jp = jn
cF:
	bb = 0 - jp
s:
	q3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if q3 == 0 {
		goto cI
	}
	Fn243(m, h)
	a = m.M
cI:
	q4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q4 == 0 {
		goto cJ
	}
	Fn243(m, Q)
	a = m.M
cJ:
	e = base.B2i32(bb&255 == 0)
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	qj = *(*int32)(unsafe.Add(a, uint32(a7)+264))
	qk = *(*int32)(unsafe.Add(a, uint32(a7)+268))
	ql = *(*int32)(unsafe.Add(a, uint32(a8)+264))
	qm = *(*int32)(unsafe.Add(a, uint32(a8)+268))
	qn = *(*int32)(unsafe.Add(a, uint32(a8)))
	iF = qn + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iF
	if iF == 0 {
		goto m
	}
	qo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	qp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	qq = *(*int32)(unsafe.Add(a, uint32(a7)))
	iG = qq + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iG
	if iG == 0 {
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(aw)))
	iH = qr + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iH
	if iH == 0 {
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	qs = *(*int32)(unsafe.Add(a, uint32(dC)))
	iI = qs + 1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iI
	if iI == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qt = *(*int32)(unsafe.Add(a, uint32(dD)))
	iJ = qt + 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = iJ
	if iJ == 0 {
		goto m
	}
	iK = qk - qj + (qm - ql)
	iL = dD
	iM = cd + iK
	iN = a7
	iO = a8
	iP = aw
	ce = qp
	iQ = dC
	iR = iK
	iS = qo
	goto cx
cK:
	dz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+264))
	dB = 2
	iD = *(*int32)(unsafe.Add(a, uint32(dz)+268))
	if iD == dA {
		goto cL
	}
	iE = dz + dA<<(uint(dB)%32) + iD<<(uint(dB)%32) + (dA^-1)<<(uint(dB)%32) + 8
cM:
	qi = *(*int32)(unsafe.Add(a, uint32(iE)))
	cd = qi
	goto t
cu:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(cc)+268))
	iA = *(*int32)(unsafe.Add(a, uint32(cc)+264))
	iB = cc
	iC = cc + iA<<2 + 8
	dy = qh - iA
	goto cw
cv:
	iy = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	switch dx - base.B2i32(dx != iy) {
	default:
	case 1:
		goto cN
	case 2:
		cd = iy
		goto t
	}
	if dx&1 != 0 {
		goto cK
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	cd = qf
	goto t
cN:
	iz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	qd = *(*int32)(unsafe.Add(a, uint32(iz)+268))
	qe = *(*int32)(unsafe.Add(a, uint32(iz)+264))
	cd = qd - qe
	goto t
cL:
	iE = 1092152
	goto cM
n:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	qB = *(*int32)(unsafe.Add(a, uint32(a9)+264))
	qC = *(*int32)(unsafe.Add(a, uint32(a9)+268))
	qD = *(*int32)(unsafe.Add(a, uint32(ba)+264))
	qE = *(*int32)(unsafe.Add(a, uint32(ba)+268))
	qF = *(*int32)(unsafe.Add(a, uint32(ba)))
	i0 = qF + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i0
	if i0 == 0 {
		goto n
	}
	qG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qI = *(*int32)(unsafe.Add(a, uint32(a9)))
	i1 = qI + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i1
	if i1 == 0 {
		goto n
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	i2 = qJ + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i2
	if i2 == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	i3 = qK + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i3
	if i3 == 0 {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qL = *(*int32)(unsafe.Add(a, uint32(dK)))
	i4 = qL + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = i4
	if i4 == 0 {
		goto n
	}
	i5 = qC - qB + (qE - qD)
	i6 = dK
	i7 = ch + i5
	i8 = a9
	i9 = ba
	ja = ax
	ci = qH
	jb = dJ
	jc = i5
	jd = qG
	goto cB
cO:
	dG = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+264))
	dI = 2
	iY = *(*int32)(unsafe.Add(a, uint32(dG)+268))
	if iY == dH {
		goto cP
	}
	iZ = dG + dH<<(uint(dI)%32) + iY<<(uint(dI)%32) + (dH^-1)<<(uint(dI)%32) + 8
cQ:
	qA = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ch = qA
	goto u
cy:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(cg)+268))
	iV = *(*int32)(unsafe.Add(a, uint32(cg)+264))
	iW = cg
	iX = cg + iV<<2 + 8
	dF = qz - iV
	goto cA
cz:
	iT = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	switch dE - base.B2i32(dE != iT) {
	default:
	case 1:
		goto cR
	case 2:
		ch = iT
		goto u
	}
	if dE&1 != 0 {
		goto cO
	}
	qx = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ch = qx
	goto u
cR:
	iU = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(iU)+268))
	qw = *(*int32)(unsafe.Add(a, uint32(iU)+264))
	ch = qv - qw
	goto u
cP:
	iZ = 1092152
	goto cQ
cS:
	bb = 254
	goto s
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	qS = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(aJ) < uint32(qS) {
		goto cT
	}
	bb = 1
	goto s
cD:
	jf = Fn411(m, Q, ay)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	jg = qR + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = jg
	if jf == 0 {
		goto an
	}
	jh = jg
	ji = jf
	goto ao
cE:
	je = ay + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = je
	qQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jh = je
	ji = qQ + ay<<2
	goto ao
cT:
	qT = *(*int32)(unsafe.Add(a, uint32(h)))
	if qT != 0 {
		goto cU
	}
	qU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(aJ) < uint32(qU) {
		goto cV
	}
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aJ + jj
	bb = jj
	goto s
ap:
	qX = Fn269(m, ji, jm)
	a = m.M
	if qX != 0 {
		ay = jh
		goto cC
	}
	goto cS
cU:
	jk = Fn411(m, h, aJ)
	a = m.M
	jl = 1
	qW = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = qW + jl
	if jk == 0 {
		bb = jl
		goto s
	}
	jm = jk
	goto ap
cV:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aJ + 1
	qV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jm = qV + aJ<<2
	goto ap
cG:
	q2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jn = base.B2i32(uint32(cj) < uint32(q2))
	jo = cj
	goto cH
ce:
	jr = b + 48
	q6 = m.G0
	bc = q6 - 16
	m.G0 = bc
	q7 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if q7 != 1 {
		goto cW
	}
	q8 = 0
	vI = *(*int64)(unsafe.Add(a, _consts[1]))
	vJ = *(*int64)(unsafe.Add(a, _consts[2]))
	oc = vI
	fF = vJ
cX:
	*(*int64)(unsafe.Add(a, uint32(jr)+8)) = oc
	*(*int64)(unsafe.Add(a, uint32(jr))) = fF
	*(*int64)(unsafe.Add(a, _consts[2])) = fF + 1
	m.G0 = bc + 16
	rb = 0
	vL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = vL
	vM = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = vO
	bd = b + 48
	rc = *(*int32)(unsafe.Add(a, uint32(d)))
	js = rc + 8
	ck = Fn1864(m, 56)
	a = m.M
	if ck != 0 {
		goto cY
	}
	Fn27(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn1685(m, bc)
	a = m.M
	q9 = 0
	ra = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(ra)
	ob = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, _consts[1])) = ob
	vK = *(*int64)(unsafe.Add(a, uint32(bc)))
	oc = ob
	fF = vK
	goto cX
cZ:
	l = b + 48
	re = *(*int32)(unsafe.Add(a, uint32(l)+20))
	be = re
c0:
	if be == 0 {
		goto aq
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if be == rf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = be + 16
	jD = be
c2:
	rm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = rm + -1
	bf = jD
C:
	if bf == 0 {
		goto T
	}
	aa = bf
	jE = O
	jF = 1082680
c3:
	rn = *(*int32)(unsafe.Add(a, uint32(c)))
	jG = Fn265(m, rn, aa)
	a = m.M
	if jG == 0 {
		goto c4
	}
	ro = Fn269(m, aa+12, jG)
	a = m.M
	if ro != 0 {
		goto c5
	}
c4:
	rp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if rp == 0 {
		goto r
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, rq)
	a = m.M
	goto r
cY:
	*(*int32)(unsafe.Add(a, uint32(ck))) = js
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = jq
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(bd))) = 7
	rd = *(*int32)(unsafe.Add(a, uint32(js)+768))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = rd
	goto cZ
aq:
	cl = 0
	jt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jt == cl {
		bf = cl
		goto C
	}
	rg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = jt
	ju = rg
ar:
	jv = aK << 3
	jw = ju + jv
	jx = jw + -4
	dL = *(*int32)(unsafe.Add(a, uint32(jx)))
	if dL == 0 {
		goto c6
	}
	jy = base.I32_ctz(dL)
	*(*int32)(unsafe.Add(a, uint32(jx))) = dL & base.I32_rotl(int32(-2), jy)
	rh = *(*int32)(unsafe.Add(a, uint32(jw+-8)))
	cm = rh + jy*24
	jz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if jz == 2 {
		goto c7
	}
	switch jz {
	default:
	case 1:
		goto c8
	}
	jD = cm + 8
	goto c2
c1:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	goto aq
c7:
	jA = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(jA)+776))
	rl = *(*int32)(unsafe.Add(a, uint32(l)))
	if aK != rl {
		goto c9
	}
	Fn404(m, l)
	a = m.M
c9:
	dP = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dP
	jB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jC = jB + jv
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = rk
	*(*int32)(unsafe.Add(a, uint32(jC))) = jA + 8
	if dP == 0 {
		bf = cl
		goto C
	}
	aK = dP
	ju = jB
	goto ar
c8:
	dN = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dO
	ri = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dO + rj<<4
	be = dO
	goto c0
c6:
	dM = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dM
	if dM == 0 {
		bf = cl
		goto C
	}
	aK = dM
	goto ar
c5:
	vP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	od = Fn304(m, vP, vQ, aa)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if rr != 0 {
		V = jF
		goto da
	}
	jH = 1
	Fn303(m, b, b+112, jH, b+128, jH)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	V = rs
da:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	oe = int64(uint64(od) >> 25)
	jI = 0
	bh = bg & base.I32_wrap_i64(od)
	cn = jE
	jJ = jI
	jK = jI
db:
	fG = *(*int64)(unsafe.Add(a, uint32(V+bh)))
	of = fG ^ oe&127*72340172838076673
	og = (of ^ -1) & (of + -72340172838076673) & -9187201950435737472
	if og == 0 {
		goto dc
	}
	c3 = og
dd:
	jL = 3
	co = *(*int32)(unsafe.Add(a, uint32(V-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(c3)))>>(uint(jL)%32))+bh)&bg<<2+-4)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	jN = jM & jL
	switch jN + -1 {
	default:
	case 1, 2:
		goto de
	}
	dQ = int32(uint32(jM) >> 2)
df:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	jP = jO & 3
	switch jP + -1 {
	default:
	case 1, 2:
		goto dg
	}
	jQ = int32(uint32(jO) >> 2)
dh:
	if dQ == jQ {
		goto di
	}
	dT = 0
as:
	if dT != 0 {
		jW = cn
		goto at
	}
	oh = (c3 + -1) & c3
	if base.B2i32(oh == 0) == 0 {
		c3 = oh
		goto dd
	}
dc:
	fH = fG & -9187201950435737472
	if jJ == 1 {
		cp = cn
		goto dj
	}
	if fH == 0 {
		goto dk
	}
	cp = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(fH)))>>3) + bh) & bg
dj:
	if fH&(fG<<1) != 0 {
		goto dl
	}
	j8 = cp
	j9 = 1
dm:
	ka = jK + 8
	bh = (ka + bh) & bg
	cn = j8
	jJ = j9
	jK = ka
	goto db
dk:
	j8 = cn
	j9 = 0
	goto dm
at:
	n = b + 48
	rB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bj = rB
dn:
	if bj == 0 {
		goto au
	}
	rC = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bj == rC {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bj + 16
	j7 = bj
dp:
	rJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = rJ + -1
	bk = j7
D:
	if bk != 0 {
		aa = bk
		jE = jW
		jF = V
		goto c3
	}
	goto T
de:
	rt = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dQ = rt
	goto df
dg:
	ru = *(*int32)(unsafe.Add(a, uint32(co)+8))
	jQ = ru
	goto dh
di:
	switch jN + -1 {
	default:
	case 1, 2:
		goto dq
	}
	dR = aa + 1
dr:
	switch jP + -1 {
	default:
	case 1, 2:
		goto ds
	}
	dS = co + 1
dt:
	if dR != dS {
		goto du
	}
	dT = 1
	goto as
dq:
	rv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dR = rv
	goto dr
ds:
	rw = *(*int32)(unsafe.Add(a, uint32(co)+4))
	dS = rw
	goto dt
du:
	rx = Fn1848(m, dR, dS, dQ)
	a = m.M
	dT = base.B2i32(rx == 0)
	goto as
dl:
	jR = int32(*(*int8)(unsafe.Add(a, uint32(V+cp))))
	if jR < 0 {
		jT = jR
		bi = cp
		goto dv
	}
	vR = *(*int64)(unsafe.Add(a, uint32(V)))
	jS = int32(uint32(base.I32_wrap_i64(base.I64_ctz(vR&-9187201950435737472))) >> 3)
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(V+jS))))
	jT = ry
	bi = jS
dv:
	jU = base.I32_wrap_i64(oe) & 127
	*(*uint8)(unsafe.Add(a, uint32(V+bi))) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(V+(bi+-8)&bg+8))) = uint8(jU)
	*(*int32)(unsafe.Add(a, uint32(V-bi<<2+-4))) = aa
	rz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = rz + jV
	rA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = rA - jT&jV
	jW = bi
	goto at
au:
	cq = 0
	jX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jX == cq {
		bk = cq
		goto D
	}
	rD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = jX
	jY = rD
av:
	jZ = aL << 3
	j0 = jY + jZ
	j1 = j0 + -4
	dU = *(*int32)(unsafe.Add(a, uint32(j1)))
	if dU == 0 {
		goto dw
	}
	j2 = base.I32_ctz(dU)
	*(*int32)(unsafe.Add(a, uint32(j1))) = dU & base.I32_rotl(int32(-2), j2)
	rE = *(*int32)(unsafe.Add(a, uint32(j0+-8)))
	cr = rE + j2*24
	j3 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if j3 == 2 {
		goto dx
	}
	switch j3 {
	default:
	case 1:
		goto dy
	}
	j7 = cr + 8
	goto dp
do:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 0
	goto au
dx:
	j4 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(j4)+776))
	rI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL != rI {
		goto dz
	}
	Fn404(m, n)
	a = m.M
dz:
	dY = aL + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dY
	j5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j6 = j5 + jZ
	*(*int32)(unsafe.Add(a, uint32(j6)+4)) = rH
	*(*int32)(unsafe.Add(a, uint32(j6))) = j4 + 8
	if dY == 0 {
		bk = cq
		goto D
	}
	aL = dY
	jY = j5
	goto av
dy:
	dW = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dX
	rF = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dX + rG<<4
	bj = dX
	goto dn
dw:
	dV = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dV
	if dV == 0 {
		bk = cq
		goto D
	}
	aL = dV
	goto av
cd:
	kc = 1
	if kb == kc {
		e = kc
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kd != rL {
		e = 0
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ke = kd << 2
	dZ = 0
	if ke == dZ {
		d2 = dZ
		goto aw
	}
	d0 = rM
	d1 = rN
	kf = ke
dA:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if kg != kh {
		goto dB
	}
	ki = 1
	kj = kf + -1
	if kj != 0 {
		d0 = d0 + ki
		d1 = d1 + ki
		kf = kj
		goto dA
	}
	d2 = dZ
aw:
	e = base.B2i32(d2 == 0)
	goto a
dB:
	d2 = kg - kh
	goto aw
aj:
	rU = m.G0
	aN = rU - 16
	m.G0 = aN
	d7 = H
dC:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = d7
	bm = 0
	ac = *(*int32)(unsafe.Add(a, uint32(d7)))
	ko = ac & 7
	if ko == bm {
		goto dD
	}
	switch ko + -1 {
	default:
	case 2, 3:
		al = bm
		goto e
	}
dE:
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aN+4)
	Fn92(m, 1048922, aN+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	if ak != 0 {
		e = kk
		goto a
	}
	goto aj
dG:
	d3 = ab + 8
	goto b9
d:
	m.G0 = aM + 16
	goto dF
dH:
	rT = Fn809(m, ab+4)
	a = m.M
	if rT == 0 {
		goto dG
	}
	ak = bl
	goto d
dI:
	kn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if kn == 0 {
		ak = bl
		goto d
	}
	rS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	d4 = rS
	d5 = kn<<2 + -4
dJ:
	d6 = Fn809(m, d4)
	a = m.M
	if d6 != 0 {
		ak = d6
		goto d
	}
	if d5 != 0 {
		d4 = d4 + 4
		d5 = d5 + -4
		goto dJ
	}
	ak = d6
	goto d
dK:
	vS = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	vT = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	ak = base.B2i32(vT < vS)
	goto d
dL:
	rR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ak = base.B2i32(rR == 0)
	goto d
ca:
	km = *(*int32)(unsafe.Add(a, uint32(ab)))
	if km == 13 {
		goto dH
	}
	switch km {
	default:
		goto cb
	case 3:
		goto dL
	case 10:
		goto dK
	case 11:
		goto dI
	case 12:
		ak = bl
		goto d
	}
dM:
	rY = m.G0
	aO = rY - 16
	m.G0 = aO
	eb = L
dN:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = eb
	bn = 0
	ad = *(*int32)(unsafe.Add(a, uint32(eb)))
	kr = ad & 7
	if kr == bn {
		goto dO
	}
	switch kr + -1 {
	default:
	case 2, 3:
		am = bn
		goto f
	}
dP:
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aO+4)
	Fn92(m, 1048922, aO+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	if al != 0 {
		goto dM
	}
	e = 0
	goto a
dR:
	d7 = ac + 8
	goto dC
e:
	m.G0 = aN + 16
	goto dQ
dS:
	rX = Fn809(m, ac+4)
	a = m.M
	if rX == 0 {
		goto dR
	}
	al = bm
	goto e
dT:
	kq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if kq == 0 {
		al = bm
		goto e
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d8 = rW
	d9 = kq<<2 + -4
dU:
	ea = Fn809(m, d8)
	a = m.M
	if ea != 0 {
		al = ea
		goto e
	}
	if d9 != 0 {
		d8 = d8 + 4
		d9 = d9 + -4
		goto dU
	}
	al = ea
	goto e
dV:
	vU = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	vV = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	al = base.B2i32(vV < vU)
	goto e
dW:
	rV = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	al = base.B2i32(rV == 0)
	goto e
dD:
	kp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if kp == 13 {
		goto dS
	}
	switch kp {
	default:
		goto dE
	case 3:
		goto dW
	case 10:
		goto dV
	case 11:
		goto dT
	case 12:
		al = bm
		goto e
	}
dX:
	e = am
	goto a
dY:
	eb = ad + 8
	goto dN
f:
	m.G0 = aO + 16
	goto dX
dZ:
	r1 = Fn809(m, ad+4)
	a = m.M
	if r1 == 0 {
		goto dY
	}
	am = bn
	goto f
d0:
	kt = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if kt == 0 {
		am = bn
		goto f
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ec = r0
	ed = kt<<2 + -4
d1:
	ee = Fn809(m, ec)
	a = m.M
	if ee != 0 {
		am = ee
		goto f
	}
	if ed != 0 {
		ec = ec + 4
		ed = ed + -4
		goto d1
	}
	am = ee
	goto f
d2:
	vW = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	vX = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	am = base.B2i32(vX < vW)
	goto f
d3:
	rZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	am = base.B2i32(rZ == 0)
	goto f
dO:
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ks == 13 {
		goto dZ
	}
	switch ks {
	default:
		goto dP
	case 3:
		goto d3
	case 10:
		goto d2
	case 11:
		goto d0
	case 12:
		am = bn
		goto f
	}
ai:
	r3 = m.G0
	aP = r3 - 16
	m.G0 = aP
	eh = H
d4:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = eh
	bo = 0
	ae = *(*int32)(unsafe.Add(a, uint32(eh)))
	ky = ae & 7
	if ky == bo {
		goto d5
	}
	switch ky + -1 {
	default:
	case 2, 3:
		an = bo
		goto g
	}
d6:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aP+4)
	Fn92(m, 1048922, aP+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	r7 = m.G0
	aQ = r7 - 16
	m.G0 = aQ
	el = L
d8:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = el
	bp = 0
	af = *(*int32)(unsafe.Add(a, uint32(el)))
	kB = af & 7
	if kB == bp {
		goto d9
	}
	switch kB + -1 {
	default:
	case 2, 3:
		ao = bp
		goto h
	}
ea:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aQ+4)
	Fn92(m, 1048922, aQ+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	if an != 0 {
		goto d7
	}
	e = 0
	goto a
ec:
	eh = ae + 8
	goto d4
g:
	m.G0 = aP + 16
	goto eb
ed:
	r6 = Fn809(m, ae+4)
	a = m.M
	if r6 == 0 {
		goto ec
	}
	an = bo
	goto g
ee:
	kA = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if kA == 0 {
		an = bo
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ei = r5
	ej = kA<<2 + -4
ef:
	ek = Fn809(m, ei)
	a = m.M
	if ek != 0 {
		an = ek
		goto g
	}
	if ej != 0 {
		ei = ei + 4
		ej = ej + -4
		goto ef
	}
	an = ek
	goto g
eg:
	vY = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	vZ = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	an = base.B2i32(vZ < vY)
	goto g
eh:
	r4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	an = base.B2i32(r4 == 0)
	goto g
d5:
	kz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if kz == 13 {
		goto ed
	}
	switch kz {
	default:
		goto d6
	case 3:
		goto eh
	case 10:
		goto eg
	case 11:
		goto ee
	case 12:
		an = bo
		goto g
	}
ei:
	e = ao
	goto a
ej:
	el = af + 8
	goto d8
h:
	m.G0 = aQ + 16
	goto ei
ek:
	sa = Fn809(m, af+4)
	a = m.M
	if sa == 0 {
		goto ej
	}
	ao = bp
	goto h
el:
	kD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if kD == 0 {
		ao = bp
		goto h
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	em = r9
	en = kD<<2 + -4
em:
	eo = Fn809(m, em)
	a = m.M
	if eo != 0 {
		ao = eo
		goto h
	}
	if en != 0 {
		em = em + 4
		en = en + -4
		goto em
	}
	ao = eo
	goto h
en:
	v0 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	v1 = *(*int64)(unsafe.Add(a, uint32(af)+16))
	ao = base.B2i32(v1 < v0)
	goto h
eo:
	r8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ao = base.B2i32(r8 == 0)
	goto h
d9:
	kC = *(*int32)(unsafe.Add(a, uint32(af)))
	if kC == 13 {
		goto ek
	}
	switch kC {
	default:
		goto ea
	case 3:
		goto eo
	case 10:
		goto en
	case 11:
		goto el
	case 12:
		ao = bp
		goto h
	}
b7:
	sb = m.G0
	aR = sb - 16
	m.G0 = aR
	ep = H
ep:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ep
	bq = 0
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	kE = ag & 7
	if kE == bq {
		goto eq
	}
	switch kE + -1 {
	default:
	case 2, 3:
		ap = bq
		goto i
	}
er:
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aR+4)
	Fn92(m, 1048922, aR+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	sf = m.G0
	aS = sf - 16
	m.G0 = aS
	et = L
et:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = et
	br = 0
	ah = *(*int32)(unsafe.Add(a, uint32(et)))
	kH = ah & 7
	if kH == br {
		goto eu
	}
	switch kH + -1 {
	default:
	case 2, 3:
		aq = br
		goto j
	}
ev:
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(int32(60))<<32 | base.I64_extend_i32_u(aS+4)
	Fn92(m, 1048922, aS+8, 1095408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	if ap != 0 {
		goto es
	}
	e = 0
	goto a
ex:
	ep = ag + 8
	goto ep
i:
	m.G0 = aR + 16
	goto ew
ey:
	se = Fn809(m, ag+4)
	a = m.M
	if se == 0 {
		goto ex
	}
	ap = bq
	goto i
ez:
	kG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if kG == 0 {
		ap = bq
		goto i
	}
	sd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eq = sd
	er = kG<<2 + -4
eA:
	es = Fn809(m, eq)
	a = m.M
	if es != 0 {
		ap = es
		goto i
	}
	if er != 0 {
		eq = eq + 4
		er = er + -4
		goto eA
	}
	ap = es
	goto i
eB:
	v2 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	v3 = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	ap = base.B2i32(v3 < v2)
	goto i
eC:
	sc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ap = base.B2i32(sc == 0)
	goto i
eq:
	kF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if kF == 13 {
		goto ey
	}
	switch kF {
	default:
		goto er
	case 3:
		goto eC
	case 10:
		goto eB
	case 11:
		goto ez
	case 12:
		ap = bq
		goto i
	}
eD:
	e = aq
	goto a
eE:
	et = ah + 8
	goto et
j:
	m.G0 = aS + 16
	goto eD
eF:
	si = Fn809(m, ah+4)
	a = m.M
	if si == 0 {
		goto eE
	}
	aq = br
	goto j
eG:
	kJ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if kJ == 0 {
		aq = br
		goto j
	}
	sh = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = sh
	ev = kJ<<2 + -4
eH:
	ew = Fn809(m, eu)
	a = m.M
	if ew != 0 {
		aq = ew
		goto j
	}
	if ev != 0 {
		eu = eu + 4
		ev = ev + -4
		goto eH
	}
	aq = ew
	goto j
eI:
	v4 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	v5 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	aq = base.B2i32(v5 < v4)
	goto j
eJ:
	sg = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aq = base.B2i32(sg == 0)
	goto j
eu:
	kI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if kI == 13 {
		goto eF
	}
	switch kI {
	default:
		goto ev
	case 3:
		goto eJ
	case 10:
		goto eI
	case 11:
		goto eG
	case 12:
		aq = br
		goto j
	}
b6:
	H = O
	L = U
	u = aE
	I = O
	bU = a5
	j = bT
	N = av
	J = U
	a4 = aH
	v = aI
	goto M
b1:
	sj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ex = sj
	goto b2
b3:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kO = sk
	goto b4
b5:
	switch kL + -1 {
	default:
	case 1, 2:
		goto eK
	}
	ey = d + 1
eL:
	switch kN + -1 {
	default:
	case 1, 2:
		goto eM
	}
	ez = c + 1
eN:
	if ey != ez {
		goto eO
	}
	eA = 1
	goto ah
eK:
	sl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ey = sl
	goto eL
eM:
	sm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = sm
	goto eN
eO:
	sn = Fn1848(m, ey, ez, ex)
	a = m.M
	eA = base.B2i32(sn == 0)
	goto ah
bX:
	su = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eB = su
	goto U
bW:
	kP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(kP)+268))
	st = *(*int32)(unsafe.Add(a, uint32(kP)+264))
	eB = ss - st
	goto U
bZ:
	sz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eC = sz
	goto V
bY:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(kQ)+268))
	sy = *(*int32)(unsafe.Add(a, uint32(kQ)+264))
	eC = sx - sy
	goto V
b0:
	E = b + 48
	cs = 0
	sA = *(*int32)(unsafe.Add(a, uint32(d)))
	switch sA {
	default:
	case 1:
		goto eP
	case 2:
		goto eQ
	}
	sE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kU = d
	kV = d + 12
	eE = sE
eR:
	k4 = kU
	k5 = cs
	k6 = kV
	k7 = 0
	k8 = eE
	cv = eE
	k9 = cs
	la = cs
	lb = cs
eS:
	oj = 0
	*(*int64)(unsafe.Add(a, uint32(E)+44)) = oj
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = k5
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = la
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = cv
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = lb
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k9
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k6
	*(*int32)(unsafe.Add(a, uint32(E))) = k7
	*(*int64)(unsafe.Add(a, uint32(E)+52)) = oj
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = cv
	F = b + 112
	cw = 0
	sS = *(*int32)(unsafe.Add(a, uint32(c)))
	switch sS {
	default:
	case 1:
		goto eT
	case 2:
		goto eU
	}
	sW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lf = c
	lg = c + 12
	eL = sW
eV:
	lp = lf
	lq = cw
	lr = lg
	ls = 0
	lt = eL
	cz = eL
	lu = cw
	lv = cw
	lw = cw
eW:
	ok = 0
	*(*int64)(unsafe.Add(a, uint32(F)+44)) = ok
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = lq
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = lv
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = lw
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = lp
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = lu
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = lt
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(F))) = ls
	*(*int64)(unsafe.Add(a, uint32(F)+52)) = ok
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = cz
	R = b + 48
	i = b + 112
	ta = *(*int32)(unsafe.Add(a, uint32(R)+56))
	aB = ta
eX:
	tb = *(*int32)(unsafe.Add(a, uint32(R)+60))
	if uint32(tb) <= uint32(aB) {
		goto ax
	}
	tc = *(*int32)(unsafe.Add(a, uint32(R)))
	if tc != 0 {
		goto eY
	}
	td = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(aB) < uint32(td) {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = aB + 1
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(i)+56))
	tm = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(tm) <= uint32(cA) {
		lI = 0
		goto e0
	}
	tn = *(*int32)(unsafe.Add(a, uint32(i)))
	if tn == 0 {
		goto e1
	}
	to = Fn411(m, i, cA)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(i)+56))
	lG = base.B2i32(to != 0)
	lH = tp
e2:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lH + 1
	lI = lG
e0:
	bw = 0 - lI
v:
	tr = *(*int32)(unsafe.Add(a, uint32(i)))
	if tr == 0 {
		goto e3
	}
	Fn243(m, i)
	a = m.M
e3:
	ts = *(*int32)(unsafe.Add(a, uint32(R)))
	if ts == 0 {
		goto e4
	}
	Fn243(m, R)
	a = m.M
e4:
	e = base.B2i32(bw&255 == 0)
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	sH = *(*int32)(unsafe.Add(a, uint32(bs)+264))
	sI = *(*int32)(unsafe.Add(a, uint32(bs)+268))
	sJ = *(*int32)(unsafe.Add(a, uint32(bt)+264))
	sK = *(*int32)(unsafe.Add(a, uint32(bt)+268))
	sL = *(*int32)(unsafe.Add(a, uint32(bt)))
	kY = sL + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kY
	if kY == 0 {
		goto o
	}
	sM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	sN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	sO = *(*int32)(unsafe.Add(a, uint32(bs)))
	kZ = sO + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kZ
	if kZ == 0 {
		goto o
	}
	sP = *(*int32)(unsafe.Add(a, uint32(az)))
	k0 = sP + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = k0
	if k0 == 0 {
		goto o
	}
	eI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	sQ = *(*int32)(unsafe.Add(a, uint32(eI)))
	k1 = sQ + 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = k1
	if k1 == 0 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	sR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	k2 = sR + 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = k2
	if k2 == 0 {
		goto o
	}
	k3 = sI - sH + (sK - sJ)
	k4 = eJ
	k5 = cu + k3
	k6 = bs
	k7 = bt
	k8 = az
	cv = sN
	k9 = eI
	la = k3
	lb = sM
	goto eS
e5:
	eF = *(*int32)(unsafe.Add(a, uint32(az)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+264))
	eH = 2
	kW = *(*int32)(unsafe.Add(a, uint32(eF)+268))
	if kW == eG {
		goto e6
	}
	kX = eF + eG<<(uint(eH)%32) + kW<<(uint(eH)%32) + (eG^-1)<<(uint(eH)%32) + 8
e7:
	sG = *(*int32)(unsafe.Add(a, uint32(kX)))
	cu = sG
	goto w
eP:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(ct)+268))
	kT = *(*int32)(unsafe.Add(a, uint32(ct)+264))
	kU = ct
	kV = ct + kT<<2 + 8
	eE = sF - kT
	goto eR
eQ:
	kR = 0
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	switch eD - base.B2i32(eD != kR) {
	default:
	case 1:
		goto e8
	case 2:
		cu = kR
		goto w
	}
	if eD&1 != 0 {
		goto e5
	}
	sD = *(*int32)(unsafe.Add(a, uint32(az)+12))
	cu = sD
	goto w
e8:
	kS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(kS)+268))
	sC = *(*int32)(unsafe.Add(a, uint32(kS)+264))
	cu = sB - sC
	goto w
e6:
	kX = 1092152
	goto e7
p:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	sZ = *(*int32)(unsafe.Add(a, uint32(bu)+264))
	s0 = *(*int32)(unsafe.Add(a, uint32(bu)+268))
	s1 = *(*int32)(unsafe.Add(a, uint32(bv)+264))
	s2 = *(*int32)(unsafe.Add(a, uint32(bv)+268))
	s3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	lj = s3 + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lj
	if lj == 0 {
		goto p
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	lk = s6 + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lk
	if lk == 0 {
		goto p
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	ll = s7 + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ll
	if ll == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	lm = s8 + 1
	*(*int32)(unsafe.Add(a, uint32(eP))) = lm
	if lm == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	ln = s9 + 1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = ln
	if ln == 0 {
		goto p
	}
	lo = s0 - sZ + (s2 - s1)
	lp = eQ
	lq = cy + lo
	lr = bu
	ls = bv
	lt = aA
	cz = s5
	lu = eP
	lv = lo
	lw = s4
	goto eW
e9:
	eM = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+264))
	eO = 2
	lh = *(*int32)(unsafe.Add(a, uint32(eM)+268))
	if lh == eN {
		goto fa
	}
	li = eM + eN<<(uint(eO)%32) + lh<<(uint(eO)%32) + (eN^-1)<<(uint(eO)%32) + 8
fb:
	sY = *(*int32)(unsafe.Add(a, uint32(li)))
	cy = sY
	goto x
eT:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(cx)+268))
	le = *(*int32)(unsafe.Add(a, uint32(cx)+264))
	lf = cx
	lg = cx + le<<2 + 8
	eL = sX - le
	goto eV
eU:
	lc = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	switch eK - base.B2i32(eK != lc) {
	default:
	case 1:
		goto fc
	case 2:
		cy = lc
		goto x
	}
	if eK&1 != 0 {
		goto e9
	}
	sV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cy = sV
	goto x
fc:
	ld = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	sT = *(*int32)(unsafe.Add(a, uint32(ld)+268))
	sU = *(*int32)(unsafe.Add(a, uint32(ld)+264))
	cy = sT - sU
	goto x
fa:
	li = 1092152
	goto fb
fd:
	bw = 254
	goto v
ay:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+56))
	tg = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(aT) < uint32(tg) {
		goto fe
	}
	bw = 1
	goto v
eY:
	ly = Fn411(m, R, aB)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, uint32(R)+56))
	lz = tf + 1
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = lz
	if ly == 0 {
		goto ax
	}
	lA = lz
	lB = ly
	goto ay
eZ:
	lx = aB + 1
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = lx
	te = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lA = lx
	lB = te + aB<<2
	goto ay
fe:
	th = *(*int32)(unsafe.Add(a, uint32(i)))
	if th != 0 {
		goto ff
	}
	ti = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(aT) < uint32(ti) {
		goto fg
	}
	lC = 1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aT + lC
	bw = lC
	goto v
az:
	tl = Fn269(m, lB, lF)
	a = m.M
	if tl != 0 {
		aB = lA
		goto eX
	}
	goto fd
ff:
	lD = Fn411(m, i, aT)
	a = m.M
	lE = 1
	tk = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = tk + lE
	if lD == 0 {
		bw = lE
		goto v
	}
	lF = lD
	goto az
fg:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aT + 1
	tj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lF = tj + aT<<2
	goto az
e1:
	tq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	lG = base.B2i32(uint32(cA) < uint32(tq))
	lH = cA
	goto e2
bV:
	lK = b + 112
	tu = m.G0
	bx = tu - 16
	m.G0 = bx
	tv = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if tv != 1 {
		goto fh
	}
	tw = 0
	v6 = *(*int64)(unsafe.Add(a, _consts[1]))
	v7 = *(*int64)(unsafe.Add(a, _consts[2]))
	om = v6
	fI = v7
fi:
	*(*int64)(unsafe.Add(a, uint32(lK)+8)) = om
	*(*int64)(unsafe.Add(a, uint32(lK))) = fI
	*(*int64)(unsafe.Add(a, _consts[2])) = fI + 1
	m.G0 = bx + 16
	tz = 0
	v9 = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v9
	wa = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wc
	by = b + 16
	tA = *(*int32)(unsafe.Add(a, uint32(d)))
	lL = tA + 8
	cB = Fn1864(m, 56)
	a = m.M
	if cB != 0 {
		goto fj
	}
	Fn27(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	Fn1685(m, bx)
	a = m.M
	tx = 0
	ty = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(ty)
	ol = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, _consts[1])) = ol
	v8 = *(*int64)(unsafe.Add(a, uint32(bx)))
	om = ol
	fI = v8
	goto fi
fk:
	o = b + 16
	tC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bz = tC
fl:
	if bz == 0 {
		goto aA
	}
	tD = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bz == tD {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bz + 8
	lW = bz
fn:
	tK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = tK + -1
	bA = lW
E:
	if bA == 0 {
		goto aB
	}
	lX = b + 160
	as = bA
	lY = 1082680
fo:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)))
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l2
	Fn268(m, as, b+112)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(lZ)+520))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if int32(uint32(tL)>>(uint(eW)%32))&1 == l2 {
		goto q
	}
	bB = lZ + eW&31<<4 + 8
	cE = 5
fp:
	l3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if l3 == 2 {
		goto fq
	}
	switch l3 {
	default:
	case 1:
		goto fr
	}
	l9 = bB + 8
	tP = Fn269(m, as, l9)
	a = m.M
	if tP == 0 {
		goto q
	}
	ma = l9
	mb = cE
fs:
	mc = 4
	tQ = Fn269(m, as+mc, ma+mc)
	a = m.M
	if tQ != 0 {
		goto ft
	}
q:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if tR != 0 {
		tS = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, tS)
		a = m.M
	}
	md = 0
	tT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eY == md {
		goto aC
	}
	me = eY << 2 & -8
	if me+eY == -17 {
		goto aC
	}
	Fn1867(m, tT-me+-8)
	a = m.M
aC:
	e = md
	goto a
fj:
	*(*int32)(unsafe.Add(a, uint32(cB))) = lL
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = lJ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	tB = *(*int32)(unsafe.Add(a, uint32(lL)+512))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = tB
	goto fk
aB:
	ua = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ua != 0 {
		ub = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, ub)
		a = m.M
	}
	bG = b + 16
	uc = *(*int32)(unsafe.Add(a, uint32(c)))
	mC = uc + 8
	ud = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = Fn1864(m, 56)
	a = m.M
	if cK != 0 {
		goto fu
	}
	Fn27(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	cC = 0
	lM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lM == cC {
		bA = cC
		goto E
	}
	tE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = lM
	lN = tE
aD:
	lO = aU << 3
	lP = lN + lO
	lQ = lP + -4
	eR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if eR == 0 {
		goto fv
	}
	lR = base.I32_ctz(eR)
	*(*int32)(unsafe.Add(a, uint32(lQ))) = eR & base.I32_rotl(int32(-2), lR)
	tF = *(*int32)(unsafe.Add(a, uint32(lP+-8)))
	cD = tF + lR<<4
	lS = *(*int32)(unsafe.Add(a, uint32(cD)))
	if lS == 2 {
		goto fw
	}
	switch lS {
	default:
	case 1:
		goto fx
	}
	lW = cD + 8
	goto fn
fm:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	goto aA
fw:
	lT = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	tI = *(*int32)(unsafe.Add(a, uint32(lT)+520))
	tJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aU != tJ {
		goto fy
	}
	Fn404(m, o)
	a = m.M
fy:
	eV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eV
	lU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lV = lU + lO
	*(*int32)(unsafe.Add(a, uint32(lV)+4)) = tI
	*(*int32)(unsafe.Add(a, uint32(lV))) = lT + 8
	if eV == 0 {
		bA = cC
		goto E
	}
	aU = eV
	lN = lU
	goto aD
fx:
	eT = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eU
	tG = *(*int32)(unsafe.Add(a, uint32(eT)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = eU + tH<<3
	bz = eU
	goto fl
fv:
	eS = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eS
	if eS == 0 {
		bA = cC
		goto E
	}
	aU = eS
	goto aD
ft:
	on = 0
	*(*int64)(unsafe.Add(a, uint32(lX))) = on
	*(*int64)(unsafe.Add(a, uint32(lX)+8)) = on
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fJ ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fK ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fK ^ 8317987319222330741
	Fn305(m, as, b+112)
	a = m.M
	wd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	we = *(*int64)(unsafe.Add(a, uint32(b)+160))
	oo = wd<<56 | we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	op = oo ^ wf
	c4 = 16
	wg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	oq = op + wg
	or = base.I64_rotl(op, c4) ^ oq
	c5 = 21
	os = *(*int64)(unsafe.Add(a, uint32(b)+128))
	wh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ot = os + wh
	aC = 32
	ou = or + base.I64_rotl(ot, aC)
	ov = base.I64_rotl(or, c5) ^ ou
	c6 = 13
	ow = base.I64_rotl(os, c6) ^ ot
	ox = oq + ow
	oy = ov + (base.I64_rotl(ox, aC) ^ 255)
	oz = base.I64_rotl(ov, c4) ^ oy
	c7 = 17
	oA = ox ^ base.I64_rotl(ow, c7)
	oB = ou ^ oo + oA
	oC = oz + base.I64_rotl(oB, aC)
	oD = base.I64_rotl(oz, c5) ^ oC
	oE = oB ^ base.I64_rotl(oA, c6)
	oF = oE + oy
	oG = oD + base.I64_rotl(oF, aC)
	oH = base.I64_rotl(oD, c4) ^ oG
	oI = oF ^ base.I64_rotl(oE, c7)
	oJ = oI + oC
	oK = oH + base.I64_rotl(oJ, aC)
	oL = base.I64_rotl(oH, c5) ^ oK
	oM = base.I64_rotl(oI, c6) ^ oJ
	oN = oM + oG
	oO = oL + base.I64_rotl(oN, aC)
	oP = base.I64_rotl(oM, c7) ^ oN
	oQ = base.I64_rotl(oP, c6) ^ (oP + oK)
	oR = oQ + oO
	oS = base.I64_rotl(base.I64_rotl(oL, c4)^oO, c5) ^ base.I64_rotl(oQ, c7) ^ int64(uint64(oR)>>(uint(aC)%64)) ^ oR
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if tU != 0 {
		W = lY
		goto fz
	}
	mf = 1
	Fn272(m, b+8, b+48, mf, b+64, mf)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	W = tV
fz:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oT = int64(uint64(oS) >> 25)
	mg = 0
	bD = bC & base.I32_wrap_i64(oS)
	eZ = mb
	mh = mg
	mi = mg
fA:
	fL = *(*int64)(unsafe.Add(a, uint32(W+bD)))
	oU = fL ^ oT&127*72340172838076673
	oV = (oU ^ -1) & (oU + -72340172838076673) & -9187201950435737472
	if oV == 0 {
		goto fB
	}
	c8 = oV
fC:
	tW = *(*int32)(unsafe.Add(a, uint32(W-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(c8)))>>3)+bD)&bC<<2+-4)))
	tX = Fn269(m, as, tW)
	a = m.M
	if tX != 0 {
		goto aE
	}
	oW = (c8 + -1) & c8
	if base.B2i32(oW == 0) == 0 {
		c8 = oW
		goto fC
	}
fB:
	fM = fL & -9187201950435737472
	if mh == 1 {
		cG = eZ
		goto fD
	}
	if fM == 0 {
		goto fE
	}
	cG = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(fM)))>>3) + bD) & bC
fD:
	if fM&(fL<<1) != 0 {
		goto fF
	}
	mz = cG
	mA = 1
fG:
	mB = mi + 8
	bD = (mB + bD) & bC
	eZ = mz
	mh = mA
	mi = mB
	goto fA
fq:
	l7 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	l8 = int32(uint32(eW) >> (uint(cE) % 32))
	tO = *(*int32)(unsafe.Add(a, uint32(l7)+520))
	if int32(uint32(tO)>>(uint(l8)%32))&1 != 0 {
		bB = l7 + l8&31<<4 + 8
		cE = cE + 5
		goto fp
	}
	goto q
fr:
	l4 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if l5 == 0 {
		goto q
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cF = tM
	eX = l5 << 3
fH:
	tN = Fn269(m, as, cF)
	a = m.M
	if tN != 0 {
		ma = cF
		mb = eX
		goto fs
	}
	l6 = eX + -8
	if l6 == 0 {
		goto q
	}
	cF = cF + 8
	eX = l6
	goto fH
fE:
	mz = eZ
	mA = 0
	goto fG
aE:
	p = b + 16
	t1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bE = t1
fI:
	if bE == 0 {
		goto aF
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bE == t2 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bE + 8
	my = bE
fK:
	t9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t9 + -1
	bF = my
F:
	if bF != 0 {
		as = bF
		lY = W
		goto fo
	}
	goto aB
fF:
	mj = int32(*(*int8)(unsafe.Add(a, uint32(W+cG))))
	if mj < 0 {
		ml = mj
		cH = cG
		goto fL
	}
	wi = *(*int64)(unsafe.Add(a, uint32(W)))
	mk = int32(uint32(base.I32_wrap_i64(base.I64_ctz(wi&-9187201950435737472))) >> 3)
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(W+mk))))
	ml = tY
	cH = mk
fL:
	mm = base.I32_wrap_i64(oT) & 127
	*(*uint8)(unsafe.Add(a, uint32(W+cH))) = uint8(mm)
	*(*uint8)(unsafe.Add(a, uint32(W+(cH+-8)&bC+8))) = uint8(mm)
	*(*int32)(unsafe.Add(a, uint32(W-cH<<2+-4))) = as
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tZ + mn
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0 - ml&mn
	goto aE
aF:
	cI = 0
	mo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mo == cI {
		bF = cI
		goto F
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = mo
	mp = t3
aG:
	mq = aV << 3
	mr = mp + mq
	ms = mr + -4
	e0 = *(*int32)(unsafe.Add(a, uint32(ms)))
	if e0 == 0 {
		goto fM
	}
	mt = base.I32_ctz(e0)
	*(*int32)(unsafe.Add(a, uint32(ms))) = e0 & base.I32_rotl(int32(-2), mt)
	t4 = *(*int32)(unsafe.Add(a, uint32(mr+-8)))
	cJ = t4 + mt<<4
	mu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if mu == 2 {
		goto fN
	}
	switch mu {
	default:
	case 1:
		goto fO
	}
	my = cJ + 8
	goto fK
fJ:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	goto aF
fN:
	mv = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(mv)+520))
	t8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if aV != t8 {
		goto fP
	}
	Fn404(m, p)
	a = m.M
fP:
	e4 = aV + 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e4
	mw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mx = mw + mq
	*(*int32)(unsafe.Add(a, uint32(mx)+4)) = t7
	*(*int32)(unsafe.Add(a, uint32(mx))) = mv + 8
	if e4 == 0 {
		bF = cI
		goto F
	}
	aV = e4
	mp = mw
	goto aG
fO:
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e3
	t5 = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = t5
	t6 = *(*int32)(unsafe.Add(a, uint32(e2)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = e3 + t6<<3
	bE = e3
	goto fI
fM:
	e1 = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e1
	if e1 == 0 {
		bF = cI
		goto F
	}
	aV = e1
	goto aG
fQ:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	fO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = b + 16
	ug = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bH = ug
fR:
	if bH == 0 {
		goto aH
	}
	uh = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if bH == uh {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bH + 8
	mN = bH
fT:
	uo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = uo + -1
	aX = mN
G:
	if uf == 0 {
		goto fU
	}
	if aX == 0 {
		goto H
	}
	mO = b + 160
	fa = aX
fV:
	oX = 0
	*(*int64)(unsafe.Add(a, uint32(mO))) = oX
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fN ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fO ^ 8317987319222330741
	Fn305(m, fa, b+112)
	a = m.M
	wj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	wk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	oY = wj<<56 | wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	oZ = oY ^ wl
	c9 = 16
	wm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	o0 = oZ + wm
	o1 = base.I64_rotl(oZ, c9) ^ o0
	da = 21
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	wn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	o3 = o2 + wn
	aD = 32
	o4 = o1 + base.I64_rotl(o3, aD)
	o5 = base.I64_rotl(o1, da) ^ o4
	db = 13
	o6 = base.I64_rotl(o2, db) ^ o3
	o7 = o0 + o6
	o8 = o5 + (base.I64_rotl(o7, aD) ^ 255)
	o9 = base.I64_rotl(o5, c9) ^ o8
	dc = 17
	pa = o7 ^ base.I64_rotl(o6, dc)
	pb = o4 ^ oY + pa
	pc = o9 + base.I64_rotl(pb, aD)
	pd = base.I64_rotl(o9, da) ^ pc
	pe = pb ^ base.I64_rotl(pa, db)
	pf = pe + o8
	pg = pd + base.I64_rotl(pf, aD)
	ph = base.I64_rotl(pd, c9) ^ pg
	pi = pf ^ base.I64_rotl(pe, dc)
	pj = pi + pc
	pk = ph + base.I64_rotl(pj, aD)
	pl = base.I64_rotl(ph, da) ^ pk
	pm = base.I64_rotl(pi, db) ^ pj
	pn = pm + pg
	po = pl + base.I64_rotl(pn, aD)
	pp = base.I64_rotl(pm, dc) ^ pn
	pq = base.I64_rotl(pp, db) ^ (pp + pk)
	pr = pq + po
	ps = base.I64_rotl(base.I64_rotl(pl, c9)^po, da) ^ base.I64_rotl(pq, dc) ^ int64(uint64(pr)>>(uint(aD)%64)) ^ pr
	cO = ai & base.I32_wrap_i64(ps)
	mP = 0
fW:
	fP = *(*int64)(unsafe.Add(a, uint32(cL+cO)))
	pt = fP ^ int64(uint64(ps)>>25)&127*72340172838076673
	pu = (pt ^ -1) & (pt + -72340172838076673) & -9187201950435737472
	if pu == 0 {
		goto fX
	}
	dd = pu
fY:
	up = *(*int32)(unsafe.Add(a, uint32(cL-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(dd)))>>3)+cO)&ai<<2+-4)))
	uq = Fn269(m, fa, up)
	a = m.M
	if uq != 0 {
		goto fZ
	}
	pv = (dd + -1) & dd
	if base.B2i32(pv == 0) == 0 {
		dd = pv
		goto fY
	}
fX:
	if base.B2i32(fP&(fP<<1)&-9187201950435737472 == 0) == 0 {
		goto aI
	}
	mQ = mP + 8
	cO = (cO + mQ) & ai
	mP = mQ
	goto fW
fu:
	*(*int32)(unsafe.Add(a, uint32(cK))) = mC
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = ud
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(bG))) = 7
	ue = *(*int32)(unsafe.Add(a, uint32(mC)+512))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ue
	goto fQ
aH:
	cM = 0
	mD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mD == cM {
		aX = cM
		goto G
	}
	ui = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aW = mD
	mE = ui
aJ:
	mF = aW << 3
	mG = mE + mF
	mH = mG + -4
	e5 = *(*int32)(unsafe.Add(a, uint32(mH)))
	if e5 == 0 {
		goto f0
	}
	mI = base.I32_ctz(e5)
	*(*int32)(unsafe.Add(a, uint32(mH))) = e5 & base.I32_rotl(int32(-2), mI)
	uj = *(*int32)(unsafe.Add(a, uint32(mG+-8)))
	cN = uj + mI<<4
	mJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if mJ == 2 {
		goto f1
	}
	switch mJ {
	default:
	case 1:
		goto f2
	}
	mN = cN + 8
	goto fT
fS:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	goto aH
f1:
	mK = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	um = *(*int32)(unsafe.Add(a, uint32(mK)+520))
	un = *(*int32)(unsafe.Add(a, uint32(q)))
	if aW != un {
		goto f3
	}
	Fn404(m, q)
	a = m.M
f3:
	e9 = aW + 1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e9
	mL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mM = mL + mF
	*(*int32)(unsafe.Add(a, uint32(mM)+4)) = um
	*(*int32)(unsafe.Add(a, uint32(mM))) = mK + 8
	if e9 == 0 {
		aX = cM
		goto G
	}
	aW = e9
	mE = mL
	goto aJ
f2:
	e7 = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e8
	uk = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = uk
	ul = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = e8 + ul<<3
	bH = e8
	goto fR
f0:
	e6 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e6
	if e6 == 0 {
		aX = cM
		goto G
	}
	aW = e6
	goto aJ
H:
	uC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uC != 0 {
		uD = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, uD)
		a = m.M
	}
	if ai == 0 {
		goto aK
	}
	m4 = ai << 2 & -8
	if m4+ai == -17 {
		goto aK
	}
	Fn1867(m, cL-m4+-8)
	a = m.M
aK:
	e = 1
	goto a
aI:
	uA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uA != 0 {
		uB = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn1868(m, uB)
		a = m.M
	}
	m2 = 0
	if ai == m2 {
		goto aL
	}
	m3 = ai << 2 & -8
	if m3+ai == -17 {
		goto aL
	}
	Fn1867(m, cL-m3+-8)
	a = m.M
aL:
	e = m2
	goto a
fU:
	if aX == 0 {
		goto H
	}
	goto aI
fZ:
	r = b + 16
	ur = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bI = ur
f4:
	if bI == 0 {
		goto aM
	}
	us = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if bI == us {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bI + 8
	m1 = bI
f6:
	uz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = uz + -1
	bJ = m1
I:
	if bJ == 0 {
		goto H
	}
	fa = bJ
	goto fV
aM:
	cP = 0
	mR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mR == cP {
		bJ = cP
		goto I
	}
	ut = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aY = mR
	mS = ut
aN:
	mT = aY << 3
	mU = mS + mT
	mV = mU + -4
	fb = *(*int32)(unsafe.Add(a, uint32(mV)))
	if fb == 0 {
		goto f7
	}
	mW = base.I32_ctz(fb)
	*(*int32)(unsafe.Add(a, uint32(mV))) = fb & base.I32_rotl(int32(-2), mW)
	uu = *(*int32)(unsafe.Add(a, uint32(mU+-8)))
	cQ = uu + mW<<4
	mX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if mX == 2 {
		goto f8
	}
	switch mX {
	default:
	case 1:
		goto f9
	}
	m1 = cQ + 8
	goto f6
f5:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 0
	goto aM
f8:
	mY = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(mY)+520))
	uy = *(*int32)(unsafe.Add(a, uint32(r)))
	if aY != uy {
		goto ga
	}
	Fn404(m, r)
	a = m.M
ga:
	ff = aY + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ff
	mZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m0 = mZ + mT
	*(*int32)(unsafe.Add(a, uint32(m0)+4)) = ux
	*(*int32)(unsafe.Add(a, uint32(m0))) = mY + 8
	if ff == 0 {
		bJ = cP
		goto I
	}
	aY = ff
	mS = mZ
	goto aN
f9:
	fd = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = fe
	uv = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(fd)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = fe + uw<<3
	bI = fe
	goto f4
f7:
	fc = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fc
	if fc == 0 {
		bJ = cP
		goto I
	}
	aY = fc
	goto aN
gb:
	s = b + 48
	uJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bL = uJ
gc:
	if bL == 0 {
		goto aO
	}
	uK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if bL == uK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bL + 16
	ng = bL
ge:
	uR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = uR + -1
	bM = ng
J:
	if bM == 0 {
		goto aP
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uS == 0 {
		goto aQ
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	wo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	wp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	a0 = bM
gf:
	pw = Fn304(m, wp, wo, a0)
	a = m.M
	cU = fl & base.I32_wrap_i64(pw)
	ni = 0
gg:
	fQ = *(*int64)(unsafe.Add(a, uint32(nh+cU)))
	px = fQ ^ int64(uint64(pw)>>25)&127*72340172838076673
	py = (px ^ -1) & (px + -72340172838076673) & -9187201950435737472
	if py == 0 {
		goto gh
	}
	de = py
gi:
	nj = 3
	cV = *(*int32)(unsafe.Add(a, uint32(nh-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(de)))>>(uint(nj)%32))+cU)&fl<<2+-4)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	nl = nk & nj
	switch nl + -1 {
	default:
	case 1, 2:
		goto gj
	}
	fm = int32(uint32(nk) >> 2)
gk:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	nn = nm & 3
	switch nn + -1 {
	default:
	case 1, 2:
		goto gl
	}
	no = int32(uint32(nm) >> 2)
gm:
	if fm == no {
		goto gn
	}
	fp = 0
aR:
	if fp != 0 {
		goto gp
	}
	pz = (de + -1) & de
	if base.B2i32(pz == 0) == 0 {
		de = pz
		goto gi
	}
gh:
	if base.B2i32(fQ&(fQ<<1)&-9187201950435737472 == 0) == 0 {
		goto aQ
	}
	np = ni + 8
	cU = (cU + np) & fl
	ni = np
	goto gg
bU:
	*(*int32)(unsafe.Add(a, uint32(cR))) = m5
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = uH
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bK))) = 7
	uI = *(*int32)(unsafe.Add(a, uint32(m5)+768))
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = uI
	goto gb
aQ:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u9 == 0 {
		goto r
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, va)
	a = m.M
	goto r
aP:
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u7 != 0 {
		u8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, u8)
		a = m.M
	}
	nB = 1
	goto R
aO:
	cS = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if m6 == cS {
		bM = cS
		goto J
	}
	uL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aZ = m6
	m7 = uL
aS:
	m8 = aZ << 3
	m9 = m7 + m8
	na = m9 + -4
	fg = *(*int32)(unsafe.Add(a, uint32(na)))
	if fg == 0 {
		goto gq
	}
	nb = base.I32_ctz(fg)
	*(*int32)(unsafe.Add(a, uint32(na))) = fg & base.I32_rotl(int32(-2), nb)
	uM = *(*int32)(unsafe.Add(a, uint32(m9+-8)))
	cT = uM + nb*24
	nc = *(*int32)(unsafe.Add(a, uint32(cT)))
	if nc == 2 {
		goto gr
	}
	switch nc {
	default:
	case 1:
		goto gs
	}
	ng = cT + 8
	goto ge
gd:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 0
	goto aO
gr:
	nd = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(nd)+776))
	uQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aZ != uQ {
		goto gt
	}
	Fn404(m, s)
	a = m.M
gt:
	fk = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fk
	ne = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nf = ne + m8
	*(*int32)(unsafe.Add(a, uint32(nf)+4)) = uP
	*(*int32)(unsafe.Add(a, uint32(nf))) = nd + 8
	if fk == 0 {
		bM = cS
		goto J
	}
	aZ = fk
	m7 = ne
	goto aS
gs:
	fi = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fj
	uN = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = fj + uO<<4
	bL = fj
	goto gc
gq:
	fh = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fh
	if fh == 0 {
		bM = cS
		goto J
	}
	aZ = fh
	goto aS
gp:
	t = b + 48
	uY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bN = uY
gu:
	if bN == 0 {
		goto aT
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if bN == uZ {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bN + 16
	nA = bN
gw:
	u6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u6 + -1
	bO = nA
K:
	if bO != 0 {
		a0 = bO
		goto gf
	}
	goto aP
gj:
	uT = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	fm = uT
	goto gk
gl:
	uU = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	no = uU
	goto gm
gn:
	switch nl + -1 {
	default:
	case 1, 2:
		goto gx
	}
	fn = a0 + 1
gy:
	switch nn + -1 {
	default:
	case 1, 2:
		goto gz
	}
	fo = cV + 1
gA:
	if fn != fo {
		goto gB
	}
	fp = 1
	goto aR
gx:
	uV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fn = uV
	goto gy
gz:
	uW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	fo = uW
	goto gA
gB:
	uX = Fn1848(m, fn, fo, fm)
	a = m.M
	fp = base.B2i32(uX == 0)
	goto aR
aT:
	cW = 0
	nq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if nq == cW {
		bO = cW
		goto K
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a1 = nq
	nr = u0
aU:
	ns = a1 << 3
	nt = nr + ns
	nu = nt + -4
	fq = *(*int32)(unsafe.Add(a, uint32(nu)))
	if fq == 0 {
		goto gC
	}
	nv = base.I32_ctz(fq)
	*(*int32)(unsafe.Add(a, uint32(nu))) = fq & base.I32_rotl(int32(-2), nv)
	u1 = *(*int32)(unsafe.Add(a, uint32(nt+-8)))
	cX = u1 + nv*24
	nw = *(*int32)(unsafe.Add(a, uint32(cX)))
	if nw == 2 {
		goto gD
	}
	switch nw {
	default:
	case 1:
		goto gE
	}
	nA = cX + 8
	goto gw
gv:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 0
	goto aT
gD:
	nx = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	u4 = *(*int32)(unsafe.Add(a, uint32(nx)+776))
	u5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a1 != u5 {
		goto gF
	}
	Fn404(m, t)
	a = m.M
gF:
	fu = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fu
	ny = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nz = ny + ns
	*(*int32)(unsafe.Add(a, uint32(nz)+4)) = u4
	*(*int32)(unsafe.Add(a, uint32(nz))) = nx + 8
	if fu == 0 {
		bO = cW
		goto K
	}
	a1 = fu
	nr = ny
	goto aU
gE:
	fs = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ft
	u2 = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ft + u3<<4
	bN = ft
	goto gu
gC:
	fr = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fr
	if fr == 0 {
		bO = cW
		goto K
	}
	a1 = fr
	goto aU
bN:
	vE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vE
	vF = m.G0
	Y = vF - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1098024
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 1086140
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b + 48
	pC = 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(pC)%64) | base.I64_extend_i32_u(Y+8)
	n7 = 16
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = base.I64_extend_i32_u(n7)<<(uint(pC)%64) | base.I64_extend_i32_u(Y)
	Fn92(m, 1050157, Y+n7, 1098068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC
	vD = m.G0
	X = vD - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(X))) = 1098084
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 1086140
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b + 48
	pB = 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(pB)%64) | base.I64_extend_i32_u(X+8)
	n6 = 16
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = base.I64_extend_i32_u(n6)<<(uint(pB)%64) | base.I64_extend_i32_u(X)
	Fn92(m, 1050157, X+n6, 1098128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	fx = b + 16
	goto bP
bQ:
	nD = Fn270(m, fx, b+48)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, uint32(fy)))
	nE = vk + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = nE
	if nE != 0 {
		goto L
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if cZ == -1 {
		goto L
	}
	vl = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	nF = vl + -1
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = nF
	if nF != 0 {
		goto L
	}
	Fn1867(m, cZ)
	a = m.M
L:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vm = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = vm + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = nH
	if nH != 0 {
		bR = nD
		goto O
	}
	vn = m.G0
	c0 = vn - 16
	m.G0 = c0
	a2 = *(*int32)(unsafe.Add(a, uint32(b+48|4)))
	fz = *(*int32)(unsafe.Add(a, uint32(a2)+392))
	if fz == 0 {
		goto aV
	}
	nI = fz
gG:
	fA = base.I32_ctz(nI)
	nJ = a2 + 8 + fA*12
	bQ = nJ + 4
	vo = *(*int32)(unsafe.Add(a, uint32(nJ)))
	switch vo {
	case 0:
		goto gH
	case 1:
		goto gI
	default:
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	vp = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = vp + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = nL
	if nL != 0 {
		goto l
	}
	Fn251(m, bQ)
	a = m.M
l:
	if fA == 31 {
		goto aV
	}
	nQ = int32(-2) << (uint(fA) % 32) & fz
	if nQ != 0 {
		nI = nQ
		goto gG
	}
aV:
	if a2 == -1 {
		goto aW
	}
	vs = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nR = vs + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = nR
	if nR != 0 {
		goto aW
	}
	Fn1867(m, a2)
	a = m.M
aW:
	m.G0 = c0 + 16
	bR = nD
	goto O
gI:
	nO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	vr = *(*int32)(unsafe.Add(a, uint32(nO)))
	nP = vr + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = nP
	if nP != 0 {
		goto l
	}
	Fn294(m, bQ)
	a = m.M
	goto l
gH:
	nM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if nM&7 != 0 {
		goto l
	}
	fB = nM + -8
	vq = *(*int32)(unsafe.Add(a, uint32(fB)))
	nN = vq + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = nN
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fB
	if nN != 0 {
		goto l
	}
	Fn244(m, c0+12)
	a = m.M
	goto l
bT:
	n2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	vA = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = vA + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = n3
	if n3 != 0 {
		goto k
	}
	Fn294(m, bS)
	a = m.M
	goto k
bS:
	n0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if n0&7 != 0 {
		goto k
	}
	fE = n0 + -8
	vz = *(*int32)(unsafe.Add(a, uint32(fE)))
	n1 = vz + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = n1
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = fE
	if n1 != 0 {
		goto k
	}
	Fn244(m, c2+12)
	a = m.M
	goto k
}
func Fn270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dp, b, V, dq, dr, ds, dt, du, dv, aM, B, dw, aN, W, aO, e int32
	var dx, p, dy, aP, dz, q, X, aQ, aR, aS, Y, aT, dA, aU, Z, aV int32
	var aW, aa, ab, dB, dC, aX, dD, dE, aY, aZ, a0, ac, a1, a2, dF, C int32
	var k, a3, a4, dG, ad, D, ae, af, a5, a6, a7, dH, ag, ah, dI, a8 int32
	var a9, ba, dJ, dK, bb, dL, bc, c, dM, dN, bd, dO, i, r, be, ai int32
	var s, bf, bg, dP, dQ, E, bh, bi, dR, F, bj, bk, dS, bl, dT, f int32
	var dU, t, dV, bm, dW, u, aj, bn, bo, bp, ak, bq, dX, br, al, bs int32
	var bt, am, an, dY, dZ, bu, d0, d1, bv, bw, bx, ao, by, bz, d2, G int32
	var bA, bB, bC, d3, d4, d5, d6, d7, H, d8, ap, j, d9, g, ea, v int32
	var eb, bD, ec, w, aq, bE, bF, bG, ar, bH, ed, bI, as, bJ, bK, at int32
	var au, ee, ef, bL, eg, eh, bM, bN, bO, av, bP, bQ, ei, x, aw, ej int32
	var bR, d, ek, bS, I, el, em, h, en, y, eo, bT, ep, z, ax, bU int32
	var bV, bW, ay, bX, eq, bY, az, bZ, b0, aA, aB, er, es, b1, et, eu int32
	var b2, b3, b4, aC, b5, b6, ev, J, b7, ew, ex, b8, b9, ey, ez, A int32
	var aD, ca, eA, cb, cc, cd, o int32
	var eB, eC, ce, eD, cf, aE, eE, eF, aF, aG, cg, eG, ch, eH, eI, eJ int64
	var eK, ci, cj, K, ck, cl, L, cm, l, cn, co, N, cp, cq, cr, cs int64
	var O, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, aH, cN, cO, P, cP, aI, eL, aJ, aK, cQ, eM int64
	var cR, eN, eO, eP, eQ, cS, cT, Q, cU, cV, R, cW, n, cX, cY, S int64
	var cZ, c0, c1, c2, T, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, aL, dm, dn, U, do int64
	_, _, _ = ds, dt, dv
	dp = m.G0
	b = dp - 80
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != dq {
		o = 0
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if dr != 1 {
		goto v
	}
	ds = 0
	eB = *(*int64)(unsafe.Add(a, _consts[1]))
	eC = *(*int64)(unsafe.Add(a, _consts[2]))
	cf = eB
	aE = eC
w:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	dv = 0
	*(*int64)(unsafe.Add(a, _consts[2])) = aE + 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	eE = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eF
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = Fn1865(m, 56)
	a = m.M
	if B == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)+392))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = dw
	aN = 8
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = W + aN
	e = b + 48
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = dx
y:
	if p == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == dy {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p + 4
	a2 = p
A:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dF + -1
	C = a2
f:
	if C == 0 {
		goto g
	}
	k = C
	a3 = 1082680
B:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	Fn268(m, k, b+76)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(W)+392))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if int32(uint32(dG)>>(uint(ad)%32))&1 == a4 {
		goto b
	}
	D = 5
	ae = aO + ad&31*12
C:
	af = ae + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 == 2 {
		goto D
	}
	switch a5 {
	default:
	case 1:
		goto E
	}
	dK = Fn269(m, k, af)
	a = m.M
	if dK == 0 {
		goto b
	}
	bb = D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cg = 0
	dL = m.G0
	bc = 64
	c = dL - bc
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cg
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cg
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c))) = aF ^ 8317987319222330741
	dM = *(*int32)(unsafe.Add(a, uint32(b+76)))
	Fn305(m, dM, c)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(c)))
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	eI = *(*int64)(unsafe.Add(a, uint32(c)+48))
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	eK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + bc
	ci = eI | eH<<56
	cj = eJ ^ ci
	K = 16
	ck = cj + eK
	cl = base.I64_rotl(cj, K) ^ ck
	L = 21
	cm = ch + eG
	l = 32
	cn = cl + base.I64_rotl(cm, l)
	co = base.I64_rotl(cl, L) ^ cn
	N = 13
	cp = base.I64_rotl(ch, N) ^ cm
	cq = ck + cp
	cr = co + (base.I64_rotl(cq, l) ^ 255)
	cs = base.I64_rotl(co, K) ^ cr
	O = 17
	ct = cq ^ base.I64_rotl(cp, O)
	cu = cn ^ ci + ct
	cv = cs + base.I64_rotl(cu, l)
	cw = base.I64_rotl(cs, L) ^ cv
	cx = cu ^ base.I64_rotl(ct, N)
	cy = cx + cr
	cz = cw + base.I64_rotl(cy, l)
	cA = base.I64_rotl(cw, K) ^ cz
	cB = cy ^ base.I64_rotl(cx, O)
	cC = cB + cv
	cD = cA + base.I64_rotl(cC, l)
	cE = base.I64_rotl(cA, L) ^ cD
	cF = base.I64_rotl(cB, N) ^ cC
	cG = cF + cz
	cH = cE + base.I64_rotl(cG, l)
	cI = base.I64_rotl(cF, O) ^ cG
	cJ = base.I64_rotl(cI, N) ^ (cI + cD)
	cK = cJ + cH
	cL = base.I64_rotl(base.I64_rotl(cE, K)^cH, L) ^ base.I64_rotl(cJ, O) ^ base.I64_rotl(cK, l) ^ cK
	dN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dN != 0 {
		i = a3
		goto G
	}
	bd = 1
	Fn272(m, b+8, b+16, bd, b+32, bd)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = dO
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = int64(uint64(cL) >> 25)
	be = 0
	ai = bb
	s = r & base.I32_wrap_i64(cL)
	bf = be
	bg = be
H:
	aH = *(*int64)(unsafe.Add(a, uint32(i+s)))
	cN = aH ^ cM&127*72340172838076673
	cO = (cN ^ -1) & (cN + -72340172838076673) & -9187201950435737472
	if cO == 0 {
		goto I
	}
	P = cO
J:
	dP = *(*int32)(unsafe.Add(a, uint32(i-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(P)))>>3)+s)&r<<2+-4)))
	dQ = Fn269(m, k, dP)
	a = m.M
	if dQ != 0 {
		goto h
	}
	cP = (P + -1) & P
	if base.B2i32(cP == 0) == 0 {
		P = cP
		goto J
	}
I:
	aI = aH & -9187201950435737472
	if bg == 1 {
		E = ai
		goto K
	}
	if aI == 0 {
		goto L
	}
	E = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aI)))>>3) + s) & r
K:
	if aI&(aH<<1) != 0 {
		goto M
	}
	bA = E
	bB = 1
N:
	bC = bf + 8
	ai = bA
	s = (bC + s) & r
	bf = bC
	bg = bB
	goto H
a:
	m.G0 = b + 80
	return o
v:
	Fn1685(m, b+16)
	a = m.M
	dt = 0
	du = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(du)
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[1])) = ce
	eD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cf = ce
	aE = eD
	goto w
i:
	Fn1868(m, cb-cd+-8)
	a = m.M
	o = cc
	goto a
c:
	aD = 0
	if A == aD {
		o = aD
		goto a
	}
	ca = A << 2 & -8
	if ca+A == -17 {
		o = aD
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = eA
	cc = 0
	cd = ca
	goto i
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d6 != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, d7)
		a = m.M
	}
	H = Fn1865(m, 56)
	a = m.M
	if H == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+392))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = b + 48
	ea = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = ea
P:
	if v == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == eb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v + 4
	bQ = v
R:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ei + -1
	x = bQ
k:
	if d9 == 0 {
		goto S
	}
	if x == 0 {
		goto d
	}
	aw = x
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	cQ = 0
	ej = m.G0
	bR = 64
	d = ej - bR
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cQ
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cQ
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aJ ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aJ ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aK ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d))) = aK ^ 8317987319222330741
	ek = *(*int32)(unsafe.Add(a, uint32(b+76)))
	Fn305(m, ek, d)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(d)))
	cR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	eO = *(*int64)(unsafe.Add(a, uint32(d)+48))
	eP = *(*int64)(unsafe.Add(a, uint32(d)+24))
	eQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + bR
	cS = eO | eN<<56
	cT = eP ^ cS
	Q = 16
	cU = cT + eQ
	cV = base.I64_rotl(cT, Q) ^ cU
	R = 21
	cW = cR + eM
	n = 32
	cX = cV + base.I64_rotl(cW, n)
	cY = base.I64_rotl(cV, R) ^ cX
	S = 13
	cZ = base.I64_rotl(cR, S) ^ cW
	c0 = cU + cZ
	c1 = cY + (base.I64_rotl(c0, n) ^ 255)
	c2 = base.I64_rotl(cY, Q) ^ c1
	T = 17
	c3 = c0 ^ base.I64_rotl(cZ, T)
	c4 = cX ^ cS + c3
	c5 = c2 + base.I64_rotl(c4, n)
	c6 = base.I64_rotl(c2, R) ^ c5
	c7 = c4 ^ base.I64_rotl(c3, S)
	c8 = c7 + c1
	c9 = c6 + base.I64_rotl(c8, n)
	da = base.I64_rotl(c6, Q) ^ c9
	db = c8 ^ base.I64_rotl(c7, T)
	dc = db + c5
	dd = da + base.I64_rotl(dc, n)
	de = base.I64_rotl(da, R) ^ dd
	df = base.I64_rotl(db, S) ^ dc
	dg = df + c9
	dh = de + base.I64_rotl(dg, n)
	di = base.I64_rotl(df, T) ^ dg
	dj = base.I64_rotl(di, S) ^ (di + dd)
	dk = dj + dh
	dl = base.I64_rotl(base.I64_rotl(de, Q)^dh, R) ^ base.I64_rotl(dj, T) ^ base.I64_rotl(dk, n) ^ dk
	bS = 0
	I = j & base.I32_wrap_i64(dl)
U:
	aL = *(*int64)(unsafe.Add(a, uint32(ap+I)))
	dm = aL ^ int64(uint64(dl)>>25)&127*72340172838076673
	dn = (dm ^ -1) & (dm + -72340172838076673) & -9187201950435737472
	if dn == 0 {
		goto l
	}
	U = dn
V:
	el = *(*int32)(unsafe.Add(a, uint32(ap-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(U)))>>3)+I)&j<<2+-4)))
	em = Fn269(m, aw, el)
	a = m.M
	if em != 0 {
		goto W
	}
	do = (U + -1) & U
	if do == 0 {
		goto l
	}
	U = do
	goto V
b:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d3 != 0 {
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, d4)
		a = m.M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = d5
	goto c
x:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	C = 0
	goto f
e:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != 0 {
		goto Y
	}
	C = 0
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto e
Y:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = aP
	X = dz
Z:
	aQ = q << 3
	aR = X + aQ
	aS = aR + -4
	Y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if Y == 0 {
		goto aa
	}
	aT = base.I32_ctz(Y)
	*(*int32)(unsafe.Add(a, uint32(aS))) = Y & base.I32_rotl(int32(-2), aT)
	dA = *(*int32)(unsafe.Add(a, uint32(aR+-8)))
	aU = dA + aT*12
	Z = aU + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 2 {
		goto ab
	}
	switch aV {
	default:
		a2 = Z
		goto A
	case 1:
		goto ac
	}
ad:
	goto X
m:
	if ac != 0 {
		q = ac
		X = a1
		goto Z
	}
	goto ad
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+392))
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != dE {
		goto ae
	}
	Fn404(m, e)
	a = m.M
ae:
	aY = q + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = aZ + aQ
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX + 8
	ac = aY
	a1 = aZ
	goto m
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	dB = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab + dC<<2
	p = ab
	goto y
aa:
	aW = q + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	ac = aW
	a1 = X
	goto m
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = int32(uint32(ad) >> (uint(D) % 32))
	dJ = *(*int32)(unsafe.Add(a, uint32(a9)+392))
	if int32(uint32(dJ)>>(uint(ba)%32))&1 != 0 {
		D = D + 5
		ae = a9 + ba&31*12 + 8
		goto C
	}
	goto b
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if a7 == 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ag = a7 << 2
	ah = dH
af:
	dI = Fn269(m, k, ah)
	a = m.M
	if dI != 0 {
		bb = ag
		goto F
	}
	a8 = ag + -4
	if a8 == 0 {
		goto b
	}
	ag = a8
	ah = ah + 4
	goto af
L:
	bA = ai
	bB = 0
	goto N
h:
	f = b + 48
	dU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = dU
ag:
	if t == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == dV {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t + 4
	bz = t
ai:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d2 + -1
	G = bz
o:
	if G != 0 {
		k = G
		a3 = i
		goto B
	}
	goto g
M:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(i+E))))
	if bh < 0 {
		F = E
		bj = bh
		goto aj
	}
	eL = *(*int64)(unsafe.Add(a, uint32(i)))
	bi = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eL&-9187201950435737472))) >> 3)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(i+bi))))
	F = bi
	bj = dR
aj:
	bk = base.I32_wrap_i64(cM) & 127
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(i+(F+-8)&r+8))) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(i-F<<2+-4))) = k
	dS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dS + bl
	dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT - bj&bl
	goto h
ak:
	G = 0
	goto o
n:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm != 0 {
		goto al
	}
	G = 0
	goto o
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto n
al:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = bm
	aj = dW
am:
	bn = u << 3
	bo = aj + bn
	bp = bo + -4
	ak = *(*int32)(unsafe.Add(a, uint32(bp)))
	if ak == 0 {
		goto an
	}
	bq = base.I32_ctz(ak)
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak & base.I32_rotl(int32(-2), bq)
	dX = *(*int32)(unsafe.Add(a, uint32(bo+-8)))
	br = dX + bq*12
	al = br + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 2 {
		goto ao
	}
	switch bs {
	default:
		bz = al
		goto ai
	case 1:
		goto ap
	}
aq:
	goto ak
p:
	if ao != 0 {
		u = ao
		aj = by
		goto am
	}
	goto aq
ao:
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)+392))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != d1 {
		goto ar
	}
	Fn404(m, f)
	a = m.M
ar:
	bv = u + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = bw + bn
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(bx))) = bu + 8
	ao = bv
	by = bw
	goto p
ap:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = an
	dY = *(*int32)(unsafe.Add(a, uint32(am)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(am)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an + dZ<<2
	t = an
	goto ag
an:
	bt = u + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bt
	ao = bt
	by = aj
	goto p
q:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ey == 0 {
		A = j
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, ez)
	a = m.M
	A = j
	goto c
d:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ew != 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, ex)
		a = m.M
	}
	if j != 0 {
		goto as
	}
	o = 1
	goto a
S:
	if x != 0 {
		goto q
	}
	goto d
O:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	x = 0
	goto k
j:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bD != 0 {
		goto au
	}
	x = 0
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto j
au:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = bD
	aq = ec
av:
	bE = w << 3
	bF = aq + bE
	bG = bF + -4
	ar = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ar == 0 {
		goto aw
	}
	bH = base.I32_ctz(ar)
	*(*int32)(unsafe.Add(a, uint32(bG))) = ar & base.I32_rotl(int32(-2), bH)
	ed = *(*int32)(unsafe.Add(a, uint32(bF+-8)))
	bI = ed + bH*12
	as = bI + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == 2 {
		goto ax
	}
	switch bJ {
	default:
		bQ = as
		goto R
	case 1:
		goto ay
	}
az:
	goto at
r:
	if av != 0 {
		w = av
		aq = bP
		goto av
	}
	goto az
ax:
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	eg = *(*int32)(unsafe.Add(a, uint32(bL)+392))
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != eh {
		goto aA
	}
	Fn404(m, g)
	a = m.M
aA:
	bM = w + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = bN + bE
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = eg
	*(*int32)(unsafe.Add(a, uint32(bO))) = bL + 8
	av = bM
	bP = bN
	goto r
ay:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	ee = *(*int32)(unsafe.Add(a, uint32(at)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = au + ef<<2
	v = au
	goto P
aw:
	bK = w + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bK
	av = bK
	bP = aq
	goto r
l:
	if base.B2i32(aL&(aL<<1)&-9187201950435737472 == 0) == 0 {
		goto q
	}
	b7 = bS + 8
	bS = b7
	I = (I + b7) & j
	goto U
W:
	h = b + 48
	en = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = en
aB:
	if y == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if y == eo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y + 4
	b6 = y
aD:
	ev = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ev + -1
	J = b6
t:
	if J != 0 {
		aw = J
		goto T
	}
	goto d
aE:
	J = 0
	goto t
s:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bT != 0 {
		goto aF
	}
	J = 0
	goto t
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto s
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = bT
	ax = ep
aG:
	bU = z << 3
	bV = ax + bU
	bW = bV + -4
	ay = *(*int32)(unsafe.Add(a, uint32(bW)))
	if ay == 0 {
		goto aH
	}
	bX = base.I32_ctz(ay)
	*(*int32)(unsafe.Add(a, uint32(bW))) = ay & base.I32_rotl(int32(-2), bX)
	eq = *(*int32)(unsafe.Add(a, uint32(bV+-8)))
	bY = eq + bX*12
	az = bY + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == 2 {
		goto aI
	}
	switch bZ {
	default:
		b6 = az
		goto aD
	case 1:
		goto aJ
	}
aK:
	goto aE
u:
	if aC != 0 {
		z = aC
		ax = b5
		goto aG
	}
	goto aK
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(az)))
	et = *(*int32)(unsafe.Add(a, uint32(b1)+392))
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != eu {
		goto aL
	}
	Fn404(m, h)
	a = m.M
aL:
	b2 = z + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = b3 + bU
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(b4))) = b1 + 8
	aC = b2
	b5 = b3
	goto u
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	er = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aB + es<<2
	y = aB
	goto aB
aH:
	b0 = z + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b0
	aC = b0
	b5 = ax
	goto u
as:
	b8 = 1
	b9 = j << 2 & -8
	if b9+j == -17 {
		o = b8
		goto a
	}
	cb = ap
	cc = b8
	cd = b9
	goto i
}
func Fn271(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	b := m.M
	var h, P, i, Q, R, S, T, j, k, d, l, n, e, o, c, p int64
	var q, f, r, s, t, u, g, v, w, x, y, z, A, B, C, D int64
	var E, F, G, H, I, J, K, L, N int64
	var U, O, a, V int32
	h = 0
	U = m.G0
	O = 64
	a = U - O
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = l1
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(b, uint32(a))) = l0 ^ 8317987319222330741
	V = *(*int32)(unsafe.Add(b, uint32(l2)))
	Fn305(m, V, a)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(a)))
	i = *(*int64)(unsafe.Add(b, uint32(a)+16))
	Q = int64(*(*uint32)(unsafe.Add(b, uint32(a)+56)))
	R = *(*int64)(unsafe.Add(b, uint32(a)+48))
	S = *(*int64)(unsafe.Add(b, uint32(a)+24))
	T = *(*int64)(unsafe.Add(b, uint32(a)+8))
	m.G0 = a + O
	j = R | Q<<56
	k = S ^ j
	d = 16
	l = k + T
	n = base.I64_rotl(k, d) ^ l
	e = 21
	o = i + P
	c = 32
	p = n + base.I64_rotl(o, c)
	q = base.I64_rotl(n, e) ^ p
	f = 13
	r = base.I64_rotl(i, f) ^ o
	s = l + r
	t = q + (base.I64_rotl(s, c) ^ 255)
	u = base.I64_rotl(q, d) ^ t
	g = 17
	v = s ^ base.I64_rotl(r, g)
	w = p ^ j + v
	x = u + base.I64_rotl(w, c)
	y = base.I64_rotl(u, e) ^ x
	z = w ^ base.I64_rotl(v, f)
	A = z + t
	B = y + base.I64_rotl(A, c)
	C = base.I64_rotl(y, d) ^ B
	D = A ^ base.I64_rotl(z, g)
	E = D + x
	F = C + base.I64_rotl(E, c)
	G = base.I64_rotl(C, e) ^ F
	H = base.I64_rotl(D, f) ^ E
	I = H + B
	J = G + base.I64_rotl(I, c)
	K = base.I64_rotl(H, g) ^ I
	L = base.I64_rotl(K, f) ^ (K + F)
	N = L + J
	return base.I64_rotl(base.I64_rotl(G, d)^J, e) ^ base.I64_rotl(L, g) ^ base.I64_rotl(N, c) ^ N
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ci, b, p, q, d, k, an, x, cj, h, ck, ao, f, cl, cm, i int32
	var cn, c, ap, L, N, aq, O, ar, as, at, au, av, aw, e, P, co int32
	var ax, Q, cp, R, v, ay, S, T, az, aA, cq, w, aB, cr, aC, U int32
	var cs, ct, aD, aE, cu, aF, aG, aH, aI, aJ, r, V, W, l, aK, g int32
	var y, s, aL, z, aM, X, Y, aN, aO, aP, aQ, aR, Z, aa, aS, aT int32
	var cv, aU, ab, aV, ac, ad, aW, aX, cw, A, aY, ae, aZ, cx, a0, B int32
	var a1, af, cy, j, cz, a2, t, u, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, cA, ag, ah, ai, cB, cC, bc, cD, bd int64
	var C, cE, be, bf, D, bg, cF, bh, n, bi, bj, E, bk, bl, bm, bn int64
	var F, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, cG, bG, cH, bH, bI, cI, aj, ak, cJ, al, cK, bJ, bK int64
	var G, am, cL, cM, bL, cN, bM, H, cO, bN, bO, I, bP, cP, bQ, o int64
	var bR, bS, J, bT, bU, bV, bW, K, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cQ, cf, cR, cg, ch, cS int64
	ci = m.G0
	b = ci - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = p + l2
	if uint32(q) < uint32(p) {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = d + 1
	an = int32(uint32(k) >> 3)
	if uint32(d) < 8 {
		goto h
	}
	x = an * 7
i:
	if uint32(int32(uint32(x)>>1)) < uint32(q) {
		goto j
	}
	if k != 0 {
		goto k
	}
	aF = q
	aG = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG - p
	t = aF
	u = -1
a:
	a3 = t
	a4 = u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 64
	return
d:
	t = a2
	u = 0
	goto a
n:
	if l4 != 0 {
		goto o
	}
	a3 = l
	a4 = 8
	goto m
b:
	if l4 != 0 {
		goto p
	}
	t = af
	u = 0
	goto a
e:
	V = (r<<2 + 4) & -8
	W = r + 8
	l = V + W
	if uint32(l) < uint32(V) {
		af = l
		goto b
	}
	if 2147483640 < uint32(l) {
		af = l
		goto b
	}
	aK = Fn1865(m, l)
	a = m.M
	if aK == 0 {
		goto n
	}
	g = aK + V
	if W == 0 {
		goto q
	}
	base.MemoryFill(m, g, int32(255), W)
q:
	y = -1
	s = r + y
	if uint32(r) < 9 {
		goto r
	}
	aL = int32(uint32(r)>>3) * 7
s:
	if p == 0 {
		goto t
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int64)(unsafe.Add(a, uint32(z)))
	aM = b + 48
	X = 0
	Y = z
	al = (cJ ^ -1) & -9187201950435737472
	aN = p
u:
	if al != 0 {
		aa = X
		aS = Y
		G = al
		goto v
	}
	aO = X
	aP = Y
w:
	aQ = 8
	aR = aO + aQ
	Z = aP + aQ
	cK = *(*int64)(unsafe.Add(a, uint32(Z)))
	bJ = -9187201950435737472
	bK = cK & bJ
	if bK == bJ {
		aO = aR
		aP = Z
		goto w
	}
	aa = aR
	aS = Z
	G = bK ^ -9187201950435737472
v:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(aM))) = am
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b))) = ak ^ 8317987319222330741
	aT = int32(uint32(base.I32_wrap_i64(base.I64_ctz(G)))>>3) + aa
	cv = *(*int32)(unsafe.Add(a, uint32(z-aT<<2+-4)))
	Fn305(m, cv, b)
	a = m.M
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bL = cL<<56 | cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bM = bL ^ cN
	H = 16
	cO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bN = bM + cO
	bO = base.I64_rotl(bM, H) ^ bN
	I = 21
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cP = *(*int64)(unsafe.Add(a, uint32(b)))
	bQ = bP + cP
	o = 32
	bR = bO + base.I64_rotl(bQ, o)
	bS = base.I64_rotl(bO, I) ^ bR
	J = 13
	bT = base.I64_rotl(bP, J) ^ bQ
	bU = bN + bT
	bV = bS + (base.I64_rotl(bU, o) ^ 255)
	bW = base.I64_rotl(bS, H) ^ bV
	K = 17
	bX = bU ^ base.I64_rotl(bT, K)
	bY = bR ^ bL + bX
	bZ = bW + base.I64_rotl(bY, o)
	b0 = base.I64_rotl(bW, I) ^ bZ
	b1 = bY ^ base.I64_rotl(bX, J)
	b2 = b1 + bV
	b3 = b0 + base.I64_rotl(b2, o)
	b4 = base.I64_rotl(b0, H) ^ b3
	b5 = b2 ^ base.I64_rotl(b1, K)
	b6 = b5 + bZ
	b7 = b4 + base.I64_rotl(b6, o)
	b8 = base.I64_rotl(b4, I) ^ b7
	b9 = base.I64_rotl(b5, J) ^ b6
	ca = b9 + b3
	cb = b8 + base.I64_rotl(ca, o)
	cc = base.I64_rotl(b9, K) ^ ca
	cd = base.I64_rotl(cc, J) ^ (cc + b7)
	ce = cd + cb
	aU = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(b8, H)^cb, I) ^ base.I64_rotl(cd, K) ^ int64(uint64(ce)>>(uint(o)%64)) ^ ce)
	ab = s & aU
	cQ = *(*int64)(unsafe.Add(a, uint32(g+ab)))
	cf = cQ & -9187201950435737472
	if cf != am {
		aW = ab
		ch = cf
		goto x
	}
	aV = ab
	ac = 8
y:
	ad = (aV + ac) & s
	cR = *(*int64)(unsafe.Add(a, uint32(g+ad)))
	cg = cR & -9187201950435737472
	if cg == 0 {
		aV = ad
		ac = ac + 8
		goto y
	}
	aW = ad
	ch = cg
x:
	aX = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ch)))>>3) + aW) & s
	cw = int32(*(*int8)(unsafe.Add(a, uint32(g+aX))))
	if cw < 0 {
		A = aX
		goto z
	}
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	A = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cS&-9187201950435737472))) >> 3)
z:
	aY = int32(uint32(aU) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(g+(A+-8)&s+8))) = uint8(aY)
	ae = -1
	aZ = 2
	cx = *(*int32)(unsafe.Add(a, uint32(z+(aT^ae)<<(uint(aZ)%32))))
	*(*int32)(unsafe.Add(a, uint32(g+(A^ae)<<(uint(aZ)%32)))) = cx
	a0 = aN + ae
	if a0 != 0 {
		X = aa
		Y = aS
		al = (G + -1) & G
		aN = a0
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL - p
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if d == 0 {
		t = B
		u = y
		goto a
	}
	a1 = (d<<2 + 11) & -8
	if d+a1 == -9 {
		t = B
		u = y
		goto a
	}
	Fn1868(m, B-a1)
	a = m.M
	t = B
	u = y
	goto a
A:
	aH = 4
	aI = 8
	if uint32(f) < uint32(aH) {
		goto B
	}
	aJ = f&aI + aI
C:
	r = aJ
	goto e
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = 0
	L = an + base.B2i32(k&7 != ap)
	if L == 1 {
		au = ap
		goto D
	}
	N = 0
	aq = L & 1073741822
E:
	O = c + N
	a5 = *(*int64)(unsafe.Add(a, uint32(O)))
	a6 = -1
	a7 = 7
	a8 = 72340172838076673
	a9 = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(O))) = int64(uint64(a5^a6)>>(uint(a7)%64))&a8 + (a5 | a9)
	ar = O + 8
	ba = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = int64(uint64(ba^a6)>>(uint(a7)%64))&a8 + (ba | a9)
	as = N + 16
	at = aq + -2
	if at != 0 {
		N = as
		aq = at
		goto E
	}
	if L&1 == 0 {
		goto F
	}
	au = as
D:
	av = c + au
	bb = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = int64(uint64(bb^-1)>>7)&72340172838076673 + (bb | 9187201950435737471)
F:
	if uint32(k) < 8 {
		goto G
	}
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+k))) = cA
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	aw = b + 48
	e = 0
H:
	P = c + e
	co = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if co != 128 {
		goto c
	}
	ax = 2
	Q = c + (e^-1)<<(uint(ax)%32)
I:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = ai
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b))) = ah ^ 8317987319222330741
	cp = *(*int32)(unsafe.Add(a, uint32(c-e<<(uint(ax)%32)+-4)))
	Fn305(m, cp, b)
	a = m.M
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bc = cB<<56 | cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bd = bc ^ cD
	C = 16
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	be = bd + cE
	bf = base.I64_rotl(bd, C) ^ be
	D = 21
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cF = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = bg + cF
	n = 32
	bi = bf + base.I64_rotl(bh, n)
	bj = base.I64_rotl(bf, D) ^ bi
	E = 13
	bk = base.I64_rotl(bg, E) ^ bh
	bl = be + bk
	bm = bj + (base.I64_rotl(bl, n) ^ 255)
	bn = base.I64_rotl(bj, C) ^ bm
	F = 17
	bo = bl ^ base.I64_rotl(bk, F)
	bp = bi ^ bc + bo
	bq = bn + base.I64_rotl(bp, n)
	br = base.I64_rotl(bn, D) ^ bq
	bs = bp ^ base.I64_rotl(bo, E)
	bt = bs + bm
	bu = br + base.I64_rotl(bt, n)
	bv = base.I64_rotl(br, C) ^ bu
	bw = bt ^ base.I64_rotl(bs, F)
	bx = bw + bq
	by = bv + base.I64_rotl(bx, n)
	bz = base.I64_rotl(bv, D) ^ by
	bA = base.I64_rotl(bw, E) ^ bx
	bB = bA + bu
	bC = bz + base.I64_rotl(bB, n)
	bD = base.I64_rotl(bA, F) ^ bB
	bE = base.I64_rotl(bD, E) ^ (bD + by)
	bF = bE + bC
	R = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(bz, C)^bC, D) ^ base.I64_rotl(bE, F) ^ int64(uint64(bF)>>(uint(n)%64)) ^ bF)
	v = d & R
	cG = *(*int64)(unsafe.Add(a, uint32(c+v)))
	bG = cG & -9187201950435737472
	if bG != ai {
		az = v
		bI = bG
		goto J
	}
	ay = v
	S = 8
K:
	T = (ay + S) & d
	cH = *(*int64)(unsafe.Add(a, uint32(c+T)))
	bH = cH & -9187201950435737472
	if bH == 0 {
		ay = T
		S = S + 8
		goto K
	}
	az = T
	bI = bH
J:
	aA = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bI)))>>3) + az) & d
	cq = int32(*(*int8)(unsafe.Add(a, uint32(c+aA))))
	if cq < 0 {
		w = aA
		goto L
	}
	cI = *(*int64)(unsafe.Add(a, uint32(c)))
	w = int32(uint32(base.I32_wrap_i64(base.I64_ctz(cI&-9187201950435737472))) >> 3)
L:
	if uint32((w-v^(e-v))&d) < 8 {
		goto M
	}
	aB = c + w
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(c+(w+-8)&d+8))) = uint8(aC)
	U = c + (w^-1)<<2
	if cr == 255 {
		goto N
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	*(*int32)(unsafe.Add(a, uint32(U))) = cs
	goto I
j:
	ao = x + 1
	if uint32(ao) < uint32(q) {
		goto O
	}
	f = ao
P:
	if uint32(f) < 15 {
		goto A
	}
	if 536870911 < uint32(f) {
		goto Q
	}
	cl = base.I32_div_u_s(f<<3, int32(7))
	if 469762048 < uint32(f) {
		af = f
		goto b
	}
	r = int32(1) << (uint(32-base.I32_clz(cl+-1)) % 32)
	goto e
g:
	if l4 == 0 {
		a2 = q
		goto d
	}
	cj = m.G0
	h = cj - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1076484
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn1631(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = d
	goto i
O:
	f = q
	goto P
Q:
	if l4 == 0 {
		a2 = f
		goto d
	}
	cm = m.G0
	i = cm - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1076484
	cn = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn1631(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, c+8, c, k)
	goto f
R:
	aF = e
	aG = x
	goto l
c:
	if e != d {
		e = e + 1
		goto H
	}
	goto R
N:
	aE = 255
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(c+(e+-8)&d+8))) = uint8(aE)
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	goto c
M:
	aD = int32(uint32(R) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(c+(e+-8)&d+8))) = uint8(aD)
	goto c
B:
	aJ = aH
	goto C
r:
	aL = s
	goto s
p:
	cy = m.G0
	j = cy - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1076484
	cz = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cz)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1076512
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn1631(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn1632(m, l, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Aw, b, fF, c, j5, j6, Ax, Ay, j7, j8, t, u, Az, cD, bx, AA int32
	var cE, as, cF, by, j9, cG, ka, fG, fH, cH, kb, at, cI, v, w, AB int32
	var cJ, bz, AC, cK, au, cL, bA, kc, cM, kd, fI, fJ, cN, ke, av, cO int32
	var x, y, AD, cP, bB, AE, cQ, aw, cR, bC, kf, cS, kg, fK, fL, cT int32
	var kh, ax, cU, z, A, AF, cV, bD, AG, cW, ay, cX, bE, ki, cY, kj int32
	var fM, fN, cZ, kk, az, c0, B, C, AH, c1, bF, AI, c2, aA, c3, bG int32
	var kl, c4, km, fO, fP, c5, kn, aB, c6, ko, AJ, AK, n, o, AL, c7 int32
	var bH, AM, c8, aC, c9, bI, kp, da, kq, fQ, fR, db, kr, aD, dc, AN int32
	var D, E, AO, dd, bJ, AP, de, aE, df, bK, ks, dg, kt, fS, fT, dh int32
	var ku, aF, di, p, F, AQ, dj, bL, AR, dk, aG, dl, bM, kv, dm, kw int32
	var fU, fV, dn, kx, aH, do, h, j, dp, AS, ky, bN, bO, G, fW, kz int32
	var AT, AU, AV, AW, dq, AX, kA, kB, kC, fX, fY, fZ, f0, kD, kE, AY int32
	var dr, AZ, A0, A1, A2, A3, kF, A4, A5, A6, kG, A7, kH, f1, A8, kI int32
	var f2, A9, kJ, kK, kL, kM, kN, kO, kP, ds, kQ, kR, kS, f3, kT, kU int32
	var aI, kV, f4, kW, Ba, kX, Bb, kY, Bc, kZ, f5, Bd, k0, f6, k1, f7 int32
	var f8, dt, aJ, k2, Be, k3, k4, Bf, k5, k6, Bg, k7, k8, Bh, k9, la int32
	var Bi, lb, Bj, H, Bk, du, bP, Bl, dv, aK, dw, bQ, lc, dx, ld, f9 int32
	var ga, dy, le, aL, dz, Bm, I, J, Bn, dA, bR, Bo, dB, aM, dC, bS int32
	var lf, dD, lg, gb, gc, dE, lh, aN, dF, Bp, Bq, Br, dG, gd, Bs, li int32
	var Bt, Bu, lj, Bv, Bw, lk, ll, lm, Bx, ln, K, L, By, dH, bT, Bz int32
	var dI, aO, dJ, bU, lo, dK, lp, ge, gf, dL, lq, aP, dM, N, O, BA int32
	var dN, bV, BB, dO, aQ, dP, bW, lr, dQ, ls, gg, gh, dR, lt, aR, dS int32
	var BC, BD, l, lu, P, Q, BE, dT, bX, BF, dU, aS, dV, bY, lv, dW int32
	var lw, gi, gj, dX, lx, aT, dY, ly, R, S, BG, dZ, bZ, BH, d0, aU int32
	var d1, b0, lz, d2, lA, gk, gl, d3, lB, aV, d4, T, lC, U, V, BI int32
	var d5, b1, BJ, d6, aW, d7, b2, lD, d8, lE, gm, gn, d9, lF, aX, ea int32
	var W, BK, eb, b3, BL, ec, aY, ed, b4, lG, ee, lH, gp, gq, ef, lI int32
	var aZ, eg, lJ, X, Y, BM, eh, b5, BN, ei, a0, ej, b6, lK, ek, lL int32
	var gr, gs, el, lM, a1, em, Z, aa, BO, en, b7, BP, eo, a2, ep, b8 int32
	var lN, eq, lO, gt, gu, er, lP, a3, es, lQ, BQ, BR, q, r, BS, et int32
	var b9, BT, eu, a4, ev, ca, lR, ew, lS, gv, gw, ex, lT, a5, ey, BU int32
	var ab, ac, BV, ez, cb, BW, eA, a6, eB, cc, lU, eC, lV, gx, gy, eD int32
	var lW, a7, eE, BX, s, BY, ad, ae, BZ, eF, cd, B0, eG, a8, eH, ce int32
	var lX, eI, lY, gz, gA, eJ, lZ, a9, eK, i, k, eL, B1, l2, cf, cg int32
	var af, gB, l3, B2, B3, B4, B5, eM, B6, l4, l5, l6, gC, gD, gE, gF int32
	var l7, l8, B7, eN, B8, B9, Ca, Cb, Cc, l9, Cd, Ce, Cf, ma, Cg, mb int32
	var gG, Ch, mc, gH, Ci, md, me, mf, mg, mh, mi, mj, eO, mk, ml, mm int32
	var gI, mn, mo, ba, mp, gJ, mq, Cj, mr, Ck, ms, Cl, mt, gK, Cm, mu int32
	var gL, mv, gM, gN, eP, bb, mw, Cn, mx, my, Co, mz, mA, Cp, mB, mC int32
	var Cq, mD, mE, Cr, mF, ag, ah, Cs, eQ, ch, Ct, eR, bc, eS, ci, mG int32
	var eT, mH, gO, gP, eU, mI, bd, eV, Cu, mJ, eW, Cv, d, Cw, cj, Cx int32
	var eX, mK, Cy, be, mL, mM, mN, mO, gQ, mP, Cz, eY, mQ, gR, gS, gT int32
	var CA, CB, mR, CC, CD, gU, mS, mT, mU, CE, ck, gV, mV, e, CF, cl int32
	var CG, eZ, mW, CH, bf, mX, mY, mZ, m0, gW, m1, CI, e0, m2, gX, gY int32
	var gZ, CJ, CK, m3, CL, CM, g0, m4, m5, m6, CN, cm, CO, CP, ai, aj int32
	var CQ, e1, cn, CR, e2, bg, e3, co, m7, e4, m8, g1, g2, e5, m9, bh int32
	var e6, ak, al, CS, e7, cp, CT, e8, bi, e9, cq, na, fa, nb, g3, g4 int32
	var fb, nc, bj, fc, am, an, CU, fd, cr, CV, fe, bk, ff, cs, nd, fg int32
	var ne, g5, g6, fh, nf, bl, fi, CW, ng, fj, CX, f, CY, ct, CZ, fk int32
	var nh, C0, bm, ni, nj, nk, nl, g7, nm, C1, fl, nn, g8, g9, ha, C2 int32
	var C3, no, C4, C5, hb, np, nq, nr, C6, cu, bn, ns, C7, C8, fm, bo int32
	var nt, nu, nv, nw, bp, nx, ny, C9, Da, Db, Dc, fn, fo, hc, hd, he int32
	var nz, nA, nB, nC, nD, nE, hf, nF, nG, nH, Dd, nI, nJ, cv, cw, bq int32
	var nK, hg, nL, nM, nN, De, nO, nP, nQ, hh, br, nR, fp, Df, fq, Dg int32
	var Dh, Di, nS, nT, hi, g, Dj, cx, Dk, fr, nU, Dl, bs, nV, nW, nX int32
	var nY, hj, nZ, Dm, fs, n0, hk, hl, hm, Dn, Do, n1, Dp, Dq, hn, n2 int32
	var n3, n4, Dr, cy, Ds, Dt, ao, ap, Du, ft, cz, Dv, fu, bt, fv, cA int32
	var n5, fw, n6, ho, hp, fx, n7, bu, fy, aq, ar, Dw, fz, cB, Dx, fA int32
	var bv, fB, cC, n8, fC, n9, hq, hr, fD, oa, bw, fE int32
	var Dy, hs, Dz, ht, DA, ob, DB, hu, DC, DD, oc, od, oe, DE, of, og int64
	var oh, oi, oj, ok, DF, DG, DH, DI, hv, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, oz, oA, DJ, hw, DK, hx, DL, oB, DM int64
	var hy, DN, hz, DO, oC, DP, hA, DQ, DR, oD, oE, oF, DS, oG, oH, oI int64
	var oJ, oK, oL, DT, DU, DV, DW, hB, oM, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, DX, hC, DY, hD, DZ, o2, D0, hE int64
	var D1, hF, D2, o3, D3, hG, D4, D5, o4, o5, o6, D6, o7, o8, o9, pa int64
	var pb, pc, D7, D8, D9, Ea, hH, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, po, pp, pq, pr, ps, Eb, hI, Ec, hJ, Ed, pt, Ee, hK, Ef int64
	var hL, Eg, pu, Eh, hM, Ei, Ej, pv, pw, px, Ek, py, pz, pA, pB, pC int64
	var pD, El, Em, En, Eo, hN, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN int64
	var pO, pP, pQ, pR, pS, pT, Ep, hO, Eq, hP, Er, pU, Es, hQ, Et, hR int64
	var Eu, pV, Ev, hS, Ew, Ex, pW, pX, pY, Ey, pZ, p0, p1, p2, p3, p4 int64
	var Ez, EA, EB, EC, hT, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf int64
	var qg, qh, qi, qj, qk, ED, hU, EE, hV, EF, ql, EG, hW, EH, hX, EI int64
	var qm, EJ, hY, EK, EL, qn, qo, qp, EM, qq, qr, qs, qt, qu, qv, EN int64
	var EO, EP, EQ, hZ, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int64
	var qI, qJ, qK, qL, ER, h0, ES, h1, ET, qM, EU, h2, EV, h3, EW, qN int64
	var EX, h4, EY, EZ, qO, qP, qQ, E0, qR, qS, qT, qU, qV, qW, E1, E2 int64
	var E3, E4, h5, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9 int64
	var ra, rb, rc, E5, h6, E6, h7, E7, rd, E8, h8, E9, h9, Fa, re, Fb int64
	var ia, Fc, Fd, rf, rg, rh, Fe, ri, rj, rk, rl, rm, rn, Ff, Fg, Fh int64
	var Fi, ib, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int64
	var rC, rD, Fj, ic, Fk, id, Fl, rE, rF, Fm, ie, Fn, ig, Fo, rG, Fp int64
	var ih, Fq, Fr, rH, rI, rJ, Fs, rK, rL, rM, rN, rO, rP, Ft, Fu, Fv int64
	var Fw, ii, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3 int64
	var r4, r5, Fx, ij, Fy, ik, Fz, r6, FA, il, FB, im, FC, r7, FD, in int64
	var FE, FF, r8, r9, sa, FG, sb, sc, sd, se, sf, sg, FH, FI, FJ, FK int64
	var io, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int64
	var sw, FL, ip, FM, iq, FN, sx, FO, FP, FQ, FR, sy, sz, sA, sB, FS int64
	var sC, sD, sE, sF, sG, sH, sI, FT, ir, FU, is, FV, sJ, FW, it, FX int64
	var FY, sK, sL, sM, FZ, sN, sO, sP, sQ, sR, sS, F0, F1, F2, F3, iu int64
	var sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8 int64
	var F4, iv, F5, iw, F6, s9, F7, ix, F8, iy, F9, ta, Ga, iz, Gb, Gc int64
	var tb, tc, td, Gd, te, tf, tg, th, ti, tj, Ge, Gf, Gg, Gh, iA, tk int64
	var tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, Gi int64
	var iB, Gj, iC, Gk, tA, tB, Gl, iD, Gm, iE, Gn, tC, Go, iF, Gp, Gq int64
	var tD, tE, tF, Gr, tG, tH, tI, tJ, tK, tL, Gs, Gt, Gu, Gv, iG, tM int64
	var tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, Gw int64
	var iH, Gx, iI, Gy, t2, Gz, iJ, GA, iK, GB, t3, GC, iL, GD, GE, t4 int64
	var t5, t6, GF, t7, t8, t9, ua, ub, uc, GG, GH, GI, GJ, iM, ud, ue int64
	var uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, GK, iN int64
	var GL, iO, GM, ut, GN, iP, GO, iQ, GP, uu, GQ, iR, GR, GS, uv, uw int64
	var ux, GT, uy, uz, uA, uB, uC, uD, GU, GV, GW, GX, iS, uE, uF, uG int64
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, GY, iT, GZ int64
	var iU, G1, uU, G2, iV, G3, iW, G4, uV, G5, iX, G6, G7, uW, uX, uY int64
	var G8, uZ, u0, u1, u2, u3, u4, G9, Ha, Hb, Hc, iY, u5, u6, u7, u8 int64
	var u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, Hd, iZ, He, i0 int64
	var Hf, vl, Hg, i1, Hh, i2, Hi, vm, Hj, i3, Hk, Hl, vn, vo, vp, Hm int64
	var vq, vr, vs, vt, vu, vv, Hn, Ho, Hp, Hq, i4, vw, vx, vy, vz, vA int64
	var vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, Hr, i5, Hs, i6, Ht int64
	var vM, Hu, i7, Hv, i8, Hw, vN, Hx, i9, Hy, Hz, vO, vP, vQ, HA, vR int64
	var vS, vT, vU, vV, vW, HB, HC, HD, HE, ja, vX, vY, vZ, v0, v1, v2 int64
	var v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, HF, jb, HG, jc, HH, wd int64
	var HI, jd, HJ, je, HK, we, HL, jf, HM, HN, wf, wg, wh, HO, wi, wj int64
	var wk, wl, wm, wn, HP, HQ, HR, HS, jg, wo, wp, wq, wr, ws, wt, wu int64
	var wv, ww, wx, wy, wz, wA, wB, wC, wD, HT, jh, HU, ji, HV, wE, HW int64
	var jj, HX, jk, HY, wF, HZ, jl, H0, H1, wG, wH, wI, H2, wJ, wK, wL int64
	var wM, wN, wO, H3, H4, H5, H6, jm, wP, wQ, wR, wS, wT, wU, wV, wW int64
	var wX, wY, wZ, w0, w1, w2, w3, w4, H7, jn, H8, jo, H9, w5, Ia, jp int64
	var Ib, jq, Ic, w6, Id, jr, Ie, If, w7, w8, w9, Ig, xa, xb, xc, xd int64
	var xe, xf, Ih, Ii, Ij, Ik, js, xg, xh, xi, xj, xk, xl, xm, xn, xo int64
	var xp, xq, xr, xs, xt, xu, xv, Il, jt, Im, ju, In, xw, xx, Io, jv int64
	var Ip, jw, Iq, xy, Ir, jx, Is, It, xz, xA, xB, Iu, xC, xD, xE, xF int64
	var xG, xH, Iv, Iw, Ix, Iy, jy, xI, xJ, xK, xL, xM, xN, xO, xP, xQ int64
	var xR, xS, xT, xU, xV, xW, xX, Iz, jz, IA, jA, IB, xY, xZ, x0, x1 int64
	var x2, IC, x3, x4, x5, x6, x7, x8, x9, ID, jB, IE, jC, IF, ya, IG int64
	var jD, IH, II, yb, yc, yd, IJ, ye, yf, yg, yh, yi, yj, IK, IL, IM int64
	var IN, jE, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv, yw, yx int64
	var yy, yz, IO, jF, IP, jG, IQ, yA, IR, jH, IS, jI, IT, yB, IU, jJ int64
	var IV, IW, yC, yD, yE, IX, yF, yG, yH, yI, yJ, yK, IY, IZ, I0, I1 int64
	var jK, yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ int64
	var y0, I2, jL, I3, jM, I4, y1, I5, jN, I6, jO, I7, y2, I8, jP, I9 int64
	var Ja, y3, y4, y5, Jb, y6, y7, y8, y9, za, zb, Jc, Jd, Je, Jf, jQ int64
	var zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr int64
	var Jg, jR, Jh, jS, Ji, zs, zt, zu, zv, zw, Jj, zx, zy, zz, zA, zB int64
	var zC, zD, Jk, jT, Jl, jU, Jm, zE, Jn, jV, Jo, Jp, zF, zG, zH, Jq int64
	var zI, zJ, zK, zL, zM, zN, Jr, Js, Jt, Ju, jW, zO, zP, zQ, zR, zS int64
	var zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, Jv, jX, Jw, jY, Jx int64
	var z4, Jy, jZ, Jz, j0, JA, z5, JB, j1, JC, JD, z6, z7, z8, JE, z9 int64
	var Aa, Ab, Ac, Ad, Ae, JF, JG, JH, JI, j2, Af, Ag, Ah, Ai, Aj, Ak int64
	var Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, JJ, j3, JK, j4, JL, Av int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AA, AC, AE, AG, AI, AM, AP, AR, Bl, Bo, Bz, BB, BF, BH, BJ, BL
	_, _, _, _, _, _, _, _, _, _, _ = BN, BP, BT, BW, B0, Ct, CR, CT, CV, Dv, Dx
	Aw = m.G0
	b = Aw - 128
	m.G0 = b
	fF = l0
A:
	c = *(*int32)(unsafe.Add(a, uint32(fF)))
	j5 = c & 7
	if j5 == 0 {
		goto B
	}
	switch j5 + -1 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	j7 = c >> 31
	j8 = c >> 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	t = b + 56
	u = 4
	Az = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Az + u
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if cD != 0 {
		goto G
	}
	by = 0
H:
	j9 = u - by
	cG = j9 & 7
	ka = j9 & -8
	if uint32(ka) <= uint32(by) {
		cH = by
		goto I
	}
	DF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	DG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	DH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	DI = *(*int64)(unsafe.Add(a, uint32(l1)))
	fG = by
	hv = DG
	ol = DF
	om = DH
	on = DI
J:
	oo = *(*int64)(unsafe.Add(a, uint32(t+fG)))
	op = oo ^ om
	oq = op + ol
	or = on + hv
	os = or ^ base.I64_rotl(hv, int64(13))
	ot = oq + os
	ou = ot ^ base.I64_rotl(os, int64(17))
	ov = oq ^ base.I64_rotl(op, int64(16))
	ow = 32
	ox = ov + base.I64_rotl(or, ow)
	oy = base.I64_rotl(ov, int64(21)) ^ ox
	oz = base.I64_rotl(ot, ow)
	oA = ox ^ oo
	fH = fG + 8
	if uint32(fH) < uint32(ka) {
		fG = fH
		hv = ou
		ol = oz
		om = oy
		on = oA
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ou
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = oy
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oz
	*(*int64)(unsafe.Add(a, uint32(l1))) = oA
	cH = fH
I:
	kb = 4
	if uint32(kb) <= uint32(cG) {
		goto K
	}
	at = 0
	hw = 0
L:
	if uint32(cG) <= uint32(at|1) {
		cI = at
		hx = hw
		goto M
	}
	DK = int64(*(*uint16)(unsafe.Add(a, uint32(t+cH+at))))
	cI = at | 2
	hx = DK<<(uint(base.I64_extend_i32_u(at<<3))%64) | hw
M:
	if uint32(cG) <= uint32(cI) {
		oB = hx
		goto N
	}
	DL = int64(*(*uint8)(unsafe.Add(a, uint32(t+(cI+cH)))))
	oB = DL<<(uint(base.I64_extend_i32_u(cI<<3))%64) | hx
N:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = oB
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cG
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	v = b + 56
	w = 8
	AB = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AB + w
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if cJ != 0 {
		goto P
	}
	bA = 0
Q:
	kc = w - bA
	cM = kc & 7
	kd = kc & -8
	if uint32(kd) <= uint32(bA) {
		cN = bA
		goto R
	}
	DT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	DU = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	DV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	DW = *(*int64)(unsafe.Add(a, uint32(l1)))
	fI = bA
	hB = DU
	oM = DT
	oN = DV
	oO = DW
S:
	oP = *(*int64)(unsafe.Add(a, uint32(v+fI)))
	oQ = oP ^ oN
	oR = oQ + oM
	oS = oO + hB
	oT = oS ^ base.I64_rotl(hB, int64(13))
	oU = oR + oT
	oV = oU ^ base.I64_rotl(oT, int64(17))
	oW = oR ^ base.I64_rotl(oQ, int64(16))
	oX = 32
	oY = oW + base.I64_rotl(oS, oX)
	oZ = base.I64_rotl(oW, int64(21)) ^ oY
	o0 = base.I64_rotl(oU, oX)
	o1 = oY ^ oP
	fJ = fI + 8
	if uint32(fJ) < uint32(kd) {
		fI = fJ
		hB = oV
		oM = o0
		oN = oZ
		oO = o1
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = oV
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = oZ
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o0
	*(*int64)(unsafe.Add(a, uint32(l1))) = o1
	cN = fJ
R:
	ke = 4
	if uint32(ke) <= uint32(cM) {
		goto T
	}
	av = 0
	hC = 0
U:
	if uint32(cM) <= uint32(av|1) {
		cO = av
		hD = hC
		goto V
	}
	DY = int64(*(*uint16)(unsafe.Add(a, uint32(v+cN+av))))
	cO = av | 2
	hD = DY<<(uint(base.I64_extend_i32_u(av<<3))%64) | hC
V:
	if uint32(cM) <= uint32(cO) {
		o2 = hD
		goto W
	}
	DZ = int64(*(*uint8)(unsafe.Add(a, uint32(v+(cO+cN)))))
	o2 = DZ<<(uint(base.I64_extend_i32_u(cO<<3))%64) | hD
W:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = o2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cM
a:
	m.G0 = b + 128
	return
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	am = b + 56
	an = 4
	CU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = CU + an
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if fd != 0 {
		goto aa
	}
	cs = 0
ab:
	nd = an - cs
	fg = nd & 7
	ne = nd & -8
	if uint32(ne) <= uint32(cs) {
		fh = cs
		goto ac
	}
	Jc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Jd = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Je = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	g5 = cs
	jQ = Jd
	zc = Jc
	zd = Je
	ze = Jf
ad:
	zf = *(*int64)(unsafe.Add(a, uint32(am+g5)))
	zg = zf ^ zd
	zh = zg + zc
	zi = ze + jQ
	zj = zi ^ base.I64_rotl(jQ, int64(13))
	zk = zh + zj
	zl = zk ^ base.I64_rotl(zj, int64(17))
	zm = zh ^ base.I64_rotl(zg, int64(16))
	zn = 32
	zo = zm + base.I64_rotl(zi, zn)
	zp = base.I64_rotl(zm, int64(21)) ^ zo
	zq = base.I64_rotl(zk, zn)
	zr = zo ^ zf
	g6 = g5 + 8
	if uint32(g6) < uint32(ne) {
		g5 = g6
		jQ = zl
		zc = zq
		zd = zp
		ze = zr
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = zl
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = zp
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = zq
	*(*int64)(unsafe.Add(a, uint32(l1))) = zr
	fh = g6
ac:
	nf = 4
	if uint32(nf) <= uint32(fg) {
		goto ae
	}
	bl = 0
	jR = 0
af:
	if uint32(fg) <= uint32(bl|1) {
		fi = bl
		jS = jR
		goto ag
	}
	Jh = int64(*(*uint16)(unsafe.Add(a, uint32(am+fh+bl))))
	fi = bl | 2
	jS = Jh<<(uint(base.I64_extend_i32_u(bl<<3))%64) | jR
ag:
	if uint32(fg) <= uint32(fi) {
		zs = jS
		goto ah
	}
	Ji = int64(*(*uint8)(unsafe.Add(a, uint32(am+(fi+fh)))))
	zs = Ji<<(uint(base.I64_extend_i32_u(fi<<3))%64) | jS
ah:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = zs
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fg
ai:
	CW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = Fn1865(m, 56)
	a = m.M
	if fj == 0 {
		goto Y
	}
	CX = *(*int32)(unsafe.Add(a, uint32(ng)+776))
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = CX
	*(*int32)(unsafe.Add(a, uint32(fj))) = ng + 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	f = b + 56
	CY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ct = CY
aj:
	if ct == 0 {
		goto m
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ct == CZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ct + 16
	nr = ct
al:
	C6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C6 + -1
	cu = nr
f:
	if cu != 0 {
		goto am
	}
	zt = 0
	zC = zt
	zD = zt
an:
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ds != 0 {
		Dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, Dt)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = zD
	ao = b + 56
	ap = 8
	Du = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Du + ap
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ft != 0 {
		goto ao
	}
	cA = 0
ap:
	n5 = ap - cA
	fw = n5 & 7
	n6 = n5 & -8
	if uint32(n6) <= uint32(cA) {
		fx = cA
		goto aq
	}
	Jr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Js = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Jt = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Ju = *(*int64)(unsafe.Add(a, uint32(l1)))
	ho = cA
	jW = Js
	zO = Jr
	zP = Jt
	zQ = Ju
ar:
	zR = *(*int64)(unsafe.Add(a, uint32(ao+ho)))
	zS = zR ^ zP
	zT = zS + zO
	zU = zQ + jW
	zV = zU ^ base.I64_rotl(jW, int64(13))
	zW = zT + zV
	zX = zW ^ base.I64_rotl(zV, int64(17))
	zY = zT ^ base.I64_rotl(zS, int64(16))
	zZ = 32
	z0 = zY + base.I64_rotl(zU, zZ)
	z1 = base.I64_rotl(zY, int64(21)) ^ z0
	z2 = base.I64_rotl(zW, zZ)
	z3 = z0 ^ zR
	hp = ho + 8
	if uint32(hp) < uint32(n6) {
		ho = hp
		jW = zX
		zO = z2
		zP = z1
		zQ = z3
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = zX
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = z1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = z2
	*(*int64)(unsafe.Add(a, uint32(l1))) = z3
	fx = hp
aq:
	n7 = 4
	if uint32(n7) <= uint32(fw) {
		goto as
	}
	bu = 0
	jX = 0
at:
	if uint32(fw) <= uint32(bu|1) {
		fy = bu
		jY = jX
		goto au
	}
	Jw = int64(*(*uint16)(unsafe.Add(a, uint32(ao+fx+bu))))
	fy = bu | 2
	jY = Jw<<(uint(base.I64_extend_i32_u(bu<<3))%64) | jX
au:
	if uint32(fw) <= uint32(fy) {
		z4 = jY
		goto av
	}
	Jx = int64(*(*uint8)(unsafe.Add(a, uint32(ao+(fy+fx)))))
	z4 = Jx<<(uint(base.I64_extend_i32_u(fy<<3))%64) | jY
av:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = z4
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fw
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = zC
	aq = b + 56
	ar = 8
	Dw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Dw + ar
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if fz != 0 {
		goto ax
	}
	cC = 0
ay:
	n8 = ar - cC
	fC = n8 & 7
	n9 = n8 & -8
	if uint32(n9) <= uint32(cC) {
		fD = cC
		goto az
	}
	JF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	JG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	JH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	JI = *(*int64)(unsafe.Add(a, uint32(l1)))
	hq = cC
	j2 = JG
	Af = JF
	Ag = JH
	Ah = JI
aA:
	Ai = *(*int64)(unsafe.Add(a, uint32(aq+hq)))
	Aj = Ai ^ Ag
	Ak = Aj + Af
	Al = Ah + j2
	Am = Al ^ base.I64_rotl(j2, int64(13))
	An = Ak + Am
	Ao = An ^ base.I64_rotl(Am, int64(17))
	Ap = Ak ^ base.I64_rotl(Aj, int64(16))
	Aq = 32
	Ar = Ap + base.I64_rotl(Al, Aq)
	As = base.I64_rotl(Ap, int64(21)) ^ Ar
	At = base.I64_rotl(An, Aq)
	Au = Ar ^ Ai
	hr = hq + 8
	if uint32(hr) < uint32(n9) {
		hq = hr
		j2 = Ao
		Af = At
		Ag = As
		Ah = Au
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Ao
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = As
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = At
	*(*int64)(unsafe.Add(a, uint32(l1))) = Au
	fD = hr
az:
	oa = 4
	if uint32(oa) <= uint32(fC) {
		goto aB
	}
	bw = 0
	j3 = 0
aC:
	if uint32(fC) <= uint32(bw|1) {
		fE = bw
		j4 = j3
		goto aD
	}
	JK = int64(*(*uint16)(unsafe.Add(a, uint32(aq+fD+bw))))
	fE = bw | 2
	j4 = JK<<(uint(base.I64_extend_i32_u(bw<<3))%64) | j3
aD:
	if uint32(fC) <= uint32(fE) {
		Av = j4
		goto aE
	}
	JL = int64(*(*uint8)(unsafe.Add(a, uint32(aq+(fE+fD)))))
	Av = JL<<(uint(base.I64_extend_i32_u(fE<<3))%64) | j4
aE:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = Av
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fC
aF:
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6
	ag = b + 56
	ah = 4
	Cs = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Cs + ah
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if eQ != 0 {
		goto aH
	}
	ci = 0
aI:
	mG = ah - ci
	eT = mG & 7
	mH = mG & -8
	if uint32(mH) <= uint32(ci) {
		eU = ci
		goto aJ
	}
	Iv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Iw = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Ix = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Iy = *(*int64)(unsafe.Add(a, uint32(l1)))
	gO = ci
	jy = Iw
	xI = Iv
	xJ = Ix
	xK = Iy
aK:
	xL = *(*int64)(unsafe.Add(a, uint32(ag+gO)))
	xM = xL ^ xJ
	xN = xM + xI
	xO = xK + jy
	xP = xO ^ base.I64_rotl(jy, int64(13))
	xQ = xN + xP
	xR = xQ ^ base.I64_rotl(xP, int64(17))
	xS = xN ^ base.I64_rotl(xM, int64(16))
	xT = 32
	xU = xS + base.I64_rotl(xO, xT)
	xV = base.I64_rotl(xS, int64(21)) ^ xU
	xW = base.I64_rotl(xQ, xT)
	xX = xU ^ xL
	gP = gO + 8
	if uint32(gP) < uint32(mH) {
		gO = gP
		jy = xR
		xI = xW
		xJ = xV
		xK = xX
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = xR
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = xV
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = xW
	*(*int64)(unsafe.Add(a, uint32(l1))) = xX
	eU = gP
aJ:
	mI = 4
	if uint32(mI) <= uint32(eT) {
		goto aL
	}
	bd = 0
	jz = 0
aM:
	if uint32(eT) <= uint32(bd|1) {
		eV = bd
		jA = jz
		goto aN
	}
	IA = int64(*(*uint16)(unsafe.Add(a, uint32(ag+eU+bd))))
	eV = bd | 2
	jA = IA<<(uint(base.I64_extend_i32_u(bd<<3))%64) | jz
aN:
	if uint32(eT) <= uint32(eV) {
		xY = jA
		goto aO
	}
	IB = int64(*(*uint8)(unsafe.Add(a, uint32(ag+(eV+eU)))))
	xY = IB<<(uint(base.I64_extend_i32_u(eV<<3))%64) | jA
aO:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = xY
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eT
aP:
	Cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = Fn1865(m, 56)
	a = m.M
	if eW == 0 {
		goto aQ
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(mJ)+520))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = Cv
	*(*int32)(unsafe.Add(a, uint32(eW))) = mJ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	d = b + 56
	Cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = Cw
aR:
	if cj == 0 {
		goto n
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cj == Cx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cj + 8
	mU = cj
aT:
	CE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = CE + -1
	ck = mU
g:
	if ck != 0 {
		goto aU
	}
	xZ = 0
	x8 = xZ
	x9 = xZ
aV:
	CO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if CO != 0 {
		CP = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, CP)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x9
	ai = b + 56
	aj = 8
	CQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = CQ + aj
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e1 != 0 {
		goto aW
	}
	co = 0
aX:
	m7 = aj - co
	e4 = m7 & 7
	m8 = m7 & -8
	if uint32(m8) <= uint32(co) {
		e5 = co
		goto aY
	}
	IK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	IL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	IM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	IN = *(*int64)(unsafe.Add(a, uint32(l1)))
	g1 = co
	jE = IL
	yk = IK
	yl = IM
	ym = IN
aZ:
	yn = *(*int64)(unsafe.Add(a, uint32(ai+g1)))
	yo = yn ^ yl
	yp = yo + yk
	yq = ym + jE
	yr = yq ^ base.I64_rotl(jE, int64(13))
	ys = yp + yr
	yt = ys ^ base.I64_rotl(yr, int64(17))
	yu = yp ^ base.I64_rotl(yo, int64(16))
	yv = 32
	yw = yu + base.I64_rotl(yq, yv)
	yx = base.I64_rotl(yu, int64(21)) ^ yw
	yy = base.I64_rotl(ys, yv)
	yz = yw ^ yn
	g2 = g1 + 8
	if uint32(g2) < uint32(m8) {
		g1 = g2
		jE = yt
		yk = yy
		yl = yx
		ym = yz
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = yt
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = yx
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = yy
	*(*int64)(unsafe.Add(a, uint32(l1))) = yz
	e5 = g2
aY:
	m9 = 4
	if uint32(m9) <= uint32(e4) {
		goto a0
	}
	bh = 0
	jF = 0
a1:
	if uint32(e4) <= uint32(bh|1) {
		e6 = bh
		jG = jF
		goto a2
	}
	IP = int64(*(*uint16)(unsafe.Add(a, uint32(ai+e5+bh))))
	e6 = bh | 2
	jG = IP<<(uint(base.I64_extend_i32_u(bh<<3))%64) | jF
a2:
	if uint32(e4) <= uint32(e6) {
		yA = jG
		goto a3
	}
	IQ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+(e6+e5)))))
	yA = IQ<<(uint(base.I64_extend_i32_u(e6<<3))%64) | jG
a3:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = yA
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e4
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x8
	ak = b + 56
	al = 8
	CS = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = CS + al
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if e7 != 0 {
		goto a5
	}
	cq = 0
a6:
	na = al - cq
	fa = na & 7
	nb = na & -8
	if uint32(nb) <= uint32(cq) {
		fb = cq
		goto a7
	}
	IY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	IZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	I0 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	I1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	g3 = cq
	jK = IZ
	yL = IY
	yM = I0
	yN = I1
a8:
	yO = *(*int64)(unsafe.Add(a, uint32(ak+g3)))
	yP = yO ^ yM
	yQ = yP + yL
	yR = yN + jK
	yS = yR ^ base.I64_rotl(jK, int64(13))
	yT = yQ + yS
	yU = yT ^ base.I64_rotl(yS, int64(17))
	yV = yQ ^ base.I64_rotl(yP, int64(16))
	yW = 32
	yX = yV + base.I64_rotl(yR, yW)
	yY = base.I64_rotl(yV, int64(21)) ^ yX
	yZ = base.I64_rotl(yT, yW)
	y0 = yX ^ yO
	g4 = g3 + 8
	if uint32(g4) < uint32(nb) {
		g3 = g4
		jK = yU
		yL = yZ
		yM = yY
		yN = y0
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = yU
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = yY
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = yZ
	*(*int64)(unsafe.Add(a, uint32(l1))) = y0
	fb = g4
a7:
	nc = 4
	if uint32(nc) <= uint32(fa) {
		goto a9
	}
	bj = 0
	jL = 0
ba:
	if uint32(fa) <= uint32(bj|1) {
		fc = bj
		jM = jL
		goto bb
	}
	I3 = int64(*(*uint16)(unsafe.Add(a, uint32(ak+fb+bj))))
	fc = bj | 2
	jM = I3<<(uint(base.I64_extend_i32_u(bj<<3))%64) | jL
bb:
	if uint32(fa) <= uint32(fc) {
		y1 = jM
		goto bc
	}
	I4 = int64(*(*uint8)(unsafe.Add(a, uint32(ak+(fc+fb)))))
	y1 = I4<<(uint(base.I64_extend_i32_u(fc<<3))%64) | jM
bc:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = y1
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fa
bd:
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	ad = b + 56
	ae = 4
	BZ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BZ + ae
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if eF != 0 {
		goto bf
	}
	ce = 0
bg:
	lX = ae - ce
	eI = lX & 7
	lY = lX & -8
	if uint32(lY) <= uint32(ce) {
		eJ = ce
		goto bh
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ii = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Ij = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Ik = *(*int64)(unsafe.Add(a, uint32(l1)))
	gz = ce
	js = Ii
	xg = Ih
	xh = Ij
	xi = Ik
bi:
	xj = *(*int64)(unsafe.Add(a, uint32(ad+gz)))
	xk = xj ^ xh
	xl = xk + xg
	xm = xi + js
	xn = xm ^ base.I64_rotl(js, int64(13))
	xo = xl + xn
	xp = xo ^ base.I64_rotl(xn, int64(17))
	xq = xl ^ base.I64_rotl(xk, int64(16))
	xr = 32
	xs = xq + base.I64_rotl(xm, xr)
	xt = base.I64_rotl(xq, int64(21)) ^ xs
	xu = base.I64_rotl(xo, xr)
	xv = xs ^ xj
	gA = gz + 8
	if uint32(gA) < uint32(lY) {
		gz = gA
		js = xp
		xg = xu
		xh = xt
		xi = xv
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = xp
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = xt
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = xu
	*(*int64)(unsafe.Add(a, uint32(l1))) = xv
	eJ = gA
bh:
	lZ = 4
	if uint32(lZ) <= uint32(eI) {
		goto bj
	}
	a9 = 0
	jt = 0
bk:
	if uint32(eI) <= uint32(a9|1) {
		eK = a9
		ju = jt
		goto bl
	}
	Im = int64(*(*uint16)(unsafe.Add(a, uint32(ad+eJ+a9))))
	eK = a9 | 2
	ju = Im<<(uint(base.I64_extend_i32_u(a9<<3))%64) | jt
bl:
	if uint32(eI) <= uint32(eK) {
		xw = ju
		goto bm
	}
	In = int64(*(*uint8)(unsafe.Add(a, uint32(ad+(eK+eJ)))))
	xw = In<<(uint(base.I64_extend_i32_u(eK<<3))%64) | ju
bm:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = xw
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eI
bn:
	i = b + 56
	k = c + 8
	eL = 0
	B1 = *(*int32)(unsafe.Add(a, uint32(k)))
	switch B1 {
	default:
	case 1:
		goto bo
	case 2:
		goto bp
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l5 = k
	l6 = c + 20
	gC = B5
bq:
	mf = l5
	mg = eL
	mh = l6
	mi = 0
	mj = gC
	eO = gC
	mk = eL
	ml = eL
	mm = eL
br:
	xx = 0
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = xx
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = mg
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ml
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = eO
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = mm
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = eO
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = mf
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = mk
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = mj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = mh
	*(*int32)(unsafe.Add(a, uint32(i))) = mi
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = xx
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = eO
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(mo) <= uint32(mn) {
		eP = gI
		goto h
	}
	ba = mn
	mp = gI
	gJ = gI
	mq = mo
bs:
	if mp != 0 {
		goto bt
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(ba) < uint32(Cj) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba + 1
	eP = gJ
h:
	if eP == 0 {
		goto a
	}
	bb = b + 56
	mw = *(*int32)(unsafe.Add(a, uint32(bb)))
	Cn = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = mx
	if mx != 0 {
		goto bv
	}
	Fn245(m, bb)
	a = m.M
bv:
	my = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Co = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = Co + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = mz
	if mz != 0 {
		goto bw
	}
	Fn245(m, b+60)
	a = m.M
bw:
	mA = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	Cp = *(*int32)(unsafe.Add(a, uint32(mA)))
	mB = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = mB
	if mB != 0 {
		goto bx
	}
	Fn338(m, b+64)
	a = m.M
bx:
	mC = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Cq = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = mD
	if mD != 0 {
		goto by
	}
	Fn245(m, b+68)
	a = m.M
by:
	mE = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	Cr = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	if mF != 0 {
		goto bz
	}
	Fn245(m, b+72)
	a = m.M
bz:
	goto a
bA:
	BX = m.G0
	s = BX - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1086101
	BY = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(BY)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1086120
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn1631(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9
	Z = b + 56
	aa = 4
	BO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BO + aa
	en = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if en != 0 {
		goto bC
	}
	b8 = 0
bD:
	lN = aa - b8
	eq = lN & 7
	lO = lN & -8
	if uint32(lO) <= uint32(b8) {
		er = b8
		goto bE
	}
	HB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	HC = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	HD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	HE = *(*int64)(unsafe.Add(a, uint32(l1)))
	gt = b8
	ja = HC
	vX = HB
	vY = HD
	vZ = HE
bF:
	v0 = *(*int64)(unsafe.Add(a, uint32(Z+gt)))
	v1 = v0 ^ vY
	v2 = v1 + vX
	v3 = vZ + ja
	v4 = v3 ^ base.I64_rotl(ja, int64(13))
	v5 = v2 + v4
	v6 = v5 ^ base.I64_rotl(v4, int64(17))
	v7 = v2 ^ base.I64_rotl(v1, int64(16))
	v8 = 32
	v9 = v7 + base.I64_rotl(v3, v8)
	wa = base.I64_rotl(v7, int64(21)) ^ v9
	wb = base.I64_rotl(v5, v8)
	wc = v9 ^ v0
	gu = gt + 8
	if uint32(gu) < uint32(lO) {
		gt = gu
		ja = v6
		vX = wb
		vY = wa
		vZ = wc
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = v6
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = wa
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = wb
	*(*int64)(unsafe.Add(a, uint32(l1))) = wc
	er = gu
bE:
	lP = 4
	if uint32(lP) <= uint32(eq) {
		goto bG
	}
	a3 = 0
	jb = 0
bH:
	if uint32(eq) <= uint32(a3|1) {
		es = a3
		jc = jb
		goto bI
	}
	HG = int64(*(*uint16)(unsafe.Add(a, uint32(Z+er+a3))))
	es = a3 | 2
	jc = HG<<(uint(base.I64_extend_i32_u(a3<<3))%64) | jb
bI:
	if uint32(eq) <= uint32(es) {
		wd = jc
		goto bJ
	}
	HH = int64(*(*uint8)(unsafe.Add(a, uint32(Z+(es+er)))))
	wd = HH<<(uint(base.I64_extend_i32_u(es<<3))%64) | jc
bJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = wd
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eq
bK:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch lQ&3 + -1 {
	default:
	case 1, 2:
		goto bL
	}
	q = int32(uint32(lQ) >> 2)
	r = c + 9
bM:
	BS = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BS + q
	et = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if et != 0 {
		goto bN
	}
	ca = 0
bO:
	lR = q - ca
	ew = lR & 7
	lS = lR & -8
	if uint32(lS) <= uint32(ca) {
		ex = ca
		goto bP
	}
	HP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	HQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	HR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	HS = *(*int64)(unsafe.Add(a, uint32(l1)))
	gv = ca
	jg = HQ
	wo = HP
	wp = HR
	wq = HS
bQ:
	wr = *(*int64)(unsafe.Add(a, uint32(r+gv)))
	ws = wr ^ wp
	wt = ws + wo
	wu = wq + jg
	wv = wu ^ base.I64_rotl(jg, int64(13))
	ww = wt + wv
	wx = ww ^ base.I64_rotl(wv, int64(17))
	wy = wt ^ base.I64_rotl(ws, int64(16))
	wz = 32
	wA = wy + base.I64_rotl(wu, wz)
	wB = base.I64_rotl(wy, int64(21)) ^ wA
	wC = base.I64_rotl(ww, wz)
	wD = wA ^ wr
	gw = gv + 8
	if uint32(gw) < uint32(lS) {
		gv = gw
		jg = wx
		wo = wC
		wp = wB
		wq = wD
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = wx
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = wB
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = wC
	*(*int64)(unsafe.Add(a, uint32(l1))) = wD
	ex = gw
bP:
	lT = 4
	if uint32(lT) <= uint32(ew) {
		goto bR
	}
	a5 = 0
	jh = 0
bS:
	if uint32(ew) <= uint32(a5|1) {
		ey = a5
		ji = jh
		goto bT
	}
	HU = int64(*(*uint16)(unsafe.Add(a, uint32(r+ex+a5))))
	ey = a5 | 2
	ji = HU<<(uint(base.I64_extend_i32_u(a5<<3))%64) | jh
bT:
	if uint32(ew) <= uint32(ey) {
		wE = ji
		goto bU
	}
	HV = int64(*(*uint8)(unsafe.Add(a, uint32(r+(ey+ex)))))
	wE = HV<<(uint(base.I64_extend_i32_u(ey<<3))%64) | ji
bU:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = wE
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ew
bV:
	BU = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(BU)
	ab = b + 56
	ac = 1
	BV = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BV + ac
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ez != 0 {
		goto bW
	}
	cc = 0
bX:
	lU = ac - cc
	eC = lU & 7
	lV = lU & -8
	if uint32(lV) <= uint32(cc) {
		eD = cc
		goto bY
	}
	H3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H4 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	H5 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	H6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	gx = cc
	jm = H4
	wP = H3
	wQ = H5
	wR = H6
bZ:
	wS = *(*int64)(unsafe.Add(a, uint32(ab+gx)))
	wT = wS ^ wQ
	wU = wT + wP
	wV = wR + jm
	wW = wV ^ base.I64_rotl(jm, int64(13))
	wX = wU + wW
	wY = wX ^ base.I64_rotl(wW, int64(17))
	wZ = wU ^ base.I64_rotl(wT, int64(16))
	w0 = 32
	w1 = wZ + base.I64_rotl(wV, w0)
	w2 = base.I64_rotl(wZ, int64(21)) ^ w1
	w3 = base.I64_rotl(wX, w0)
	w4 = w1 ^ wS
	gy = gx + 8
	if uint32(gy) < uint32(lV) {
		gx = gy
		jm = wY
		wP = w3
		wQ = w2
		wR = w4
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = wY
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = w2
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w3
	*(*int64)(unsafe.Add(a, uint32(l1))) = w4
	eD = gy
bY:
	lW = 4
	if uint32(lW) <= uint32(eC) {
		goto b0
	}
	a7 = 0
	jn = 0
b1:
	if uint32(eC) <= uint32(a7|1) {
		eE = a7
		jo = jn
		goto b2
	}
	H8 = int64(*(*uint16)(unsafe.Add(a, uint32(ab+eD+a7))))
	eE = a7 | 2
	jo = H8<<(uint(base.I64_extend_i32_u(a7<<3))%64) | jn
b2:
	if uint32(eC) <= uint32(eE) {
		w5 = jo
		goto b3
	}
	H9 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+(eE+eD)))))
	w5 = H9<<(uint(base.I64_extend_i32_u(eE<<3))%64) | jo
b3:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = w5
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eC
b4:
	fF = c + 4
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lJ
	X = b + 56
	Y = 4
	BM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BM + Y
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if eh != 0 {
		goto b5
	}
	b6 = 0
b6:
	lK = Y - b6
	ek = lK & 7
	lL = lK & -8
	if uint32(lL) <= uint32(b6) {
		el = b6
		goto b7
	}
	Hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ho = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Hp = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Hq = *(*int64)(unsafe.Add(a, uint32(l1)))
	gr = b6
	i4 = Ho
	vw = Hn
	vx = Hp
	vy = Hq
b8:
	vz = *(*int64)(unsafe.Add(a, uint32(X+gr)))
	vA = vz ^ vx
	vB = vA + vw
	vC = vy + i4
	vD = vC ^ base.I64_rotl(i4, int64(13))
	vE = vB + vD
	vF = vE ^ base.I64_rotl(vD, int64(17))
	vG = vB ^ base.I64_rotl(vA, int64(16))
	vH = 32
	vI = vG + base.I64_rotl(vC, vH)
	vJ = base.I64_rotl(vG, int64(21)) ^ vI
	vK = base.I64_rotl(vE, vH)
	vL = vI ^ vz
	gs = gr + 8
	if uint32(gs) < uint32(lL) {
		gr = gs
		i4 = vF
		vw = vK
		vx = vJ
		vy = vL
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = vF
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = vJ
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = vK
	*(*int64)(unsafe.Add(a, uint32(l1))) = vL
	el = gs
b7:
	lM = 4
	if uint32(lM) <= uint32(ek) {
		goto b9
	}
	a1 = 0
	i5 = 0
ca:
	if uint32(ek) <= uint32(a1|1) {
		em = a1
		i6 = i5
		goto cb
	}
	Hs = int64(*(*uint16)(unsafe.Add(a, uint32(X+el+a1))))
	em = a1 | 2
	i6 = Hs<<(uint(base.I64_extend_i32_u(a1<<3))%64) | i5
cb:
	if uint32(ek) <= uint32(em) {
		vM = i6
		goto cc
	}
	Ht = int64(*(*uint8)(unsafe.Add(a, uint32(X+(em+el)))))
	vM = Ht<<(uint(base.I64_extend_i32_u(em<<3))%64) | i6
cc:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = vM
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ek
cd:
	goto a
E:
	lJ = 15
	goto o
D:
	lJ = 14
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16
	P = b + 56
	Q = 4
	BE = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BE + Q
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dT != 0 {
		goto cf
	}
	bY = 0
cg:
	lv = Q - bY
	dW = lv & 7
	lw = lv & -8
	if uint32(lw) <= uint32(bY) {
		dX = bY
		goto ch
	}
	Gs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Gt = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Gu = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Gv = *(*int64)(unsafe.Add(a, uint32(l1)))
	gi = bY
	iG = Gt
	tM = Gs
	tN = Gu
	tO = Gv
ci:
	tP = *(*int64)(unsafe.Add(a, uint32(P+gi)))
	tQ = tP ^ tN
	tR = tQ + tM
	tS = tO + iG
	tT = tS ^ base.I64_rotl(iG, int64(13))
	tU = tR + tT
	tV = tU ^ base.I64_rotl(tT, int64(17))
	tW = tR ^ base.I64_rotl(tQ, int64(16))
	tX = 32
	tY = tW + base.I64_rotl(tS, tX)
	tZ = base.I64_rotl(tW, int64(21)) ^ tY
	t0 = base.I64_rotl(tU, tX)
	t1 = tY ^ tP
	gj = gi + 8
	if uint32(gj) < uint32(lw) {
		gi = gj
		iG = tV
		tM = t0
		tN = tZ
		tO = t1
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = tV
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = tZ
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t0
	*(*int64)(unsafe.Add(a, uint32(l1))) = t1
	dX = gj
ch:
	lx = 4
	if uint32(lx) <= uint32(dW) {
		goto cj
	}
	aT = 0
	iH = 0
ck:
	if uint32(dW) <= uint32(aT|1) {
		dY = aT
		iI = iH
		goto cl
	}
	Gx = int64(*(*uint16)(unsafe.Add(a, uint32(P+dX+aT))))
	dY = aT | 2
	iI = Gx<<(uint(base.I64_extend_i32_u(aT<<3))%64) | iH
cl:
	if uint32(dW) <= uint32(dY) {
		t2 = iI
		goto cm
	}
	Gy = int64(*(*uint8)(unsafe.Add(a, uint32(P+(dY+dX)))))
	t2 = Gy<<(uint(base.I64_extend_i32_u(dY<<3))%64) | iI
cm:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = t2
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dW
cn:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ly
	R = b + 56
	S = 4
	BG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BG + S
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dZ != 0 {
		goto co
	}
	b0 = 0
cp:
	lz = S - b0
	d2 = lz & 7
	lA = lz & -8
	if uint32(lA) <= uint32(b0) {
		d3 = b0
		goto cq
	}
	GG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	GH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	GI = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	GJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	gk = b0
	iM = GH
	ud = GG
	ue = GI
	uf = GJ
cr:
	ug = *(*int64)(unsafe.Add(a, uint32(R+gk)))
	uh = ug ^ ue
	ui = uh + ud
	uj = uf + iM
	uk = uj ^ base.I64_rotl(iM, int64(13))
	ul = ui + uk
	um = ul ^ base.I64_rotl(uk, int64(17))
	un = ui ^ base.I64_rotl(uh, int64(16))
	uo = 32
	up = un + base.I64_rotl(uj, uo)
	uq = base.I64_rotl(un, int64(21)) ^ up
	ur = base.I64_rotl(ul, uo)
	us = up ^ ug
	gl = gk + 8
	if uint32(gl) < uint32(lA) {
		gk = gl
		iM = um
		ud = ur
		ue = uq
		uf = us
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = um
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = uq
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(l1))) = us
	d3 = gl
cq:
	lB = 4
	if uint32(lB) <= uint32(d2) {
		goto cs
	}
	aV = 0
	iN = 0
ct:
	if uint32(d2) <= uint32(aV|1) {
		d4 = aV
		iO = iN
		goto cu
	}
	GL = int64(*(*uint16)(unsafe.Add(a, uint32(R+d3+aV))))
	d4 = aV | 2
	iO = GL<<(uint(base.I64_extend_i32_u(aV<<3))%64) | iN
cu:
	if uint32(d2) <= uint32(d4) {
		ut = iO
		goto cv
	}
	GM = int64(*(*uint8)(unsafe.Add(a, uint32(R+(d4+d3)))))
	ut = GM<<(uint(base.I64_extend_i32_u(d4<<3))%64) | iO
cv:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ut
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = d2
cw:
	if ly == 1 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	U = b + 56
	V = 4
	BI = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BI + V
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if d5 != 0 {
		goto cx
	}
	b2 = 0
cy:
	lD = V - b2
	d8 = lD & 7
	lE = lD & -8
	if uint32(lE) <= uint32(b2) {
		d9 = b2
		goto cz
	}
	GU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	GV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	GW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	GX = *(*int64)(unsafe.Add(a, uint32(l1)))
	gm = b2
	iS = GV
	uE = GU
	uF = GW
	uG = GX
cA:
	uH = *(*int64)(unsafe.Add(a, uint32(U+gm)))
	uI = uH ^ uF
	uJ = uI + uE
	uK = uG + iS
	uL = uK ^ base.I64_rotl(iS, int64(13))
	uM = uJ + uL
	uN = uM ^ base.I64_rotl(uL, int64(17))
	uO = uJ ^ base.I64_rotl(uI, int64(16))
	uP = 32
	uQ = uO + base.I64_rotl(uK, uP)
	uR = base.I64_rotl(uO, int64(21)) ^ uQ
	uS = base.I64_rotl(uM, uP)
	uT = uQ ^ uH
	gn = gm + 8
	if uint32(gn) < uint32(lE) {
		gm = gn
		iS = uN
		uE = uS
		uF = uR
		uG = uT
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = uN
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = uR
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = uS
	*(*int64)(unsafe.Add(a, uint32(l1))) = uT
	d9 = gn
cz:
	lF = 4
	if uint32(lF) <= uint32(d8) {
		goto cB
	}
	aX = 0
	iT = 0
cC:
	if uint32(d8) <= uint32(aX|1) {
		ea = aX
		iU = iT
		goto cD
	}
	GZ = int64(*(*uint16)(unsafe.Add(a, uint32(U+d9+aX))))
	ea = aX | 2
	iU = GZ<<(uint(base.I64_extend_i32_u(aX<<3))%64) | iT
cD:
	if uint32(d8) <= uint32(ea) {
		uU = iU
		goto cE
	}
	G1 = int64(*(*uint8)(unsafe.Add(a, uint32(U+(ea+d9)))))
	uU = G1<<(uint(base.I64_extend_i32_u(ea<<3))%64) | iU
cE:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = uU
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = d8
cF:
	W = lC << 2
	BK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BK + W
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if eb != 0 {
		goto cG
	}
	b4 = 0
cH:
	lG = W - b4
	ee = lG & 7
	lH = lG & -8
	if uint32(lH) <= uint32(b4) {
		ef = b4
		goto cI
	}
	G9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ha = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Hb = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	gp = b4
	iY = Ha
	u5 = G9
	u6 = Hb
	u7 = Hc
cJ:
	u8 = *(*int64)(unsafe.Add(a, uint32(T+gp)))
	u9 = u8 ^ u6
	va = u9 + u5
	vb = u7 + iY
	vc = vb ^ base.I64_rotl(iY, int64(13))
	vd = va + vc
	ve = vd ^ base.I64_rotl(vc, int64(17))
	vf = va ^ base.I64_rotl(u9, int64(16))
	vg = 32
	vh = vf + base.I64_rotl(vb, vg)
	vi = base.I64_rotl(vf, int64(21)) ^ vh
	vj = base.I64_rotl(vd, vg)
	vk = vh ^ u8
	gq = gp + 8
	if uint32(gq) < uint32(lH) {
		gp = gq
		iY = ve
		u5 = vj
		u6 = vi
		u7 = vk
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ve
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = vi
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(l1))) = vk
	ef = gq
cI:
	lI = 4
	if uint32(lI) <= uint32(ee) {
		goto cK
	}
	aZ = 0
	iZ = 0
cL:
	if uint32(ee) <= uint32(aZ|1) {
		eg = aZ
		i0 = iZ
		goto cM
	}
	He = int64(*(*uint16)(unsafe.Add(a, uint32(T+ef+aZ))))
	eg = aZ | 2
	i0 = He<<(uint(base.I64_extend_i32_u(aZ<<3))%64) | iZ
cM:
	if uint32(ee) <= uint32(eg) {
		vl = i0
		goto cN
	}
	Hf = int64(*(*uint8)(unsafe.Add(a, uint32(T+(eg+ef)))))
	vl = Hf<<(uint(base.I64_extend_i32_u(eg<<3))%64) | i0
cN:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = vl
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ee
cO:
	goto a
cP:
	Bj = 1086136
	H = 3
	Bk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Bk + H
	du = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if du != 0 {
		goto cQ
	}
	bQ = 0
cR:
	lc = H - bQ
	dx = lc & 7
	ld = lc & -8
	if uint32(ld) <= uint32(bQ) {
		dy = bQ
		goto cS
	}
	Ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fu = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Fv = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Fw = *(*int64)(unsafe.Add(a, uint32(l1)))
	f9 = bQ
	ii = Fu
	rQ = Ft
	rR = Fv
	rS = Fw
cT:
	rT = *(*int64)(unsafe.Add(a, uint32(f9)+uint32(_consts[5])))
	rU = rT ^ rR
	rV = rU + rQ
	rW = rS + ii
	rX = rW ^ base.I64_rotl(ii, int64(13))
	rY = rV + rX
	rZ = rY ^ base.I64_rotl(rX, int64(17))
	r0 = rV ^ base.I64_rotl(rU, int64(16))
	r1 = 32
	r2 = r0 + base.I64_rotl(rW, r1)
	r3 = base.I64_rotl(r0, int64(21)) ^ r2
	r4 = base.I64_rotl(rY, r1)
	r5 = r2 ^ rT
	ga = f9 + 8
	if uint32(ga) < uint32(ld) {
		f9 = ga
		ii = rZ
		rQ = r4
		rR = r3
		rS = r5
		goto cT
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = rZ
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r3
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r4
	*(*int64)(unsafe.Add(a, uint32(l1))) = r5
	dy = ga
cS:
	le = 4
	if uint32(le) <= uint32(dx) {
		goto cU
	}
	aL = 0
	ij = 0
cV:
	if uint32(dx) <= uint32(aL|1) {
		dz = aL
		ik = ij
		goto cW
	}
	Fy = int64(*(*uint16)(unsafe.Add(a, uint32(Bj+dy+aL))))
	dz = aL | 2
	ik = Fy<<(uint(base.I64_extend_i32_u(aL<<3))%64) | ij
cW:
	if uint32(dx) <= uint32(dz) {
		r6 = ik
		goto cX
	}
	Fz = int64(*(*uint8)(unsafe.Add(a, uint32(dz+dy)+uint32(_consts[5]))))
	r6 = Fz<<(uint(base.I64_extend_i32_u(dz<<3))%64) | ik
cX:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = r6
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dx
cY:
	Bm = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(Bm)
	I = b + 56
	J = 1
	Bn = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = Bn + J
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dA != 0 {
		goto cZ
	}
	bS = 0
c0:
	lf = J - bS
	dD = lf & 7
	lg = lf & -8
	if uint32(lg) <= uint32(bS) {
		dE = bS
		goto c1
	}
	FH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	FI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	FJ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	FK = *(*int64)(unsafe.Add(a, uint32(l1)))
	gb = bS
	io = FI
	sh = FH
	si = FJ
	sj = FK
c2:
	sk = *(*int64)(unsafe.Add(a, uint32(I+gb)))
	sl = sk ^ si
	sm = sl + sh
	sn = sj + io
	so = sn ^ base.I64_rotl(io, int64(13))
	sp = sm + so
	sq = sp ^ base.I64_rotl(so, int64(17))
	sr = sm ^ base.I64_rotl(sl, int64(16))
	ss = 32
	st = sr + base.I64_rotl(sn, ss)
	su = base.I64_rotl(sr, int64(21)) ^ st
	sv = base.I64_rotl(sp, ss)
	sw = st ^ sk
	gc = gb + 8
	if uint32(gc) < uint32(lg) {
		gb = gc
		io = sq
		sh = sv
		si = su
		sj = sw
		goto c2
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = sq
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = su
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = sv
	*(*int64)(unsafe.Add(a, uint32(l1))) = sw
	dE = gc
c1:
	lh = 4
	if uint32(lh) <= uint32(dD) {
		goto c3
	}
	aN = 0
	ip = 0
c4:
	if uint32(dD) <= uint32(aN|1) {
		dF = aN
		iq = ip
		goto c5
	}
	FM = int64(*(*uint16)(unsafe.Add(a, uint32(I+dE+aN))))
	dF = aN | 2
	iq = FM<<(uint(base.I64_extend_i32_u(aN<<3))%64) | ip
c5:
	if uint32(dD) <= uint32(dF) {
		sx = iq
		goto c6
	}
	FN = int64(*(*uint8)(unsafe.Add(a, uint32(I+(dF+dE)))))
	sx = FN<<(uint(base.I64_extend_i32_u(dF<<3))%64) | iq
c6:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = sx
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dD
c7:
	Fn254(m, b+24, fF)
	a = m.M
	Bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Bp == -1 {
		goto c8
	}
	FO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = FR
	Fn616(m, b+16, b+56)
	a = m.M
	sy = 0
	Bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Bq != 1 {
		sH = sy
		sI = sy
		goto c9
	}
	Br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sz = 0
	dG = Br
	sA = sz
	sB = sz
da:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn268(m, b+124, b+24)
	a = m.M
	FS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	sC = FS * -49064778989728563
	sD = 33
	sE = (int64(uint64(sC)>>(uint(sD)%64)) ^ sC) * -4265267296055464877
	if dG&7 != 0 {
		goto p
	}
	gd = dG + -8
	Bs = *(*int32)(unsafe.Add(a, uint32(gd)))
	li = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = li
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gd
	if li != 0 {
		goto p
	}
	Fn244(m, b+24)
	a = m.M
p:
	sF = int64(uint64(sE)>>(uint(sD)%64)) ^ sE + sA
	sG = sB + 1
	Fn616(m, b+8, b+56)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Bu&1 != 0 {
		dG = Bt
		sA = sF
		sB = sG
		goto da
	}
	sH = sF
	sI = sG
c9:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lj == 2 {
		goto db
	}
	if lj != 0 {
		goto i
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Bv == 0 {
		goto i
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ln = Bw
dc:
	Fn1868(m, ln)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sI
	K = b + 56
	L = 8
	By = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = By + L
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dH != 0 {
		goto dd
	}
	bU = 0
de:
	lo = L - bU
	dK = lo & 7
	lp = lo & -8
	if uint32(lp) <= uint32(bU) {
		dL = bU
		goto df
	}
	F0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F1 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	F2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	F3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ge = bU
	iu = F1
	sT = F0
	sU = F2
	sV = F3
dg:
	sW = *(*int64)(unsafe.Add(a, uint32(K+ge)))
	sX = sW ^ sU
	sY = sX + sT
	sZ = sV + iu
	s0 = sZ ^ base.I64_rotl(iu, int64(13))
	s1 = sY + s0
	s2 = s1 ^ base.I64_rotl(s0, int64(17))
	s3 = sY ^ base.I64_rotl(sX, int64(16))
	s4 = 32
	s5 = s3 + base.I64_rotl(sZ, s4)
	s6 = base.I64_rotl(s3, int64(21)) ^ s5
	s7 = base.I64_rotl(s1, s4)
	s8 = s5 ^ sW
	gf = ge + 8
	if uint32(gf) < uint32(lp) {
		ge = gf
		iu = s2
		sT = s7
		sU = s6
		sV = s8
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s2
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = s6
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s7
	*(*int64)(unsafe.Add(a, uint32(l1))) = s8
	dL = gf
df:
	lq = 4
	if uint32(lq) <= uint32(dK) {
		goto dh
	}
	aP = 0
	iv = 0
di:
	if uint32(dK) <= uint32(aP|1) {
		dM = aP
		iw = iv
		goto dj
	}
	F5 = int64(*(*uint16)(unsafe.Add(a, uint32(K+dL+aP))))
	dM = aP | 2
	iw = F5<<(uint(base.I64_extend_i32_u(aP<<3))%64) | iv
dj:
	if uint32(dK) <= uint32(dM) {
		s9 = iw
		goto dk
	}
	F6 = int64(*(*uint8)(unsafe.Add(a, uint32(K+(dM+dL)))))
	s9 = F6<<(uint(base.I64_extend_i32_u(dM<<3))%64) | iw
dk:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = s9
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dK
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sH
	N = b + 56
	O = 8
	BA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = BA + O
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dN != 0 {
		goto dm
	}
	bW = 0
dn:
	lr = O - bW
	dQ = lr & 7
	ls = lr & -8
	if uint32(ls) <= uint32(bW) {
		dR = bW
		goto do
	}
	Ge = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Gf = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Gg = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Gh = *(*int64)(unsafe.Add(a, uint32(l1)))
	gg = bW
	iA = Gf
	tk = Ge
	tl = Gg
	tm = Gh
dp:
	tn = *(*int64)(unsafe.Add(a, uint32(N+gg)))
	to = tn ^ tl
	tp = to + tk
	tq = tm + iA
	tr = tq ^ base.I64_rotl(iA, int64(13))
	ts = tp + tr
	tt = ts ^ base.I64_rotl(tr, int64(17))
	tu = tp ^ base.I64_rotl(to, int64(16))
	tv = 32
	tw = tu + base.I64_rotl(tq, tv)
	tx = base.I64_rotl(tu, int64(21)) ^ tw
	ty = base.I64_rotl(ts, tv)
	tz = tw ^ tn
	gh = gg + 8
	if uint32(gh) < uint32(ls) {
		gg = gh
		iA = tt
		tk = ty
		tl = tx
		tm = tz
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = tt
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = tx
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ty
	*(*int64)(unsafe.Add(a, uint32(l1))) = tz
	dR = gh
do:
	lt = 4
	if uint32(lt) <= uint32(dQ) {
		goto dq
	}
	aR = 0
	iB = 0
dr:
	if uint32(dQ) <= uint32(aR|1) {
		dS = aR
		iC = iB
		goto ds
	}
	Gj = int64(*(*uint16)(unsafe.Add(a, uint32(N+dR+aR))))
	dS = aR | 2
	iC = Gj<<(uint(base.I64_extend_i32_u(aR<<3))%64) | iB
ds:
	if uint32(dQ) <= uint32(dS) {
		tA = iC
		goto dt
	}
	Gk = int64(*(*uint8)(unsafe.Add(a, uint32(N+(dS+dR)))))
	tA = Gk<<(uint(base.I64_extend_i32_u(dS<<3))%64) | iC
dt:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = tA
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dQ
du:
	goto a
dv:
	p = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	F = b + 56
	AQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AQ + p
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dj != 0 {
		goto dw
	}
	bM = 0
dx:
	kv = p - bM
	dm = kv & 7
	kw = kv & -8
	if uint32(kw) <= uint32(bM) {
		dn = bM
		goto dy
	}
	Ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fg = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Fh = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Fi = *(*int64)(unsafe.Add(a, uint32(l1)))
	fU = bM
	ib = Fg
	ro = Ff
	rp = Fh
	rq = Fi
dz:
	rr = *(*int64)(unsafe.Add(a, uint32(F+fU)))
	rs = rr ^ rp
	rt = rs + ro
	ru = rq + ib
	rv = ru ^ base.I64_rotl(ib, int64(13))
	rw = rt + rv
	rx = rw ^ base.I64_rotl(rv, int64(17))
	ry = rt ^ base.I64_rotl(rs, int64(16))
	rz = 32
	rA = ry + base.I64_rotl(ru, rz)
	rB = base.I64_rotl(ry, int64(21)) ^ rA
	rC = base.I64_rotl(rw, rz)
	rD = rA ^ rr
	fV = fU + 8
	if uint32(fV) < uint32(kw) {
		fU = fV
		ib = rx
		ro = rC
		rp = rB
		rq = rD
		goto dz
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = rx
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = rB
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = rC
	*(*int64)(unsafe.Add(a, uint32(l1))) = rD
	dn = fV
dy:
	kx = 4
	if uint32(kx) <= uint32(dm) {
		goto dA
	}
	aH = 0
	ic = 0
dB:
	if uint32(dm) <= uint32(aH|1) {
		do = aH
		id = ic
		goto dC
	}
	Fk = int64(*(*uint16)(unsafe.Add(a, uint32(F+dn+aH))))
	do = aH | 2
	id = Fk<<(uint(base.I64_extend_i32_u(aH<<3))%64) | ic
dC:
	if uint32(dm) <= uint32(do) {
		rE = id
		goto dD
	}
	Fl = int64(*(*uint8)(unsafe.Add(a, uint32(F+(do+dn)))))
	rE = Fl<<(uint(base.I64_extend_i32_u(do<<3))%64) | id
dD:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = rE
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dm
dE:
	h = b + 56
	j = c + 8
	dp = 0
	AS = *(*int32)(unsafe.Add(a, uint32(j)))
	switch AS {
	default:
	case 1:
		goto dF
	case 2:
		goto dG
	}
	AW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	kB = j
	kC = c + 20
	fX = AW
dH:
	kL = kB
	kM = dp
	kN = kC
	kO = 0
	kP = fX
	ds = fX
	kQ = dp
	kR = dp
	kS = dp
dI:
	rF = 0
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = rF
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = kM
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = kR
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ds
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = kS
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ds
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = kL
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = kQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(h))) = kO
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = rF
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ds
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(kU) <= uint32(kT) {
		dt = f3
		goto j
	}
	aI = kT
	kV = f3
	f4 = f3
	kW = kU
dJ:
	if kV != 0 {
		goto dK
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(aI) < uint32(Ba) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI + 1
	dt = f4
j:
	if dt == 0 {
		goto a
	}
	aJ = b + 56
	k2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Be = *(*int32)(unsafe.Add(a, uint32(k2)))
	k3 = Be + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = k3
	if k3 != 0 {
		goto dM
	}
	Fn245(m, aJ)
	a = m.M
dM:
	k4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Bf = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = k5
	if k5 != 0 {
		goto dN
	}
	Fn245(m, b+60)
	a = m.M
dN:
	k6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	Bg = *(*int32)(unsafe.Add(a, uint32(k6)))
	k7 = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = k7
	if k7 != 0 {
		goto dO
	}
	Fn338(m, b+64)
	a = m.M
dO:
	k8 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Bh = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = k9
	if k9 != 0 {
		goto dP
	}
	Fn245(m, b+68)
	a = m.M
dP:
	la = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	Bi = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = lb
	if lb != 0 {
		goto dQ
	}
	Fn245(m, b+72)
	a = m.M
dQ:
	goto a
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	B = b + 56
	C = 4
	AH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AH + C
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if c1 != 0 {
		goto dS
	}
	bG = 0
dT:
	kl = C - bG
	c4 = kl & 7
	km = kl & -8
	if uint32(km) <= uint32(bG) {
		c5 = bG
		goto dU
	}
	Ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	EA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	EB = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	EC = *(*int64)(unsafe.Add(a, uint32(l1)))
	fO = bG
	hT = EA
	p5 = Ez
	p6 = EB
	p7 = EC
dV:
	p8 = *(*int64)(unsafe.Add(a, uint32(B+fO)))
	p9 = p8 ^ p6
	qa = p9 + p5
	qb = p7 + hT
	qc = qb ^ base.I64_rotl(hT, int64(13))
	qd = qa + qc
	qe = qd ^ base.I64_rotl(qc, int64(17))
	qf = qa ^ base.I64_rotl(p9, int64(16))
	qg = 32
	qh = qf + base.I64_rotl(qb, qg)
	qi = base.I64_rotl(qf, int64(21)) ^ qh
	qj = base.I64_rotl(qd, qg)
	qk = qh ^ p8
	fP = fO + 8
	if uint32(fP) < uint32(km) {
		fO = fP
		hT = qe
		p5 = qj
		p6 = qi
		p7 = qk
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = qe
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = qi
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = qj
	*(*int64)(unsafe.Add(a, uint32(l1))) = qk
	c5 = fP
dU:
	kn = 4
	if uint32(kn) <= uint32(c4) {
		goto dW
	}
	aB = 0
	hU = 0
dX:
	if uint32(c4) <= uint32(aB|1) {
		c6 = aB
		hV = hU
		goto dY
	}
	EE = int64(*(*uint16)(unsafe.Add(a, uint32(B+c5+aB))))
	c6 = aB | 2
	hV = EE<<(uint(base.I64_extend_i32_u(aB<<3))%64) | hU
dY:
	if uint32(c4) <= uint32(c6) {
		ql = hV
		goto dZ
	}
	EF = int64(*(*uint8)(unsafe.Add(a, uint32(B+(c6+c5)))))
	ql = EF<<(uint(base.I64_extend_i32_u(c6<<3))%64) | hV
dZ:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ql
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c4
d0:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch ko&3 + -1 {
	default:
	case 1, 2:
		goto d1
	}
	n = int32(uint32(ko) >> 2)
	o = c + 5
d2:
	AL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AL + n
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if c7 != 0 {
		goto d3
	}
	bI = 0
d4:
	kp = n - bI
	da = kp & 7
	kq = kp & -8
	if uint32(kq) <= uint32(bI) {
		db = bI
		goto d5
	}
	EN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	EO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	EP = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	EQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	fQ = bI
	hZ = EO
	qw = EN
	qx = EP
	qy = EQ
d6:
	qz = *(*int64)(unsafe.Add(a, uint32(o+fQ)))
	qA = qz ^ qx
	qB = qA + qw
	qC = qy + hZ
	qD = qC ^ base.I64_rotl(hZ, int64(13))
	qE = qB + qD
	qF = qE ^ base.I64_rotl(qD, int64(17))
	qG = qB ^ base.I64_rotl(qA, int64(16))
	qH = 32
	qI = qG + base.I64_rotl(qC, qH)
	qJ = base.I64_rotl(qG, int64(21)) ^ qI
	qK = base.I64_rotl(qE, qH)
	qL = qI ^ qz
	fR = fQ + 8
	if uint32(fR) < uint32(kq) {
		fQ = fR
		hZ = qF
		qw = qK
		qx = qJ
		qy = qL
		goto d6
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = qF
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = qJ
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = qK
	*(*int64)(unsafe.Add(a, uint32(l1))) = qL
	db = fR
d5:
	kr = 4
	if uint32(kr) <= uint32(da) {
		goto d7
	}
	aD = 0
	h0 = 0
d8:
	if uint32(da) <= uint32(aD|1) {
		dc = aD
		h1 = h0
		goto d9
	}
	ES = int64(*(*uint16)(unsafe.Add(a, uint32(o+db+aD))))
	dc = aD | 2
	h1 = ES<<(uint(base.I64_extend_i32_u(aD<<3))%64) | h0
d9:
	if uint32(da) <= uint32(dc) {
		qM = h1
		goto ea
	}
	ET = int64(*(*uint8)(unsafe.Add(a, uint32(o+(dc+db)))))
	qM = ET<<(uint(base.I64_extend_i32_u(dc<<3))%64) | h1
ea:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = qM
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = da
eb:
	AN = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(AN)
	D = b + 56
	E = 1
	AO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AO + E
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if dd != 0 {
		goto ec
	}
	bK = 0
ed:
	ks = E - bK
	dg = ks & 7
	kt = ks & -8
	if uint32(kt) <= uint32(bK) {
		dh = bK
		goto ee
	}
	E1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	E3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	E4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	fS = bK
	h5 = E2
	qX = E1
	qY = E3
	qZ = E4
ef:
	q0 = *(*int64)(unsafe.Add(a, uint32(D+fS)))
	q1 = q0 ^ qY
	q2 = q1 + qX
	q3 = qZ + h5
	q4 = q3 ^ base.I64_rotl(h5, int64(13))
	q5 = q2 + q4
	q6 = q5 ^ base.I64_rotl(q4, int64(17))
	q7 = q2 ^ base.I64_rotl(q1, int64(16))
	q8 = 32
	q9 = q7 + base.I64_rotl(q3, q8)
	ra = base.I64_rotl(q7, int64(21)) ^ q9
	rb = base.I64_rotl(q5, q8)
	rc = q9 ^ q0
	fT = fS + 8
	if uint32(fT) < uint32(kt) {
		fS = fT
		h5 = q6
		qX = rb
		qY = ra
		qZ = rc
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q6
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ra
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = rb
	*(*int64)(unsafe.Add(a, uint32(l1))) = rc
	dh = fT
ee:
	ku = 4
	if uint32(ku) <= uint32(dg) {
		goto eg
	}
	aF = 0
	h6 = 0
eh:
	if uint32(dg) <= uint32(aF|1) {
		di = aF
		h7 = h6
		goto ei
	}
	E6 = int64(*(*uint16)(unsafe.Add(a, uint32(D+dh+aF))))
	di = aF | 2
	h7 = E6<<(uint(base.I64_extend_i32_u(aF<<3))%64) | h6
ei:
	if uint32(dg) <= uint32(di) {
		rd = h7
		goto ej
	}
	E7 = int64(*(*uint8)(unsafe.Add(a, uint32(D+(di+dh)))))
	rd = E7<<(uint(base.I64_extend_i32_u(di<<3))%64) | h7
ej:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = rd
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dg
ek:
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	x = b + 56
	y = 4
	AD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AD + y
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if cP != 0 {
		goto el
	}
	bC = 0
em:
	kf = y - bC
	cS = kf & 7
	kg = kf & -8
	if uint32(kg) <= uint32(bC) {
		cT = bC
		goto en
	}
	D7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D8 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	D9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	fK = bC
	hH = D8
	pd = D7
	pe = D9
	pf = Ea
eo:
	pg = *(*int64)(unsafe.Add(a, uint32(x+fK)))
	ph = pg ^ pe
	pi = ph + pd
	pj = pf + hH
	pk = pj ^ base.I64_rotl(hH, int64(13))
	pl = pi + pk
	pm = pl ^ base.I64_rotl(pk, int64(17))
	pn = pi ^ base.I64_rotl(ph, int64(16))
	po = 32
	pp = pn + base.I64_rotl(pj, po)
	pq = base.I64_rotl(pn, int64(21)) ^ pp
	pr = base.I64_rotl(pl, po)
	ps = pp ^ pg
	fL = fK + 8
	if uint32(fL) < uint32(kg) {
		fK = fL
		hH = pm
		pd = pr
		pe = pq
		pf = ps
		goto eo
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = pm
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = pq
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = pr
	*(*int64)(unsafe.Add(a, uint32(l1))) = ps
	cT = fL
en:
	kh = 4
	if uint32(kh) <= uint32(cS) {
		goto ep
	}
	ax = 0
	hI = 0
eq:
	if uint32(cS) <= uint32(ax|1) {
		cU = ax
		hJ = hI
		goto er
	}
	Ec = int64(*(*uint16)(unsafe.Add(a, uint32(x+cT+ax))))
	cU = ax | 2
	hJ = Ec<<(uint(base.I64_extend_i32_u(ax<<3))%64) | hI
er:
	if uint32(cS) <= uint32(cU) {
		pt = hJ
		goto es
	}
	Ed = int64(*(*uint8)(unsafe.Add(a, uint32(x+(cU+cT)))))
	pt = Ed<<(uint(base.I64_extend_i32_u(cU<<3))%64) | hJ
es:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = pt
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cS
et:
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(base.B2i32(7 < uint32(c)))
	z = b + 56
	A = 1
	AF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = AF + A
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if cV != 0 {
		goto eu
	}
	bE = 0
ev:
	ki = A - bE
	cY = ki & 7
	kj = ki & -8
	if uint32(kj) <= uint32(bE) {
		cZ = bE
		goto ew
	}
	El = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Em = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	En = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	fM = bE
	hN = Em
	pE = El
	pF = En
	pG = Eo
ex:
	pH = *(*int64)(unsafe.Add(a, uint32(z+fM)))
	pI = pH ^ pF
	pJ = pI + pE
	pK = pG + hN
	pL = pK ^ base.I64_rotl(hN, int64(13))
	pM = pJ + pL
	pN = pM ^ base.I64_rotl(pL, int64(17))
	pO = pJ ^ base.I64_rotl(pI, int64(16))
	pP = 32
	pQ = pO + base.I64_rotl(pK, pP)
	pR = base.I64_rotl(pO, int64(21)) ^ pQ
	pS = base.I64_rotl(pM, pP)
	pT = pQ ^ pH
	fN = fM + 8
	if uint32(fN) < uint32(kj) {
		fM = fN
		hN = pN
		pE = pS
		pF = pR
		pG = pT
		goto ex
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = pN
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = pR
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = pS
	*(*int64)(unsafe.Add(a, uint32(l1))) = pT
	cZ = fN
ew:
	kk = 4
	if uint32(kk) <= uint32(cY) {
		goto ey
	}
	az = 0
	hO = 0
ez:
	if uint32(cY) <= uint32(az|1) {
		c0 = az
		hP = hO
		goto eA
	}
	Eq = int64(*(*uint16)(unsafe.Add(a, uint32(z+cZ+az))))
	c0 = az | 2
	hP = Eq<<(uint(base.I64_extend_i32_u(az<<3))%64) | hO
eA:
	if uint32(cY) <= uint32(c0) {
		pU = hP
		goto eB
	}
	Er = int64(*(*uint8)(unsafe.Add(a, uint32(z+(c0+cZ)))))
	pU = Er<<(uint(base.I64_extend_i32_u(c0<<3))%64) | hP
eB:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = pU
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cY
eC:
	goto a
eD:
	Ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j7 = Ax
	j8 = Ay
	goto F
B:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if j6 == 9 {
		goto bB
	}
	switch j6 {
	default:
		goto eD
	case 1:
		goto ce
	case 2:
		goto dR
	case 3, 10, 11, 12, 13:
		goto cP
	case 4:
		goto dv
	case 5:
		goto Z
	case 6:
		goto aG
	case 7:
		goto be
	case 8:
		goto bA
	case 9:
		goto X
	}
G:
	bx = 8 - cD
	AA = base.B2i32(uint32(u) < uint32(bx))
	if uint32(u) < uint32(bx) {
		goto eE
	}
	cE = bx
eF:
	if 4 <= uint32(cE) {
		goto eG
	}
	as = 0
	hs = 0
eH:
	if uint32(cE) <= uint32(as|1) {
		cF = as
		ht = hs
		goto eI
	}
	Dz = int64(*(*uint16)(unsafe.Add(a, uint32(t+as))))
	cF = as | 2
	ht = Dz<<(uint(base.I64_extend_i32_u(as<<3))%64) | hs
eI:
	if uint32(cE) <= uint32(cF) {
		ob = ht
		goto eJ
	}
	DA = int64(*(*uint8)(unsafe.Add(a, uint32(t+cF))))
	ob = DA<<(uint(base.I64_extend_i32_u(cF<<3))%64) | ht
eJ:
	DB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hu = DB | ob<<(uint(base.I64_extend_i32_u(cD<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hu
	if uint32(u) < uint32(bx) {
		goto eK
	}
	DC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	DD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	oc = DD ^ hu
	od = DC + oc
	oe = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	DE = *(*int64)(unsafe.Add(a, uint32(l1)))
	of = oe + DE
	og = base.I64_rotl(oe, int64(13)) ^ of
	oh = od + og
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = oh ^ base.I64_rotl(og, int64(17))
	oi = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(oh, oi)
	oj = od ^ base.I64_rotl(oc, int64(16))
	ok = oj + base.I64_rotl(of, oi)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(oj, int64(21)) ^ ok
	*(*int64)(unsafe.Add(a, uint32(l1))) = ok ^ hu
	by = bx
	goto H
eG:
	Dy = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	as = 4
	hs = Dy
	goto eH
eE:
	cE = u
	goto eF
eK:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cD + u
	goto O
K:
	DJ = int64(*(*uint32)(unsafe.Add(a, uint32(t+cH))))
	at = kb
	hw = DJ
	goto L
P:
	bz = 8 - cJ
	AC = base.B2i32(uint32(w) < uint32(bz))
	if uint32(w) < uint32(bz) {
		goto eL
	}
	cK = bz
eM:
	if 4 <= uint32(cK) {
		goto eN
	}
	au = 0
	hy = 0
eO:
	if uint32(cK) <= uint32(au|1) {
		cL = au
		hz = hy
		goto eP
	}
	DN = int64(*(*uint16)(unsafe.Add(a, uint32(v+au))))
	cL = au | 2
	hz = DN<<(uint(base.I64_extend_i32_u(au<<3))%64) | hy
eP:
	if uint32(cK) <= uint32(cL) {
		oC = hz
		goto eQ
	}
	DO = int64(*(*uint8)(unsafe.Add(a, uint32(v+cL))))
	oC = DO<<(uint(base.I64_extend_i32_u(cL<<3))%64) | hz
eQ:
	DP = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hA = DP | oC<<(uint(base.I64_extend_i32_u(cJ<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hA
	if uint32(w) < uint32(bz) {
		goto eR
	}
	DQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	DR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	oD = DR ^ hA
	oE = DQ + oD
	oF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	DS = *(*int64)(unsafe.Add(a, uint32(l1)))
	oG = oF + DS
	oH = base.I64_rotl(oF, int64(13)) ^ oG
	oI = oE + oH
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = oI ^ base.I64_rotl(oH, int64(17))
	oJ = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(oI, oJ)
	oK = oE ^ base.I64_rotl(oD, int64(16))
	oL = oK + base.I64_rotl(oG, oJ)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(oK, int64(21)) ^ oL
	*(*int64)(unsafe.Add(a, uint32(l1))) = oL ^ hA
	bA = bz
	goto Q
eN:
	DM = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	au = 4
	hy = DM
	goto eO
eL:
	cK = w
	goto eM
eR:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cJ + w
	goto a
T:
	DX = int64(*(*uint32)(unsafe.Add(a, uint32(v+cN))))
	av = ke
	hC = DX
	goto U
el:
	bB = 8 - cP
	AE = base.B2i32(uint32(y) < uint32(bB))
	if uint32(y) < uint32(bB) {
		goto eS
	}
	cQ = bB
eT:
	if 4 <= uint32(cQ) {
		goto eU
	}
	aw = 0
	hE = 0
eV:
	if uint32(cQ) <= uint32(aw|1) {
		cR = aw
		hF = hE
		goto eW
	}
	D1 = int64(*(*uint16)(unsafe.Add(a, uint32(x+aw))))
	cR = aw | 2
	hF = D1<<(uint(base.I64_extend_i32_u(aw<<3))%64) | hE
eW:
	if uint32(cQ) <= uint32(cR) {
		o3 = hF
		goto eX
	}
	D2 = int64(*(*uint8)(unsafe.Add(a, uint32(x+cR))))
	o3 = D2<<(uint(base.I64_extend_i32_u(cR<<3))%64) | hF
eX:
	D3 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hG = D3 | o3<<(uint(base.I64_extend_i32_u(cP<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hG
	if uint32(y) < uint32(bB) {
		goto eY
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D5 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	o4 = D5 ^ hG
	o5 = D4 + o4
	o6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	D6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	o7 = o6 + D6
	o8 = base.I64_rotl(o6, int64(13)) ^ o7
	o9 = o5 + o8
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = o9 ^ base.I64_rotl(o8, int64(17))
	pa = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(o9, pa)
	pb = o5 ^ base.I64_rotl(o4, int64(16))
	pc = pb + base.I64_rotl(o7, pa)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(pb, int64(21)) ^ pc
	*(*int64)(unsafe.Add(a, uint32(l1))) = pc ^ hG
	bC = bB
	goto em
eU:
	D0 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aw = 4
	hE = D0
	goto eV
eS:
	cQ = y
	goto eT
eY:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cP + y
	goto et
ep:
	Eb = int64(*(*uint32)(unsafe.Add(a, uint32(x+cT))))
	ax = kh
	hI = Eb
	goto eq
eu:
	bD = 8 - cV
	AG = base.B2i32(uint32(A) < uint32(bD))
	if uint32(A) < uint32(bD) {
		goto eZ
	}
	cW = bD
e0:
	if 4 <= uint32(cW) {
		goto e1
	}
	ay = 0
	hK = 0
e2:
	if uint32(cW) <= uint32(ay|1) {
		cX = ay
		hL = hK
		goto e3
	}
	Ef = int64(*(*uint16)(unsafe.Add(a, uint32(z+ay))))
	cX = ay | 2
	hL = Ef<<(uint(base.I64_extend_i32_u(ay<<3))%64) | hK
e3:
	if uint32(cW) <= uint32(cX) {
		pu = hL
		goto e4
	}
	Eg = int64(*(*uint8)(unsafe.Add(a, uint32(z+cX))))
	pu = Eg<<(uint(base.I64_extend_i32_u(cX<<3))%64) | hL
e4:
	Eh = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hM = Eh | pu<<(uint(base.I64_extend_i32_u(cV<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hM
	if uint32(A) < uint32(bD) {
		goto e5
	}
	Ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ej = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	pv = Ej ^ hM
	pw = Ei + pv
	px = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	py = px + Ek
	pz = base.I64_rotl(px, int64(13)) ^ py
	pA = pw + pz
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = pA ^ base.I64_rotl(pz, int64(17))
	pB = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(pA, pB)
	pC = pw ^ base.I64_rotl(pv, int64(16))
	pD = pC + base.I64_rotl(py, pB)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(pC, int64(21)) ^ pD
	*(*int64)(unsafe.Add(a, uint32(l1))) = pD ^ hM
	bE = bD
	goto ev
e1:
	Ee = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	ay = 4
	hK = Ee
	goto e2
eZ:
	cW = A
	goto e0
e5:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = cV + A
	goto eC
ey:
	Ep = int64(*(*uint32)(unsafe.Add(a, uint32(z+cZ))))
	az = kk
	hO = Ep
	goto ez
dS:
	bF = 8 - c1
	AI = base.B2i32(uint32(C) < uint32(bF))
	if uint32(C) < uint32(bF) {
		goto e6
	}
	c2 = bF
e7:
	if 4 <= uint32(c2) {
		goto e8
	}
	aA = 0
	hQ = 0
e9:
	if uint32(c2) <= uint32(aA|1) {
		c3 = aA
		hR = hQ
		goto fa
	}
	Et = int64(*(*uint16)(unsafe.Add(a, uint32(B+aA))))
	c3 = aA | 2
	hR = Et<<(uint(base.I64_extend_i32_u(aA<<3))%64) | hQ
fa:
	if uint32(c2) <= uint32(c3) {
		pV = hR
		goto fb
	}
	Eu = int64(*(*uint8)(unsafe.Add(a, uint32(B+c3))))
	pV = Eu<<(uint(base.I64_extend_i32_u(c3<<3))%64) | hR
fb:
	Ev = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hS = Ev | pV<<(uint(base.I64_extend_i32_u(c1<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hS
	if uint32(C) < uint32(bF) {
		goto fc
	}
	Ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ex = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	pW = Ex ^ hS
	pX = Ew + pW
	pY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	pZ = pY + Ey
	p0 = base.I64_rotl(pY, int64(13)) ^ pZ
	p1 = pX + p0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = p1 ^ base.I64_rotl(p0, int64(17))
	p2 = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(p1, p2)
	p3 = pX ^ base.I64_rotl(pW, int64(16))
	p4 = p3 + base.I64_rotl(pZ, p2)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(p3, int64(21)) ^ p4
	*(*int64)(unsafe.Add(a, uint32(l1))) = p4 ^ hS
	bG = bF
	goto dT
e8:
	Es = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	aA = 4
	hQ = Es
	goto e9
e6:
	c2 = C
	goto e7
fc:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c1 + C
	goto d0
dW:
	ED = int64(*(*uint32)(unsafe.Add(a, uint32(B+c5))))
	aB = kn
	hU = ED
	goto dX
d1:
	AJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	AK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = AJ
	o = AK
	goto d2
d3:
	bH = 8 - c7
	AM = base.B2i32(uint32(n) < uint32(bH))
	if uint32(n) < uint32(bH) {
		goto fd
	}
	c8 = bH
fe:
	if 4 <= uint32(c8) {
		goto ff
	}
	aC = 0
	hW = 0
fg:
	if uint32(c8) <= uint32(aC|1) {
		c9 = aC
		hX = hW
		goto fh
	}
	EH = int64(*(*uint16)(unsafe.Add(a, uint32(o+aC))))
	c9 = aC | 2
	hX = EH<<(uint(base.I64_extend_i32_u(aC<<3))%64) | hW
fh:
	if uint32(c8) <= uint32(c9) {
		qm = hX
		goto fi
	}
	EI = int64(*(*uint8)(unsafe.Add(a, uint32(o+c9))))
	qm = EI<<(uint(base.I64_extend_i32_u(c9<<3))%64) | hX
fi:
	EJ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	hY = EJ | qm<<(uint(base.I64_extend_i32_u(c7<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = hY
	if uint32(n) < uint32(bH) {
		goto fj
	}
	EK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	EL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	qn = EL ^ hY
	qo = EK + qn
	qp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	EM = *(*int64)(unsafe.Add(a, uint32(l1)))
	qq = qp + EM
	qr = base.I64_rotl(qp, int64(13)) ^ qq
	qs = qo + qr
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = qs ^ base.I64_rotl(qr, int64(17))
	qt = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(qs, qt)
	qu = qo ^ base.I64_rotl(qn, int64(16))
	qv = qu + base.I64_rotl(qq, qt)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(qu, int64(21)) ^ qv
	*(*int64)(unsafe.Add(a, uint32(l1))) = qv ^ hY
	bI = bH
	goto d4
ff:
	EG = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	aC = 4
	hW = EG
	goto fg
fd:
	c8 = n
	goto fe
fj:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c7 + n
	goto eb
d7:
	ER = int64(*(*uint32)(unsafe.Add(a, uint32(o+db))))
	aD = kr
	h0 = ER
	goto d8
ec:
	bJ = 8 - dd
	AP = base.B2i32(uint32(E) < uint32(bJ))
	if uint32(E) < uint32(bJ) {
		goto fk
	}
	de = bJ
fl:
	if 4 <= uint32(de) {
		goto fm
	}
	aE = 0
	h2 = 0
fn:
	if uint32(de) <= uint32(aE|1) {
		df = aE
		h3 = h2
		goto fo
	}
	EV = int64(*(*uint16)(unsafe.Add(a, uint32(D+aE))))
	df = aE | 2
	h3 = EV<<(uint(base.I64_extend_i32_u(aE<<3))%64) | h2
fo:
	if uint32(de) <= uint32(df) {
		qN = h3
		goto fp
	}
	EW = int64(*(*uint8)(unsafe.Add(a, uint32(D+df))))
	qN = EW<<(uint(base.I64_extend_i32_u(df<<3))%64) | h3
fp:
	EX = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	h4 = EX | qN<<(uint(base.I64_extend_i32_u(dd<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = h4
	if uint32(E) < uint32(bJ) {
		goto fq
	}
	EY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	EZ = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	qO = EZ ^ h4
	qP = EY + qO
	qQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	E0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	qR = qQ + E0
	qS = base.I64_rotl(qQ, int64(13)) ^ qR
	qT = qP + qS
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = qT ^ base.I64_rotl(qS, int64(17))
	qU = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(qT, qU)
	qV = qP ^ base.I64_rotl(qO, int64(16))
	qW = qV + base.I64_rotl(qR, qU)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(qV, int64(21)) ^ qW
	*(*int64)(unsafe.Add(a, uint32(l1))) = qW ^ h4
	bK = bJ
	goto ed
fm:
	EU = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aE = 4
	h2 = EU
	goto fn
fk:
	de = E
	goto fl
fq:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dd + E
	goto ek
eg:
	E5 = int64(*(*uint32)(unsafe.Add(a, uint32(D+dh))))
	aF = ku
	h6 = E5
	goto eh
dw:
	bL = 8 - dj
	AR = base.B2i32(uint32(p) < uint32(bL))
	if uint32(p) < uint32(bL) {
		goto fr
	}
	dk = bL
fs:
	if 4 <= uint32(dk) {
		goto ft
	}
	aG = 0
	h8 = 0
fu:
	if uint32(dk) <= uint32(aG|1) {
		dl = aG
		h9 = h8
		goto fv
	}
	E9 = int64(*(*uint16)(unsafe.Add(a, uint32(F+aG))))
	dl = aG | 2
	h9 = E9<<(uint(base.I64_extend_i32_u(aG<<3))%64) | h8
fv:
	if uint32(dk) <= uint32(dl) {
		re = h9
		goto fw
	}
	Fa = int64(*(*uint8)(unsafe.Add(a, uint32(F+dl))))
	re = Fa<<(uint(base.I64_extend_i32_u(dl<<3))%64) | h9
fw:
	Fb = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	ia = Fb | re<<(uint(base.I64_extend_i32_u(dj<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ia
	if uint32(p) < uint32(bL) {
		goto fx
	}
	Fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fd = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	rf = Fd ^ ia
	rg = Fc + rf
	rh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Fe = *(*int64)(unsafe.Add(a, uint32(l1)))
	ri = rh + Fe
	rj = base.I64_rotl(rh, int64(13)) ^ ri
	rk = rg + rj
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = rk ^ base.I64_rotl(rj, int64(17))
	rl = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(rk, rl)
	rm = rg ^ base.I64_rotl(rf, int64(16))
	rn = rm + base.I64_rotl(ri, rl)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(rm, int64(21)) ^ rn
	*(*int64)(unsafe.Add(a, uint32(l1))) = rn ^ ia
	bM = bL
	goto dx
ft:
	E8 = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aG = 4
	h8 = E8
	goto fu
fr:
	dk = p
	goto fs
fx:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dj + p
	goto dE
dA:
	Fj = int64(*(*uint32)(unsafe.Add(a, uint32(F+dn))))
	aH = kx
	ic = Fj
	goto dB
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	AZ = *(*int32)(unsafe.Add(a, uint32(bN)+264))
	A0 = *(*int32)(unsafe.Add(a, uint32(bN)+268))
	A1 = *(*int32)(unsafe.Add(a, uint32(bO)+264))
	A2 = *(*int32)(unsafe.Add(a, uint32(bO)+268))
	A3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	kF = A3 + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kF
	if kF == 0 {
		goto b
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	A5 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	A6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	kG = A6 + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kG
	if kG == 0 {
		goto b
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(G)))
	kH = A7 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = kH
	if kH == 0 {
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A8 = *(*int32)(unsafe.Add(a, uint32(f1)))
	kI = A8 + 1
	*(*int32)(unsafe.Add(a, uint32(f1))) = kI
	if kI == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	A9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	kJ = A9 + 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = kJ
	if kJ == 0 {
		goto b
	}
	kK = A0 - AZ + (A2 - A1)
	kL = f2
	kM = dr + kK
	kN = bN
	kO = bO
	kP = G
	ds = A5
	kQ = f1
	kR = kK
	kS = A4
	goto dI
fy:
	fY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+264))
	f0 = 2
	kD = *(*int32)(unsafe.Add(a, uint32(fY)+268))
	if kD == fZ {
		goto fz
	}
	kE = fY + fZ<<(uint(f0)%32) + kD<<(uint(f0)%32) + (fZ^-1)<<(uint(f0)%32) + 8
fA:
	AY = *(*int32)(unsafe.Add(a, uint32(kE)))
	dr = AY
	goto d
dF:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	AX = *(*int32)(unsafe.Add(a, uint32(dq)+268))
	kA = *(*int32)(unsafe.Add(a, uint32(dq)+264))
	kB = dq
	kC = dq + kA<<2 + 8
	fX = AX - kA
	goto dH
dG:
	ky = 0
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	switch fW - base.B2i32(fW != ky) {
	default:
	case 1:
		goto fB
	case 2:
		dr = ky
		goto d
	}
	if fW&1 != 0 {
		goto fy
	}
	AV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dr = AV
	goto d
fB:
	kz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	AT = *(*int32)(unsafe.Add(a, uint32(kz)+268))
	AU = *(*int32)(unsafe.Add(a, uint32(kz)+264))
	dr = AT - AU
	goto d
fz:
	kE = 1092152
	goto fA
fC:
	dt = f7
	goto j
q:
	Fn305(m, k0, l1)
	a = m.M
	if uint32(f6) < uint32(f8) {
		aI = f6
		kV = k1
		f4 = f7
		kW = f8
		goto dJ
	}
	goto fC
dK:
	kY = Fn411(m, b+56, aI)
	a = m.M
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kZ = Bc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kZ
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if kY == 0 {
		dt = f5
		goto j
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k0 = kY
	f6 = kZ
	k1 = f5
	f7 = f5
	f8 = Bd
	goto q
dL:
	kX = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kX
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k0 = Bb + aI<<2
	f6 = kX
	k1 = 0
	f7 = f4
	f8 = kW
	goto q
cQ:
	bP = 8 - du
	Bl = base.B2i32(uint32(H) < uint32(bP))
	if uint32(H) < uint32(bP) {
		goto fD
	}
	dv = bP
fE:
	if 4 <= uint32(dv) {
		goto fF
	}
	aK = 0
	ie = 0
fG:
	if uint32(dv) <= uint32(aK|1) {
		dw = aK
		ig = ie
		goto fH
	}
	Fn = int64(*(*uint16)(unsafe.Add(a, uint32(aK)+uint32(_consts[5]))))
	dw = aK | 2
	ig = Fn<<(uint(base.I64_extend_i32_u(aK<<3))%64) | ie
fH:
	if uint32(dv) <= uint32(dw) {
		rG = ig
		goto fI
	}
	Fo = int64(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[5]))))
	rG = Fo<<(uint(base.I64_extend_i32_u(dw<<3))%64) | ig
fI:
	Fp = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	ih = Fp | rG<<(uint(base.I64_extend_i32_u(du<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ih
	if uint32(H) < uint32(bP) {
		goto fJ
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Fr = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	rH = Fr ^ ih
	rI = Fq + rH
	rJ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Fs = *(*int64)(unsafe.Add(a, uint32(l1)))
	rK = rJ + Fs
	rL = base.I64_rotl(rJ, int64(13)) ^ rK
	rM = rI + rL
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = rM ^ base.I64_rotl(rL, int64(17))
	rN = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(rM, rN)
	rO = rI ^ base.I64_rotl(rH, int64(16))
	rP = rO + base.I64_rotl(rK, rN)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(rO, int64(21)) ^ rP
	*(*int64)(unsafe.Add(a, uint32(l1))) = rP ^ ih
	bQ = bP
	goto cR
fF:
	Fm = int64(*(*uint32)(unsafe.Add(a, _consts[5])))
	aK = 4
	ie = Fm
	goto fG
fD:
	dv = H
	goto fE
fJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = du + H
	goto cY
cU:
	Fx = int64(*(*uint32)(unsafe.Add(a, uint32(dy)+uint32(_consts[5]))))
	aL = le
	ij = Fx
	goto cV
cZ:
	bR = 8 - dA
	Bo = base.B2i32(uint32(J) < uint32(bR))
	if uint32(J) < uint32(bR) {
		goto fK
	}
	dB = bR
fL:
	if 4 <= uint32(dB) {
		goto fM
	}
	aM = 0
	il = 0
fN:
	if uint32(dB) <= uint32(aM|1) {
		dC = aM
		im = il
		goto fO
	}
	FB = int64(*(*uint16)(unsafe.Add(a, uint32(I+aM))))
	dC = aM | 2
	im = FB<<(uint(base.I64_extend_i32_u(aM<<3))%64) | il
fO:
	if uint32(dB) <= uint32(dC) {
		r7 = im
		goto fP
	}
	FC = int64(*(*uint8)(unsafe.Add(a, uint32(I+dC))))
	r7 = FC<<(uint(base.I64_extend_i32_u(dC<<3))%64) | im
fP:
	FD = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	in = FD | r7<<(uint(base.I64_extend_i32_u(dA<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = in
	if uint32(J) < uint32(bR) {
		goto fQ
	}
	FE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	FF = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	r8 = FF ^ in
	r9 = FE + r8
	sa = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	FG = *(*int64)(unsafe.Add(a, uint32(l1)))
	sb = sa + FG
	sc = base.I64_rotl(sa, int64(13)) ^ sb
	sd = r9 + sc
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = sd ^ base.I64_rotl(sc, int64(17))
	se = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(sd, se)
	sf = r9 ^ base.I64_rotl(r8, int64(16))
	sg = sf + base.I64_rotl(sb, se)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(sf, int64(21)) ^ sg
	*(*int64)(unsafe.Add(a, uint32(l1))) = sg ^ in
	bS = bR
	goto c0
fM:
	FA = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aM = 4
	il = FA
	goto fN
fK:
	dB = J
	goto fL
fQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dA + J
	goto c7
c3:
	FL = int64(*(*uint32)(unsafe.Add(a, uint32(I+dE))))
	aN = lh
	ip = FL
	goto c4
c8:
	BC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BC
	BD = m.G0
	l = BD - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(l))) = 1086156
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1086140
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 56
	tB = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(tB)%64) | base.I64_extend_i32_u(l+8)
	lu = 16
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(lu)<<(uint(tB)%64) | base.I64_extend_i32_u(l)
	Fn92(m, 1050157, l+lu, 1086188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	if lm == 0 {
		goto fR
	}
	m.T0[lm].(func(*base.Module, int32))(m, lk)
	a = m.M
fR:
	Bx = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	if Bx == 0 {
		goto i
	}
	ln = lk
	goto dc
dd:
	bT = 8 - dH
	Bz = base.B2i32(uint32(L) < uint32(bT))
	if uint32(L) < uint32(bT) {
		goto fS
	}
	dI = bT
fT:
	if 4 <= uint32(dI) {
		goto fU
	}
	aO = 0
	ir = 0
fV:
	if uint32(dI) <= uint32(aO|1) {
		dJ = aO
		is = ir
		goto fW
	}
	FU = int64(*(*uint16)(unsafe.Add(a, uint32(K+aO))))
	dJ = aO | 2
	is = FU<<(uint(base.I64_extend_i32_u(aO<<3))%64) | ir
fW:
	if uint32(dI) <= uint32(dJ) {
		sJ = is
		goto fX
	}
	FV = int64(*(*uint8)(unsafe.Add(a, uint32(K+dJ))))
	sJ = FV<<(uint(base.I64_extend_i32_u(dJ<<3))%64) | is
fX:
	FW = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	it = FW | sJ<<(uint(base.I64_extend_i32_u(dH<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = it
	if uint32(L) < uint32(bT) {
		goto fY
	}
	FX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	FY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	sK = FY ^ it
	sL = FX + sK
	sM = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	FZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	sN = sM + FZ
	sO = base.I64_rotl(sM, int64(13)) ^ sN
	sP = sL + sO
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = sP ^ base.I64_rotl(sO, int64(17))
	sQ = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(sP, sQ)
	sR = sL ^ base.I64_rotl(sK, int64(16))
	sS = sR + base.I64_rotl(sN, sQ)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(sR, int64(21)) ^ sS
	*(*int64)(unsafe.Add(a, uint32(l1))) = sS ^ it
	bU = bT
	goto de
fU:
	FT = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	aO = 4
	ir = FT
	goto fV
fS:
	dI = L
	goto fT
fY:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dH + L
	goto dl
dh:
	F4 = int64(*(*uint32)(unsafe.Add(a, uint32(K+dL))))
	aP = lq
	iv = F4
	goto di
dm:
	bV = 8 - dN
	BB = base.B2i32(uint32(O) < uint32(bV))
	if uint32(O) < uint32(bV) {
		goto fZ
	}
	dO = bV
f0:
	if 4 <= uint32(dO) {
		goto f1
	}
	aQ = 0
	ix = 0
f2:
	if uint32(dO) <= uint32(aQ|1) {
		dP = aQ
		iy = ix
		goto f3
	}
	F8 = int64(*(*uint16)(unsafe.Add(a, uint32(N+aQ))))
	dP = aQ | 2
	iy = F8<<(uint(base.I64_extend_i32_u(aQ<<3))%64) | ix
f3:
	if uint32(dO) <= uint32(dP) {
		ta = iy
		goto f4
	}
	F9 = int64(*(*uint8)(unsafe.Add(a, uint32(N+dP))))
	ta = F9<<(uint(base.I64_extend_i32_u(dP<<3))%64) | iy
f4:
	Ga = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	iz = Ga | ta<<(uint(base.I64_extend_i32_u(dN<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = iz
	if uint32(O) < uint32(bV) {
		goto f5
	}
	Gb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Gc = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	tb = Gc ^ iz
	tc = Gb + tb
	td = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Gd = *(*int64)(unsafe.Add(a, uint32(l1)))
	te = td + Gd
	tf = base.I64_rotl(td, int64(13)) ^ te
	tg = tc + tf
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = tg ^ base.I64_rotl(tf, int64(17))
	th = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(tg, th)
	ti = tc ^ base.I64_rotl(tb, int64(16))
	tj = ti + base.I64_rotl(te, th)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(ti, int64(21)) ^ tj
	*(*int64)(unsafe.Add(a, uint32(l1))) = tj ^ iz
	bW = bV
	goto dn
f1:
	F7 = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	aQ = 4
	ix = F7
	goto f2
fZ:
	dO = O
	goto f0
f5:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dN + O
	goto du
dq:
	Gi = int64(*(*uint32)(unsafe.Add(a, uint32(N+dR))))
	aR = lt
	iB = Gi
	goto dr
cf:
	bX = 8 - dT
	BF = base.B2i32(uint32(Q) < uint32(bX))
	if uint32(Q) < uint32(bX) {
		goto f6
	}
	dU = bX
f7:
	if 4 <= uint32(dU) {
		goto f8
	}
	aS = 0
	iD = 0
f9:
	if uint32(dU) <= uint32(aS|1) {
		dV = aS
		iE = iD
		goto ga
	}
	Gm = int64(*(*uint16)(unsafe.Add(a, uint32(P+aS))))
	dV = aS | 2
	iE = Gm<<(uint(base.I64_extend_i32_u(aS<<3))%64) | iD
ga:
	if uint32(dU) <= uint32(dV) {
		tC = iE
		goto gb
	}
	Gn = int64(*(*uint8)(unsafe.Add(a, uint32(P+dV))))
	tC = Gn<<(uint(base.I64_extend_i32_u(dV<<3))%64) | iE
gb:
	Go = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	iF = Go | tC<<(uint(base.I64_extend_i32_u(dT<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = iF
	if uint32(Q) < uint32(bX) {
		goto gc
	}
	Gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Gq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	tD = Gq ^ iF
	tE = Gp + tD
	tF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Gr = *(*int64)(unsafe.Add(a, uint32(l1)))
	tG = tF + Gr
	tH = base.I64_rotl(tF, int64(13)) ^ tG
	tI = tE + tH
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = tI ^ base.I64_rotl(tH, int64(17))
	tJ = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(tI, tJ)
	tK = tE ^ base.I64_rotl(tD, int64(16))
	tL = tK + base.I64_rotl(tG, tJ)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(tK, int64(21)) ^ tL
	*(*int64)(unsafe.Add(a, uint32(l1))) = tL ^ iF
	bY = bX
	goto cg
f8:
	Gl = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	aS = 4
	iD = Gl
	goto f9
f6:
	dU = Q
	goto f7
gc:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dT + Q
	goto cn
cj:
	Gw = int64(*(*uint32)(unsafe.Add(a, uint32(P+dX))))
	aT = lx
	iH = Gw
	goto ck
co:
	bZ = 8 - dZ
	BH = base.B2i32(uint32(S) < uint32(bZ))
	if uint32(S) < uint32(bZ) {
		goto gd
	}
	d0 = bZ
ge:
	if 4 <= uint32(d0) {
		goto gf
	}
	aU = 0
	iJ = 0
gg:
	if uint32(d0) <= uint32(aU|1) {
		d1 = aU
		iK = iJ
		goto gh
	}
	GA = int64(*(*uint16)(unsafe.Add(a, uint32(R+aU))))
	d1 = aU | 2
	iK = GA<<(uint(base.I64_extend_i32_u(aU<<3))%64) | iJ
gh:
	if uint32(d0) <= uint32(d1) {
		t3 = iK
		goto gi
	}
	GB = int64(*(*uint8)(unsafe.Add(a, uint32(R+d1))))
	t3 = GB<<(uint(base.I64_extend_i32_u(d1<<3))%64) | iK
gi:
	GC = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	iL = GC | t3<<(uint(base.I64_extend_i32_u(dZ<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = iL
	if uint32(S) < uint32(bZ) {
		goto gj
	}
	GD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	GE = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	t4 = GE ^ iL
	t5 = GD + t4
	t6 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	GF = *(*int64)(unsafe.Add(a, uint32(l1)))
	t7 = t6 + GF
	t8 = base.I64_rotl(t6, int64(13)) ^ t7
	t9 = t5 + t8
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = t9 ^ base.I64_rotl(t8, int64(17))
	ua = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(t9, ua)
	ub = t5 ^ base.I64_rotl(t4, int64(16))
	uc = ub + base.I64_rotl(t7, ua)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(ub, int64(21)) ^ uc
	*(*int64)(unsafe.Add(a, uint32(l1))) = uc ^ iL
	b0 = bZ
	goto cp
gf:
	Gz = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	aU = 4
	iJ = Gz
	goto gg
gd:
	d0 = S
	goto ge
gj:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = dZ + S
	goto cw
cs:
	GK = int64(*(*uint32)(unsafe.Add(a, uint32(R+d3))))
	aV = lB
	iN = GK
	goto ct
cx:
	b1 = 8 - d5
	BJ = base.B2i32(uint32(V) < uint32(b1))
	if uint32(V) < uint32(b1) {
		goto gk
	}
	d6 = b1
gl:
	if 4 <= uint32(d6) {
		goto gm
	}
	aW = 0
	iP = 0
gn:
	if uint32(d6) <= uint32(aW|1) {
		d7 = aW
		iQ = iP
		goto gp
	}
	GO = int64(*(*uint16)(unsafe.Add(a, uint32(U+aW))))
	d7 = aW | 2
	iQ = GO<<(uint(base.I64_extend_i32_u(aW<<3))%64) | iP
gp:
	if uint32(d6) <= uint32(d7) {
		uu = iQ
		goto gq
	}
	GP = int64(*(*uint8)(unsafe.Add(a, uint32(U+d7))))
	uu = GP<<(uint(base.I64_extend_i32_u(d7<<3))%64) | iQ
gq:
	GQ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	iR = GQ | uu<<(uint(base.I64_extend_i32_u(d5<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = iR
	if uint32(V) < uint32(b1) {
		goto gr
	}
	GR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	GS = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	uv = GS ^ iR
	uw = GR + uv
	ux = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	GT = *(*int64)(unsafe.Add(a, uint32(l1)))
	uy = ux + GT
	uz = base.I64_rotl(ux, int64(13)) ^ uy
	uA = uw + uz
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = uA ^ base.I64_rotl(uz, int64(17))
	uB = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(uA, uB)
	uC = uw ^ base.I64_rotl(uv, int64(16))
	uD = uC + base.I64_rotl(uy, uB)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(uC, int64(21)) ^ uD
	*(*int64)(unsafe.Add(a, uint32(l1))) = uD ^ iR
	b2 = b1
	goto cy
gm:
	GN = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	aW = 4
	iP = GN
	goto gn
gk:
	d6 = V
	goto gl
gr:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = d5 + V
	goto cF
cB:
	GY = int64(*(*uint32)(unsafe.Add(a, uint32(U+d9))))
	aX = lF
	iT = GY
	goto cC
cG:
	b3 = 8 - eb
	BL = base.B2i32(uint32(W) < uint32(b3))
	if uint32(W) < uint32(b3) {
		goto gs
	}
	ec = b3
gt:
	if 4 <= uint32(ec) {
		goto gu
	}
	aY = 0
	iV = 0
gv:
	if uint32(ec) <= uint32(aY|1) {
		ed = aY
		iW = iV
		goto gw
	}
	G3 = int64(*(*uint16)(unsafe.Add(a, uint32(T+aY))))
	ed = aY | 2
	iW = G3<<(uint(base.I64_extend_i32_u(aY<<3))%64) | iV
gw:
	if uint32(ec) <= uint32(ed) {
		uV = iW
		goto gx
	}
	G4 = int64(*(*uint8)(unsafe.Add(a, uint32(T+ed))))
	uV = G4<<(uint(base.I64_extend_i32_u(ed<<3))%64) | iW
gx:
	G5 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	iX = G5 | uV<<(uint(base.I64_extend_i32_u(eb<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = iX
	if uint32(W) < uint32(b3) {
		goto gy
	}
	G6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	uW = G7 ^ iX
	uX = G6 + uW
	uY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	G8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	uZ = uY + G8
	u0 = base.I64_rotl(uY, int64(13)) ^ uZ
	u1 = uX + u0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = u1 ^ base.I64_rotl(u0, int64(17))
	u2 = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(u1, u2)
	u3 = uX ^ base.I64_rotl(uW, int64(16))
	u4 = u3 + base.I64_rotl(uZ, u2)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(u3, int64(21)) ^ u4
	*(*int64)(unsafe.Add(a, uint32(l1))) = u4 ^ iX
	b4 = b3
	goto cH
gu:
	G2 = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	aY = 4
	iV = G2
	goto gv
gs:
	ec = W
	goto gt
gy:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eb + W
	goto cO
cK:
	Hd = int64(*(*uint32)(unsafe.Add(a, uint32(T+ef))))
	aZ = lI
	iZ = Hd
	goto cL
b5:
	b5 = 8 - eh
	BN = base.B2i32(uint32(Y) < uint32(b5))
	if uint32(Y) < uint32(b5) {
		goto gz
	}
	ei = b5
gA:
	if 4 <= uint32(ei) {
		goto gB
	}
	a0 = 0
	i1 = 0
gC:
	if uint32(ei) <= uint32(a0|1) {
		ej = a0
		i2 = i1
		goto gD
	}
	Hh = int64(*(*uint16)(unsafe.Add(a, uint32(X+a0))))
	ej = a0 | 2
	i2 = Hh<<(uint(base.I64_extend_i32_u(a0<<3))%64) | i1
gD:
	if uint32(ei) <= uint32(ej) {
		vm = i2
		goto gE
	}
	Hi = int64(*(*uint8)(unsafe.Add(a, uint32(X+ej))))
	vm = Hi<<(uint(base.I64_extend_i32_u(ej<<3))%64) | i2
gE:
	Hj = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	i3 = Hj | vm<<(uint(base.I64_extend_i32_u(eh<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = i3
	if uint32(Y) < uint32(b5) {
		goto gF
	}
	Hk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Hl = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	vn = Hl ^ i3
	vo = Hk + vn
	vp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Hm = *(*int64)(unsafe.Add(a, uint32(l1)))
	vq = vp + Hm
	vr = base.I64_rotl(vp, int64(13)) ^ vq
	vs = vo + vr
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = vs ^ base.I64_rotl(vr, int64(17))
	vt = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(vs, vt)
	vu = vo ^ base.I64_rotl(vn, int64(16))
	vv = vu + base.I64_rotl(vq, vt)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(vu, int64(21)) ^ vv
	*(*int64)(unsafe.Add(a, uint32(l1))) = vv ^ i3
	b6 = b5
	goto b6
gB:
	Hg = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	a0 = 4
	i1 = Hg
	goto gC
gz:
	ei = Y
	goto gA
gF:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eh + Y
	goto cd
b9:
	Hr = int64(*(*uint32)(unsafe.Add(a, uint32(X+el))))
	a1 = lM
	i5 = Hr
	goto ca
bC:
	b7 = 8 - en
	BP = base.B2i32(uint32(aa) < uint32(b7))
	if uint32(aa) < uint32(b7) {
		goto gG
	}
	eo = b7
gH:
	if 4 <= uint32(eo) {
		goto gI
	}
	a2 = 0
	i7 = 0
gJ:
	if uint32(eo) <= uint32(a2|1) {
		ep = a2
		i8 = i7
		goto gK
	}
	Hv = int64(*(*uint16)(unsafe.Add(a, uint32(Z+a2))))
	ep = a2 | 2
	i8 = Hv<<(uint(base.I64_extend_i32_u(a2<<3))%64) | i7
gK:
	if uint32(eo) <= uint32(ep) {
		vN = i8
		goto gL
	}
	Hw = int64(*(*uint8)(unsafe.Add(a, uint32(Z+ep))))
	vN = Hw<<(uint(base.I64_extend_i32_u(ep<<3))%64) | i8
gL:
	Hx = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	i9 = Hx | vN<<(uint(base.I64_extend_i32_u(en<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = i9
	if uint32(aa) < uint32(b7) {
		goto gM
	}
	Hy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Hz = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	vO = Hz ^ i9
	vP = Hy + vO
	vQ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	HA = *(*int64)(unsafe.Add(a, uint32(l1)))
	vR = vQ + HA
	vS = base.I64_rotl(vQ, int64(13)) ^ vR
	vT = vP + vS
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = vT ^ base.I64_rotl(vS, int64(17))
	vU = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(vT, vU)
	vV = vP ^ base.I64_rotl(vO, int64(16))
	vW = vV + base.I64_rotl(vR, vU)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(vV, int64(21)) ^ vW
	*(*int64)(unsafe.Add(a, uint32(l1))) = vW ^ i9
	b8 = b7
	goto bD
gI:
	Hu = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	a2 = 4
	i7 = Hu
	goto gJ
gG:
	eo = aa
	goto gH
gM:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = en + aa
	goto bK
bG:
	HF = int64(*(*uint32)(unsafe.Add(a, uint32(Z+er))))
	a3 = lP
	jb = HF
	goto bH
bL:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	BR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = BQ
	r = BR
	goto bM
bN:
	b9 = 8 - et
	BT = base.B2i32(uint32(q) < uint32(b9))
	if uint32(q) < uint32(b9) {
		goto gN
	}
	eu = b9
gO:
	if 4 <= uint32(eu) {
		goto gP
	}
	a4 = 0
	jd = 0
gQ:
	if uint32(eu) <= uint32(a4|1) {
		ev = a4
		je = jd
		goto gR
	}
	HJ = int64(*(*uint16)(unsafe.Add(a, uint32(r+a4))))
	ev = a4 | 2
	je = HJ<<(uint(base.I64_extend_i32_u(a4<<3))%64) | jd
gR:
	if uint32(eu) <= uint32(ev) {
		we = je
		goto gS
	}
	HK = int64(*(*uint8)(unsafe.Add(a, uint32(r+ev))))
	we = HK<<(uint(base.I64_extend_i32_u(ev<<3))%64) | je
gS:
	HL = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jf = HL | we<<(uint(base.I64_extend_i32_u(et<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jf
	if uint32(q) < uint32(b9) {
		goto gT
	}
	HM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	HN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	wf = HN ^ jf
	wg = HM + wf
	wh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	HO = *(*int64)(unsafe.Add(a, uint32(l1)))
	wi = wh + HO
	wj = base.I64_rotl(wh, int64(13)) ^ wi
	wk = wg + wj
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = wk ^ base.I64_rotl(wj, int64(17))
	wl = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(wk, wl)
	wm = wg ^ base.I64_rotl(wf, int64(16))
	wn = wm + base.I64_rotl(wi, wl)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(wm, int64(21)) ^ wn
	*(*int64)(unsafe.Add(a, uint32(l1))) = wn ^ jf
	ca = b9
	goto bO
gP:
	HI = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	a4 = 4
	jd = HI
	goto gQ
gN:
	eu = q
	goto gO
gT:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = et + q
	goto bV
bR:
	HT = int64(*(*uint32)(unsafe.Add(a, uint32(r+ex))))
	a5 = lT
	jh = HT
	goto bS
bW:
	cb = 8 - ez
	BW = base.B2i32(uint32(ac) < uint32(cb))
	if uint32(ac) < uint32(cb) {
		goto gU
	}
	eA = cb
gV:
	if 4 <= uint32(eA) {
		goto gW
	}
	a6 = 0
	jj = 0
gX:
	if uint32(eA) <= uint32(a6|1) {
		eB = a6
		jk = jj
		goto gY
	}
	HX = int64(*(*uint16)(unsafe.Add(a, uint32(ab+a6))))
	eB = a6 | 2
	jk = HX<<(uint(base.I64_extend_i32_u(a6<<3))%64) | jj
gY:
	if uint32(eA) <= uint32(eB) {
		wF = jk
		goto gZ
	}
	HY = int64(*(*uint8)(unsafe.Add(a, uint32(ab+eB))))
	wF = HY<<(uint(base.I64_extend_i32_u(eB<<3))%64) | jk
gZ:
	HZ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jl = HZ | wF<<(uint(base.I64_extend_i32_u(ez<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jl
	if uint32(ac) < uint32(cb) {
		goto g0
	}
	H0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	wG = H1 ^ jl
	wH = H0 + wG
	wI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	H2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	wJ = wI + H2
	wK = base.I64_rotl(wI, int64(13)) ^ wJ
	wL = wH + wK
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = wL ^ base.I64_rotl(wK, int64(17))
	wM = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(wL, wM)
	wN = wH ^ base.I64_rotl(wG, int64(16))
	wO = wN + base.I64_rotl(wJ, wM)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(wN, int64(21)) ^ wO
	*(*int64)(unsafe.Add(a, uint32(l1))) = wO ^ jl
	cc = cb
	goto bX
gW:
	HW = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	a6 = 4
	jj = HW
	goto gX
gU:
	eA = ac
	goto gV
g0:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ez + ac
	goto b4
b0:
	H7 = int64(*(*uint32)(unsafe.Add(a, uint32(ab+eD))))
	a7 = lW
	jn = H7
	goto b1
bf:
	cd = 8 - eF
	B0 = base.B2i32(uint32(ae) < uint32(cd))
	if uint32(ae) < uint32(cd) {
		goto g1
	}
	eG = cd
g2:
	if 4 <= uint32(eG) {
		goto g3
	}
	a8 = 0
	jp = 0
g4:
	if uint32(eG) <= uint32(a8|1) {
		eH = a8
		jq = jp
		goto g5
	}
	Ib = int64(*(*uint16)(unsafe.Add(a, uint32(ad+a8))))
	eH = a8 | 2
	jq = Ib<<(uint(base.I64_extend_i32_u(a8<<3))%64) | jp
g5:
	if uint32(eG) <= uint32(eH) {
		w6 = jq
		goto g6
	}
	Ic = int64(*(*uint8)(unsafe.Add(a, uint32(ad+eH))))
	w6 = Ic<<(uint(base.I64_extend_i32_u(eH<<3))%64) | jq
g6:
	Id = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jr = Id | w6<<(uint(base.I64_extend_i32_u(eF<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jr
	if uint32(ae) < uint32(cd) {
		goto g7
	}
	Ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	If = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	w7 = If ^ jr
	w8 = Ie + w7
	w9 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Ig = *(*int64)(unsafe.Add(a, uint32(l1)))
	xa = w9 + Ig
	xb = base.I64_rotl(w9, int64(13)) ^ xa
	xc = w8 + xb
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = xc ^ base.I64_rotl(xb, int64(17))
	xd = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(xc, xd)
	xe = w8 ^ base.I64_rotl(w7, int64(16))
	xf = xe + base.I64_rotl(xa, xd)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(xe, int64(21)) ^ xf
	*(*int64)(unsafe.Add(a, uint32(l1))) = xf ^ jr
	ce = cd
	goto bg
g3:
	Ia = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	a8 = 4
	jp = Ia
	goto g4
g1:
	eG = ae
	goto g2
g7:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eF + ae
	goto bn
bj:
	Il = int64(*(*uint32)(unsafe.Add(a, uint32(ad+eJ))))
	a9 = lZ
	jt = Il
	goto bk
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B8 = *(*int32)(unsafe.Add(a, uint32(cf)+264))
	B9 = *(*int32)(unsafe.Add(a, uint32(cf)+268))
	Ca = *(*int32)(unsafe.Add(a, uint32(cg)+264))
	Cb = *(*int32)(unsafe.Add(a, uint32(cg)+268))
	Cc = *(*int32)(unsafe.Add(a, uint32(cg)))
	l9 = Cc + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = l9
	if l9 == 0 {
		goto c
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Ce = *(*int32)(unsafe.Add(a, uint32(k)+24))
	Cf = *(*int32)(unsafe.Add(a, uint32(cf)))
	ma = Cf + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ma
	if ma == 0 {
		goto c
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(af)))
	mb = Cg + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = mb
	if mb == 0 {
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Ch = *(*int32)(unsafe.Add(a, uint32(gG)))
	mc = Ch + 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = mc
	if mc == 0 {
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Ci = *(*int32)(unsafe.Add(a, uint32(gH)))
	md = Ci + 1
	*(*int32)(unsafe.Add(a, uint32(gH))) = md
	if md == 0 {
		goto c
	}
	me = B9 - B8 + (Cb - Ca)
	mf = gH
	mg = eN + me
	mh = cf
	mi = cg
	mj = af
	eO = Ce
	mk = gG
	ml = me
	mm = Cd
	goto br
g8:
	gD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+264))
	gF = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(gD)+268))
	if l7 == gE {
		goto g9
	}
	l8 = gD + gE<<(uint(gF)%32) + l7<<(uint(gF)%32) + (gE^-1)<<(uint(gF)%32) + 8
ha:
	B7 = *(*int32)(unsafe.Add(a, uint32(l8)))
	eN = B7
	goto e
bo:
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B6 = *(*int32)(unsafe.Add(a, uint32(eM)+268))
	l4 = *(*int32)(unsafe.Add(a, uint32(eM)+264))
	l5 = eM
	l6 = eM + l4<<2 + 8
	gC = B6 - l4
	goto bq
bp:
	l2 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	switch gB - base.B2i32(gB != l2) {
	default:
	case 1:
		goto hb
	case 2:
		eN = l2
		goto e
	}
	if gB&1 != 0 {
		goto g8
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eN = B4
	goto e
hb:
	l3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B2 = *(*int32)(unsafe.Add(a, uint32(l3)+268))
	B3 = *(*int32)(unsafe.Add(a, uint32(l3)+264))
	eN = B2 - B3
	goto e
g9:
	l8 = 1092152
	goto ha
hc:
	eP = gM
	goto h
r:
	Fn305(m, mu, l1)
	a = m.M
	if uint32(gL) < uint32(gN) {
		ba = gL
		mp = mv
		gJ = gM
		mq = gN
		goto bs
	}
	goto hc
bt:
	ms = Fn411(m, b+56, ba)
	a = m.M
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mt = Cl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mt
	gK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ms == 0 {
		eP = gK
		goto h
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mu = ms
	gL = mt
	mv = gK
	gM = gK
	gN = Cm
	goto r
bu:
	mr = ba + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mr
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mu = Ck + ba<<2
	gL = mr
	mv = 0
	gM = gJ
	gN = mq
	goto r
aH:
	ch = 8 - eQ
	Ct = base.B2i32(uint32(ah) < uint32(ch))
	if uint32(ah) < uint32(ch) {
		goto hd
	}
	eR = ch
he:
	if 4 <= uint32(eR) {
		goto hf
	}
	bc = 0
	jv = 0
hg:
	if uint32(eR) <= uint32(bc|1) {
		eS = bc
		jw = jv
		goto hh
	}
	Ip = int64(*(*uint16)(unsafe.Add(a, uint32(ag+bc))))
	eS = bc | 2
	jw = Ip<<(uint(base.I64_extend_i32_u(bc<<3))%64) | jv
hh:
	if uint32(eR) <= uint32(eS) {
		xy = jw
		goto hi
	}
	Iq = int64(*(*uint8)(unsafe.Add(a, uint32(ag+eS))))
	xy = Iq<<(uint(base.I64_extend_i32_u(eS<<3))%64) | jw
hi:
	Ir = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jx = Ir | xy<<(uint(base.I64_extend_i32_u(eQ<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jx
	if uint32(ah) < uint32(ch) {
		goto hj
	}
	Is = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	It = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	xz = It ^ jx
	xA = Is + xz
	xB = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Iu = *(*int64)(unsafe.Add(a, uint32(l1)))
	xC = xB + Iu
	xD = base.I64_rotl(xB, int64(13)) ^ xC
	xE = xA + xD
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = xE ^ base.I64_rotl(xD, int64(17))
	xF = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(xE, xF)
	xG = xA ^ base.I64_rotl(xz, int64(16))
	xH = xG + base.I64_rotl(xC, xF)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(xG, int64(21)) ^ xH
	*(*int64)(unsafe.Add(a, uint32(l1))) = xH ^ jx
	ci = ch
	goto aI
hf:
	Io = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	bc = 4
	jv = Io
	goto hg
hd:
	eR = ah
	goto he
hj:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = eQ + ah
	goto aP
aL:
	Iz = int64(*(*uint32)(unsafe.Add(a, uint32(ag+eU))))
	bd = mI
	jz = Iz
	goto aM
aQ:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	x0 = 0
	gV = ck
	x1 = x0
	x2 = x0
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	mV = b + 24
	Fn268(m, gV, mV)
	a = m.M
	Fn268(m, gV+4, mV)
	a = m.M
	IC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	x3 = IC * -49064778989728563
	x4 = 33
	x5 = (int64(uint64(x3)>>(uint(x4)%64)) ^ x3) * -4265267296055464877
	x6 = int64(uint64(x5)>>(uint(x4)%64)) ^ x5 + x1
	x7 = x2 + 1
	e = b + 56
	CF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cl = CF
hl:
	if cl == 0 {
		goto s
	}
	CG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cl == CG {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl + 8
	m6 = cl
hn:
	CN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = CN + -1
	cm = m6
k:
	if cm != 0 {
		gV = cm
		x1 = x6
		x2 = x7
		goto hk
	}
	x8 = x6
	x9 = x7
	goto aV
n:
	eX = 0
	mK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mK == eX {
		ck = eX
		goto g
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = mK
	mL = Cy
t:
	mM = be << 3
	mN = mL + mM
	mO = mN + -4
	gQ = *(*int32)(unsafe.Add(a, uint32(mO)))
	if gQ == 0 {
		goto ho
	}
	mP = base.I32_ctz(gQ)
	*(*int32)(unsafe.Add(a, uint32(mO))) = gQ & base.I32_rotl(int32(-2), mP)
	Cz = *(*int32)(unsafe.Add(a, uint32(mN+-8)))
	eY = Cz + mP<<4
	mQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if mQ == 2 {
		goto hp
	}
	switch mQ {
	default:
	case 1:
		goto hq
	}
	mU = eY + 8
	goto aT
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto n
hp:
	mR = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(mR)+520))
	CD = *(*int32)(unsafe.Add(a, uint32(d)))
	if be != CD {
		goto hr
	}
	Fn404(m, d)
	a = m.M
hr:
	gU = be + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gU
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = mS + mM
	*(*int32)(unsafe.Add(a, uint32(mT)+4)) = CC
	*(*int32)(unsafe.Add(a, uint32(mT))) = mR + 8
	if gU == 0 {
		ck = eX
		goto g
	}
	be = gU
	mL = mS
	goto t
hq:
	gS = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gT
	CA = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = CA
	CB = *(*int32)(unsafe.Add(a, uint32(gS)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gT + CB<<3
	cj = gT
	goto aR
ho:
	gR = be + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gR
	if gR == 0 {
		ck = eX
		goto g
	}
	be = gR
	goto t
s:
	eZ = 0
	mW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mW == eZ {
		cm = eZ
		goto k
	}
	CH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = mW
	mX = CH
u:
	mY = bf << 3
	mZ = mX + mY
	m0 = mZ + -4
	gW = *(*int32)(unsafe.Add(a, uint32(m0)))
	if gW == 0 {
		goto hs
	}
	m1 = base.I32_ctz(gW)
	*(*int32)(unsafe.Add(a, uint32(m0))) = gW & base.I32_rotl(int32(-2), m1)
	CI = *(*int32)(unsafe.Add(a, uint32(mZ+-8)))
	e0 = CI + m1<<4
	m2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if m2 == 2 {
		goto ht
	}
	switch m2 {
	default:
	case 1:
		goto hu
	}
	m6 = e0 + 8
	goto hn
hm:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto s
ht:
	m3 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	CL = *(*int32)(unsafe.Add(a, uint32(m3)+520))
	CM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf != CM {
		goto hv
	}
	Fn404(m, e)
	a = m.M
hv:
	g0 = bf + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g0
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m5 = m4 + mY
	*(*int32)(unsafe.Add(a, uint32(m5)+4)) = CL
	*(*int32)(unsafe.Add(a, uint32(m5))) = m3 + 8
	if g0 == 0 {
		cm = eZ
		goto k
	}
	bf = g0
	mX = m4
	goto u
hu:
	gY = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gZ
	CJ = *(*int32)(unsafe.Add(a, uint32(gY)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = CJ
	CK = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = gZ + CK<<3
	cl = gZ
	goto hl
hs:
	gX = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gX
	if gX == 0 {
		cm = eZ
		goto k
	}
	bf = gX
	goto u
aW:
	cn = 8 - e1
	CR = base.B2i32(uint32(aj) < uint32(cn))
	if uint32(aj) < uint32(cn) {
		goto hw
	}
	e2 = cn
hx:
	if 4 <= uint32(e2) {
		goto hy
	}
	bg = 0
	jB = 0
hz:
	if uint32(e2) <= uint32(bg|1) {
		e3 = bg
		jC = jB
		goto hA
	}
	IE = int64(*(*uint16)(unsafe.Add(a, uint32(ai+bg))))
	e3 = bg | 2
	jC = IE<<(uint(base.I64_extend_i32_u(bg<<3))%64) | jB
hA:
	if uint32(e2) <= uint32(e3) {
		ya = jC
		goto hB
	}
	IF = int64(*(*uint8)(unsafe.Add(a, uint32(ai+e3))))
	ya = IF<<(uint(base.I64_extend_i32_u(e3<<3))%64) | jC
hB:
	IG = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jD = IG | ya<<(uint(base.I64_extend_i32_u(e1<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jD
	if uint32(aj) < uint32(cn) {
		goto hC
	}
	IH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	II = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	yb = II ^ jD
	yc = IH + yb
	yd = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	IJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	ye = yd + IJ
	yf = base.I64_rotl(yd, int64(13)) ^ ye
	yg = yc + yf
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = yg ^ base.I64_rotl(yf, int64(17))
	yh = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(yg, yh)
	yi = yc ^ base.I64_rotl(yb, int64(16))
	yj = yi + base.I64_rotl(ye, yh)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(yi, int64(21)) ^ yj
	*(*int64)(unsafe.Add(a, uint32(l1))) = yj ^ jD
	co = cn
	goto aX
hy:
	ID = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	bg = 4
	jB = ID
	goto hz
hw:
	e2 = aj
	goto hx
hC:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e1 + aj
	goto a4
a0:
	IO = int64(*(*uint32)(unsafe.Add(a, uint32(ai+e5))))
	bh = m9
	jF = IO
	goto a1
a5:
	cp = 8 - e7
	CT = base.B2i32(uint32(al) < uint32(cp))
	if uint32(al) < uint32(cp) {
		goto hD
	}
	e8 = cp
hE:
	if 4 <= uint32(e8) {
		goto hF
	}
	bi = 0
	jH = 0
hG:
	if uint32(e8) <= uint32(bi|1) {
		e9 = bi
		jI = jH
		goto hH
	}
	IS = int64(*(*uint16)(unsafe.Add(a, uint32(ak+bi))))
	e9 = bi | 2
	jI = IS<<(uint(base.I64_extend_i32_u(bi<<3))%64) | jH
hH:
	if uint32(e8) <= uint32(e9) {
		yB = jI
		goto hI
	}
	IT = int64(*(*uint8)(unsafe.Add(a, uint32(ak+e9))))
	yB = IT<<(uint(base.I64_extend_i32_u(e9<<3))%64) | jI
hI:
	IU = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jJ = IU | yB<<(uint(base.I64_extend_i32_u(e7<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jJ
	if uint32(al) < uint32(cp) {
		goto hJ
	}
	IV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	IW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	yC = IW ^ jJ
	yD = IV + yC
	yE = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	IX = *(*int64)(unsafe.Add(a, uint32(l1)))
	yF = yE + IX
	yG = base.I64_rotl(yE, int64(13)) ^ yF
	yH = yD + yG
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = yH ^ base.I64_rotl(yG, int64(17))
	yI = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(yH, yI)
	yJ = yD ^ base.I64_rotl(yC, int64(16))
	yK = yJ + base.I64_rotl(yF, yI)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(yJ, int64(21)) ^ yK
	*(*int64)(unsafe.Add(a, uint32(l1))) = yK ^ jJ
	cq = cp
	goto a6
hF:
	IR = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	bi = 4
	jH = IR
	goto hG
hD:
	e8 = al
	goto hE
hJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e7 + al
	goto bd
a9:
	I2 = int64(*(*uint32)(unsafe.Add(a, uint32(ak+fb))))
	bj = nc
	jL = I2
	goto ba
aa:
	cr = 8 - fd
	CV = base.B2i32(uint32(an) < uint32(cr))
	if uint32(an) < uint32(cr) {
		goto hK
	}
	fe = cr
hL:
	if 4 <= uint32(fe) {
		goto hM
	}
	bk = 0
	jN = 0
hN:
	if uint32(fe) <= uint32(bk|1) {
		ff = bk
		jO = jN
		goto hO
	}
	I6 = int64(*(*uint16)(unsafe.Add(a, uint32(am+bk))))
	ff = bk | 2
	jO = I6<<(uint(base.I64_extend_i32_u(bk<<3))%64) | jN
hO:
	if uint32(fe) <= uint32(ff) {
		y2 = jO
		goto hP
	}
	I7 = int64(*(*uint8)(unsafe.Add(a, uint32(am+ff))))
	y2 = I7<<(uint(base.I64_extend_i32_u(ff<<3))%64) | jO
hP:
	I8 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jP = I8 | y2<<(uint(base.I64_extend_i32_u(fd<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jP
	if uint32(an) < uint32(cr) {
		goto hQ
	}
	I9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ja = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	y3 = Ja ^ jP
	y4 = I9 + y3
	y5 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Jb = *(*int64)(unsafe.Add(a, uint32(l1)))
	y6 = y5 + Jb
	y7 = base.I64_rotl(y5, int64(13)) ^ y6
	y8 = y4 + y7
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = y8 ^ base.I64_rotl(y7, int64(17))
	y9 = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(y8, y9)
	za = y4 ^ base.I64_rotl(y3, int64(16))
	zb = za + base.I64_rotl(y6, y9)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(za, int64(21)) ^ zb
	*(*int64)(unsafe.Add(a, uint32(l1))) = zb ^ jP
	cs = cr
	goto ab
hM:
	I5 = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bk = 4
	jN = I5
	goto hN
hK:
	fe = an
	goto hL
hQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fd + an
	goto ai
ae:
	Jg = int64(*(*uint32)(unsafe.Add(a, uint32(am+fh))))
	bl = nf
	jR = Jg
	goto af
am:
	zu = 0
	zv = zu
	zw = zu
	bn = cu
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	switch ns&3 + -1 {
	default:
	case 1, 2:
		goto hS
	}
	fm = bn + 1
	bo = int32(uint32(ns) >> 2)
hT:
	if uint32(bo) < 4 {
		cv = 0
		cw = fm
		bq = bo
		goto v
	}
	nt = bo + -4
	nu = int32(uint32(nt)>>2) + 1
	nv = nu & 3
	if uint32(nt) < 12 {
		nA = 0
		nB = fm
		nC = bo
		goto hU
	}
	nw = 0
	bp = fm
	nx = nu & 2147483644
	ny = bo
hV:
	C9 = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	Da = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	Db = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	Dc = *(*int32)(unsafe.Add(a, uint32(bp)))
	fn = 5
	fo = 656542357
	hc = (C9 ^ base.I32_rotl((Da^base.I32_rotl((Db^base.I32_rotl((Dc^base.I32_rotl(nw, fn))*fo, fn))*fo, fn))*fo, fn)) * fo
	hd = ny + -16
	he = bp + 16
	nz = nx + -4
	if nz != 0 {
		nw = hc
		bp = he
		nx = nz
		ny = hd
		goto hV
	}
	if nv == 0 {
		cv = hc
		cw = he
		bq = hd
		goto v
	}
	nA = hc
	nB = he
	nC = hd
hU:
	nD = nv
	nE = nA
	hf = nB
	nF = nC
hW:
	nG = nF + -4
	nH = hf + 4
	Dd = *(*int32)(unsafe.Add(a, uint32(hf)))
	nI = (Dd ^ base.I32_rotl(nE, int32(5))) * 656542357
	nJ = nD + -1
	if nJ != 0 {
		nD = nJ
		nE = nI
		hf = nH
		nF = nG
		goto hW
	}
	cv = nI
	cw = nH
	bq = nG
v:
	if bq == 0 {
		hi = cv
		goto w
	}
	nK = bq & 3
	if nK != 0 {
		goto hX
	}
	nQ = cw
	hh = cv
hY:
	if uint32(bq) < 4 {
		hi = hh
		goto w
	}
	br = nQ
	nR = hh
hZ:
	fp = 5
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	fq = 656542357
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(br+1))))
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(br+2))))
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(br+3))))
	nS = (base.I32_rotl((base.I32_rotl((base.I32_rotl((base.I32_rotl(nR, fp)^Df)*fq, fp)^Dg)*fq, fp)^Dh)*fq, fp) ^ Di) * fq
	nT = br + 4
	if nT != cw+bq {
		br = nT
		nR = nS
		goto hZ
	}
	hi = nS
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (base.I32_rotl(hi, int32(5)) ^ 255) * 656542357
	Fn268(m, bn+12, b+24)
	a = m.M
	Jj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	zx = Jj * -49064778989728563
	zy = 33
	zz = (int64(uint64(zx)>>(uint(zy)%64)) ^ zx) * -4265267296055464877
	zA = int64(uint64(zz)>>(uint(zy)%64)) ^ zz + zv
	zB = zw + 1
	g = b + 56
	Dj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cx = Dj
h0:
	if cx == 0 {
		goto x
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if cx == Dk {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cx + 16
	n4 = cx
h2:
	Dr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Dr + -1
	cy = n4
l:
	if cy != 0 {
		zv = zA
		zw = zB
		bn = cy
		goto hR
	}
	zC = zA
	zD = zB
	goto an
m:
	fk = 0
	nh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if nh == fk {
		cu = fk
		goto f
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = nh
	ni = C0
y:
	nj = bm << 3
	nk = ni + nj
	nl = nk + -4
	g7 = *(*int32)(unsafe.Add(a, uint32(nl)))
	if g7 == 0 {
		goto h3
	}
	nm = base.I32_ctz(g7)
	*(*int32)(unsafe.Add(a, uint32(nl))) = g7 & base.I32_rotl(int32(-2), nm)
	C1 = *(*int32)(unsafe.Add(a, uint32(nk+-8)))
	fl = C1 + nm*24
	nn = *(*int32)(unsafe.Add(a, uint32(fl)))
	if nn == 2 {
		goto h4
	}
	switch nn {
	default:
	case 1:
		goto h5
	}
	nr = fl + 8
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto m
h4:
	no = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	C4 = *(*int32)(unsafe.Add(a, uint32(no)+776))
	C5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm != C5 {
		goto h6
	}
	Fn404(m, f)
	a = m.M
h6:
	hb = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hb
	np = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nq = np + nj
	*(*int32)(unsafe.Add(a, uint32(nq)+4)) = C4
	*(*int32)(unsafe.Add(a, uint32(nq))) = no + 8
	if hb == 0 {
		cu = fk
		goto f
	}
	bm = hb
	ni = np
	goto y
h5:
	g9 = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ha
	C2 = *(*int32)(unsafe.Add(a, uint32(g9)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C2
	C3 = *(*int32)(unsafe.Add(a, uint32(g9)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ha + C3<<4
	ct = ha
	goto aj
h3:
	g8 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g8
	if g8 == 0 {
		cu = fk
		goto f
	}
	bm = g8
	goto y
hS:
	C7 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	C8 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fm = C8
	bo = C7
	goto hT
hX:
	hg = cw
	nL = cv
	nM = nK
h7:
	nN = hg + 1
	De = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	nO = (base.I32_rotl(nL, int32(5)) ^ De) * 656542357
	nP = nM + -1
	if nP != 0 {
		hg = nN
		nL = nO
		nM = nP
		goto h7
	}
	nQ = nN
	hh = nO
	goto hY
x:
	fr = 0
	nU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nU == fr {
		cy = fr
		goto l
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = nU
	nV = Dl
z:
	nW = bs << 3
	nX = nV + nW
	nY = nX + -4
	hj = *(*int32)(unsafe.Add(a, uint32(nY)))
	if hj == 0 {
		goto h8
	}
	nZ = base.I32_ctz(hj)
	*(*int32)(unsafe.Add(a, uint32(nY))) = hj & base.I32_rotl(int32(-2), nZ)
	Dm = *(*int32)(unsafe.Add(a, uint32(nX+-8)))
	fs = Dm + nZ*24
	n0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if n0 == 2 {
		goto h9
	}
	switch n0 {
	default:
	case 1:
		goto ia
	}
	n4 = fs + 8
	goto h2
h1:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto x
h9:
	n1 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	Dp = *(*int32)(unsafe.Add(a, uint32(n1)+776))
	Dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs != Dq {
		goto ib
	}
	Fn404(m, g)
	a = m.M
ib:
	hn = bs + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hn
	n2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n3 = n2 + nW
	*(*int32)(unsafe.Add(a, uint32(n3)+4)) = Dp
	*(*int32)(unsafe.Add(a, uint32(n3))) = n1 + 8
	if hn == 0 {
		cy = fr
		goto l
	}
	bs = hn
	nV = n2
	goto z
ia:
	hl = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = hm
	Dn = *(*int32)(unsafe.Add(a, uint32(hl)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Dn
	Do = *(*int32)(unsafe.Add(a, uint32(hl)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hm + Do<<4
	cx = hm
	goto h0
h8:
	hk = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hk
	if hk == 0 {
		cy = fr
		goto l
	}
	bs = hk
	goto z
ao:
	cz = 8 - ft
	Dv = base.B2i32(uint32(ap) < uint32(cz))
	if uint32(ap) < uint32(cz) {
		goto ic
	}
	fu = cz
id:
	if 4 <= uint32(fu) {
		goto ie
	}
	bt = 0
	jT = 0
ig:
	if uint32(fu) <= uint32(bt|1) {
		fv = bt
		jU = jT
		goto ih
	}
	Jl = int64(*(*uint16)(unsafe.Add(a, uint32(ao+bt))))
	fv = bt | 2
	jU = Jl<<(uint(base.I64_extend_i32_u(bt<<3))%64) | jT
ih:
	if uint32(fu) <= uint32(fv) {
		zE = jU
		goto ii
	}
	Jm = int64(*(*uint8)(unsafe.Add(a, uint32(ao+fv))))
	zE = Jm<<(uint(base.I64_extend_i32_u(fv<<3))%64) | jU
ii:
	Jn = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	jV = Jn | zE<<(uint(base.I64_extend_i32_u(ft<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = jV
	if uint32(ap) < uint32(cz) {
		goto ij
	}
	Jo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Jp = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	zF = Jp ^ jV
	zG = Jo + zF
	zH = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	Jq = *(*int64)(unsafe.Add(a, uint32(l1)))
	zI = zH + Jq
	zJ = base.I64_rotl(zH, int64(13)) ^ zI
	zK = zG + zJ
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = zK ^ base.I64_rotl(zJ, int64(17))
	zL = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(zK, zL)
	zM = zG ^ base.I64_rotl(zF, int64(16))
	zN = zM + base.I64_rotl(zI, zL)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(zM, int64(21)) ^ zN
	*(*int64)(unsafe.Add(a, uint32(l1))) = zN ^ jV
	cA = cz
	goto ap
ie:
	Jk = int64(*(*uint32)(unsafe.Add(a, uint32(ao))))
	bt = 4
	jT = Jk
	goto ig
ic:
	fu = ap
	goto id
ij:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = ft + ap
	goto aw
as:
	Jv = int64(*(*uint32)(unsafe.Add(a, uint32(ao+fx))))
	bu = n7
	jX = Jv
	goto at
ax:
	cB = 8 - fz
	Dx = base.B2i32(uint32(ar) < uint32(cB))
	if uint32(ar) < uint32(cB) {
		goto ik
	}
	fA = cB
il:
	if 4 <= uint32(fA) {
		goto im
	}
	bv = 0
	jZ = 0
in:
	if uint32(fA) <= uint32(bv|1) {
		fB = bv
		j0 = jZ
		goto io
	}
	Jz = int64(*(*uint16)(unsafe.Add(a, uint32(aq+bv))))
	fB = bv | 2
	j0 = Jz<<(uint(base.I64_extend_i32_u(bv<<3))%64) | jZ
io:
	if uint32(fA) <= uint32(fB) {
		z5 = j0
		goto ip
	}
	JA = int64(*(*uint8)(unsafe.Add(a, uint32(aq+fB))))
	z5 = JA<<(uint(base.I64_extend_i32_u(fB<<3))%64) | j0
ip:
	JB = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	j1 = JB | z5<<(uint(base.I64_extend_i32_u(fz<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = j1
	if uint32(ar) < uint32(cB) {
		goto iq
	}
	JC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	JD = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	z6 = JD ^ j1
	z7 = JC + z6
	z8 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	JE = *(*int64)(unsafe.Add(a, uint32(l1)))
	z9 = z8 + JE
	Aa = base.I64_rotl(z8, int64(13)) ^ z9
	Ab = z7 + Aa
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = Ab ^ base.I64_rotl(Aa, int64(17))
	Ac = 32
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_rotl(Ab, Ac)
	Ad = z7 ^ base.I64_rotl(z6, int64(16))
	Ae = Ad + base.I64_rotl(z9, Ac)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(Ad, int64(21)) ^ Ae
	*(*int64)(unsafe.Add(a, uint32(l1))) = Ae ^ j1
	cC = cB
	goto ay
im:
	Jy = int64(*(*uint32)(unsafe.Add(a, uint32(aq))))
	bv = 4
	jZ = Jy
	goto in
ik:
	fA = ar
	goto il
iq:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = fz + ar
	goto aF
aB:
	JJ = int64(*(*uint32)(unsafe.Add(a, uint32(aq+fD))))
	bw = oa
	j3 = JJ
	goto aC
}
func Fn410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, P, Q, f, R, g, S, h, i, j, c, T, U, V int32
	var k, W, l, n, X, o, Y, e, Z, aa, ab, ac, ad, p, q, r int32
	var d, ae, s, af, t, u, ag, v, w, ah, x, y, ai, z, A, aj int32
	var B, ak, C, al, D, E, am, F, G, an, H, I, ao, J, K, ap int32
	var L int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = N
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(O) <= uint32(b) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < uint32(Q) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 1
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if uint32(Z) <= uint32(e) {
		r = 0
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa == 0 {
		goto k
	}
	ab = Fn411(m, l1, e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	p = base.B2i32(ab != 0)
	q = ac
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = q + 1
	r = p
j:
	d = 0 - r
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	t = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto m
	}
	Fn245(m, l1)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto n
	}
	Fn245(m, l1+4)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto o
	}
	Fn338(m, l1+8)
	a = m.M
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ai + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto p
	}
	Fn245(m, l1+12)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto c
	}
	Fn245(m, l1+16)
	a = m.M
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	D = al + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto q
	}
	Fn245(m, l0)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto r
	}
	Fn245(m, l0+4)
	a = m.M
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	H = an + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto s
	}
	Fn338(m, l0+8)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto t
	}
	Fn245(m, l0+12)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto d
	}
	Fn245(m, l0+16)
	a = m.M
d:
	return d
u:
	d = 254
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if uint32(c) < uint32(T) {
		goto v
	}
	d = 1
	goto a
h:
	g = Fn411(m, l0, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = S + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	if g == 0 {
		goto b
	}
	i = h
	j = g
	goto e
i:
	f = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = f
	j = R + b<<2
	goto e
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c) < uint32(V) {
		goto x
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + k
	d = k
	goto a
f:
	Y = Fn269(m, j, o)
	a = m.M
	if Y != 0 {
		b = i
		goto g
	}
	goto u
w:
	l = Fn411(m, l1, c)
	a = m.M
	n = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X + n
	if l == 0 {
		d = n
		goto a
	}
	o = l
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = W + c<<2
	goto f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = base.B2i32(uint32(e) < uint32(ad))
	q = e
	goto l
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, d, g, n, o, e, h, p, q, r, s, i, f, t int32
	var j, u, v, k, w, x int32
	var y int64
	l = m.G0
	b = l - 48
	m.G0 = b
	c = Fn1865(m, 396)
	a = m.M
	if c == 0 {
		Fn1632(m, 396, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+392)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
		d = Fn1865(m, 8)
		a = m.M
		if d == 0 {
			Fn1632(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
			g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
			m.T0[g].(func(*base.Module, int32, int32))(m, b+16, l1)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if n != 1 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+20))
				e = o
				for {
					*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
					h = 0
					*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
					Fn268(m, b+40, b+44)
					a = m.M
					p = *(*int32)(unsafe.Add(a, uint32(b)+44))
					q = Fn291(m, b+32)
					a = m.M
					Fn664(m, b+8, q, p, h, e)
					a = m.M
					r = *(*int32)(unsafe.Add(a, uint32(b)+8))
					if r&1 != 0 {
						i = *(*int32)(unsafe.Add(a, uint32(b)+12))
						if i&7 != 0 {
						} else {
							f = i + -8
							t = *(*int32)(unsafe.Add(a, uint32(f)))
							j = t + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = j
							*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
							if j != 0 {
							} else {
								Fn244(m, b+44)
								a = m.M
							}
						}
					} else {
						s = *(*int32)(unsafe.Add(a, uint32(b)+36))
						*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 1
					}
					m.T0[g].(func(*base.Module, int32, int32))(m, b, l1)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+4))
					v = *(*int32)(unsafe.Add(a, uint32(b)))
					if v&1 != 0 {
						e = u
						continue
					}
					break
					break
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(l2)))
			if k == 0 {
			} else {
				m.T0[k].(func(*base.Module, int32))(m, l1)
				a = m.M
			}
			w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			if w == 0 {
			} else {
				Fn1868(m, l1)
				a = m.M
			}
			x = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
			y = *(*int64)(unsafe.Add(a, uint32(b)+28))
			*(*int64)(unsafe.Add(a, uint32(l0))) = y
			m.G0 = b + 48
			return
		}
	}
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, d, C, c, u, v, i, ac, D, b, ad, ae, f, af, j, ag int32
	var E, p, k, F, w, G, ah, H, I, x, ai, J, l, aj, K, ak int32
	var q, L, e, N, n, O, o, al, y, P, am, an, g, z, Q, ao int32
	var R, A, S, ap, aq, ar, as, at, T, au, av, aw, ax, U, V, r int32
	var h, W, ay, az, B, X, Y, Z, aa, aA, aB, s, t int32
	var aC, aD int64
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	C = int32(uint32(l2) >> (uint(l3) % 32))
	c = l1 + C&31*12
	u = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	v = int32(1) << (uint(C) % 32)
	if u&v == 0 {
		goto f
	}
	i = c + 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ac {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	ax = Fn269(m, i, d+8)
	a = m.M
	if ax != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = l3 + 5
	if uint32(V) < 32 {
		goto j
	}
	r = Fn1865(m, 8)
	a = m.M
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	h = Fn1865(m, 24)
	a = m.M
	if h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l2
	W = 2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	B = h
	X = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	Y = B
n:
	Z = Y
	aa = 0
o:
	s = Z
	t = aa
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = d + 16
	return
l:
	Fn1632(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l4
	s = aB
	t = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = int32(int64(u) | int64(v))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	s = aA
	t = 1
	goto a
h:
	au = Fn291(m, i)
	a = m.M
	Fn664(m, d, au, l2, l3+5, l4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	s = av
	t = aw
	goto a
g:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != 1 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae != 1 {
		goto r
	}
	L = b
s:
	e = L + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		P = l1
		goto t
	}
	O = n << 2
	o = N
u:
	al = Fn269(m, d+12, o)
	a = m.M
	if al != 0 {
		goto p
	}
	y = O + -4
	if y != 0 {
		O = y
		o = o + 4
		goto u
	}
	P = y
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != am {
		T = N
		goto c
	}
	an = m.G0
	g = an - 16
	m.G0 = g
	z = 4
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = Q << 1
	if uint32(z) < uint32(R) {
		goto v
	}
	A = z
w:
	S = 4
	Fn433(m, g+z, Q, ao, A, S, S)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap != 1 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27(m, aq, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = int32(int64(u) | int64(v))
	Z = l1
	aa = D
	goto o
y:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn27(m, 4, E)
	a = m.M
	goto d
A:
	Fn34(m, 4, 24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	L = q
	goto s
r:
	l = Fn1864(m, 24)
	a = m.M
	if l == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967297
	aC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aD
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	K = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + K
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + K
	q = l
	goto b
q:
	f = Fn1864(m, 24)
	a = m.M
	if f == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		goto B
	}
	x = 4
e:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		q = f
		goto b
	}
	Fn294(m, i)
	a = m.M
	q = f
	goto b
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = j << 2
	p = Fn1864(m, E)
	a = m.M
	if p == 0 {
		goto z
	}
	k = 0
	F = j
C:
	if j<<2 == k {
		x = p
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(ag+k)))
	if w&7 != 0 {
		goto D
	}
	G = w + -8
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ah + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H == 0 {
		goto d
	}
D:
	*(*int32)(unsafe.Add(a, uint32(p+k))) = w
	I = F + -1
	if I != 0 {
		k = k + 4
		F = I
		goto C
	}
	x = p
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n + 1
	*(*int32)(unsafe.Add(a, uint32(T+n<<2))) = l4
	Y = P
	goto n
E:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = at
	goto c
v:
	A = R
	goto w
x:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	m.G0 = g + 16
	goto E
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = Fn800(m, U, ay, l4, l2, V)
	a = m.M
	B = az
	X = 2
	goto m
}
func Fn665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, i, n, al, c, am, e, an, B, ao, f, o, C, D, E int32
	var p, F, ap, G, q, H, I, r, s, aq, ar, J, as, at, K, L int32
	var N, t, O, P, au, j, Q, k, R, av, S, T, aw, ax, ay, az int32
	var U, u, aA, V, d, aB, g, aC, W, aD, h, v, X, Y, Z, w int32
	var aa, aE, ab, x, ac, ad, y, z, aF, aG, ae, aH, aI, af, ag, ah int32
	var A, ai, aj, aJ, l, aK, aL, aM int32
	var aN, aO, aP, aQ int64
	ak = m.G0
	b = ak - 64
	m.G0 = b
	i = Fn1865(m, 396)
	a = m.M
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	n = Fn1865(m, 8)
	a = m.M
	if n == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	c = b + 24
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = am
j:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == an {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + 4
	P = e
l:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + -1
	j = P
c:
	if j == 0 {
		goto m
	}
	Q = j
n:
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k&7 != 0 {
		goto o
	}
	R = k + -8
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	S = av + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S == 0 {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	Fn268(m, b+56, b+60)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = Fn291(m, b+16)
	a = m.M
	Fn664(m, b, ax, aw, T, k)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay&1 != 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + 1
a:
	d = b + 24
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = aB
r:
	if g == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == aC {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g + 4
	aj = g
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ + -1
	l = aj
e:
	if l != 0 {
		Q = l
		goto n
	}
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aK != 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn1868(m, aL)
		a = m.M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 64
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = 0
	goto c
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != 0 {
		goto v
	}
	j = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto b
v:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = B
	o = ao
w:
	C = f << 3
	D = o + C
	E = D + -4
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	if p == 0 {
		goto x
	}
	F = base.I32_ctz(p)
	*(*int32)(unsafe.Add(a, uint32(E))) = p & base.I32_rotl(int32(-2), F)
	ap = *(*int32)(unsafe.Add(a, uint32(D+-8)))
	G = ap + F*12
	q = G + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 2 {
		goto y
	}
	switch H {
	default:
		P = q
		goto l
	case 1:
		goto z
	}
A:
	goto u
f:
	if t != 0 {
		f = t
		o = O
		goto w
	}
	goto A
y:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(J)+392))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != at {
		goto B
	}
	Fn404(m, c)
	a = m.M
B:
	K = f + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = L + C
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(N))) = J + 8
	t = K
	O = L
	goto f
z:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + ar<<2
	e = s
	goto j
x:
	I = f + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	t = I
	O = o
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U&7 != 0 {
		goto a
	}
	u = U + -8
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	V = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	if V != 0 {
		goto a
	}
	Fn244(m, b+60)
	a = m.M
	goto a
C:
	l = 0
	goto e
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto D
	}
	l = 0
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto d
D:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = W
	v = aD
E:
	X = h << 3
	Y = v + X
	Z = Y + -4
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w == 0 {
		goto F
	}
	aa = base.I32_ctz(w)
	*(*int32)(unsafe.Add(a, uint32(Z))) = w & base.I32_rotl(int32(-2), aa)
	aE = *(*int32)(unsafe.Add(a, uint32(Y+-8)))
	ab = aE + aa*12
	x = ab + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 2 {
		goto G
	}
	switch ac {
	default:
		aj = x
		goto t
	case 1:
		goto H
	}
I:
	goto C
g:
	if A != 0 {
		h = A
		v = ai
		goto E
	}
	goto I
G:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+392))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != aI {
		goto J
	}
	Fn404(m, d)
	a = m.M
J:
	af = h + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = ag + X
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae + 8
	A = af
	ai = ag
	goto g
H:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	aF = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z + aG<<2
	g = z
	goto r
F:
	ad = h + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	A = ad
	ai = v
	goto g
}
func Fn668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, f, r, g, c, h, l, s, t, u, v, n, i, w int32
	var o, x int32
	var j, p, d, k, y int64
	q = m.G0
	b = q - 32
	m.G0 = b
	e = Fn1865(m, 396)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	f = Fn1865(m, 8)
	a = m.M
	if f == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&1 != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p < j {
		goto b
	}
	g = base.I32_wrap_i64(j)<<3 | 1
	d = j
e:
	if uint64(d+268435456) < 536870912 {
		goto f
	}
	c = Fn1865(m, 56)
	a = m.M
	if c == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	h = c + 8
h:
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn268(m, b+24, b+28)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn291(m, b+16)
	a = m.M
	Fn664(m, b, t, s, l, h)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&1 != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 1
a:
	if base.B2i32(k < d)|base.B2i32(p < k) != 1 {
		g = g + 8
		d = k
		goto e
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 32
	return
g:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1632(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1632(m, 396, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = g
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n&7 != 0 {
		goto a
	}
	i = n + -8
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	o = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if o != 0 {
		goto a
	}
	Fn244(m, b+28)
	a = m.M
	goto a
}
func Fn760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ef, b, c, eg, eh, ei, bh, bi, ej, ek, el, em, en, eo, ep, eq int32
	var er, O, bj, ap, es, i, k, P, et, bk, B, C, o, aq, bl, eu int32
	var ev, ew, ex, Q, ey, bm, bn, bo, ar, as, at, au, bp, bq, ez, R int32
	var eA, eB, eC, eD, eE, br, eF, eG, eH, bs, eI, bt, av, eJ, bu, aw int32
	var eK, bv, bw, bx, by, bz, bA, bB, S, bC, bD, bE, bF, ax, bG, eL int32
	var q, bH, ay, bI, eM, bJ, eN, bK, eO, bL, az, eP, aA, aB, bM, T int32
	var bN, bO, eQ, eR, eS, r, bP, eT, bQ, bR, eU, bS, bT, eV, bU, bV int32
	var eW, bW, bX, eX, bY, eY, eZ, e0, e1, e2, e3, e4, e5, U, bZ, aC int32
	var e6, e7, e8, e9, b0, b1, fa, fb, b2, aD, fc, b3, fd, fe, b4, ff int32
	var fg, b5, b6, b7, fh, b8, fi, b9, aE, fj, ca, cb, fk, fl, cc, cd int32
	var ce, fm, cf, fn, fo, n, cg, fp, fq, fr, fs, V, ch, aF, ft, fu int32
	var ci, W, fv, cj, d, fw, D, fx, X, ck, fy, s, cl, cm, cn, co int32
	var aG, cp, fz, Y, cq, aH, aI, aJ, fA, fB, cr, fC, fD, aK, cs, ct int32
	var cu, fE, E, aL, cv, fF, fG, e, fH, F, fI, Z, cw, fJ, t, cx int32
	var cy, cz, cA, aM, cB, fK, aa, cC, aN, aO, aP, fL, fM, cD, fN, fO int32
	var aQ, cE, cF, cG, fP, G, fQ, fR, fS, fT, fU, ab, cH, aR, fV, fW int32
	var cI, ac, fX, cJ, f, fY, H, fZ, ad, cK, f0, u, cL, cM, cN, cO int32
	var aS, cP, f1, ae, cQ, aT, aU, aV, f2, f3, cR, f4, f5, aW, cS, cT int32
	var cU, f6, I, aX, cV, f7, f8, g, f9, J, ga, af, cW, gb, v, cX int32
	var cY, cZ, c0, aY, c1, gc, ag, c2, aZ, a0, a1, gd, ge, c3, gf, gg int32
	var a2, c4, c5, c6, gh, K, gi, gj, gk, gl, gm, c7, ah, c8, a3, gn int32
	var j, l, ai, gp, c9, L, N, p, a4, da, gq, gr, gs, gt, aj, gu int32
	var db, dc, dd, a5, a6, a7, a8, de, df, gv, ak, gw, gx, gy, gz, gA int32
	var dg, gB, gC, gD, dh, gE, di, a9, gF, dj, ba, gG, dk, dl, dm, dn int32
	var do, dp, dq, al, dr, ds, dt, du, bb, dv, gH, w, dw, bc, dx, gI int32
	var dy, gJ, dz, gK, dA, bd, gL, be, bf, dB, am, dC, dD, gM, gN, gO int32
	var x, dE, gP, dF, dG, gQ, dH, dI, gR, dJ, dK, gS, dL, dM, gT, dN int32
	var an, y, dO, gU, dP, dQ, gV, dR, dS, gW, dT, dU, gX, dV, dW, gY int32
	var dX, gZ, g0, g1, g2, z, g3, g4, g5, dY, g6, g7, g8, bg, g9, ha int32
	var hb, hc, hd, he, ao, A, dZ, hf, d0, d1, hg, d2, d3, hh, d4, d5 int32
	var hi, d6, d7, hj, d8, hk, h int32
	var d9, hl, hm, hn, ho, ea, eb, ec, ed, ee int64
	ef = m.G0
	b = ef - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch c & 7 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	switch eg {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3, 10, 11, 12, 13:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 9:
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = eh
	bi = ei
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(81))<<32 | base.I64_extend_i32_u(b+16)
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = Fn91(m, ej, ek, 1050220, b+56)
	a = m.M
	h = el
b:
	m.G0 = b + 128
	return h
e:
	if ao == 0 {
		goto o
	}
	A = b + 56
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	hf = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = hf + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	if d0 != 0 {
		goto W
	}
	Fn245(m, A)
	a = m.M
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = hg + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	if d2 != 0 {
		goto X
	}
	Fn245(m, b+60)
	a = m.M
X:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = hh + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d4 != 0 {
		goto Y
	}
	Fn338(m, b+64)
	a = m.M
Y:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = hi + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	if d6 != 0 {
		goto Z
	}
	Fn245(m, b+68)
	a = m.M
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = hj + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	if d8 != 0 {
		goto o
	}
	Fn245(m, b+72)
	a = m.M
o:
	hk = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, O, 1098317, 1)
	a = m.M
	h = hk
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&7 != 0 {
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if g3 != 4 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	switch g4 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bg = g5
p:
	if bg != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(85))<<32 | base.I64_extend_i32_u(b+124)
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hb = Fn91(m, g9, ha, 1050220, b+56)
	a = m.M
	h = hb
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(86))<<32 | base.I64_extend_i32_u(b+16)
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g2 = Fn91(m, g0, g1, 1050220, b+56)
	a = m.M
	h = g2
	goto b
f:
	if an == 0 {
		goto q
	}
	y = b + 56
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	gU = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = gU + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if dP != 0 {
		goto ac
	}
	Fn245(m, y)
	a = m.M
ac:
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if dR != 0 {
		goto ad
	}
	Fn245(m, b+60)
	a = m.M
ad:
	dS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	if dT != 0 {
		goto ae
	}
	Fn338(m, b+64)
	a = m.M
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	if dV != 0 {
		goto af
	}
	Fn245(m, b+68)
	a = m.M
af:
	dW = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = gY + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if dX != 0 {
		goto q
	}
	Fn245(m, b+72)
	a = m.M
q:
	gZ = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1098317, 1)
	a = m.M
	h = gZ
	goto b
a:
	h = 1
	goto b
P:
	c7 = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	gn = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1098316, c7)
	a = m.M
	if gn != 0 {
		h = c7
		goto b
	}
	j = b + 56
	l = c + 8
	ai = 0
	gp = *(*int32)(unsafe.Add(a, uint32(l)))
	switch gp {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = l
	dd = c + 20
	a5 = gt
ai:
	dm = dc
	dn = ai
	do = dd
	dp = 0
	dq = a5
	al = a5
	dr = ai
	ds = ai
	dt = ai
aj:
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = dn
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ds
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = dt
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = al
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = du
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(gH) <= uint32(dv) {
		an = bb
		goto f
	}
	w = dv
	dw = du
	bc = bb
	dx = bb
ak:
	if dx != 0 {
		goto al
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(w) < uint32(gI) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w + 1
	an = bc
	goto f
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	fV = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, ab, 1098324, 2)
	a = m.M
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = Fn1865(m, 56)
	a = m.M
	if ac == 0 {
		goto an
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+776))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = fX
	*(*int32)(unsafe.Add(a, uint32(ac))) = cI + 8
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	f = b + 56
	fY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = fY
ao:
	if H == 0 {
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H == fZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H + 16
	cU = H
aq:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f6 + -1
	I = cU
j:
	if I == 0 {
		goto ar
	}
	ec = 32
	aX = I
as:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX + 12
	if cV == 0 {
		goto at
	}
	f7 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, ab, 1083220, 2)
	a = m.M
	if f7 != 0 {
		goto s
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(84))<<(uint(ec)%64) | base.I64_extend_i32_u(b+124)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(85))<<(uint(ec)%64) | base.I64_extend_i32_u(b+52)
	f8 = Fn91(m, ab, cH, 1098328, b+16)
	a = m.M
	if f8 != 0 {
		goto s
	}
	g = b + 56
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = f9
au:
	if J == 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if J == ga {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = J + 16
	c6 = J
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gh + -1
	K = c6
k:
	if K != 0 {
		aX = K
		goto as
	}
ar:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gi != 0 {
		gj = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, gj)
		a = m.M
	}
	gk = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, ab, 1098326, 2)
	a = m.M
	h = gk
	goto b
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ft = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, V, 1098338, 4)
	a = m.M
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = Fn1865(m, 56)
	a = m.M
	if W == 0 {
		goto ax
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ci)+520))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(W))) = ci + 8
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	d = b + 56
	fw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = fw
ay:
	if D == 0 {
		goto u
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == fx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D + 8
	cu = D
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fE + -1
	E = cu
l:
	if E == 0 {
		goto aB
	}
	eb = base.I64_extend_i32_u(int32(84)) << 32
	aL = E
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 4
	if cv == 0 {
		goto aD
	}
	fF = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, V, 1083220, 2)
	a = m.M
	if fF != 0 {
		goto v
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb | base.I64_extend_i32_u(b+124)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eb | base.I64_extend_i32_u(b+52)
	fG = Fn91(m, V, ch, 1098342, b+16)
	a = m.M
	if fG != 0 {
		goto v
	}
	e = b + 56
	fH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	F = fH
aE:
	if F == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F == fI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F + 8
	cG = F
aG:
	fP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fP + -1
	G = cG
m:
	if G != 0 {
		aL = G
		goto aC
	}
aB:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fQ != 0 {
		fR = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn1868(m, fR)
		a = m.M
	}
	fS = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, V, 1098317, 1)
	a = m.M
	h = fS
	goto b
T:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	fs = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, fp, 1098368, 8)
	a = m.M
	h = fs
	goto b
O:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	e6 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, U, 1098387, 4)
	a = m.M
	if e6 != 0 {
		goto a
	}
	Fn254(m, b+16, l0)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e7 == -1 {
		goto aH
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn616(m, b+8, b+56)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e8 != 1 {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = e9
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	if b1 == 0 {
		goto aK
	}
	fa = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, U, 1083220, 2)
	a = m.M
	if fa != 0 {
		goto x
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(80))<<32 | base.I64_extend_i32_u(b+124)
	fb = Fn91(m, U, bZ, 1098318, b+16)
	a = m.M
	if fb != 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2&7 != 0 {
		goto y
	}
	aD = b2 + -8
	fc = *(*int32)(unsafe.Add(a, uint32(aD)))
	b3 = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if b3 != 0 {
		goto y
	}
	Fn244(m, b+16)
	a = m.M
y:
	Fn616(m, b, b+56)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if fe&1 != 0 {
		b0 = fd
		goto aJ
	}
aI:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b4 == 2 {
		goto aL
	}
	if b4 != 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ff == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b8 = fg
aM:
	Fn1868(m, b8)
	a = m.M
n:
	fi = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, U, 1098317, 1)
	a = m.M
	h = fi
	goto b
K:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e5 = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, e2, 1093756, 3)
	a = m.M
	h = e5
	goto b
L:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, eY, 1093776, 3)
	a = m.M
	h = e1
	goto b
S:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	es = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, O, 1098363, 5)
	a = m.M
	if es != 0 {
		goto a
	}
	i = b + 56
	k = c + 8
	P = 0
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	switch et {
	default:
	case 1:
		goto aN
	case 2:
		goto aO
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = k
	bo = c + 20
	ar = ex
aP:
	bx = bn
	by = P
	bz = bo
	bA = 0
	bB = ar
	S = ar
	bC = P
	bD = P
	bE = P
aQ:
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = d9
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = by
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = d9
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = S
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(eL) <= uint32(bG) {
		ao = ax
		goto e
	}
	q = bG
	bH = bF
	ay = ax
	bI = ax
aR:
	if bI != 0 {
		goto aS
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(q) < uint32(eM) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q + 1
	ao = ay
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(83))<<32 | base.I64_extend_i32_u(b+16)
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = Fn91(m, ep, eq, 1050220, b+56)
	a = m.M
	h = er
	goto b
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(base.B2i32(7 < uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(82))<<32 | base.I64_extend_i32_u(b+16)
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = Fn91(m, em, en, 1050220, b+56)
	a = m.M
	h = eo
	goto b
I:
	bh = c >> 31
	bi = c >> 3
	goto V
c:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eA = *(*int32)(unsafe.Add(a, uint32(B)+264))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+268))
	eC = *(*int32)(unsafe.Add(a, uint32(C)+264))
	eD = *(*int32)(unsafe.Add(a, uint32(C)+268))
	eE = *(*int32)(unsafe.Add(a, uint32(C)))
	br = eE + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br == 0 {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	bs = eH + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs == 0 {
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(o)))
	bt = eI + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(av)))
	bu = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bu
	if bu == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	bv = eK + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	if bv == 0 {
		goto c
	}
	bw = eB - eA + (eD - eC)
	bx = aw
	by = R + bw
	bz = B
	bA = C
	bB = o
	S = eG
	bC = av
	bD = bw
	bE = eF
	goto aQ
aU:
	as = *(*int32)(unsafe.Add(a, uint32(o)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+264))
	au = 2
	bp = *(*int32)(unsafe.Add(a, uint32(as)+268))
	if bp == at {
		goto aV
	}
	bq = as + at<<(uint(au)%32) + bp<<(uint(au)%32) + (at^-1)<<(uint(au)%32) + 8
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(bq)))
	R = ez
	goto g
aN:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(Q)+268))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	bn = Q
	bo = Q + bm<<2 + 8
	ar = ey - bm
	goto aP
aO:
	bk = 0
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	switch aq - base.B2i32(aq != bk) {
	default:
	case 1:
		goto aX
	case 2:
		R = bk
		goto g
	}
	if aq&1 != 0 {
		goto aU
	}
	ew = *(*int32)(unsafe.Add(a, uint32(o)+12))
	R = ew
	goto g
aX:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(bl)+268))
	ev = *(*int32)(unsafe.Add(a, uint32(bl)+264))
	R = eu - ev
	goto g
aV:
	bq = 1092152
	goto aW
aY:
	if T == 0 {
		goto a
	}
	r = b + 56
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	eT = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto aZ
	}
	Fn245(m, r)
	a = m.M
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto a0
	}
	Fn245(m, b+60)
	a = m.M
a0:
	bT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	if bU != 0 {
		goto a1
	}
	Fn338(m, b+64)
	a = m.M
a1:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bW != 0 {
		goto a2
	}
	Fn245(m, b+68)
	a = m.M
a2:
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto a3
	}
	Fn245(m, b+72)
	a = m.M
a3:
	goto a
z:
	bO = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	if aA == 0 {
		goto a4
	}
	eQ = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, O, 1083220, 2)
	a = m.M
	if eQ != 0 {
		goto A
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(84))<<32 | base.I64_extend_i32_u(b+124)
	eR = Fn91(m, O, bj, 1098318, b+16)
	a = m.M
	if eR != 0 {
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(aB) < uint32(eS) {
		q = aB
		bH = bO
		ay = T
		bI = bN
		goto aR
	}
	ao = T
	goto e
aS:
	bK = Fn411(m, b+56, q)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bL = eO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		ao = az
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = eP
	aB = bL
	bM = bK
	T = az
	bN = az
	goto z
aT:
	bJ = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	eN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aA = bH
	aB = bJ
	bM = eN + q<<2
	T = ay
	bN = 0
	goto z
A:
	goto aY
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	fo = m.G0
	n = fo - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(n))) = 1098391
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1086140
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 56
	ea = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(ea)%64) | base.I64_extend_i32_u(n+8)
	cg = 16
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(cg)<<(uint(ea)%64) | base.I64_extend_i32_u(n)
	Fn92(m, 1050157, n+cg, 1098424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b9&7 != 0 {
		goto B
	}
	aE = b9 + -8
	fj = *(*int32)(unsafe.Add(a, uint32(aE)))
	ca = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	if ca != 0 {
		goto B
	}
	Fn244(m, b+16)
	a = m.M
B:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cb == 2 {
		goto a5
	}
	if cb != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fk == 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cf = fl
a6:
	Fn1868(m, cf)
	a = m.M
	goto a
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == 0 {
		goto a7
	}
	m.T0[b7].(func(*base.Module, int32))(m, b5)
	a = m.M
a7:
	fh = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if fh == 0 {
		goto n
	}
	b8 = b5
	goto aM
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce == 0 {
		goto a8
	}
	m.T0[ce].(func(*base.Module, int32))(m, cc)
	a = m.M
a8:
	fm = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if fm == 0 {
		goto a
	}
	cf = cc
	goto a6
ax:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fT == 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1868(m, fU)
	a = m.M
	goto a
u:
	X = 0
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ck == X {
		E = X
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = ck
	cl = fy
C:
	cm = s << 3
	cn = cl + cm
	co = cn + -4
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if aG == 0 {
		goto a9
	}
	cp = base.I32_ctz(aG)
	*(*int32)(unsafe.Add(a, uint32(co))) = aG & base.I32_rotl(int32(-2), cp)
	fz = *(*int32)(unsafe.Add(a, uint32(cn+-8)))
	Y = fz + cp<<4
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cq == 2 {
		goto ba
	}
	switch cq {
	default:
	case 1:
		goto bb
	}
	cu = Y + 8
	goto aA
az:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto u
ba:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+520))
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != fD {
		goto bc
	}
	Fn404(m, d)
	a = m.M
bc:
	aK = s + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = cs + cm
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(ct))) = cr + 8
	if aK == 0 {
		E = X
		goto l
	}
	s = aK
	cl = cs
	goto C
bb:
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + fB<<3
	D = aJ
	goto ay
a9:
	aH = s + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	if aH == 0 {
		E = X
		goto l
	}
	s = aH
	goto C
w:
	Z = 0
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cw == Z {
		G = Z
		goto m
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = cw
	cx = fJ
D:
	cy = t << 3
	cz = cx + cy
	cA = cz + -4
	aM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if aM == 0 {
		goto bd
	}
	cB = base.I32_ctz(aM)
	*(*int32)(unsafe.Add(a, uint32(cA))) = aM & base.I32_rotl(int32(-2), cB)
	fK = *(*int32)(unsafe.Add(a, uint32(cz+-8)))
	aa = fK + cB<<4
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cC == 2 {
		goto be
	}
	switch cC {
	default:
	case 1:
		goto bf
	}
	cG = aa + 8
	goto aG
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto w
be:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(cD)+520))
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != fO {
		goto bg
	}
	Fn404(m, e)
	a = m.M
bg:
	aQ = t + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = cE + cy
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(cF))) = cD + 8
	if aQ == 0 {
		G = Z
		goto m
	}
	t = aQ
	cx = cE
	goto D
bf:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aP
	fL = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aP + fM<<3
	F = aP
	goto aE
bd:
	aN = t + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	if aN == 0 {
		G = Z
		goto m
	}
	t = aN
	goto D
an:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gl == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1868(m, gm)
	a = m.M
	goto a
r:
	ad = 0
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cK == ad {
		I = ad
		goto j
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = cK
	cL = f0
E:
	cM = u << 3
	cN = cL + cM
	cO = cN + -4
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	if aS == 0 {
		goto bh
	}
	cP = base.I32_ctz(aS)
	*(*int32)(unsafe.Add(a, uint32(cO))) = aS & base.I32_rotl(int32(-2), cP)
	f1 = *(*int32)(unsafe.Add(a, uint32(cN+-8)))
	ae = f1 + cP*24
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cQ == 2 {
		goto bi
	}
	switch cQ {
	default:
	case 1:
		goto bj
	}
	cU = ae + 8
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto r
bi:
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cR)+776))
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != f5 {
		goto bk
	}
	Fn404(m, f)
	a = m.M
bk:
	aW = u + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aW
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = cS + cM
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(cT))) = cR + 8
	if aW == 0 {
		I = ad
		goto j
	}
	u = aW
	cL = cS
	goto E
bj:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aV
	f2 = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aV + f3<<4
	H = aV
	goto ao
bh:
	aT = u + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aT
	if aT == 0 {
		I = ad
		goto j
	}
	u = aT
	goto E
t:
	af = 0
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cW == af {
		K = af
		goto k
	}
	gb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = cW
	cX = gb
F:
	cY = v << 3
	cZ = cX + cY
	c0 = cZ + -4
	aY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if aY == 0 {
		goto bl
	}
	c1 = base.I32_ctz(aY)
	*(*int32)(unsafe.Add(a, uint32(c0))) = aY & base.I32_rotl(int32(-2), c1)
	gc = *(*int32)(unsafe.Add(a, uint32(cZ+-8)))
	ag = gc + c1*24
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c2 == 2 {
		goto bm
	}
	switch c2 {
	default:
	case 1:
		goto bn
	}
	c6 = ag + 8
	goto aw
av:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto t
bm:
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(c3)+776))
	gg = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != gg {
		goto bo
	}
	Fn404(m, g)
	a = m.M
bo:
	a2 = v + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = c4 + cY
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(c5))) = c3 + 8
	if a2 == 0 {
		K = af
		goto k
	}
	v = a2
	cX = c4
	goto F
bn:
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a1
	gd = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a1 + ge<<4
	J = a1
	goto au
bl:
	aZ = v + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	if aZ == 0 {
		K = af
		goto k
	}
	v = aZ
	goto F
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gw = *(*int32)(unsafe.Add(a, uint32(L)+264))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+268))
	gy = *(*int32)(unsafe.Add(a, uint32(N)+264))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+268))
	gA = *(*int32)(unsafe.Add(a, uint32(N)))
	dg = gA + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg == 0 {
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l)+28))
	gC = *(*int32)(unsafe.Add(a, uint32(l)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(L)))
	dh = gD + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)))
	di = gE + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(a9)))
	dj = gF + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dj
	if dj == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(ba)))
	dk = gG + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dk
	if dk == 0 {
		goto d
	}
	dl = gx - gw + (gz - gy)
	dm = ba
	dn = ak + dl
	do = L
	dp = N
	dq = p
	al = gC
	dr = a9
	ds = dl
	dt = gB
	goto aj
bp:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+264))
	a8 = 2
	de = *(*int32)(unsafe.Add(a, uint32(a6)+268))
	if de == a7 {
		goto bq
	}
	df = a6 + a7<<(uint(a8)%32) + de<<(uint(a8)%32) + (a7^-1)<<(uint(a8)%32) + 8
br:
	gv = *(*int32)(unsafe.Add(a, uint32(df)))
	ak = gv
	goto h
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(aj)+268))
	db = *(*int32)(unsafe.Add(a, uint32(aj)+264))
	dc = aj
	dd = aj + db<<2 + 8
	a5 = gu - db
	goto ai
ah:
	c9 = 0
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	switch a4 - base.B2i32(a4 != c9) {
	default:
	case 1:
		goto bs
	case 2:
		ak = c9
		goto h
	}
	if a4&1 != 0 {
		goto bp
	}
	gs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ak = gs
	goto h
bs:
	da = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(da)+268))
	gr = *(*int32)(unsafe.Add(a, uint32(da)+264))
	ak = gq - gr
	goto h
bq:
	df = 1092152
	goto br
bt:
	if am == 0 {
		goto a
	}
	x = b + 56
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	gP = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = gP + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	if dF != 0 {
		goto bu
	}
	Fn245(m, x)
	a = m.M
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	if dH != 0 {
		goto bv
	}
	Fn245(m, b+60)
	a = m.M
bv:
	dI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = gR + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	if dJ != 0 {
		goto bw
	}
	Fn338(m, b+64)
	a = m.M
bw:
	dK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	if dL != 0 {
		goto bx
	}
	Fn245(m, b+68)
	a = m.M
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto by
	}
	Fn245(m, b+72)
	a = m.M
by:
	goto a
G:
	dD = be + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	if be == 0 {
		goto bz
	}
	gM = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, ah, 1083220, 2)
	a = m.M
	if gM != 0 {
		goto H
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(84))<<32 | base.I64_extend_i32_u(b+124)
	gN = Fn91(m, ah, c8, 1098318, b+16)
	a = m.M
	if gN != 0 {
		goto H
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(bf) < uint32(gO) {
		w = bf
		dw = dD
		bc = am
		dx = dC
		goto ak
	}
	an = am
	goto f
al:
	dz = Fn411(m, b+56, w)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dA = gK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dz == 0 {
		an = bd
		goto f
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	be = gL
	bf = dA
	dB = dz
	am = bd
	dC = bd
	goto G
am:
	dy = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dy
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	be = dw
	bf = dy
	dB = gJ + w<<2
	am = bc
	dC = 0
	goto G
H:
	goto bt
i:
	ee = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(84))<<(uint(ee)%64) | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(85))<<(uint(ee)%64) | base.I64_extend_i32_u(b+124)
	hc = *(*int32)(unsafe.Add(a, uint32(l1)))
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	he = Fn91(m, hc, hd, 1098376, b+56)
	a = m.M
	h = he
	goto b
ab:
	g8 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	bg = g8
	goto p
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(dY)+268))
	g7 = *(*int32)(unsafe.Add(a, uint32(dY)+264))
	bg = g6 - g7
	goto p
}
func Fn805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, f, d, g, n, o, e, h, i, c, p, q, r int32
	var s, t, u, v int32
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = k
b:
	if d == l {
		goto c
	}
	g = d + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	Fn254(m, b, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = o
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)+4))
		Fn1868(m, q)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(c)+16))
		Fn1868(m, s)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+28))
		Fn1868(m, u)
		a = m.M
	}
	Fn1868(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
g:
	m.G0 = b + 48
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto g
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != -1 {
		goto h
	}
	i = h
	goto e
d:
	Fn613(m, b+36, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == -2 {
		d = g
		goto b
	}
	goto a
	goto a
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, kn, b, cv, ew, ko, ex, cw, kp, bb, e, kq, ey, cx, ez, kr int32
	var O, W, bP, ks, t, eA, eB, kt, ku, kv, kw, kx, dm, ky, kz, kA int32
	var kB, aW, kC, kD, cy, eC, kE, kF, kG, cz, eD, kH, kI, kJ, kK, eE int32
	var kL, eF, kM, kN, eG, am, kO, eH, kP, kQ, kR, eI, kS, cA, cB, kT int32
	var bQ, dn, eJ, do, eK, dp, bR, kU, eL, kV, eM, an, kW, eN, dq, X int32
	var dr, eO, eP, eQ, eR, cC, eS, kX, kY, kZ, k0, eT, eU, eV, eW, ds int32
	var eX, k1, bS, eY, eZ, k2, dt, bc, k3, u, k4, bx, k5, bT, k6, k7 int32
	var e0, k8, k9, la, lb, du, e1, lc, e2, e3, ld, le, dv, e4, e5, e6 int32
	var e7, lf, e8, lg, e9, ao, lh, fa, li, fb, ap, lj, fc, lk, ll, fd int32
	var aq, lm, fe, dw, ff, fg, fh, by, fi, ln, fj, lo, bU, fk, lp, lq int32
	var fl, cD, lr, fm, fn, fo, cE, cF, ls, fp, lt, bV, fq, lu, lv, fr int32
	var lw, fs, bW, ft, lx, ly, fu, lz, fv, ar, lA, bd, fw, fx, bX, lB int32
	var fy, lC, dx, fz, bY, as, a1, dy, cG, cH, fA, cI, fB, fC, N, fD int32
	var dz, dA, f, v, g, h, i, j, k, l, Y, Z, n, at, r, s int32
	var o, p, q, au, av, cJ, lD, fE, fF, lE, fG, cK, lF, lG, lH, fH int32
	var fI, fJ, lI, lJ, fK, V, lK, lL, lM, lN, lO, lP, a2, lQ, fL, aa int32
	var lR, lS, lT, lU, lV, lW, a3, lX, lY, fM, c, lZ, l2, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, a4, mL, fN, d, mM, mN, mO int32
	var mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4 int32
	var m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, a5, nw, ab, dB, fO int32
	var fP, fQ, fR, cL, fS, nx, ny, nz, nA, fT, fU, fV, fW, dC, fX, nB int32
	var bZ, nC, fY, fZ, nD, nE, f0, f1, nF, ac, dD, f2, f3, f4, f5, cM int32
	var f6, nG, nH, nI, nJ, f7, f8, f9, ga, dE, gb, nK, b0, gc, gd, nL int32
	var P, ad, b1, nM, w, ge, gf, nN, nO, nP, nQ, nR, dF, nS, nT, nU int32
	var nV, aX, nW, gg, gh, nX, gi, gj, nY, gk, be, nZ, gl, gm, gn, n0 int32
	var gp, bf, n1, gq, gr, gs, n2, gt, bg, n3, gu, gv, n4, gw, bh, n5 int32
	var gx, gy, n6, gz, bi, n7, gA, gB, n8, gC, bj, n9, gD, gE, oa, gF int32
	var bk, ob, oc, gG, bz, od, gH, bA, b2, gI, oe, gJ, Q, ae, b3, of int32
	var x, gK, gL, og, oh, oi, oj, ok, dG, ol, om, on, oo, aY, op, oq int32
	var or, dH, R, af, b4, os, y, gM, gN, ot, ou, ov, ow, ox, dI, oy int32
	var oz, oA, oB, aZ, oC, dJ, gO, oD, oE, gP, gQ, dK, ag, dL, gR, gS int32
	var gT, gU, cN, gV, oF, oG, oH, oI, gW, gX, gY, gZ, dM, g0, oJ, b5 int32
	var oK, g1, bB, oL, g2, b6, g3, oM, g4, dN, ah, dO, g5, g6, g7, g8 int32
	var cO, g9, oN, oO, oP, oQ, ha, hb, hc, hd, dP, he, oR, b7, oS, hf int32
	var bC, hg, hh, hi, oT, oU, oV, b8, hj, oW, hk, dQ, ai, dR, hl, hm int32
	var hn, ho, cP, hp, oX, oY, oZ, o0, hq, hr, hs, ht, dS, hu, o1, b9 int32
	var dT, hv, hw, o2, o3, o4, o5, o6, hx, bD, hy, hz, o7, hA, o8, hB int32
	var hC, o9, pa, pb, pc, pd, hD, bE, hE, hF, pe, pf, hG, hH, pg, ph int32
	var pi, hI, bF, hJ, hK, pj, hL, hM, hN, pk, pl, pm, pn, po, pp, hO int32
	var bG, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, hP, dU, hQ, pq, hR, aN, pr, a6, hS, bl, a0, bH, a7, a8 int32
	var cQ, hT, dV, dW, hU, bm, bn, bo, bp, bq, hV, hW, hX, hY, ps, hZ int32
	var br, pt, pu, h0, bs, pv, h1, h2, pw, px, h3, py, h4, bt, pz, h5 int32
	var dX, h6, cR, h7, h8, pA, pB, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, pC, il, bu, pD, z, A, B, C, D, E, F, J, K, G int32
	var H, I, cS, cT, cU, cV, cW, dY, cX, dZ, d0, cY, cZ, c0, bI, im int32
	var pE, in, pF, ca, io, pG, pH, ip, bv, cb, bJ, bK, cc, cd, bL, ce int32
	var cf, c1, iq, c2, pI, ir, pJ, cg, is, pK, pL, it, pM, iu, c3, iv int32
	var iw, pN, pO, bM, S, ix, d1, iy, iz, iA, iB, c4, iC, pP, pQ, pR int32
	var pS, iD, iE, iF, iG, d2, iH, pT, ch, aj, d3, iI, iJ, iK, iL, c5 int32
	var iM, pU, pV, pW, pX, iN, iO, iP, iQ, d4, iR, pY, ci, iS, pZ, ak int32
	var d5, iT, iU, iV, iW, c6, iX, p0, p1, p2, p3, iY, iZ, i0, i1, d6 int32
	var i2, p4, cj, bw, d7, p5, c7, i3, p6, c8, ck, i4, p7, i5, c9, i6 int32
	var i7, p8, da, p9, a9, qa, i8, d8, qb, cl, i9, qc, qd, qe, ja, jb int32
	var db, jc, dc, qf, jd, qg, cm, je, qh, qi, jf, qj, jg, jh, ji, bN int32
	var jj, qk, jk, ql, cn, jl, qm, qn, jm, dd, de, df, qo, qp, dg, jn int32
	var d9, T, jo, ea, jp, jq, jr, js, dh, jt, qq, qr, qs, qt, ju, jv int32
	var jw, jx, eb, jy, qu, co, jz, qv, jA, qw, di, cp, jB, qx, U, jC int32
	var ec, jD, jE, jF, jG, dj, jH, qy, qz, qA, qB, jI, jJ, jK, jL, ed int32
	var jM, qC, cq, jN, qD, jO, aO, qE, ba, qF, jP, ee, qG, cr, jQ, qH int32
	var qI, qJ, jR, jS, dk, jT, dl, qK, jU, qL, cs, jV, qM, qN, jW, qO int32
	var jX, jY, jZ, bO, j0, qP, j1, qQ, ct, j2, qR, qS, j3 int32
	var j4, qT, qU, qV, qW, qX, ef, eg, eh, qY, qZ, q0, q1, q2, j5, q3 int64
	var q4, q5, q6, q7, q8, q9, ra, rb, rc, j6, rd, re, ei, rf, rg, rh int64
	var j7, ej, j8, cu, ek, j9, ka, ri, rj, rk, rl, rm, rn, ro, rp, rq int64
	var rr, kb, kc, aP, al, aQ, aR, rs, rt, ru, kd, ke, kf, rv, rw, rx int64
	var ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, el int64
	var em, en, rN, rO, rP, rQ, rR, rS, eo, ep, eq, rT, rU, rV, rW, rX int64
	var rY, er, es, et, kg, eu, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, sc, aS, aT, aU, aV, kh, ev, ki, kj, kk, sd, se, sf int64
	var sg, kl, sh, si, km int64
	_, _ = p7, qx
	L = 0
	j4 = 0
	kn = m.G0
	b = kn - 400
	m.G0 = b
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cv < L {
		goto aS
	}
	ew = 21
aT:
	switch ew + -20 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	ko = m.G0
	ex = 16
	cw = ko - ex
	m.G0 = cw
	Fn1266(m, cw, l1)
	a = m.M
	kp = Fn1556(m, cw, b+399, 1104184)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = cw + ex
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kp
d:
	m.G0 = b + 400
	return
aW:
	base.MemoryCopy(m, b+64, l0, int32(120))
	if df == 0 {
		goto ab
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	di = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jB = int32(uint32(di-cp) >> 4)
	qx = base.B2i32(di == cp)
	if di == cp {
		goto aX
	}
	U = cp
	jC = jB
aY:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if ec < 0 {
		goto aZ
	}
	jD = 21
a0:
	switch jD {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto q
	case 12:
		goto a1
	case 14:
		goto a2
	case 17, 19:
		goto a3
	case 20:
		goto a4
	default:
	}
	jE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if jF == 0 {
		goto a5
	}
	jG = jF
	dj = jE
a6:
	Fn1061(m, dj)
	a = m.M
	Fn1061(m, dj+16)
	a = m.M
	jH = jG + -1
	if jH != 0 {
		jG = jH
		dj = dj + 32
		goto a6
	}
a5:
	if ec == 0 {
		goto q
	}
	cq = jE
C:
	Fn1867(m, cq)
	a = m.M
q:
	jN = jC + -1
	if jN != 0 {
		U = U + 16
		jC = jN
		goto aY
	}
aX:
	if qw != 0 {
		Fn1868(m, df)
		a = m.M
	}
	if di == cp {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jA
	qD = m.G0
	jO = 32
	aO = qD - jO
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = jB + jA
	km = 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(km)%64) | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(km)%64) | base.I64_extend_i32_u(aO+4)
	qE = Fn1273(m, 1049375, aO+16)
	a = m.M
	m.G0 = aO + jO
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = qE
	ba = b + 64
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+100)))
	jP = 3
	if qF&jP != jP {
		goto ac
	}
	ee = b + 164
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = 16843009
	qG = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int64)(unsafe.Add(a, uint32(ee))) = 72340172838076673
	cr = qG ^ 3
	jQ = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = jQ + -1
	if jQ != 0 {
		goto ac
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if qH == 0 {
		goto a7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	Fn1867(m, qI)
	a = m.M
a7:
	Fn1867(m, cr)
	a = m.M
ac:
	Fn1077(m, b+104)
	a = m.M
	qJ = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if qJ != 1 {
		goto ad
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	jS = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if jS == 0 {
		goto a8
	}
	dk = jR + 24
	jT = jS
a9:
	dl = dk + -16
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	jU = 3
	if qK&jU != jU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = 16843009
	qL = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = 72340172838076673
	cs = qL ^ 3
	jV = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = jV + -1
	if jV != 0 {
		goto ae
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if qM == 0 {
		goto ba
	}
	qN = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	Fn1867(m, qN)
	a = m.M
ba:
	Fn1867(m, cs)
	a = m.M
ae:
	Fn1077(m, dk)
	a = m.M
	jW = jT + -1
	if jW != 0 {
		dk = dk + 64
		jT = jW
		goto a9
	}
a8:
	qO = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if qO == 0 {
		goto ad
	}
	Fn1867(m, jR)
	a = m.M
ad:
	jX = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	if jX == -1 {
		goto af
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	jZ = *(*int32)(unsafe.Add(a, uint32(ba)+96))
	if jZ == 0 {
		goto bb
	}
	bO = jY
	j0 = jZ
bc:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	j1 = 3
	if qP&j1 != j1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = 16843009
	qQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = 72340172838076673
	ct = qQ ^ 3
	j2 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = j2 + -1
	if j2 != 0 {
		goto ag
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if qR == 0 {
		goto bd
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	Fn1867(m, qS)
	a = m.M
bd:
	Fn1867(m, ct)
	a = m.M
ag:
	j3 = j0 + -1
	if j3 != 0 {
		bO = bO + 12
		j0 = j3
		goto bc
	}
bb:
	if jX == 0 {
		goto af
	}
	Fn1867(m, jY)
	a = m.M
af:
	goto d
ah:
	if d9 == dg {
		goto be
	}
	T = dg
	jo = int32(uint32(d9-dg) >> 4)
bf:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if ea < 0 {
		goto bg
	}
	jp = 21
bh:
	switch jp {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto r
	case 12:
		goto bi
	case 14:
		goto bj
	case 17, 19:
		goto bk
	case 20:
		goto bl
	default:
	}
	jq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if jr == 0 {
		goto bm
	}
	js = jr
	dh = jq
bn:
	Fn1061(m, dh)
	a = m.M
	Fn1061(m, dh+16)
	a = m.M
	jt = js + -1
	if jt != 0 {
		js = jt
		dh = dh + 32
		goto bn
	}
bm:
	if ea == 0 {
		goto r
	}
	co = jq
D:
	Fn1867(m, co)
	a = m.M
r:
	jz = jo + -1
	if jz != 0 {
		T = T + 16
		jo = jz
		goto bf
	}
be:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if qv == 0 {
		goto d
	}
	Fn1868(m, jn)
	a = m.M
	goto d
E:
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	si = *(*int64)(unsafe.Add(a, uint32(l0)))
	if si != 2 {
		goto aW
	}
	if df == 0 {
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = qp
	jn = df
	d9 = qo
	goto ah
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = de
	dg = dd
	jn = e
	d9 = ey
	goto ah
G:
	sh = *(*int64)(unsafe.Add(a, uint32(l0)))
	if sh != 2 {
		goto bo
	}
	if bX == bM {
		goto bp
	}
	S = bM
	ix = int32(uint32(bX-bM) >> 5)
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d1 < 0 {
		goto br
	}
	iy = 21
bs:
	switch iy {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto s
	case 12:
		goto bt
	case 14:
		goto bu
	case 17, 19:
		goto bv
	case 20:
		goto bw
	default:
	}
	iz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if iA == 0 {
		goto bx
	}
	iB = iA
	c4 = iz
by:
	Fn1061(m, c4)
	a = m.M
	Fn1061(m, c4+16)
	a = m.M
	iC = iB + -1
	if iC != 0 {
		iB = iC
		c4 = c4 + 32
		goto by
	}
bx:
	if d1 == 0 {
		goto s
	}
	ch = iz
H:
	Fn1867(m, ch)
	a = m.M
s:
	aj = S + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d3 < 0 {
		goto bz
	}
	iI = 21
bA:
	switch iI {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto t
	case 12:
		goto bB
	case 14:
		goto bC
	case 17, 19:
		goto bD
	case 20:
		goto bE
	default:
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if iK == 0 {
		goto bF
	}
	iL = iK
	c5 = iJ
bG:
	Fn1061(m, c5)
	a = m.M
	Fn1061(m, c5+16)
	a = m.M
	iM = iL + -1
	if iM != 0 {
		iL = iM
		c5 = c5 + 32
		goto bG
	}
bF:
	if d3 == 0 {
		goto t
	}
	ci = iJ
I:
	Fn1867(m, ci)
	a = m.M
t:
	iS = ix + -1
	if iS != 0 {
		S = S + 32
		ix = iS
		goto bq
	}
bp:
	if cv != 0 {
		Fn1868(m, bd)
		a = m.M
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if pZ == -1 {
		goto d
	}
	ak = b + 264
	d5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if d5 < 0 {
		goto bH
	}
	iT = 21
bI:
	switch iT {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto u
	case 12:
		goto bJ
	case 14:
		goto bK
	case 17, 19:
		goto bL
	case 20:
		goto bM
	default:
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if iV == 0 {
		goto bN
	}
	iW = iV
	c6 = iU
bO:
	Fn1061(m, c6)
	a = m.M
	Fn1061(m, c6+16)
	a = m.M
	iX = iW + -1
	if iX != 0 {
		iW = iX
		c6 = c6 + 32
		goto bO
	}
bN:
	if d5 == 0 {
		goto u
	}
	cj = iU
J:
	Fn1867(m, cj)
	a = m.M
u:
	goto d
v:
	if 4294967293 < uint32(cd) {
		goto ai
	}
	if cc != 1 {
		goto ai
	}
	if bJ == 0 {
		goto bP
	}
	c1 = bL + 24
	iq = bJ
bQ:
	c2 = c1 + -16
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	ir = 3
	if pI&ir != ir {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = 16843009
	pJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(c2))) = 72340172838076673
	cg = pJ ^ 3
	is = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = is + -1
	if is != 0 {
		goto aj
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if pK != 0 {
		pL = *(*int32)(unsafe.Add(a, uint32(cg+4)))
		Fn1868(m, pL)
		a = m.M
	}
	Fn1868(m, cg)
	a = m.M
aj:
	Fn1077(m, c1)
	a = m.M
	it = iq + -1
	if it != 0 {
		c1 = c1 + 64
		iq = it
		goto bQ
	}
bP:
	if ce != 0 {
		Fn1868(m, bL)
		a = m.M
	}
ai:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if pM == 255 {
		goto bR
	}
	Fn1077(m, b)
	a = m.M
bR:
	iu = 3
	if base.B2i32(bK&iu == iu)&cb == 0 {
		bM = bv
		goto G
	}
	c3 = cf<<8 | bK&252
	iv = c3 + 12
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw + -1
	if iw != 0 {
		bM = bv
		goto G
	}
	pN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if pN != 0 {
		pO = *(*int32)(unsafe.Add(a, uint32(c3+4)))
		Fn1868(m, pO)
		a = m.M
	}
	Fn1868(m, c3)
	a = m.M
	bM = bv
	goto G
ak:
	if dY == -1 {
		bv = cS
		cb = cT
		bJ = cU
		bK = cV
		cc = cW
		cd = cX
		bL = cY
		ce = cZ
		cf = c0
		goto v
	}
	if dZ == 0 {
		goto bS
	}
	bI = d0
	im = dZ
bT:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	in = 3
	if pE&in != in {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = 16843009
	pF = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(bI))) = 72340172838076673
	ca = pF ^ 3
	io = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = io + -1
	if io != 0 {
		goto al
	}
	pG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if pG != 0 {
		pH = *(*int32)(unsafe.Add(a, uint32(ca+4)))
		Fn1868(m, pH)
		a = m.M
	}
	Fn1868(m, ca)
	a = m.M
al:
	ip = im + -1
	if ip != 0 {
		bI = bI + 12
		im = ip
		goto bT
	}
bS:
	if dY == 0 {
		bv = cS
		cb = cT
		bJ = cU
		bK = cV
		cc = cW
		cd = cX
		bL = cY
		ce = cZ
		cf = c0
		goto v
	}
	Fn1868(m, d0)
	a = m.M
	bv = cS
	cb = cT
	bJ = cU
	bK = cV
	cc = cW
	cd = cX
	bL = cY
	ce = cZ
	cf = c0
	goto v
c:
	if E == -2 {
		bv = z
		cb = A
		bJ = B
		bK = C
		cc = D
		cd = F
		bL = G
		ce = H
		cf = I
		goto v
	}
	cS = z
	cT = A
	cU = B
	cV = C
	cW = D
	dY = E
	cX = F
	dZ = J
	d0 = K
	cY = G
	cZ = H
	c0 = I
	goto ak
am:
	pC = m.G0
	il = 16
	bu = pC - il
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bu))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bu)
	pD = Fn1273(m, 1060390, bu+8)
	a = m.M
	m.G0 = bu + il
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pD
	z = h9
	A = 1
	B = ia
	C = ib
	D = ic
	E = id
	F = ie
	J = ig
	K = ih
	G = ii
	H = ij
	I = ik
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hS
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cQ)
	if base.I32_wrap_i64(ki)&1 == 0 {
		h9 = a6
		ia = bl
		ib = a0
		ic = bH
		id = a7
		ie = a8
		ig = bm
		ih = bn
		ii = bo
		ij = bp
		ik = bq
		goto am
	}
	if a0&255 == 0 {
		goto bU
	}
	hX = bq << 8
	hY = 255
	if dV&hY != hY {
		goto bV
	}
	ps = m.G0
	hZ = 16
	br = ps - hZ
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(br))) = 1101844
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(br)
	pt = Fn1273(m, 1060390, br+8)
	a = m.M
	m.G0 = br + hZ
	h5 = pt
bW:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h5
	dX = 0
	h6 = 3
	if a0&h6 != h6 {
		z = a6
		A = dX
		B = bl
		C = a0
		D = bH
		E = a7
		F = a8
		J = bm
		K = bn
		G = bo
		H = bp
		I = bq
		goto c
	}
	cR = (hX | a0&252) & -4
	h7 = cR + 12
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h8 + -1
	if h8 != 0 {
		z = a6
		A = dX
		B = bl
		C = a0
		D = bH
		E = a7
		F = a8
		J = bm
		K = bn
		G = bo
		H = bp
		I = bq
		goto c
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cR)))
	if pA != 0 {
		pB = *(*int32)(unsafe.Add(a, uint32(cR+4)))
		Fn1868(m, pB)
		a = m.M
	}
	Fn1868(m, cR)
	a = m.M
	z = a6
	A = dX
	B = bl
	C = a0
	D = bH
	E = a7
	F = a8
	J = bm
	K = bn
	G = bo
	H = bp
	I = bq
	goto c
W:
	hQ = 1
	pq = m.G0
	hR = 32
	aN = pq - hR
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = hQ
	kh = 32
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(kh)%64) | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = base.I64_extend_i32_u(hQ)<<(uint(kh)%64) | base.I64_extend_i32_u(aN+4)
	pr = Fn1273(m, 1049375, aN+16)
	a = m.M
	m.G0 = aN + hR
	dd = dU
	de = pr
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fx = fw << 5
	bX = bd + fx
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bX
	lB = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(lB)
	if fw != 0 {
		goto bX
	}
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bd
	lC = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(lC)
	dx = -2
	h9 = bd
	ia = L
	ib = fy
	ic = dx
	id = dx
	ie = dx
	ig = L
	ih = L
	ii = L
	ij = L
	ik = L
	goto am
aU:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	ey = e + bb<<4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ey
	if bb == 0 {
		fu = e
		goto ao
	}
	cx = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if ez == -1 {
		fu = cx
		goto ao
	}
	kr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kr
	qT = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = qT
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ez
	O = b + 184
	W = b + 304
	bP = 0
	ks = m.G0
	t = ks - 32
	m.G0 = t
	eA = *(*int32)(unsafe.Add(a, uint32(W)))
	if eA < bP {
		goto bY
	}
	eB = 21
bZ:
	switch eB + -1 {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		goto b5
	case 6:
		goto b6
	case 7:
		goto b7
	default:
	}
	kt = Fn1179(m, W, t+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = kt
b8:
	m.G0 = t + 32
	kC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kC != 1 {
		goto b9
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dd = cx
	de = kD
	goto F
aS:
	ew = cv ^ -2147483648
	goto aT
ao:
	lz = m.G0
	fv = 32
	ar = lz - fv
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	kc = 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(kc)%64) | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(kc)%64) | base.I64_extend_i32_u(ar+4)
	lA = Fn1273(m, 1049375, ar+16)
	a = m.M
	m.G0 = ar + fv
	dd = fu
	de = lA
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	Fn1061(m, W)
	a = m.M
	goto b8
K:
	aW = 0
	goto e
b7:
	eh = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if -1 < eh {
		goto ca
	}
	kA = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(kA)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eh
	kB = Fn1573(m, t+8, t+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = kB
	aW = 1
	goto e
b6:
	dm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if -1 < dm {
		goto cb
	}
	ky = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ky)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_s(dm)
	kz = Fn1573(m, t+8, t+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = kz
	aW = 1
	goto e
b5:
	eg = int64(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if -1 < eg {
		goto cc
	}
	kw = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(kw)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eg
	kx = Fn1573(m, t+8, t+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = kx
	aW = 1
	goto e
b4:
	ef = int64(*(*int8)(unsafe.Add(a, uint32(W)+4)))
	if -1 < ef {
		goto cd
	}
	ku = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ku)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ef
	kv = Fn1573(m, t+8, t+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = kv
	aW = 1
	goto e
b3:
	qX = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = qX
	aW = bP
	goto e
b2:
	qW = int64(*(*uint32)(unsafe.Add(a, uint32(W)+4)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = qW
	aW = bP
	goto e
b1:
	qV = int64(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = qV
	aW = bP
	goto e
b0:
	qU = int64(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = qU
	aW = bP
	goto e
bY:
	eB = eA ^ -2147483648
	goto bZ
cd:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ef
	goto K
cc:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eg
	goto K
cb:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(dm)
	goto K
ca:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eh
	goto K
b9:
	if bb == 1 {
		dU = cx
		goto W
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	cy = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	eC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eC == -1 {
		dU = cy
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	kE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kE
	qZ = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = qZ
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eC
	Fn1181(m, b+184, b+304)
	a = m.M
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if kF == 0 {
		kG = *(*int32)(unsafe.Add(a, uint32(b)+188))
		dd = cy
		de = kG
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz&255 == 0 {
		dU = cy
		goto W
	}
	if bb == 2 {
		goto ap
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + 48
	eD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if eD == -1 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3
	kH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kH
	q1 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = q1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eD
	Fn1182(m, b+184, b+304)
	a = m.M
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if kI == 0 {
		goto ce
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eH = kJ
cf:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eH
aq:
	fs = 3
	if cz&fs != fs {
		goto E
	}
	bW = cz & -4
	ft = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = ft + -1
	if ft != 0 {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if lx != 0 {
		ly = *(*int32)(unsafe.Add(a, uint32(bW+4)))
		Fn1868(m, ly)
		a = m.M
	}
	Fn1868(m, bW)
	a = m.M
	goto E
X:
	Fn1077(m, b+184)
	a = m.M
	goto aq
ar:
	if dp == -1 {
		goto X
	}
	cD = b + 224
	lr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if lr != 1 {
		goto as
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if fn == 0 {
		goto cg
	}
	fo = fn
	cE = fm + 24
ch:
	cF = cE + -16
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	fp = 3
	if ls&fp != fp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = 16843009
	lt = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = 72340172838076673
	bV = lt ^ 3
	fq = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = fq + -1
	if fq != 0 {
		goto at
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if lu == 0 {
		goto ci
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	Fn1867(m, lv)
	a = m.M
ci:
	Fn1867(m, bV)
	a = m.M
at:
	Fn1077(m, cE)
	a = m.M
	fr = fo + -1
	if fr != 0 {
		fo = fr
		cE = cE + 64
		goto ch
	}
cg:
	lw = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if lw == 0 {
		goto as
	}
	Fn1867(m, fm)
	a = m.M
as:
	goto X
au:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fe
	dw = b + 252
	ff = *(*int32)(unsafe.Add(a, uint32(dw)))
	if ff == -1 {
		goto av
	}
	fg = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if fh == 0 {
		goto cj
	}
	by = fg
	fi = fh
ck:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	fj = 3
	if ln&fj != fj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = 16843009
	lo = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(by))) = 72340172838076673
	bU = lo ^ 3
	fk = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = fk + -1
	if fk != 0 {
		goto aw
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if lp == 0 {
		goto cl
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	Fn1867(m, lq)
	a = m.M
cl:
	Fn1867(m, bU)
	a = m.M
aw:
	fl = fi + -1
	if fl != 0 {
		by = by + 12
		fi = fl
		goto ck
	}
cj:
	if ff == 0 {
		goto av
	}
	Fn1867(m, fg)
	a = m.M
av:
	goto ar
cm:
	if ek == 2 {
		goto cn
	}
	ri = *(*int64)(unsafe.Add(a, uint32(b)+312))
	rj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = rr
	lk = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = lk
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(kK)
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = q0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = qY
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ri
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	goto E
ax:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fc
	goto ar
ay:
	li = m.G0
	fb = 32
	ap = li - fb
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 5
	ka = 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ka)%64) | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ka)%64) | base.I64_extend_i32_u(ap+4)
	lj = Fn1273(m, 1049375, ap+16)
	a = m.M
	m.G0 = ap + fb
	fc = lj
	goto ax
az:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fa
	goto X
aA:
	e8 = 4
	lg = m.G0
	e9 = 32
	ao = lg - e9
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e8
	j9 = 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(j9)%64) | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(j9)%64) | base.I64_extend_i32_u(ao+e8)
	lh = Fn1273(m, 1049375, ao+16)
	a = m.M
	m.G0 = ao + e9
	fa = lh
	goto az
Y:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+368))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if eZ == -2 {
		fc = eY
		goto ax
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eZ
	dt = b + 304
	bc = b + 44
	k3 = m.G0
	u = k3 - 48
	m.G0 = u
	ei = 2
	k4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if k4 == 0 {
		cu = ei
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bx == k5 {
		cu = ei
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bx + 16
	bT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if bT == -1 {
		cu = ei
		goto L
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = k6 + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k7
	rf = *(*int64)(unsafe.Add(a, uint32(bx)+4))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = rf
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT < 0 {
		goto co
	}
	e0 = 21
cp:
	switch e0 + -16 {
	case 0, 2:
		dv = bc
		ej = 0
		e4 = bx
		goto aB
	case 1:
		goto cq
	default:
	}
	Fn1180(m, u+32, u)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if k8 != 0 {
		goto cr
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+44))
	la = *(*int32)(unsafe.Add(a, uint32(u)+40))
	e6 = la
	j8 = 1
	e7 = k9
cs:
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = base.I64_extend_i32_u(e7)<<32 | base.I64_extend_i32_u(e6)
	cu = j8
L:
	*(*int64)(unsafe.Add(a, uint32(dt))) = cu
	m.G0 = u + 48
	ek = *(*int64)(unsafe.Add(a, uint32(b)+304))
	if ek != -1 {
		goto cm
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fe = lf
	goto au
Z:
	if bR == -2147483631 {
		goto Y
	}
	X = b + 376
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if dr < 0 {
		goto ct
	}
	eO = 21
cu:
	switch eO {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto w
	case 12:
		goto cv
	case 14:
		goto cw
	case 17, 19:
		goto cx
	case 20:
		goto cy
	default:
	}
	eP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if eQ == 0 {
		goto cz
	}
	eR = eQ
	cC = eP
cA:
	Fn1061(m, cC)
	a = m.M
	Fn1061(m, cC+16)
	a = m.M
	eS = eR + -1
	if eS != 0 {
		eR = eS
		cC = cC + 32
		goto cA
	}
cz:
	if dr == 0 {
		goto w
	}
	bS = eP
M:
	Fn1867(m, bS)
	a = m.M
w:
	goto Y
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = -1
	goto Z
cC:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+380))
	rd = *(*int64)(unsafe.Add(a, uint32(dq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(dq)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = re
	Fn1186(m, b+364, b+304)
	a = m.M
	Fn1868(m, dq)
	a = m.M
	goto Z
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = -1
	goto Z
cE:
	Fn1186(m, b+364, b+376)
	a = m.M
	goto Y
aC:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eN
	goto aq
aD:
	kV = m.G0
	eM = 32
	an = kV - eM
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 3
	j6 = 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(j6)%64) | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(j6)%64) | base.I64_extend_i32_u(an+4)
	kW = Fn1273(m, 1049375, an+16)
	a = m.M
	m.G0 = an + eM
	eN = kW
	goto aC
cF:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(kP)
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+185)) = uint16(kQ)
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q6
	kR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kR
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(eF)
	if bb == 4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + 80
	eI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if eI == -1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 5
	kS = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kS
	q7 = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = q7
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eI
	cA = b + 304
	cB = b + 376
	kT = m.G0
	bQ = kT - 16
	m.G0 = bQ
	dn = *(*int32)(unsafe.Add(a, uint32(cB)))
	if dn < 0 {
		goto cG
	}
	eJ = 21
cH:
	switch eJ + -16 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	default:
	}
	Fn1191(m, cA, cB)
	a = m.M
aE:
	m.G0 = bQ + 16
	eK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dp == -2 {
		fa = eK
		goto az
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dp
	if bb == 5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + 96
	bR = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bR == -1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 6
	kU = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kU
	rc = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = rc
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bR
	if bR < 0 {
		goto cL
	}
	eL = 21
cM:
	switch eL + -16 {
	case 0:
		goto cD
	case 1:
		goto cC
	case 2:
		goto cB
	default:
		goto cE
	}
ap:
	kN = m.G0
	eG = 32
	am = kN - eG
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 2
	j5 = 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(j5)%64) | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(j5)%64) | base.I64_extend_i32_u(am+4)
	kO = Fn1273(m, 1049375, am+16)
	a = m.M
	m.G0 = am + eG
	eH = kO
	goto cf
ce:
	if bb == 3 {
		goto aD
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + 64
	eE = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if eE == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 4
	kL = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kL
	q2 = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = q2
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	Fn1183(m, b+304, b+224)
	a = m.M
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if eF != 255 {
		goto cF
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eN = kM
	goto aC
aa:
	if dn == -2147483631 {
		goto aE
	}
	Fn1061(m, cB)
	a = m.M
	goto aE
cK:
	*(*int32)(unsafe.Add(a, uint32(cA))) = -1
	goto aa
cJ:
	do = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	q8 = *(*int64)(unsafe.Add(a, uint32(do)+8))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = q9
	Fn1191(m, cA, bQ)
	a = m.M
	Fn1867(m, do)
	a = m.M
	goto aa
cI:
	*(*int32)(unsafe.Add(a, uint32(cA))) = -1
	goto aa
cG:
	eJ = dn ^ -2147483648
	goto cH
cL:
	eL = bR ^ -2147483648
	goto cM
cy:
	eU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if eV == 0 {
		goto cN
	}
	eW = eV
	ds = eU
cO:
	Fn1061(m, ds)
	a = m.M
	eX = eW + -1
	if eX != 0 {
		eW = eX
		ds = ds + 16
		goto cO
	}
cN:
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if k1 == 0 {
		goto w
	}
	bS = eU
	goto M
cx:
	eT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Fn1061(m, eT)
	a = m.M
	bS = eT
	goto M
cw:
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if kZ == 0 {
		goto w
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bS = k0
	goto M
cv:
	kX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if kX == 0 {
		goto w
	}
	kY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bS = kY
	goto M
ct:
	eO = dr ^ -2147483648
	goto cu
aF:
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = e5
	cu = -1
	goto L
aB:
	if bT == -2147483631 {
		goto cP
	}
	Fn1061(m, u)
	a = m.M
cP:
	if ej != 2 {
		e6 = dv
		j8 = ej
		e7 = e4
		goto cs
	}
	e5 = dv
	goto aF
cq:
	du = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rg = *(*int64)(unsafe.Add(a, uint32(du)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = rh
	e1 = u + 32
	Fn1180(m, e1, u+16)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(u)+32))
	e2 = lc & 1
	if e2 != 0 {
		goto cQ
	}
	e3 = 8
cR:
	ld = *(*int32)(unsafe.Add(a, uint32(e1+e3)))
	le = *(*int32)(unsafe.Add(a, uint32(u)+44))
	Fn1867(m, du)
	a = m.M
	if e2 != 0 {
		goto cS
	}
	j7 = 1
cT:
	dv = ld
	ej = j7
	e4 = le
	goto aB
co:
	e0 = bT ^ -2147483648
	goto cp
cr:
	lb = *(*int32)(unsafe.Add(a, uint32(u)+36))
	e5 = lb
	goto aF
cQ:
	e3 = 4
	goto cR
cS:
	j7 = 2
	goto cT
cn:
	ll = m.G0
	fd = 32
	aq = ll - fd
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 1102856
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 6
	kb = 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(kb)%64) | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(kb)%64) | base.I64_extend_i32_u(aq+4)
	lm = Fn1273(m, 1049375, aq+16)
	a = m.M
	m.G0 = aq + fd
	fe = lm
	goto au
bX:
	fz = b + 304
	bY = 4
	as = fz | bY
	a1 = b + 8
	dy = 1
	cG = b | dy
	cH = b + 312
	fA = fz | dy
	cI = b + 184 | bY
	fB = b + 344 | bY
	fC = b + 224 | bY
	N = b + 264 | bY
	fD = 255
	dz = -2
	dA = 0
	f = bd
	v = dA
	aP = 2
	al = 0
	g = L
	aQ = j4
	h = dA
	i = dz
	j = dz
	k = dz
	l = fD
	Y = dA
	Z = fD
	n = L
	aR = j4
	at = L
	r = L
	s = L
	o = L
	p = L
	q = L
	au = L
	av = L
cU:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ == -1 {
		goto cV
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = lD
	rs = *(*int64)(unsafe.Add(a, uint32(f+4)))
	*(*int64)(unsafe.Add(a, uint32(as))) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cJ
	if cJ < 0 {
		goto cW
	}
	fE = 21
cX:
	switch fE + -1 {
	case 0:
		goto cY
	default:
	case 3:
		goto cZ
	case 11:
		goto c0
	case 12:
		goto c1
	case 13:
		goto c2
	case 14:
		goto c3
	}
	fF = b + 304
	lE = m.G0
	fG = 16
	cK = lE - fG
	m.G0 = cK
	Fn1266(m, cK, fF)
	a = m.M
	lF = Fn1556(m, cK, b+399, 1104280)
	a = m.M
	Fn1061(m, fF)
	a = m.M
	m.G0 = cK + fG
	lG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lF
x:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if nC != 1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	fY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + fY
	fZ = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fZ
	nD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nD
	z = fZ
	A = fY
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
c5:
	a6 = bX
	hS = int32(uint32(fx+-32)>>5) + dy
	ev = aS
	ki = aT
	bl = aw
	kj = aU
	a0 = ax
	bH = ay
	a7 = az
	a8 = aA
	cQ = aB
	hT = aC
	dV = aD
	dW = aE
	kk = aV
	hU = aF
	bm = aG
	bn = aH
	bo = aI
	bp = aJ
	bq = aK
	hV = aL
	hW = aM
	goto an
f:
	hP = f + 32
	if hP != bX {
		f = hP
		v = v + 1
		aP = aS
		al = aT
		g = aw
		aQ = aU
		h = ax
		i = ay
		j = az
		k = aA
		l = aB
		Y = aC
		Z = aD
		n = aE
		aR = aV
		at = aF
		r = aG
		s = aH
		o = aI
		p = aJ
		q = aK
		au = aL
		av = aM
		goto cU
	}
	goto c5
c6:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hK = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hK
	if hJ == hK {
		goto c7
	}
	pj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = pj
	sc = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = sc
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hJ
	Fn1181(m, b+184, b+304)
	a = m.M
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if hL != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + hM
	hN = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hN
	pk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pk
	z = hN
	A = hM
	B = g
	C = 0
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
c9:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hF = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hF
	if hE == hF {
		goto da
	}
	pe = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = pe
	sb = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hE
	Fn1182(m, b+184, b+304)
	a = m.M
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if pf == 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	hG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + hG
	hH = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hH
	pg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pg
	z = hH
	A = hG
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dc:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hz = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hz
	if hy == hz {
		goto dd
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = o7
	r6 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hy
	Fn1183(m, b+304, b+184)
	a = m.M
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if hA != 255 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o8 = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o8)
	hB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + hB
	hC = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hC
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o9
	z = hC
	A = hB
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
df:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	hj = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hj
	if b8 == hj {
		goto dg
	}
	oW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(fB)+8)) = oW
	r2 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(fB))) = r2
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b8
	if b8 < 0 {
		goto dh
	}
	hk = 21
di:
	switch hk + -16 {
	case 0, 2:
		goto dj
	case 1:
		goto dk
	default:
	}
	Fn1191(m, b+304, b+344)
	a = m.M
aG:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dT != -2 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + hv
	hw = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o2
	z = hw
	A = hv
	B = g
	C = h
	D = i
	E = j
	F = -2
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dm:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	g3 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g3
	if b6 == g3 {
		goto dn
	}
	oM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = oM
	rZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	if b6 < 0 {
		goto do
	}
	g4 = 21
dp:
	switch g4 + -16 {
	case 0, 2:
		goto dq
	case 1:
		goto dr
	default:
	}
	Fn1186(m, b+224, b+184)
	a = m.M
aH:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hg != -2 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	hh = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + hh
	hi = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hi
	oT = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = oT
	bv = hi
	cb = hh
	bJ = g
	bK = h
	cc = i
	cd = k
	bL = o
	ce = p
	cf = q
	goto v
dt:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gI = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gI
	if b2 == gI {
		goto du
	}
	oe = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = oe
	rO = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(fC))) = rO
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b2
	if b2 < 0 {
		goto dv
	}
	gJ = 21
dw:
	switch gJ + -16 {
	case 0, 2:
		eu = 0
		gQ = Y
		dK = at
		goto aI
	case 1:
		goto dx
	default:
	}
	Q = b + 304
	ae = b + 224
	b3 = 0
	of = m.G0
	x = of - 32
	m.G0 = x
	gK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gK < b3 {
		goto dy
	}
	gL = 21
dz:
	switch gL + -1 {
	case 0:
		goto dA
	case 1:
		goto dB
	case 2:
		goto dC
	case 3:
		goto dD
	case 4:
		goto dE
	case 5:
		goto dF
	case 6:
		goto dG
	case 7:
		goto dH
	default:
	}
	og = Fn1179(m, ae, x+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = og
dI:
	m.G0 = x + 32
	op = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if op != 0 {
		goto dJ
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	or = *(*int32)(unsafe.Add(a, uint32(b)+312))
	aS = 1
	aT = al
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = j
	aA = k
	aB = l
	aC = oq
	aD = Z
	aE = n
	aV = aR
	aF = or
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
dK:
	od = m.G0
	gH = 16
	bA = od - gH
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = base.I64_extend_i32_u(gH)<<32 | base.I64_extend_i32_u(bA)
	Fn92(m, 1050220, bA+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	oc = m.G0
	gG = 16
	bz = oc - gG
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = base.I64_extend_i32_u(gG)<<32 | base.I64_extend_i32_u(bz)
	Fn92(m, 1050220, bz+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gD
	gE = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gE
	oa = m.G0
	gF = 16
	bk = oa - gF
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bk)
	ob = Fn1273(m, 1060410, bk+8)
	a = m.M
	m.G0 = bk + gF
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ob
	z = gE
	A = gD
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dN:
	if aP == 2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gA
	gB = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gB
	n8 = m.G0
	gC = 16
	bj = n8 - gC
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(bj))) = 1101879
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bj)
	n9 = Fn1273(m, 1060410, bj+8)
	a = m.M
	m.G0 = bj + gC
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n9
	z = gB
	A = gA
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dO:
	if j == -2 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gx
	gy = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gy
	n6 = m.G0
	gz = 16
	bi = n6 - gz
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1101869
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bi)
	n7 = Fn1273(m, 1060410, bi+8)
	a = m.M
	m.G0 = bi + gz
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n7
	cS = gy
	cT = gx
	cU = g
	cV = h
	cW = i
	dY = j
	cX = k
	dZ = r
	d0 = s
	cY = o
	cZ = p
	c0 = q
	goto ak
dP:
	if k == -2 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gu
	gv = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gv
	n4 = m.G0
	gw = 16
	bh = n4 - gw
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(bh))) = 1101857
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bh)
	n5 = Fn1273(m, 1060410, bh+8)
	a = m.M
	m.G0 = bh + gw
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n5
	z = gv
	A = gu
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dQ:
	gq = 255
	if l&gq == gq {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gr = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gr
	gs = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gs
	n2 = m.G0
	gt = 16
	bg = n2 - gt
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = 1101853
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bg)
	n3 = Fn1273(m, 1060410, bg+8)
	a = m.M
	m.G0 = bg + gt
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n3
	z = gs
	A = gr
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dR:
	gl = 255
	if Z&gl == gl {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gm
	gn = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gn
	n0 = m.G0
	gp = 16
	bf = n0 - gp
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1101844
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bf)
	n1 = Fn1273(m, 1060410, bf+8)
	a = m.M
	m.G0 = bf + gp
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n1
	z = gn
	A = gm
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dS:
	if h&255 == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gi
	gj = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gj
	nY = m.G0
	gk = 16
	be = nY - gk
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(be))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(be)
	nZ = Fn1273(m, 1060410, be+8)
	a = m.M
	m.G0 = be + gk
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nZ
	z = gj
	A = gi
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dT:
	if al == 1 {
		goto dM
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gd = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gd
	if gc == gd {
		goto dK
	}
	nL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = nL
	rI = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = rI
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gc
	P = b + 184
	ad = b + 304
	b1 = 0
	nM = m.G0
	w = nM - 32
	m.G0 = w
	ge = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ge < b1 {
		goto dU
	}
	gf = 21
dV:
	switch gf + -1 {
	case 0:
		goto dW
	case 1:
		goto dX
	case 2:
		goto dY
	case 3:
		goto dZ
	case 4:
		goto d0
	case 5:
		goto d1
	case 6:
		goto d2
	case 7:
		goto d3
	default:
	}
	nN = Fn1179(m, ad, w+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = nN
d4:
	m.G0 = w + 32
	nW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if nW == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + gg
	gh = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gh
	nX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nX
	z = gh
	A = gg
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
d6:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	f1 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f1
	if f0 == f1 {
		goto dL
	}
	nF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = nF
	rH = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(as))) = rH
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f0
	ac = b + 304
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dD < 0 {
		goto d7
	}
	f2 = 21
d8:
	switch f2 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto y
	case 12:
		goto d9
	case 14:
		goto ea
	case 17, 19:
		goto eb
	case 20:
		goto ec
	default:
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if f4 == 0 {
		goto ed
	}
	f5 = f4
	cM = f3
ee:
	Fn1061(m, cM)
	a = m.M
	Fn1061(m, cM+16)
	a = m.M
	f6 = f5 + -1
	if f6 != 0 {
		f5 = f6
		cM = cM + 32
		goto ee
	}
ed:
	if dD == 0 {
		goto y
	}
	b0 = f3
N:
	Fn1867(m, b0)
	a = m.M
y:
	aS = aP
	aT = al
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = j
	aA = k
	aB = l
	aC = Y
	aD = Z
	aE = n
	aV = aR
	aF = at
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
cV:
	a6 = f + 32
	hS = v
	ev = aP
	ki = al
	bl = g
	kj = aQ
	a0 = h
	bH = i
	a7 = j
	a8 = k
	cQ = l
	hT = Y
	dV = Z
	dW = n
	kk = aR
	hU = at
	bm = r
	bn = s
	bo = o
	bp = p
	bq = q
	hV = au
	hW = av
	goto an
O:
	ab = b + 304
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dB < 0 {
		goto ef
	}
	fO = 21
eg:
	switch fO {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto z
	case 12:
		goto eh
	case 14:
		goto ei
	case 17, 19:
		goto ej
	case 20:
		goto ek
	default:
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if fQ == 0 {
		goto el
	}
	fR = fQ
	cL = fP
em:
	Fn1061(m, cL)
	a = m.M
	Fn1061(m, cL+16)
	a = m.M
	fS = fR + -1
	if fS != 0 {
		fR = fS
		cL = cL + 32
		goto em
	}
el:
	if dB == 0 {
		goto z
	}
	bZ = fP
P:
	Fn1867(m, bZ)
	a = m.M
z:
	goto x
c3:
	fN = b + 184
	d = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch mM + -2 {
	case 0:
		goto en
	default:
	case 2:
		goto eo
	case 3:
		goto ep
	case 7:
		goto eq
	case 8:
		goto er
	case 10:
		goto es
	}
a:
	a5 = 7
j:
	nw = 0
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(nw)
	*(*uint8)(unsafe.Add(a, uint32(fN)+1)) = uint8(a5)
	goto O
c2:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fM = b + 184
	c = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	switch lZ + -2 {
	case 0:
		goto et
	default:
	case 2:
		goto eu
	case 3:
		goto ev
	case 7:
		goto ew
	case 8:
		goto ex
	case 10:
		goto ey
	}
b:
	a4 = 7
k:
	mL = 0
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(mL)
	*(*uint8)(unsafe.Add(a, uint32(fM)+1)) = uint8(a4)
	if lY == 0 {
		goto x
	}
	Fn1868(m, c)
	a = m.M
	goto x
c1:
	fL = b + 184
	aa = *(*int32)(unsafe.Add(a, uint32(b)+308))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch lR + -2 {
	case 0:
		goto ez
	default:
	case 2:
		goto eA
	case 3:
		goto eB
	case 7:
		goto eC
	case 8:
		goto eD
	case 10:
		goto eE
	}
n:
	a3 = 7
l:
	lX = 0
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(lX)
	*(*uint8)(unsafe.Add(a, uint32(fL)+1)) = uint8(a3)
	goto O
c0:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fK = b + 184
	V = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+316))
	switch lK + -2 {
	case 0:
		goto eF
	default:
	case 2:
		goto eG
	case 3:
		goto eH
	case 7:
		goto eI
	case 8:
		goto eJ
	case 10:
		goto eK
	}
o:
	a2 = 7
m:
	lQ = 0
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(lQ)
	*(*uint8)(unsafe.Add(a, uint32(fK)+1)) = uint8(a2)
	if lJ == 0 {
		goto x
	}
	Fn1868(m, V)
	a = m.M
	goto x
cZ:
	lI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(lI)
	kd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	ke = 7
	if uint64(kd) < uint64(ke) {
		goto eL
	}
	kf = ke
eM:
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(kf)
	goto O
cY:
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(lH)
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	fI = 7
	if uint32(fH) < uint32(fI) {
		goto eN
	}
	fJ = fI
eO:
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(fJ)
	goto O
cW:
	fE = cJ ^ -2147483648
	goto cX
eN:
	fJ = fH
	goto eO
eL:
	kf = kd
	goto eM
eH:
	lO = *(*int32)(unsafe.Add(a, uint32(V)))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(V+4))))
	if lO^1953523044|(lP^104) != 0 {
		goto o
	}
	a2 = 6
	goto m
eJ:
	rz = *(*int64)(unsafe.Add(a, uint32(V)))
	rA = int64(*(*uint16)(unsafe.Add(a, uint32(V+8))))
	if base.B2i32(rz^7161128523421016430|(rA^29541) == 0) == 0 {
		goto o
	}
	a2 = 5
	goto m
eK:
	rx = *(*int64)(unsafe.Add(a, uint32(V)))
	ry = int64(*(*uint32)(unsafe.Add(a, uint32(V+8))))
	if base.B2i32(rx^7234316411285302633|(ry^1836020294) == 0) == 0 {
		goto o
	}
	a2 = 4
	goto m
eP:
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	if lN != 1919973477 {
		goto o
	}
	a2 = 3
	goto m
eI:
	rv = *(*int64)(unsafe.Add(a, uint32(V)))
	rw = int64(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if base.B2i32(rv^7307484473361266033|(rw^114) == 0) == 0 {
		goto o
	}
	a2 = 2
	goto m
eG:
	lM = *(*int32)(unsafe.Add(a, uint32(V)))
	if lM != 1701667182 {
		goto eP
	}
	a2 = 1
	goto m
eF:
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if lL != 25705 {
		goto o
	}
	a2 = 0
	goto m
eB:
	lV = *(*int32)(unsafe.Add(a, uint32(aa)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aa+4))))
	if lV^1953523044|(lW^104) != 0 {
		goto n
	}
	a3 = 6
	goto l
eD:
	rF = *(*int64)(unsafe.Add(a, uint32(aa)))
	rG = int64(*(*uint16)(unsafe.Add(a, uint32(aa+8))))
	if base.B2i32(rF^7161128523421016430|(rG^29541) == 0) == 0 {
		goto n
	}
	a3 = 5
	goto l
eE:
	rD = *(*int64)(unsafe.Add(a, uint32(aa)))
	rE = int64(*(*uint32)(unsafe.Add(a, uint32(aa+8))))
	if base.B2i32(rD^7234316411285302633|(rE^1836020294) == 0) == 0 {
		goto n
	}
	a3 = 4
	goto l
eQ:
	lU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if lU != 1919973477 {
		goto n
	}
	a3 = 3
	goto l
eC:
	rB = *(*int64)(unsafe.Add(a, uint32(aa)))
	rC = int64(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if base.B2i32(rB^7307484473361266033|(rC^114) == 0) == 0 {
		goto n
	}
	a3 = 2
	goto l
eA:
	lT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if lT != 1701667182 {
		goto eQ
	}
	a3 = 1
	goto l
ez:
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if lS != 25705 {
		goto n
	}
	a3 = 0
	goto l
eR:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mI != 97 {
		goto b
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if mJ != 109 {
		goto b
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if mK != 101 {
		goto b
	}
	a4 = 1
	goto k
ev:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if mD != 100 {
		goto b
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mE != 101 {
		goto b
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if mF != 112 {
		goto b
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if mG != 116 {
		goto b
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if mH != 104 {
		goto b
	}
	a4 = 6
	goto k
ex:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if mt != 110 {
		goto b
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mu != 97 {
		goto b
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if mv != 109 {
		goto b
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if mw != 101 {
		goto b
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if mx != 115 {
		goto b
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if my != 112 {
		goto b
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if mz != 97 {
		goto b
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if mA != 99 {
		goto b
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mB != 101 {
		goto b
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if mC != 115 {
		goto b
	}
	a4 = 5
	goto k
ey:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if mh != 105 {
		goto b
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mi != 109 {
		goto b
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if mj != 112 {
		goto b
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if mk != 111 {
		goto b
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ml != 114 {
		goto b
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if mm != 116 {
		goto b
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if mn != 101 {
		goto b
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if mo != 100 {
		goto b
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mp != 70 {
		goto b
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if mq != 114 {
		goto b
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if mr != 111 {
		goto b
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ms != 109 {
		goto b
	}
	a4 = 4
	goto k
ew:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l8 != 113 {
		goto b
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if l9 != 117 {
		goto b
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ma != 97 {
		goto b
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if mb != 108 {
		goto b
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if mc != 105 {
		goto b
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if md != 102 {
		goto b
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if me != 105 {
		goto b
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if mf != 101 {
		goto b
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mg != 114 {
		goto b
	}
	a4 = 2
	goto k
eu:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch l4 + -101 {
	case 0:
		goto eS
	default:
		goto b
	case 9:
		goto eR
	}
et:
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l2 != 105 {
		goto b
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if l3 != 100 {
		goto b
	}
	a4 = 0
	goto k
eS:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if l5 != 120 {
		goto b
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if l6 != 112 {
		goto b
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if l7 != 114 {
		goto b
	}
	a4 = 3
	goto k
eT:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if nt != 97 {
		goto a
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if nu != 109 {
		goto a
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if nv != 101 {
		goto a
	}
	a5 = 1
	goto j
ep:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if no != 100 {
		goto a
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if np != 101 {
		goto a
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if nq != 112 {
		goto a
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if nr != 116 {
		goto a
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ns != 104 {
		goto a
	}
	a5 = 6
	goto j
er:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ne != 110 {
		goto a
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if nf != 97 {
		goto a
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ng != 109 {
		goto a
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if nh != 101 {
		goto a
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ni != 115 {
		goto a
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if nj != 112 {
		goto a
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if nk != 97 {
		goto a
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if nl != 99 {
		goto a
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if nm != 101 {
		goto a
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if nn != 115 {
		goto a
	}
	a5 = 5
	goto j
es:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if m2 != 105 {
		goto a
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if m3 != 109 {
		goto a
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if m4 != 112 {
		goto a
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if m5 != 111 {
		goto a
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if m6 != 114 {
		goto a
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if m7 != 116 {
		goto a
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if m8 != 101 {
		goto a
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if m9 != 100 {
		goto a
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if na != 70 {
		goto a
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if nb != 114 {
		goto a
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if nc != 111 {
		goto a
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if nd != 109 {
		goto a
	}
	a5 = 4
	goto j
eq:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if mT != 113 {
		goto a
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if mU != 117 {
		goto a
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if mV != 97 {
		goto a
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if mW != 108 {
		goto a
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if mX != 105 {
		goto a
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if mY != 102 {
		goto a
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if mZ != 105 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if m0 != 101 {
		goto a
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if m1 != 114 {
		goto a
	}
	a5 = 2
	goto j
eo:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch mP + -101 {
	case 0:
		goto eU
	default:
		goto a
	case 9:
		goto eT
	}
en:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if mN != 105 {
		goto a
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if mO != 100 {
		goto a
	}
	a5 = 0
	goto j
eU:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if mQ != 120 {
		goto a
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if mR != 112 {
		goto a
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if mS != 114 {
		goto a
	}
	a5 = 3
	goto j
ek:
	fU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if fV == 0 {
		goto eV
	}
	fW = fV
	dC = fU
eW:
	Fn1061(m, dC)
	a = m.M
	fX = fW + -1
	if fX != 0 {
		fW = fX
		dC = dC + 16
		goto eW
	}
eV:
	nB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if nB == 0 {
		goto z
	}
	bZ = fU
	goto P
ej:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn1061(m, fT)
	a = m.M
	bZ = fT
	goto P
ei:
	nz = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if nz == 0 {
		goto z
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bZ = nA
	goto P
eh:
	nx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if nx == 0 {
		goto z
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bZ = ny
	goto P
ef:
	fO = dB ^ -2147483648
	goto eg
c4:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	switch nE {
	default:
		goto dT
	case 1:
		goto dS
	case 2:
		goto dR
	case 3:
		goto dQ
	case 4:
		goto dP
	case 5:
		goto dO
	case 6:
		goto dN
	case 7:
		goto d6
	}
ec:
	f8 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if f9 == 0 {
		goto eX
	}
	ga = f9
	dE = f8
eY:
	Fn1061(m, dE)
	a = m.M
	gb = ga + -1
	if gb != 0 {
		ga = gb
		dE = dE + 16
		goto eY
	}
eX:
	nK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if nK == 0 {
		goto y
	}
	b0 = f8
	goto N
eb:
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Fn1061(m, f7)
	a = m.M
	b0 = f7
	goto N
ea:
	nI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if nI == 0 {
		goto y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b0 = nJ
	goto N
d9:
	nG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if nG == 0 {
		goto y
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b0 = nH
	goto N
d7:
	f2 = dD ^ -2147483648
	goto d8
g:
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	Fn1061(m, ad)
	a = m.M
	goto d4
Q:
	aX = 0
	goto g
d3:
	en = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if -1 < en {
		goto eZ
	}
	nU = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(nU)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = en
	nV = Fn1573(m, w+8, w+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = nV
	aX = 1
	goto g
d2:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if -1 < dF {
		goto e0
	}
	nS = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(nS)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = base.I64_extend_i32_s(dF)
	nT = Fn1573(m, w+8, w+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = nT
	aX = 1
	goto g
d1:
	em = int64(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	if -1 < em {
		goto e1
	}
	nQ = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(nQ)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = em
	nR = Fn1573(m, w+8, w+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = nR
	aX = 1
	goto g
d0:
	el = int64(*(*int8)(unsafe.Add(a, uint32(ad)+4)))
	if -1 < el {
		goto e2
	}
	nO = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(nO)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = el
	nP = Fn1573(m, w+8, w+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = nP
	aX = 1
	goto g
dZ:
	rM = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = rM
	aX = b1
	goto g
dY:
	rL = int64(*(*uint32)(unsafe.Add(a, uint32(ad)+4)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = rL
	aX = b1
	goto g
dX:
	rK = int64(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = rK
	aX = b1
	goto g
dW:
	rJ = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = rJ
	aX = b1
	goto g
dU:
	gf = ge ^ -2147483648
	goto dV
e2:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = el
	goto Q
e1:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = em
	goto Q
e0:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = base.I64_extend_i32_u(dF)
	goto Q
eZ:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = en
	goto Q
d5:
	rN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	aS = aP
	aT = 1
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = j
	aA = k
	aB = l
	aC = Y
	aD = Z
	aE = n
	aV = rN
	aF = at
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	z = f + 32
	A = 1
	B = g
	C = h
	D = i
	E = j
	F = k
	J = r
	K = s
	G = o
	H = p
	I = q
	goto c
dJ:
	oL = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f + 32
	g2 = oL
	goto aJ
du:
	oK = m.G0
	g1 = 16
	bB = oK - g1
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bB))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = base.I64_extend_i32_u(g1)<<32 | base.I64_extend_i32_u(bB)
	Fn92(m, 1050220, bB+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if b2 == -2147483631 {
		goto p
	}
	ag = b + 224
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dL < 0 {
		goto e3
	}
	gR = 21
e4:
	switch gR {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto e5
	case 14:
		goto e6
	case 17, 19:
		goto e7
	case 20:
		goto e8
	default:
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if gT == 0 {
		goto e9
	}
	gU = gT
	cN = gS
fa:
	Fn1061(m, cN)
	a = m.M
	Fn1061(m, cN+16)
	a = m.M
	gV = gU + -1
	if gV != 0 {
		gU = gV
		cN = cN + 32
		goto fa
	}
e9:
	if dL == 0 {
		goto p
	}
	b5 = gS
R:
	Fn1867(m, b5)
	a = m.M
p:
	if eu != 2 {
		aS = eu
		aT = al
		aw = g
		aU = aQ
		ax = h
		ay = i
		az = j
		aA = k
		aB = l
		aC = gQ
		aD = Z
		aE = n
		aV = aR
		aF = dK
		aG = r
		aH = s
		aI = o
		aJ = p
		aK = q
		aL = au
		aM = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f + 32
	g2 = dK
	goto aJ
dx:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	rT = *(*int64)(unsafe.Add(a, uint32(dH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rU
	R = b + 304
	af = b + 184
	b4 = 0
	os = m.G0
	y = os - 32
	m.G0 = y
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if gM < b4 {
		goto fb
	}
	gN = 21
fc:
	switch gN + -1 {
	case 0:
		goto fd
	case 1:
		goto fe
	case 2:
		goto ff
	case 3:
		goto fg
	case 4:
		goto fh
	case 5:
		goto fi
	case 6:
		goto fj
	case 7:
		goto fk
	default:
	}
	ot = Fn1179(m, af, y+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ot
fl:
	m.G0 = y + 32
	oC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dJ = oC & 1
	if dJ != 0 {
		goto fm
	}
	gO = 8
fn:
	oD = *(*int32)(unsafe.Add(a, uint32(b+304+gO)))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn1868(m, dH)
	a = m.M
	if dJ != 0 {
		goto fo
	}
	kg = 1
fp:
	if dJ != 0 {
		goto fq
	}
	gP = oE
fr:
	eu = kg
	gQ = gP
	dK = oD
	goto aI
dv:
	gJ = b2 ^ -2147483648
	goto dw
h:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	Fn1061(m, ae)
	a = m.M
	goto dI
S:
	aY = 0
	goto h
dH:
	eq = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if -1 < eq {
		goto fs
	}
	on = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(on)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = eq
	oo = Fn1573(m, x+8, x+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = oo
	aY = 1
	goto h
dG:
	dG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if -1 < dG {
		goto ft
	}
	ol = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(ol)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_s(dG)
	om = Fn1573(m, x+8, x+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = om
	aY = 1
	goto h
dF:
	ep = int64(*(*int16)(unsafe.Add(a, uint32(ae)+4)))
	if -1 < ep {
		goto fu
	}
	oj = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(oj)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ep
	ok = Fn1573(m, x+8, x+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ok
	aY = 1
	goto h
dE:
	eo = int64(*(*int8)(unsafe.Add(a, uint32(ae)+4)))
	if -1 < eo {
		goto fv
	}
	oh = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(oh)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = eo
	oi = Fn1573(m, x+8, x+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = oi
	aY = 1
	goto h
dD:
	rS = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rS
	aY = b3
	goto h
dC:
	rR = int64(*(*uint32)(unsafe.Add(a, uint32(ae)+4)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rR
	aY = b3
	goto h
dB:
	rQ = int64(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rQ
	aY = b3
	goto h
dA:
	rP = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = rP
	aY = b3
	goto h
dy:
	gL = gK ^ -2147483648
	goto dz
fv:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = eo
	goto S
fu:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = ep
	goto S
ft:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(dG)
	goto S
fs:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = eq
	goto S
i:
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ
	Fn1061(m, af)
	a = m.M
	goto fl
T:
	aZ = 0
	goto i
fk:
	et = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if -1 < et {
		goto fw
	}
	oA = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(oA)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = et
	oB = Fn1573(m, y+8, y+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = oB
	aZ = 1
	goto i
fj:
	dI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if -1 < dI {
		goto fx
	}
	oy = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(oy)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_s(dI)
	oz = Fn1573(m, y+8, y+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = oz
	aZ = 1
	goto i
fi:
	es = int64(*(*int16)(unsafe.Add(a, uint32(af)+4)))
	if -1 < es {
		goto fy
	}
	ow = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(ow)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = es
	ox = Fn1573(m, y+8, y+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ox
	aZ = 1
	goto i
fh:
	er = int64(*(*int8)(unsafe.Add(a, uint32(af)+4)))
	if -1 < er {
		goto fz
	}
	ou = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(ou)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = er
	ov = Fn1573(m, y+8, y+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ov
	aZ = 1
	goto i
fg:
	rY = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rY
	aZ = b4
	goto i
ff:
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(af)+4)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rX
	aZ = b4
	goto i
fe:
	rW = int64(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rW
	aZ = b4
	goto i
fd:
	rV = int64(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = rV
	aZ = b4
	goto i
fb:
	gN = gM ^ -2147483648
	goto fc
fz:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = er
	goto T
fy:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = es
	goto T
fx:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(dI)
	goto T
fw:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = et
	goto T
fm:
	gO = 4
	goto fn
fo:
	kg = 2
	goto fp
fq:
	gP = Y
	goto fr
e8:
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if gY == 0 {
		goto fA
	}
	gZ = gY
	dM = gX
fB:
	Fn1061(m, dM)
	a = m.M
	g0 = gZ + -1
	if g0 != 0 {
		gZ = g0
		dM = dM + 16
		goto fB
	}
fA:
	oJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if oJ == 0 {
		goto p
	}
	b5 = gX
	goto R
e7:
	gW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn1061(m, gW)
	a = m.M
	b5 = gW
	goto R
e6:
	oH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if oH == 0 {
		goto p
	}
	oI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b5 = oI
	goto R
e5:
	oF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if oF == 0 {
		goto p
	}
	oG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b5 = oG
	goto R
e3:
	gR = dL ^ -2147483648
	goto e4
dn:
	oS = m.G0
	hf = 16
	bC = oS - hf
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bC))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = base.I64_extend_i32_u(hf)<<32 | base.I64_extend_i32_u(bC)
	Fn92(m, 1050220, bC+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if b6 == -2147483631 {
		goto aH
	}
	ah = b + 184
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dO < 0 {
		goto fC
	}
	g5 = 21
fD:
	switch g5 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto A
	case 12:
		goto fE
	case 14:
		goto fF
	case 17, 19:
		goto fG
	case 20:
		goto fH
	default:
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if g7 == 0 {
		goto fI
	}
	g8 = g7
	cO = g6
fJ:
	Fn1061(m, cO)
	a = m.M
	Fn1061(m, cO+16)
	a = m.M
	g9 = g8 + -1
	if g9 != 0 {
		g8 = g9
		cO = cO + 32
		goto fJ
	}
fI:
	if dO == 0 {
		goto A
	}
	b7 = g6
U:
	Fn1867(m, b7)
	a = m.M
A:
	goto aH
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = -1
	goto aK
dr:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	r0 = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r1
	Fn1186(m, b+224, b+304)
	a = m.M
	Fn1868(m, dN)
	a = m.M
	goto aK
do:
	g4 = b6 ^ -2147483648
	goto dp
fH:
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if hc == 0 {
		goto fK
	}
	hd = hc
	dP = hb
fL:
	Fn1061(m, dP)
	a = m.M
	he = hd + -1
	if he != 0 {
		hd = he
		dP = dP + 16
		goto fL
	}
fK:
	oR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if oR == 0 {
		goto A
	}
	b7 = hb
	goto U
fG:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn1061(m, ha)
	a = m.M
	b7 = ha
	goto U
fF:
	oP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if oP == 0 {
		goto A
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b7 = oQ
	goto U
fE:
	oN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if oN == 0 {
		goto A
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b7 = oO
	goto U
fC:
	g5 = dO ^ -2147483648
	goto fD
ds:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aS = aP
	aT = al
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = hg
	aA = k
	aB = l
	aC = Y
	aD = Z
	aE = n
	aV = aR
	aF = at
	aG = oU
	aH = oV
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
dg:
	o6 = m.G0
	hx = 16
	bD = o6 - hx
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bD))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = base.I64_extend_i32_u(hx)<<32 | base.I64_extend_i32_u(bD)
	Fn92(m, 1050220, bD+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if b8 == -2147483631 {
		goto aG
	}
	ai = b + 344
	dR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dR < 0 {
		goto fM
	}
	hl = 21
fN:
	switch hl {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto B
	case 12:
		goto fO
	case 14:
		goto fP
	case 17, 19:
		goto fQ
	case 20:
		goto fR
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if hn == 0 {
		goto fS
	}
	ho = hn
	cP = hm
fT:
	Fn1061(m, cP)
	a = m.M
	Fn1061(m, cP+16)
	a = m.M
	hp = ho + -1
	if hp != 0 {
		ho = hp
		cP = cP + 32
		goto fT
	}
fS:
	if dR == 0 {
		goto B
	}
	b9 = hm
V:
	Fn1867(m, b9)
	a = m.M
B:
	goto aG
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	goto aL
dk:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	r3 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r4
	Fn1191(m, b+304, b+184)
	a = m.M
	Fn1868(m, dQ)
	a = m.M
	goto aL
dh:
	hk = b8 ^ -2147483648
	goto di
fR:
	hr = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if hs == 0 {
		goto fU
	}
	ht = hs
	dS = hr
fV:
	Fn1061(m, dS)
	a = m.M
	hu = ht + -1
	if hu != 0 {
		ht = hu
		dS = dS + 16
		goto fV
	}
fU:
	o1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if o1 == 0 {
		goto B
	}
	b9 = hr
	goto V
fQ:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fn1061(m, hq)
	a = m.M
	b9 = hq
	goto V
fP:
	oZ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if oZ == 0 {
		goto B
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b9 = o0
	goto V
fO:
	oX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if oX == 0 {
		goto B
	}
	oY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b9 = oY
	goto V
fM:
	hl = dR ^ -2147483648
	goto fN
dl:
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aS = aP
	aT = al
	aw = o3
	aU = r5
	ax = h
	ay = dT
	az = j
	aA = dT
	aB = l
	aC = Y
	aD = Z
	aE = n
	aV = aR
	aF = at
	aG = r
	aH = s
	aI = o4
	aJ = o5
	aK = q
	aL = au
	aM = av
	goto f
dd:
	pd = m.G0
	hD = 16
	bE = pd - hD
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bE))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = base.I64_extend_i32_u(hD)<<32 | base.I64_extend_i32_u(bE)
	Fn92(m, 1050220, bE+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cG)+2)) = uint8(pa)
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(pb)
	r7 = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(cH)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(cH)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(cH)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = sa
	pc = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aS = aP
	aT = al
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = j
	aA = k
	aB = hA
	aC = Y
	aD = Z
	aE = pc
	aV = aR
	aF = at
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
da:
	pi = m.G0
	hI = 16
	bF = pi - hI
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bF))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = base.I64_extend_i32_u(hI)<<32 | base.I64_extend_i32_u(bF)
	Fn92(m, 1050220, bF+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	aS = aP
	aT = al
	aw = g
	aU = aQ
	ax = h
	ay = i
	az = j
	aA = k
	aB = l
	aC = Y
	aD = ph
	aE = n
	aV = aR
	aF = at
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = q
	aL = au
	aM = av
	goto f
c7:
	pp = m.G0
	hO = 16
	bG = pp - hO
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(bG))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = base.I64_extend_i32_u(hO)<<32 | base.I64_extend_i32_u(bG)
	Fn92(m, 1050220, bG+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+185)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	po = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aS = aP
	aT = al
	aw = g
	aU = aQ
	ax = hL
	ay = i
	az = j
	aA = k
	aB = l
	aC = Y
	aD = Z
	aE = n
	aV = aR
	aF = at
	aG = r
	aH = s
	aI = o
	aJ = p
	aK = pl | pm<<16
	aL = pn
	aM = po
	goto f
bV:
	h1 = 255
	if cQ&h1 == h1 {
		goto fW
	}
	if a8 != -2 {
		h2 = a8
		goto fX
	}
	h2 = -1
fX:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = hW
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = kk
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dW
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kj
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(hT)<<32 | base.I64_extend_i32_u(hU)
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(pw)
	px = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(px)
	sd = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(a1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(a1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = sg
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = hX | a0&255
	if a7 == -2 {
		goto fY
	}
	h3 = a7
fZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h3
	if ev == 2 {
		goto f0
	}
	kl = ev
f1:
	*(*int64)(unsafe.Add(a, uint32(l0))) = kl
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = base.I64_extend_i32_u(bm)<<32 | base.I64_extend_i32_u(bn)
	bM = a6
	goto G
bU:
	pu = m.G0
	h0 = 16
	bs = pu - h0
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1101556
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bs)
	pv = Fn1273(m, 1060390, bs+8)
	a = m.M
	m.G0 = bs + h0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = pv
	z = a6
	A = 1
	B = bl
	C = 0
	D = bH
	E = a7
	F = a8
	J = bm
	K = bn
	G = bo
	H = bp
	I = bq
	goto c
fW:
	py = m.G0
	h4 = 16
	bt = py - h4
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1101853
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bt)
	pz = Fn1273(m, 1060390, bt+8)
	a = m.M
	m.G0 = bt + h4
	h5 = pz
	goto bW
fY:
	h3 = -1
	goto fZ
f0:
	kl = 0
	goto f1
bo:
	base.MemoryCopy(m, b+64, l0, int32(120))
	bw = b + 264
	d7 = 0
	p5 = m.G0
	c7 = p5 - 16
	m.G0 = c7
	i3 = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if i3 == d7 {
		da = d7
		goto aM
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	i4 = int32(uint32(c8-ck) >> 5)
	p7 = base.B2i32(c8 == ck)
	if c8 == ck {
		goto f2
	}
	i5 = i4
	c9 = ck
f3:
	Fn1061(m, c9)
	a = m.M
	Fn1061(m, c9+16)
	a = m.M
	i6 = i5 + -1
	if i6 != 0 {
		i5 = i6
		c9 = c9 + 32
		goto f3
	}
f2:
	if p6 == 0 {
		goto f4
	}
	Fn1867(m, i3)
	a = m.M
f4:
	if c8 == ck {
		da = d7
		goto aM
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+32))
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = i7
	p8 = Fn1184(m, i7+i4, c7+12, 1106512)
	a = m.M
	da = p8
aM:
	p9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if p9 == -1 {
		goto f5
	}
	Fn1061(m, bw)
	a = m.M
f5:
	m.G0 = c7 + 16
	if da == 0 {
		goto f6
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da
	a9 = b + 64
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+100)))
	i8 = 3
	if qa&i8 != i8 {
		goto aN
	}
	d8 = b + 164
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = 16843009
	qb = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(d8))) = 72340172838076673
	cl = qb ^ 3
	i9 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = i9 + -1
	if i9 != 0 {
		goto aN
	}
	qc = *(*int32)(unsafe.Add(a, uint32(cl)))
	if qc == 0 {
		goto f7
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	Fn1867(m, qd)
	a = m.M
f7:
	Fn1867(m, cl)
	a = m.M
aN:
	Fn1077(m, b+104)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if qe != 1 {
		goto aO
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	jb = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if jb == 0 {
		goto f8
	}
	db = ja + 24
	jc = jb
f9:
	dc = db + -16
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	jd = 3
	if qf&jd != jd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = 16843009
	qg = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = 72340172838076673
	cm = qg ^ 3
	je = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = je + -1
	if je != 0 {
		goto aP
	}
	qh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if qh == 0 {
		goto ga
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	Fn1867(m, qi)
	a = m.M
ga:
	Fn1867(m, cm)
	a = m.M
aP:
	Fn1077(m, db)
	a = m.M
	jf = jc + -1
	if jf != 0 {
		db = db + 64
		jc = jf
		goto f9
	}
f8:
	qj = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if qj == 0 {
		goto aO
	}
	Fn1867(m, ja)
	a = m.M
aO:
	jg = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	if jg == -1 {
		goto aQ
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	ji = *(*int32)(unsafe.Add(a, uint32(a9)+96))
	if ji == 0 {
		goto gb
	}
	bN = jh
	jj = ji
gc:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	jk = 3
	if qk&jk != jk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 16843009
	ql = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bN))) = 72340172838076673
	cn = ql ^ 3
	jl = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = jl + -1
	if jl != 0 {
		goto aR
	}
	qm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if qm == 0 {
		goto gd
	}
	qn = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	Fn1867(m, qn)
	a = m.M
gd:
	Fn1867(m, cn)
	a = m.M
aR:
	jm = jj + -1
	if jm != 0 {
		bN = bN + 12
		jj = jm
		goto gc
	}
gb:
	if jg == 0 {
		goto aQ
	}
	Fn1867(m, jh)
	a = m.M
aQ:
	goto d
bw:
	iE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if iF == 0 {
		goto ge
	}
	iG = iF
	d2 = iE
gf:
	Fn1061(m, d2)
	a = m.M
	iH = iG + -1
	if iH != 0 {
		iG = iH
		d2 = d2 + 16
		goto gf
	}
ge:
	pT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if pT == 0 {
		goto s
	}
	ch = iE
	goto H
bv:
	iD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn1061(m, iD)
	a = m.M
	ch = iD
	goto H
bu:
	pR = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if pR == 0 {
		goto s
	}
	pS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ch = pS
	goto H
bt:
	pP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if pP == 0 {
		goto s
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ch = pQ
	goto H
br:
	iy = d1 ^ -2147483648
	goto bs
bE:
	iO = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if iP == 0 {
		goto gg
	}
	iQ = iP
	d4 = iO
gh:
	Fn1061(m, d4)
	a = m.M
	iR = iQ + -1
	if iR != 0 {
		iQ = iR
		d4 = d4 + 16
		goto gh
	}
gg:
	pY = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if pY == 0 {
		goto t
	}
	ci = iO
	goto I
bD:
	iN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Fn1061(m, iN)
	a = m.M
	ci = iN
	goto I
bC:
	pW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if pW == 0 {
		goto t
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ci = pX
	goto I
bB:
	pU = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if pU == 0 {
		goto t
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ci = pV
	goto I
bz:
	iI = d3 ^ -2147483648
	goto bA
bM:
	iZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if i0 == 0 {
		goto gi
	}
	i1 = i0
	d6 = iZ
gj:
	Fn1061(m, d6)
	a = m.M
	i2 = i1 + -1
	if i2 != 0 {
		i1 = i2
		d6 = d6 + 16
		goto gj
	}
gi:
	p4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if p4 == 0 {
		goto u
	}
	cj = iZ
	goto J
bL:
	iY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Fn1061(m, iY)
	a = m.M
	cj = iY
	goto J
bK:
	p2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if p2 == 0 {
		goto u
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cj = p3
	goto J
bJ:
	p0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if p0 == 0 {
		goto u
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cj = p1
	goto J
bH:
	iT = d5 ^ -2147483648
	goto bI
f6:
	base.MemoryCopy(m, l0, b+64, int32(120))
	goto d
bl:
	jv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if jw == 0 {
		goto gk
	}
	jx = jw
	eb = jv
gl:
	Fn1061(m, eb)
	a = m.M
	jy = jx + -1
	if jy != 0 {
		jx = jy
		eb = eb + 16
		goto gl
	}
gk:
	qu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if qu == 0 {
		goto r
	}
	co = jv
	goto D
bk:
	ju = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn1061(m, ju)
	a = m.M
	co = ju
	goto D
bj:
	qs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if qs == 0 {
		goto r
	}
	qt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	co = qt
	goto D
bi:
	qq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if qq == 0 {
		goto r
	}
	qr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	co = qr
	goto D
bg:
	jp = ea ^ -2147483648
	goto bh
ab:
	base.MemoryCopy(m, l0, b+64, int32(120))
	goto d
a4:
	jJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if jK == 0 {
		goto gm
	}
	jL = jK
	ed = jJ
gn:
	Fn1061(m, ed)
	a = m.M
	jM = jL + -1
	if jM != 0 {
		jL = jM
		ed = ed + 16
		goto gn
	}
gm:
	qC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if qC == 0 {
		goto q
	}
	cq = jJ
	goto C
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Fn1061(m, jI)
	a = m.M
	cq = jI
	goto C
a2:
	qA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if qA == 0 {
		goto q
	}
	qB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = qB
	goto C
a1:
	qy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if qy == 0 {
		goto q
	}
	qz = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = qz
	goto C
aZ:
	jD = ec ^ -2147483648
	goto a0
}
func Fn1183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e5, b, aE, bj, e6, e7, bk, bl, e8, bm, i, e9, fa, bn, bo, fb int32
	var bp, j, fc, fd, bq, br, fe, bs, k, ff, fg, bt, bu, fh, bv, l int32
	var fi, fj, bw, bx, fk, by, n, fl, fm, bz, bA, fn, bB, o, fo, fp int32
	var bC, bD, fq, bE, p, fr, fs, bF, bG, ft, bH, q, fu, fv, bI, bJ int32
	var fw, bK, r, fx, fy, bL, bM, fz, bN, s, fA, fB, bO, bP, fC, bQ int32
	var t, fD, bR, bS, F, fE, c, aF, bT, fF, bU, bV, fG, fH, fI, ag int32
	var fJ, fK, bW, aG, fL, L, bX, fM, fN, fO, fP, fQ, bY, bZ, fR, b0 int32
	var u, fS, b1, aH, fT, N, b2, fU, fV, fW, fX, fY, b3, b4, fZ, b5 int32
	var v, f0, b6, b7, b8, f1, b9, w, f2, aI, ca, cb, f3, cc, ah, f4 int32
	var f5, cd, ce, f6, cf, x, f7, aJ, cg, f8, ch, ai, f9, ga, ci, E int32
	var gb, cj, gc, ck, gd, ge, gf, cl, G, gg, gh, T, O, gi, f, aK int32
	var aj, cm, cn, aL, co, aM, cp, cq, cr, cs, ct, gj, cu, P, ak, al int32
	var aN, cv, cw, cx, aO, cy, gk, gl, gm, aP, cz, cA, gn, gp, aQ, gq int32
	var cB, gr, am, U, cC, gs, g, cD, aR, cE, cF, cG, cH, an, cI, gt int32
	var gu, gv, gw, cJ, cK, cL, cM, aS, cN, gx, V, cO, gy, cP, D, gz int32
	var y, aT, cQ, cR, cS, cT, ao, cU, gA, gB, gC, gD, cV, cW, cX, cY int32
	var aU, cZ, gE, W, aV, ap, c0, aW, c1, c2, c3, aX, c4, c5, c6, aq int32
	var c7, c8, c9, gF, da, Q, db, dc, dd, gG, gH, gI, gJ, gK, aY, gL int32
	var ar, gM, H, aZ, de, gN, df, a0, gO, gP, gQ, gR, gS, R, gT, gU int32
	var dg, gV, gW, I, a1, gX, as, dh, gY, at, X, di, gZ, dj, au, dk int32
	var dl, g0, av, g1, z, a2, dm, dn, do, dp, aw, dq, g2, g3, g4, g5 int32
	var dr, ds, dt, du, a3, dv, g6, Y, g7, dw, S, g8, dx, J, g9, ha int32
	var dy, K, hb, a4, dz, dA, dB, ax, dC, hc, dD, dE, d, dF, a5, dG int32
	var dH, dI, dJ, ay, dK, hd, he, hf, hg, dL, dM, dN, dO, a6, dP, hh int32
	var Z, A, a7, dQ, dR, dS, dT, az, dU, hi, hj, hk, hl, dV, dW, dX int32
	var dY, a8, dZ, hm, aa, d0, hn, d1, d2, a9, e, d3, ba, d4, d5, d6 int32
	var d7, aA, d8, ho, hp, hq, hr, d9, ea, eb, ec, bb, ed, hs, ab, B int32
	var bc, ee, ef, eg, eh, aB, ei, ht, hu, hv, hw, ej, ek, el, em, bd int32
	var en, hx, ac, eo, hy, hz, C, be, ep, eq, er, es, aC, et, hA, hB int32
	var hC, hD, eu, ev, ew, ex, bf, ey, hE, ad, hF, hG, ae, ez, bg, h int32
	var eA, bh, eB, eC, eD, eE, aD, eF, hH, hI, hJ, hK, eG, eH, eI, eJ int32
	var bi, eK, hL, af, eL, hM, eM, eN, hN, hO int32
	var hP, hQ, eO, hR, hS, hT, eP, hU, hV, hW, eQ, hX, hY, hZ, eR, h0 int64
	var h1, h2, eS, h3, h4, h5, eT, h6, h7, h8, eU, h9, ia, ib, eV, ic int64
	var id, ie, eW, ig, ih, eX, ii, ij, eY, ik, il, im, eZ, in, io, ip int64
	var e0, iq, ir, e1, is, it, iu, iv, e2, iw, ix, iy, iz, iA, e3, iB int64
	var iC, iD, iE, iF, iG, e4, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var iR int64
	var iS float32
	var iT float64
	_, _ = gs, gZ
	e5 = m.G0
	b = e5 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 30
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1102132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1101901
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE < 0 {
		goto E
	}
	bj = 21
F:
	switch bj {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 13:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	case 21:
		goto aa
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(e6)
	bk = b + 72
	bl = 32
	e8 = m.G0
	bm = 48
	i = e8 - bm
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + bl
	hP = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = hQ
	eO = 32
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eO)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eO)%64) | base.I64_extend_i32_u(i+16)
	e9 = Fn1553(m, 1049437, i+bl)
	a = m.M
	m.G0 = i + bm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
a:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eN != -1 {
		goto ab
	}
	hN = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hN)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eM
b:
	m.G0 = b + 176
	return
l:
	if ae == 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ez == bg {
		goto ac
	}
	h = bg
	eA = int32(uint32(ez-bg) >> 4)
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh < 0 {
		goto ae
	}
	eB = 21
af:
	switch eB {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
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
	eC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eD == 0 {
		goto ak
	}
	eE = eD
	aD = eC
al:
	Fn1061(m, aD)
	a = m.M
	Fn1061(m, aD+16)
	a = m.M
	eF = eE + -1
	if eF != 0 {
		eE = eF
		aD = aD + 32
		goto al
	}
ak:
	if bh == 0 {
		goto c
	}
	af = eC
m:
	Fn1867(m, af)
	a = m.M
c:
	eL = eA + -1
	if eL != 0 {
		h = h + 16
		eA = eL
		goto ad
	}
ac:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hM == 0 {
		goto a
	}
	Fn1868(m, ae)
	a = m.M
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = hG
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV + ap<<5
	c0 = 32768
	if uint32(ap) < uint32(c0) {
		goto an
	}
	aW = c0
ao:
	if ap != 0 {
		goto ap
	}
	c3 = 8
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = 4
	c4 = b + 152 | aX
	c5 = b + 72 | aX
	c6 = b + 136 | aX
	aq = 255
z:
	Fn1224(m, b+136, b+72)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch c7 + 3 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c9 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	if c8 != c9 {
		goto au
	}
	gF = m.G0
	da = 16
	Q = gF - da
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(da)<<32 | base.I64_extend_i32_u(Q)
	Fn92(m, 1050220, Q+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E + ci<<4
	if ci == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E + 16
	cj = *(*int32)(unsafe.Add(a, uint32(E)))
	if cj == -1 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gc
	iy = *(*int64)(unsafe.Add(a, uint32(E)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ck
	Fn1222(m, b+116, b+48)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if gd != ck {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	ge = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ge
	ae = E
	goto l
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iw = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ix
	cg = b + 8
	f8 = m.G0
	ch = 16
	ai = f8 - ch
	m.G0 = ai
	f9 = 9
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(f9)
	ga = Fn1556(m, ai, b+32, 1105068)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ga
	Fn1061(m, b+72)
	a = m.M
	m.G0 = ai + ch
	Fn1868(m, aJ)
	a = m.M
	goto a
X:
	f5 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(f5)
	cd = b + 72
	ce = 32
	f6 = m.G0
	cf = 48
	x = f6 - cf
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + ce
	iu = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = iv
	e2 = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e2)%64) | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e2)%64) | base.I64_extend_i32_u(x+16)
	f7 = Fn1553(m, 1049437, x+ce)
	a = m.M
	m.G0 = x + cf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f7
	goto a
W:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	is = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	it = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = it
	ca = 8
	cb = b + ca
	f3 = m.G0
	cc = 16
	ah = f3 - cc
	m.G0 = ah
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ca)
	f4 = Fn1556(m, ah, b+32, 1105068)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = f4
	Fn1061(m, b+72)
	a = m.M
	m.G0 = ah + cc
	Fn1868(m, aI)
	a = m.M
	goto a
V:
	b6 = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(b6)
	b7 = b + 72
	b8 = 32
	f1 = m.G0
	b9 = 48
	w = f1 - b9
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + b8
	iq = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ir
	e1 = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e1)%64) | base.I64_extend_i32_u(w+b6)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e1)%64) | base.I64_extend_i32_u(w+16)
	f2 = Fn1553(m, 1049437, w+b8)
	a = m.M
	m.G0 = w + b9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	goto a
U:
	in = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	fY = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = in
	b3 = b + 72
	b4 = 32
	fZ = m.G0
	b5 = 48
	v = fZ - b5
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + b4
	io = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ip
	e0 = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(e0)%64) | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(e0)%64) | base.I64_extend_i32_u(v+16)
	f0 = Fn1553(m, 1049437, v+b4)
	a = m.M
	m.G0 = v + b5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	goto a
T:
	b1 = b + 8
	aH = l1 + 4
	fT = m.G0
	N = fT - 16
	m.G0 = N
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fU
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b2
	fV = 6
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(fV)
	fW = Fn1556(m, N, b+32, 1105068)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if fX == 0 {
		goto aw
	}
	Fn1867(m, b2)
	a = m.M
aw:
	m.G0 = N + 16
	goto a
S:
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	fQ = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fQ)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ik
	bY = b + 72
	bZ = 32
	fR = m.G0
	b0 = 48
	u = fR - b0
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + bZ
	il = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = il
	im = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = im
	eZ = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eZ)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eZ)%64) | base.I64_extend_i32_u(u+16)
	fS = Fn1553(m, 1049437, u+bZ)
	a = m.M
	m.G0 = u + b0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	goto a
R:
	bW = b + 8
	aG = l1 + 4
	fL = m.G0
	L = fL - 16
	m.G0 = L
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fM
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bX
	fN = 5
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(fN)
	fO = Fn1556(m, L, b+32, 1105068)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if fP == 0 {
		goto ax
	}
	Fn1867(m, bX)
	a = m.M
ax:
	m.G0 = L + 16
	goto a
Q:
	bR = b + 8
	bS = 32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = m.G0
	c = fE - bS
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if uint32(F) < 128 {
		goto ay
	}
	aF = F&63 | -128
	bT = int32(uint32(F) >> 6)
	if 2048 <= uint32(F) {
		goto az
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aF)
	fF = bT | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fF)
	ag = 2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	fJ = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	fK = Fn1556(m, c+16, b+bS, 1105068)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fK
	m.G0 = c + 32
	goto a
P:
	iT = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	fB = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fB)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = iT
	bO = b + 72
	bP = 32
	fC = m.G0
	bQ = 48
	t = fC - bQ
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + bP
	ii = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ij
	eY = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eY)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eY)%64) | base.I64_extend_i32_u(t+16)
	fD = Fn1553(m, 1049437, t+bP)
	a = m.M
	m.G0 = t + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	goto a
O:
	iS = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	fy = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fy)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_promote_f32(iS)
	bL = b + 72
	bM = 32
	fz = m.G0
	bN = 48
	s = fz - bN
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + bM
	ig = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ih
	eX = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eX)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eX)%64) | base.I64_extend_i32_u(s+16)
	fA = Fn1553(m, 1049437, s+bM)
	a = m.M
	m.G0 = s + bN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fA
	goto a
N:
	ic = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fv = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ic
	bI = b + 72
	bJ = 32
	fw = m.G0
	bK = 48
	r = fw - bK
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + bJ
	id = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ie
	eW = 32
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eW)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eW)%64) | base.I64_extend_i32_u(r+16)
	fx = Fn1553(m, 1049437, r+bJ)
	a = m.M
	m.G0 = r + bK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fx
	goto a
M:
	h9 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	fs = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fs)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h9
	bF = b + 72
	bG = 32
	ft = m.G0
	bH = 48
	q = ft - bH
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + bG
	ia = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ib
	eV = 32
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eV)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eV)%64) | base.I64_extend_i32_u(q+16)
	fu = Fn1553(m, 1049437, q+bG)
	a = m.M
	m.G0 = q + bH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	goto a
L:
	h6 = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fp = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fp)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h6
	bC = b + 72
	bD = 32
	fq = m.G0
	bE = 48
	p = fq - bE
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + bD
	h7 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = h8
	eU = 32
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eU)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eU)%64) | base.I64_extend_i32_u(p+16)
	fr = Fn1553(m, 1049437, p+bD)
	a = m.M
	m.G0 = p + bE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	goto a
K:
	h3 = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	fm = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fm)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h3
	bz = b + 72
	bA = 32
	fn = m.G0
	bB = 48
	o = fn - bB
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + bA
	h4 = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = h5
	eT = 32
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eT)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eT)%64) | base.I64_extend_i32_u(o+16)
	fo = Fn1553(m, 1049437, o+bA)
	a = m.M
	m.G0 = o + bB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fo
	goto a
J:
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fj)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h0
	bw = b + 72
	bx = 32
	fk = m.G0
	by = 48
	n = fk - by
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + bx
	h1 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = h2
	eS = 32
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eS)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eS)%64) | base.I64_extend_i32_u(n+16)
	fl = Fn1553(m, 1049437, n+bx)
	a = m.M
	m.G0 = n + by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	goto a
I:
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fg)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hX
	bt = b + 72
	bu = 32
	fh = m.G0
	bv = 48
	l = fh - bv
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + bu
	hY = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = hZ
	eR = 32
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eR)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eR)%64) | base.I64_extend_i32_u(l+16)
	fi = Fn1553(m, 1049437, l+bu)
	a = m.M
	m.G0 = l + bv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fi
	goto a
H:
	hU = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hU
	bq = b + 72
	br = 32
	fe = m.G0
	bs = 48
	k = fe - bs
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + br
	hV = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hW
	eQ = 32
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eQ)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eQ)%64) | base.I64_extend_i32_u(k+16)
	ff = Fn1553(m, 1049437, k+br)
	a = m.M
	m.G0 = k + bs
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	goto a
G:
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hR
	bn = b + 72
	bo = 32
	fb = m.G0
	bp = 48
	j = fb - bp
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1105068
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + bo
	hS = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = hT
	eP = 32
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(eP)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(eP)%64) | base.I64_extend_i32_u(j+16)
	fc = Fn1553(m, 1049437, j+bo)
	a = m.M
	m.G0 = j + bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fc
	goto a
E:
	bj = aE ^ -2147483648
	goto F
ay:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(F)
	ag = 1
	goto x
az:
	bU = int32(uint32(F) >> 12)
	bV = bT&63 | -128
	if !(65535 < uint32(F)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aF)
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(bV)
		fG = bU | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fG)
		ag = 3
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bV)
	fH = bU&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(fH)
	fI = int32(uint32(F)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(fI)
	ag = 4
	goto x
av:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	T = b + 136
	O = b + 152
	gi = m.G0
	f = gi - 16
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cm = int32(uint32(aK-aj) >> 4)
	cn = 65536
	if uint32(cm) < uint32(cn) {
		goto aA
	}
	aL = cn
aB:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if co != 0 {
		goto aC
	}
	aM = 0
aD:
	if aM != 0 {
		goto aE
	}
	cr = 0
	cs = 8
aF:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cr
	if co == ct {
		goto n
	}
	if aj == aK {
		goto n
	}
	gj = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cu = 0
	P = cu
	ak = cu
aG:
	al = aj + ak
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al + 16
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if aN == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = gj + 1 + P
	cv = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if aN != -2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P == 0 {
		goto aI
	}
	cx = P
	aO = cw
aJ:
	Fn1061(m, aO)
	a = m.M
	cy = cx + -1
	if cy != 0 {
		cx = cy
		aO = aO + 16
		goto aJ
	}
aI:
	gk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if gk == 0 {
		goto B
	}
	Fn1867(m, cw)
	a = m.M
B:
	m.G0 = f + 16
	gp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gp == -1 {
		goto am
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+63)) = e3
	iB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = iD
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gh)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e3
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gq == -1 {
		ae = aQ
		goto l
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iG
	if aQ == 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	am = *(*int32)(unsafe.Add(a, uint32(b)+164))
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cC = int32(uint32(am-U) >> 4)
	gs = base.B2i32(am == U)
	if am == U {
		goto aK
	}
	g = U
	cD = cC
aL:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR < 0 {
		goto aM
	}
	cE = 21
aN:
	switch cE {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto d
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
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cG == 0 {
		goto aS
	}
	cH = cG
	an = cF
aT:
	Fn1061(m, an)
	a = m.M
	Fn1061(m, an+16)
	a = m.M
	cI = cH + -1
	if cI != 0 {
		cH = cI
		an = an + 32
		goto aT
	}
aS:
	if aR == 0 {
		goto d
	}
	V = cF
o:
	Fn1867(m, V)
	a = m.M
d:
	cO = cD + -1
	if cO != 0 {
		g = g + 16
		cD = cO
		goto aL
	}
aK:
	if gr != 0 {
		Fn1868(m, aQ)
		a = m.M
	}
	if am == U {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	gy = m.G0
	cP = 32
	D = gy - cP
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cC + cB
	e4 = 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(e4)%64) | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(e4)%64) | base.I64_extend_i32_u(D+4)
	gz = Fn1273(m, 1049375, D+16)
	a = m.M
	m.G0 = D + cP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gz
	y = b + 80
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT < 0 {
		goto aU
	}
	cQ = 21
aV:
	switch cQ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto e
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
	cR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cS == 0 {
		goto a0
	}
	cT = cS
	ao = cR
a1:
	Fn1061(m, ao)
	a = m.M
	Fn1061(m, ao+16)
	a = m.M
	cU = cT + -1
	if cU != 0 {
		cT = cU
		ao = ao + 32
		goto a1
	}
a0:
	if aT == 0 {
		goto e
	}
	W = cR
p:
	Fn1867(m, W)
	a = m.M
e:
	goto a
A:
	gf = m.G0
	cl = 16
	G = gf - cl
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(G))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(G)
	gg = Fn1273(m, 1060390, G+8)
	a = m.M
	m.G0 = G + cl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	ae = E
	goto l
a2:
	Fn27(m, 8, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cp = aM << 4
	cq = Fn1864(m, cp)
	a = m.M
	if cq == 0 {
		goto a2
	}
	cr = aL
	cs = cq
	goto aF
aA:
	aL = cm
	goto aB
aC:
	aM = aL
	goto aD
n:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = gn
	iA = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(T))) = -2147483628
	goto B
aH:
	iz = *(*int64)(unsafe.Add(a, uint32(al+8)))
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if P != gl {
		goto a3
	}
	Fn632(m, f+4)
	a = m.M
a3:
	gm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = gm + ak
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN
	*(*int64)(unsafe.Add(a, uint32(aP+8))) = iz
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = cv
	cz = P + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cz
	cA = ak + 16
	if aj+cA != aK {
		P = cz
		ak = cA
		goto aG
	}
	goto n
aR:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cL == 0 {
		goto a4
	}
	cM = cL
	aS = cK
a5:
	Fn1061(m, aS)
	a = m.M
	cN = cM + -1
	if cN != 0 {
		cM = cN
		aS = aS + 16
		goto a5
	}
a4:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gx == 0 {
		goto d
	}
	V = cK
	goto o
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1061(m, cJ)
	a = m.M
	V = cJ
	goto o
aP:
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gv == 0 {
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = gw
	goto o
aO:
	gt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gt == 0 {
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = gu
	goto o
aM:
	cE = aR ^ -2147483648
	goto aN
aZ:
	cW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cX == 0 {
		goto a6
	}
	cY = cX
	aU = cW
a7:
	Fn1061(m, aU)
	a = m.M
	cZ = cY + -1
	if cZ != 0 {
		cY = cZ
		aU = aU + 16
		goto a7
	}
a6:
	gE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gE == 0 {
		goto e
	}
	W = cW
	goto p
aY:
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn1061(m, cV)
	a = m.M
	W = cV
	goto p
aX:
	gC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gC == 0 {
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	W = gD
	goto p
aW:
	gA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gA == 0 {
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	W = gB
	goto p
aU:
	cQ = aT ^ -2147483648
	goto aV
an:
	aW = ap
	goto ao
q:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d1 == 0 {
		goto a8
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d2 == a9 {
		goto a9
	}
	e = a9
	d3 = int32(uint32(d2-a9) >> 5)
ba:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba < 0 {
		goto bb
	}
	d4 = 21
bc:
	switch d4 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto bd
	case 14:
		goto be
	case 17, 19:
		goto bf
	case 20:
		goto bg
	default:
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d6 == 0 {
		goto bh
	}
	d7 = d6
	aA = d5
bi:
	Fn1061(m, aA)
	a = m.M
	Fn1061(m, aA+16)
	a = m.M
	d8 = d7 + -1
	if d8 != 0 {
		d7 = d8
		aA = aA + 32
		goto bi
	}
bh:
	if ba == 0 {
		goto f
	}
	ab = d5
r:
	Fn1867(m, ab)
	a = m.M
f:
	B = e + 16
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if bc < 0 {
		goto bj
	}
	ee = 21
bk:
	switch ee {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto bl
	case 14:
		goto bm
	case 17, 19:
		goto bn
	case 20:
		goto bo
	default:
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eg == 0 {
		goto bp
	}
	eh = eg
	aB = ef
bq:
	Fn1061(m, aB)
	a = m.M
	Fn1061(m, aB+16)
	a = m.M
	ei = eh + -1
	if ei != 0 {
		eh = ei
		aB = aB + 32
		goto bq
	}
bp:
	if bc == 0 {
		goto g
	}
	ac = ef
s:
	Fn1867(m, ac)
	a = m.M
g:
	eo = d3 + -1
	if eo != 0 {
		e = e + 32
		d3 = eo
		goto ba
	}
a9:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hy != 0 {
		Fn1868(m, d1)
		a = m.M
	}
a8:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hz == -1 {
		goto a
	}
	C = b + 72
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be < 0 {
		goto br
	}
	ep = 21
bs:
	switch ep {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto bt
	case 14:
		goto bu
	case 17, 19:
		goto bv
	case 20:
		goto bw
	default:
	}
	eq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	er = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if er == 0 {
		goto bx
	}
	es = er
	aC = eq
by:
	Fn1061(m, aC)
	a = m.M
	Fn1061(m, aC+16)
	a = m.M
	et = es + -1
	if et != 0 {
		es = et
		aC = aC + 32
		goto by
	}
bx:
	if be == 0 {
		goto h
	}
	ad = eq
t:
	Fn1867(m, ad)
	a = m.M
h:
	goto a
y:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dE == 0 {
		goto bz
	}
	d = dD
	dF = dE
bA:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a5 < 0 {
		goto bB
	}
	dG = 21
bC:
	switch dG {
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
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI == 0 {
		goto bH
	}
	dJ = dI
	ay = dH
bI:
	Fn1061(m, ay)
	a = m.M
	Fn1061(m, ay+16)
	a = m.M
	dK = dJ + -1
	if dK != 0 {
		dJ = dK
		ay = ay + 32
		goto bI
	}
bH:
	if a5 == 0 {
		goto i
	}
	Z = dH
u:
	Fn1867(m, Z)
	a = m.M
i:
	A = d + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a7 < 0 {
		goto bJ
	}
	dQ = 21
bK:
	switch dQ {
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
	dR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dS == 0 {
		goto bP
	}
	dT = dS
	az = dR
bQ:
	Fn1061(m, az)
	a = m.M
	Fn1061(m, az+16)
	a = m.M
	dU = dT + -1
	if dU != 0 {
		dT = dU
		az = az + 32
		goto bQ
	}
bP:
	if a7 == 0 {
		goto j
	}
	aa = dR
v:
	Fn1867(m, aa)
	a = m.M
j:
	d0 = dF + -1
	if d0 != 0 {
		d = d + 32
		dF = d0
		goto bA
	}
bz:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hn == 0 {
		goto q
	}
	Fn1868(m, dD)
	a = m.M
	goto q
bR:
	ha = m.G0
	dy = 16
	K = ha - dy
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(K)
	hb = Fn1273(m, 1060390, K+8)
	a = m.M
	m.G0 = K + dy
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	a4 = b + 116
	dz = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if dA == 0 {
		goto bS
	}
	dB = dA
	ax = dz
bT:
	Fn1061(m, ax)
	a = m.M
	Fn1061(m, ax+16)
	a = m.M
	dC = dB + -1
	if dC != 0 {
		dB = dC
		ax = ax + 32
		goto bT
	}
bS:
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hc == 0 {
		goto bU
	}
	Fn1867(m, dz)
	a = m.M
bU:
	goto q
bV:
	g8 = m.G0
	dx = 16
	J = g8 - dx
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(J)
	g9 = Fn1273(m, 1060410, J+8)
	a = m.M
	m.G0 = J + dx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	goto y
bW:
	g7 = m.G0
	dw = 16
	S = g7 - dw
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(S))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_u(dw)<<32 | base.I64_extend_i32_u(S)
	Fn92(m, 1050220, S+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn34(m, 8, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c1 = aW << 5
	c2 = Fn1865(m, c1)
	a = m.M
	if c2 == 0 {
		goto bX
	}
	c3 = c2
	goto aq
as:
	dg = 255
	if aq&dg == dg {
		goto bR
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+167)) = gV
	iK = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+159)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = iM
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aq)
	iN = *(*int64)(unsafe.Add(a, uint32(b)+167))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iN
	gW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gW == -1 {
		goto q
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iQ
	I = b + 72
	a1 = 0
	gX = m.G0
	as = gX - 16
	m.G0 = as
	dh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if dh == a1 {
		av = a1
		goto C
	}
	gY = *(*int32)(unsafe.Add(a, uint32(I)+24))
	at = *(*int32)(unsafe.Add(a, uint32(I)+28))
	X = *(*int32)(unsafe.Add(a, uint32(I)+20))
	di = int32(uint32(at-X) >> 5)
	gZ = base.B2i32(at == X)
	if at == X {
		goto bY
	}
	dj = di
	au = X
bZ:
	Fn1061(m, au)
	a = m.M
	Fn1061(m, au+16)
	a = m.M
	dk = dj + -1
	if dk != 0 {
		dj = dk
		au = au + 32
		goto bZ
	}
bY:
	if gY == 0 {
		goto b0
	}
	Fn1867(m, dh)
	a = m.M
b0:
	if at == X {
		av = a1
		goto C
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+32))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dl
	g0 = Fn1184(m, dl+di, as+12, 1106512)
	a = m.M
	av = g0
C:
	g1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if g1 == -1 {
		goto b1
	}
	Fn1061(m, I)
	a = m.M
b1:
	m.G0 = as + 16
	if av == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	z = b + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 < 0 {
		goto b2
	}
	dm = 21
b3:
	switch dm {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto b4
	case 14:
		goto b5
	case 17, 19:
		goto b6
	case 20:
		goto b7
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	do = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if do == 0 {
		goto b8
	}
	dp = do
	aw = dn
b9:
	Fn1061(m, aw)
	a = m.M
	Fn1061(m, aw+16)
	a = m.M
	dq = dp + -1
	if dq != 0 {
		dp = dq
		aw = aw + 32
		goto b9
	}
b8:
	if a2 == 0 {
		goto k
	}
	Y = dn
w:
	Fn1867(m, Y)
	a = m.M
k:
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	gU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gU
	goto y
au:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY != gL {
		goto D
	}
	ar = b + 116
	gM = m.G0
	H = gM - 16
	m.G0 = H
	aZ = 4
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	gN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	df = de << 1
	if uint32(aZ) < uint32(df) {
		goto ca
	}
	a0 = aZ
cb:
	Fn433(m, H+aZ, de, gN, a0, 8, 32)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if gO != 1 {
		goto cc
	}
	gP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn27(m, gP, gQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	db = 255
	if aq&db != db {
		goto bV
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dd = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	if dc == dd {
		goto bW
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = gG
	iH = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(c4))) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dc
	Fn1222(m, b+128, b+152)
	a = m.M
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if gH != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
		gI = *(*int32)(unsafe.Add(a, uint32(b)+132))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
		goto y
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	aq = gJ
	goto z
D:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	R = gS + aY<<5
	iJ = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = iJ
	*(*int32)(unsafe.Add(a, uint32(R))) = c7
	gT = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gT
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = iI
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = gK
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY + 1
	goto z
ca:
	a0 = df
	goto cb
cc:
	gR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gR
	m.G0 = H + 16
	goto D
b7:
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dt == 0 {
		goto cd
	}
	du = dt
	a3 = ds
ce:
	Fn1061(m, a3)
	a = m.M
	dv = du + -1
	if dv != 0 {
		du = dv
		a3 = a3 + 16
		goto ce
	}
cd:
	g6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if g6 == 0 {
		goto k
	}
	Y = ds
	goto w
b6:
	dr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn1061(m, dr)
	a = m.M
	Y = dr
	goto w
b5:
	g4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if g4 == 0 {
		goto k
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Y = g5
	goto w
b4:
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if g2 == 0 {
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Y = g3
	goto w
b2:
	dm = a2 ^ -2147483648
	goto b3
bG:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dN == 0 {
		goto cf
	}
	dO = dN
	a6 = dM
cg:
	Fn1061(m, a6)
	a = m.M
	dP = dO + -1
	if dP != 0 {
		dO = dP
		a6 = a6 + 16
		goto cg
	}
cf:
	hh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hh == 0 {
		goto i
	}
	Z = dM
	goto u
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, dL)
	a = m.M
	Z = dL
	goto u
bE:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hf == 0 {
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = hg
	goto u
bD:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hd == 0 {
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = he
	goto u
bB:
	dG = a5 ^ -2147483648
	goto bC
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dX == 0 {
		goto ch
	}
	dY = dX
	a8 = dW
ci:
	Fn1061(m, a8)
	a = m.M
	dZ = dY + -1
	if dZ != 0 {
		dY = dZ
		a8 = a8 + 16
		goto ci
	}
ch:
	hm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hm == 0 {
		goto j
	}
	aa = dW
	goto v
bN:
	dV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn1061(m, dV)
	a = m.M
	aa = dV
	goto v
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hk == 0 {
		goto j
	}
	hl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aa = hl
	goto v
bL:
	hi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hi == 0 {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aa = hj
	goto v
bJ:
	dQ = a7 ^ -2147483648
	goto bK
bg:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eb == 0 {
		goto cj
	}
	ec = eb
	bb = ea
ck:
	Fn1061(m, bb)
	a = m.M
	ed = ec + -1
	if ed != 0 {
		ec = ed
		bb = bb + 16
		goto ck
	}
cj:
	hs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hs == 0 {
		goto f
	}
	ab = ea
	goto r
bf:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1061(m, d9)
	a = m.M
	ab = d9
	goto r
be:
	hq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hq == 0 {
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = hr
	goto r
bd:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ho == 0 {
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = hp
	goto r
bb:
	d4 = ba ^ -2147483648
	goto bc
bo:
	ek = *(*int32)(unsafe.Add(a, uint32(B)+8))
	el = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if el == 0 {
		goto cl
	}
	em = el
	bd = ek
cm:
	Fn1061(m, bd)
	a = m.M
	en = em + -1
	if en != 0 {
		em = en
		bd = bd + 16
		goto cm
	}
cl:
	hx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hx == 0 {
		goto g
	}
	ac = ek
	goto s
bn:
	ej = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn1061(m, ej)
	a = m.M
	ac = ej
	goto s
bm:
	hv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hv == 0 {
		goto g
	}
	hw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ac = hw
	goto s
bl:
	ht = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ht == 0 {
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ac = hu
	goto s
bj:
	ee = bc ^ -2147483648
	goto bk
bw:
	ev = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ew == 0 {
		goto cn
	}
	ex = ew
	bf = ev
co:
	Fn1061(m, bf)
	a = m.M
	ey = ex + -1
	if ey != 0 {
		ex = ey
		bf = bf + 16
		goto co
	}
cn:
	hE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hE == 0 {
		goto h
	}
	ad = ev
	goto t
bv:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn1061(m, eu)
	a = m.M
	ad = eu
	goto t
bu:
	hC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hC == 0 {
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ad = hD
	goto t
bt:
	hA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hA == 0 {
		goto h
	}
	hB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ad = hB
	goto t
br:
	ep = be ^ -2147483648
	goto bs
aj:
	eH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eI == 0 {
		goto cp
	}
	eJ = eI
	bi = eH
cq:
	Fn1061(m, bi)
	a = m.M
	eK = eJ + -1
	if eK != 0 {
		eJ = eK
		bi = bi + 16
		goto cq
	}
cp:
	hL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hL == 0 {
		goto c
	}
	af = eH
	goto m
ai:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn1061(m, eG)
	a = m.M
	af = eG
	goto m
ah:
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hJ == 0 {
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = hK
	goto m
ag:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hH == 0 {
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = hI
	goto m
ae:
	eB = bh ^ -2147483648
	goto af
ab:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	iR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eN
	switch eM & 255 {
	default:
	case 1:
		goto cr
	case 2:
		goto cs
	case 3:
		goto ct
	case 4:
		goto cu
	case 5:
		goto cv
	case 6:
		goto cw
	}
	Fn1225(m, l0, b+72)
	a = m.M
	goto b
cw:
	Fn1231(m, l0, b+72)
	a = m.M
	goto b
cv:
	Fn1230(m, l0, b+72)
	a = m.M
	goto b
cu:
	Fn1229(m, l0, b+72)
	a = m.M
	goto b
ct:
	Fn1228(m, l0, b+72)
	a = m.M
	goto b
cs:
	Fn1227(m, l0, b+72)
	a = m.M
	goto b
cr:
	Fn1226(m, l0, b+72)
	a = m.M
	goto b
}
func Fn1185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, i, f, g, j, k, l, n, d, o, v, w, x, y int32
	var p, q, r, s, h, t, z, c int32
	var A, B int64
	u = m.G0
	b = u - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 0 {
		goto e
	}
	i = 21
f:
	switch i + -16 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	Fn1191(m, l0, l1)
	a = m.M
d:
	m.G0 = b + 16
	return
c:
	if e == -2147483631 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < 0 {
		goto j
	}
	j = 21
k:
	switch j {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto l
	case 14:
		goto m
	case 17, 19:
		goto n
	case 20:
		goto o
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto p
	}
	n = l
	d = k
q:
	Fn1061(m, d)
	a = m.M
	Fn1061(m, d+16)
	a = m.M
	o = n + -1
	if o != 0 {
		n = o
		d = d + 32
		goto q
	}
p:
	if g == 0 {
		goto a
	}
	c = k
b:
	Fn1867(m, c)
	a = m.M
a:
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1191(m, l0, b)
	a = m.M
	Fn1868(m, f)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
e:
	i = e ^ -2147483648
	goto f
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto r
	}
	s = r
	h = q
s:
	Fn1061(m, h)
	a = m.M
	t = s + -1
	if t != 0 {
		s = t
		h = h + 16
		goto s
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 0 {
		goto a
	}
	c = q
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn1061(m, p)
	a = m.M
	c = p
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = w
	goto b
j:
	j = g ^ -2147483648
	goto k
}
func Fn1191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fp, vM, vN, hU, vO, vP, vQ, hV, vR, vS, vT, hW, vU, vV, vW, hX int64
	var vX, vY, vZ, hY, v0, v1, v2, hZ, v3, v4, v5, h0, v6, v7, v8, h1 int64
	var v9, wa, wb, h2, wc, wd, h3, we, wf, h4, wg, wh, wi, h5, wj, wk int64
	var wl, h6, wm, wn, h7, wo, wp, wq, wr, h8, ws, wt, wu, wv, ww, h9 int64
	var wx, wy, wz, wA, wB, wC, ia, wD, wE, wF, wG, wH, wI, wJ, wK, wL int64
	var wM, wN, wO, wP, ib, wQ, wR, wS, ic, wT, wU, wV, id, wW, wX, wY int64
	var ie, wZ, w0, w1, ig, w2, w3, w4, ih, w5, w6, w7, ii, w8, w9, xa int64
	var ij, xb, xc, xd, ik, xe, xf, il, xg, xh, im, xi, xj, xk, in, xl int64
	var xm, xn, io, xo, xp, ip, xq, xr, xs, xt, iq, xu, xv, xw, xx, xy int64
	var xz, xA, fq, fr, fs, ir, is, xB, xC, it, dE, ft, xD, xE, xF, xG int64
	var xH, xI, xJ, xK, xL, xM, fu, fv, fw, xN, fx, fy, xO, xP, iu, xQ int64
	var xR, xS, iv, xT, xU, xV, iw, xW, xX, xY, ix, xZ, x0, x1, iy, x2 int64
	var x3, x4, iz, x5, x6, x7, iA, x8, x9, ya, iB, yb, yc, yd, iC, ye int64
	var yf, iD, yg, yh, iE, yi, yj, yk, yl, iF, ym, yn, yo, yp, iG, yq int64
	var yr, iH, ys, yt, yu, yv, iI, yw, yx, yy, yz, yA, yB, yC, fz, fA int64
	var fB, iJ, yD, yE, yF, iK, iL, yG, yH, yI, cA, dF, yJ, yK, yL, iM int64
	var yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, fC, fD, fE, yW, yX, dG int64
	var dH, iN, yY, yZ, iO, y0, y1, y2, iP, y3, y4, y5, iQ, y6, y7, y8 int64
	var iR, y9, za, zb, iS, zc, zd, ze, iT, zf, zg, zh, iU, zi, zj, zk int64
	var iV, zl, zm, zn, iW, zo, zp, iX, zq, zr, iY, zs, zt, zu, iZ, zv int64
	var zw, zx, i0, zy, zz, i1, zA, zB, zC, zD, i2, zE, zF, zG, zH, zI int64
	var zJ, zK, fF, fG, fH, i3, i4, zL, zM, i5, dI, fI, zN, zO, zP, zQ int64
	var zR, zS, zT, zU, zV, zW, fJ, fK, fL, zX, fM, fN, i6, i7, i8, fO int64
	var zY, zZ, i9, ja, jb, z0, z1, z2 int64
	var z3, b, fP, jc, z4, z5, jd, je, z6, jf, N, z7, z8, jg, jh, z9 int32
	var ji, O, Aa, Ab, jj, jk, Ac, jl, P, Ad, Ae, jm, jn, Af, jo, Q int32
	var Ag, Ah, jp, jq, Ai, jr, R, Aj, Ak, js, jt, Al, ju, S, Am, An int32
	var jv, jw, Ao, jx, T, Ap, Aq, jy, jz, Ar, jA, U, As, At, jB, jC int32
	var Au, jD, V, Av, Aw, jE, jF, Ax, jG, W, Ay, Az, jH, jI, AA, jJ int32
	var X, AB, jK, jL, bF, AC, n, fQ, jM, AD, jN, jO, AE, AF, AG, dJ int32
	var AH, AI, jP, fR, AJ, cb, jQ, AK, AL, AM, AN, AO, jR, jS, AP, jT int32
	var Y, AQ, jU, fS, AR, cc, jV, AS, AT, AU, AV, AW, jW, jX, AX, jY int32
	var Z, AY, jZ, j0, j1, AZ, j2, aa, A0, fT, j3, j4, A1, j5, dK, A2 int32
	var A3, j6, j7, A4, j8, ab, A5, fU, j9, A6, ka, dL, A7, A8, kb, bw int32
	var A9, kc, Ba, kd, Bb, Bc, Bd, ke, bN, Be, Bf, cB, cd, Bg, z, fV int32
	var dM, kf, kg, fW, kh, fX, ki, kj, kk, kl, km, Bh, kn, ce, dN, dO int32
	var fY, ko, kp, kq, fZ, kr, Bi, Bj, Bk, f0, ks, kt, Bl, Bm, f1, Bn int32
	var ku, Bo, dP, cC, kv, Bp, A, kw, f2, kx, ky, kz, kA, dQ, kB, Bq int32
	var Br, Bs, Bt, kC, kD, kE, kF, f3, kG, Bu, cD, kH, Bv, kI, bn, Bw int32
	var ac, f4, kJ, kK, kL, kM, dR, kN, Bx, By, Bz, BA, kO, kP, kQ, kR int32
	var f5, kS, BB, cE, f6, dS, kT, f7, kU, kV, kW, f8, kX, kY, kZ, dT int32
	var k0, k1, k2, BC, k3, cf, k4, k5, k6, BD, BE, BF, BG, BH, f9, BI int32
	var dU, BJ, bO, ga, k7, BK, k8, gb, BL, BM, BN, BO, BP, cg, BQ, BR int32
	var k9, BS, BT, bP, gc, BU, dV, la, BV, dW, cF, lb, BW, lc, dX, ld int32
	var le, BX, dY, BY, ad, gd, lf, lg, lh, li, dZ, lj, BZ, B0, B1, B2 int32
	var lk, ll, lm, ln, ge, lo, B3, cG, B4, lp, ch, B5, lq, bQ, B6, B7 int32
	var lr, bR, B8, gf, ls, lt, lu, d0, lv, B9, lw, lx, u, ly, gg, lz int32
	var lA, lB, lC, d1, lD, Ca, Cb, Cc, Cd, lE, lF, lG, lH, gh, lI, Ce int32
	var cH, ae, gi, lJ, lK, lL, lM, d2, lN, Cf, Cg, Ch, Ci, lO, lP, lQ int32
	var lR, gj, lS, Cj, cI, lT, Ck, lU, lV, gk, v, lW, gl, lX, lY, lZ int32
	var l2, d3, l3, Cl, Cm, Cn, Co, l4, l5, l6, l7, gm, l8, Cp, cJ, af int32
	var gn, l9, ma, mb, mc, d4, md, Cq, Cr, Cs, Ct, me, mf, mg, mh, gp int32
	var mi, Cu, cK, mj, Cv, Cw, ag, gq, mk, ml, mm, mn, d5, mo, Cx, Cy int32
	var Cz, CA, mp, mq, mr, ms, gr, mt, CB, cL, CC, CD, cM, mu, gs, B int32
	var mv, gt, mw, mx, my, mz, d6, mA, CE, CF, CG, CH, mB, mC, mD, mE int32
	var gu, mF, CI, cN, mG, CJ, mH, bo, CK, d7, CL, CM, mI, CN, mJ, ah int32
	var CO, CP, mK, CQ, mL, ai, CR, CS, mM, CT, mN, aj, CU, CV, mO, CW int32
	var mP, ak, CX, CY, mQ, CZ, mR, al, C0, C1, mS, C2, mT, am, C3, C4 int32
	var mU, C5, mV, an, C6, C7, mW, C8, mX, ao, C9, Da, mY, Db, mZ, ap int32
	var Dc, Dd, m0, De, m1, aq, Df, Dg, m2, Dh, m3, ar, Di, m4, bG, Dj int32
	var d, gv, m5, Dk, m6, m7, Dl, Dm, Dn, d8, Do, Dp, m8, gw, Dq, bS int32
	var m9, Dr, Ds, Dt, Du, Dv, na, Dw, nb, as, Dx, nc, gx, Dy, bT, nd int32
	var Dz, DA, DB, DC, DD, ne, DE, nf, at, DF, ng, nh, DG, ni, au, DH int32
	var gy, nj, DI, nk, cO, nl, DJ, DK, nm, DL, nn, av, DM, gz, no, DN int32
	var np, cP, DO, DP, d9, nq, nr, bH, gA, ns, DQ, o, aw, cQ, DR, e int32
	var nt, nu, DS, DT, DU, DV, DW, gB, DX, DY, DZ, D0, bx, D1, D2, nv int32
	var D3, nw, bp, D4, ea, nx, ny, C, nz, gC, nA, nB, nC, nD, eb, nE int32
	var D5, D6, D7, D8, nF, nG, nH, nI, gD, nJ, D9, cR, nK, nL, D, nM int32
	var gE, nN, nO, nP, nQ, ec, nR, Ea, Eb, Ec, Ed, nS, nT, nU, nV, gF int32
	var nW, Ee, cS, nX, gG, nY, Ef, nZ, bq, Eg, ed, Eh, n0, n1, n2, ee int32
	var ef, Ei, n3, Ej, cT, n4, Ek, El, n5, Em, ci, n6, n7, n8, cU, n9 int32
	var cj, eg, ax, ck, eh, En, oa, Eo, ob, Ep, Eq, gH, Er, Es, Et, Eu int32
	var oc, gI, Ev, Ew, Ex, ei, Ey, od, Ez, oe, EA, EB, bU, ay, gJ, of int32
	var og, oh, oi, ej, oj, EC, ED, EE, EF, ok, ol, om, on, gK, oo, EG int32
	var cV, cW, op, oq, EH, az, gL, or, os, ot, ou, ek, ov, EI, EJ, EK int32
	var EL, ow, ox, oy, oz, gM, oA, EM, cX, oB, oC, EN, p, aA, cY, EO int32
	var f, oD, oE, EP, EQ, ER, ES, ET, gN, EU, EV, EW, EX, by, EY, oF int32
	var EZ, oG, el, E0, E1, oH, E2, oI, aB, E3, E4, oJ, E5, oK, aC, E6 int32
	var E7, oL, E8, oM, aD, E9, Fa, oN, Fb, oO, aE, Fc, Fd, oP, Fe, oQ int32
	var aF, Ff, Fg, oR, Fh, oS, aG, Fi, Fj, oT, Fk, oU, aH, Fl, Fm, oV int32
	var Fn, oW, aI, Fo, Fp, oX, Fq, oY, aJ, Fr, Fs, oZ, Ft, o0, aK, Fu int32
	var Fv, o1, Fw, o2, aL, Fx, o3, bI, Fy, g, gO, o4, Fz, o5, o6, FA int32
	var FB, FC, em, FD, FE, FF, o7, gP, FG, bV, o8, FH, FI, FJ, FK, FL int32
	var o9, FM, pa, aM, FN, FO, pb, gQ, FP, bW, pc, FQ, FR, FS, FT, FU int32
	var pd, FV, pe, aN, FW, pf, pg, FX, ph, aO, FY, gR, pi, FZ, pj, cZ int32
	var pk, F0, F1, pl, F2, pm, aP, F3, gS, pn, F4, po, c0, F5, F6, c1 int32
	var pp, pq, J, gT, pr, F7, q, aQ, c2, F8, h, ps, pt, F9, Ga, Gb int32
	var Gc, Gd, gU, Ge, Gf, Gg, Gh, bz, Gi, Gj, gV, pu, Gk, pv, pw, Gl int32
	var px, E, py, gW, pz, pA, pB, pC, en, pD, Gm, Gn, Go, Gp, pE, pF int32
	var pG, pH, gX, pI, Gq, c3, pJ, pK, pL, Gr, pM, br, Gs, eo, Gt, pN int32
	var pO, pP, ep, eq, Gu, pQ, Gv, c4, pR, Gw, Gx, pS, Gy, pT, pU, Gz int32
	var pV, bs, GA, c5, pW, pX, cl, pY, pZ, bJ, cm, GB, GC, F, bK, K int32
	var bA, bB, er, GD, p0, GE, es, GF, GG, et, GH, gY, GI, L, GJ, GK int32
	var GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, aR, GV, GW, GX, GY, GZ int32
	var G1, G2, G3, G4, G5, G6, G7, aS, gZ, p1, p2, p3, p4, eu, p5, G8 int32
	var G9, Ha, Hb, p6, p7, p8, p9, g0, qa, Hc, c6, Hd, aT, g1, qb, qc int32
	var qd, qe, ev, qf, He, Hf, Hg, Hh, qg, qh, qi, qj, g2, qk, Hi, c7 int32
	var ql, qm, Hj, qn, ew, Hk, aU, g3, qo, qp, qq, qr, ex, qs, Hl, Hm int32
	var Hn, Ho, qt, qu, qv, qw, g4, qx, Hp, c8, ey, Hq, qy, qz, g5, qA int32
	var qB, Hr, aV, g6, qC, qD, qE, qF, ez, qG, Hs, Ht, Hu, Hv, qH, qI int32
	var qJ, qK, g7, qL, Hw, c9, qM, Hx, qN, bX, Hy, qO, Hz, qP, bY, HA int32
	var qQ, qR, HB, r, aW, da, HC, i, qS, qT, HD, HE, HF, HG, HH, g8 int32
	var HI, HJ, HK, HL, bC, HM, qU, HN, qV, qW, HO, qX, qY, HP, HQ, HR int32
	var HS, qZ, cn, HT, q0, co, HU, q1, cp, eA, eB, eC, q2, q3, HV, q4 int32
	var bt, HW, q5, HX, q6, bZ, HY, HZ, q7, cq, H0, q8, cr, q9, ra, H1 int32
	var rb, eD, H2, H3, H4, rc, H5, rd, aX, H6, H7, re, H8, rf, aY, H9 int32
	var Ia, rg, Ib, rh, aZ, Ic, Id, ri, Ie, rj, a0, If, Ig, rk, Ih, rl int32
	var a1, Ii, Ij, rm, Ik, rn, a2, Il, Im, ro, In, rp, a3, Io, Ip, rq int32
	var Iq, rr, a4, Ir, Is, rs, It, rt, a5, Iu, Iv, ru, Iw, rv, a6, Ix int32
	var Iy, rw, Iz, rx, a7, IA, ry, bL, IB, j, g9, rz, IC, rA, rB, ID int32
	var IE, IF, eE, IG, IH, rC, ha, II, b0, rD, IJ, IK, IL, IM, IN, rE int32
	var IO, rF, a8, IP, rG, hb, IQ, b1, rH, IR, IS, IT, IU, IV, rI, IW int32
	var rJ, a9, IX, rK, rL, IY, rM, ba, IZ, hc, rN, I0, rO, db, rP, I1 int32
	var I2, rQ, I3, rR, bb, I4, hd, rS, I5, rT, dc, I6, I7, eF, rU, rV int32
	var bM, he, rW, I8, s, bc, dd, I9, k, rX, rY, Ja, Jb, Jc, Jd, Je int32
	var hf, Jf, Jg, Jh, Ji, bD, Jj, Jk, rZ, Jl, r0, bu, Jm, eG, r1, r2 int32
	var G, r3, hg, r4, r5, r6, r7, eH, r8, Jn, Jo, Jp, Jq, r9, sa, sb int32
	var sc, hh, sd, Jr, de, se, sf, H, sg, hi, sh, si, sj, sk, eI, sl int32
	var Js, Jt, Ju, Jv, sm, sn, so, sp, hj, sq, Jw, df, sr, hk, ss, Jx int32
	var st, bv, Jy, eJ, Jz, su, sv, sw, eK, eL, JA, sx, JB, dg, sy, JC int32
	var JD, sz, JE, cs, sA, sB, sC, dh, sD, ct, eM, bd, cu, eN, JF, sE int32
	var JG, sF, JH, JI, hl, JJ, JK, JL, JM, sG, hm, JN, JO, JP, eO, JQ int32
	var sH, JR, sI, JS, JT, b2, be, hn, sJ, sK, sL, sM, eP, sN, JU, JV int32
	var JW, JX, sO, sP, sQ, sR, ho, sS, JY, di, dj, sT, sU, JZ, bf, hp int32
	var sV, sW, sX, sY, eQ, sZ, J0, J1, J2, J3, s0, s1, s2, s3, hq, s4 int32
	var J4, dk, s5, s6, J5, t, bg, dl, J6, l, s7, s8, J7, J8, J9, Ka int32
	var Kb, hr, Kc, Kd, Ke, Kf, bE, Kg, s9, Kh, ta, tb, tc, Ki, td, eR int32
	var Kj, Kk, te, cv, Kl, tf, cw, tg, Km, th, b3, Kn, hs, ti, tj, Ko int32
	var tk, b4, Kp, b5, ht, Kq, eS, tl, Kr, eT, dm, tm, Ks, tn, eU, to int32
	var tp, Kt, eV, Ku, cx, eW, w, tq, hu, tr, ts, tt, tu, eX, tv, Kv int32
	var Kw, Kx, Ky, tw, tx, ty, tz, hv, tA, Kz, dn, bh, hw, tB, tC, tD int32
	var tE, eY, tF, KA, KB, KC, KD, tG, tH, tI, tJ, hx, tK, KE, do, tL int32
	var KF, bi, hy, tM, tN, tO, tP, eZ, tQ, KG, KH, KI, KJ, tR, tS, tT int32
	var tU, hz, tV, KK, dp, e0, tW, e1, tX, tY, tZ, KL, t0, KM, t1, b6 int32
	var KN, t2, t3, t4, KO, t5, b7, KP, dq, e2, e3, t6, t7, hA, t8, t9 int32
	var ua, e4, e5, KQ, ub, KR, dr, uc, KS, KT, ud, KU, ue, hB, hC, hD int32
	var uf, b8, hE, KV, e6, ug, KW, e7, ds, uh, KX, ui, e8, uj, uk, KY int32
	var dt, KZ, e9, ul, fa, K0, um, K1, du, un, K2, K3, uo, dv, x, up int32
	var hF, uq, ur, us, ut, fb, uu, K4, K5, K6, K7, uv, uw, ux, uy, hG int32
	var uz, K8, dw, bj, hH, uA, uB, uC, uD, fc, uE, K9, La, Lb, Lc, uF int32
	var uG, uH, uI, hI, uJ, Ld, dx, uK, Le, bk, hJ, uL, uM, uN, uO, fd int32
	var uP, Lf, Lg, Lh, Li, uQ, uR, uS, uT, hK, uU, Lj, dy, cy, fe, uV int32
	var I, uW, hL, uX, uY, uZ, u0, ff, u1, Lk, Ll, Lm, Ln, u2, u3, u4 int32
	var u5, hM, u6, Lo, dz, u7, hN, u8, u9, Lp, va, b9, Lq, fg, ca, Lr int32
	var fh, vb, Ls, fi, dA, vc, Lt, vd, fj, ve, vf, Lu, fk, Lv, cz, fl int32
	var y, vg, hO, vh, vi, vj, vk, fm, vl, Lw, Lx, Ly, Lz, vm, vn, vo int32
	var vp, hP, vq, LA, dB, bl, hQ, vr, vs, vt, vu, fn, vv, LB, LC, LD int32
	var LE, vw, vx, vy, vz, hR, vA, LF, dC, vB, LG, bm, hS, vC, vD, vE int32
	var vF, fo, vG, LH, LI, LJ, LK, vH, vI, vJ, vK, hT, vL, LL, dD, LM int32
	var LN, c int32
	var LO, LP, LQ, LR float32
	var LS, LT, LU, LV float64
	_, _, _, _, _ = Bp, BW, Ks, KX, Lt
	fp = 0
	z3 = m.G0
	b = z3 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 35
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1101905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1101901
	fP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fP < 0 {
		goto bD
	}
	jc = 21
bE:
	switch jc {
	default:
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 9:
		goto bN
	case 10:
		goto bO
	case 11:
		goto bP
	case 12:
		goto bQ
	case 13:
		goto bR
	case 14:
		goto bS
	case 15:
		goto bT
	case 16:
		goto bU
	case 17:
		goto bV
	case 18:
		goto bW
	case 19:
		goto bX
	case 20:
		goto bY
	case 21:
		goto bZ
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	z5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(z5)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(z4)
	jd = b + 72
	je = 32
	z6 = m.G0
	jf = 48
	N = z6 - jf
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b + je
	vM = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(jd)))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = vN
	hU = 32
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hU)%64) | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hU)%64) | base.I64_extend_i32_u(N+16)
	z7 = Fn1553(m, 1049437, N+je)
	a = m.M
	m.G0 = N + jf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z7
c:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bo == -1 {
		c = mH
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = CK
	wN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = wN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	if bo < 0 {
		goto b0
	}
	d7 = 21
b1:
	switch mH & 255 {
	default:
	case 1:
		goto b2
	case 2:
		goto b3
	}
	switch d7 {
	default:
	case 1:
		goto b4
	case 2:
		goto b5
	case 3:
		goto b6
	case 4:
		goto b7
	case 5:
		goto b8
	case 6:
		goto b9
	case 7:
		goto ca
	case 8:
		goto cb
	case 9:
		goto cc
	case 10:
		goto cd
	case 11:
		goto ce
	case 12:
		goto cf
	case 13:
		goto cg
	case 14:
		goto ch
	case 15:
		goto ci
	case 16:
		goto cj
	case 17:
		goto ck
	case 18:
		goto cl
	case 19:
		goto cm
	case 20:
		goto cn
	case 21:
		goto co
	}
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	CM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(CM)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(CL)
	mI = b + 72
	CN = m.G0
	mJ = 48
	ah = CN - mJ
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = b + 223
	wO = *(*int64)(unsafe.Add(a, uint32(mI)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(mI)))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = wP
	ib = 32
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ib)%64) | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ib)%64) | base.I64_extend_i32_u(ah+16)
	CO = Fn1553(m, 1049437, ah+32)
	a = m.M
	m.G0 = ah + mJ
	c = CO
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
cp:
	m.G0 = b + 224
	return
V:
	if cM == 0 {
		goto c
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if mu == gs {
		goto cq
	}
	B = gs
	mv = int32(uint32(mu-gs) >> 4)
cr:
	gt = *(*int32)(unsafe.Add(a, uint32(B)))
	if gt < 0 {
		goto cs
	}
	mw = 21
ct:
	switch mw {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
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
	mx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	my = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if my == 0 {
		goto cy
	}
	mz = my
	d6 = mx
cz:
	Fn1061(m, d6)
	a = m.M
	Fn1061(m, d6+16)
	a = m.M
	mA = mz + -1
	if mA != 0 {
		mz = mA
		d6 = d6 + 32
		goto cz
	}
cy:
	if gt == 0 {
		goto n
	}
	cN = mx
W:
	Fn1867(m, cN)
	a = m.M
n:
	mG = mv + -1
	if mG != 0 {
		B = B + 16
		mv = mG
		goto cr
	}
cq:
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if CJ == 0 {
		goto c
	}
	Fn1868(m, cM)
	a = m.M
	goto c
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	CC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cM = CD
	goto V
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f6
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f6 + dS<<5
	kT = 32768
	if uint32(dS) < uint32(kT) {
		goto cB
	}
	f7 = kT
cC:
	if dS != 0 {
		goto cD
	}
	kW = 8
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kW
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f7
	f8 = 4
	kX = b + 152 | f8
	kY = b + 72 | f8
	kZ = b + 136 | f8
	dT = 255
aZ:
	Fn1224(m, b+136, b+72)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch k0 + 3 {
	case 0:
		goto cF
	case 1:
		goto cG
	case 2:
		goto cH
	default:
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k2 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	if k1 != k2 {
		goto cI
	}
	BC = m.G0
	k3 = 16
	cf = BC - k3
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cf))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = base.I64_extend_i32_u(k3)<<32 | base.I64_extend_i32_u(cf)
	Fn92(m, 1050220, cf+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = A9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw + kb<<4
	if kb == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw + 16
	kc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if kc == -1 {
		goto a0
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ba
	wu = *(*int64)(unsafe.Add(a, uint32(bw)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = wu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	kd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kd
	Fn1274(m, b+116, b+48)
	a = m.M
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if Bb != kd {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Bc
	cM = bw
	goto V
bX:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ws = *(*int64)(unsafe.Add(a, uint32(fU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(fU)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wt
	j9 = b + 8
	A6 = m.G0
	ka = 16
	dL = A6 - ka
	m.G0 = dL
	A7 = 9
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(A7)
	A8 = Fn1556(m, dL, b+32, 1105036)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j9)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = A8
	Fn1061(m, b+72)
	a = m.M
	m.G0 = dL + ka
	Fn1868(m, fU)
	a = m.M
	goto c
bW:
	A3 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(A3)
	j6 = b + 72
	j7 = 32
	A4 = m.G0
	j8 = 48
	ab = A4 - j8
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = b + j7
	wq = *(*int64)(unsafe.Add(a, uint32(j6)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(j6)))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = wr
	h8 = 32
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h8)%64) | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h8)%64) | base.I64_extend_i32_u(ab+16)
	A5 = Fn1553(m, 1049437, ab+j7)
	a = m.M
	m.G0 = ab + j8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A5
	goto c
bV:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wo = *(*int64)(unsafe.Add(a, uint32(fT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(fT)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wp
	j3 = 8
	j4 = b + j3
	A1 = m.G0
	j5 = 16
	dK = A1 - j5
	m.G0 = dK
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(j3)
	A2 = Fn1556(m, dK, b+32, 1105036)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j4)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = A2
	Fn1061(m, b+72)
	a = m.M
	m.G0 = dK + j5
	Fn1868(m, fT)
	a = m.M
	goto c
bU:
	jZ = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(jZ)
	j0 = b + 72
	j1 = 32
	AZ = m.G0
	j2 = 48
	aa = AZ - j2
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = b + j1
	wm = *(*int64)(unsafe.Add(a, uint32(j0)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(j0)))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = wn
	h7 = 32
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h7)%64) | base.I64_extend_i32_u(aa+jZ)
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h7)%64) | base.I64_extend_i32_u(aa+16)
	A0 = Fn1553(m, 1049437, aa+j1)
	a = m.M
	m.G0 = aa + j2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A0
	goto c
bT:
	wj = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	AW = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(AW)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = wj
	jW = b + 72
	jX = 32
	AX = m.G0
	jY = 48
	Z = AX - jY
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = b + jX
	wk = *(*int64)(unsafe.Add(a, uint32(jW)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(jW)))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = wl
	h6 = 32
	*(*int64)(unsafe.Add(a, uint32(Z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h6)%64) | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h6)%64) | base.I64_extend_i32_u(Z+16)
	AY = Fn1553(m, 1049437, Z+jX)
	a = m.M
	m.G0 = Z + jY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = AY
	goto c
bS:
	jU = b + 8
	fS = l1 + 4
	AR = m.G0
	cc = AR - 16
	m.G0 = cc
	jV = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = AS
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = jV
	AT = 6
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(AT)
	AU = Fn1556(m, cc, b+32, 1105036)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = AU
	AV = *(*int32)(unsafe.Add(a, uint32(fS)))
	if AV == 0 {
		goto cK
	}
	Fn1867(m, jV)
	a = m.M
cK:
	m.G0 = cc + 16
	goto c
bR:
	wg = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	AO = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(AO)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = wg
	jR = b + 72
	jS = 32
	AP = m.G0
	jT = 48
	Y = AP - jT
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = b + jS
	wh = *(*int64)(unsafe.Add(a, uint32(jR)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(jR)))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = wi
	h5 = 32
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h5)%64) | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h5)%64) | base.I64_extend_i32_u(Y+16)
	AQ = Fn1553(m, 1049437, Y+jS)
	a = m.M
	m.G0 = Y + jT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = AQ
	goto c
bQ:
	jP = b + 8
	fR = l1 + 4
	AJ = m.G0
	cb = AJ - 16
	m.G0 = cb
	jQ = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	AK = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = AK
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = jQ
	AL = 5
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(AL)
	AM = Fn1556(m, cb, b+32, 1105036)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(fR)))
	if AN == 0 {
		goto cL
	}
	Fn1867(m, jQ)
	a = m.M
cL:
	m.G0 = cb + 16
	goto c
bP:
	jK = b + 8
	jL = 32
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	AC = m.G0
	n = AC - jL
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	if uint32(bF) < 128 {
		goto cM
	}
	fQ = bF&63 | -128
	jM = int32(uint32(bF) >> 6)
	if 2048 <= uint32(bF) {
		goto cN
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(fQ)
	AD = jM | 192
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(AD)
	dJ = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dJ
	AH = 5
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(AH)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	AI = Fn1556(m, n+16, b+jL, 1105036)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = AI
	m.G0 = n + 32
	goto c
bO:
	LS = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	Az = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Az)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = LS
	jH = b + 72
	jI = 32
	AA = m.G0
	jJ = 48
	X = AA - jJ
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = b + jI
	we = *(*int64)(unsafe.Add(a, uint32(jH)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(jH)))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = wf
	h4 = 32
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h4)%64) | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h4)%64) | base.I64_extend_i32_u(X+16)
	AB = Fn1553(m, 1049437, X+jI)
	a = m.M
	m.G0 = X + jJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = AB
	goto c
bN:
	LO = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	Aw = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Aw)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_promote_f32(LO)
	jE = b + 72
	jF = 32
	Ax = m.G0
	jG = 48
	W = Ax - jG
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = b + jF
	wc = *(*int64)(unsafe.Add(a, uint32(jE)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(jE)))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = wd
	h3 = 32
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h3)%64) | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h3)%64) | base.I64_extend_i32_u(W+16)
	Ay = Fn1553(m, 1049437, W+jF)
	a = m.M
	m.G0 = W + jG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Ay
	goto c
bM:
	v9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	At = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(At)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v9
	jB = b + 72
	jC = 32
	Au = m.G0
	jD = 48
	V = Au - jD
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = b + jC
	wa = *(*int64)(unsafe.Add(a, uint32(jB)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(jB)))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = wb
	h2 = 32
	*(*int64)(unsafe.Add(a, uint32(V)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h2)%64) | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h2)%64) | base.I64_extend_i32_u(V+16)
	Av = Fn1553(m, 1049437, V+jC)
	a = m.M
	m.G0 = V + jD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Av
	goto c
bL:
	v6 = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	Aq = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Aq)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v6
	jy = b + 72
	jz = 32
	Ar = m.G0
	jA = 48
	U = Ar - jA
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b + jz
	v7 = *(*int64)(unsafe.Add(a, uint32(jy)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(jy)))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = v8
	h1 = 32
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h1)%64) | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h1)%64) | base.I64_extend_i32_u(U+16)
	As = Fn1553(m, 1049437, U+jz)
	a = m.M
	m.G0 = U + jA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = As
	goto c
bK:
	v3 = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	An = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(An)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v3
	jv = b + 72
	jw = 32
	Ao = m.G0
	jx = 48
	T = Ao - jx
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + jw
	v4 = *(*int64)(unsafe.Add(a, uint32(jv)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(jv)))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = v5
	h0 = 32
	*(*int64)(unsafe.Add(a, uint32(T)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(h0)%64) | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(h0)%64) | base.I64_extend_i32_u(T+16)
	Ap = Fn1553(m, 1049437, T+jw)
	a = m.M
	m.G0 = T + jx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Ap
	goto c
bJ:
	v0 = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	Ak = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ak)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v0
	js = b + 72
	jt = 32
	Al = m.G0
	ju = 48
	S = Al - ju
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b + jt
	v1 = *(*int64)(unsafe.Add(a, uint32(js)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(js)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = v2
	hZ = 32
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hZ)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hZ)%64) | base.I64_extend_i32_u(S+16)
	Am = Fn1553(m, 1049437, S+jt)
	a = m.M
	m.G0 = S + ju
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Am
	goto c
bI:
	vX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ah)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vX
	jp = b + 72
	jq = 32
	Ai = m.G0
	jr = 48
	R = Ai - jr
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + jq
	vY = *(*int64)(unsafe.Add(a, uint32(jp)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(jp)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = vZ
	hY = 32
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hY)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hY)%64) | base.I64_extend_i32_u(R+16)
	Aj = Fn1553(m, 1049437, R+jq)
	a = m.M
	m.G0 = R + jr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Aj
	goto c
bH:
	vU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	Ae = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ae)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vU
	jm = b + 72
	jn = 32
	Af = m.G0
	jo = 48
	Q = Af - jo
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + jn
	vV = *(*int64)(unsafe.Add(a, uint32(jm)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(jm)))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = vW
	hX = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hX)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hX)%64) | base.I64_extend_i32_u(Q+16)
	Ag = Fn1553(m, 1049437, Q+jn)
	a = m.M
	m.G0 = Q + jo
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Ag
	goto c
bG:
	vR = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	Ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ab)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vR
	jj = b + 72
	jk = 32
	Ac = m.G0
	jl = 48
	P = Ac - jl
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b + jk
	vS = *(*int64)(unsafe.Add(a, uint32(jj)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(jj)))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = vT
	hW = 32
	*(*int64)(unsafe.Add(a, uint32(P)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hW)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hW)%64) | base.I64_extend_i32_u(P+16)
	Ad = Fn1553(m, 1049437, P+jk)
	a = m.M
	m.G0 = P + jl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Ad
	goto c
bF:
	vO = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	z8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(z8)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vO
	jg = b + 72
	jh = 32
	z9 = m.G0
	ji = 48
	O = z9 - ji
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1105036
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b + jh
	vP = *(*int64)(unsafe.Add(a, uint32(jg)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(jg)))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = vQ
	hV = 32
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(hV)%64) | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(hV)%64) | base.I64_extend_i32_u(O+16)
	Aa = Fn1553(m, 1049437, O+jh)
	a = m.M
	m.G0 = O + ji
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Aa
	goto c
bD:
	jc = fP ^ -2147483648
	goto bE
cM:
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(bF)
	dJ = 1
	goto aP
cN:
	jN = int32(uint32(bF) >> 12)
	jO = jM&63 | -128
	if !(65535 < uint32(bF)) {
		*(*uint8)(unsafe.Add(a, uint32(n)+14)) = uint8(fQ)
		*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(jO)
		AE = jN | 224
		*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(AE)
		dJ = 3
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(n)+14)) = uint8(jO)
	AF = jN&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(AF)
	AG = int32(uint32(bF)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(AG)
	dJ = 4
	goto aP
cJ:
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+117)))
	cB = b + 136
	cd = b + 152
	Bg = m.G0
	z = Bg - 16
	m.G0 = z
	fV = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kf = int32(uint32(fV-dM) >> 4)
	kg = 65536
	if uint32(kf) < uint32(kg) {
		goto cO
	}
	fW = kg
cP:
	kh = *(*int32)(unsafe.Add(a, uint32(cd)))
	if kh != 0 {
		goto cQ
	}
	fX = 0
cR:
	if fX != 0 {
		goto cS
	}
	kk = 0
	kl = 8
cT:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = kl
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = kk
	if kh == km {
		goto X
	}
	if dM == fV {
		goto X
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	kn = 0
	ce = kn
	dN = kn
cU:
	dO = dM + dN
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = dO + 16
	fY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if fY == -1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = Bh + 1 + ce
	ko = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	if fY != -2 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = -1
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ce == 0 {
		goto cW
	}
	kq = ce
	fZ = kp
cX:
	Fn1061(m, fZ)
	a = m.M
	kr = kq + -1
	if kr != 0 {
		kq = kr
		fZ = fZ + 16
		goto cX
	}
cW:
	Bi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Bi == 0 {
		goto a1
	}
	Fn1867(m, kp)
	a = m.M
a1:
	m.G0 = z + 16
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Bm == -1 {
		goto cA
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+63)) = h9
	wx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = wz
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Bf)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h9
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Bn == -1 {
		cM = f1
		goto V
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wC
	if f1 == 0 {
		goto c
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kv = int32(uint32(dP-cC) >> 4)
	Bp = base.B2i32(dP == cC)
	if dP == cC {
		goto cY
	}
	A = cC
	kw = kv
cZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if f2 < 0 {
		goto c0
	}
	kx = 21
c1:
	switch kx {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto c2
	case 14:
		goto c3
	case 17, 19:
		goto c4
	case 20:
		goto c5
	default:
	}
	ky = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if kz == 0 {
		goto c6
	}
	kA = kz
	dQ = ky
c7:
	Fn1061(m, dQ)
	a = m.M
	Fn1061(m, dQ+16)
	a = m.M
	kB = kA + -1
	if kB != 0 {
		kA = kB
		dQ = dQ + 32
		goto c7
	}
c6:
	if f2 == 0 {
		goto o
	}
	cD = ky
Y:
	Fn1867(m, cD)
	a = m.M
o:
	kH = kw + -1
	if kH != 0 {
		A = A + 16
		kw = kH
		goto cZ
	}
cY:
	if Bo != 0 {
		Fn1868(m, f1)
		a = m.M
	}
	if dP == cC {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ku
	Bv = m.G0
	kI = 32
	bn = Bv - kI
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = kv + ku
	ia = 32
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ia)%64) | base.I64_extend_i32_u(bn+8)
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ia)%64) | base.I64_extend_i32_u(bn+4)
	Bw = Fn1273(m, 1049375, bn+16)
	a = m.M
	m.G0 = bn + kI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Bw
	ac = b + 80
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if f4 < 0 {
		goto c8
	}
	kJ = 21
c9:
	switch kJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto da
	case 14:
		goto db
	case 17, 19:
		goto dc
	case 20:
		goto dd
	default:
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if kL == 0 {
		goto de
	}
	kM = kL
	dR = kK
df:
	Fn1061(m, dR)
	a = m.M
	Fn1061(m, dR+16)
	a = m.M
	kN = kM + -1
	if kN != 0 {
		kM = kN
		dR = dR + 32
		goto df
	}
de:
	if f4 == 0 {
		goto p
	}
	cE = kK
Z:
	Fn1867(m, cE)
	a = m.M
p:
	goto c
a0:
	Bd = m.G0
	ke = 16
	bN = Bd - ke
	m.G0 = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bN)
	Be = Fn1273(m, 1060390, bN+8)
	a = m.M
	m.G0 = bN + ke
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Be
	cM = bw
	goto V
dg:
	Fn27(m, 8, ki)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	ki = fX << 4
	kj = Fn1864(m, ki)
	a = m.M
	if kj == 0 {
		goto dg
	}
	kk = fW
	kl = kj
	goto cT
cO:
	fW = kf
	goto cP
cQ:
	fX = fW
	goto cR
X:
	Bl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = Bl
	ww = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(cB)+4)) = ww
	*(*int32)(unsafe.Add(a, uint32(cB))) = -2147483628
	goto a1
cV:
	wv = *(*int64)(unsafe.Add(a, uint32(dO+8)))
	Bj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ce != Bj {
		goto dh
	}
	Fn632(m, z+4)
	a = m.M
dh:
	Bk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f0 = Bk + dN
	*(*int32)(unsafe.Add(a, uint32(f0))) = fY
	*(*int64)(unsafe.Add(a, uint32(f0+8))) = wv
	*(*int32)(unsafe.Add(a, uint32(f0+4))) = ko
	ks = ce + 1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ks
	kt = dN + 16
	if dM+kt != fV {
		ce = ks
		dN = kt
		goto cU
	}
	goto X
c5:
	kD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if kE == 0 {
		goto di
	}
	kF = kE
	f3 = kD
dj:
	Fn1061(m, f3)
	a = m.M
	kG = kF + -1
	if kG != 0 {
		kF = kG
		f3 = f3 + 16
		goto dj
	}
di:
	Bu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Bu == 0 {
		goto o
	}
	cD = kD
	goto Y
c4:
	kC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn1061(m, kC)
	a = m.M
	cD = kC
	goto Y
c3:
	Bs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Bs == 0 {
		goto o
	}
	Bt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cD = Bt
	goto Y
c2:
	Bq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if Bq == 0 {
		goto o
	}
	Br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cD = Br
	goto Y
c0:
	kx = f2 ^ -2147483648
	goto c1
dd:
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if kQ == 0 {
		goto dk
	}
	kR = kQ
	f5 = kP
dl:
	Fn1061(m, f5)
	a = m.M
	kS = kR + -1
	if kS != 0 {
		kR = kS
		f5 = f5 + 16
		goto dl
	}
dk:
	BB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if BB == 0 {
		goto p
	}
	cE = kP
	goto Z
dc:
	kO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Fn1061(m, kO)
	a = m.M
	cE = kO
	goto Z
db:
	Bz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if Bz == 0 {
		goto p
	}
	BA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cE = BA
	goto Z
da:
	Bx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if Bx == 0 {
		goto p
	}
	By = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cE = By
	goto Z
c8:
	kJ = f4 ^ -2147483648
	goto c9
cB:
	f7 = dS
	goto cC
aa:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if lU == 0 {
		goto dm
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if lV == gk {
		goto dn
	}
	v = gk
	lW = int32(uint32(lV-gk) >> 5)
do:
	gl = *(*int32)(unsafe.Add(a, uint32(v)))
	if gl < 0 {
		goto dp
	}
	lX = 21
dq:
	switch lX {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto q
	case 12:
		goto dr
	case 14:
		goto ds
	case 17, 19:
		goto dt
	case 20:
		goto du
	default:
	}
	lY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lZ == 0 {
		goto dv
	}
	l2 = lZ
	d3 = lY
dw:
	Fn1061(m, d3)
	a = m.M
	Fn1061(m, d3+16)
	a = m.M
	l3 = l2 + -1
	if l3 != 0 {
		l2 = l3
		d3 = d3 + 32
		goto dw
	}
dv:
	if gl == 0 {
		goto q
	}
	cJ = lY
ab:
	Fn1867(m, cJ)
	a = m.M
q:
	af = v + 16
	gn = *(*int32)(unsafe.Add(a, uint32(af)))
	if gn < 0 {
		goto dx
	}
	l9 = 21
dy:
	switch l9 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto r
	case 12:
		goto dz
	case 14:
		goto dA
	case 17, 19:
		goto dB
	case 20:
		goto dC
	default:
	}
	ma = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if mb == 0 {
		goto dD
	}
	mc = mb
	d4 = ma
dE:
	Fn1061(m, d4)
	a = m.M
	Fn1061(m, d4+16)
	a = m.M
	md = mc + -1
	if md != 0 {
		mc = md
		d4 = d4 + 32
		goto dE
	}
dD:
	if gn == 0 {
		goto r
	}
	cK = ma
ac:
	Fn1867(m, cK)
	a = m.M
r:
	mj = lW + -1
	if mj != 0 {
		v = v + 32
		lW = mj
		goto do
	}
dn:
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Cv != 0 {
		Fn1868(m, lU)
		a = m.M
	}
dm:
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Cw == -1 {
		goto c
	}
	ag = b + 72
	gq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gq < 0 {
		goto dF
	}
	mk = 21
dG:
	switch mk {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto s
	case 12:
		goto dH
	case 14:
		goto dI
	case 17, 19:
		goto dJ
	case 20:
		goto dK
	default:
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if mm == 0 {
		goto dL
	}
	mn = mm
	d5 = ml
dM:
	Fn1061(m, d5)
	a = m.M
	Fn1061(m, d5+16)
	a = m.M
	mo = mn + -1
	if mo != 0 {
		mn = mo
		d5 = d5 + 32
		goto dM
	}
dL:
	if gq == 0 {
		goto s
	}
	cL = ml
ad:
	Fn1867(m, cL)
	a = m.M
s:
	goto c
aQ:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if lx == 0 {
		goto dN
	}
	u = lw
	ly = lx
dO:
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	if gg < 0 {
		goto dP
	}
	lz = 21
dQ:
	switch lz {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto t
	case 12:
		goto dR
	case 14:
		goto dS
	case 17, 19:
		goto dT
	case 20:
		goto dU
	default:
	}
	lA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if lB == 0 {
		goto dV
	}
	lC = lB
	d1 = lA
dW:
	Fn1061(m, d1)
	a = m.M
	Fn1061(m, d1+16)
	a = m.M
	lD = lC + -1
	if lD != 0 {
		lC = lD
		d1 = d1 + 32
		goto dW
	}
dV:
	if gg == 0 {
		goto t
	}
	cH = lA
ae:
	Fn1867(m, cH)
	a = m.M
t:
	ae = u + 16
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gi < 0 {
		goto dX
	}
	lJ = 21
dY:
	switch lJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto u
	case 12:
		goto dZ
	case 14:
		goto d0
	case 17, 19:
		goto d1
	case 20:
		goto d2
	default:
	}
	lK = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if lL == 0 {
		goto d3
	}
	lM = lL
	d2 = lK
d4:
	Fn1061(m, d2)
	a = m.M
	Fn1061(m, d2+16)
	a = m.M
	lN = lM + -1
	if lN != 0 {
		lM = lN
		d2 = d2 + 32
		goto d4
	}
d3:
	if gi == 0 {
		goto u
	}
	cI = lK
af:
	Fn1867(m, cI)
	a = m.M
u:
	lT = ly + -1
	if lT != 0 {
		u = u + 32
		ly = lT
		goto dO
	}
dN:
	Ck = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Ck == 0 {
		goto aa
	}
	Fn1868(m, lw)
	a = m.M
	goto aa
d5:
	B7 = m.G0
	lr = 16
	bR = B7 - lr
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bR)
	B8 = Fn1273(m, 1060390, bR+8)
	a = m.M
	m.G0 = bR + lr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B8
	gf = b + 116
	ls = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	if lt == 0 {
		goto d6
	}
	lu = lt
	d0 = ls
d7:
	Fn1061(m, d0)
	a = m.M
	Fn1061(m, d0+16)
	a = m.M
	lv = lu + -1
	if lv != 0 {
		lu = lv
		d0 = d0 + 32
		goto d7
	}
d6:
	B9 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if B9 == 0 {
		goto d8
	}
	Fn1867(m, ls)
	a = m.M
d8:
	goto aa
d9:
	B5 = m.G0
	lq = 16
	bQ = B5 - lq
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1101901
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bQ)
	B6 = Fn1273(m, 1060410, bQ+8)
	a = m.M
	m.G0 = bQ + lq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B6
	goto aQ
ea:
	B4 = m.G0
	lp = 16
	ch = B4 - lp
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ch))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = base.I64_extend_i32_u(lp)<<32 | base.I64_extend_i32_u(ch)
	Fn92(m, 1050220, ch+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Fn34(m, 8, kU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	kU = f7 << 5
	kV = Fn1865(m, kU)
	a = m.M
	if kV == 0 {
		goto eb
	}
	kW = kV
	goto cE
cG:
	k9 = 255
	if dT&k9 == k9 {
		goto d5
	}
	BS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+167)) = BS
	wG = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+159)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = wI
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(dT)
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+167))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wJ
	BT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if BT == -1 {
		goto aa
	}
	wK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wM
	bP = b + 72
	gc = 0
	BU = m.G0
	dV = BU - 16
	m.G0 = dV
	la = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if la == gc {
		dY = gc
		goto a2
	}
	BV = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	lb = int32(uint32(dW-cF) >> 5)
	BW = base.B2i32(dW == cF)
	if dW == cF {
		goto ec
	}
	lc = lb
	dX = cF
ed:
	Fn1061(m, dX)
	a = m.M
	Fn1061(m, dX+16)
	a = m.M
	ld = lc + -1
	if ld != 0 {
		lc = ld
		dX = dX + 32
		goto ed
	}
ec:
	if BV == 0 {
		goto ee
	}
	Fn1867(m, la)
	a = m.M
ee:
	if dW == cF {
		dY = gc
		goto a2
	}
	le = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	*(*int32)(unsafe.Add(a, uint32(dV)+12)) = le
	BX = Fn1184(m, le+lb, dV+12, 1106512)
	a = m.M
	dY = BX
a2:
	BY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if BY == -1 {
		goto ef
	}
	Fn1061(m, bP)
	a = m.M
ef:
	m.G0 = dV + 16
	if dY == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	ad = b + 56
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gd < 0 {
		goto eg
	}
	lf = 21
eh:
	switch lf {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto v
	case 12:
		goto ei
	case 14:
		goto ej
	case 17, 19:
		goto ek
	case 20:
		goto el
	default:
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if lh == 0 {
		goto em
	}
	li = lh
	dZ = lg
en:
	Fn1061(m, dZ)
	a = m.M
	Fn1061(m, dZ+16)
	a = m.M
	lj = li + -1
	if lj != 0 {
		li = lj
		dZ = dZ + 32
		goto en
	}
em:
	if gd == 0 {
		goto v
	}
	cG = lg
ag:
	Fn1867(m, cG)
	a = m.M
v:
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	BR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = BR
	goto aQ
cI:
	wE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	BH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	BI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f9 != BI {
		goto a3
	}
	dU = b + 116
	BJ = m.G0
	bO = BJ - 16
	m.G0 = bO
	ga = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	BK = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	k8 = k7 << 1
	if uint32(ga) < uint32(k8) {
		goto eo
	}
	gb = ga
ep:
	Fn433(m, bO+ga, k7, BK, gb, 8, 32)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if BL != 1 {
		goto eq
	}
	BM = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	BN = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	Fn27(m, BM, BN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	k4 = 255
	if dT&k4 != k4 {
		goto d9
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k6 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k6
	if k5 == k6 {
		goto ea
	}
	BD = *(*int32)(unsafe.Add(a, uint32(kY)+8))
	*(*int32)(unsafe.Add(a, uint32(kX)+8)) = BD
	wD = *(*int64)(unsafe.Add(a, uint32(kY)))
	*(*int64)(unsafe.Add(a, uint32(kX))) = wD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k5
	Fn1274(m, b+128, b+152)
	a = m.M
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if BE != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
		BF = *(*int32)(unsafe.Add(a, uint32(b)+132))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = BF
		goto aQ
	}
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	dT = BG
	goto aZ
a3:
	BP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cg = BP + f9<<5
	wF = *(*int64)(unsafe.Add(a, uint32(kZ)))
	*(*int64)(unsafe.Add(a, uint32(cg)+4)) = wF
	*(*int32)(unsafe.Add(a, uint32(cg))) = k0
	BQ = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = BQ
	*(*int64)(unsafe.Add(a, uint32(cg)+24)) = wE
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = BH
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = k1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f9 + 1
	goto aZ
eo:
	gb = k8
	goto ep
eq:
	BO = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(dU))) = gb
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = BO
	m.G0 = bO + 16
	goto a3
el:
	ll = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lm = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if lm == 0 {
		goto er
	}
	ln = lm
	ge = ll
es:
	Fn1061(m, ge)
	a = m.M
	lo = ln + -1
	if lo != 0 {
		ln = lo
		ge = ge + 16
		goto es
	}
er:
	B3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if B3 == 0 {
		goto v
	}
	cG = ll
	goto ag
ek:
	lk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn1061(m, lk)
	a = m.M
	cG = lk
	goto ag
ej:
	B1 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if B1 == 0 {
		goto v
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cG = B2
	goto ag
ei:
	BZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if BZ == 0 {
		goto v
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cG = B0
	goto ag
eg:
	lf = gd ^ -2147483648
	goto eh
dU:
	lF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if lG == 0 {
		goto et
	}
	lH = lG
	gh = lF
eu:
	Fn1061(m, gh)
	a = m.M
	lI = lH + -1
	if lI != 0 {
		lH = lI
		gh = gh + 16
		goto eu
	}
et:
	Ce = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Ce == 0 {
		goto t
	}
	cH = lF
	goto ae
dT:
	lE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1061(m, lE)
	a = m.M
	cH = lE
	goto ae
dS:
	Cc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Cc == 0 {
		goto t
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cH = Cd
	goto ae
dR:
	Ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Ca == 0 {
		goto t
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cH = Cb
	goto ae
dP:
	lz = gg ^ -2147483648
	goto dQ
d2:
	lP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if lQ == 0 {
		goto ev
	}
	lR = lQ
	gj = lP
ew:
	Fn1061(m, gj)
	a = m.M
	lS = lR + -1
	if lS != 0 {
		lR = lS
		gj = gj + 16
		goto ew
	}
ev:
	Cj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if Cj == 0 {
		goto u
	}
	cI = lP
	goto af
d1:
	lO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Fn1061(m, lO)
	a = m.M
	cI = lO
	goto af
d0:
	Ch = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if Ch == 0 {
		goto u
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cI = Ci
	goto af
dZ:
	Cf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if Cf == 0 {
		goto u
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cI = Cg
	goto af
dX:
	lJ = gi ^ -2147483648
	goto dY
du:
	l5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l6 == 0 {
		goto ex
	}
	l7 = l6
	gm = l5
ey:
	Fn1061(m, gm)
	a = m.M
	l8 = l7 + -1
	if l8 != 0 {
		l7 = l8
		gm = gm + 16
		goto ey
	}
ex:
	Cp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Cp == 0 {
		goto q
	}
	cJ = l5
	goto ab
dt:
	l4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn1061(m, l4)
	a = m.M
	cJ = l4
	goto ab
ds:
	Cn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Cn == 0 {
		goto q
	}
	Co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cJ = Co
	goto ab
dr:
	Cl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Cl == 0 {
		goto q
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cJ = Cm
	goto ab
dp:
	lX = gl ^ -2147483648
	goto dq
dC:
	mf = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if mg == 0 {
		goto ez
	}
	mh = mg
	gp = mf
eA:
	Fn1061(m, gp)
	a = m.M
	mi = mh + -1
	if mi != 0 {
		mh = mi
		gp = gp + 16
		goto eA
	}
ez:
	Cu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if Cu == 0 {
		goto r
	}
	cK = mf
	goto ac
dB:
	me = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn1061(m, me)
	a = m.M
	cK = me
	goto ac
dA:
	Cs = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if Cs == 0 {
		goto r
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cK = Ct
	goto ac
dz:
	Cq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if Cq == 0 {
		goto r
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cK = Cr
	goto ac
dx:
	l9 = gn ^ -2147483648
	goto dy
dK:
	mq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if mr == 0 {
		goto eB
	}
	ms = mr
	gr = mq
eC:
	Fn1061(m, gr)
	a = m.M
	mt = ms + -1
	if mt != 0 {
		ms = mt
		gr = gr + 16
		goto eC
	}
eB:
	CB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if CB == 0 {
		goto s
	}
	cL = mq
	goto ad
dJ:
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn1061(m, mp)
	a = m.M
	cL = mp
	goto ad
dI:
	Cz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if Cz == 0 {
		goto s
	}
	CA = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cL = CA
	goto ad
dH:
	Cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if Cx == 0 {
		goto s
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cL = Cy
	goto ad
dF:
	mk = gq ^ -2147483648
	goto dG
cx:
	mC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if mD == 0 {
		goto eD
	}
	mE = mD
	gu = mC
eE:
	Fn1061(m, gu)
	a = m.M
	mF = mE + -1
	if mF != 0 {
		mE = mF
		gu = gu + 16
		goto eE
	}
eD:
	CI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if CI == 0 {
		goto n
	}
	cN = mC
	goto W
cw:
	mB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn1061(m, mB)
	a = m.M
	cN = mB
	goto W
cv:
	CG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if CG == 0 {
		goto n
	}
	CH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = CH
	goto W
cu:
	CE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if CE == 0 {
		goto n
	}
	CF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = CF
	goto W
cs:
	mw = gt ^ -2147483648
	goto ct
a4:
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z2
	goto cp
b0:
	d7 = bo ^ -2147483648
	goto b1
b:
	LM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if LM != -1 {
		goto a4
	}
	LN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = LN
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	if cU == cz {
		goto eF
	}
	y = cz
	vg = int32(uint32(cU-cz) >> 5)
eG:
	hO = *(*int32)(unsafe.Add(a, uint32(y)))
	if hO < 0 {
		goto eH
	}
	vh = 21
eI:
	switch vh {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto w
	case 12:
		goto eJ
	case 14:
		goto eK
	case 17, 19:
		goto eL
	case 20:
		goto eM
	default:
	}
	vi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if vj == 0 {
		goto eN
	}
	vk = vj
	fm = vi
eO:
	Fn1061(m, fm)
	a = m.M
	Fn1061(m, fm+16)
	a = m.M
	vl = vk + -1
	if vl != 0 {
		vk = vl
		fm = fm + 32
		goto eO
	}
eN:
	if hO == 0 {
		goto w
	}
	dB = vi
ai:
	Fn1867(m, dB)
	a = m.M
w:
	bl = y + 16
	hQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hQ < 0 {
		goto eP
	}
	vr = 21
eQ:
	switch vr {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto x
	case 12:
		goto eR
	case 14:
		goto eS
	case 17, 19:
		goto eT
	case 20:
		goto eU
	default:
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	vt = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if vt == 0 {
		goto eV
	}
	vu = vt
	fn = vs
eW:
	Fn1061(m, fn)
	a = m.M
	Fn1061(m, fn+16)
	a = m.M
	vv = vu + -1
	if vv != 0 {
		vu = vv
		fn = fn + 32
		goto eW
	}
eV:
	if hQ == 0 {
		goto x
	}
	dC = vs
aj:
	Fn1867(m, dC)
	a = m.M
x:
	vB = vg + -1
	if vB != 0 {
		y = y + 32
		vg = vB
		goto eG
	}
eF:
	if bo != 0 {
		Fn1868(m, ci)
		a = m.M
	}
	LG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if LG == -1 {
		goto b
	}
	bm = b + 72
	hS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hS < 0 {
		goto eX
	}
	vC = 21
eY:
	switch vC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto y
	case 12:
		goto eZ
	case 14:
		goto e0
	case 17, 19:
		goto e1
	case 20:
		goto e2
	default:
	}
	vD = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	vE = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if vE == 0 {
		goto e3
	}
	vF = vE
	fo = vD
e4:
	Fn1061(m, fo)
	a = m.M
	Fn1061(m, fo+16)
	a = m.M
	vG = vF + -1
	if vG != 0 {
		vF = vG
		fo = fo + 32
		goto e4
	}
e3:
	if hS == 0 {
		goto y
	}
	dD = vD
ak:
	Fn1867(m, dD)
	a = m.M
y:
	goto b
e5:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jb
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	ca = b + 72
	Lr = m.G0
	fh = Lr - 16
	m.G0 = fh
	vb = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if vb == fg {
		fk = fg
		goto a5
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(ca)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	vc = int32(uint32(fi-dA) >> 5)
	Lt = base.B2i32(fi == dA)
	if fi == dA {
		goto e6
	}
	vd = vc
	fj = dA
e7:
	Fn1061(m, fj)
	a = m.M
	Fn1061(m, fj+16)
	a = m.M
	ve = vd + -1
	if ve != 0 {
		vd = ve
		fj = fj + 32
		goto e7
	}
e6:
	if Ls == 0 {
		goto e8
	}
	Fn1867(m, vb)
	a = m.M
e8:
	if fi == dA {
		fk = fg
		goto a5
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	*(*int32)(unsafe.Add(a, uint32(fh)+12)) = vf
	Lu = Fn1184(m, vf+vc, fh+12, 1106512)
	a = m.M
	fk = Lu
a5:
	Lv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if Lv == -1 {
		goto e9
	}
	Fn1061(m, ca)
	a = m.M
e9:
	m.G0 = fh + 16
	if fk == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	goto b
a6:
	Lp = m.G0
	va = 16
	b9 = Lp - va
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b9))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(b9)
	Lq = Fn1273(m, 1060390, b9+8)
	a = m.M
	m.G0 = b9 + va
	cz = u9
	fl = Lq
	goto ah
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	if base.I32_wrap_i64(ja)&1 != 0 {
		goto e5
	}
	u9 = hN
	goto a6
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	uV = J + pp
	if uV == cy {
		goto fa
	}
	I = cy
	uW = int32(uint32(uV-cy) >> 4)
fb:
	hL = *(*int32)(unsafe.Add(a, uint32(I)))
	if hL < 0 {
		goto fc
	}
	uX = 21
fd:
	switch uX {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto z
	case 12:
		goto fe
	case 14:
		goto ff
	case 17, 19:
		goto fg
	case 20:
		goto fh
	default:
	}
	uY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uZ == 0 {
		goto fi
	}
	u0 = uZ
	ff = uY
fj:
	Fn1061(m, ff)
	a = m.M
	Fn1061(m, ff+16)
	a = m.M
	u1 = u0 + -1
	if u1 != 0 {
		u0 = u1
		ff = ff + 32
		goto fj
	}
fi:
	if hL == 0 {
		goto z
	}
	dz = uY
am:
	Fn1867(m, dz)
	a = m.M
z:
	u7 = uW + -1
	if u7 != 0 {
		I = I + 16
		uW = u7
		goto fb
	}
fa:
	if pq == 0 {
		goto b
	}
	Fn1868(m, J)
	a = m.M
	goto b
fk:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hB
	goto a4
aR:
	if cl == dv {
		goto fl
	}
	x = dv
	up = int32(uint32(cl-dv) >> 5)
fm:
	hF = *(*int32)(unsafe.Add(a, uint32(x)))
	if hF < 0 {
		goto fn
	}
	uq = 21
fo:
	switch uq {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto A
	case 12:
		goto fp
	case 14:
		goto fq
	case 17, 19:
		goto fr
	case 20:
		goto fs
	default:
	}
	ur = *(*int32)(unsafe.Add(a, uint32(x)+4))
	us = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if us == 0 {
		goto ft
	}
	ut = us
	fb = ur
fu:
	Fn1061(m, fb)
	a = m.M
	Fn1061(m, fb+16)
	a = m.M
	uu = ut + -1
	if uu != 0 {
		ut = uu
		fb = fb + 32
		goto fu
	}
ft:
	if hF == 0 {
		goto A
	}
	dw = ur
an:
	Fn1867(m, dw)
	a = m.M
A:
	bj = x + 16
	hH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if hH < 0 {
		goto fv
	}
	uA = 21
fw:
	switch uA {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto B
	case 12:
		goto fx
	case 14:
		goto fy
	case 17, 19:
		goto fz
	case 20:
		goto fA
	default:
	}
	uB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uC == 0 {
		goto fB
	}
	uD = uC
	fc = uB
fC:
	Fn1061(m, fc)
	a = m.M
	Fn1061(m, fc+16)
	a = m.M
	uE = uD + -1
	if uE != 0 {
		uD = uE
		fc = fc + 32
		goto fC
	}
fB:
	if hH == 0 {
		goto B
	}
	dx = uB
ao:
	Fn1867(m, dx)
	a = m.M
B:
	uK = up + -1
	if uK != 0 {
		x = x + 32
		up = uK
		goto fm
	}
fl:
	if bo != 0 {
		Fn1868(m, c5)
		a = m.M
	}
	Le = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if Le == -1 {
		goto b
	}
	bk = b + 176
	hJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if hJ < 0 {
		goto fD
	}
	uL = 21
fE:
	switch uL {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto C
	case 12:
		goto fF
	case 14:
		goto fG
	case 17, 19:
		goto fH
	case 20:
		goto fI
	default:
	}
	uM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uN == 0 {
		goto fJ
	}
	uO = uN
	fd = uM
fK:
	Fn1061(m, fd)
	a = m.M
	Fn1061(m, fd+16)
	a = m.M
	uP = uO + -1
	if uP != 0 {
		uO = uP
		fd = fd + 32
		goto fK
	}
fJ:
	if hJ == 0 {
		goto C
	}
	dy = uM
ap:
	Fn1867(m, dy)
	a = m.M
C:
	goto b
a8:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b8 = b + 176
	hE = 0
	KV = m.G0
	e6 = KV - 16
	m.G0 = e6
	ug = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if ug == hE {
		dt = hE
		goto a9
	}
	KW = *(*int32)(unsafe.Add(a, uint32(b8)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	uh = int32(uint32(e7-ds) >> 5)
	KX = base.B2i32(e7 == ds)
	if e7 == ds {
		goto fL
	}
	ui = uh
	e8 = ds
fM:
	Fn1061(m, e8)
	a = m.M
	Fn1061(m, e8+16)
	a = m.M
	uj = ui + -1
	if uj != 0 {
		ui = uj
		e8 = e8 + 32
		goto fM
	}
fL:
	if KW == 0 {
		goto fN
	}
	Fn1867(m, ug)
	a = m.M
fN:
	if e7 == ds {
		dt = hE
		goto a9
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	*(*int32)(unsafe.Add(a, uint32(e6)+12)) = uk
	KY = Fn1184(m, uk+uh, e6+12, 1106512)
	a = m.M
	dt = KY
a9:
	KZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if KZ == -1 {
		goto fO
	}
	Fn1061(m, b8)
	a = m.M
fO:
	m.G0 = e6 + 16
	if dt == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	if hB != 1 {
		c = dt
		goto a
	}
	if hC == 0 {
		goto fP
	}
	e9 = hD + 24
	ul = hC
fQ:
	fa = e9 + -16
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	um = 3
	if K0&um != um {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = 16843009
	K1 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int64)(unsafe.Add(a, uint32(fa))) = 72340172838076673
	du = K1 ^ 3
	un = *(*int32)(unsafe.Add(a, uint32(du)+12))
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = un + -1
	if un != 0 {
		goto ba
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(du)))
	if K2 != 0 {
		K3 = *(*int32)(unsafe.Add(a, uint32(du+4)))
		Fn1868(m, K3)
		a = m.M
	}
	Fn1868(m, du)
	a = m.M
ba:
	Fn1077(m, e9)
	a = m.M
	uo = ul + -1
	if uo != 0 {
		e9 = e9 + 64
		ul = uo
		goto fQ
	}
fP:
	if uf == 0 {
		goto b
	}
	Fn1868(m, hD)
	a = m.M
	goto b
bb:
	hA = b + 136
	t8 = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	t9 = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	if t9 == 0 {
		goto fR
	}
	ua = t9
	e4 = t8 + 24
fS:
	e5 = e4 + -16
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	ub = 3
	if KQ&ub != ub {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e5)+8)) = 16843009
	KR = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int64)(unsafe.Add(a, uint32(e5))) = 72340172838076673
	dr = KR ^ 3
	uc = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = uc + -1
	if uc != 0 {
		goto bc
	}
	KS = *(*int32)(unsafe.Add(a, uint32(dr)))
	if KS == 0 {
		goto fT
	}
	KT = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	Fn1867(m, KT)
	a = m.M
fT:
	Fn1867(m, dr)
	a = m.M
bc:
	Fn1077(m, e4)
	a = m.M
	ud = ua + -1
	if ud != 0 {
		ua = ud
		e4 = e4 + 64
		goto fS
	}
fR:
	KU = *(*int32)(unsafe.Add(a, uint32(hA)))
	if KU == 0 {
		goto fU
	}
	Fn1867(m, t8)
	a = m.M
fU:
	ue = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ue == -1 {
		dv = t7
		goto aR
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	hB = ue
	i9 = zZ
	goto a8
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e2
	t6 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	if e3 == t6 {
		dv = dq
		goto aR
	}
	t7 = dq
	goto bb
bd:
	KO = m.G0
	t5 = 16
	b7 = KO - t5
	m.G0 = b7
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(b7)
	KP = Fn1273(m, 1060390, b7+8)
	a = m.M
	m.G0 = b7 + t5
	dq = t3
	e2 = KP
	e3 = t4
	goto aq
be:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	dv = t2
	goto aR
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = tY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	if base.I32_wrap_i64(i8)&1 == 0 {
		t3 = e0
		t4 = e1
		goto bd
	}
	if e1 == -1 {
		goto fV
	}
	tZ = b + 48 | 4
	KL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(tZ)+8)) = KL
	zY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(tZ))) = zY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fO
	t0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t0
	hB = t0
	i9 = fO
	goto a8
b3:
	switch d7 {
	default:
	case 1:
		goto fW
	case 2:
		goto fX
	case 3:
		goto fY
	case 4:
		goto fZ
	case 5:
		goto f0
	case 6:
		goto f1
	case 7:
		goto f2
	case 8:
		goto f3
	case 9:
		goto f4
	case 10:
		goto f5
	case 11:
		goto f6
	case 12:
		goto f7
	case 13:
		goto f8
	case 14:
		goto f9
	case 15:
		goto ga
	case 16:
		goto gb
	case 17:
		goto gc
	case 18:
		goto gd
	case 19:
		goto ge
	case 20:
		goto gf
	case 21:
		goto gg
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	H4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(H4)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(H3)
	rc = b + 72
	H5 = m.G0
	rd = 48
	aX = H5 - rd
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = b + 223
	yY = *(*int64)(unsafe.Add(a, uint32(rc)+8))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(rc)))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = yZ
	iO = 32
	*(*int64)(unsafe.Add(a, uint32(aX)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iO)%64) | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iO)%64) | base.I64_extend_i32_u(aX+16)
	H6 = Fn1553(m, 1049437, aX+32)
	a = m.M
	m.G0 = aX + rd
	c = H6
	goto a
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck + 1
	q9 = ax + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q9
	ra = b + 48
	H1 = m.G0
	rb = 16
	eD = H1 - rb
	m.G0 = eD
	Fn1266(m, eD, ra)
	a = m.M
	H2 = Fn1556(m, eD, b+223, 1104344)
	a = m.M
	Fn1061(m, ra)
	a = m.M
	m.G0 = eD + rb
	cz = q9
	fl = H2
	goto ah
gi:
	H0 = m.G0
	q8 = 16
	cr = H0 - q8
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cr))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = base.I64_extend_i32_u(q8)<<32 | base.I64_extend_i32_u(cr)
	Fn92(m, 1050220, cr+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gj:
	HZ = m.G0
	q7 = 16
	cq = HZ - q7
	m.G0 = cq
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cq))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = base.I64_extend_i32_u(q7)<<32 | base.I64_extend_i32_u(cq)
	Fn92(m, 1050220, cq+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck + 1
	q5 = ax + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q5
	HX = m.G0
	q6 = 16
	bZ = HX - q6
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bZ)
	HY = Fn1273(m, 1060410, bZ+8)
	a = m.M
	m.G0 = bZ + q6
	cz = q5
	fl = HY
	goto ah
b2:
	el = b + 152 | 4
	switch d7 {
	default:
	case 1:
		goto gl
	case 2:
		goto gm
	case 3:
		goto gn
	case 4:
		goto gp
	case 5:
		goto gq
	case 6:
		goto gr
	case 7:
		goto gs
	case 8:
		goto gt
	case 9:
		goto gu
	case 10:
		goto gv
	case 11:
		goto gw
	case 12:
		goto gx
	case 13:
		goto gy
	case 14:
		goto gz
	case 15:
		goto gA
	case 16:
		goto gB
	case 17:
		goto gC
	case 18:
		goto gD
	case 19:
		goto gE
	case 20:
		goto gF
	case 21:
		goto gG
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	E1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(E1)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(E0)
	oH = b + 72
	E2 = m.G0
	oI = 48
	aB = E2 - oI
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = b + 223
	xO = *(*int64)(unsafe.Add(a, uint32(oH)+8))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(oH)))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = xP
	iu = 32
	*(*int64)(unsafe.Add(a, uint32(aB)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iu)%64) | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iu)%64) | base.I64_extend_i32_u(aB+16)
	E3 = Fn1553(m, 1049437, aB+32)
	a = m.M
	m.G0 = aB + oI
	c = E3
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	ci = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	n8 = n7 << 5
	cU = ci + n8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	if n7 == n6 {
		u9 = ci
		goto a6
	}
	n9 = 4
	cj = b + 48 | n9
	eg = b + 72 | n9
	ax = ci
	dE = 0
	ck = 0
	ft = fp
gH:
	eh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eh == -1 {
		goto gI
	}
	En = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = En
	xD = *(*int64)(unsafe.Add(a, uint32(ax+4)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(ax+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eh
	if eh < 0 {
		goto gJ
	}
	oa = 21
gK:
	switch oa + -1 {
	case 0:
		goto gL
	default:
		goto gh
	case 3:
		goto gM
	case 11:
		goto gN
	case 12:
		goto gO
	case 13:
		goto gP
	case 14:
		goto gQ
	}
cn:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nq = d9 << 4
	nr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d9 == 0 {
		nv = bH
		goto bg
	}
	gA = bH + 16
	ns = *(*int32)(unsafe.Add(a, uint32(bH)))
	if ns == -1 {
		nv = gA
		goto bg
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = DQ
	xw = *(*int64)(unsafe.Add(a, uint32(bH)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = xw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ns
	o = b + 8
	aw = b + 48
	cQ = 0
	DR = m.G0
	e = DR - 32
	m.G0 = e
	nt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if nt < cQ {
		goto gR
	}
	nu = 21
gS:
	switch nu + -1 {
	case 0:
		goto gT
	case 1:
		goto gU
	case 2:
		goto gV
	case 3:
		goto gW
	case 4:
		goto gX
	case 5:
		goto gY
	case 6:
		goto gZ
	case 7:
		goto g0
	default:
	}
	DS = Fn1179(m, aw, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = DS
g1:
	m.G0 = e + 32
	D1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D1 != 1 {
		goto g2
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ea = gA
	nx = D2
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	ny = bH + nq
	if ny == ea {
		goto g4
	}
	C = ea
	nz = int32(uint32(ny-ea) >> 4)
g5:
	gC = *(*int32)(unsafe.Add(a, uint32(C)))
	if gC < 0 {
		goto g6
	}
	nA = 21
g7:
	switch nA {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto D
	case 12:
		goto g8
	case 14:
		goto g9
	case 17, 19:
		goto ha
	case 20:
		goto hb
	default:
	}
	nB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if nC == 0 {
		goto hc
	}
	nD = nC
	eb = nB
hd:
	Fn1061(m, eb)
	a = m.M
	Fn1061(m, eb+16)
	a = m.M
	nE = nD + -1
	if nE != 0 {
		nD = nE
		eb = eb + 32
		goto hd
	}
hc:
	if gC == 0 {
		goto D
	}
	cR = nB
ar:
	Fn1867(m, cR)
	a = m.M
D:
	nK = nz + -1
	if nK != 0 {
		C = C + 16
		nz = nK
		goto g5
	}
g4:
	if nr == 0 {
		goto b
	}
	Fn1868(m, bH)
	a = m.M
	goto b
cm:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xu = *(*int64)(unsafe.Add(a, uint32(gz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xv
	no = b + 48
	DN = m.G0
	np = 32
	cP = DN - np
	m.G0 = cP
	DO = 9
	*(*uint8)(unsafe.Add(a, uint32(cP)+8)) = uint8(DO)
	DP = Fn1556(m, cP+8, cP+31, 1105136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(no))) = -1
	*(*int32)(unsafe.Add(a, uint32(no)+4)) = DP
	Fn1061(m, b+72)
	a = m.M
	m.G0 = cP + np
	Fn1868(m, gz)
	a = m.M
	goto b
cl:
	DK = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(DK)
	nm = b + 72
	DL = m.G0
	nn = 48
	av = DL - nn
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b + 223
	xs = *(*int64)(unsafe.Add(a, uint32(nm)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(nm)))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = xt
	iq = 32
	*(*int64)(unsafe.Add(a, uint32(av)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iq)%64) | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iq)%64) | base.I64_extend_i32_u(av+16)
	DM = Fn1553(m, 1049437, av+32)
	a = m.M
	m.G0 = av + nn
	c = DM
	goto a
ck:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xq = *(*int64)(unsafe.Add(a, uint32(gy)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(gy)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xr
	nj = b + 48
	DI = m.G0
	nk = 32
	cO = DI - nk
	m.G0 = cO
	nl = 8
	*(*uint8)(unsafe.Add(a, uint32(cO)+8)) = uint8(nl)
	DJ = Fn1556(m, cO+nl, cO+31, 1105136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nj))) = -1
	*(*int32)(unsafe.Add(a, uint32(nj)+4)) = DJ
	Fn1061(m, b+72)
	a = m.M
	m.G0 = cO + nk
	Fn1868(m, gy)
	a = m.M
	goto b
cj:
	ng = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ng)
	nh = b + 72
	DG = m.G0
	ni = 48
	au = DG - ni
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = b + 223
	xo = *(*int64)(unsafe.Add(a, uint32(nh)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(nh)))
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = xp
	ip = 32
	*(*int64)(unsafe.Add(a, uint32(au)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ip)%64) | base.I64_extend_i32_u(au+ng)
	*(*int64)(unsafe.Add(a, uint32(au)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ip)%64) | base.I64_extend_i32_u(au+16)
	DH = Fn1553(m, 1049437, au+32)
	a = m.M
	m.G0 = au + ni
	c = DH
	goto a
ci:
	xl = *(*int64)(unsafe.Add(a, uint32(b)+156))
	DD = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(DD)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = xl
	ne = b + 72
	DE = m.G0
	nf = 48
	at = DE - nf
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = b + 223
	xm = *(*int64)(unsafe.Add(a, uint32(ne)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(ne)))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = xn
	io = 32
	*(*int64)(unsafe.Add(a, uint32(at)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(io)%64) | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(io)%64) | base.I64_extend_i32_u(at+16)
	DF = Fn1553(m, 1049437, at+32)
	a = m.M
	m.G0 = at + nf
	c = DF
	goto a
ch:
	nc = b + 48
	gx = b + 152 | 4
	Dy = m.G0
	bT = Dy - 32
	m.G0 = bT
	nd = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	Dz = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = Dz
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = nd
	DA = 6
	*(*uint8)(unsafe.Add(a, uint32(bT)+8)) = uint8(DA)
	DB = Fn1556(m, bT+8, bT+31, 1105136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nc))) = -1
	*(*int32)(unsafe.Add(a, uint32(nc)+4)) = DB
	DC = *(*int32)(unsafe.Add(a, uint32(gx)))
	if DC == 0 {
		goto he
	}
	Fn1867(m, nd)
	a = m.M
he:
	m.G0 = bT + 32
	goto b
cg:
	xi = *(*int64)(unsafe.Add(a, uint32(b)+156))
	Dv = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Dv)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = xi
	na = b + 72
	Dw = m.G0
	nb = 48
	as = Dw - nb
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = b + 223
	xj = *(*int64)(unsafe.Add(a, uint32(na)+8))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(na)))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = xk
	in = 32
	*(*int64)(unsafe.Add(a, uint32(as)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(in)%64) | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(in)%64) | base.I64_extend_i32_u(as+16)
	Dx = Fn1553(m, 1049437, as+32)
	a = m.M
	m.G0 = as + nb
	c = Dx
	goto a
cf:
	m8 = b + 48
	gw = b + 152 | 4
	Dq = m.G0
	bS = Dq - 32
	m.G0 = bS
	m9 = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	Dr = *(*int32)(unsafe.Add(a, uint32(gw)+8))
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = Dr
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = m9
	Ds = 5
	*(*uint8)(unsafe.Add(a, uint32(bS)+8)) = uint8(Ds)
	Dt = Fn1556(m, bS+8, bS+31, 1105136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m8))) = -1
	*(*int32)(unsafe.Add(a, uint32(m8)+4)) = Dt
	Du = *(*int32)(unsafe.Add(a, uint32(gw)))
	if Du == 0 {
		goto hf
	}
	Fn1867(m, m9)
	a = m.M
hf:
	m.G0 = bS + 32
	goto b
ce:
	m4 = b + 48
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Dj = m.G0
	d = Dj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	if uint32(bG) < 128 {
		goto hg
	}
	gv = bG&63 | -128
	m5 = int32(uint32(bG) >> 6)
	if 2048 <= uint32(bG) {
		goto hh
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(gv)
	Dk = m5 | 192
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(Dk)
	d8 = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d8
	Do = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Do)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 4
	Dp = Fn1556(m, d+8, d+31, 1105136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(m4))) = -1
	*(*int32)(unsafe.Add(a, uint32(m4)+4)) = Dp
	m.G0 = d + 32
	goto b
cd:
	LT = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Dg = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Dg)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = LT
	m2 = b + 72
	Dh = m.G0
	m3 = 48
	ar = Dh - m3
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = b + 223
	xg = *(*int64)(unsafe.Add(a, uint32(m2)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(m2)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = xh
	im = 32
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(im)%64) | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(im)%64) | base.I64_extend_i32_u(ar+16)
	Di = Fn1553(m, 1049437, ar+32)
	a = m.M
	m.G0 = ar + m3
	c = Di
	goto a
cc:
	LP = *(*float32)(unsafe.Add(a, uint32(b)+156))
	Dd = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Dd)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_promote_f32(LP)
	m0 = b + 72
	De = m.G0
	m1 = 48
	aq = De - m1
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = b + 223
	xe = *(*int64)(unsafe.Add(a, uint32(m0)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(m0)))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = xf
	il = 32
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(il)%64) | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(il)%64) | base.I64_extend_i32_u(aq+16)
	Df = Fn1553(m, 1049437, aq+32)
	a = m.M
	m.G0 = aq + m1
	c = Df
	goto a
cb:
	xb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Da = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Da)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xb
	mY = b + 72
	Db = m.G0
	mZ = 48
	ap = Db - mZ
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = b + 223
	xc = *(*int64)(unsafe.Add(a, uint32(mY)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(mY)))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = xd
	ik = 32
	*(*int64)(unsafe.Add(a, uint32(ap)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ik)%64) | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ik)%64) | base.I64_extend_i32_u(ap+16)
	Dc = Fn1553(m, 1049437, ap+32)
	a = m.M
	m.G0 = ap + mZ
	c = Dc
	goto a
ca:
	w8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+156)))
	C7 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(C7)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w8
	mW = b + 72
	C8 = m.G0
	mX = 48
	ao = C8 - mX
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = b + 223
	w9 = *(*int64)(unsafe.Add(a, uint32(mW)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(mW)))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = xa
	ij = 32
	*(*int64)(unsafe.Add(a, uint32(ao)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ij)%64) | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ij)%64) | base.I64_extend_i32_u(ao+16)
	C9 = Fn1553(m, 1049437, ao+32)
	a = m.M
	m.G0 = ao + mX
	c = C9
	goto a
b9:
	w5 = int64(*(*int16)(unsafe.Add(a, uint32(b)+156)))
	C4 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(C4)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w5
	mU = b + 72
	C5 = m.G0
	mV = 48
	an = C5 - mV
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b + 223
	w6 = *(*int64)(unsafe.Add(a, uint32(mU)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(mU)))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = w7
	ii = 32
	*(*int64)(unsafe.Add(a, uint32(an)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ii)%64) | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ii)%64) | base.I64_extend_i32_u(an+16)
	C6 = Fn1553(m, 1049437, an+32)
	a = m.M
	m.G0 = an + mV
	c = C6
	goto a
b8:
	w2 = int64(*(*int8)(unsafe.Add(a, uint32(b)+156)))
	C1 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(C1)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w2
	mS = b + 72
	C2 = m.G0
	mT = 48
	am = C2 - mT
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b + 223
	w3 = *(*int64)(unsafe.Add(a, uint32(mS)+8))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(mS)))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = w4
	ih = 32
	*(*int64)(unsafe.Add(a, uint32(am)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ih)%64) | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ih)%64) | base.I64_extend_i32_u(am+16)
	C3 = Fn1553(m, 1049437, am+32)
	a = m.M
	m.G0 = am + mT
	c = C3
	goto a
b7:
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	CY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(CY)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wZ
	mQ = b + 72
	CZ = m.G0
	mR = 48
	al = CZ - mR
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = b + 223
	w0 = *(*int64)(unsafe.Add(a, uint32(mQ)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(mQ)))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = w1
	ig = 32
	*(*int64)(unsafe.Add(a, uint32(al)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ig)%64) | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ig)%64) | base.I64_extend_i32_u(al+16)
	C0 = Fn1553(m, 1049437, al+32)
	a = m.M
	m.G0 = al + mR
	c = C0
	goto a
b6:
	wW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	CV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(CV)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wW
	mO = b + 72
	CW = m.G0
	mP = 48
	ak = CW - mP
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b + 223
	wX = *(*int64)(unsafe.Add(a, uint32(mO)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(mO)))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = wY
	ie = 32
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ie)%64) | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ie)%64) | base.I64_extend_i32_u(ak+16)
	CX = Fn1553(m, 1049437, ak+32)
	a = m.M
	m.G0 = ak + mP
	c = CX
	goto a
b5:
	wT = int64(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	CS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(CS)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wT
	mM = b + 72
	CT = m.G0
	mN = 48
	aj = CT - mN
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = b + 223
	wU = *(*int64)(unsafe.Add(a, uint32(mM)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(mM)))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = wV
	id = 32
	*(*int64)(unsafe.Add(a, uint32(aj)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(id)%64) | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(id)%64) | base.I64_extend_i32_u(aj+16)
	CU = Fn1553(m, 1049437, aj+32)
	a = m.M
	m.G0 = aj + mN
	c = CU
	goto a
b4:
	wQ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	CP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(CP)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wQ
	mK = b + 72
	CQ = m.G0
	mL = 48
	ai = CQ - mL
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 1105136
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b + 223
	wR = *(*int64)(unsafe.Add(a, uint32(mK)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(mK)))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = wS
	ic = 32
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ic)%64) | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ic)%64) | base.I64_extend_i32_u(ai+16)
	CR = Fn1553(m, 1049437, ai+32)
	a = m.M
	m.G0 = ai + mL
	c = CR
	goto a
hg:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bG)
	d8 = 1
	goto aS
hh:
	m6 = int32(uint32(bG) >> 12)
	m7 = m5&63 | -128
	if !(65535 < uint32(bG)) {
		*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(gv)
		*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(m7)
		Dl = m6 | 224
		*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(Dl)
		d8 = 3
		goto aS
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(m7)
	Dm = m6&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(Dm)
	Dn = int32(uint32(bG)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(Dn)
	d8 = 4
	goto aS
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	is = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	xB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xC
	nL = int32(uint32(nq+-16) >> 4)
	if d9 == 1 {
		goto hi
	}
	D = gA
	nM = nL
hj:
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	if gE < 0 {
		goto hk
	}
	nN = 21
hl:
	switch nN {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto E
	case 12:
		goto hm
	case 14:
		goto hn
	case 17, 19:
		goto ho
	case 20:
		goto hp
	default:
	}
	nO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if nP == 0 {
		goto hq
	}
	nQ = nP
	ec = nO
hr:
	Fn1061(m, ec)
	a = m.M
	Fn1061(m, ec+16)
	a = m.M
	nR = nQ + -1
	if nR != 0 {
		nQ = nR
		ec = ec + 32
		goto hr
	}
hq:
	if gE == 0 {
		goto E
	}
	cS = nO
as:
	Fn1867(m, cS)
	a = m.M
E:
	nX = nM + -1
	if nX != 0 {
		D = D + 16
		nM = nX
		goto hj
	}
hi:
	if nr != 0 {
		Fn1868(m, bH)
		a = m.M
	}
	if d9 == 1 {
		goto b
	}
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	nY = 8
	Ef = m.G0
	nZ = 32
	bq = Ef - nZ
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = b + nY
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = nL + gG
	it = 32
	*(*int64)(unsafe.Add(a, uint32(bq)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(it)%64) | base.I64_extend_i32_u(bq+nY)
	*(*int64)(unsafe.Add(a, uint32(bq)+16)) = base.I64_extend_i32_u(gG)<<(uint(it)%64) | base.I64_extend_i32_u(bq+4)
	Eg = Fn1273(m, 1049375, bq+16)
	a = m.M
	m.G0 = bq + nZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Eg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	ed = b + 72
	Eh = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Eh != 1 {
		goto bh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	n1 = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	if n1 == 0 {
		goto hs
	}
	n2 = n1
	ee = n0 + 24
ht:
	ef = ee + -16
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	n3 = 3
	if Ei&n3 != n3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+8)) = 16843009
	Ej = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int64)(unsafe.Add(a, uint32(ef))) = 72340172838076673
	cT = Ej ^ 3
	n4 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = n4 + -1
	if n4 != 0 {
		goto bi
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(cT)))
	if Ek == 0 {
		goto hu
	}
	El = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	Fn1867(m, El)
	a = m.M
hu:
	Fn1867(m, cT)
	a = m.M
bi:
	Fn1077(m, ee)
	a = m.M
	n5 = n2 + -1
	if n5 != 0 {
		n2 = n5
		ee = ee + 64
		goto ht
	}
hs:
	Em = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if Em == 0 {
		goto bh
	}
	Fn1867(m, n0)
	a = m.M
bh:
	goto b
bg:
	D3 = m.G0
	nw = 32
	bp = D3 - nw
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = 1103436
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 0
	ir = 32
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ir)%64) | base.I64_extend_i32_u(bp+8)
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ir)%64) | base.I64_extend_i32_u(bp+4)
	D4 = Fn1273(m, 1049375, bp+16)
	a = m.M
	m.G0 = bp + nw
	ea = nv
	nx = D4
	goto g3
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	Fn1061(m, aw)
	a = m.M
	goto g1
at:
	bx = 0
	goto f
g0:
	fs = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if -1 < fs {
		goto hv
	}
	DZ = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(DZ)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fs
	D0 = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D0
	bx = 1
	goto f
gZ:
	gB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if -1 < gB {
		goto hw
	}
	DX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(DX)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(gB)
	DY = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = DY
	bx = 1
	goto f
gY:
	fr = int64(*(*int16)(unsafe.Add(a, uint32(aw)+4)))
	if -1 < fr {
		goto hx
	}
	DV = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(DV)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fr
	DW = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = DW
	bx = 1
	goto f
gX:
	fq = int64(*(*int8)(unsafe.Add(a, uint32(aw)+4)))
	if -1 < fq {
		goto hy
	}
	DT = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(DT)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fq
	DU = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = DU
	bx = 1
	goto f
gW:
	xA = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = xA
	bx = cQ
	goto f
gV:
	xz = int64(*(*uint32)(unsafe.Add(a, uint32(aw)+4)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = xz
	bx = cQ
	goto f
gU:
	xy = int64(*(*uint16)(unsafe.Add(a, uint32(aw)+4)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = xy
	bx = cQ
	goto f
gT:
	xx = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = xx
	bx = cQ
	goto f
gR:
	nu = nt ^ -2147483648
	goto gS
hy:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fq
	goto at
hx:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fr
	goto at
hw:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(gB)
	goto at
hv:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fs
	goto at
hb:
	nG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if nH == 0 {
		goto hz
	}
	nI = nH
	gD = nG
hA:
	Fn1061(m, gD)
	a = m.M
	nJ = nI + -1
	if nJ != 0 {
		nI = nJ
		gD = gD + 16
		goto hA
	}
hz:
	D9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D9 == 0 {
		goto D
	}
	cR = nG
	goto ar
ha:
	nF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn1061(m, nF)
	a = m.M
	cR = nF
	goto ar
g9:
	D7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D7 == 0 {
		goto D
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cR = D8
	goto ar
g8:
	D5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D5 == 0 {
		goto D
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cR = D6
	goto ar
g6:
	nA = gC ^ -2147483648
	goto g7
hp:
	nT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if nU == 0 {
		goto hB
	}
	nV = nU
	gF = nT
hC:
	Fn1061(m, gF)
	a = m.M
	nW = nV + -1
	if nW != 0 {
		nV = nW
		gF = gF + 16
		goto hC
	}
hB:
	Ee = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Ee == 0 {
		goto E
	}
	cS = nT
	goto as
ho:
	nS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn1061(m, nS)
	a = m.M
	cS = nS
	goto as
hn:
	Ec = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Ec == 0 {
		goto E
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = Ed
	goto as
hm:
	Ea = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Ea == 0 {
		goto E
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = Eb
	goto as
hk:
	nN = gE ^ -2147483648
	goto hl
hD:
	hN = cU
	ja = fx
	u8 = int32(uint32(n8+-32)>>5) + 1
	jb = fy
	goto a7
bj:
	oG = ax + 32
	if oG != cU {
		ax = oG
		dE = fx
		ck = ck + 1
		ft = fy
		goto gH
	}
	goto hD
hE:
	if dE != 0 {
		goto gk
	}
	oB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oC = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oC
	if oB == oC {
		goto gj
	}
	EN = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = EN
	xI = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = xI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oB
	p = b + 8
	aA = b + 48
	cY = 0
	EO = m.G0
	f = EO - 32
	m.G0 = f
	oD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if oD < cY {
		goto hF
	}
	oE = 21
hG:
	switch oE + -1 {
	case 0:
		goto hH
	case 1:
		goto hI
	case 2:
		goto hJ
	case 3:
		goto hK
	case 4:
		goto hL
	case 5:
		goto hM
	case 6:
		goto hN
	case 7:
		goto hO
	default:
	}
	EP = Fn1179(m, aA, f+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = EP
hP:
	m.G0 = f + 32
	EY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if EY == 0 {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck + 1
	oF = ax + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oF
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cz = oF
	fl = EZ
	goto ah
gI:
	hN = ax + 32
	ja = dE
	u8 = ck
	jb = ft
	goto a7
F:
	if cW == 0 {
		goto hE
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oq = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oq
	if op == oq {
		goto gi
	}
	EH = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = EH
	xH = *(*int64)(unsafe.Add(a, uint32(eg)))
	*(*int64)(unsafe.Add(a, uint32(cj))) = xH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = op
	az = b + 48
	gL = *(*int32)(unsafe.Add(a, uint32(az)))
	if gL < 0 {
		goto hR
	}
	or = 21
hS:
	switch or {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto G
	case 12:
		goto hT
	case 14:
		goto hU
	case 17, 19:
		goto hV
	case 20:
		goto hW
	default:
	}
	os = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if ot == 0 {
		goto hX
	}
	ou = ot
	ek = os
hY:
	Fn1061(m, ek)
	a = m.M
	Fn1061(m, ek+16)
	a = m.M
	ov = ou + -1
	if ov != 0 {
		ou = ov
		ek = ek + 32
		goto hY
	}
hX:
	if gL == 0 {
		goto G
	}
	cX = os
au:
	Fn1867(m, cX)
	a = m.M
G:
	fx = dE
	fy = ft
	goto bj
l:
	ay = b + 48
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gJ < 0 {
		goto hZ
	}
	of = 21
h0:
	switch of {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto H
	case 12:
		goto h1
	case 14:
		goto h2
	case 17, 19:
		goto h3
	case 20:
		goto h4
	default:
	}
	og = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if oh == 0 {
		goto h5
	}
	oi = oh
	ej = og
h6:
	Fn1061(m, ej)
	a = m.M
	Fn1061(m, ej+16)
	a = m.M
	oj = oi + -1
	if oj != 0 {
		oi = oj
		ej = ej + 32
		goto h6
	}
h5:
	if gJ == 0 {
		goto H
	}
	cV = og
av:
	Fn1867(m, cV)
	a = m.M
H:
	cW = bU
	goto F
gQ:
	od = 1
	Ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ez != 2 {
		bU = od
		goto l
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	if EA != 105 {
		bU = od
		goto l
	}
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(oe)+1)))
	bU = base.B2i32(EB != 100)
	goto l
gP:
	oc = 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Ev != 2 {
		ei = oc
		goto bk
	}
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if Ew != 105 {
		ei = oc
		goto bk
	}
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+1)))
	ei = base.B2i32(Ex != 100)
bk:
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Ey == 0 {
		cW = ei
		goto F
	}
	Fn1868(m, gI)
	a = m.M
	cW = ei
	goto F
gO:
	Es = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Es != 2 {
		bU = 1
		goto l
	}
	Et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et))))
	bU = base.B2i32(Eu != 25705)
	goto l
gN:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Ep != 2 {
		gH = 1
		goto h7
	}
	Eq = int32(*(*uint16)(unsafe.Add(a, uint32(ob))))
	gH = base.B2i32(Eq != 25705)
h7:
	Er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Er == 0 {
		cW = gH
		goto F
	}
	Fn1868(m, ob)
	a = m.M
	cW = gH
	goto F
gM:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bU = base.B2i32(xG != 0)
	goto l
gL:
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	bU = base.B2i32(Eo != 0)
	goto l
gJ:
	oa = eh ^ -2147483648
	goto gK
h4:
	ol = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	om = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if om == 0 {
		goto h8
	}
	on = om
	gK = ol
h9:
	Fn1061(m, gK)
	a = m.M
	oo = on + -1
	if oo != 0 {
		on = oo
		gK = gK + 16
		goto h9
	}
h8:
	EG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if EG == 0 {
		goto H
	}
	cV = ol
	goto av
h3:
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Fn1061(m, ok)
	a = m.M
	cV = ok
	goto av
h2:
	EE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if EE == 0 {
		goto H
	}
	EF = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cV = EF
	goto av
h1:
	EC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if EC == 0 {
		goto H
	}
	ED = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cV = ED
	goto av
hZ:
	of = gJ ^ -2147483648
	goto h0
hW:
	ox = *(*int32)(unsafe.Add(a, uint32(az)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if oy == 0 {
		goto ia
	}
	oz = oy
	gM = ox
ib:
	Fn1061(m, gM)
	a = m.M
	oA = oz + -1
	if oA != 0 {
		oz = oA
		gM = gM + 16
		goto ib
	}
ia:
	EM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if EM == 0 {
		goto G
	}
	cX = ox
	goto au
hV:
	ow = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Fn1061(m, ow)
	a = m.M
	cX = ow
	goto au
hU:
	EK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if EK == 0 {
		goto G
	}
	EL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cX = EL
	goto au
hT:
	EI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if EI == 0 {
		goto G
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cX = EJ
	goto au
hR:
	or = gL ^ -2147483648
	goto hS
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	Fn1061(m, aA)
	a = m.M
	goto hP
aw:
	by = 0
	goto g
hO:
	fw = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if -1 < fw {
		goto ic
	}
	EW = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(EW)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fw
	EX = Fn1573(m, f+8, f+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = EX
	by = 1
	goto g
hN:
	gN = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if -1 < gN {
		goto id
	}
	EU = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(EU)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_s(gN)
	EV = Fn1573(m, f+8, f+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = EV
	by = 1
	goto g
hM:
	fv = int64(*(*int16)(unsafe.Add(a, uint32(aA)+4)))
	if -1 < fv {
		goto ie
	}
	ES = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ES)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fv
	ET = Fn1573(m, f+8, f+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ET
	by = 1
	goto g
hL:
	fu = int64(*(*int8)(unsafe.Add(a, uint32(aA)+4)))
	if -1 < fu {
		goto ig
	}
	EQ = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(EQ)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fu
	ER = Fn1573(m, f+8, f+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ER
	by = 1
	goto g
hK:
	xM = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = xM
	by = cY
	goto g
hJ:
	xL = int64(*(*uint32)(unsafe.Add(a, uint32(aA)+4)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = xL
	by = cY
	goto g
hI:
	xK = int64(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = xK
	by = cY
	goto g
hH:
	xJ = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = xJ
	by = cY
	goto g
hF:
	oE = oD ^ -2147483648
	goto hG
ig:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fu
	goto aw
ie:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fv
	goto aw
id:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(gN)
	goto aw
ic:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fw
	goto aw
hQ:
	xN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fx = 1
	fy = xN
	goto bj
bl:
	HV = m.G0
	q4 = 32
	bt = HV - q4
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = 1103776
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 0
	iN = 32
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(iN)%64) | base.I64_extend_i32_u(bt+8)
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(iN)%64) | base.I64_extend_i32_u(bt+4)
	HW = Fn1273(m, 1049375, bt+16)
	a = m.M
	m.G0 = bt + q4
	cy = q3
	fe = HW
	goto al
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bo
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = -1
	pW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	pX = pW << 5
	cl = c5 + pX
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	if pW != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
	pY = -1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pY
	t3 = cl
	t4 = pY
	goto bd
gF:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	pp = c1 << 4
	pq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c1 == 0 {
		q3 = J
		goto bl
	}
	gT = J + 16
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	if pr == -1 {
		q3 = gT
		goto bl
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F7
	yy = *(*int64)(unsafe.Add(a, uint32(J)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = yy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pr
	q = b + 8
	aQ = b + 48
	c2 = 0
	F8 = m.G0
	h = F8 - 32
	m.G0 = h
	ps = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ps < c2 {
		goto ii
	}
	pt = 21
ij:
	switch pt + -1 {
	case 0:
		goto ik
	case 1:
		goto il
	case 2:
		goto im
	case 3:
		goto in
	case 4:
		goto io
	case 5:
		goto ip
	case 6:
		goto iq
	case 7:
		goto ir
	default:
	}
	F9 = Fn1179(m, aQ, h+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F9
is:
	m.G0 = h + 32
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Gi != 1 {
		goto it
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cy = gT
	fe = Gj
	goto al
gE:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	yw = *(*int64)(unsafe.Add(a, uint32(gS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(gS)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yx
	pn = b + 48
	F4 = m.G0
	po = 32
	c0 = F4 - po
	m.G0 = c0
	F5 = 9
	*(*uint8)(unsafe.Add(a, uint32(c0)+8)) = uint8(F5)
	F6 = Fn1556(m, c0+8, c0+31, 1105168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pn))) = -1
	*(*int32)(unsafe.Add(a, uint32(pn)+4)) = F6
	Fn1061(m, b+72)
	a = m.M
	m.G0 = c0 + po
	Fn1868(m, gS)
	a = m.M
	goto b
gD:
	F1 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(F1)
	pl = b + 72
	F2 = m.G0
	pm = 48
	aP = F2 - pm
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b + 223
	yu = *(*int64)(unsafe.Add(a, uint32(pl)+8))
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(pl)))
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = yv
	iI = 32
	*(*int64)(unsafe.Add(a, uint32(aP)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iI)%64) | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iI)%64) | base.I64_extend_i32_u(aP+16)
	F3 = Fn1553(m, 1049437, aP+32)
	a = m.M
	m.G0 = aP + pm
	c = F3
	goto a
gC:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ys = *(*int64)(unsafe.Add(a, uint32(gR)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yt
	pi = b + 48
	FZ = m.G0
	pj = 32
	cZ = FZ - pj
	m.G0 = cZ
	pk = 8
	*(*uint8)(unsafe.Add(a, uint32(cZ)+8)) = uint8(pk)
	F0 = Fn1556(m, cZ+pk, cZ+31, 1105168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pi))) = -1
	*(*int32)(unsafe.Add(a, uint32(pi)+4)) = F0
	Fn1061(m, b+72)
	a = m.M
	m.G0 = cZ + pj
	Fn1868(m, gR)
	a = m.M
	goto b
gB:
	pf = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(pf)
	pg = b + 72
	FX = m.G0
	ph = 48
	aO = FX - ph
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = b + 223
	yq = *(*int64)(unsafe.Add(a, uint32(pg)+8))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(pg)))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = yr
	iH = 32
	*(*int64)(unsafe.Add(a, uint32(aO)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iH)%64) | base.I64_extend_i32_u(aO+pf)
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iH)%64) | base.I64_extend_i32_u(aO+16)
	FY = Fn1553(m, 1049437, aO+32)
	a = m.M
	m.G0 = aO + ph
	c = FY
	goto a
gA:
	yn = *(*int64)(unsafe.Add(a, uint32(b)+156))
	FU = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(FU)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = yn
	pd = b + 72
	FV = m.G0
	pe = 48
	aN = FV - pe
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b + 223
	yo = *(*int64)(unsafe.Add(a, uint32(pd)+8))
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = yo
	yp = *(*int64)(unsafe.Add(a, uint32(pd)))
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = yp
	iG = 32
	*(*int64)(unsafe.Add(a, uint32(aN)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iG)%64) | base.I64_extend_i32_u(aN+8)
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iG)%64) | base.I64_extend_i32_u(aN+16)
	FW = Fn1553(m, 1049437, aN+32)
	a = m.M
	m.G0 = aN + pe
	c = FW
	goto a
gz:
	FO = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = FO
	ym = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ym
	pb = b + 48
	gQ = b + 72
	FP = m.G0
	bW = FP - 32
	m.G0 = bW
	pc = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	FQ = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = FQ
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = pc
	FR = 6
	*(*uint8)(unsafe.Add(a, uint32(bW)+8)) = uint8(FR)
	FS = Fn1556(m, bW+8, bW+31, 1105168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pb))) = -1
	*(*int32)(unsafe.Add(a, uint32(pb)+4)) = FS
	FT = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if FT == 0 {
		goto iu
	}
	Fn1867(m, pc)
	a = m.M
iu:
	m.G0 = bW + 32
	goto b
gy:
	yj = *(*int64)(unsafe.Add(a, uint32(b)+156))
	FL = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(FL)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = yj
	o9 = b + 72
	FM = m.G0
	pa = 48
	aM = FM - pa
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = b + 223
	yk = *(*int64)(unsafe.Add(a, uint32(o9)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(o9)))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = yl
	iF = 32
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iF)%64) | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iF)%64) | base.I64_extend_i32_u(aM+16)
	FN = Fn1553(m, 1049437, aM+32)
	a = m.M
	m.G0 = aM + pa
	c = FN
	goto a
gx:
	FF = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = FF
	yi = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yi
	o7 = b + 48
	gP = b + 72
	FG = m.G0
	bV = FG - 32
	m.G0 = bV
	o8 = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = FH
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = o8
	FI = 5
	*(*uint8)(unsafe.Add(a, uint32(bV)+8)) = uint8(FI)
	FJ = Fn1556(m, bV+8, bV+31, 1105168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o7))) = -1
	*(*int32)(unsafe.Add(a, uint32(o7)+4)) = FJ
	FK = *(*int32)(unsafe.Add(a, uint32(gP)))
	if FK == 0 {
		goto iv
	}
	Fn1867(m, o8)
	a = m.M
iv:
	m.G0 = bV + 32
	goto b
gw:
	o3 = b + 48
	bI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fy = m.G0
	g = Fy - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	if uint32(bI) < 128 {
		goto iw
	}
	gO = bI&63 | -128
	o4 = int32(uint32(bI) >> 6)
	if 2048 <= uint32(bI) {
		goto ix
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(gO)
	Fz = o4 | 192
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(Fz)
	em = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = em
	FD = 5
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(FD)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	FE = Fn1556(m, g+8, g+31, 1105168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o3))) = -1
	*(*int32)(unsafe.Add(a, uint32(o3)+4)) = FE
	m.G0 = g + 32
	goto b
gv:
	LU = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Fv = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fv)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = LU
	o1 = b + 72
	Fw = m.G0
	o2 = 48
	aL = Fw - o2
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = b + 223
	yg = *(*int64)(unsafe.Add(a, uint32(o1)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(o1)))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = yh
	iE = 32
	*(*int64)(unsafe.Add(a, uint32(aL)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iE)%64) | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iE)%64) | base.I64_extend_i32_u(aL+16)
	Fx = Fn1553(m, 1049437, aL+32)
	a = m.M
	m.G0 = aL + o2
	c = Fx
	goto a
gu:
	LQ = *(*float32)(unsafe.Add(a, uint32(b)+156))
	Fs = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fs)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_promote_f32(LQ)
	oZ = b + 72
	Ft = m.G0
	o0 = 48
	aK = Ft - o0
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = b + 223
	ye = *(*int64)(unsafe.Add(a, uint32(oZ)+8))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(oZ)))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = yf
	iD = 32
	*(*int64)(unsafe.Add(a, uint32(aK)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iD)%64) | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iD)%64) | base.I64_extend_i32_u(aK+16)
	Fu = Fn1553(m, 1049437, aK+32)
	a = m.M
	m.G0 = aK + o0
	c = Fu
	goto a
gt:
	yb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Fp = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fp)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yb
	oX = b + 72
	Fq = m.G0
	oY = 48
	aJ = Fq - oY
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = b + 223
	yc = *(*int64)(unsafe.Add(a, uint32(oX)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(oX)))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = yd
	iC = 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iC)%64) | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iC)%64) | base.I64_extend_i32_u(aJ+16)
	Fr = Fn1553(m, 1049437, aJ+32)
	a = m.M
	m.G0 = aJ + oY
	c = Fr
	goto a
gs:
	x8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+156)))
	Fm = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fm)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x8
	oV = b + 72
	Fn = m.G0
	oW = 48
	aI = Fn - oW
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = b + 223
	x9 = *(*int64)(unsafe.Add(a, uint32(oV)+8))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = x9
	ya = *(*int64)(unsafe.Add(a, uint32(oV)))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = ya
	iB = 32
	*(*int64)(unsafe.Add(a, uint32(aI)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iB)%64) | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iB)%64) | base.I64_extend_i32_u(aI+16)
	Fo = Fn1553(m, 1049437, aI+32)
	a = m.M
	m.G0 = aI + oW
	c = Fo
	goto a
gr:
	x5 = int64(*(*int16)(unsafe.Add(a, uint32(b)+156)))
	Fj = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fj)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x5
	oT = b + 72
	Fk = m.G0
	oU = 48
	aH = Fk - oU
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = b + 223
	x6 = *(*int64)(unsafe.Add(a, uint32(oT)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(oT)))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = x7
	iA = 32
	*(*int64)(unsafe.Add(a, uint32(aH)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iA)%64) | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iA)%64) | base.I64_extend_i32_u(aH+16)
	Fl = Fn1553(m, 1049437, aH+32)
	a = m.M
	m.G0 = aH + oU
	c = Fl
	goto a
gq:
	x2 = int64(*(*int8)(unsafe.Add(a, uint32(b)+156)))
	Fg = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fg)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x2
	oR = b + 72
	Fh = m.G0
	oS = 48
	aG = Fh - oS
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = b + 223
	x3 = *(*int64)(unsafe.Add(a, uint32(oR)+8))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(oR)))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = x4
	iz = 32
	*(*int64)(unsafe.Add(a, uint32(aG)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iz)%64) | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iz)%64) | base.I64_extend_i32_u(aG+16)
	Fi = Fn1553(m, 1049437, aG+32)
	a = m.M
	m.G0 = aG + oS
	c = Fi
	goto a
gp:
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Fd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fd)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xZ
	oP = b + 72
	Fe = m.G0
	oQ = 48
	aF = Fe - oQ
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = b + 223
	x0 = *(*int64)(unsafe.Add(a, uint32(oP)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(oP)))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = x1
	iy = 32
	*(*int64)(unsafe.Add(a, uint32(aF)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iy)%64) | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iy)%64) | base.I64_extend_i32_u(aF+16)
	Ff = Fn1553(m, 1049437, aF+32)
	a = m.M
	m.G0 = aF + oQ
	c = Ff
	goto a
gn:
	xW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	Fa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Fa)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xW
	oN = b + 72
	Fb = m.G0
	oO = 48
	aE = Fb - oO
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = b + 223
	xX = *(*int64)(unsafe.Add(a, uint32(oN)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(oN)))
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = xY
	ix = 32
	*(*int64)(unsafe.Add(a, uint32(aE)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(ix)%64) | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(ix)%64) | base.I64_extend_i32_u(aE+16)
	Fc = Fn1553(m, 1049437, aE+32)
	a = m.M
	m.G0 = aE + oO
	c = Fc
	goto a
gm:
	xT = int64(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	E7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(E7)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xT
	oL = b + 72
	E8 = m.G0
	oM = 48
	aD = E8 - oM
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = b + 223
	xU = *(*int64)(unsafe.Add(a, uint32(oL)+8))
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(oL)))
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = xV
	iw = 32
	*(*int64)(unsafe.Add(a, uint32(aD)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iw)%64) | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iw)%64) | base.I64_extend_i32_u(aD+16)
	E9 = Fn1553(m, 1049437, aD+32)
	a = m.M
	m.G0 = aD + oM
	c = E9
	goto a
gl:
	xQ = int64(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	E4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(E4)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xQ
	oJ = b + 72
	E5 = m.G0
	oK = 48
	aC = E5 - oK
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 1105168
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b + 223
	xR = *(*int64)(unsafe.Add(a, uint32(oJ)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(oJ)))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = xS
	iv = 32
	*(*int64)(unsafe.Add(a, uint32(aC)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iv)%64) | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iv)%64) | base.I64_extend_i32_u(aC+16)
	E6 = Fn1553(m, 1049437, aC+32)
	a = m.M
	m.G0 = aC + oK
	c = E6
	goto a
iw:
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bI)
	em = 1
	goto aT
ix:
	o5 = int32(uint32(bI) >> 12)
	o6 = o4&63 | -128
	if !(65535 < uint32(bI)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(gO)
		*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(o6)
		FA = o5 | 224
		*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(FA)
		em = 3
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(gO)
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(o6)
	FB = o5&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(FB)
	FC = int32(uint32(bI)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(FC)
	em = 4
	goto aT
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	Fn1061(m, aQ)
	a = m.M
	goto is
ax:
	bz = 0
	goto h
ir:
	fB = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if -1 < fB {
		goto iy
	}
	Gg = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Gg)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fB
	Gh = Fn1573(m, h+8, h+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Gh
	bz = 1
	goto h
iq:
	gU = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if -1 < gU {
		goto iz
	}
	Ge = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Ge)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_s(gU)
	Gf = Fn1573(m, h+8, h+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Gf
	bz = 1
	goto h
ip:
	fA = int64(*(*int16)(unsafe.Add(a, uint32(aQ)+4)))
	if -1 < fA {
		goto iA
	}
	Gc = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Gc)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fA
	Gd = Fn1573(m, h+8, h+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Gd
	bz = 1
	goto h
io:
	fz = int64(*(*int8)(unsafe.Add(a, uint32(aQ)+4)))
	if -1 < fz {
		goto iB
	}
	Ga = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(Ga)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fz
	Gb = Fn1573(m, h+8, h+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Gb
	bz = 1
	goto h
in:
	yC = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = yC
	bz = c2
	goto h
im:
	yB = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = yB
	bz = c2
	goto h
il:
	yA = int64(*(*uint16)(unsafe.Add(a, uint32(aQ)+4)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = yA
	bz = c2
	goto h
ik:
	yz = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = yz
	bz = c2
	goto h
ii:
	pt = ps ^ -2147483648
	goto ij
iB:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fz
	goto ax
iA:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fA
	goto ax
iz:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(gU)
	goto ax
iy:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fB
	goto ax
it:
	if c1 == 1 {
		pT = gT
		goto bm
	}
	gV = J + 32
	pu = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if pu == -1 {
		pT = gV
		goto bm
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Gk = *(*int32)(unsafe.Add(a, uint32(J)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gk
	yD = *(*int64)(unsafe.Add(a, uint32(J)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = yD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	Fn1258(m, b+8, b+48)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if pw == -1 {
		cy = gV
		fe = pv
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Gl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iJ
	yE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yF
	px = int32(uint32(pp+-32) >> 4)
	if c1 == 2 {
		goto iC
	}
	E = gV
	py = px
iD:
	gW = *(*int32)(unsafe.Add(a, uint32(E)))
	if gW < 0 {
		goto iE
	}
	pz = 21
iF:
	switch pz {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto I
	case 12:
		goto iG
	case 14:
		goto iH
	case 17, 19:
		goto iI
	case 20:
		goto iJ
	default:
	}
	pA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if pB == 0 {
		goto iK
	}
	pC = pB
	en = pA
iL:
	Fn1061(m, en)
	a = m.M
	Fn1061(m, en+16)
	a = m.M
	pD = pC + -1
	if pD != 0 {
		pC = pD
		en = en + 32
		goto iL
	}
iK:
	if gW == 0 {
		goto I
	}
	c3 = pA
ay:
	Fn1867(m, c3)
	a = m.M
I:
	pJ = py + -1
	if pJ != 0 {
		E = E + 16
		py = pJ
		goto iD
	}
iC:
	if pq != 0 {
		Fn1868(m, J)
		a = m.M
	}
	if c1 == 2 {
		goto iM
	}
	pK = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pK
	pL = 8
	Gr = m.G0
	pM = 32
	br = Gr - pM
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = b + pL
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = px + pK
	iK = 32
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(iK)%64) | base.I64_extend_i32_u(br+pL)
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(iK)%64) | base.I64_extend_i32_u(br+4)
	Gs = Fn1273(m, 1049375, br+16)
	a = m.M
	m.G0 = br + pM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gs
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	eo = b + 72
	Gt = *(*int32)(unsafe.Add(a, uint32(eo)))
	if Gt != 1 {
		goto bn
	}
	pN = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if pO == 0 {
		goto iN
	}
	pP = pO
	ep = pN + 24
iO:
	eq = ep + -16
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	pQ = 3
	if Gu&pQ != pQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = 16843009
	Gv = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(eq))) = 72340172838076673
	c4 = Gv ^ 3
	pR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = pR + -1
	if pR != 0 {
		goto bo
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if Gw == 0 {
		goto iP
	}
	Gx = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	Fn1867(m, Gx)
	a = m.M
iP:
	Fn1867(m, c4)
	a = m.M
bo:
	Fn1077(m, ep)
	a = m.M
	pS = pP + -1
	if pS != 0 {
		pP = pS
		ep = ep + 64
		goto iO
	}
iN:
	Gy = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if Gy == 0 {
		goto bn
	}
	Fn1867(m, pN)
	a = m.M
bn:
	goto b
iM:
	yG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yI
	goto b
bm:
	pU = 1
	Gz = m.G0
	pV = 32
	bs = Gz - pV
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 1103776
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = pU
	iL = 32
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(iL)%64) | base.I64_extend_i32_u(bs+8)
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = base.I64_extend_i32_u(pU)<<(uint(iL)%64) | base.I64_extend_i32_u(bs+4)
	GA = Fn1273(m, 1049375, bs+16)
	a = m.M
	m.G0 = bs + pV
	cy = pT
	fe = GA
	goto al
iJ:
	pF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if pG == 0 {
		goto iQ
	}
	pH = pG
	gX = pF
iR:
	Fn1061(m, gX)
	a = m.M
	pI = pH + -1
	if pI != 0 {
		pH = pI
		gX = gX + 16
		goto iR
	}
iQ:
	Gq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Gq == 0 {
		goto I
	}
	c3 = pF
	goto ay
iI:
	pE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, pE)
	a = m.M
	c3 = pE
	goto ay
iH:
	Go = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Go == 0 {
		goto I
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c3 = Gp
	goto ay
iG:
	Gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Gm == 0 {
		goto I
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c3 = Gn
	goto ay
iE:
	pz = gW ^ -2147483648
	goto iF
ih:
	pZ = 4
	bJ = b + 72 | pZ
	cm = b + 176 | pZ
	GB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	F = c5
	cA = 0
	bK = 0
	K = -1
	bA = GB
	dF = fp
	bB = GC
iS:
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if er == -1 {
		goto iT
	}
	GD = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = GD
	yJ = *(*int64)(unsafe.Add(a, uint32(F+4)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(F+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(F+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = yL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er < 0 {
		goto iU
	}
	p0 = 21
iV:
	switch p0 + -1 {
	case 0:
		goto iW
	default:
	case 3:
		goto iX
	case 11:
		goto iY
	case 12:
		goto iZ
	case 13:
		goto i0
	case 14:
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	ql = F + 32
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ql
	qm = b + 72
	Hj = m.G0
	qn = 16
	ew = Hj - qn
	m.G0 = ew
	Fn1266(m, ew, qm)
	a = m.M
	Hk = Fn1556(m, ew, b+223, 1104312)
	a = m.M
	Fn1061(m, qm)
	a = m.M
	m.G0 = ew + qn
	dq = ql
	e2 = Hk
	e3 = K
	goto aq
i2:
	e0 = cl
	i8 = dG
	tW = int32(uint32(pX+-32)>>5) + 1
	e1 = eA
	tX = eB
	fO = dH
	tY = eC
	goto bf
aU:
	q2 = F + 32
	if q2 != cl {
		F = q2
		cA = dG
		bK = bK + 1
		K = eA
		bA = eB
		dF = dH
		bB = eC
		goto iS
	}
	goto i2
i3:
	HU = m.G0
	q1 = 16
	cp = HU - q1
	m.G0 = cp
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cp)+8)) = base.I64_extend_i32_u(q1)<<32 | base.I64_extend_i32_u(cp)
	Fn92(m, 1050220, cp+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i4:
	HT = m.G0
	q0 = 16
	co = HT - q0
	m.G0 = co
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(co))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = base.I64_extend_i32_u(q0)<<32 | base.I64_extend_i32_u(co)
	Fn92(m, 1050220, co+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i5:
	HS = m.G0
	qZ = 16
	cn = HS - qZ
	m.G0 = cn
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cn))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = base.I64_extend_i32_u(qZ)<<32 | base.I64_extend_i32_u(cn)
	Fn92(m, 1050220, cn+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i6:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+176))
	qW = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qW
	if qV == qW {
		goto i3
	}
	HO = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = HO
	yX = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = yX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qV
	Fn1258(m, b+8, b+72)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if qX != -1 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	qY = F + 32
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qY
	HP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HP
	t2 = qY
	goto be
bp:
	if cA != 1 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	qO = F + 32
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qO
	Hz = m.G0
	qP = 16
	bY = Hz - qP
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bY))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bY)
	HA = Fn1273(m, 1060410, bY+8)
	a = m.M
	m.G0 = bY + qP
	dq = qO
	e2 = HA
	e3 = K
	goto aq
bq:
	if K == -1 {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	qM = F + 32
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qM
	Hx = m.G0
	qN = 16
	bX = Hx - qN
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(bX))) = 1103504
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(bX)
	Hy = Fn1273(m, 1060410, bX+8)
	a = m.M
	m.G0 = bX + qN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hy
	t7 = qM
	goto bb
br:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	qB = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qB
	if qA == qB {
		goto i5
	}
	Hr = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = Hr
	yQ = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = yQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qA
	aV = b + 72
	g6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if g6 < 0 {
		goto i9
	}
	qC = 21
ja:
	switch qC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto J
	case 12:
		goto jb
	case 14:
		goto jc
	case 17, 19:
		goto jd
	case 20:
		goto je
	default:
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if qE == 0 {
		goto jf
	}
	qF = qE
	ez = qD
jg:
	Fn1061(m, ez)
	a = m.M
	Fn1061(m, ez+16)
	a = m.M
	qG = qF + -1
	if qG != 0 {
		qF = qG
		ez = ez + 32
		goto jg
	}
jf:
	if g6 == 0 {
		goto J
	}
	c9 = qD
az:
	Fn1867(m, c9)
	a = m.M
J:
	dG = cA
	eA = K
	eB = bA
	dH = dF
	eC = bB
	goto aU
aV:
	switch g5 {
	default:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	}
bs:
	Fn1868(m, qy)
	a = m.M
	g5 = qz
	goto aV
aW:
	Hq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Hq == 0 {
		g5 = ey
		goto aV
	}
	qy = L
	qz = ey
	goto bs
e:
	ey = 2
	goto aW
d:
	aU = b + 72
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if g3 < 0 {
		goto jh
	}
	qo = 21
ji:
	switch qo {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto K
	case 12:
		goto jj
	case 14:
		goto jk
	case 17, 19:
		goto jl
	case 20:
		goto jm
	default:
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if qq == 0 {
		goto jn
	}
	qr = qq
	ex = qp
jo:
	Fn1061(m, ex)
	a = m.M
	Fn1061(m, ex+16)
	a = m.M
	qs = qr + -1
	if qs != 0 {
		qr = qs
		ex = ex + 32
		goto jo
	}
jn:
	if g3 == 0 {
		goto K
	}
	c8 = qp
aA:
	Fn1867(m, c8)
	a = m.M
K:
	goto br
iT:
	e0 = F + 32
	i8 = cA
	tW = bK
	e1 = K
	tX = bA
	fO = dF
	tY = bB
	goto bf
aB:
	aT = b + 72
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if g1 < 0 {
		goto jp
	}
	qb = 21
jq:
	switch qb {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto L
	case 12:
		goto jr
	case 14:
		goto js
	case 17, 19:
		goto jt
	case 20:
		goto ju
	default:
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if qd == 0 {
		goto jv
	}
	qe = qd
	ev = qc
jw:
	Fn1061(m, ev)
	a = m.M
	Fn1061(m, ev+16)
	a = m.M
	qf = qe + -1
	if qf != 0 {
		qe = qf
		ev = ev + 32
		goto jw
	}
jv:
	if g1 == 0 {
		goto L
	}
	c7 = qc
aC:
	Fn1867(m, c7)
	a = m.M
L:
	goto bp
jx:
	Hd = int32(*(*uint16)(unsafe.Add(a, uint32(gY))))
	if Hd != 25705 {
		goto d
	}
	goto aB
aD:
	aS = b + 72
	gZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if gZ < 0 {
		goto jy
	}
	p1 = 21
jz:
	switch p1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto M
	case 12:
		goto jA
	case 14:
		goto jB
	case 17, 19:
		goto jC
	case 20:
		goto jD
	default:
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if p3 == 0 {
		goto jE
	}
	p4 = p3
	eu = p2
jF:
	Fn1061(m, eu)
	a = m.M
	Fn1061(m, eu+16)
	a = m.M
	p5 = p4 + -1
	if p5 != 0 {
		p4 = p5
		eu = eu + 32
		goto jF
	}
jE:
	if gZ == 0 {
		goto M
	}
	c6 = p2
aE:
	Fn1867(m, c6)
	a = m.M
M:
	goto bq
jG:
	yO = *(*int64)(unsafe.Add(a, uint32(gY)))
	yP = int64(*(*uint8)(unsafe.Add(a, uint32(gY+8))))
	if base.B2i32(yO^7306080435768227439|(yP^115) == 0) == 0 {
		goto d
	}
	goto aD
i1:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	GV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch GV + -2 {
	case 0:
		goto jH
	default:
		goto d
	case 7:
		goto jI
	}
i0:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch GJ + -2 {
	case 0:
		goto jJ
	default:
		goto e
	case 7:
		goto jK
	}
iZ:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	GI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch GI + -2 {
	case 0:
		goto jx
	default:
		goto d
	case 7:
		goto jG
	}
iY:
	es = *(*int32)(unsafe.Add(a, uint32(b)+80))
	GF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	switch GF + -2 {
	case 0:
		goto jL
	default:
	case 7:
		goto jM
	}
bt:
	et = 2
bu:
	GH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if GH != 0 {
		qy = es
		qz = et
		goto bs
	}
	g5 = et
	goto aV
iX:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if 1 < uint64(iM) {
		goto d
	}
	switch base.I32_wrap_i64(iM) {
	default:
		goto aB
	case 1:
		goto aD
	}
iW:
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	switch GE {
	case 0:
		goto aB
	case 1:
		goto aD
	default:
		goto d
	}
iU:
	p0 = er ^ -2147483648
	goto iV
jM:
	yM = *(*int64)(unsafe.Add(a, uint32(es)))
	yN = int64(*(*uint8)(unsafe.Add(a, uint32(es+8))))
	if base.B2i32(yM^7306080435768227439|(yN^115) == 0) == 0 {
		goto bt
	}
	et = 1
	goto bu
jL:
	GG = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if GG != 25705 {
		goto bt
	}
	et = 0
	goto bu
jK:
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if GM != 111 {
		goto e
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if GN != 118 {
		goto e
	}
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if GO != 101 {
		goto e
	}
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if GP != 114 {
		goto e
	}
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if GQ != 114 {
		goto e
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+5)))
	if GR != 105 {
		goto e
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if GS != 100 {
		goto e
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+7)))
	if GT != 101 {
		goto e
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if GU != 115 {
		goto e
	}
	ey = 1
	goto aW
jJ:
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if GK != 105 {
		goto e
	}
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if GL != 100 {
		goto e
	}
	ey = 0
	goto aW
jI:
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if GY != 111 {
		goto d
	}
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if GZ != 118 {
		goto d
	}
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	if G1 != 101 {
		goto d
	}
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+3)))
	if G2 != 114 {
		goto d
	}
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if G3 != 114 {
		goto d
	}
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+5)))
	if G4 != 105 {
		goto d
	}
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+6)))
	if G5 != 100 {
		goto d
	}
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+7)))
	if G6 != 101 {
		goto d
	}
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if G7 == 115 {
		goto aD
	}
	goto d
jH:
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if GW != 105 {
		goto d
	}
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if GX != 100 {
		goto d
	}
	goto aB
jD:
	p7 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	p8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if p8 == 0 {
		goto jN
	}
	p9 = p8
	g0 = p7
jO:
	Fn1061(m, g0)
	a = m.M
	qa = p9 + -1
	if qa != 0 {
		p9 = qa
		g0 = g0 + 16
		goto jO
	}
jN:
	Hc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if Hc == 0 {
		goto M
	}
	c6 = p7
	goto aE
jC:
	p6 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Fn1061(m, p6)
	a = m.M
	c6 = p6
	goto aE
jB:
	Ha = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if Ha == 0 {
		goto M
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	c6 = Hb
	goto aE
jA:
	G8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if G8 == 0 {
		goto M
	}
	G9 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	c6 = G9
	goto aE
jy:
	p1 = gZ ^ -2147483648
	goto jz
ju:
	qh = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if qi == 0 {
		goto jP
	}
	qj = qi
	g2 = qh
jQ:
	Fn1061(m, g2)
	a = m.M
	qk = qj + -1
	if qk != 0 {
		qj = qk
		g2 = g2 + 16
		goto jQ
	}
jP:
	Hi = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if Hi == 0 {
		goto L
	}
	c7 = qh
	goto aC
jt:
	qg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Fn1061(m, qg)
	a = m.M
	c7 = qg
	goto aC
js:
	Hg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if Hg == 0 {
		goto L
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	c7 = Hh
	goto aC
jr:
	He = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if He == 0 {
		goto L
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	c7 = Hf
	goto aC
jp:
	qb = g1 ^ -2147483648
	goto jq
jm:
	qu = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qv = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if qv == 0 {
		goto jR
	}
	qw = qv
	g4 = qu
jS:
	Fn1061(m, g4)
	a = m.M
	qx = qw + -1
	if qx != 0 {
		qw = qx
		g4 = g4 + 16
		goto jS
	}
jR:
	Hp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Hp == 0 {
		goto K
	}
	c8 = qu
	goto aA
jl:
	qt = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	Fn1061(m, qt)
	a = m.M
	c8 = qt
	goto aA
jk:
	Hn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Hn == 0 {
		goto K
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	c8 = Ho
	goto aA
jj:
	Hl = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Hl == 0 {
		goto K
	}
	Hm = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	c8 = Hm
	goto aA
jh:
	qo = g3 ^ -2147483648
	goto ji
je:
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if qJ == 0 {
		goto jT
	}
	qK = qJ
	g7 = qI
jU:
	Fn1061(m, g7)
	a = m.M
	qL = qK + -1
	if qL != 0 {
		qK = qL
		g7 = g7 + 16
		goto jU
	}
jT:
	Hw = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if Hw == 0 {
		goto J
	}
	c9 = qI
	goto az
jd:
	qH = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Fn1061(m, qH)
	a = m.M
	c9 = qH
	goto az
jc:
	Hu = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if Hu == 0 {
		goto J
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	c9 = Hv
	goto az
jb:
	Hs = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if Hs == 0 {
		goto J
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	c9 = Ht
	goto az
i9:
	qC = g6 ^ -2147483648
	goto ja
i8:
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	qR = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qR
	if qQ == qR {
		goto i4
	}
	HB = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = HB
	yR = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = yR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qQ
	r = b + 48
	aW = b + 72
	da = 0
	HC = m.G0
	i = HC - 32
	m.G0 = i
	qS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if qS < da {
		goto jV
	}
	qT = 21
jW:
	switch qT + -1 {
	case 0:
		goto jX
	case 1:
		goto jY
	case 2:
		goto jZ
	case 3:
		goto j0
	case 4:
		goto j1
	case 5:
		goto j2
	case 6:
		goto j3
	case 7:
		goto j4
	default:
	}
	HD = Fn1179(m, aW, i+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = HD
j5:
	m.G0 = i + 32
	HM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if HM == 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK + 1
	qU = F + 32
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qU
	HN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dq = qU
	e2 = HN
	e3 = K
	goto aq
i:
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	Fn1061(m, aW)
	a = m.M
	goto j5
aF:
	bC = 0
	goto i
j4:
	fE = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	if -1 < fE {
		goto j7
	}
	HK = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(HK)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fE
	HL = Fn1573(m, i+8, i+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = HL
	bC = 1
	goto i
j3:
	g8 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if -1 < g8 {
		goto j8
	}
	HI = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(HI)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_s(g8)
	HJ = Fn1573(m, i+8, i+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = HJ
	bC = 1
	goto i
j2:
	fD = int64(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if -1 < fD {
		goto j9
	}
	HG = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(HG)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fD
	HH = Fn1573(m, i+8, i+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = HH
	bC = 1
	goto i
j1:
	fC = int64(*(*int8)(unsafe.Add(a, uint32(aW)+4)))
	if -1 < fC {
		goto ka
	}
	HE = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(HE)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fC
	HF = Fn1573(m, i+8, i+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = HF
	bC = 1
	goto i
j0:
	yV = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yV
	bC = da
	goto i
jZ:
	yU = int64(*(*uint32)(unsafe.Add(a, uint32(aW)+4)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yU
	bC = da
	goto i
jY:
	yT = int64(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yT
	bC = da
	goto i
jX:
	yS = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = yS
	bC = da
	goto i
jV:
	qT = qS ^ -2147483648
	goto jW
ka:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fC
	goto aF
j9:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fD
	goto aF
j8:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(g8)
	goto aF
j7:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fE
	goto aF
j6:
	yW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	dG = 1
	eA = K
	eB = bA
	dH = yW
	eC = bB
	goto aU
i7:
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dG = cA
	eA = qX
	eB = HR
	dH = dF
	eC = HQ
	goto aU
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	sA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	sB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sC = sB << 5
	dh = cs + sC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dh
	if sB == sA {
		tj = cs
		goto bv
	}
	sD = 4
	ct = b + 48 | sD
	eM = b + 72 | sD
	bd = cs
	dI = 0
	cu = 0
	fI = fp
kb:
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if eN == -1 {
		goto kc
	}
	JF = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = JF
	zN = *(*int64)(unsafe.Add(a, uint32(bd+4)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(bd+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(bd+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eN
	if eN < 0 {
		goto kd
	}
	sE = 21
ke:
	switch sE + -1 {
	case 0:
		goto kf
	default:
	case 3:
		goto kg
	case 11:
		goto kh
	case 12:
		goto ki
	case 13:
		goto kj
	case 14:
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu + 1
	tb = bd + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tb
	tc = b + 48
	Ki = m.G0
	td = 16
	eR = Ki - td
	m.G0 = eR
	Fn1266(m, eR, tc)
	a = m.M
	Kj = Fn1556(m, eR, b+223, 1104328)
	a = m.M
	Fn1061(m, tc)
	a = m.M
	m.G0 = eR + td
	cx = tb
	eW = Kj
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eW
	if dh == cx {
		goto kl
	}
	w = cx
	tq = int32(uint32(dh-cx) >> 5)
km:
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if hu < 0 {
		goto kn
	}
	tr = 21
ko:
	switch tr {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto N
	case 12:
		goto kp
	case 14:
		goto kq
	case 17, 19:
		goto kr
	case 20:
		goto ks
	default:
	}
	ts = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tt == 0 {
		goto kt
	}
	tu = tt
	eX = ts
ku:
	Fn1061(m, eX)
	a = m.M
	Fn1061(m, eX+16)
	a = m.M
	tv = tu + -1
	if tv != 0 {
		tu = tv
		eX = eX + 32
		goto ku
	}
kt:
	if hu == 0 {
		goto N
	}
	dn = ts
aG:
	Fn1867(m, dn)
	a = m.M
N:
	bh = w + 16
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if hw < 0 {
		goto kv
	}
	tB = 21
kw:
	switch tB {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto O
	case 12:
		goto kx
	case 14:
		goto ky
	case 17, 19:
		goto kz
	case 20:
		goto kA
	default:
	}
	tC = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if tD == 0 {
		goto kB
	}
	tE = tD
	eY = tC
kC:
	Fn1061(m, eY)
	a = m.M
	Fn1061(m, eY+16)
	a = m.M
	tF = tE + -1
	if tF != 0 {
		tE = tF
		eY = eY + 32
		goto kC
	}
kB:
	if hw == 0 {
		goto O
	}
	do = tC
aH:
	Fn1867(m, do)
	a = m.M
O:
	tL = tq + -1
	if tL != 0 {
		w = w + 32
		tq = tL
		goto km
	}
kl:
	if bo != 0 {
		Fn1868(m, cs)
		a = m.M
	}
	KF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if KF == -1 {
		goto b
	}
	bi = b + 72
	hy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if hy < 0 {
		goto kD
	}
	tM = 21
kE:
	switch tM {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto P
	case 12:
		goto kF
	case 14:
		goto kG
	case 17, 19:
		goto kH
	case 20:
		goto kI
	default:
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	tO = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if tO == 0 {
		goto kJ
	}
	tP = tO
	eZ = tN
kK:
	Fn1061(m, eZ)
	a = m.M
	Fn1061(m, eZ+16)
	a = m.M
	tQ = tP + -1
	if tQ != 0 {
		tP = tQ
		eZ = eZ + 32
		goto kK
	}
kJ:
	if hy == 0 {
		goto P
	}
	dp = tN
aI:
	Fn1867(m, dp)
	a = m.M
P:
	goto b
gf:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rU = eF << 4
	rV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eF == 0 {
		rZ = bM
		goto bw
	}
	he = bM + 16
	rW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if rW == -1 {
		rZ = he
		goto bw
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I8
	zG = *(*int64)(unsafe.Add(a, uint32(bM)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = zG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	s = b + 8
	bc = b + 48
	dd = 0
	I9 = m.G0
	k = I9 - 32
	m.G0 = k
	rX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if rX < dd {
		goto kL
	}
	rY = 21
kM:
	switch rY + -1 {
	case 0:
		goto kN
	case 1:
		goto kO
	case 2:
		goto kP
	case 3:
		goto kQ
	case 4:
		goto kR
	case 5:
		goto kS
	case 6:
		goto kT
	case 7:
		goto kU
	default:
	}
	Ja = Fn1179(m, bc, k+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Ja
kV:
	m.G0 = k + 32
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Jj != 1 {
		goto kW
	}
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eG = he
	r1 = Jk
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r1
	r2 = bM + rU
	if r2 == eG {
		goto kY
	}
	G = eG
	r3 = int32(uint32(r2-eG) >> 4)
kZ:
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if hg < 0 {
		goto k0
	}
	r4 = 21
k1:
	switch r4 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto Q
	case 12:
		goto k2
	case 14:
		goto k3
	case 17, 19:
		goto k4
	case 20:
		goto k5
	default:
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r6 == 0 {
		goto k6
	}
	r7 = r6
	eH = r5
k7:
	Fn1061(m, eH)
	a = m.M
	Fn1061(m, eH+16)
	a = m.M
	r8 = r7 + -1
	if r8 != 0 {
		r7 = r8
		eH = eH + 32
		goto k7
	}
k6:
	if hg == 0 {
		goto Q
	}
	de = r5
aJ:
	Fn1867(m, de)
	a = m.M
Q:
	se = r3 + -1
	if se != 0 {
		G = G + 16
		r3 = se
		goto kZ
	}
kY:
	if rV == 0 {
		goto b
	}
	Fn1868(m, bM)
	a = m.M
	goto b
ge:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zE = *(*int64)(unsafe.Add(a, uint32(hd)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(hd)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zF
	rS = b + 48
	I5 = m.G0
	rT = 32
	dc = I5 - rT
	m.G0 = dc
	I6 = 9
	*(*uint8)(unsafe.Add(a, uint32(dc)+8)) = uint8(I6)
	I7 = Fn1556(m, dc+8, dc+31, 1105152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rS))) = -1
	*(*int32)(unsafe.Add(a, uint32(rS)+4)) = I7
	Fn1061(m, b+72)
	a = m.M
	m.G0 = dc + rT
	Fn1868(m, hd)
	a = m.M
	goto b
gd:
	I2 = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(I2)
	rQ = b + 72
	I3 = m.G0
	rR = 48
	bb = I3 - rR
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = b + 223
	zC = *(*int64)(unsafe.Add(a, uint32(rQ)+8))
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(rQ)))
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = zD
	i2 = 32
	*(*int64)(unsafe.Add(a, uint32(bb)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(i2)%64) | base.I64_extend_i32_u(bb+8)
	*(*int64)(unsafe.Add(a, uint32(bb)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(i2)%64) | base.I64_extend_i32_u(bb+16)
	I4 = Fn1553(m, 1049437, bb+32)
	a = m.M
	m.G0 = bb + rR
	c = I4
	goto a
gc:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	zA = *(*int64)(unsafe.Add(a, uint32(hc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(hc)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zB
	rN = b + 48
	I0 = m.G0
	rO = 32
	db = I0 - rO
	m.G0 = db
	rP = 8
	*(*uint8)(unsafe.Add(a, uint32(db)+8)) = uint8(rP)
	I1 = Fn1556(m, db+rP, db+31, 1105152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rN))) = -1
	*(*int32)(unsafe.Add(a, uint32(rN)+4)) = I1
	Fn1061(m, b+72)
	a = m.M
	m.G0 = db + rO
	Fn1868(m, hc)
	a = m.M
	goto b
gb:
	rK = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(rK)
	rL = b + 72
	IY = m.G0
	rM = 48
	ba = IY - rM
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = b + 223
	zy = *(*int64)(unsafe.Add(a, uint32(rL)+8))
	*(*int64)(unsafe.Add(a, uint32(ba)+24)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(rL)))
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = zz
	i1 = 32
	*(*int64)(unsafe.Add(a, uint32(ba)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(i1)%64) | base.I64_extend_i32_u(ba+rK)
	*(*int64)(unsafe.Add(a, uint32(ba)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(i1)%64) | base.I64_extend_i32_u(ba+16)
	IZ = Fn1553(m, 1049437, ba+32)
	a = m.M
	m.G0 = ba + rM
	c = IZ
	goto a
ga:
	zv = *(*int64)(unsafe.Add(a, uint32(b)+156))
	IV = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(IV)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = zv
	rI = b + 72
	IW = m.G0
	rJ = 48
	a9 = IW - rJ
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = b + 223
	zw = *(*int64)(unsafe.Add(a, uint32(rI)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(rI)))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = zx
	i0 = 32
	*(*int64)(unsafe.Add(a, uint32(a9)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(i0)%64) | base.I64_extend_i32_u(a9+8)
	*(*int64)(unsafe.Add(a, uint32(a9)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(i0)%64) | base.I64_extend_i32_u(a9+16)
	IX = Fn1553(m, 1049437, a9+32)
	a = m.M
	m.G0 = a9 + rJ
	c = IX
	goto a
f9:
	rG = b + 48
	hb = b + 152 | 4
	IQ = m.G0
	b1 = IQ - 32
	m.G0 = b1
	rH = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	IR = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = IR
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = rH
	IS = 6
	*(*uint8)(unsafe.Add(a, uint32(b1)+8)) = uint8(IS)
	IT = Fn1556(m, b1+8, b1+31, 1105152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rG))) = -1
	*(*int32)(unsafe.Add(a, uint32(rG)+4)) = IT
	IU = *(*int32)(unsafe.Add(a, uint32(hb)))
	if IU == 0 {
		goto k8
	}
	Fn1867(m, rH)
	a = m.M
k8:
	m.G0 = b1 + 32
	goto b
f8:
	zs = *(*int64)(unsafe.Add(a, uint32(b)+156))
	IN = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(IN)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = zs
	rE = b + 72
	IO = m.G0
	rF = 48
	a8 = IO - rF
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b + 223
	zt = *(*int64)(unsafe.Add(a, uint32(rE)+8))
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(rE)))
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = zu
	iZ = 32
	*(*int64)(unsafe.Add(a, uint32(a8)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iZ)%64) | base.I64_extend_i32_u(a8+8)
	*(*int64)(unsafe.Add(a, uint32(a8)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iZ)%64) | base.I64_extend_i32_u(a8+16)
	IP = Fn1553(m, 1049437, a8+32)
	a = m.M
	m.G0 = a8 + rF
	c = IP
	goto a
f7:
	rC = b + 48
	ha = b + 152 | 4
	II = m.G0
	b0 = II - 32
	m.G0 = b0
	rD = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	IJ = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = IJ
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = rD
	IK = 5
	*(*uint8)(unsafe.Add(a, uint32(b0)+8)) = uint8(IK)
	IL = Fn1556(m, b0+8, b0+31, 1105152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rC))) = -1
	*(*int32)(unsafe.Add(a, uint32(rC)+4)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(ha)))
	if IM == 0 {
		goto k9
	}
	Fn1867(m, rD)
	a = m.M
k9:
	m.G0 = b0 + 32
	goto b
f6:
	ry = b + 48
	bL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	IB = m.G0
	j = IB - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	if uint32(bL) < 128 {
		goto la
	}
	g9 = bL&63 | -128
	rz = int32(uint32(bL) >> 6)
	if 2048 <= uint32(bL) {
		goto lb
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(g9)
	IC = rz | 192
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(IC)
	eE = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eE
	IG = 5
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(IG)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	IH = Fn1556(m, j+8, j+31, 1105152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ry))) = -1
	*(*int32)(unsafe.Add(a, uint32(ry)+4)) = IH
	m.G0 = j + 32
	goto b
f5:
	LV = *(*float64)(unsafe.Add(a, uint32(b)+160))
	Iy = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Iy)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = LV
	rw = b + 72
	Iz = m.G0
	rx = 48
	a7 = Iz - rx
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = b + 223
	zq = *(*int64)(unsafe.Add(a, uint32(rw)+8))
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(rw)))
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = zr
	iY = 32
	*(*int64)(unsafe.Add(a, uint32(a7)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iY)%64) | base.I64_extend_i32_u(a7+8)
	*(*int64)(unsafe.Add(a, uint32(a7)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iY)%64) | base.I64_extend_i32_u(a7+16)
	IA = Fn1553(m, 1049437, a7+32)
	a = m.M
	m.G0 = a7 + rx
	c = IA
	goto a
f4:
	LR = *(*float32)(unsafe.Add(a, uint32(b)+156))
	Iv = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Iv)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_promote_f32(LR)
	ru = b + 72
	Iw = m.G0
	rv = 48
	a6 = Iw - rv
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = b + 223
	zo = *(*int64)(unsafe.Add(a, uint32(ru)+8))
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(ru)))
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = zp
	iX = 32
	*(*int64)(unsafe.Add(a, uint32(a6)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iX)%64) | base.I64_extend_i32_u(a6+8)
	*(*int64)(unsafe.Add(a, uint32(a6)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iX)%64) | base.I64_extend_i32_u(a6+16)
	Ix = Fn1553(m, 1049437, a6+32)
	a = m.M
	m.G0 = a6 + rv
	c = Ix
	goto a
f3:
	zl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Is = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Is)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zl
	rs = b + 72
	It = m.G0
	rt = 48
	a5 = It - rt
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = b + 223
	zm = *(*int64)(unsafe.Add(a, uint32(rs)+8))
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(rs)))
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = zn
	iW = 32
	*(*int64)(unsafe.Add(a, uint32(a5)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iW)%64) | base.I64_extend_i32_u(a5+8)
	*(*int64)(unsafe.Add(a, uint32(a5)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iW)%64) | base.I64_extend_i32_u(a5+16)
	Iu = Fn1553(m, 1049437, a5+32)
	a = m.M
	m.G0 = a5 + rt
	c = Iu
	goto a
f2:
	zi = int64(*(*int32)(unsafe.Add(a, uint32(b)+156)))
	Ip = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ip)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zi
	rq = b + 72
	Iq = m.G0
	rr = 48
	a4 = Iq - rr
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b + 223
	zj = *(*int64)(unsafe.Add(a, uint32(rq)+8))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(rq)))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = zk
	iV = 32
	*(*int64)(unsafe.Add(a, uint32(a4)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iV)%64) | base.I64_extend_i32_u(a4+8)
	*(*int64)(unsafe.Add(a, uint32(a4)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iV)%64) | base.I64_extend_i32_u(a4+16)
	Ir = Fn1553(m, 1049437, a4+32)
	a = m.M
	m.G0 = a4 + rr
	c = Ir
	goto a
f1:
	zf = int64(*(*int16)(unsafe.Add(a, uint32(b)+156)))
	Im = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Im)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zf
	ro = b + 72
	In = m.G0
	rp = 48
	a3 = In - rp
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b + 223
	zg = *(*int64)(unsafe.Add(a, uint32(ro)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = zg
	zh = *(*int64)(unsafe.Add(a, uint32(ro)))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = zh
	iU = 32
	*(*int64)(unsafe.Add(a, uint32(a3)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iU)%64) | base.I64_extend_i32_u(a3+8)
	*(*int64)(unsafe.Add(a, uint32(a3)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iU)%64) | base.I64_extend_i32_u(a3+16)
	Io = Fn1553(m, 1049437, a3+32)
	a = m.M
	m.G0 = a3 + rp
	c = Io
	goto a
f0:
	zc = int64(*(*int8)(unsafe.Add(a, uint32(b)+156)))
	Ij = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ij)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zc
	rm = b + 72
	Ik = m.G0
	rn = 48
	a2 = Ik - rn
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b + 223
	zd = *(*int64)(unsafe.Add(a, uint32(rm)+8))
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(rm)))
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = ze
	iT = 32
	*(*int64)(unsafe.Add(a, uint32(a2)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iT)%64) | base.I64_extend_i32_u(a2+8)
	*(*int64)(unsafe.Add(a, uint32(a2)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iT)%64) | base.I64_extend_i32_u(a2+16)
	Il = Fn1553(m, 1049437, a2+32)
	a = m.M
	m.G0 = a2 + rn
	c = Il
	goto a
fZ:
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Ig = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ig)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y9
	rk = b + 72
	Ih = m.G0
	rl = 48
	a1 = Ih - rl
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = b + 223
	za = *(*int64)(unsafe.Add(a, uint32(rk)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(rk)))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = zb
	iS = 32
	*(*int64)(unsafe.Add(a, uint32(a1)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iS)%64) | base.I64_extend_i32_u(a1+8)
	*(*int64)(unsafe.Add(a, uint32(a1)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iS)%64) | base.I64_extend_i32_u(a1+16)
	Ii = Fn1553(m, 1049437, a1+32)
	a = m.M
	m.G0 = a1 + rl
	c = Ii
	goto a
fY:
	y6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	Id = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Id)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y6
	ri = b + 72
	Ie = m.G0
	rj = 48
	a0 = Ie - rj
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = b + 223
	y7 = *(*int64)(unsafe.Add(a, uint32(ri)+8))
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(ri)))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = y8
	iR = 32
	*(*int64)(unsafe.Add(a, uint32(a0)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iR)%64) | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iR)%64) | base.I64_extend_i32_u(a0+16)
	If = Fn1553(m, 1049437, a0+32)
	a = m.M
	m.G0 = a0 + rj
	c = If
	goto a
fX:
	y3 = int64(*(*uint16)(unsafe.Add(a, uint32(b)+156)))
	Ia = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Ia)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y3
	rg = b + 72
	Ib = m.G0
	rh = 48
	aZ = Ib - rh
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = b + 223
	y4 = *(*int64)(unsafe.Add(a, uint32(rg)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(rg)))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = y5
	iQ = 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iQ)%64) | base.I64_extend_i32_u(aZ+8)
	*(*int64)(unsafe.Add(a, uint32(aZ)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iQ)%64) | base.I64_extend_i32_u(aZ+16)
	Ic = Fn1553(m, 1049437, aZ+32)
	a = m.M
	m.G0 = aZ + rh
	c = Ic
	goto a
fW:
	y0 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	H7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(H7)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y0
	re = b + 72
	H8 = m.G0
	rf = 48
	aY = H8 - rf
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = 1105152
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b + 223
	y1 = *(*int64)(unsafe.Add(a, uint32(re)+8))
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(re)))
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = y2
	iP = 32
	*(*int64)(unsafe.Add(a, uint32(aY)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(iP)%64) | base.I64_extend_i32_u(aY+8)
	*(*int64)(unsafe.Add(a, uint32(aY)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(iP)%64) | base.I64_extend_i32_u(aY+16)
	H9 = Fn1553(m, 1049437, aY+32)
	a = m.M
	m.G0 = aY + rf
	c = H9
	goto a
la:
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(bL)
	eE = 1
	goto aY
lb:
	rA = int32(uint32(bL) >> 12)
	rB = rz&63 | -128
	if !(65535 < uint32(bL)) {
		*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(g9)
		*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(rB)
		ID = rA | 224
		*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(ID)
		eE = 3
		goto aY
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(g9)
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(rB)
	IE = rA&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(IE)
	IF = int32(uint32(bL)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(IF)
	eE = 4
	goto aY
kW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i4
	zL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zM
	sf = int32(uint32(rU+-16) >> 4)
	if eF == 1 {
		goto lc
	}
	H = he
	sg = sf
ld:
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if hi < 0 {
		goto le
	}
	sh = 21
lf:
	switch sh {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto R
	case 12:
		goto lg
	case 14:
		goto lh
	case 17, 19:
		goto li
	case 20:
		goto lj
	default:
	}
	si = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if sj == 0 {
		goto lk
	}
	sk = sj
	eI = si
ll:
	Fn1061(m, eI)
	a = m.M
	Fn1061(m, eI+16)
	a = m.M
	sl = sk + -1
	if sl != 0 {
		sk = sl
		eI = eI + 32
		goto ll
	}
lk:
	if hi == 0 {
		goto R
	}
	df = si
aK:
	Fn1867(m, df)
	a = m.M
R:
	sr = sg + -1
	if sr != 0 {
		H = H + 16
		sg = sr
		goto ld
	}
lc:
	if rV != 0 {
		Fn1868(m, bM)
		a = m.M
	}
	if eF == 1 {
		goto b
	}
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hk
	ss = 8
	Jx = m.G0
	st = 32
	bv = Jx - st
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = b + ss
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = sf + hk
	i5 = 32
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(i5)%64) | base.I64_extend_i32_u(bv+ss)
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = base.I64_extend_i32_u(hk)<<(uint(i5)%64) | base.I64_extend_i32_u(bv+4)
	Jy = Fn1273(m, 1049375, bv+16)
	a = m.M
	m.G0 = bv + st
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Jy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	eJ = b + 72
	Jz = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if Jz != 1 {
		goto bx
	}
	su = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if sv == 0 {
		goto lm
	}
	sw = sv
	eK = su + 24
ln:
	eL = eK + -16
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	sx = 3
	if JA&sx != sx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+8)) = 16843009
	JB = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(eL))) = 72340172838076673
	dg = JB ^ 3
	sy = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = sy + -1
	if sy != 0 {
		goto by
	}
	JC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if JC == 0 {
		goto lo
	}
	JD = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	Fn1867(m, JD)
	a = m.M
lo:
	Fn1867(m, dg)
	a = m.M
by:
	Fn1077(m, eK)
	a = m.M
	sz = sw + -1
	if sz != 0 {
		sw = sz
		eK = eK + 64
		goto ln
	}
lm:
	JE = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if JE == 0 {
		goto bx
	}
	Fn1867(m, su)
	a = m.M
bx:
	goto b
bw:
	Jl = m.G0
	r0 = 32
	bu = Jl - r0
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 1103916
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 0
	i3 = 32
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(i3)%64) | base.I64_extend_i32_u(bu+8)
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(i3)%64) | base.I64_extend_i32_u(bu+4)
	Jm = Fn1273(m, 1049375, bu+16)
	a = m.M
	m.G0 = bu + r0
	eG = rZ
	r1 = Jm
	goto kX
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	Fn1061(m, bc)
	a = m.M
	goto kV
aL:
	bD = 0
	goto j
kU:
	fH = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	if -1 < fH {
		goto lp
	}
	Jh = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(Jh)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fH
	Ji = Fn1573(m, k+8, k+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Ji
	bD = 1
	goto j
kT:
	hf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if -1 < hf {
		goto lq
	}
	Jf = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(Jf)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_s(hf)
	Jg = Fn1573(m, k+8, k+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Jg
	bD = 1
	goto j
kS:
	fG = int64(*(*int16)(unsafe.Add(a, uint32(bc)+4)))
	if -1 < fG {
		goto lr
	}
	Jd = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(Jd)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fG
	Je = Fn1573(m, k+8, k+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Je
	bD = 1
	goto j
kR:
	fF = int64(*(*int8)(unsafe.Add(a, uint32(bc)+4)))
	if -1 < fF {
		goto ls
	}
	Jb = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(Jb)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fF
	Jc = Fn1573(m, k+8, k+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Jc
	bD = 1
	goto j
kQ:
	zK = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = zK
	bD = dd
	goto j
kP:
	zJ = int64(*(*uint32)(unsafe.Add(a, uint32(bc)+4)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = zJ
	bD = dd
	goto j
kO:
	zI = int64(*(*uint16)(unsafe.Add(a, uint32(bc)+4)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = zI
	bD = dd
	goto j
kN:
	zH = int64(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = zH
	bD = dd
	goto j
kL:
	rY = rX ^ -2147483648
	goto kM
ls:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fF
	goto aL
lr:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fG
	goto aL
lq:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(hf)
	goto aL
lp:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = fH
	goto aL
k5:
	sa = *(*int32)(unsafe.Add(a, uint32(G)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if sb == 0 {
		goto lt
	}
	sc = sb
	hh = sa
lu:
	Fn1061(m, hh)
	a = m.M
	sd = sc + -1
	if sd != 0 {
		sc = sd
		hh = hh + 16
		goto lu
	}
lt:
	Jr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Jr == 0 {
		goto Q
	}
	de = sa
	goto aJ
k4:
	r9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn1061(m, r9)
	a = m.M
	de = r9
	goto aJ
k3:
	Jp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Jp == 0 {
		goto Q
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	de = Jq
	goto aJ
k2:
	Jn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if Jn == 0 {
		goto Q
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	de = Jo
	goto aJ
k0:
	r4 = hg ^ -2147483648
	goto k1
lj:
	sn = *(*int32)(unsafe.Add(a, uint32(H)+8))
	so = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if so == 0 {
		goto lv
	}
	sp = so
	hj = sn
lw:
	Fn1061(m, hj)
	a = m.M
	sq = sp + -1
	if sq != 0 {
		sp = sq
		hj = hj + 16
		goto lw
	}
lv:
	Jw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if Jw == 0 {
		goto R
	}
	df = sn
	goto aK
li:
	sm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fn1061(m, sm)
	a = m.M
	df = sm
	goto aK
lh:
	Ju = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if Ju == 0 {
		goto R
	}
	Jv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	df = Jv
	goto aK
lg:
	Js = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if Js == 0 {
		goto R
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	df = Jt
	goto aK
le:
	sh = hi ^ -2147483648
	goto lf
lx:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	b5 = b + 72
	ht = 0
	Kq = m.G0
	eS = Kq - 16
	m.G0 = eS
	tl = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	if tl == ht {
		eV = ht
		goto bz
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	eT = *(*int32)(unsafe.Add(a, uint32(b5)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	tm = int32(uint32(eT-dm) >> 5)
	Ks = base.B2i32(eT == dm)
	if eT == dm {
		goto ly
	}
	tn = tm
	eU = dm
lz:
	Fn1061(m, eU)
	a = m.M
	Fn1061(m, eU+16)
	a = m.M
	to = tn + -1
	if to != 0 {
		tn = to
		eU = eU + 32
		goto lz
	}
ly:
	if Kr == 0 {
		goto lA
	}
	Fn1867(m, tl)
	a = m.M
lA:
	if eT == dm {
		eV = ht
		goto bz
	}
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = tp
	Kt = Fn1184(m, tp+tm, eS+12, 1106512)
	a = m.M
	eV = Kt
bz:
	Ku = *(*int32)(unsafe.Add(a, uint32(b5)))
	if Ku == -1 {
		goto lB
	}
	Fn1061(m, b5)
	a = m.M
lB:
	m.G0 = eS + 16
	if eV == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	goto b
bv:
	Ko = m.G0
	tk = 16
	b4 = Ko - tk
	m.G0 = b4
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b4))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(b4)
	Kp = Fn1273(m, 1060390, b4+8)
	a = m.M
	m.G0 = b4 + tk
	cx = tj
	eW = Kp
	goto aX
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ti
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hs
	if base.I32_wrap_i64(i6)&1 != 0 {
		goto lx
	}
	tj = hs
	goto bv
lC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu + 1
	tg = bd + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tg
	Km = m.G0
	th = 16
	b3 = Km - th
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b3))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(b3)
	Kn = Fn1273(m, 1060410, b3+8)
	a = m.M
	m.G0 = b3 + th
	cx = tg
	eW = Kn
	goto aX
lD:
	Kl = m.G0
	tf = 16
	cw = Kl - tf
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cw))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = base.I64_extend_i32_u(tf)<<32 | base.I64_extend_i32_u(cw)
	Fn92(m, 1050220, cw+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lE:
	Kk = m.G0
	te = 16
	cv = Kk - te
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(cv))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = base.I64_extend_i32_u(te)<<32 | base.I64_extend_i32_u(cv)
	Fn92(m, 1050220, cv+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lF:
	hs = dh
	i6 = fM
	ti = int32(uint32(sC+-32)>>5) + 1
	i7 = fN
	goto bA
bB:
	ta = bd + 32
	if ta != dh {
		bd = ta
		dI = fM
		cu = cu + 1
		fI = fN
		goto kb
	}
	goto lF
lG:
	if dI != 0 {
		goto lC
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s6 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s6
	if s5 == s6 {
		goto lD
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = J5
	zS = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = zS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s5
	t = b + 8
	bg = b + 48
	dl = 0
	J6 = m.G0
	l = J6 - 32
	m.G0 = l
	s7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if s7 < dl {
		goto lH
	}
	s8 = 21
lI:
	switch s8 + -1 {
	case 0:
		goto lJ
	case 1:
		goto lK
	case 2:
		goto lL
	case 3:
		goto lM
	case 4:
		goto lN
	case 5:
		goto lO
	case 6:
		goto lP
	case 7:
		goto lQ
	default:
	}
	J7 = Fn1179(m, bg, l+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J7
lR:
	m.G0 = l + 32
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Kg == 0 {
		goto lS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu + 1
	s9 = bd + 32
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s9
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = s9
	eW = Kh
	goto aX
kc:
	hs = bd + 32
	i6 = dI
	ti = cu
	i7 = fI
	goto bA
S:
	if dj == 0 {
		goto lG
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sU = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sU
	if sT == sU {
		goto lE
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = JZ
	zR = *(*int64)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = zR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sT
	bf = b + 48
	hp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hp < 0 {
		goto lT
	}
	sV = 21
lU:
	switch sV {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto T
	case 12:
		goto lV
	case 14:
		goto lW
	case 17, 19:
		goto lX
	case 20:
		goto lY
	default:
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if sX == 0 {
		goto lZ
	}
	sY = sX
	eQ = sW
l0:
	Fn1061(m, eQ)
	a = m.M
	Fn1061(m, eQ+16)
	a = m.M
	sZ = sY + -1
	if sZ != 0 {
		sY = sZ
		eQ = eQ + 32
		goto l0
	}
lZ:
	if hp == 0 {
		goto T
	}
	dk = sW
aM:
	Fn1867(m, dk)
	a = m.M
T:
	fM = dI
	fN = fI
	goto bB
m:
	be = b + 48
	hn = *(*int32)(unsafe.Add(a, uint32(be)))
	if hn < 0 {
		goto l1
	}
	sJ = 21
l2:
	switch sJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto U
	case 12:
		goto l3
	case 14:
		goto l4
	case 17, 19:
		goto l5
	case 20:
		goto l6
	default:
	}
	sK = *(*int32)(unsafe.Add(a, uint32(be)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if sL == 0 {
		goto l7
	}
	sM = sL
	eP = sK
l8:
	Fn1061(m, eP)
	a = m.M
	Fn1061(m, eP+16)
	a = m.M
	sN = sM + -1
	if sN != 0 {
		sM = sN
		eP = eP + 32
		goto l8
	}
l7:
	if hn == 0 {
		goto U
	}
	di = sK
aN:
	Fn1867(m, di)
	a = m.M
U:
	dj = b2
	goto S
kk:
	sH = 1
	JR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if JR != 2 {
		b2 = sH
		goto m
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(sI))))
	if JS != 105 {
		b2 = sH
		goto m
	}
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(sI)+1)))
	b2 = base.B2i32(JT != 100)
	goto m
kj:
	sG = 1
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if JN != 2 {
		eO = sG
		goto bC
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if JO != 105 {
		eO = sG
		goto bC
	}
	JP = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+1)))
	eO = base.B2i32(JP != 100)
bC:
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if JQ == 0 {
		dj = eO
		goto S
	}
	Fn1868(m, hm)
	a = m.M
	dj = eO
	goto S
ki:
	JK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if JK != 2 {
		b2 = 1
		goto m
	}
	JL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	JM = int32(*(*uint16)(unsafe.Add(a, uint32(JL))))
	b2 = base.B2i32(JM != 25705)
	goto m
kh:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if JH != 2 {
		hl = 1
		goto l9
	}
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(sF))))
	hl = base.B2i32(JI != 25705)
l9:
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if JJ == 0 {
		dj = hl
		goto S
	}
	Fn1868(m, sF)
	a = m.M
	dj = hl
	goto S
kg:
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	b2 = base.B2i32(zQ != 0)
	goto m
kf:
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	b2 = base.B2i32(JG != 0)
	goto m
kd:
	sE = eN ^ -2147483648
	goto ke
l6:
	sP = *(*int32)(unsafe.Add(a, uint32(be)+8))
	sQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if sQ == 0 {
		goto ma
	}
	sR = sQ
	ho = sP
mb:
	Fn1061(m, ho)
	a = m.M
	sS = sR + -1
	if sS != 0 {
		sR = sS
		ho = ho + 16
		goto mb
	}
ma:
	JY = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if JY == 0 {
		goto U
	}
	di = sP
	goto aN
l5:
	sO = *(*int32)(unsafe.Add(a, uint32(be)+4))
	Fn1061(m, sO)
	a = m.M
	di = sO
	goto aN
l4:
	JW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if JW == 0 {
		goto U
	}
	JX = *(*int32)(unsafe.Add(a, uint32(be)+8))
	di = JX
	goto aN
l3:
	JU = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if JU == 0 {
		goto U
	}
	JV = *(*int32)(unsafe.Add(a, uint32(be)+8))
	di = JV
	goto aN
l1:
	sJ = hn ^ -2147483648
	goto l2
lY:
	s1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if s2 == 0 {
		goto mc
	}
	s3 = s2
	hq = s1
md:
	Fn1061(m, hq)
	a = m.M
	s4 = s3 + -1
	if s4 != 0 {
		s3 = s4
		hq = hq + 16
		goto md
	}
mc:
	J4 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if J4 == 0 {
		goto T
	}
	dk = s1
	goto aM
lX:
	s0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	Fn1061(m, s0)
	a = m.M
	dk = s0
	goto aM
lW:
	J2 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if J2 == 0 {
		goto T
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	dk = J3
	goto aM
lV:
	J0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if J0 == 0 {
		goto T
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	dk = J1
	goto aM
lT:
	sV = hp ^ -2147483648
	goto lU
k:
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	Fn1061(m, bg)
	a = m.M
	goto lR
aO:
	bE = 0
	goto k
lQ:
	fL = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	if -1 < fL {
		goto me
	}
	Ke = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(Ke)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fL
	Kf = Fn1573(m, l+8, l+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Kf
	bE = 1
	goto k
lP:
	hr = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if -1 < hr {
		goto mf
	}
	Kc = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(Kc)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_s(hr)
	Kd = Fn1573(m, l+8, l+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Kd
	bE = 1
	goto k
lO:
	fK = int64(*(*int16)(unsafe.Add(a, uint32(bg)+4)))
	if -1 < fK {
		goto mg
	}
	Ka = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(Ka)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fK
	Kb = Fn1573(m, l+8, l+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Kb
	bE = 1
	goto k
lN:
	fJ = int64(*(*int8)(unsafe.Add(a, uint32(bg)+4)))
	if -1 < fJ {
		goto mh
	}
	J8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(J8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fJ
	J9 = Fn1573(m, l+8, l+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J9
	bE = 1
	goto k
lM:
	zW = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = zW
	bE = dl
	goto k
lL:
	zV = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+4)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = zV
	bE = dl
	goto k
lK:
	zU = int64(*(*uint16)(unsafe.Add(a, uint32(bg)+4)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = zU
	bE = dl
	goto k
lJ:
	zT = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = zT
	bE = dl
	goto k
lH:
	s8 = s7 ^ -2147483648
	goto lI
mh:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fJ
	goto aO
mg:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fK
	goto aO
mf:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(hr)
	goto aO
me:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fL
	goto aO
lS:
	zX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fM = 1
	fN = zX
	goto bB
ks:
	tx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ty == 0 {
		goto mi
	}
	tz = ty
	hv = tx
mj:
	Fn1061(m, hv)
	a = m.M
	tA = tz + -1
	if tA != 0 {
		tz = tA
		hv = hv + 16
		goto mj
	}
mi:
	Kz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Kz == 0 {
		goto N
	}
	dn = tx
	goto aG
kr:
	tw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1061(m, tw)
	a = m.M
	dn = tw
	goto aG
kq:
	Kx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Kx == 0 {
		goto N
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dn = Ky
	goto aG
kp:
	Kv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Kv == 0 {
		goto N
	}
	Kw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dn = Kw
	goto aG
kn:
	tr = hu ^ -2147483648
	goto ko
kA:
	tH = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if tI == 0 {
		goto mk
	}
	tJ = tI
	hx = tH
ml:
	Fn1061(m, hx)
	a = m.M
	tK = tJ + -1
	if tK != 0 {
		tJ = tK
		hx = hx + 16
		goto ml
	}
mk:
	KE = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if KE == 0 {
		goto O
	}
	do = tH
	goto aH
kz:
	tG = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Fn1061(m, tG)
	a = m.M
	do = tG
	goto aH
ky:
	KC = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if KC == 0 {
		goto O
	}
	KD = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	do = KD
	goto aH
kx:
	KA = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if KA == 0 {
		goto O
	}
	KB = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	do = KB
	goto aH
kv:
	tB = hw ^ -2147483648
	goto kw
kI:
	tS = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	tT = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if tT == 0 {
		goto mm
	}
	tU = tT
	hz = tS
mn:
	Fn1061(m, hz)
	a = m.M
	tV = tU + -1
	if tV != 0 {
		tU = tV
		hz = hz + 16
		goto mn
	}
mm:
	KK = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if KK == 0 {
		goto P
	}
	dp = tS
	goto aI
kH:
	tR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Fn1061(m, tR)
	a = m.M
	dp = tR
	goto aI
kG:
	KI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if KI == 0 {
		goto P
	}
	KJ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	dp = KJ
	goto aI
kF:
	KG = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if KG == 0 {
		goto P
	}
	KH = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	dp = KH
	goto aI
kD:
	tM = hy ^ -2147483648
	goto kE
fV:
	KM = m.G0
	t1 = 16
	b6 = KM - t1
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b6))) = 1103504
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(b6)
	KN = Fn1273(m, 1060390, b6+8)
	a = m.M
	m.G0 = b6 + t1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = KN
	t2 = e0
	goto be
fs:
	uw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ux = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ux == 0 {
		goto mo
	}
	uy = ux
	hG = uw
mp:
	Fn1061(m, hG)
	a = m.M
	uz = uy + -1
	if uz != 0 {
		uy = uz
		hG = hG + 16
		goto mp
	}
mo:
	K8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if K8 == 0 {
		goto A
	}
	dw = uw
	goto an
fr:
	uv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn1061(m, uv)
	a = m.M
	dw = uv
	goto an
fq:
	K6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if K6 == 0 {
		goto A
	}
	K7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dw = K7
	goto an
fp:
	K4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if K4 == 0 {
		goto A
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dw = K5
	goto an
fn:
	uq = hF ^ -2147483648
	goto fo
fA:
	uG = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	uH = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if uH == 0 {
		goto mq
	}
	uI = uH
	hI = uG
mr:
	Fn1061(m, hI)
	a = m.M
	uJ = uI + -1
	if uJ != 0 {
		uI = uJ
		hI = hI + 16
		goto mr
	}
mq:
	Ld = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if Ld == 0 {
		goto B
	}
	dx = uG
	goto ao
fz:
	uF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Fn1061(m, uF)
	a = m.M
	dx = uF
	goto ao
fy:
	Lb = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if Lb == 0 {
		goto B
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	dx = Lc
	goto ao
fx:
	K9 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if K9 == 0 {
		goto B
	}
	La = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	dx = La
	goto ao
fv:
	uA = hH ^ -2147483648
	goto fw
fI:
	uR = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if uS == 0 {
		goto ms
	}
	uT = uS
	hK = uR
mt:
	Fn1061(m, hK)
	a = m.M
	uU = uT + -1
	if uU != 0 {
		uT = uU
		hK = hK + 16
		goto mt
	}
ms:
	Lj = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Lj == 0 {
		goto C
	}
	dy = uR
	goto ap
fH:
	uQ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	Fn1061(m, uQ)
	a = m.M
	dy = uQ
	goto ap
fG:
	Lh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Lh == 0 {
		goto C
	}
	Li = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	dy = Li
	goto ap
fF:
	Lf = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if Lf == 0 {
		goto C
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	dy = Lg
	goto ap
fD:
	uL = hJ ^ -2147483648
	goto fE
fh:
	u3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	u4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if u4 == 0 {
		goto mu
	}
	u5 = u4
	hM = u3
mv:
	Fn1061(m, hM)
	a = m.M
	u6 = u5 + -1
	if u6 != 0 {
		u5 = u6
		hM = hM + 16
		goto mv
	}
mu:
	Lo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Lo == 0 {
		goto z
	}
	dz = u3
	goto am
fg:
	u2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn1061(m, u2)
	a = m.M
	dz = u2
	goto am
ff:
	Lm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Lm == 0 {
		goto z
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dz = Ln
	goto am
fe:
	Lk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if Lk == 0 {
		goto z
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dz = Ll
	goto am
fc:
	uX = hL ^ -2147483648
	goto fd
eM:
	vn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	vo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if vo == 0 {
		goto mw
	}
	vp = vo
	hP = vn
mx:
	Fn1061(m, hP)
	a = m.M
	vq = vp + -1
	if vq != 0 {
		vp = vq
		hP = hP + 16
		goto mx
	}
mw:
	LA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if LA == 0 {
		goto w
	}
	dB = vn
	goto ai
eL:
	vm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn1061(m, vm)
	a = m.M
	dB = vm
	goto ai
eK:
	Ly = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Ly == 0 {
		goto w
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dB = Lz
	goto ai
eJ:
	Lw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Lw == 0 {
		goto w
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dB = Lx
	goto ai
eH:
	vh = hO ^ -2147483648
	goto eI
eU:
	vx = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	vy = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if vy == 0 {
		goto my
	}
	vz = vy
	hR = vx
mz:
	Fn1061(m, hR)
	a = m.M
	vA = vz + -1
	if vA != 0 {
		vz = vA
		hR = hR + 16
		goto mz
	}
my:
	LF = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if LF == 0 {
		goto x
	}
	dC = vx
	goto aj
eT:
	vw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Fn1061(m, vw)
	a = m.M
	dC = vw
	goto aj
eS:
	LD = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if LD == 0 {
		goto x
	}
	LE = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	dC = LE
	goto aj
eR:
	LB = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if LB == 0 {
		goto x
	}
	LC = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	dC = LC
	goto aj
eP:
	vr = hQ ^ -2147483648
	goto eQ
e2:
	vI = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	vJ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if vJ == 0 {
		goto mA
	}
	vK = vJ
	hT = vI
mB:
	Fn1061(m, hT)
	a = m.M
	vL = vK + -1
	if vL != 0 {
		vK = vL
		hT = hT + 16
		goto mB
	}
mA:
	LL = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if LL == 0 {
		goto y
	}
	dD = vI
	goto ak
e1:
	vH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Fn1061(m, vH)
	a = m.M
	dD = vH
	goto ak
e0:
	LJ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if LJ == 0 {
		goto y
	}
	LK = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	dD = LK
	goto ak
eZ:
	LH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if LH == 0 {
		goto y
	}
	LI = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	dD = LI
	goto ak
eX:
	vC = hS ^ -2147483648
	goto eY
}
func Fn1229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, f8, b, bb, cj, f9, ga, ck, cl, gb, cm, s, gc, gd, ge, cn int32
	var co, gf, cp, t, gg, gh, gi, cq, cr, gj, cs, u, gk, gl, gm, ct int32
	var cu, gn, cv, v, gp, gq, gr, cw, cx, gs, cy, w, gt, gu, gv, cz int32
	var cA, gw, cB, x, gx, gy, gz, cC, cD, gA, cE, y, gB, gC, gD, cF int32
	var cG, gE, cH, z, gF, gG, gH, cI, cJ, gI, cK, A, gJ, gK, gL, cL int32
	var cM, gM, cN, B, gN, gO, gP, cO, cP, gQ, cQ, C, gR, gS, Z, gT int32
	var c, bD, cR, gU, cS, cT, gV, gW, gX, bc, gY, gZ, g0, bE, g1, ah int32
	var cU, g2, g3, g4, g5, g6, g7, cV, cW, g8, cX, D, g9, ha, bF, hb int32
	var ai, cY, hc, hd, he, hf, hg, hh, cZ, c0, hi, c1, E, hj, hk, bG int32
	var c2, hl, c3, F, hm, hn, bH, bI, ho, c4, aD, hp, hq, hr, c5, c6 int32
	var hs, c7, G, ht, hu, bJ, c8, hv, c9, aE, hw, hx, hy, f, bd, aj int32
	var da, bK, db, hz, g, H, aF, hA, d, dc, dd, hB, hC, hD, hE, hF int32
	var bL, hG, hH, hI, hJ, X, hK, hL, bM, de, hM, hN, hO, be, df, bN int32
	var dg, hP, dh, di, hQ, hR, dj, hS, dk, Q, hT, bf, dl, bO, hU, dm int32
	var aG, dn, hV, hW, aa, bg, hX, do, hY, k, dp, bP, dq, dr, ds, dt int32
	var bh, du, hZ, h0, h1, h2, dv, dw, dx, dy, bQ, dz, h3, aH, dA, h4 int32
	var dB, R, h5, h6, dC, h7, dD, S, h8, av, dE, dF, aI, dG, dH, T int32
	var ab, dI, h, U, I, o, p, J, q, aJ, aK, bi, h9, dJ, dK, dL int32
	var dM, aL, ia, ib, ic, id, ie, aM, ig, bj, ih, ii, ij, ik, il, l int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, r, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, dN, dO, iM, dP, bk int32
	var iN, aN, iO, ac, K, bR, dQ, dR, dS, dT, bl, dU, iP, iQ, iR, iS int32
	var dV, dW, dX, dY, bS, dZ, iT, aO, aP, d0, d1, iU, L, bT, d2, d3 int32
	var d4, d5, bm, d6, iV, iW, iX, iY, d7, d8, d9, ea, bU, eb, iZ, aQ int32
	var ec, ed, i0, i, N, aR, i1, e, ee, ef, i2, i3, i4, i5, i6, bV int32
	var i7, i8, i9, ja, Y, jb, eg, jc, eh, jd, ei, ak, je, ej, jf, ek int32
	var al, jg, jh, ji, el, aw, jj, em, ax, en, jk, eo, am, jl, ep, eq int32
	var jm, er, es, jn, jo, jp, jq, jr, et, ay, eu, ev, js, ew, ex, jt int32
	var ju, jv, jw, jx, jy, ey, az, aS, aT, aU, aV, aW, aX, aY, ez, bW int32
	var eA, jz, eB, V, jA, aA, eC, bn, aZ, bX, bo, bp, eD, eE, eF, jB int32
	var jC, jD, eG, an, jE, jF, eH, ao, jG, jH, bq, jI, eI, jJ, a0, eJ int32
	var jK, jL, eK, eL, eM, eN, eO, eP, jM, eQ, ap, jN, ad, aq, ar, ae int32
	var af, as, ag, jO, bY, bZ, eR, b0, b1, b2, b3, eS, eT, aB, a1, br int32
	var eU, bs, eV, eW, jP, jQ, at, jR, j, eX, b4, eY, eZ, e0, e1, bt int32
	var e2, jS, jT, jU, jV, e3, e4, e5, e6, b5, e7, jW, a2, O, b6, e8 int32
	var e9, fa, fb, bu, fc, jX, jY, jZ, j0, fd, fe, ff, fg, b7, fh, j1 int32
	var a3, fi, j2, P, b8, fj, fk, fl, fm, bv, fn, j3, j4, j5, j6, fo int32
	var fp, fq, fr, b9, fs, j7, a4, au, ca, j8, bw, ft, j9, bx, a5, fu int32
	var ka, fv, by, fw, fx, kb, bz, kc, kd, bA, bB, ke, a6, n, fy, cb int32
	var fz, fA, fB, fC, bC, fD, kf, kg, kh, ki, fE, fF, fG, fH, cc, fI int32
	var kj, a7, fJ int32
	var kk, kl, fK, km, kn, ko, fL, kp, kq, kr, fM, ks, kt, ku, fN, kv int64
	var kw, kx, fO, ky, kz, kA, fP, kB, kC, kD, fQ, kE, kF, kG, fR, kH int64
	var kI, kJ, fS, kK, kL, fT, kM, kN, fU, kO, kP, kQ, fV, kR, kS, kT int64
	var fW, kU, kV, fX, kW, kX, kY, kZ, fY, k0, k1, k2, k3, k4, k5, k6 int64
	var cd, ce, cf, k7, k8, k9, la, fZ, lb, lc, ld, le, lf, f0, f1, lg int64
	var lh, li, lj, lk, aC, a8, ll, lm, ln, f2, f3, f4, lo, lp, lq, lr int64
	var ls, lt, cg, ch, ci, lu, lv, lw, a9, ba, f5, f6, f7, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK float32
	var lL float64
	_, _ = hY, ka
	W = 0
	f8 = m.G0
	b = f8 - 144
	m.G0 = b
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bb < W {
		goto R
	}
	cj = 21
S:
	switch cj {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	case 12:
		goto ae
	case 13:
		goto af
	case 14:
		goto ag
	case 15:
		goto ah
	case 16:
		goto ai
	case 17:
		goto aj
	case 18:
		goto ak
	case 19:
		goto al
	case 20:
		goto am
	case 21:
		goto an
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ga)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(f9)
	ck = 8
	cl = b + ck
	gb = m.G0
	cm = 48
	s = gb - cm
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 143
	kk = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kl
	fK = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fK)%64) | base.I64_extend_i32_u(s+ck)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fK)%64) | base.I64_extend_i32_u(s+16)
	gc = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + cm
	gd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gc
a:
	m.G0 = b + 144
	return
D:
	if aj == a6 {
		goto ao
	}
	n = a6
	fy = int32(uint32(aj-a6) >> 4)
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	if cb < 0 {
		goto aq
	}
	fz = 21
ar:
	switch fz {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto as
	case 14:
		goto at
	case 17, 19:
		goto au
	case 20:
		goto av
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fB == 0 {
		goto aw
	}
	fC = fB
	bC = fA
ax:
	Fn1061(m, bC)
	a = m.M
	Fn1061(m, bC+16)
	a = m.M
	fD = fC + -1
	if fD != 0 {
		fC = fD
		bC = bC + 32
		goto ax
	}
aw:
	if cb == 0 {
		goto h
	}
	a7 = fA
q:
	Fn1867(m, a7)
	a = m.M
h:
	fJ = fy + -1
	if fJ != 0 {
		n = n + 16
		fy = fJ
		goto ap
	}
ao:
	if da == 0 {
		goto a
	}
	Fn1868(m, f)
	a = m.M
	goto a
r:
	ke = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ke)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	a6 = bA
	goto D
i:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if jR != 255 {
		goto ay
	}
	if aI == at {
		goto az
	}
	j = at
	eX = int32(uint32(aI-at) >> 5)
aA:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b4 < 0 {
		goto aB
	}
	eY = 21
aC:
	switch eY {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto aD
	case 14:
		goto aE
	case 17, 19:
		goto aF
	case 20:
		goto aG
	default:
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e0 == 0 {
		goto aH
	}
	e1 = e0
	bt = eZ
aI:
	Fn1061(m, bt)
	a = m.M
	Fn1061(m, bt+16)
	a = m.M
	e2 = e1 + -1
	if e2 != 0 {
		e1 = e2
		bt = bt + 32
		goto aI
	}
aH:
	if b4 == 0 {
		goto j
	}
	a2 = eZ
s:
	Fn1867(m, a2)
	a = m.M
j:
	O = j + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b6 < 0 {
		goto aJ
	}
	e8 = 21
aK:
	switch e8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto aL
	case 14:
		goto aM
	case 17, 19:
		goto aN
	case 20:
		goto aO
	default:
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if fa == 0 {
		goto aP
	}
	fb = fa
	bu = e9
aQ:
	Fn1061(m, bu)
	a = m.M
	Fn1061(m, bu+16)
	a = m.M
	fc = fb + -1
	if fc != 0 {
		fb = fc
		bu = bu + 32
		goto aQ
	}
aP:
	if b6 == 0 {
		goto k
	}
	a3 = e9
t:
	Fn1867(m, a3)
	a = m.M
k:
	fi = eX + -1
	if fi != 0 {
		j = j + 32
		eX = fi
		goto aA
	}
az:
	if bb != 0 {
		Fn1868(m, av)
		a = m.M
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j2 == -1 {
		goto a
	}
	P = b + 80
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b8 < 0 {
		goto aR
	}
	fj = 21
aS:
	switch fj {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto aT
	case 14:
		goto aU
	case 17, 19:
		goto aV
	case 20:
		goto aW
	default:
	}
	fk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if fl == 0 {
		goto aX
	}
	fm = fl
	bv = fk
aY:
	Fn1061(m, bv)
	a = m.M
	Fn1061(m, bv+16)
	a = m.M
	fn = fm + -1
	if fn != 0 {
		fm = fn
		bv = bv + 32
		goto aY
	}
aX:
	if b8 == 0 {
		goto l
	}
	a4 = fk
u:
	Fn1867(m, a4)
	a = m.M
l:
	goto a
v:
	eU = 3
	if a1&eU != eU {
		at = aB
		goto i
	}
	bs = br<<8 | a1&252
	eV = bs + 12
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW + -1
	if eW != 0 {
		at = aB
		goto i
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if jP != 0 {
		jQ = *(*int32)(unsafe.Add(a, uint32(bs+4)))
		Fn1868(m, jQ)
		a = m.M
	}
	Fn1868(m, bs)
	a = m.M
	at = aB
	goto i
I:
	if bZ == 0 {
		goto aZ
	}
	b3 = b1
	eS = bZ
a0:
	Fn1077(m, b3)
	a = m.M
	eT = eS + -1
	if eT != 0 {
		b3 = b3 + 40
		eS = eT
		goto a0
	}
aZ:
	if eR == 0 {
		aB = bY
		a1 = b0
		br = b2
		goto v
	}
	Fn1868(m, b1)
	a = m.M
	aB = bY
	a1 = b0
	br = b2
	goto v
g:
	jO = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jO)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	if ae == -1 {
		aB = ad
		a1 = af
		br = ag
		goto v
	}
	bY = ad
	bZ = ar
	eR = ae
	b0 = af
	b1 = as
	b2 = ag
	goto I
J:
	jM = m.G0
	eQ = 16
	ap = jM - eQ
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ap)
	jN = Fn1273(m, 1060390, ap+8)
	a = m.M
	m.G0 = ap + eQ
	ad = eK
	aq = jN
	ar = eL
	ae = eM
	af = eN
	as = eO
	ag = eP
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	if base.I32_wrap_i64(f6)&1 == 0 {
		eK = aA
		eL = bn
		eM = aZ
		eN = bX
		eO = bo
		eP = bp
		goto J
	}
	eF = bX & 255
	if eF == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp<<8 | eF
	if aZ == -1 {
		goto a2
	}
	jB = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jB)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	lx = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+123)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = ly
	jC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+131)) = jC
	lz = *(*int64)(unsafe.Add(a, uint32(b)+127))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lz
	at = aA
	goto i
E:
	eA = 1
	jz = m.G0
	eB = 32
	V = jz - eB
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 1104664
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eA
	f5 = 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f5)%64) | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = base.I64_extend_i32_u(eA)<<(uint(f5)%64) | base.I64_extend_i32_u(V+4)
	jA = Fn1273(m, 1049375, V+16)
	a = m.M
	m.G0 = V + eB
	bA = bW
	bB = jA
	goto r
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = dE << 5
	aI = av + dF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	if dE != 0 {
		goto a3
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	eK = av
	eL = W
	eM = -1
	eN = dG
	eO = W
	eP = W
	goto J
am:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = f + bd<<4
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bd == 0 {
		dC = f
		goto L
	}
	bK = f + 16
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if db == -1 {
		dC = bK
		goto L
	}
	hz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	k2 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
	g = b + 48
	H = b + 120
	aF = 0
	hA = m.G0
	d = hA - 32
	m.G0 = d
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if dc < aF {
		goto a4
	}
	dd = 21
a5:
	switch dd + -1 {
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
	hB = Fn1179(m, H, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hB
be:
	m.G0 = d + 32
	hK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if hK != 1 {
		goto bf
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bA = bK
	bB = hL
	goto r
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k0 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k1
	c8 = 8
	hv = m.G0
	c9 = 32
	aE = hv - c9
	m.G0 = aE
	hw = 9
	*(*uint8)(unsafe.Add(a, uint32(aE)+8)) = uint8(hw)
	hx = Fn1556(m, aE+c8, aE+31, 1105280)
	a = m.M
	hy = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hy)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hx
	Fn1061(m, b+c8)
	a = m.M
	m.G0 = aE + c9
	Fn1868(m, bJ)
	a = m.M
	goto a
ak:
	hr = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hr)
	c5 = 8
	c6 = b + c5
	hs = m.G0
	c7 = 48
	G = hs - c7
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 143
	kY = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = kZ
	fY = 32
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fY)%64) | base.I64_extend_i32_u(G+c5)
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fY)%64) | base.I64_extend_i32_u(G+16)
	ht = Fn1553(m, 1049437, G+32)
	a = m.M
	m.G0 = G + c7
	hu = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hu)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ht
	goto a
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kW = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kX
	bI = 8
	ho = m.G0
	c4 = 32
	aD = ho - c4
	m.G0 = aD
	*(*uint8)(unsafe.Add(a, uint32(aD)+8)) = uint8(bI)
	hp = Fn1556(m, aD+bI, aD+31, 1105280)
	a = m.M
	hq = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hp
	Fn1061(m, b+bI)
	a = m.M
	m.G0 = aD + c4
	Fn1868(m, bH)
	a = m.M
	goto a
ai:
	bG = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bG)
	c2 = b + bG
	hl = m.G0
	c3 = 48
	F = hl - c3
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 143
	kU = *(*int64)(unsafe.Add(a, uint32(c2)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(c2)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = kV
	fX = 32
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fX)%64) | base.I64_extend_i32_u(F+bG)
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fX)%64) | base.I64_extend_i32_u(F+16)
	hm = Fn1553(m, 1049437, F+32)
	a = m.M
	m.G0 = F + c3
	hn = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hm
	goto a
ah:
	kR = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	hh = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hh)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kR
	cZ = 8
	c0 = b + cZ
	hi = m.G0
	c1 = 48
	E = hi - c1
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b + 143
	kS = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = kT
	fW = 32
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fW)%64) | base.I64_extend_i32_u(E+cZ)
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fW)%64) | base.I64_extend_i32_u(E+16)
	hj = Fn1553(m, 1049437, E+32)
	a = m.M
	m.G0 = E + c1
	hk = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hk)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hj
	goto a
ag:
	bF = l1 + 4
	hb = m.G0
	ai = hb - 32
	m.G0 = ai
	cY = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = hc
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cY
	hd = 6
	*(*uint8)(unsafe.Add(a, uint32(ai)+8)) = uint8(hd)
	he = Fn1556(m, ai+8, ai+31, 1105280)
	a = m.M
	hf = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = he
	hg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hg == 0 {
		goto bg
	}
	Fn1867(m, cY)
	a = m.M
bg:
	m.G0 = ai + 32
	goto a
af:
	kO = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	g7 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g7)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kO
	cV = 8
	cW = b + cV
	g8 = m.G0
	cX = 48
	D = g8 - cX
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 143
	kP = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = kQ
	fV = 32
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fV)%64) | base.I64_extend_i32_u(D+cV)
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fV)%64) | base.I64_extend_i32_u(D+16)
	g9 = Fn1553(m, 1049437, D+32)
	a = m.M
	m.G0 = D + cX
	ha = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g9
	goto a
ae:
	bE = l1 + 4
	g1 = m.G0
	ah = g1 - 32
	m.G0 = ah
	cU = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = g2
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cU
	g3 = 5
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(g3)
	g4 = Fn1556(m, ah+8, ah+31, 1105280)
	a = m.M
	g5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if g6 == 0 {
		goto bh
	}
	Fn1867(m, cU)
	a = m.M
bh:
	m.G0 = ah + 32
	goto a
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = m.G0
	c = gT - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(Z) < 128 {
		goto bi
	}
	bD = Z&63 | -128
	cR = int32(uint32(Z) >> 6)
	if 2048 <= uint32(Z) {
		goto bj
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bD)
	gU = cR | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gU)
	bc = 2
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	gY = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gZ = Fn1556(m, c+8, c+31, 1105280)
	a = m.M
	g0 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gZ
	m.G0 = c + 32
	goto a
ac:
	lL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	gP = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gP)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lL
	cO = 8
	cP = b + cO
	gQ = m.G0
	cQ = 48
	C = gQ - cQ
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 143
	kM = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = kN
	fU = 32
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fU)%64) | base.I64_extend_i32_u(C+cO)
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fU)%64) | base.I64_extend_i32_u(C+16)
	gR = Fn1553(m, 1049437, C+32)
	a = m.M
	m.G0 = C + cQ
	gS = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gS)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gR
	goto a
ab:
	lK = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	gL = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gL)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_promote_f32(lK)
	cL = 8
	cM = b + cL
	gM = m.G0
	cN = 48
	B = gM - cN
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 143
	kK = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = kL
	fT = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fT)%64) | base.I64_extend_i32_u(B+cL)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fT)%64) | base.I64_extend_i32_u(B+16)
	gN = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + cN
	gO = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gO)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gN
	goto a
aa:
	kH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gH = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gH)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kH
	cI = 8
	cJ = b + cI
	gI = m.G0
	cK = 48
	A = gI - cK
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 143
	kI = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kJ
	fS = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fS)%64) | base.I64_extend_i32_u(A+cI)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fS)%64) | base.I64_extend_i32_u(A+16)
	gJ = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + cK
	gK = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gJ
	goto a
Z:
	kE = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gD = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kE
	cF = 8
	cG = b + cF
	gE = m.G0
	cH = 48
	z = gE - cH
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 143
	kF = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kG
	fR = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fR)%64) | base.I64_extend_i32_u(z+cF)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fR)%64) | base.I64_extend_i32_u(z+16)
	gF = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + cH
	gG = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gF
	goto a
Y:
	kB = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	gz = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gz)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kB
	cC = 8
	cD = b + cC
	gA = m.G0
	cE = 48
	y = gA - cE
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 143
	kC = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kD
	fQ = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fQ)%64) | base.I64_extend_i32_u(y+cC)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fQ)%64) | base.I64_extend_i32_u(y+16)
	gB = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + cE
	gC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gB
	goto a
X:
	ky = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	gv = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gv)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ky
	cz = 8
	cA = b + cz
	gw = m.G0
	cB = 48
	x = gw - cB
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 143
	kz = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(cA)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kA
	fP = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fP)%64) | base.I64_extend_i32_u(x+cz)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fP)%64) | base.I64_extend_i32_u(x+16)
	gx = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + cB
	gy = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gy)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gx
	goto a
W:
	kv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gr)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kv
	cw = 8
	cx = b + cw
	gs = m.G0
	cy = 48
	w = gs - cy
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 143
	kw = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kx
	fO = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fO)%64) | base.I64_extend_i32_u(w+cw)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fO)%64) | base.I64_extend_i32_u(w+16)
	gt = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + cy
	gu = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gt
	goto a
V:
	ks = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gm)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ks
	ct = 8
	cu = b + ct
	gn = m.G0
	cv = 48
	v = gn - cv
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 143
	kt = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ku
	fN = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fN)%64) | base.I64_extend_i32_u(v+ct)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fN)%64) | base.I64_extend_i32_u(v+16)
	gp = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + cv
	gq = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gp
	goto a
U:
	kp = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gi)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kp
	cq = 8
	cr = b + cq
	gj = m.G0
	cs = 48
	u = gj - cs
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 143
	kq = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kr
	fM = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fM)%64) | base.I64_extend_i32_u(u+cq)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fM)%64) | base.I64_extend_i32_u(u+16)
	gk = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + cs
	gl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
	goto a
T:
	km = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ge)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = km
	cn = 8
	co = b + cn
	gf = m.G0
	cp = 48
	t = gf - cp
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105280
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 143
	kn = *(*int64)(unsafe.Add(a, uint32(co)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ko
	fL = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fL)%64) | base.I64_extend_i32_u(t+cn)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fL)%64) | base.I64_extend_i32_u(t+16)
	gg = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + cp
	gh = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg
	goto a
R:
	cj = bb ^ -2147483648
	goto S
bi:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(Z)
	bc = 1
	goto F
bj:
	cS = int32(uint32(Z) >> 12)
	cT = cR&63 | -128
	if !(65535 < uint32(Z)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bD)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cT)
		gV = cS | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gV)
		bc = 3
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cT)
	gW = cS&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gW)
	gX = int32(uint32(Z)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gX)
	bc = 4
	goto F
bk:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lk
	goto a
L:
	h7 = m.G0
	dD = 32
	S = h7 - dD
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1104664
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	f1 = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f1)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(f1)%64) | base.I64_extend_i32_u(S+4)
	h8 = Fn1273(m, 1049375, S+16)
	a = m.M
	m.G0 = S + dD
	bA = dC
	bB = h8
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	Fn1061(m, H)
	a = m.M
	goto be
w:
	X = 0
	goto d
bd:
	cf = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if -1 < cf {
		goto bl
	}
	hI = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hI)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf
	hJ = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hJ
	X = 1
	goto d
bc:
	bL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < bL {
		goto bm
	}
	hG = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hG)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bL)
	hH = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hH
	X = 1
	goto d
bb:
	ce = int64(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if -1 < ce {
		goto bn
	}
	hE = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hE)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ce
	hF = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hF
	X = 1
	goto d
ba:
	cd = int64(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if -1 < cd {
		goto bo
	}
	hC = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hC)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cd
	hD = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hD
	X = 1
	goto d
a9:
	k6 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k6
	X = aF
	goto d
a8:
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k5
	X = aF
	goto d
a7:
	k4 = int64(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k4
	X = aF
	goto d
a6:
	k3 = int64(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k3
	X = aF
	goto d
a4:
	dd = dc ^ -2147483648
	goto a5
bo:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cd
	goto w
bn:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ce
	goto w
bm:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bL)
	goto w
bl:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cf
	goto w
bf:
	if bd == 1 {
		bW = bK
		goto E
	}
	bM = f + 32
	de = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if de == -1 {
		bW = bM
		goto E
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	hM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hM
	k8 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	Fn1181(m, b+48, b+120)
	a = m.M
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if hN == 0 {
		hO = *(*int32)(unsafe.Add(a, uint32(b)+52))
		bA = bM
		bB = hO
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be&255 == 0 {
		bW = bM
		goto E
	}
	df = 2
	if bd == df {
		dj = aj
		goto M
	}
	bN = f + 48
	dg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if dg == -1 {
		dj = bN
		goto M
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+52))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hP
	la = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	Fn1343(m, b+48, b+120)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if di != -1 {
		goto bp
	}
	bf = bN
	dl = dh
	bO = 3
bq:
	hU = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hU)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dl
	dm = 3
	if be&dm != dm {
		a6 = bf
		goto D
	}
	aG = be & -4
	dn = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dn + -1
	if dn != 0 {
		aa = bf
		bg = bO
		goto N
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if hV != 0 {
		hW = *(*int32)(unsafe.Add(a, uint32(aG+4)))
		Fn1868(m, hW)
		a = m.M
	}
	Fn1868(m, aG)
	a = m.M
	aa = bf
	bg = bO
N:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if hX == 255 {
		a6 = aa
		goto D
	}
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lf
	do = int32(uint32(aj-aa) >> 4)
	hY = base.B2i32(aj == aa)
	if aj == aa {
		goto br
	}
	k = aa
	dp = do
bs:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP < 0 {
		goto bt
	}
	dq = 21
bu:
	switch dq {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
	case 12:
		goto bv
	case 14:
		goto bw
	case 17, 19:
		goto bx
	case 20:
		goto by
	default:
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ds == 0 {
		goto bz
	}
	dt = ds
	bh = dr
bA:
	Fn1061(m, bh)
	a = m.M
	Fn1061(m, bh+16)
	a = m.M
	du = dt + -1
	if du != 0 {
		dt = du
		bh = bh + 32
		goto bA
	}
bz:
	if bP == 0 {
		goto m
	}
	aH = dr
x:
	Fn1867(m, aH)
	a = m.M
m:
	dA = dp + -1
	if dA != 0 {
		k = k + 16
		dp = dA
		goto bs
	}
br:
	if da != 0 {
		Fn1868(m, f)
		a = m.M
	}
	if aj == aa {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	h4 = m.G0
	dB = 32
	R = h4 - dB
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = do + bg
	f0 = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f0)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(f0)%64) | base.I64_extend_i32_u(R+4)
	h5 = Fn1273(m, 1049375, R+16)
	a = m.M
	m.G0 = R + dB
	h6 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h6)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h5
	Fn1077(m, b+8)
	a = m.M
	goto a
M:
	hS = m.G0
	dk = 32
	Q = hS - dk
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1104664
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 2
	fZ = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fZ)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fZ)%64) | base.I64_extend_i32_u(Q+4)
	hT = Fn1273(m, 1049375, Q+16)
	a = m.M
	m.G0 = Q + dk
	bf = dj
	dl = hT
	bO = df
	goto bq
bp:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hQ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = di
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	hR = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hR)
	aa = bN
	bg = 3
	goto N
by:
	dw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dx == 0 {
		goto bB
	}
	dy = dx
	bQ = dw
bC:
	Fn1061(m, bQ)
	a = m.M
	dz = dy + -1
	if dz != 0 {
		dy = dz
		bQ = bQ + 16
		goto bC
	}
bB:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h3 == 0 {
		goto m
	}
	aH = dw
	goto x
bx:
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, dv)
	a = m.M
	aH = dv
	goto x
bw:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h1 == 0 {
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = h2
	goto x
bv:
	hZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hZ == 0 {
		goto m
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = h0
	goto x
bt:
	dq = bP ^ -2147483648
	goto bu
a3:
	dH = 4
	T = b + 120 | dH
	ab = b + 80 | dH
	dI = 0
	h = av
	aC = 0
	U = dI
	I = W
	a8 = 0
	o = -1
	p = dI
	J = W
	q = W
	aJ = W
	aK = W
bD:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if bi == -1 {
		goto bE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h9
	ll = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if bi < 0 {
		goto bF
	}
	dJ = 21
bG:
	switch dJ + -1 {
	case 0:
		goto bH
	default:
	case 3:
		goto bI
	case 11:
		goto bJ
	case 12:
		goto bK
	case 13:
		goto bL
	case 14:
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	dN = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	dO = b + 120
	iM = m.G0
	dP = 16
	bk = iM - dP
	m.G0 = bk
	Fn1266(m, bk, dO)
	a = m.M
	iN = Fn1556(m, bk, b+143, 1104536)
	a = m.M
	Fn1061(m, dO)
	a = m.M
	m.G0 = bk + dP
	ad = dN
	aq = iN
	ar = I
	ae = o
	af = p
	as = J
	ag = q
	goto g
bN:
	aA = aI
	f6 = a9
	eC = int32(uint32(dF+-32)>>5) + 1
	bn = aS
	f7 = ba
	aZ = aT
	bX = aU
	bo = aV
	bp = aW
	eD = aX
	eE = aY
	goto K
n:
	switch aP & 255 {
	default:
	case 1:
		goto bO
	case 2:
		goto bP
	case 3:
		goto bQ
	}
	if aC == 1 {
		goto bR
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ed = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ed
	if ec == ed {
		goto bS
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i0
	lp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ec
	i = b + 48
	N = b + 120
	aR = 0
	i1 = m.G0
	e = i1 - 32
	m.G0 = e
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if ee < aR {
		goto bT
	}
	ef = 21
bU:
	switch ef + -1 {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	case 3:
		goto bY
	case 4:
		goto bZ
	case 5:
		goto b0
	case 6:
		goto b1
	case 7:
		goto b2
	default:
	}
	i2 = Fn1179(m, N, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i2
b3:
	m.G0 = e + 32
	jb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if jb == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	eg = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eg
	jc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = eg
	aq = jc
	ar = I
	ae = o
	af = p
	as = J
	ag = q
	goto g
f:
	K = b + 120
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if bR < 0 {
		goto b5
	}
	dQ = 21
b6:
	switch dQ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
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
	dR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if dS == 0 {
		goto cb
	}
	dT = dS
	bl = dR
cc:
	Fn1061(m, bl)
	a = m.M
	Fn1061(m, bl+16)
	a = m.M
	dU = dT + -1
	if dU != 0 {
		dT = dU
		bl = bl + 32
		goto cc
	}
cb:
	if bR == 0 {
		goto o
	}
	aO = dR
y:
	Fn1867(m, aO)
	a = m.M
o:
	aP = ac
	goto n
b:
	ac = 3
	goto f
z:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if iO == 0 {
		aP = aN
		goto n
	}
	Fn1868(m, l)
	a = m.M
	aP = aN
	goto n
c:
	aN = 3
	goto z
bE:
	aA = h + 32
	f6 = aC
	eC = U
	bn = I
	f7 = a8
	aZ = o
	bX = p
	bo = J
	bp = q
	eD = aJ
	eE = aK
	goto K
O:
	ac = 2
	goto f
bM:
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	switch iz + -2 {
	case 0:
		goto cd
	default:
		goto b
	case 2:
		goto ce
	case 4:
		goto cf
	}
bL:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	im = *(*int32)(unsafe.Add(a, uint32(b)+132))
	switch im + -2 {
	case 0:
		goto cg
	default:
		goto c
	case 2:
		goto ch
	case 4:
		goto ci
	}
bK:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+128))
	switch ih + -2 {
	case 0:
		goto cj
	default:
		goto b
	case 2:
		goto ck
	case 4:
		goto cl
	}
bJ:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+132))
	switch ia + -2 {
	case 0:
		goto cm
	default:
	case 2:
		goto cn
	case 4:
		goto co
	}
G:
	aM = 3
H:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ig == 0 {
		aP = aM
		goto n
	}
	Fn1868(m, aL)
	a = m.M
	aP = aM
	goto n
bI:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	f3 = 3
	if uint64(f2) < uint64(f3) {
		goto cp
	}
	f4 = f3
cq:
	ac = base.I32_wrap_i64(f4)
	goto f
bH:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	dL = 3
	if uint32(dK) < uint32(dL) {
		goto cr
	}
	dM = dL
cs:
	ac = dM
	goto f
bF:
	dJ = bi ^ -2147483648
	goto bG
cr:
	dM = dK
	goto cs
cp:
	f4 = f2
	goto cq
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ie != 1936159329 {
		goto G
	}
	aM = 2
	goto H
co:
	ic = *(*int32)(unsafe.Add(a, uint32(aL)))
	id = int32(*(*uint16)(unsafe.Add(a, uint32(aL+4))))
	if ic^1868787823|(id^25956) != 0 {
		goto G
	}
	aM = 1
	goto H
cm:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if ib != 25705 {
		goto G
	}
	aM = 0
	goto H
ck:
	il = *(*int32)(unsafe.Add(a, uint32(bj)))
	if il == 1936159329 {
		goto O
	}
	goto b
cl:
	ij = *(*int32)(unsafe.Add(a, uint32(bj)))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(bj+4))))
	if ij^1868787823|(ik^25956) != 0 {
		goto b
	}
	ac = 1
	goto f
cj:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if ii != 25705 {
		goto b
	}
	ac = 0
	goto f
ch:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iv != 97 {
		goto c
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iw != 114 {
		goto c
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ix != 103 {
		goto c
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if iy != 115 {
		goto c
	}
	aN = 2
	goto z
ci:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ip != 111 {
		goto c
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iq != 112 {
		goto c
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ir != 99 {
		goto c
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if is != 111 {
		goto c
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if it != 100 {
		goto c
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if iu != 101 {
		goto c
	}
	aN = 1
	goto z
cg:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if in != 105 {
		goto c
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if io != 100 {
		goto c
	}
	aN = 0
	goto z
ce:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if iI != 97 {
		goto b
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if iJ != 114 {
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iK != 103 {
		goto b
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if iL != 115 {
		goto b
	}
	goto O
cf:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if iC != 111 {
		goto b
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if iD != 112 {
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if iE != 99 {
		goto b
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if iF != 111 {
		goto b
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if iG != 100 {
		goto b
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if iH != 101 {
		goto b
	}
	ac = 1
	goto f
cd:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if iA != 105 {
		goto b
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if iB != 100 {
		goto b
	}
	ac = 0
	goto f
ca:
	dW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dX == 0 {
		goto ct
	}
	dY = dX
	bS = dW
cu:
	Fn1061(m, bS)
	a = m.M
	dZ = dY + -1
	if dZ != 0 {
		dY = dZ
		bS = bS + 16
		goto cu
	}
ct:
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iT == 0 {
		goto o
	}
	aO = dW
	goto y
b9:
	dV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Fn1061(m, dV)
	a = m.M
	aO = dV
	goto y
b8:
	iR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iR == 0 {
		goto o
	}
	iS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = iS
	goto y
b7:
	iP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iP == 0 {
		goto o
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = iQ
	goto y
b5:
	dQ = bR ^ -2147483648
	goto b6
A:
	ez = h + 32
	if ez != aI {
		h = ez
		aC = a9
		U = U + 1
		I = aS
		a8 = ba
		o = aT
		p = aU
		J = aV
		q = aW
		aJ = aX
		aK = aY
		goto bD
	}
	goto bN
cv:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ev = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	if eu == ev {
		goto cw
	}
	js = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = js
	lw = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	Fn1181(m, b+48, b+120)
	a = m.M
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ew != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	ex = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex
	jt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = ex
	aq = jt
	ar = I
	ae = o
	af = 0
	as = J
	ag = q
	goto g
cy:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eq = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	if ep == eq {
		goto cz
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jm
	lv = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	Fn1343(m, b+48, b+120)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if er != -1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	es = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	jn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jo = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jo)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jn
	aB = es
	a1 = p
	br = q
	goto v
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	en = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	jk = m.G0
	eo = 16
	am = jk - eo
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(am))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(am)
	jl = Fn1273(m, 1060410, am+8)
	a = m.M
	m.G0 = am + eo
	ad = en
	aq = jl
	ar = I
	ae = o
	af = p
	as = J
	ag = q
	goto g
bS:
	jj = m.G0
	em = 16
	ax = jj - em
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(em)<<32 | base.I64_extend_i32_u(ax)
	Fn92(m, 1050220, ax+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	ji = m.G0
	el = 16
	aw = ji - el
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(el)<<32 | base.I64_extend_i32_u(aw)
	Fn92(m, 1050220, aw+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	if o == -1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	ej = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ej
	jf = m.G0
	ek = 16
	al = jf - ek
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = 1104058
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(al)
	jg = Fn1273(m, 1060410, al+8)
	a = m.M
	m.G0 = al + ek
	jh = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jg
	bY = ej
	bZ = I
	eR = o
	b0 = p
	b1 = J
	b2 = q
	goto I
bO:
	if p&255 == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U + 1
	eh = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eh
	jd = m.G0
	ei = 16
	ak = jd - ei
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1104052
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ak)
	je = Fn1273(m, 1060410, ak+8)
	a = m.M
	m.G0 = ak + ei
	ad = eh
	aq = je
	ar = I
	ae = o
	af = p
	as = J
	ag = q
	goto g
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	if d0 == d1 {
		goto cB
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = iU
	lo = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lo
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	L = b + 120
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if bT < 0 {
		goto cC
	}
	d2 = 21
cD:
	switch d2 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto p
	case 12:
		goto cE
	case 14:
		goto cF
	case 17, 19:
		goto cG
	case 20:
		goto cH
	default:
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if d4 == 0 {
		goto cI
	}
	d5 = d4
	bm = d3
cJ:
	Fn1061(m, bm)
	a = m.M
	Fn1061(m, bm+16)
	a = m.M
	d6 = d5 + -1
	if d6 != 0 {
		d5 = d6
		bm = bm + 32
		goto cJ
	}
cI:
	if bT == 0 {
		goto p
	}
	aQ = d3
B:
	Fn1867(m, aQ)
	a = m.M
p:
	a9 = aC
	aS = I
	ba = a8
	aT = o
	aU = p
	aV = J
	aW = q
	aX = aJ
	aY = aK
	goto A
cH:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if d9 == 0 {
		goto cK
	}
	ea = d9
	bU = d8
cL:
	Fn1061(m, bU)
	a = m.M
	eb = ea + -1
	if eb != 0 {
		ea = eb
		bU = bU + 16
		goto cL
	}
cK:
	iZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if iZ == 0 {
		goto p
	}
	aQ = d8
	goto B
cG:
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn1061(m, d7)
	a = m.M
	aQ = d7
	goto B
cF:
	iX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if iX == 0 {
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aQ = iY
	goto B
cE:
	iV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if iV == 0 {
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aQ = iW
	goto B
cC:
	d2 = bT ^ -2147483648
	goto cD
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	Fn1061(m, N)
	a = m.M
	goto b3
C:
	Y = 0
	goto e
b2:
	ci = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if -1 < ci {
		goto cM
	}
	i9 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i9)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ci
	ja = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ja
	Y = 1
	goto e
b1:
	bV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if -1 < bV {
		goto cN
	}
	i7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i7)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bV)
	i8 = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i8
	Y = 1
	goto e
b0:
	ch = int64(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	if -1 < ch {
		goto cO
	}
	i5 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i5)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ch
	i6 = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i6
	Y = 1
	goto e
bZ:
	cg = int64(*(*int8)(unsafe.Add(a, uint32(N)+4)))
	if -1 < cg {
		goto cP
	}
	i3 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i3)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg
	i4 = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i4
	Y = 1
	goto e
bY:
	lt = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lt
	Y = aR
	goto e
bX:
	ls = int64(*(*uint32)(unsafe.Add(a, uint32(N)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ls
	Y = aR
	goto e
bW:
	lr = int64(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lr
	Y = aR
	goto e
bV:
	lq = int64(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lq
	Y = aR
	goto e
bT:
	ef = ee ^ -2147483648
	goto bU
cP:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cg
	goto C
cO:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ch
	goto C
cN:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(bV)
	goto C
cM:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ci
	goto C
b4:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a9 = 1
	aS = I
	ba = lu
	aT = o
	aU = p
	aV = J
	aW = q
	aX = aJ
	aY = aK
	goto A
cz:
	jr = m.G0
	et = 16
	ay = jr - et
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(et)<<32 | base.I64_extend_i32_u(ay)
	Fn92(m, 1050220, ay+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = aC
	aS = jp
	ba = a8
	aT = er
	aU = p
	aV = jq
	aW = q
	aX = aJ
	aY = aK
	goto A
cw:
	jy = m.G0
	ey = 16
	az = jy - ey
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(az))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(ey)<<32 | base.I64_extend_i32_u(az)
	Fn92(m, 1050220, az+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(b)+49)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = aC
	aS = I
	ba = a8
	aT = o
	aU = ew
	aV = J
	aW = ju | jv<<16
	aX = jw
	aY = jx
	goto A
a2:
	jF = m.G0
	eH = 16
	ao = jF - eH
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1104058
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ao)
	jG = Fn1273(m, 1060390, ao+8)
	a = m.M
	m.G0 = ao + eH
	jH = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jG
	bq = b + 68
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	eI = 3
	if jI&eI != eI {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = 16843009
	jJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(bq))) = 72340172838076673
	a0 = jJ ^ 3
	eJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = eJ + -1
	if eJ != 0 {
		goto P
	}
	jK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if jK == 0 {
		goto cQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	Fn1867(m, jL)
	a = m.M
cQ:
	Fn1867(m, a0)
	a = m.M
P:
	at = aA
	goto i
a1:
	jD = m.G0
	eG = 16
	an = jD - eG
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(an))) = 1104052
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(an)
	jE = Fn1273(m, 1060390, an+8)
	a = m.M
	m.G0 = an + eG
	ad = aA
	aq = jE
	ar = bn
	ae = aZ
	af = 0
	as = bo
	ag = bp
	goto g
ay:
	lA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lE
	au = b + 80
	ca = 0
	j8 = m.G0
	bw = j8 - 16
	m.G0 = bw
	ft = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if ft == ca {
		bz = ca
		goto Q
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(au)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(au)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)+20))
	fu = int32(uint32(bx-a5) >> 5)
	ka = base.B2i32(bx == a5)
	if bx == a5 {
		goto cR
	}
	fv = fu
	by = a5
cS:
	Fn1061(m, by)
	a = m.M
	Fn1061(m, by+16)
	a = m.M
	fw = fv + -1
	if fw != 0 {
		fv = fw
		by = by + 32
		goto cS
	}
cR:
	if j9 == 0 {
		goto cT
	}
	Fn1867(m, ft)
	a = m.M
cT:
	if bx == a5 {
		bz = ca
		goto Q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(au)+32))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = fx
	kb = Fn1184(m, fx+fu, bw+12, 1106512)
	a = m.M
	bz = kb
Q:
	kc = *(*int32)(unsafe.Add(a, uint32(au)))
	if kc == -1 {
		goto cU
	}
	Fn1061(m, au)
	a = m.M
cU:
	m.G0 = bw + 16
	if bz == 0 {
		goto cV
	}
	kd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	Fn1077(m, b+8)
	a = m.M
	goto a
aG:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e5 == 0 {
		goto cW
	}
	e6 = e5
	b5 = e4
cX:
	Fn1061(m, b5)
	a = m.M
	e7 = e6 + -1
	if e7 != 0 {
		e6 = e7
		b5 = b5 + 16
		goto cX
	}
cW:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jW == 0 {
		goto j
	}
	a2 = e4
	goto s
aF:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1061(m, e3)
	a = m.M
	a2 = e3
	goto s
aE:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jU == 0 {
		goto j
	}
	jV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = jV
	goto s
aD:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jS == 0 {
		goto j
	}
	jT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = jT
	goto s
aB:
	eY = b4 ^ -2147483648
	goto aC
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ff == 0 {
		goto cY
	}
	fg = ff
	b7 = fe
cZ:
	Fn1061(m, b7)
	a = m.M
	fh = fg + -1
	if fh != 0 {
		fg = fh
		b7 = b7 + 16
		goto cZ
	}
cY:
	j1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if j1 == 0 {
		goto k
	}
	a3 = fe
	goto t
aN:
	fd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn1061(m, fd)
	a = m.M
	a3 = fd
	goto t
aM:
	jZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jZ == 0 {
		goto k
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a3 = j0
	goto t
aL:
	jX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jX == 0 {
		goto k
	}
	jY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a3 = jY
	goto t
aJ:
	e8 = b6 ^ -2147483648
	goto aK
aW:
	fp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fq == 0 {
		goto c0
	}
	fr = fq
	b9 = fp
c1:
	Fn1061(m, b9)
	a = m.M
	fs = fr + -1
	if fs != 0 {
		fr = fs
		b9 = b9 + 16
		goto c1
	}
c0:
	j7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j7 == 0 {
		goto l
	}
	a4 = fp
	goto u
aV:
	fo = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn1061(m, fo)
	a = m.M
	a4 = fo
	goto u
aU:
	j5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j5 == 0 {
		goto l
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a4 = j6
	goto u
aT:
	j3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if j3 == 0 {
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	a4 = j4
	goto u
aR:
	fj = b8 ^ -2147483648
	goto aS
cV:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lJ
	goto a
av:
	fF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if fG == 0 {
		goto c2
	}
	fH = fG
	cc = fF
c3:
	Fn1061(m, cc)
	a = m.M
	fI = fH + -1
	if fI != 0 {
		fH = fI
		cc = cc + 16
		goto c3
	}
c2:
	kj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kj == 0 {
		goto h
	}
	a7 = fF
	goto q
au:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1061(m, fE)
	a = m.M
	a7 = fE
	goto q
at:
	kh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kh == 0 {
		goto h
	}
	ki = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = ki
	goto q
as:
	kf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kf == 0 {
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = kg
	goto q
aq:
	fz = cb ^ -2147483648
	goto ar
}
func Fn1230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, f3, b, bb, cc, f4, f5, cd, ce, f6, cf, t, f7, f8, f9, cg int32
	var ch, ga, ci, u, gb, gc, gd, cj, ck, ge, cl, v, gf, gg, gh, cm int32
	var cn, gi, co, w, gj, gk, gl, cp, cq, gm, cr, x, gn, gp, gq, cs int32
	var ct, gr, cu, y, gs, gt, gu, cv, cw, gv, cx, z, gw, gx, gy, cy int32
	var cz, gz, cA, A, gA, gB, gC, cB, cC, gD, cD, B, gE, gF, gG, cE int32
	var cF, gH, cG, C, gI, gJ, gK, cH, cI, gL, cJ, D, gM, gN, X, gO int32
	var c, bA, cK, gP, cL, cM, gQ, gR, gS, bc, gT, gU, gV, bB, gW, ag int32
	var cN, gX, gY, gZ, g0, g1, g2, cO, cP, g3, cQ, E, g4, g5, bC, g6 int32
	var ah, cR, g7, g8, g9, ha, hb, hc, cS, cT, hd, cU, F, he, hf, bD int32
	var cV, hg, cW, G, hh, hi, bE, bF, hj, cX, aH, hk, hl, hm, cY, cZ int32
	var hn, c0, H, ho, hp, bG, c1, hq, c2, aI, hr, hs, ht, f, bd, au int32
	var c3, bH, c4, hu, g, I, aJ, hv, d, c5, c6, hw, hx, hy, hz, hA int32
	var bI, hB, hC, hD, hE, V, hF, hG, bJ, c7, hH, be, bK, c8, bL, bM int32
	var c9, hI, hJ, ai, da, db, hK, dc, P, hL, hM, hN, dd, hO, de, Q int32
	var hP, bN, df, bO, hQ, av, dg, hR, dh, hS, aK, di, hT, hU, dj, Y int32
	var bf, hV, dk, hW, k, dl, bP, dm, dn, do, dp, bg, dq, hX, hY, hZ int32
	var h0, dr, ds, dt, du, bQ, dv, h1, aL, dw, h2, dx, R, h3, h4, dy int32
	var h5, dz, S, h6, bh, bi, h7, bj, l, dA, bR, dB, dC, dD, dE, bk int32
	var dF, h8, h9, ia, ib, dG, dH, dI, dJ, bS, dK, ic, aM, dL, aw, dM int32
	var dN, aN, dO, dP, T, Z, dQ, h, o, p, U, q, r, bl, id, dR int32
	var dS, dT, dU, aO, ie, ig, ih, ii, ij, aP, ik, bm, il, im, in, io int32
	var ip, n, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, s int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, dV, dW, iQ int32
	var dX, bn, iR, aQ, iS, aa, J, bT, dY, dZ, d0, d1, bo, d2, iT, iU int32
	var iV, iW, d3, d4, d5, d6, bU, d7, iX, aR, aS, d8, d9, iY, K, bV int32
	var ea, eb, ec, ed, bp, ee, iZ, i0, i1, i2, ef, eg, eh, ei, bW, ej int32
	var i3, aT, ek, el, i4, i, L, aU, i5, e, em, en, i6, i7, i8, i9 int32
	var ja, bX, jb, jc, jd, je, W, jf, eo, jg, ep, jh, eq, aj, ji, er int32
	var jj, es, ak, jk, jl, jm, et, ax, jn, eu, ay, ev, jo, ew, al, jp int32
	var ex, ey, jq, jr, am, ez, js, jt, ju, eA, az, eB, eC, jv, eD, eE int32
	var jw, jx, jy, jz, eF, aA, aV, aW, aX, aY, eG, an, aZ, a0, eH, aB int32
	var aC, jA, eI, ao, jB, jC, aD, eJ, jD, eK, jE, a1, eL, jF, jG, eM int32
	var jH, eN, ap, jI, jJ, eO, eP, eQ, eR, eS, jK, eT, aq, jL, ab, ar int32
	var ac, ad, ae, af, jM, eU, bY, eV, eW, eX, a2, bq, br, bs, aE, eY int32
	var jN, eZ, jO, a3, e0, jP, jQ, e1, e2, e3, as, jR, j, e4, bZ, e5 int32
	var e6, e7, e8, bt, e9, jS, jT, jU, jV, fa, fb, fc, fd, b0, fe, jW int32
	var a4, N, b1, ff, fg, fh, fi, bu, fj, jX, jY, jZ, j0, fk, fl, fm int32
	var fn, b2, fo, j1, a5, fp, j2, O, b3, fq, fr, fs, ft, bv, fu, j3 int32
	var j4, j5, j6, fv, fw, fx, fy, b4, fz, j7, a6, at, b5, j8, bw, fA int32
	var j9, bx, a7, fB, ka, fC, by, fD, fE, kb, bz, kc, kd int32
	var ke, kf, fF, kg, kh, ki, fG, kj, kk, kl, fH, km, kn, ko, fI, kp int64
	var kq, kr, fJ, ks, kt, ku, fK, kv, kw, kx, fL, ky, kz, kA, fM, kB int64
	var kC, kD, fN, kE, kF, fO, kG, kH, fP, kI, kJ, kK, fQ, kL, kM, kN int64
	var fR, kO, kP, fS, kQ, kR, kS, kT, fT, kU, kV, kW, kX, kY, kZ, k0 int64
	var b6, b7, b8, k1, k2, k3, fU, k4, k5, k6, k7, k8, fV, k9, la, lb int64
	var lc, ld, fW, fX, le, lf, lg, lh, li, aF, a8, lj, lk, ll, fY, fZ int64
	var f0, lm, ln, lo, lp, lq, lr, b9, ca, cb, ls, lt, lu, lv, lw, lx int64
	var ly, lz, a9, ba, f1, f2, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK float32
	var lL float64
	_, _ = hW, ka
	aG = 0
	f3 = m.G0
	b = f3 - 208
	m.G0 = b
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bb < aG {
		goto R
	}
	cc = 21
S:
	switch cc {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	case 10:
		goto ac
	case 11:
		goto ad
	case 12:
		goto ae
	case 13:
		goto af
	case 14:
		goto ag
	case 15:
		goto ah
	case 16:
		goto ai
	case 17:
		goto aj
	case 18:
		goto ak
	case 19:
		goto al
	case 20:
		goto am
	case 21:
		goto an
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(f4)
	cd = 8
	ce = b + cd
	f6 = m.G0
	cf = 48
	t = f6 - cf
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 207
	ke = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kf
	fF = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fF)%64) | base.I64_extend_i32_u(t+cd)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fF)%64) | base.I64_extend_i32_u(t+16)
	f7 = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + cf
	f8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f7
a:
	m.G0 = b + 208
	return
an:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = dM << 5
	aN = aw + dN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if dM != 0 {
		goto ao
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	eO = aw
	eP = dO
	eQ = -1
	eR = aG
	eS = aG
ap:
	jK = m.G0
	eT = 16
	aq = jK - eT
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aq)
	jL = Fn1273(m, 1060390, aq+8)
	a = m.M
	m.G0 = aq + eT
	ab = eO
	ar = jL
	ac = eP
	ad = eQ
	ae = eR
	af = eS
g:
	jM = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jM)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	if ac == 0 {
		a2 = ab
		bq = ad
		br = ae
		bs = af
		goto G
	}
	eU = ab
	bY = ac
	eV = ad
	eW = ae
	eX = af
aq:
	Fn1077(m, bY)
	a = m.M
	Fn1868(m, bY)
	a = m.M
	a2 = eU
	bq = eV
	br = eW
	bs = eX
G:
	if bq == -1 {
		as = a2
		goto p
	}
	if br == 0 {
		goto ar
	}
	aE = bs + 8
	eY = br
as:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eZ = 3
	if jN&eZ != eZ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 16843009
	jO = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = 72340172838076673
	a3 = jO ^ 3
	e0 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = e0 + -1
	if e0 != 0 {
		goto H
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if jP != 0 {
		jQ = *(*int32)(unsafe.Add(a, uint32(a3+4)))
		Fn1868(m, jQ)
		a = m.M
	}
	Fn1868(m, a3)
	a = m.M
H:
	e1 = eY + -1
	if e1 != 0 {
		aE = aE + 24
		eY = e1
		goto as
	}
ar:
	if bq == 0 {
		as = a2
		goto p
	}
	e2 = a2
	e3 = bs
at:
	Fn1868(m, e3)
	a = m.M
	as = e2
p:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if jR != 255 {
		goto au
	}
	if aN == as {
		goto av
	}
	j = as
	e4 = int32(uint32(aN-as) >> 5)
aw:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if bZ < 0 {
		goto ax
	}
	e5 = 21
ay:
	switch e5 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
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
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e7 == 0 {
		goto aD
	}
	e8 = e7
	bt = e6
aE:
	Fn1061(m, bt)
	a = m.M
	Fn1061(m, bt+16)
	a = m.M
	e9 = e8 + -1
	if e9 != 0 {
		e8 = e9
		bt = bt + 32
		goto aE
	}
aD:
	if bZ == 0 {
		goto h
	}
	a4 = e6
q:
	Fn1867(m, a4)
	a = m.M
h:
	N = j + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b1 < 0 {
		goto aF
	}
	ff = 21
aG:
	switch ff {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aH
	case 14:
		goto aI
	case 17, 19:
		goto aJ
	case 20:
		goto aK
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fh == 0 {
		goto aL
	}
	fi = fh
	bu = fg
aM:
	Fn1061(m, bu)
	a = m.M
	Fn1061(m, bu+16)
	a = m.M
	fj = fi + -1
	if fj != 0 {
		fi = fj
		bu = bu + 32
		goto aM
	}
aL:
	if b1 == 0 {
		goto i
	}
	a5 = fg
r:
	Fn1867(m, a5)
	a = m.M
i:
	fp = e4 + -1
	if fp != 0 {
		j = j + 32
		e4 = fp
		goto aw
	}
av:
	if bb != 0 {
		Fn1868(m, aw)
		a = m.M
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j2 == -1 {
		goto a
	}
	O = b + 104
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b3 < 0 {
		goto aN
	}
	fq = 21
aO:
	switch fq {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto aP
	case 14:
		goto aQ
	case 17, 19:
		goto aR
	case 20:
		goto aS
	default:
	}
	fr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if fs == 0 {
		goto aT
	}
	ft = fs
	bv = fr
aU:
	Fn1061(m, bv)
	a = m.M
	Fn1061(m, bv+16)
	a = m.M
	fu = ft + -1
	if fu != 0 {
		ft = fu
		bv = bv + 32
		goto aU
	}
aT:
	if b3 == 0 {
		goto j
	}
	a6 = fr
s:
	Fn1867(m, a6)
	a = m.M
j:
	goto a
am:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = f + bd<<4
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bd == 0 {
		dy = f
		goto I
	}
	bH = f + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c4 == -1 {
		dy = bH
		goto I
	}
	hu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hu
	kW = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = kW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	g = b + 48
	I = b + 144
	aJ = 0
	hv = m.G0
	d = hv - 32
	m.G0 = d
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if c5 < aJ {
		goto aV
	}
	c6 = 21
aW:
	switch c6 + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	default:
	}
	hw = Fn1179(m, I, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hw
a5:
	m.G0 = d + 32
	hF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if hF != 1 {
		goto a6
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = bH
	bi = hG
B:
	h7 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	bj = bh
a7:
	if au == bj {
		goto a8
	}
	l = bj
	dA = int32(uint32(au-bj) >> 4)
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if bR < 0 {
		goto ba
	}
	dB = 21
bb:
	switch dB {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bc
	case 14:
		goto bd
	case 17, 19:
		goto be
	case 20:
		goto bf
	default:
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dD == 0 {
		goto bg
	}
	dE = dD
	bk = dC
bh:
	Fn1061(m, bk)
	a = m.M
	Fn1061(m, bk+16)
	a = m.M
	dF = dE + -1
	if dF != 0 {
		dE = dF
		bk = bk + 32
		goto bh
	}
bg:
	if bR == 0 {
		goto k
	}
	aM = dC
t:
	Fn1867(m, aM)
	a = m.M
k:
	dL = dA + -1
	if dL != 0 {
		l = l + 16
		dA = dL
		goto a9
	}
a8:
	if c3 == 0 {
		goto a
	}
	Fn1868(m, f)
	a = m.M
	goto a
al:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kU = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kV
	c1 = 8
	hq = m.G0
	c2 = 32
	aI = hq - c2
	m.G0 = aI
	hr = 9
	*(*uint8)(unsafe.Add(a, uint32(aI)+8)) = uint8(hr)
	hs = Fn1556(m, aI+c1, aI+31, 1105296)
	a = m.M
	ht = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ht)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hs
	Fn1061(m, b+c1)
	a = m.M
	m.G0 = aI + c2
	Fn1868(m, bG)
	a = m.M
	goto a
ak:
	hm = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hm)
	cY = 8
	cZ = b + cY
	hn = m.G0
	c0 = 48
	H = hn - c0
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 207
	kS = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = kT
	fT = 32
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fT)%64) | base.I64_extend_i32_u(H+cY)
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fT)%64) | base.I64_extend_i32_u(H+16)
	ho = Fn1553(m, 1049437, H+32)
	a = m.M
	m.G0 = H + c0
	hp = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hp)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	goto a
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kQ = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kR
	bF = 8
	hj = m.G0
	cX = 32
	aH = hj - cX
	m.G0 = aH
	*(*uint8)(unsafe.Add(a, uint32(aH)+8)) = uint8(bF)
	hk = Fn1556(m, aH+bF, aH+31, 1105296)
	a = m.M
	hl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hk
	Fn1061(m, b+bF)
	a = m.M
	m.G0 = aH + cX
	Fn1868(m, bE)
	a = m.M
	goto a
ai:
	bD = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bD)
	cV = b + bD
	hg = m.G0
	cW = 48
	G = hg - cW
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 207
	kO = *(*int64)(unsafe.Add(a, uint32(cV)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = kP
	fS = 32
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fS)%64) | base.I64_extend_i32_u(G+bD)
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fS)%64) | base.I64_extend_i32_u(G+16)
	hh = Fn1553(m, 1049437, G+32)
	a = m.M
	m.G0 = G + cW
	hi = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hh
	goto a
ah:
	kL = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	hc = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hc)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kL
	cS = 8
	cT = b + cS
	hd = m.G0
	cU = 48
	F = hd - cU
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 207
	kM = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = kN
	fR = 32
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fR)%64) | base.I64_extend_i32_u(F+cS)
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fR)%64) | base.I64_extend_i32_u(F+16)
	he = Fn1553(m, 1049437, F+32)
	a = m.M
	m.G0 = F + cU
	hf = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hf)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = he
	goto a
ag:
	bC = l1 + 4
	g6 = m.G0
	ah = g6 - 32
	m.G0 = ah
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = g7
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cR
	g8 = 6
	*(*uint8)(unsafe.Add(a, uint32(ah)+8)) = uint8(g8)
	g9 = Fn1556(m, ah+8, ah+31, 1105296)
	a = m.M
	ha = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ha)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g9
	hb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if hb == 0 {
		goto bi
	}
	Fn1867(m, cR)
	a = m.M
bi:
	m.G0 = ah + 32
	goto a
af:
	kI = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	g2 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g2)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = kI
	cO = 8
	cP = b + cO
	g3 = m.G0
	cQ = 48
	E = g3 - cQ
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b + 207
	kJ = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = kK
	fQ = 32
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fQ)%64) | base.I64_extend_i32_u(E+cO)
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fQ)%64) | base.I64_extend_i32_u(E+16)
	g4 = Fn1553(m, 1049437, E+32)
	a = m.M
	m.G0 = E + cQ
	g5 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g5)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g4
	goto a
ae:
	bB = l1 + 4
	gW = m.G0
	ag = gW - 32
	m.G0 = ag
	cN = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = gX
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cN
	gY = 5
	*(*uint8)(unsafe.Add(a, uint32(ag)+8)) = uint8(gY)
	gZ = Fn1556(m, ag+8, ag+31, 1105296)
	a = m.M
	g0 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gZ
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if g1 == 0 {
		goto bj
	}
	Fn1867(m, cN)
	a = m.M
bj:
	m.G0 = ag + 32
	goto a
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gO = m.G0
	c = gO - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(X) < 128 {
		goto bk
	}
	bA = X&63 | -128
	cK = int32(uint32(X) >> 6)
	if 2048 <= uint32(X) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bA)
	gP = cK | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gP)
	bc = 2
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	gT = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gT)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	gU = Fn1556(m, c+8, c+31, 1105296)
	a = m.M
	gV = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gU
	m.G0 = c + 32
	goto a
ac:
	lL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	gK = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gK)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lL
	cH = 8
	cI = b + cH
	gL = m.G0
	cJ = 48
	D = gL - cJ
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 207
	kG = *(*int64)(unsafe.Add(a, uint32(cI)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = kH
	fP = 32
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fP)%64) | base.I64_extend_i32_u(D+cH)
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fP)%64) | base.I64_extend_i32_u(D+16)
	gM = Fn1553(m, 1049437, D+32)
	a = m.M
	m.G0 = D + cJ
	gN = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gM
	goto a
ab:
	lK = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	gG = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gG)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_promote_f32(lK)
	cE = 8
	cF = b + cE
	gH = m.G0
	cG = 48
	C = gH - cG
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 207
	kE = *(*int64)(unsafe.Add(a, uint32(cF)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(cF)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = kF
	fO = 32
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fO)%64) | base.I64_extend_i32_u(C+cE)
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fO)%64) | base.I64_extend_i32_u(C+16)
	gI = Fn1553(m, 1049437, C+32)
	a = m.M
	m.G0 = C + cG
	gJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gI
	goto a
aa:
	kB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kB
	cB = 8
	cC = b + cB
	gD = m.G0
	cD = 48
	B = gD - cD
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 207
	kC = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = kD
	fN = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fN)%64) | base.I64_extend_i32_u(B+cB)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fN)%64) | base.I64_extend_i32_u(B+16)
	gE = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + cD
	gF = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gE
	goto a
Z:
	ky = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gy = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gy)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ky
	cy = 8
	cz = b + cy
	gz = m.G0
	cA = 48
	A = gz - cA
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 207
	kz = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kA
	fM = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fM)%64) | base.I64_extend_i32_u(A+cy)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fM)%64) | base.I64_extend_i32_u(A+16)
	gA = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + cA
	gB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gA
	goto a
Y:
	kv = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	gu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kv
	cv = 8
	cw = b + cv
	gv = m.G0
	cx = 48
	z = gv - cx
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 207
	kw = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kx
	fL = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fL)%64) | base.I64_extend_i32_u(z+cv)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fL)%64) | base.I64_extend_i32_u(z+16)
	gw = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + cx
	gx = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gx)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gw
	goto a
X:
	ks = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	gq = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ks
	cs = 8
	ct = b + cs
	gr = m.G0
	cu = 48
	y = gr - cu
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 207
	kt = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = ku
	fK = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fK)%64) | base.I64_extend_i32_u(y+cs)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fK)%64) | base.I64_extend_i32_u(y+16)
	gs = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + cu
	gt = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
	goto a
W:
	kp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kp
	cp = 8
	cq = b + cp
	gm = m.G0
	cr = 48
	x = gm - cr
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 207
	kq = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kr
	fJ = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fJ)%64) | base.I64_extend_i32_u(x+cp)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fJ)%64) | base.I64_extend_i32_u(x+16)
	gn = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + cr
	gp = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gn
	goto a
V:
	km = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gh)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = km
	cm = 8
	cn = b + cm
	gi = m.G0
	co = 48
	w = gi - co
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 207
	kn = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ko
	fI = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fI)%64) | base.I64_extend_i32_u(w+cm)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fI)%64) | base.I64_extend_i32_u(w+16)
	gj = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + co
	gk = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gk)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gj
	goto a
U:
	kj = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gd)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	cj = 8
	ck = b + cj
	ge = m.G0
	cl = 48
	v = ge - cl
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 207
	kk = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kl
	fH = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fH)%64) | base.I64_extend_i32_u(v+cj)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fH)%64) | base.I64_extend_i32_u(v+16)
	gf = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + cl
	gg = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gg)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gf
	goto a
T:
	kg = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	f9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f9)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kg
	cg = 8
	ch = b + cg
	ga = m.G0
	ci = 48
	u = ga - ci
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105296
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 207
	kh = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ki
	fG = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fG)%64) | base.I64_extend_i32_u(u+cg)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fG)%64) | base.I64_extend_i32_u(u+16)
	gb = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + ci
	gc = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gc)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gb
	goto a
R:
	cc = bb ^ -2147483648
	goto S
bk:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(X)
	bc = 1
	goto C
bl:
	cL = int32(uint32(X) >> 12)
	cM = cK&63 | -128
	if !(65535 < uint32(X)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bA)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cM)
		gQ = cL | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gQ)
		bc = 3
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cM)
	gR = cL&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gR)
	gS = int32(uint32(X)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gS)
	bc = 4
	goto C
bm:
	le = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = li
	goto a
I:
	h5 = m.G0
	dz = 32
	S = h5 - dz
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1104724
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	fX = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fX)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fX)%64) | base.I64_extend_i32_u(S+4)
	h6 = Fn1273(m, 1049375, S+16)
	a = m.M
	m.G0 = S + dz
	bh = dy
	bi = h6
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	Fn1061(m, I)
	a = m.M
	goto a5
u:
	V = 0
	goto d
a4:
	b8 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if -1 < b8 {
		goto bn
	}
	hD = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hD)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b8
	hE = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hE
	V = 1
	goto d
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if -1 < bI {
		goto bo
	}
	hB = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hB)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bI)
	hC = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hC
	V = 1
	goto d
a2:
	b7 = int64(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if -1 < b7 {
		goto bp
	}
	hz = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hz)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b7
	hA = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hA
	V = 1
	goto d
a1:
	b6 = int64(*(*int8)(unsafe.Add(a, uint32(I)+4)))
	if -1 < b6 {
		goto bq
	}
	hx = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hx)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b6
	hy = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hy
	V = 1
	goto d
a0:
	k0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k0
	V = aJ
	goto d
aZ:
	kZ = int64(*(*uint32)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kZ
	V = aJ
	goto d
aY:
	kY = int64(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kY
	V = aJ
	goto d
aX:
	kX = int64(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = kX
	V = aJ
	goto d
aV:
	c6 = c5 ^ -2147483648
	goto aW
bq:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b6
	goto u
bp:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b7
	goto u
bo:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bI)
	goto u
bn:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b8
	goto u
a6:
	if bd == 1 {
		da = bH
		goto J
	}
	bJ = f + 32
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c7 == -1 {
		da = bJ
		goto J
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	k2 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	Fn1253(m, b+48, b+144)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bK == -1 {
		bh = bJ
		bi = be
		goto B
	}
	c8 = 2
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd == c8 {
		dd = bJ
		goto K
	}
	bM = f + 48
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if c9 == -1 {
		dd = bM
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	hI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hI
	k3 = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = k3
	Fn1183(m, b+64, b+144)
	a = m.M
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hJ == 255 {
		goto br
	}
	ai = Fn1865(m, 40)
	a = m.M
	if ai != 0 {
		goto bs
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if hV == 255 {
		bj = Y
		goto a7
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ld
	dk = int32(uint32(au-Y) >> 4)
	hW = base.B2i32(au == Y)
	if au == Y {
		goto bt
	}
	k = Y
	dl = dk
bu:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if bP < 0 {
		goto bv
	}
	dm = 21
bw:
	switch dm {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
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
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	do = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if do == 0 {
		goto bB
	}
	dp = do
	bg = dn
bC:
	Fn1061(m, bg)
	a = m.M
	Fn1061(m, bg+16)
	a = m.M
	dq = dp + -1
	if dq != 0 {
		dp = dq
		bg = bg + 32
		goto bC
	}
bB:
	if bP == 0 {
		goto l
	}
	aL = dn
v:
	Fn1867(m, aL)
	a = m.M
l:
	dw = dl + -1
	if dw != 0 {
		k = k + 16
		dl = dw
		goto bu
	}
bt:
	if c3 != 0 {
		Fn1868(m, f)
		a = m.M
	}
	if au == Y {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	h2 = m.G0
	dx = 32
	R = h2 - dx
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dk + bf
	fW = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fW)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fW)%64) | base.I64_extend_i32_u(R+4)
	h3 = Fn1273(m, 1049375, R+16)
	a = m.M
	m.G0 = R + dx
	h4 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h4)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h3
	Fn1077(m, b+8)
	a = m.M
	goto a
L:
	hQ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = df
	if bL == 0 {
		goto bD
	}
	av = be + 8
	dg = bL
bE:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	dh = 3
	if hR&dh != dh {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 16843009
	hS = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(av))) = 72340172838076673
	aK = hS ^ 3
	di = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = di + -1
	if di != 0 {
		goto M
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if hT != 0 {
		hU = *(*int32)(unsafe.Add(a, uint32(aK+4)))
		Fn1868(m, hU)
		a = m.M
	}
	Fn1868(m, aK)
	a = m.M
M:
	dj = dg + -1
	if dj != 0 {
		av = av + 24
		dg = dj
		goto bE
	}
bD:
	if bK == 0 {
		Y = bN
		bf = bO
		goto D
	}
	Fn1868(m, be)
	a = m.M
	Y = bN
	bf = bO
	goto D
K:
	hO = m.G0
	de = 32
	Q = hO - de
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1104724
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 2
	fV = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fV)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(fV)%64) | base.I64_extend_i32_u(Q+4)
	hP = Fn1273(m, 1049375, Q+16)
	a = m.M
	m.G0 = Q + de
	bN = dd
	df = hP
	bO = c8
	goto L
bs:
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ai))) = k8
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	hN = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hN)
	Y = bM
	bf = 3
	goto D
br:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bN = bM
	df = hM
	bO = 3
	goto L
J:
	db = 1
	hK = m.G0
	dc = 32
	P = hK - dc
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1104724
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = db
	fU = 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(fU)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(db)<<(uint(fU)%64) | base.I64_extend_i32_u(P+4)
	hL = Fn1273(m, 1049375, P+16)
	a = m.M
	m.G0 = P + dc
	bh = da
	bi = hL
	goto B
bA:
	ds = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dt == 0 {
		goto bF
	}
	du = dt
	bQ = ds
bG:
	Fn1061(m, bQ)
	a = m.M
	dv = du + -1
	if dv != 0 {
		du = dv
		bQ = bQ + 16
		goto bG
	}
bF:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h1 == 0 {
		goto l
	}
	aL = ds
	goto v
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, dr)
	a = m.M
	aL = dr
	goto v
by:
	hZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hZ == 0 {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = h0
	goto v
bx:
	hX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hX == 0 {
		goto l
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = hY
	goto v
bv:
	dm = bP ^ -2147483648
	goto bw
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dI == 0 {
		goto bH
	}
	dJ = dI
	bS = dH
bI:
	Fn1061(m, bS)
	a = m.M
	dK = dJ + -1
	if dK != 0 {
		dJ = dK
		bS = bS + 16
		goto bI
	}
bH:
	ic = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ic == 0 {
		goto k
	}
	aM = dH
	goto t
be:
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1061(m, dG)
	a = m.M
	aM = dG
	goto t
bd:
	ia = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ia == 0 {
		goto k
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = ib
	goto t
bc:
	h8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if h8 == 0 {
		goto k
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = h9
	goto t
ba:
	dB = bR ^ -2147483648
	goto bb
ao:
	dP = 4
	T = b + 144 | dP
	Z = b + 104 | dP
	dQ = 0
	h = aw
	aF = 0
	o = dQ
	p = -1
	U = dQ
	q = aG
	a8 = 0
	r = aG
bJ:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl == -1 {
		goto bK
	}
	id = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = id
	lj = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	if bl < 0 {
		goto bL
	}
	dR = 21
bM:
	switch dR + -1 {
	case 0:
		goto bN
	default:
	case 3:
		goto bO
	case 11:
		goto bP
	case 12:
		goto bQ
	case 13:
		goto bR
	case 14:
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	dV = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dV
	dW = b + 144
	iQ = m.G0
	dX = 16
	bn = iQ - dX
	m.G0 = bn
	Fn1266(m, bn, dW)
	a = m.M
	iR = Fn1556(m, bn, b+207, 1104552)
	a = m.M
	Fn1061(m, dW)
	a = m.M
	m.G0 = bn + dX
	ab = dV
	ar = iR
	ac = o
	ad = p
	ae = q
	af = r
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if base.I32_wrap_i64(f1)&1 == 0 {
		eO = an
		eP = aZ
		eQ = a0
		eR = aB
		eS = aC
		goto ap
	}
	if a0 == -1 {
		goto bT
	}
	if aZ != 0 {
		goto bU
	}
	jA = m.G0
	eI = 16
	ao = jA - eI
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1101853
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ao)
	jB = Fn1273(m, 1060390, ao+8)
	a = m.M
	m.G0 = ao + eI
	jC = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jC)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jB
	if aB == 0 {
		goto bV
	}
	aD = aC + 8
	eJ = aB
bW:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	eK = 3
	if jD&eK != eK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 16843009
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = 72340172838076673
	a1 = jE ^ 3
	eL = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eL + -1
	if eL != 0 {
		goto O
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if jF != 0 {
		jG = *(*int32)(unsafe.Add(a, uint32(a1+4)))
		Fn1868(m, jG)
		a = m.M
	}
	Fn1868(m, a1)
	a = m.M
O:
	eM = eJ + -1
	if eM != 0 {
		aD = aD + 24
		eJ = eM
		goto bW
	}
bV:
	if a0 != 0 {
		e2 = an
		e3 = aC
		goto at
	}
	as = an
	goto p
bX:
	an = aN
	f1 = a9
	aZ = aV
	a0 = aW
	eH = int32(uint32(dN+-32)>>5) + 1
	aB = aX
	f2 = ba
	aC = aY
	goto N
m:
	switch aS & 255 {
	default:
	case 1:
		goto bY
	case 2:
		goto bZ
	case 3:
		goto b0
	}
	if aF == 1 {
		goto b1
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	el = -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	if ek == el {
		goto b2
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = i4
	ln = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ln
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	i = b + 48
	L = b + 144
	aU = 0
	i5 = m.G0
	e = i5 - 32
	m.G0 = e
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if em < aU {
		goto b3
	}
	en = 21
b4:
	switch en + -1 {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	case 5:
		goto ca
	case 6:
		goto cb
	case 7:
		goto cc
	default:
	}
	i6 = Fn1179(m, L, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i6
cd:
	m.G0 = e + 32
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if jf == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	eo = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eo
	jg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = eo
	ar = jg
	ac = o
	ad = p
	ae = q
	af = r
	goto g
f:
	J = b + 144
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if bT < 0 {
		goto cf
	}
	dY = 21
cg:
	switch dY {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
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
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d0 == 0 {
		goto cl
	}
	d1 = d0
	bo = dZ
cm:
	Fn1061(m, bo)
	a = m.M
	Fn1061(m, bo+16)
	a = m.M
	d2 = d1 + -1
	if d2 != 0 {
		d1 = d2
		bo = bo + 32
		goto cm
	}
cl:
	if bT == 0 {
		goto n
	}
	aR = dZ
w:
	Fn1867(m, aR)
	a = m.M
n:
	aS = aa
	goto m
b:
	aa = 3
	goto f
x:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if iS == 0 {
		aS = aQ
		goto m
	}
	Fn1868(m, n)
	a = m.M
	aS = aQ
	goto m
c:
	aQ = 3
	goto x
bK:
	an = h + 32
	f1 = aF
	aZ = o
	a0 = p
	eH = U
	aB = q
	f2 = a8
	aC = r
	goto N
P:
	aa = 2
	goto f
bS:
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch iD + -2 {
	case 0:
		goto cn
	default:
		goto b
	case 2:
		goto co
	case 4:
		goto cp
	}
bR:
	n = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	switch iq + -2 {
	case 0:
		goto cq
	default:
		goto c
	case 2:
		goto cr
	case 4:
		goto cs
	}
bQ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	il = *(*int32)(unsafe.Add(a, uint32(b)+152))
	switch il + -2 {
	case 0:
		goto ct
	default:
		goto b
	case 2:
		goto cu
	case 4:
		goto cv
	}
bP:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+156))
	switch ie + -2 {
	case 0:
		goto cw
	default:
	case 2:
		goto cx
	case 4:
		goto cy
	}
E:
	aP = 3
F:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ik == 0 {
		aS = aP
		goto m
	}
	Fn1868(m, aO)
	a = m.M
	aS = aP
	goto m
bO:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	fZ = 3
	if uint64(fY) < uint64(fZ) {
		goto cz
	}
	f0 = fZ
cA:
	aa = base.I32_wrap_i64(f0)
	goto f
bN:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	dT = 3
	if uint32(dS) < uint32(dT) {
		goto cB
	}
	dU = dT
cC:
	aa = dU
	goto f
bL:
	dR = bl ^ -2147483648
	goto bM
cB:
	dU = dS
	goto cC
cz:
	f0 = fY
	goto cA
cx:
	ij = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ij != 1919973477 {
		goto E
	}
	aP = 2
	goto F
cy:
	ih = *(*int32)(unsafe.Add(a, uint32(aO)))
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(aO+4))))
	if ih^1634886000|(ii^29549) != 0 {
		goto E
	}
	aP = 1
	goto F
cw:
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if ig != 25705 {
		goto E
	}
	aP = 0
	goto F
cu:
	ip = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ip == 1919973477 {
		goto P
	}
	goto b
cv:
	in = *(*int32)(unsafe.Add(a, uint32(bm)))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(bm+4))))
	if in^1634886000|(io^29549) != 0 {
		goto b
	}
	aa = 1
	goto f
ct:
	im = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if im != 25705 {
		goto b
	}
	aa = 0
	goto f
cr:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if iz != 101 {
		goto c
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if iA != 120 {
		goto c
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if iB != 112 {
		goto c
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if iC != 114 {
		goto c
	}
	aQ = 2
	goto x
cs:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if it != 112 {
		goto c
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if iu != 97 {
		goto c
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if iv != 114 {
		goto c
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if iw != 97 {
		goto c
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ix != 109 {
		goto c
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if iy != 115 {
		goto c
	}
	aQ = 1
	goto x
cq:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ir != 105 {
		goto c
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if is != 100 {
		goto c
	}
	aQ = 0
	goto x
co:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iM != 101 {
		goto b
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iN != 120 {
		goto b
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if iO != 112 {
		goto b
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if iP != 114 {
		goto b
	}
	goto P
cp:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iG != 112 {
		goto b
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iH != 97 {
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if iI != 114 {
		goto b
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if iJ != 97 {
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if iK != 109 {
		goto b
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if iL != 115 {
		goto b
	}
	aa = 1
	goto f
cn:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if iE != 105 {
		goto b
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if iF != 100 {
		goto b
	}
	aa = 0
	goto f
ck:
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if d5 == 0 {
		goto cD
	}
	d6 = d5
	bU = d4
cE:
	Fn1061(m, bU)
	a = m.M
	d7 = d6 + -1
	if d7 != 0 {
		d6 = d7
		bU = bU + 16
		goto cE
	}
cD:
	iX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iX == 0 {
		goto n
	}
	aR = d4
	goto w
cj:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, d3)
	a = m.M
	aR = d3
	goto w
ci:
	iV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iV == 0 {
		goto n
	}
	iW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aR = iW
	goto w
ch:
	iT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if iT == 0 {
		goto n
	}
	iU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aR = iU
	goto w
cf:
	dY = bT ^ -2147483648
	goto cg
y:
	eG = h + 32
	if eG != aN {
		h = eG
		aF = a9
		o = aV
		p = aW
		U = U + 1
		q = aX
		a8 = ba
		r = aY
		goto bJ
	}
	goto bX
cF:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	if eB == eC {
		goto cG
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jv
	lz = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eB
	Fn1253(m, b+48, b+144)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eD != -1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	eE = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = eE
	ar = jw
	ac = o
	ad = -1
	ae = q
	af = r
	goto g
cI:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ey = -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ey
	if ex == ey {
		goto cJ
	}
	jq = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jq
	lt = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lt
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ex
	Fn1183(m, b+160, b+144)
	a = m.M
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if jr == 255 {
		goto cK
	}
	am = Fn1865(m, 40)
	a = m.M
	if am != 0 {
		goto cL
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	ev = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	jo = m.G0
	ew = 16
	al = jo - ew
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(al))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(al)
	jp = Fn1273(m, 1060410, al+8)
	a = m.M
	m.G0 = al + ew
	ab = ev
	ar = jp
	ac = o
	ad = p
	ae = q
	af = r
	goto g
b2:
	jn = m.G0
	eu = 16
	ay = jn - eu
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(eu)<<32 | base.I64_extend_i32_u(ay)
	Fn92(m, 1050220, ay+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	jm = m.G0
	et = 16
	ax = jm - et
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(et)<<32 | base.I64_extend_i32_u(ax)
	Fn92(m, 1050220, ax+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	if o == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	er = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	jj = m.G0
	es = 16
	ak = jj - es
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1101853
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ak)
	jk = Fn1273(m, 1060410, ak+8)
	a = m.M
	m.G0 = ak + es
	jl = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jk
	eU = er
	bY = o
	eV = p
	eW = q
	eX = r
	goto aq
bY:
	if p == -1 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	ep = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	jh = m.G0
	eq = 16
	aj = jh - eq
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1101711
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aj)
	ji = Fn1273(m, 1060410, aj+8)
	a = m.M
	m.G0 = aj + eq
	ab = ep
	ar = ji
	ac = o
	ad = p
	ae = q
	af = r
	goto g
b0:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d9 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	if d8 == d9 {
		goto cM
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = iY
	lm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d8
	K = b + 144
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if bV < 0 {
		goto cN
	}
	ea = 21
cO:
	switch ea {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto cP
	case 14:
		goto cQ
	case 17, 19:
		goto cR
	case 20:
		goto cS
	default:
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ec == 0 {
		goto cT
	}
	ed = ec
	bp = eb
cU:
	Fn1061(m, bp)
	a = m.M
	Fn1061(m, bp+16)
	a = m.M
	ee = ed + -1
	if ee != 0 {
		ed = ee
		bp = bp + 32
		goto cU
	}
cT:
	if bV == 0 {
		goto o
	}
	aT = eb
z:
	Fn1867(m, aT)
	a = m.M
o:
	a9 = aF
	aV = o
	aW = p
	aX = q
	ba = a8
	aY = r
	goto y
cS:
	eg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eh == 0 {
		goto cV
	}
	ei = eh
	bW = eg
cW:
	Fn1061(m, bW)
	a = m.M
	ej = ei + -1
	if ej != 0 {
		ei = ej
		bW = bW + 16
		goto cW
	}
cV:
	i3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if i3 == 0 {
		goto o
	}
	aT = eg
	goto z
cR:
	ef = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Fn1061(m, ef)
	a = m.M
	aT = ef
	goto z
cQ:
	i1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if i1 == 0 {
		goto o
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aT = i2
	goto z
cP:
	iZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iZ == 0 {
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aT = i0
	goto z
cN:
	ea = bV ^ -2147483648
	goto cO
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	Fn1061(m, L)
	a = m.M
	goto cd
A:
	W = 0
	goto e
cc:
	cb = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if -1 < cb {
		goto cX
	}
	jd = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(jd)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cb
	je = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = je
	W = 1
	goto e
cb:
	bX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if -1 < bX {
		goto cY
	}
	jb = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(jb)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bX)
	jc = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jc
	W = 1
	goto e
ca:
	ca = int64(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	if -1 < ca {
		goto cZ
	}
	i9 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i9)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	ja = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ja
	W = 1
	goto e
b9:
	b9 = int64(*(*int8)(unsafe.Add(a, uint32(L)+4)))
	if -1 < b9 {
		goto c0
	}
	i7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i7)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b9
	i8 = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i8
	W = 1
	goto e
b8:
	lr = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lr
	W = aU
	goto e
b7:
	lq = int64(*(*uint32)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lq
	W = aU
	goto e
b6:
	lp = int64(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lp
	W = aU
	goto e
b5:
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lo
	W = aU
	goto e
b3:
	en = em ^ -2147483648
	goto b4
c0:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b9
	goto A
cZ:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ca
	goto A
cY:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(bX)
	goto A
cX:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cb
	goto A
ce:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a9 = 1
	aV = o
	aW = p
	aX = q
	ba = ls
	aY = r
	goto y
cJ:
	ju = m.G0
	eA = 16
	az = ju - eA
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(az))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(eA)<<32 | base.I64_extend_i32_u(az)
	Fn92(m, 1050220, az+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(am)+32)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(am))) = ly
	a9 = aF
	aV = am
	aW = p
	aX = q
	ba = a8
	aY = r
	goto y
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U + 1
	ez = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ez
	js = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jt = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jt)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = js
	a2 = ez
	bq = p
	br = q
	bs = r
	goto G
cG:
	jz = m.G0
	eF = 16
	aA = jz - eF
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(eF)<<32 | base.I64_extend_i32_u(aA)
	Fn92(m, 1050220, aA+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = aF
	aV = o
	aW = eD
	aX = jx
	ba = a8
	aY = jy
	goto y
bU:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	jJ = 5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jJ)
	as = an
	goto p
bT:
	jH = m.G0
	eN = 16
	ap = jH - eN
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1101711
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ap)
	jI = Fn1273(m, 1060390, ap+8)
	a = m.M
	m.G0 = ap + eN
	ab = an
	ar = jI
	ac = aZ
	ad = -1
	ae = aB
	af = aC
	goto g
au:
	lA = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lE
	at = b + 104
	b5 = 0
	j8 = m.G0
	bw = j8 - 16
	m.G0 = bw
	fA = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if fA == b5 {
		bz = b5
		goto Q
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	fB = int32(uint32(bx-a7) >> 5)
	ka = base.B2i32(bx == a7)
	if bx == a7 {
		goto c1
	}
	fC = fB
	by = a7
c2:
	Fn1061(m, by)
	a = m.M
	Fn1061(m, by+16)
	a = m.M
	fD = fC + -1
	if fD != 0 {
		fC = fD
		by = by + 32
		goto c2
	}
c1:
	if j9 == 0 {
		goto c3
	}
	Fn1867(m, fA)
	a = m.M
c3:
	if bx == a7 {
		bz = b5
		goto Q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(at)+32))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = fE
	kb = Fn1184(m, fE+fB, bw+12, 1106512)
	a = m.M
	bz = kb
Q:
	kc = *(*int32)(unsafe.Add(a, uint32(at)))
	if kc == -1 {
		goto c4
	}
	Fn1061(m, at)
	a = m.M
c4:
	m.G0 = bw + 16
	if bz == 0 {
		goto c5
	}
	kd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	Fn1077(m, b+8)
	a = m.M
	goto a
aC:
	fb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fc == 0 {
		goto c6
	}
	fd = fc
	b0 = fb
c7:
	Fn1061(m, b0)
	a = m.M
	fe = fd + -1
	if fe != 0 {
		fd = fe
		b0 = b0 + 16
		goto c7
	}
c6:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jW == 0 {
		goto h
	}
	a4 = fb
	goto q
aB:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1061(m, fa)
	a = m.M
	a4 = fa
	goto q
aA:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jU == 0 {
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = jV
	goto q
az:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if jS == 0 {
		goto h
	}
	jT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = jT
	goto q
ax:
	e5 = bZ ^ -2147483648
	goto ay
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if fm == 0 {
		goto c8
	}
	fn = fm
	b2 = fl
c9:
	Fn1061(m, b2)
	a = m.M
	fo = fn + -1
	if fo != 0 {
		fn = fo
		b2 = b2 + 16
		goto c9
	}
c8:
	j1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if j1 == 0 {
		goto i
	}
	a5 = fl
	goto r
aJ:
	fk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Fn1061(m, fk)
	a = m.M
	a5 = fk
	goto r
aI:
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jZ == 0 {
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a5 = j0
	goto r
aH:
	jX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jX == 0 {
		goto i
	}
	jY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a5 = jY
	goto r
aF:
	ff = b1 ^ -2147483648
	goto aG
aS:
	fw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if fx == 0 {
		goto da
	}
	fy = fx
	b4 = fw
db:
	Fn1061(m, b4)
	a = m.M
	fz = fy + -1
	if fz != 0 {
		fy = fz
		b4 = b4 + 16
		goto db
	}
da:
	j7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if j7 == 0 {
		goto j
	}
	a6 = fw
	goto s
aR:
	fv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn1061(m, fv)
	a = m.M
	a6 = fv
	goto s
aQ:
	j5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if j5 == 0 {
		goto j
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a6 = j6
	goto s
aP:
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if j3 == 0 {
		goto j
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a6 = j4
	goto s
aN:
	fq = b3 ^ -2147483648
	goto aO
c5:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lJ
	goto a
}
func Fn1231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var gb, b, a4, b6, gc, gd, b7, b8, ge, b9, s, gf, gg, gh, ca, cb int32
	var gi, cc, t, gj, gk, gl, cd, ce, gm, cf, u, gn, gp, gq, cg, ch int32
	var gr, ci, v, gs, gt, gu, cj, ck, gv, cl, w, gw, gx, gy, cm, cn int32
	var gz, co, x, gA, gB, gC, cp, cq, gD, cr, y, gE, gF, gG, cs, ct int32
	var gH, cu, z, gI, gJ, gK, cv, cw, gL, cx, A, gM, gN, gO, cy, cz int32
	var gP, cA, B, gQ, gR, gS, cB, cC, gT, cD, C, gU, gV, X, gW, c int32
	var bt, cE, gX, cF, cG, gY, gZ, g0, a5, g1, g2, g3, bu, g4, ad, cH int32
	var g5, g6, g7, g8, g9, ha, cI, cJ, hb, cK, D, hc, hd, bv, he, ae int32
	var cL, hf, hg, hh, hi, hj, hk, cM, cN, hl, cO, E, hm, hn, bw, cP int32
	var ho, cQ, F, hp, hq, bx, by, hr, cR, az, hs, ht, hu, cS, cT, hv int32
	var cU, G, hw, hx, bz, cV, hy, cW, aA, hz, hA, hB, ap, cX, cY, f int32
	var bA, cZ, hC, g, H, aB, hD, d, c0, c1, hE, hF, hG, hH, hI, bB int32
	var hJ, hK, hL, hM, V, hN, hO, bC, c2, hP, j, hQ, bD, c3, hR, hS int32
	var af, c4, c5, hT, c6, P, hU, hV, hW, c7, l, c8, bE, c9, da, db int32
	var dc, a6, dd, hX, hY, hZ, h0, de, df, dg, dh, bF, di, h1, aC, dj int32
	var dk, h2, dl, Q, h3, h4, dm, h5, dn, R, h6, do, dp, h7, h8, dq int32
	var bG, h9, aD, dr, ia, ib, ic, ds, dt, a7, du, a8, id, dv, ie, aE int32
	var dw, ig, ih, dx, ii, dy, dz, dA, aq, dB, ij, dC, ik, aF, dD, il int32
	var im, dE, dF, in, dG, S, io, a9, ba, ip, bb, dH, n, dI, bH, dJ int32
	var dK, dL, dM, bc, dN, iq, ir, is, it, dO, dP, dQ, dR, bI, dS, iu int32
	var aG, dT, ar, dU, dV, aH, bJ, dW, T, Y, bK, h, U, o, p, bd int32
	var iv, dX, dY, dZ, d0, aI, iw, ix, iy, iz, iA, aJ, iB, be, iC, iD int32
	var iE, iF, iG, q, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var I, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, d1, d2, i5 int32
	var d3, bf, i6, aK, i7, Z, J, bL, d4, d5, d6, d7, bg, d8, i8, i9 int32
	var ja, jb, d9, ea, eb, ec, bM, ed, jc, aL, aM, ee, ef, jd, K, bN int32
	var eg, eh, ei, ej, bh, ek, je, jf, jg, jh, el, em, en, eo, bO, ep int32
	var ji, aN, eq, er, jj, i, L, aO, jk, e, es, et, jl, jm, jn, jo int32
	var jp, bP, jq, jr, js, jt, W, ju, eu, jv, ev, jw, ew, ag, jx, ex int32
	var jy, ey, ah, jz, jA, jB, ez, as, jC, eA, at, eB, jD, eC, ai, jE int32
	var eD, eE, jF, jG, aj, eF, jH, jI, jJ, eG, au, eH, eI, jK, bQ, eJ int32
	var jL, jM, eK, av, aP, aQ, eL, aw, eM, aR, aS, jN, eN, ak, jO, jP int32
	var eO, al, jQ, jR, jS, eP, eQ, eR, jT, eS, am, jU, aa, an, ab, ac int32
	var jV, eT, bR, eU, bi, bj, eV, r, jW, eW, bS, jX, aT, eX, jY, jZ int32
	var j0, eY, eZ, bk, e0, bl, j1, e1, j2, aU, e2, j3, j4, e3, j5, e4 int32
	var e5, e6, ax, e7, j6, e8, j7, aV, e9, j8, j9, fa, aW, ka, k, fb int32
	var bT, fc, fd, fe, ff, bm, fg, kb, kc, kd, ke, fh, fi, fj, fk, bU int32
	var fl, kf, aX, N, bV, fm, fn, fo, fp, bn, fq, kg, kh, ki, kj, fr int32
	var fs, ft, fu, bW, fv, kk, aY, fw, kl, O, bX, fx, fy, fz, fA, bo int32
	var fB, km, kn, ko, kp, fC, fD, fE, fF, bY, fG, kq, aZ, ao, bZ, kr int32
	var bp, fH, ks, bq, a0, fI, kt, fJ, br, fK, fL, ku, bs, kv, kw int32
	var kx, ky, fM, kz, kA, kB, fN, kC, kD, kE, fO, kF, kG, kH, fP, kI int64
	var kJ, kK, fQ, kL, kM, kN, fR, kO, kP, kQ, fS, kR, kS, kT, fT, kU int64
	var kV, kW, fU, kX, kY, fV, kZ, k0, fW, k1, k2, k3, fX, k4, k5, k6 int64
	var fY, k7, k8, fZ, k9, la, lb, lc, f0, ld, le, lf, lg, lh, li, lj int64
	var b0, b1, b2, f1, lk, ll, lm, f2, ln, lo, lp, lq, lr, ls, lt, lu int64
	var lv, f3, f4, f5, ay, a1, lw, lx, ly, f6, f7, f8, lz, lA, lB, lC int64
	var lD, lE, b3, b4, b5, lF, lG, lH, lI, lJ, lK, lL, lM, lN, a2, a3 int64
	var f9, ga, lO, lP, lQ, lR, lS int64
	var lT float32
	var lU float64
	_ = kt
	gb = m.G0
	b = gb - 448
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 < 0 {
		goto X
	}
	b6 = 21
Y:
	switch b6 {
	default:
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	case 5:
		goto ad
	case 6:
		goto ae
	case 7:
		goto af
	case 8:
		goto ag
	case 9:
		goto ah
	case 10:
		goto ai
	case 11:
		goto aj
	case 12:
		goto ak
	case 13:
		goto al
	case 14:
		goto am
	case 15:
		goto an
	case 16:
		goto ao
	case 17:
		goto ap
	case 18:
		goto aq
	case 19:
		goto ar
	case 20:
		goto as
	case 21:
		goto at
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gd)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gc)
	b7 = 8
	b8 = b + b7
	ge = m.G0
	b9 = 48
	s = ge - b9
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 447
	kx = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ky
	fM = 32
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fM)%64) | base.I64_extend_i32_u(s+b7)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fM)%64) | base.I64_extend_i32_u(s+16)
	gf = Fn1553(m, 1049437, s+32)
	a = m.M
	m.G0 = s + b9
	gg = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gg)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gf
a:
	m.G0 = b + 448
	return
at:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ar
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dV = dU << 5
	aH = ar + dV
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aH
	if dU != 0 {
		goto au
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ar
	eP = ar
	eQ = bJ
	eR = bJ
av:
	jT = m.G0
	eS = 16
	am = jT - eS
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(am))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(am)
	jU = Fn1273(m, 1060390, am+8)
	a = m.M
	m.G0 = am + eS
	aa = eP
	an = jU
	ab = eQ
	ac = eR
g:
	jV = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	if ab == 0 {
		bi = aa
		bj = ac
		goto E
	}
	eT = aa
	bR = ab
	eU = ac
aw:
	Fn1077(m, bR)
	a = m.M
	Fn1868(m, bR)
	a = m.M
	bi = eT
	bj = eU
E:
	if bj == 0 {
		aW = bi
		goto F
	}
	eV = bi
	r = bj
ax:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+100)))
	eW = 3
	if jW&eW != eW {
		goto G
	}
	bS = r + 100
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = 16843009
	jX = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = 72340172838076673
	aT = jX ^ 3
	eX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = eX + -1
	if eX != 0 {
		goto G
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if jY == 0 {
		goto ay
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	Fn1867(m, jZ)
	a = m.M
ay:
	Fn1867(m, aT)
	a = m.M
G:
	Fn1077(m, r+40)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if j0 != 1 {
		goto H
	}
	eY = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if eZ == 0 {
		goto az
	}
	bk = eY + 24
	e0 = eZ
aA:
	bl = bk + -16
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	e1 = 3
	if j1&e1 != e1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = 16843009
	j2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(bl))) = 72340172838076673
	aU = j2 ^ 3
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = e2 + -1
	if e2 != 0 {
		goto I
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if j3 == 0 {
		goto aB
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	Fn1867(m, j4)
	a = m.M
aB:
	Fn1867(m, aU)
	a = m.M
I:
	Fn1077(m, bk)
	a = m.M
	e3 = e0 + -1
	if e3 != 0 {
		bk = bk + 64
		e0 = e3
		goto aA
	}
az:
	j5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if j5 == 0 {
		goto H
	}
	Fn1867(m, eY)
	a = m.M
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if e4 == -1 {
		goto J
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if e6 == 0 {
		goto aC
	}
	ax = e5
	e7 = e6
aD:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	e8 = 3
	if j6&e8 != e8 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 16843009
	j7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = 72340172838076673
	aV = j7 ^ 3
	e9 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = e9 + -1
	if e9 != 0 {
		goto K
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if j8 == 0 {
		goto aE
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	Fn1867(m, j9)
	a = m.M
aE:
	Fn1867(m, aV)
	a = m.M
K:
	fa = e7 + -1
	if fa != 0 {
		ax = ax + 12
		e7 = fa
		goto aD
	}
aC:
	if e4 == 0 {
		goto J
	}
	Fn1867(m, e5)
	a = m.M
J:
	Fn1868(m, r)
	a = m.M
	aW = eV
F:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ka != 255 {
		goto aF
	}
	if aH == aW {
		goto aG
	}
	k = aW
	fb = int32(uint32(aH-aW) >> 5)
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT < 0 {
		goto aI
	}
	fc = 21
aJ:
	switch fc {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
	case 12:
		goto aK
	case 14:
		goto aL
	case 17, 19:
		goto aM
	case 20:
		goto aN
	default:
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fe == 0 {
		goto aO
	}
	ff = fe
	bm = fd
aP:
	Fn1061(m, bm)
	a = m.M
	Fn1061(m, bm+16)
	a = m.M
	fg = ff + -1
	if fg != 0 {
		ff = fg
		bm = bm + 32
		goto aP
	}
aO:
	if bT == 0 {
		goto h
	}
	aX = fd
p:
	Fn1867(m, aX)
	a = m.M
h:
	N = k + 16
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if bV < 0 {
		goto aQ
	}
	fm = 21
aR:
	switch fm {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto aS
	case 14:
		goto aT
	case 17, 19:
		goto aU
	case 20:
		goto aV
	default:
	}
	fn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fo == 0 {
		goto aW
	}
	fp = fo
	bn = fn
aX:
	Fn1061(m, bn)
	a = m.M
	Fn1061(m, bn+16)
	a = m.M
	fq = fp + -1
	if fq != 0 {
		fp = fq
		bn = bn + 32
		goto aX
	}
aW:
	if bV == 0 {
		goto i
	}
	aY = fn
q:
	Fn1867(m, aY)
	a = m.M
i:
	fw = fb + -1
	if fw != 0 {
		k = k + 32
		fb = fw
		goto aH
	}
aG:
	if a4 != 0 {
		Fn1868(m, ar)
		a = m.M
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if kl == -1 {
		goto a
	}
	O = b + 264
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if bX < 0 {
		goto aY
	}
	fx = 21
aZ:
	switch fx {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto a0
	case 14:
		goto a1
	case 17, 19:
		goto a2
	case 20:
		goto a3
	default:
	}
	fy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if fz == 0 {
		goto a4
	}
	fA = fz
	bo = fy
a5:
	Fn1061(m, bo)
	a = m.M
	Fn1061(m, bo+16)
	a = m.M
	fB = fA + -1
	if fB != 0 {
		fA = fB
		bo = bo + 32
		goto a5
	}
a4:
	if bX == 0 {
		goto j
	}
	aZ = fy
r:
	Fn1867(m, aZ)
	a = m.M
j:
	goto a
as:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cX = ap << 4
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		dF = f
		goto L
	}
	bA = f + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cZ == -1 {
		dF = bA
		goto L
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hC
	lf = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = lf
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	g = b + 48
	H = b + 304
	aB = 0
	hD = m.G0
	d = hD - 32
	m.G0 = d
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if c0 < aB {
		goto a6
	}
	c1 = 21
a7:
	switch c1 + -1 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7:
		goto bf
	default:
	}
	hE = Fn1179(m, H, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hE
bg:
	m.G0 = d + 32
	hN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if hN != 1 {
		goto bh
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9 = bA
	ba = hO
A:
	ip = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ip)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	bb = a9
bi:
	dH = f + cX
	if dH == bb {
		goto bj
	}
	n = bb
	dI = int32(uint32(dH-bb) >> 4)
bk:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if bH < 0 {
		goto bl
	}
	dJ = 21
bm:
	switch dJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto k
	case 12:
		goto bn
	case 14:
		goto bo
	case 17, 19:
		goto bp
	case 20:
		goto bq
	default:
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dL == 0 {
		goto br
	}
	dM = dL
	bc = dK
bs:
	Fn1061(m, bc)
	a = m.M
	Fn1061(m, bc+16)
	a = m.M
	dN = dM + -1
	if dN != 0 {
		dM = dN
		bc = bc + 32
		goto bs
	}
br:
	if bH == 0 {
		goto k
	}
	aG = dK
s:
	Fn1867(m, aG)
	a = m.M
k:
	dT = dI + -1
	if dT != 0 {
		n = n + 16
		dI = dT
		goto bk
	}
bj:
	if cY == 0 {
		goto a
	}
	Fn1868(m, f)
	a = m.M
	goto a
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ld = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = le
	cV = 8
	hy = m.G0
	cW = 32
	aA = hy - cW
	m.G0 = aA
	hz = 9
	*(*uint8)(unsafe.Add(a, uint32(aA)+8)) = uint8(hz)
	hA = Fn1556(m, aA+cV, aA+31, 1105312)
	a = m.M
	hB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hA
	Fn1061(m, b+cV)
	a = m.M
	m.G0 = aA + cW
	Fn1868(m, bz)
	a = m.M
	goto a
aq:
	hu = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hu)
	cS = 8
	cT = b + cS
	hv = m.G0
	cU = 48
	G = hv - cU
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 447
	lb = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = lc
	f0 = 32
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(f0)%64) | base.I64_extend_i32_u(G+cS)
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(f0)%64) | base.I64_extend_i32_u(G+16)
	hw = Fn1553(m, 1049437, G+32)
	a = m.M
	m.G0 = G + cU
	hx = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hx)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hw
	goto a
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k9 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = la
	by = 8
	hr = m.G0
	cR = 32
	az = hr - cR
	m.G0 = az
	*(*uint8)(unsafe.Add(a, uint32(az)+8)) = uint8(by)
	hs = Fn1556(m, az+by, az+31, 1105312)
	a = m.M
	ht = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ht)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hs
	Fn1061(m, b+by)
	a = m.M
	m.G0 = az + cR
	Fn1868(m, bx)
	a = m.M
	goto a
ao:
	bw = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bw)
	cP = b + bw
	ho = m.G0
	cQ = 48
	F = ho - cQ
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 447
	k7 = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = k8
	fZ = 32
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fZ)%64) | base.I64_extend_i32_u(F+bw)
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fZ)%64) | base.I64_extend_i32_u(F+16)
	hp = Fn1553(m, 1049437, F+32)
	a = m.M
	m.G0 = F + cQ
	hq = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hp
	goto a
an:
	k4 = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	hk = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(hk)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = k4
	cM = 8
	cN = b + cM
	hl = m.G0
	cO = 48
	E = hl - cO
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b + 447
	k5 = *(*int64)(unsafe.Add(a, uint32(cN)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = k6
	fY = 32
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fY)%64) | base.I64_extend_i32_u(E+cM)
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fY)%64) | base.I64_extend_i32_u(E+16)
	hm = Fn1553(m, 1049437, E+32)
	a = m.M
	m.G0 = E + cO
	hn = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hm
	goto a
am:
	bv = l1 + 4
	he = m.G0
	ae = he - 32
	m.G0 = ae
	cL = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = hf
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cL
	hg = 6
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(hg)
	hh = Fn1556(m, ae+8, ae+31, 1105312)
	a = m.M
	hi = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hh
	hj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if hj == 0 {
		goto bt
	}
	Fn1867(m, cL)
	a = m.M
bt:
	m.G0 = ae + 32
	goto a
al:
	k1 = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	ha = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ha)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = k1
	cI = 8
	cJ = b + cI
	hb = m.G0
	cK = 48
	D = hb - cK
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 447
	k2 = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = k3
	fX = 32
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fX)%64) | base.I64_extend_i32_u(D+cI)
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fX)%64) | base.I64_extend_i32_u(D+16)
	hc = Fn1553(m, 1049437, D+32)
	a = m.M
	m.G0 = D + cK
	hd = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hc
	goto a
ak:
	bu = l1 + 4
	g4 = m.G0
	ad = g4 - 32
	m.G0 = ad
	cH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = g5
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cH
	g6 = 5
	*(*uint8)(unsafe.Add(a, uint32(ad)+8)) = uint8(g6)
	g7 = Fn1556(m, ad+8, ad+31, 1105312)
	a = m.M
	g8 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g8)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g7
	g9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if g9 == 0 {
		goto bu
	}
	Fn1867(m, cH)
	a = m.M
bu:
	m.G0 = ad + 32
	goto a
aj:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gW = m.G0
	c = gW - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(X) < 128 {
		goto bv
	}
	bt = X&63 | -128
	cE = int32(uint32(X) >> 6)
	if 2048 <= uint32(X) {
		goto bw
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bt)
	gX = cE | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gX)
	a5 = 2
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
	g1 = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	g2 = Fn1556(m, c+8, c+31, 1105312)
	a = m.M
	g3 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g3)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g2
	m.G0 = c + 32
	goto a
ai:
	lU = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	gS = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gS)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lU
	cB = 8
	cC = b + cB
	gT = m.G0
	cD = 48
	C = gT - cD
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 447
	kZ = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = k0
	fW = 32
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fW)%64) | base.I64_extend_i32_u(C+cB)
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fW)%64) | base.I64_extend_i32_u(C+16)
	gU = Fn1553(m, 1049437, C+32)
	a = m.M
	m.G0 = C + cD
	gV = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gU
	goto a
ah:
	lT = *(*float32)(unsafe.Add(a, uint32(l1)+4))
	gO = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gO)
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_promote_f32(lT)
	cy = 8
	cz = b + cy
	gP = m.G0
	cA = 48
	B = gP - cA
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 447
	kX = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = kY
	fV = 32
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fV)%64) | base.I64_extend_i32_u(B+cy)
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fV)%64) | base.I64_extend_i32_u(B+16)
	gQ = Fn1553(m, 1049437, B+32)
	a = m.M
	m.G0 = B + cA
	gR = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gQ
	goto a
ag:
	kU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gK = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gK)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kU
	cv = 8
	cw = b + cv
	gL = m.G0
	cx = 48
	A = gL - cx
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 447
	kV = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kW
	fU = 32
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fU)%64) | base.I64_extend_i32_u(A+cv)
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fU)%64) | base.I64_extend_i32_u(A+16)
	gM = Fn1553(m, 1049437, A+32)
	a = m.M
	m.G0 = A + cx
	gN = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gM
	goto a
af:
	kR = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	gG = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gG)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kR
	cs = 8
	ct = b + cs
	gH = m.G0
	cu = 48
	z = gH - cu
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 447
	kS = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kT
	fT = 32
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fT)%64) | base.I64_extend_i32_u(z+cs)
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fT)%64) | base.I64_extend_i32_u(z+16)
	gI = Fn1553(m, 1049437, z+32)
	a = m.M
	m.G0 = z + cu
	gJ = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gI
	goto a
ae:
	kO = int64(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	gC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kO
	cp = 8
	cq = b + cp
	gD = m.G0
	cr = 48
	y = gD - cr
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 447
	kP = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kQ
	fS = 32
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fS)%64) | base.I64_extend_i32_u(y+cp)
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fS)%64) | base.I64_extend_i32_u(y+16)
	gE = Fn1553(m, 1049437, y+32)
	a = m.M
	m.G0 = y + cr
	gF = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gE
	goto a
ad:
	kL = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	gy = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gy)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kL
	cm = 8
	cn = b + cm
	gz = m.G0
	co = 48
	x = gz - co
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b + 447
	kM = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kN
	fR = 32
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fR)%64) | base.I64_extend_i32_u(x+cm)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fR)%64) | base.I64_extend_i32_u(x+16)
	gA = Fn1553(m, 1049437, x+32)
	a = m.M
	m.G0 = x + co
	gB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gB)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gA
	goto a
ac:
	kI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kI
	cj = 8
	ck = b + cj
	gv = m.G0
	cl = 48
	w = gv - cl
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = b + 447
	kJ = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(ck)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kK
	fQ = 32
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fQ)%64) | base.I64_extend_i32_u(w+cj)
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fQ)%64) | base.I64_extend_i32_u(w+16)
	gw = Fn1553(m, 1049437, w+32)
	a = m.M
	m.G0 = w + cl
	gx = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gx)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gw
	goto a
ab:
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kF
	cg = 8
	ch = b + cg
	gr = m.G0
	ci = 48
	v = gr - ci
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b + 447
	kG = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kH
	fP = 32
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fP)%64) | base.I64_extend_i32_u(v+cg)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fP)%64) | base.I64_extend_i32_u(v+16)
	gs = Fn1553(m, 1049437, v+32)
	a = m.M
	m.G0 = v + ci
	gt = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gs
	goto a
aa:
	kC = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gl)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kC
	cd = 8
	ce = b + cd
	gm = m.G0
	cf = 48
	u = gm - cf
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 447
	kD = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kE
	fO = 32
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fO)%64) | base.I64_extend_i32_u(u+cd)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fO)%64) | base.I64_extend_i32_u(u+16)
	gn = Fn1553(m, 1049437, u+32)
	a = m.M
	m.G0 = u + cf
	gp = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gn
	goto a
Z:
	kz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gh)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	ca = 8
	cb = b + ca
	gi = m.G0
	cc = 48
	t = gi - cc
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 1105312
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 447
	kA = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kB
	fN = 32
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = base.I64_extend_i32_u(int32(501))<<(uint(fN)%64) | base.I64_extend_i32_u(t+ca)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = base.I64_extend_i32_u(int32(502))<<(uint(fN)%64) | base.I64_extend_i32_u(t+16)
	gj = Fn1553(m, 1049437, t+32)
	a = m.M
	m.G0 = t + cc
	gk = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gk)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gj
	goto a
X:
	b6 = a4 ^ -2147483648
	goto Y
bv:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(X)
	a5 = 1
	goto B
bw:
	cF = int32(uint32(X) >> 12)
	cG = cE&63 | -128
	if !(65535 < uint32(X)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bt)
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(cG)
		gY = cF | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(gY)
		a5 = 3
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cG)
	gZ = cF&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(gZ)
	g0 = int32(uint32(X)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(g0)
	a5 = 4
	goto B
L:
	in = m.G0
	dG = 32
	S = in - dG
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 1105028
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	f5 = 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f5)%64) | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(f5)%64) | base.I64_extend_i32_u(S+4)
	io = Fn1273(m, 1049375, S+16)
	a = m.M
	m.G0 = S + dG
	a9 = dF
	ba = io
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	Fn1061(m, H)
	a = m.M
	goto bg
t:
	V = 0
	goto d
bf:
	b2 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if -1 < b2 {
		goto bx
	}
	hL = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hL)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b2
	hM = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hM
	V = 1
	goto d
be:
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if -1 < bB {
		goto by
	}
	hJ = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hJ)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(bB)
	hK = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hK
	V = 1
	goto d
bd:
	b1 = int64(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b1 {
		goto bz
	}
	hH = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hH)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b1
	hI = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hI
	V = 1
	goto d
bc:
	b0 = int64(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if -1 < b0 {
		goto bA
	}
	hF = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(hF)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b0
	hG = Fn1573(m, d+8, d+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hG
	V = 1
	goto d
bb:
	lj = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = lj
	V = aB
	goto d
ba:
	li = int64(*(*uint32)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = li
	V = aB
	goto d
a9:
	lh = int64(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = lh
	V = aB
	goto d
a8:
	lg = int64(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = lg
	V = aB
	goto d
a6:
	c1 = c0 ^ -2147483648
	goto a7
bA:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b0
	goto t
bz:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b1
	goto t
by:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bB)
	goto t
bx:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b2
	goto t
bh:
	if ap == 1 {
		c4 = bA
		goto M
	}
	bC = f + 32
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c2 == -1 {
		c4 = bC
		goto M
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	hP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hP
	lk = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = lk
	Fn1178(m, b+104, b+304)
	a = m.M
	ll = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if ll == 2 {
		goto bB
	}
	j = Fn1865(m, 120)
	a = m.M
	if j != 0 {
		goto bC
	}
	Fn1632(m, 120, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	h7 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dp
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+100)))
	dq = 3
	if h8&dq != dq {
		goto O
	}
	bG = j + 100
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 16843009
	h9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = 72340172838076673
	aD = h9 ^ 3
	dr = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dr + -1
	if dr != 0 {
		goto O
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ia == 0 {
		goto bD
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	Fn1867(m, ib)
	a = m.M
bD:
	Fn1867(m, aD)
	a = m.M
O:
	Fn1077(m, j+40)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ic != 1 {
		goto P
	}
	ds = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dt == 0 {
		goto bE
	}
	a7 = ds + 24
	du = dt
bF:
	a8 = a7 + -16
	id = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dv = 3
	if id&dv != dv {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 16843009
	ie = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = 72340172838076673
	aE = ie ^ 3
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dw + -1
	if dw != 0 {
		goto Q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ig == 0 {
		goto bG
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	Fn1867(m, ih)
	a = m.M
bG:
	Fn1867(m, aE)
	a = m.M
Q:
	Fn1077(m, a7)
	a = m.M
	dx = du + -1
	if dx != 0 {
		a7 = a7 + 64
		du = dx
		goto bF
	}
bE:
	ii = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ii == 0 {
		goto P
	}
	Fn1867(m, ds)
	a = m.M
P:
	dy = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if dy == -1 {
		goto R
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+92))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if dA == 0 {
		goto bH
	}
	aq = dz
	dB = dA
bI:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dC = 3
	if ij&dC != dC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16843009
	ik = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = 72340172838076673
	aF = ik ^ 3
	dD = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dD + -1
	if dD != 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(aF)))
	if il == 0 {
		goto bJ
	}
	im = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	Fn1867(m, im)
	a = m.M
bJ:
	Fn1867(m, aF)
	a = m.M
S:
	dE = dB + -1
	if dE != 0 {
		aq = aq + 12
		dB = dE
		goto bI
	}
bH:
	if dy == 0 {
		goto R
	}
	Fn1867(m, dz)
	a = m.M
R:
	Fn1868(m, j)
	a = m.M
	bb = do
	goto bi
T:
	h5 = m.G0
	dn = 32
	R = h5 - dn
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 1105028
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 2
	f4 = 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f4)%64) | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(f4)%64) | base.I64_extend_i32_u(R+4)
	h6 = Fn1273(m, 1049375, R+16)
	a = m.M
	m.G0 = R + dn
	do = dm
	dp = h6
	goto N
bK:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(af))) = lr
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	hW = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(hW)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f1
	ls = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lv
	c7 = int32(uint32(cX+-48) >> 4)
	if ap == 3 {
		goto bL
	}
	l = bD
	c8 = c7
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if bE < 0 {
		goto bN
	}
	c9 = 21
bO:
	switch c9 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto bP
	case 14:
		goto bQ
	case 17, 19:
		goto bR
	case 20:
		goto bS
	default:
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if db == 0 {
		goto bT
	}
	dc = db
	a6 = da
bU:
	Fn1061(m, a6)
	a = m.M
	Fn1061(m, a6+16)
	a = m.M
	dd = dc + -1
	if dd != 0 {
		dc = dd
		a6 = a6 + 32
		goto bU
	}
bT:
	if bE == 0 {
		goto l
	}
	aC = da
u:
	Fn1867(m, aC)
	a = m.M
l:
	dj = c8 + -1
	if dj != 0 {
		l = l + 16
		c8 = dj
		goto bM
	}
bL:
	if cY != 0 {
		Fn1868(m, f)
		a = m.M
	}
	if ap == 3 {
		goto a
	}
	dk = 3
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	h2 = m.G0
	dl = 32
	Q = h2 - dl
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c7 + dk
	f3 = 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f3)%64) | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(f3)%64) | base.I64_extend_i32_u(Q+4)
	h3 = Fn1273(m, 1049375, Q+16)
	a = m.M
	m.G0 = Q + dl
	h4 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h4)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h3
	Fn1077(m, b+8)
	a = m.M
	goto a
bV:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	do = bD
	dp = hV
	goto N
M:
	c5 = 1
	hT = m.G0
	c6 = 32
	P = hT - c6
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 1102328
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 1105028
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c5
	f2 = 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(f2)%64) | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = base.I64_extend_i32_u(c5)<<(uint(f2)%64) | base.I64_extend_i32_u(P+4)
	hU = Fn1273(m, 1049375, P+16)
	a = m.M
	m.G0 = P + c6
	a9 = c4
	ba = hU
	goto A
bC:
	base.MemoryCopy(m, j, b+104, int32(120))
	if ap == 2 {
		dm = bC
		goto T
	}
	bD = f + 48
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if c3 == -1 {
		dm = bD
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c3
	hR = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hR
	lm = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = lm
	Fn1183(m, b+64, b+304)
	a = m.M
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hS == 255 {
		goto bV
	}
	af = Fn1865(m, 40)
	a = m.M
	if af != 0 {
		goto bK
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a9 = bC
	ba = hQ
	goto A
bS:
	df = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dg == 0 {
		goto bW
	}
	dh = dg
	bF = df
bX:
	Fn1061(m, bF)
	a = m.M
	di = dh + -1
	if di != 0 {
		dh = di
		bF = bF + 16
		goto bX
	}
bW:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if h1 == 0 {
		goto l
	}
	aC = df
	goto u
bR:
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1061(m, de)
	a = m.M
	aC = de
	goto u
bQ:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hZ == 0 {
		goto l
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = h0
	goto u
bP:
	hX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hX == 0 {
		goto l
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = hY
	goto u
bN:
	c9 = bE ^ -2147483648
	goto bO
bq:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dQ == 0 {
		goto bY
	}
	dR = dQ
	bI = dP
bZ:
	Fn1061(m, bI)
	a = m.M
	dS = dR + -1
	if dS != 0 {
		dR = dS
		bI = bI + 16
		goto bZ
	}
bY:
	iu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if iu == 0 {
		goto k
	}
	aG = dP
	goto s
bp:
	dO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1061(m, dO)
	a = m.M
	aG = dO
	goto s
bo:
	is = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if is == 0 {
		goto k
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = it
	goto s
bn:
	iq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if iq == 0 {
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = ir
	goto s
bl:
	dJ = bH ^ -2147483648
	goto bm
au:
	dW = 4
	T = b + 304 | dW
	Y = b + 264 | dW
	bK = 0
	h = ar
	ay = 0
	U = bK
	o = bK
	p = bK
	a1 = 0
b0:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if bd == -1 {
		goto b1
	}
	iv = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = iv
	lw = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bd
	if bd < 0 {
		goto b2
	}
	dX = 21
b3:
	switch dX + -1 {
	case 0:
		goto b4
	default:
	case 3:
		goto b5
	case 11:
		goto b6
	case 12:
		goto b7
	case 13:
		goto b8
	case 14:
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	d1 = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d1
	d2 = b + 304
	i5 = m.G0
	d3 = 16
	bf = i5 - d3
	m.G0 = bf
	Fn1266(m, bf, d2)
	a = m.M
	i6 = Fn1556(m, bf, b+447, 1104568)
	a = m.M
	Fn1061(m, d2)
	a = m.M
	m.G0 = bf + d3
	aa = d1
	an = i6
	ab = o
	ac = p
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aw
	if base.I32_wrap_i64(f9)&1 == 0 {
		eP = aw
		eQ = aR
		eR = aS
		goto av
	}
	if aS != 0 {
		goto ca
	}
	jN = m.G0
	eN = 16
	ak = jN - eN
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1104732
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ak)
	jO = Fn1273(m, 1060390, ak+8)
	a = m.M
	m.G0 = ak + eN
	aa = aw
	an = jO
	ab = aR
	ac = 0
	goto g
cb:
	aw = aH
	f9 = a2
	eM = int32(uint32(dV+-32)>>5) + 1
	aR = aP
	aS = aQ
	ga = a3
	goto U
m:
	switch aM & 255 {
	default:
	case 1:
		goto cc
	case 2:
		goto cd
	case 3:
		goto ce
	}
	if ay == 1 {
		goto cf
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	er = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = er
	if eq == er {
		goto cg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jj
	lA = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eq
	i = b + 48
	L = b + 304
	aO = 0
	jk = m.G0
	e = jk - 32
	m.G0 = e
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if es < aO {
		goto ch
	}
	et = 21
ci:
	switch et + -1 {
	case 0:
		goto cj
	case 1:
		goto ck
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	case 5:
		goto co
	case 6:
		goto cp
	case 7:
		goto cq
	default:
	}
	jl = Fn1179(m, L, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jl
cr:
	m.G0 = e + 32
	ju = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ju == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	eu = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eu
	jv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = eu
	an = jv
	ab = o
	ac = p
	goto g
f:
	J = b + 304
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if bL < 0 {
		goto ct
	}
	d4 = 21
cu:
	switch d4 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
	case 12:
		goto cv
	case 14:
		goto cw
	case 17, 19:
		goto cx
	case 20:
		goto cy
	default:
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d6 == 0 {
		goto cz
	}
	d7 = d6
	bg = d5
cA:
	Fn1061(m, bg)
	a = m.M
	Fn1061(m, bg+16)
	a = m.M
	d8 = d7 + -1
	if d8 != 0 {
		d7 = d8
		bg = bg + 32
		goto cA
	}
cz:
	if bL == 0 {
		goto n
	}
	aL = d5
v:
	Fn1867(m, aL)
	a = m.M
n:
	aM = Z
	goto m
b:
	Z = 3
	goto f
w:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if i7 == 0 {
		aM = aK
		goto m
	}
	Fn1868(m, q)
	a = m.M
	aM = aK
	goto m
c:
	aK = 3
	goto w
b1:
	aw = h + 32
	f9 = ay
	eM = U
	aR = o
	aS = p
	ga = a1
	goto U
V:
	Z = 2
	goto f
b9:
	I = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch iT + -2 {
	case 0:
		goto cB
	default:
		goto b
	case 2:
		goto cC
	case 3:
		goto cD
	}
b8:
	q = *(*int32)(unsafe.Add(a, uint32(b)+312))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	switch iH + -2 {
	case 0:
		goto cE
	default:
		goto c
	case 2:
		goto cF
	case 3:
		goto cG
	}
b7:
	be = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+312))
	switch iC + -2 {
	case 0:
		goto cH
	default:
		goto b
	case 2:
		goto cI
	case 3:
		goto cJ
	}
b6:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+316))
	switch iw + -2 {
	case 0:
		goto cK
	default:
	case 2:
		goto cL
	case 3:
		goto cM
	}
C:
	aJ = 3
D:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if iB == 0 {
		aM = aJ
		goto m
	}
	Fn1868(m, aI)
	a = m.M
	aM = aJ
	goto m
b5:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	f7 = 3
	if uint64(f6) < uint64(f7) {
		goto cN
	}
	f8 = f7
cO:
	Z = base.I32_wrap_i64(f8)
	goto f
b4:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	dZ = 3
	if uint32(dY) < uint32(dZ) {
		goto cP
	}
	d0 = dZ
cQ:
	Z = d0
	goto f
b2:
	dX = bd ^ -2147483648
	goto b3
cP:
	d0 = dY
	goto cQ
cN:
	f8 = f6
	goto cO
cL:
	iA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if iA != 1919973477 {
		goto C
	}
	aJ = 2
	goto D
cM:
	iy = *(*int32)(unsafe.Add(a, uint32(aI)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(aI+4))))
	if iy^1701081199|(iz^102) != 0 {
		goto C
	}
	aJ = 1
	goto D
cK:
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if ix != 25705 {
		goto C
	}
	aJ = 0
	goto D
cI:
	iG = *(*int32)(unsafe.Add(a, uint32(be)))
	if iG == 1919973477 {
		goto V
	}
	goto b
cJ:
	iE = *(*int32)(unsafe.Add(a, uint32(be)))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(be+4))))
	if iE^1701081199|(iF^102) != 0 {
		goto b
	}
	Z = 1
	goto f
cH:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if iD != 25705 {
		goto b
	}
	Z = 0
	goto f
cF:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iP != 101 {
		goto c
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iQ != 120 {
		goto c
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if iR != 112 {
		goto c
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if iS != 114 {
		goto c
	}
	aK = 2
	goto w
cG:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iK != 111 {
		goto c
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iL != 112 {
		goto c
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if iM != 100 {
		goto c
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if iN != 101 {
		goto c
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if iO != 102 {
		goto c
	}
	aK = 1
	goto w
cE:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iI != 105 {
		goto c
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if iJ != 100 {
		goto c
	}
	aK = 0
	goto w
cC:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if i1 != 101 {
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if i2 != 120 {
		goto b
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if i3 != 112 {
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if i4 != 114 {
		goto b
	}
	goto V
cD:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if iW != 111 {
		goto b
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if iX != 112 {
		goto b
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if iY != 100 {
		goto b
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if iZ != 101 {
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if i0 != 102 {
		goto b
	}
	Z = 1
	goto f
cB:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if iU != 105 {
		goto b
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if iV != 100 {
		goto b
	}
	Z = 0
	goto f
cy:
	ea = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if eb == 0 {
		goto cR
	}
	ec = eb
	bM = ea
cS:
	Fn1061(m, bM)
	a = m.M
	ed = ec + -1
	if ed != 0 {
		ec = ed
		bM = bM + 16
		goto cS
	}
cR:
	jc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if jc == 0 {
		goto n
	}
	aL = ea
	goto v
cx:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn1061(m, d9)
	a = m.M
	aL = d9
	goto v
cw:
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ja == 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aL = jb
	goto v
cv:
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i8 == 0 {
		goto n
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aL = i9
	goto v
ct:
	d4 = bL ^ -2147483648
	goto cu
x:
	eL = h + 32
	if eL != aH {
		h = eL
		ay = a2
		U = U + 1
		o = aP
		p = aQ
		a1 = a3
		goto b0
	}
	goto cb
cT:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eI = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eI
	if eH == eI {
		goto cU
	}
	jK = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jK
	lM = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eH
	Fn1178(m, b+320, b+304)
	a = m.M
	lN = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if lN == 2 {
		goto cV
	}
	bQ = Fn1865(m, 120)
	a = m.M
	if bQ != 0 {
		goto cW
	}
	Fn1632(m, 120, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eE = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eE
	if eD == eE {
		goto cY
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jF
	lG = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eD
	Fn1183(m, b+224, b+304)
	a = m.M
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if jG == 255 {
		goto cZ
	}
	aj = Fn1865(m, 40)
	a = m.M
	if aj != 0 {
		goto c0
	}
	Fn1632(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	eB = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eB
	jD = m.G0
	eC = 16
	ai = jD - eC
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1101842
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ai)
	jE = Fn1273(m, 1060410, ai+8)
	a = m.M
	m.G0 = ai + eC
	aa = eB
	an = jE
	ab = o
	ac = p
	goto g
cg:
	jC = m.G0
	eA = 16
	at = jC - eA
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(at))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(eA)<<32 | base.I64_extend_i32_u(at)
	Fn92(m, 1050220, at+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	jB = m.G0
	ez = 16
	as = jB - ez
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(as))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(ez)<<32 | base.I64_extend_i32_u(as)
	Fn92(m, 1050220, as+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if o == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	ex = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ex
	jy = m.G0
	ey = 16
	ah = jy - ey
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1101853
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ah)
	jz = Fn1273(m, 1060410, ah+8)
	a = m.M
	m.G0 = ah + ey
	jA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jA)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jz
	eT = ex
	bR = o
	eU = p
	goto aw
cc:
	if p == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	ev = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ev
	jw = m.G0
	ew = 16
	ag = jw - ew
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1104732
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(ag)
	jx = Fn1273(m, 1060410, ag+8)
	a = m.M
	m.G0 = ag + ew
	aa = ev
	an = jx
	ab = o
	ac = p
	goto g
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ef = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ef
	if ee == ef {
		goto c1
	}
	jd = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = jd
	lz = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(T))) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ee
	K = b + 304
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if bN < 0 {
		goto c2
	}
	eg = 21
c3:
	switch eg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
	case 12:
		goto c4
	case 14:
		goto c5
	case 17, 19:
		goto c6
	case 20:
		goto c7
	default:
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ei == 0 {
		goto c8
	}
	ej = ei
	bh = eh
c9:
	Fn1061(m, bh)
	a = m.M
	Fn1061(m, bh+16)
	a = m.M
	ek = ej + -1
	if ek != 0 {
		ej = ek
		bh = bh + 32
		goto c9
	}
c8:
	if bN == 0 {
		goto o
	}
	aN = eh
y:
	Fn1867(m, aN)
	a = m.M
o:
	a2 = ay
	aP = o
	aQ = p
	a3 = a1
	goto x
c7:
	em = *(*int32)(unsafe.Add(a, uint32(K)+8))
	en = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if en == 0 {
		goto da
	}
	eo = en
	bO = em
db:
	Fn1061(m, bO)
	a = m.M
	ep = eo + -1
	if ep != 0 {
		eo = ep
		bO = bO + 16
		goto db
	}
da:
	ji = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ji == 0 {
		goto o
	}
	aN = em
	goto y
c6:
	el = *(*int32)(unsafe.Add(a, uint32(K)+4))
	Fn1061(m, el)
	a = m.M
	aN = el
	goto y
c5:
	jg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if jg == 0 {
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aN = jh
	goto y
c4:
	je = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if je == 0 {
		goto o
	}
	jf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aN = jf
	goto y
c2:
	eg = bN ^ -2147483648
	goto c3
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	Fn1061(m, L)
	a = m.M
	goto cr
z:
	W = 0
	goto e
cq:
	b5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if -1 < b5 {
		goto dc
	}
	js = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(js)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b5
	jt = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jt
	W = 1
	goto e
cp:
	bP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if -1 < bP {
		goto dd
	}
	jq = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(jq)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(bP)
	jr = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jr
	W = 1
	goto e
co:
	b4 = int64(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	if -1 < b4 {
		goto de
	}
	jo = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b4
	jp = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jp
	W = 1
	goto e
cn:
	b3 = int64(*(*int8)(unsafe.Add(a, uint32(L)+4)))
	if -1 < b3 {
		goto df
	}
	jm = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(jm)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = b3
	jn = Fn1573(m, e+8, e+31, 1100704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = jn
	W = 1
	goto e
cm:
	lE = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lE
	W = aO
	goto e
cl:
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lD
	W = aO
	goto e
ck:
	lC = int64(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lC
	W = aO
	goto e
cj:
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = lB
	W = aO
	goto e
ch:
	et = es ^ -2147483648
	goto ci
df:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b3
	goto z
de:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b4
	goto z
dd:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(bP)
	goto z
dc:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b5
	goto z
cs:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a2 = 1
	aP = o
	aQ = p
	a3 = lF
	goto x
cY:
	jJ = m.G0
	eG = 16
	au = jJ - eG
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(au))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_extend_i32_u(eG)<<32 | base.I64_extend_i32_u(au)
	Fn92(m, 1050220, au+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	lH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(aj)+32)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(aj))) = lL
	a2 = ay
	aP = aj
	aQ = p
	a3 = a1
	goto x
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	eF = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eF
	jH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	jI = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jI)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jH
	bi = eF
	bj = p
	goto E
cU:
	jM = m.G0
	eK = 16
	av = jM - eK
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(av))) = 1103324
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(eK)<<32 | base.I64_extend_i32_u(av)
	Fn92(m, 1050220, av+8, 1103368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	base.MemoryCopy(m, bQ, b+320, int32(120))
	a2 = ay
	aP = o
	aQ = bQ
	a3 = a1
	goto x
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U + 1
	eJ = h + 32
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eJ
	jL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aa = eJ
	an = jL
	ab = o
	ac = 0
	goto g
ca:
	if aR == 0 {
		jP = m.G0
		eO = 16
		al = jP - eO
		m.G0 = al
		*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(al))) = 1101853
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(al)
		jQ = Fn1273(m, 1060390, al+8)
		a = m.M
		m.G0 = al + eO
		jR = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jR)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jQ
		eV = aw
		r = aS
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS
	jS = 6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(jS)
	aW = aw
	goto F
aF:
	lO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lS
	ao = b + 264
	bZ = 0
	kr = m.G0
	bp = kr - 16
	m.G0 = bp
	fH = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if fH == bZ {
		bs = bZ
		goto W
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	fI = int32(uint32(bq-a0) >> 5)
	kt = base.B2i32(bq == a0)
	if bq == a0 {
		goto dg
	}
	fJ = fI
	br = a0
dh:
	Fn1061(m, br)
	a = m.M
	Fn1061(m, br+16)
	a = m.M
	fK = fJ + -1
	if fK != 0 {
		fJ = fK
		br = br + 32
		goto dh
	}
dg:
	if ks == 0 {
		goto di
	}
	Fn1867(m, fH)
	a = m.M
di:
	if bq == a0 {
		bs = bZ
		goto W
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = fL
	ku = Fn1184(m, fL+fI, bp+12, 1106512)
	a = m.M
	bs = ku
W:
	kv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if kv == -1 {
		goto dj
	}
	Fn1061(m, ao)
	a = m.M
dj:
	m.G0 = bp + 16
	if bs == 0 {
		goto a
	}
	kw = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(kw)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	Fn1077(m, b+8)
	a = m.M
	goto a
aN:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if fj == 0 {
		goto dk
	}
	fk = fj
	bU = fi
dl:
	Fn1061(m, bU)
	a = m.M
	fl = fk + -1
	if fl != 0 {
		fk = fl
		bU = bU + 16
		goto dl
	}
dk:
	kf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if kf == 0 {
		goto h
	}
	aX = fi
	goto p
aM:
	fh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn1061(m, fh)
	a = m.M
	aX = fh
	goto p
aL:
	kd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if kd == 0 {
		goto h
	}
	ke = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = ke
	goto p
aK:
	kb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if kb == 0 {
		goto h
	}
	kc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = kc
	goto p
aI:
	fc = bT ^ -2147483648
	goto aJ
aV:
	fs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ft == 0 {
		goto dm
	}
	fu = ft
	bW = fs
dn:
	Fn1061(m, bW)
	a = m.M
	fv = fu + -1
	if fv != 0 {
		fu = fv
		bW = bW + 16
		goto dn
	}
dm:
	kk = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kk == 0 {
		goto i
	}
	aY = fs
	goto q
aU:
	fr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Fn1061(m, fr)
	a = m.M
	aY = fr
	goto q
aT:
	ki = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ki == 0 {
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aY = kj
	goto q
aS:
	kg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kg == 0 {
		goto i
	}
	kh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aY = kh
	goto q
aQ:
	fm = bV ^ -2147483648
	goto aR
a3:
	fD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if fE == 0 {
		goto do
	}
	fF = fE
	bY = fD
dp:
	Fn1061(m, bY)
	a = m.M
	fG = fF + -1
	if fG != 0 {
		fF = fG
		bY = bY + 16
		goto dp
	}
do:
	kq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kq == 0 {
		goto j
	}
	aZ = fD
	goto r
a2:
	fC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn1061(m, fC)
	a = m.M
	aZ = fC
	goto r
a1:
	ko = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ko == 0 {
		goto j
	}
	kp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aZ = kp
	goto r
a0:
	km = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if km == 0 {
		goto j
	}
	kn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	aZ = kn
	goto r
aY:
	fx = bX ^ -2147483648
	goto aZ
}
func Fn1258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cf, b, cg, I, J, au, l, av, aw, ax, Z, ay, az, aA, aa, aB int32
	var K, aC, aD, L, aE, aF, aG, t, ab, u, ac, ch, ci, ad, cj, ck int32
	var cl, cm, n, v, w, x, aH, r, aI, cn, co, ae, af, cp, aJ, cq int32
	var aK, h, cr, N, aL, y, aM, cs, ct, aN, aO, aP, aQ, aR, aS, cu int32
	var cv, c, aT, ag, aU, aV, aW, aX, O, aY, cw, cx, cy, cz, aZ, a0 int32
	var a1, a2, ah, a3, cA, z, a4, cB, a5, i, cC, a6, A, a7, cD, cE int32
	var ai, cF, P, cG, o, aj, a8, cH, a9, ak, cI, cJ, cK, cL, ba, cM int32
	var d, cN, cO, bb, p, al, cP, cQ, cR, bc, cS, bd, e, am, be, bf int32
	var bg, bh, Q, bi, cT, cU, cV, cW, bj, bk, bl, bm, an, bn, cX, B int32
	var bo, cY, bp, j, cZ, ao, bq, br, bs, R, S, c0, bt, c1, C, bu int32
	var c2, c3, bv, c4, c5, bw, T, c6, c7, bx, k, c8, c9, by, da, bz int32
	var U, db, q, s, bA, ap, f, bB, aq, bC, bD, bE, bF, V, bG, dc int32
	var dd, de, df, bH, bI, bJ, bK, ar, bL, dg, D, bM, dh, E, bN, bO int32
	var W, bP, X, di, bQ, dj, F, bR, dk, dl, bS, dm, G, bT, g, as int32
	var bU, bV, bW, bX, Y, bY, dn, do, dp, dq, bZ, b0, b1, b2, at, b3 int32
	var dr, H, b4 int32
	var ds, b5, b6, dt, b7, b8, b9, ca, cb, cc, du, dv, dw, dx, dy, dz int64
	var cd, ce int64
	_, _ = cv, cS
	cf = m.G0
	b = cf - 240
	m.G0 = b
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cg != -2147483628 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = J << 4
	l = I + au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J != 0 {
		goto s
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 34359738368
	bb = aw
t:
	p = l
	al = bb
u:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	cP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cQ == -1 {
		G = p
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	dz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dz
	bc = int32(uint32(l-p) >> 4)
	cS = base.B2i32(l == p)
	if l == p {
		goto v
	}
	bd = bc
	e = p
w:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am < 0 {
		goto x
	}
	be = 21
y:
	switch be {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto a
	case 12:
		goto z
	case 14:
		goto A
	case 17, 19:
		goto B
	case 20:
		goto C
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bg == 0 {
		goto D
	}
	bh = bg
	Q = bf
E:
	Fn1061(m, Q)
	a = m.M
	Fn1061(m, Q+16)
	a = m.M
	bi = bh + -1
	if bi != 0 {
		bh = bi
		Q = Q + 32
		goto E
	}
D:
	if am == 0 {
		goto a
	}
	B = bf
h:
	Fn1867(m, B)
	a = m.M
a:
	bo = bd + -1
	if bo != 0 {
		bd = bo
		e = e + 16
		goto w
	}
v:
	if av != 0 {
		Fn1868(m, I)
		a = m.M
	}
	if l == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	cY = m.G0
	bp = 32
	j = cY - bp
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bc + al
	cd = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(cd)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cd)%64) | base.I64_extend_i32_u(j+4)
	cZ = Fn1273(m, 1049375, j+16)
	a = m.M
	m.G0 = j + bp
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cZ
	ao = b + 8
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if br == 0 {
		goto F
	}
	bs = br
	R = bq + 24
G:
	S = R + -16
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bt = 3
	if c0&bt != bt {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 16843009
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(S))) = 72340172838076673
	C = c1 ^ 3
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bu + -1
	if bu != 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c2 == 0 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Fn1867(m, c3)
	a = m.M
H:
	Fn1867(m, C)
	a = m.M
n:
	Fn1077(m, R)
	a = m.M
	bv = bs + -1
	if bv != 0 {
		bs = bv
		R = R + 64
		goto G
	}
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c4 == 0 {
		goto b
	}
	Fn1867(m, bq)
	a = m.M
b:
	m.G0 = b + 240
	return
l:
	if l == G {
		goto I
	}
	bT = int32(uint32(l-G) >> 4)
	g = G
J:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as < 0 {
		goto K
	}
	bU = 21
L:
	switch bU {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto c
	case 12:
		goto M
	case 14:
		goto N
	case 17, 19:
		goto O
	case 20:
		goto P
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bW == 0 {
		goto Q
	}
	bX = bW
	Y = bV
R:
	Fn1061(m, Y)
	a = m.M
	Fn1061(m, Y+16)
	a = m.M
	bY = bX + -1
	if bY != 0 {
		bX = bY
		Y = Y + 32
		goto R
	}
Q:
	if as == 0 {
		goto c
	}
	H = bV
i:
	Fn1867(m, H)
	a = m.M
c:
	b4 = bT + -1
	if b4 != 0 {
		bT = b4
		g = g + 16
		goto J
	}
I:
	if av == 0 {
		goto b
	}
	Fn1868(m, I)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO == 0 {
		goto S
	}
	W = bN + 24
	bP = bO
T:
	X = W + -16
	di = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bQ = 3
	if di&bQ != bQ {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 16843009
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = 72340172838076673
	F = dj ^ 3
	bR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bR + -1
	if bR != 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if dk != 0 {
		dl = *(*int32)(unsafe.Add(a, uint32(F+4)))
		Fn1868(m, dl)
		a = m.M
	}
	Fn1868(m, F)
	a = m.M
o:
	Fn1077(m, W)
	a = m.M
	bS = bP + -1
	if bS != 0 {
		W = W + 64
		bP = bS
		goto T
	}
S:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dm == 0 {
		G = u
		goto l
	}
	Fn1868(m, bN)
	a = m.M
	G = u
	goto l
e:
	if s == 0 {
		E = q
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bA == ap {
		goto U
	}
	f = ap
	bB = int32(uint32(bA-ap) >> 4)
V:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq < 0 {
		goto W
	}
	bC = 21
X:
	switch bC {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
	case 12:
		goto Y
	case 14:
		goto Z
	case 17, 19:
		goto aa
	case 20:
		goto ab
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bE == 0 {
		goto ac
	}
	bF = bE
	V = bD
ad:
	Fn1061(m, V)
	a = m.M
	Fn1061(m, V+16)
	a = m.M
	bG = bF + -1
	if bG != 0 {
		bF = bG
		V = V + 32
		goto ad
	}
ac:
	if aq == 0 {
		goto f
	}
	D = bD
j:
	Fn1867(m, D)
	a = m.M
f:
	bM = bB + -1
	if bM != 0 {
		f = f + 16
		bB = bM
		goto V
	}
U:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dh == 0 {
		E = q
		goto d
	}
	Fn1868(m, s)
	a = m.M
	E = q
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	by = b + 32
	da = m.G0
	bz = 16
	U = da - bz
	m.G0 = U
	Fn1266(m, U, by)
	a = m.M
	db = Fn1556(m, U, b+239, 1102648)
	a = m.M
	Fn1061(m, by)
	a = m.M
	m.G0 = U + bz
	E = db
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	c7 = m.G0
	bx = 32
	k = c7 - bx
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 1102648
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 239
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	ce = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(ce)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(ce)%64) | base.I64_extend_i32_u(k+4)
	c8 = Fn1273(m, 1049375, k+16)
	a = m.M
	m.G0 = k + bx
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = c8
	s = c9
	goto e
ag:
	Fn34(m, 8, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c5 = m.G0
	bw = 16
	T = c5 - bw
	m.G0 = T
	Fn1266(m, T, l1)
	a = m.M
	c6 = Fn1556(m, T, b+239, 1104096)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = T + bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c6
	goto b
s:
	ax = 16384
	if uint32(J) < uint32(ax) {
		goto ah
	}
	Z = ax
ai:
	ay = Z << 6
	az = Fn1865(m, ay)
	a = m.M
	if az == 0 {
		goto ag
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = 4
	aB = 1
	K = b + 104
	aC = b + 97
	aD = b + 80
	L = b + 184
	aE = b + 176 | aB
	aF = b + 216 | aa
	aG = b + 32 | aa
	t = I
	ab = aA
aj:
	u = t + 16
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == -1 {
		p = u
		al = ab
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ch
	ds = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(aG))) = ds
	if ac != -2147483628 {
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + ci<<4
	Fn1254(m, b+176, b+52)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = cl
	s = cm
	goto e
ah:
	Z = J
	goto ai
al:
	bb = int32(uint32(au+-16)>>(uint(aa)%32)) + aB
	goto t
ak:
	n = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if n&255 == 0 {
		goto af
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == x {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	r = w + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI == -1 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cn
	dt = *(*int64)(unsafe.Add(a, uint32(w)+4))
	*(*int64)(unsafe.Add(a, uint32(aF))) = dt
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = co + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aI
	Fn1183(m, b+176, b+216)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if af != 255 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	cp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	N = cp
an:
	aL = 3
	if n&aL != aL {
		q = N
		s = v
		goto e
	}
	y = n & -4
	aM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aM + -1
	if aM != 0 {
		q = N
		s = v
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if cs != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(y+4)))
		Fn1868(m, ct)
		a = m.M
	}
	Fn1868(m, y)
	a = m.M
	q = N
	s = v
	goto e
am:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+174)) = uint8(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(aO)
	b8 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cb
	aP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(aN)
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(K))) = b8
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ca
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aQ = base.I32_wrap_i64(int64(uint64(b6) >> 32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = base.I32_wrap_i64(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = int32(uint32(x-r) >> 4)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cv = base.B2i32(x == r)
	if x == r {
		goto ao
	}
	c = r
	aT = aS
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag < 0 {
		goto aq
	}
	aU = 21
ar:
	switch aU {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto g
	case 12:
		goto as
	case 14:
		goto at
	case 17, 19:
		goto au
	case 20:
		goto av
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aW == 0 {
		goto aw
	}
	aX = aW
	O = aV
ax:
	Fn1061(m, O)
	a = m.M
	Fn1061(m, O+16)
	a = m.M
	aY = aX + -1
	if aY != 0 {
		aX = aY
		O = O + 32
		goto ax
	}
aw:
	if ag == 0 {
		goto g
	}
	z = aV
k:
	Fn1867(m, z)
	a = m.M
g:
	a4 = aT + -1
	if a4 != 0 {
		c = c + 16
		aT = a4
		goto ap
	}
ao:
	if cu != 0 {
		Fn1868(m, v)
		a = m.M
	}
	if x == r {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	cB = m.G0
	a5 = 32
	i = cB - a5
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae + aS
	cc = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(cc)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(cc)%64) | base.I64_extend_i32_u(i+4)
	cC = Fn1273(m, 1049375, i+16)
	a = m.M
	m.G0 = i + a5
	a6 = 3
	if n&a6 != a6 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 16843009
	*(*int64)(unsafe.Add(a, uint32(aD))) = 72340172838076673
	A = n ^ 3
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a7 + -1
	if a7 != 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if cD != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(A+4)))
		Fn1868(m, cE)
		a = m.M
	}
	Fn1868(m, A)
	a = m.M
p:
	Fn1077(m, b+96)
	a = m.M
	E = cC
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -2147483628
	aJ = 1
	cq = m.G0
	aK = 32
	h = cq - aK
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1102648
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 239
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	b7 = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(b7)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aJ)<<(uint(b7)%64) | base.I64_extend_i32_u(h+4)
	cr = Fn1273(m, 1049375, h+16)
	a = m.M
	m.G0 = h + aK
	N = cr
	goto an
av:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a1 == 0 {
		goto az
	}
	a2 = a1
	ah = a0
aA:
	Fn1061(m, ah)
	a = m.M
	a3 = a2 + -1
	if a3 != 0 {
		a2 = a3
		ah = ah + 16
		goto aA
	}
az:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cA == 0 {
		goto g
	}
	z = a0
	goto k
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, aZ)
	a = m.M
	z = aZ
	goto k
at:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cy == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cz
	goto k
as:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cw == 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = cx
	goto k
aq:
	aU = ag ^ -2147483648
	goto ar
ay:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai != cF {
		goto q
	}
	P = b + 20
	cG = m.G0
	o = cG - 16
	m.G0 = o
	aj = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a9 = a8 << 1
	if uint32(aj) < uint32(a9) {
		goto aB
	}
	ak = aj
aC:
	Fn433(m, o+aj, a8, cH, ak, 8, 64)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cI != 1 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn27(m, cJ, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ba = 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = cM + ai<<6
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aH
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+172)))
	*(*uint16)(unsafe.Add(a, uint32(d)+25)) = uint16(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+174)))
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP
	du = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai + ba
	if u != l {
		t = u
		ab = ab + ba
		goto aj
	}
	goto al
aB:
	ak = a9
	goto aC
aD:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = ak
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cL
	m.G0 = o + 16
	goto q
C:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bl == 0 {
		goto aE
	}
	bm = bl
	an = bk
aF:
	Fn1061(m, an)
	a = m.M
	bn = bm + -1
	if bn != 0 {
		bm = bn
		an = an + 16
		goto aF
	}
aE:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cX == 0 {
		goto a
	}
	B = bk
	goto h
B:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1061(m, bj)
	a = m.M
	B = bj
	goto h
A:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cV == 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = cW
	goto h
z:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cT == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = cU
	goto h
x:
	be = am ^ -2147483648
	goto y
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bJ == 0 {
		goto aG
	}
	bK = bJ
	ar = bI
aH:
	Fn1061(m, ar)
	a = m.M
	bL = bK + -1
	if bL != 0 {
		bK = bL
		ar = ar + 16
		goto aH
	}
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dg == 0 {
		goto f
	}
	D = bI
	goto j
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn1061(m, bH)
	a = m.M
	D = bH
	goto j
Z:
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if de == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = df
	goto j
Y:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dc == 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = dd
	goto j
W:
	bC = aq ^ -2147483648
	goto X
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b1 == 0 {
		goto aI
	}
	b2 = b1
	at = b0
aJ:
	Fn1061(m, at)
	a = m.M
	b3 = b2 + -1
	if b3 != 0 {
		b2 = b3
		at = at + 16
		goto aJ
	}
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dr == 0 {
		goto c
	}
	H = b0
	goto i
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1061(m, bZ)
	a = m.M
	H = bZ
	goto i
N:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dp == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = dq
	goto i
M:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dn == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = do
	goto i
K:
	bU = as ^ -2147483648
	goto L
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, b, aL, k, o, H, f, I, J, K, w, L, N, O, P, Q int32
	var p, R, S, i, x, T, aM, U, aN, V, W, y, X, Y, aO, aP int32
	var aQ, aR, z, aS, q, aT, j, A, Z, aU, aa, B, aV, aW, aX, aY int32
	var aZ, g, a0, a1, ab, ac, h, r, a2, ad, s, c, ae, C, af, ag int32
	var ah, ai, t, aj, a3, a4, a5, a6, ak, al, am, an, D, ao, a7, l int32
	var ap, aq, ar, as, a8, d, at, E, au, av, aw, ax, u, ay, a9, ba int32
	var bb, bc, az, aA, aB, aC, F, aD, bd, n, aE, be, aF, e, bf, G int32
	var aG, aH, bg, aI, v, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, aJ int64
	_ = a8
	aK = m.G0
	b = aK - 128
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL != -2147483628 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = o << 4
	f = k + H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o != 0 {
		goto i
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	h = k
	r = J
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	br = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad != -1 {
		goto j
	}
	s = h
k:
	if f == s {
		goto l
	}
	c = s
	ae = int32(uint32(f-s) >> 4)
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C < 0 {
		goto n
	}
	af = 21
o:
	switch af {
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto t
	}
	ai = ah
	t = ag
u:
	Fn1061(m, t)
	a = m.M
	Fn1061(m, t+16)
	a = m.M
	aj = ai + -1
	if aj != 0 {
		ai = aj
		t = t + 32
		goto u
	}
t:
	if C == 0 {
		goto a
	}
	l = ag
c:
	Fn1867(m, l)
	a = m.M
a:
	ap = ae + -1
	if ap != 0 {
		c = c + 16
		ae = ap
		goto m
	}
l:
	if I != 0 {
		Fn1868(m, k)
		a = m.M
	}
d:
	m.G0 = b + 128
	return
v:
	Fn34(m, 8, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bg = m.G0
	aI = 16
	v = bg - aI
	m.G0 = v
	Fn1266(m, v, l1)
	a = m.M
	bh = Fn1556(m, v, b+127, 1103592)
	a = m.M
	Fn1061(m, l1)
	a = m.M
	m.G0 = v + aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	goto d
j:
	aq = int32(uint32(f-h) >> 4)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = base.B2i32(f == h)
	if f == h {
		goto w
	}
	d = h
	at = aq
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E < 0 {
		goto y
	}
	au = 21
z:
	switch au {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto b
	case 12:
		goto A
	case 14:
		goto B
	case 17, 19:
		goto C
	case 20:
		goto D
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw == 0 {
		goto E
	}
	ax = aw
	u = av
F:
	Fn1061(m, u)
	a = m.M
	Fn1061(m, u+16)
	a = m.M
	ay = ax + -1
	if ay != 0 {
		ax = ay
		u = u + 32
		goto F
	}
E:
	if E == 0 {
		goto b
	}
	n = av
e:
	Fn1867(m, n)
	a = m.M
b:
	aE = at + -1
	if aE != 0 {
		d = d + 16
		at = aE
		goto x
	}
w:
	if I != 0 {
		Fn1868(m, k)
		a = m.M
	}
	if f == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	be = m.G0
	aF = 32
	e = be - aF
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1106728
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq + r
	aJ = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(347))<<(uint(aJ)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(1))<<(uint(aJ)%64) | base.I64_extend_i32_u(e+4)
	bf = Fn1273(m, 1049375, e+16)
	a = m.M
	m.G0 = e + aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	if ar == 0 {
		goto G
	}
	G = as
	aG = ar
H:
	Fn1077(m, G)
	a = m.M
	aH = aG + -1
	if aH != 0 {
		G = G + 40
		aG = aH
		goto H
	}
G:
	if ad == 0 {
		goto d
	}
	Fn1868(m, as)
	a = m.M
	goto d
i:
	K = 26214
	if uint32(o) < uint32(K) {
		goto I
	}
	w = K
J:
	L = w * 40
	N = Fn1865(m, L)
	a = m.M
	if N == 0 {
		goto v
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	P = 4
	Q = 1
	p = b + 72
	R = b + 64 | Q
	S = b + 104 | P
	i = k
	x = O
K:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == -1 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	Fn1183(m, b+64, b+104)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if U != 255 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto N
	}
	y = V
	X = W
O:
	Fn1077(m, y)
	a = m.M
	Y = X + -1
	if Y != 0 {
		y = y + 40
		X = Y
		goto O
	}
N:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		Fn1868(m, V)
		a = m.M
	}
	s = i + 16
	goto k
I:
	w = o
	goto J
L:
	h = i + 16
	r = x
	goto f
P:
	h = f
	r = int32(uint32(H+-16)>>(uint(P)%32)) + Q
	goto f
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(aQ)
	bj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != aS {
		goto g
	}
	q = b + 12
	aT = m.G0
	j = aT - 16
	m.G0 = j
	A = 4
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aa = Z << 1
	if uint32(A) < uint32(aa) {
		goto Q
	}
	B = A
R:
	Fn433(m, j+A, Z, aU, B, 8, 40)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aV != 1 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27(m, aW, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = aZ + z*40
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(U)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aR
	bn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bq
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + ab
	ac = i + 16
	if ac != f {
		i = ac
		x = x + ab
		goto K
	}
	goto P
Q:
	B = aa
	goto R
S:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aY
	m.G0 = j + 16
	goto g
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 0 {
		goto T
	}
	an = am
	D = al
U:
	Fn1061(m, D)
	a = m.M
	ao = an + -1
	if ao != 0 {
		an = ao
		D = D + 16
		goto U
	}
T:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 == 0 {
		goto a
	}
	l = al
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn1061(m, ak)
	a = m.M
	l = ak
	goto c
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a5 == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = a6
	goto c
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = a4
	goto c
n:
	af = C ^ -2147483648
	goto o
D:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aB == 0 {
		goto V
	}
	aC = aB
	F = aA
W:
	Fn1061(m, F)
	a = m.M
	aD = aC + -1
	if aD != 0 {
		aC = aD
		F = F + 16
		goto W
	}
V:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd == 0 {
		goto b
	}
	n = aA
	goto e
C:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1061(m, az)
	a = m.M
	n = az
	goto e
B:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = bc
	goto e
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a9 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ba
	goto e
y:
	au = E ^ -2147483648
	goto z
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var d, c, a, e int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	Fn1378(m, l0, a+12, l2, l3, l4, l5)
	b = m.M
	m.G0 = a + c
	return
}
