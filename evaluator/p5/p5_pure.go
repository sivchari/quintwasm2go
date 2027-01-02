package p5

import (
	base "github.com/sivchari/quintwasm2go/evaluator/base"
	_ "github.com/sivchari/quintwasm2go/evaluator/p4"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32, l1 int32) {
	if l0 == 0 {
		Fn92(m, 1063184, 35, 1063204)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn1632(m, l1, l0)
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn33(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, k, c, f, w, d, x, y, j, l, n, o, p, q, r int32
	var z, s, A, g, B, e, t, h, i, u, C int32
	v = m.G0
	b = v - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != c {
		goto c
	}
	f = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c + 1
	if 0 <= d {
		goto d
	}
	p = 1
	q = 4
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(f+q))) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(s+c))) = uint8(A)
	h = d
	i = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
g:
	Fn34(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		goto h
	}
	Fn34(m, u, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(B)
	e = c + 1
	if uint32(k) <= uint32(e) {
		h = e
		i = g
		goto a
	}
	if e != 0 {
		goto i
	}
	Fn1868(m, g)
	a = m.M
	h = 0
	i = 1
	goto a
d:
	if c == 0 {
		goto j
	}
	x = Fn1870(m, w, d)
	a = m.M
	j = x
k:
	if j != 0 {
		n = j
		goto b
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	o = l
l:
	p = o
	q = 8
	r = d
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	o = 0
	goto l
j:
	if d == 0 {
		n = 1
		goto b
	}
	y = Fn1864(m, d)
	a = m.M
	j = y
	goto k
i:
	t = Fn1870(m, g, e)
	a = m.M
	if t == 0 {
		goto g
	}
	h = e
	i = t
	goto a
h:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn35(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 35
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1063184
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1063204
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, T, c, g, h, v, i, j, U, w, x, V, y, W, z, X int32
	var A, Y, B, Z, C, aa, D, ab, s, E, F, k, G, H, I, J int32
	var K, t, l, n, ac, L, N, o, ad, d, O, e, ae, P, Q, af int32
	var R, ag, p, ah, f, S, q, r, ai, aj, b int32
	var ak int64
	u = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	g = l2 + 1
	if g < u {
		s = u
		goto d
	}
	h = Fn1865(m, g)
	a = m.M
	if h == 0 {
		s = 1
		goto d
	}
	if l2 == 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, h, l1, l2)
f:
	if uint32(l2) < 8 {
		goto g
	}
	v = (l1 + 3) & -4
	if v == l1 {
		goto h
	}
	i = v - l1
	j = 0
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if U == 0 {
		b = j
		goto b
	}
	w = j + 1
	if i != w {
		j = w
		goto i
	}
	x = l2 + -8
	if uint32(x) < uint32(i) {
		l = i
		goto e
	}
	E = i
	F = x
j:
	k = E
k:
	G = 16843008
	H = l1 + k
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(H+4)))
	K = -2139062144
	if (G-I|I)&(G-J|J)&K != K {
		l = k
		goto e
	}
	t = k + 8
	if uint32(t) <= uint32(F) {
		k = t
		goto k
	}
	l = t
e:
	if l2 == l {
		goto a
	}
	n = l
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if ac != 0 {
		goto m
	}
	b = n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
n:
	m.G0 = c + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	N = c + 8
	o = c + 20
	ad = m.G0
	d = ad - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if O != e {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = 1
	Q = e + P
	Fn28(m, d+4, e, ae, Q)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af == P {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(R+e))) = uint8(ag)
	q = Q
	r = R
c:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(N))) = r
	m.G0 = d + 16
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
h:
	E = 0
	F = l2 + -8
	goto j
d:
	if s == 0 {
		goto q
	}
	Fn34(m, s, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 0 {
		b = 0
		goto b
	}
	y = 1
	if l2 == y {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if W == 0 {
		b = y
		goto b
	}
	z = 2
	if l2 == z {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if X == 0 {
		b = z
		goto b
	}
	A = 3
	if l2 == A {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if Y == 0 {
		b = A
		goto b
	}
	B = 4
	if l2 == B {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Z == 0 {
		b = B
		goto b
	}
	C = 5
	if l2 == C {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aa == 0 {
		b = C
		goto b
	}
	D = 6
	if l2 == D {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ab != 0 {
		goto a
	}
	b = D
	goto b
q:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto a
m:
	L = n + 1
	if l2 != L {
		n = L
		goto l
	}
	goto r
s:
	Fn27(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(p+e))) = uint8(ah)
	f = e + 1
	if uint32(O) <= uint32(f) {
		q = f
		r = p
		goto c
	}
	if f == 0 {
		Fn1867(m, p)
		a = m.M
		q = 0
		r = 1
		goto c
	}
	S = Fn1870(m, p, f)
	a = m.M
	if S == 0 {
		goto s
	}
	q = f
	r = S
	goto c
}
func Fn77(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var o, b, f, p, q, g, h, r, c, s, i, j, t, d, u int32
	var e, k, l, n int64
	o = m.G0
	b = o - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	f = l0 & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	if l5 == 0 {
		l = 32
		n = base.I64_extend_i32_u(int32(14)) << (uint(l) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = n | base.I64_extend_i32_u(b)
		i = 16
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(i)<<(uint(l)%64) | base.I64_extend_i32_u(b+i)
		j = 32
		t = m.G0
		d = t - j
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + j
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1049567
		u = 1
		*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(u)
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l7
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
		Fn1631(m, d+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
		e = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(e) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k | base.I64_extend_i32_u(b)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(e)%64) | base.I64_extend_i32_u(b+24)
		g = 16
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(g)<<(uint(e)%64) | base.I64_extend_i32_u(b+g)
		h = 32
		r = m.G0
		c = r - h
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + h
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1049622
		s = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(s)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = l7
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn1631(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var im, b, au, ac, cU, cV, cW, br, cX, cY, af, in, io, ip, iq, bs int32
	var ir, is, it, iu, cZ, y, q, c0, c1, ag, av, c2, c3, c4, iv, bt int32
	var c5, c6, c7, c8, iw, bu, c9, bv, da, bw, db, dc, dd, de, df, ix int32
	var bx, dg, dh, di, ah, E, z, by, aw, bz, bA, dj, bB, v, dk, dl int32
	var dm, dn, do, dp, bC, bD, iy, d, U, dq, dr, ds, dt, du, dv, dw int32
	var ax, dx, dy, ai, w, bE, dz, dA, dB, dC, dD, dE, bF, bG, iz, e int32
	var V, dF, dG, dH, dI, dJ, dK, dL, ay, dM, dN, bH, dO, dP, dQ, dR int32
	var dS, W, dT, dU, dV, dW, dX, dY, dZ, az, d0, d1, bI, iA, X, aj int32
	var bJ, d2, bK, bL, d3, d4, d5, d6, d7, aA, aB, d8, ak, d9, ea, eb int32
	var F, G, A, aC, ec, ed, ee, ef, eg, al, eh, ei, aD, ej, iB, ek int32
	var bM, el, em, en, eo, iC, bN, ep, bO, eq, bP, er, es, et, eu, ev int32
	var iD, bQ, ew, ex, aE, bR, r, aF, ey, ez, eA, eB, eC, am, eD, eE int32
	var aG, eF, iE, eG, bS, eH, eI, eJ, eK, iF, bT, eL, bU, eM, bV, eN int32
	var eO, eP, eQ, eR, iG, bW, eS, eT, aH, bX, s, aI, eU, eV, eW, eX int32
	var eY, an, eZ, e0, aJ, e1, iH, e2, bY, e3, e4, e5, e6, iI, bZ, e7 int32
	var b0, e8, b1, e9, fa, fb, fc, fd, iJ, b2, fe, ff, b3, aK, t, aL int32
	var fg, fh, fi, fj, fk, ao, fl, fm, aM, fn, iK, fo, b4, fp, fq, fr int32
	var fs, iL, b5, ft, b6, fu, b7, fv, fw, fx, fy, fz, iM, b8, fA, fB int32
	var H, fC, iN, Y, B, b9, aN, ca, cb, fD, cc, fE, u, fF, fG, ap int32
	var fH, fI, aO, fJ, iO, cd, fK, fL, fM, fN, iP, ce, fO, cf, fP, cg int32
	var fQ, fR, fS, fT, fU, iQ, ch, fV, fW, fX, aq, C, ci, aP, cj, ck int32
	var fY, aQ, I, cl, fZ, f0, f1, f2, f3, Z, f4, f5, f6, f7, f8, f9 int32
	var ga, aR, gb, gc, ad, gd, ge, gf, gg, gh, aa, gi, gj, gk, gl, gm int32
	var gn, gp, aS, gq, gr, cm, gs, gt, gu, gv, gw, ab, gx, gy, gz, gA int32
	var gB, gC, gD, aT, gE, gF, aU, aV, ae, gG, cn, co, iR, f, iS, gH int32
	var D, aW, gI, gJ, gK, cp, aX, aY, iT, gL, gM, iU, iV, iW, iX, ar int32
	var x, aZ, a0, iY, c, gN, cq, cr, iZ, g, gO, i0, J, gP, cs, ct int32
	var i1, h, gQ, i2, K, gR, i3, L, gS, i4, N, gT, cu, cv, i5, i int32
	var gU, cw, cx, i6, j, gV, cy, cz, i7, k, gW, cA, cB, i8, l, gX int32
	var cC, cD, i9, n, gY, ja, O, gZ, cE, cF, jb, o, jc, P, g0, jd int32
	var Q, g1, je, R, g2, jf, S, g3, cG, cH, jg, p, jh, T int32
	var as, a1, at, g4, a2, g5, g6, ji, a3, g7, jj, a4, g8, jk, g9, jl int64
	var ha, cI, hb, hc, jm, hd, he, cJ, a5, hf, hg, jn, a6, hh, jo, a7 int64
	var hi, jp, hj, jq, hk, cK, hl, hm, jr, hn, ho, cL, hp, js, a8, hq int64
	var jt, a9, hr, ju, hs, jv, ht, cM, hu, hv, jw, hw, hx, cN, hy, jx int64
	var ba, hz, jy, bb, hA, jz, hB, jA, hC, cO, hD, hE, jB, hF, hG, cP int64
	var hH, jC, bc, hI, jD, bd, hJ, jE, hK, jF, hL, cQ, hM, hN, jG, hO int64
	var hP, cR, hQ, jH, be, hR, jI, bf, hS, jJ, hT, jK, hU, cS, hV, hW int64
	var jL, hX, hY, cT, bg, hZ, bh, h0, h1, bi, h2, h3, bj, h4, h5, h6 int64
	var h7, bk, h8, bl, h9, bm, ia, bn, ib, bo, ic, id, bp, ie, ig, ih int64
	var ii, ij, bq, ik, il int64
	_, _, _, _, _, _, _, _, _ = in, io, ip, iq, ir, is, it, iu, iS
	im = m.G0
	b = im - 1328
	m.G0 = b
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	if as == 0 {
		goto z
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 0 {
		goto A
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if at == 0 {
		goto B
	}
	g4 = at + as
	if uint64(g4) < uint64(at) {
		goto C
	}
	if uint64(as) < uint64(a1) {
		goto D
	}
	if uint32(l3) <= 16 {
		goto E
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(l1)+26)))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l1)+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	if uint64(as) < 4294967296 {
		goto F
	}
	cU = 2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	base.MemoryFill(m, b+16, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	if uint64(a1) < 4294967296 {
		goto H
	}
	cV = 2
I:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cV
	base.MemoryFill(m, b+184, int32(0), int32(152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	if uint64(at) < 4294967296 {
		goto J
	}
	cW = 2
K:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cW
	br = 0
	base.MemoryFill(m, b+352, br, int32(152))
	base.MemoryFill(m, b+512, br, int32(156))
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cX
	cY = base.I32_wrap_i64(int64(uint64((base.I64_extend_i32_s(ac)-base.I64_clz(g4+-1))*1292913986+82746495104) >> 32))
	af = base.I32_extend16_s(cY)
	if ac < br {
		goto L
	}
	in = Fn106(m, b+8, ac)
	a = m.M
	io = Fn106(m, b+176, ac)
	a = m.M
	ip = Fn106(m, b+344, ac)
	a = m.M
M:
	if -1 < af {
		goto N
	}
	bs = (0 - af) & 65535
	ir = Fn139(m, b+8, bs)
	a = m.M
	is = Fn139(m, b+176, bs)
	a = m.M
	it = Fn139(m, b+344, bs)
	a = m.M
O:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	y = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if uint32(y) < uint32(cZ) {
		goto P
	}
	q = y
Q:
	if 40 < uint32(q) {
		goto R
	}
	if q != 0 {
		goto S
	}
	ah = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = ah
	E = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if uint32(ah) < uint32(E) {
		goto T
	}
	z = ah
U:
	if 41 <= uint32(z) {
		goto V
	}
	by = 0
	if z == by {
		bB = by
		goto c
	}
	aw = z << 2
W:
	bz = *(*int32)(unsafe.Add(a, uint32(b+504+aw)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+1160+aw)))
	if bz != bA {
		goto X
	}
	dj = aw + -4
	if dj == 0 {
		bB = by
		goto c
	}
	aw = dj
	goto W
Y:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.G0 = b + 1328
	return
Z:
	jh = m.G0
	T = jh - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = I
	il = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = il | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = il | base.I64_extend_i32_u(T+12)
	Fn92(m, 1048832, T+16, 1073820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	g3 = 0
	cG = 40
	cH = 1069376
	jg = m.G0
	p = jg - 32
	m.G0 = p
	if uint32(cG) < uint32(D) {
		goto ab
	}
	bq = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(g3) <= uint32(D) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bq | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bq | base.I64_extend_i32_u(p+8)
	Fn92(m, 1048753, p+16, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	g2 = 40
	jf = m.G0
	S = jf - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = g2
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g2
	ij = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = ij | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ij | base.I64_extend_i32_u(S+12)
	Fn92(m, 1048832, S+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	g1 = 40
	je = m.G0
	R = je - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g1
	ii = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ii | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = ii | base.I64_extend_i32_u(R+12)
	Fn92(m, 1048832, R+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	g0 = 40
	jd = m.G0
	Q = jd - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g0
	ih = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = ih | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = ih | base.I64_extend_i32_u(Q+12)
	Fn92(m, 1048832, Q+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	jc = m.G0
	P = jc - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l3
	ig = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = ig | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = ig | base.I64_extend_i32_u(P+12)
	Fn92(m, 1048832, P+16, 1073804)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gZ = 0
	cE = 40
	cF = 1069376
	jb = m.G0
	o = jb - 32
	m.G0 = o
	if uint32(cE) < uint32(C) {
		goto ai
	}
	bp = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gZ) <= uint32(C) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bp | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bp | base.I64_extend_i32_u(o+8)
	Fn92(m, 1048753, o+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	gY = 40
	ja = m.G0
	O = ja - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = gY
	id = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = id | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = id | base.I64_extend_i32_u(O+12)
	Fn92(m, 1048832, O+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gX = 0
	cC = 40
	cD = 1069376
	i9 = m.G0
	n = i9 - 32
	m.G0 = n
	if uint32(cC) < uint32(u) {
		goto am
	}
	bo = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gX) <= uint32(u) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gX
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bo | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bo | base.I64_extend_i32_u(n+8)
	Fn92(m, 1048753, n+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gW = 0
	cA = 40
	cB = 1069376
	i8 = m.G0
	l = i8 - 32
	m.G0 = l
	if uint32(cA) < uint32(B) {
		goto ap
	}
	bn = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gW) <= uint32(B) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bn | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bn | base.I64_extend_i32_u(l+8)
	Fn92(m, 1048753, l+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gV = 0
	cy = 40
	cz = 1069376
	i7 = m.G0
	k = i7 - 32
	m.G0 = k
	if uint32(cy) < uint32(t) {
		goto at
	}
	bm = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gV) <= uint32(t) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gV
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bm | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bm | base.I64_extend_i32_u(k+8)
	Fn92(m, 1048753, k+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gU = 0
	cw = 40
	cx = 1069376
	i6 = m.G0
	j = i6 - 32
	m.G0 = j
	if uint32(cw) < uint32(s) {
		goto ax
	}
	bl = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gU) <= uint32(s) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bl | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl | base.I64_extend_i32_u(j+8)
	Fn92(m, 1048753, j+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gT = 0
	cu = 40
	cv = 1069376
	i5 = m.G0
	i = i5 - 32
	m.G0 = i
	if uint32(cu) < uint32(r) {
		goto aB
	}
	bk = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gT) <= uint32(r) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bk | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bk | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn92(m, 1069347, 53, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gS = 40
	i4 = m.G0
	N = i4 - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gS
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = gS
	h7 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = h7 | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = h7 | base.I64_extend_i32_u(N+12)
	Fn92(m, 1048832, N+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gR = 40
	i3 = m.G0
	L = i3 - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = gR
	h6 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = h6 | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = h6 | base.I64_extend_i32_u(L+12)
	Fn92(m, 1048832, L+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gQ = 40
	i2 = m.G0
	K = i2 - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = gQ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gQ
	h5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = h5 | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = h5 | base.I64_extend_i32_u(K+12)
	Fn92(m, 1048832, K+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	gP = 0
	cs = 40
	ct = 1069376
	i1 = m.G0
	h = i1 - 32
	m.G0 = h
	if uint32(cs) < uint32(z) {
		goto aH
	}
	bj = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gP) <= uint32(z) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bj | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bj | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gO = 40
	i0 = m.G0
	J = i0 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gO
	h3 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = h3 | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = h3 | base.I64_extend_i32_u(J+12)
	Fn92(m, 1048832, J+16, 1069376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	gN = 0
	cq = 40
	cr = 1069376
	iZ = m.G0
	g = iZ - 32
	m.G0 = g
	if uint32(cq) < uint32(q) {
		goto aK
	}
	bi = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gN) <= uint32(q) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bi | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bi | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn92(m, 1068886, 91, 1073788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn92(m, 1073436, 111, 1073852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn92(m, 1073508, 109, 1073868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn92(m, 1073264, 57, 1073772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn92(m, 1073216, 59, 1073756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn92(m, 1073024, 57, 1073740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cU = 1
	goto G
H:
	cV = 1
	goto I
J:
	cW = 1
	goto K
L:
	iq = Fn106(m, b+508, base.I32_extend16_s(0-ac))
	a = m.M
	goto M
N:
	iu = Fn139(m, b+508, cY&32767)
	a = m.M
	goto O
P:
	q = cZ
	goto Q
S:
	c0 = 0
	if q == 1 {
		db = c0
		dc = c0
		goto aM
	}
	c1 = 0
	ag = b + 1164
	av = b + 344
	c2 = c1
	c3 = c1
aN:
	c4 = *(*int32)(unsafe.Add(a, uint32(av)))
	iv = *(*int32)(unsafe.Add(a, uint32(ag)))
	bt = c4 + iv
	c5 = bt + c2&1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	c6 = 4
	c7 = ag + c6
	c8 = *(*int32)(unsafe.Add(a, uint32(av+c6)))
	iw = *(*int32)(unsafe.Add(a, uint32(c7)))
	bu = c8 + iw
	c9 = bu + (base.B2i32(uint32(bt) < uint32(c4)) | base.B2i32(uint32(c5) < uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9
	bv = base.B2i32(uint32(bu) < uint32(c8)) | base.B2i32(uint32(c9) < uint32(bu))
	da = 8
	bw = c3 + 2
	if q&62 != bw {
		ag = ag + da
		av = av + da
		c2 = bv
		c3 = bw
		goto aN
	}
	if q&1 == 0 {
		dh = bv
		goto aO
	}
	db = bv
	dc = bw
aM:
	dd = dc << 2
	de = b + 1164 + dd
	df = *(*int32)(unsafe.Add(a, uint32(b+344+dd)))
	ix = *(*int32)(unsafe.Add(a, uint32(de)))
	bx = df + ix
	dg = bx + db
	*(*int32)(unsafe.Add(a, uint32(de))) = dg
	dh = base.B2i32(uint32(bx) < uint32(df)) | base.B2i32(uint32(dg) < uint32(bx))
aO:
	if dh == 0 {
		ah = q
		goto j
	}
	if q == 40 {
		goto aJ
	}
	di = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+q<<2))) = di
	ah = q + di
	goto j
T:
	z = E
	goto U
c:
	if bB < au {
		goto aP
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if 40 < uint32(v) {
		goto aQ
	}
	if v != 0 {
		goto aR
	}
	ai = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if 40 < uint32(w) {
		goto aS
	}
	bE = 0
	if w == bE {
		bH = bE
		goto l
	}
	dz = 2
	dA = w << (uint(dz) % 32)
	dB = dA + -4
	dC = int32(uint32(dB)>>(uint(dz)%32)) + 1
	dD = dC & 3
	if 12 <= uint32(dB) {
		goto aT
	}
	dL = b + 176
	hl = 0
aU:
	ay = dL
	hm = hl
	dM = dD << 2
aV:
	jr = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	hn = jr*10 + hm
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(hn)
	ho = int64(uint64(hn) >> 32)
	dN = dM + -4
	if dN != 0 {
		ay = ay + 4
		hm = ho
		dM = dN
		goto aV
	}
	cL = ho
aW:
	if base.B2i32(cL == 0) == 0 {
		goto aX
	}
	bH = w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bH
	if y == 0 {
		bI = bE
		goto m
	}
	dO = 2
	dP = y << (uint(dO) % 32)
	dQ = dP + -4
	dR = int32(uint32(dQ)>>(uint(dO)%32)) + 1
	dS = dR & 3
	if 12 <= uint32(dQ) {
		goto aY
	}
	dZ = b + 344
	hu = 0
aZ:
	az = dZ
	hv = hu
	d0 = dS << 2
a0:
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	hw = jw*10 + hv
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(hw)
	hx = int64(uint64(hw) >> 32)
	d1 = d0 + -4
	if d1 != 0 {
		az = az + 4
		hv = hx
		d0 = d1
		goto a0
	}
	cN = hx
a1:
	if base.B2i32(cN == 0) == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = y
	X = af
	aj = ai
	bJ = y
n:
	d2 = b + 672
	bK = b + 508
	bL = 164
	base.MemoryCopy(m, d2, bK, bL)
	d3 = Fn106(m, d2, 1)
	a = m.M
	d4 = b + 836
	base.MemoryCopy(m, d4, bK, bL)
	d5 = Fn106(m, d4, 2)
	a = m.M
	d6 = b + 1000
	base.MemoryCopy(m, d6, bK, bL)
	d7 = Fn106(m, d6, 3)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d7)+160))
	if uint32(aA) < uint32(aj) {
		goto a3
	}
	aB = aA
a4:
	if 40 < uint32(aB) {
		ae = aB
		goto o
	}
	d8 = b + 504
	ak = b + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(d3)+160))
	ea = *(*int32)(unsafe.Add(a, uint32(d5)+160))
	eb = aj
	F = 0
	G = bJ
	A = aB
a5:
	if A == 0 {
		goto d
	}
	aC = A << 2
a6:
	ec = *(*int32)(unsafe.Add(a, uint32(ak+aC)))
	ed = *(*int32)(unsafe.Add(a, uint32(b+996+aC)))
	if ec != ed {
		goto a7
	}
	ee = aC + -4
	if ee == 0 {
		goto d
	}
	aC = ee
	goto a6
X:
	bB = base.B2i32(uint32(bA) < uint32(bz)) - base.B2i32(uint32(bz) < uint32(bA))
	goto c
aP:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	X = af + 1
	aj = iA
	bJ = y
	goto n
p:
	if cJ == 0 {
		ai = v
		goto k
	}
	if v == 40 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+dl))) = base.I32_wrap_i64(cJ)
	ai = v + 1
	goto k
q:
	ax = dw
	hc = hb
	dx = do << 2
a8:
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	hd = jm*10 + hc
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(hd)
	he = int64(uint64(hd) >> 32)
	dy = dx + -4
	if dy != 0 {
		ax = ax + 4
		hc = he
		dx = dy
		goto a8
	}
	cJ = he
	goto p
a9:
	U = b + 8
	g6 = 0
	dq = dn & 2147483644
ba:
	ji = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	a3 = 10
	g7 = ji*a3 + g6
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(g7)
	dr = U + 4
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(dr))))
	a4 = 32
	g8 = jj*a3 + int64(uint64(g7)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(dr))) = uint32(g8)
	ds = U + 8
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	g9 = jk*a3 + int64(uint64(g8)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(ds))) = uint32(g9)
	dt = U + 12
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(dt))))
	ha = jl*a3 + int64(uint64(g9)>>(uint(a4)%64))
	*(*uint32)(unsafe.Add(a, uint32(dt))) = uint32(ha)
	cI = int64(uint64(ha) >> (uint(a4) % 64))
	du = U + 16
	dv = dq + -4
	if dv != 0 {
		U = du
		g6 = cI
		dq = dv
		goto ba
	}
	if do == 0 {
		cJ = cI
		goto p
	}
	dw = du
	hb = cI
	goto q
aQ:
	dp = 0
	bC = 40
	bD = 1069376
	iy = m.G0
	d = iy - 32
	m.G0 = d
	if uint32(bC) < uint32(v) {
		goto bb
	}
	a2 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(dp) <= uint32(v) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a2 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dk = 2
	dl = v << (uint(dk) % 32)
	dm = dl + -4
	dn = int32(uint32(dm)>>(uint(dk)%32)) + 1
	do = dn & 3
	if 12 <= uint32(dm) {
		goto a9
	}
	dw = b + 8
	hb = 0
	goto q
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a2 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	g5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g5 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g5 | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	V = b + 176
	hg = 0
	dF = dC & 2147483644
bd:
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	a6 = 10
	hh = jn*a6 + hg
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(hh)
	dG = V + 4
	jo = int64(*(*uint32)(unsafe.Add(a, uint32(dG))))
	a7 = 32
	hi = jo*a6 + int64(uint64(hh)>>(uint(a7)%64))
	*(*uint32)(unsafe.Add(a, uint32(dG))) = uint32(hi)
	dH = V + 8
	jp = int64(*(*uint32)(unsafe.Add(a, uint32(dH))))
	hj = jp*a6 + int64(uint64(hi)>>(uint(a7)%64))
	*(*uint32)(unsafe.Add(a, uint32(dH))) = uint32(hj)
	dI = V + 12
	jq = int64(*(*uint32)(unsafe.Add(a, uint32(dI))))
	hk = jq*a6 + int64(uint64(hj)>>(uint(a7)%64))
	*(*uint32)(unsafe.Add(a, uint32(dI))) = uint32(hk)
	cK = int64(uint64(hk) >> (uint(a7) % 64))
	dJ = V + 16
	dK = dF + -4
	if dK != 0 {
		V = dJ
		hg = cK
		dF = dK
		goto bd
	}
	if dD == 0 {
		cL = cK
		goto aW
	}
	dL = dJ
	hl = cK
	goto aU
aS:
	dE = 0
	bF = 40
	bG = 1069376
	iz = m.G0
	e = iz - 32
	m.G0 = e
	if uint32(bF) < uint32(w) {
		goto be
	}
	a5 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(dE) <= uint32(w) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a5 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a5 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a5 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bF
	hf = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hf | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hf | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	if w == 40 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+dA))) = base.I32_wrap_i64(cL)
	bH = w + 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bI
	X = af
	aj = ai
	bJ = bI
	goto n
aY:
	W = b + 344
	hp = 0
	dT = dR & 2147483644
bg:
	js = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	a8 = 10
	hq = js*a8 + hp
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(hq)
	dU = W + 4
	jt = int64(*(*uint32)(unsafe.Add(a, uint32(dU))))
	a9 = 32
	hr = jt*a8 + int64(uint64(hq)>>(uint(a9)%64))
	*(*uint32)(unsafe.Add(a, uint32(dU))) = uint32(hr)
	dV = W + 8
	ju = int64(*(*uint32)(unsafe.Add(a, uint32(dV))))
	hs = ju*a8 + int64(uint64(hr)>>(uint(a9)%64))
	*(*uint32)(unsafe.Add(a, uint32(dV))) = uint32(hs)
	dW = W + 12
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(dW))))
	ht = jv*a8 + int64(uint64(hs)>>(uint(a9)%64))
	*(*uint32)(unsafe.Add(a, uint32(dW))) = uint32(ht)
	cM = int64(uint64(ht) >> (uint(a9) % 64))
	dX = W + 16
	dY = dT + -4
	if dY != 0 {
		W = dX
		hp = cM
		dT = dY
		goto bg
	}
	if dS == 0 {
		cN = cM
		goto a1
	}
	dZ = dX
	hu = cM
	goto aZ
a2:
	if y == 40 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+dP))) = base.I32_wrap_i64(cN)
	bI = y + 1
	goto m
a:
	if uint32(x) <= uint32(l3) {
		goto Y
	}
	aZ = 0
	a0 = 1073836
	iY = m.G0
	c = iY - 32
	m.G0 = c
	if uint32(l3) < uint32(aZ) {
		goto bh
	}
	if uint32(l3) < uint32(x) {
		goto bi
	}
	bh = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aZ) <= uint32(x) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cp = F
	aX = 0
bk:
	aY = l2 + cp
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if iT != 57 {
		goto bl
	}
	gL = -1
	gM = cp + gL
	if gM == gL {
		goto bm
	}
	cp = gM
	aX = aX + 1
	goto bk
bn:
	if au <= aQ {
		ar = X
		x = I
		goto a
	}
	iS = Fn106(m, b+8, 1)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(E) < uint32(gH) {
		goto bo
	}
	D = E
bp:
	if 41 <= uint32(D) {
		goto aa
	}
	if D == 0 {
		goto b
	}
	aW = D << 2
bq:
	gI = *(*int32)(unsafe.Add(a, uint32(b+4+aW)))
	gJ = *(*int32)(unsafe.Add(a, uint32(b+504+aW)))
	if gI != gJ {
		goto br
	}
	gK = aW + -4
	if gK == 0 {
		goto b
	}
	aW = gK
	goto bq
o:
	gG = 0
	cn = 40
	co = 1069376
	iR = m.G0
	f = iR - 32
	m.G0 = f
	if uint32(cn) < uint32(ae) {
		goto bs
	}
	bg = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(gG) <= uint32(ae) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bg | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bg | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	aB = aj
	goto a4
bu:
	ae = aV
	goto o
r:
	if uint32(ea) < uint32(aE) {
		goto bv
	}
	r = ea
bw:
	if 41 <= uint32(r) {
		goto aA
	}
	if r == 0 {
		goto e
	}
	aF = r << 2
bx:
	ey = *(*int32)(unsafe.Add(a, uint32(ak+aF)))
	ez = *(*int32)(unsafe.Add(a, uint32(b+832+aF)))
	if ey != ez {
		goto by
	}
	eA = aF + -4
	if eA == 0 {
		goto e
	}
	aF = eA
	goto bx
d:
	if A == 0 {
		goto bz
	}
	ef = 1
	if A == ef {
		er = ef
		es = 0
		goto bA
	}
	eg = 1
	al = b + 8
	eh = eg
	ei = 0
	aD = b + 1000
bB:
	ej = *(*int32)(unsafe.Add(a, uint32(al)))
	iB = *(*int32)(unsafe.Add(a, uint32(aD)))
	ek = -1
	bM = ej + (iB ^ ek)
	el = bM + eh&1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	em = 4
	en = al + em
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	iC = *(*int32)(unsafe.Add(a, uint32(aD+em)))
	bN = eo + (iC ^ ek)
	ep = bN + (base.B2i32(uint32(bM) < uint32(ej)) | base.B2i32(uint32(el) < uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep
	bO = base.B2i32(uint32(bN) < uint32(eo)) | base.B2i32(uint32(ep) < uint32(bN))
	eq = 8
	bP = ei + 2
	if A&62 != bP {
		al = al + eq
		eh = bO
		ei = bP
		aD = aD + eq
		goto bB
	}
	if A&eg == 0 {
		ex = bO
		goto bC
	}
	er = bO
	es = bP
bA:
	et = es << 2
	eu = b + 8 + et
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	iD = *(*int32)(unsafe.Add(a, uint32(d7+et)))
	bQ = ev + (iD ^ -1)
	ew = bQ + er
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew
	ex = base.B2i32(uint32(bQ) < uint32(ev)) | base.B2i32(uint32(ew) < uint32(bQ))
bC:
	if ex == 0 {
		goto aD
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = A
	aE = A
	bR = 8
	goto r
a7:
	if uint32(ec) < uint32(ed) {
		aE = eb
		bR = 0
		goto r
	}
	goto d
bv:
	r = aE
	goto bw
s:
	if uint32(d9) < uint32(aH) {
		goto bD
	}
	s = d9
bE:
	if 41 <= uint32(s) {
		goto aw
	}
	if s == 0 {
		goto f
	}
	aI = s << 2
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(ak+aI)))
	eV = *(*int32)(unsafe.Add(a, uint32(b+668+aI)))
	if eU != eV {
		goto bG
	}
	eW = aI + -4
	if eW == 0 {
		goto f
	}
	aI = eW
	goto bF
e:
	if r == 0 {
		goto bH
	}
	eB = 1
	if r == eB {
		eN = eB
		eO = 0
		goto bI
	}
	eC = 1
	am = b + 8
	eD = eC
	eE = 0
	aG = b + 836
bJ:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	iE = *(*int32)(unsafe.Add(a, uint32(aG)))
	eG = -1
	bS = eF + (iE ^ eG)
	eH = bS + eD&1
	*(*int32)(unsafe.Add(a, uint32(am))) = eH
	eI = 4
	eJ = am + eI
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	iF = *(*int32)(unsafe.Add(a, uint32(aG+eI)))
	bT = eK + (iF ^ eG)
	eL = bT + (base.B2i32(uint32(bS) < uint32(eF)) | base.B2i32(uint32(eH) < uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL
	bU = base.B2i32(uint32(bT) < uint32(eK)) | base.B2i32(uint32(eL) < uint32(bT))
	eM = 8
	bV = eE + 2
	if r&62 != bV {
		am = am + eM
		eD = bU
		eE = bV
		aG = aG + eM
		goto bJ
	}
	if r&eC == 0 {
		eT = bU
		goto bK
	}
	eN = bU
	eO = bV
bI:
	eP = eO << 2
	eQ = b + 8 + eP
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iG = *(*int32)(unsafe.Add(a, uint32(d5+eP)))
	bW = eR + (iG ^ -1)
	eS = bW + eN
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS
	eT = base.B2i32(uint32(bW) < uint32(eR)) | base.B2i32(uint32(eS) < uint32(bW))
bK:
	if eT == 0 {
		goto az
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	aH = r
	bX = bR | 4
	goto s
by:
	if uint32(ez) <= uint32(ey) {
		goto e
	}
	aH = aE
	bX = bR
	goto s
bD:
	s = aH
	goto bE
t:
	if uint32(E) < uint32(aK) {
		goto bL
	}
	t = E
bM:
	if 41 <= uint32(t) {
		goto as
	}
	if t == 0 {
		goto g
	}
	aL = t << 2
bN:
	fg = *(*int32)(unsafe.Add(a, uint32(ak+aL)))
	fh = *(*int32)(unsafe.Add(a, uint32(d8+aL)))
	if fg != fh {
		goto bO
	}
	fi = aL + -4
	if fi == 0 {
		goto g
	}
	aL = fi
	goto bN
f:
	if s == 0 {
		goto bP
	}
	eX = 1
	if s == eX {
		e9 = eX
		fa = 0
		goto bQ
	}
	eY = 1
	an = b + 8
	eZ = eY
	e0 = 0
	aJ = b + 672
bR:
	e1 = *(*int32)(unsafe.Add(a, uint32(an)))
	iH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e2 = -1
	bY = e1 + (iH ^ e2)
	e3 = bY + eZ&1
	*(*int32)(unsafe.Add(a, uint32(an))) = e3
	e4 = 4
	e5 = an + e4
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	iI = *(*int32)(unsafe.Add(a, uint32(aJ+e4)))
	bZ = e6 + (iI ^ e2)
	e7 = bZ + (base.B2i32(uint32(bY) < uint32(e1)) | base.B2i32(uint32(e3) < uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7
	b0 = base.B2i32(uint32(bZ) < uint32(e6)) | base.B2i32(uint32(e7) < uint32(bZ))
	e8 = 8
	b1 = e0 + 2
	if s&62 != b1 {
		an = an + e8
		eZ = b0
		e0 = b1
		aJ = aJ + e8
		goto bR
	}
	if s&eY == 0 {
		ff = b0
		goto bS
	}
	e9 = b0
	fa = b1
bQ:
	fb = fa << 2
	fc = b + 8 + fb
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	iJ = *(*int32)(unsafe.Add(a, uint32(d3+fb)))
	b2 = fd + (iJ ^ -1)
	fe = b2 + e9
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe
	ff = base.B2i32(uint32(b2) < uint32(fd)) | base.B2i32(uint32(fe) < uint32(b2))
bS:
	if ff == 0 {
		goto av
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	b3 = bX + 2
	aK = s
	goto t
bG:
	if uint32(eV) <= uint32(eU) {
		goto f
	}
	b3 = bX
	aK = aH
	goto t
bL:
	t = aK
	goto bM
u:
	if F == l3 {
		goto ag
	}
	iN = fC + 48
	*(*uint8)(unsafe.Add(a, uint32(l2+F))) = uint8(iN)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(Y) < uint32(H) {
		goto bT
	}
	B = Y
bU:
	if 41 <= uint32(B) {
		goto ao
	}
	b9 = 0
	if B == b9 {
		cc = b9
		goto h
	}
	aN = B << 2
bV:
	ca = *(*int32)(unsafe.Add(a, uint32(ak+aN)))
	cb = *(*int32)(unsafe.Add(a, uint32(b+172+aN)))
	if ca != cb {
		goto bW
	}
	fD = aN + -4
	if fD == 0 {
		cc = b9
		goto h
	}
	aN = fD
	goto bV
g:
	if t == 0 {
		goto bX
	}
	fj = 1
	if t == fj {
		fv = fj
		fw = 0
		goto bY
	}
	fk = 1
	ao = b + 8
	fl = fk
	fm = 0
	aM = b + 508
bZ:
	fn = *(*int32)(unsafe.Add(a, uint32(ao)))
	iK = *(*int32)(unsafe.Add(a, uint32(aM)))
	fo = -1
	b4 = fn + (iK ^ fo)
	fp = b4 + fl&1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	fq = 4
	fr = ao + fq
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	iL = *(*int32)(unsafe.Add(a, uint32(aM+fq)))
	b5 = fs + (iL ^ fo)
	ft = b5 + (base.B2i32(uint32(b4) < uint32(fn)) | base.B2i32(uint32(fp) < uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft
	b6 = base.B2i32(uint32(b5) < uint32(fs)) | base.B2i32(uint32(ft) < uint32(b5))
	fu = 8
	b7 = fm + 2
	if t&62 != b7 {
		ao = ao + fu
		fl = b6
		fm = b7
		aM = aM + fu
		goto bZ
	}
	if t&fk == 0 {
		fB = b6
		goto b0
	}
	fv = b6
	fw = b7
bY:
	fx = fw << 2
	fy = b + 8 + fx
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	iM = *(*int32)(unsafe.Add(a, uint32(b+508+fx)))
	b8 = fz + (iM ^ -1)
	fA = b8 + fv
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA
	fB = base.B2i32(uint32(b8) < uint32(fz)) | base.B2i32(uint32(fA) < uint32(b8))
b0:
	if fB == 0 {
		goto ar
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	H = t
	fC = b3 + 1
	goto u
bO:
	if uint32(fh) <= uint32(fg) {
		goto g
	}
	H = aK
	fC = b3
	goto u
bT:
	B = H
	goto bU
h:
	base.MemoryCopy(m, b+1164, b+8, int32(164))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+1324))
	if uint32(G) < uint32(fE) {
		goto b1
	}
	u = G
b2:
	if 40 < uint32(u) {
		goto al
	}
	if u != 0 {
		goto b3
	}
	aq = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = aq
	if uint32(aq) < uint32(E) {
		goto b4
	}
	C = aq
b5:
	if 41 <= uint32(C) {
		goto ah
	}
	ci = 0
	if C == ci {
		aQ = ci
		goto i
	}
	aP = C << 2
b6:
	cj = *(*int32)(unsafe.Add(a, uint32(d8+aP)))
	ck = *(*int32)(unsafe.Add(a, uint32(b+1160+aP)))
	if cj != ck {
		goto b7
	}
	fY = aP + -4
	if fY == 0 {
		aQ = ci
		goto i
	}
	aP = fY
	goto b6
bW:
	cc = base.B2i32(uint32(cb) < uint32(ca)) - base.B2i32(uint32(ca) < uint32(cb))
	goto h
b1:
	u = fE
	goto b2
b3:
	fF = 0
	if u == 1 {
		fQ = fF
		fR = fF
		goto b8
	}
	fG = 0
	ap = b + 1164
	fH = fG
	fI = fG
	aO = b + 344
b9:
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	cd = fJ + iO
	fK = cd + fH&1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fK
	fL = 4
	fM = ap + fL
	fN = *(*int32)(unsafe.Add(a, uint32(aO+fL)))
	iP = *(*int32)(unsafe.Add(a, uint32(fM)))
	ce = fN + iP
	fO = ce + (base.B2i32(uint32(cd) < uint32(fJ)) | base.B2i32(uint32(fK) < uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO
	cf = base.B2i32(uint32(ce) < uint32(fN)) | base.B2i32(uint32(fO) < uint32(ce))
	fP = 8
	cg = fI + 2
	if u&62 != cg {
		ap = ap + fP
		fH = cf
		fI = cg
		aO = aO + fP
		goto b9
	}
	if u&1 == 0 {
		fW = cf
		goto ca
	}
	fQ = cf
	fR = cg
b8:
	fS = fR << 2
	fT = b + 1164 + fS
	fU = *(*int32)(unsafe.Add(a, uint32(b+344+fS)))
	iQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	ch = fU + iQ
	fV = ch + fQ
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV
	fW = base.B2i32(uint32(ch) < uint32(fU)) | base.B2i32(uint32(fV) < uint32(ch))
ca:
	if fW == 0 {
		aq = u
		goto v
	}
	if u == 40 {
		goto ak
	}
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(b+1164+u<<2))) = fX
	aq = u + fX
	goto v
b4:
	C = E
	goto b5
i:
	I = F + 1
	if cc < au {
		goto bn
	}
	if aQ < au {
		goto b
	}
	cl = 0
	if H == cl {
		ad = cl
		goto w
	}
	fZ = 2
	f0 = H << (uint(fZ) % 32)
	f1 = f0 + -4
	f2 = int32(uint32(f1)>>(uint(fZ)%32)) + 1
	f3 = f2 & 3
	if 12 <= uint32(f1) {
		goto cb
	}
	ga = b + 8
	hD = 0
cc:
	aR = ga
	hE = hD
	gb = f3 << 2
cd:
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(aR))))
	hF = jB*10 + hE
	*(*uint32)(unsafe.Add(a, uint32(aR))) = uint32(hF)
	hG = int64(uint64(hF) >> 32)
	gc = gb + -4
	if gc != 0 {
		aR = aR + 4
		hE = hG
		gb = gc
		goto cd
	}
	cP = hG
ce:
	if base.B2i32(cP == 0) == 0 {
		goto cf
	}
	ad = H
w:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	if Y == 0 {
		cm = cl
		goto x
	}
	gd = 2
	ge = Y << (uint(gd) % 32)
	gf = ge + -4
	gg = int32(uint32(gf)>>(uint(gd)%32)) + 1
	gh = gg & 3
	if 12 <= uint32(gf) {
		goto cg
	}
	gp = b + 176
	hM = 0
ch:
	aS = gp
	hN = hM
	gq = gh << 2
ci:
	jG = int64(*(*uint32)(unsafe.Add(a, uint32(aS))))
	hO = jG*10 + hN
	*(*uint32)(unsafe.Add(a, uint32(aS))) = uint32(hO)
	hP = int64(uint64(hO) >> 32)
	gr = gq + -4
	if gr != 0 {
		aS = aS + 4
		hN = hP
		gq = gr
		goto ci
	}
	cR = hP
cj:
	if base.B2i32(cR == 0) == 0 {
		goto ck
	}
	cm = Y
x:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cm
	if G != 0 {
		goto cl
	}
	aU = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = aU
	if uint32(aA) < uint32(ad) {
		goto cm
	}
	aV = aA
cn:
	if uint32(aV) < 41 {
		eb = ad
		F = I
		G = aU
		A = aV
		goto a5
	}
	goto bu
b7:
	aQ = base.B2i32(uint32(ck) < uint32(cj)) - base.B2i32(uint32(cj) < uint32(ck))
	goto i
cb:
	Z = b + 8
	hy = 0
	f4 = f2 & 2147483644
co:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	ba = 10
	hz = jx*ba + hy
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(hz)
	f5 = Z + 4
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(f5))))
	bb = 32
	hA = jy*ba + int64(uint64(hz)>>(uint(bb)%64))
	*(*uint32)(unsafe.Add(a, uint32(f5))) = uint32(hA)
	f6 = Z + 8
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(f6))))
	hB = jz*ba + int64(uint64(hA)>>(uint(bb)%64))
	*(*uint32)(unsafe.Add(a, uint32(f6))) = uint32(hB)
	f7 = Z + 12
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(f7))))
	hC = jA*ba + int64(uint64(hB)>>(uint(bb)%64))
	*(*uint32)(unsafe.Add(a, uint32(f7))) = uint32(hC)
	cO = int64(uint64(hC) >> (uint(bb) % 64))
	f8 = Z + 16
	f9 = f4 + -4
	if f9 != 0 {
		Z = f8
		hy = cO
		f4 = f9
		goto co
	}
	if f3 == 0 {
		cP = cO
		goto ce
	}
	ga = f8
	hD = cO
	goto cc
cf:
	if H == 40 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b+8+f0))) = base.I32_wrap_i64(cP)
	ad = H + 1
	goto w
cg:
	aa = b + 176
	hH = 0
	gi = gg & 2147483644
cp:
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	bc = 10
	hI = jC*bc + hH
	*(*uint32)(unsafe.Add(a, uint32(aa))) = uint32(hI)
	gj = aa + 4
	jD = int64(*(*uint32)(unsafe.Add(a, uint32(gj))))
	bd = 32
	hJ = jD*bc + int64(uint64(hI)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(gj))) = uint32(hJ)
	gk = aa + 8
	jE = int64(*(*uint32)(unsafe.Add(a, uint32(gk))))
	hK = jE*bc + int64(uint64(hJ)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(gk))) = uint32(hK)
	gl = aa + 12
	jF = int64(*(*uint32)(unsafe.Add(a, uint32(gl))))
	hL = jF*bc + int64(uint64(hK)>>(uint(bd)%64))
	*(*uint32)(unsafe.Add(a, uint32(gl))) = uint32(hL)
	cQ = int64(uint64(hL) >> (uint(bd) % 64))
	gm = aa + 16
	gn = gi + -4
	if gn != 0 {
		aa = gm
		hH = cQ
		gi = gn
		goto cp
	}
	if gh == 0 {
		cR = cQ
		goto cj
	}
	gp = gm
	hM = cQ
	goto ch
ck:
	if Y == 40 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b+176+ge))) = base.I32_wrap_i64(cR)
	cm = Y + 1
	goto x
cl:
	gs = 2
	gt = G << (uint(gs) % 32)
	gu = gt + -4
	gv = int32(uint32(gu)>>(uint(gs)%32)) + 1
	gw = gv & 3
	if 12 <= uint32(gu) {
		goto cq
	}
	gD = b + 344
	hV = 0
cr:
	aT = gD
	hW = hV
	gE = gw << 2
cs:
	jL = int64(*(*uint32)(unsafe.Add(a, uint32(aT))))
	hX = jL*10 + hW
	*(*uint32)(unsafe.Add(a, uint32(aT))) = uint32(hX)
	hY = int64(uint64(hX) >> 32)
	gF = gE + -4
	if gF != 0 {
		aT = aT + 4
		hW = hY
		gE = gF
		goto cs
	}
	cT = hY
ct:
	if cT == 0 {
		aU = G
		goto y
	}
	if G == 40 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b+344+gt))) = base.I32_wrap_i64(cT)
	aU = G + 1
	goto y
cq:
	ab = b + 344
	hQ = 0
	gx = gv & 2147483644
cu:
	jH = int64(*(*uint32)(unsafe.Add(a, uint32(ab))))
	be = 10
	hR = jH*be + hQ
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(hR)
	gy = ab + 4
	jI = int64(*(*uint32)(unsafe.Add(a, uint32(gy))))
	bf = 32
	hS = jI*be + int64(uint64(hR)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(gy))) = uint32(hS)
	gz = ab + 8
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(gz))))
	hT = jJ*be + int64(uint64(hS)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(gz))) = uint32(hT)
	gA = ab + 12
	jK = int64(*(*uint32)(unsafe.Add(a, uint32(gA))))
	hU = jK*be + int64(uint64(hT)>>(uint(bf)%64))
	*(*uint32)(unsafe.Add(a, uint32(gA))) = uint32(hU)
	cS = int64(uint64(hU) >> (uint(bf) % 64))
	gB = ab + 16
	gC = gx + -4
	if gC != 0 {
		ab = gB
		hQ = cS
		gx = gC
		goto cu
	}
	if gw == 0 {
		cT = cS
		goto ct
	}
	gD = gB
	hV = cS
	goto cr
cm:
	aV = ad
	goto cn
bt:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cn
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bg | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bg | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cn
	hZ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hZ | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	D = gH
	goto bp
br:
	if uint32(gI) < uint32(gJ) {
		ar = X
		x = I
		goto a
	}
	goto b
bm:
	iW = 49
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(iW)
	if F == 0 {
		goto cv
	}
	base.MemoryFill(m, l2+1, int32(48), F)
cv:
	if uint32(l3) <= uint32(I) {
		goto Z
	}
	iX = 48
	*(*uint8)(unsafe.Add(a, uint32(l2+I))) = uint8(iX)
	ar = X + 1
	x = F + 2
	goto a
bl:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	iV = iU + 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(iV)
	if aX == 0 {
		ar = X
		x = I
		goto a
	}
	base.MemoryFill(m, aY+1, int32(48), aX)
	ar = X
	x = I
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	h1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h1 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h1 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	h0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h0 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h0 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cq
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bi | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bi | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cq
	h2 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h2 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = h2 | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cs
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bj | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bj | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cs
	h4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = h4 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = h4 | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cu
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bk | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bk | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cu
	h8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = h8 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = h8 | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bl | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bl | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cw
	h9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = h9 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = h9 | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cy
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bm | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bm | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cy
	ia = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ia | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ia | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cA
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bn | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bn | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cA
	ib = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ib | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ib | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bo | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bo | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cC
	ic = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ic | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ic | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bp | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bp | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cE
	ie = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ie | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ie | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cG
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bq | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bq | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cG
	ik = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ik | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ik | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, d, g, c int32
	var h int64
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	d = b + 20
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = h
	Fn1607(m, c+4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn93(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, h, r, c, s, i, j, t, d, k, l, u, e, n, v int32
	var f, w int32
	var g, o, p int64
	q = m.G0
	b = q - 32
	m.G0 = b
	if uint32(l2) < uint32(l0) {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		i = 1
		o = base.I64_extend_i32_u(i) << 32
		j = 12
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+j)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
		t = m.G0
		d = t - 32
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 16
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1049171
		*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + j
		Fn1631(m, d+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if uint32(l2) < uint32(l1) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			k = 1
			p = base.I64_extend_i32_u(k) << 32
			l = 12
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+l)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
			u = m.G0
			e = u - 32
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 16
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1049228
			*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(k)
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + l
			Fn1631(m, e+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = base.I64_extend_i32_u(int32(1)) << 32
			if uint32(l0) <= uint32(l1) {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
				n = 12
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+n)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
				v = m.G0
				f = v - 32
				m.G0 = f
				*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 16
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1049228
				w = 1
				*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(w)
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = l3
				*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + n
				Fn1631(m, f+20)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
				h = 12
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+h)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
				r = m.G0
				c = r - 32
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1048753
				s = 1
				*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(s)
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + h
				Fn1631(m, c+20)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func Fn130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, d, c, f, b, g int32
	e = m.G0
	d = 16
	c = e - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(d)<<32 | base.I64_extend_i32_u(c)
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1050220
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn1631(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var rS, b, rT, iz, rU, rV, iA, ao, rW, rX, rY, ad, rZ, r0, e7, r1 int32
	var iB, e8, r2, iC, r3, r4, iD, ap, r5, r6, r7, ae, r8, r9, e9, sa int32
	var iE, c9, iF, iG, sb, sc, iH, aq, sd, se, sf, af, sg, sh, fa, si int32
	var iI, da, aQ, iJ, iK, sj, fb, iL, sk, aR, iM, iN, fc, sl, iO, sm int32
	var db, iP, iQ, iR, ar, sn, iS, so, bN, iT, sp, sq, iU, fd, sr, iV int32
	var iW, ss, iX, iY, iZ, st, as, i0, su, i1, sv, bO, i2, sw, sx, i3 int32
	var fe, sy, i4, i5, i6, sz, i7, sA, aS, ff, sB, sC, i8, fg, i9, fh int32
	var ja, fi, T, fj, jb, C, sD, sE, jc, sF, jd, je, jf, jg, jh, fk int32
	var y, ji, sG, sH, jj, jk, fl, fm, sI, sJ, jl, sK, sL, sM, jm, fn int32
	var jn, aT, sN, jo, fo, fp, fq, jp, jq, dc, U, sO, jr, fr, fs, ft int32
	var js, jt, dd, ju, jv, jw, bP, bQ, sP, jx, jy, jz, bR, bS, sQ, fu int32
	var fv, fw, aU, fx, jA, jB, jC, de, jD, jE, jF, jG, fy, jH, jI, jJ int32
	var jK, jL, p, e, c, L, N, j, D, k, E, l, F, n, v, q int32
	var r, w, s, f, t, V, G, O, W, H, I, J, P, sR, aV, sS int32
	var jM, bT, sT, df, sU, jN, jO, fz, sV, bU, jP, sW, sX, jQ, jR, fA int32
	var fB, fC, jS, jT, fD, jU, jV, fE, jW, jX, jY, jZ, sY, j0, fF, sZ int32
	var j1, j2, s0, j3, s1, s2, dg, s3, j4, bV, fG, s4, aW, Y, s5, j5 int32
	var j6, j7, s6, s7, s8, fH, s9, ta, aX, tb, fI, tc, td, j8, te, dh int32
	var fJ, di, dj, dk, j9, tf, tg, ka, th, ti, fK, tj, kb, tk, dl, tl int32
	var ag, tm, kc, tn, ah, bW, to, tp, dm, tq, fL, tr, ts, fM, tt, i int32
	var kd, o, ke, dn, tu, at, fN, kf, tv, kg, fO, kh, tw, tx, ty, tz int32
	var tA, g, Q, Z, ki, u, x, fP, fQ, kj, do, fR, fS, dp, tB, fT int32
	var fU, kk, kl, dq, fV, km, tC, kn, ko, kp, bX, kq, aY, fW, tD, fX int32
	var kr, tE, dr, tF, ai, tG, tH, aj, tI, tJ, ak, tK, ds, ks, fY, dt int32
	var tL, au, fZ, kt, tM, ku, f0, kv, tN, tO, tP, tQ, kw, kx, z, ky int32
	var kz, kA, kB, kC, kD, aZ, kE, kF, tR, tS, kG, tT, tU, f1, f2, kH int32
	var kI, kJ, f3, kK, tV, kL, kM, kN, kO, kP, f4, du, kQ, av, dv, kR int32
	var kS, f5, kT, f6, kU, f7, kV, f8, dw, dx, dy, f9, kW, kX, kY, dz int32
	var ga, kZ, k0, k1, dA, k2, dB, k3, gb, gc, k4, k5, k6, k7, aw, k8 int32
	var bY, dC, k9, dD, la, dE, lb, dF, tW, bZ, tX, b0, tY, b1, tZ, gd int32
	var lc, ld, le, dG, ge, lf, lg, lh, li, dH, b2, lj, dI, t0, lk, gf int32
	var ll, lm, t1, t2, gg, gh, t3, t4, gi, t5, gj, gk, ln, gl, lo, t6 int32
	var t7, lp, b3, lq, lr, t8, gm, gn, ls, lt, lu, lv, t9, ua, b4, lw int32
	var lx, ub, dJ, ax, ay, ly, uc, gp, gq, lz, lA, dK, gr, lB, ud, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, ue, uf, gs, gt, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, me, mf, mg, mh, mi, mj, mk int32
	var dL, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, dM, b5, bz, d, mK, mL int32
	var dN, dO, b6, mM, b7, mN, b8, mO, b9, dP, bA, ca, cb, dQ, aa, cc int32
	var dR, mP, cd, mQ, gu, mR, dS, dT, dU, gv, mS, mT, al, ug, dV, uh int32
	var az, gw, mU, ui, mV, gx, uj, uk, ul, um, un, gy, aA, mW, gz, mX int32
	var mY, mZ, bB, m0, m1, gA, uo, m2, up, dW, m3, m4, m5, aB, uq, m6 int32
	var ur, ce, m7, us, ut, m8, gB, uu, m9, na, uv, nb, nc, uw, ux, cf int32
	var nd, ne, uy, uz, nf, dX, gC, gD, ng, nh, dY, ni, nj, uA, aC, gE int32
	var nk, gF, nl, uB, nm, gG, gH, uC, uD, uE, uF, uG, uH, nn, gI, no int32
	var np, uI, uJ, uK, uL, dZ, d0, cg, ch, nq, gJ, gK, gL, A, aD, nr int32
	var ns, nt, nu, nv, bC, nw, uM, uN, nx, uO, uP, gM, gN, ny, nz, gO int32
	var nA, nB, uQ, nC, nD, nE, nF, nG, ci, nH, gP, d1, nI, nJ, d2, aE int32
	var nK, gQ, nL, gR, nM, gS, nN, gT, d3, d4, d5, gU, nO, nP, nQ, d6 int32
	var gV, nR, nS, nT, nU, d7, d8, nV, gW, gX, nW, nX, nY, aF, cj, nZ int32
	var n0, d9, n1, ea, n2, eb, n3, ec, uR, ck, uS, cl, uT, cm, uU, gY int32
	var n4, n5, n6, ed, gZ, n7, n8, n9, ee, cn, oa, ob, ef, uV, oc, g0 int32
	var od, oe, uW, uX, eg, eh, uY, uZ, of, u0, og, oh, oi, oj, u1, am int32
	var u2, ei, g1, g2, ab, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, ok, ol, om, aG, on, K, oo, op, oq, or, bD, os, u3, u4, ot int32
	var u5, u6, hf, hg, ou, ov, hh, ow, ox, u7, oy, oz, oA, oB, oC, co int32
	var oD, hi, ej, oE, oF, ek, aH, oG, hj, oH, hk, oI, hl, oJ, hm, el int32
	var em, en, hn, oK, oL, oM, eo, ho, oN, oO, oP, oQ, ep, eq, oR, hp int32
	var hq, oS, oT, oU, aI, cp, oV, oW, er, oX, es, oY, et, oZ, eu, u8 int32
	var cq, u9, cr, va, cs, vb, hr, o0, o1, o2, ev, hs, o3, o4, o5, ew int32
	var ct, o6, o7, ex, vc, o8, ht, o9, pa, vd, ve, ey, ez, pb, pc, vf int32
	var vg, pd, pe, eA, eB, R, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var hu, aJ, eM, eN, hv, hw, hx, vh, vi, eO, pf, pg, vj, ph, pi, eP int32
	var pj, pk, vk, pl, pm, vl, pn, vm, po, vn, pp, pq, pr, ps, pt, pu int32
	var eQ, vo, vp, vq, vr, vs, vt, pv, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, vu, vv, eR, eS, pw, px, py, hy, hz, pz, pA, hA, eT, pB int32
	var hB, vw, pC, pD, pE, aK, pF, vx, pG, vy, cE, pH, vz, vA, pI, hC int32
	var vB, pJ, pK, vC, pL, vD, pM, vE, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, eU, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, eV, pN, pO, vF, pP, pQ, cF, cG, X, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, eW int32
	var pR, pS, vG, pT, pU, vH, pV, vI, pW, vJ, pX, pY, pZ, p0, p1, h2 int32
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, eX int32
	var qh, h3, eY, h, eZ, e0, h4, qi, h5, h6, c1, qj, qk, ql, h7, qm int32
	var qn, h8, qo, vK, qp, qq, bE, qr, qs, h9, vL, qt, vM, e1, qu, qv int32
	var qw, aL, vN, qx, vO, c2, qy, vP, vQ, qz, ia, vR, qA, qB, vS, qC int32
	var qD, ib, vT, vU, vV, e2, qE, qF, qG, aM, vW, qH, vX, c3, qI, vY int32
	var vZ, qJ, ic, v0, qK, qL, v1, id, bF, ac, qM, qN, an, qO, qP, qQ int32
	var qR, qS, qT, ie, qU, qV, qW, qX, v2, v3, ig, ih, ii, c4, qY, qZ int32
	var bG, q0, q1, ij, v4, q2, v5, e3, q3, q4, q5, aN, v6, q6, v7, c5 int32
	var q7, v8, v9, q8, ik, wa, q9, ra, wb, rb, rc, wc, wd, il, im, rd int32
	var re, in, e4, rf, io, we, rg, rh, ri, aO, rj, wf, rk, wg, c6, rl int32
	var wh, wi, rm, ip, wj, rn, ro, wk, rp, wl, rq, B, wm, wn, wo, wp int32
	var wq, iq, ir, aP, bH, bI, bJ int32
	var rr, wr, rs, rt, ws, ru, rv, wt, rw, bK, bL, wu, wv, ww, rx, ry int64
	var rz, wx, wy, rA, rB, wz, S, wA, is, wB, rC, rD, e5, wC, wD, rE int64
	var wE, rF, bM, rG, rH, wF, wG, rI, rJ, rK, rL, rM, e6, it, iu, c7 int64
	var iv, c8, rN, rO, wH, wI int64
	var rP, iw, rQ, ix, rR, iy float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sF, sK, tW, tX, tY, tZ, t0, uR, uS, uT, uU, uV, u8, u9, va, vb
	_, _ = vc, wn
	rS = m.G0
	b = rS - 448
	m.G0 = b
	rT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	rU = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	rV = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	m.T0[rV].(func(*base.Module, int32, int32, int32))(m, b+112, rT+(rU+-1)&-8+8, l2)
	a = m.M
	iA = 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if rW&iA != 0 {
		aP = l0
		bH = b
		bI = iA
		bJ = ao
		goto a
	}
	switch ao & 7 {
	default:
	case 1:
		goto ax
	case 2, 3, 4:
		goto q
	}
	rX = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch rX {
	default:
	case 1:
		goto ay
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto q
	}
	wr = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	rs = wr
az:
	e7 = ao + -8
	r1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	iB = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e7
	if iB != 0 {
		goto aA
	}
	Fn244(m, b+184)
	a = m.M
aA:
	e8 = base.I32_wrap_i64(rs)
aB:
	r2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r3 = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	m.T0[r4].(func(*base.Module, int32, int32, int32))(m, b+104, r2+(r3+-1)&-8+8, l2)
	a = m.M
	iD = 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r5&iD != 0 {
		aP = l0
		bH = b
		bI = iD
		bJ = ap
		goto a
	}
	switch ap & 7 {
	default:
	case 1:
		goto aC
	case 2, 3, 4:
		goto r
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	switch r6 {
	default:
	case 1:
		goto aD
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto r
	}
	ws = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	ru = ws
aE:
	e9 = ap + -8
	sa = *(*int32)(unsafe.Add(a, uint32(e9)))
	iE = sa + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e9
	if iE != 0 {
		goto aF
	}
	Fn244(m, b+184)
	a = m.M
aF:
	c9 = base.I32_wrap_i64(ru)
aG:
	iF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iF != 0 {
		goto aH
	}
	da = 1
s:
	aQ = Fn1865(m, 12)
	a = m.M
	if aQ == 0 {
		goto aI
	}
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+8)) = uint8(iJ)
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 6738671342737314685
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 17179869184
	iK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	sj = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	if sj != 0 {
		goto aJ
	}
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(iK)+96)) = uint8(fb)
	iL = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = fb
	if iL == fb {
		goto aK
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aR = sk
	iM = iL
aL:
	iN = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if iN&7 != 0 {
		goto t
	}
	fc = iN + -8
	sl = *(*int32)(unsafe.Add(a, uint32(fc)))
	iO = sl + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fc
	if iO != 0 {
		goto t
	}
	Fn244(m, b+184)
	a = m.M
t:
	sm = m.G0
	db = sm - 16
	m.G0 = db
	iP = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if iQ == 0 {
		goto aM
	}
	iR = iQ
	ar = iP
aN:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	iS = 3
	if sn&iS != iS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 16843009
	so = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = 72340172838076673
	bN = so ^ 3
	iT = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = iT + -1
	if iT != 0 {
		goto u
	}
	sp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if sp == 0 {
		goto aO
	}
	sq = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	Fn1867(m, sq)
	a = m.M
aO:
	Fn1867(m, bN)
	a = m.M
u:
	iU = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if iU&7 != 0 {
		goto v
	}
	fd = iU + -8
	sr = *(*int32)(unsafe.Add(a, uint32(fd)))
	iV = sr + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = iV
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = fd
	if iV != 0 {
		goto v
	}
	Fn244(m, db+12)
	a = m.M
v:
	iW = iR + -1
	if iW != 0 {
		iR = iW
		ar = ar + 16
		goto aN
	}
aM:
	ss = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ss == 0 {
		goto aP
	}
	Fn1867(m, iP)
	a = m.M
aP:
	m.G0 = db + 16
	iX = iM + -1
	if iX != 0 {
		aR = aR + 16
		iM = iX
		goto aL
	}
aK:
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = iZ
	if iY == iZ {
		goto aQ
	}
	st = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	as = st
	i0 = iY
aR:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	i1 = 3
	if su&i1 != i1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 16843009
	sv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(as))) = 72340172838076673
	bO = sv ^ 3
	i2 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = i2 + -1
	if i2 != 0 {
		goto w
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if sw != 0 {
		sx = *(*int32)(unsafe.Add(a, uint32(bO+4)))
		Fn1868(m, sx)
		a = m.M
	}
	Fn1868(m, bO)
	a = m.M
w:
	i3 = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if i3&7 != 0 {
		goto x
	}
	fe = i3 + -8
	sy = *(*int32)(unsafe.Add(a, uint32(fe)))
	i4 = sy + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fe
	if i4 != 0 {
		goto x
	}
	Fn244(m, b+184)
	a = m.M
x:
	i5 = i0 + -1
	if i5 != 0 {
		as = as + 16
		i0 = i5
		goto aR
	}
aQ:
	Fn693(m, b+328, l1+104)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = sz + 1
	*(*int32)(unsafe.Add(a, uint32(i6))) = i7
	if i7 == 0 {
		goto aS
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aS = Fn1865(m, 28)
	a = m.M
	if aS == 0 {
		goto aT
	}
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(aS))) = 4294967297
	bK = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(aS)+12)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(aS)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = sA
	wu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ww
	sB = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+44)))
	i8 = b + 184
	fg = l1 + 24
	Fn694(m, b+88, i8, fg)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = i9
	fh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fh
	Fn694(m, b+80, i8, l1+64)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ja
	fi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fi
	T = b + 328
	fj = *(*int32)(unsafe.Add(a, uint32(fg)+116))
	if fj != 0 {
		goto aU
	}
	fl = 1
	fm = ff
y:
	sI = 13
	*(*uint8)(unsafe.Add(a, uint32(T)+4)) = uint8(sI)
	sJ = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(fl)
	rz = 0
	*(*int64)(unsafe.Add(a, uint32(T)+32)) = rz
	jl = 2
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = jl
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = jl
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = rz
	sK = 0
	sL = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(T)+5)) = uint16(sL)
	sM = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(T)+7)) = uint8(sM)
	Fn694(m, b+72, b+184, b+328)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = jm
	fn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fn
	jn = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aT == 0 {
		dc = jn
		goto aV
	}
	sN = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	jo = aT << 3
	fo = Fn1865(m, jo)
	a = m.M
	if fo == 0 {
		goto aW
	}
	fp = sN
	fq = fo
	jp = aT
aX:
	Fn694(m, b+64, b+184, fp)
	a = m.M
	wx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(fq))) = wx
	jq = jp + -1
	if jq != 0 {
		fp = fp + 40
		fq = fq + 8
		jp = jq
		goto aX
	}
	dc = fo
aV:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if U == 0 {
		fu = jn
		fv = 4
		fw = 1
		goto aY
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	jr = U << 3
	fr = Fn1865(m, jr)
	a = m.M
	if fr == 0 {
		goto aZ
	}
	fs = sO
	ft = fr
	js = U
a0:
	Fn694(m, b+56, b+184, fs)
	a = m.M
	wy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ft))) = wy
	jt = js + -1
	if jt != 0 {
		fs = fs + 40
		ft = ft + 8
		js = jt
		goto a0
	}
	dd = U << 2
	ju = 1
	if dd != 0 {
		goto a1
	}
	bP = 0
z:
	bQ = Fn1865(m, bP)
	a = m.M
	if bQ == 0 {
		goto h
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+-4))))
	if sP&3 == 0 {
		goto h
	}
	if bP == 0 {
		goto h
	}
	base.MemoryFill(m, bQ, int32(0), bP)
h:
	if bQ == 0 {
		goto a2
	}
	jx = 1
	if U != 0 {
		goto a3
	}
	bR = 0
A:
	bS = Fn1865(m, bR)
	a = m.M
	if bS == 0 {
		goto i
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(bS+-4))))
	if sQ&3 == 0 {
		goto i
	}
	if bR == 0 {
		goto i
	}
	base.MemoryFill(m, bS, int32(0), bR)
i:
	if bS == 0 {
		goto a4
	}
	fu = fr
	fv = bQ
	fw = bS
aY:
	aU = c9 + 1
	fx = aU * 24
	if uint32(aU) <= 89478485 {
		goto a5
	}
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn1632(m, 56, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI
	m.G0 = bH + 448
	return
ax:
	e8 = ao >> 3
	goto aB
ay:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if r0 != 0 {
		goto a8
	}
	rr = int64(-9223372036854775807 - 1)
a9:
	rs = rr
	goto az
q:
	rY = m.G0
	ad = rY - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 1095456
	rZ = 1
	*(*uint16)(unsafe.Add(a, uint32(ad)+28)) = uint16(rZ)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ad + 12
	Fn1631(m, ad+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	rr = 9223372036854775807
	goto a9
aC:
	c9 = ap >> 3
	goto aG
aD:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if r9 != 0 {
		goto ba
	}
	rt = int64(-9223372036854775807 - 1)
bb:
	ru = rt
	goto aE
r:
	r7 = m.G0
	ae = r7 - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 1095456
	r8 = 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+28)) = uint16(r8)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ae + 12
	Fn1631(m, ae+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	rt = 9223372036854775807
	goto bb
aH:
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	sc = *(*int32)(unsafe.Add(a, uint32(iG)+20))
	m.T0[sc].(func(*base.Module, int32, int32, int32))(m, b+96, iF+(sb+-1)&-8+8, l2)
	a = m.M
	iH = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if sd&iH != 0 {
		aP = l0
		bH = b
		bI = iH
		bJ = aq
		goto a
	}
	switch aq & 7 {
	default:
	case 1:
		goto bc
	case 2, 3, 4:
		goto B
	}
	se = *(*int32)(unsafe.Add(a, uint32(aq)))
	switch se {
	default:
	case 1:
		goto bd
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto B
	}
	wt = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	rw = wt
be:
	fa = aq + -8
	si = *(*int32)(unsafe.Add(a, uint32(fa)))
	iI = si + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	if iI != 0 {
		goto bf
	}
	Fn244(m, b+184)
	a = m.M
bf:
	da = base.I32_wrap_i64(rw)
	goto s
bd:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if sh != 0 {
		goto bg
	}
	rv = int64(-9223372036854775807 - 1)
bh:
	rw = rv
	goto be
B:
	sf = m.G0
	af = sf - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 1095456
	sg = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+28)) = uint16(sg)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 1095472
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = af + 12
	Fn1631(m, af+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	da = aq >> 3
	goto s
bg:
	rv = 9223372036854775807
	goto bh
C:
	qU = 4
	qV = 0
	if ie != 0 {
		goto bi
	}
	ig = 0
	ih = qV
	ii = qU
	c4 = an
D:
	qY = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	qZ = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if qZ == 0 {
		goto bj
	}
	bG = qY
	q0 = qZ
bk:
	q1 = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	if q1&7 != 0 {
		goto E
	}
	ij = q1 + -8
	v4 = *(*int32)(unsafe.Add(a, uint32(ij)))
	q2 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = q2
	*(*int32)(unsafe.Add(a, uint32(ac)+184)) = ij
	if q2 != 0 {
		goto E
	}
	Fn244(m, ac+184)
	a = m.M
E:
	v5 = m.G0
	e3 = v5 - 16
	m.G0 = e3
	q3 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if q4 == 0 {
		goto bl
	}
	q5 = q4
	aN = q3
bm:
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	q6 = 3
	if v6&q6 != q6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 16843009
	v7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = 72340172838076673
	c5 = v7 ^ 3
	q7 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = q7 + -1
	if q7 != 0 {
		goto F
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if v8 == 0 {
		goto bn
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	Fn1867(m, v9)
	a = m.M
bn:
	Fn1867(m, c5)
	a = m.M
F:
	q8 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if q8&7 != 0 {
		goto G
	}
	ik = q8 + -8
	wa = *(*int32)(unsafe.Add(a, uint32(ik)))
	q9 = wa + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = q9
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = ik
	if q9 != 0 {
		goto G
	}
	Fn244(m, e3+12)
	a = m.M
G:
	ra = q5 + -1
	if ra != 0 {
		q5 = ra
		aN = aN + 16
		goto bm
	}
bl:
	wb = *(*int32)(unsafe.Add(a, uint32(bG)))
	if wb == 0 {
		goto bo
	}
	Fn1867(m, q3)
	a = m.M
bo:
	m.G0 = e3 + 16
	rb = q0 + -1
	if rb != 0 {
		bG = bG + 16
		q0 = rb
		goto bk
	}
bj:
	rc = an + ie*24
	wc = *(*int32)(unsafe.Add(a, uint32(qS)))
	if wc != 0 {
		Fn1868(m, qY)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+28)) = ig
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = ii
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = ih
	wd = base.I32_div_u_s(rc-c4, int32(24))
	if rc == c4 {
		goto bp
	}
	il = 0
bq:
	im = c4 + il*24
	rd = *(*int32)(unsafe.Add(a, uint32(im)+12))
	re = *(*int32)(unsafe.Add(a, uint32(im)+16))
	if re == 0 {
		goto br
	}
	in = 0
bs:
	e4 = rd + in<<4
	rf = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	if rf&7 != 0 {
		goto H
	}
	io = rf + -8
	we = *(*int32)(unsafe.Add(a, uint32(io)))
	rg = we + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = rg
	*(*int32)(unsafe.Add(a, uint32(ac)+184)) = io
	if rg != 0 {
		goto H
	}
	Fn244(m, ac+184)
	a = m.M
H:
	rh = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if ri == 0 {
		goto bt
	}
	aO = rh
	rj = ri
bu:
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	rk = 3
	if wf&rk != rk {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 16843009
	wg = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(aO))) = 72340172838076673
	c6 = wg ^ 3
	rl = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = rl + -1
	if rl != 0 {
		goto I
	}
	wh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if wh != 0 {
		wi = *(*int32)(unsafe.Add(a, uint32(c6+4)))
		Fn1868(m, wi)
		a = m.M
	}
	Fn1868(m, c6)
	a = m.M
I:
	rm = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if rm&7 != 0 {
		goto J
	}
	ip = rm + -8
	wj = *(*int32)(unsafe.Add(a, uint32(ip)))
	rn = wj + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = rn
	*(*int32)(unsafe.Add(a, uint32(ac)+184)) = ip
	if rn != 0 {
		goto J
	}
	Fn244(m, ac+184)
	a = m.M
J:
	ro = rj + -1
	if ro != 0 {
		aO = aO + 16
		rj = ro
		goto bu
	}
bt:
	wk = *(*int32)(unsafe.Add(a, uint32(e4)))
	if wk != 0 {
		Fn1868(m, rh)
		a = m.M
	}
	rp = in + 1
	if rp != re {
		in = rp
		goto bs
	}
br:
	wl = *(*int32)(unsafe.Add(a, uint32(im)+8))
	if wl != 0 {
		Fn1868(m, rd)
		a = m.M
	}
	rq = il + 1
	if rq != wd {
		il = rq
		goto bq
	}
bp:
	if (qM|qR&255)&16777215 != 0 {
		Fn1868(m, an)
		a = m.M
	}
	B = Fn1865(m, 56)
	a = m.M
	if qO != 0 {
		goto bv
	}
	if B == 0 {
		goto a7
	}
	wm = 37
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(wm)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967297
	wn = 0
	wI = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(B)+13)) = wI
	wo = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(wo)
	iq = B + 8
bw:
	if qQ != 0 {
		Fn1868(m, qP)
		a = m.M
	}
	ir = 0
	if qN == ir {
		aP = id
		bH = ac
		bI = ir
		bJ = iq
		goto a
	}
	Fn1868(m, qT)
	a = m.M
	aP = id
	bH = ac
	bI = ir
	bJ = iq
	goto a
K:
	if qo == -1 {
		goto bx
	}
	id = h3
	bF = eY
	ac = h
	qM = e0
	qN = eZ
	an = h4
	qO = qi
	qP = h5
	qQ = h7
	qR = h6
	qS = c1
	qT = qm
	ie = h8
	goto C
L:
	eX = *(*int32)(unsafe.Add(a, uint32(h2+180)))
	if eX == -1 {
		goto M
	}
	qh = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = qh + -1
	if qh != 1 {
		goto M
	}
	Fn1867(m, eX)
	a = m.M
M:
	h3 = p0
	eY = p1
	h = h2
	eZ = p2
	e0 = p3
	rO = rN
	h4 = p4
	qi = p5
	h5 = p6
	h6 = p7
	c1 = p8
	qj = p9
	qk = qa
	ql = qb
	h7 = qc
	qm = qd
	qn = qe
	h8 = qf
	qo = qg
	goto K
e:
	if cP == 0 {
		goto by
	}
	eW = cO
	pR = cP
bz:
	pS = *(*int32)(unsafe.Add(a, uint32(eW)))
	vG = *(*int32)(unsafe.Add(a, uint32(pS)))
	pT = vG + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = pT
	if pT != 0 {
		goto bA
	}
	Fn367(m, eW)
	a = m.M
bA:
	pU = pR + -1
	if pU != 0 {
		eW = eW + 8
		pR = pU
		goto bz
	}
	Fn1868(m, cO)
	a = m.M
by:
	vH = *(*int32)(unsafe.Add(a, uint32(cN)))
	pV = vH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = pV
	if pV != 0 {
		goto bB
	}
	Fn367(m, X+372)
	a = m.M
bB:
	Fn333(m, X+328)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(cM)))
	pW = vI + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pW
	if pW != 0 {
		goto bC
	}
	Fn367(m, X+320)
	a = m.M
bC:
	vJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	pX = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = pX
	if pX != 0 {
		goto bD
	}
	Fn367(m, X+312)
	a = m.M
bD:
	Fn398(m, X+184)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = pY + -1
	pZ = 0
	if pY != 1 {
		h3 = cF
		eY = cG
		h = X
		eZ = cH
		e0 = cI
		rO = c8
		h4 = cK
		qi = pZ
		h5 = cQ
		h6 = cR
		c1 = cS
		qj = cT
		qk = cU
		ql = cV
		h7 = cW
		qm = cX
		qn = cY
		h8 = cZ
		qo = c0
		goto K
	}
	p0 = cF
	p1 = cG
	h2 = X
	p2 = cH
	p3 = cI
	rN = c8
	p4 = cK
	p5 = pZ
	p6 = cQ
	p7 = cR
	p8 = cS
	p9 = cT
	qa = cU
	qb = cV
	qc = cW
	qd = cX
	qe = cY
	qf = cZ
	qg = c0
	goto L
j:
	Fn1868(m, hQ)
	a = m.M
	eV = eU
	pN = hR
bE:
	pO = *(*int32)(unsafe.Add(a, uint32(eV)))
	vF = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = vF + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = pP
	if pP != 0 {
		goto bF
	}
	Fn367(m, eV)
	a = m.M
bF:
	pQ = pN + -1
	if pQ != 0 {
		eV = eV + 8
		pN = pQ
		goto bE
	}
	Fn1868(m, eU)
	a = m.M
	cF = hD
	cG = hE
	X = hF
	cH = hG
	cI = hH
	cJ = hI
	c8 = iv
	cK = hJ
	cL = hK
	cM = hL
	cN = hM
	cO = hN
	cP = hO
	cQ = hP
	cR = hS
	cS = hT
	cT = hU
	cU = hV
	cV = hW
	cW = hX
	cX = hY
	cY = hZ
	cZ = h0
	c0 = h1
	goto e
N:
	if I != 0 {
		Fn1868(m, J)
		a = m.M
	}
	vu = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if vu != 0 {
		vv = *(*int32)(unsafe.Add(a, uint32(c)+384))
		Fn1868(m, vv)
		a = m.M
	}
	eR = base.I32_wrap_i64(int64(uint64(iu) >> 32))
	eS = base.I32_wrap_i64(iu)
	pw = 4
	if pv != 0 {
		goto bG
	}
	if f != 0 {
		hD = p
		hE = e
		hF = c
		hG = cu
		hH = cv
		hI = j
		iv = c7
		hJ = eS
		hK = k
		hL = l
		hM = n
		eU = v
		hN = q
		hO = r
		hP = cB
		hQ = s
		hR = f
		hS = cw
		hT = t
		hU = cx
		hV = cy
		hW = cz
		hX = cA
		hY = pw
		hZ = cC
		h0 = eR
		h1 = cD
		goto j
	}
	cF = p
	cG = e
	X = c
	cH = cu
	cI = cv
	cJ = j
	c8 = c7
	cK = eS
	cL = k
	cM = l
	cN = n
	cO = q
	cP = r
	cQ = cB
	cR = cw
	cS = t
	cT = cx
	cU = cy
	cV = cz
	cW = cA
	cX = pw
	cY = cC
	cZ = eR
	c0 = cD
	goto e
f:
	vo = *(*int32)(unsafe.Add(a, uint32(e)+40))
	vp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4
	vq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	vr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17179869184
	vs = *(*int32)(unsafe.Add(a, uint32(e)+32))
	vt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	pv = 1
	cu = eQ
	iu = S
	cv = N
	c7 = S
	cw = 0
	cx = vr
	cy = vq
	cz = vt
	cA = vs
	cB = vp
	cC = vo
	cD = -1
	goto N
k:
	vh = *(*int32)(unsafe.Add(a, uint32(R)+380))
	if vh != 0 {
		vi = *(*int32)(unsafe.Add(a, uint32(R)+384))
		Fn1868(m, vi)
		a = m.M
	}
	if aJ == 0 {
		goto bH
	}
	Fn1868(m, hu)
	a = m.M
	eO = eI
	pf = aJ
bI:
	pg = *(*int32)(unsafe.Add(a, uint32(eO)))
	vj = *(*int32)(unsafe.Add(a, uint32(pg)))
	ph = vj + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = ph
	if ph != 0 {
		goto bJ
	}
	Fn367(m, eO)
	a = m.M
bJ:
	pi = pf + -1
	if pi != 0 {
		eO = eO + 8
		pf = pi
		goto bI
	}
	Fn1868(m, eI)
	a = m.M
bH:
	if eK == 0 {
		goto bK
	}
	eP = eJ
	pj = eK
bL:
	pk = *(*int32)(unsafe.Add(a, uint32(eP)))
	vk = *(*int32)(unsafe.Add(a, uint32(pk)))
	pl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = pl
	if pl != 0 {
		goto bM
	}
	Fn367(m, eP)
	a = m.M
bM:
	pm = pj + -1
	if pm != 0 {
		eP = eP + 8
		pj = pm
		goto bL
	}
	Fn1868(m, eJ)
	a = m.M
bK:
	vl = *(*int32)(unsafe.Add(a, uint32(eH)))
	pn = vl + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = pn
	if pn != 0 {
		goto bN
	}
	Fn367(m, R+372)
	a = m.M
bN:
	Fn333(m, R+328)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(eF)))
	po = vm + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = po
	if po != 0 {
		goto bO
	}
	Fn367(m, R+320)
	a = m.M
bO:
	vn = *(*int32)(unsafe.Add(a, uint32(eE)))
	pp = vn + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = pp
	if pp != 0 {
		goto bP
	}
	Fn367(m, R+312)
	a = m.M
bP:
	pq = base.I32_wrap_i64(int64(uint64(e6) >> 32))
	pr = base.I32_wrap_i64(e6)
	Fn398(m, R+184)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = ps + -1
	pt = 4
	if ps != 1 {
		goto bQ
	}
	pu = 0
	p0 = eA
	p1 = eB
	h2 = R
	p2 = pu
	p3 = eC
	rN = it
	p4 = pr
	p5 = eG
	p6 = eL
	p7 = eM
	p8 = eN
	p9 = hv
	qa = hw
	qb = hx
	qc = aJ
	qd = pt
	qe = aJ
	qf = pq
	qg = pu
	goto L
O:
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+388))
	if aG != 0 {
		goto bR
	}
	on = 0
	ey = on
	ez = on
	iy = float64(0)
P:
	pb = 0
	pc = base.B2i32(om == pb)
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+409)))
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+411)))
	pd = vf | vg<<16
	rL = base.I64_reinterpret_f64(iy)
	rM = *(*int64)(unsafe.Add(a, uint32(ab)+412))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+408)))
	if ok == pb {
		eA = g1
		eB = g2
		R = ab
		e6 = rM
		eC = pd
		eD = g3
		it = rL
		eE = g4
		eF = g5
		eG = pc
		eH = g6
		eI = g7
		eJ = g8
		eK = g9
		eL = ha
		hu = hb
		aJ = hc
		eM = pe
		eN = hd
		hv = ey
		hw = ez
		hx = he
		goto k
	}
	Fn1868(m, ol)
	a = m.M
	eA = g1
	eB = g2
	R = ab
	e6 = rM
	eC = pd
	eD = g3
	it = rL
	eE = g4
	eF = g5
	eG = pc
	eH = g6
	eI = g7
	eJ = g8
	eK = g9
	eL = ha
	hu = hb
	aJ = hc
	eM = pe
	eN = hd
	hv = ey
	hw = ez
	hx = he
	goto k
aI:
	Fn1632(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	u2 = m.G0
	ei = u2 - 16
	m.G0 = ei
	*(*int64)(unsafe.Add(a, uint32(ei))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(ei+15)
	Fn92(m, 1050220, ei, 1082904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn1632(m, 28, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn34(m, 8, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	jb = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	C = Fn1864(m, 80)
	a = m.M
	if C == 0 {
		goto Q
	}
	Fn279(m, C+40, jb)
	a = m.M
	sD = 13
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(sD)
	sE = 257
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(sE)
	rx = 0
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = rx
	jc = 2
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = jc
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = jc
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = rx
	sF = 0
	jd = int32(*(*uint16)(unsafe.Add(a, _consts[4])))
	*(*uint16)(unsafe.Add(a, uint32(C)+5)) = uint16(jd)
	je = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(C)+7)) = uint8(je)
	jf = 4
	if fj == 1 {
		fl = jf
		fm = C
		goto y
	}
	jg = fj + -1
	jh = C
	fk = jb + 40
bS:
	y = Fn1864(m, 80)
	a = m.M
	if y == 0 {
		goto Q
	}
	ji = 40
	Fn279(m, y+ji, fk)
	a = m.M
	sG = 13
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(sG)
	sH = 260
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(sH)
	ry = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ry
	jj = 2
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = jj
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = jh
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = jj
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ry
	*(*uint16)(unsafe.Add(a, uint32(y)+5)) = uint16(jd)
	*(*uint8)(unsafe.Add(a, uint32(y)+7)) = uint8(je)
	jk = jg + -1
	if jk != 0 {
		jg = jk
		jh = y
		fk = fk + ji
		goto bS
	}
	fl = jf
	fm = y
	goto y
aW:
	Fn34(m, 4, jo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn34(m, 4, jr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn34(m, 4, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn34(m, 1, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	rA = base.I64_extend_i32_u(dd) * base.I64_extend_i32_u(ju)
	jv = base.I32_wrap_i64(rA)
	if uint32(ju|dd) < 65536 {
		bP = jv
		goto z
	}
	if base.I32_wrap_i64(int64(uint64(rA)>>32)) != 0 {
		goto bT
	}
	jw = jv
bU:
	bP = jw
	goto z
bT:
	jw = -1
	goto bU
a3:
	rB = base.I64_extend_i32_u(U) * base.I64_extend_i32_u(jx)
	jy = base.I32_wrap_i64(rB)
	if uint32(jx|U) < 65536 {
		bR = jy
		goto A
	}
	if base.I32_wrap_i64(int64(uint64(rB)>>32)) != 0 {
		goto bV
	}
	jz = jy
bW:
	bR = jz
	goto A
bV:
	jz = -1
	goto bW
a5:
	jA = 0
	if fx == jA {
		jC = 8
		de = jA
		goto R
	}
	jB = Fn1865(m, fx)
	a = m.M
	if jB != 0 {
		goto bX
	}
	Fn34(m, 8, fx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jC
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = de
	if aU != 0 {
		goto bY
	}
	jF = 4
bZ:
	jG = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aU
	if da != 0 {
		goto b0
	}
	fy = 0
	wz = *(*int64)(unsafe.Add(a, uint32(b)+412))
	eA = l0
	eB = l2
	R = b
	e6 = wz
	eC = int32(uint32(de) >> 8)
	eD = aQ
	it = 0
	eE = fh
	eF = fi
	eG = 1
	eH = fn
	eI = fu
	eJ = dc
	eK = aT
	eL = fv
	hu = fw
	aJ = U
	eM = de
	eN = jG
	hv = fy
	hw = fy
	hx = fy
	goto k
bX:
	jC = jB
	de = aU
	goto R
b1:
	Fn34(m, 4, jD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	jD = aU << 2
	jE = Fn1865(m, jD)
	a = m.M
	if jE == 0 {
		goto b1
	}
	jF = jE
	goto bZ
b0:
	jH = 1
	if uint32(jH) < uint32(c9) {
		goto b2
	}
	jI = jH
b3:
	jJ = 1
	jK = 3
	jL = 0
	p = l0
	e = l2
	c = b
	L = e8
	N = da
	j = aQ
	D = i9
	k = fh
	E = ja
	l = fi
	F = jm
	n = fn
	v = fu
	q = dc
	r = aT
	w = fv
	s = fw
	f = U
	t = jG
	V = jI
	G = jJ
	O = e8 + jJ
	W = dc + aT<<(uint(jK)%32)
	H = base.B2i32(uint32(sC&255) < uint32(jK))
	I = jL
	J = 4
	P = jL
b4:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if sR != 0 {
		goto b5
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto S
	}
	if f == 0 {
		goto S
	}
	base.MemoryFill(m, s, int32(0), f)
S:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	sS = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if sS != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = -1
	jM = 16
	bT = aV + jM
	sT = m.G0
	df = sT - jM
	m.G0 = df
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+80)))
	if sU == 0 {
		goto T
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+32)))
	if jN == 0 {
		goto l
	}
	jO = 3
	if jN&jO != jO {
		goto l
	}
	fz = aV + 48
	*(*int32)(unsafe.Add(a, uint32(fz)+8)) = 16843009
	sV = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int64)(unsafe.Add(a, uint32(fz))) = 72340172838076673
	bU = sV ^ 3
	jP = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = jP + -1
	if jP != 0 {
		goto l
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if sW == 0 {
		goto b7
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	Fn1867(m, sX)
	a = m.M
b7:
	Fn1867(m, bU)
	a = m.M
l:
	jQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bT)+32)) = uint8(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if jR == jQ {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bT)))
	wA = *(*int64)(unsafe.Add(a, uint32(fA)))
	fB = fA
	fC = fA + 8
	jS = jR
	is = (wA ^ -1) & -9187201950435737472
b8:
	if is != 0 {
		fE = fB
		jW = fC
		e5 = is
		goto b9
	}
	jT = fB
	fD = fC
ca:
	jU = fD + 8
	jV = jT + -160
	wB = *(*int64)(unsafe.Add(a, uint32(fD)))
	rC = -9187201950435737472
	rD = wB & rC
	if rD == rC {
		jT = jV
		fD = jU
		goto ca
	}
	fE = jV
	jW = jU
	e5 = rD ^ -9187201950435737472
b9:
	jX = 0
	jY = fE + (jX-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e5)))>>3))*20
	jZ = jY + -8
	sY = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if sY == jX {
		goto m
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(jY+-4)))
	if j0&7 != 0 {
		goto m
	}
	fF = j0 + -8
	sZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	j1 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = j1
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = fF
	if j1 != 0 {
		goto m
	}
	Fn244(m, df+12)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j2 = jS + -1
	if j2 != 0 {
		fB = fE
		fC = jW
		jS = j2
		is = (e5 + -1) & e5
		goto b8
	}
T:
	m.G0 = df + 16
	s0 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	j3 = 1
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = s0 + j3
	s1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.T0[s2].(func(*base.Module, int32, int32, int32))(m, c+48, k+(s1+-1)&-8+8, e)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if s3&j3 == 0 {
		goto cb
	}
	eQ = dg
	goto f
b2:
	jI = c9
	goto b3
cc:
	Fn34(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	u1 = m.G0
	am = u1 - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dL
	rK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = rK | base.I64_extend_i32_u(am+12)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = rK | base.I64_extend_i32_u(am+8)
	Fn92(m, 1060893, am+16, 1083108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	A = *(*int32)(unsafe.Add(a, uint32(d)+384))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+388))
	if aD != 0 {
		goto cf
	}
	nr = 0
	eg = nr
	eh = nr
	ix = float64(0)
U:
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+411)))
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+409)))
	rI = *(*int64)(unsafe.Add(a, uint32(d)+412))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(d)+408)))
	u0 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if u0 != 0 {
		Fn1868(m, A)
		a = m.M
	}
	og = uZ | uY<<16
	oh = base.I32_wrap_i64(int64(uint64(rI) >> 32))
	rJ = base.I64_reinterpret_f64(ix)
	oi = base.I32_wrap_i64(rI)
	oj = 0
	if aa != 0 {
		hD = b5
		hE = bz
		hF = d
		hG = cg
		hH = og
		hI = b6
		iv = rJ
		hJ = oi
		hK = b7
		hL = b8
		hM = b9
		eU = dP
		hN = bA
		hO = ca
		hP = cb
		hQ = dQ
		hR = aa
		hS = of
		hT = cc
		hU = eg
		hV = eh
		hW = cd
		hX = aa
		hY = ch
		hZ = aa
		h0 = oh
		h1 = oj
		goto j
	}
	cF = b5
	cG = bz
	X = d
	cH = cg
	cI = og
	cJ = b6
	c8 = rJ
	cK = oi
	cL = b7
	cM = b8
	cN = b9
	cO = bA
	cP = ca
	cQ = cb
	cR = of
	cS = cc
	cT = eg
	cU = eh
	cV = cd
	cW = aa
	cX = ch
	cY = aa
	cZ = oh
	c0 = oj
	goto e
cg:
	g1 = b5
	g2 = bz
	ab = d
	g3 = b6
	g4 = b7
	g5 = b8
	g6 = b9
	g7 = dP
	g8 = bA
	g9 = ca
	ha = cb
	hb = dQ
	hc = aa
	hd = cc
	he = dO
	ok = gJ
	ol = gK
	om = gL
	goto O
V:
	ug = *(*int32)(unsafe.Add(a, uint32(d)+408))
	if al != ug {
		gy = mS
		goto W
	}
	dV = d + 408
	uh = m.G0
	az = uh - 16
	m.G0 = az
	gw = 4
	mU = *(*int32)(unsafe.Add(a, uint32(dV)))
	ui = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	mV = mU << 1
	if uint32(gw) < uint32(mV) {
		goto ch
	}
	gx = gw
ci:
	Fn433(m, az+gw, mU, ui, gx, 8, 24)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if uj != 1 {
		goto cj
	}
	uk = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ul = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn27(m, uk, ul)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if uint32(dM) < uint32(dL) {
		goto cd
	}
	b5 = me
	bz = mf
	d = mg
	mK = mh
	rH = rG
	mL = mi
	dN = dL
	dO = mj
	b6 = mk
	mM = ml
	b7 = mm
	mN = mn
	b8 = mo
	mO = mp
	b9 = mq
	dP = mr
	bA = ms
	ca = mt
	cb = mu
	dQ = mv
	aa = mw
	cc = mx
	dR = my
	mP = mz
	cd = mA
	mQ = mB
	gu = mC
	mR = mD
	dS = mE
	dT = mF
	dU = mG
	gv = mH
	mS = mI
	mT = mJ
	al = dM
	goto V
b:
	me = a0
	mf = a1
	mg = a2
	mh = a3
	rG = bM
	mi = a4
	mj = a6
	mk = a7
	dL = a8 + a5
	ml = a9
	mm = ba
	mn = bb
	mo = bc
	mp = bd
	mq = be
	mr = bf
	ms = bg
	mt = bh
	mu = bi
	mv = bj
	mw = bk
	mx = bl
	my = bm
	mz = bn
	mA = bo
	mB = bp
	mC = bq
	mD = br
	mE = bs
	mF = bt
	mG = bu
	mH = bv
	mI = bw
	mJ = bx
	dM = by
	goto X
n:
	if dJ == 0 {
		goto ck
	}
	ue = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	gs = ue
	gt = g
cl:
	if gs == gt {
		me = p
		mf = e
		mg = c
		mh = g
		rG = S
		mi = L
		mj = N
		mk = j
		dL = ax
		ml = D
		mm = k
		mn = E
		mo = l
		mp = F
		mq = n
		mr = v
		ms = q
		mt = r
		mu = w
		mv = s
		mw = f
		mx = t
		my = V
		mz = Q
		mA = G
		mB = O
		mC = W
		mD = H
		mE = I
		mF = J
		mG = P
		mH = i
		mI = u
		mJ = Z
		dM = x
		goto X
	}
	a0 = p
	a1 = e
	a2 = c
	a3 = g
	bM = S
	a4 = L
	a5 = base.B2i32(uint32(gs) < uint32(gt))
	a6 = N
	a7 = j
	a8 = ax
	a9 = D
	ba = k
	bb = E
	bc = l
	bd = F
	be = n
	bf = v
	bg = q
	bh = r
	bi = w
	bj = s
	bk = f
	bl = t
	bm = V
	bn = Q
	bo = G
	bp = O
	bq = W
	br = H
	bs = I
	bt = J
	bu = P
	bv = i
	bw = u
	bx = Z
	by = x
	goto b
Y:
	a0 = lD
	a1 = lE
	a2 = lF
	a3 = lG
	bM = rF
	a4 = lH
	a5 = 0
	a6 = lI
	a7 = lJ
	a8 = lK
	a9 = lL
	ba = lM
	bb = lN
	bc = lO
	bd = lP
	be = lQ
	bf = lR
	bg = lS
	bh = lT
	bi = lU
	bj = lV
	bk = lW
	bl = lX
	bm = lY
	bn = lZ
	bo = l3
	bp = l4
	bq = l5
	br = l6
	bs = l7
	bt = l8
	bu = l9
	bv = ma
	bw = mb
	bx = mc
	by = md
	goto b
g:
	if H != 0 {
		goto n
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if ly != 0 {
		goto cm
	}
	dK = 1
Z:
	if g == 0 {
		goto aa
	}
	gr = Q + 8
	lB = g << 4
cn:
	ud = *(*int32)(unsafe.Add(a, uint32(gr)))
	if ud != 0 {
		goto co
	}
	lC = lB + -16
	if lC == 0 {
		goto aa
	}
	gr = gr + 16
	lB = lC
	goto cn
cp:
	if i != 0 {
		goto cq
	}
	gj = x
	gk = 0
cr:
	ln = int32(uint32(gj) >> 1)
	gl = ln + gk
	lo = u + gl*24
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+20)))
	if t6 == 0 {
		goto cs
	}
	b3 = gl
ct:
	lq = gj - ln
	if 1 < uint32(lq) {
		gj = lq
		gk = b3
		goto cr
	}
	lr = u + b3*24
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+20)))
	if t8 != 0 {
		goto cu
	}
	dJ = 0
	ax = b3
	ay = lr
	goto g
cv:
	if o == kd {
		goto cw
	}
	ds = 0
	ks = *(*int32)(unsafe.Add(a, uint32(c)+384))
	*(*int32)(unsafe.Add(a, uint32(ks+o<<2))) = ds
	fY = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = fY
	if fY == ds {
		gg = ds
		gh = ds
		iw = float64(0)
		goto ab
	}
	z = ks
	ky = fY
cx:
	kz = o + 1
	kA = 3
	kB = kz & kA
	kC = 0
	if uint32(o) < uint32(kA) {
		kH = kC
		kI = kC
		goto cy
	}
	kD = 0
	aZ = z
	kE = kD
	kF = kD
cz:
	tR = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	tS = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	kG = 4
	tT = *(*int32)(unsafe.Add(a, uint32(aZ+kG)))
	tU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f1 = tR + (tS + (tT + (tU + kE)))
	f2 = kF + kG
	if kz&-4 != f2 {
		aZ = aZ + 16
		kE = f1
		kF = f2
		goto cz
	}
	if kB == 0 {
		kN = f1
		goto cA
	}
	kH = f1
	kI = f2
cy:
	kJ = kB
	f3 = z + kI<<2
	kK = kH
cB:
	tV = *(*int32)(unsafe.Add(a, uint32(f3)))
	kL = tV + kK
	kM = kJ + -1
	if kM != 0 {
		kJ = kM
		f3 = f3 + 4
		kK = kL
		goto cB
	}
	kN = kL
cA:
	rP = base.F64_div(base.F64_convert_i32_u(kN), base.F64_convert_i32_u(ky))
	if o != 0 {
		goto cC
	}
	kO = *(*int32)(unsafe.Add(a, uint32(z)))
	gg = kO
	gh = kO
	iw = rP
ab:
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+409)))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+411)))
	gi = 0
	wE = *(*int64)(unsafe.Add(a, uint32(c)+412))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+408)))
	pv = gi
	cu = gi
	iu = wE
	cv = t3 | t4<<16
	c7 = base.I64_reinterpret_f64(iw)
	cw = t5
	cx = gg
	cy = gh
	cz = G
	cA = f
	cB = w
	cC = f
	cD = gi
	goto N
cD:
	tJ = m.G0
	ak = tJ - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 1095548
	tK = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(tK)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn1631(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	tH = m.G0
	aj = tH - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 1095548
	tI = 1
	*(*uint16)(unsafe.Add(a, uint32(aj)+28)) = uint16(tI)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = aj + 12
	Fn1631(m, aj+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	tF = m.G0
	ai = tF - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 1095548
	tG = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+28)) = uint16(tG)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = ai + 12
	Fn1631(m, ai+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	tE = m.G0
	dr = tE - 16
	m.G0 = dr
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(dr+15)
	Fn92(m, 1050220, dr, 1082888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if dg&7 != 2 {
		goto cD
	}
	j4 = base.B2i32(uint32(dg) < 8)
	if L == -1 {
		i = j4
		goto c
	}
	if uint32(dg) < 8 {
		i = j4
		goto c
	}
	bV = f
	fG = 1
cG:
	s4 = m.G0
	aW = s4 - 16
	m.G0 = aW
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s5 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if s5 != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = -1
	j5 = Y + 16
	Fn733(m, j5)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	j7 = j6 + 1
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j7
	if 2147483647 <= uint32(j7) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j6 + 2
	s6 = Fn741(m, j5)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = s7 + -1
	s8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	wC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = s8
	*(*int64)(unsafe.Add(a, uint32(aW))) = wC
	fH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	s9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fH != s9 {
		aX = Y
		goto cJ
	}
	Fn776(m, e+20)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = ta
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fH + 1
	tb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fI = tb + fH<<4
	wD = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = wD
	tc = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = tc
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = s6
	td = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if td == 0 {
		goto cK
	}
	Fn126(m, 1094076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	g1 = p
	g2 = e
	ab = c
	g3 = j
	g4 = k
	g5 = l
	g6 = n
	g7 = v
	g8 = q
	g9 = r
	ha = w
	hb = s
	hc = f
	hd = t
	he = G + -1
	ok = I
	ol = J
	om = P
	goto O
c:
	kd = *(*int32)(unsafe.Add(a, uint32(c)+380))
	o = *(*int32)(unsafe.Add(a, uint32(c)+388))
	ke = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ke == 0 {
		goto cv
	}
	if o != kd {
		goto ac
	}
	dn = c + 380
	tu = m.G0
	at = tu - 16
	m.G0 = at
	fN = 4
	kf = *(*int32)(unsafe.Add(a, uint32(dn)))
	tv = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	kg = kf << 1
	if uint32(fN) < uint32(kg) {
		goto cL
	}
	fO = fN
cM:
	kh = 4
	Fn433(m, at+fN, kf, tv, fO, kh, kh)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if tw != 1 {
		goto cN
	}
	tx = *(*int32)(unsafe.Add(a, uint32(at)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn27(m, tx, ty)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	i = fL
	goto c
cP:
	if f == 0 {
		bW = bV
		goto d
	}
	if bV == 0 {
		bW = bV
		goto d
	}
	dh = w
	fJ = 0
	di = bV
	dj = v
cQ:
	dk = fJ + 1
	j9 = s + fJ
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	if tf != 0 {
		goto cR
	}
	tg = *(*int32)(unsafe.Add(a, uint32(dj)))
	ka = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	th = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	ti = *(*int32)(unsafe.Add(a, uint32(ka)+20))
	m.T0[ti].(func(*base.Module, int32, int32, int32))(m, c+40, tg+(th+-1)&-8+8, e)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if tj&1 != 0 {
		eQ = fK
		goto f
	}
	if fK&7 != 2 {
		goto cS
	}
	if 7 < uint32(fK) {
		goto cT
	}
cR:
	if uint32(f) <= uint32(dk) {
		bW = di
		goto d
	}
	kc = di
cU:
	if f != dk {
		dh = dh + 4
		fJ = dk
		di = kc
		dj = dj + 8
		goto cQ
	}
	tn = m.G0
	ah = tn - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = f
	rE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = rE | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = rE | base.I64_extend_i32_u(ah+12)
	Fn92(m, 1048832, ah+16, 1088532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = -1
	j8 = 16
	Fn696(m, aX+j8)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = te + 1
	m.G0 = aW + j8
	goto cP
cH:
	Fn126(m, 1094092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	Fn128(m, 1094060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	to = *(*int32)(unsafe.Add(a, uint32(F)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[tp].(func(*base.Module, int32, int32, int32))(m, c+32, n+(to+-1)&-8+8, e)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	tq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if tq&1 != 0 {
		eQ = dm
		goto f
	}
	if dm&7 != 2 {
		goto cE
	}
	fL = base.B2i32(uint32(dm) < 8)
	if uint32(dm) < 8 {
		i = fL
		goto c
	}
	if fG == O {
		i = fL
		goto c
	}
	tr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ts = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.T0[ts].(func(*base.Module, int32, int32, int32))(m, c+24, l+(tr+-1)&-8+8, e)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if tt&1 != 0 {
		eQ = fM
		goto f
	}
	if fM&7 != 2 {
		goto cF
	}
	if 7 < uint32(fM) {
		bV = bW
		fG = fG + 1
		goto cG
	}
	goto cO
cS:
	tl = m.G0
	ag = tl - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 33
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 1095548
	tm = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(tm)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 1095564
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn1631(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(j9))) = uint8(kb)
	tk = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = tk + kb
	dl = di + -1
	if dl == 0 {
		bW = dl
		goto d
	}
	if uint32(dk) < uint32(f) {
		kc = dl
		goto cU
	}
	bW = dl
	goto d
ac:
	tA = *(*int32)(unsafe.Add(a, uint32(c)+384))
	*(*int32)(unsafe.Add(a, uint32(tA+o<<2))) = ke
	g = *(*int32)(unsafe.Add(a, uint32(e)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ki
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = o + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+412))
	x = *(*int32)(unsafe.Add(a, uint32(c)+416))
	switch x {
	case 0:
		b5 = p
		bz = e
		d = c
		mK = g
		rH = S
		mL = L
		dN = x
		dO = N
		b6 = j
		mM = D
		b7 = k
		mN = E
		b8 = l
		mO = F
		b9 = n
		dP = v
		bA = q
		ca = r
		cb = w
		dQ = s
		aa = f
		cc = t
		dR = V
		mP = Q
		cd = G
		mQ = O
		gu = W
		mR = H
		dS = I
		dT = J
		dU = P
		gv = i
		mS = u
		mT = Z
		al = x
		goto V
	case 1:
		aY = ki
		goto cV
	default:
	}
	if H != 0 {
		goto cp
	}
	fP = x
	fQ = 0
cW:
	kj = int32(uint32(fP) >> 1)
	do = kj + fQ
	fR = u + do*24
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+20)))
	if fS != 0 {
		goto cX
	}
	if i == 0 {
		goto ad
	}
ae:
	bX = fQ
o:
	kq = fP - kj
	if 1 < uint32(kq) {
		fP = kq
		fQ = bX
		goto cW
	}
	aY = bX
cV:
	fW = u + aY*24
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+20)))
	if tD != 0 {
		goto cY
	}
	fX = 0
	if i == fX {
		dJ = fX
		ax = aY
		ay = fW
		goto g
	}
	a0 = p
	a1 = e
	a2 = c
	a3 = g
	bM = S
	a4 = L
	a5 = fX
	a6 = N
	a7 = j
	a8 = aY
	a9 = D
	ba = k
	bb = E
	bc = l
	bd = F
	be = n
	bf = v
	bg = q
	bh = r
	bi = w
	bj = s
	bk = f
	bl = t
	bm = V
	bn = Q
	bo = G
	bp = O
	bq = W
	br = H
	bs = I
	bt = J
	bu = P
	bv = i
	bw = u
	bx = Z
	by = x
	goto b
cL:
	fO = kg
	goto cM
cN:
	tz = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fO
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = tz
	m.G0 = at + 16
	goto ac
ad:
	dp = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	if dp != 0 {
		goto cZ
	}
	dq = 1
af:
	if g == 0 {
		goto ag
	}
	fV = Q + 8
	km = g << 4
c0:
	tC = *(*int32)(unsafe.Add(a, uint32(fV)))
	if tC != 0 {
		goto c1
	}
	kn = km + -16
	if kn == 0 {
		goto ag
	}
	fV = fV + 16
	km = kn
	goto c0
cX:
	if i == 0 {
		bX = do
		goto o
	}
	goto ad
cZ:
	tB = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fT = tB + 8
	fU = dp<<4 + -16
c2:
	kk = *(*int32)(unsafe.Add(a, uint32(fT)))
	kl = base.B2i32(kk == 0)
	if kk != 0 {
		dq = kl
		goto af
	}
	if fU != 0 {
		fT = fT + 16
		fU = fU + -16
		goto c2
	}
	dq = kl
	goto af
ah:
	if fS != 0 {
		goto c3
	}
	ko = g
c4:
	if fS != 0 {
		goto c5
	}
	kp = dp
c6:
	if uint32(ko) <= uint32(kp) {
		bX = do
		goto o
	}
	goto ae
ag:
	if dq == 0 {
		bX = do
		goto o
	}
	goto ah
c1:
	if dq != 0 {
		goto ae
	}
	goto ah
c3:
	ko = dp
	goto c4
c5:
	kp = g
	goto c6
cY:
	kr = 1
	if i == 0 {
		a0 = p
		a1 = e
		a2 = c
		a3 = g
		bM = S
		a4 = L
		a5 = kr
		a6 = N
		a7 = j
		a8 = aY
		a9 = D
		ba = k
		bb = E
		bc = l
		bd = F
		be = n
		bf = v
		bg = q
		bh = r
		bi = w
		bj = s
		bk = f
		bl = t
		bm = V
		bn = Q
		bo = G
		bp = O
		bq = W
		br = H
		bs = I
		bt = J
		bu = P
		bv = i
		bw = u
		bx = Z
		by = x
		goto b
	}
	dJ = kr
	ax = aY
	ay = fW
	goto g
cw:
	dt = c + 380
	tL = m.G0
	au = tL - 16
	m.G0 = au
	fZ = 4
	kt = *(*int32)(unsafe.Add(a, uint32(dt)))
	tM = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	ku = kt << 1
	if uint32(fZ) < uint32(ku) {
		goto c7
	}
	f0 = fZ
c8:
	kv = 4
	Fn433(m, au+fZ, kt, tM, f0, kv, kv)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if tN != 1 {
		goto c9
	}
	tO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	tP = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn27(m, tO, tP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+384))
	*(*int32)(unsafe.Add(a, uint32(kw+o<<2))) = 0
	kx = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = kx
	z = kw
	ky = kx
	goto cx
c7:
	f0 = ku
	goto c8
c9:
	tQ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(dt))) = f0
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = tQ
	m.G0 = au + 16
	goto da
cC:
	kP = 3
	f4 = o & kP
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	kQ = o&1073741823 + -1
	if uint32(kQ) < uint32(kP) {
		kZ = du
		k0 = z
		k1 = 0
		goto db
	}
	av = z + 16
	dv = du
	kR = z
	kS = 0
dc:
	f5 = *(*int32)(unsafe.Add(a, uint32(av)))
	kT = av + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = av + -8
	f7 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = av + -12
	f8 = *(*int32)(unsafe.Add(a, uint32(kV)))
	if uint32(dv) < uint32(f8) {
		goto dd
	}
	dw = dv
de:
	if uint32(dw) < uint32(f7) {
		goto df
	}
	dx = dw
dg:
	if uint32(dx) < uint32(f6) {
		goto dh
	}
	dy = dx
di:
	if uint32(dy) < uint32(f5) {
		goto dj
	}
	f9 = dy
dk:
	if uint32(f8) < uint32(dv) {
		goto dl
	}
	kW = kV
dm:
	if uint32(f7) < uint32(dw) {
		goto dn
	}
	kX = kU
do:
	if uint32(f6) < uint32(dx) {
		goto dp
	}
	kY = kT
dq:
	if uint32(f5) < uint32(dy) {
		goto dr
	}
	dz = av
ds:
	ga = kS + 4
	if o&1073741820 != ga {
		av = av + 16
		dv = f9
		kR = dz
		kS = ga
		goto dc
	}
	if f4 == 0 {
		k6 = dz
		goto dt
	}
	kZ = f9
	k0 = dz
	k1 = ga
db:
	dA = k1<<2 + z + 4
	k2 = f4
	dB = kZ
	k3 = k0
du:
	gb = *(*int32)(unsafe.Add(a, uint32(dA)))
	if uint32(gb) < uint32(dB) {
		goto dv
	}
	gc = dA
dw:
	if uint32(dB) < uint32(gb) {
		goto dx
	}
	k4 = dB
dy:
	k5 = k2 + -1
	if k5 != 0 {
		dA = dA + 4
		k2 = k5
		dB = k4
		k3 = gc
		goto du
	}
	k6 = gc
dt:
	if 3 <= uint32(kQ) {
		goto dz
	}
	lf = z
	lg = 0
	lh = du
dA:
	li = lf
	dH = lg<<2 + z + 4
	b2 = lh
	lj = f4
dB:
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	t0 = base.B2i32(uint32(dI) < uint32(b2))
	if uint32(dI) < uint32(b2) {
		goto dC
	}
	lk = b2
dD:
	if uint32(dI) < uint32(b2) {
		goto dE
	}
	gf = li
dF:
	ll = lj + -1
	if ll != 0 {
		li = gf
		dH = dH + 4
		b2 = lk
		lj = ll
		goto dB
	}
	lm = gf
dG:
	t1 = *(*int32)(unsafe.Add(a, uint32(k6)))
	t2 = *(*int32)(unsafe.Add(a, uint32(lm)))
	gg = t2
	gh = t1
	iw = rP
	goto ab
dd:
	dw = f8
	goto de
df:
	dx = f7
	goto dg
dh:
	dy = f6
	goto di
dj:
	f9 = f5
	goto dk
dl:
	kW = kR
	goto dm
dn:
	kX = kW
	goto do
dp:
	kY = kX
	goto dq
dr:
	dz = kY
	goto ds
dv:
	gc = k3
	goto dw
dx:
	k4 = gb
	goto dy
dz:
	k7 = z
	aw = z + 16
	k8 = 0
	bY = du
dH:
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	k9 = aw + -4
	dD = *(*int32)(unsafe.Add(a, uint32(k9)))
	la = aw + -8
	dE = *(*int32)(unsafe.Add(a, uint32(la)))
	lb = aw + -12
	dF = *(*int32)(unsafe.Add(a, uint32(lb)))
	tW = base.B2i32(uint32(dF) < uint32(bY))
	if uint32(dF) < uint32(bY) {
		goto dI
	}
	bZ = bY
dJ:
	tX = base.B2i32(uint32(dE) < uint32(bZ))
	if uint32(dE) < uint32(bZ) {
		goto dK
	}
	b0 = bZ
dL:
	tY = base.B2i32(uint32(dD) < uint32(b0))
	if uint32(dD) < uint32(b0) {
		goto dM
	}
	b1 = b0
dN:
	tZ = base.B2i32(uint32(dC) < uint32(b1))
	if uint32(dC) < uint32(b1) {
		goto dO
	}
	gd = b1
dP:
	if uint32(dF) < uint32(bY) {
		goto dQ
	}
	lc = k7
dR:
	if uint32(dE) < uint32(bZ) {
		goto dS
	}
	ld = lc
dT:
	if uint32(dD) < uint32(b0) {
		goto dU
	}
	le = ld
dV:
	if uint32(dC) < uint32(b1) {
		goto dW
	}
	dG = le
dX:
	ge = k8 + 4
	if o&1073741820 != ge {
		k7 = dG
		aw = aw + 16
		k8 = ge
		bY = gd
		goto dH
	}
	if o&3 == 0 {
		lm = dG
		goto dG
	}
	lf = dG
	lg = ge
	lh = gd
	goto dA
dI:
	bZ = dF
	goto dJ
dK:
	b0 = dE
	goto dL
dM:
	b1 = dD
	goto dN
dO:
	gd = dC
	goto dP
dQ:
	lc = lb
	goto dR
dS:
	ld = la
	goto dT
dU:
	le = k9
	goto dV
dW:
	dG = aw
	goto dX
dC:
	lk = dI
	goto dD
dE:
	gf = dH
	goto dF
cq:
	gm = x
	gn = 0
dY:
	ls = 1
	lt = int32(uint32(gm) >> (uint(ls) % 32))
	lu = lt + gn
	lv = u + lu*24
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(lv)+20)))
	if t9 != ls {
		goto dZ
	}
	ua = *(*int32)(unsafe.Add(a, uint32(lv+16)))
	if uint32(ua) <= uint32(g) {
		b4 = lu
		goto d0
	}
dZ:
	b4 = gn
d0:
	lw = gm - lt
	if 1 < uint32(lw) {
		gm = lw
		gn = b4
		goto dY
	}
	lx = u + b4*24
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+20)))
	if ub == 0 {
		lD = p
		lE = e
		lF = c
		lG = g
		rF = S
		lH = L
		lI = N
		lJ = j
		lK = b4
		lL = D
		lM = k
		lN = E
		lO = l
		lP = F
		lQ = n
		lR = v
		lS = q
		lT = r
		lU = w
		lV = s
		lW = f
		lX = t
		lY = V
		lZ = Q
		l3 = G
		l4 = O
		l5 = W
		l6 = H
		l7 = I
		l8 = J
		l9 = P
		ma = i
		mb = u
		mc = Z
		md = x
		goto Y
	}
	dJ = 1
	ax = b4
	ay = lx
	goto g
cs:
	t7 = *(*int32)(unsafe.Add(a, uint32(lo+16)))
	if uint32(t7) < uint32(g) {
		goto d1
	}
	lp = gl
d2:
	b3 = lp
	goto ct
d1:
	lp = gk
	goto d2
cu:
	a0 = p
	a1 = e
	a2 = c
	a3 = g
	bM = S
	a4 = L
	a5 = 1
	a6 = N
	a7 = j
	a8 = b3
	a9 = D
	ba = k
	bb = E
	bc = l
	bd = F
	be = n
	bf = v
	bg = q
	bh = r
	bi = w
	bj = s
	bk = f
	bl = t
	bm = V
	bn = Q
	bo = G
	bp = O
	bq = W
	br = H
	bs = I
	bt = J
	bu = P
	bv = i
	bw = u
	bx = Z
	by = x
	goto b
cm:
	uc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gp = uc + 8
	gq = ly<<4 + -16
d3:
	lz = *(*int32)(unsafe.Add(a, uint32(gp)))
	lA = base.B2i32(lz == 0)
	if lz != 0 {
		dK = lA
		goto Z
	}
	if gq != 0 {
		gp = gp + 16
		gq = gq + -16
		goto d3
	}
	dK = lA
	goto Z
aa:
	if dK != 0 {
		goto n
	}
	a0 = p
	a1 = e
	a2 = c
	a3 = g
	bM = S
	a4 = L
	a5 = 1
	a6 = N
	a7 = j
	a8 = ax
	a9 = D
	ba = k
	bb = E
	bc = l
	bd = F
	be = n
	bf = v
	bg = q
	bh = r
	bi = w
	bj = s
	bk = f
	bl = t
	bm = V
	bn = Q
	bo = G
	bp = O
	bq = W
	br = H
	bs = I
	bt = J
	bu = P
	bv = i
	bw = u
	bx = Z
	by = x
	goto b
co:
	if dK != 0 {
		lD = p
		lE = e
		lF = c
		lG = g
		rF = S
		lH = L
		lI = N
		lJ = j
		lK = ax
		lL = D
		lM = k
		lN = E
		lO = l
		lP = F
		lQ = n
		lR = v
		lS = q
		lT = r
		lU = w
		lV = s
		lW = f
		lX = t
		lY = V
		lZ = Q
		l3 = G
		l4 = O
		l5 = W
		l6 = H
		l7 = I
		l8 = J
		l9 = P
		ma = i
		mb = u
		mc = Z
		md = x
		goto Y
	}
	goto n
ck:
	uf = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	gs = g
	gt = uf
	goto cl
W:
	aA = gy + dN*24
	if uint32(al) <= uint32(dN) {
		goto ai
	}
	mW = (al - dN) * 24
	if mW == 0 {
		goto ai
	}
	base.MemoryCopy(m, aA+24, aA, mW)
ai:
	*(*uint8)(unsafe.Add(a, uint32(aA)+20)) = uint8(gv)
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = mK
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = mP
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = mT
	*(*int64)(unsafe.Add(a, uint32(aA))) = rH
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = al + 1
	if uint32(al) < uint32(dR) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = al
	gz = gy + al*24
	mX = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	if mX == -1 {
		goto aj
	}
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+16))
	if mZ == 0 {
		goto d4
	}
	bB = mY
	m0 = mZ
d5:
	m1 = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if m1&7 != 0 {
		goto ak
	}
	gA = m1 + -8
	uo = *(*int32)(unsafe.Add(a, uint32(gA)))
	m2 = uo + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = m2
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = gA
	if m2 != 0 {
		goto ak
	}
	Fn244(m, d+432)
	a = m.M
ak:
	up = m.G0
	dW = up - 16
	m.G0 = dW
	m3 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if m4 == 0 {
		goto d6
	}
	m5 = m4
	aB = m3
d7:
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	m6 = 3
	if uq&m6 != m6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 16843009
	ur = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = 72340172838076673
	ce = ur ^ 3
	m7 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = m7 + -1
	if m7 != 0 {
		goto al
	}
	us = *(*int32)(unsafe.Add(a, uint32(ce)))
	if us == 0 {
		goto d8
	}
	ut = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	Fn1867(m, ut)
	a = m.M
d8:
	Fn1867(m, ce)
	a = m.M
al:
	m8 = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	if m8&7 != 0 {
		goto am
	}
	gB = m8 + -8
	uu = *(*int32)(unsafe.Add(a, uint32(gB)))
	m9 = uu + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = m9
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = gB
	if m9 != 0 {
		goto am
	}
	Fn244(m, dW+12)
	a = m.M
am:
	na = m5 + -1
	if na != 0 {
		m5 = na
		aB = aB + 16
		goto d7
	}
d6:
	uv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uv == 0 {
		goto d9
	}
	Fn1867(m, m3)
	a = m.M
d9:
	m.G0 = dW + 16
	nb = m0 + -1
	if nb != 0 {
		bB = bB + 16
		m0 = nb
		goto d5
	}
d4:
	if mX != 0 {
		Fn1868(m, mY)
		a = m.M
	}
aj:
	if gv == 0 {
		gJ = dS
		gK = dT
		gL = dU
		goto ea
	}
	if dU == 0 {
		goto eb
	}
	cg = dS
	ch = dT
an:
	nq = dU + 1
	if uint32(dR) <= uint32(nq) {
		goto ce
	}
	gJ = cg
	gK = ch
	gL = nq
ea:
	if base.B2i32(cd == dO) == 0 {
		p = b5
		e = bz
		c = d
		L = mL
		N = dO
		j = b6
		D = mM
		k = b7
		E = mN
		l = b8
		F = mO
		n = b9
		v = dP
		q = bA
		r = ca
		w = cb
		s = dQ
		f = aa
		t = cc
		V = dR
		G = cd + 1
		O = mQ
		W = gu
		H = mR
		I = gJ
		J = gK
		P = gL
		goto b4
	}
	goto cg
ec:
	un = *(*int32)(unsafe.Add(a, uint32(d)+412))
	gy = un
	goto W
ch:
	gx = mV
	goto ci
cj:
	um = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(dV))) = gx
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = um
	m.G0 = az + 16
	goto ec
eb:
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = bz
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = nc
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = gu
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = bA
	Fn699(m, d+16, d+392)
	a = m.M
	uw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uw != 1 {
		dZ = nc
		d0 = 4
		goto p
	}
	ux = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = Fn1865(m, 16)
	a = m.M
	if cf == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ux
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = cf
	nd = 4
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = nd
	ne = 1
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = ne
	wF = *(*int64)(unsafe.Add(a, uint32(d)+400))
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(d)+392))
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = wG
	Fn699(m, d+8, d+432)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uy != ne {
		dZ = nd
		d0 = cf
		goto p
	}
	uz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nf = 4
	dX = nf
	gC = 1
	gD = nf
	ng = uz
	nh = cf
ed:
	if gC != dX {
		nn = dX
		gI = nh
		goto ao
	}
	dY = d + 420
	ni = 1
	nj = 4
	uA = m.G0
	aC = uA - 16
	m.G0 = aC
	gE = ni + dX
	if uint32(ni) <= uint32(gE) {
		goto ee
	}
	nk = 0
	Fn27(m, nk, nk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if dS == 0 {
		cg = dZ
		ch = d0
		goto an
	}
	Fn1868(m, dT)
	a = m.M
	cg = dZ
	ch = d0
	goto an
ef:
	uK = *(*int32)(unsafe.Add(a, uint32(d)+424))
	uL = *(*int32)(unsafe.Add(a, uint32(d)+420))
	dZ = uL
	d0 = uK
	goto p
ao:
	*(*int32)(unsafe.Add(a, uint32(gI+gD))) = ng
	no = 1
	np = gC + no
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = np
	Fn699(m, d, d+432)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uJ&no != 0 {
		dX = nn
		gC = np
		gD = gD + 4
		ng = uI
		nh = gI
		goto ed
	}
	goto ef
eg:
	uG = *(*int32)(unsafe.Add(a, uint32(d)+420))
	uH = *(*int32)(unsafe.Add(a, uint32(d)+424))
	nn = uG
	gI = uH
	goto ao
ee:
	gF = 4
	nl = *(*int32)(unsafe.Add(a, uint32(dY)))
	uB = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	nm = nl << 1
	if uint32(gE) < uint32(nm) {
		goto eh
	}
	gG = gE
ei:
	if uint32(gG) < uint32(gF) {
		goto ej
	}
	gH = gG
ek:
	Fn433(m, aC+gF, nl, uB, gH, nj, nj)
	a = m.M
	uC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if uC != 1 {
		goto el
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	uE = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn27(m, uD, uE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	gG = nm
	goto ei
ej:
	gH = gF
	goto ek
el:
	uF = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(dY))) = gH
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = uF
	m.G0 = aC + 16
	goto eg
cf:
	ns = aD & 3
	nt = 0
	if uint32(aD) < 4 {
		ny = nt
		nz = nt
		goto em
	}
	nu = 0
	nv = nu
	bC = A
	nw = nu
en:
	uM = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	uN = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	nx = 4
	uO = *(*int32)(unsafe.Add(a, uint32(bC+nx)))
	uP = *(*int32)(unsafe.Add(a, uint32(bC)))
	gM = uM + (uN + (uO + (uP + nw)))
	gN = nv + nx
	if aD&-4 != gN {
		nv = gN
		bC = bC + 16
		nw = gM
		goto en
	}
	if ns == 0 {
		nE = gM
		goto eo
	}
	ny = gN
	nz = gM
em:
	gO = A + ny<<2
	nA = nz
	nB = ns
ep:
	uQ = *(*int32)(unsafe.Add(a, uint32(gO)))
	nC = uQ + nA
	nD = nB + -1
	if nD != 0 {
		gO = gO + 4
		nA = nC
		nB = nD
		goto ep
	}
	nE = nC
eo:
	rQ = base.F64_div(base.F64_convert_i32_u(nE), base.F64_convert_i32_u(aD))
	if aD == 1 {
		nF = *(*int32)(unsafe.Add(a, uint32(A)))
		eg = nF
		eh = nF
		ix = rQ
		goto U
	}
	nG = 1073741823
	ci = aD + nG
	nH = 3
	gP = ci & nH
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	nI = ci&nG + -1
	if uint32(nI) < uint32(nH) {
		nR = A
		nS = d1
		nT = 0
		goto eq
	}
	nJ = A
	d2 = d1
	aE = A + 16
	nK = 0
er:
	gQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	nL = aE + -4
	gR = *(*int32)(unsafe.Add(a, uint32(nL)))
	nM = aE + -8
	gS = *(*int32)(unsafe.Add(a, uint32(nM)))
	nN = aE + -12
	gT = *(*int32)(unsafe.Add(a, uint32(nN)))
	if uint32(d2) < uint32(gT) {
		goto es
	}
	d3 = d2
et:
	if uint32(d3) < uint32(gS) {
		goto eu
	}
	d4 = d3
ev:
	if uint32(d4) < uint32(gR) {
		goto ew
	}
	d5 = d4
ex:
	if uint32(d5) < uint32(gQ) {
		goto ey
	}
	gU = d5
ez:
	if uint32(gT) < uint32(d2) {
		goto eA
	}
	nO = nN
eB:
	if uint32(gS) < uint32(d3) {
		goto eC
	}
	nP = nM
eD:
	if uint32(gR) < uint32(d4) {
		goto eE
	}
	nQ = nL
eF:
	if uint32(gQ) < uint32(d5) {
		goto eG
	}
	d6 = aE
eH:
	gV = nK + 4
	if ci&1073741820 != gV {
		nJ = d6
		d2 = gU
		aE = aE + 16
		nK = gV
		goto er
	}
	if gP == 0 {
		nY = d6
		goto eI
	}
	nR = d6
	nS = gU
	nT = gV
eq:
	nU = nR
	d7 = nS
	d8 = nT<<2 + A + 4
	nV = gP
eJ:
	gW = *(*int32)(unsafe.Add(a, uint32(d8)))
	if uint32(gW) < uint32(d7) {
		goto eK
	}
	gX = d8
eL:
	if uint32(d7) < uint32(gW) {
		goto eM
	}
	nW = d7
eN:
	nX = nV + -1
	if nX != 0 {
		nU = gX
		d7 = nW
		d8 = d8 + 4
		nV = nX
		goto eJ
	}
	nY = gX
eI:
	if 3 <= uint32(nI) {
		goto eO
	}
	n7 = d1
	n8 = A
	n9 = 0
eP:
	ee = n9<<2 + A + 4
	cn = n7
	oa = gP
	ob = n8
eQ:
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	uV = base.B2i32(uint32(ef) < uint32(cn))
	if uint32(ef) < uint32(cn) {
		goto eR
	}
	oc = cn
eS:
	if uint32(ef) < uint32(cn) {
		goto eT
	}
	g0 = ob
eU:
	od = oa + -1
	if od != 0 {
		ee = ee + 4
		cn = oc
		oa = od
		ob = g0
		goto eQ
	}
	oe = g0
eV:
	uW = *(*int32)(unsafe.Add(a, uint32(nY)))
	uX = *(*int32)(unsafe.Add(a, uint32(oe)))
	eg = uX
	eh = uW
	ix = rQ
	goto U
es:
	d3 = gT
	goto et
eu:
	d4 = gS
	goto ev
ew:
	d5 = gR
	goto ex
ey:
	gU = gQ
	goto ez
eA:
	nO = nJ
	goto eB
eC:
	nP = nO
	goto eD
eE:
	nQ = nP
	goto eF
eG:
	d6 = nQ
	goto eH
eK:
	gX = nU
	goto eL
eM:
	nW = gW
	goto eN
eO:
	aF = A + 16
	cj = d1
	nZ = A
	n0 = 0
eW:
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	n1 = aF + -4
	ea = *(*int32)(unsafe.Add(a, uint32(n1)))
	n2 = aF + -8
	eb = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = aF + -12
	ec = *(*int32)(unsafe.Add(a, uint32(n3)))
	uR = base.B2i32(uint32(ec) < uint32(cj))
	if uint32(ec) < uint32(cj) {
		goto eX
	}
	ck = cj
eY:
	uS = base.B2i32(uint32(eb) < uint32(ck))
	if uint32(eb) < uint32(ck) {
		goto eZ
	}
	cl = ck
e0:
	uT = base.B2i32(uint32(ea) < uint32(cl))
	if uint32(ea) < uint32(cl) {
		goto e1
	}
	cm = cl
e2:
	uU = base.B2i32(uint32(d9) < uint32(cm))
	if uint32(d9) < uint32(cm) {
		goto e3
	}
	gY = cm
e4:
	if uint32(ec) < uint32(cj) {
		goto e5
	}
	n4 = nZ
e6:
	if uint32(eb) < uint32(ck) {
		goto e7
	}
	n5 = n4
e8:
	if uint32(ea) < uint32(cl) {
		goto e9
	}
	n6 = n5
fa:
	if uint32(d9) < uint32(cm) {
		goto fb
	}
	ed = n6
fc:
	gZ = n0 + 4
	if ci&1073741820 != gZ {
		aF = aF + 16
		cj = gY
		nZ = ed
		n0 = gZ
		goto eW
	}
	if ci&3 == 0 {
		oe = ed
		goto eV
	}
	n7 = gY
	n8 = ed
	n9 = gZ
	goto eP
eX:
	ck = ec
	goto eY
eZ:
	cl = eb
	goto e0
e1:
	cm = ea
	goto e2
e3:
	gY = d9
	goto e4
e5:
	n4 = n3
	goto e6
e7:
	n5 = n2
	goto e8
e9:
	n6 = n1
	goto fa
fb:
	ed = aF
	goto fc
eR:
	oc = ef
	goto eS
eT:
	g0 = ee
	goto eU
bR:
	K = *(*int32)(unsafe.Add(a, uint32(ab)+384))
	oo = aG & 3
	op = 0
	if uint32(aG) < 4 {
		ou = op
		ov = op
		goto fd
	}
	oq = 0
	or = oq
	bD = K
	os = oq
fe:
	u3 = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	u4 = *(*int32)(unsafe.Add(a, uint32(bD+8)))
	ot = 4
	u5 = *(*int32)(unsafe.Add(a, uint32(bD+ot)))
	u6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	hf = u3 + (u4 + (u5 + (u6 + os)))
	hg = or + ot
	if aG&-4 != hg {
		or = hg
		bD = bD + 16
		os = hf
		goto fe
	}
	if oo == 0 {
		oA = hf
		goto ff
	}
	ou = hg
	ov = hf
fd:
	hh = K + ou<<2
	ow = ov
	ox = oo
fg:
	u7 = *(*int32)(unsafe.Add(a, uint32(hh)))
	oy = u7 + ow
	oz = ox + -1
	if oz != 0 {
		hh = hh + 4
		ow = oy
		ox = oz
		goto fg
	}
	oA = oy
ff:
	rR = base.F64_div(base.F64_convert_i32_u(oA), base.F64_convert_i32_u(aG))
	if aG == 1 {
		oB = *(*int32)(unsafe.Add(a, uint32(K)))
		ey = oB
		ez = oB
		iy = rR
		goto P
	}
	oC = 1073741823
	co = aG + oC
	oD = 3
	hi = co & oD
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	oE = co&oC + -1
	if uint32(oE) < uint32(oD) {
		oN = K
		oO = ej
		oP = 0
		goto fh
	}
	oF = K
	ek = ej
	aH = K + 16
	oG = 0
fi:
	hj = *(*int32)(unsafe.Add(a, uint32(aH)))
	oH = aH + -4
	hk = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = aH + -8
	hl = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = aH + -12
	hm = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if uint32(ek) < uint32(hm) {
		goto fj
	}
	el = ek
fk:
	if uint32(el) < uint32(hl) {
		goto fl
	}
	em = el
fm:
	if uint32(em) < uint32(hk) {
		goto fn
	}
	en = em
fo:
	if uint32(en) < uint32(hj) {
		goto fp
	}
	hn = en
fq:
	if uint32(hm) < uint32(ek) {
		goto fr
	}
	oK = oJ
fs:
	if uint32(hl) < uint32(el) {
		goto ft
	}
	oL = oI
fu:
	if uint32(hk) < uint32(em) {
		goto fv
	}
	oM = oH
fw:
	if uint32(hj) < uint32(en) {
		goto fx
	}
	eo = aH
fy:
	ho = oG + 4
	if co&1073741820 != ho {
		oF = eo
		ek = hn
		aH = aH + 16
		oG = ho
		goto fi
	}
	if hi == 0 {
		oU = eo
		goto fz
	}
	oN = eo
	oO = hn
	oP = ho
fh:
	oQ = oN
	ep = oO
	eq = oP<<2 + K + 4
	oR = hi
fA:
	hp = *(*int32)(unsafe.Add(a, uint32(eq)))
	if uint32(hp) < uint32(ep) {
		goto fB
	}
	hq = eq
fC:
	if uint32(ep) < uint32(hp) {
		goto fD
	}
	oS = ep
fE:
	oT = oR + -1
	if oT != 0 {
		oQ = hq
		ep = oS
		eq = eq + 4
		oR = oT
		goto fA
	}
	oU = hq
fz:
	if 3 <= uint32(oE) {
		goto fF
	}
	o3 = ej
	o4 = K
	o5 = 0
fG:
	ew = o5<<2 + K + 4
	ct = o3
	o6 = hi
	o7 = o4
fH:
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	vc = base.B2i32(uint32(ex) < uint32(ct))
	if uint32(ex) < uint32(ct) {
		goto fI
	}
	o8 = ct
fJ:
	if uint32(ex) < uint32(ct) {
		goto fK
	}
	ht = o7
fL:
	o9 = o6 + -1
	if o9 != 0 {
		ew = ew + 4
		ct = o8
		o6 = o9
		o7 = ht
		goto fH
	}
	pa = ht
fM:
	vd = *(*int32)(unsafe.Add(a, uint32(oU)))
	ve = *(*int32)(unsafe.Add(a, uint32(pa)))
	ey = ve
	ez = vd
	iy = rR
	goto P
fj:
	el = hm
	goto fk
fl:
	em = hl
	goto fm
fn:
	en = hk
	goto fo
fp:
	hn = hj
	goto fq
fr:
	oK = oF
	goto fs
ft:
	oL = oK
	goto fu
fv:
	oM = oL
	goto fw
fx:
	eo = oM
	goto fy
fB:
	hq = oQ
	goto fC
fD:
	oS = hp
	goto fE
fF:
	aI = K + 16
	cp = ej
	oV = K
	oW = 0
fN:
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	oX = aI + -4
	es = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = aI + -8
	et = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = aI + -12
	eu = *(*int32)(unsafe.Add(a, uint32(oZ)))
	u8 = base.B2i32(uint32(eu) < uint32(cp))
	if uint32(eu) < uint32(cp) {
		goto fO
	}
	cq = cp
fP:
	u9 = base.B2i32(uint32(et) < uint32(cq))
	if uint32(et) < uint32(cq) {
		goto fQ
	}
	cr = cq
fR:
	va = base.B2i32(uint32(es) < uint32(cr))
	if uint32(es) < uint32(cr) {
		goto fS
	}
	cs = cr
fT:
	vb = base.B2i32(uint32(er) < uint32(cs))
	if uint32(er) < uint32(cs) {
		goto fU
	}
	hr = cs
fV:
	if uint32(eu) < uint32(cp) {
		goto fW
	}
	o0 = oV
fX:
	if uint32(et) < uint32(cq) {
		goto fY
	}
	o1 = o0
fZ:
	if uint32(es) < uint32(cr) {
		goto f0
	}
	o2 = o1
f1:
	if uint32(er) < uint32(cs) {
		goto f2
	}
	ev = o2
f3:
	hs = oW + 4
	if co&1073741820 != hs {
		aI = aI + 16
		cp = hr
		oV = ev
		oW = hs
		goto fN
	}
	if co&3 == 0 {
		pa = ev
		goto fM
	}
	o3 = hr
	o4 = ev
	o5 = hs
	goto fG
fO:
	cq = eu
	goto fP
fQ:
	cr = et
	goto fR
fS:
	cs = es
	goto fT
fU:
	hr = er
	goto fV
fW:
	o0 = oZ
	goto fX
fY:
	o1 = oY
	goto fZ
f0:
	o2 = oX
	goto f1
f2:
	ev = aI
	goto f3
fI:
	o8 = ex
	goto fJ
fK:
	ht = ew
	goto fL
bQ:
	id = eA
	bF = eB
	ac = R
	qM = eC
	qN = 0
	an = pr
	qO = eG
	qP = eL
	qQ = aJ
	qR = eM
	qS = eN
	qT = pt
	ie = pq
	goto C
bG:
	px = *(*int32)(unsafe.Add(a, uint32(c)+412))
	py = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if py == 0 {
		goto f4
	}
	hy = 0
f5:
	hz = px + hy*24
	pz = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(hz)+16))
	if pA == 0 {
		goto f6
	}
	hA = 0
f7:
	eT = pz + hA<<4
	pB = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if pB&7 != 0 {
		goto ap
	}
	hB = pB + -8
	vw = *(*int32)(unsafe.Add(a, uint32(hB)))
	pC = vw + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = pC
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = hB
	if pC != 0 {
		goto ap
	}
	Fn244(m, c+432)
	a = m.M
ap:
	pD = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if pE == 0 {
		goto f8
	}
	aK = pD
	pF = pE
f9:
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	pG = 3
	if vx&pG != pG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 16843009
	vy = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = 72340172838076673
	cE = vy ^ 3
	pH = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = pH + -1
	if pH != 0 {
		goto aq
	}
	vz = *(*int32)(unsafe.Add(a, uint32(cE)))
	if vz != 0 {
		vA = *(*int32)(unsafe.Add(a, uint32(cE+4)))
		Fn1868(m, vA)
		a = m.M
	}
	Fn1868(m, cE)
	a = m.M
aq:
	pI = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if pI&7 != 0 {
		goto ar
	}
	hC = pI + -8
	vB = *(*int32)(unsafe.Add(a, uint32(hC)))
	pJ = vB + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = pJ
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = hC
	if pJ != 0 {
		goto ar
	}
	Fn244(m, c+432)
	a = m.M
ar:
	pK = pF + -1
	if pK != 0 {
		aK = aK + 16
		pF = pK
		goto f9
	}
f8:
	vC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if vC != 0 {
		Fn1868(m, pD)
		a = m.M
	}
	pL = hA + 1
	if pL != pA {
		hA = pL
		goto f7
	}
f6:
	vD = *(*int32)(unsafe.Add(a, uint32(hz)+8))
	if vD != 0 {
		Fn1868(m, pz)
		a = m.M
	}
	pM = hy + 1
	if pM != py {
		hy = pM
		goto f5
	}
f4:
	vE = *(*int32)(unsafe.Add(a, uint32(c)+408))
	if vE != 0 {
		Fn1868(m, px)
		a = m.M
	}
	if f == 0 {
		cF = p
		cG = e
		X = c
		cH = cu
		cI = cv
		cJ = j
		c8 = c7
		cK = eS
		cL = k
		cM = l
		cN = n
		cO = q
		cP = r
		cQ = cB
		cR = cw
		cS = t
		cT = cx
		cU = cy
		cV = cz
		cW = cA
		cX = 4
		cY = cC
		cZ = eR
		c0 = cD
		goto e
	}
	Fn1868(m, s)
	a = m.M
	hD = p
	hE = e
	hF = c
	hG = cu
	hH = cv
	hI = j
	iv = c7
	hJ = eS
	hK = k
	hL = l
	hM = n
	eU = v
	hN = q
	hO = r
	hP = cB
	hQ = w
	hR = f
	hS = cw
	hT = t
	hU = cx
	hV = cy
	hW = cz
	hX = cA
	hY = 4
	hZ = cC
	h0 = eR
	h1 = cD
	goto j
bx:
	*(*uint16)(unsafe.Add(a, uint32(h)+141)) = uint16(e0)
	vK = int32(uint32(e0) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(h+143))) = uint8(vK)
	*(*int32)(unsafe.Add(a, uint32(h)+164)) = eZ
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = qn
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = h5
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = h7
	*(*uint8)(unsafe.Add(a, uint32(h)+140)) = uint8(h6)
	*(*int32)(unsafe.Add(a, uint32(h)+136)) = ql
	*(*int32)(unsafe.Add(a, uint32(h)+132)) = qj
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = qk
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = rO
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = base.I64_extend_i32_u(h8)<<32 | base.I64_extend_i32_u(h4)
	qp = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	qq = *(*int32)(unsafe.Add(a, uint32(eY)+28))
	if qq == 0 {
		goto ga
	}
	bE = qp
	qr = qq
gb:
	qs = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	if qs&7 != 0 {
		goto as
	}
	h9 = qs + -8
	vL = *(*int32)(unsafe.Add(a, uint32(h9)))
	qt = vL + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = qt
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = h9
	if qt != 0 {
		goto as
	}
	Fn244(m, h+184)
	a = m.M
as:
	vM = m.G0
	e1 = vM - 16
	m.G0 = e1
	qu = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if qv == 0 {
		goto gc
	}
	qw = qv
	aL = qu
gd:
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	qx = 3
	if vN&qx != qx {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 16843009
	vO = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = 72340172838076673
	c2 = vO ^ 3
	qy = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = qy + -1
	if qy != 0 {
		goto at
	}
	vP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if vP == 0 {
		goto ge
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	Fn1867(m, vQ)
	a = m.M
ge:
	Fn1867(m, c2)
	a = m.M
at:
	qz = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if qz&7 != 0 {
		goto au
	}
	ia = qz + -8
	vR = *(*int32)(unsafe.Add(a, uint32(ia)))
	qA = vR + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = qA
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = ia
	if qA != 0 {
		goto au
	}
	Fn244(m, e1+12)
	a = m.M
au:
	qB = qw + -1
	if qB != 0 {
		qw = qB
		aL = aL + 16
		goto gd
	}
gc:
	vS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if vS == 0 {
		goto gf
	}
	Fn1867(m, qu)
	a = m.M
gf:
	m.G0 = e1 + 16
	qC = qr + -1
	if qC != 0 {
		bE = bE + 16
		qr = qC
		goto gb
	}
ga:
	qD = h + 128
	ib = h + 152
	vT = *(*int32)(unsafe.Add(a, uint32(c1)))
	if vT != 0 {
		Fn1868(m, qp)
		a = m.M
	}
	vU = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = vU
	wH = *(*int64)(unsafe.Add(a, uint32(qD)))
	*(*int64)(unsafe.Add(a, uint32(c1))) = wH
	vV = m.G0
	e2 = vV - 16
	m.G0 = e2
	qE = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	qF = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	if qF == 0 {
		goto gg
	}
	qG = qF
	aM = qE
gh:
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	qH = 3
	if vW&qH != qH {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 16843009
	vX = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = 72340172838076673
	c3 = vX ^ 3
	qI = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = qI + -1
	if qI != 0 {
		goto av
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if vY == 0 {
		goto gi
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	Fn1867(m, vZ)
	a = m.M
gi:
	Fn1867(m, c3)
	a = m.M
av:
	qJ = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	if qJ&7 != 0 {
		goto aw
	}
	ic = qJ + -8
	v0 = *(*int32)(unsafe.Add(a, uint32(ic)))
	qK = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = qK
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = ic
	if qK != 0 {
		goto aw
	}
	Fn244(m, e2+12)
	a = m.M
aw:
	qL = qG + -1
	if qL != 0 {
		qG = qL
		aM = aM + 16
		goto gh
	}
gg:
	v1 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if v1 == 0 {
		goto gj
	}
	Fn1867(m, qE)
	a = m.M
gj:
	m.G0 = e2 + 16
	aP = h3
	bH = h
	bI = 1
	bJ = eZ
	goto a
bi:
	qW = an + 24
	qX = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if qX == -1 {
		ig = 0
		ih = qV
		ii = qU
		c4 = qW
		goto D
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	v3 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ig = v3
	ih = qX
	ii = v2
	c4 = qW
	goto D
bv:
	if B == 0 {
		goto a6
	}
	wp = 27503
	*(*uint16)(unsafe.Add(a, uint32(B)+13)) = uint16(wp)
	wq = 9
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(wq)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(B))) = 4294967297
	iq = B + 8
	goto bw
}
func Fn830(m *base.Module, l0 int32) {
	a := m.M
	var dp, ii, b, ij, ik, il, im, dq, dr, in, io, ip, iq, ir, ds, aP int32
	var is, it, dt, du, iu, dv, ar, bL, dw, r, dx, aQ, aR, aS, dy, as int32
	var o, p, dz, bM, q, aT, aU, aV, dA, iv, iw, bN, ix, bO, dB, dC int32
	var iy, aW, bP, dD, iz, bQ, iA, bR, iB, bS, at, aX, iC, dE, au, iD int32
	var iE, iF, X, dF, dG, iG, iH, bT, iI, iJ, bU, bV, bW, iK, E, u int32
	var F, iL, dH, Y, dI, av, iM, dJ, dK, iN, iO, dL, dM, dN, dO, dP int32
	var iP, iQ, Z, iR, v, dQ, dR, iS, dS, dT, bX, dU, dV, iT, dW, iU int32
	var dX, dY, bY, dZ, d0, iV, iW, iX, iY, d1, d2, bZ, iZ, z, d3, d4 int32
	var G, aw, d5, aY, aZ, d6, d7, b0, d8, ax, a0, a1, d9, ea, b1, aa int32
	var eb, ec, ed, ee, ef, eg, i0, i1, ab, eh, i2, b2, H, ei, ej, b3 int32
	var i3, ek, i4, el, i5, a2, i6, em, en, eo, c, i7, ep, ay, a3, eq int32
	var i8, er, i9, es, ja, et, jb, jc, a4, eu, jd, ev, ew, ex, a5, ey int32
	var ez, b4, je, eA, eB, jf, eC, eD, b5, eE, eF, b6, jg, eG, eH, jh int32
	var ji, b7, eI, b8, b9, eJ, eK, eL, jj, eM, eN, A, eO, eP, jk, eQ int32
	var ca, jl, az, eR, jm, jn, eS, jo, ac, jp, jq, eT, B, eU, eV, jr int32
	var eW, cb, js, aA, eX, jt, ju, eY, jv, jw, cc, a6, eZ, jx, jy, a7 int32
	var jz, e0, e1, cd, ce, cf, jA, e2, a8, a9, ba, e3, e4, jB, e5, ad int32
	var aB, e6, bb, cg, e7, ae, e8, jC, bc, e9, jD, I, ch, fa, ci, fb int32
	var jE, fc, cj, ck, jF, jG, jH, jI, jJ, jK, jL, bd, cl, be, fd, cm int32
	var cn, co, cp, fe, jM, ff, aC, af, fg, jN, bf, fh, jO, J, cq, fi int32
	var cr, fj, jP, fk, cs, ct, jQ, jR, jS, jT, jU, bg, fl, jV, cu, jW int32
	var jX, fm, jY, w, fn, jZ, fo, bh, j0, fp, f, j1, aD, j2, bi, fq int32
	var j3, ag, fr, fs, ft, fu, cv, fv, j4, bj, fw, cw, cx, cy, j5, j6 int32
	var fx, j7, j8, cz, fy, fz, fA, j9, aE, fB, aF, cA, C, cB, ka, fC int32
	var kb, kc, fD, fE, kd, ke, kf, bk, kg, K, cC, fF, kh, fG, cD, ki int32
	var kj, kk, kl, km, cE, fH, kn, fI, ko, fJ, cF, fK, g, kp, aG, kq int32
	var bl, fL, kr, ah, fM, fN, fO, fP, cG, fQ, ks, bm, fR, cH, cI, cJ int32
	var kt, ku, fS, kv, kw, cK, fT, fU, fV, kx, aH, ai, bn, fW, ky, fX int32
	var bo, fY, cL, kz, fZ, kA, kB, kC, kD, bp, f0, kE, f1, f2, f3, bq int32
	var f4, f5, cM, kF, f6, f7, kG, f8, kH, br, kI, f9, ga, gb, d, kJ int32
	var gc, aI, bs, gd, kK, ge, kL, gf, kM, gg, gh, gi, kN, cN, gj, gk int32
	var cO, kO, gl, gm, kP, aj, kQ, kR, kS, ak, kT, kU, gn, kV, kW, cP int32
	var L, gp, kX, al, kY, s, kZ, k0, gq, k1, gr, k2, gs, k3, k4, k5 int32
	var N, k6, h, k7, k8, gt, k9, gu, la, lb, lc, ld, gv, le, lf, i int32
	var cQ, gw, lg, lh, li, O, lj, lk, ll, lm, ln, lo, gx, gy, bt, gz int32
	var lp, lq, gA, lr, ls, gB, gC, cR, gD, gE, lt, lu, lv, am, lw, lx int32
	var ly, lz, gF, lA, j, cS, gG, lB, lC, lD, P, lE, lF, lG, lH, lI int32
	var lJ, gH, gI, bu, gJ, lK, lL, gK, lM, lN, gL, gM, cT, gN, gO, lO int32
	var lP, lQ, Q, lR, lS, lT, lU, gP, lV, lW, bv, lX, bw, lY, y, gQ int32
	var cU, gR, bx, cV, gS, gT, by, lZ, l1, gU, l2, cW, cX, gV, bz, gW int32
	var l3, l4, gX, l5, gY, l6, cY, l7, l8, R, cZ, gZ, l9, g0, c0, g1 int32
	var ma, mb, mc, md, me, D, mf, mg, g2, g3, g4, c1, mh, mi, mj, c2 int32
	var mk, g5, ml, bA, mm, bB, an, mn, mo, g6, ao, mp, mq, g7, ap, g8 int32
	var mr, c3, S, g9, ms, c4, T, ha, mt, aq, mu, t, mv, mw, hb, mx int32
	var hc, my, hd, mz, mA, mB, U, mC, k, mD, mE, he, mF, hf, mG, mH int32
	var mI, mJ, hg, mK, mL, mM, l, c5, hh, mN, mO, mP, V, mQ, mR, mS int32
	var mT, mU, mV, hi, hj, bC, hk, mW, mX, hl, mY, mZ, hm, hn, c6, ho int32
	var hp, m0, m1, m2, m3, m4, n, c7, hq, m5, m6, m7, W, m8, m9, na int32
	var nb, nc, nd, hr, hs, bD, ht, ne, nf, hu, ng, nh, hv, hw, c8, hx int32
	var hy, ni, nj, nk, nl, nm, aJ, hz, nn, no, np, bE, hA, nq, hB, hC int32
	var hD, bF, hE, hF, c9, nr, hG, hH, ns, hI, hJ, da, hK, hL, db, nt int32
	var hM, hN, nu int32
	var hO, x, e, hP, hQ, nv, nw, nx, ny, nz, nA, nB, hR, hS, hT, hU int64
	var hV, aK, nC, hW, nD, nE, nF, hX, nG, hY, nH, nI, dc, nJ, nK, hZ int64
	var h0, nL, dd, nM, nN, nO, de, nP, nQ, nR, nS, nT, df, bG, nU, nV int64
	var nW, nX, nY, nZ, h1, n0, h2, n1, n2, dg, n3, n4, h3, n5, n6, n7 int64
	var n8, n9, oa, ob, oc, h4, od, aL, dh, bH, h5, di, oe, of, h6, og int64
	var aM, dj, bI, h7, dk, oh, oi, h8, oj, ok, h9, ol, om, on, oo, op int64
	var oq, or, os, ot, ou, ov, ia, ib, ow, ox, oy, oz, ic, oA, aN, dl int64
	var bJ, id, dm, oB, oC, ie, oD, aO, dn, bK, ig, do, oE, oF, ih, oG int64
	var oH int64
	_, _, _, _, _, _, _, _ = kQ, kT, kZ, k7, mn, mp, mv, mD
	dp = 0
	ii = m.G0
	b = ii - 640
	m.G0 = b
	ij = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ij == 3 {
		goto D
	}
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	switch ik {
	default:
	case 2:
		goto ar
	case 3:
		goto D
	}
	il = 0
	im = 2
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(im)
	dq = Fn1864(m, 8192)
	a = m.M
	if dq == il {
		goto as
	}
	dr = 0
	*(*int64)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = 8192
	*(*int32)(unsafe.Add(a, _consts[11])) = dq
	in = 3
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(in)
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(dr)
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(dr)
D:
	io = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if io == 3 {
		goto E
	}
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	switch ip {
	default:
	case 2:
		goto at
	case 3:
		goto E
	}
	iq = 0
	ir = 2
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(ir)
	ds = Fn1864(m, 1024)
	a = m.M
	if ds == iq {
		goto au
	}
	aP = 0
	is = 3
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(is)
	*(*int32)(unsafe.Add(a, _consts[15])) = ds
	*(*int64)(unsafe.Add(a, _consts[16])) = 4398046511104
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aP)
	*(*int32)(unsafe.Add(a, _consts[19])) = aP
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(aP)
	*(*int32)(unsafe.Add(a, _consts[21])) = aP
E:
	it = 0
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	du = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1136520
	iu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(iu)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 17179869184
	dv = -1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	*(*uint8)(unsafe.Add(a, uint32(b)+504)) = uint8(dt)
	if dt == du {
		goto av
	}
	ar = b + 288
	bL = b + 400
	dw = b + 484
	r = b + 168
	dx = b + 416
	hO = *(*int64)(unsafe.Add(a, _consts[22]))
	aQ = b + 216
	aR = dp
	aS = dp
p:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 4294967296
	Fn1602(m, b+384, 1136608, 10, b+328)
	a = m.M
	as = b + 504
	o = *(*int32)(unsafe.Add(a, uint32(b)+332))
	p = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if p == dy {
		goto F
	}
	dz = p + -7
	if uint32(p) < uint32(dz) {
		goto aw
	}
	bM = dz
ax:
	q = 0
ay:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
	aU = base.I32_extend8_s(aT)
	if aU < 0 {
		goto az
	}
	if ((o+3)&-4-o-q)&3 != 0 {
		goto aA
	}
	if uint32(bM) <= uint32(q) {
		at = q
		goto G
	}
	aV = q
aB:
	dA = o + aV
	iv = *(*int32)(unsafe.Add(a, uint32(dA+4)))
	iw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if (iv|iw)&-2139062144 != 0 {
		at = aV
		goto G
	}
	bN = aV + 8
	if uint32(bN) < uint32(bM) {
		aV = bN
		goto aB
	}
	at = bN
G:
	if uint32(p) <= uint32(at) {
		au = at
		goto l
	}
	aX = at
aC:
	iC = int32(*(*int8)(unsafe.Add(a, uint32(o+aX))))
	if iC < 0 {
		au = aX
		goto l
	}
	dE = aX + 1
	if p != dE {
		aX = dE
		goto aC
	}
F:
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
aD:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if iD != 0 {
		goto aE
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	X = p
	dF = iE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = X
	dG = 255
	if dF&dG == dG {
		goto aG
	}
aH:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+384))
	bU = base.I32_wrap_i64(int64(uint64(hP) >> 32))
	bV = base.I32_wrap_i64(hP)
	bW = -1
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if iK == 0 {
		E = bU
		u = bV
		F = bW
		goto H
	}
	Fn1868(m, o)
	a = m.M
	E = bU
	u = bV
	F = bW
H:
	switch F + 2 {
	case 0:
		goto q
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = u
	iL = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+420)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4294967296
	Fn540(m, b+328, b+384)
	a = m.M
	nv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if nv == -1 {
		goto I
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nB
	dH = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if uint32(Y) <= uint32(dH) {
		goto aK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+396))
	av = dH
aL:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(dI+av))))
	dJ = iM + -9
	if 23 < uint32(dJ) {
		goto J
	}
	if int32(1)<<(uint(dJ)%32)&8388627 == 0 {
		goto J
	}
	dK = av + 1
	if Y != dK {
		av = dK
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = Y
aK:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if iN != 0 {
		iO = *(*int32)(unsafe.Add(a, uint32(b)+388))
		Fn1868(m, iO)
		a = m.M
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hV
	aK = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b + 40
	dL = base.I32_wrap_i64(aK)
	if 1 < uint64(aK) {
		goto aM
	}
	dM = 0
aN:
	switch dM {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	case 6:
		goto aT
	case 7:
		goto aU
	case 8:
		goto aV
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+372)))
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(ej)
	nE = *(*int64)(unsafe.Add(a, uint32(b)+336))
	Fn799(m, b+504, b+344)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	i3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ek = i3 + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ek
	if ek == 0 {
		goto K
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i4 == -1 {
		goto aW
	}
	Fn398(m, b+40)
	a = m.M
aW:
	base.MemoryCopy(m, b+40, b+504, int32(128))
	if dL&1 != 0 {
		hZ = nE
		h0 = 6738671342737314685
		goto L
	}
	el = b + 472
	i5 = m.G0
	a2 = i5 - 16
	m.G0 = a2
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if i6 == 1 {
		eo = 1136436
		goto aX
	}
	em = 0
	en = Fn1496(m, 1136436, em)
	a = m.M
	if en == em {
		goto aY
	}
	eo = en
aX:
	c = *(*int32)(unsafe.Add(a, uint32(eo)))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ep = i7 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	if ep != 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn27(m, 1, 8192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn92(m, 1125246, 113, 1125188)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn27(m, 1, 1024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nn == -1 {
		goto a0
	}
	Fn398(m, b+40)
	a = m.M
a0:
	no = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if no == -1 {
		goto a1
	}
	np = m.G0
	bE = np - 16
	m.G0 = bE
	hA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = nq + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if hB != 0 {
		goto a2
	}
	Fn399(m, b+184)
	a = m.M
a2:
	hC = *(*int32)(unsafe.Add(a, uint32(r)+24))
	hD = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if hD == 0 {
		goto a3
	}
	bF = hC
	hE = hD
a4:
	hF = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	if hF&7 != 0 {
		goto N
	}
	c9 = hF + -8
	nr = *(*int32)(unsafe.Add(a, uint32(c9)))
	hG = nr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = hG
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = c9
	if hG != 0 {
		goto N
	}
	Fn244(m, bE+12)
	a = m.M
N:
	Fn330(m, bF)
	a = m.M
	hH = hE + -1
	if hH != 0 {
		bF = bF + 16
		hE = hH
		goto a4
	}
a3:
	ns = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ns == 0 {
		goto a5
	}
	Fn1867(m, hC)
	a = m.M
a5:
	Fn330(m, b+200)
	a = m.M
	m.G0 = bE + 16
a1:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hJ == 0 {
		goto a6
	}
	da = hI
	hK = hJ
a7:
	hL = *(*int32)(unsafe.Add(a, uint32(da)))
	if hL&7 != 0 {
		goto O
	}
	db = hL + -8
	nt = *(*int32)(unsafe.Add(a, uint32(db)))
	hM = nt + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = db
	if hM != 0 {
		goto O
	}
	Fn244(m, b+504)
	a = m.M
O:
	hN = hK + -1
	if hN != 0 {
		da = da + 4
		hK = hN
		goto a7
	}
a6:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if nu != 0 {
		Fn1868(m, hI)
		a = m.M
	}
	m.G0 = b + 640
	return
av:
	nm = m.G0
	aJ = nm - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = b + 504
	hz = 1125320
	Fn77(m, 0, aJ+8, hz, aJ+12, hz, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	nl = 0
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(nl)
	goto M
s:
	if F == 0 {
		goto r
	}
	Fn1868(m, u)
	a = m.M
	goto r
i:
	n = b + 232
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if c7 < 0 {
		goto a8
	}
	hq = 3
a9:
	switch hq {
	case 0, 1, 5, 6, 7, 8:
		goto c
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 9:
		goto bd
	default:
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if m5 == 0 {
		goto c
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1867(m, m6)
	a = m.M
c:
	goto s
be:
	oH = *(*int64)(unsafe.Add(a, uint32(ap)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oH
	Fn1868(m, ap)
	a = m.M
	goto i
q:
	m3 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(m3)
	m4 = 0
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(m4)
	goto M
bf:
	if F == 0 {
		goto q
	}
	Fn1868(m, u)
	a = m.M
	goto q
aw:
	bM = 0
	goto ax
l:
	if uint32(au) < uint32(p) {
		q = au
		goto ay
	}
	goto F
aA:
	au = q + 1
	goto l
az:
	x = 1103806595072
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[24]))))
	switch ix + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	case 2:
		goto bi
	default:
		e = x
	}
a:
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = e | base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	goto aD
t:
	au = bS + 1
	goto l
m:
	bR = q + 2
	if uint32(p) <= uint32(bR) {
		e = 0
		goto a
	}
	iB = int32(*(*int8)(unsafe.Add(a, uint32(o+bR))))
	if iB <= -65 {
		bS = bR
		goto t
	}
	e = 2203318222848
	goto a
bj:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(o+dC))))
	switch aT + -240 {
	case 0:
		goto bk
	default:
	case 4:
		goto bl
	}
	if 2 < uint32((aU+15)&255) {
		e = x
		goto a
	}
	if bP < -64 {
		goto u
	}
	e = x
	goto a
bm:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(o+dB))))
	switch aT + -224 {
	case 0:
		goto bn
	default:
	case 13:
		goto bo
	}
	if uint32((aU+31)&255) < 12 {
		goto bp
	}
	if aU&-2 != -18 {
		e = x
		goto a
	}
	if aW < -64 {
		goto m
	}
	e = x
	goto a
bq:
	iy = int32(*(*int8)(unsafe.Add(a, uint32(o+bO))))
	if -65 < iy {
		e = x
		goto a
	}
	bS = bO
	goto t
bi:
	dC = q + 1
	if uint32(dC) < uint32(p) {
		goto bj
	}
	e = 0
	goto a
bh:
	dB = q + 1
	if uint32(dB) < uint32(p) {
		goto bm
	}
	e = 0
	goto a
bg:
	bO = q + 1
	if uint32(bO) < uint32(p) {
		goto bq
	}
	e = 0
	goto a
bo:
	if -97 < aW {
		e = x
		goto a
	}
	goto m
bn:
	if aW&-32 == -96 {
		goto m
	}
	e = x
	goto a
bp:
	if aW < -64 {
		goto m
	}
	e = x
	goto a
u:
	dD = q + 2
	if uint32(dD) < uint32(p) {
		goto br
	}
	e = 0
	goto a
bl:
	if -113 < bP {
		e = x
		goto a
	}
	goto u
bk:
	if uint32((bP+112)&255) < 48 {
		goto u
	}
	e = x
	goto a
br:
	iz = int32(*(*int8)(unsafe.Add(a, uint32(o+dD))))
	if !(iz <= -65) {
		e = 2203318222848
		goto a
	}
	bQ = q + 3
	if uint32(p) <= uint32(bQ) {
		e = 0
		goto a
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(o+bQ))))
	if iA < -64 {
		bS = bQ
		goto t
	}
	e = 3302829850624
	goto a
aG:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if iG != 0 {
		goto bs
	}
	bU = aR
	bV = aS
	bW = -2
	goto aI
aE:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if iF != 255 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hO
	X = 0
	dF = base.I32_wrap_i64(hO)
	goto aF
bs:
	if X == 0 {
		goto n
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(o+X+-1))))
	if iH != 10 {
		goto n
	}
	bT = X + -1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bT
	if bT == 0 {
		goto n
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(o+bT+-1))))
	if iI != 13 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = X + -2
n:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+332))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	E = base.I32_wrap_i64(int64(uint64(hQ) >> 32))
	u = base.I32_wrap_i64(hQ)
	F = iJ
	goto H
P:
	Fn1868(m, u)
	a = m.M
	aR = E
	aS = u
	goto p
b:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ib
	ow = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 36
	ap = Fn596(m, b+232, b+504)
	a = m.M
	if ap == 0 {
		goto bt
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g8 == 1 {
		goto be
	}
	if int32(1)<<(uint(g8)%32)&33554369 != 0 {
		goto bu
	}
	mr = 37
	c3 = Fn1864(m, 4)
	a = m.M
	if c3 == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ap
	S = Fn1864(m, 20)
	a = m.M
	if S == 0 {
		goto bw
	}
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(mr)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1124992
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(S)<<32 | 3
	goto i
v:
	Fn333(m, b+504)
	a = m.M
	goto b
Q:
	mp = 0
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ao)+24)) = uint8(mq)
	ot = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = ot
	ou = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = ou
	ov = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ao))) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483639
	g7 = 25
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g7
	goto v
bx:
	an = Fn1865(m, 25)
	a = m.M
	if an == 0 {
		goto by
	}
	mn = 0
	mo = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(an)+24)) = uint8(mo)
	oq = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = oq
	or = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = or
	os = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(an))) = os
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483639
	g6 = 25
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g6
	goto b
R:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if lZ != 0 {
		l1 = *(*int32)(unsafe.Add(a, uint32(b)+508))
		Fn1868(m, l1)
		a = m.M
	}
	gU = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if gU == 0 {
		goto bz
	}
	if uint32(by) < uint32(gU) {
		goto bA
	}
bz:
	l2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cW = -1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l2 + cW
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cW
	gV = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if by == cX {
		goto bB
	}
	bz = gV
	gW = by
bC:
	l3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if l3 != 0 {
		l4 = *(*int32)(unsafe.Add(a, uint32(bz+4)))
		Fn1868(m, l4)
		a = m.M
	}
	gX = gW + -1
	if gX != 0 {
		bz = bz + 12
		gW = gX
		goto bC
	}
bB:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if l5 == 0 {
		goto b
	}
	Fn1868(m, gV)
	a = m.M
	goto b
S:
	if ai == 0 {
		goto bD
	}
	bx = cU
	cV = ky
	gS = ai
bE:
	Fn310(m, b+504, cV)
	a = m.M
	ol = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(bx))) = om
	gT = gS + -1
	if gT != 0 {
		bx = bx + 16
		cV = cV + 4
		gS = gT
		goto bE
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483644
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gR
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483639
	goto b
bF:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	lY = m.G0
	y = lY - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(y))) = 1098632
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 1091996
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 639
	h9 = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(h9)%64) | base.I64_extend_i32_u(y+8)
	gQ = 16
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(gQ)<<(uint(h9)%64) | base.I64_extend_i32_u(y)
	Fn92(m, 1050157, y+gQ, 1098688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	lX = m.G0
	bw = lX - 16
	m.G0 = bw
	*(*int64)(unsafe.Add(a, uint32(bw))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(bw+15)
	Fn92(m, 1050220, bw, 1092364)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn34(m, 4, 56)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	lW = m.G0
	bv = lW - 16
	m.G0 = bv
	*(*int64)(unsafe.Add(a, uint32(bv))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(bv+15)
	Fn92(m, 1050220, bv, 1092316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(E)<<32 | base.I64_extend_i32_u(u)
	goto r
j:
	j = b + 504
	cS = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if cS < 0 {
		goto bN
	}
	gG = 3
bO:
	switch gG {
	case 0, 1, 5, 6, 7, 8:
		goto d
	case 2:
		goto bP
	case 3:
		goto bQ
	case 4:
		goto bR
	case 9:
		goto bS
	default:
	}
	lB = *(*int32)(unsafe.Add(a, uint32(j)))
	if lB == 0 {
		goto d
	}
	lC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1867(m, lC)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lR = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch lR {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
	}
w:
	Fn1868(m, Q)
	a = m.M
	goto s
bV:
	ok = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ok
	Fn1868(m, ab)
	a = m.M
	goto j
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 36
	kX = m.G0
	al = kX - 16
	m.G0 = al
	kY = *(*int32)(unsafe.Add(a, uint32(b+280)))
	s = *(*int32)(unsafe.Add(a, uint32(kY)))
	h4 = *(*int64)(unsafe.Add(a, _consts[29]))
	if h4 != 0 {
		di = h4
		goto bX
	}
	od = *(*int64)(unsafe.Add(a, _consts[30]))
	aL = od
bY:
	if aL == -1 {
		goto bZ
	}
	kZ = 0
	dh = aL + 1
	bH = *(*int64)(unsafe.Add(a, _consts[30]))
	k0 = base.B2i32(bH == aL)
	if bH == aL {
		goto b0
	}
	h5 = bH
b1:
	*(*int64)(unsafe.Add(a, _consts[30])) = h5
	if k0 == 0 {
		aL = bH
		goto bY
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = dh
	di = dh
bX:
	oe = *(*int64)(unsafe.Add(a, uint32(s)))
	if di == oe {
		goto b2
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	k1 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(k1)
	*(*uint8)(unsafe.Add(a, uint32(al)+15)) = uint8(gq)
	if gq != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = di
b4:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = s
	Fn1703(m, b+384, al+8, 1096788, 1)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gs = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gs
	if gs != 0 {
		goto b5
	}
	k3 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(k3)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
b5:
	m.G0 = al + 16
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if k4 == 255 {
		goto b6
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
	goto j
b7:
	kW = 21
	cP = Fn1864(m, 4)
	a = m.M
	if cP == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ab
	L = Fn1864(m, 20)
	a = m.M
	if L == 0 {
		goto b9
	}
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(kW)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1124992
	*(*int32)(unsafe.Add(a, uint32(L))) = cP
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L)<<32 | 3
	goto j
aV:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+336)))
	*(*uint8)(unsafe.Add(a, uint32(b)+228)) = uint8(gn)
	kV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kV == -1 {
		goto ca
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(gn)
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483640
	goto b
aU:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kS == -1 {
		goto cb
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n9
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483641
	goto b
aT:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kP == -1 {
		goto cc
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483642
	goto b
aS:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fY
	nX = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(dw))) = nX
	nY = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 34359738368
	Fn799(m, b+504, b+472)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+544))
	kz = *(*int32)(unsafe.Add(a, uint32(cL)))
	fZ = kz + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fZ
	if fZ == fY {
		goto K
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kA == -1 {
		goto cd
	}
	Fn398(m, b+40)
	a = m.M
cd:
	base.MemoryCopy(m, b+40, b+504, int32(128))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kC == -1 {
		goto ce
	}
	kD = m.G0
	bp = kD - 16
	m.G0 = bp
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = kE + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	if f1 != 0 {
		goto cf
	}
	Fn399(m, b+184)
	a = m.M
cf:
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if f3 == 0 {
		goto cg
	}
	bq = f2
	f4 = f3
ch:
	f5 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if f5&7 != 0 {
		goto U
	}
	cM = f5 + -8
	kF = *(*int32)(unsafe.Add(a, uint32(cM)))
	f6 = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = f6
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = cM
	if f6 != 0 {
		goto U
	}
	Fn244(m, bp+12)
	a = m.M
U:
	Fn330(m, bq)
	a = m.M
	f7 = f4 + -1
	if f7 != 0 {
		bq = bq + 16
		f4 = f7
		goto ch
	}
cg:
	kG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if kG == 0 {
		goto ci
	}
	Fn1867(m, f2)
	a = m.M
ci:
	Fn330(m, b+200)
	a = m.M
	m.G0 = bp + 16
	h3 = 6738671342737314685
cj:
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(kB)
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17179869184
	gh = *(*int32)(unsafe.Add(a, uint32(b)+224))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gi
	if gh == gi {
		goto ck
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cN = kN
	gj = gh
cl:
	gk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gk&7 != 0 {
		goto V
	}
	cO = gk + -8
	kO = *(*int32)(unsafe.Add(a, uint32(cO)))
	gl = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cO
	if gl != 0 {
		goto V
	}
	Fn244(m, b+472)
	a = m.M
V:
	gm = gj + -1
	if gm != 0 {
		cN = cN + 4
		gj = gm
		goto cl
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483643
	goto b
aR:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bn = ai << 4
	fW = 0
	if 268435455 < uint32(ai) {
		bo = fW
		goto x
	}
	if 2147483640 < uint32(bn) {
		bo = fW
		goto x
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bn != 0 {
		goto cm
	}
	cU = 8
	gR = 0
	goto S
aQ:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jY == -1 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = 17179869184
	w = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 2147483647 <= uint32(fn) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fn + 1
	jZ = *(*int32)(unsafe.Add(a, uint32(w)+80))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+72))
	bh = Fn1865(m, 56)
	a = m.M
	if bh == 0 {
		goto bJ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(fo)+776))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(bh))) = fo + 8
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jZ
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 7
	f = b + 504
	j1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aD = j1
cn:
	if aD == 0 {
		goto W
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aD == j2 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD + 16
	fA = aD
cp:
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j9 + -1
	aE = fA
y:
	if aE == 0 {
		by = fp
		goto R
	}
	fB = aE
	aF = 0
	cA = 4
cq:
	C = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 2147483647 <= uint32(cB) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cB + 1
	ka = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ka != 0 {
		fJ = cB
		cF = aF
		fK = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 1091972
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = 1610612768
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b + 460
	switch fC&3 + -1 {
	default:
	case 1, 2:
		goto cr
	}
	fD = int32(uint32(fC) >> 2)
	fE = C + 21
cs:
	kd = Fn117(m, b+472, fE, fD)
	a = m.M
	if kd != 0 {
		goto bH
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ke
	nV = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nV
	kf = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if aF != kf {
		cE = cA
		goto Y
	}
	bk = b + 436
	kg = m.G0
	K = kg - 16
	m.G0 = K
	cC = 4
	fF = *(*int32)(unsafe.Add(a, uint32(bk)))
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fG = fF << 1
	if uint32(cC) < uint32(fG) {
		goto ct
	}
	cD = cC
cu:
	Fn433(m, K+cC, fF, kh, cD, 4, 12)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ki != 1 {
		goto cv
	}
	kj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn27(m, kj, kk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	nP = *(*int64)(unsafe.Add(a, uint32(ar)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nT
	jv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jv == -1 {
		goto cw
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jw == -1 {
		goto cx
	}
	Fn694(m, b+24, b+40, b+504)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cc
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = a6
	eZ = -1
	jx = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	m.T0[jy].(func(*base.Module, int32, int32, int32))(m, b+16, a6+(jx+eZ)&-8+8, r)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jz&1 == 0 {
		goto cy
	}
	bG = aK
	a8 = eZ
	a9 = a7
z:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 17179869184
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e3 == ba {
		ff = ba
		aC = ba
		goto Z
	}
	e4 = 4
	jB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	e5 = 0
	ad = jB
	aB = e5
	e6 = e3 << (uint(e4) % 32)
	bb = e5
	cg = e4
cz:
	e7 = ad + 8
	ae = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	jC = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = 17179869184
	if uint32(ae) <= uint32(bb-aB) {
		goto cA
	}
	bc = b + 472
	e9 = 16
	jD = m.G0
	I = jD - e9
	m.G0 = I
	ch = ae + aB
	if uint32(ae) <= uint32(ch) {
		goto cB
	}
	fa = 0
	Fn27(m, fa, fa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+348))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eK == -1 {
		goto cC
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+356))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eL != 0 {
		jj = *(*int32)(unsafe.Add(a, uint32(b)+52))
		Fn1868(m, jj+(eL^-1)<<2&-8)
		a = m.M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eN == 0 {
		goto cD
	}
	A = eM
	eO = eN
cE:
	dd = *(*int64)(unsafe.Add(a, uint32(A)))
	if dd == -1 {
		goto cF
	}
	if 1 < uint64(dd) {
		goto cG
	}
	eP = 0
cH:
	switch eP {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	default:
	case 4:
		goto cL
	}
g:
	eS = eO + -1
	if eS != 0 {
		A = A + 136
		eO = eS
		goto cE
	}
cD:
	if eK != 0 {
		Fn1868(m, eM)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = nL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483647
	jo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(jo)
	goto b
I:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if iW != 0 {
		iX = *(*int32)(unsafe.Add(a, uint32(b)+388))
		Fn1868(m, iX)
		a = m.M
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = base.I64_extend_i32_u(int32(159))<<32 | base.I64_extend_i32_u(b+232)
	d1 = b + 504
	d2 = 1050112
	bZ = b + 384
	iZ = m.G0
	z = iZ - 16
	m.G0 = z
	if bZ&1 == 0 {
		goto cM
	}
	aa = int32(uint32(bZ) >> 1)
aa:
	if aa != 0 {
		goto cN
	}
cO:
	ee = 0
	ef = 1
cP:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ef
	*(*int32)(unsafe.Add(a, uint32(z))) = ee
	i0 = Fn91(m, z, 1063220, d2, bZ)
	a = m.M
	if i0 == eg {
		goto cQ
	}
	Fn131(m, 1063260, 86, z+15, 1063244, 1063348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 22
	dN = av + 1
	if uint32(Y) < uint32(dN) {
		goto cR
	}
	dO = dN
cS:
	Fn1543(m, b+8, dI, Y, dO)
	a = m.M
	dP = b + 280
	iP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = Fn1864(m, 20)
	a = m.M
	if Z != 0 {
		goto cT
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dM = dL + -1
	goto aN
cR:
	dO = Y
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = -1
	v = b + 504
	hW = *(*int64)(unsafe.Add(a, uint32(v)))
	if 1 < uint64(hW) {
		goto cV
	}
	dQ = 0
cW:
	switch dQ {
	case 0:
		goto cX
	case 1:
		goto cY
	case 2:
		goto cZ
	default:
	}
k:
	goto I
cT:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = iQ
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = iP
	iR = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = iR
	nC = *(*int64)(unsafe.Add(a, uint32(dP)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = nC
	goto cU
cZ:
	Fn333(m, b+512)
	a = m.M
	goto k
cY:
	dW = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if dW == 0 {
		goto c0
	}
	iU = *(*int32)(unsafe.Add(a, uint32(v)+20))
	Fn1867(m, iU+(dW^-1)<<2&-8)
	a = m.M
c0:
	dX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dY == 0 {
		goto c1
	}
	bY = dX
	dZ = dY
c2:
	Fn282(m, bY)
	a = m.M
	d0 = dZ + -1
	if d0 != 0 {
		bY = bY + 136
		dZ = d0
		goto c2
	}
c1:
	iV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iV == 0 {
		goto k
	}
	Fn1867(m, dX)
	a = m.M
	goto k
cX:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if dR == 0 {
		goto c3
	}
	iS = *(*int32)(unsafe.Add(a, uint32(v)+28))
	Fn1867(m, iS+(dR^-1)<<2&-8)
	a = m.M
c3:
	dS = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if dT == 0 {
		goto c4
	}
	bX = dS
	dU = dT
c5:
	Fn282(m, bX)
	a = m.M
	dV = dU + -1
	if dV != 0 {
		bX = bX + 136
		dU = dV
		goto c5
	}
c4:
	iT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if iT == 0 {
		goto k
	}
	Fn1867(m, dS)
	a = m.M
	goto k
cV:
	dQ = base.I32_wrap_i64(hW) + -1
	goto cW
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = -2147483639
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b + 36
	ab = Fn596(m, b+504, b+384)
	a = m.M
	if ab == 0 {
		goto bW
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eh == 1 {
		goto bV
	}
	if int32(1)<<(uint(eh)%32)&33554369 != 0 {
		goto b7
	}
	i2 = 37
	b2 = Fn1864(m, 4)
	a = m.M
	if b2 == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ab
	H = Fn1864(m, 20)
	a = m.M
	if H == 0 {
		goto c8
	}
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(i2)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1124992
	*(*int32)(unsafe.Add(a, uint32(H))) = b2
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(H)<<32 | 3
	goto j
ab:
	Fn27(m, ed, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	eb = Fn1864(m, aa)
	a = m.M
	if eb != 0 {
		ee = aa
		ef = eb
		goto cP
	}
	ec = aa
	ed = 1
	goto ab
cM:
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if d3 == 0 {
		goto cO
	}
	d4 = 0
	G = d3
	aw = d4
	d5 = d2
	aY = d4
c9:
	aZ = d5 + 1
	if -1 < base.I32_extend8_s(G) {
		goto da
	}
	if G&255 != 128 {
		goto db
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	ax = aw + d6
	a0 = aZ + d6 + 2
	a1 = aY
ac:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if d9 != 0 {
		G = d9
		aw = ax
		d5 = a0
		aY = a1
		goto c9
	}
	if a1&base.B2i32(uint32(ax) < 16) != 0 {
		aa = 0
		goto aa
	}
	ea = 0
	b1 = ax << 1
	if b1 < ea {
		ec = b1
		ed = ea
		goto ab
	}
	aa = b1
	goto aa
da:
	d8 = G & 255
	ax = aw + d8
	a0 = aZ + d8
	a1 = aY
	goto ac
db:
	d7 = base.I32_rotr(G&3, int32(8))
	b0 = 2
	ax = aw
	a0 = aZ + int32(uint32(d7<<5&1073741824|d7<<7)>>29) + int32(uint32(G)>>1)&b0 + int32(uint32(G)>>(uint(b0)%32))&b0
	a1 = base.B2i32(aw == 0) | aY
	goto ac
cQ:
	i1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = i1
	nD = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d1))) = nD
	m.G0 = z + 16
	goto c6
c8:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	ei = 4
	Fn34(m, ei, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jb == -1 {
		goto dc
	}
	jc = m.G0
	a4 = jc - 16
	m.G0 = a4
	eu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = jd + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	if ev != 0 {
		goto dd
	}
	Fn399(m, b+184)
	a = m.M
dd:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if ex == 0 {
		goto de
	}
	a5 = ew
	ey = ex
df:
	ez = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if ez&7 != 0 {
		goto ad
	}
	b4 = ez + -8
	je = *(*int32)(unsafe.Add(a, uint32(b4)))
	eA = je + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eA
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b4
	if eA != 0 {
		goto ad
	}
	Fn244(m, a4+12)
	a = m.M
ad:
	Fn330(m, a5)
	a = m.M
	eB = ey + -1
	if eB != 0 {
		a5 = a5 + 16
		ey = eB
		goto df
	}
de:
	jf = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if jf == 0 {
		goto dg
	}
	Fn1867(m, ew)
	a = m.M
dg:
	Fn330(m, b+200)
	a = m.M
	m.G0 = a4 + 16
dc:
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hZ
	eC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eD == 0 {
		goto dh
	}
	b5 = eC
	eE = eD
di:
	eF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eF&7 != 0 {
		goto ae
	}
	b6 = eF + -8
	jg = *(*int32)(unsafe.Add(a, uint32(b6)))
	eG = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b6
	if eG != 0 {
		goto ae
	}
	Fn244(m, b+472)
	a = m.M
ae:
	eH = eE + -1
	if eH != 0 {
		b5 = b5 + 4
		eE = eH
		goto di
	}
dh:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jh != 0 {
		Fn1868(m, eC)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483648
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+384)) = uint8(ji)
	goto b
dj:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	nK = *(*int64)(unsafe.Add(a, uint32(b)+472))
	hZ = nK
	h0 = nJ
	goto L
aZ:
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = c
	ay = c + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if uint32(a3) < 63 {
		goto dk
	}
	if a3 != 63 {
		goto dl
	}
	eq = c + 272
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+260)))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+328))
	if hX < 1 {
		goto af
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if i8 < 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = hX + -256
	Fn635(m, eq, ay)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 1
	nG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	dc = nG<<32 | nF
ag:
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(el))) = dc
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	et = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto dn
	}
	Fn1497(m, a2+12)
	a = m.M
dn:
	m.G0 = a2 + 16
	goto dj
aY:
	Fn1657(m, 1108260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	es = 2
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = a3 + es
	nI = *(*int64)(unsafe.Add(a, uint32(ay+a3<<(uint(es)%32))))
	dc = nI
	goto ag
dl:
	er = c + 272
	hY = *(*int64)(unsafe.Add(a, uint32(c)+328))
	if hY < 1 {
		goto ah
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if i9 < 0 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = hY + -256
	Fn635(m, er, ay)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	nH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dc = nH
	goto ag
af:
	Fn1500(m, eq, ay, 0)
	a = m.M
	goto dm
ah:
	Fn1500(m, er, ay, 0)
	a = m.M
	goto do
cC:
	ac = Fn1865(m, 25)
	a = m.M
	if ac == 0 {
		goto bM
	}
	jp = 0
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+24)) = uint8(jq)
	nM = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = nM
	nN = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = nN
	nO = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ac))) = nO
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483639
	eT = 25
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eT
	if b7 != jp {
		Fn1868(m, eI+(b7^-1)<<2&-8)
		a = m.M
	}
	if b8 == 0 {
		goto dp
	}
	B = b9
	eU = b8
dq:
	de = *(*int64)(unsafe.Add(a, uint32(B)))
	if de == -1 {
		goto dr
	}
	if 1 < uint64(de) {
		goto ds
	}
	eV = 0
dt:
	switch eV {
	case 0:
		goto du
	case 1:
		goto dv
	case 2:
		goto dw
	default:
	case 4:
		goto dx
	}
h:
	eY = eU + -1
	if eY != 0 {
		B = B + 136
		eU = eY
		goto dq
	}
dp:
	if eJ == 0 {
		goto b
	}
	Fn1868(m, b9)
	a = m.M
	goto b
cF:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	eQ = 3
	if jk&eQ != eQ {
		goto g
	}
	ca = A + 16
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = 16843009
	jl = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = 72340172838076673
	az = jl ^ 3
	eR = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = eR + -1
	if eR != 0 {
		goto g
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if jm == 0 {
		goto dy
	}
	jn = *(*int32)(unsafe.Add(a, uint32(az+4)))
	Fn1867(m, jn)
	a = m.M
dy:
	Fn1867(m, az)
	a = m.M
	goto g
cL:
	Fn392(m, A+8)
	a = m.M
	goto g
cK:
	Fn394(m, A+8)
	a = m.M
	goto g
cJ:
	Fn392(m, A+8)
	a = m.M
	goto g
cI:
	Fn337(m, A)
	a = m.M
	goto g
cG:
	eP = base.I32_wrap_i64(dd) + -1
	goto cH
dr:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	eW = 3
	if jr&eW != eW {
		goto h
	}
	cb = B + 16
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 16843009
	js = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(cb))) = 72340172838076673
	aA = js ^ 3
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = eX + -1
	if eX != 0 {
		goto h
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if jt == 0 {
		goto dz
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	Fn1867(m, ju)
	a = m.M
dz:
	Fn1867(m, aA)
	a = m.M
	goto h
dx:
	Fn392(m, B+8)
	a = m.M
	goto h
dw:
	Fn394(m, B+8)
	a = m.M
	goto h
dv:
	Fn392(m, B+8)
	a = m.M
	goto h
du:
	Fn337(m, B)
	a = m.M
	goto h
ds:
	eV = base.I32_wrap_i64(de) + -1
	goto dt
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a7
	Fn310(m, b+472, b+448)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+480))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+476))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if a7&7 != 0 {
		bG = df
		a8 = ce
		a9 = cd
		goto z
	}
	cf = a7 + -8
	jA = *(*int32)(unsafe.Add(a, uint32(cf)))
	e2 = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cf
	if e2 != 0 {
		bG = df
		a8 = ce
		a9 = cd
		goto z
	}
	Fn244(m, b+472)
	a = m.M
	bG = df
	a8 = ce
	a9 = cd
	goto z
cx:
	e1 = Fn1865(m, 25)
	a = m.M
	if e1 != 0 {
		ao = e1
		goto Q
	}
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	e0 = Fn1865(m, 25)
	a = m.M
	if e0 == 0 {
		goto bL
	}
	ao = e0
	goto Q
Z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 17179869184
	if uint32(af) <= uint32(ff-aC) {
		goto dA
	}
	bf = b + 472
	fh = 16
	jO = m.G0
	J = jO - fh
	m.G0 = J
	cq = af + aC
	if uint32(af) <= uint32(cq) {
		goto dB
	}
	fi = 0
	Fn27(m, fi, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+472))
	ff = jM
	aC = cp
	goto Z
A:
	cp = cm + ae
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cp
	if jC != 0 {
		Fn1868(m, e8)
		a = m.M
	}
	fe = e6 + -16
	if fe != 0 {
		ad = ad + 16
		aB = cp
		e6 = fe
		bb = cn
		cg = co
		goto cz
	}
	goto dC
ai:
	fd = ae << 4
	if fd == 0 {
		cm = bd
		cn = cl
		co = be
		goto A
	}
	base.MemoryCopy(m, be+bd<<4, e8, fd)
	cm = bd
	cn = cl
	co = be
	goto A
cA:
	if ae == 0 {
		cm = aB
		cn = bb
		co = cg
		goto A
	}
	bd = aB
	cl = bb
	be = cg
	goto ai
dD:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+472))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bd = jL
	cl = jK
	be = jJ
	goto ai
cB:
	ci = 4
	fb = *(*int32)(unsafe.Add(a, uint32(bc)))
	jE = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fc = fb << 1
	if uint32(ch) < uint32(fc) {
		goto dE
	}
	cj = ch
dF:
	if uint32(cj) < uint32(ci) {
		goto dG
	}
	ck = cj
dH:
	Fn433(m, I+ci, fb, jE, ck, 4, e9)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if jF != 1 {
		goto dI
	}
	jG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn27(m, jG, jH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	cj = fc
	goto dF
dG:
	ck = ci
	goto dH
dI:
	jI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = jI
	m.G0 = I + 16
	goto dD
B:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cu + af
	if jN != 0 {
		Fn1868(m, fg)
		a = m.M
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(bL))) = nU
	jW = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(a6)))
	fm = jX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = -2147483646
	if fm != 0 {
		goto v
	}
	Fn367(m, b+460)
	a = m.M
	goto v
aj:
	fl = af << 4
	if fl == 0 {
		cu = bg
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	base.MemoryCopy(m, jV+bg<<4, fg, fl)
	cu = bg
	goto B
dA:
	if af == 0 {
		cu = aC
		goto B
	}
	bg = aC
	goto aj
dJ:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bg = jU
	goto aj
dB:
	cr = 4
	fj = *(*int32)(unsafe.Add(a, uint32(bf)))
	jP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fk = fj << 1
	if uint32(cq) < uint32(fk) {
		goto dK
	}
	cs = cq
dL:
	if uint32(cs) < uint32(cr) {
		goto dM
	}
	ct = cs
dN:
	Fn433(m, J+cr, fj, jP, ct, 4, fh)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if jQ != 1 {
		goto dO
	}
	jR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn27(m, jR, jS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	cs = fk
	goto dL
dM:
	ct = cr
	goto dN
dO:
	jT = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ct
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = jT
	m.G0 = J + 16
	goto dJ
W:
	bi = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fq == bi {
		aE = bi
		goto y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = fq
	fr = j3
ak:
	fs = ag << 3
	ft = fr + fs
	fu = ft + -4
	cv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if cv == 0 {
		goto dP
	}
	fv = base.I32_ctz(cv)
	*(*int32)(unsafe.Add(a, uint32(fu))) = cv & base.I32_rotl(int32(-2), fv)
	j4 = *(*int32)(unsafe.Add(a, uint32(ft+-8)))
	bj = j4 + fv*24
	fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fw == 2 {
		goto dQ
	}
	switch fw {
	default:
	case 1:
		goto dR
	}
	fA = bj + 8
	goto cp
co:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto W
dQ:
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(fx)+776))
	j8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag != j8 {
		goto dS
	}
	Fn404(m, f)
	a = m.M
dS:
	cz = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cz
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fz = fy + fs
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = j7
	*(*int32)(unsafe.Add(a, uint32(fz))) = fx + 8
	if cz == 0 {
		aE = bi
		goto y
	}
	ag = cz
	fr = fy
	goto ak
dR:
	cx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cy
	j5 = *(*int32)(unsafe.Add(a, uint32(cx)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cy + j6<<4
	aD = cy
	goto cn
dP:
	cw = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cw
	if cw == 0 {
		aE = bi
		goto y
	}
	ag = cw
	goto ak
X:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fJ
	g = b + 504
	kp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = kp
dT:
	if aG == 0 {
		goto al
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aG == kq {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aG + 16
	fV = aG
dV:
	kx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kx + -1
	aH = fV
C:
	if aH != 0 {
		fB = aH
		aF = cF
		cA = fK
		goto cq
	}
	by = cF
	goto R
cr:
	kb = *(*int32)(unsafe.Add(a, uint32(C)+28))
	kc = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fD = kb
	fE = kc
	goto cs
Y:
	fH = cE + aF*12
	kn = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(fH)+8)) = kn
	nW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(fH))) = nW
	fI = aF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fI
	ko = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fJ = ko + -1
	cF = fI
	fK = cE
	goto X
dW:
	km = *(*int32)(unsafe.Add(a, uint32(b)+440))
	cE = km
	goto Y
ct:
	cD = fG
	goto cu
cv:
	kl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cD
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = kl
	m.G0 = K + 16
	goto dW
al:
	bl = 0
	fL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fL == bl {
		aH = bl
		goto C
	}
	kr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = fL
	fM = kr
am:
	fN = ah << 3
	fO = fM + fN
	fP = fO + -4
	cG = *(*int32)(unsafe.Add(a, uint32(fP)))
	if cG == 0 {
		goto dX
	}
	fQ = base.I32_ctz(cG)
	*(*int32)(unsafe.Add(a, uint32(fP))) = cG & base.I32_rotl(int32(-2), fQ)
	ks = *(*int32)(unsafe.Add(a, uint32(fO+-8)))
	bm = ks + fQ*24
	fR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fR == 2 {
		goto dY
	}
	switch fR {
	default:
	case 1:
		goto dZ
	}
	fV = bm + 8
	goto dV
dU:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto al
dY:
	fS = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(fS)+776))
	kw = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah != kw {
		goto d0
	}
	Fn404(m, g)
	a = m.M
d0:
	cK = ah + 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cK
	fT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fU = fT + fN
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = kv
	*(*int32)(unsafe.Add(a, uint32(fU))) = fS + 8
	if cK == 0 {
		aH = bl
		goto C
	}
	ah = cK
	fM = fT
	goto am
dZ:
	cI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ
	kt = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cJ + ku<<4
	aG = cJ
	goto dT
dX:
	cH = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cH
	if cH == 0 {
		aH = bl
		goto C
	}
	ah = cH
	goto am
x:
	if bo == 0 {
		goto d1
	}
	Fn34(m, bo, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	fX = Fn1865(m, bn)
	a = m.M
	if fX != 0 {
		cU = fX
		gR = ai
		goto S
	}
	bo = 8
	goto x
d1:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	f8 = b + 472
	kH = m.G0
	br = kH - 16
	m.G0 = br
	kI = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if kI == 1 {
		gb = 1136436
		goto d2
	}
	f9 = 0
	ga = Fn1496(m, 1136436, f9)
	a = m.M
	if ga == f9 {
		goto d3
	}
	gb = ga
d2:
	d = *(*int32)(unsafe.Add(a, uint32(gb)))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	gc = kJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gc
	if gc != 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	h3 = n4
	goto cj
d4:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = d
	aI = d + 8
	bs = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if uint32(bs) < 63 {
		goto d6
	}
	if bs != 63 {
		goto d7
	}
	gd = d + 272
	nZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+260)))
	h1 = *(*int64)(unsafe.Add(a, uint32(d)+328))
	if h1 < 1 {
		goto an
	}
	kK = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if kK < 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = h1 + -256
	Fn635(m, gd, aI)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = 1
	n0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	dg = n0<<32 | nZ
ao:
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = 6738671342737314685
	*(*int64)(unsafe.Add(a, uint32(f8))) = dg
	kM = *(*int32)(unsafe.Add(a, uint32(d)))
	gg = kM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gg
	if gg != 0 {
		goto d9
	}
	Fn1497(m, br+12)
	a = m.M
d9:
	m.G0 = br + 16
	goto d5
d3:
	Fn1657(m, 1108260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	gf = 2
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = bs + gf
	n2 = *(*int64)(unsafe.Add(a, uint32(aI+bs<<(uint(gf)%32))))
	dg = n2
	goto ao
d7:
	ge = d + 272
	h2 = *(*int64)(unsafe.Add(a, uint32(d)+328))
	if h2 < 1 {
		goto ap
	}
	kL = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if kL < 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = h2 + -256
	Fn635(m, ge, aI)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = 2
	n1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dg = n1
	goto ao
an:
	Fn1500(m, gd, aI, 0)
	a = m.M
	goto d8
ap:
	Fn1500(m, ge, aI, 0)
	a = m.M
	goto ea
cc:
	aj = Fn1865(m, 25)
	a = m.M
	if aj == 0 {
		goto bG
	}
	kQ = 0
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+24)) = uint8(kR)
	n6 = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = n6
	n7 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = n7
	n8 = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(aj))) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aj
	goto T
cb:
	ak = Fn1865(m, 25)
	a = m.M
	if ak == 0 {
		goto bF
	}
	kT = 0
	kU = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+24)) = uint8(kU)
	oa = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = oa
	ob = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ob
	oc = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ak))) = oc
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ak
	goto T
b9:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	gp = 4
	Fn34(m, gp, gp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1598(m, 0, al+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	h5 = dh
	goto b1
b2:
	gr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gr == -1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = gr + 1
	goto b4
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 36
	k5 = m.G0
	N = k5 - 16
	m.G0 = N
	k6 = *(*int32)(unsafe.Add(a, uint32(b+280)))
	h = *(*int32)(unsafe.Add(a, uint32(k6)))
	h6 = *(*int64)(unsafe.Add(a, _consts[29]))
	if h6 != 0 {
		dk = h6
		goto ec
	}
	og = *(*int64)(unsafe.Add(a, _consts[30]))
	aM = og
ed:
	if aM == -1 {
		goto ee
	}
	k7 = 0
	dj = aM + 1
	bI = *(*int64)(unsafe.Add(a, _consts[30]))
	k8 = base.B2i32(bI == aM)
	if bI == aM {
		goto ef
	}
	h7 = bI
eg:
	*(*int64)(unsafe.Add(a, _consts[30])) = h7
	if k8 == 0 {
		aM = bI
		goto ed
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = dj
	dk = dj
ec:
	oh = *(*int64)(unsafe.Add(a, uint32(h)))
	if dk == oh {
		goto eh
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	k9 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(k9)
	*(*uint8)(unsafe.Add(a, uint32(N)+7)) = uint8(gt)
	if gt != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = dk
ej:
	la = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if la != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	Fn1590(m, N+8, h+20)
	a = m.M
	oi = *(*int64)(unsafe.Add(a, uint32(N)+8))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if lb == 255 {
		goto el
	}
	h8 = oi
em:
	*(*int64)(unsafe.Add(a, uint32(b+384))) = h8
	lc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lc + 1
	ld = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gv = ld + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = gv
	if gv != 0 {
		goto en
	}
	le = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(le)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
en:
	m.G0 = N + 16
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if lf == 255 {
		goto eo
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oj
	goto j
ek:
	Fn126(m, 1128496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	Fn1598(m, 0, N+7, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	h7 = dj
	goto eg
eh:
	gu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gu == -1 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = gu + 1
	goto ej
el:
	h8 = 255
	goto em
eo:
	i = b + 504
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if cQ < 0 {
		goto eq
	}
	gw = 3
er:
	switch gw {
	case 0, 1, 5, 6, 7, 8:
		goto e
	case 2:
		goto es
	case 3:
		goto et
	case 4:
		goto eu
	case 9:
		goto ev
	default:
	}
	lg = *(*int32)(unsafe.Add(a, uint32(i)))
	if lg == 0 {
		goto e
	}
	lh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, lh)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lw = *(*int32)(unsafe.Add(a, uint32(am)))
	switch lw {
	case 0:
		goto ew
	case 1:
		goto ex
	default:
	}
o:
	Fn1868(m, am)
	a = m.M
	if F == 0 {
		aR = E
		aS = u
		goto p
	}
	goto P
ev:
	lu = *(*int32)(unsafe.Add(a, uint32(i)))
	if lu == 0 {
		goto e
	}
	lv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1867(m, lv)
	a = m.M
	goto e
eu:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gC == 0 {
		goto ey
	}
	cR = gB
	gD = gC
ez:
	Fn307(m, cR)
	a = m.M
	gE = gD + -1
	if gE != 0 {
		cR = cR + 16
		gD = gE
		goto ez
	}
ey:
	lt = *(*int32)(unsafe.Add(a, uint32(i)))
	if lt == 0 {
		goto e
	}
	Fn1867(m, gB)
	a = m.M
	goto e
et:
	gx = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gy = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if gy == 0 {
		goto eA
	}
	bt = gx
	gz = gy
eB:
	lp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if lp == 0 {
		goto eC
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	Fn1867(m, lq)
	a = m.M
eC:
	gA = gz + -1
	if gA != 0 {
		bt = bt + 12
		gz = gA
		goto eB
	}
eA:
	if cQ == 0 {
		goto eD
	}
	Fn1867(m, gx)
	a = m.M
eD:
	lr = *(*int32)(unsafe.Add(a, uint32(i)))
	if lr == -1 {
		goto eE
	}
	Fn307(m, i)
	a = m.M
eE:
	ls = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ls == -1 {
		goto e
	}
	Fn307(m, b+520)
	a = m.M
	goto e
es:
	li = *(*int32)(unsafe.Add(a, uint32(i)))
	if li == -1 {
		goto eF
	}
	Fn307(m, i)
	a = m.M
eG:
	Fn330(m, b+520)
	a = m.M
	goto e
eq:
	gw = cQ ^ -2147483648
	goto er
eF:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(O)))
	if lj == 0 {
		goto eH
	}
	lk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn1867(m, lk)
	a = m.M
eH:
	ll = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ll == 0 {
		goto eI
	}
	lm = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Fn1867(m, lm)
	a = m.M
eI:
	ln = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if ln == 0 {
		goto eJ
	}
	lo = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Fn1867(m, lo)
	a = m.M
eJ:
	Fn1867(m, O)
	a = m.M
	goto eG
ex:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if lz != 3 {
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	m.T0[lA].(func(*base.Module, int32))(m, gF)
	a = m.M
	goto o
ew:
	lx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if lx == 0 {
		goto o
	}
	ly = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn1868(m, ly)
	a = m.M
	goto o
bS:
	lP = *(*int32)(unsafe.Add(a, uint32(j)))
	if lP == 0 {
		goto d
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn1867(m, lQ)
	a = m.M
	goto d
bR:
	gL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gM == 0 {
		goto eK
	}
	cT = gL
	gN = gM
eL:
	Fn307(m, cT)
	a = m.M
	gO = gN + -1
	if gO != 0 {
		cT = cT + 16
		gN = gO
		goto eL
	}
eK:
	lO = *(*int32)(unsafe.Add(a, uint32(j)))
	if lO == 0 {
		goto d
	}
	Fn1867(m, gL)
	a = m.M
	goto d
bQ:
	gH = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if gI == 0 {
		goto eM
	}
	bu = gH
	gJ = gI
eN:
	lK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if lK == 0 {
		goto eO
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	Fn1867(m, lL)
	a = m.M
eO:
	gK = gJ + -1
	if gK != 0 {
		bu = bu + 12
		gJ = gK
		goto eN
	}
eM:
	if cS == 0 {
		goto eP
	}
	Fn1867(m, gH)
	a = m.M
eP:
	lM = *(*int32)(unsafe.Add(a, uint32(j)))
	if lM == -1 {
		goto eQ
	}
	Fn307(m, j)
	a = m.M
eQ:
	lN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if lN == -1 {
		goto d
	}
	Fn307(m, b+520)
	a = m.M
	goto d
bP:
	lD = *(*int32)(unsafe.Add(a, uint32(j)))
	if lD == -1 {
		goto eR
	}
	Fn307(m, j)
	a = m.M
eS:
	Fn330(m, b+520)
	a = m.M
	goto d
bN:
	gG = cS ^ -2147483648
	goto bO
eR:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(P)))
	if lE == 0 {
		goto eT
	}
	lF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn1867(m, lF)
	a = m.M
eT:
	lG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if lG == 0 {
		goto eU
	}
	lH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Fn1867(m, lH)
	a = m.M
eU:
	lI = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if lI == 0 {
		goto eV
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(P)+28))
	Fn1867(m, lJ)
	a = m.M
eV:
	Fn1867(m, P)
	a = m.M
	goto eS
bU:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if lU != 3 {
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	m.T0[lV].(func(*base.Module, int32))(m, gP)
	a = m.M
	goto w
bT:
	lS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if lS == 0 {
		goto w
	}
	lT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	Fn1868(m, lT)
	a = m.M
	Fn1868(m, Q)
	a = m.M
	goto s
bA:
	gY = Fn741(m, w+16)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gY
	Fn310(m, b+504, b+448)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+224))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cY != l7 {
		D = w
		goto aq
	}
	l8 = m.G0
	R = l8 - 16
	m.G0 = R
	cZ = 4
	gZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	g0 = gZ << 1
	if uint32(cZ) < uint32(g0) {
		goto eW
	}
	c0 = cZ
eX:
	g1 = 4
	Fn433(m, R+cZ, gZ, l9, c0, g1, g1)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ma != 1 {
		goto eY
	}
	mb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn27(m, mb, mc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(mf+cY<<2))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cY + 1
	mg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if mg != 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = -1
	g2 = D + 16
	Fn733(m, g2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g4 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g4
	if 2147483647 <= uint32(g4) {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g3 + 2
	c1 = Fn741(m, g2)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = mh + -1
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = c1
	Fn310(m, bL, b+460)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = mi
	on = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(dx))) = on
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(mj)
	oo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = op
	if c1&7 != 0 {
		goto b
	}
	c2 = c1 + -8
	mk = *(*int32)(unsafe.Add(a, uint32(c2)))
	g5 = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = c2
	if g5 != 0 {
		goto b
	}
	Fn244(m, b+472)
	a = m.M
	goto b
e1:
	me = *(*int32)(unsafe.Add(a, uint32(b)+184))
	D = me
	goto aq
eW:
	c0 = g0
	goto eX
eY:
	md = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c0
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = md
	m.G0 = R + 16
	goto e1
e0:
	mm = m.G0
	bB = mm - 16
	m.G0 = bB
	*(*int64)(unsafe.Add(a, uint32(bB))) = base.I64_extend_i32_u(int32(21))<<32 | base.I64_extend_i32_u(bB+15)
	Fn92(m, 1050220, bB, 1092332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	ml = m.G0
	bA = ml - 16
	m.G0 = bA
	*(*int64)(unsafe.Add(a, uint32(bA))) = base.I64_extend_i32_u(int32(20))<<32 | base.I64_extend_i32_u(bA+15)
	Fn92(m, 1050220, bA, 1092348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn34(m, 1, 25)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 36
	mt = m.G0
	aq = mt - 16
	m.G0 = aq
	mu = *(*int32)(unsafe.Add(a, uint32(b+328)))
	t = *(*int32)(unsafe.Add(a, uint32(mu)))
	ic = *(*int64)(unsafe.Add(a, _consts[29]))
	if ic != 0 {
		dm = ic
		goto e2
	}
	oA = *(*int64)(unsafe.Add(a, _consts[30]))
	aN = oA
e3:
	if aN == -1 {
		goto e4
	}
	mv = 0
	dl = aN + 1
	bJ = *(*int64)(unsafe.Add(a, _consts[30]))
	mw = base.B2i32(bJ == aN)
	if bJ == aN {
		goto e5
	}
	id = bJ
e6:
	*(*int64)(unsafe.Add(a, _consts[30])) = id
	if mw == 0 {
		aN = bJ
		goto e3
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = dl
	dm = dl
e2:
	oB = *(*int64)(unsafe.Add(a, uint32(t)))
	if dm == oB {
		goto e7
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(mx)
	*(*uint8)(unsafe.Add(a, uint32(aq)+15)) = uint8(hb)
	if hb != 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = dm
e9:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = t
	Fn1703(m, b+504, aq+8, 1096788, 1)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hd = my + -1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hd
	if hd != 0 {
		goto fa
	}
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(mz)
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
fa:
	m.G0 = aq + 16
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if mA == 255 {
		goto fb
	}
	oC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oC
	goto i
bu:
	ms = 21
	c4 = Fn1864(m, 4)
	a = m.M
	if c4 == 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ap
	T = Fn1864(m, 20)
	a = m.M
	if T == 0 {
		goto fd
	}
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(ms)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1124992
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(T)<<32 | 3
	goto i
bw:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	g9 = 4
	Fn34(m, g9, g9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	ha = 4
	Fn34(m, ha, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fe:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	Fn1598(m, 0, aq+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e5:
	id = dl
	goto e6
e7:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hc == -1 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = hc + 1
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b + 36
	mB = m.G0
	U = mB - 16
	m.G0 = U
	mC = *(*int32)(unsafe.Add(a, uint32(b+328)))
	k = *(*int32)(unsafe.Add(a, uint32(mC)))
	ie = *(*int64)(unsafe.Add(a, _consts[29]))
	if ie != 0 {
		do = ie
		goto ff
	}
	oD = *(*int64)(unsafe.Add(a, _consts[30]))
	aO = oD
fg:
	if aO == -1 {
		goto fh
	}
	mD = 0
	dn = aO + 1
	bK = *(*int64)(unsafe.Add(a, _consts[30]))
	mE = base.B2i32(bK == aO)
	if bK == aO {
		goto fi
	}
	ig = bK
fj:
	*(*int64)(unsafe.Add(a, _consts[30])) = ig
	if mE == 0 {
		aO = bK
		goto fg
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = dn
	do = dn
ff:
	oE = *(*int64)(unsafe.Add(a, uint32(k)))
	if do == oE {
		goto fk
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	mF = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(mF)
	*(*uint8)(unsafe.Add(a, uint32(U)+7)) = uint8(he)
	if he != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = do
fm:
	mG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if mG != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	Fn1590(m, U+8, k+20)
	a = m.M
	oF = *(*int64)(unsafe.Add(a, uint32(U)+8))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if mH == 255 {
		goto fo
	}
	ih = oF
fp:
	*(*int64)(unsafe.Add(a, uint32(b+504))) = ih
	mI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = mI + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hg = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hg
	if hg != 0 {
		goto fq
	}
	mK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(mK)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
fq:
	m.G0 = U + 16
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if mL == 255 {
		goto fr
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oG
	goto i
fn:
	Fn126(m, 1128496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	Fn1598(m, 0, U+7, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	ig = dn
	goto fj
fk:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hf == -1 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hf + 1
	goto fm
fo:
	ih = 255
	goto fp
fr:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	l = b + 232
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if c5 < 0 {
		goto ft
	}
	hh = 3
fu:
	switch hh {
	case 0, 1, 5, 6, 7, 8:
		goto f
	case 2:
		goto fv
	case 3:
		goto fw
	case 4:
		goto fx
	case 9:
		goto fy
	default:
	}
	mN = *(*int32)(unsafe.Add(a, uint32(l)))
	if mN == 0 {
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1867(m, mO)
	a = m.M
f:
	if mM == -2147483638 {
		goto bf
	}
	if F == 0 {
		aR = E
		aS = u
		goto p
	}
	goto P
fy:
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if m1 == 0 {
		goto f
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn1867(m, m2)
	a = m.M
	goto f
fx:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hn == 0 {
		goto fz
	}
	c6 = hm
	ho = hn
fA:
	Fn307(m, c6)
	a = m.M
	hp = ho + -1
	if hp != 0 {
		c6 = c6 + 16
		ho = hp
		goto fA
	}
fz:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if m0 == 0 {
		goto f
	}
	Fn1867(m, hm)
	a = m.M
	goto f
fw:
	hi = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hj = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if hj == 0 {
		goto fB
	}
	bC = hi
	hk = hj
fC:
	mW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if mW == 0 {
		goto fD
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	Fn1867(m, mX)
	a = m.M
fD:
	hl = hk + -1
	if hl != 0 {
		bC = bC + 12
		hk = hl
		goto fC
	}
fB:
	if c5 == 0 {
		goto fE
	}
	Fn1867(m, hi)
	a = m.M
fE:
	mY = *(*int32)(unsafe.Add(a, uint32(l)))
	if mY == -1 {
		goto fF
	}
	Fn307(m, l)
	a = m.M
fF:
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if mZ == -1 {
		goto f
	}
	Fn307(m, b+248)
	a = m.M
	goto f
fv:
	mP = *(*int32)(unsafe.Add(a, uint32(l)))
	if mP == -1 {
		goto fG
	}
	Fn307(m, l)
	a = m.M
fH:
	Fn330(m, b+248)
	a = m.M
	goto f
ft:
	hh = c5 ^ -2147483648
	goto fu
fG:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if mQ == 0 {
		goto fI
	}
	mR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Fn1867(m, mR)
	a = m.M
fI:
	mS = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if mS == 0 {
		goto fJ
	}
	mT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	Fn1867(m, mT)
	a = m.M
fJ:
	mU = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if mU == 0 {
		goto fK
	}
	mV = *(*int32)(unsafe.Add(a, uint32(V)+28))
	Fn1867(m, mV)
	a = m.M
fK:
	Fn1867(m, V)
	a = m.M
	goto fH
bd:
	nj = *(*int32)(unsafe.Add(a, uint32(n)))
	if nj == 0 {
		goto c
	}
	nk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn1867(m, nk)
	a = m.M
	goto c
bc:
	hv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hw == 0 {
		goto fL
	}
	c8 = hv
	hx = hw
fM:
	Fn307(m, c8)
	a = m.M
	hy = hx + -1
	if hy != 0 {
		c8 = c8 + 16
		hx = hy
		goto fM
	}
fL:
	ni = *(*int32)(unsafe.Add(a, uint32(n)))
	if ni == 0 {
		goto c
	}
	Fn1867(m, hv)
	a = m.M
	goto c
bb:
	hr = *(*int32)(unsafe.Add(a, uint32(n)+36))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if hs == 0 {
		goto fN
	}
	bD = hr
	ht = hs
fO:
	ne = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ne == 0 {
		goto fP
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	Fn1867(m, nf)
	a = m.M
fP:
	hu = ht + -1
	if hu != 0 {
		bD = bD + 12
		ht = hu
		goto fO
	}
fN:
	if c7 == 0 {
		goto fQ
	}
	Fn1867(m, hr)
	a = m.M
fQ:
	ng = *(*int32)(unsafe.Add(a, uint32(n)))
	if ng == -1 {
		goto fR
	}
	Fn307(m, n)
	a = m.M
fR:
	nh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if nh == -1 {
		goto c
	}
	Fn307(m, b+248)
	a = m.M
	goto c
ba:
	m7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if m7 == -1 {
		goto fS
	}
	Fn307(m, n)
	a = m.M
fT:
	Fn330(m, b+248)
	a = m.M
	goto c
a8:
	hq = c7 ^ -2147483648
	goto a9
fS:
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if m8 == 0 {
		goto fU
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Fn1867(m, m9)
	a = m.M
fU:
	na = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if na == 0 {
		goto fV
	}
	nb = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Fn1867(m, nb)
	a = m.M
fV:
	nc = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if nc == 0 {
		goto fW
	}
	nd = *(*int32)(unsafe.Add(a, uint32(W)+28))
	Fn1867(m, nd)
	a = m.M
fW:
	Fn1867(m, W)
	a = m.M
	goto fT
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, e, f, i, j, c, g, k, h, v, l, n, o int32
	var d, p, w, q, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = t
	d = u
d:
	if uint32(o) <= uint32(d) {
		goto a
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d + p
	w = Fn701(m, l1, d)
	a = m.M
	q = w
	r = p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 16
	return
a:
	q = l1
	r = 0
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(f) < uint32(e) {
		goto f
	}
	i = f
g:
	j = l2
	c = f
h:
	if i == c {
		goto a
	}
	g = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g
	k = Fn701(m, l1, c)
	a = m.M
	if k&7 != 0 {
		goto b
	}
	h = k + -8
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	l = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l != 0 {
		goto b
	}
	Fn244(m, b+12)
	a = m.M
b:
	n = j + -1
	if n != 0 {
		j = n
		c = g
		goto h
	}
	o = e
	d = g
	goto d
f:
	i = e
	goto g
}
func Fn1158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cD, fR, b, cE, cF, cG, cH, cI, fS, E, fT, g, fU, fV, cJ, fW int32
	var cK, fX, cL, fY, fZ, ab, bu, cM, cN, cO, cP, cQ, cR, cS, f0, f1 int32
	var cT, bv, cU, cV, cW, cX, cY, f2, bw, cZ, f3, c0, f4, bx, c1, f5 int32
	var by, f6, F, f7, h, f8, f9, c2, ga, c3, gb, c4, gc, gd, ac, ge int32
	var gf, gg, gh, G, gi, i, gj, gk, c5, gl, c6, gm, c7, gn, gp, ad int32
	var gq, gr, c8, aU, bz, gs, gt, d, gu, aV, gv, gw, gx, gy, c9, gz int32
	var gA, gB, H, bA, da, gC, gD, I, gE, j, gF, gG, db, gH, dc, gI int32
	var dd, gJ, gK, ae, de, bB, gL, J, gM, k, gN, gO, df, gP, dg, gQ int32
	var dh, gR, gS, af, di, bC, dj, gT, K, gU, l, gV, gW, dk, gX, dl int32
	var gY, dm, gZ, g0, ag, dn, do, g1, L, g2, n, g3, g4, dp, g5, dq int32
	var g6, dr, g7, g8, ah, N, ds, dt, ai, du, dv, dw, bD, A, bE, C int32
	var dx, aW, dy, bF, bG, dz, bH, dA, bI, aj, g9, O, ha, o, hb, hc int32
	var dB, hd, dC, he, dD, hf, hg, ak, hh, dE, dF, hi, hj, P, hk, p int32
	var hl, hm, dG, hn, dH, ho, dI, hp, hq, al, aX, bJ, aY, hr, dJ, dK int32
	var hs, dL, dM, ht, Q, hu, q, hv, hw, dN, hx, dO, hy, dP, hz, hA int32
	var am, hB, dQ, dR, hC, hD, R, hE, r, hF, hG, dS, hH, dT, hI, dU int32
	var hJ, hK, an, aZ, hL, hM, dV, bK, dW, dX, hN, bL, dY, hO, S, hP int32
	var s, hQ, hR, dZ, hS, d0, hT, d1, hU, hV, ao, hW, d2, d3, hX, hY int32
	var T, hZ, t, h0, h1, d4, h2, d5, h3, d6, h4, h5, ap, a0, h6, bM int32
	var d7, h7, U, h8, u, h9, ia, d8, ib, d9, ic, ea, id, ie, aq, ig int32
	var V, ih, v, ii, ij, eb, ik, ec, il, ed, im, in, ar, ee, ef, bN int32
	var eg, io, eh, as, ei, D, a1, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, bO, et, eu, ip, iq, ir, is, it, iu, iv, ev, ew, bP, a2, bQ int32
	var bR, iw, bS, ex, a3, ey, ez, ix, at, au, W, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, iy, iz, iA, iB, iC int32
	var iD, iE, eQ, eR, bT, bU, a4, eS, iF, e, iG, iH, iI, a5, iJ, iK int32
	var iL, iM, eT, iN, iO, iP, av, eU, eV, iQ, iR, X, iS, w, iT, iU int32
	var eW, iV, eX, iW, eY, iX, iY, aw, iZ, B, eZ, i0, i1, i2, Y, i3 int32
	var x, i4, i5, e0, i6, e1, i7, e2, i8, i9, ax, ja, a6, jb, f, jc int32
	var a7, jd, je, jf, jg, e3, jh, ji, jj, ay, e4, jk, jl, Z, jm, y int32
	var jn, jo, e5, jp, e6, jq, e7, jr, js, az, bV, jt, e8, ju, bW, jv int32
	var jw, bX, jx, aa, jy, z, jz, jA, e9, jB, fa, jC, fb, jD, jE, aA int32
	var c int32
	var fc, jF, aB, bY, a8, fd, bZ, jG, jH, jI, b0, fe, b1, a9, ff, b2 int64
	var ba, bb, fg, jJ, aC, b3, bc, fh, b4, jK, jL, jM, fi, jN, aD, b5 int64
	var bd, fj, b6, jO, jP, jQ, jR, jS, fk, jT, aE, b7, be, fl, b8, jU int64
	var jV, jW, fm, jX, aF, b9, bf, fn, ca, jY, jZ, j0, fo, j1, aG, cb int64
	var bg, fp, cc, j2, j3, j4, fq, j5, aH, cd, bh, fr, ce, j6, j7, j8 int64
	var fs, j9, aI, cf, bi, ft, cg, ka, kb, kc, fu, kd, aJ, ch, bj, fv int64
	var ci, ke, kf, kg, fw, kh, aK, cj, bk, fx, ck, ki, kj, kk, fy, kl int64
	var aL, cl, bl, fz, cm, km, kn, ko, fA, kp, aM, cn, bm, fB, co, kq int64
	var kr, ks, fC, kt, aN, cp, bn, fD, cq, ku, kv, kw, fE, kx, aO, cr int64
	var bo, fF, cs, ky, kz, kA, fG, kB, aP, ct, bp, fH, cu, kC, kD, kE int64
	var kF, kG, fI, kH, aQ, cv, bq, fJ, cw, kI, kJ, kK, fK, fL, kL, aR int64
	var cx, br, fM, cy, kM, kN, kO, kP, kQ, fN, kR, aS, cz, bs, fO, cA int64
	var kS, kT, kU, fP, kV, aT, cB, bt, fQ, cC, kW, kX, kY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fU, f8, gj, gF, gN, gV, g3, hb, hl, hv, hF, hQ, h0, h9, ii, iT
	_, _, _ = i4, jn, jz
	cD = 0
	fR = m.G0
	b = fR - 96
	m.G0 = b
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cE < cD {
		goto u
	}
	cF = 3
v:
	switch cF {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if cG != 0 {
		goto F
	}
	cH = 1105086
G:
	if cG != 0 {
		goto H
	}
	cI = 5
I:
	fS = m.G0
	E = fS - 16
	m.G0 = E
	fT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(fT)))
	fc = *(*int64)(unsafe.Add(a, _consts[29]))
	if fc != 0 {
		bZ = fc
		goto J
	}
	jF = *(*int64)(unsafe.Add(a, _consts[30]))
	aB = jF
K:
	if aB == -1 {
		goto L
	}
	fU = 0
	bY = aB + 1
	a8 = *(*int64)(unsafe.Add(a, _consts[30]))
	fV = base.B2i32(a8 == aB)
	if a8 == aB {
		goto M
	}
	fd = a8
N:
	*(*int64)(unsafe.Add(a, _consts[30])) = fd
	if fV == 0 {
		aB = a8
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = bY
	bZ = bY
J:
	jG = *(*int64)(unsafe.Add(a, uint32(g)))
	if bZ == jG {
		goto O
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	fW = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(fW)
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(cJ)
	if cJ != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	Fn1703(m, b+48, E+8, cH, cI)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cL = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cL
	if cL != 0 {
		goto R
	}
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
R:
	m.G0 = E + 16
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if fZ == 255 {
		c = 0
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ab = Fn1864(m, 20)
	a = m.M
	if ab != 0 {
		goto S
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return c
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	jx = m.G0
	aa = jx - 16
	m.G0 = aa
	jy = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = *(*int32)(unsafe.Add(a, uint32(jy)))
	fP = *(*int64)(unsafe.Add(a, _consts[29]))
	if fP != 0 {
		cC = fP
		goto U
	}
	kV = *(*int64)(unsafe.Add(a, _consts[30]))
	aT = kV
V:
	if aT == -1 {
		goto W
	}
	jz = 0
	cB = aT + 1
	bt = *(*int64)(unsafe.Add(a, _consts[30]))
	jA = base.B2i32(bt == aT)
	if bt == aT {
		goto X
	}
	fQ = bt
Y:
	*(*int64)(unsafe.Add(a, _consts[30])) = fQ
	if jA == 0 {
		aT = bt
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cB
	cC = cB
U:
	kW = *(*int64)(unsafe.Add(a, uint32(z)))
	if cC == kW {
		goto Z
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	jB = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(jB)
	*(*uint8)(unsafe.Add(a, uint32(aa)+15)) = uint8(e9)
	if e9 != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(z))) = cC
ab:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = z
	Fn1703(m, b+48, aa+8, 1105117, 1)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fb = jC + -1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fb
	if fb != 0 {
		goto ac
	}
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(jD)
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
ac:
	m.G0 = aa + 16
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if jE == 255 {
		goto ad
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aA = Fn1864(m, 20)
	a = m.M
	if aA != 0 {
		goto ae
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if N == 0 {
		c = bX
		goto a
	}
	Fn1868(m, aj)
	a = m.M
	c = bX
	goto a
g:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if jv == 0 {
		c = bW
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, jw)
	a = m.M
	c = bW
	goto a
h:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, ju)
	a = m.M
	c = e8
	goto a
i:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if jt == 0 {
		c = bV
		goto a
	}
	e8 = bV
	goto h
E:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i2 = m.G0
	Y = i2 - 16
	m.G0 = Y
	i3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = *(*int32)(unsafe.Add(a, uint32(i3)))
	fL = *(*int64)(unsafe.Add(a, _consts[29]))
	if fL != 0 {
		cy = fL
		goto af
	}
	kL = *(*int64)(unsafe.Add(a, _consts[30]))
	aR = kL
ag:
	if aR == -1 {
		goto ah
	}
	i4 = 0
	cx = aR + 1
	br = *(*int64)(unsafe.Add(a, _consts[30]))
	i5 = base.B2i32(br == aR)
	if br == aR {
		goto ai
	}
	fM = br
aj:
	*(*int64)(unsafe.Add(a, _consts[30])) = fM
	if i5 == 0 {
		aR = br
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cx
	cy = cx
af:
	kM = *(*int64)(unsafe.Add(a, uint32(x)))
	if cy == kM {
		goto ak
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(Y)+15)) = uint8(e0)
	if e0 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(x))) = cy
am:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = x
	Fn1703(m, b+48, Y+8, 1105100, 1)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e2 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e2
	if e2 != 0 {
		goto an
	}
	i8 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(i8)
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
an:
	m.G0 = Y + 16
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if i9 == 255 {
		goto ao
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ax = Fn1864(m, 20)
	a = m.M
	if ax != 0 {
		goto ap
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	iZ = m.G0
	B = iZ - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(B))) = 1107644
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 1107628
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b + 95
	fK = 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = base.I64_extend_i32_u(int32(14))<<(uint(fK)%64) | base.I64_extend_i32_u(B+8)
	eZ = 16
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(eZ)<<(uint(fK)%64) | base.I64_extend_i32_u(B)
	Fn92(m, 1050157, B+eZ, 1107700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn34(m, 4, dt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d7 = 1
	h7 = m.G0
	U = h7 - 16
	m.G0 = U
	h8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = *(*int32)(unsafe.Add(a, uint32(h8)))
	fE = *(*int64)(unsafe.Add(a, _consts[29]))
	if fE != 0 {
		cs = fE
		goto av
	}
	kx = *(*int64)(unsafe.Add(a, _consts[30]))
	aO = kx
aw:
	if aO == -1 {
		goto ax
	}
	h9 = 0
	cr = aO + 1
	bo = *(*int64)(unsafe.Add(a, _consts[30]))
	ia = base.B2i32(bo == aO)
	if bo == aO {
		goto ay
	}
	fF = bo
az:
	*(*int64)(unsafe.Add(a, _consts[30])) = fF
	if ia == 0 {
		aO = bo
		goto aw
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cr
	cs = cr
av:
	ky = *(*int64)(unsafe.Add(a, uint32(u)))
	if cs == ky {
		goto aA
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(ib)
	*(*uint8)(unsafe.Add(a, uint32(U)+15)) = uint8(d8)
	if d8 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(u))) = cs
aC:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	Fn1703(m, b+48, U+8, 1105100, d7)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ea = ic + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ea
	if ea != 0 {
		goto aD
	}
	id = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(id)
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
aD:
	m.G0 = U + 16
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ie == 255 {
		goto aE
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aq = Fn1864(m, 20)
	a = m.M
	if aq != 0 {
		goto aF
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dV = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bK == dV {
		bL = cD
		dY = dV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = 1
	dY = hN
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	Fn1153(m, b+48, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	hO = m.G0
	S = hO - 16
	m.G0 = S
	hP = *(*int32)(unsafe.Add(a, uint32(b+80)))
	s = *(*int32)(unsafe.Add(a, uint32(hP)))
	fA = *(*int64)(unsafe.Add(a, _consts[29]))
	if fA != 0 {
		co = fA
		goto aH
	}
	kp = *(*int64)(unsafe.Add(a, _consts[30]))
	aM = kp
aI:
	if aM == -1 {
		goto aJ
	}
	hQ = 0
	cn = aM + 1
	bm = *(*int64)(unsafe.Add(a, _consts[30]))
	hR = base.B2i32(bm == aM)
	if bm == aM {
		goto aK
	}
	fB = bm
aL:
	*(*int64)(unsafe.Add(a, _consts[30])) = fB
	if hR == 0 {
		aM = bm
		goto aI
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cn
	co = cn
aH:
	kq = *(*int64)(unsafe.Add(a, uint32(s)))
	if co == kq {
		goto aM
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(hS)
	*(*uint8)(unsafe.Add(a, uint32(S)+15)) = uint8(dZ)
	if dZ != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(s))) = co
aO:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = s
	Fn1703(m, b+72, S+8, 1105100, 1)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d1 = hT + -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d1
	if d1 != 0 {
		goto aP
	}
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(hU)
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
aP:
	m.G0 = S + 16
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if hV == 255 {
		goto aQ
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ao = Fn1864(m, 20)
	a = m.M
	if ao != 0 {
		goto aR
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aY != 0 {
		goto aS
	}
	dJ = bJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	hs = 0
	dL = base.B2i32(aY != hs)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dM = b + 8
	Fn1152(m, b+48, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ht = m.G0
	Q = ht - 16
	m.G0 = Q
	hu = *(*int32)(unsafe.Add(a, uint32(dM)))
	q = *(*int32)(unsafe.Add(a, uint32(hu)))
	fw = *(*int64)(unsafe.Add(a, _consts[29]))
	if fw != 0 {
		ck = fw
		goto aU
	}
	kh = *(*int64)(unsafe.Add(a, _consts[30]))
	aK = kh
aV:
	if aK == -1 {
		goto aW
	}
	hv = 0
	cj = aK + 1
	bk = *(*int64)(unsafe.Add(a, _consts[30]))
	hw = base.B2i32(bk == aK)
	if bk == aK {
		goto aX
	}
	fx = bk
aY:
	*(*int64)(unsafe.Add(a, _consts[30])) = fx
	if hw == 0 {
		aK = bk
		goto aV
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cj
	ck = cj
aU:
	ki = *(*int64)(unsafe.Add(a, uint32(q)))
	if ck == ki {
		goto aZ
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	hx = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(hx)
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(dN)
	if dN != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = ck
a1:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = q
	Fn1703(m, b+80, Q+8, 1105100, 1)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = hy + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dP
	if dP != 0 {
		goto a2
	}
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(hz)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
a2:
	m.G0 = Q + 16
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if hA == 255 {
		goto a3
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b+8)))
	am = Fn1864(m, 20)
	a = m.M
	if am != 0 {
		goto a4
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N != 0 {
		goto a5
	}
	bI = 0
	aj = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	g9 = m.G0
	O = g9 - 16
	m.G0 = O
	ha = *(*int32)(unsafe.Add(a, uint32(b+48)))
	o = *(*int32)(unsafe.Add(a, uint32(ha)))
	fs = *(*int64)(unsafe.Add(a, _consts[29]))
	if fs != 0 {
		cg = fs
		goto a6
	}
	j9 = *(*int64)(unsafe.Add(a, _consts[30]))
	aI = j9
a7:
	if aI == -1 {
		goto a8
	}
	hb = 0
	cf = aI + 1
	bi = *(*int64)(unsafe.Add(a, _consts[30]))
	hc = base.B2i32(bi == aI)
	if bi == aI {
		goto a9
	}
	ft = bi
ba:
	*(*int64)(unsafe.Add(a, _consts[30])) = ft
	if hc == 0 {
		aI = bi
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cf
	cg = cf
a6:
	ka = *(*int64)(unsafe.Add(a, uint32(o)))
	if cg == ka {
		goto bb
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(O)+15)) = uint8(dB)
	if dB != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = cg
bd:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = o
	Fn1703(m, b+80, O+8, 1105100, 1)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dD = he + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dD
	if dD != 0 {
		goto be
	}
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(hf)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
be:
	m.G0 = O + 16
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if hg == 255 {
		goto bf
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b+48)))
	ak = Fn1864(m, 20)
	a = m.M
	if ak != 0 {
		goto bg
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gL = m.G0
	J = gL - 16
	m.G0 = J
	gM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(gM)))
	fm = *(*int64)(unsafe.Add(a, _consts[29]))
	if fm != 0 {
		ca = fm
		goto bh
	}
	jX = *(*int64)(unsafe.Add(a, _consts[30]))
	aF = jX
bi:
	if aF == -1 {
		goto bj
	}
	gN = 0
	b9 = aF + 1
	bf = *(*int64)(unsafe.Add(a, _consts[30]))
	gO = base.B2i32(bf == aF)
	if bf == aF {
		goto bk
	}
	fn = bf
bl:
	*(*int64)(unsafe.Add(a, _consts[30])) = fn
	if gO == 0 {
		aF = bf
		goto bi
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = b9
	ca = b9
bh:
	jY = *(*int64)(unsafe.Add(a, uint32(k)))
	if ca == jY {
		goto bm
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(J)+15)) = uint8(df)
	if df != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = ca
bo:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	Fn1703(m, b+48, J+8, 1105099, 1)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dh = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dh
	if dh != 0 {
		goto bp
	}
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(gR)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
bp:
	m.G0 = J + 16
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gS == 255 {
		goto bq
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	af = Fn1864(m, 20)
	a = m.M
	if af != 0 {
		goto br
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gh = m.G0
	G = gh - 16
	m.G0 = G
	gi = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = *(*int32)(unsafe.Add(a, uint32(gi)))
	fi = *(*int64)(unsafe.Add(a, _consts[29]))
	if fi != 0 {
		b6 = fi
		goto bs
	}
	jN = *(*int64)(unsafe.Add(a, _consts[30]))
	aD = jN
bt:
	if aD == -1 {
		goto bu
	}
	gj = 0
	b5 = aD + 1
	bd = *(*int64)(unsafe.Add(a, _consts[30]))
	gk = base.B2i32(bd == aD)
	if bd == aD {
		goto bv
	}
	fj = bd
bw:
	*(*int64)(unsafe.Add(a, _consts[30])) = fj
	if gk == 0 {
		aD = bd
		goto bt
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = b5
	b6 = b5
bs:
	jO = *(*int64)(unsafe.Add(a, uint32(i)))
	if b6 == jO {
		goto bx
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gl)
	*(*uint8)(unsafe.Add(a, uint32(G)+15)) = uint8(c5)
	if c5 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = b6
bz:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	Fn1703(m, b+48, G+8, 1105100, 1)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c7 = gm + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c7
	if c7 != 0 {
		goto bA
	}
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(gn)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
bA:
	m.G0 = G + 16
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gp == 255 {
		goto bB
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ad = Fn1864(m, 20)
	a = m.M
	if ad != 0 {
		goto bC
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gg = Fn1159(m, l1, ge, gf)
	a = m.M
	c = gg
	goto a
w:
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fe = b0 >> 63
	b1 = b0 ^ fe - fe
	if uint64(b1) < 10000 {
		bv = 20
		ba = b1
		goto bD
	}
	bu = 20
	a9 = b1
bE:
	cM = b + 8 + bu
	cN = -4
	ff = 10000
	b2 = base.I64_div_u_s(a9, ff)
	cO = base.I32_wrap_i64(a9 - b2*ff)
	cP = 65535
	cQ = 100
	cR = base.I32_div_u_s(cO&cP, cQ)
	cS = 1
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<(uint(cS)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(cM+cN))) = uint16(f0)
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32((cO-cR*cQ)&cP<<(uint(cS)%32))+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(cM+-2))) = uint16(f1)
	cT = bu + cN
	if 99999999 < uint64(a9) {
		bu = cT
		a9 = b2
		goto bE
	}
	bv = cT
	ba = b2
bD:
	if uint64(ba) <= 99 {
		bw = bv
		bb = ba
		goto bF
	}
	cU = bv + -2
	cV = base.I32_wrap_i64(ba)
	cW = 65535
	cX = 100
	cY = base.I32_div_u_s(cV&cW, cX)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32((cV-cY*cX)&cW<<1)+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+cU))) = uint16(f2)
	bw = cU
	bb = base.I64_extend_i32_u(cY)
bF:
	if uint64(bb) < 10 {
		goto bG
	}
	cZ = bw + -2
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bb)<<1)+uint32(_consts[32]))))
	*(*uint16)(unsafe.Add(a, uint32(b+8+cZ))) = uint16(f3)
	bx = cZ
bH:
	if -1 < b0 {
		by = bx
		goto bI
	}
	c1 = bx + -1
	f5 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+8+c1))) = uint8(f5)
	by = c1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	f6 = m.G0
	F = f6 - 16
	m.G0 = F
	f7 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	h = *(*int32)(unsafe.Add(a, uint32(f7)))
	fg = *(*int64)(unsafe.Add(a, _consts[29]))
	if fg != 0 {
		b4 = fg
		goto bJ
	}
	jJ = *(*int64)(unsafe.Add(a, _consts[30]))
	aC = jJ
bK:
	if aC == -1 {
		goto bL
	}
	f8 = 0
	b3 = aC + 1
	bc = *(*int64)(unsafe.Add(a, _consts[30]))
	f9 = base.B2i32(bc == aC)
	if bc == aC {
		goto bM
	}
	fh = bc
bN:
	*(*int64)(unsafe.Add(a, _consts[30])) = fh
	if f9 == 0 {
		aC = bc
		goto bK
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = b3
	b4 = b3
bJ:
	jK = *(*int64)(unsafe.Add(a, uint32(h)))
	if b4 == jK {
		goto bO
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ga)
	*(*uint8)(unsafe.Add(a, uint32(F)+15)) = uint8(c2)
	if c2 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = b4
bQ:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h
	Fn1703(m, b+48, F+8, b+8+by, 20-by)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c4 = gb + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c4
	if c4 != 0 {
		goto bR
	}
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(gc)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
bR:
	m.G0 = F + 16
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gd == 255 {
		c = 0
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ac = Fn1864(m, 20)
	a = m.M
	if ac != 0 {
		goto bS
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cF = cE ^ -2147483648
	goto v
F:
	cH = 1105091
	goto G
H:
	cI = 4
	goto I
bT:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1598(m, 0, E+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fd = bY
	goto N
O:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cK == -1 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cK + 1
	goto Q
bU:
	c = ab
	goto a
S:
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+4)) = jI
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	goto bU
bG:
	c0 = bw + -1
	f4 = base.I32_wrap_i64(bb) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+8+c0))) = uint8(f4)
	bx = c0
	goto bH
bV:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn1598(m, 0, F+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	fh = b3
	goto bN
bO:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c3 == -1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c3 + 1
	goto bQ
bW:
	c = ac
	goto a
bS:
	*(*int64)(unsafe.Add(a, uint32(ac)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	goto bW
bX:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn1598(m, 0, G+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	fj = b5
	goto bw
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c6 == -1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c6 + 1
	goto bz
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	gq = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(gq)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1107604
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
	gr = Fn237(m, l0, b+8)
	a = m.M
	if gr != 0 {
		goto aq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aU = b + 80
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gt = m.G0
	d = gt - 16
	m.G0 = d
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gu == 1 {
		goto bY
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if gv == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	Fn1734(m, d, d+8, 1105101, 1)
	a = m.M
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gw == 255 {
		goto k
	}
	jR = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jR
	gx = Fn1550(m, d+8)
	a = m.M
	H = gx
b:
	m.G0 = d + 16
	if H == 0 {
		goto bZ
	}
	if c8 == 0 {
		c = H
		goto a
	}
	Fn1868(m, bz)
	a = m.M
	c = H
	goto a
b0:
	c = ad
	goto a
bC:
	*(*int64)(unsafe.Add(a, uint32(ad)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = jQ
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	goto b0
bZ:
	if c8 != 0 {
		Fn1868(m, bz)
		a = m.M
	}
	bA = 0
	da = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if da&65280 == bA {
		c = bA
		goto a
	}
	if da&1 != 0 {
		c = bA
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	gD = m.G0
	I = gD - 16
	m.G0 = I
	gE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = *(*int32)(unsafe.Add(a, uint32(gE)))
	fk = *(*int64)(unsafe.Add(a, _consts[29]))
	if fk != 0 {
		b8 = fk
		goto b1
	}
	jT = *(*int64)(unsafe.Add(a, _consts[30]))
	aE = jT
b2:
	if aE == -1 {
		goto b3
	}
	gF = 0
	b7 = aE + 1
	be = *(*int64)(unsafe.Add(a, _consts[30]))
	gG = base.B2i32(be == aE)
	if be == aE {
		goto b4
	}
	fl = be
b5:
	*(*int64)(unsafe.Add(a, _consts[30])) = fl
	if gG == 0 {
		aE = be
		goto b2
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = b7
	b8 = b7
b1:
	jU = *(*int64)(unsafe.Add(a, uint32(j)))
	if b8 == jU {
		goto b6
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(gH)
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(db)
	if db != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = b8
b8:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	Fn1703(m, b+48, I+8, 1105084, 1)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dd = gI + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dd
	if dd != 0 {
		goto b9
	}
	gJ = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(gJ)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
b9:
	m.G0 = I + 16
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if gK == 255 {
		c = 0
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ae = Fn1864(m, 20)
	a = m.M
	if ae != 0 {
		goto ca
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gy = 2
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(gy)
	c9 = Fn1159(m, aV, 1102612, 7)
	a = m.M
	if c9 != 0 {
		H = c9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	Fn1734(m, d, d+8, 1105116, 1)
	a = m.M
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gz != 255 {
		jS = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = jS
		gA = Fn1550(m, d+8)
		a = m.M
		H = gA
		goto b
	}
	gB = Fn1159(m, aV, bz, gs)
	a = m.M
	H = gB
	goto b
cb:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn1598(m, 0, I+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	fl = b7
	goto b5
b6:
	dc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dc == -1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dc + 1
	goto b8
cc:
	c = ae
	goto a
ca:
	*(*int64)(unsafe.Add(a, uint32(ae)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = jW
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	goto cc
cd:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn1598(m, 0, J+15, 1063164, 1126710, 65, 1126744)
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
	fn = b9
	goto bl
bm:
	dg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dg == -1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dg + 1
	goto bo
bq:
	if bB == 0 {
		goto T
	}
	di = Fn1158(m, de, l1)
	a = m.M
	if di != 0 {
		c = di
		goto a
	}
	if bB == 1 {
		goto l
	}
	bC = de + 16
	dj = bB<<4 + -16
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	gT = m.G0
	K = gT - 16
	m.G0 = K
	gU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(gU)))
	fo = *(*int64)(unsafe.Add(a, _consts[29]))
	if fo != 0 {
		cc = fo
		goto cf
	}
	j1 = *(*int64)(unsafe.Add(a, _consts[30]))
	aG = j1
cg:
	if aG == -1 {
		goto ch
	}
	gV = 0
	cb = aG + 1
	bg = *(*int64)(unsafe.Add(a, _consts[30]))
	gW = base.B2i32(bg == aG)
	if bg == aG {
		goto ci
	}
	fp = bg
cj:
	*(*int64)(unsafe.Add(a, _consts[30])) = fp
	if gW == 0 {
		aG = bg
		goto cg
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cb
	cc = cb
cf:
	j2 = *(*int64)(unsafe.Add(a, uint32(l)))
	if cc == j2 {
		goto ck
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	gX = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(gX)
	*(*uint8)(unsafe.Add(a, uint32(K)+15)) = uint8(dk)
	if dk != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = cc
cm:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	Fn1703(m, b+48, K+8, 1105101, 1)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dm = gY + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dm
	if dm != 0 {
		goto cn
	}
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(gZ)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
cn:
	m.G0 = K + 16
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if g0 == 255 {
		goto co
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ag = Fn1864(m, 20)
	a = m.M
	if ag != 0 {
		goto cp
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	c = af
	goto a
br:
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = j0
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	goto cq
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g1 = m.G0
	L = g1 - 16
	m.G0 = L
	g2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = *(*int32)(unsafe.Add(a, uint32(g2)))
	fq = *(*int64)(unsafe.Add(a, _consts[29]))
	if fq != 0 {
		ce = fq
		goto cr
	}
	j5 = *(*int64)(unsafe.Add(a, _consts[30]))
	aH = j5
cs:
	if aH == -1 {
		goto ct
	}
	g3 = 0
	cd = aH + 1
	bh = *(*int64)(unsafe.Add(a, _consts[30]))
	g4 = base.B2i32(bh == aH)
	if bh == aH {
		goto cu
	}
	fr = bh
cv:
	*(*int64)(unsafe.Add(a, _consts[30])) = fr
	if g4 == 0 {
		aH = bh
		goto cs
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cd
	ce = cd
cr:
	j6 = *(*int64)(unsafe.Add(a, uint32(n)))
	if ce == j6 {
		goto cw
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(dp)
	if dp != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = ce
cy:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	Fn1703(m, b+48, L+8, 1105117, 1)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dr = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dr
	if dr != 0 {
		goto cz
	}
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(g7)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
cz:
	m.G0 = L + 16
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if g8 == 255 {
		c = 0
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ah = Fn1864(m, 20)
	a = m.M
	if ah != 0 {
		goto cA
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	goto l
cC:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn1598(m, 0, K+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	fp = cb
	goto cj
ck:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dl == -1 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dl + 1
	goto cm
co:
	dn = Fn1158(m, bC, l1)
	a = m.M
	if dn != 0 {
		c = dn
		goto a
	}
	do = dj + -16
	if do != 0 {
		bC = bC + 16
		dj = do
		goto ce
	}
	goto cB
cD:
	c = ag
	goto a
cp:
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	goto cD
cE:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn1598(m, 0, L+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	fr = cd
	goto cv
cw:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dq == -1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dq + 1
	goto cy
cF:
	c = ah
	goto a
cA:
	*(*int64)(unsafe.Add(a, uint32(ah)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	goto cF
a5:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dt = N << 2
	ai = Fn1865(m, dt)
	a = m.M
	if ai == 0 {
		goto ar
	}
	du = (N + -1) & 268435455
	dv = du + 1
	dw = 7
	bD = dv & dw
	if uint32(du) < uint32(dw) {
		dy = ds
		bF = 0
		goto cG
	}
	A = ds
	bE = 0
cH:
	C = ai + bE<<2
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = A + 112
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = A + 96
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = A + 80
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A + 64
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A + 48
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A + 32
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	dx = A + 128
	aW = bE + 8
	if aW != dv&536870904 {
		A = dx
		bE = aW
		goto cH
	}
	if bD == 0 {
		bI = aW
		aj = ai
		goto j
	}
	dy = dx
	bF = aW
cG:
	bG = ai + bF<<2
	dz = bD
	bH = dy
cI:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	dA = dz + -1
	if dA != 0 {
		bG = bG + 4
		dz = dA
		bH = bH + 16
		goto cI
	}
	bI = bF + bD
	aj = ai
	goto j
cJ:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn1598(m, 0, O+15, 1063164, 1126710, 65, 1126744)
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
	ft = cf
	goto ba
bb:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dC == -1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dC + 1
	goto bd
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	hh = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(hh)
	dE = Fn1161(m, b+72, 1102627, b+8)
	a = m.M
	if dE != 0 {
		bX = dE
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dF&1 != 0 {
		goto as
	}
	if dF&65280 != 0 {
		goto cK
	}
	aX = 0
m:
	if N == 0 {
		c = aX
		goto a
	}
	Fn1868(m, aj)
	a = m.M
	c = aX
	goto a
cL:
	bX = ak
	goto f
bg:
	*(*int64)(unsafe.Add(a, uint32(ak)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = kc
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	goto cL
cK:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi
	hj = m.G0
	P = hj - 16
	m.G0 = P
	hk = *(*int32)(unsafe.Add(a, uint32(b+48)))
	p = *(*int32)(unsafe.Add(a, uint32(hk)))
	fu = *(*int64)(unsafe.Add(a, _consts[29]))
	if fu != 0 {
		ci = fu
		goto cM
	}
	kd = *(*int64)(unsafe.Add(a, _consts[30]))
	aJ = kd
cN:
	if aJ == -1 {
		goto cO
	}
	hl = 0
	ch = aJ + 1
	bj = *(*int64)(unsafe.Add(a, _consts[30]))
	hm = base.B2i32(bj == aJ)
	if bj == aJ {
		goto cP
	}
	fv = bj
cQ:
	*(*int64)(unsafe.Add(a, _consts[30])) = fv
	if hm == 0 {
		aJ = bj
		goto cN
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = ch
	ci = ch
cM:
	ke = *(*int64)(unsafe.Add(a, uint32(p)))
	if ci == ke {
		goto cR
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(hn)
	*(*uint8)(unsafe.Add(a, uint32(P)+15)) = uint8(dG)
	if dG != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = ci
cT:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = p
	Fn1703(m, b+80, P+8, 1105084, 1)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dI = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dI
	if dI != 0 {
		goto cU
	}
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(hp)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
cU:
	m.G0 = P + 16
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if hq == 255 {
		aX = 0
		goto m
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b+48)))
	al = Fn1864(m, 20)
	a = m.M
	if al != 0 {
		goto cV
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn1598(m, 0, P+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	fv = ch
	goto cQ
cR:
	dH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dH == -1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dH + 1
	goto cT
cX:
	aX = al
	goto m
cV:
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = kg
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	goto cX
aS:
	dJ = hr
	goto aT
cY:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn1598(m, 0, Q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	fx = cj
	goto aY
aZ:
	dO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dO == -1 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dO + 1
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	hB = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(hB)
	dQ = Fn1161(m, b+72, 1102623, b+48)
	a = m.M
	if dQ != 0 {
		bW = dQ
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dR&1 != 0 {
		goto at
	}
	if dR&65280 != 0 {
		goto cZ
	}
	aZ = 0
n:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if hL == 0 {
		c = aZ
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1868(m, hM)
	a = m.M
	c = aZ
	goto a
c0:
	bW = am
	goto g
a4:
	*(*int64)(unsafe.Add(a, uint32(am)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+4)) = kk
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	goto c0
cZ:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hC
	hD = m.G0
	R = hD - 16
	m.G0 = R
	hE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = *(*int32)(unsafe.Add(a, uint32(hE)))
	fy = *(*int64)(unsafe.Add(a, _consts[29]))
	if fy != 0 {
		cm = fy
		goto c1
	}
	kl = *(*int64)(unsafe.Add(a, _consts[30]))
	aL = kl
c2:
	if aL == -1 {
		goto c3
	}
	hF = 0
	cl = aL + 1
	bl = *(*int64)(unsafe.Add(a, _consts[30]))
	hG = base.B2i32(bl == aL)
	if bl == aL {
		goto c4
	}
	fz = bl
c5:
	*(*int64)(unsafe.Add(a, _consts[30])) = fz
	if hG == 0 {
		aL = bl
		goto c2
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cl
	cm = cl
c1:
	km = *(*int64)(unsafe.Add(a, uint32(r)))
	if cm == km {
		goto c6
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	hH = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(hH)
	*(*uint8)(unsafe.Add(a, uint32(R)+15)) = uint8(dS)
	if dS != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(r))) = cm
c8:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = r
	Fn1703(m, b+80, R+8, 1105084, 1)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dU = hI + -1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dU
	if dU != 0 {
		goto c9
	}
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(hJ)
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
c9:
	m.G0 = R + 16
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if hK == 255 {
		aZ = 0
		goto n
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b+8)))
	an = Fn1864(m, 20)
	a = m.M
	if an != 0 {
		goto da
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn1598(m, 0, R+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	fz = cl
	goto c5
c6:
	dT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dT == -1 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dT + 1
	goto c8
dc:
	aZ = an
	goto n
da:
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	goto dc
dd:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn1598(m, 0, S+15, 1063164, 1126710, 65, 1126744)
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
	fB = cn
	goto aL
aM:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if d0 == -1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d0 + 1
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	hW = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(hW)
	d2 = Fn1162(m, b+64, b+48)
	a = m.M
	if d2 != 0 {
		bV = d2
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d3&1 != 0 {
		goto au
	}
	if d3&65280 != 0 {
		goto de
	}
	a0 = 0
o:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h6 == 0 {
		c = a0
		goto a
	}
	e8 = a0
	goto h
df:
	bV = ao
	goto i
aR:
	*(*int64)(unsafe.Add(a, uint32(ao)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	goto df
de:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = m.G0
	T = hY - 16
	m.G0 = T
	hZ = *(*int32)(unsafe.Add(a, uint32(b+80)))
	t = *(*int32)(unsafe.Add(a, uint32(hZ)))
	fC = *(*int64)(unsafe.Add(a, _consts[29]))
	if fC != 0 {
		cq = fC
		goto dg
	}
	kt = *(*int64)(unsafe.Add(a, _consts[30]))
	aN = kt
dh:
	if aN == -1 {
		goto di
	}
	h0 = 0
	cp = aN + 1
	bn = *(*int64)(unsafe.Add(a, _consts[30]))
	h1 = base.B2i32(bn == aN)
	if bn == aN {
		goto dj
	}
	fD = bn
dk:
	*(*int64)(unsafe.Add(a, _consts[30])) = fD
	if h1 == 0 {
		aN = bn
		goto dh
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cp
	cq = cp
dg:
	ku = *(*int64)(unsafe.Add(a, uint32(t)))
	if cq == ku {
		goto dl
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	h2 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(h2)
	*(*uint8)(unsafe.Add(a, uint32(T)+15)) = uint8(d4)
	if d4 != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(t))) = cq
dn:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = t
	Fn1703(m, b+72, T+8, 1105084, 1)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d6 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d6
	if d6 != 0 {
		goto do
	}
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(h4)
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
do:
	m.G0 = T + 16
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if h5 == 255 {
		a0 = 0
		goto o
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ap = Fn1864(m, 20)
	a = m.M
	if ap != 0 {
		goto dp
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	Fn1598(m, 0, T+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	fD = cp
	goto dk
dl:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d5 == -1 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d5 + 1
	goto dn
dr:
	a0 = ap
	goto o
dp:
	*(*int64)(unsafe.Add(a, uint32(ap)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	goto dr
ds:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1598(m, 0, U+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fF = cr
	goto az
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d9 == -1 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d9 + 1
	goto aC
aE:
	if bM != 0 {
		ee = d7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ig = m.G0
	V = ig - 16
	m.G0 = V
	ih = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = *(*int32)(unsafe.Add(a, uint32(ih)))
	fG = *(*int64)(unsafe.Add(a, _consts[29]))
	if fG != 0 {
		cu = fG
		goto dt
	}
	kB = *(*int64)(unsafe.Add(a, _consts[30]))
	aP = kB
du:
	if aP == -1 {
		goto dv
	}
	ii = 0
	ct = aP + 1
	bp = *(*int64)(unsafe.Add(a, _consts[30]))
	ij = base.B2i32(bp == aP)
	if bp == aP {
		goto dw
	}
	fH = bp
dx:
	*(*int64)(unsafe.Add(a, _consts[30])) = fH
	if ij == 0 {
		aP = bp
		goto du
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = ct
	cu = ct
dt:
	kC = *(*int64)(unsafe.Add(a, uint32(v)))
	if cu == kC {
		goto dy
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(ik)
	*(*uint8)(unsafe.Add(a, uint32(V)+15)) = uint8(eb)
	if eb != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(v))) = cu
dA:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = v
	Fn1703(m, b+48, V+8, 1105084, 1)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ed = il + -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ed
	if ed != 0 {
		goto dB
	}
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(im)
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
dB:
	m.G0 = V + 16
	in = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if in == 255 {
		goto dC
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b+8)))
	ar = Fn1864(m, 20)
	a = m.M
	if ar != 0 {
		goto dD
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	c = aq
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = kA
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	goto dE
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(ee)
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ef)
	if bM == ef {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bN == 0 {
		goto c
	}
	eg = 0
	io = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eh = base.B2i32(bN != eg)
	as = bN
	ei = bM
	D = io
	a1 = eg
dF:
	if eh&1 == 0 {
		goto dG
	}
	if a1 == 0 {
		goto dH
	}
	a2 = a1
	bQ = as
	bR = D
dI:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+314)))
	if uint32(iw) <= uint32(bR) {
		goto dJ
	}
	at = a2
	au = bR
	W = bQ
dK:
	if W != 0 {
		goto dL
	}
	bT = au + 1
	bU = at
q:
	a4 = b + 80
	eS = at + au*12 + 180
	iF = m.G0
	e = iF - 16
	m.G0 = e
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if iG == 1 {
		goto dM
	}
	iH = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+1)))
	if iJ == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	Fn1734(m, e, e+8, 1105101, 1)
	a = m.M
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iK == 255 {
		goto r
	}
	kF = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kF
	iL = Fn1550(m, e+8)
	a = m.M
	av = iL
d:
	m.G0 = e + 16
	if av == 0 {
		goto dN
	}
	c = av
	goto a
dO:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn1598(m, 0, V+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	fH = ct
	goto dx
dy:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ec == -1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ec + 1
	goto dA
dC:
	ee = 0
	goto p
dP:
	c = ar
	goto a
dD:
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+4)) = kE
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	goto dP
c:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eV&1 != 0 {
		goto dQ
	}
	if eV&65280 != 0 {
		goto dR
	}
	c = 0
	goto a
dN:
	eU = ei + -1
	if eU != 0 {
		eh = 1
		as = 0
		ei = eU
		D = bT
		a1 = bU
		goto dF
	}
	goto c
dG:
	Fn80(m, 1070412, 43, 1106712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	ej = 0
	if D == ej {
		bP = as
		goto s
	}
	ek = D & 7
	if ek == 0 {
		es = D
		bO = as
		goto dS
	}
	el = D
	em = ek
	en = as
dT:
	eo = -1
	ep = el + eo
	eq = *(*int32)(unsafe.Add(a, uint32(en)+320))
	er = em + eo
	if er != 0 {
		el = ep
		em = er
		en = eq
		goto dT
	}
	es = ep
	bO = eq
dS:
	if uint32(D) < 8 {
		bP = bO
		goto s
	}
	et = es
	eu = bO
dU:
	ip = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+320))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+320))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+320))
	it = *(*int32)(unsafe.Add(a, uint32(is)+320))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+320))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+320))
	ev = *(*int32)(unsafe.Add(a, uint32(iv)+320))
	ew = et + -8
	if ew != 0 {
		et = ew
		eu = ev
		goto dU
	}
	bP = ev
s:
	a2 = bP
	bQ = ej
	bR = 0
	goto dI
dV:
	Fn80(m, 1070412, 43, 1105584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	bS = a2
	ex = bQ
dW:
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+176))
	if a3 == 0 {
		goto dV
	}
	ey = ex + 1
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+312)))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+314)))
	if uint32(ix) <= uint32(ez) {
		bS = a3
		ex = ey
		goto dW
	}
	at = a3
	au = ez
	W = ey
	goto dK
dL:
	eA = at + au<<2 + 324
	eB = W & 7
	if eB != 0 {
		goto dX
	}
	eK = W
	eL = eA
	eM = a1
dY:
	eN = 0
	if uint32(W) < 8 {
		bT = eN
		bU = eM
		goto q
	}
	eO = eK
	eP = eL
dZ:
	iy = *(*int32)(unsafe.Add(a, uint32(eP)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+320))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+320))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+320))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+320))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+320))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+320))
	eQ = *(*int32)(unsafe.Add(a, uint32(iE)+320))
	eR = eO + -8
	if eR != 0 {
		eO = eR
		eP = eQ + 320
		goto dZ
	}
	bT = eN
	bU = eQ
	goto q
dX:
	eC = W
	eD = eA
	eE = eB
d0:
	eF = -1
	eG = eC + eF
	eH = *(*int32)(unsafe.Add(a, uint32(eD)))
	eI = eH + 320
	eJ = eE + eF
	if eJ != 0 {
		eC = eG
		eD = eI
		eE = eJ
		goto d0
	}
	eK = eG
	eL = eI
	eM = eH
	goto dY
dM:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iM = 2
	*(*uint8)(unsafe.Add(a, uint32(a4)+1)) = uint8(iM)
	eT = Fn1159(m, a5, iI, iH)
	a = m.M
	if eT != 0 {
		av = eT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	Fn1734(m, e, e+8, 1105116, 1)
	a = m.M
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iN != 255 {
		kG = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = kG
		iO = Fn1550(m, e+8)
		a = m.M
		av = iO
		goto d
	}
	iP = Fn1158(m, at+au<<4, a5)
	a = m.M
	av = iP
	goto d
dQ:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iQ
	iR = m.G0
	X = iR - 16
	m.G0 = X
	iS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	w = *(*int32)(unsafe.Add(a, uint32(iS)))
	fI = *(*int64)(unsafe.Add(a, _consts[29]))
	if fI != 0 {
		cw = fI
		goto d1
	}
	kH = *(*int64)(unsafe.Add(a, _consts[30]))
	aQ = kH
d2:
	if aQ == -1 {
		goto d3
	}
	iT = 0
	cv = aQ + 1
	bq = *(*int64)(unsafe.Add(a, _consts[30]))
	iU = base.B2i32(bq == aQ)
	if bq == aQ {
		goto d4
	}
	fJ = bq
d5:
	*(*int64)(unsafe.Add(a, _consts[30])) = fJ
	if iU == 0 {
		aQ = bq
		goto d2
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cv
	cw = cv
d1:
	kI = *(*int64)(unsafe.Add(a, uint32(w)))
	if cw == kI {
		goto d6
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	iV = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(iV)
	*(*uint8)(unsafe.Add(a, uint32(X)+15)) = uint8(eW)
	if eW != 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = cw
d8:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = w
	Fn1703(m, b+48, X+8, 1105084, 1)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eY = iW + -1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = eY
	if eY != 0 {
		goto d9
	}
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(iX)
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
d9:
	m.G0 = X + 16
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if iY == 255 {
		c = 0
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aw = Fn1864(m, 20)
	a = m.M
	if aw != 0 {
		goto ea
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	Fn1598(m, 0, X+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	fJ = cv
	goto d5
d6:
	eX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if eX == -1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = eX + 1
	goto d8
ec:
	c = aw
	goto a
ea:
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = kK
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	goto ec
ed:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn1598(m, 0, Y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fM = cx
	goto aj
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if e1 == -1 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e1 + 1
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	ja = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ja)
	a6 = b + 80
	jb = m.G0
	f = jb - 16
	m.G0 = f
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if jc == 1 {
		goto ee
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	if jd == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	Fn1734(m, f, f+8, 1105101, 1)
	a = m.M
	je = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if je == 255 {
		goto t
	}
	kP = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = kP
	jf = Fn1550(m, f+8)
	a = m.M
	ay = jf
e:
	m.G0 = f + 16
	if ay != 0 {
		c = ay
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e4&1 != 0 {
		goto ef
	}
	if e4&65280 != 0 {
		goto eg
	}
	c = 0
	goto a
eh:
	c = ax
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(ax)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+4)) = kO
	*(*int32)(unsafe.Add(a, uint32(ax))) = 1
	goto eh
ee:
	Fn80(m, 1100864, 40, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jg = 2
	*(*uint8)(unsafe.Add(a, uint32(a6)+1)) = uint8(jg)
	e3 = Fn1159(m, a7, 1101356, 15)
	a = m.M
	if e3 != 0 {
		ay = e3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	Fn1734(m, f, f+8, 1105116, 1)
	a = m.M
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if jh != 255 {
		kQ = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = kQ
		ji = Fn1550(m, f+8)
		a = m.M
		ay = ji
		goto e
	}
	jj = Fn1159(m, a7, i1, i0)
	a = m.M
	ay = jj
	goto e
ef:
	Fn92(m, 1100864, 81, 1107540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jk
	jl = m.G0
	Z = jl - 16
	m.G0 = Z
	jm = *(*int32)(unsafe.Add(a, uint32(b+8)))
	y = *(*int32)(unsafe.Add(a, uint32(jm)))
	fN = *(*int64)(unsafe.Add(a, _consts[29]))
	if fN != 0 {
		cA = fN
		goto ei
	}
	kR = *(*int64)(unsafe.Add(a, _consts[30]))
	aS = kR
ej:
	if aS == -1 {
		goto ek
	}
	jn = 0
	cz = aS + 1
	bs = *(*int64)(unsafe.Add(a, _consts[30]))
	jo = base.B2i32(bs == aS)
	if bs == aS {
		goto el
	}
	fO = bs
em:
	*(*int64)(unsafe.Add(a, _consts[30])) = fO
	if jo == 0 {
		aS = bs
		goto ej
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = cz
	cA = cz
ei:
	kS = *(*int64)(unsafe.Add(a, uint32(y)))
	if cA == kS {
		goto en
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	jp = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(jp)
	*(*uint8)(unsafe.Add(a, uint32(Z)+15)) = uint8(e5)
	if e5 != 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(y))) = cA
ep:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = y
	Fn1703(m, b+48, Z+8, 1105084, 1)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	e7 = jq + -1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e7
	if e7 != 0 {
		goto eq
	}
	jr = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(jr)
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
eq:
	m.G0 = Z + 16
	js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if js == 255 {
		c = 0
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b+8)))
	az = Fn1864(m, 20)
	a = m.M
	if az != 0 {
		goto er
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	Fn1598(m, 0, Z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	fO = cz
	goto em
en:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if e6 == -1 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = e6 + 1
	goto ep
et:
	c = az
	goto a
er:
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = kU
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	goto et
eu:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1598(m, 0, aa+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fQ = cB
	goto Y
Z:
	fa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fa == -1 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fa + 1
	goto ab
ad:
	c = 0
	goto a
ev:
	c = aA
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(aA)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = kY
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	goto ev
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, b, aJ, j, aK, aL, k, aM, c, aN, aO, Y, aP, Z, aQ, aa int32
	var aR, aS, r, aT, ab, aU, l, aV, d, aW, aX, ac, aY, ad, aZ, ae int32
	var a0, a1, s, af, J, a2, n, a3, e, a4, a5, ag, a6, ah, a7, ai int32
	var a8, a9, t, ba, aj, K, ak, bb, o, bc, f, bd, be, al, bf, am int32
	var bg, an, bh, bi, u, bj, ao, ap, bk, p, bl, g, bm, bn, aq, bo int32
	var ar, bp, as, bq, br, v, bs, q, bt, h, bu, bv, at, bw, au, bx int32
	var av, by, bz, w, i int32
	var aw, bA, x, L, D, ax, N, bB, bC, bD, ay, bE, y, O, E, az int64
	var P, bF, bG, bH, aA, bI, z, Q, F, aB, R, bJ, bK, bL, aC, bM int64
	var A, S, G, aD, T, bN, bO, bP, aE, bQ, B, U, H, aF, V, bR int64
	var bS, bT, aG, bU, C, W, I, aH, X, bV, bW, bX int64
	_, _, _, _, _, _ = aN, aW, a4, bd, bm, bu
	aI = m.G0
	b = aI - 16
	m.G0 = b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aJ == 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aK == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	aL = m.G0
	k = aL - 16
	m.G0 = k
	aM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aw = *(*int64)(unsafe.Add(a, _consts[29]))
	if aw != 0 {
		N = aw
		goto e
	}
	bA = *(*int64)(unsafe.Add(a, _consts[30]))
	x = bA
f:
	if x == -1 {
		goto g
	}
	aN = 0
	L = x + 1
	D = *(*int64)(unsafe.Add(a, _consts[30]))
	aO = base.B2i32(D == x)
	if D == x {
		goto h
	}
	ax = D
i:
	*(*int64)(unsafe.Add(a, _consts[30])) = ax
	if aO == 0 {
		x = D
		goto f
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = L
	N = L
e:
	bB = *(*int64)(unsafe.Add(a, uint32(c)))
	if N == bB {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(Y)
	if Y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = N
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	Fn1703(m, b, k+8, 1105101, 1)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	if aa != 0 {
		goto m
	}
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
m:
	m.G0 = k + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aS == 255 {
		goto b
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b+8)))
	r = Fn1864(m, 20)
	a = m.M
	if r != 0 {
		goto n
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	bs = m.G0
	q = bs - 16
	m.G0 = q
	bt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	aG = *(*int64)(unsafe.Add(a, _consts[29]))
	if aG != 0 {
		X = aG
		goto p
	}
	bU = *(*int64)(unsafe.Add(a, _consts[30]))
	C = bU
q:
	if C == -1 {
		goto r
	}
	bu = 0
	W = C + 1
	I = *(*int64)(unsafe.Add(a, _consts[30]))
	bv = base.B2i32(I == C)
	if I == C {
		goto s
	}
	aH = I
t:
	*(*int64)(unsafe.Add(a, _consts[30])) = aH
	if bv == 0 {
		C = I
		goto q
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = W
	X = W
p:
	bV = *(*int64)(unsafe.Add(a, uint32(h)))
	if X == bV {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(at)
	if at != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = X
w:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	Fn1703(m, b, q+8, 1105117, 1)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = av
	if av != 0 {
		goto x
	}
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
x:
	m.G0 = q + 16
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bz == 255 {
		goto y
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b+8)))
	w = Fn1864(m, 20)
	a = m.M
	if w != 0 {
		goto z
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aT)
	ab = Fn1159(m, j, l1, 4)
	a = m.M
	if ab != 0 {
		i = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	aU = m.G0
	l = aU - 16
	m.G0 = l
	aV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	ay = *(*int64)(unsafe.Add(a, _consts[29]))
	if ay != 0 {
		P = ay
		goto A
	}
	bE = *(*int64)(unsafe.Add(a, _consts[30]))
	y = bE
B:
	if y == -1 {
		goto C
	}
	aW = 0
	O = y + 1
	E = *(*int64)(unsafe.Add(a, _consts[30]))
	aX = base.B2i32(E == y)
	if E == y {
		goto D
	}
	az = E
E:
	*(*int64)(unsafe.Add(a, _consts[30])) = az
	if aX == 0 {
		y = E
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = O
	P = O
A:
	bF = *(*int64)(unsafe.Add(a, uint32(d)))
	if P == bF {
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(ac)
	if ac != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = P
H:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Fn1703(m, b, l+8, 1105116, 1)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	if ae != 0 {
		goto I
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
I:
	m.G0 = l + 16
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a1 == 255 {
		goto J
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b+8)))
	s = Fn1864(m, 20)
	a = m.M
	if s != 0 {
		goto K
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1598(m, 0, k+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = L
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == -1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + 1
	goto l
M:
	i = r
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto M
N:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn1598(m, 0, l+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	az = O
	goto E
F:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == -1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	a2 = m.G0
	n = a2 - 16
	m.G0 = n
	a3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	aA = *(*int64)(unsafe.Add(a, _consts[29]))
	if aA != 0 {
		R = aA
		goto O
	}
	bI = *(*int64)(unsafe.Add(a, _consts[30]))
	z = bI
P:
	if z == -1 {
		goto Q
	}
	a4 = 0
	Q = z + 1
	F = *(*int64)(unsafe.Add(a, _consts[30]))
	a5 = base.B2i32(F == z)
	if F == z {
		goto R
	}
	aB = F
S:
	*(*int64)(unsafe.Add(a, _consts[30])) = aB
	if a5 == 0 {
		z = F
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = Q
	R = Q
O:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)))
	if R == bJ {
		goto T
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(ag)
	if ag != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = R
V:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	Fn1703(m, b, n+8, 1105099, 1)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	if ai != 0 {
		goto W
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
W:
	m.G0 = n + 16
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a9 == 255 {
		goto X
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b+8)))
	t = Fn1864(m, 20)
	a = m.M
	if t != 0 {
		goto Y
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	i = s
	goto a
K:
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto Z
aa:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn1598(m, 0, n+15, 1063164, 1126710, 65, 1126744)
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
	aB = Q
	goto S
T:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah == -1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ah + 1
	goto V
X:
	if J == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	aj = Fn1158(m, ba, j)
	a = m.M
	if aj != 0 {
		i = aj
		goto a
	}
	if J == 1 {
		goto c
	}
	K = af + 4
	ak = J<<2 + -4
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	bb = m.G0
	o = bb - 16
	m.G0 = o
	bc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	aC = *(*int64)(unsafe.Add(a, _consts[29]))
	if aC != 0 {
		T = aC
		goto ac
	}
	bM = *(*int64)(unsafe.Add(a, _consts[30]))
	A = bM
ad:
	if A == -1 {
		goto ae
	}
	bd = 0
	S = A + 1
	G = *(*int64)(unsafe.Add(a, _consts[30]))
	be = base.B2i32(G == A)
	if G == A {
		goto af
	}
	aD = G
ag:
	*(*int64)(unsafe.Add(a, _consts[30])) = aD
	if be == 0 {
		A = G
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = S
	T = S
ac:
	bN = *(*int64)(unsafe.Add(a, uint32(f)))
	if T == bN {
		goto ah
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(al)
	if al != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = T
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	Fn1703(m, b, o+8, 1105101, 1)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	if an != 0 {
		goto ak
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
ak:
	m.G0 = o + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi == 255 {
		goto al
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b+8)))
	u = Fn1864(m, 20)
	a = m.M
	if u != 0 {
		goto am
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	i = t
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	bk = m.G0
	p = bk - 16
	m.G0 = p
	bl = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	aE = *(*int64)(unsafe.Add(a, _consts[29]))
	if aE != 0 {
		V = aE
		goto ao
	}
	bQ = *(*int64)(unsafe.Add(a, _consts[30]))
	B = bQ
ap:
	if B == -1 {
		goto aq
	}
	bm = 0
	U = B + 1
	H = *(*int64)(unsafe.Add(a, _consts[30]))
	bn = base.B2i32(H == B)
	if H == B {
		goto ar
	}
	aF = H
as:
	*(*int64)(unsafe.Add(a, _consts[30])) = aF
	if bn == 0 {
		B = H
		goto ap
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = U
	V = U
ao:
	bR = *(*int64)(unsafe.Add(a, uint32(g)))
	if V == bR {
		goto at
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(aq)
	if aq != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = V
av:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	Fn1703(m, b, p+8, 1105117, 1)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	if as != 0 {
		goto aw
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
aw:
	m.G0 = p + 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if br != 255 {
		goto ax
	}
	i = 0
	goto a
ay:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn1598(m, 0, o+15, 1063164, 1126710, 65, 1126744)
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
	aD = S
	goto ag
ah:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am == -1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am + 1
	goto aj
al:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = Fn1158(m, bj, j)
	a = m.M
	if ao != 0 {
		i = ao
		goto a
	}
	ap = ak + -4
	if ap != 0 {
		K = K + 4
		ak = ap
		goto ab
	}
	goto c
az:
	i = u
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	goto az
aA:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn1598(m, 0, p+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aF = U
	goto as
at:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ar == -1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ar + 1
	goto av
ax:
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = Fn1864(m, 20)
	a = m.M
	if v != 0 {
		goto aB
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	i = v
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto aC
aD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn1598(m, 0, q+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aH = W
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if au == -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au + 1
	goto w
y:
	i = 0
	goto a
aE:
	i = w
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto aE
}
func Fn1162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bQ, b, bR, c, bS, bT, r, bU, e, bV, bW, aM, bX, aN, bY, aO int32
	var bZ, b0, D, b1, aP, b2, s, b3, f, b4, b5, aQ, b6, aR, b7, aS int32
	var b8, b9, E, Z, an, ca, t, cb, g, cc, cd, aT, ce, aU, cf, aV int32
	var cg, ch, F, ci, u, cj, h, ck, cl, aW, cm, aX, cn, aY, co, cp int32
	var cq, aZ, cr, v, cs, i, ct, cu, a0, cv, a1, cw, a2, cx, cy, cz int32
	var a3, cA, w, cB, j, cC, cD, a4, cE, a5, cF, a6, cG, cH, aa, cI int32
	var x, cJ, k, cK, cL, a7, cM, a8, cN, a9, cO, cP, G, cQ, y, cR int32
	var l, cS, cT, ba, cU, bb, cV, bc, cW, cX, cY, bd, cZ, z, c0, n int32
	var c1, c2, be, c3, bf, c4, bg, c5, c6, c7, bh, c8, A, c9, o, da int32
	var db, bi, dc, bj, dd, bk, de, df, bl, dg, B, dh, p, di, dj, bm int32
	var dk, bn, dl, bo, dm, dn, H, I, J, K, do, C, dp, q, dq, dr int32
	var bp, ds, bq, dt, br, du, dv, L, d int32
	var bs, dw, N, ao, ab, bt, ap, dx, dy, dz, bu, dA, O, aq, ac, bv int64
	var ar, dB, dC, dD, bw, dE, P, as, ad, bx, at, dF, dG, dH, by, dI int64
	var Q, au, ae, bz, av, dJ, bA, dK, R, aw, af, bB, ax, dL, bC, dM int64
	var S, ay, ag, bD, az, dN, bE, dO, T, aA, ah, bF, aB, dP, dQ, dR int64
	var bG, dS, U, aC, ai, bH, aD, dT, bI, dU, V, aE, aj, bJ, aF, dV int64
	var bK, dW, W, aG, ak, bL, aH, dX, bM, dY, X, aI, al, bN, aJ, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, bO, d8, Y, aK, am, bP, aL, d9 int64
	var ea, eb int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bV, b4, cc, ck, ct, cC, cK, cS, c1, da, di, dq
	bQ = m.G0
	b = bQ - 16
	m.G0 = b
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bR == 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bS == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bT = m.G0
	r = bT - 16
	m.G0 = r
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bs = *(*int64)(unsafe.Add(a, _consts[29]))
	if bs != 0 {
		ap = bs
		goto h
	}
	dw = *(*int64)(unsafe.Add(a, _consts[30]))
	N = dw
i:
	if N == -1 {
		goto j
	}
	bV = 0
	ao = N + 1
	ab = *(*int64)(unsafe.Add(a, _consts[30]))
	bW = base.B2i32(ab == N)
	if ab == N {
		goto k
	}
	bt = ab
l:
	*(*int64)(unsafe.Add(a, _consts[30])) = bt
	if bW == 0 {
		N = ab
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = ao
	ap = ao
h:
	dx = *(*int64)(unsafe.Add(a, uint32(e)))
	if ap == dx {
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(aM)
	if aM != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = ap
o:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	Fn1703(m, b, r+8, 1105101, 1)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	if aO != 0 {
		goto p
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bZ)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
p:
	m.G0 = r + 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b0 == 255 {
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b+8)))
	D = Fn1864(m, 20)
	a = m.M
	if D != 0 {
		goto q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	do = m.G0
	C = do - 16
	m.G0 = C
	dp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = *(*int32)(unsafe.Add(a, uint32(dp)))
	bO = *(*int64)(unsafe.Add(a, _consts[29]))
	if bO != 0 {
		aL = bO
		goto s
	}
	d8 = *(*int64)(unsafe.Add(a, _consts[30]))
	Y = d8
t:
	if Y == -1 {
		goto u
	}
	dq = 0
	aK = Y + 1
	am = *(*int64)(unsafe.Add(a, _consts[30]))
	dr = base.B2i32(am == Y)
	if am == Y {
		goto v
	}
	bP = am
w:
	*(*int64)(unsafe.Add(a, _consts[30])) = bP
	if dr == 0 {
		Y = am
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aK
	aL = aK
s:
	d9 = *(*int64)(unsafe.Add(a, uint32(q)))
	if aL == d9 {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(C)+15)) = uint8(bp)
	if bp != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(q))) = aL
z:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	Fn1703(m, b, C+8, 1105117, 1)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	br = dt + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = br
	if br != 0 {
		goto A
	}
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
A:
	m.G0 = C + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dv == 255 {
		goto B
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b+8)))
	L = Fn1864(m, 20)
	a = m.M
	if L != 0 {
		goto C
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	K = Fn1864(m, 20)
	a = m.M
	if K != 0 {
		goto D
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	J = Fn1864(m, 20)
	a = m.M
	if J != 0 {
		goto E
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	I = Fn1864(m, 20)
	a = m.M
	if I != 0 {
		goto F
	}
	Fn34(m, 4, 20)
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
b:
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b1)
	aP = Fn1159(m, c, 1102619, 4)
	a = m.M
	if aP != 0 {
		d = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	b2 = m.G0
	s = b2 - 16
	m.G0 = s
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(b3)))
	bu = *(*int64)(unsafe.Add(a, _consts[29]))
	if bu != 0 {
		ar = bu
		goto G
	}
	dA = *(*int64)(unsafe.Add(a, _consts[30]))
	O = dA
H:
	if O == -1 {
		goto I
	}
	b4 = 0
	aq = O + 1
	ac = *(*int64)(unsafe.Add(a, _consts[30]))
	b5 = base.B2i32(ac == O)
	if ac == O {
		goto J
	}
	bv = ac
K:
	*(*int64)(unsafe.Add(a, _consts[30])) = bv
	if b5 == 0 {
		O = ac
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aq
	ar = aq
G:
	dB = *(*int64)(unsafe.Add(a, uint32(f)))
	if ar == dB {
		goto L
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(aQ)
	if aQ != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
N:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = f
	Fn1703(m, b, s+8, 1105116, 1)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	if aS != 0 {
		goto O
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(b8)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
O:
	m.G0 = s + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b9 == 255 {
		goto P
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b+8)))
	E = Fn1864(m, 20)
	a = m.M
	if E != 0 {
		goto Q
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn1598(m, 0, r+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bt = ao
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN == -1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN + 1
	goto o
S:
	d = D
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	goto S
T:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn1598(m, 0, s+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bv = aq
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR == -1 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aR + 1
	goto N
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	ca = m.G0
	t = ca - 16
	m.G0 = t
	cb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	bw = *(*int64)(unsafe.Add(a, _consts[29]))
	if bw != 0 {
		at = bw
		goto U
	}
	dE = *(*int64)(unsafe.Add(a, _consts[30]))
	P = dE
V:
	if P == -1 {
		goto W
	}
	cc = 0
	as = P + 1
	ad = *(*int64)(unsafe.Add(a, _consts[30]))
	cd = base.B2i32(ad == P)
	if ad == P {
		goto X
	}
	bx = ad
Y:
	*(*int64)(unsafe.Add(a, _consts[30])) = bx
	if cd == 0 {
		P = ad
		goto V
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = as
	at = as
U:
	dF = *(*int64)(unsafe.Add(a, uint32(g)))
	if at == dF {
		goto Z
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(aT)
	if aT != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = at
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	Fn1703(m, b, t+8, 1105099, 1)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = cf + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	if aV != 0 {
		goto ac
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
ac:
	m.G0 = t + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ch == 255 {
		goto ad
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b+8)))
	F = Fn1864(m, 20)
	a = m.M
	if F != 0 {
		goto ae
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	d = E
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	goto af
ag:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn1598(m, 0, t+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bx = as
	goto Y
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU == -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aU + 1
	goto ab
ad:
	if an == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	ci = m.G0
	u = ci - 16
	m.G0 = u
	cj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	by = *(*int64)(unsafe.Add(a, _consts[29]))
	if by != 0 {
		av = by
		goto ah
	}
	dI = *(*int64)(unsafe.Add(a, _consts[30]))
	Q = dI
ai:
	if Q == -1 {
		goto aj
	}
	ck = 0
	au = Q + 1
	ae = *(*int64)(unsafe.Add(a, _consts[30]))
	cl = base.B2i32(ae == Q)
	if ae == Q {
		goto ak
	}
	bz = ae
al:
	*(*int64)(unsafe.Add(a, _consts[30])) = bz
	if cl == 0 {
		Q = ae
		goto ai
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = au
	av = au
ah:
	dJ = *(*int64)(unsafe.Add(a, uint32(h)))
	if av == dJ {
		goto am
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(aW)
	if aW != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = av
ao:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	Fn1703(m, b, u+8, 1105099, 1)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aY
	if aY != 0 {
		goto ap
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(co)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
ap:
	m.G0 = u + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cp != 255 {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	aZ = Fn1158(m, cq, c)
	a = m.M
	if aZ != 0 {
		d = aZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cr = m.G0
	v = cr - 16
	m.G0 = v
	cs = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = *(*int32)(unsafe.Add(a, uint32(cs)))
	bA = *(*int64)(unsafe.Add(a, _consts[29]))
	if bA != 0 {
		ax = bA
		goto aq
	}
	dK = *(*int64)(unsafe.Add(a, _consts[30]))
	R = dK
ar:
	if R == -1 {
		goto as
	}
	ct = 0
	aw = R + 1
	af = *(*int64)(unsafe.Add(a, _consts[30]))
	cu = base.B2i32(af == R)
	if af == R {
		goto at
	}
	bB = af
au:
	*(*int64)(unsafe.Add(a, _consts[30])) = bB
	if cu == 0 {
		R = af
		goto ar
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aw
	ax = aw
aq:
	dL = *(*int64)(unsafe.Add(a, uint32(i)))
	if ax == dL {
		goto av
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(a0)
	if a0 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(i))) = ax
ax:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	Fn1703(m, b, v+8, 1105101, 1)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a2
	if a2 != 0 {
		goto ay
	}
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
ay:
	m.G0 = v + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cy != 255 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a3 = Fn1158(m, cz, c)
	a = m.M
	if a3 != 0 {
		d = a3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cA = m.G0
	w = cA - 16
	m.G0 = w
	cB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	j = *(*int32)(unsafe.Add(a, uint32(cB)))
	bC = *(*int64)(unsafe.Add(a, _consts[29]))
	if bC != 0 {
		az = bC
		goto az
	}
	dM = *(*int64)(unsafe.Add(a, _consts[30]))
	S = dM
aA:
	if S == -1 {
		goto aB
	}
	cC = 0
	ay = S + 1
	ag = *(*int64)(unsafe.Add(a, _consts[30]))
	cD = base.B2i32(ag == S)
	if ag == S {
		goto aC
	}
	bD = ag
aD:
	*(*int64)(unsafe.Add(a, _consts[30])) = bD
	if cD == 0 {
		S = ag
		goto aA
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = ay
	az = ay
az:
	dN = *(*int64)(unsafe.Add(a, uint32(j)))
	if az == dN {
		goto aE
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(a4)
	if a4 != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(j))) = az
aG:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	Fn1703(m, b, w+8, 1105117, 1)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	if a6 != 0 {
		goto aH
	}
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
aH:
	m.G0 = w + 16
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cH != 255 {
		goto e
	}
	if an == 1 {
		goto f
	}
	aa = Z + 8
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cI = m.G0
	x = cI - 16
	m.G0 = x
	cJ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bE = *(*int64)(unsafe.Add(a, _consts[29]))
	if bE != 0 {
		aB = bE
		goto aJ
	}
	dO = *(*int64)(unsafe.Add(a, _consts[30]))
	T = dO
aK:
	if T == -1 {
		goto aL
	}
	cK = 0
	aA = T + 1
	ah = *(*int64)(unsafe.Add(a, _consts[30]))
	cL = base.B2i32(ah == T)
	if ah == T {
		goto aM
	}
	bF = ah
aN:
	*(*int64)(unsafe.Add(a, _consts[30])) = bF
	if cL == 0 {
		T = ah
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aA
	aB = aA
aJ:
	dP = *(*int64)(unsafe.Add(a, uint32(k)))
	if aB == dP {
		goto aO
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(a7)
	if a7 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(k))) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = k
	Fn1703(m, b, x+8, 1105101, 1)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	if a9 != 0 {
		goto aR
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(cO)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
aR:
	m.G0 = x + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cP == 255 {
		goto aS
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b+8)))
	G = Fn1864(m, 20)
	a = m.M
	if G != 0 {
		goto aT
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	d = F
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto aU
aV:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn1598(m, 0, u+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bz = au
	goto al
am:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aX == -1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aX + 1
	goto ao
aW:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1598(m, 0, v+15, 1063164, 1126710, 65, 1126744)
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
	bB = aw
	goto au
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a1 == -1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1 + 1
	goto ax
aX:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn1598(m, 0, w+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bD = ay
	goto aD
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 == -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a5 + 1
	goto aG
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	dg = m.G0
	B = dg - 16
	m.G0 = B
	dh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(dh)))
	bM = *(*int64)(unsafe.Add(a, _consts[29]))
	if bM != 0 {
		aJ = bM
		goto aY
	}
	dY = *(*int64)(unsafe.Add(a, _consts[30]))
	X = dY
aZ:
	if X == -1 {
		goto a0
	}
	di = 0
	aI = X + 1
	al = *(*int64)(unsafe.Add(a, _consts[30]))
	dj = base.B2i32(al == X)
	if al == X {
		goto a1
	}
	bN = al
a2:
	*(*int64)(unsafe.Add(a, _consts[30])) = bN
	if dj == 0 {
		X = al
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aI
	aJ = aI
aY:
	dZ = *(*int64)(unsafe.Add(a, uint32(p)))
	if aJ == dZ {
		goto a3
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(dk)
	*(*uint8)(unsafe.Add(a, uint32(B)+15)) = uint8(bm)
	if bm != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = aJ
a5:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	Fn1703(m, b, B+8, 1105117, 1)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = dl + -1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bo
	if bo != 0 {
		goto a6
	}
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(dm)
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
a6:
	m.G0 = B + 16
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dn != 255 {
		goto a7
	}
	d = 0
	goto a
a8:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn1598(m, 0, x+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bF = aA
	goto aN
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a8 == -1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a8 + 1
	goto aQ
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cQ = m.G0
	y = cQ - 16
	m.G0 = y
	cR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	l = *(*int32)(unsafe.Add(a, uint32(cR)))
	bG = *(*int64)(unsafe.Add(a, _consts[29]))
	if bG != 0 {
		aD = bG
		goto a9
	}
	dS = *(*int64)(unsafe.Add(a, _consts[30]))
	U = dS
ba:
	if U == -1 {
		goto bb
	}
	cS = 0
	aC = U + 1
	ai = *(*int64)(unsafe.Add(a, _consts[30]))
	cT = base.B2i32(ai == U)
	if ai == U {
		goto bc
	}
	bH = ai
bd:
	*(*int64)(unsafe.Add(a, _consts[30])) = bH
	if cT == 0 {
		U = ai
		goto ba
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aC
	aD = aC
a9:
	dT = *(*int64)(unsafe.Add(a, uint32(l)))
	if aD == dT {
		goto be
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(ba)
	if ba != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l))) = aD
bg:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	Fn1703(m, b, y+8, 1105099, 1)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bc
	if bc != 0 {
		goto bh
	}
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(cW)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
bh:
	m.G0 = y + 16
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cX != 255 {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	bd = Fn1158(m, cY, c)
	a = m.M
	if bd != 0 {
		d = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cZ = m.G0
	z = cZ - 16
	m.G0 = z
	c0 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = *(*int32)(unsafe.Add(a, uint32(c0)))
	bI = *(*int64)(unsafe.Add(a, _consts[29]))
	if bI != 0 {
		aF = bI
		goto bi
	}
	dU = *(*int64)(unsafe.Add(a, _consts[30]))
	V = dU
bj:
	if V == -1 {
		goto bk
	}
	c1 = 0
	aE = V + 1
	aj = *(*int64)(unsafe.Add(a, _consts[30]))
	c2 = base.B2i32(aj == V)
	if aj == V {
		goto bl
	}
	bJ = aj
bm:
	*(*int64)(unsafe.Add(a, _consts[30])) = bJ
	if c2 == 0 {
		V = aj
		goto bj
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aE
	aF = aE
bi:
	dV = *(*int64)(unsafe.Add(a, uint32(n)))
	if aF == dV {
		goto bn
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(c3)
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(be)
	if be != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(n))) = aF
bp:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	Fn1703(m, b, z+8, 1105101, 1)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bg
	if bg != 0 {
		goto bq
	}
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(c5)
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
bq:
	m.G0 = z + 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c6 != 255 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	bh = Fn1158(m, c7, c)
	a = m.M
	if bh != 0 {
		d = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	c8 = m.G0
	A = c8 - 16
	m.G0 = A
	c9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = *(*int32)(unsafe.Add(a, uint32(c9)))
	bK = *(*int64)(unsafe.Add(a, _consts[29]))
	if bK != 0 {
		aH = bK
		goto br
	}
	dW = *(*int64)(unsafe.Add(a, _consts[30]))
	W = dW
bs:
	if W == -1 {
		goto bt
	}
	da = 0
	aG = W + 1
	ak = *(*int64)(unsafe.Add(a, _consts[30]))
	db = base.B2i32(ak == W)
	if ak == W {
		goto bu
	}
	bL = ak
bv:
	*(*int64)(unsafe.Add(a, _consts[30])) = bL
	if db == 0 {
		W = ak
		goto bs
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = aG
	aH = aG
br:
	dX = *(*int64)(unsafe.Add(a, uint32(o)))
	if aH == dX {
		goto bw
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(bi)
	if bi != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(o))) = aH
by:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	Fn1703(m, b, A+8, 1105117, 1)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bk = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bk
	if bk != 0 {
		goto bz
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
bz:
	m.G0 = A + 16
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if df != 255 {
		goto e
	}
	bl = aa + 8
	if bl != Z+an<<3 {
		aa = bl
		goto aI
	}
	goto f
bA:
	d = G
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto bA
bB:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn1598(m, 0, y+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bH = aC
	goto bd
be:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bb == -1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bb + 1
	goto bg
bC:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn1598(m, 0, z+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	bJ = aE
	goto bm
bn:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bf == -1 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bf + 1
	goto bp
bD:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn1598(m, 0, A+15, 1063164, 1126710, 65, 1126744)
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
	bL = aG
	goto bv
bw:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bj == -1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bj + 1
	goto by
bE:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn1598(m, 0, B+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bN = aI
	goto a2
a3:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bn == -1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bn + 1
	goto a5
a7:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	H = Fn1864(m, 20)
	a = m.M
	if H != 0 {
		goto bF
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	d = H
	goto a
bF:
	*(*int64)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	goto bG
bH:
	d = I
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto bH
bI:
	d = J
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	goto bI
bJ:
	d = K
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	goto bJ
bK:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn1598(m, 0, C+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bP = aK
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bq == -1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bq + 1
	goto z
B:
	d = 0
	goto a
bL:
	d = L
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	goto bL
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, G, H, k, I, J, e, K, c, L, N, t, O, u int32
	var P, v, Q, R, g, S, w, T, f, U, d, V, W, x, X, y int32
	var Y, z, Z, aa, h, ab, l int32
	var A, ac, i, p, n, B, q, ad, ae, af, C, ag, j, r, o, D int64
	var s, ah, ai, aj int64
	_, _ = L, V
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if I == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	J = m.G0
	e = J - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	A = *(*int64)(unsafe.Add(a, _consts[29]))
	if A != 0 {
		q = A
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, _consts[30]))
	i = ac
e:
	if i == -1 {
		goto f
	}
	L = 0
	p = i + 1
	n = *(*int64)(unsafe.Add(a, _consts[30]))
	N = base.B2i32(n == i)
	if n == i {
		goto g
	}
	B = n
h:
	*(*int64)(unsafe.Add(a, _consts[30])) = B
	if N == 0 {
		i = n
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = p
	q = p
d:
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	if q == ad {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = q
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	Fn1703(m, b, e+8, 1105101, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = P + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	if v != 0 {
		goto l
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
l:
	m.G0 = e + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == 255 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = Fn1864(m, 20)
	a = m.M
	if g != 0 {
		goto m
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn92(m, 1100864, 81, 1103844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return l
b:
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	w = Fn1159(m, k, H, G)
	a = m.M
	if w != 0 {
		l = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	C = *(*int64)(unsafe.Add(a, _consts[29]))
	if C != 0 {
		s = C
		goto n
	}
	ag = *(*int64)(unsafe.Add(a, _consts[30]))
	j = ag
o:
	if j == -1 {
		goto p
	}
	V = 0
	r = j + 1
	o = *(*int64)(unsafe.Add(a, _consts[30]))
	W = base.B2i32(o == j)
	if o == j {
		goto q
	}
	D = o
r:
	*(*int64)(unsafe.Add(a, _consts[30])) = D
	if W == 0 {
		j = o
		goto o
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = r
	s = r
n:
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	if s == ah {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(x)
	if x != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = s
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Fn1703(m, b, f+8, 1105116, 1)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	if z != 0 {
		goto v
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
v:
	m.G0 = f + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa == 255 {
		goto w
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = Fn1864(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn1598(m, 0, e+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = p
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == -1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	goto k
z:
	l = g
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto z
A:
	Fn130(m, 1126760, 38, 1126800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn1598(m, 0, f+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn1589(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = r
	goto r
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 1
	goto u
w:
	ab = Fn1158(m, l2, k)
	a = m.M
	l = ab
	goto a
B:
	l = h
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto B
}
func Fn1247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cg, mr, e, ms, mt, mu, mv, mw, fz, fA, fB, mx, my, a2, mz, fC int32
	var mA, mB, a3, mC, fD, ch, mD, mE, mF, mG, fE, mH, mI, bA, fF, fG int32
	var dj, mJ, aG, fH, mK, fI, fJ, dk, mL, mM, mN, mO, mP, dl, mQ, fK int32
	var mR, p, q, b, fL, z, a4, a5, a6, as, ci, mS, c, mT, mU, Q int32
	var fM, mV, dm, mW, aH, fN, mX, fO, fP, dn, mY, mZ, m0, m1, m2, aI int32
	var fQ, J, fR, fS, m3, m4, fT, fU, do, dp, m5, m6, fV, dq, dr, ds int32
	var m7, R, m8, m9, na, nb, nc, cj, fW, fX, nd, dt, ne, nf, ng, nh int32
	var ni, nj, nk, aJ, fY, du, fZ, S, dv, f0, f1, f2, f3, ck, f4, nl int32
	var nm, nn, no, f5, f6, f7, f8, dw, f9, np, bB, nq, T, nr, ns, nt int32
	var nu, nv, cl, ga, gb, nw, dx, nx, ny, nz, nA, nB, nC, nD, aK, nE int32
	var nF, nG, nH, nI, gc, gd, ge, nJ, nK, a7, nL, nM, nN, gf, nO, dy int32
	var nP, aL, gg, nQ, gh, gi, dz, nR, nS, nT, nU, nV, nW, gj, nX, gk int32
	var U, bC, dA, ap, nY, d, nZ, n0, a8, gl, n1, dB, n2, aM, gm, n3 int32
	var gn, gp, dC, n4, n5, n6, n7, n8, at, gq, K, gr, gs, n9, oa, gt int32
	var gu, dD, dE, gv, ob, oc, dF, cm, t, a9, gw, ba, od, cn, bb, oe int32
	var bc, A, of, gx, dG, dH, og, gy, dI, dJ, B, au, aN, dK, gz, oh int32
	var dL, dM, dN, dO, dP, gA, gB, gC, gD, gE, co, dQ, gF, gG, gH, L int32
	var oi, oj, gI, ok, ol, cp, gJ, cq, cr, gK, gL, bD, om, gM, gN, on int32
	var oo, bd, be, cs, av, op, aw, dR, dS, gO, dT, gP, bE, oq, gQ, gR int32
	var or, bF, gS, ct, cu, dU, gT, gU, bG, os, gV, gW, ot, ou, ov, ow int32
	var gX, f, dV, gY, dW, gZ, dX, dY, dZ, bH, d0, G, aO, g0, g1, g2 int32
	var bI, g3, bJ, bf, ox, g4, g5, g6, bK, oy, oz, g7, g8, g9, oA, ha int32
	var hb, hc, hd, d1, d2, he, hf, hg, hh, d3, bg, bh, hi, hj, oB, hk int32
	var oC, hl, oD, hm, ax, ah, cv, o, oE, ay, hn, ho, d4, hp, d5, hq int32
	var hr, oF, hs, ht, bL, oG, oH, d6, aq, hu, hv, hw, aP, bi, hx, oI int32
	var hy, oJ, hz, oK, hA, hB, d7, d8, d9, hC, hD, hE, oL, C, hF, ea int32
	var bM, hG, bj, bN, oM, hH, oN, hI, hJ, hK, bO, oO, hL, eb, oP, hM int32
	var hN, hO, hP, hQ, hR, hS, ec, ed, hT, hU, hV, hW, ee, bk, bl, hX int32
	var hY, oQ, hZ, oR, h0, oS, h1, oT, h2, oU, h3, ai, h4, oV, oW, h5 int32
	var h6, u, h7, oX, ef, h8, h9, ia, ib, cw, ic, oY, oZ, o0, o1, id int32
	var ie, ig, ih, eg, ii, o2, bP, V, eh, ij, ik, il, im, cx, in, o3 int32
	var o4, o5, o6, io, ip, iq, ir, ei, is, o7, bQ, it, iu, iv, o8, iw int32
	var ej, ek, o9, g, ix, el, em, pa, h, iy, en, eo, pb, i, cy, iz int32
	var iA, iB, D, ep, iC, pc, iD, pd, az, aA, iE, pe, W, pf, pg, ph int32
	var pi, pj, cz, iF, iG, pk, eq, pl, pm, pn, po, pp, pq, pr, aQ, ps int32
	var pt, pu, pv, iH, aR, pw, cA, cB, cC, px, X, py, pz, pA, pB, pC int32
	var cD, iI, iJ, pD, er, pE, pF, pG, pH, pI, pJ, pK, aS, iK, iL, iM int32
	var Y, es, iN, iO, iP, iQ, cE, iR, pL, pM, pN, pO, iS, iT, iU, iV int32
	var et, iW, pP, bR, pQ, cF, pR, aT, eu, iX, pS, iY, ev, pT, pU, pV int32
	var pW, pX, ew, bS, iZ, ex, i0, i1, ey, pY, i2, i3, pZ, ar, aB, aC int32
	var aD, i4, v, i5, p0, ez, i6, i7, i8, i9, cG, ja, p1, p2, p3, p4 int32
	var jb, jc, jd, je, eA, jf, p5, bT, Z, eB, jg, jh, ji, jj, cH, jk int32
	var p6, p7, p8, p9, jl, jm, jn, jo, eC, jp, qa, bU, eD, eE, qb, cI int32
	var qc, qd, qe, qf, jq, jr, cJ, eF, js, aU, bm, jt, qg, cK, eG, eH int32
	var qh, qi, aa, eI, ju, jv, jw, jx, cL, jy, qj, qk, ql, qm, jz, jA int32
	var jB, jC, eJ, jD, qn, bV, eK, jE, jF, E, jG, eL, jH, jI, jJ, jK int32
	var cM, jL, qo, qp, qq, qr, jM, jN, jO, jP, eM, jQ, qs, bW, ab, eN int32
	var jR, jS, jT, jU, cN, jV, qt, qu, qv, qw, jW, jX, jY, jZ, eO, j0 int32
	var qx, bX, j1, qy, eP, qz, cO, qA, aV, eQ, j2, qB, j3, eR, qC, qD int32
	var qE, qF, qG, bY, j4, aW, bZ, j5, qH, j6, cP, bn, qI, qJ, qK, qL int32
	var eS, qM, bo, j7, j8, qN, j9, cQ, bp, qO, qP, qQ, qR, ka, qS, kb int32
	var bq, qT, qU, qV, qW, kc, qX, qY, qZ, kd, q0, q1, ke, aX, q2, kf int32
	var cR, q3, q4, q5, q6, kg, q7, q8, q9, ra, kh, cS, rb, rc, rd, re int32
	var rf, rg, ki, rh, kj, kk, ri, kl, rj, rk, rl, b0, rm, br, eT, rn int32
	var ac, eU, km, kn, ko, kp, cT, kq, ro, rp, rq, rr, kr, ks, kt, ku int32
	var eV, kv, rs, b1, cU, N, O, ad, eW, kw, kx, ky, kz, cV, kA, rt int32
	var ru, rv, rw, kB, kC, kD, kE, eX, kF, rx, b2, ry, kG, w, kH, rz int32
	var eY, kI, kJ, kK, kL, cW, kM, rA, rB, rC, rD, kN, kO, kP, kQ, eZ int32
	var kR, rE, b3, ae, e0, kS, kT, kU, kV, cX, kW, rF, rG, rH, rI, kX int32
	var kY, kZ, k0, e1, k1, rJ, b4, k2, rK, e2, rL, cY, rM, aY, e3, k3 int32
	var rN, k4, e4, rO, rP, rQ, rR, rS, b5, k5, rT, rU, bs, rV, rW, k6 int32
	var aZ, rX, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, cZ int32
	var c0, l, e5, j, a0, b6, bt, c1, bu, c2, e6, rY, lk, rZ, r0, H int32
	var r1, r2, r3, ll, r4, r5, r6, r7, c3, lm, ln, r8, e7, r9, sa, sb int32
	var sc, sd, se, sf, r, sg, sh, si, sj, lo, sk, bv, sl, sm, sn, so int32
	var lp, sp, sq, e8, e9, bw, lq, fa, lr, ls, lt, lu, lv, sr, lw, lx int32
	var fb, ly, ss, fc, aj, ak, F, al, am, an, fd, fe, x, lz, st, ff int32
	var lA, lB, lC, lD, c4, lE, su, sv, sw, sx, lF, lG, lH, lI, fg, lJ int32
	var sy, b7, af, fh, lK, lL, lM, lN, c5, lO, sz, sA, sB, sC, lP, lQ int32
	var lR, lS, fi, lT, sD, b8, fj, lU, sE, ag, k, n, bx, fk, fl, sF int32
	var lV, sG, sH, I, sI, sJ, sK, lW, sL, sM, sN, sO, c6, lX, lY, sP int32
	var fm, sQ, sR, sS, sT, sU, sV, sW, s, sX, sY, sZ, s0, s1, lZ, s2 int32
	var by, s3, s4, s5, s6, l2, b9, s7, ca int32
	var l3, s8, s9, y, l4, l5, fn, fo, ta, c7, cb, fp, fq, l6, c8, c9 int64
	var fr, tb, da, tc, td, te, tf, db, fs, cc, ft, tg, th, dc, ti, tj int64
	var tk, tl, tm, tn, to, tp, l7, dd, l8, de, l9, df, ma, fu, tq, aE int64
	var cd, mb, ce, tr, ts, mc, tt, tu, fv, md, me, aF, mf, tv, tw, tx int64
	var ty, mg, tz, tA, tB, tC, dg, fw, tD, tE, mh, tF, bz, tG, tH, tI int64
	var tJ, mi, tK, mj, tL, tM, tN, tO, dh, P, tP, tQ, mk, tR, tS, ml int64
	var tT, tU, tV, mm, mn, a1, di, tW, tX, tY, tZ, t0, fx, mo, mp, ao int64
	var mq, t1, fy, cf, t2, t3, t4, t5, t6, t7 int64
	_, _, _, _, _, _ = om, oq, os, oy, oG, oO
	cg = 0
	l3 = 0
	mr = m.G0
	e = mr - 288
	m.G0 = e
	Fn1147(m, e+88, l1)
	a = m.M
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+88)))
	if ms != 1 {
		goto aN
	}
	mt = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fD = mt
aO:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fD
	ca = e
A:
	m.G0 = ca + 288
	return
aP:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(mI)
	if mH != 1 {
		dl = cg
		goto W
	}
	bA = l1 + 12
	fF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if fF == -1 {
		dl = cg
		goto W
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if dj != fF {
		goto ah
	}
	mJ = m.G0
	aG = mJ - 16
	m.G0 = aG
	fH = *(*int32)(unsafe.Add(a, uint32(bA)))
	mK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fI = fH << 1
	fJ = 8
	if uint32(fJ) < uint32(fI) {
		goto aQ
	}
	dk = fJ
aR:
	Fn28(m, aG+4, fH, mK, dk)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if mL != 1 {
		goto aS
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn27(m, mM, mN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ch = Fn1245(m, l1, e+287, 1103544)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	mE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	mF = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if mF == 0 {
		goto aU
	}
	fE = ch
aV:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fE
	ca = e
	goto A
aN:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+89)))
	if mu != 1 {
		goto aW
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+90)))
	if mv != 123 {
		goto aT
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	fz = mw + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(fz)
	if fz&255 != 0 {
		goto aP
	}
	fA = 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fA
	fB = e + fA
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	my = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = Fn1864(m, 20)
	a = m.M
	if a2 != 0 {
		goto aX
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 5
	fC = e + 24
	mA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = Fn1864(m, 20)
	a = m.M
	if a3 != 0 {
		goto aY
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	ca = e
	goto A
aX:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = my
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = mx
	mz = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = mz
	s8 = *(*int64)(unsafe.Add(a, uint32(fB)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = s8
	goto aZ
a0:
	fD = a3
	goto aO
aY:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = mB
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = mA
	mC = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = mC
	s9 = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = s9
	goto a0
aU:
	mG = Fn1544(m, ch, mD, mE)
	a = m.M
	Fn1867(m, ch)
	a = m.M
	fE = mG
	goto aV
W:
	mQ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(mQ)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 34359738368
	fK = e + 104
	Fn1148(m, e+24, e+80)
	a = m.M
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if mR != 0 {
		lw = l0
		lx = l1
		fb = e
		ly = fK
		mp = l3
		goto ai
	}
	p = l0
	q = l1
	b = e
	fL = dl
	z = fK
	a4 = e + 100
	a5 = e + 40
	a6 = e + 36
	y = 2
	l4 = l3
	as = cg
	ci = cg
a1:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if mS != 1 {
		goto a2
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(mU)
	Q = c + 12
	if mT != 1 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fM == -1 {
		goto X
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dm != fM {
		goto aj
	}
	mW = m.G0
	aH = mW - 16
	m.G0 = aH
	fN = *(*int32)(unsafe.Add(a, uint32(Q)))
	mX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fO = fN << 1
	fP = 8
	if uint32(fP) < uint32(fO) {
		goto a3
	}
	dn = fP
a4:
	Fn28(m, aH+4, fN, mX, dn)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if mY != 1 {
		goto a5
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn27(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	mP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(mP+dj))) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dj + 1
	dl = fG
	goto W
aQ:
	dk = fI
	goto aR
aS:
	mO = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dk
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = mO
	m.G0 = aG + 16
	goto ah
Y:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	lV = 1
	sG = sF + lV
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(sG)
	sH = m.G0
	I = sH - 32
	m.G0 = I
	Fn1147(m, I+12, k)
	a = m.M
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if sI != lV {
		goto a6
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(I)+16))
	s = sJ
e:
	m.G0 = I + 32
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = fy
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = fl
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = fk
	t2 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+44)) = t3
	sX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = sX
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cf
	if cf == 2 {
		goto a7
	}
	if s == 0 {
		goto a8
	}
	Fn1074(m, n+40)
	a = m.M
	Fn1064(m, n+56)
	a = m.M
	by = s
ak:
	s3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	s4 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	s5 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if s5 == 0 {
		goto a9
	}
	l2 = by
ba:
	*(*int64)(unsafe.Add(a, uint32(ag))) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = l2
	ca = n
	goto A
b:
	fd = *(*int32)(unsafe.Add(a, uint32(F)+128))
	fe = *(*int32)(unsafe.Add(a, uint32(F)+132))
	if fe == 0 {
		lU = fe
		goto bb
	}
	x = fd
	lz = fe
bc:
	st = *(*int32)(unsafe.Add(a, uint32(x)))
	if st == -1 {
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff < 0 {
		goto bd
	}
	lA = 21
be:
	switch lA {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto l
	case 12:
		goto bf
	case 14:
		goto bg
	case 17, 19:
		goto bh
	case 20:
		goto bi
	default:
	}
	lB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if lC == 0 {
		goto bj
	}
	lD = lC
	c4 = lB
bk:
	Fn1061(m, c4)
	a = m.M
	Fn1061(m, c4+16)
	a = m.M
	lE = lD + -1
	if lE != 0 {
		lD = lE
		c4 = c4 + 32
		goto bk
	}
bj:
	if ff == 0 {
		goto l
	}
	b7 = lB
B:
	Fn1867(m, b7)
	a = m.M
l:
	af = x + 16
	fh = *(*int32)(unsafe.Add(a, uint32(af)))
	if fh < 0 {
		goto bl
	}
	lK = 21
bm:
	switch lK {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto f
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
	lL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if lM == 0 {
		goto br
	}
	lN = lM
	c5 = lL
bs:
	Fn1061(m, c5)
	a = m.M
	Fn1061(m, c5+16)
	a = m.M
	lO = lN + -1
	if lO != 0 {
		lN = lO
		c5 = c5 + 32
		goto bs
	}
br:
	if fh == 0 {
		goto f
	}
	b8 = lL
C:
	Fn1867(m, b8)
	a = m.M
f:
	fj = lz + -1
	if fj != 0 {
		x = x + 32
		lz = fj
		goto bc
	}
	lU = fj
bb:
	sE = *(*int32)(unsafe.Add(a, uint32(F)+124))
	if sE != 0 {
		Fn1868(m, fd)
		a = m.M
	}
	mq = 2
	t1 = *(*int64)(unsafe.Add(a, uint32(F)+88))
	if an^1|base.B2i32(t1 == mq) != 0 {
		goto bt
	}
	Fn1074(m, am)
	a = m.M
bt:
	ag = aj
	k = ak
	n = F
	bx = al
	fk = lU
	fl = fd
	fy = ao
	cf = mq
	goto Y
Z:
	aj = p
	ak = q
	F = b
	al = fc
	am = z
	an = 1
	ao = y
	goto b
ai:
	ss = *(*int32)(unsafe.Add(a, uint32(fb)+28))
	aj = lw
	ak = lx
	F = fb
	al = ss
	am = ly
	an = 1
	ao = mp
	goto b
bu:
	lw = e8
	lx = e9
	fb = bw
	ly = fa
	mp = fx
	goto ai
al:
	Fn1148(m, bw+24, bw+80)
	a = m.M
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+24)))
	if sr == 0 {
		p = e8
		q = e9
		b = bw
		fL = lq
		z = fa
		a4 = lr
		a5 = ls
		a6 = lt
		y = fx
		l4 = mo
		as = lu
		ci = lv
		goto a1
	}
	goto bu
aa:
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	lk = 1
	rZ = rY + lk
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(rZ)
	r0 = m.G0
	H = r0 - 32
	m.G0 = H
	Fn1147(m, H+12, j)
	a = m.M
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	if r1 != lk {
		goto bv
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	r = r2
g:
	m.G0 = H + 32
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l)+44)) = di
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = c2
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = e5
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = a1
	if a1 == 2 {
		goto bw
	}
	if r == 0 {
		goto bx
	}
	Fn1074(m, c1)
	a = m.M
	bv = r
am:
	sl = *(*int32)(unsafe.Add(a, uint32(j)+28))
	sm = *(*int32)(unsafe.Add(a, uint32(j)+32))
	sn = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if sn == 0 {
		goto by
	}
	lp = bv
bz:
	aj = cZ
	ak = c0
	F = l
	al = lp
	am = b6
	an = 1
	ao = a1
	goto b
an:
	Fn1868(m, lh)
	a = m.M
	cZ = k7
	c0 = k8
	l = k9
	e5 = la
	j = lb
	a0 = lc
	b6 = ld
	bt = le
	c1 = lf
	bu = lg
	a1 = mm
	di = mn
	c2 = li
	e6 = lj
	goto aa
bA:
	rW = m.G0
	k6 = 16
	aZ = rW - k6
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 1101649
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aZ)
	rX = Fn1273(m, 1060410, aZ+8)
	a = m.M
	m.G0 = aZ + k6
	aj = p
	ak = q
	F = b
	al = rX
	am = z
	an = 1
	ao = y
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	k5 = b + 24
	rT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bs = Fn1864(m, 20)
	a = m.M
	if bs != 0 {
		goto bC
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	tR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tS
	ml = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e2 != rL {
		goto ao
	}
	cY = b + 124
	rM = m.G0
	aY = rM - 16
	m.G0 = aY
	e3 = 4
	k3 = *(*int32)(unsafe.Add(a, uint32(cY)))
	rN = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	k4 = k3 << 1
	if uint32(e3) < uint32(k4) {
		goto bE
	}
	e4 = e3
bF:
	Fn1145(m, aY+e3, k3, rN, e4, 8, 32)
	a = m.M
	rO = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if rO != 1 {
		goto bG
	}
	rP = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	rQ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn27(m, rP, rQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	jr = base.B2i32(y == 2)
	if y == 2 {
		goto bH
	}
	tv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ty
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = js
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 34359738368
	aU = cJ
	bm = fL
	jt = js
ap:
	if aU == cJ+eF<<5 {
		goto bI
	}
	qg = *(*int32)(unsafe.Add(a, uint32(aU)))
	cK = aU + 32
	if qg == -1 {
		aU = cK
		bm = cK
		goto ap
	}
	Fn1165(m, b+136, aU+0)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eH == -1 {
		eK = eG
		goto bJ
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mg
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eH
	Fn1165(m, b+136, aU+16)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if qh != -1 {
		goto bK
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aa = b + 264
	eI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if eI < 0 {
		goto bL
	}
	ju = 21
bM:
	switch ju {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto m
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
	jv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if jw == 0 {
		goto bR
	}
	jx = jw
	cL = jv
bS:
	Fn1061(m, cL)
	a = m.M
	Fn1061(m, cL+16)
	a = m.M
	jy = jx + -1
	if jy != 0 {
		jx = jy
		cL = cL + 32
		goto bS
	}
bR:
	if eI == 0 {
		goto m
	}
	bV = jv
D:
	Fn1867(m, bV)
	a = m.M
m:
	eK = qi
bJ:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if jF == 0 {
		goto bT
	}
	E = jE
	jG = jF
bU:
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if eL < 0 {
		goto bV
	}
	jH = 21
bW:
	switch jH {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto n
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
	jI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if jJ == 0 {
		goto b1
	}
	jK = jJ
	cM = jI
b2:
	Fn1061(m, cM)
	a = m.M
	Fn1061(m, cM+16)
	a = m.M
	jL = jK + -1
	if jL != 0 {
		jK = jL
		cM = cM + 32
		goto b2
	}
b1:
	if eL == 0 {
		goto n
	}
	bW = jI
E:
	Fn1867(m, bW)
	a = m.M
n:
	ab = E + 16
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eN < 0 {
		goto b3
	}
	jR = 21
b4:
	switch jR {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto o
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
	jS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if jT == 0 {
		goto b9
	}
	jU = jT
	cN = jS
ca:
	Fn1061(m, cN)
	a = m.M
	Fn1061(m, cN+16)
	a = m.M
	jV = jU + -1
	if jV != 0 {
		jU = jV
		cN = cN + 32
		goto ca
	}
b9:
	if eN == 0 {
		goto o
	}
	bX = jS
F:
	Fn1867(m, bX)
	a = m.M
o:
	j1 = jG + -1
	if j1 != 0 {
		E = E + 32
		jG = j1
		goto bU
	}
bT:
	qy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if qy == 0 {
		cU = eK
		dh = y
		goto ab
	}
	Fn1868(m, jE)
	a = m.M
	cU = eK
	dh = y
ab:
	Fn1074(m, b+40)
	a = m.M
	aj = p
	ak = q
	F = b
	al = cU
	am = z
	an = jr
	ao = dh
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn1248(m, b+24, Q, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fQ == 2 {
		fc = aI
		goto Z
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fQ != 1 {
		goto cb
	}
	if J == 5 {
		goto cc
	}
	fR = 0
	if J < fR {
		fU = J
		do = fR
		goto aq
	}
	if J != 0 {
		goto cd
	}
	dq = 0
	dr = 1
	ds = -2147483636
	fn = 0
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fn | base.I64_extend_i32_u(dr)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ds
	m7 = m.G0
	R = m7 - 32
	m.G0 = R
	Fn1147(m, R+12, c)
	a = m.M
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if m8 != 1 {
		goto ce
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aJ = m9
p:
	m.G0 = R + 32
	if aJ != 0 {
		fZ = aJ
		goto cf
	}
	Fn1250(m, b+24, c)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	du = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if du != -1 {
		goto bD
	}
	fZ = fY
cf:
	S = b + 136
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if dv < 0 {
		goto cg
	}
	f0 = 21
ch:
	switch f0 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto q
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
	f1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if f2 == 0 {
		goto cm
	}
	f3 = f2
	ck = f1
cn:
	Fn1061(m, ck)
	a = m.M
	Fn1061(m, ck+16)
	a = m.M
	f4 = f3 + -1
	if f4 != 0 {
		f3 = f4
		ck = ck + 32
		goto cn
	}
cm:
	if dv == 0 {
		goto q
	}
	bB = f1
G:
	Fn1867(m, bB)
	a = m.M
q:
	fc = fZ
	goto Z
aj:
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(m2+dm))) = uint8(mV)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dm + 1
	goto X
a3:
	dn = fO
	goto a4
a5:
	m1 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = m1
	m.G0 = aH + 16
	goto aj
as:
	if y != 2 {
		goto bA
	}
	nq = m.G0
	T = nq - 32
	m.G0 = T
	Fn1147(m, T+12, c)
	a = m.M
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	if nr != 1 {
		goto co
	}
	ns = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aK = ns
r:
	m.G0 = T + 32
	if aK != 0 {
		fc = aK
		goto Z
	}
	Fn1147(m, b+264, c)
	a = m.M
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if nE != 1 {
		goto cp
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aj = p
	ak = q
	F = b
	al = nF
	am = z
	an = 1
	ao = y
	goto b
cb:
	l5 = 0
	if J == 5 {
		goto cq
	}
	fV = J
cr:
	dq = aI
	dr = fV
	ds = -2147483635
	fn = l5
	goto ar
at:
	if J == 0 {
		goto cs
	}
	base.MemoryCopy(m, dp, aI, J)
cs:
	dq = J
	dr = dp
	ds = -2147483636
	fn = base.I64_extend_i32_u(J) << 32
	goto ar
aq:
	if do == 0 {
		goto ct
	}
	Fn34(m, do, fU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+4))))
	if m3^1952804131|(m4^97) == 0 {
		fo = l4
		goto as
	}
	fT = Fn1865(m, 5)
	a = m.M
	if fT != 0 {
		dp = fT
		goto at
	}
	fU = 5
	do = 1
	goto aq
cd:
	fS = Fn1865(m, J)
	a = m.M
	if fS != 0 {
		dp = fS
		goto at
	}
	Fn34(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI+4))))
	if m5^1952804131|(m6^97) == 0 {
		fo = l5
		goto as
	}
	fV = 5
	goto cr
ce:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(R)+13)))
	if na != 1 {
		goto cu
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+14)))
	if nb != 58 {
		goto cv
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(cj)
	if nc != 1 {
		aJ = cj
		goto p
	}
	fW = c + 12
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	if fX == -1 {
		aJ = cj
		goto p
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dt != fX {
		goto cw
	}
	Fn32(m, fW)
	a = m.M
cw:
	ne = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(ne+dt))) = uint8(nd)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dt + 1
	aJ = cj
	goto p
cu:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 3
	ni = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nk = Fn1544(m, R+20, ni, nj)
	a = m.M
	aJ = nk
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 6
	nf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ng = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nh = Fn1544(m, R+20, nf, ng)
	a = m.M
	aJ = nh
	goto p
cl:
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if f7 == 0 {
		goto cx
	}
	f8 = f7
	dw = f6
cy:
	Fn1061(m, dw)
	a = m.M
	f9 = f8 + -1
	if f9 != 0 {
		f8 = f9
		dw = dw + 16
		goto cy
	}
cx:
	np = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if np == 0 {
		goto q
	}
	bB = f6
	goto G
ck:
	f5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn1061(m, f5)
	a = m.M
	bB = f5
	goto G
cj:
	nn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if nn == 0 {
		goto q
	}
	no = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bB = no
	goto G
ci:
	nl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if nl == 0 {
		goto q
	}
	nm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bB = nm
	goto G
cg:
	f0 = dv ^ -2147483648
	goto ch
co:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+13)))
	if nt != 1 {
		goto cz
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+14)))
	if nu != 58 {
		goto cA
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(cl)
	if nv != 1 {
		aK = cl
		goto r
	}
	ga = c + 12
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb == -1 {
		aK = cl
		goto r
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dx != gb {
		goto cB
	}
	Fn32(m, ga)
	a = m.M
cB:
	nx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(nx+dx))) = uint8(nw)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + 1
	aK = cl
	goto r
cz:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 3
	nB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nD = Fn1544(m, T+20, nB, nC)
	a = m.M
	aK = nD
	goto r
cA:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 6
	ny = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nA = Fn1544(m, T+20, ny, nz)
	a = m.M
	aK = nA
	goto r
cp:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	if nG != 1 {
		goto bB
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+266)))
	if nH != 123 {
		goto cC
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	gc = nI + -1
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(gc)
	if gc&255 != 0 {
		goto cD
	}
	gd = 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gd
	ge = b + gd
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = Fn1864(m, 20)
	a = m.M
	if a7 != 0 {
		goto cE
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	cI = Fn1245(m, c, b+287, 1103560)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	qe = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if qe == 0 {
		goto cF
	}
	jq = cI
cG:
	aj = p
	ak = q
	F = b
	al = jq
	am = z
	an = 1
	ao = y
	goto b
cD:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	nN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(nN)
	if nM != 1 {
		goto ac
	}
	gf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gf == -1 {
		goto ac
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dy != gf {
		goto au
	}
	nP = m.G0
	aL = nP - 16
	m.G0 = aL
	gg = *(*int32)(unsafe.Add(a, uint32(Q)))
	nQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gh = gg << 1
	gi = 8
	if uint32(gi) < uint32(gh) {
		goto cH
	}
	dz = gi
cI:
	Fn28(m, aL+4, gg, nQ, dz)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if nR != 1 {
		goto cJ
	}
	nS = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn27(m, nS, nT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	aj = p
	ak = q
	F = b
	al = a7
	am = z
	an = 1
	ao = y
	goto b
cE:
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = nK
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = nJ
	nL = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = nL
	ta = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(a7))) = ta
	goto cK
ac:
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(nW)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 34359738368
	Fn1148(m, b+24, b+160)
	a = m.M
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nX != 0 {
		i2 = gj
		me = fo
		i3 = ci
		goto av
	}
	gk = 0
	U = gk
	c7 = fo
	bC = 8
	cb = 2
	dA = gk
	ap = ci
cL:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if nY != 1 {
		goto cM
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	n0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(n0)
	a8 = d + 12
	if nZ != 1 {
		goto ad
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gl == -1 {
		goto ad
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dB != gl {
		goto aw
	}
	n2 = m.G0
	aM = n2 - 16
	m.G0 = aM
	gm = *(*int32)(unsafe.Add(a, uint32(a8)))
	n3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gn = gm << 1
	gp = 8
	if uint32(gp) < uint32(gn) {
		goto cN
	}
	dC = gp
cO:
	Fn28(m, aM+4, gm, n3, dC)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if n4 != 1 {
		goto cP
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	n6 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn27(m, n5, n6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(nV+dy))) = uint8(nO)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dy + 1
	goto ac
cH:
	dz = gh
	goto cI
cJ:
	nU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dz
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = nU
	m.G0 = aL + 16
	goto au
d:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ar == 0 {
		eE = ar
		goto cQ
	}
	v = i4
	i5 = ar
cR:
	p0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if p0 == -1 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if ez < 0 {
		goto cS
	}
	i6 = 21
cT:
	switch i6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto s
	case 12:
		goto cU
	case 14:
		goto cV
	case 17, 19:
		goto cW
	case 20:
		goto cX
	default:
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if i8 == 0 {
		goto cY
	}
	i9 = i8
	cG = i7
cZ:
	Fn1061(m, cG)
	a = m.M
	Fn1061(m, cG+16)
	a = m.M
	ja = i9 + -1
	if ja != 0 {
		i9 = ja
		cG = cG + 32
		goto cZ
	}
cY:
	if ez == 0 {
		goto s
	}
	bT = i7
H:
	Fn1867(m, bT)
	a = m.M
s:
	Z = v + 16
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eB < 0 {
		goto c0
	}
	jg = 21
c1:
	switch jg {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto h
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
	jh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ji == 0 {
		goto c6
	}
	jj = ji
	cH = jh
c7:
	Fn1061(m, cH)
	a = m.M
	Fn1061(m, cH+16)
	a = m.M
	jk = jj + -1
	if jk != 0 {
		jj = jk
		cH = cH + 32
		goto c7
	}
c6:
	if eB == 0 {
		goto h
	}
	bU = jh
I:
	Fn1867(m, bU)
	a = m.M
h:
	eD = i5 + -1
	if eD != 0 {
		v = v + 32
		i5 = eD
		goto cR
	}
	eE = eD
cQ:
	mf = 2
	qb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if qb != 0 {
		k7 = p
		k8 = q
		k9 = b
		la = eE
		lb = c
		lc = aB
		ld = z
		le = a4
		lf = a5
		lg = a6
		mm = mf
		lh = i4
		mn = aF
		li = aC
		lj = aD
		goto an
	}
	cZ = p
	c0 = q
	l = b
	e5 = eE
	j = c
	a0 = aB
	b6 = z
	bt = a4
	c1 = a5
	bu = a6
	a1 = mf
	di = aF
	c2 = aC
	e6 = aD
	goto aa
av:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = i2
	aB = pZ
	aF = me
	aC = as
	aD = i3
	goto d
c8:
	i2 = ex
	me = fv
	i3 = ey
	goto av
ax:
	Fn1148(m, b+24, b+160)
	a = m.M
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if pY == 0 {
		U = ex
		c7 = fv
		bC = i0
		cb = md
		dA = i1
		ap = ey
		goto cL
	}
	goto c8
J:
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ce | base.I64_extend_i32_u(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	px = m.G0
	X = px - 32
	m.G0 = X
	Fn1147(m, X+12, d)
	a = m.M
	py = int32(*(*uint8)(unsafe.Add(a, uint32(X)+12)))
	if py != 1 {
		goto c9
	}
	pz = *(*int32)(unsafe.Add(a, uint32(X)+16))
	aS = pz
t:
	m.G0 = X + 32
	if aS != 0 {
		iM = aS
		goto da
	}
	Fn1250(m, b+24, d)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if iL != -1 {
		goto db
	}
	iM = iK
da:
	Y = b + 264
	es = *(*int32)(unsafe.Add(a, uint32(Y)))
	if es < 0 {
		goto dc
	}
	iN = 21
dd:
	switch iN {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto u
	case 12:
		goto de
	case 14:
		goto df
	case 17, 19:
		goto dg
	case 20:
		goto dh
	default:
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if iP == 0 {
		goto di
	}
	iQ = iP
	cE = iO
dj:
	Fn1061(m, cE)
	a = m.M
	Fn1061(m, cE+16)
	a = m.M
	iR = iQ + -1
	if iR != 0 {
		iQ = iR
		cE = cE + 32
		goto dj
	}
di:
	if es == 0 {
		goto u
	}
	bR = iO
K:
	Fn1867(m, bR)
	a = m.M
u:
	ar = U
	aB = iM
	aF = ce
	aC = as
	aD = ap
	goto d
ay:
	if cb != 2 {
		goto dk
	}
	pe = m.G0
	W = pe - 32
	m.G0 = W
	Fn1147(m, W+12, d)
	a = m.M
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	if pf != 1 {
		goto dl
	}
	pg = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aQ = pg
v:
	m.G0 = W + 32
	if aQ != 0 {
		ar = U
		aB = aQ
		aF = cd
		aC = as
		aD = ap
		goto d
	}
	Fn1243(m, b+24, d)
	a = m.M
	mb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if mb != 2 {
		goto dm
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = U
	aB = ps
	aF = cd
	aC = as
	aD = ap
	goto d
cM:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dF
	if cb == 2 {
		goto dn
	}
	fq = cb
do:
	l6 = base.I64_extend_i32_u(dA)<<32 | base.I64_extend_i32_u(ap)
	c8 = c7
	cm = bC
	t = dF
	a9 = ap
	gw = 0
ae:
	ba = cm
dp:
	if ba == bC+U<<5 {
		goto dq
	}
	od = *(*int32)(unsafe.Add(a, uint32(ba)))
	cn = ba + 32
	if od == -1 {
		ba = cn
		goto dp
	}
	Fn1167(m, b+24, ba+0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb != -1 {
		goto dr
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dG = oe
	dH = a9
az:
	Fn1074(m, b+180)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ar = og
	aB = dG
	aF = c8
	aC = t
	aD = dH
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	Fn1248(m, b+24, a8, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gq == 2 {
		ar = U
		aB = at
		aF = c7
		aC = as
		aD = ap
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gq != 1 {
		goto ds
	}
	if K == 5 {
		goto dt
	}
	gr = 0
	if K < gr {
		gu = K
		dD = gr
		goto aA
	}
	if K != 0 {
		goto du
	}
	cA = 0
	ce = 0
	cB = 1
	cC = -2147483636
	goto J
aw:
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(n8+dB))) = uint8(n1)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dB + 1
	goto ad
cN:
	dC = gn
	goto cO
cP:
	n7 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(a8))) = dC
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = n7
	m.G0 = aM + 16
	goto aw
ds:
	gv = -2147483635
	fp = 0
	if K == 5 {
		goto dv
	}
	cA = at
	ce = fp
	cB = K
	cC = gv
	goto J
aB:
	if K == 0 {
		goto dw
	}
	base.MemoryCopy(m, dE, at, K)
dw:
	cA = K
	ce = base.I64_extend_i32_u(K) << 32
	cB = dE
	cC = -2147483636
	goto J
aA:
	if dD == 0 {
		goto dx
	}
	Fn34(m, dD, gu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	n9 = *(*int32)(unsafe.Add(a, uint32(at)))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	if n9^1701080681|(oa^120) == 0 {
		cd = c7
		goto ay
	}
	gt = Fn1865(m, 5)
	a = m.M
	if gt != 0 {
		dE = gt
		goto aB
	}
	gu = 5
	dD = 1
	goto aA
du:
	gs = Fn1865(m, K)
	a = m.M
	if gs != 0 {
		dE = gs
		goto aB
	}
	Fn34(m, 1, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn35(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	ob = *(*int32)(unsafe.Add(a, uint32(at)))
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	if ob^1701080681|(oc^120) == 0 {
		cd = fp
		goto ay
	}
	cA = at
	ce = fp
	cB = 5
	cC = gv
	goto J
dn:
	fq = 0
	goto do
dy:
	Fn92(m, 1106840, 97, 1106888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	Fn80(m, 1070412, 43, 1100752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn1632(m, 320, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	goto dA
c:
	iE = gw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iE
	c8 = aE
	cm = cn
	t = az
	a9 = aA
	gw = iE
	goto ae
aC:
	D = Fn1865(m, 320)
	a = m.M
	if D == 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(D)+272)) = t
	ep = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+270)) = uint16(ep)
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	iC = dI + 1
	if iC == ep {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	pc = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+268)) = uint16(pc)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if iA != dI {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = fu
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = iB
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+270)) = uint16(iD)
	tq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(D)+136)) = tq
	pd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = pd
	*(*int32)(unsafe.Add(a, uint32(D)+276)) = cy
	*(*uint16)(unsafe.Add(a, uint32(cy)+268)) = uint16(iD)
	*(*int32)(unsafe.Add(a, uint32(cy))) = D
	aE = fu
	az = D
	aA = iz
	goto c
dC:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	iy = 0
	en = 12
	eo = 1100768
	pb = m.G0
	i = pb - 32
	m.G0 = i
	if uint32(en) < uint32(aq) {
		goto dE
	}
	df = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(iy) <= uint32(aq) {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = iy
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aq
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = df | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = df | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	Fn92(m, 1101268, 81, 1101308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	ix = 0
	el = 11
	em = 1106744
	pa = m.G0
	h = pa - 32
	m.G0 = h
	if uint32(el) < uint32(ay) {
		goto dI
	}
	de = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ix) <= uint32(ay) {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ix
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ay
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = de | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = de | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn1632(m, 320, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	iw = 0
	ej = 11
	ek = 1106744
	o9 = m.G0
	g = o9 - 32
	m.G0 = g
	if uint32(ej) < uint32(aw) {
		goto dM
	}
	dd = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(iw) <= uint32(aw) {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dd | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dd | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn1632(m, 272, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if h6 == 0 {
		goto dP
	}
	u = h5
	h7 = h6
dQ:
	oX = *(*int32)(unsafe.Add(a, uint32(u)))
	if oX == -1 {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if ef < 0 {
		goto dR
	}
	h8 = 21
dS:
	switch h8 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto w
	case 12:
		goto dT
	case 14:
		goto dU
	case 17, 19:
		goto dV
	case 20:
		goto dW
	default:
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ia == 0 {
		goto dX
	}
	ib = ia
	cw = h9
dY:
	Fn1061(m, cw)
	a = m.M
	Fn1061(m, cw+16)
	a = m.M
	ic = ib + -1
	if ic != 0 {
		ib = ic
		cw = cw + 32
		goto dY
	}
dX:
	if ef == 0 {
		goto w
	}
	bP = h9
L:
	Fn1867(m, bP)
	a = m.M
w:
	V = u + 16
	eh = *(*int32)(unsafe.Add(a, uint32(V)))
	if eh < 0 {
		goto dZ
	}
	ij = 21
d0:
	switch ij {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto i
	case 12:
		goto d1
	case 14:
		goto d2
	case 17, 19:
		goto d3
	case 20:
		goto d4
	default:
	}
	ik = *(*int32)(unsafe.Add(a, uint32(V)+4))
	il = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if il == 0 {
		goto d5
	}
	im = il
	cx = ik
d6:
	Fn1061(m, cx)
	a = m.M
	Fn1061(m, cx+16)
	a = m.M
	in = im + -1
	if in != 0 {
		im = in
		cx = cx + 32
		goto d6
	}
d5:
	if eh == 0 {
		goto i
	}
	bQ = ik
M:
	Fn1867(m, bQ)
	a = m.M
i:
	it = h7 + -1
	if it != 0 {
		u = u + 32
		h7 = it
		goto dQ
	}
dP:
	iu = base.I32_wrap_i64(int64(uint64(l6) >> 32))
	iv = base.I32_wrap_i64(l6)
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if o8 == 0 {
		cZ = p
		c0 = q
		l = b
		e5 = iu
		j = c
		a0 = iv
		b6 = z
		bt = a4
		c1 = a5
		bu = a6
		a1 = fq
		di = l7
		c2 = t
		e6 = a9
		goto aa
	}
	k7 = p
	k8 = q
	k9 = b
	la = iu
	lb = c
	lc = iv
	ld = z
	le = a4
	lf = a5
	lg = a6
	mm = fq
	lh = h5
	mn = l7
	li = t
	lj = a9
	goto an
d7:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gy
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	if t == 0 {
		goto d8
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dJ = dI
	B = t
d9:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(B)+270)))
	if au != 0 {
		goto ea
	}
	L = au
aD:
	if dJ == 0 {
		goto eb
	}
	oi = *(*int32)(unsafe.Add(a, uint32(B+L<<2)+272))
	dJ = dJ + -1
	B = oi
	goto d9
dr:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1167(m, b+24, ba+16)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if of != -1 {
		goto d7
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb == 0 {
		dG = gx
		dH = A
		goto az
	}
	Fn1868(m, A)
	a = m.M
	dG = gx
	dH = A
	goto az
d8:
	ai = Fn1865(m, 272)
	a = m.M
	if ai == 0 {
		goto dC
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = h4
	oV = 1
	*(*uint16)(unsafe.Add(a, uint32(ai)+270)) = uint16(oV)
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bb
	tp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(ai)+136)) = tp
	oW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	aE = c9
	az = ai
	aA = A
	goto c
eb:
	cp = B + 4
	if uint32(au) < 11 {
		goto ec
	}
	gJ = b + 216
	if uint32(L) < 5 {
		bd = 4
		be = L
		cs = gJ
		goto af
	}
	switch L + -5 {
	case 0:
		bd = L
		be = L
		cs = gJ
		goto af
	case 1:
		goto ed
	default:
	}
	bd = 6
	be = L + -7
	cs = b + 212
af:
	av = Fn1865(m, 272)
	a = m.M
	if av == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	op = int32(*(*uint16)(unsafe.Add(a, uint32(B)+270)))
	aw = op + (bd ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(av)+270)) = uint16(aw)
	if 12 <= uint32(aw) {
		goto dL
	}
	dR = 12
	dS = bd * dR
	gO = cp + dS
	da = *(*int64)(unsafe.Add(a, uint32(gO)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = dS + dR
	bE = aw * dR
	oq = base.B2i32(bE == 0)
	if bE == 0 {
		goto ee
	}
	base.MemoryCopy(m, av+4, cp+gP, bE)
ee:
	gQ = B + 136
	if bE == 0 {
		goto ef
	}
	base.MemoryCopy(m, av+136, gQ+gP, bE)
ef:
	*(*uint16)(unsafe.Add(a, uint32(B)+270)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = av
	gR = gQ + dS
	tc = *(*int64)(unsafe.Add(a, uint32(gR)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tc
	or = *(*int32)(unsafe.Add(a, uint32(gR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = or
	bF = *(*int32)(unsafe.Add(a, uint32(cs)))
	gS = bF + 4
	ct = be * 12
	cu = gS + ct
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+270)))
	if uint32(dU) <= uint32(be) {
		goto aE
	}
	gT = 12
	gU = ct + gT
	bG = (dU - be) * gT
	os = base.B2i32(bG == 0)
	if bG == 0 {
		goto eg
	}
	base.MemoryCopy(m, gS+gU, cu, bG)
eg:
	if bG == 0 {
		goto aE
	}
	gV = bF + 136
	base.MemoryCopy(m, gV+gU, gV+ct, bG)
aE:
	*(*int32)(unsafe.Add(a, uint32(cu))) = bb
	gW = bF + ct
	td = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(gW)+136)) = td
	ot = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(gW)+144)) = ot
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = A
	ou = dU + 1
	*(*uint16)(unsafe.Add(a, uint32(bF)+270)) = uint16(ou)
	te = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = te
	ov = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ov
	if dT == -1 {
		aE = da
		az = t
		aA = A
		goto c
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ow
	tf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tf
	gX = *(*int32)(unsafe.Add(a, uint32(B)))
	if gX != 0 {
		goto eh
	}
	cy = av
	fu = da
	iz = A
	iA = 0
	iB = dT
	goto aC
ei:
	if bb != 0 {
		Fn1868(m, A)
		a = m.M
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+192))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = oj
	gI = aN + -4
	ok = *(*int32)(unsafe.Add(a, uint32(gI)))
	ol = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(gI))) = fr
	if 4294967293 < uint32(ok+-1) {
		c8 = fr
		cm = cn
		a9 = A
		goto ae
	}
	Fn1868(m, ol)
	a = m.M
	c8 = fr
	cm = cn
	a9 = A
	goto ae
ea:
	aN = B + 140
	dK = 0
	gz = au * 12
ej:
	oh = *(*int32)(unsafe.Add(a, uint32(aN+-132)))
	dL = *(*int32)(unsafe.Add(a, uint32(aN+-128)))
	if uint32(bc) < uint32(dL) {
		goto ek
	}
	dM = dL
el:
	dN = 0
	if dM == dN {
		co = dN
		goto aF
	}
	dO = A
	dP = oh
	gA = dM
em:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if gB != gC {
		goto en
	}
	gD = 1
	gE = gA + -1
	if gE != 0 {
		dO = dO + gD
		dP = dP + gD
		gA = gE
		goto em
	}
	co = dN
aF:
	if co != 0 {
		goto eo
	}
	dQ = bc - dL
ep:
	gF = 0
	gG = (base.B2i32(gF < dQ) - base.B2i32(dQ < gF)) & 255
	if gG != 1 {
		goto eq
	}
	gH = gz + -12
	if gH != 0 {
		aN = aN + 12
		dK = dK + 1
		gz = gH
		goto ej
	}
	L = au
	goto aD
eq:
	if gG == 0 {
		goto ei
	}
	L = dK
	goto aD
ek:
	dM = bc
	goto el
en:
	co = gB - gC
	goto aF
eo:
	dQ = co
	goto ep
ed:
	bd = 5
	be = 0
	cs = b + 212
	goto af
ec:
	cq = L * 12
	cr = cp + cq
	if uint32(au) <= uint32(L) {
		goto aG
	}
	gK = 12
	gL = cq + gK
	bD = (au - L) * gK
	om = base.B2i32(bD == 0)
	if bD == 0 {
		goto er
	}
	base.MemoryCopy(m, cp+gL, cr, bD)
er:
	if bD == 0 {
		goto aG
	}
	gM = B + 136
	base.MemoryCopy(m, gM+gL, gM+cq, bD)
aG:
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(cr))) = bb
	gN = B + cq
	tb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(gN)+136)) = tb
	on = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(gN)+144)) = on
	oo = au + 1
	*(*uint16)(unsafe.Add(a, uint32(B)+270)) = uint16(oo)
	aE = c9
	az = t
	aA = A
	goto c
eh:
	dV = gX
	fs = da
	dW = 0
	dX = B
	dZ = av
	d0 = dT
	ft = da
	f = dV
	db = fs
	gY = dW
	gZ = dX
	dY = dZ
	bH = d0
	cc = ft
es:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(gZ)+268)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+270)))
	if uint32(aO) < 11 {
		goto et
	}
	g0 = b + 212
	if 5 <= uint32(G) {
		goto eu
	}
	ax = 4
	ah = G
	cv = g0
ag:
	o = Fn1865(m, 320)
	a = m.M
	if o == 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+270)))
	ay = oE + (ax ^ -1)
	*(*uint16)(unsafe.Add(a, uint32(o)+270)) = uint16(ay)
	hn = f + 4
	ho = 12
	d4 = ax * ho
	hp = hn + d4
	d5 = *(*int32)(unsafe.Add(a, uint32(hp)))
	dc = *(*int64)(unsafe.Add(a, uint32(hp)+4))
	hq = f + 136
	hr = hq + d4
	oF = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oF
	ti = *(*int64)(unsafe.Add(a, uint32(hr)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ti
	if uint32(ho) <= uint32(ay) {
		goto dH
	}
	hs = 12
	ht = d4 + hs
	bL = ay * hs
	oG = base.B2i32(bL == 0)
	if bL == 0 {
		goto ev
	}
	base.MemoryCopy(m, o+4, hn+ht, bL)
ev:
	if bL == 0 {
		goto ew
	}
	base.MemoryCopy(m, o+136, hq+ht, bL)
ew:
	*(*uint16)(unsafe.Add(a, uint32(f)+270)) = uint16(ax)
	tj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = tj
	oH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = oH
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+270)))
	aq = d6 + 1
	if 11 < uint32(d6) {
		goto dD
	}
	if aO-ax != aq {
		goto dG
	}
	hu = aq << 2
	if hu == 0 {
		goto ex
	}
	base.MemoryCopy(m, o+272, f+ax<<2+276, hu)
ex:
	hv = 3
	hw = aq & hv
	if uint32(d6) < uint32(hv) {
		d7 = 0
		goto ey
	}
	aP = 3
	bi = o + 284
ez:
	hx = *(*int32)(unsafe.Add(a, uint32(bi+-12)))
	oI = aP + -3
	*(*uint16)(unsafe.Add(a, uint32(hx)+268)) = uint16(oI)
	*(*int32)(unsafe.Add(a, uint32(hx))) = o
	hy = *(*int32)(unsafe.Add(a, uint32(bi+-8)))
	oJ = aP + -2
	*(*uint16)(unsafe.Add(a, uint32(hy)+268)) = uint16(oJ)
	*(*int32)(unsafe.Add(a, uint32(hy))) = o
	hz = *(*int32)(unsafe.Add(a, uint32(bi+-4)))
	oK = aP + -1
	*(*uint16)(unsafe.Add(a, uint32(hz)+268)) = uint16(oK)
	*(*int32)(unsafe.Add(a, uint32(hz))) = o
	hA = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*uint16)(unsafe.Add(a, uint32(hA)+268)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(hA))) = o
	hB = aP + 4
	if 0-aq&28+hB != 3 {
		aP = hB
		bi = bi + 16
		goto ez
	}
	if hw == 0 {
		goto eA
	}
	d7 = aP + 1
ey:
	d8 = d7
	d9 = o + d7<<2 + 272
	hC = hw
eB:
	hD = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*uint16)(unsafe.Add(a, uint32(hD)+268)) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(hD))) = o
	hE = hC + -1
	if hE != 0 {
		d8 = d8 + 1
		d9 = d9 + 4
		hC = hE
		goto eB
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	tk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tk
	oL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oL
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	C = *(*int32)(unsafe.Add(a, uint32(cv)))
	hF = C + 4
	ea = ah * 12
	bM = hF + ea
	hG = 1
	bj = ah + hG
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(C)+270)))
	oM = bN + hG
	if uint32(ah) < uint32(bN) {
		goto eC
	}
	*(*int64)(unsafe.Add(a, uint32(bM)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bM))) = bH
	hH = C + ea
	tl = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(hH)+136)) = tl
	oN = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(hH)+144)) = oN
aH:
	*(*uint16)(unsafe.Add(a, uint32(C)+270)) = uint16(oM)
	hP = 2
	*(*int32)(unsafe.Add(a, uint32(C+bj<<(uint(hP)%32))+272)) = dY
	hQ = bN + hP
	if uint32(hQ) <= uint32(bj) {
		goto aI
	}
	hR = bN - ah
	hS = (hR + 1) & 3
	if hS == 0 {
		ee = bj
		goto eD
	}
	ec = bj
	ed = C + ah<<2 + 276
	hT = hS
eE:
	hU = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*uint16)(unsafe.Add(a, uint32(hU)+268)) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(hU))) = C
	hV = ec + 1
	hW = hT + -1
	if hW != 0 {
		ec = hV
		ed = ed + 4
		hT = hW
		goto eE
	}
	ee = hV
eD:
	if uint32(hR) < 3 {
		goto aI
	}
	bk = ee
	bl = C + ee<<2 + 284
eF:
	hX = *(*int32)(unsafe.Add(a, uint32(bl+-12)))
	*(*uint16)(unsafe.Add(a, uint32(hX)+268)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(hX))) = C
	hY = *(*int32)(unsafe.Add(a, uint32(bl+-8)))
	oQ = bk + 1
	*(*uint16)(unsafe.Add(a, uint32(hY)+268)) = uint16(oQ)
	*(*int32)(unsafe.Add(a, uint32(hY))) = C
	hZ = *(*int32)(unsafe.Add(a, uint32(bl+-4)))
	oR = bk + 2
	*(*uint16)(unsafe.Add(a, uint32(hZ)+268)) = uint16(oR)
	*(*int32)(unsafe.Add(a, uint32(hZ))) = C
	h0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	oS = bk + 3
	*(*uint16)(unsafe.Add(a, uint32(h0)+268)) = uint16(oS)
	*(*int32)(unsafe.Add(a, uint32(h0))) = C
	h1 = bk + 4
	if hQ != h1 {
		bk = h1
		bl = bl + 16
		goto eF
	}
aI:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = oT
	tn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tn
	if d5 == -1 {
		aE = dc
		az = t
		aA = f
		goto c
	}
	h2 = gY + 1
	oU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oU
	to = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = to
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if h3 == 0 {
		cy = o
		fu = dc
		iz = f
		iA = h2
		iB = d5
		goto aC
	}
	dV = h3
	fs = dc
	dW = h2
	dX = f
	dZ = o
	d0 = d5
	ft = dc
	f = dV
	db = fs
	gY = dW
	gZ = dX
	dY = dZ
	bH = d0
	cc = ft
	goto es
eu:
	switch G + -5 {
	case 0:
		ax = G
		ah = G
		cv = g0
		goto ag
	case 1:
		goto eG
	default:
	}
	ax = 6
	ah = G + -7
	cv = b + 208
	goto ag
et:
	g1 = f + 136
	g2 = G * 12
	bI = g1 + g2
	g3 = f + 4
	bJ = g3 + g2
	bf = G + 1
	if uint32(G) < uint32(aO) {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(bJ)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bH
	tg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(bI))) = tg
	ox = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ox
aJ:
	oA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+270)) = uint16(oA)
	ha = 2
	*(*int32)(unsafe.Add(a, uint32(f+bf<<(uint(ha)%32))+272)) = dY
	hb = aO + ha
	if uint32(hb) <= uint32(bf) {
		aE = db
		az = t
		aA = f
		goto c
	}
	hc = aO - G
	hd = (hc + 1) & 3
	if hd == 0 {
		d3 = bf
		goto eI
	}
	d1 = bf
	d2 = f + G<<2 + 276
	he = hd
eJ:
	hf = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*uint16)(unsafe.Add(a, uint32(hf)+268)) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(hf))) = f
	hg = d1 + 1
	hh = he + -1
	if hh != 0 {
		d1 = hg
		d2 = d2 + 4
		he = hh
		goto eJ
	}
	d3 = hg
eI:
	if uint32(hc) < 3 {
		aE = db
		az = t
		aA = f
		goto c
	}
	bg = d3
	bh = f + d3<<2 + 284
eK:
	hi = *(*int32)(unsafe.Add(a, uint32(bh+-12)))
	*(*uint16)(unsafe.Add(a, uint32(hi)+268)) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(hi))) = f
	hj = *(*int32)(unsafe.Add(a, uint32(bh+-8)))
	oB = bg + 1
	*(*uint16)(unsafe.Add(a, uint32(hj)+268)) = uint16(oB)
	*(*int32)(unsafe.Add(a, uint32(hj))) = f
	hk = *(*int32)(unsafe.Add(a, uint32(bh+-4)))
	oC = bg + 2
	*(*uint16)(unsafe.Add(a, uint32(hk)+268)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(hk))) = f
	hl = *(*int32)(unsafe.Add(a, uint32(bh)))
	oD = bg + 3
	*(*uint16)(unsafe.Add(a, uint32(hl)+268)) = uint16(oD)
	*(*int32)(unsafe.Add(a, uint32(hl))) = f
	hm = bg + 4
	if hb != hm {
		bg = hm
		bh = bh + 16
		goto eK
	}
	aE = db
	az = t
	aA = f
	goto c
eH:
	g4 = 12
	g5 = bf * g4
	g6 = aO - G
	bK = g6 * g4
	oy = base.B2i32(bK == 0)
	if bK == 0 {
		goto eL
	}
	base.MemoryCopy(m, g3+g5, bJ, bK)
eL:
	if bK == 0 {
		goto eM
	}
	base.MemoryCopy(m, g1+g5, bI, bK)
eM:
	*(*int64)(unsafe.Add(a, uint32(bJ)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bH
	th = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(bI))) = th
	oz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = oz
	g7 = g6 << 2
	if g7 == 0 {
		goto aJ
	}
	g8 = f + 272
	g9 = 2
	base.MemoryCopy(m, g8+G<<(uint(g9)%32)+8, g8+bf<<(uint(g9)%32), g7)
	goto aJ
eG:
	ax = 5
	ah = 0
	cv = b + 208
	goto ag
eC:
	hI = 12
	hJ = bj * hI
	hK = bN - ah
	bO = hK * hI
	oO = base.B2i32(bO == 0)
	if bO == 0 {
		goto eN
	}
	base.MemoryCopy(m, hF+hJ, bM, bO)
eN:
	*(*int64)(unsafe.Add(a, uint32(bM)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(bM))) = bH
	hL = C + 136
	eb = hL + ea
	if bO == 0 {
		goto eO
	}
	base.MemoryCopy(m, hL+hJ, eb, bO)
eO:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = oP
	tm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(eb))) = tm
	hM = hK << 2
	if hM == 0 {
		goto aH
	}
	hN = C + 272
	hO = 2
	base.MemoryCopy(m, hN+ah<<(uint(hO)%32)+8, hN+bj<<(uint(hO)%32), hM)
	goto aH
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ig == 0 {
		goto eP
	}
	ih = ig
	eg = ie
eQ:
	Fn1061(m, eg)
	a = m.M
	ii = ih + -1
	if ii != 0 {
		ih = ii
		eg = eg + 16
		goto eQ
	}
eP:
	o2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if o2 == 0 {
		goto w
	}
	bP = ie
	goto L
dV:
	id = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn1061(m, id)
	a = m.M
	bP = id
	goto L
dU:
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if o0 == 0 {
		goto w
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bP = o1
	goto L
dT:
	oY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if oY == 0 {
		goto w
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bP = oZ
	goto L
dR:
	h8 = ef ^ -2147483648
	goto dS
d4:
	ip = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if iq == 0 {
		goto eR
	}
	ir = iq
	ei = ip
eS:
	Fn1061(m, ei)
	a = m.M
	is = ir + -1
	if is != 0 {
		ir = is
		ei = ei + 16
		goto eS
	}
eR:
	o7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if o7 == 0 {
		goto i
	}
	bQ = ip
	goto M
d3:
	io = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Fn1061(m, io)
	a = m.M
	bQ = io
	goto M
d2:
	o5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if o5 == 0 {
		goto i
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bQ = o6
	goto M
d1:
	o3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if o3 == 0 {
		goto i
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bQ = o4
	goto M
dZ:
	ij = eh ^ -2147483648
	goto d0
dN:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ej
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dd | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dd | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ej
	l8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = l8 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = l8 | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = el
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = de | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = de | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = el
	l9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = l9 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l9 | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = en
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = df | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = df | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = en
	ma = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ma | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ma | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	pv = m.G0
	iH = 16
	aR = pv - iH
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aR))) = 1101644
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aR)
	pw = Fn1273(m, 1060410, aR+8)
	a = m.M
	m.G0 = aR + iH
	ar = U
	aB = pw
	aF = cd
	aC = as
	aD = ap
	goto d
dl:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(W)+13)))
	if ph != 1 {
		goto eT
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(W)+14)))
	if pi != 58 {
		goto eU
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(cz)
	if pj != 1 {
		aQ = cz
		goto v
	}
	iF = d + 12
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG == -1 {
		aQ = cz
		goto v
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if eq != iG {
		goto eV
	}
	Fn32(m, iF)
	a = m.M
eV:
	pl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(pl+eq))) = uint8(pk)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eq + 1
	aQ = cz
	goto v
eT:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = 3
	pp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pr = Fn1544(m, W+20, pp, pq)
	a = m.M
	aQ = pr
	goto v
eU:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = 6
	pm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	po = Fn1544(m, W+20, pm, pn)
	a = m.M
	aQ = po
	goto v
dm:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ex = U
	fv = cd
	i0 = bC
	md = mb
	i1 = pt
	ey = pu
	goto ax
db:
	tr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ts
	mc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if U != pQ {
		ew = bC
		goto aK
	}
	cF = b + 168
	pR = m.G0
	aT = pR - 16
	m.G0 = aT
	eu = 4
	iX = *(*int32)(unsafe.Add(a, uint32(cF)))
	pS = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	iY = iX << 1
	if uint32(eu) < uint32(iY) {
		goto eW
	}
	ev = eu
eX:
	Fn1145(m, aT+eu, iX, pS, ev, 8, 32)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if pT != 1 {
		goto eY
	}
	pU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn27(m, pU, pV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(X)+13)))
	if pA != 1 {
		goto eZ
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+14)))
	if pB != 58 {
		goto e0
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(cD)
	if pC != 1 {
		aS = cD
		goto t
	}
	iI = d + 12
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	if iJ == -1 {
		aS = cD
		goto t
	}
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	er = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if er != iJ {
		goto e1
	}
	Fn32(m, iI)
	a = m.M
e1:
	pE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(pE+er))) = uint8(pD)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = er + 1
	aS = cD
	goto t
eZ:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 3
	pI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pK = Fn1544(m, X+20, pI, pJ)
	a = m.M
	aS = pK
	goto t
e0:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 6
	pF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	pG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	pH = Fn1544(m, X+20, pF, pG)
	a = m.M
	aS = pH
	goto t
dh:
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if iU == 0 {
		goto e2
	}
	iV = iU
	et = iT
e3:
	Fn1061(m, et)
	a = m.M
	iW = iV + -1
	if iW != 0 {
		iV = iW
		et = et + 16
		goto e3
	}
e2:
	pP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if pP == 0 {
		goto u
	}
	bR = iT
	goto K
dg:
	iS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn1061(m, iS)
	a = m.M
	bR = iS
	goto K
df:
	pN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if pN == 0 {
		goto u
	}
	pO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bR = pO
	goto K
de:
	pL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if pL == 0 {
		goto u
	}
	pM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bR = pM
	goto K
dc:
	iN = es ^ -2147483648
	goto dd
aK:
	bS = ew + U<<5
	tt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(bS))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(bS)+24)) = mc
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = iK
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = iL
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = tu
	iZ = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iZ
	ex = iZ
	fv = mc
	i0 = ew
	md = cb
	i1 = dA
	ey = ap
	goto ax
e4:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ew = pX
	goto aK
eW:
	ev = iY
	goto eX
eY:
	pW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ev
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = pW
	m.G0 = aT + 16
	goto e4
cX:
	jc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if jd == 0 {
		goto e5
	}
	je = jd
	eA = jc
e6:
	Fn1061(m, eA)
	a = m.M
	jf = je + -1
	if jf != 0 {
		je = jf
		eA = eA + 16
		goto e6
	}
e5:
	p5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if p5 == 0 {
		goto s
	}
	bT = jc
	goto H
cW:
	jb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn1061(m, jb)
	a = m.M
	bT = jb
	goto H
cV:
	p3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if p3 == 0 {
		goto s
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bT = p4
	goto H
cU:
	p1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if p1 == 0 {
		goto s
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bT = p2
	goto H
cS:
	i6 = ez ^ -2147483648
	goto cT
c5:
	jm = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if jn == 0 {
		goto e7
	}
	jo = jn
	eC = jm
e8:
	Fn1061(m, eC)
	a = m.M
	jp = jo + -1
	if jp != 0 {
		jo = jp
		eC = eC + 16
		goto e8
	}
e7:
	qa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if qa == 0 {
		goto h
	}
	bU = jm
	goto I
c4:
	jl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Fn1061(m, jl)
	a = m.M
	bU = jl
	goto I
c3:
	p8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if p8 == 0 {
		goto h
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bU = p9
	goto I
c2:
	p6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if p6 == 0 {
		goto h
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bU = p7
	goto I
c0:
	jg = eB ^ -2147483648
	goto c1
cF:
	qf = Fn1544(m, cI, qc, qd)
	a = m.M
	Fn1867(m, cI)
	a = m.M
	jq = qf
	goto cG
a:
	ad = b + 216
	eW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if eW < 0 {
		goto e9
	}
	kw = 21
fa:
	switch kw {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto x
	case 12:
		goto fb
	case 14:
		goto fc
	case 17, 19:
		goto fd
	case 20:
		goto fe
	default:
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ky == 0 {
		goto ff
	}
	kz = ky
	cV = kx
fg:
	Fn1061(m, cV)
	a = m.M
	Fn1061(m, cV+16)
	a = m.M
	kA = kz + -1
	if kA != 0 {
		kz = kA
		cV = cV + 32
		goto fg
	}
ff:
	if eW == 0 {
		goto x
	}
	b2 = kx
N:
	Fn1867(m, b2)
	a = m.M
x:
	tP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tQ
	ry = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ry
	mk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eF == 0 {
		goto fh
	}
	w = cJ
	kH = eF
fi:
	rz = *(*int32)(unsafe.Add(a, uint32(w)))
	if rz == -1 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if eY < 0 {
		goto fj
	}
	kI = 21
fk:
	switch kI {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto y
	case 12:
		goto fl
	case 14:
		goto fm
	case 17, 19:
		goto fn
	case 20:
		goto fo
	default:
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if kK == 0 {
		goto fp
	}
	kL = kK
	cW = kJ
fq:
	Fn1061(m, cW)
	a = m.M
	Fn1061(m, cW+16)
	a = m.M
	kM = kL + -1
	if kM != 0 {
		kL = kM
		cW = cW + 32
		goto fq
	}
fp:
	if eY == 0 {
		goto y
	}
	b3 = kJ
O:
	Fn1867(m, b3)
	a = m.M
y:
	ae = w + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if e0 < 0 {
		goto fr
	}
	kS = 21
fs:
	switch kS {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto j
	case 12:
		goto ft
	case 14:
		goto fu
	case 17, 19:
		goto fv
	case 20:
		goto fw
	default:
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if kU == 0 {
		goto fx
	}
	kV = kU
	cX = kT
fy:
	Fn1061(m, cX)
	a = m.M
	Fn1061(m, cX+16)
	a = m.M
	kW = kV + -1
	if kW != 0 {
		kV = kW
		cX = cX + 32
		goto fy
	}
fx:
	if e0 == 0 {
		goto j
	}
	b4 = kT
P:
	Fn1867(m, b4)
	a = m.M
j:
	k2 = kH + -1
	if k2 != 0 {
		w = w + 32
		kH = k2
		goto fi
	}
fh:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if rK == 0 {
		ag = p
		k = q
		n = b
		bx = kG
		fk = N
		fl = O
		fy = P
		cf = mk
		goto Y
	}
	Fn1868(m, cJ)
	a = m.M
	ag = p
	k = q
	n = b
	bx = kG
	fk = N
	fl = O
	fy = P
	cf = mk
	goto Y
aL:
	kf = b + 264
	Fn1063(m, kf)
	a = m.M
	Fn1169(m, kf, b+216)
	a = m.M
	cR = b + 136 | 4
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q3 == -1 {
		goto fz
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = q4
	tG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(cR))) = tG
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	tH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	N = -2147483644
	O = q5
	P = tH
	goto a
k:
	N = j7
	O = bo
	P = bz
	goto a
fA:
	bz = base.I64_extend_i32_u(aW & 255)
	goto k
bH:
	q1 = m.G0
	ke = 16
	aX = q1 - ke
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1101649
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = base.I64_extend_i32_u(int32(348))<<32 | base.I64_extend_i32_u(aX)
	q2 = Fn1273(m, 1060390, aX+8)
	a = m.M
	m.G0 = aX + ke
	aj = p
	ak = q
	F = b
	al = q2
	am = z
	an = jr
	ao = y
	goto b
bI:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bZ == -1 {
		cU = aW
		dh = y
		goto ab
	}
	dg = base.I64_extend_i32_u(jt)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	j5 = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	if bZ != j5 {
		goto fB
	}
	N = j5
	O = aW & 255
	P = dg
	goto a
bK:
	tz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tA
	eP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eP != qz {
		goto aM
	}
	cO = b + 232
	qA = m.G0
	aV = qA - 16
	m.G0 = aV
	eQ = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	qB = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	j3 = j2 << 1
	if uint32(eQ) < uint32(j3) {
		goto fC
	}
	eR = eQ
fD:
	Fn433(m, aV+eQ, j2, qB, eR, 8, 32)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if qC != 1 {
		goto fE
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn27(m, qD, qE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	jA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if jB == 0 {
		goto fF
	}
	jC = jB
	eJ = jA
fG:
	Fn1061(m, eJ)
	a = m.M
	jD = jC + -1
	if jD != 0 {
		jC = jD
		eJ = eJ + 16
		goto fG
	}
fF:
	qn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if qn == 0 {
		goto m
	}
	bV = jA
	goto D
bP:
	jz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	Fn1061(m, jz)
	a = m.M
	bV = jz
	goto D
bO:
	ql = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ql == 0 {
		goto m
	}
	qm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bV = qm
	goto D
bN:
	qj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if qj == 0 {
		goto m
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bV = qk
	goto D
bL:
	ju = eI ^ -2147483648
	goto bM
b0:
	jN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if jO == 0 {
		goto fH
	}
	jP = jO
	eM = jN
fI:
	Fn1061(m, eM)
	a = m.M
	jQ = jP + -1
	if jQ != 0 {
		jP = jQ
		eM = eM + 16
		goto fI
	}
fH:
	qs = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if qs == 0 {
		goto n
	}
	bW = jN
	goto E
bZ:
	jM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn1061(m, jM)
	a = m.M
	bW = jM
	goto E
bY:
	qq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if qq == 0 {
		goto n
	}
	qr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bW = qr
	goto E
bX:
	qo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if qo == 0 {
		goto n
	}
	qp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bW = qp
	goto E
bV:
	jH = eL ^ -2147483648
	goto bW
b8:
	jX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if jY == 0 {
		goto fJ
	}
	jZ = jY
	eO = jX
fK:
	Fn1061(m, eO)
	a = m.M
	j0 = jZ + -1
	if j0 != 0 {
		jZ = j0
		eO = eO + 16
		goto fK
	}
fJ:
	qx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if qx == 0 {
		goto o
	}
	bX = jX
	goto F
b7:
	jW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Fn1061(m, jW)
	a = m.M
	bX = jW
	goto F
b6:
	qv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if qv == 0 {
		goto o
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bX = qw
	goto F
b5:
	qt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if qt == 0 {
		goto o
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bX = qu
	goto F
b3:
	jR = eN ^ -2147483648
	goto b4
aM:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	bY = qG + eP<<5
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = mg
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(bY))) = eH
	tB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(bY)+24)) = tC
	j4 = eP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = j4
	aU = cK
	bm = cK
	jt = j4
	goto ap
fC:
	eR = j3
	goto fD
fE:
	qF = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = eR
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = qF
	m.G0 = aV + 16
	goto aM
fB:
	qH = m.G0
	j6 = 16
	cP = qH - j6
	m.G0 = cP
	Fn1266(m, cP, b+216)
	a = m.M
	bn = Fn1556(m, cP, b+287, 1103640)
	a = m.M
	m.G0 = cP + j6
	qI = *(*int32)(unsafe.Add(a, uint32(bn)))
	switch qI {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
		bo = bm
	}
Q:
	fw = base.I64_extend_i32_u(aW)
	Fn1868(m, bn)
	a = m.M
	j7 = -2147483647
	if bZ < 0 {
		goto fN
	}
	j8 = 21
fO:
	switch j8 + -1 {
	case 0:
		goto fA
	case 1:
		goto fP
	case 2:
		goto fQ
	case 3, 7:
		N = j7
		O = bo
		P = dg
		goto a
	case 4:
		goto fR
	case 5:
		goto fS
	case 6:
		goto fT
	default:
	}
	qN = m.G0
	j9 = 16
	cQ = qN - j9
	m.G0 = cQ
	Fn1266(m, cQ, b+216)
	a = m.M
	bp = Fn1556(m, cQ, b+287, 1100816)
	a = m.M
	m.G0 = cQ + j9
	qO = *(*int32)(unsafe.Add(a, uint32(bp)))
	switch qO {
	case 0:
		goto fU
	case 1:
		goto fV
	default:
	}
R:
	Fn1868(m, bp)
	a = m.M
	Fn1167(m, b+136, b+216)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kb == -1 {
		goto fW
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+140))
	N = -2147483646
	O = kb
	P = tD
	goto a
fM:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	if qL != 3 {
		bo = bm
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	m.T0[qM].(func(*base.Module, int32))(m, eS)
	a = m.M
	bo = eS
	goto Q
fL:
	qJ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if qJ == 0 {
		bo = bm
		goto Q
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Fn1868(m, qK)
	a = m.M
	bo = bm
	goto Q
fT:
	bz = base.I64_extend_i32_s(aW)
	goto k
fS:
	bz = base.I64_extend16_s(fw)
	goto k
fR:
	bz = base.I64_extend8_s(fw)
	goto k
fQ:
	bz = fw
	goto k
fP:
	bz = base.I64_extend_i32_u(aW & 65535)
	goto k
fN:
	j8 = bZ ^ -2147483648
	goto fO
fV:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+4)))
	if qR != 3 {
		goto R
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	qS = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	m.T0[qS].(func(*base.Module, int32))(m, ka)
	a = m.M
	goto R
fU:
	qP = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if qP == 0 {
		goto R
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Fn1868(m, qQ)
	a = m.M
	goto R
fW:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	qT = *(*int32)(unsafe.Add(a, uint32(bq)))
	switch qT {
	case 0:
		goto fX
	case 1:
		goto fY
	default:
	}
S:
	Fn1868(m, bq)
	a = m.M
	Fn1168(m, b+136, b+216)
	a = m.M
	qY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if qY != -1 {
		goto fZ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qZ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	goto aL
fY:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	if qW != 3 {
		goto S
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	qX = *(*int32)(unsafe.Add(a, uint32(kc)+12))
	m.T0[qX].(func(*base.Module, int32))(m, kc)
	a = m.M
	goto S
fX:
	qU = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if qU == 0 {
		goto S
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	Fn1868(m, qV)
	a = m.M
	goto S
fZ:
	tE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tE
	mh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mh
	kd = base.I32_wrap_i64(mh)
	if kd == -1 {
		goto aL
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	N = kd
	O = q0
	P = tF
	goto a
fz:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q6
	kg = -1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kg
	Fn1063(m, b+136)
	a = m.M
	Fn1170(m, b+264, b+216)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if q7 != kg {
		q8 = *(*int32)(unsafe.Add(a, uint32(b)+272))
		*(*int32)(unsafe.Add(a, uint32(cR)+8)) = q8
		tI = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(cR))) = tI
		q9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
		tJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
		N = -2147483643
		O = q9
		P = tJ
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	kh = b + 136
	Fn1063(m, kh)
	a = m.M
	Fn1171(m, kh, b+216)
	a = m.M
	cS = b + 140
	rb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if rb == 0 {
		rc = *(*int32)(unsafe.Add(a, uint32(cS)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = rc
		mi = *(*int64)(unsafe.Add(a, uint32(cS)))
		*(*int64)(unsafe.Add(a, uint32(b)+268)) = mi
		tK = *(*int64)(unsafe.Add(a, uint32(b)+272))
		N = -2147483642
		O = base.I32_wrap_i64(mi)
		P = tK
		goto a
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rd
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	Fn1063(m, b+264)
	a = m.M
	Fn1172(m, b+136, b+216)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if re == 0 {
		rf = *(*int32)(unsafe.Add(a, uint32(cS)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = rf
		mj = *(*int64)(unsafe.Add(a, uint32(cS)))
		*(*int64)(unsafe.Add(a, uint32(b)+268)) = mj
		tL = *(*int64)(unsafe.Add(a, uint32(b)+272))
		N = -2147483641
		O = base.I32_wrap_i64(mj)
		P = tL
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rg
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = -1
	Fn1063(m, b+264)
	a = m.M
	Fn1173(m, b+136, b+216)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(b)+140))
	rh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if rh == 0 {
		tM = *(*int64)(unsafe.Add(a, uint32(b)+144))
		N = -2147483640
		O = ki
		P = tM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ki
	kj = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kj
	kk = b + 264
	Fn1063(m, kk)
	a = m.M
	Fn1174(m, kk, b+216)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ri != kj {
		kl = b + 136 | 4
		rj = *(*int32)(unsafe.Add(a, uint32(b)+272))
		*(*int32)(unsafe.Add(a, uint32(kl)+8)) = rj
		tN = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(kl))) = tN
		rk = *(*int32)(unsafe.Add(a, uint32(b)+140))
		tO = *(*int64)(unsafe.Add(a, uint32(b)+144))
		N = -2147483639
		O = rk
		P = tO
		goto a
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	Fn1063(m, b+136)
	a = m.M
	b0 = 53
	rm = m.G0
	br = rm - 16
	m.G0 = br
	eT = Fn1864(m, b0)
	a = m.M
	if eT == 0 {
		goto f0
	}
	base.MemoryCopy(m, eT, int32(1101725), b0)
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = b0
	rn = Fn1554(m, br+4)
	a = m.M
	m.G0 = br + 16
	ac = b + 216
	eU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if eU < 0 {
		goto f1
	}
	km = 21
f2:
	switch km {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 16, 18:
		goto z
	case 12:
		goto f3
	case 14:
		goto f4
	case 17, 19:
		goto f5
	case 20:
		goto f6
	default:
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ko == 0 {
		goto f7
	}
	kp = ko
	cT = kn
f8:
	Fn1061(m, cT)
	a = m.M
	Fn1061(m, cT+16)
	a = m.M
	kq = kp + -1
	if kq != 0 {
		kp = kq
		cT = cT + 32
		goto f8
	}
f7:
	if eU == 0 {
		goto z
	}
	b1 = kn
T:
	Fn1867(m, b1)
	a = m.M
z:
	cU = rn
	dh = dg
	goto ab
f0:
	Fn27(m, 1, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	ks = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if kt == 0 {
		goto f9
	}
	ku = kt
	eV = ks
ga:
	Fn1061(m, eV)
	a = m.M
	kv = ku + -1
	if kv != 0 {
		ku = kv
		eV = eV + 16
		goto ga
	}
f9:
	rs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if rs == 0 {
		goto z
	}
	b1 = ks
	goto T
f5:
	kr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	Fn1061(m, kr)
	a = m.M
	b1 = kr
	goto T
f4:
	rq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if rq == 0 {
		goto z
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b1 = rr
	goto T
f3:
	ro = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ro == 0 {
		goto z
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b1 = rp
	goto T
f1:
	km = eU ^ -2147483648
	goto f2
fe:
	kC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if kD == 0 {
		goto gb
	}
	kE = kD
	eX = kC
gc:
	Fn1061(m, eX)
	a = m.M
	kF = kE + -1
	if kF != 0 {
		kE = kF
		eX = eX + 16
		goto gc
	}
gb:
	rx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if rx == 0 {
		goto x
	}
	b2 = kC
	goto N
fd:
	kB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn1061(m, kB)
	a = m.M
	b2 = kB
	goto N
fc:
	rv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if rv == 0 {
		goto x
	}
	rw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b2 = rw
	goto N
fb:
	rt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if rt == 0 {
		goto x
	}
	ru = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	b2 = ru
	goto N
e9:
	kw = eW ^ -2147483648
	goto fa
fo:
	kO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if kP == 0 {
		goto gd
	}
	kQ = kP
	eZ = kO
ge:
	Fn1061(m, eZ)
	a = m.M
	kR = kQ + -1
	if kR != 0 {
		kQ = kR
		eZ = eZ + 16
		goto ge
	}
gd:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if rE == 0 {
		goto y
	}
	b3 = kO
	goto O
fn:
	kN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1061(m, kN)
	a = m.M
	b3 = kN
	goto O
fm:
	rC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if rC == 0 {
		goto y
	}
	rD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = rD
	goto O
fl:
	rA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if rA == 0 {
		goto y
	}
	rB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = rB
	goto O
fj:
	kI = eY ^ -2147483648
	goto fk
fw:
	kY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if kZ == 0 {
		goto gf
	}
	k0 = kZ
	e1 = kY
gg:
	Fn1061(m, e1)
	a = m.M
	k1 = k0 + -1
	if k1 != 0 {
		k0 = k1
		e1 = e1 + 16
		goto gg
	}
gf:
	rJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if rJ == 0 {
		goto j
	}
	b4 = kY
	goto P
fv:
	kX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Fn1061(m, kX)
	a = m.M
	b4 = kX
	goto P
fu:
	rH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if rH == 0 {
		goto j
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b4 = rI
	goto P
ft:
	rF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if rF == 0 {
		goto j
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b4 = rG
	goto P
fr:
	kS = e0 ^ -2147483648
	goto fs
ao:
	rS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b5 = rS + e2<<5
	tT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b5))) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = tU
	*(*int64)(unsafe.Add(a, uint32(b5)+24)) = ml
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = fY
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e2 + 1
	e8 = p
	e9 = q
	bw = b
	lq = du
	fa = z
	lr = a4
	ls = a5
	lt = a6
	fx = y
	mo = ml
	lu = as
	lv = ci
	goto al
bE:
	e4 = k4
	goto bF
bG:
	rR = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(cY))) = e4
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = rR
	m.G0 = aY + 16
	goto ao
gh:
	aj = p
	ak = q
	F = b
	al = bs
	am = z
	an = 1
	ao = y
	goto b
bC:
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = rU
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = rT
	rV = *(*int32)(unsafe.Add(a, uint32(k5)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = rV
	tV = *(*int64)(unsafe.Add(a, uint32(k5)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = tV
	goto gh
bv:
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+13)))
	if r3 != 1 {
		goto gi
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(H)+14)))
	if ll == 125 {
		goto gj
	}
	if ll == 44 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 22
	r4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r5 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	r6 = Fn1544(m, H+20, r4, r5)
	a = m.M
	r = r6
	goto g
gi:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 3
	sd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	se = *(*int32)(unsafe.Add(a, uint32(j)+32))
	sf = Fn1544(m, H+20, sd, se)
	a = m.M
	r = sf
	goto g
gk:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 21
	sa = *(*int32)(unsafe.Add(a, uint32(j)+28))
	sb = *(*int32)(unsafe.Add(a, uint32(j)+32))
	sc = Fn1544(m, H+20, sa, sb)
	a = m.M
	r = sc
	goto g
gj:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+40)) = uint8(c3)
	if r7 != 1 {
		r = c3
		goto g
	}
	lm = j + 12
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	if ln == -1 {
		r = c3
		goto g
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if e7 != ln {
		goto gl
	}
	Fn32(m, lm)
	a = m.M
gl:
	r9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*uint8)(unsafe.Add(a, uint32(r9+e7))) = uint8(r8)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = e7 + 1
	r = c3
	goto g
bx:
	sp = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+152)) = sp
	tW = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+144)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(l)+136)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(l)+88))
	if tY == 2 {
		goto gm
	}
	Fn1074(m, b6)
	a = m.M
gm:
	tZ = *(*int64)(unsafe.Add(a, uint32(l)+136))
	*(*int64)(unsafe.Add(a, uint32(bt))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(l)+144))
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = t0
	sq = *(*int32)(unsafe.Add(a, uint32(l)+152))
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = sq
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = a0
	*(*int64)(unsafe.Add(a, uint32(l)+88)) = a1
	e8 = cZ
	e9 = c0
	bw = l
	lq = a0
	fa = b6
	lr = bt
	ls = c1
	lt = bu
	fx = a1
	mo = di
	lu = c2
	lv = e6
	goto al
bw:
	if r == 0 {
		bv = a0
		goto am
	}
	sg = *(*int32)(unsafe.Add(a, uint32(r)))
	switch sg {
	case 0:
		goto gn
	case 1:
		goto gp
	default:
	}
U:
	Fn1868(m, r)
	a = m.M
	bv = a0
	goto am
gp:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if sj != 3 {
		goto U
	}
	lo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(lo)+12))
	m.T0[sk].(func(*base.Module, int32))(m, lo)
	a = m.M
	goto U
gn:
	sh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sh == 0 {
		goto U
	}
	si = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn1868(m, si)
	a = m.M
	goto U
by:
	so = Fn1544(m, bv, sl, sm)
	a = m.M
	Fn1867(m, bv)
	a = m.M
	lp = so
	goto bz
bi:
	lG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if lH == 0 {
		goto gq
	}
	lI = lH
	fg = lG
gr:
	Fn1061(m, fg)
	a = m.M
	lJ = lI + -1
	if lJ != 0 {
		lI = lJ
		fg = fg + 16
		goto gr
	}
gq:
	sy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if sy == 0 {
		goto l
	}
	b7 = lG
	goto B
bh:
	lF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn1061(m, lF)
	a = m.M
	b7 = lF
	goto B
bg:
	sw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if sw == 0 {
		goto l
	}
	sx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b7 = sx
	goto B
bf:
	su = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if su == 0 {
		goto l
	}
	sv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b7 = sv
	goto B
bd:
	lA = ff ^ -2147483648
	goto be
bq:
	lQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if lR == 0 {
		goto gs
	}
	lS = lR
	fi = lQ
gt:
	Fn1061(m, fi)
	a = m.M
	lT = lS + -1
	if lT != 0 {
		lS = lT
		fi = fi + 16
		goto gt
	}
gs:
	sD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if sD == 0 {
		goto f
	}
	b8 = lQ
	goto C
bp:
	lP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn1061(m, lP)
	a = m.M
	b8 = lP
	goto C
bo:
	sB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if sB == 0 {
		goto f
	}
	sC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b8 = sC
	goto C
bn:
	sz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if sz == 0 {
		goto f
	}
	sA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b8 = sA
	goto C
bl:
	lK = fh ^ -2147483648
	goto bm
a6:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(I)+13)))
	if sK != 1 {
		goto gu
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+14)))
	if lW == 125 {
		goto gv
	}
	if lW == 44 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 22
	sL = *(*int32)(unsafe.Add(a, uint32(k)+28))
	sM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	sN = Fn1544(m, I+20, sL, sM)
	a = m.M
	s = sN
	goto e
gu:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 3
	sU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	sV = *(*int32)(unsafe.Add(a, uint32(k)+32))
	sW = Fn1544(m, I+20, sU, sV)
	a = m.M
	s = sW
	goto e
gw:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 21
	sR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	sS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	sT = Fn1544(m, I+20, sR, sS)
	a = m.M
	s = sT
	goto e
gv:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+40)) = uint8(c6)
	if sO != 1 {
		s = c6
		goto e
	}
	lX = k + 12
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	if lY == -1 {
		s = c6
		goto e
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	fm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if fm != lY {
		goto gx
	}
	Fn32(m, lX)
	a = m.M
gx:
	sQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*uint8)(unsafe.Add(a, uint32(sQ+fm))) = uint8(sP)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = fm + 1
	s = c6
	goto e
a8:
	b9 = n + 36
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+32))
	*(*int32)(unsafe.Add(a, uint32(ag)+44)) = s7
	t4 = *(*int64)(unsafe.Add(a, uint32(b9)+24))
	*(*int64)(unsafe.Add(a, uint32(ag)+36)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+28)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+20)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(ag)+12)) = t7
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(ag))) = cf
	ca = n
	goto A
a7:
	if s == 0 {
		by = bx
		goto ak
	}
	sY = *(*int32)(unsafe.Add(a, uint32(s)))
	switch sY {
	case 0:
		goto gy
	case 1:
		goto gz
	default:
	}
V:
	Fn1868(m, s)
	a = m.M
	by = bx
	goto ak
gz:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if s1 != 3 {
		goto V
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	m.T0[s2].(func(*base.Module, int32))(m, lZ)
	a = m.M
	goto V
gy:
	sZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if sZ == 0 {
		goto V
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn1868(m, s0)
	a = m.M
	goto V
a9:
	s6 = Fn1544(m, by, s3, s4)
	a = m.M
	Fn1867(m, by)
	a = m.M
	l2 = s6
	goto ba
}
func Fn1548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f2, b, f3, f4, db, u, bW, f5, f6, f7, f8, f9, am, bX, an, B int32
	var dc, ga, gb, gc, gd, ge, gf, bY, gg, gh, gi, C, bZ, dd, ba, gj int32
	var c, b0, de, bb, gk, gl, gm, gn, gp, ao, b1, ap, D, df, gq, gr int32
	var gs, gt, gu, gv, b2, gw, gx, gy, aq, ab, b3, gz, j, gA, gB, gC int32
	var gD, dg, bc, gE, gF, gG, gH, gI, ar, b4, as, E, dh, gJ, gK, gL int32
	var gM, gN, gO, b5, gP, gQ, gR, at, ac, b6, gS, k, gT, gU, gV, gW int32
	var di, bd, b7, dj, gX, au, dk, dl, b8, F, be, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, b9, dw, dx, gY, gZ, g0, g1, g2, g3, g4, dy int32
	var dz, ca, cb, bf, cc, g5, cd, dA, bg, dB, dC, g6, av, aw, ad, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, g7 int32
	var g8, g9, ha, hb, hc, hd, dT, dU, ce, cf, dV, he, hf, hg, bh, hh int32
	var hi, hj, hk, hl, ax, cg, ay, G, dW, hm, hn, ho, hp, hq, hr, ch int32
	var hs, ht, hu, az, ae, ci, hv, l, hw, hx, hy, hz, dX, hA, dY, hB int32
	var bi, hC, hD, hE, hF, hG, aA, cj, aB, H, dZ, hH, hI, hJ, hK, hL int32
	var hM, ck, hN, hO, hP, aC, af, cl, hQ, n, hR, hS, hT, hU, d0, d1 int32
	var d2, d3, bj, aD, hV, bk, hW, hX, hY, hZ, h0, aE, cm, aF, I, d4 int32
	var h1, h2, h3, h4, h5, h6, cn, h7, h8, h9, aG, ag, co, ia, o, ib int32
	var ic, id, ie, d5, d6, d7, d8, bl, ig, ih, ii, ij, ik, aH, cp, aI int32
	var J, d9, il, im, in, io, ip, iq, cq, ir, is, it, aJ, ah, cr, iu int32
	var p, iv, iw, ix, iy, ea, eb, cs, iz, bm, iA, iB, iC, iD, iE, aK int32
	var ct, aL, K, ec, iF, iG, iH, iI, iJ, iK, cu, iL, iM, iN, aM, ai int32
	var cv, iO, q, iP, iQ, iR, iS, ed, ee, ef, iT, bn, iU, iV, iW, iX int32
	var iY, aN, cw, aO, L, eg, iZ, i0, i1, i2, i3, i4, cx, i5, i6, i7 int32
	var aP, aj, cy, i8, r, i9, ja, jb, jc, eh, bo, jd, je, jf, jg, jh int32
	var aQ, cz, aR, N, ei, ji, jj, jk, jl, jm, jn, cA, jo, jp, jq, aS int32
	var ak, cB, jr, s, js, jt, ju, jv, ej, jw, jx, jy, jz, bp, jA, cC int32
	var ek, el, em, en, eo, ep, eq, jB, jC, er, cD, es, et, eu, ev, ew int32
	var jD, cE, ex, jE, ey, jF, bq, ez, v, cF, jG, jH, jI, jJ, jK, aT int32
	var cG, aU, O, eA, jL, jM, jN, jO, jP, jQ, cH, jR, jS, P, cI, eB int32
	var br, jT, d, jU, cJ, eC, eD, eE, eF, eG, eH, eI, jV, jW, eJ, cK int32
	var eK, eL, eM, eN, eO, jX, cL, eP, jY, eQ, jZ, cM, eR, j0, bs, eS int32
	var w, cN, j1, j2, j3, j4, j5, aV, cO, aW, Q, eT, j6, j7, j8, j9 int32
	var ka, kb, cP, kc, kd, R, cQ, eU, bt, ke, e, kf, eV, t, S, kg int32
	var kh, ki, kj, kk, aX, cR, aY, T, eW, kl, km, kn, ko, kp, kq, cS int32
	var kr, ks, kt, U, cT, bu, ku, f, al, aZ, eX, eY, x, cU, kv, kw int32
	var kx, ky, kz, a0, cV, a1, V, eZ, kA, kB, kC, kD, kE, kF, cW, kG int32
	var kH, W, cX, e0, bv, kI, g, kJ, a2, e1, a3, a4, kK, bw, kL, y int32
	var cY, kM, kN, kO, kP, kQ, a5, cZ, a6, X, e2, kR, kS, kT, kU, kV int32
	var kW, c0, kX, kY, kZ, Y, c1, e3, bx, k0, h, z, c2, k1, k2, k3 int32
	var k4, k5, a7, c3, a8, Z, e4, k6, k7, k8, k9, la, lb, c4, lc, ld int32
	var le, aa, c5, e5, by, lf, i, e6, e7, a9, A int32
	var bz, e8, e9, bA, fa, fb, fc, bB, fd, fe, ff, bC, fg, fh, fi, bD int64
	var fj, fk, fl, bE, fm, fn, fo, bF, fp, fq, fr, bG, fs, ft, fu, bH int64
	var fv, fw, fx, bI, fy, fz, fA, c6, bJ, fB, c7, bK, bL, bM, fC, fD int64
	var c8, fE, c9, bN, fF, da, bO, bP, bQ, fG, fH, bR, fI, fJ, bS, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, bT, fU, fV, lg, bU, fW, fX int64
	var lh, li, bV, fY, fZ, f0, lj int64
	var f1 float64
	f2 = m.G0
	b = f2 - 48
	m.G0 = b
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch f3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(f4)))
	u = 4
	bW = 1120283
Q:
	f5 = *(*int32)(unsafe.Add(a, uint32(db)))
	f6 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	f8 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, f5, bW, u)
	a = m.M
	if f8 == 0 {
		bZ = u
		goto R
	}
	f9 = 42
	am = 9
	bX = Fn1864(m, am)
	a = m.M
	if bX == 0 {
		goto al
	}
	base.MemoryCopy(m, bX, int32(1124036), am)
	an = Fn1864(m, 12)
	a = m.M
	if an == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	B = Fn1864(m, 20)
	a = m.M
	if B == 0 {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(B)<<32 | 3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dc == 255 {
		goto ao
	}
	switch dc {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, ga)
	a = m.M
	if gd != 0 {
		goto h
	}
B:
	e7 = b
as:
	fZ = *(*int64)(unsafe.Add(a, uint32(e7)))
	f0 = 255
	if fZ&f0 == f0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fZ
b:
	lj = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = Fn1864(m, 20)
	a = m.M
	if a9 != 0 {
		goto at
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 48
	return A
a:
	A = 0
	goto c
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if kL != 0 {
		goto au
	}
	y = 5
	cY = 1120274
S:
	kM = *(*int32)(unsafe.Add(a, uint32(bw)))
	kN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	kP = m.T0[kO].(func(*base.Module, int32, int32, int32) int32)(m, kM, cY, y)
	a = m.M
	if kP == 0 {
		c1 = y
		goto T
	}
	kQ = 42
	a5 = 9
	cZ = Fn1864(m, a5)
	a = m.M
	if cZ == 0 {
		goto av
	}
	base.MemoryCopy(m, cZ, int32(1124036), a5)
	a6 = Fn1864(m, 12)
	a = m.M
	if a6 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	X = Fn1864(m, 20)
	a = m.M
	if X == 0 {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(X)+16)) = uint8(kQ)
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(X))) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(X)<<32 | 3
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e2 == 255 {
		goto ay
	}
	switch e2 {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kS = *(*int32)(unsafe.Add(a, _consts[33]))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+8))
	kU = m.T0[kT].(func(*base.Module, int32) int32)(m, kR)
	a = m.M
	if kU != 0 {
		goto i
	}
C:
	e6 = b
aC:
	li = *(*int64)(unsafe.Add(a, uint32(e6)))
	bV = li
U:
	fY = 255
	if bV&fY == fY {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	goto b
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch jA {
	default:
	case 1:
		goto aD
	case 2:
		goto aE
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(c6) < 10000 {
		cD = 20
		bK = c6
		goto aF
	}
	cC = 20
	bJ = c6
aG:
	ek = b + cC
	el = -4
	fB = 10000
	c7 = base.I64_div_u_s(bJ, fB)
	em = base.I32_wrap_i64(bJ - c7*fB)
	en = 65535
	eo = 100
	ep = base.I32_div_u_s(em&en, eo)
	eq = 1
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(ep<<(uint(eq)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(ek+el))) = uint16(jB)
	jC = int32(*(*uint16)(unsafe.Add(a, uint32((em-ep*eo)&en<<(uint(eq)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(ek+-2))) = uint16(jC)
	er = cC + el
	if 99999999 < uint64(bJ) {
		cC = er
		bJ = c7
		goto aG
	}
	cD = er
	bK = c7
aF:
	if uint64(bK) <= 99 {
		cE = cD
		bL = bK
		goto aH
	}
	es = cD + -2
	et = base.I32_wrap_i64(bK)
	eu = 65535
	ev = 100
	ew = base.I32_div_u_s(et&eu, ev)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32((et-ew*ev)&eu<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+es))) = uint16(jD)
	cE = es
	bL = base.I64_extend_i32_u(ew)
aH:
	if uint64(bL) < 10 {
		goto aI
	}
	ex = cE + -2
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+ex))) = uint16(jE)
	bq = ex
aJ:
	if bq == 20 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = 20 - bq
	cF = b + bq
V:
	jG = *(*int32)(unsafe.Add(a, uint32(ez)))
	jH = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+12))
	jJ = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, jG, cF, v)
	a = m.M
	if jJ == 0 {
		cI = v
		goto W
	}
	jK = 42
	aT = 9
	cG = Fn1864(m, aT)
	a = m.M
	if cG == 0 {
		goto aK
	}
	base.MemoryCopy(m, cG, int32(1124036), aT)
	aU = Fn1864(m, 12)
	a = m.M
	if aU == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	O = Fn1864(m, 20)
	a = m.M
	if O == 0 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(jK)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(O)<<32 | 3
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if eA == 255 {
		goto aN
	}
	switch eA {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jM = *(*int32)(unsafe.Add(a, _consts[33]))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	jO = m.T0[jN].(func(*base.Module, int32) int32)(m, jL)
	a = m.M
	if jO != 0 {
		goto j
	}
	a4 = b + 40
k:
	fS = *(*int64)(unsafe.Add(a, uint32(a4)))
	fT = 255
	if fS&fT == fT {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fS
	goto b
ai:
	jw = *(*int32)(unsafe.Add(a, uint32(l1)))
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jz = Fn1549(m, jw, jx, jy)
	a = m.M
	A = jz
	goto c
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(d8)))
	ig = *(*int32)(unsafe.Add(a, uint32(bl)))
	ih = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	ij = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, ig, 1120266, 1)
	a = m.M
	if ij == 0 {
		goto l
	}
aR:
	ik = 42
	aH = 9
	cp = Fn1864(m, aH)
	a = m.M
	if cp == 0 {
		goto aS
	}
	base.MemoryCopy(m, cp, int32(1124036), aH)
	aI = Fn1864(m, 12)
	a = m.M
	if aI == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	J = Fn1864(m, 20)
	a = m.M
	if J == 0 {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(ik)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(J)<<32 | 3
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d9 == 255 {
		goto aV
	}
	switch d9 {
	default:
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = *(*int32)(unsafe.Add(a, _consts[33]))
	in = *(*int32)(unsafe.Add(a, uint32(im)+8))
	io = m.T0[in].(func(*base.Module, int32) int32)(m, il)
	a = m.M
	if io != 0 {
		goto m
	}
D:
	ea = b
aZ:
	fq = *(*int64)(unsafe.Add(a, uint32(ea)))
	fr = 255
	if fq&fr == fr {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	goto b
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(de)))
	gk = *(*int32)(unsafe.Add(a, uint32(bb)))
	gl = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, gk, 1120267, 1)
	a = m.M
	if gn == 0 {
		goto n
	}
a0:
	gp = 42
	ao = 9
	b1 = Fn1864(m, ao)
	a = m.M
	if b1 == 0 {
		goto a1
	}
	base.MemoryCopy(m, b1, int32(1124036), ao)
	ap = Fn1864(m, 12)
	a = m.M
	if ap == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	D = Fn1864(m, 20)
	a = m.M
	if D == 0 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(D)<<32 | 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if df == 255 {
		goto a4
	}
	switch df {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gr = *(*int32)(unsafe.Add(a, _consts[33]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, gq)
	a = m.M
	if gt != 0 {
		goto o
	}
E:
	dg = b
a8:
	fb = *(*int64)(unsafe.Add(a, uint32(dg)))
	fc = 255
	if fb&fc == fc {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fb
	goto b
h:
	if u != 0 {
		goto Q
	}
	goto a
a9:
	ba = 1125172
	gj = m.G0
	c = gj - 32
	m.G0 = c
	if uint32(u) < uint32(C) {
		goto ba
	}
	if uint32(u) < uint32(u) {
		goto bb
	}
	bz = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(C) <= uint32(u) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dd = u - bZ
	if dd != 0 {
		u = dd
		bW = bW + bZ
		goto Q
	}
	goto a
an:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn27(m, 1, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C != 0 {
		goto bd
	}
	e7 = 1125164
	goto as
ap:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gi != 35 {
		goto B
	}
	goto h
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+16)))
	if gg != 35 {
		goto B
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.T0[gh].(func(*base.Module, int32))(m, bY)
	a = m.M
	goto h
aq:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+8)))
	if gf != 35 {
		goto B
	}
	goto h
bd:
	if uint32(u) < uint32(C) {
		goto a9
	}
	bZ = C
	goto R
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bz | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	e9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e9 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	e8 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e8 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if b0 == 0 {
		goto be
	}
	bd = 256
bf:
	if b0 == 0 {
		bj = bd
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b7 == 0 {
		bj = bd
		goto F
	}
	dj = 0
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = b7
	dk = base.B2i32(b7 != dj)
	dl = b0
	b8 = bd
	F = gX
	be = dj
bg:
	if dk&1 == 0 {
		goto bh
	}
	if be == 0 {
		goto bi
	}
	cb = F
	bf = be
	cc = au
bj:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+402)))
	if uint32(g5) <= uint32(cb) {
		goto bk
	}
	av = bf
	aw = cb
	ad = cc
bl:
	if ad != 0 {
		goto bm
	}
	ce = aw + 1
	cf = av
X:
	if b8&1 != 0 {
		goto bn
	}
	dV = av + aw*12
	he = *(*int32)(unsafe.Add(a, uint32(dV+276)))
	hf = *(*int32)(unsafe.Add(a, uint32(dV+272)))
	if b8&65280 == 256 {
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bh)))
	hi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	hk = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, hh, 1120301, 1)
	a = m.M
	if hk == 0 {
		goto d
	}
bo:
	hl = 42
	ax = 9
	cg = Fn1864(m, ax)
	a = m.M
	if cg == 0 {
		goto bp
	}
	base.MemoryCopy(m, cg, int32(1124036), ax)
	ay = Fn1864(m, 12)
	a = m.M
	if ay == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	G = Fn1864(m, 20)
	a = m.M
	if G == 0 {
		goto br
	}
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(hl)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(G))) = ay
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(G)<<32 | 3
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dW == 255 {
		goto bs
	}
	switch dW {
	default:
	case 1:
		goto bt
	case 2:
		goto bu
	case 3:
		goto bv
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hn = *(*int32)(unsafe.Add(a, _consts[33]))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	hp = m.T0[ho].(func(*base.Module, int32) int32)(m, hm)
	a = m.M
	if hp != 0 {
		goto p
	}
G:
	dX = b
bw:
	fh = *(*int64)(unsafe.Add(a, uint32(dX)))
	fi = 255
	if fh&fi == fi {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	goto b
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
	Fn27(m, 1, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gA = *(*int32)(unsafe.Add(a, uint32(bb)))
	gB = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, gA, 1120267, 1)
	a = m.M
	if gD != 0 {
		goto a0
	}
	goto n
a4:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aq {
	case 0:
		dg = 1125164
		goto a8
	case 1:
		goto n
	default:
	}
	ab = 1
	b3 = 1125172
	gz = m.G0
	j = gz - 32
	m.G0 = j
	if uint32(ab) < uint32(aq) {
		goto bx
	}
	bA = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aq) <= uint32(ab) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bA | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bA | base.I64_extend_i32_u(j+8)
	Fn92(m, 1048753, j+16, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gy != 35 {
		goto E
	}
	goto o
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+16)))
	if gw != 35 {
		goto E
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	m.T0[gx].(func(*base.Module, int32))(m, b2)
	a = m.M
	goto o
a6:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+8)))
	if gv != 35 {
		goto E
	}
	goto o
by:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ab
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bA | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bA | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ab
	fa = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fa | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fa | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049171, j+16, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	bc = *(*int32)(unsafe.Add(a, uint32(de)))
	gE = *(*int32)(unsafe.Add(a, uint32(bc)))
	gF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	gH = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, gE, 1120265, 1)
	a = m.M
	if gH == 0 {
		goto H
	}
bz:
	gI = 42
	ar = 9
	b4 = Fn1864(m, ar)
	a = m.M
	if b4 == 0 {
		goto bA
	}
	base.MemoryCopy(m, b4, int32(1124036), ar)
	as = Fn1864(m, 12)
	a = m.M
	if as == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	E = Fn1864(m, 20)
	a = m.M
	if E == 0 {
		goto bC
	}
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(E))) = as
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(E)<<32 | 3
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dh == 255 {
		goto bD
	}
	switch dh {
	default:
	case 1:
		goto bE
	case 2:
		goto bF
	case 3:
		goto bG
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gK = *(*int32)(unsafe.Add(a, _consts[33]))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	gM = m.T0[gL].(func(*base.Module, int32) int32)(m, gJ)
	a = m.M
	if gM != 0 {
		goto q
	}
I:
	di = b
bH:
	fe = *(*int64)(unsafe.Add(a, uint32(di)))
	ff = 255
	if fe&ff != ff {
		*(*int64)(unsafe.Add(a, uint32(b))) = fe
		goto b
	}
H:
	bd = 0
	goto bf
bC:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn27(m, 1, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, gT, 1120265, 1)
	a = m.M
	if gW != 0 {
		goto bz
	}
	goto H
bD:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch at {
	case 0:
		di = 1125164
		goto bH
	case 1:
		goto H
	default:
	}
	ac = 1
	b6 = 1125172
	gS = m.G0
	k = gS - 32
	m.G0 = k
	if uint32(ac) < uint32(at) {
		goto bI
	}
	bB = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(at) <= uint32(ac) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bB | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bB | base.I64_extend_i32_u(k+8)
	Fn92(m, 1048753, k+16, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if gR != 35 {
		goto I
	}
	goto q
bG:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	if gP != 35 {
		goto I
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	m.T0[gQ].(func(*base.Module, int32))(m, b5)
	a = m.M
	goto q
bF:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+8)))
	if gO != 35 {
		goto I
	}
	goto q
bJ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bB | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bB | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	fd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fd | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fd | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049171, k+16, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if bj&1 != 0 {
		goto bK
	}
	aD = 0
	if bj&768 == aD {
		A = aD
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = *(*int32)(unsafe.Add(a, uint32(bk)))
	hX = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	hZ = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, hW, 1120265, 1)
	a = m.M
	if hZ == 0 {
		A = aD
		goto c
	}
bL:
	h0 = 42
	aE = 9
	cm = Fn1864(m, aE)
	a = m.M
	if cm == 0 {
		goto bM
	}
	base.MemoryCopy(m, cm, int32(1124036), aE)
	aF = Fn1864(m, 12)
	a = m.M
	if aF == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	I = Fn1864(m, 20)
	a = m.M
	if I == 0 {
		goto bO
	}
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(h0)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(I)<<32 | 3
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d4 == 255 {
		goto bP
	}
	switch d4 {
	default:
	case 1:
		goto bQ
	case 2:
		goto bR
	case 3:
		goto bS
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = *(*int32)(unsafe.Add(a, _consts[33]))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, h1)
	a = m.M
	if h4 != 0 {
		goto r
	}
J:
	d5 = b
bT:
	fn = *(*int64)(unsafe.Add(a, uint32(d5)))
	fo = 255
	if fn&fo == fo {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fn
	goto b
bU:
	bj = d2
	goto F
d:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = Fn1549(m, hA, hf, he)
	a = m.M
	if dY != 0 {
		A = dY
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(hB)))
	hC = *(*int32)(unsafe.Add(a, uint32(bi)))
	hD = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, hC, 1120302, 1)
	a = m.M
	if hF == 0 {
		goto s
	}
bV:
	hG = 42
	aA = 9
	cj = Fn1864(m, aA)
	a = m.M
	if cj == 0 {
		goto bW
	}
	base.MemoryCopy(m, cj, int32(1124036), aA)
	aB = Fn1864(m, 12)
	a = m.M
	if aB == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	H = Fn1864(m, 20)
	a = m.M
	if H == 0 {
		goto bY
	}
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(hG)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(H)<<32 | 3
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dZ == 255 {
		goto bZ
	}
	switch dZ {
	default:
	case 1:
		goto b0
	case 2:
		goto b1
	case 3:
		goto b2
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hI = *(*int32)(unsafe.Add(a, _consts[33]))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	hK = m.T0[hJ].(func(*base.Module, int32) int32)(m, hH)
	a = m.M
	if hK != 0 {
		goto t
	}
K:
	d0 = b
b3:
	fk = *(*int64)(unsafe.Add(a, uint32(d0)))
	fl = 255
	if fk&fl == fl {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	goto b
b4:
	Fn80(m, 1070412, 43, 1120304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn80(m, 1070412, 43, 1120416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	dm = 0
	if F == dm {
		ca = au
		goto Y
	}
	dn = F & 7
	if dn == 0 {
		dv = F
		b9 = au
		goto b5
	}
	do = F
	dp = au
	dq = dn
b6:
	dr = -1
	ds = do + dr
	dt = *(*int32)(unsafe.Add(a, uint32(dp)+408))
	du = dq + dr
	if du != 0 {
		do = ds
		dp = dt
		dq = du
		goto b6
	}
	dv = ds
	b9 = dt
b5:
	if uint32(F) < 8 {
		ca = b9
		goto Y
	}
	dw = dv
	dx = b9
b7:
	gY = *(*int32)(unsafe.Add(a, uint32(dx)+408))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+408))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+408))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+408))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+408))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+408))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+408))
	dy = *(*int32)(unsafe.Add(a, uint32(g4)+408))
	dz = dw + -8
	if dz != 0 {
		dw = dz
		dx = dy
		goto b7
	}
	ca = dy
Y:
	cb = dm
	bf = ca
	cc = 0
	goto bj
bk:
	cd = bf
	dA = cc
b8:
	bg = *(*int32)(unsafe.Add(a, uint32(cd)+264))
	if bg == 0 {
		goto b4
	}
	dB = dA + 1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+400)))
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+402)))
	if uint32(g6) <= uint32(dC) {
		cd = bg
		dA = dB
		goto b8
	}
	av = bg
	aw = dC
	ad = dB
	goto bl
bm:
	dD = av + aw<<2 + 412
	dE = ad & 7
	if dE != 0 {
		goto b9
	}
	dN = dD
	dO = ad
	dP = be
ca:
	dQ = 0
	if uint32(ad) < 8 {
		ce = dQ
		cf = dP
		goto X
	}
	dR = dN
	dS = dO
cb:
	g7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+408))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+408))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+408))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+408))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+408))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+408))
	dT = *(*int32)(unsafe.Add(a, uint32(hd)+408))
	dU = dS + -8
	if dU != 0 {
		dR = dT + 408
		dS = dU
		goto cb
	}
	ce = dQ
	cf = dT
	goto X
b9:
	dF = dD
	dG = ad
	dH = dE
cc:
	dI = -1
	dJ = dG + dI
	dK = *(*int32)(unsafe.Add(a, uint32(dF)))
	dL = dK + 408
	dM = dH + dI
	if dM != 0 {
		dF = dL
		dG = dJ
		dH = dM
		goto cc
	}
	dN = dL
	dO = dJ
	dP = dK
	goto ca
bn:
	Fn92(m, 1120176, 81, 1120248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn27(m, 1, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	hx = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	hz = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, hw, 1120301, 1)
	a = m.M
	if hz != 0 {
		goto bo
	}
	goto d
bs:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch az {
	case 0:
		dX = 1125164
		goto bw
	case 1:
		goto d
	default:
	}
	ae = 1
	ci = 1125172
	hv = m.G0
	l = hv - 32
	m.G0 = l
	if uint32(ae) < uint32(az) {
		goto cd
	}
	bC = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(az) <= uint32(ae) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bC | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bC | base.I64_extend_i32_u(l+8)
	Fn92(m, 1048753, l+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hu != 35 {
		goto G
	}
	goto p
bv:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if hs != 35 {
		goto G
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	m.T0[ht].(func(*base.Module, int32))(m, ch)
	a = m.M
	goto p
bu:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+8)))
	if hr != 35 {
		goto G
	}
	goto p
ce:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bC | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bC | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	fg = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fg | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fg | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049171, l+16, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d1 = Fn1548(m, av+aw*24, l1)
	a = m.M
	if d1 != 0 {
		A = d1
		goto c
	}
	d2 = 512
	d3 = dl + -1
	if d3 != 0 {
		au = 0
		dk = 1
		dl = d3
		b8 = d2
		F = ce
		be = cf
		goto bg
	}
	goto bU
bY:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn27(m, 1, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hR = *(*int32)(unsafe.Add(a, uint32(bi)))
	hS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	hU = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, hR, 1120302, 1)
	a = m.M
	if hU != 0 {
		goto bV
	}
	goto s
bZ:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aC {
	case 0:
		d0 = 1125164
		goto b3
	case 1:
		goto s
	default:
	}
	af = 1
	cl = 1125172
	hQ = m.G0
	n = hQ - 32
	m.G0 = n
	if uint32(af) < uint32(aC) {
		goto cf
	}
	bD = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aC) <= uint32(af) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bD | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bD | base.I64_extend_i32_u(n+8)
	Fn92(m, 1048753, n+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if hP != 35 {
		goto K
	}
	goto t
b2:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+16)))
	if hN != 35 {
		goto K
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	m.T0[hO].(func(*base.Module, int32))(m, ck)
	a = m.M
	goto t
b1:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+8)))
	if hM != 35 {
		goto K
	}
	goto t
cg:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = bD | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bD | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	fj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fj | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fj | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049171, n+16, cl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn92(m, 1120176, 81, 1124840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn27(m, 1, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ib = *(*int32)(unsafe.Add(a, uint32(bk)))
	ic = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	ie = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, ib, 1120265, 1)
	a = m.M
	if ie == 0 {
		A = aD
		goto c
	}
	goto bL
bP:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aG {
	case 0:
		d5 = 1125164
		goto bT
	case 1:
		A = aD
		goto c
	default:
	}
	ag = 1
	co = 1125172
	ia = m.G0
	o = ia - 32
	m.G0 = o
	if uint32(ag) < uint32(aG) {
		goto ch
	}
	bE = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aG) <= uint32(ag) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bE | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bE | base.I64_extend_i32_u(o+8)
	Fn92(m, 1048753, o+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h9 != 35 {
		goto J
	}
	goto r
bS:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	if h7 != 35 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	m.T0[h8].(func(*base.Module, int32))(m, cn)
	a = m.M
	goto r
bR:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+8)))
	if h6 != 35 {
		goto J
	}
	goto r
ci:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bE | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bE | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	fm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fm | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = fm | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049171, o+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if d6 == 0 {
		goto cj
	}
	eb = 1
	cs = d7
ck:
	if eb&1 != 0 {
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bm)))
	iB = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	iD = m.T0[iC].(func(*base.Module, int32, int32, int32) int32)(m, iA, 1120301, 1)
	a = m.M
	if iD == 0 {
		goto e
	}
cl:
	iE = 42
	aK = 9
	ct = Fn1864(m, aK)
	a = m.M
	if ct == 0 {
		goto cm
	}
	base.MemoryCopy(m, ct, int32(1124036), aK)
	aL = Fn1864(m, 12)
	a = m.M
	if aL == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	K = Fn1864(m, 20)
	a = m.M
	if K == 0 {
		goto co
	}
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(K))) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(K)<<32 | 3
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ec == 255 {
		goto cp
	}
	switch ec {
	default:
	case 1:
		goto cq
	case 2:
		goto cr
	case 3:
		goto cs
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iG = *(*int32)(unsafe.Add(a, _consts[33]))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	iI = m.T0[iH].(func(*base.Module, int32) int32)(m, iF)
	a = m.M
	if iI != 0 {
		goto u
	}
L:
	ed = b
ct:
	ft = *(*int64)(unsafe.Add(a, uint32(ed)))
	fu = 255
	if ft&fu == fu {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = ft
	goto b
aU:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn27(m, 1, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iv = *(*int32)(unsafe.Add(a, uint32(bl)))
	iw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	iy = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, iv, 1120266, 1)
	a = m.M
	if iy != 0 {
		goto aR
	}
	goto l
aV:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aJ {
	case 0:
		ea = 1125164
		goto aZ
	case 1:
		goto l
	default:
	}
	ah = 1
	cr = 1125172
	iu = m.G0
	p = iu - 32
	m.G0 = p
	if uint32(ah) < uint32(aJ) {
		goto cu
	}
	bF = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aJ) <= uint32(ah) {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bF | base.I64_extend_i32_u(p+8)
	Fn92(m, 1048753, p+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if it != 35 {
		goto D
	}
	goto m
aY:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	if ir != 35 {
		goto D
	}
	is = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	m.T0[is].(func(*base.Module, int32))(m, cq)
	a = m.M
	goto m
aX:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+8)))
	if iq != 35 {
		goto D
	}
	goto m
cv:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bF | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	fp = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fp | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fp | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049171, p+16, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	bo = *(*int32)(unsafe.Add(a, uint32(d8)))
	jd = *(*int32)(unsafe.Add(a, uint32(bo)))
	je = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+12))
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32) int32)(m, jd, 1120272, 1)
	a = m.M
	if jg == 0 {
		goto a
	}
cw:
	jh = 42
	aQ = 9
	cz = Fn1864(m, aQ)
	a = m.M
	if cz == 0 {
		goto cx
	}
	base.MemoryCopy(m, cz, int32(1124036), aQ)
	aR = Fn1864(m, 12)
	a = m.M
	if aR == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	N = Fn1864(m, 20)
	a = m.M
	if N == 0 {
		goto cz
	}
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(N)<<32 | 3
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ei == 255 {
		goto cA
	}
	switch ei {
	default:
	case 1:
		goto cB
	case 2:
		goto cC
	case 3:
		goto cD
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jj = *(*int32)(unsafe.Add(a, _consts[33]))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	jl = m.T0[jk].(func(*base.Module, int32) int32)(m, ji)
	a = m.M
	if jl != 0 {
		goto v
	}
M:
	ej = b
cE:
	fz = *(*int64)(unsafe.Add(a, uint32(ej)))
	fA = 255
	if fz&fA == fA {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fz
	goto b
cF:
	iT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(bn)))
	iV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	iX = m.T0[iW].(func(*base.Module, int32, int32, int32) int32)(m, iU, 1120272, 1)
	a = m.M
	if iX == 0 {
		goto a
	}
cG:
	iY = 42
	aN = 9
	cw = Fn1864(m, aN)
	a = m.M
	if cw == 0 {
		goto cH
	}
	base.MemoryCopy(m, cw, int32(1124036), aN)
	aO = Fn1864(m, 12)
	a = m.M
	if aO == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	L = Fn1864(m, 20)
	a = m.M
	if L == 0 {
		goto cJ
	}
	*(*uint8)(unsafe.Add(a, uint32(L)+16)) = uint8(iY)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(L))) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(L)<<32 | 3
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eg == 255 {
		goto cK
	}
	switch eg {
	default:
	case 1:
		goto cL
	case 2:
		goto cM
	case 3:
		goto cN
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i0 = *(*int32)(unsafe.Add(a, _consts[33]))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, iZ)
	a = m.M
	if i2 != 0 {
		goto w
	}
N:
	eh = b
cO:
	fw = *(*int64)(unsafe.Add(a, uint32(eh)))
	fx = 255
	if fw&fx == fx {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fw
	goto b
e:
	ee = Fn1548(m, cs, l1)
	a = m.M
	if ee != 0 {
		A = ee
		goto c
	}
	ef = cs + 24
	if ef != d7+d6*24 {
		eb = 0
		cs = ef
		goto ck
	}
	goto cF
co:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn27(m, 1, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iP = *(*int32)(unsafe.Add(a, uint32(bm)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	iS = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, iP, 1120301, 1)
	a = m.M
	if iS != 0 {
		goto cl
	}
	goto e
cp:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aM {
	case 0:
		ed = 1125164
		goto ct
	case 1:
		goto e
	default:
	}
	ai = 1
	cv = 1125172
	iO = m.G0
	q = iO - 32
	m.G0 = q
	if uint32(ai) < uint32(aM) {
		goto cP
	}
	bG = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aM) <= uint32(ai) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bG | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bG | base.I64_extend_i32_u(q+8)
	Fn92(m, 1048753, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if iN != 35 {
		goto L
	}
	goto u
cs:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if iL != 35 {
		goto L
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	m.T0[iM].(func(*base.Module, int32))(m, cu)
	a = m.M
	goto u
cr:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+8)))
	if iK != 35 {
		goto L
	}
	goto u
cQ:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bG | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bG | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049228, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ai
	fs = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fs | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fs | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049171, q+16, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn27(m, 1, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ja = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	jc = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, i9, 1120272, 1)
	a = m.M
	if jc != 0 {
		goto cG
	}
	goto a
cK:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aP {
	case 0:
		eh = 1125164
		goto cO
	case 1:
		goto a
	default:
	}
	aj = 1
	cy = 1125172
	i8 = m.G0
	r = i8 - 32
	m.G0 = r
	if uint32(aj) < uint32(aP) {
		goto cR
	}
	bH = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aP) <= uint32(aj) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bH | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bH | base.I64_extend_i32_u(r+8)
	Fn92(m, 1048753, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if i7 != 35 {
		goto N
	}
	goto w
cN:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if i5 != 35 {
		goto N
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.T0[i6].(func(*base.Module, int32))(m, cx)
	a = m.M
	goto w
cM:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+8)))
	if i4 != 35 {
		goto N
	}
	goto w
cS:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bH | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bH | base.I64_extend_i32_u(r+8)
	Fn92(m, 1049228, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	fv = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = fv | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fv | base.I64_extend_i32_u(r+8)
	Fn92(m, 1049171, r+16, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn27(m, 1, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	js = *(*int32)(unsafe.Add(a, uint32(bo)))
	jt = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	jv = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, js, 1120272, 1)
	a = m.M
	if jv != 0 {
		goto cw
	}
	goto a
cA:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aS {
	case 0:
		ej = 1125164
		goto cE
	case 1:
		goto a
	default:
	}
	ak = 1
	cB = 1125172
	jr = m.G0
	s = jr - 32
	m.G0 = s
	if uint32(ak) < uint32(aS) {
		goto cT
	}
	bI = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aS) <= uint32(ak) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bI | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bI | base.I64_extend_i32_u(s+8)
	Fn92(m, 1048753, s+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if jq != 35 {
		goto M
	}
	goto v
cD:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+16)))
	if jo != 35 {
		goto M
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	m.T0[jp].(func(*base.Module, int32))(m, cA)
	a = m.M
	goto v
cC:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+8)))
	if jn != 35 {
		goto M
	}
	goto v
cU:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bI | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bI | base.I64_extend_i32_u(s+8)
	Fn92(m, 1049228, s+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	fy = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = fy | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = fy | base.I64_extend_i32_u(s+8)
	Fn92(m, 1049171, s+16, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fQ = *(*int64)(unsafe.Add(a, uint32(a3)))
	fR = 255
	if fQ&fR == fR {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fQ
	goto b
aE:
	f1 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(base.I64_reinterpret_f64(f1)<<1) < 18437736874454810624 {
		goto cV
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bp)))
	t = 4
	S = 1120283
cW:
	kg = *(*int32)(unsafe.Add(a, uint32(eV)))
	kh = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	kj = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, kg, S, t)
	a = m.M
	if kj == 0 {
		cT = t
		goto Z
	}
	kk = 42
	aX = 9
	cR = Fn1864(m, aX)
	a = m.M
	if cR == 0 {
		goto cX
	}
	base.MemoryCopy(m, cR, int32(1124036), aX)
	aY = Fn1864(m, 12)
	a = m.M
	if aY == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	T = Fn1864(m, 20)
	a = m.M
	if T == 0 {
		goto cZ
	}
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(kk)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(T)<<32 | 3
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if eW == 255 {
		goto c0
	}
	switch eW {
	default:
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	km = *(*int32)(unsafe.Add(a, _consts[33]))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+8))
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, kl)
	a = m.M
	if ko != 0 {
		al = t
		aZ = S
		goto g
	}
O:
	e1 = b
c4:
	fO = *(*int64)(unsafe.Add(a, uint32(e1)))
	fP = 255
	if fO&fP == fP {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fO
	goto b
aD:
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fE = c8 >> 63
	c9 = c8 ^ fE - fE
	if uint64(c9) < 10000 {
		cK = 20
		bO = c9
		goto c5
	}
	cJ = 20
	bN = c9
c6:
	eC = b + cJ
	eD = -4
	fF = 10000
	da = base.I64_div_u_s(bN, fF)
	eE = base.I32_wrap_i64(bN - da*fF)
	eF = 65535
	eG = 100
	eH = base.I32_div_u_s(eE&eF, eG)
	eI = 1
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(eH<<(uint(eI)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(eC+eD))) = uint16(jV)
	jW = int32(*(*uint16)(unsafe.Add(a, uint32((eE-eH*eG)&eF<<(uint(eI)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(eC+-2))) = uint16(jW)
	eJ = cJ + eD
	if 99999999 < uint64(bN) {
		cJ = eJ
		bN = da
		goto c6
	}
	cK = eJ
	bO = da
c5:
	if uint64(bO) <= 99 {
		cL = cK
		bP = bO
		goto c7
	}
	eK = cK + -2
	eL = base.I32_wrap_i64(bO)
	eM = 65535
	eN = 100
	eO = base.I32_div_u_s(eL&eM, eN)
	jX = int32(*(*uint16)(unsafe.Add(a, uint32((eL-eO*eN)&eM<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+eK))) = uint16(jX)
	cL = eK
	bP = base.I64_extend_i32_u(eO)
c7:
	if uint64(bP) < 10 {
		goto c8
	}
	eP = cL + -2
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(bP)<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+eP))) = uint16(jY)
	cM = eP
c9:
	if -1 < c8 {
		bs = cM
		goto da
	}
	eR = cM + -1
	j0 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+eR))) = uint8(j0)
	bs = eR
da:
	if bs == 20 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bp)))
	w = 20 - bs
	cN = b + bs
aa:
	j1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	j2 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+12))
	j4 = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, j1, cN, w)
	a = m.M
	if j4 == 0 {
		cQ = w
		goto ab
	}
	j5 = 42
	aV = 9
	cO = Fn1864(m, aV)
	a = m.M
	if cO == 0 {
		goto db
	}
	base.MemoryCopy(m, cO, int32(1124036), aV)
	aW = Fn1864(m, 12)
	a = m.M
	if aW == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV
	Q = Fn1864(m, 20)
	a = m.M
	if Q == 0 {
		goto dd
	}
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(j5)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(Q)<<32 | 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if eT == 255 {
		goto de
	}
	switch eT {
	default:
	case 1:
		goto df
	case 2:
		goto dg
	case 3:
		goto dh
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j7 = *(*int32)(unsafe.Add(a, _consts[33]))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	j9 = m.T0[j8].(func(*base.Module, int32) int32)(m, j6)
	a = m.M
	if j9 != 0 {
		goto x
	}
	a3 = b + 40
	goto f
aI:
	ey = cE + -1
	jF = base.I32_wrap_i64(bL) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+ey))) = uint8(jF)
	bq = ey
	goto aJ
j:
	if v != 0 {
		goto V
	}
	goto a
di:
	jU = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	m.T0[jU].(func(*base.Module, int32))(m, cH)
	a = m.M
	goto j
dj:
	br = 1125172
	jT = m.G0
	d = jT - 32
	m.G0 = d
	if uint32(v) < uint32(P) {
		goto dk
	}
	if uint32(v) < uint32(v) {
		goto dl
	}
	bM = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(P) <= uint32(v) {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bM | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eB = v - cI
	if eB != 0 {
		v = eB
		cF = cF + cI
		goto V
	}
	goto a
aM:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn27(m, 1, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P != 0 {
		goto dn
	}
	a4 = 1125164
	goto k
aO:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if jS == 35 {
		goto j
	}
	a4 = b + 40
	goto k
aQ:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	if jR == 35 {
		goto di
	}
	a4 = b + 40
	goto k
aP:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+8)))
	if jQ == 35 {
		goto j
	}
	a4 = b + 40
	goto k
dn:
	if uint32(v) < uint32(P) {
		goto dj
	}
	cI = P
	goto W
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bM | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	fD = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fD | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fD | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	fC = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fC | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fC | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	eQ = cL + -1
	jZ = base.I32_wrap_i64(bP) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+eQ))) = uint8(jZ)
	cM = eQ
	goto c9
x:
	if w != 0 {
		goto aa
	}
	goto a
do:
	kf = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	m.T0[kf].(func(*base.Module, int32))(m, cP)
	a = m.M
	goto x
dp:
	bt = 1125172
	ke = m.G0
	e = ke - 32
	m.G0 = e
	if uint32(w) < uint32(R) {
		goto dq
	}
	if uint32(w) < uint32(w) {
		goto dr
	}
	bQ = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(R) <= uint32(w) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eU = w - cQ
	if eU != 0 {
		w = eU
		cN = cN + cQ
		goto aa
	}
	goto a
dd:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn27(m, 1, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		goto dt
	}
	a3 = 1125164
	goto f
df:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if kd == 35 {
		goto x
	}
	a3 = b + 40
	goto f
dh:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+16)))
	if kc == 35 {
		goto do
	}
	a3 = b + 40
	goto f
dg:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+8)))
	if kb == 35 {
		goto x
	}
	a3 = b + 40
	goto f
dt:
	if uint32(w) < uint32(R) {
		goto dp
	}
	cQ = R
	goto ab
ds:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bQ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bQ | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	fH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fH | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fH | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	fG = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fG | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fG | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	eX = Fn1521(m, f1, b)
	a = m.M
	if eX == 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	x = eX
	cU = b
ac:
	kv = *(*int32)(unsafe.Add(a, uint32(eY)))
	kw = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	ky = m.T0[kx].(func(*base.Module, int32, int32, int32) int32)(m, kv, cU, x)
	a = m.M
	if ky == 0 {
		cX = x
		goto ad
	}
	kz = 42
	a0 = 9
	cV = Fn1864(m, a0)
	a = m.M
	if cV == 0 {
		goto du
	}
	base.MemoryCopy(m, cV, int32(1124036), a0)
	a1 = Fn1864(m, 12)
	a = m.M
	if a1 == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0
	V = Fn1864(m, 20)
	a = m.M
	if V == 0 {
		goto dw
	}
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(V))) = a1
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(V)<<32 | 3
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if eZ == 255 {
		goto dx
	}
	switch eZ {
	default:
	case 1:
		goto dy
	case 2:
		goto dz
	case 3:
		goto dA
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kB = *(*int32)(unsafe.Add(a, _consts[33]))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	kD = m.T0[kC].(func(*base.Module, int32) int32)(m, kA)
	a = m.M
	if kD != 0 {
		goto y
	}
	a2 = b + 40
z:
	fM = *(*int64)(unsafe.Add(a, uint32(a2)))
	fN = 255
	if fM&fN == fN {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fM
	goto b
g:
	if al != 0 {
		t = al
		S = aZ
		goto cW
	}
	A = 0
	goto c
dB:
	bu = 1125172
	ku = m.G0
	f = ku - 32
	m.G0 = f
	if uint32(t) < uint32(U) {
		goto dC
	}
	if uint32(t) < uint32(t) {
		goto dD
	}
	bR = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(U) <= uint32(t) {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bR | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bR | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	al = t - cT
	aZ = S + cT
	goto g
cZ:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn27(m, 1, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != 0 {
		goto dF
	}
	e1 = 1125164
	goto c4
c1:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if kt != 35 {
		goto O
	}
	al = t
	aZ = S
	goto g
c3:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	if kr != 35 {
		goto O
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	m.T0[ks].(func(*base.Module, int32))(m, cS)
	a = m.M
	al = t
	aZ = S
	goto g
c2:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(kp)+8)))
	if kq != 35 {
		goto O
	}
	al = t
	aZ = S
	goto g
dF:
	if uint32(t) < uint32(U) {
		goto dB
	}
	cT = U
	goto Z
dE:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bR | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bR | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	fJ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fJ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fJ | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	fI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fI | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fI | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049171, f+16, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if x != 0 {
		goto ac
	}
	goto a
dG:
	kJ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	m.T0[kJ].(func(*base.Module, int32))(m, cW)
	a = m.M
	goto y
dH:
	bv = 1125172
	kI = m.G0
	g = kI - 32
	m.G0 = g
	if uint32(x) < uint32(W) {
		goto dI
	}
	if uint32(x) < uint32(x) {
		goto dJ
	}
	bS = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(W) <= uint32(x) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bS | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bS | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	e0 = x - cX
	if e0 != 0 {
		x = e0
		cU = cU + cX
		goto ac
	}
	goto a
dw:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	Fn27(m, 1, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		goto dL
	}
	a2 = 1125164
	goto z
dy:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if kH == 35 {
		goto y
	}
	a2 = b + 40
	goto z
dA:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+16)))
	if kG == 35 {
		goto dG
	}
	a2 = b + 40
	goto z
dz:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+8)))
	if kF == 35 {
		goto y
	}
	a2 = b + 40
	goto z
dL:
	if uint32(x) < uint32(W) {
		goto dH
	}
	cX = W
	goto ad
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bS | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bS | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	fL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fL | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fL | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	fK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fK | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fK | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049171, g+16, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	z = 4
	c2 = 1120279
ae:
	k1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	k4 = m.T0[k3].(func(*base.Module, int32, int32, int32) int32)(m, k1, c2, z)
	a = m.M
	if k4 == 0 {
		c5 = z
		goto af
	}
	k5 = 42
	a7 = 9
	c3 = Fn1864(m, a7)
	a = m.M
	if c3 == 0 {
		goto dM
	}
	base.MemoryCopy(m, c3, int32(1124036), a7)
	a8 = Fn1864(m, 12)
	a = m.M
	if a8 == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	Z = Fn1864(m, 20)
	a = m.M
	if Z == 0 {
		goto dO
	}
	*(*uint8)(unsafe.Add(a, uint32(Z)+16)) = uint8(k5)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(Z)<<32 | 3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e4 == 255 {
		goto dP
	}
	switch e4 {
	default:
	case 1:
		goto dQ
	case 2:
		goto dR
	case 3:
		goto dS
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = *(*int32)(unsafe.Add(a, _consts[33]))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+8))
	k9 = m.T0[k8].(func(*base.Module, int32) int32)(m, k6)
	a = m.M
	if k9 != 0 {
		goto A
	}
P:
	lh = *(*int64)(unsafe.Add(a, uint32(b)))
	bV = lh
	goto U
i:
	if y != 0 {
		goto S
	}
	goto a
dT:
	bx = 1125172
	k0 = m.G0
	h = k0 - 32
	m.G0 = h
	if uint32(y) < uint32(Y) {
		goto dU
	}
	if uint32(y) < uint32(y) {
		goto dV
	}
	bT = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(Y) <= uint32(y) {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bT | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e3 = y - c1
	if e3 != 0 {
		y = e3
		cY = cY + c1
		goto S
	}
	goto a
ax:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn27(m, 1, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y != 0 {
		goto dX
	}
	e6 = 1125164
	goto aC
az:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if kZ != 35 {
		goto C
	}
	goto i
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+16)))
	if kX != 35 {
		goto C
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	m.T0[kY].(func(*base.Module, int32))(m, c0)
	a = m.M
	goto i
aA:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+8)))
	if kW != 35 {
		goto C
	}
	goto i
dX:
	if uint32(y) < uint32(Y) {
		goto dT
	}
	c1 = Y
	goto T
dW:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bT | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	fV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fV | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fV | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	fU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fU | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fU | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049171, h+16, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if z != 0 {
		goto ae
	}
	goto a
dY:
	by = 1125172
	lf = m.G0
	i = lf - 32
	m.G0 = i
	if uint32(z) < uint32(aa) {
		goto dZ
	}
	if uint32(z) < uint32(z) {
		goto d0
	}
	bU = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aa) <= uint32(z) {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bU | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	e5 = z - c5
	if e5 != 0 {
		z = e5
		c2 = c2 + c5
		goto ae
	}
	goto a
dO:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn27(m, 1, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto d2
	}
	lg = *(*int64)(unsafe.Add(a, _consts[35]))
	bV = lg
	goto U
dQ:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if le != 35 {
		goto P
	}
	goto A
dS:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+16)))
	if lc != 35 {
		goto P
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	m.T0[ld].(func(*base.Module, int32))(m, c4)
	a = m.M
	goto A
dR:
	la = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(la)+8)))
	if lb != 35 {
		goto P
	}
	goto A
d2:
	if uint32(z) < uint32(aa) {
		goto dY
	}
	c5 = aa
	goto af
d1:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bU | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	fX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fX | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fX | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	fW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fW | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fW | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049171, i+16, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	A = a9
	goto c
at:
	*(*int64)(unsafe.Add(a, uint32(a9)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = lj
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	goto d3
}
func Fn1551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c4, b8, eP, eQ, b9, eR, eS, eT, ca, eU, aK, cb, eV, eW, cc, eX int64
	var i1, i2, c5, eY, P, eZ, cd, e0, e1, e2, ce, e3, cf, cg, e4, e5 int64
	var e6, e7, e8, ch, e9, fa, fb, ci, fc, fd, fe, c6, cj, ff, fg, c7 int64
	var fh, fi, ck, fj, fk, fl, cl, fm, aL, cm, fn, fo, cn, fp, i3, i4 int64
	var c8, fq, Q, fr, co, fs, ft, fu, cp, fv, cq, fw, cr, fx, fy, fz int64
	var c9, i5, fA, fB, da, cs, fC, db, ct, cu, cv, fD, fE, dc, fF, dd int64
	var cw, fG, de, cx, cy, cz, fH, fI, cA, fJ, fK, cB, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, cC, fV, fW, i6, cD, fX, fY, i7, i8, cE int64
	var fZ, f0, f1, i9 int64
	var ja, b, jb, jc, f2, F, df, jd, je, jf, jg, jh, a3, dg, a4, T int32
	var f3, ji, jj, jk, jl, jm, jn, dh, jo, jp, jq, U, di, f4, cF, jr int32
	var c, f5, f6, f7, f8, f9, cG, js, jt, ju, jv, jw, a5, dj, a6, V int32
	var ga, jx, jy, jz, jA, jB, jC, dk, jD, jE, jF, a7, aM, dl, jG, r int32
	var jH, jI, jJ, jK, gb, cH, jL, jM, jN, jO, jP, a8, dm, a9, W, gc int32
	var jQ, jR, jS, jT, jU, jV, dn, jW, jX, jY, ba, aN, do, jZ, s, j0 int32
	var j1, j2, j3, gd, j4, bb, ge, X, gf, cI, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, dp, gr, gs, j5, j6, j7, j8, j9, ka, kb, gt, gu int32
	var dq, cJ, dr, ds, kc, dt, gv, cK, gw, gx, kd, aO, bc, bd, gy, gz int32
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, ke, kf int32
	var kg, kh, ki, kj, kk, gO, gP, du, dv, gQ, kl, km, gR, aP, dw, G int32
	var kn, ko, kp, kq, kr, be, dx, bf, Y, gS, ks, kt, ku, kv, kw, kx int32
	var dy, ky, kz, kA, Z, dz, gT, cL, kB, d, kC, kD, kE, kF, kG, bg int32
	var dA, bh, aa, gU, kH, kI, kJ, kK, kL, kM, dB, kN, kO, kP, bi, aQ int32
	var dC, kQ, t, gV, kR, kS, kT, kU, gW, gX, gY, gZ, g0, kV, g1, g2 int32
	var g3, z, ab, kW, kX, kY, kZ, k0, bj, dD, bk, ac, g4, k1, k2, k3 int32
	var k4, k5, k6, dE, k7, k8, k9, ad, dF, cM, la, e, aR, bl, g5, dG int32
	var g6, g7, lb, g8, g9, lc, ha, A, ae, ld, le, lf, lg, lh, bm, dH int32
	var bn, af, hb, li, lj, lk, ll, lm, ln, dI, lo, lp, lq, ag, dJ, cN int32
	var lr, f, aS, bo, hc, hd, ls, he, lt, hf, hg, lu, lv, hh, hi, hj int32
	var lw, bp, dK, dL, lx, ly, lz, lA, lB, bq, dM, br, ah, hk, lC, lD int32
	var lE, lF, lG, lH, dN, lI, lJ, lK, bs, aT, dO, lL, u, lM, lN, lO int32
	var lP, hl, hm, hn, ho, lQ, hp, hq, B, ai, lR, lS, lT, lU, lV, bt int32
	var dP, bu, aj, hr, lW, lX, lY, lZ, l2, l3, dQ, l4, l5, l6, ak, dR int32
	var cO, l7, g, aU, bv, hs, dS, ht, hu, l8, bw, l9, ma, mb, mc, md int32
	var bx, dT, by, al, hv, me, mf, mg, mh, mi, mj, dU, mk, ml, mm, bz int32
	var aV, dV, mn, v, mo, mp, mq, mr, hw, hx, hy, dW, hz, hA, hB, hC int32
	var hD, hE, hF, cP, ms, mt, mu, mv, mw, bA, dX, bB, am, hG, mx, my int32
	var mz, mA, mB, mC, dY, mD, mE, mF, bC, aW, dZ, mG, w, mH, mI, mJ int32
	var mK, hH, cQ, mL, mM, mN, mO, mP, bD, d0, bE, an, hI, mQ, mR, mS int32
	var mT, mU, mV, d1, mW, mX, mY, bF, aX, d2, mZ, x, m0, m1, m2, m3 int32
	var hJ, d3, hK, aY, d4, H, m4, m5, m6, m7, m8, bG, d5, bH, ao, hL int32
	var m9, na, nb, nc, nd, ne, d6, nf, ng, nh, ap, d7, hM, cR, ni, h int32
	var nj, nk, nl, nm, nn, bI, d8, bJ, aq, hN, no, np, nq, nr, ns, nt int32
	var d9, nu, nv, nw, bK, aZ, ea, nx, y, hO, ny, nz, nA, nB, hP, hQ int32
	var hR, hS, hT, nC, hU, hV, hW, C, ar, nD, nE, nF, nG, nH, bL, eb int32
	var bM, as, hX, nI, nJ, nK, nL, nM, nN, ec, nO, nP, nQ, at, ed, cS int32
	var nR, i, a0, bN, hY, ee, hZ, h0, h1, nS, h2, nT, ef, eg, nU, nV int32
	var h3, nW, h4, h5, D, au, nX, nY, nZ, n0, n1, bO, eh, bP, av, h6 int32
	var n2, n3, n4, n5, n6, n7, ei, n8, n9, oa, aw, ej, cT, ob, j, a1 int32
	var bQ, h7, ek, h8, h9, oc, od, ia, oe, of, og, oh, cU, oi, el, ib int32
	var ic, id, ie, ig, ih, ii, oj, ok, ij, em, ik, il, im, in, io, ol int32
	var en, ip, om, iq, on, cV, ir, I, eo, oo, op, oq, or, os, bR, ep int32
	var bS, ax, is, ot, ou, ov, ow, ox, oy, eq, oz, oA, ay, er, it, cW int32
	var oB, k, oC, es, iu, iv, iw, ix, iy, iz, iA, oD, oE, iB, et, iC int32
	var iD, iE, iF, iG, oF, eu, iH, oG, iI, oH, ev, iJ, oI, cX, iK, J int32
	var ew, oJ, oK, oL, oM, oN, bT, ex, bU, az, iL, oO, oP, oQ, oR, oS int32
	var oT, ey, oU, oV, aA, ez, iM, cY, oW, l, oX, iN, E, aB, oY, oZ int32
	var o0, o1, o2, bV, eA, bW, aC, iO, o3, o4, o5, o6, o7, o8, eB, o9 int32
	var pa, pb, aD, eC, cZ, pc, n, a2, bX, iP, iQ, K, eD, pd, pe, pf int32
	var pg, ph, bY, eE, bZ, aE, iR, pi, pj, pk, pl, pm, pn, eF, po, pp int32
	var aF, eG, iS, c0, pq, o, pr, b0, iT, b1, b2, ps, c1, pt, L, eH int32
	var pu, pv, pw, px, py, b3, eI, b4, aG, iU, pz, pA, pB, pC, pD, pE int32
	var eJ, pF, pG, pH, aH, eK, iV, c2, pI, p, N, eL, pJ, pK, pL, pM int32
	var pN, b5, eM, b6, aI, iW, pO, pP, pQ, pR, pS, pT, eN, pU, pV, pW int32
	var aJ, eO, iX, c3, pX, q, iY, iZ, O, b7, R, S int32
	var i0 float64
	c4 = 0
	ja = m.G0
	b = ja - 48
	m.G0 = b
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch jb {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(jc)))
	F = 4
	df = 1120283
ae:
	jd = *(*int32)(unsafe.Add(a, uint32(f2)))
	je = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+12))
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32) int32)(m, jd, df, F)
	a = m.M
	if jg == 0 {
		di = F
		goto af
	}
	jh = 42
	a3 = 9
	dg = Fn1864(m, a3)
	a = m.M
	if dg == 0 {
		goto aR
	}
	base.MemoryCopy(m, dg, int32(1124036), a3)
	a4 = Fn1864(m, 12)
	a = m.M
	if a4 == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
	T = Fn1864(m, 20)
	a = m.M
	if T == 0 {
		goto aT
	}
	*(*uint8)(unsafe.Add(a, uint32(T)+16)) = uint8(jh)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(T))) = a4
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(T)<<32 | 3
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f3 == 255 {
		goto aU
	}
	switch f3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jj = *(*int32)(unsafe.Add(a, _consts[33]))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	jl = m.T0[jk].(func(*base.Module, int32) int32)(m, ji)
	a = m.M
	if jl != 0 {
		goto m
	}
H:
	iZ = b
aY:
	f0 = *(*int64)(unsafe.Add(a, uint32(iZ)))
	f1 = 255
	if f0&f1 == f1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	O = b
b:
	i9 = *(*int64)(unsafe.Add(a, uint32(O)))
	b7 = Fn1864(m, 20)
	a = m.M
	if b7 != 0 {
		goto aZ
	}
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = R + 48
	return S
a:
	R = b
	S = 0
	goto c
aM:
	ps = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ps)))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if pt != 0 {
		goto a0
	}
	L = 5
	eH = 1120274
ag:
	pu = *(*int32)(unsafe.Add(a, uint32(c1)))
	pv = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+12))
	px = m.T0[pw].(func(*base.Module, int32, int32, int32) int32)(m, pu, eH, L)
	a = m.M
	if px == 0 {
		eK = L
		goto ah
	}
	py = 42
	b3 = 9
	eI = Fn1864(m, b3)
	a = m.M
	if eI == 0 {
		goto a1
	}
	base.MemoryCopy(m, eI, int32(1124036), b3)
	b4 = Fn1864(m, 12)
	a = m.M
	if b4 == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3
	aG = Fn1864(m, 20)
	a = m.M
	if aG == 0 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(py)
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aG))) = b4
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aG)<<32 | 3
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if iU == 255 {
		goto a4
	}
	switch iU {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pA = *(*int32)(unsafe.Add(a, _consts[33]))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+8))
	pC = m.T0[pB].(func(*base.Module, int32) int32)(m, pz)
	a = m.M
	if pC != 0 {
		goto n
	}
I:
	iY = b
a8:
	i8 = *(*int64)(unsafe.Add(a, uint32(iY)))
	cE = i8
ai:
	fZ = 255
	if cE&fZ == fZ {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	O = b
	goto b
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch oi {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	}
	da = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(da) < 10000 {
		em = 20
		ct = da
		goto bb
	}
	el = 20
	cs = da
bc:
	ib = b + el
	ic = -4
	fC = 10000
	db = base.I64_div_u_s(cs, fC)
	id = base.I32_wrap_i64(cs - db*fC)
	ie = 65535
	ig = 100
	ih = base.I32_div_u_s(id&ie, ig)
	ii = 1
	oj = int32(*(*uint16)(unsafe.Add(a, uint32(ih<<(uint(ii)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(ib+ic))) = uint16(oj)
	ok = int32(*(*uint16)(unsafe.Add(a, uint32((id-ih*ig)&ie<<(uint(ii)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(ib+-2))) = uint16(ok)
	ij = el + ic
	if 99999999 < uint64(cs) {
		el = ij
		cs = db
		goto bc
	}
	em = ij
	ct = db
bb:
	if uint64(ct) <= 99 {
		en = em
		cu = ct
		goto bd
	}
	ik = em + -2
	il = base.I32_wrap_i64(ct)
	im = 65535
	in = 100
	io = base.I32_div_u_s(il&im, in)
	ol = int32(*(*uint16)(unsafe.Add(a, uint32((il-io*in)&im<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+ik))) = uint16(ol)
	en = ik
	cu = base.I64_extend_i32_u(io)
bd:
	if uint64(cu) < 10 {
		goto be
	}
	ip = en + -2
	om = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cu)<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+ip))) = uint16(om)
	cV = ip
bf:
	if cV == 20 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cU)))
	I = 20 - cV
	eo = b + cV
aj:
	oo = *(*int32)(unsafe.Add(a, uint32(ir)))
	op = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+12))
	or = m.T0[oq].(func(*base.Module, int32, int32, int32) int32)(m, oo, eo, I)
	a = m.M
	if or == 0 {
		er = I
		goto ak
	}
	os = 42
	bR = 9
	ep = Fn1864(m, bR)
	a = m.M
	if ep == 0 {
		goto bg
	}
	base.MemoryCopy(m, ep, int32(1124036), bR)
	bS = Fn1864(m, 12)
	a = m.M
	if bS == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR
	ax = Fn1864(m, 20)
	a = m.M
	if ax == 0 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(os)
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(ax)<<32 | 3
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if is == 255 {
		goto bj
	}
	switch is {
	default:
	case 1:
		goto bk
	case 2:
		goto bl
	case 3:
		goto bm
	}
	ot = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ou = *(*int32)(unsafe.Add(a, _consts[33]))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+8))
	ow = m.T0[ov].(func(*base.Module, int32) int32)(m, ot)
	a = m.M
	if ow != 0 {
		goto o
	}
	b2 = b + 40
p:
	fT = *(*int64)(unsafe.Add(a, uint32(b2)))
	fU = 255
	if fT&fU == fU {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fT
	O = b
	goto b
aO:
	oe = *(*int32)(unsafe.Add(a, uint32(l1)))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	og = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	oh = Fn1549(m, oe, of, og)
	a = m.M
	R = b
	S = oh
	goto c
aP:
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(hA)
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hC = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hB + hC
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(hF)))
	ms = *(*int32)(unsafe.Add(a, uint32(cP)))
	mt = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+12))
	mv = m.T0[mu].(func(*base.Module, int32, int32, int32) int32)(m, ms, 1120266, hC)
	a = m.M
	if mv == hA {
		goto q
	}
bn:
	mw = 42
	bA = 9
	dX = Fn1864(m, bA)
	a = m.M
	if dX == 0 {
		goto bo
	}
	base.MemoryCopy(m, dX, int32(1124036), bA)
	bB = Fn1864(m, 12)
	a = m.M
	if bB == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	am = Fn1864(m, 20)
	a = m.M
	if am == 0 {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(am)+16)) = uint8(mw)
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(am))) = bB
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(am)<<32 | 3
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hG == 255 {
		goto br
	}
	switch hG {
	default:
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	my = *(*int32)(unsafe.Add(a, _consts[33]))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+8))
	mA = m.T0[mz].(func(*base.Module, int32) int32)(m, mx)
	a = m.M
	if mA != 0 {
		goto r
	}
J:
	hH = b
bv:
	fk = *(*int64)(unsafe.Add(a, uint32(hH)))
	fl = 255
	if fk&fl == fl {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	O = b
	goto b
aQ:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(f5)
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f6 + f7
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(f9)))
	js = *(*int32)(unsafe.Add(a, uint32(cG)))
	jt = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+12))
	jv = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, js, 1120267, f7)
	a = m.M
	if jv == f5 {
		goto s
	}
bw:
	jw = 42
	a5 = 9
	dj = Fn1864(m, a5)
	a = m.M
	if dj == 0 {
		goto bx
	}
	base.MemoryCopy(m, dj, int32(1124036), a5)
	a6 = Fn1864(m, 12)
	a = m.M
	if a6 == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	V = Fn1864(m, 20)
	a = m.M
	if V == 0 {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(jw)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(V)<<32 | 3
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ga == 255 {
		goto bA
	}
	switch ga {
	default:
	case 1:
		goto bB
	case 2:
		goto bC
	case 3:
		goto bD
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jy = *(*int32)(unsafe.Add(a, _consts[33]))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, jx)
	a = m.M
	if jA != 0 {
		goto t
	}
K:
	gb = b
bE:
	eS = *(*int64)(unsafe.Add(a, uint32(gb)))
	eT = 255
	if eS&eT == eT {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = eS
	O = b
	goto b
m:
	if F != 0 {
		goto ae
	}
	goto a
bF:
	cF = 1125172
	jr = m.G0
	c = jr - 32
	m.G0 = c
	if uint32(F) < uint32(U) {
		goto bG
	}
	if uint32(F) < uint32(F) {
		goto bH
	}
	b8 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(U) <= uint32(F) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	f4 = F - di
	if f4 != 0 {
		F = f4
		df = df + di
		goto ae
	}
	goto a
aT:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn27(m, 1, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != 0 {
		goto bJ
	}
	iZ = 1125164
	goto aY
aV:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if jq != 35 {
		goto H
	}
	goto m
aX:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+16)))
	if jo != 35 {
		goto H
	}
	jp = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	m.T0[jp].(func(*base.Module, int32))(m, dh)
	a = m.M
	goto m
aW:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+8)))
	if jn != 35 {
		goto H
	}
	goto m
bJ:
	if uint32(F) < uint32(U) {
		goto bF
	}
	di = U
	goto af
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8 | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	eQ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eQ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eQ | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	eP = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eP | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eP | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049171, c+16, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if f8 != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f6
	cH = *(*int32)(unsafe.Add(a, uint32(f9)))
	jL = *(*int32)(unsafe.Add(a, uint32(cH)))
	jM = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jO = m.T0[jN].(func(*base.Module, int32, int32, int32) int32)(m, jL, 1120265, 1)
	a = m.M
	if jO == 0 {
		goto a
	}
bL:
	jP = 42
	a8 = 9
	dm = Fn1864(m, a8)
	a = m.M
	if dm == 0 {
		goto bM
	}
	base.MemoryCopy(m, dm, int32(1124036), a8)
	a9 = Fn1864(m, 12)
	a = m.M
	if a9 == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	W = Fn1864(m, 20)
	a = m.M
	if W == 0 {
		goto bO
	}
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(W))) = a9
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(W)<<32 | 3
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gc == 255 {
		goto bP
	}
	switch gc {
	default:
	case 1:
		goto bQ
	case 2:
		goto bR
	case 3:
		goto bS
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jR = *(*int32)(unsafe.Add(a, _consts[33]))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	jT = m.T0[jS].(func(*base.Module, int32) int32)(m, jQ)
	a = m.M
	if jT != 0 {
		goto u
	}
L:
	hz = b
bT:
	fh = *(*int64)(unsafe.Add(a, uint32(hz)))
	fi = 255
	if fh&fi == fi {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	O = b
	goto b
bz:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn27(m, 1, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jH = *(*int32)(unsafe.Add(a, uint32(cG)))
	jI = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	jK = m.T0[jJ].(func(*base.Module, int32, int32, int32) int32)(m, jH, 1120267, 1)
	a = m.M
	if jK != 0 {
		goto bw
	}
	goto s
bA:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch a7 {
	case 0:
		gb = 1125164
		goto bE
	case 1:
		goto s
	default:
	}
	aM = 1
	dl = 1125172
	jG = m.G0
	r = jG - 32
	m.G0 = r
	if uint32(aM) < uint32(a7) {
		goto bU
	}
	b9 = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(a7) <= uint32(aM) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b9 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b9 | base.I64_extend_i32_u(r+8)
	Fn92(m, 1048753, r+16, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if jF != 35 {
		goto K
	}
	goto t
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+16)))
	if jD != 35 {
		goto K
	}
	jE = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	m.T0[jE].(func(*base.Module, int32))(m, dk)
	a = m.M
	goto t
bC:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+8)))
	if jC != 35 {
		goto K
	}
	goto t
bV:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = b9 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = b9 | base.I64_extend_i32_u(r+8)
	Fn92(m, 1049228, r+16, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	eR = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = eR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eR | base.I64_extend_i32_u(r+8)
	Fn92(m, 1049171, r+16, dl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if gd == 0 {
		goto bW
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = gd
	ge = f8
	X = j4
	gf = 1
	cI = 0
	aK = c4
bX:
	if cI == 0 {
		goto bY
	}
	cJ = cI
	dr = bb
	ds = X
bZ:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(cJ)+402)))
	if uint32(kc) <= uint32(ds) {
		goto b0
	}
	aO = dr
	bc = cJ
	bd = ds
b1:
	if aO != 0 {
		goto b2
	}
	du = bd + 1
	dv = bc
al:
	gQ = bc + bd*12
	kl = *(*int32)(unsafe.Add(a, uint32(gQ+276)))
	km = *(*int32)(unsafe.Add(a, uint32(gQ+272)))
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(gR)))
	if gf&1 != 0 {
		goto b3
	}
	dw = 1120268
	G = 2
am:
	kn = *(*int32)(unsafe.Add(a, uint32(aP)))
	ko = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	kq = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, kn, dw, G)
	a = m.M
	if kq == 0 {
		dz = G
		goto an
	}
	kr = 42
	be = 9
	dx = Fn1864(m, be)
	a = m.M
	if dx == 0 {
		goto b4
	}
	base.MemoryCopy(m, dx, int32(1124036), be)
	bf = Fn1864(m, 12)
	a = m.M
	if bf == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(bf))) = be
	Y = Fn1864(m, 20)
	a = m.M
	if Y == 0 {
		goto b6
	}
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(kr)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(Y)<<32 | 3
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gS == 255 {
		goto b7
	}
	switch gS {
	default:
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
		goto ca
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kt = *(*int32)(unsafe.Add(a, _consts[33]))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+8))
	kv = m.T0[ku].(func(*base.Module, int32) int32)(m, ks)
	a = m.M
	if kv != 0 {
		goto v
	}
M:
	gW = b
cb:
	i2 = *(*int64)(unsafe.Add(a, uint32(gW)))
	c5 = i2
cc:
	eY = int64(uint64(c5) >> 8)
	gX = base.I32_wrap_i64(c5)
	gY = 255
	if gX&gY != gY {
		g7 = gX
		e3 = eY
		goto ao
	}
	P = eY
d:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gZ == 0 {
		cf = P
		goto N
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g0 == 0 {
		cf = P
		goto N
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g1 = 0
	eZ = P
cd:
	g2 = g1 + 1
	g3 = *(*int32)(unsafe.Add(a, uint32(gR)))
	z = gZ
	ab = kV
ce:
	kW = *(*int32)(unsafe.Add(a, uint32(g3)))
	kX = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	kZ = m.T0[kY].(func(*base.Module, int32, int32, int32) int32)(m, kW, ab, z)
	a = m.M
	if kZ == 0 {
		dF = z
		goto ap
	}
	k0 = 42
	bj = 9
	dD = Fn1864(m, bj)
	a = m.M
	if dD == 0 {
		goto cf
	}
	base.MemoryCopy(m, dD, int32(1124036), bj)
	bk = Fn1864(m, 12)
	a = m.M
	if bk == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	ac = Fn1864(m, 20)
	a = m.M
	if ac == 0 {
		goto ch
	}
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(k0)
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ac)<<32 | 3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g4 == 255 {
		goto ci
	}
	switch g4 {
	default:
	case 1:
		goto cj
	case 2:
		goto ck
	case 3:
		goto cl
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k2 = *(*int32)(unsafe.Add(a, _consts[33]))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+8))
	k4 = m.T0[k3].(func(*base.Module, int32) int32)(m, k1)
	a = m.M
	if k4 != 0 {
		aR = z
		bl = ab
		goto e
	}
O:
	g5 = b
cm:
	e2 = *(*int64)(unsafe.Add(a, uint32(g5)))
	dG = base.I32_wrap_i64(e2)
	ce = int64(uint64(e2) >> 8)
cn:
	g6 = 255
	if dG&g6 != g6 {
		goto co
	}
	if g2 == g0 {
		cf = ce
		goto N
	}
	g1 = g2
	eZ = ce
	goto cd
bO:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn27(m, 1, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	j1 = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	j3 = m.T0[j2].(func(*base.Module, int32, int32, int32) int32)(m, j0, 1120265, 1)
	a = m.M
	if j3 != 0 {
		goto bL
	}
	goto a
bP:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch ba {
	case 0:
		hz = 1125164
		goto bT
	case 1:
		goto a
	default:
	}
	aN = 1
	do = 1125172
	jZ = m.G0
	s = jZ - 32
	m.G0 = s
	if uint32(aN) < uint32(ba) {
		goto cp
	}
	ca = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ba) <= uint32(aN) {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ca | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ca | base.I64_extend_i32_u(s+8)
	Fn92(m, 1048753, s+16, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if jY != 35 {
		goto L
	}
	goto u
bS:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	if jW != 35 {
		goto L
	}
	jX = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	m.T0[jX].(func(*base.Module, int32))(m, dn)
	a = m.M
	goto u
bR:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+8)))
	if jV != 35 {
		goto L
	}
	goto u
cq:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ca | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ca | base.I64_extend_i32_u(s+8)
	Fn92(m, 1049228, s+16, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aN
	eU = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eU | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eU | base.I64_extend_i32_u(s+8)
	Fn92(m, 1049171, s+16, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b))) = c7<<8 | base.I64_extend_i32_u(dW)&255
	O = b
	goto b
aq:
	l9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	ma = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+12))
	mc = m.T0[mb].(func(*base.Module, int32, int32, int32) int32)(m, l9, 1120265, 1)
	a = m.M
	if mc == 0 {
		goto a
	}
cr:
	md = 42
	bx = 9
	dT = Fn1864(m, bx)
	a = m.M
	if dT == 0 {
		goto cs
	}
	base.MemoryCopy(m, dT, int32(1124036), bx)
	by = Fn1864(m, 12)
	a = m.M
	if by == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	al = Fn1864(m, 20)
	a = m.M
	if al == 0 {
		goto cu
	}
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(md)
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(al))) = by
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(al)<<32 | 3
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hv == 255 {
		goto cv
	}
	switch hv {
	default:
	case 1:
		goto cw
	case 2:
		goto cx
	case 3:
		goto cy
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mf = *(*int32)(unsafe.Add(a, _consts[33]))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	mh = m.T0[mg].(func(*base.Module, int32) int32)(m, me)
	a = m.M
	if mh != 0 {
		goto w
	}
Q:
	hw = b
cz:
	fg = *(*int64)(unsafe.Add(a, uint32(hw)))
	hx = base.I32_wrap_i64(fg)
	hy = 255
	if hx&hy == hy {
		goto a
	}
	dW = hx
	c7 = int64(uint64(fg) >> 8)
	goto P
ar:
	lx = *(*int32)(unsafe.Add(a, uint32(bp)))
	ly = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+12))
	lA = m.T0[lz].(func(*base.Module, int32, int32, int32) int32)(m, lx, 1120264, 1)
	a = m.M
	if lA == 0 {
		goto x
	}
cA:
	lB = 42
	bq = 9
	dM = Fn1864(m, bq)
	a = m.M
	if dM == 0 {
		goto cB
	}
	base.MemoryCopy(m, dM, int32(1124036), bq)
	br = Fn1864(m, 12)
	a = m.M
	if br == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	ah = Fn1864(m, 20)
	a = m.M
	if ah == 0 {
		goto cD
	}
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(lB)
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ah)<<32 | 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hk == 255 {
		goto cE
	}
	switch hk {
	default:
	case 1:
		goto cF
	case 2:
		goto cG
	case 3:
		goto cH
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lD = *(*int32)(unsafe.Add(a, _consts[33]))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+8))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, lC)
	a = m.M
	if lF != 0 {
		goto y
	}
R:
	hl = b
cI:
	fa = *(*int64)(unsafe.Add(a, uint32(hl)))
	hm = base.I32_wrap_i64(fa)
	hn = 255
	if hm&hn == hn {
		goto x
	}
	dW = hm
	c7 = int64(uint64(fa) >> 8)
	goto P
bW:
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hh = lv + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(l1)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if lw == 0 {
		bw = hj
		goto aq
	}
	bp = hj
	dK = hi
	dL = hh
	e8 = c4
	goto ar
cJ:
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hf = lt + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(l1)))
	lu = *(*int32)(unsafe.Add(a, uint32(hg)))
	bp = lu
	dK = hg
	dL = hf
	e8 = cf
	goto ar
bY:
	gg = 0
	if X == gg {
		dq = bb
		goto as
	}
	gh = X & 7
	if gh == 0 {
		gq = X
		dp = bb
		goto cK
	}
	gi = X
	gj = bb
	gk = gh
cL:
	gl = -1
	gm = gi + gl
	gn = *(*int32)(unsafe.Add(a, uint32(gj)+408))
	gp = gk + gl
	if gp != 0 {
		gi = gm
		gj = gn
		gk = gp
		goto cL
	}
	gq = gm
	dp = gn
cK:
	if uint32(X) < 8 {
		dq = dp
		goto as
	}
	gr = gq
	gs = dp
cM:
	j5 = *(*int32)(unsafe.Add(a, uint32(gs)+408))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+408))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+408))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+408))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+408))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+408))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+408))
	gt = *(*int32)(unsafe.Add(a, uint32(kb)+408))
	gu = gr + -8
	if gu != 0 {
		gr = gu
		gs = gt
		goto cM
	}
	dq = gt
as:
	cJ = dq
	dr = 0
	ds = gg
	goto bZ
N:
	lb = *(*int32)(unsafe.Add(a, uint32(l1)))
	g8 = Fn1549(m, lb, km, kl)
	a = m.M
	if g8 != 0 {
		R = b
		S = g8
		goto c
	}
	g9 = ge + -1
	lc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ha = *(*int32)(unsafe.Add(a, uint32(lc)))
	A = 2
	ae = 1120270
cN:
	ld = *(*int32)(unsafe.Add(a, uint32(ha)))
	le = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+12))
	lg = m.T0[lf].(func(*base.Module, int32, int32, int32) int32)(m, ld, ae, A)
	a = m.M
	if lg == 0 {
		dJ = A
		goto at
	}
	lh = 42
	bm = 9
	dH = Fn1864(m, bm)
	a = m.M
	if dH == 0 {
		goto cO
	}
	base.MemoryCopy(m, dH, int32(1124036), bm)
	bn = Fn1864(m, 12)
	a = m.M
	if bn == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	af = Fn1864(m, 20)
	a = m.M
	if af == 0 {
		goto cQ
	}
	*(*uint8)(unsafe.Add(a, uint32(af)+16)) = uint8(lh)
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(af))) = bn
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(af)<<32 | 3
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hb == 255 {
		goto cR
	}
	switch hb {
	default:
	case 1:
		goto cS
	case 2:
		goto cT
	case 3:
		goto cU
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lj = *(*int32)(unsafe.Add(a, _consts[33]))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	ll = m.T0[lk].(func(*base.Module, int32) int32)(m, li)
	a = m.M
	if ll != 0 {
		aS = A
		bo = ae
		goto f
	}
S:
	hc = b
cV:
	e6 = *(*int64)(unsafe.Add(a, uint32(hc)))
	e7 = 255
	if e6&e7 == e7 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = e6
	O = b
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(b))) = e3<<8 | base.I64_extend_i32_u(g7)&255
	O = b
	goto b
b3:
	kC = *(*int32)(unsafe.Add(a, uint32(aP)))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+12))
	kF = m.T0[kE].(func(*base.Module, int32, int32, int32) int32)(m, kC, 1120264, 1)
	a = m.M
	if kF == 0 {
		P = aK
		goto d
	}
cW:
	kG = 42
	bg = 9
	dA = Fn1864(m, bg)
	a = m.M
	if dA == 0 {
		goto cX
	}
	base.MemoryCopy(m, dA, int32(1124036), bg)
	bh = Fn1864(m, 12)
	a = m.M
	if bh == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	aa = Fn1864(m, 20)
	a = m.M
	if aa == 0 {
		goto cZ
	}
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(kG)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aa)<<32 | 3
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gU == 255 {
		goto c0
	}
	switch gU {
	default:
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kI = *(*int32)(unsafe.Add(a, _consts[33]))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+8))
	kK = m.T0[kJ].(func(*base.Module, int32) int32)(m, kH)
	a = m.M
	if kK != 0 {
		goto z
	}
T:
	gV = b
c4:
	i1 = *(*int64)(unsafe.Add(a, uint32(gV)))
	c5 = i1
	goto cc
c5:
	Fn80(m, 1070412, 43, 1120304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	dt = cJ
	gv = dr
c6:
	cK = *(*int32)(unsafe.Add(a, uint32(dt)+264))
	if cK == 0 {
		goto c5
	}
	gw = gv + 1
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(dt)+400)))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(cK)+402)))
	if uint32(kd) <= uint32(gx) {
		dt = cK
		gv = gw
		goto c6
	}
	aO = gw
	bc = cK
	bd = gx
	goto b1
b2:
	gy = bc + bd<<2 + 412
	gz = aO & 7
	if gz != 0 {
		goto c7
	}
	gI = aO
	gJ = gy
	gK = cI
c8:
	gL = 0
	if uint32(aO) < 8 {
		du = gL
		dv = gK
		goto al
	}
	gM = gI
	gN = gJ
c9:
	ke = *(*int32)(unsafe.Add(a, uint32(gN)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+408))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+408))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+408))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+408))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+408))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+408))
	gO = *(*int32)(unsafe.Add(a, uint32(kk)+408))
	gP = gM + -8
	if gP != 0 {
		gM = gP
		gN = gO + 408
		goto c9
	}
	du = gL
	dv = gO
	goto al
c7:
	gA = aO
	gB = gz
	gC = gy
da:
	gD = -1
	gE = gA + gD
	gF = *(*int32)(unsafe.Add(a, uint32(gC)))
	gG = gF + 408
	gH = gB + gD
	if gH != 0 {
		gA = gE
		gB = gH
		gC = gG
		goto da
	}
	gI = gE
	gJ = gG
	gK = gF
	goto c8
v:
	if G != 0 {
		goto am
	}
	P = aK
	goto d
db:
	cL = 1125172
	kB = m.G0
	d = kB - 32
	m.G0 = d
	if uint32(G) < uint32(Z) {
		goto dc
	}
	if uint32(G) < uint32(G) {
		goto dd
	}
	cb = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(Z) <= uint32(G) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cb | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cb | base.I64_extend_i32_u(d+8)
	Fn92(m, 1048753, d+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gT = G - dz
	if gT != 0 {
		dw = dw + dz
		G = gT
		goto am
	}
	P = aK
	goto d
b6:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn27(m, 1, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z != 0 {
		goto df
	}
	gW = 1125164
	goto cb
b8:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if kA != 35 {
		goto M
	}
	goto v
ca:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+16)))
	if ky != 35 {
		goto M
	}
	kz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	m.T0[kz].(func(*base.Module, int32))(m, dy)
	a = m.M
	goto v
b9:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw)+8)))
	if kx != 35 {
		goto M
	}
	goto v
df:
	if uint32(G) < uint32(Z) {
		goto db
	}
	dz = Z
	goto an
de:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cb | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cb | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	eW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eW | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eW | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049228, d+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	eV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eV | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eV | base.I64_extend_i32_u(d+8)
	Fn92(m, 1049171, d+16, cL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn27(m, 1, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	kR = *(*int32)(unsafe.Add(a, uint32(aP)))
	kS = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+12))
	kU = m.T0[kT].(func(*base.Module, int32, int32, int32) int32)(m, kR, 1120264, 1)
	a = m.M
	if kU != 0 {
		goto cW
	}
	P = aK
	goto d
c0:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bi {
	case 0:
		gV = 1125164
		goto c4
	case 1:
		P = aK
		goto d
	default:
	}
	aQ = 1
	dC = 1125172
	kQ = m.G0
	t = kQ - 32
	m.G0 = t
	if uint32(aQ) < uint32(bi) {
		goto dg
	}
	cc = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bi) <= uint32(aQ) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cc | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cc | base.I64_extend_i32_u(t+8)
	Fn92(m, 1048753, t+16, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if kP == 35 {
		goto z
	}
	goto T
c3:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+16)))
	if kN != 35 {
		goto T
	}
	kO = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	m.T0[kO].(func(*base.Module, int32))(m, dB)
	a = m.M
	goto z
c2:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+8)))
	if kM == 35 {
		goto z
	}
	goto T
dh:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aQ
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cc | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cc | base.I64_extend_i32_u(t+8)
	Fn92(m, 1049228, t+16, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aQ
	eX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eX | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eX | base.I64_extend_i32_u(t+8)
	Fn92(m, 1049171, t+16, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	g7 = dG
	e3 = ce & 72057594037927935
	goto ao
dj:
	dG = 255
	ce = eZ
	goto cn
e:
	if aR != 0 {
		z = aR
		ab = bl
		goto ce
	}
	goto dj
dk:
	cM = 1125172
	la = m.G0
	e = la - 32
	m.G0 = e
	if uint32(z) < uint32(ad) {
		goto dl
	}
	if uint32(z) < uint32(z) {
		goto dm
	}
	cd = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ad) <= uint32(z) {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cd | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cd | base.I64_extend_i32_u(e+8)
	Fn92(m, 1048753, e+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aR = z - dF
	bl = ab + dF
	goto e
ch:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn27(m, 1, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad != 0 {
		goto do
	}
	g5 = 1125164
	goto cm
cj:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k9 != 35 {
		goto O
	}
	aR = z
	bl = ab
	goto e
cl:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+16)))
	if k7 != 35 {
		goto O
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	m.T0[k8].(func(*base.Module, int32))(m, dE)
	a = m.M
	aR = z
	bl = ab
	goto e
ck:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(k5)+8)))
	if k6 != 35 {
		goto O
	}
	aR = z
	bl = ab
	goto e
do:
	if uint32(z) < uint32(ad) {
		goto dk
	}
	dF = ad
	goto ap
dn:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cd | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cd | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	e1 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = e1 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e1 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049228, e+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	e0 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = e0 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e0 | base.I64_extend_i32_u(e+8)
	Fn92(m, 1049171, e+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	goto di
au:
	hd = Fn1551(m, bc+bd*24, l1)
	a = m.M
	if hd != 0 {
		R = b
		S = hd
		goto c
	}
	ls = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(ls)
	he = 0
	if g9 != 0 {
		bb = he
		ge = g9
		X = du
		gf = he
		cI = dv
		aK = cf
		goto bX
	}
	goto cJ
f:
	if aS != 0 {
		A = aS
		ae = bo
		goto cN
	}
	goto au
dp:
	cN = 1125172
	lr = m.G0
	f = lr - 32
	m.G0 = f
	if uint32(A) < uint32(ag) {
		goto dq
	}
	if uint32(A) < uint32(A) {
		goto dr
	}
	cg = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ag) <= uint32(A) {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cg | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cg | base.I64_extend_i32_u(f+8)
	Fn92(m, 1048753, f+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aS = A - dJ
	bo = ae + dJ
	goto f
cQ:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn27(m, 1, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag != 0 {
		goto dt
	}
	hc = 1125164
	goto cV
cS:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if lq != 35 {
		goto S
	}
	aS = A
	bo = ae
	goto f
cU:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+16)))
	if lo != 35 {
		goto S
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	m.T0[lp].(func(*base.Module, int32))(m, dI)
	a = m.M
	aS = A
	bo = ae
	goto f
cT:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+8)))
	if ln != 35 {
		goto S
	}
	aS = A
	bo = ae
	goto f
dt:
	if uint32(A) < uint32(ag) {
		goto dp
	}
	dJ = ag
	goto at
ds:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cg | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cg | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	e5 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e5 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e5 | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049228, f+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	e4 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = e4 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = e4 | base.I64_extend_i32_u(f+8)
	Fn92(m, 1049171, f+16, cN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if dL == 0 {
		goto av
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hp = 0
	fb = e8
du:
	if ho == 0 {
		goto aw
	}
	hq = *(*int32)(unsafe.Add(a, uint32(dK)))
	B = ho
	ai = lQ
dv:
	lR = *(*int32)(unsafe.Add(a, uint32(hq)))
	lS = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+12))
	lU = m.T0[lT].(func(*base.Module, int32, int32, int32) int32)(m, lR, ai, B)
	a = m.M
	if lU == 0 {
		dR = B
		goto ax
	}
	lV = 42
	bt = 9
	dP = Fn1864(m, bt)
	a = m.M
	if dP == 0 {
		goto dw
	}
	base.MemoryCopy(m, dP, int32(1124036), bt)
	bu = Fn1864(m, 12)
	a = m.M
	if bu == 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt
	aj = Fn1864(m, 20)
	a = m.M
	if aj == 0 {
		goto dy
	}
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aj)<<32 | 3
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hr == 255 {
		goto dz
	}
	switch hr {
	default:
	case 1:
		goto dA
	case 2:
		goto dB
	case 3:
		goto dC
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = *(*int32)(unsafe.Add(a, _consts[33]))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+8))
	lZ = m.T0[lY].(func(*base.Module, int32) int32)(m, lW)
	a = m.M
	if lZ != 0 {
		aU = B
		bv = ai
		goto g
	}
U:
	hs = b
dD:
	fe = *(*int64)(unsafe.Add(a, uint32(hs)))
	dS = base.I32_wrap_i64(fe)
	c6 = int64(uint64(fe) >> 8)
dE:
	ht = 255
	if dS&ht != ht {
		goto dF
	}
	hu = hp + 1
	if hu == dL {
		goto av
	}
	hp = hu
	fb = c6
	goto du
cD:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	Fn27(m, 1, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lM = *(*int32)(unsafe.Add(a, uint32(bp)))
	lN = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+12))
	lP = m.T0[lO].(func(*base.Module, int32, int32, int32) int32)(m, lM, 1120264, 1)
	a = m.M
	if lP != 0 {
		goto cA
	}
	goto x
cE:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bs {
	case 0:
		hl = 1125164
		goto cI
	case 1:
		goto x
	default:
	}
	aT = 1
	dO = 1125172
	lL = m.G0
	u = lL - 32
	m.G0 = u
	if uint32(aT) < uint32(bs) {
		goto dG
	}
	ch = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bs) <= uint32(aT) {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ch | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ch | base.I64_extend_i32_u(u+8)
	Fn92(m, 1048753, u+16, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if lK != 35 {
		goto R
	}
	goto y
cH:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+16)))
	if lI != 35 {
		goto R
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	m.T0[lJ].(func(*base.Module, int32))(m, dN)
	a = m.M
	goto y
cG:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+8)))
	if lH != 35 {
		goto R
	}
	goto y
dH:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ch | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ch | base.I64_extend_i32_u(u+8)
	Fn92(m, 1049228, u+16, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aT
	e9 = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = e9 | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = e9 | base.I64_extend_i32_u(u+8)
	Fn92(m, 1049171, u+16, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	l8 = *(*int32)(unsafe.Add(a, uint32(dK)))
	bw = l8
	goto aq
dI:
	dW = dS
	c7 = c6 & 72057594037927935
	goto P
aw:
	dS = 255
	c6 = fb
	goto dE
g:
	if aU != 0 {
		B = aU
		ai = bv
		goto dv
	}
	goto aw
dJ:
	cO = 1125172
	l7 = m.G0
	g = l7 - 32
	m.G0 = g
	if uint32(B) < uint32(ak) {
		goto dK
	}
	if uint32(B) < uint32(B) {
		goto dL
	}
	ci = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ak) <= uint32(B) {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci | base.I64_extend_i32_u(g+8)
	Fn92(m, 1048753, g+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aU = B - dR
	bv = ai + dR
	goto g
dy:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	Fn27(m, 1, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		goto dN
	}
	hs = 1125164
	goto dD
dA:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if l6 != 35 {
		goto U
	}
	aU = B
	bv = ai
	goto g
dC:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+16)))
	if l4 != 35 {
		goto U
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	m.T0[l5].(func(*base.Module, int32))(m, dQ)
	a = m.M
	aU = B
	bv = ai
	goto g
dB:
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l3 != 35 {
		goto U
	}
	aU = B
	bv = ai
	goto g
dN:
	if uint32(B) < uint32(ak) {
		goto dJ
	}
	dR = ak
	goto ax
dM:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	fd = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fd | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fd | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049228, g+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	fc = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fc | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fc | base.I64_extend_i32_u(g+8)
	Fn92(m, 1049171, g+16, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	goto dI
cu:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn27(m, 1, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mo = *(*int32)(unsafe.Add(a, uint32(bw)))
	mp = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	mr = m.T0[mq].(func(*base.Module, int32, int32, int32) int32)(m, mo, 1120265, 1)
	a = m.M
	if mr == 0 {
		goto a
	}
	goto cr
cv:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bz {
	case 0:
		hw = 1125164
		goto cz
	case 1:
		goto a
	default:
	}
	aV = 1
	dV = 1125172
	mn = m.G0
	v = mn - 32
	m.G0 = v
	if uint32(aV) < uint32(bz) {
		goto dO
	}
	cj = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bz) <= uint32(aV) {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cj | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cj | base.I64_extend_i32_u(v+8)
	Fn92(m, 1048753, v+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mm != 35 {
		goto Q
	}
	goto w
cy:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+16)))
	if mk != 35 {
		goto Q
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	m.T0[ml].(func(*base.Module, int32))(m, dU)
	a = m.M
	goto w
cx:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+8)))
	if mj != 35 {
		goto Q
	}
	goto w
dP:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cj | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cj | base.I64_extend_i32_u(v+8)
	Fn92(m, 1049228, v+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aV
	ff = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ff | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ff | base.I64_extend_i32_u(v+8)
	Fn92(m, 1049171, v+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if hD != 0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = hB
	cQ = *(*int32)(unsafe.Add(a, uint32(hF)))
	mL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	mM = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	mO = m.T0[mN].(func(*base.Module, int32, int32, int32) int32)(m, mL, 1120272, 1)
	a = m.M
	if mO == 0 {
		goto a
	}
dR:
	mP = 42
	bD = 9
	d0 = Fn1864(m, bD)
	a = m.M
	if d0 == 0 {
		goto dS
	}
	base.MemoryCopy(m, d0, int32(1124036), bD)
	bE = Fn1864(m, 12)
	a = m.M
	if bE == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	an = Fn1864(m, 20)
	a = m.M
	if an == 0 {
		goto dU
	}
	*(*uint8)(unsafe.Add(a, uint32(an)+16)) = uint8(mP)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(an))) = bE
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(an)<<32 | 3
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hI == 255 {
		goto dV
	}
	switch hI {
	default:
	case 1:
		goto dW
	case 2:
		goto dX
	case 3:
		goto dY
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mR = *(*int32)(unsafe.Add(a, _consts[33]))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+8))
	mT = m.T0[mS].(func(*base.Module, int32) int32)(m, mQ)
	a = m.M
	if mT != 0 {
		goto A
	}
V:
	ia = b
dZ:
	fA = *(*int64)(unsafe.Add(a, uint32(ia)))
	fB = 255
	if fA&fB == fB {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fA
	O = b
	goto b
bq:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn27(m, 1, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mH = *(*int32)(unsafe.Add(a, uint32(cP)))
	mI = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+12))
	mK = m.T0[mJ].(func(*base.Module, int32, int32, int32) int32)(m, mH, 1120266, 1)
	a = m.M
	if mK != 0 {
		goto bn
	}
	goto q
br:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bC {
	case 0:
		hH = 1125164
		goto bv
	case 1:
		goto q
	default:
	}
	aW = 1
	dZ = 1125172
	mG = m.G0
	w = mG - 32
	m.G0 = w
	if uint32(aW) < uint32(bC) {
		goto d0
	}
	ck = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bC) <= uint32(aW) {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ck | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ck | base.I64_extend_i32_u(w+8)
	Fn92(m, 1048753, w+16, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mF != 35 {
		goto J
	}
	goto r
bu:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+16)))
	if mD != 35 {
		goto J
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	m.T0[mE].(func(*base.Module, int32))(m, dY)
	a = m.M
	goto r
bt:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(mB)+8)))
	if mC != 35 {
		goto J
	}
	goto r
d1:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aW
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ck | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ck | base.I64_extend_i32_u(w+8)
	Fn92(m, 1049228, w+16, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aW
	fj = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fj | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fj | base.I64_extend_i32_u(w+8)
	Fn92(m, 1049171, w+16, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	hJ = 1
	aL = c4
	d3 = hE
d2:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(hK)))
	if hJ&1 != 0 {
		goto d3
	}
	d4 = 1120268
	H = 2
ay:
	m4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	m5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+12))
	m7 = m.T0[m6].(func(*base.Module, int32, int32, int32) int32)(m, m4, d4, H)
	a = m.M
	if m7 == 0 {
		d7 = H
		goto az
	}
	m8 = 42
	bG = 9
	d5 = Fn1864(m, bG)
	a = m.M
	if d5 == 0 {
		goto d4
	}
	base.MemoryCopy(m, d5, int32(1124036), bG)
	bH = Fn1864(m, 12)
	a = m.M
	if bH == 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG
	ao = Fn1864(m, 20)
	a = m.M
	if ao == 0 {
		goto d6
	}
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(m8)
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ao)<<32 | 3
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hL == 255 {
		goto d7
	}
	switch hL {
	default:
	case 1:
		goto d8
	case 2:
		goto d9
	case 3:
		goto ea
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	na = *(*int32)(unsafe.Add(a, _consts[33]))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+8))
	nc = m.T0[nb].(func(*base.Module, int32) int32)(m, m9)
	a = m.M
	if nc != 0 {
		goto B
	}
W:
	hP = b
eb:
	i4 = *(*int64)(unsafe.Add(a, uint32(hP)))
	c8 = i4
ec:
	fq = int64(uint64(c8) >> 8)
	hQ = base.I32_wrap_i64(c8)
	hR = 255
	if hQ&hR != hR {
		h0 = hQ
		fv = fq
		goto aA
	}
	Q = fq
h:
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if hS == 0 {
		cq = Q
		goto X
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if hT == 0 {
		cq = Q
		goto X
	}
	nC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hU = 0
	fr = Q
ed:
	hV = hU + 1
	hW = *(*int32)(unsafe.Add(a, uint32(hK)))
	C = hS
	ar = nC
ee:
	nD = *(*int32)(unsafe.Add(a, uint32(hW)))
	nE = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+12))
	nG = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, nD, ar, C)
	a = m.M
	if nG == 0 {
		ed = C
		goto aB
	}
	nH = 42
	bL = 9
	eb = Fn1864(m, bL)
	a = m.M
	if eb == 0 {
		goto ef
	}
	base.MemoryCopy(m, eb, int32(1124036), bL)
	bM = Fn1864(m, 12)
	a = m.M
	if bM == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	as = Fn1864(m, 20)
	a = m.M
	if as == 0 {
		goto eh
	}
	*(*uint8)(unsafe.Add(a, uint32(as)+16)) = uint8(nH)
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(as))) = bM
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(as)<<32 | 3
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hX == 255 {
		goto ei
	}
	switch hX {
	default:
	case 1:
		goto ej
	case 2:
		goto ek
	case 3:
		goto el
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nJ = *(*int32)(unsafe.Add(a, _consts[33]))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+8))
	nL = m.T0[nK].(func(*base.Module, int32) int32)(m, nI)
	a = m.M
	if nL != 0 {
		a0 = C
		bN = ar
		goto i
	}
Y:
	hY = b
em:
	fu = *(*int64)(unsafe.Add(a, uint32(hY)))
	ee = base.I32_wrap_i64(fu)
	cp = int64(uint64(fu) >> 8)
en:
	hZ = 255
	if ee&hZ != hZ {
		goto eo
	}
	if hV == hT {
		cq = cp
		goto X
	}
	hU = hV
	fr = cp
	goto ed
dU:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn27(m, 1, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+12))
	m3 = m.T0[m2].(func(*base.Module, int32, int32, int32) int32)(m, m0, 1120272, 1)
	a = m.M
	if m3 != 0 {
		goto dR
	}
	goto a
dV:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bF {
	case 0:
		ia = 1125164
		goto dZ
	case 1:
		goto a
	default:
	}
	aX = 1
	d2 = 1125172
	mZ = m.G0
	x = mZ - 32
	m.G0 = x
	if uint32(aX) < uint32(bF) {
		goto ep
	}
	cl = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bF) <= uint32(aX) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aX
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cl | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cl | base.I64_extend_i32_u(x+8)
	Fn92(m, 1048753, x+16, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mY != 35 {
		goto V
	}
	goto A
dY:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+16)))
	if mW != 35 {
		goto V
	}
	mX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	m.T0[mX].(func(*base.Module, int32))(m, d1)
	a = m.M
	goto A
dX:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU)+8)))
	if mV != 35 {
		goto V
	}
	goto A
eq:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aX
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cl | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cl | base.I64_extend_i32_u(x+8)
	Fn92(m, 1049228, x+16, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aX
	fm = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = fm | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fm | base.I64_extend_i32_u(x+8)
	Fn92(m, 1049171, x+16, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	nT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ef = nT + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	nU = *(*int32)(unsafe.Add(a, uint32(eg)))
	Fn1552(m, b+40, nU, 1120264, 1)
	a = m.M
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if nV != 255 {
		goto Z
	}
	if ef == 0 {
		goto aC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h4 = 0
	fw = cq
es:
	if h3 == 0 {
		goto aD
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	D = h3
	au = nW
et:
	nX = *(*int32)(unsafe.Add(a, uint32(h5)))
	nY = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+12))
	n0 = m.T0[nZ].(func(*base.Module, int32, int32, int32) int32)(m, nX, au, D)
	a = m.M
	if n0 == 0 {
		ej = D
		goto aE
	}
	n1 = 42
	bO = 9
	eh = Fn1864(m, bO)
	a = m.M
	if eh == 0 {
		goto eu
	}
	base.MemoryCopy(m, eh, int32(1124036), bO)
	bP = Fn1864(m, 12)
	a = m.M
	if bP == 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO
	av = Fn1864(m, 20)
	a = m.M
	if av == 0 {
		goto ew
	}
	*(*uint8)(unsafe.Add(a, uint32(av)+16)) = uint8(n1)
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(av))) = bP
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(av)<<32 | 3
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h6 == 255 {
		goto ex
	}
	switch h6 {
	default:
	case 1:
		goto ey
	case 2:
		goto ez
	case 3:
		goto eA
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n3 = *(*int32)(unsafe.Add(a, _consts[33]))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+8))
	n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, n2)
	a = m.M
	if n5 != 0 {
		a1 = D
		bQ = au
		goto j
	}
aa:
	h7 = b
eB:
	fz = *(*int64)(unsafe.Add(a, uint32(h7)))
	ek = base.I32_wrap_i64(fz)
	c9 = int64(uint64(fz) >> 8)
eC:
	h8 = 255
	if ek&h8 != h8 {
		goto eD
	}
	h9 = h4 + 1
	if h9 == ef {
		goto aC
	}
	h4 = h9
	fw = c9
	goto es
X:
	h1 = Fn1551(m, d3, l1)
	a = m.M
	if h1 != 0 {
		R = b
		S = h1
		goto c
	}
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(nS)
	h2 = d3 + 24
	if h2 != hE+hD*24 {
		hJ = 0
		aL = cq
		d3 = h2
		goto d2
	}
	goto er
aA:
	*(*int64)(unsafe.Add(a, uint32(b))) = fv<<8 | base.I64_extend_i32_u(h0)&255
	O = b
	goto b
d3:
	nj = *(*int32)(unsafe.Add(a, uint32(aY)))
	nk = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+12))
	nm = m.T0[nl].(func(*base.Module, int32, int32, int32) int32)(m, nj, 1120264, 1)
	a = m.M
	if nm == 0 {
		Q = aL
		goto h
	}
eE:
	nn = 42
	bI = 9
	d8 = Fn1864(m, bI)
	a = m.M
	if d8 == 0 {
		goto eF
	}
	base.MemoryCopy(m, d8, int32(1124036), bI)
	bJ = Fn1864(m, 12)
	a = m.M
	if bJ == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI
	aq = Fn1864(m, 20)
	a = m.M
	if aq == 0 {
		goto eH
	}
	*(*uint8)(unsafe.Add(a, uint32(aq)+16)) = uint8(nn)
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aq)<<32 | 3
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hN == 255 {
		goto eI
	}
	switch hN {
	default:
	case 1:
		goto eJ
	case 2:
		goto eK
	case 3:
		goto eL
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+4))
	np = *(*int32)(unsafe.Add(a, _consts[33]))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+8))
	nr = m.T0[nq].(func(*base.Module, int32) int32)(m, no)
	a = m.M
	if nr != 0 {
		goto C
	}
ab:
	hO = b
eM:
	i3 = *(*int64)(unsafe.Add(a, uint32(hO)))
	c8 = i3
	goto ec
B:
	if H != 0 {
		goto ay
	}
	Q = aL
	goto h
eN:
	cR = 1125172
	ni = m.G0
	h = ni - 32
	m.G0 = h
	if uint32(H) < uint32(ap) {
		goto eO
	}
	if uint32(H) < uint32(H) {
		goto eP
	}
	cm = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ap) <= uint32(H) {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cm | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cm | base.I64_extend_i32_u(h+8)
	Fn92(m, 1048753, h+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	hM = H - d7
	if hM != 0 {
		d4 = d4 + d7
		H = hM
		goto ay
	}
	Q = aL
	goto h
d6:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	Fn27(m, 1, bG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap != 0 {
		goto eR
	}
	hP = 1125164
	goto eb
d8:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if nh != 35 {
		goto W
	}
	goto B
ea:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+16)))
	if nf != 35 {
		goto W
	}
	ng = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	m.T0[ng].(func(*base.Module, int32))(m, d6)
	a = m.M
	goto B
d9:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd)+8)))
	if ne != 35 {
		goto W
	}
	goto B
eR:
	if uint32(H) < uint32(ap) {
		goto eN
	}
	d7 = ap
	goto az
eQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cm | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cm | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	fo = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fo | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fo | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049228, h+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	fn = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fn | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = fn | base.I64_extend_i32_u(h+8)
	Fn92(m, 1049171, h+16, cR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn27(m, 1, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ny = *(*int32)(unsafe.Add(a, uint32(aY)))
	nz = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	nB = m.T0[nA].(func(*base.Module, int32, int32, int32) int32)(m, ny, 1120264, 1)
	a = m.M
	if nB != 0 {
		goto eE
	}
	Q = aL
	goto h
eI:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bK {
	case 0:
		hO = 1125164
		goto eM
	case 1:
		Q = aL
		goto h
	default:
	}
	aZ = 1
	ea = 1125172
	nx = m.G0
	y = nx - 32
	m.G0 = y
	if uint32(aZ) < uint32(bK) {
		goto eS
	}
	cn = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(bK) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cn | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cn | base.I64_extend_i32_u(y+8)
	Fn92(m, 1048753, y+16, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if nw == 35 {
		goto C
	}
	goto ab
eL:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+16)))
	if nu != 35 {
		goto ab
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	m.T0[nv].(func(*base.Module, int32))(m, d9)
	a = m.M
	goto C
eK:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(ns)+8)))
	if nt == 35 {
		goto C
	}
	goto ab
eT:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cn | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cn | base.I64_extend_i32_u(y+8)
	Fn92(m, 1049228, y+16, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	fp = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = fp | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = fp | base.I64_extend_i32_u(y+8)
	Fn92(m, 1049171, y+16, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	h0 = ee
	fv = cp & 72057594037927935
	goto aA
eV:
	ee = 255
	cp = fr
	goto en
i:
	if a0 != 0 {
		C = a0
		ar = bN
		goto ee
	}
	goto eV
eW:
	cS = 1125172
	nR = m.G0
	i = nR - 32
	m.G0 = i
	if uint32(C) < uint32(at) {
		goto eX
	}
	if uint32(C) < uint32(C) {
		goto eY
	}
	co = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(at) <= uint32(C) {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = co | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = co | base.I64_extend_i32_u(i+8)
	Fn92(m, 1048753, i+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	a0 = C - ed
	bN = ar + ed
	goto i
eh:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	Fn27(m, 1, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at != 0 {
		goto e0
	}
	hY = 1125164
	goto em
ej:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if nQ != 35 {
		goto Y
	}
	a0 = C
	bN = ar
	goto i
el:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+16)))
	if nO != 35 {
		goto Y
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	m.T0[nP].(func(*base.Module, int32))(m, ec)
	a = m.M
	a0 = C
	bN = ar
	goto i
ek:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(nM)+8)))
	if nN != 35 {
		goto Y
	}
	a0 = C
	bN = ar
	goto i
e0:
	if uint32(C) < uint32(at) {
		goto eW
	}
	ed = at
	goto aB
eZ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = co | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = co | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	ft = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ft | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ft | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049228, i+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	fs = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fs | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fs | base.I64_extend_i32_u(i+8)
	Fn92(m, 1049171, i+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	goto eU
Z:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = i5
	O = b
	goto b
aC:
	oc = *(*int32)(unsafe.Add(a, uint32(eg)))
	Fn1552(m, b+40, oc, 1120272, 1)
	a = m.M
	od = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if od == 255 {
		R = b
		S = 0
		goto c
	}
	goto Z
e1:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9<<8 | base.I64_extend_i32_u(ek)&255
	goto Z
aD:
	ek = 255
	c9 = fw
	goto eC
j:
	if a1 != 0 {
		D = a1
		au = bQ
		goto et
	}
	goto aD
e2:
	cT = 1125172
	ob = m.G0
	j = ob - 32
	m.G0 = j
	if uint32(D) < uint32(aw) {
		goto e3
	}
	if uint32(D) < uint32(D) {
		goto e4
	}
	cr = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aw) <= uint32(D) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cr | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cr | base.I64_extend_i32_u(j+8)
	Fn92(m, 1048753, j+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a1 = D - ej
	bQ = au + ej
	goto j
ew:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn27(m, 1, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw != 0 {
		goto e6
	}
	h7 = 1125164
	goto eB
ey:
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if oa != 35 {
		goto aa
	}
	a1 = D
	bQ = au
	goto j
eA:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+16)))
	if n8 != 35 {
		goto aa
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	m.T0[n9].(func(*base.Module, int32))(m, ei)
	a = m.M
	a1 = D
	bQ = au
	goto j
ez:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6)+8)))
	if n7 != 35 {
		goto aa
	}
	a1 = D
	bQ = au
	goto j
e6:
	if uint32(D) < uint32(aw) {
		goto e2
	}
	ej = aw
	goto aE
e5:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cr | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cr | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	fy = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fy | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fy | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049228, j+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	fx = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fx | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fx | base.I64_extend_i32_u(j+8)
	Fn92(m, 1049171, j+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	goto e1
k:
	fR = *(*int64)(unsafe.Add(a, uint32(b1)))
	fS = 255
	if fR&fS == fS {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	O = b
	goto b
ba:
	i0 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(base.I64_reinterpret_f64(i0)<<1) < 18437736874454810624 {
		goto e7
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cU)))
	E = 4
	aB = 1120283
e8:
	oY = *(*int32)(unsafe.Add(a, uint32(iN)))
	oZ = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+12))
	o1 = m.T0[o0].(func(*base.Module, int32, int32, int32) int32)(m, oY, aB, E)
	a = m.M
	if o1 == 0 {
		eC = E
		goto aF
	}
	o2 = 42
	bV = 9
	eA = Fn1864(m, bV)
	a = m.M
	if eA == 0 {
		goto e9
	}
	base.MemoryCopy(m, eA, int32(1124036), bV)
	bW = Fn1864(m, 12)
	a = m.M
	if bW == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	aC = Fn1864(m, 20)
	a = m.M
	if aC == 0 {
		goto fb
	}
	*(*uint8)(unsafe.Add(a, uint32(aC)+16)) = uint8(o2)
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aC)<<32 | 3
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if iO == 255 {
		goto fc
	}
	switch iO {
	default:
	case 1:
		goto fd
	case 2:
		goto fe
	case 3:
		goto ff
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o4 = *(*int32)(unsafe.Add(a, _consts[33]))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+8))
	o6 = m.T0[o5].(func(*base.Module, int32) int32)(m, o3)
	a = m.M
	if o6 != 0 {
		a2 = E
		bX = aB
		goto l
	}
ac:
	iT = b
fg:
	fP = *(*int64)(unsafe.Add(a, uint32(iT)))
	fQ = 255
	if fP&fQ == fQ {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fP
	O = b
	goto b
a9:
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fF = dc >> 63
	dd = dc ^ fF - fF
	if uint64(dd) < 10000 {
		et = 20
		cx = dd
		goto fh
	}
	es = 20
	cw = dd
fi:
	iu = b + es
	iv = -4
	fG = 10000
	de = base.I64_div_u_s(cw, fG)
	iw = base.I32_wrap_i64(cw - de*fG)
	ix = 65535
	iy = 100
	iz = base.I32_div_u_s(iw&ix, iy)
	iA = 1
	oD = int32(*(*uint16)(unsafe.Add(a, uint32(iz<<(uint(iA)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(iu+iv))) = uint16(oD)
	oE = int32(*(*uint16)(unsafe.Add(a, uint32((iw-iz*iy)&ix<<(uint(iA)%32))+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(iu+-2))) = uint16(oE)
	iB = es + iv
	if 99999999 < uint64(cw) {
		es = iB
		cw = de
		goto fi
	}
	et = iB
	cx = de
fh:
	if uint64(cx) <= 99 {
		eu = et
		cy = cx
		goto fj
	}
	iC = et + -2
	iD = base.I32_wrap_i64(cx)
	iE = 65535
	iF = 100
	iG = base.I32_div_u_s(iD&iE, iF)
	oF = int32(*(*uint16)(unsafe.Add(a, uint32((iD-iG*iF)&iE<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+iC))) = uint16(oF)
	eu = iC
	cy = base.I64_extend_i32_u(iG)
fj:
	if uint64(cy) < 10 {
		goto fk
	}
	iH = eu + -2
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cy)<<1)+uint32(_consts[34]))))
	*(*uint16)(unsafe.Add(a, uint32(b+iH))) = uint16(oG)
	ev = iH
fl:
	if -1 < dc {
		cX = ev
		goto fm
	}
	iJ = ev + -1
	oI = 45
	*(*uint8)(unsafe.Add(a, uint32(b+iJ))) = uint8(oI)
	cX = iJ
fm:
	if cX == 20 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cU)))
	J = 20 - cX
	ew = b + cX
aG:
	oJ = *(*int32)(unsafe.Add(a, uint32(iK)))
	oK = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+12))
	oM = m.T0[oL].(func(*base.Module, int32, int32, int32) int32)(m, oJ, ew, J)
	a = m.M
	if oM == 0 {
		ez = J
		goto aH
	}
	oN = 42
	bT = 9
	ex = Fn1864(m, bT)
	a = m.M
	if ex == 0 {
		goto fn
	}
	base.MemoryCopy(m, ex, int32(1124036), bT)
	bU = Fn1864(m, 12)
	a = m.M
	if bU == 0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	az = Fn1864(m, 20)
	a = m.M
	if az == 0 {
		goto fp
	}
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(oN)
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(az)<<32 | 3
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if iL == 255 {
		goto fq
	}
	switch iL {
	default:
	case 1:
		goto fr
	case 2:
		goto fs
	case 3:
		goto ft
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oP = *(*int32)(unsafe.Add(a, _consts[33]))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+8))
	oR = m.T0[oQ].(func(*base.Module, int32) int32)(m, oO)
	a = m.M
	if oR != 0 {
		goto D
	}
	b1 = b + 40
	goto k
be:
	iq = en + -1
	on = base.I32_wrap_i64(cu) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+iq))) = uint8(on)
	cV = iq
	goto bf
o:
	if I != 0 {
		goto aj
	}
	goto a
fu:
	oC = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	m.T0[oC].(func(*base.Module, int32))(m, eq)
	a = m.M
	goto o
fv:
	cW = 1125172
	oB = m.G0
	k = oB - 32
	m.G0 = k
	if uint32(I) < uint32(ay) {
		goto fw
	}
	if uint32(I) < uint32(I) {
		goto fx
	}
	cv = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(ay) <= uint32(I) {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cv | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cv | base.I64_extend_i32_u(k+8)
	Fn92(m, 1048753, k+16, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	it = I - er
	if it != 0 {
		I = it
		eo = eo + er
		goto aj
	}
	goto a
bi:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn27(m, 1, bR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ay != 0 {
		goto fz
	}
	b2 = 1125164
	goto p
bk:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if oA == 35 {
		goto o
	}
	b2 = b + 40
	goto p
bm:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+16)))
	if oz == 35 {
		goto fu
	}
	b2 = b + 40
	goto p
bl:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox)+8)))
	if oy == 35 {
		goto o
	}
	b2 = b + 40
	goto p
fz:
	if uint32(I) < uint32(ay) {
		goto fv
	}
	er = ay
	goto ak
fy:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cv | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cv | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	fE = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fE | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fE | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049228, k+16, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	fD = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fD | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fD | base.I64_extend_i32_u(k+8)
	Fn92(m, 1049171, k+16, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	iI = eu + -1
	oH = base.I32_wrap_i64(cy) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+iI))) = uint8(oH)
	ev = iI
	goto fl
D:
	if J != 0 {
		goto aG
	}
	goto a
fA:
	oX = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	m.T0[oX].(func(*base.Module, int32))(m, ey)
	a = m.M
	goto D
fB:
	cY = 1125172
	oW = m.G0
	l = oW - 32
	m.G0 = l
	if uint32(J) < uint32(aA) {
		goto fC
	}
	if uint32(J) < uint32(J) {
		goto fD
	}
	cz = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aA) <= uint32(J) {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cz | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cz | base.I64_extend_i32_u(l+8)
	Fn92(m, 1048753, l+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	iM = J - ez
	if iM != 0 {
		J = iM
		ew = ew + ez
		goto aG
	}
	goto a
fp:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn27(m, 1, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aA != 0 {
		goto fF
	}
	b1 = 1125164
	goto k
fr:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if oV == 35 {
		goto D
	}
	b1 = b + 40
	goto k
ft:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+16)))
	if oU == 35 {
		goto fA
	}
	b1 = b + 40
	goto k
fs:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS)+8)))
	if oT == 35 {
		goto D
	}
	b1 = b + 40
	goto k
fF:
	if uint32(J) < uint32(aA) {
		goto fB
	}
	ez = aA
	goto aH
fE:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cz | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cz | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fD:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	fI = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fI | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fI | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049228, l+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fC:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	fH = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fH | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fH | base.I64_extend_i32_u(l+8)
	Fn92(m, 1049171, l+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	iP = Fn1521(m, i0, b)
	a = m.M
	if iP == 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	K = iP
	eD = b
aI:
	pd = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pe = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+12))
	pg = m.T0[pf].(func(*base.Module, int32, int32, int32) int32)(m, pd, eD, K)
	a = m.M
	if pg == 0 {
		eG = K
		goto aJ
	}
	ph = 42
	bY = 9
	eE = Fn1864(m, bY)
	a = m.M
	if eE == 0 {
		goto fG
	}
	base.MemoryCopy(m, eE, int32(1124036), bY)
	bZ = Fn1864(m, 12)
	a = m.M
	if bZ == 0 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	aE = Fn1864(m, 20)
	a = m.M
	if aE == 0 {
		goto fI
	}
	*(*uint8)(unsafe.Add(a, uint32(aE)+16)) = uint8(ph)
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aE))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b+40))) = base.I64_extend_i32_u(aE)<<32 | 3
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if iR == 255 {
		goto fJ
	}
	switch iR {
	default:
	case 1:
		goto fK
	case 2:
		goto fL
	case 3:
		goto fM
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pj = *(*int32)(unsafe.Add(a, _consts[33]))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	pl = m.T0[pk].(func(*base.Module, int32) int32)(m, pi)
	a = m.M
	if pl != 0 {
		goto E
	}
	b0 = b + 40
F:
	fN = *(*int64)(unsafe.Add(a, uint32(b0)))
	fO = 255
	if fN&fO == fO {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = fN
	O = b
	goto b
l:
	if a2 != 0 {
		E = a2
		aB = bX
		goto e8
	}
	R = b
	S = 0
	goto c
fN:
	cZ = 1125172
	pc = m.G0
	n = pc - 32
	m.G0 = n
	if uint32(E) < uint32(aD) {
		goto fO
	}
	if uint32(E) < uint32(E) {
		goto fP
	}
	cA = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aD) <= uint32(E) {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cA | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cA | base.I64_extend_i32_u(n+8)
	Fn92(m, 1048753, n+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	a2 = E - eC
	bX = aB + eC
	goto l
fb:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	Fn27(m, 1, bV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD != 0 {
		goto fR
	}
	iT = 1125164
	goto fg
fd:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pb != 35 {
		goto ac
	}
	a2 = E
	bX = aB
	goto l
ff:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+16)))
	if o9 != 35 {
		goto ac
	}
	pa = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	m.T0[pa].(func(*base.Module, int32))(m, eB)
	a = m.M
	a2 = E
	bX = aB
	goto l
fe:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7)+8)))
	if o8 != 35 {
		goto ac
	}
	a2 = E
	bX = aB
	goto l
fR:
	if uint32(E) < uint32(aD) {
		goto fN
	}
	eC = aD
	goto aF
fQ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cA | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cA | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fP:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	fK = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fK | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fK | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049228, n+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = E
	fJ = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fJ | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fJ | base.I64_extend_i32_u(n+8)
	Fn92(m, 1049171, n+16, cZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if K != 0 {
		goto aI
	}
	goto a
fS:
	pr = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	m.T0[pr].(func(*base.Module, int32))(m, eF)
	a = m.M
	goto E
fT:
	c0 = 1125172
	pq = m.G0
	o = pq - 32
	m.G0 = o
	if uint32(K) < uint32(aF) {
		goto fU
	}
	if uint32(K) < uint32(K) {
		goto fV
	}
	cB = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aF) <= uint32(K) {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cB | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cB | base.I64_extend_i32_u(o+8)
	Fn92(m, 1048753, o+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	iS = K - eG
	if iS != 0 {
		K = iS
		eD = eD + eG
		goto aI
	}
	goto a
fI:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	Fn27(m, 1, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aF != 0 {
		goto fX
	}
	b0 = 1125164
	goto F
fK:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pp == 35 {
		goto E
	}
	b0 = b + 40
	goto F
fM:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+16)))
	if po == 35 {
		goto fS
	}
	b0 = b + 40
	goto F
fL:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm)+8)))
	if pn == 35 {
		goto E
	}
	b0 = b + 40
	goto F
fX:
	if uint32(K) < uint32(aF) {
		goto fT
	}
	eG = aF
	goto aJ
fW:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cB | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cB | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	fM = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fM | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = fM | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049228, o+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	fL = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = fL | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = fL | base.I64_extend_i32_u(o+8)
	Fn92(m, 1049171, o+16, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	N = 4
	eL = 1120279
aK:
	pJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	pK = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+12))
	pM = m.T0[pL].(func(*base.Module, int32, int32, int32) int32)(m, pJ, eL, N)
	a = m.M
	if pM == 0 {
		eO = N
		goto aL
	}
	pN = 42
	b5 = 9
	eM = Fn1864(m, b5)
	a = m.M
	if eM == 0 {
		goto fY
	}
	base.MemoryCopy(m, eM, int32(1124036), b5)
	b6 = Fn1864(m, 12)
	a = m.M
	if b6 == 0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	aI = Fn1864(m, 20)
	a = m.M
	if aI == 0 {
		goto f0
	}
	*(*uint8)(unsafe.Add(a, uint32(aI)+16)) = uint8(pN)
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 500
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 1128452
	*(*int32)(unsafe.Add(a, uint32(aI))) = b6
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aI)<<32 | 3
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if iW == 255 {
		goto f1
	}
	switch iW {
	default:
	case 1:
		goto f2
	case 2:
		goto f3
	case 3:
		goto f4
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pP = *(*int32)(unsafe.Add(a, _consts[33]))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+8))
	pR = m.T0[pQ].(func(*base.Module, int32) int32)(m, pO)
	a = m.M
	if pR != 0 {
		goto G
	}
ad:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)))
	cE = i7
	goto ai
n:
	if L != 0 {
		goto ag
	}
	goto a
f5:
	c2 = 1125172
	pI = m.G0
	p = pI - 32
	m.G0 = p
	if uint32(L) < uint32(aH) {
		goto f6
	}
	if uint32(L) < uint32(L) {
		goto f7
	}
	cC = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aH) <= uint32(L) {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cC | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cC | base.I64_extend_i32_u(p+8)
	Fn92(m, 1048753, p+16, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	iV = L - eK
	if iV != 0 {
		L = iV
		eH = eH + eK
		goto ag
	}
	goto a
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
	Fn27(m, 1, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aH != 0 {
		goto f9
	}
	iY = 1125164
	goto a8
a5:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pH != 35 {
		goto I
	}
	goto n
a7:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+16)))
	if pF != 35 {
		goto I
	}
	pG = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	m.T0[pG].(func(*base.Module, int32))(m, eJ)
	a = m.M
	goto n
a6:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+8)))
	if pE != 35 {
		goto I
	}
	goto n
f9:
	if uint32(L) < uint32(aH) {
		goto f5
	}
	eK = aH
	goto ah
f8:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cC | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cC | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	fW = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fW | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fW | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049228, p+16, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f6:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	fV = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fV | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fV | base.I64_extend_i32_u(p+8)
	Fn92(m, 1049171, p+16, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if N != 0 {
		goto aK
	}
	goto a
ga:
	c3 = 1125172
	pX = m.G0
	q = pX - 32
	m.G0 = q
	if uint32(N) < uint32(aJ) {
		goto gb
	}
	if uint32(N) < uint32(N) {
		goto gc
	}
	cD = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(aJ) <= uint32(N) {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cD | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cD | base.I64_extend_i32_u(q+8)
	Fn92(m, 1048753, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	iX = N - eO
	if iX != 0 {
		N = iX
		eL = eL + eO
		goto aK
	}
	goto a
f0:
	Fn34(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	Fn34(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	Fn27(m, 1, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aJ != 0 {
		goto ge
	}
	i6 = *(*int64)(unsafe.Add(a, _consts[35]))
	cE = i6
	goto ai
f2:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if pW != 35 {
		goto ad
	}
	goto G
f4:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+16)))
	if pU != 35 {
		goto ad
	}
	pV = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	m.T0[pV].(func(*base.Module, int32))(m, eN)
	a = m.M
	goto G
f3:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+8)))
	if pT != 35 {
		goto ad
	}
	goto G
ge:
	if uint32(N) < uint32(aJ) {
		goto ga
	}
	eO = aJ
	goto aL
gd:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cD | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cD | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049228, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	fY = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fY | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fY | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049228, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	fX = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fX | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fX | base.I64_extend_i32_u(q+8)
	Fn92(m, 1049171, q+16, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	R = O
	S = b7
	goto c
aZ:
	*(*int64)(unsafe.Add(a, uint32(b7)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b7)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1
	goto gf
}
func Fn1589(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 111
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 1128184
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1128240
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn1631(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var l, c, e, n, a, f, o, p, g, h int32
	var d, i, j, k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	e = 1125320
	n = m.G0
	a = n - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	f = l0 & 255
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[0]))))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = o
	p = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	if l3 == 0 {
		j = 32
		k = base.I64_extend_i32_u(int32(14)) << (uint(j) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = k | base.I64_extend_i32_u(a)
		h = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h)<<(uint(j)%64) | base.I64_extend_i32_u(a+h)
		Fn92(m, 1049567, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = 32
		i = base.I64_extend_i32_u(int32(14)) << (uint(d) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = i | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(int32(15))<<(uint(d)%64) | base.I64_extend_i32_u(a+24)
		g = 16
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(g)<<(uint(d)%64) | base.I64_extend_i32_u(a+g)
		Fn92(m, 1049622, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1607(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, e, j, k, l, f, n, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
		Fn1618(m, b, 1125940, l, n, o)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d) >> 1)
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
		Fn1618(m, b, 1125912, i, j, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1608(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, e, j, k, l, f, n, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
		Fn1618(m, b, 1125940, l, n, o)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(d) >> 1)
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
		Fn1618(m, b, 1125912, i, j, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, d, w, O, e, x, i, o, P, Q, p, y, q, r, R, z int32
	var S, A, g, b, T, j, U, k, V, B, l, W, s, f, C, D int32
	var E, F, t, G, H, I, u, J, K, X, h, c, n, v, Y, Z int32
	var aa, L int32
	var ab int64
	N = m.G0
	d = N - 16
	m.G0 = d
	Fn44(m, d, l1, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != -1 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1815(m)
	a = m.M
	x = Fn1849(m, e, 61)
	a = m.M
	if x != e {
		goto h
	}
	b = 0
i:
	if b == 0 {
		goto j
	}
	if b&3 == 0 {
		f = b
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 0 {
		goto k
	}
	c = b - b
l:
	if c != 0 {
		goto m
	}
	v = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
n:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Y)
	if O != 0 {
		L = e
		goto e
	}
f:
	m.G0 = d + 16
	return
o:
	Fn34(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1868(m, L)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	Z = 0
	ab = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ab
	if w == Z {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = aa
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto n
h:
	i = 0
	o = x - e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	if P != 0 {
		g = i
		goto c
	}
	Q = 0
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if p == Q {
		g = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y == 0 {
		g = i
		goto c
	}
	q = y
	r = p + 4
p:
	R = Fn1858(m, e, q, o)
	a = m.M
	if R != 0 {
		goto q
	}
	z = q + o
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if S == 61 {
		goto r
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A != 0 {
		q = A
		r = r + 4
		goto p
	}
	g = i
c:
	b = g
	goto i
r:
	g = z + 1
	goto c
m:
	n = Fn1865(m, c)
	a = m.M
	if n == 0 {
		goto o
	}
	if c == 0 {
		v = n
		goto d
	}
	base.MemoryCopy(m, n, b, c)
	v = n
	goto d
b:
	c = h - b
	goto l
a:
	C = f + -5
	D = f + -4
s:
	E = 4
	F = C + E
	t = D + E
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = t
		goto s
	}
	I = F
	u = t
t:
	J = 1
	K = I + J
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != 0 {
		I = K
		u = u + J
		goto t
	}
	h = K
	goto b
k:
	j = b + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		h = j
		goto b
	}
	k = b + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		h = k
		goto b
	}
	B = 3
	l = b + B
	if l&B == 0 {
		f = l
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		h = l
		goto b
	}
	s = b + 4
	if s&3 != 0 {
		h = s
		goto b
	}
	f = s
	goto a
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, o, p, H, b, q, r, I, J, K, j, k, L, s, N, t int32
	var O, P, Q, R, S, T, U, V, W, l, u, v, X, w, Y, Z int32
	var x, aa, ab, g, ac, c, ad, y, ae, af, n, ag, ah, ai, aj, e int32
	var z, A, ak, al, h, B, am, C, an, ao, D, ap, aq, E, f, ar int32
	var d, as int32
	var at, F, G, au, av int64
	_, _ = J, R
	i = l3
	o = l4
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = r + q
	if r < p {
		j = p
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if I != 0 {
		j = 1
		goto c
	}
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(q)
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = K + 1
	j = 2
c:
	switch j & 255 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.T0[V].(func(*base.Module, int32, int32))(m, b, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto h
	}
	u = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if l != 0 {
		goto j
	}
	v = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	F = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(517))<<(uint(F)%64) | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(518))<<(uint(F)%64) | base.I64_extend_i32_u(b+36)
	Fn1628(m, b+48, b+79, 1062843, b+56)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if X != 3 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.T0[Y].(func(*base.Module, int32))(m, w)
	a = m.M
a:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 77
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1128528
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1128568
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = m.G0
	E = 16
	f = aq - E
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(f))) = 1126609
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(E)<<32 | base.I64_extend_i32_u(f)
	Fn92(m, 1050220, f+8, 1126640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 0
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = C + -1
	if C <= am {
		goto l
	}
	an = 0
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(an)
	if i != 0 {
		goto n
	}
	Fn1628(m, b+56, b+79, 1127292, 91)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if ao != 3 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	goto a
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[ab].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	g = b + 56
	ac = m.G0
	c = ac - 64
	m.G0 = c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if ad != 0 {
		n = 255
		goto e
	}
	y = 1
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(y) < uint32(ae) {
		n = y
		goto e
	}
	af = Fn1665(m)
	a = m.M
	n = af
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(n)
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn1671(m, c+16, ah, ai)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 28
	Fn1672(m, c+8, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj&1 != 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto q
	}
p:
	Fn1624(m, c+40, c+63, 1127200)
	a = m.M
b:
	m.G0 = c + 64
	goto d
f:
	G = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(519))<<(uint(G)%64) | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(518))<<(uint(G)%64) | base.I64_extend_i32_u(b+36)
	Fn1628(m, b+48, b+79, 1063131, b+56)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if Z != 3 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[aa].(func(*base.Module, int32))(m, x)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	if -1 < k {
		goto r
	}
	Fn1628(m, b+56, b+79, 1126552, 115)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if L != 3 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[N].(func(*base.Module, int32))(m, s)
	a = m.M
	goto a
r:
	t = k + 1
	if t < k {
		goto m
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	P = *(*int32)(unsafe.Add(a, _consts[42]))
	if P == O {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[Q].(func(*base.Module, int32, int32))(m, b+16, l0)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	at = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	T = *(*int32)(unsafe.Add(a, _consts[43]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.T0[U].(func(*base.Module, int32, int32))(m, S, b+56)
	a = m.M
	goto d
h:
	u = W
	goto i
j:
	v = l
	goto k
s:
	Fn1598(m, 0, c+52, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(z)
	if z == A {
		goto s
	}
	Fn1624(m, c+40, e+12, 1127240)
	a = m.M
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ak)
	Fn1672(m, c, e)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&1 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	if h == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + -1
	if B != 1 {
		goto b
	}
	Fn1615(m, c+56)
	a = m.M
	goto b
n:
	Fn1630(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, V, b, h, r, W, X, s, Y, t, u, Z, v, f, i, w int32
	var x, aa, ab, y, z, A, ac, B, C, ad, d, ae, D, af, E, F int32
	var ag, ah, ai, aj, ak, G, al, e, am, an, ao, ap, H, aq, I, l int32
	var n, ar, c int32
	var J, as, K, at, L, au, g, o, j, N, O, av, aw, p, P, Q int64
	var R, S, T, k, U int64
	_ = aa
	q = 0
	V = m.G0
	b = V - 592
	m.G0 = b
	if l1 == q {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+20)))
	f = r
	i = W + -1
b:
	if f != 0 {
		goto g
	}
	w = 9
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if f != 0 {
		goto i
	}
	x = 1125760
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	L = *(*int64)(unsafe.Add(a, _consts[29]))
	if L != 0 {
		O = L
		goto k
	}
	au = *(*int64)(unsafe.Add(a, _consts[30]))
	g = au
l:
	if g == -1 {
		goto m
	}
	aa = 0
	o = g + 1
	j = *(*int64)(unsafe.Add(a, _consts[30]))
	ab = base.B2i32(j == g)
	if j == g {
		goto n
	}
	N = j
o:
	*(*int64)(unsafe.Add(a, _consts[30])) = N
	if ab == 0 {
		g = j
		goto l
	}
	*(*int64)(unsafe.Add(a, _consts[29])) = o
	O = o
k:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	y = b + 16
	z = 0
	A = 512
	base.MemoryFill(m, y, z, A)
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = A
	av = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = y
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	p = 32
	P = base.I64_extend_i32_u(int32(517)) << (uint(p) % 64)
	Q = av | P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	R = aw | base.I64_extend_i32_u(int32(518))<<(uint(p)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	S = base.I64_extend_i32_u(int32(17))<<(uint(p)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	T = P | base.I64_extend_i32_u(b)
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = 255
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = b + 528
	ac = Fn91(m, b+576, 1125352, 1063092, b+544)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if ac == z {
		goto p
	}
	C = 255
	if B&C != C {
		goto q
	}
	ad = m.G0
	d = ad - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1125376
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1125464
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn1631(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = 0
	at = *(*int64)(unsafe.Add(a, _consts[29]))
	if at == K {
		goto s
	}
	v = Z
t:
	f = v
	i = 4
	goto b
d:
	f = t
	i = u
	goto b
e:
	Y = 0
	K = *(*int64)(unsafe.Add(a, _consts[44]))
	if K != 0 {
		goto r
	}
	t = Y
	u = q
	goto d
f:
	X = 0
	J = *(*int64)(unsafe.Add(a, _consts[44]))
	if J == 0 {
		t = X
		u = h
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if J == as {
		goto u
	}
	s = 0
v:
	f = s
	i = 4
	goto b
u:
	s = 1125756
	goto v
s:
	v = 1125756
	goto t
g:
	w = i
	goto h
i:
	x = f
	goto j
w:
	I = 0
	l = 512
	n = 1125772
	ar = m.G0
	c = ar - 32
	m.G0 = c
	if uint32(l) < uint32(e) {
		goto x
	}
	k = base.I64_extend_i32_u(int32(1)) << 32
	if uint32(I) <= uint32(e) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+8)
	Fn92(m, 1048753, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 592
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if 512 < uint32(e) {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	m.T0[ao].(func(*base.Module, int32, int32, int32, int32))(m, b+544, am, b+16, e)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	if ap != 3 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+548))
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.T0[aq].(func(*base.Module, int32))(m, H)
	a = m.M
	goto a
m:
	Fn92(m, 1128184, 111, 1128240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = o
	goto o
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if E == 255 {
		goto c
	}
	if E != 3 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.T0[ag].(func(*base.Module, int32))(m, F)
	a = m.M
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+36)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = T
	m.T0[ai].(func(*base.Module, int32, int32, int32, int32))(m, b+576, aj, 1063092, b+544)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+576)))
	if ak != 3 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+580))
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.T0[al].(func(*base.Module, int32))(m, G)
	a = m.M
	goto a
p:
	if B&255 != 3 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+580))
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.T0[af].(func(*base.Module, int32))(m, D)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	U = base.I64_extend_i32_u(int32(1)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U | base.I64_extend_i32_u(c+8)
	Fn92(m, 1049228, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, b, n, c, d, e, f, o, p, q, r, g, s, t, u int32
	var h, v, i, w, x, y, j, z, A int32
	var B int64
	_ = k
	k = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G0
	c = n - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	if d != e {
		m.G0 = c + 16
		B = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = B
		f = *(*int32)(unsafe.Add(a, _consts[46]))
		if 2 < uint32(f) {
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + -8
			Fn1619(m, b+12, b+28)
			a = m.M
		} else {
			Fn1619(m, b+12, 0)
			a = m.M
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		switch p {
		case 0:
			q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
			Fn1626(m, b+12, l1, q, 0)
			a = m.M
			r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
			if r != 3 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)+16))
				s = *(*int32)(unsafe.Add(a, uint32(g)+12))
				m.T0[s].(func(*base.Module, int32))(m, g)
				a = m.M
			}
		case 1:
			t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
			Fn1626(m, b+12, l1, t, 1)
			a = m.M
			u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
			if u != 3 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+16))
				v = *(*int32)(unsafe.Add(a, uint32(h)+12))
				m.T0[v].(func(*base.Module, int32))(m, h)
				a = m.M
			}
		case 2:
			i = 0
			w = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
			*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(i)
			if w == i {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(l2)+36))
				m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, b+12, l1, 1125832, 157)
				a = m.M
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
				if y != 3 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(b)+16))
					z = *(*int32)(unsafe.Add(a, uint32(j)+12))
					m.T0[z].(func(*base.Module, int32))(m, j)
					a = m.M
				}
			}
		default:
		}
		A = 0
		*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(A)
		m.G0 = b + 32
		return
	}
	Fn1598(m, 0, c+15, 1063164, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1625(m *base.Module) int32 {
	a := m.M
	var g, h, c, d, e, i, b, f int32
	_ = g
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	if d != e {
		m.G0 = c + 16
		return 1136656
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 15
	f = 1125320
	Fn77(m, 0, b+8, f, b+12, f, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1627(m *base.Module) {
	a := m.M
	var d, b, e, c, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn1628(m, b+4, b+15, 1125968, 133)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if e != 3 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
	}
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, e, j, c, k, f, l int32
	var n, o int64
	g = m.G0
	b = g - 16
	m.G0 = b
	h = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	i = Fn91(m, b, 1125552, l2, l3)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 0 {
		goto b
	}
	e = 255
	if d&e != e {
		goto c
	}
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 173
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1125376
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1125464
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn1631(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto a
b:
	if d&255 != 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.T0[l].(func(*base.Module, int32))(m, f)
	a = m.M
	goto a
}
func Fn1631(m *base.Module, l0 int32) {
	b := m.M
	var c, a int32
	var d int64
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+4)) = d
	Fn1608(m, a+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1642(m *base.Module) int32 {
	a := m.M
	var E, F, b, i, G, H, I, J, j, k, c, l, K, L, n, o int32
	var N, O, p, P, q, Q, r, R, S, T, U, s, t, d, u, V int32
	var W, v, w, X, Y, x, Z, y, aa, ab, ac, g, ad, z, ae, af int32
	var ag, A, ah, e, ai, f, B, aj, ak, al, h, am, C, an, D int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = H, J, N, S, U, X, ab, ac, af, ai, ak, al, an
	E = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	if G == 1137776 {
		goto d
	}
	H = Fn1824(m, 1137776)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	if I != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1136704
e:
	J = Fn1839(m, 1137216)
	a = m.M
	if i != 0 {
		goto f
	}
	j = 598
g:
	k = *(*int32)(unsafe.Add(a, _consts[51]))
	c = k
h:
	l = c << 2
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	if K != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52]))) = j
	L = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = c
	o = L
j:
	N = Fn1836(m, 1137216)
	a = m.M
	if o == 0 {
		goto k
	}
	Fn1628(m, b+4, b+15, 1128103, 95)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O != 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[P].(func(*base.Module, int32))(m, p)
	a = m.M
a:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		e = q
		goto b
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[49]))
	if R == 1137776 {
		goto l
	}
	S = Fn1824(m, 1137776)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	if T != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = 1136704
m:
	U = Fn1839(m, 1137216)
	a = m.M
	if r != 0 {
		goto n
	}
	s = 598
o:
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	d = t
p:
	u = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if V != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = s
	W = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	w = W
r:
	X = Fn1836(m, 1137216)
	a = m.M
	if w == 0 {
		goto s
	}
	Fn1628(m, b+4, b+15, 1128103, 95)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y != 3 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = i
	goto g
t:
	o = 6
	goto j
i:
	n = (c + 1) & 127
	if n != k {
		c = n
		goto h
	}
	goto t
c:
	m.G0 = b + 16
	return D
b:
	ai = 0
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	if f != 0 {
		goto u
	}
	B = e
v:
	*(*int32)(unsafe.Add(a, _consts[53])) = B
	if f != 0 {
		goto w
	}
	D = e
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	if aa == 1137776 {
		goto x
	}
	ab = Fn1824(m, 1137776)
	a = m.M
x:
	ac = Fn1839(m, 1137216)
	a = m.M
	Fn1825(m)
	a = m.M
	g = 1137776
y:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(ad+0))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != 1137776 {
		g = z
		goto y
	}
	Fn1825(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = ae
	af = Fn1836(m, 1137216)
	a = m.M
	if y != 0 {
		e = y
		goto b
	}
	Fn1628(m, b+4, b+15, 1126356, 155)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag != 3 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.T0[ah].(func(*base.Module, int32))(m, A)
	a = m.M
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = r
	goto o
z:
	w = 6
	goto r
q:
	v = (d + 1) & 127
	if v != t {
		d = v
		goto p
	}
	goto z
u:
	B = f
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	if aj == 1137776 {
		goto A
	}
	ak = Fn1824(m, 1137776)
	a = m.M
A:
	al = Fn1839(m, 1137216)
	a = m.M
	Fn1825(m)
	a = m.M
	h = 1137776
B:
	am = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(am+e<<2))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C != 1137776 {
		h = C
		goto B
	}
	Fn1825(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[52]))) = 0
	an = Fn1836(m, 1137216)
	a = m.M
	D = f
	goto c
}
func Fn1643(m *base.Module) {
	a := m.M
	var d, b, e, c, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	Fn1628(m, b+4, b+15, 1128049, 109)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if e != 3 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.T0[f].(func(*base.Module, int32))(m, c)
		a = m.M
	}
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1644(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch c {
	default:
		b = l0
	case 1:
		goto a
	case 2:
		goto b
	}
c:
	return b
b:
	b = 0
	goto c
a:
	Fn1645(m, l0, 522)
	a = m.M
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	return l0
}
func Fn1645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, h, F, i, j, G, H, I, k, J, K, L, N int32
	var O, l, n, o, P, Q, c, p, R, q, r, s, f, t, g, S int32
	var T, U, V, u, v, W, X, w, x, Y, Z, d, aa, y, ab, e int32
	var ac, ad, z, A, ae, af, B, ag int32
	_, _, _, _, _, _ = E, H, K, O, X, ac
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D != 0 {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = -1
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	if h != 0 {
		i = h
		goto c
	}
	F = Fn1642(m)
	a = m.M
	i = F
c:
	j = 1
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	if G == 1137776 {
		goto d
	}
	H = Fn1824(m, 1137776)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, _consts[50]))
	k = I + i<<2
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	K = 38
	L = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	N = L | 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(N)
e:
	O = 0
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	if l != n {
		e = n
		goto a
	}
	o = b + 8
	P = 1136368
	Q = m.G0
	c = Q - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	q = 1
	r = p << (uint(q) % 32)
	s = l + q
	if uint32(s) < uint32(r) {
		goto f
	}
	f = s
g:
	t = 4
	if uint32(t) < uint32(f) {
		goto h
	}
	g = t
i:
	Fn1653(m, c+4, p, R, g)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = T
	v = U
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	m.G0 = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != -1 {
		goto l
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	x = *(*int32)(unsafe.Add(a, _consts[56]))
	if w != x {
		e = w
		goto a
	}
	Y = 1136368
	Z = m.G0
	d = Z - 16
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn1652(m, d+8, Y, aa)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27(m, y, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1627(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1628(m, b+20, b+31, 1127964, 171)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if af != 3 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[ag].(func(*base.Module, int32))(m, B)
	a = m.M
n:
	Fn1669(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[58]))
	z = ad + e<<3
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(z))) = l0
	A = 1
	*(*int32)(unsafe.Add(a, _consts[57])) = e + A
	ae = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ae + A
	m.G0 = b + 32
	return
f:
	f = r
	goto g
h:
	g = f
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = g
	*(*int32)(unsafe.Add(a, _consts[58])) = V
	u = P
	v = -1
	goto k
o:
	e = x
	goto a
m:
	m.G0 = d + 16
	goto o
}
func Fn1651(m *base.Module, l0 int32) {
	a := m.M
	var q, h, c, i, d, r, b, s, j, k, l, e, n, f, t, u int32
	var v, w, o, p, g, x int32
	q = m.G0
	h = 16
	c = q - h
	m.G0 = c
	i = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = m.G0
	b = r - h
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 1
	k = d << (uint(j) % 32)
	l = d + j
	if uint32(l) < uint32(k) {
		e = k
	} else {
		e = l
	}
	n = 4
	if uint32(n) < uint32(e) {
		f = e
	} else {
		f = n
	}
	Fn1653(m, b+4, d, s, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		w = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
		o = l0
		p = -1
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		v = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = u
		p = v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	m.G0 = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == -1 {
		m.G0 = c + 16
		return
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		Fn35(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn34(m, g, x)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1665(m *base.Module) int32 {
	a := m.M
	var y, b, l, z, n, f, A, o, B, p, q, r, C, s, t, u int32
	var g, D, h, i, j, c, d, E, e, v, w, x, k int32
	_ = E
	y = m.G0
	b = y - 16
	m.G0 = b
	l = 3
	z = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	n = z + -1
	if uint32(n&255) < uint32(l) {
		k = n
		goto b
	}
	Fn1666(m, b+4, 1126696, 14)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != -1 {
		goto e
	}
	c = l
	d = 2
a:
	E = 0
	e = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if e != 0 {
		goto f
	}
	v = c
g:
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(v)
	if e == 0 {
		k = d
		goto b
	}
	w = -1
	if uint32(e) < 4 {
		goto h
	}
	x = w
i:
	k = x
b:
	m.G0 = b + 16
	return k
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch A + -1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
c:
	u = 1
	g = 0
	if f == g {
		c = u
		d = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = u
	i = g
	j = D
d:
	Fn1868(m, j)
	a = m.M
	c = h
	d = i
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != 1819047270 {
		goto c
	}
	s = 2
	t = 1
	if f != 0 {
		h = s
		i = t
		j = r
		goto d
	}
	c = s
	d = t
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 48 {
		goto c
	}
	p = 3
	q = 2
	if f != 0 {
		h = p
		i = q
		j = o
		goto d
	}
	c = p
	d = q
	goto a
f:
	v = e
	goto g
h:
	x = e + w
	goto i
}
func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, b, L, N, o, p, ar, O, P, as, at, au, av, aw, ax, ay int32
	var h, az, f, Q, aA, z, A, g, q, B, aB, aC, aD, R, aE, S int32
	var T, r, U, V, W, X, Y, C, s, Z, t, aF, aa, d, j, ab int32
	var u, D, aG, aH, E, ac, F, G, aI, ad, aJ, ae, k, c, aK, v int32
	var aL, w, aM, af, x, aN, H, i, ag, ah, ai, aj, I, ak, al, am int32
	var J, an, ao, aO, l, e, y, K, n, aP, ap, aQ int32
	var aR, aS, aT int64
	aq = m.G0
	b = aq - 400
	m.G0 = b
	if 383 < uint32(l2) {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	base.MemoryCopy(m, b+16, l1, l2)
m:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+l2))) = uint8(L)
	if uint32(l2) < 7 {
		goto n
	}
	N = (b + 19) & -4
	if N == b+16 {
		goto o
	}
	o = N - (b + 16)
	p = 0
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+p))))
	if ar == 0 {
		d = p
		goto b
	}
	O = p + 1
	if o != O {
		p = O
		goto p
	}
	P = l2 + -7
	if uint32(P) < uint32(o) {
		s = o
		goto g
	}
	S = o
	T = P
q:
	r = S
r:
	U = 16843008
	V = b + 16 + r
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(V+4)))
	Y = -2139062144
	if (U-W|W)&(U-X|X)&Y != Y {
		s = r
		goto g
	}
	C = r + 8
	if uint32(C) <= uint32(T) {
		r = C
		goto r
	}
	s = C
g:
	Z = l2 + 1
	if Z == s {
		goto a
	}
	t = s
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+t))))
	if aF != 0 {
		goto t
	}
	d = t
b:
	if d == l2 {
		goto u
	}
a:
	aS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	n = -2
f:
	if n == -2 {
		goto v
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
w:
	m.G0 = b + 400
	return
x:
	Fn34(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = b + 16
	Fn1815(m)
	a = m.M
	ab = Fn1849(m, j, 61)
	a = m.M
	if ab != j {
		goto y
	}
	c = 0
z:
	if c != 0 {
		goto A
	}
	n = -1
	goto f
o:
	S = 0
	T = l2 + -7
	goto q
l:
	h = b + 4
	az = m.G0
	f = az - 16
	m.G0 = f
	Fn44(m, f, l1, l2)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q != -1 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = Fn1817(m, z)
	a = m.M
	if A == 0 {
		goto C
	}
	g = Fn1857(m, A)
	a = m.M
	if g != 0 {
		goto D
	}
	B = 1
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = g
E:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
	if aA != 0 {
		R = z
		goto i
	}
j:
	m.G0 = f + 16
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = aE
	goto f
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if as == 0 {
		d = L
		goto b
	}
	if l2 == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if at == 0 {
		d = 1
		goto b
	}
	if l2 == 1 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if au == 0 {
		d = 2
		goto b
	}
	if l2 == 2 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if av == 0 {
		d = 3
		goto b
	}
	if l2 == 3 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aw == 0 {
		d = 4
		goto b
	}
	if l2 == 4 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if ax == 0 {
		d = 5
		goto b
	}
	if l2 == 5 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if ay&255 != 0 {
		goto a
	}
	d = 6
	goto b
F:
	Fn27(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1867(m, R)
	a = m.M
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = -2
	aC = 0
	aR = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aR
	if Q == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = aD
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto E
D:
	q = Fn1864(m, g)
	a = m.M
	if q == 0 {
		goto F
	}
	if g == 0 {
		B = q
		goto h
	}
	base.MemoryCopy(m, q, A, g)
	B = q
	goto h
t:
	aa = t + 1
	if Z != aa {
		t = aa
		goto s
	}
	goto a
A:
	if c&3 == 0 {
		i = c
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aK != 0 {
		goto G
	}
	e = c - c
H:
	if e != 0 {
		goto I
	}
	K = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	n = e
	goto f
y:
	u = 0
	D = ab - j
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	if aG != 0 {
		k = u
		goto e
	}
	aH = 0
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	if E == aH {
		k = u
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if ac == 0 {
		k = u
		goto e
	}
	F = ac
	G = E + 4
J:
	aI = Fn1858(m, j, F, D)
	a = m.M
	if aI != 0 {
		goto K
	}
	ad = F + D
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aJ == 61 {
		goto L
	}
K:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if ae != 0 {
		F = ae
		G = G + 4
		goto J
	}
	k = u
e:
	c = k
	goto z
L:
	k = ad + 1
	goto e
I:
	y = Fn1865(m, e)
	a = m.M
	if y == 0 {
		goto x
	}
	if e == 0 {
		K = y
		goto k
	}
	base.MemoryCopy(m, y, c, e)
	K = y
	goto k
d:
	e = l - c
	goto H
c:
	ag = i + -5
	ah = i + -4
M:
	ai = 4
	aj = ag + ai
	I = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = I
		goto M
	}
	am = aj
	J = I
N:
	an = 1
	ao = am + an
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aO != 0 {
		am = ao
		J = J + an
		goto N
	}
	l = ao
	goto d
G:
	v = c + 1
	if v&3 == 0 {
		i = v
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aL == 0 {
		l = v
		goto d
	}
	w = c + 2
	if w&3 == 0 {
		i = w
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aM == 0 {
		l = w
		goto d
	}
	af = 3
	x = c + af
	if x&af == 0 {
		i = x
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aN == 0 {
		l = x
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		l = H
		goto d
	}
	i = H
	goto c
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aP != 3 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.T0[aQ].(func(*base.Module, int32))(m, ap)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto w
}
func Fn1670(m *base.Module, l0 int32) {
	a := m.M
	var ag, b, ah, B, ai, aj, d, C, ak, D, j, al, E, am, F, G int32
	var H, an, I, J, K, p, ao, q, r, s, f, g, ap, h, L, N int32
	var O, t, u, aq, P, ar, as, Q, R, at, v, S, au, T, av, aw int32
	var U, w, ax, x, y, ay, c, V, W, X, az, k, Y, aA, z, Z int32
	var aB, aC, aa, A, aD, ab, ac, l, n, aE, o, ad, e, aF, aG, ae int32
	var aH, i, af int32
	var aI int64
	_ = ap
	ag = m.G0
	b = ag - 64
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if ah != 0 {
		u = 255
		goto d
	}
	B = 1
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(B) < uint32(ai) {
		u = B
		goto d
	}
	aj = m.G0
	d = aj - 16
	m.G0 = d
	C = 3
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	D = ak + -1
	if uint32(D&255) < uint32(C) {
		t = D
		goto e
	}
	Fn1666(m, d+4, 1126696, 14)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != -1 {
		goto k
	}
	f = C
	g = 2
a:
	ap = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if h != 0 {
		goto l
	}
	L = f
m:
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(L)
	if h == 0 {
		t = g
		goto e
	}
	N = -1
	if uint32(h) < 4 {
		goto n
	}
	O = N
o:
	t = O
e:
	m.G0 = d + 16
	u = t
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(u)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	P = 16
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1671(m, b+P, ar, as)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	Q = b + 8
	R = 0
	at = m.G0
	v = at - P
	m.G0 = v
	S = 0
	au = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if au != 0 {
		goto p
	}
	x = S
	y = 0
f:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	m.G0 = v + 16
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay&1 != 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto r
	}
q:
	Fn1624(m, b+40, b+63, 1127200)
	a = m.M
b:
	m.G0 = b + 64
	return
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch al + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
g:
	K = 1
	p = 0
	if j == p {
		f = K
		g = p
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = K
	r = p
	s = ao
h:
	Fn1867(m, s)
	a = m.M
	f = q
	g = r
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if an != 1819047270 {
		goto g
	}
	I = 2
	J = 1
	if j != 0 {
		q = I
		r = J
		s = H
		goto h
	}
	f = I
	g = J
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if am != 48 {
		goto g
	}
	F = 3
	G = 2
	if j != 0 {
		q = F
		r = G
		s = E
		goto h
	}
	f = F
	g = G
	goto a
l:
	L = h
	goto m
n:
	O = h + N
	goto o
p:
	T = 0
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if aw == T {
		w = 1136344
		goto u
	}
	U = Fn1644(m, 1136344)
	a = m.M
	if U == 0 {
		goto v
	}
	w = U
u:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	x = ax
	y = T
	goto f
v:
	x = S
	y = 1
	goto f
w:
	aH = m.G0
	i = aH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1063164
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 52
	af = 1125320
	Fn77(m, 0, i+8, af, i+12, af, 1126710, 65, 1126744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(V)
	if V == W {
		goto w
	}
	Fn1624(m, b+40, c+12, 1127240)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	az = m.G0
	k = az - 16
	m.G0 = k
	if c != 0 {
		z = X
		goto i
	}
	Y = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if aA != 0 {
		z = Y
		goto i
	}
	l = Y
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.G0 = k + 16
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE&1 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	if o == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + -1
	if ad != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+56)))
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	Fn1867(m, aG)
	a = m.M
x:
	if e == -1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae + -1
	if ae != 1 {
		goto j
	}
	Fn1867(m, e)
	a = m.M
j:
	goto b
i:
	Z = 0
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if aC == Z {
		A = 1136344
		goto y
	}
	aa = Fn1644(m, 1136344)
	a = m.M
	if aa == 0 {
		goto z
	}
	A = aa
y:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	l = aD
	n = Z
	goto c
z:
	if c == 0 {
		l = z
		n = 1
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + -1
	ac = 1
	if ab != ac {
		goto A
	}
	Fn1615(m, k+12)
	a = m.M
A:
	l = z
	n = ac
	goto c
}
func Fn1672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, j, s, f, k, t, u, g, v, w, l, h, i, x, n int32
	var o, p, b, y, z, q, d, e int32
	r = m.G0
	c = r - 16
	m.G0 = c
	if l1 != 0 {
		f = 0
		goto c
	}
	j = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if s != 0 {
		f = j
		goto c
	}
	d = j
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 16
	return
c:
	k = 0
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if u == k {
		i = 1136344
		goto d
	}
	g = 1136344
	v = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	switch v {
	default:
		l = g
	case 1:
		goto e
	case 2:
		goto f
	}
g:
	h = l
h:
	if h == 0 {
		goto i
	}
	i = h
d:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	d = x
	e = k
	goto a
i:
	if l1 != 0 {
		goto j
	}
	d = f
	e = 1
	goto a
f:
	l = 0
	goto g
e:
	Fn1645(m, g, 522)
	a = m.M
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(w)
	h = g
	goto h
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + -1
	o = 1
	if n != o {
		goto b
	}
	p = 12
	b = *(*int32)(unsafe.Add(a, uint32(c+p)))
	y = *(*int32)(unsafe.Add(a, uint32(b+p)))
	if y == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Fn1867(m, z)
	a = m.M
k:
	if b == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + -1
	if q != 1 {
		goto b
	}
	Fn1867(m, b)
	a = m.M
b:
	d = f
	e = o
	goto a
}
func Fn1865(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, at, bQ, bR, bS, bT, bU, bV, eR, bW, aL, k, bX, bY, bZ, b0 int32
	var b1, eS, eT, b2, A, P, o, b3, au, av, b4, b5, ac, b6, aw, aM int32
	var b7, eU, B, b8, b9, ad, ca, ae, aN, cb, aO, aP, cc, aQ, cd, ax int32
	var ce, eV, aR, eW, eX, aS, aT, eY, aU, u, g, cf, cg, ay, eZ, az int32
	var e0, ch, ci, af, aA, cj, ck, cl, cm, cn, C, ag, aV, ah, co, cp int32
	var cq, p, e1, D, cr, cs, ai, ct, cu, cv, cw, cx, E, aW, aX, aY int32
	var cy, e2, aZ, a0, a1, a2, a3, cz, a4, a5, a6, a7, a8, cA, cB, e3 int32
	var a9, ba, cC, cD, cE, aj, ak, cF, e4, aB, e5, cG, e6, bb, bc, bd int32
	var j, h, e7, al, aC, cH, cI, cJ, cK, cL, F, am, be, an, cM, cN int32
	var d, ao, Q, aD, cO, cP, e8, cQ, cR, cS, e9, bf, cT, cU, fa, fb int32
	var fc, fd, bg, cV, bh, cW, cX, cY, cZ, z, fe, c0, c1, c2, ff, fg int32
	var R, c3, fh, c4, S, fi, c5, c6, x, fj, c7, c8, c9, da, db, dc int32
	var aE, G, dd, de, df, T, fk, fl, U, H, fm, dg, V, dh, di, dj int32
	var bi, aF, dk, dl, fn, fo, fp, dm, dn, do, W, bj, dp, l, f, fq int32
	var fr, bk, fs, ft, c, X, dq, dr, ds, fu, dt, fv, fw, n, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, fx, fy, fz, dD, dE, fA, fB, dF, dG int32
	var fC, fD, I, bl, dH, fE, aG, dI, fF, aH, fG, dJ, dK, dL, dM, dN int32
	var dO, v, fH, fI, bm, dP, fJ, y, bn, dQ, dR, dS, fK, bo, dT, dU int32
	var Y, bp, dV, dW, dX, fL, bq, J, fM, dY, dZ, d0, br, bs, bt, bu int32
	var d1, fN, bv, d2, d3, fO, fP, d4, d5, bw, i, b, aI, fQ, fR, fS int32
	var d6, fT, fU, fV, aJ, ap, d7, K, bx, fW, fX, aq, d8, d9, ea, eb int32
	var ec, L, ar, by, as, ed, ee, q, ef, eg, fY, fZ, f0, f1, bz, bA int32
	var eh, f2, r, ei, ej, bB, ek, el, em, f3, bC, en, eo, Z, bD, ep int32
	var eq, er, f4, bE, N, f5, es, et, eu, s, ev, ew, f6, ex, f7, bF int32
	var bG, aa, ey, ez, f8, e, bH, eA, eB, eC, f9, bI, eD, eE, ab, bJ int32
	var eF, eG, ga, O, bK, gb, eH, eI, eJ, t, eK, eL, gc, gd, bL, bM int32
	var eM, eN, ge, bN, bO, eO, aK, eP, gf, bP, gg, w int32
	var gh, gi int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eR, eS, eW, e0, e5, e9, fa, fo, fq, fx, fA, fN, fR, fU, fW, fZ
	_ = gg
	eQ = m.G0
	at = eQ - 16
	m.G0 = at
	bQ = *(*int32)(unsafe.Add(a, _consts[62]))
	if bQ != 0 {
		A = bQ
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, _consts[63]))
	if bR != 0 {
		bV = bR
		goto M
	}
	bS = 0
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[64])) = bT
	*(*int64)(unsafe.Add(a, _consts[65])) = -1
	*(*int32)(unsafe.Add(a, _consts[66])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[63])) = bU
	*(*int32)(unsafe.Add(a, _consts[67])) = bS
	*(*int32)(unsafe.Add(a, _consts[68])) = bS
	bV = bU
M:
	eR = 0
	bW = 1138448
	*(*int32)(unsafe.Add(a, _consts[69])) = bW
	*(*int32)(unsafe.Add(a, _consts[70])) = bW
	*(*int32)(unsafe.Add(a, _consts[71])) = bV
	*(*int32)(unsafe.Add(a, _consts[72])) = -1
	aL = 41200
	*(*int32)(unsafe.Add(a, _consts[73])) = aL
	*(*int32)(unsafe.Add(a, _consts[74])) = aL
	*(*int32)(unsafe.Add(a, _consts[75])) = aL
	k = -256
N:
	bX = k + 1138252
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))) = bX
	bY = k + 1138244
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = bY
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = bY
	bZ = k + 1138260
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))) = bX
	b0 = k + 1138268
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83]))) = b0
	b1 = k + 32
	if b1 != 0 {
		k = b1
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 56
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = eT
	b2 = 1138456
	*(*int32)(unsafe.Add(a, _consts[62])) = b2
	*(*int32)(unsafe.Add(a, _consts[87])) = 41136
	*(*int32)(unsafe.Add(a, _consts[88])) = 41137
	A = b2
L:
	if 236 < uint32(l0) {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(l0) < 11 {
		goto P
	}
	o = (l0 + 19) & 496
Q:
	b3 = 3
	au = int32(uint32(o) >> (uint(b3) % 32))
	av = int32(uint32(P) >> (uint(au) % 32))
	if av&b3 == 0 {
		goto R
	}
	b4 = 1
	b5 = av&b4 | au ^ b4
	ac = b5 << 3
	b6 = ac + 1137988
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	aM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b6 != aM {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = P & base.I32_rotl(int32(-2), b5)
T:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b7 = aw + ac
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eU | 1
	w = aw + 8
a:
	m.G0 = at + 16
	return w
l:
	if af == 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eL = eK << 2
	gc = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[77])))
	if g != gc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[77]))) = t
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aS & base.I32_rotl(int32(-2), eK)
h:
	if 15 < uint32(u) {
		goto V
	}
	eM = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = eM | 3
	eN = g + eM
	ge = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ge | 1
W:
	w = g + 8
	goto a
m:
	if al == 0 {
		aa = D
		goto i
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ew = ev << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[77])))
	if h != f6 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[77]))) = s
	if s != 0 {
		goto p
	}
	ex = D & base.I32_rotl(int32(-2), ev)
	*(*int32)(unsafe.Add(a, _consts[91])) = ex
	aa = ex
i:
	if 15 < uint32(j) {
		goto Y
	}
	ey = j | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ey | 3
	ez = h + ey
	f8 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = f8 | 1
j:
	w = h + 8
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	fP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fP + l
	d4 = -8
	d5 = 15
	bw = f + (d4-f)&d5
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = d | 3
	i = bl + (d4-bl)&d5
	b = bw + d
	aI = i - b
	fQ = *(*int32)(unsafe.Add(a, _consts[62]))
	if i != fQ {
		goto aa
	}
	fR = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	fS = *(*int32)(unsafe.Add(a, _consts[87]))
	d6 = fS + aI
	*(*int32)(unsafe.Add(a, _consts[87])) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6 | 1
g:
	w = bw + 8
	goto a
d:
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	w = fO
	goto a
e:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[75]))
	bk = fr + l
	*(*int32)(unsafe.Add(a, _consts[75])) = bk
	fs = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(bk) <= uint32(fs) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = bk
ab:
	ft = 0
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	if c == ft {
		goto ac
	}
	X = 1138396
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(X)))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if f == dq+dr {
		goto ae
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if ds != 0 {
		X = ds
		goto ad
	}
n:
	fD = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(fD) <= uint32(f) {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = f
af:
	I = 1138396
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if bl == f+l {
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if dH != 0 {
		I = dH
		goto ag
	}
ai:
	aG = 1138396
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(c) < uint32(dI) {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = dI + fF
	if uint32(c) < uint32(aH) {
		goto al
	}
ak:
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aG = fG
	goto aj
q:
	if 2147483646 < uint32(z) {
		goto d
	}
	if z != 0 {
		goto am
	}
	W = base.MemorySize(m) * 65536
r:
	bj = base.MemorySize(m) * 65536
	if W == -1 {
		goto d
	}
	if bj == -1 {
		goto d
	}
	if uint32(bj) <= uint32(W) {
		goto d
	}
	dp = bj - W
	if uint32(dp) <= uint32(d+56) {
		goto d
	}
	l = dp
	f = W
	goto e
b:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = fp | 4
	goto q
an:
	if T != -1 {
		l = G
		f = T
		goto e
	}
	goto b
ao:
	s = 0
	goto m
ap:
	t = 0
	goto l
c:
	ao = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(ao) < uint32(d) {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
	aD = ao - d
	if uint32(aD) < 16 {
		goto ar
	}
	cO = Q + d
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aD | 1
	*(*int32)(unsafe.Add(a, uint32(Q+ao))) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d | 3
	cR = aD
	cS = cO
as:
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = cR
	*(*int32)(unsafe.Add(a, _consts[94])) = cS
	w = Q + 8
	goto a
O:
	if 4294967231 < uint32(l0) {
		d = -1
		goto c
	}
	cq = l0 + 19
	p = cq & -16
	e1 = 0
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	if D == e1 {
		d = p
		goto c
	}
	if 16777196 < uint32(l0) {
		ai = 31
		goto at
	}
	cr = base.I32_clz(int32(uint32(cq) >> 8))
	cs = 1
	ai = int32(uint32(p)>>(uint(38-cr)%32))&cs - cr<<(uint(cs)%32) + 62
at:
	ct = 0 - p
	cu = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[77])))
	if cu != 0 {
		goto au
	}
	cv = 0
	a5 = cv
	a6 = ct
	a7 = cv
av:
	if a5|a7 != 0 {
		a9 = a5
		ba = a7
		goto aw
	}
	a8 = 0
	cA = int32(2) << (uint(ai) % 32)
	cB = int32(int64(cA)|int64(a8-cA)) & D
	if cB == a8 {
		d = p
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cB)<<2)+uint32(_consts[77])))
	a9 = e3
	ba = a8
aw:
	if a9 == 0 {
		j = a6
		h = ba
		goto ax
	}
	cC = a9
	cD = a6
	cE = ba
ay:
	aj = cC
	ak = cD
	cF = cE
az:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aB = e4&-8 - p
	e5 = base.B2i32(uint32(aB) < uint32(ak))
	cG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if cG != 0 {
		bb = cG
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bb = e6
aA:
	if uint32(aB) < uint32(ak) {
		goto aB
	}
	bc = ak
aC:
	if uint32(aB) < uint32(ak) {
		goto aD
	}
	bd = cF
aE:
	if bb != 0 {
		aj = bb
		ak = bc
		cF = bd
		goto az
	}
	j = bc
	h = bd
ax:
	if h == 0 {
		d = p
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(e7-p) <= uint32(j) {
		d = p
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aC == h {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cH
	s = aC
	goto m
R:
	B = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av == 0 {
		goto aG
	}
	b8 = int32(2) << (uint(au) % 32)
	b9 = base.I32_ctz(av << (uint(au) % 32) & int32(int64(b8)|int64(0-b8)))
	ad = b9 << 3
	ca = ad + 1137988
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if ca != aN {
		goto aH
	}
	cb = P & base.I32_rotl(int32(-2), b9)
	*(*int32)(unsafe.Add(a, _consts[89])) = cb
	aO = cb
aI:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = o | 3
	aP = ad - o
	*(*int32)(unsafe.Add(a, uint32(ae+ad))) = aP
	cc = ae + o
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = aP | 1
	if B == 0 {
		goto aJ
	}
	aQ = B & -8
	cd = aQ + 1137988
	ax = *(*int32)(unsafe.Add(a, _consts[94]))
	ce = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aO&ce != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(aO) | int64(ce))
	aR = cd
aL:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[90]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aR
aJ:
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = cc
	*(*int32)(unsafe.Add(a, _consts[93])) = aP
	w = ae + 8
	goto a
P:
	o = 16
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90]))) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = b6
	goto T
aG:
	eX = 0
	aS = *(*int32)(unsafe.Add(a, _consts[91]))
	if aS == eX {
		d = o
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aS)<<2)+uint32(_consts[77])))
	eY = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	u = eY&-8 - o
	g = aT
aM:
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if cf != 0 {
		ay = cf
		goto aN
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cg == 0 {
		goto aO
	}
	ay = cg
aN:
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = eZ&-8 - o
	e0 = base.B2i32(uint32(az) < uint32(u))
	if uint32(az) < uint32(u) {
		goto aP
	}
	ch = u
aQ:
	if uint32(az) < uint32(u) {
		goto aR
	}
	ci = g
aS:
	aU = ay
	u = ch
	g = ci
	goto aM
aH:
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ca
	aO = P
	goto aI
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[90])))
	aR = eV
	goto aL
aO:
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aA == g {
		goto aT
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = cj
	t = aA
	goto l
aP:
	ch = az
	goto aQ
aR:
	ci = ay
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ck == 0 {
		goto aU
	}
	cm = ck
	cn = g + 20
aV:
	ag = cm
	ah = cn
	C = ag
	aV = ah
s:
	co = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if co != 0 {
		ag = co
		ah = C + 20
		C = ag
		aV = ah
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if cp != 0 {
		ag = cp
		ah = C + 16
		C = ag
		aV = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	t = C
	goto l
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cl == 0 {
		goto ap
	}
	cm = cl
	cn = g + 16
	goto aV
au:
	cw = 0
	if ai == 31 {
		goto aW
	}
	cx = 25 - int32(uint32(ai)>>1)
aX:
	E = cu
	aW = cw
	aX = ct
	aY = p << (uint(cx) % 32)
	cy = 0
aY:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = e2&-8 - p
	if uint32(aX) <= uint32(aZ) {
		a0 = aX
		a1 = cy
		goto t
	}
	if aZ != 0 {
		a0 = aZ
		a1 = E
		goto t
	}
	cC = E
	cD = 0
	cE = E
	goto ay
aW:
	cx = cw
	goto aX
aZ:
	a5 = a4
	a6 = a0
	a7 = a1
	goto av
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aY)>>29)&4)+16))
	if a2 == a3 {
		goto a0
	}
	cz = a2
a1:
	if a2 != 0 {
		goto a2
	}
	a4 = aW
a3:
	if a3 != 0 {
		E = a3
		aW = a4
		aX = a0
		aY = aY << 1
		cy = a1
		goto aY
	}
	goto aZ
a0:
	cz = aW
	goto a1
a2:
	a4 = cz
	goto a3
aB:
	bc = aB
	goto aC
aD:
	bd = aj
	goto aE
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cI == 0 {
		goto a4
	}
	cK = cI
	cL = h + 20
a5:
	am = cK
	an = cL
	F = am
	be = an
u:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cM != 0 {
		am = cM
		an = F + 20
		F = am
		be = an
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if cN != 0 {
		am = cN
		an = F + 16
		F = am
		be = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	s = F
	goto m
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cJ == 0 {
		goto ao
	}
	cK = cJ
	cL = h + 16
	goto a5
aq:
	bf = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(bf) <= uint32(d) {
		goto a6
	}
	cT = A + d
	cU = bf - d
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cU | 1
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = cT
	*(*int32)(unsafe.Add(a, _consts[87])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao | 3
	cP = Q + ao
	e8 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = e8 | 1
	cQ = 0
	cR = cQ
	cS = cQ
	goto as
a6:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[63]))
	if fc == fb {
		goto a7
	}
	fd = *(*int32)(unsafe.Add(a, _consts[64]))
	bh = fd
a8:
	cW = 0
	cX = d + 71
	cY = bh + cX
	cZ = cW - bh
	z = cY & cZ
	if uint32(d) < uint32(z) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	w = cW
	goto a
a7:
	bg = 65536
	cV = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = bg
	*(*int64)(unsafe.Add(a, _consts[65])) = -1
	*(*int32)(unsafe.Add(a, _consts[66])) = bg
	*(*int32)(unsafe.Add(a, _consts[63])) = (at+12)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[67])) = cV
	*(*int32)(unsafe.Add(a, _consts[68])) = cV
	bh = bg
	goto a8
a9:
	fe = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[95]))
	if c0 == fe {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[75]))
	c2 = c1 + z
	if uint32(c2) <= uint32(c1) {
		goto ba
	}
	if uint32(c2) <= uint32(c0) {
		goto v
	}
ba:
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	w = ff
	goto a
v:
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if fg&4 != 0 {
		goto q
	}
	if A == 0 {
		goto bb
	}
	R = 1138396
bc:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(A) < uint32(c3) {
		goto bd
	}
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(A) < uint32(c3+fh) {
		goto be
	}
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c4 != 0 {
		R = c4
		goto bc
	}
bb:
	S = base.MemorySize(m) * 65536
	if S == -1 {
		goto b
	}
	fi = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[66]))
	c6 = c5 + -1
	if c6&S == fi {
		x = z
		goto bf
	}
	x = z - S + (c6+S)&(0-c5)
bf:
	if uint32(x) <= uint32(d) {
		goto b
	}
	if 2147483646 < uint32(x) {
		goto b
	}
	fj = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[95]))
	if c7 == fj {
		goto bg
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[75]))
	c9 = c8 + x
	if uint32(c9) <= uint32(c8) {
		goto b
	}
	if uint32(c7) < uint32(c9) {
		goto b
	}
bg:
	if x != 0 {
		goto bh
	}
	aE = base.MemorySize(m) * 65536
w:
	if aE != S {
		U = aE
		H = x
		goto x
	}
	l = x
	f = S
	goto e
x:
	if uint32(d+72) <= uint32(H) {
		goto y
	}
	if U == -1 {
		goto y
	}
	fm = 0
	dg = *(*int32)(unsafe.Add(a, _consts[64]))
	V = (cX - H + dg) & (fm - dg)
	if uint32(V) <= 2147483646 {
		goto bi
	}
	l = H
	f = U
	goto e
be:
	G = (cY - bf) & cZ
	if 2147483646 < uint32(G) {
		goto b
	}
	if G != 0 {
		goto bj
	}
	T = base.MemorySize(m) * 65536
z:
	fk = *(*int32)(unsafe.Add(a, uint32(R)))
	fl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if T == fk+fl {
		goto an
	}
	U = T
	H = G
	goto x
bh:
	da = 65536
	db = base.I32_div_u_s(x, da)
	if x-db*da != 0 {
		goto A
	}
	if x <= -1 {
		goto A
	}
	dc = base.MemoryGrow(m, db)
	a = m.M
	if dc != -1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	aE = -1
	goto w
A:
	Fn1793(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aE = dc * 65536
	goto w
bj:
	dd = 65536
	de = base.I32_div_u_s(G, dd)
	if G-de*dd != 0 {
		goto B
	}
	if G <= -1 {
		goto B
	}
	df = base.MemoryGrow(m, de)
	a = m.M
	if df != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	T = -1
	goto z
B:
	Fn1793(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	T = df * 65536
	goto z
y:
	if U != -1 {
		l = H
		f = U
		goto e
	}
	goto b
bi:
	if V != 0 {
		goto bm
	}
	bi = base.MemorySize(m) * 65536
C:
	if bi != -1 {
		l = V + H
		f = U
		goto e
	}
	aF = 0 - H
	if aF != 0 {
		goto bn
	}
D:
	goto b
bm:
	dh = 65536
	di = base.I32_div_u_s(V, dh)
	if V-di*dh != 0 {
		goto E
	}
	if V <= -1 {
		goto E
	}
	dj = base.MemoryGrow(m, di)
	a = m.M
	if dj != -1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	bi = -1
	goto C
E:
	Fn1793(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bi = dj * 65536
	goto C
bn:
	dk = 65536
	dl = base.I32_div_u_s(aF, dk)
	if aF-dl*dk != 0 {
		goto F
	}
	if aF <= -1 {
		goto F
	}
	fn = base.MemoryGrow(m, dl)
	a = m.M
	if fn != -1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	goto D
F:
	Fn1793(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	goto D
am:
	dm = 65536
	dn = base.I32_div_u_s(z, dm)
	if z-dn*dm != 0 {
		goto G
	}
	if z <= -1 {
		goto G
	}
	do = base.MemoryGrow(m, dn)
	a = m.M
	if do != -1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 48
	W = -1
	goto r
G:
	Fn1793(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	W = do * 65536
	goto r
k:
	d1 = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(d1) <= uint32(d) {
		goto d
	}
	fN = 0
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	d2 = bv + d
	d3 = d1 - d
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d3 | 1
	*(*int32)(unsafe.Add(a, _consts[87])) = d3
	*(*int32)(unsafe.Add(a, _consts[62])) = d2
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = d | 3
	w = bv + 8
	goto a
ae:
	if uint32(f) <= uint32(c) {
		goto n
	}
	if uint32(c) < uint32(dq) {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if fz&8 != 0 {
		goto n
	}
	dD = (-8 - c) & 15
	dE = c + dD
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[87]))
	dF = fB + l
	dG = dF - dD
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = dG | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fC = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fC
	*(*int32)(unsafe.Add(a, _consts[87])) = dG
	*(*int32)(unsafe.Add(a, _consts[62])) = dE
	*(*int32)(unsafe.Add(a, uint32(c+dF)+4)) = 56
	goto k
ac:
	fu = 0
	dt = *(*int32)(unsafe.Add(a, _consts[70]))
	if dt == fu {
		goto br
	}
	if uint32(dt) <= uint32(f) {
		goto bs
	}
br:
	*(*int32)(unsafe.Add(a, _consts[70])) = f
bs:
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	*(*int32)(unsafe.Add(a, _consts[72])) = -1
	fw = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[71])) = fw
	*(*int32)(unsafe.Add(a, _consts[96])) = fv
	n = -256
bt:
	du = n + 1138252
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = du
	dv = n + 1138244
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = dv
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = dv
	dw = n + 1138260
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = du
	dx = n + 1138268
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))) = dx
	dy = n + 32
	if dy != 0 {
		n = dy
		goto bt
	}
	dz = (-8 - f) & 15
	dA = f + dz
	dB = l + -56
	dC = dB - dz
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = dC | 1
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fy
	*(*int32)(unsafe.Add(a, _consts[87])) = dC
	*(*int32)(unsafe.Add(a, _consts[62])) = dA
	*(*int32)(unsafe.Add(a, uint32(f+dB)+4)) = 56
	goto k
ah:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+12)))
	if fE&8 == 0 {
		goto Z
	}
	goto ai
al:
	dJ = 15
	dK = (-8 - f) & dJ
	dL = f + dK
	dM = l + -56
	dN = dM - dK
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = dN | 1
	*(*int32)(unsafe.Add(a, uint32(f+dM)+4)) = 56
	dO = aH + (55-aH)&dJ + -63
	if uint32(dO) < uint32(c+16) {
		goto bu
	}
	v = dO
bv:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = fI
	*(*int32)(unsafe.Add(a, _consts[87])) = dN
	*(*int32)(unsafe.Add(a, _consts[62])) = dL
	gh = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gi
	*(*int32)(unsafe.Add(a, _consts[97])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	*(*int32)(unsafe.Add(a, _consts[69])) = f
	*(*int32)(unsafe.Add(a, _consts[96])) = fH
	bm = v + 36
bw:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 7
	dP = bm + 4
	if uint32(dP) < uint32(aH) {
		bm = dP
		goto bw
	}
	if v == c {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fJ & -2
	y = v - c
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y | 1
	if 255 < uint32(y) {
		goto bx
	}
	bn = y & 248
	dQ = bn + 1137988
	dR = *(*int32)(unsafe.Add(a, _consts[89]))
	dS = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dR&dS != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(dR) | int64(dS))
	bo = dQ
bz:
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90]))) = c
	br = bo
	bs = dQ
	bt = 12
	bu = 8
H:
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = br
	*(*int32)(unsafe.Add(a, uint32(c+bt))) = bs
	goto k
bu:
	v = c
	goto bv
bx:
	if 16777215 < uint32(y) {
		Y = 31
		goto bA
	}
	dT = base.I32_clz(int32(uint32(y) >> 8))
	dU = 1
	Y = int32(uint32(y)>>(uint(38-dT)%32))&dU | dT<<(uint(dU)%32) ^ 62
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bp = Y << 2
	dV = *(*int32)(unsafe.Add(a, _consts[91]))
	dW = int32(1) << (uint(Y) % 32)
	if dV&dW != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, _consts[91])) = int32(int64(dV) | int64(dW))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bp + 1138252
bC:
	br = c
	bs = c
	bt = 8
	bu = 12
	goto H
by:
	fK = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	bo = fK
	goto bz
bD:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d0
	br = J
	bs = 0
	bt = 24
	bu = 12
	goto H
bB:
	if Y == 31 {
		goto bE
	}
	dX = 25 - int32(uint32(Y)>>1)
bF:
	fL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[77])))
	bq = y << (uint(dX) % 32)
	J = fL
bG:
	fM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if fM&-8 == y {
		goto bD
	}
	dY = J + int32(uint32(bq)>>29)&4
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if dZ != 0 {
		bq = bq << 1
		J = dZ
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dY+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	goto bC
bE:
	dX = 0
	goto bF
aa:
	fT = *(*int32)(unsafe.Add(a, _consts[94]))
	if i == fT {
		fU = 0
		*(*int32)(unsafe.Add(a, _consts[94])) = b
		fV = *(*int32)(unsafe.Add(a, _consts[93]))
		aJ = fV + aI
		*(*int32)(unsafe.Add(a, _consts[93])) = aJ
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ | 1
		*(*int32)(unsafe.Add(a, uint32(b+aJ))) = aJ
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&3 != 1 {
		r = aI
		ei = ap
		ej = i
		goto bH
	}
	d7 = ap & -8
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(ap) {
		goto bI
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if K != bx {
		goto bJ
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fX & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
f:
	eh = i + d7
	f2 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	r = d7 + aI
	ei = f2
	ej = eh
bH:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ei & -2
	*(*int32)(unsafe.Add(a, uint32(b+r))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 1
	if 255 < uint32(r) {
		goto bK
	}
	bB = r & 248
	ek = bB + 1137988
	el = *(*int32)(unsafe.Add(a, _consts[89]))
	em = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if el&em != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(el) | int64(em))
	bC = ek
bM:
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[90]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	goto g
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if K == i {
		goto bN
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d8)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d8
	q = K
I:
	if aq == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eg = ef << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[77])))
	if i != fY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[77]))) = q
	if q != 0 {
		goto J
	}
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = f0 & base.I32_rotl(int32(-2), ef)
	goto f
bJ:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = K
	goto f
bN:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if d9 == 0 {
		goto bP
	}
	eb = d9
	ec = i + 20
bQ:
	ar = eb
	as = ec
	L = ar
	by = as
K:
	ed = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ed != 0 {
		ar = ed
		as = L + 20
		L = ar
		by = as
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ee != 0 {
		ar = ee
		as = L + 16
		L = ar
		by = as
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	q = L
	goto I
bR:
	q = 0
	goto I
bP:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ea == 0 {
		goto bR
	}
	eb = ea
	ec = i + 16
	goto bQ
J:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aq
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bz == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = q
bS:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bA == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = q
	goto f
bO:
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if f1 != i {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = q
bU:
	if q == 0 {
		goto f
	}
	goto J
bT:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = q
	goto bU
bK:
	if 16777215 < uint32(r) {
		Z = 31
		goto bV
	}
	en = base.I32_clz(int32(uint32(r) >> 8))
	eo = 1
	Z = int32(uint32(r)>>(uint(38-en)%32))&eo | en<<(uint(eo)%32) ^ 62
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bD = Z << 2
	ep = *(*int32)(unsafe.Add(a, _consts[91]))
	eq = int32(1) << (uint(Z) % 32)
	if ep&eq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[77]))) = b
	*(*int32)(unsafe.Add(a, _consts[91])) = int32(int64(ep) | int64(eq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bD + 1138252
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto g
bL:
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[90])))
	bC = f3
	goto bM
bW:
	if Z == 31 {
		goto bX
	}
	er = 25 - int32(uint32(Z)>>1)
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[77])))
	bE = r << (uint(er) % 32)
	N = f4
bZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if f5&-8 == r {
		goto b0
	}
	es = N + int32(uint32(bE)>>29)&4
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	if et != 0 {
		bE = bE << 1
		N = et
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(es+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto g
bX:
	er = 0
	goto bY
b0:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = al
	bF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bF == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = s
b1:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bG == 0 {
		aa = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+24)) = s
	aa = D
	goto i
X:
	f7 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if f7 != h {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = s
b3:
	if s == 0 {
		aa = D
		goto i
	}
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = s
	goto b3
Y:
	e = h + p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(e+j))) = j
	if 255 < uint32(j) {
		goto b4
	}
	bH = j & 248
	eA = bH + 1137988
	eB = *(*int32)(unsafe.Add(a, _consts[89]))
	eC = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eB&eC != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(eB) | int64(eC))
	bI = eA
b6:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[90]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	goto j
b4:
	if 16777215 < uint32(j) {
		ab = 31
		goto b7
	}
	eD = base.I32_clz(int32(uint32(j) >> 8))
	eE = 1
	ab = int32(uint32(j)>>(uint(38-eD)%32))&eE | eD<<(uint(eE)%32) ^ 62
b7:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bJ = ab << 2
	eF = int32(1) << (uint(ab) % 32)
	if aa&eF != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[77]))) = e
	*(*int32)(unsafe.Add(a, _consts[91])) = int32(int64(aa) | int64(eF))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ + 1138252
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	goto j
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[90])))
	bI = f9
	goto b6
b8:
	if ab == 31 {
		goto b9
	}
	eG = 25 - int32(uint32(ab)>>1)
ca:
	ga = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[77])))
	O = ga
	bK = j << (uint(eG) % 32)
cb:
	gb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gb&-8 == j {
		goto cc
	}
	eH = O + int32(uint32(bK)>>29)&4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	if eI != 0 {
		O = eI
		bK = bK << 1
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eH+16))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e
	goto j
b9:
	eG = 0
	goto ca
cc:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eJ
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = af
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bL == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = t
cd:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bM == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = t
	goto h
U:
	gd = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if gd != g {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = t
cf:
	if t == 0 {
		goto h
	}
	goto o
ce:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = t
	goto cf
V:
	bN = g + o
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(bN+u))) = u
	if B == 0 {
		goto cg
	}
	bO = B & -8
	eO = bO + 1137988
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	eP = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eP&P != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = int32(int64(eP) | int64(P))
	bP = eO
ci:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[90]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eO
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bP
cg:
	gg = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = bN
	*(*int32)(unsafe.Add(a, _consts[93])) = u
	goto W
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[90])))
	bP = gf
	goto ci
}
