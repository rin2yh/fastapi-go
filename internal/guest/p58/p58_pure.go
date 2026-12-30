//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, z, l, S, al, T, bk, am, bl, an, bm, n, ao, c, bn, bo int32
	var U, bp, V, o, bq, d, ap, aq, W, f, A, br, ar, as, at, au int32
	var B, X, C, bs, av, aw, ax, ay, D, Y, E, bt, az, aA, aB, aC int32
	var t, aD, aE, aF, bu, aG, p, bv, aH, bw, aI, q, bx, aJ, aK, Z int32
	var aL, F, aa, aM, aN, aO, aP, by, bz, aQ, ab, aR, aS, u, bA, bB int32
	var ac, bC, ad, r, bD, s, aT, aU, aV, aW, i, G, aX, aY, j, bE int32
	var aZ, bF, bG, bH, v, bI, H, ae, bJ, bK, a0, bL, g, bM, b, a1 int32
	var bN, I, af, ag, a2, J, a3, bO, bP, w, bQ, a4, a5, K, L, a6 int32
	var a7, N, bR, bS, a8, a9, bT, O, ah, e, P, bU, bV, bW, bX, ba int32
	var bb, bc, bd, be, bY, bZ, b0, b1, b2, b3, b4, h, Q, x, y, bf int32
	var bg, b5, b6, ai, aj, bh, bi, bj, k int32
	var R int64
	_, _, _, _, _, _, _, _ = bo, bp, bq, bv, bx, bB, bC, bD
	if l1 == 0 {
		goto t
	}
	ak = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < 1 {
		c = ak
		goto u
	}
	l = 0
	S = l1 + 8
	al = z
v:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	switch bk + -20 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	n = l + 1
b:
	ao = al + -1
	if ao != 0 {
		l = n
		S = S + 4
		al = ao
		goto v
	}
	c = n
u:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto y
	}
	bo = Fn4137(m)
	a = m.M
	d = 0
d:
	if d == 0 {
		k = ak
		goto a
	}
	if z < 1 {
		goto l
	}
	ap = 8
	aq = 0
	W = aq
	f = aq
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1+ap+W<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	switch br + -20 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+ap+f<<2))) = A
	t = f + 1
c:
	aD = W + 1
	if aD == z {
		goto l
	}
	W = aD
	f = t
	goto z
a:
	return k
l:
	if 1 <= c {
		goto C
	}
	u = 0
D:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(u) < 1073741825 {
		goto E
	}
	bB = Fn4137(m)
	a = m.M
	s = 0
e:
	if s == 0 {
		goto f
	}
	if c < 1 {
		goto f
	}
	aT = 8
	aU = d + aT
	aV = 0
	aW = l0 + 20
	i = aV
	G = aV
F:
	aX = i << 2
	aY = aU + aX
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if bE != 22 {
		ai = i
		aj = j
		goto g
	}
	aZ = i + 1
	if c <= aZ {
		x = i
		y = j
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aU+aZ<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 22 {
		x = i
		y = j
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	v = 0
	bI = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	if ae == bI {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2]))) = bK + -1
	g = ae
H:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = R
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 127
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(g+32))) = uint8(bM)
	b = g
I:
	if b == 0 {
		k = v
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bN == 22 {
		goto J
	}
	O = j
	ah = i
m:
	e = Fn3011(m, b)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if bU != 0 {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = 1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1]))) = b
L:
	if e == 0 {
		k = v
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	ba = Fn1567(m, bX, e)
	a = m.M
	if ba < 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if -1 < ba {
		goto M
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		k = v
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		k = v
		goto a
	}
	Fn2144(m, e)
	a = m.M
	return 0
t:
	aE = 0
	aF = l0 + 20
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = 12
	p = Fn4698(m, bu, aG)
	a = m.M
	if p != 0 {
		goto N
	}
	bv = Fn4137(m)
	a = m.M
	aH = 0
O:
	if aH == 0 {
		k = aE
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aF)))
	aI = 12
	q = Fn4698(m, bw, aI)
	a = m.M
	if q != 0 {
		goto P
	}
	bx = Fn4137(m)
	a = m.M
	aJ = 0
Q:
	return aJ
x:
	an = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if an != 0 {
		goto R
	}
	n = 0 + l
	goto b
w:
	am = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if am == 0 {
		n = 0 + l
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	n = bl + l
	goto b
R:
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	n = bm + l
	goto b
y:
	if c != 0 {
		goto S
	}
	U = 0
T:
	if !(uint32(U) < 4294967284) {
		bp = Fn4137(m)
		a = m.M
		d = 0
		goto d
	}
	V = U + 12
	o = Fn4698(m, bn, V)
	a = m.M
	if o != 0 {
		goto U
	}
	bq = Fn4137(m)
	a = m.M
	d = 0
	goto d
S:
	U = c<<2 + -4
	goto T
U:
	if V == 0 {
		goto V
	}
	base.MemoryFill(m, o, int32(0), V)
V:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = o + 8
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	d = o
	goto d
W:
	D = 8
	Y = as
	E = 0
X:
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bt <= E {
		aC = E
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(Y+D)))
	if az == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d+f<<2+D))) = az
	aA = E + 1
	aB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if aB == 0 {
		aC = aA
		goto n
	}
	D = D + 4
	Y = aB
	E = aA
	goto X
A:
	at = A + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		t = f
		goto c
	}
	B = 8
	X = au
	C = 0
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if bs <= C {
		ay = C
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(X+B)))
	if av != 0 {
		goto aa
	}
	return 0
B:
	ar = A + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		t = f
		goto c
	}
	goto W
o:
	t = f + ay
	goto c
ab:
	ay = aw
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(d+f<<2+B))) = av
	aw = C + 1
	ax = *(*int32)(unsafe.Add(a, uint32(at)))
	if ax != 0 {
		B = B + 4
		X = ax
		C = aw
		goto Z
	}
	goto ab
n:
	t = f + aC
	goto c
Y:
	return 0
N:
	base.MemoryFill(m, p, int32(0), aG)
	*(*int32)(unsafe.Add(a, uint32(p+4))) = p + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	aH = p
	goto O
P:
	base.MemoryFill(m, q, int32(0), aI)
	*(*int32)(unsafe.Add(a, uint32(q+4))) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	aJ = q
	goto Q
C:
	aK = 0
	Z = d + 8
	aL = c
	F = aK
	aa = aK
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 22 {
		goto ad
	}
	aO = 4
	aP = *(*int32)(unsafe.Add(a, uint32(aM+aO)))
	by = *(*int32)(unsafe.Add(a, uint32(aP+aO)))
	if by != 20225472 {
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if bz == 0 {
		ab = F
		aR = aa
		goto af
	}
ae:
	if aa != 0 {
		aQ = F
		goto ag
	}
ad:
	aQ = F + 1
ag:
	ab = aQ
	aR = base.B2i32(aN == 22)
af:
	aS = aL + -1
	if aS != 0 {
		Z = Z + 4
		aL = aS
		F = ab
		aa = aR
		goto ac
	}
	u = ab
	goto D
f:
	k = s
	goto a
E:
	if u != 0 {
		goto ah
	}
	ac = 0
ai:
	if !(uint32(ac) < 4294967284) {
		bC = Fn4137(m)
		a = m.M
		s = 0
		goto e
	}
	ad = ac + 12
	r = Fn4698(m, bA, ad)
	a = m.M
	if r != 0 {
		goto aj
	}
	bD = Fn4137(m)
	a = m.M
	s = 0
	goto e
ah:
	ac = u<<2 + -4
	goto ai
aj:
	if ad == 0 {
		goto ak
	}
	base.MemoryFill(m, r, int32(0), ad)
ak:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = r + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	s = r
	goto e
p:
	bj = bh + 1
	if bj < c {
		i = bj
		G = bi
		goto F
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(s+aT+G<<2))) = aj
	bh = ai
	bi = G + 1
	goto p
h:
	bf = 4
	bg = *(*int32)(unsafe.Add(a, uint32(y+bf)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bg+bf)))
	if b5 != 20225472 {
		ai = x
		aj = y
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if b6 == 0 {
		bh = x
		bi = G
		goto p
	}
	ai = x
	aj = y
	goto g
G:
	a0 = Fn2362(m, 36)
	a = m.M
	if a0 != 0 {
		g = a0
		goto H
	}
	bL = Fn4137(m)
	a = m.M
	b = bL
	goto I
J:
	I = a1
	af = i
	ag = d + 12 + aX
al:
	a2 = 4
	J = *(*int32)(unsafe.Add(a, uint32(I+a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(J+a2)))
	if a3 != 20225472 {
		goto am
	}
	bO = Fn3003(m, b, J)
	a = m.M
	K = bO
j:
	if K == 0 {
		goto an
	}
	if b == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto k
	}
	Fn2144(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if bR != 0 {
		goto ao
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))) = 1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1]))) = b
ap:
	return 0
aq:
	O = I
	ah = c
	goto m
an:
	if c+-1 == af {
		goto aq
	}
	a8 = af + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	bT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bT != 22 {
		O = I
		ah = a8
		goto m
	}
	I = a9
	af = a8
	ag = ag + 4
	goto al
am:
	if a3 == 20189268 {
		bP = Fn1684(m, b, J, 10, 0)
		a = m.M
		K = bP
		goto j
	}
	w = Fn2152(m, J)
	a = m.M
	if w == 0 {
		K = -1
		goto j
	}
	bQ = Fn3003(m, b, w)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto r
	}
	Fn2144(m, w)
	a = m.M
r:
	K = bQ
	goto j
q:
	goto ap
ao:
	Fn2365(m, b)
	a = m.M
	goto q
K:
	Fn2365(m, b)
	a = m.M
	goto L
M:
	bY = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j+24)))
	b0 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(O+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e != 0 {
		goto ar
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b4, 16794695)
	a = m.M
	Q = b3
s:
	if Q == 0 {
		k = v
		goto a
	}
	x = ah + -1
	y = Q
	goto h
ar:
	h = Fn4698(m, b2, 36)
	a = m.M
	if h == 0 {
		Q = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 22
	*(*int32)(unsafe.Add(a, uint32(h+32))) = b1
	*(*int32)(unsafe.Add(a, uint32(h+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bZ
	*(*int32)(unsafe.Add(a, uint32(h+20))) = bY
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	Q = h
	goto s
}
func Fn252(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, aP, t, H, aQ, aR, dX, aS, aT, aU, aV, dY, dZ, d0, aW, aX int32
	var n, u, I, aY, aZ, d1, a0, a1, a2, a3, d2, d3, X, d4, d5, d6 int32
	var d7, a4, a5, a6, a7, a8, d8, d9, ea, Y, eb, a9, ec, ba, bb, bc int32
	var bd, ed, ee, ef, be, eg, bf, eh, bg, Z, ei, ej, o, bh, ek, bi int32
	var bj, el, em, en, aa, eo, bk, ep, bl, bm, bn, ab, eq, ac, bo, ad int32
	var bp, bq, v, br, er, bs, es, et, eu, ev, ew, c, w, ex, bt, ey int32
	var bu, ez, bv, eA, bw, eB, eC, eD, ae, eE, bx, eF, by, bz, bA, eG int32
	var eH, eI, af, eJ, bB, eK, bC, bD, ag, bE, bF, eL, eM, eN, ah, eO int32
	var bG, eP, bH, bI, bJ, ai, eQ, aj, bK, ak, bL, bM, x, bN, eR, eS int32
	var eT, eU, eV, d, y, eW, bO, eX, bP, eY, bQ, al, bR, eZ, bS, e0 int32
	var J, e1, z, K, bT, bU, e2, bV, bW, bX, bY, e3, e4, am, e5, e6 int32
	var e7, e8, bZ, e9, b0, fa, b1, fb, fc, fd, an, fe, b2, ff, b3, b4 int32
	var b5, b6, fg, fh, L, fi, N, fj, fk, fl, fm, b7, b8, fn, fo, fp int32
	var b9, ao, ca, fq, fr, fs, ap, ft, fu, fv, cb, e, cc, fw, cd, ce int32
	var fx, fy, fz, aq, fA, cf, fB, cg, ch, ci, ar, fC, as, cj, at, ck int32
	var cl, A, cm, fD, fE, fF, fG, fH, g, p, fI, cn, fJ, fK, fL, fM int32
	var co, fN, cp, fO, cq, fP, cr, cs, fQ, ct, fR, cu, O, fS, B, P int32
	var cv, cw, fT, cx, cy, cz, cA, fU, fV, fW, au, fX, fY, fZ, f0, f1 int32
	var f2, cB, f3, cC, f4, cD, f5, f6, f7, av, f8, cE, f9, cF, cG, cH int32
	var cI, C, Q, cJ, cK, ga, cL, cM, cN, cO, gb, gc, gd, cP, ge, i int32
	var cQ, cR, gf, gg, gh, aw, gi, gj, gk, cS, gl, cT, gm, cU, gn, cV int32
	var gp, cW, gq, gr, gs, ax, gt, cX, gu, cY, cZ, c0, ay, gv, az, c1 int32
	var aA, c2, c3, D, gw, gx, gy, gz, q, gA, E, c4, c5, c6, c7, R int32
	var c8, S, c9, T, gB, gC, da, db, gD, gE, dc, gF, gG, gH, gI, aB int32
	var dd, de, aC, aD, df, gJ, gK, dg, dh, gL, r, gM, F, di, dj, dk int32
	var dl, U, dm, V, dn, W, gN, s, gO, do, gP, gQ, dp, gR, gS, gT int32
	var gU, aE, dq, dr, aF, aG, ds, gV, aH, gW, dt, gX, b, gY, du, gZ int32
	var dv, g0, dw, g1, dx, g2, g3, g4, dy, g5, g6, g7, aI, g8, dz, g9 int32
	var dA, dB, dC, dD, ha, hb, dE, hc, dF, aJ, hd, he, hf, dG, dH, hg int32
	var hh, hi, dI, hj, dJ, hk, hl, hm, dK, hn, ho, hp, G, hq, dL, hr int32
	var hs, ht, hu, hv, hw, dM, hx, hy, f, dN, dO, hz, dP, dQ, hA, dR int32
	var dS, hB, hC, aK, hD, aL, hE, hF, hG, hH, dT, hI, hJ, hK, dU, hL int32
	var aM, dV, hM, hN, hO, aN, hP, hQ, j, dW, hR, h, hS, hT, k, l int32
	aO = l0 + 88
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP + 1
	if aP == 4000 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto Z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dZ == 0 {
		goto aa
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = d0
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = k + -1
	return l
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dY, 16915269)
	a = m.M
	goto s
Z:
	H = m.G0
	aQ = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aR = 8192
	if uint32(aQ+aR) < uint32(H) {
		aV = 0
		goto ab
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if dX != 0 {
		aT = 1
		aU = aQ
		goto ac
	}
	Fn3722(m, t)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aT = base.B2i32(uint32(H) <= uint32(aS+aR))
	aU = aS
ac:
	aV = aT & base.B2i32(uint32(aU+-16384) <= uint32(H))
ab:
	m.G0 = H
	if aV == 0 {
		goto s
	}
	goto r
aa:
	aW = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aX == 4000 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u != 0 {
		goto ad
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != d4 {
		goto ae
	}
	d5 = Fn64(m, l0)
	a = m.M
	if d5 < 0 {
		goto v
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d6 != 0 {
		goto a
	}
ae:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d7+X<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	a6 = 12
	a7 = *(*int32)(unsafe.Add(a, uint32(a4+a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	if a8 != d8 {
		Y = a8
		goto af
	}
	d9 = Fn64(m, l0)
	a = m.M
	if d9 < 0 {
		goto ag
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = ea
af:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(eb+Y<<2)))
	ec = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ec != 25 {
		ba = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	ba = a9
ah:
	bb = ba
ai:
	if bb == 0 {
		goto i
	}
	bc = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd + 1
	if bd == 4000 {
		goto aj
	}
	ed = Fn4805(m)
	a = m.M
	ee = Fn3721(m, ed, 1)
	a = m.M
	if ee == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ef != 0 {
		o = 0
		goto l
	}
	be = l0 + 8
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = Fn165(m, l0)
	a = m.M
	if bf == 0 {
		goto m
	}
	eh = Fn70(m, l0, 11)
	a = m.M
	if eh == 0 {
		goto m
	}
	bg = Fn165(m, l0)
	a = m.M
	if bg == 0 {
		goto m
	}
	Z = Fn111(m, l0, bf, bg)
	a = m.M
	if Z == 0 {
		goto al
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ei == 0 {
		o = Z
		goto l
	}
al:
	ej = Fn4117(m)
	a = m.M
	if ej == 0 {
		o = Z
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
am:
	o = 0
l:
	bh = l0 + 88
	ek = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ek + -1
	if o == 0 {
		goto i
	}
	bi = Fn242(m, l0)
	a = m.M
	if bi == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	el = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bj != el {
		aa = bj
		goto an
	}
	em = Fn64(m, l0)
	a = m.M
	if em < 0 {
		goto ao
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = en
an:
	eo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(eo+aa<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ep != 26 {
		bl = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa + 1
	bl = bk
ap:
	bm = bl
aq:
	if bm == 0 {
		goto i
	}
	bn = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab+-1 < bn {
		v = bn
		goto w
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = ab<<2 + eq + -4
	bo = ab
ar:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bp+-4) < 3 {
		goto as
	}
	if bp != 0 {
		v = ad
		goto w
	}
as:
	bq = bo + -1
	if 0 < bq {
		ac = ac + -4
		bo = bq
		goto ar
	}
	v = ad
w:
	if v == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	er = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bs = 20
	es = *(*int32)(unsafe.Add(a, uint32(v+bs)))
	et = *(*int32)(unsafe.Add(a, uint32(v+24)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	if br != 0 {
		goto at
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ew, 16874316)
	a = m.M
	w = ev
x:
	if w == 0 {
		goto au
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ex == 0 {
		cr = w
		goto y
	}
au:
	bt = 0
	ey = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = *(*int32)(unsafe.Add(a, uint32(ey+88)))
	if bu == bt {
		bv = bt
		goto av
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	bv = ez
av:
	if bv == 0 {
		al = w
		goto z
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	hT = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = hT + -1
	l = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, d2, 16915269)
	a = m.M
	goto u
ad:
	I = m.G0
	aY = *(*int32)(unsafe.Add(a, uint32(u+788)))
	aZ = 8192
	if uint32(aY+aZ) < uint32(I) {
		a3 = 0
		goto aw
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if d1 != 0 {
		a1 = 1
		a2 = aY
		goto ax
	}
	Fn3722(m, u)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a1 = base.B2i32(uint32(I) <= uint32(a0+aZ))
	a2 = a0
ax:
	a3 = a1 & base.B2i32(uint32(a2+-16384) <= uint32(I))
aw:
	m.G0 = I
	if a3 == 0 {
		goto u
	}
	goto t
c:
	hS = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = hS
	l = h
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS == 0 {
		goto ay
	}
	k = O
	l = 0
	goto e
az:
	ct = l0 + 88
	fR = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	if p != 0 {
		h = p
		goto c
	}
	O = cu
	goto A
y:
	cs = l0 + 88
	fQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fQ + -1
	h = cr
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	e1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e1 == 0 {
		goto aA
	}
	k = J
	l = 0
	goto e
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	J = e0 + -1
	goto B
z:
	bR = l0 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if al == 0 {
		J = bS
		goto B
	}
	h = al
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bw != eB {
		ae = bw
		goto aB
	}
	eC = Fn64(m, l0)
	a = m.M
	if eC < 0 {
		goto aC
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = eD
aB:
	eE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(eE+ae<<2)))
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eF != 25 {
		by = 0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	by = bx
aD:
	bz = by
aE:
	if bz == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bA != eG {
		af = bA
		goto aF
	}
	eH = Fn64(m, l0)
	a = m.M
	if eH < 0 {
		goto aG
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = eI
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(eJ+af<<2)))
	eK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if eK != 35 {
		bC = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	bC = bB
aH:
	bD = bC
aI:
	if bD == 0 {
		goto a
	}
	ag = Fn165(m, l0)
	a = m.M
	if ag == 0 {
		goto a
	}
	bE = Fn242(m, l0)
	a = m.M
	if bE == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bF != eL {
		ah = bF
		goto aJ
	}
	eM = Fn64(m, l0)
	a = m.M
	if eM < 0 {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = eN
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(eO+ah<<2)))
	eP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eP != 26 {
		bH = 0
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah + 1
	bH = bG
aL:
	bI = bH
aM:
	if bI == 0 {
		goto a
	}
	bJ = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ai+-1 < bJ {
		x = bJ
		goto C
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = ai<<2 + eQ + -4
	bK = ai
aN:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bL+-4) < 3 {
		goto aO
	}
	if bL != 0 {
		x = ak
		goto C
	}
aO:
	bM = bK + -1
	if 0 < bM {
		aj = aj + -4
		bK = bM
		goto aN
	}
	x = ak
C:
	if x == 0 {
		goto a
	}
	bN = 20
	eR = *(*int32)(unsafe.Add(a, uint32(x+bN)))
	eS = *(*int32)(unsafe.Add(a, uint32(x+24)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0+bN)))
	if ag != 0 {
		goto aP
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, eV, 16874316)
	a = m.M
	y = eU
D:
	if y == 0 {
		goto aQ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eW == 0 {
		cr = y
		goto y
	}
aQ:
	bO = 0
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = *(*int32)(unsafe.Add(a, uint32(eX+88)))
	if bP == bO {
		bQ = bO
		goto aR
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	bQ = eY
aR:
	if bQ != 0 {
		goto v
	}
	al = y
	goto z
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = 0
	goto ai
m:
	*(*int32)(unsafe.Add(a, uint32(be))) = eg
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bm = 0
	goto aq
at:
	c = Fn4698(m, eu, 36)
	a = m.M
	if c == 0 {
		w = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+32))) = et
	*(*int32)(unsafe.Add(a, uint32(c+28))) = es
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a5
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bi
	*(*int32)(unsafe.Add(a, uint32(c+8))) = er
	*(*int32)(unsafe.Add(a, uint32(c+4))) = br
	w = c
	goto x
aC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = 0
	goto aM
aP:
	d = Fn4698(m, eT, 36)
	a = m.M
	if d == 0 {
		y = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	*(*int32)(unsafe.Add(a, uint32(d+32))) = eS
	*(*int32)(unsafe.Add(a, uint32(d+28))) = eR
	*(*int32)(unsafe.Add(a, uint32(d+24))) = a5
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bE
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ag
	y = d
	goto D
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = J + 1
	if J == 4000 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z != 0 {
		goto aS
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e4 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != e5 {
		goto aT
	}
	e6 = Fn64(m, l0)
	a = m.M
	if e6 < 0 {
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e7 != 0 {
		goto f
	}
aT:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e8+am<<2)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	b0 = 12
	fa = *(*int32)(unsafe.Add(a, uint32(bZ+b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+b0)))
	if b1 != fb {
		an = b1
		goto aU
	}
	fc = Fn64(m, l0)
	a = m.M
	if fc < 0 {
		goto aV
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = fd
aU:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(fe+an<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ff != 25 {
		b3 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = an + 1
	b3 = b2
aW:
	b4 = b3
aX:
	if b4 == 0 {
		goto j
	}
	b5 = l0 + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	if b6 == 4000 {
		goto aY
	}
	fg = Fn4805(m)
	a = m.M
	fh = Fn3721(m, fg, 1)
	a = m.M
	if fh == 0 {
		goto aZ
	}
aY:
	Fn95(m, l0)
	a = m.M
aZ:
	L = 0
	fi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fi != 0 {
		e = L
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != fj {
		goto H
	}
	fk = Fn64(m, l0)
	a = m.M
	if -1 < fk {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
I:
	e = 0
d:
	cc = l0 + 88
	fw = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fw + -1
	if e == 0 {
		goto j
	}
	cd = Fn242(m, l0)
	a = m.M
	if cd == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ce != fx {
		aq = ce
		goto a1
	}
	fy = Fn64(m, l0)
	a = m.M
	if fy < 0 {
		goto a2
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = fz
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(fA+aq<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fB != 26 {
		cg = 0
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq + 1
	cg = cf
a3:
	ch = cg
a4:
	if ch == 0 {
		goto j
	}
	ci = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar+-1 < ci {
		A = ci
		goto J
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = ar<<2 + fC + -4
	cj = ar
a5:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	ck = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ck+-4) < 3 {
		goto a6
	}
	if ck != 0 {
		A = at
		goto J
	}
a6:
	cl = cj + -1
	if 0 < cl {
		as = as + -4
		cj = cl
		goto a5
	}
	A = at
J:
	if A == 0 {
		goto f
	}
	cm = 20
	fD = *(*int32)(unsafe.Add(a, uint32(A+cm)))
	fE = *(*int32)(unsafe.Add(a, uint32(A+24)))
	fF = *(*int32)(unsafe.Add(a, uint32(l0+cm)))
	if e != 0 {
		goto a7
	}
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, fH, 16874238)
	a = m.M
	p = fG
K:
	if p == 0 {
		goto L
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fI != 0 {
		goto L
	}
	cn = l0 + 88
	fJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = fJ + -1
	h = p
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, e3, 16915269)
	a = m.M
	goto F
aS:
	K = m.G0
	bT = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bU = 8192
	if uint32(bT+bU) < uint32(K) {
		bY = 0
		goto a8
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if e2 != 0 {
		bW = 1
		bX = bT
		goto a9
	}
	Fn3722(m, z)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bW = base.B2i32(uint32(K) <= uint32(bV+bU))
	bX = bV
a9:
	bY = bW & base.B2i32(uint32(bX+-16384) <= uint32(K))
a8:
	m.G0 = K
	if bY == 0 {
		goto F
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	fP = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	k = fP + -1
	l = 0
	goto e
L:
	co = 0
	fN = *(*int32)(unsafe.Add(a, _consts[4]))
	cp = *(*int32)(unsafe.Add(a, uint32(fN+88)))
	if cp == co {
		cq = co
		goto ba
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	cq = fO
ba:
	if cq == 0 {
		goto az
	}
	goto G
f:
	fM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	O = fM + -1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	fK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if fK == 0 {
		goto f
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fL != 0 {
		goto f
	}
	Fn243(m, l0)
	a = m.M
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b4 = 0
	goto aX
H:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(fm+N<<2)))
	b8 = 16
	fn = *(*int32)(unsafe.Add(a, uint32(b7+b8)))
	fo = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	fp = Fn70(m, l0, b8)
	a = m.M
	if fp == 0 {
		goto M
	}
	b9 = Fn210(m, l0)
	a = m.M
	if b9 == 0 {
		goto M
	}
	ao = Fn76(m, l0)
	a = m.M
	if ao == 0 {
		e = L
		goto d
	}
	ca = 20
	fq = *(*int32)(unsafe.Add(a, uint32(ao+ca)))
	fr = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	fs = *(*int32)(unsafe.Add(a, uint32(l0+ca)))
	ap = Fn3509(m, b9, 1, fo, fn, fq, fr, fs)
	a = m.M
	if ap == 0 {
		goto bb
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ft == 0 {
		e = ap
		goto d
	}
bb:
	fu = Fn4117(m)
	a = m.M
	if fu == 0 {
		e = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto I
a0:
	fl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fl != 0 {
		e = L
		goto d
	}
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	fv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fv != 0 {
		e = L
		goto d
	}
	cb = Fn171(m, l0)
	a = m.M
	if cb != 0 {
		e = cb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto I
a2:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ch = 0
	goto a4
a7:
	g = Fn4698(m, fF, 36)
	a = m.M
	if g == 0 {
		p = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 10
	*(*int32)(unsafe.Add(a, uint32(g+32))) = fE
	*(*int32)(unsafe.Add(a, uint32(g+28))) = fD
	*(*int32)(unsafe.Add(a, uint32(g+24))) = e9
	*(*int32)(unsafe.Add(a, uint32(g+20))) = fa
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(g+4))) = e
	p = g
	goto K
ay:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = O + 1
	if O == 4000 {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		goto bc
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fV == 0 {
		goto bd
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = fW
b:
	dN = f + -1
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = dN
	dQ = dN
be:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	hA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hA != 0 {
		k = dQ
		l = 0
		goto e
	}
	dR = l0 + 88
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS + 1
	if dS == 4000 {
		goto bf
	}
	hB = Fn4805(m)
	a = m.M
	hC = Fn3721(m, hB, 1)
	a = m.M
	if hC == 0 {
		goto bg
	}
bf:
	Fn95(m, l0)
	a = m.M
bg:
	aK = 0
	hD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hD != 0 {
		j = aK
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != hE {
		goto P
	}
	hF = Fn64(m, l0)
	a = m.M
	if -1 < hF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
Q:
	j = 0
g:
	dW = l0 + 88
	hR = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = hR + -1
	if j != 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	h = 0
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fU = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fU, 16915269)
	a = m.M
	goto O
bc:
	P = m.G0
	cv = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cw = 8192
	if uint32(cv+cw) < uint32(P) {
		cA = 0
		goto bi
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if fT != 0 {
		cy = 1
		cz = cv
		goto bj
	}
	Fn3722(m, B)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cy = base.B2i32(uint32(P) <= uint32(cx+cw))
	cz = cx
bj:
	cA = cy & base.B2i32(uint32(cz+-16384) <= uint32(P))
bi:
	m.G0 = P
	if cA == 0 {
		goto O
	}
	goto N
bk:
	dO = l0 + 88
	hz = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = hz + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if b != 0 {
		h = b
		goto c
	}
	dQ = dP
	goto be
bd:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != fX {
		goto R
	}
	fY = Fn64(m, l0)
	a = m.M
	if -1 < fY {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = fZ
	goto b
R:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(f2+au<<2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cB+16)))
	cC = 12
	f4 = *(*int32)(unsafe.Add(a, uint32(cB+cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	if cD != f5 {
		av = cD
		goto bm
	}
	f6 = Fn64(m, l0)
	a = m.M
	if f6 < 0 {
		goto bn
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = f7
bm:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(f8+av<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if f9 != 25 {
		cF = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av + 1
	cF = cE
bo:
	cG = cF
bp:
	if cG == 0 {
		goto S
	}
	cH = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI + 1
	if cI == 4000 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		goto bq
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f0 == 0 {
		goto R
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = f1
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au
	g3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if g3 == 0 {
		goto br
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = g4
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cG = 0
	goto bp
U:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		goto bs
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = gd + -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gb = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, gb, 16915269)
	a = m.M
	goto U
bq:
	Q = m.G0
	cJ = *(*int32)(unsafe.Add(a, uint32(C+788)))
	cK = 8192
	if uint32(cJ+cK) < uint32(Q) {
		cO = 0
		goto bt
	}
	ga = *(*int32)(unsafe.Add(a, uint32(C+792)))
	if ga != 0 {
		cM = 1
		cN = cJ
		goto bu
	}
	Fn3722(m, C)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(C+788)))
	cM = base.B2i32(uint32(Q) <= uint32(cL+cK))
	cN = cL
bu:
	cO = cM & base.B2i32(uint32(cN+-16384) <= uint32(Q))
bt:
	m.G0 = Q
	if cO == 0 {
		goto U
	}
	goto T
bs:
	cP = l0 + 8
	ge = *(*int32)(unsafe.Add(a, uint32(cP)))
	i = Fn289(m, l0)
	a = m.M
	if i == 0 {
		goto bv
	}
	cQ = 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gf = *(*int32)(unsafe.Add(a, uint32(l0+cQ)))
	if cR != gf {
		aw = cR
		goto bw
	}
	gg = Fn64(m, l0)
	a = m.M
	if gg < 0 {
		goto bx
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = gh
bw:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+aw<<2)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if gk != cQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aw + 1
V:
	cS = l0 + 88
	gl = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gl + -1
	gm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gm != 0 {
		f = cT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
by:
	cW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cW != gq {
		ax = cW
		goto bz
	}
	gr = Fn64(m, l0)
	a = m.M
	if gr < 0 {
		goto bA
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = gs
bz:
	gt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cX = *(*int32)(unsafe.Add(a, uint32(gt+ax<<2)))
	gu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if gu != 26 {
		cY = 0
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax + 1
	cY = cX
bB:
	cZ = cY
bC:
	if cZ == 0 {
		goto S
	}
	c0 = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay+-1 < c0 {
		D = c0
		goto W
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = ay<<2 + gv + -4
	c1 = ay
bD:
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(c2+-4) < 3 {
		goto bE
	}
	if c2 != 0 {
		D = aA
		goto W
	}
bE:
	c3 = c1 + -1
	if 0 < c3 {
		az = az + -4
		c1 = c3
		goto bD
	}
	D = aA
W:
	if D != 0 {
		goto bF
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = gw
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(cP))) = ge
	cU = l0 + 88
	gn = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	gp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gp != 0 {
		f = cV
		goto b
	}
	goto by
bx:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto V
bA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cZ = 0
	goto bC
bF:
	gx = *(*int32)(unsafe.Add(a, uint32(D+24)))
	gy = *(*int32)(unsafe.Add(a, uint32(D+20)))
	if i != 0 {
		goto bG
	}
	q = 0
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = Fn3442(m, q, gA)
	a = m.M
	if E == 0 {
		goto n
	}
	if q < 1 {
		goto n
	}
	c4 = q & 3
	c5 = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(i+c5)))
	if uint32(q) < uint32(c5) {
		dd = 0
		goto bI
	}
	c7 = 0
	R = c7
	c8 = c7
bJ:
	S = E + R
	c9 = 8
	T = c6 + R
	gB = *(*int32)(unsafe.Add(a, uint32(T)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(S+c9))) = gC
	da = 12
	db = 4
	gD = *(*int32)(unsafe.Add(a, uint32(T+db)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(S+da))) = gE
	dc = 16
	gF = *(*int32)(unsafe.Add(a, uint32(T+c9)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(S+dc))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(T+da)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(S+20))) = gI
	aB = c8 + db
	if q&2147483644 != aB {
		R = R + dc
		c8 = aB
		goto bJ
	}
	if c4 == 0 {
		goto n
	}
	dd = aB
bI:
	de = dd << 2
	aC = de + E + 8
	aD = c6 + de
	df = c4
bK:
	gJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = gK
	dg = 4
	dh = df + -1
	if dh != 0 {
		aC = aC + dg
		aD = aD + dg
		df = dh
		goto bK
	}
n:
	if E != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bL:
	if i != 0 {
		goto bM
	}
	r = 0
bN:
	gM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3442(m, r, gM)
	a = m.M
	if F == 0 {
		goto o
	}
	if r < 1 {
		goto o
	}
	di = r & 3
	dj = 4
	dk = *(*int32)(unsafe.Add(a, uint32(i+dj)))
	if uint32(r) < uint32(dj) {
		dq = 0
		goto bO
	}
	dl = 0
	U = dl
	dm = dl
bP:
	V = F + U
	dn = 8
	W = dk + U
	gN = *(*int32)(unsafe.Add(a, uint32(W)))
	s = 4
	gO = *(*int32)(unsafe.Add(a, uint32(gN+s)))
	*(*int32)(unsafe.Add(a, uint32(V+dn))) = gO
	do = 12
	gP = *(*int32)(unsafe.Add(a, uint32(W+s)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+s)))
	*(*int32)(unsafe.Add(a, uint32(V+do))) = gQ
	dp = 16
	gR = *(*int32)(unsafe.Add(a, uint32(W+dn)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+s)))
	*(*int32)(unsafe.Add(a, uint32(V+dp))) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(W+do)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+s)))
	*(*int32)(unsafe.Add(a, uint32(V+20))) = gU
	aE = dm + s
	if r&2147483644 != aE {
		U = U + dp
		dm = aE
		goto bP
	}
	if di == 0 {
		goto o
	}
	dq = aE
bO:
	dr = dq << 2
	aF = dr + F + 8
	aG = dk + dr
	ds = di
bQ:
	gV = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = 4
	gW = *(*int32)(unsafe.Add(a, uint32(gV+aH)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = gW
	dt = ds + -1
	if dt != 0 {
		aF = aF + aH
		aG = aG + aH
		ds = dt
		goto bQ
	}
o:
	if F != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
bR:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4698(m, gX, 36)
	a = m.M
	if b == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = gx
	*(*int32)(unsafe.Add(a, uint32(b+28))) = gy
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f4
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	*(*int32)(unsafe.Add(a, uint32(b+4))) = E
bS:
	if b == 0 {
		goto X
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gY != 0 {
		goto X
	}
	du = l0 + 88
	gZ = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = gZ + -1
	h = b
	goto c
bG:
	gz = *(*int32)(unsafe.Add(a, uint32(i)))
	q = gz
	goto bH
bM:
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	r = gL
	goto bN
X:
	dv = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[4]))
	dw = *(*int32)(unsafe.Add(a, uint32(g0+88)))
	if dw == dv {
		dx = dv
		goto bT
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dw+4)))
	dx = g1
bT:
	if dx == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = g2
	goto b
br:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dy != g5 {
		aI = dy
		goto bU
	}
	g6 = Fn64(m, l0)
	a = m.M
	if g6 < 0 {
		goto bV
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = g7
bU:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dz = *(*int32)(unsafe.Add(a, uint32(g8+aI<<2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if g9 != 25 {
		dA = 0
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI + 1
	dA = dz
bW:
	dB = dA
bX:
	if dB == 0 {
		goto bY
	}
	dC = l0 + 88
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD + 1
	if dD == 4000 {
		goto bZ
	}
	ha = Fn4805(m)
	a = m.M
	hb = Fn3721(m, ha, 1)
	a = m.M
	if hb == 0 {
		goto b0
	}
bZ:
	Fn95(m, l0)
	a = m.M
b0:
	dE = l0 + 60
	hc = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hc != 0 {
		goto h
	}
	dF = l0 + 8
	aJ = *(*int32)(unsafe.Add(a, uint32(dF)))
	Fn308(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF))) = aJ
	hd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hd != 0 {
		goto h
	}
	he = Fn289(m, l0)
	a = m.M
	if he == 0 {
		goto Y
	}
	hf = Fn70(m, l0, 12)
	a = m.M
	if hf == 0 {
		goto Y
	}
	dG = l0 + 88
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH + 1
	if dH == 4000 {
		goto b1
	}
	hg = Fn4805(m)
	a = m.M
	hh = Fn3721(m, hg, 1)
	a = m.M
	if hh == 0 {
		goto b2
	}
b1:
	Fn95(m, l0)
	a = m.M
b2:
	hi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hi != 0 {
		goto k
	}
	dI = l0 + 92
	hj = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hj == 0 {
		goto k
	}
	dJ = l0 + 8
	hk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Fn309(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hl == 0 {
		goto k
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hm != 0 {
		goto k
	}
	Fn308(m, l0)
	a = m.M
k:
	dK = l0 + 88
	hn = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = hn + -1
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	ho = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ho != 0 {
		goto h
	}
	hp = Fn165(m, l0)
	a = m.M
	if hp == 0 {
		goto p
	}
	G = Fn70(m, l0, 11)
	a = m.M
	if G == 0 {
		goto p
	}
	hq = Fn66(m, 1, 24, l0)
	a = m.M
	if hq == 0 {
		goto p
	}
	dL = 0
	hr = *(*int32)(unsafe.Add(a, _consts[6]))
	hs = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(G+16)))
	hu = *(*int32)(unsafe.Add(a, uint32(G+20)))
	hv = *(*int32)(unsafe.Add(a, uint32(G+24)))
	Fn198(m, l0, hr, hs, ht, hu, hv, 17050782, dL)
	a = m.M
	hw = Fn4117(m)
	a = m.M
	if hw == dL {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	dM = l0 + 88
	hx = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = hx + -1
bY:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	f = hy
	goto b
bV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dB = 0
	goto bX
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	goto h
P:
	hH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(hH+aL<<2)))
	hI = *(*int32)(unsafe.Add(a, uint32(dT+16)))
	hJ = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	hK = Fn70(m, l0, 25)
	a = m.M
	if hK == 0 {
		goto q
	}
	dU = Fn307(m, l0)
	a = m.M
	if dU == 0 {
		goto q
	}
	hL = Fn70(m, l0, 26)
	a = m.M
	if hL == 0 {
		goto q
	}
	aM = Fn76(m, l0)
	a = m.M
	if aM == 0 {
		j = aK
		goto g
	}
	dV = 20
	hM = *(*int32)(unsafe.Add(a, uint32(aM+dV)))
	hN = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	hO = *(*int32)(unsafe.Add(a, uint32(l0+dV)))
	aN = Fn3492(m, dU, hJ, hI, hM, hN, hO)
	a = m.M
	if aN == 0 {
		goto b3
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hP == 0 {
		j = aN
		goto g
	}
b3:
	hQ = Fn4117(m)
	a = m.M
	if hQ == 0 {
		j = aN
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto Q
bh:
	hG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hG != 0 {
		j = aK
		goto g
	}
	goto P
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL
	goto Q
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cH, b, cI, cJ, cK, cL, cM, cN, W, cO, aM, cP, aN, cQ, aO, aP int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aQ, c2, c3, aR, aS int32
	var j, A, c4, aT, aU, aV, aW, aX, c5, X, Y, aY, c6, B, aZ, a0 int32
	var C, a1, a2, d, c7, c8, k, c9, da, db, a3, g, dc, a4, a5, a6 int32
	var dd, Z, h, l, aa, de, a7, a8, ab, ac, a9, ba, bb, ad, bc, bd int32
	var be, D, bf, df, bg, dg, bh, bi, bj, dh, bk, bl, ae, af, di, bm int32
	var ag, ah, E, ai, dj, dk, aj, n, ak, dl, bn, bo, al, am, bp, bq int32
	var br, an, bs, bt, bu, F, bv, dm, bw, dn, bx, by, bz, do, bA, bB int32
	var ao, ap, dp, bC, aq, ar, bD, G, s, bE, as, bF, H, at, bG, I int32
	var au, bH, J, av, bI, K, aw, bJ, bK, L, ax, bL, ay, bM, az, bN int32
	var aA, dq, dr, N, bO, ds, dt, bP, v, O, P, o, du, bQ, bR, bS int32
	var dv, bT, bU, dw, bV, bW, p, q, r, bX, Q, bY, bZ, b0, b1, t int32
	var b2, b3, dx, R, dy, dz, dA, aB, aC, b4, b5, aD, b6, b7, dB, b8 int32
	var b9, S, ca, dC, cb, cc, dD, aE, w, aF, dE, cd, ce, T, cf, cg int32
	var u, ch, ci, U, cj, ck, aG, cl, cm, dF, cn, dG, dH, aH, co, dI int32
	var cp, dJ, cq, x, dK, dL, cr, V, cs, ct, cu, cv, dM, cw, cx, cy int32
	var dN, dO, c int32
	var y, cz, e, f, z, aI, aJ, cA, cB, cC, cD, cE, cF, i, aK, aL int64
	var cG int64
	_, _, _, _, _, _, _ = cL, cT, cW, c0, db, dr, dv
	cH = m.G0
	b = cH - 96
	m.G0 = b
	if l1 != 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	cL = Fn4103(m, cK, 16949242, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 96
	return c
C:
	cM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if cM != 20189268 {
		cN = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, cN, 16870356)
		a = m.M
		c = -1
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(W+38))))
	if cO != 1 {
		aN = 0
		goto D
	}
	aM = -1
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(W+aM))))
	aN = base.B2i32(uint32((cP+aM)&255) < 3)
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if aO != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	switch aP {
	case 0:
		goto G
	case 1, 3, 5, 7, 8, 9, 18:
		goto H
	case 2, 6, 11, 12, 13, 14, 17:
		goto I
	case 4, 16:
		goto J
	default:
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, c1, 16917154)
	a = m.M
	c = -1
	goto a
E:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+52)))
	if -1 < aP {
		goto F
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	cT = Fn4103(m, cS, 16880160, cR)
	a = m.M
	c = -1
	goto a
H:
	aQ = b + 68
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	if l1 != 0 {
		goto K
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	d = -1
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c7 == 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, c8, 16929756)
	a = m.M
	c = -1
	goto a
I:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	c0 = Fn4103(m, cZ, 16791343, cY)
	a = m.M
	c = -1
	goto a
J:
	cX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cX, 16893242)
	a = m.M
	c = -1
	goto a
G:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	cW = Fn4103(m, cV, 16921171, cU)
	a = m.M
	c = -1
	goto a
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+84)))
	aR = c3 & 16777216
	if aR != 0 {
		j = l1
		goto p
	}
	aS = Fn507(m, l1)
	a = m.M
	if aS != 0 {
		j = aS
		goto p
	}
	d = -1
	goto o
p:
	A = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(A) {
		goto M
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	C = c4 * (1 - A&3)
e:
	if aR != 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	d = C
	goto o
M:
	aT = 3
	aU = int32(uint32(A) >> (uint(aT) % 32))
	aV = A & aT
	aW = 1 - aV
	aX = aU<<2 + j
	c5 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	X = c5
	Y = aX + 4
	aY = aU + -1
N:
	if 4 <= uint32(X) {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = c6 | X<<30
	aZ = aY + -1
	if 0 < aZ {
		X = B
		Y = Y + -4
		aY = aZ
		goto N
	}
	if B < 0 {
		goto O
	}
	C = B * aW
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aW
	C = -1
	goto e
O:
	if uint32(aV) < 2 {
		goto g
	}
	a0 = -2147483648
	if B == a0 {
		C = a0
		goto e
	}
	goto g
L:
	k = cQ & -2
	c9 = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if !(c9 <= d) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		da = *(*int32)(unsafe.Add(a, _consts[3]))
		db = Fn4103(m, da, 16896011, b+16)
		a = m.M
		c = -1
		goto a
	}
	a3 = 8
	g = *(*int32)(unsafe.Add(a, uint32(k+a3)))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+80))) = -1
	dc = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = dc
	a4 = 92
	a5 = *(*int32)(unsafe.Add(a, uint32(k+a4)))
	a6 = a5 + 16
	*(*int32)(unsafe.Add(a, uint32(b+88))) = a6
	dd = *(*int32)(unsafe.Add(a, uint32(a5+a3)))
	*(*int32)(unsafe.Add(a, uint32(b+a4))) = a6 + dd
	if 536870911 < uint32(g) {
		goto q
	}
	Z = g << 2
	h = Fn2362(m, Z)
	a = m.M
	if h == 0 {
		goto q
	}
	if g == 0 {
		goto r
	}
	if Z == 0 {
		goto r
	}
	base.MemoryFill(m, h, int32(255), Z)
r:
	l = *(*int32)(unsafe.Add(a, uint32(b+88)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(aa) <= uint32(l) {
		ah = 0
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch int32(uint32(de)>>3)&15 + -11 {
	case 0:
		D = 1
		goto i
	case 1:
		goto P
	case 2, 3:
		goto Q
	default:
	}
	D = 0
i:
	bf = b + 84
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = df + D
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bh = b + 76
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bi
	if uint32(dg) < 248 {
		goto R
	}
	bj = -1
S:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bj
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bk = b + 88
	bl = 1
	ae = l + bl
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + dh<<(uint(bl)%32)&14 + 2
	if uint32(aa) <= uint32(ae) {
		goto s
	}
	af = ae
T:
	di = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if di <= -1 {
		goto s
	}
	bm = 1
	ag = af + bm
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag
	if uint32(aa) <= uint32(ag) {
		ah = bm
		goto h
	}
	af = ag
	goto T
U:
	bO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ds = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	dt = *(*int32)(unsafe.Add(a, uint32(bO)))
	y = *(*int64)(unsafe.Add(a, uint32((ds-dt&1073741822)<<2+N+-512)))
	cz = y + 2
	bP = -1
	v = 0
	O = bP
	P = 16920557
	e = -1
	o = bP
V:
	du = *(*int32)(unsafe.Add(a, uint32(h+v<<2)))
	if du != aA {
		p = O
		q = P
		i = e
		r = o
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(N+v<<3)))
	if f|y < 0 {
		goto d
	}
	z = y
W:
	if f < z {
		z = z >> 3
		goto W
	}
	if z == 0 {
		cD = f
		goto X
	}
	aI = f
	aJ = z
Y:
	bQ = 7
	bR = base.I32_wrap_i64(aJ) & bQ
	bS = base.I32_wrap_i64(aI) & bQ
	switch bS {
	case 0:
		goto d
	default:
	case 3:
		goto Z
	case 4:
		goto t
	}
	if bR != bS {
		goto d
	}
t:
	cA = 3
	cB = aI >> (uint(cA) % 64)
	cC = aJ >> (uint(cA) % 64)
	if cC != 0 {
		aI = cB
		aJ = cC
		goto Y
	}
	cD = cB
X:
	if cD != 0 {
		goto d
	}
	dv = base.B2i32(e < f)
	if e < f {
		goto aa
	}
	cE = e
ab:
	if e < f {
		goto ac
	}
	bT = o
ad:
	p = 0
	q = P
	i = cE
	r = bT
c:
	bX = v + 1
	if bX != g {
		v = bX
		O = p
		P = q
		e = i
		o = r
		goto V
	}
	Fn2365(m, N)
	a = m.M
	Fn2365(m, h)
	a = m.M
	if p != 0 {
		goto ae
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if Q < 1 {
		goto j
	}
	bY = Q & 3
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b0 = 0
	if uint32(Q) < 4 {
		b4 = b0
		b5 = b0
		goto af
	}
	b1 = 0
	t = bZ + 52
	b2 = b1
	b3 = b1
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(t+-12)))
	R = 1
	dy = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	dz = *(*int32)(unsafe.Add(a, uint32(t+-4)))
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = b2 + base.B2i32(dx == R) + base.B2i32(dy == R) + base.B2i32(dz == R) + base.B2i32(dA == R)
	aC = b3 + 4
	if Q&2147483644 != aC {
		t = t + 16
		b2 = aB
		b3 = aC
		goto ag
	}
	if bY == 0 {
		S = aB
		goto ah
	}
	b4 = aB
	b5 = aC
af:
	aD = b5<<2 + bZ + 40
	b6 = b4
	b7 = bY
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(aD)))
	b8 = b6 + base.B2i32(dB == 1)
	b9 = b7 + -1
	if b9 != 0 {
		aD = aD + 4
		b6 = b8
		b7 = b9
		goto ai
	}
	S = b8
ah:
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	if S == 1 {
		goto aj
	}
	ca = 16859381
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	dC = 0
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = b + 48
	dD = m.G0
	aE = dD - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cc
	w = Fn3064(m, 16856771, cc)
	a = m.M
	if w != 0 {
		goto al
	}
	U = -1
k:
	m.G0 = aE + 16
	if U != 0 {
		c = -1
		goto a
	}
	cj = k + 48
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck < 1 {
		goto j
	}
	aG = 40
	cl = 0
	cm = ck
am:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cn = dF + aG
	dG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dG != 1 {
		aH = cm
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = 20198637
	dH = *(*int32)(unsafe.Add(a, uint32(cj)))
	aH = dH
an:
	co = cl + 1
	if co < aH {
		aG = aG + 4
		cl = co
		cm = aH
		goto am
	}
j:
	if aN != 0 {
		goto ao
	}
	aK = y
ap:
	if aK <= i {
		goto aq
	}
	aL = aK
ar:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cp = dI + 32
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = dJ + -4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	x = *(*int32)(unsafe.Add(a, uint32(cq)))
	if aL&7 != 2 {
		goto as
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[4]))
	cr = *(*int32)(unsafe.Add(a, uint32(dL+92)))
	V = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = x & -2
	if cs == 20198636 {
		goto at
	}
	ct = cs
au:
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct
	if V == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto b
	}
	Fn2144(m, V)
	a = m.M
b:
	cG = int64(uint64(aL) >> 3)
	if i < cG {
		aL = cG
		goto ar
	}
aq:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dN = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy+28))) = dN&-2 + r<<1 + 128
	c = cx
	goto a
u:
	Fn2365(m, h)
	a = m.M
	c = -1
	goto a
av:
	N = Fn1434(m, k, g)
	a = m.M
	if N != 0 {
		goto U
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	dq = *(*int32)(unsafe.Add(a, _consts[3]))
	dr = Fn4103(m, dq, 16895968, b+32)
	a = m.M
	goto u
w:
	if uint32(aA) <= 2147483646 {
		goto av
	}
	goto v
x:
	L = bJ
	ax = h + bK<<2
	bL = bD
aw:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay < L {
		goto ax
	}
	bM = L
ay:
	if ay < d {
		goto az
	}
	az = bM
aA:
	bN = bL + -1
	if bN != 0 {
		L = az
		ax = ax + 4
		bL = bN
		goto aw
	}
	aA = az
	goto w
aB:
	if bD == 0 {
		aA = K
		goto w
	}
	bJ = K
	bK = aw
	goto x
q:
	c = -1
	goto a
y:
	if g == 0 {
		goto v
	}
	bD = g & 3
	if 4 <= uint32(g) {
		goto aC
	}
	bJ = 2147483647
	bK = 0
	goto x
aD:
	if ah == 0 {
		goto y
	}
	E = -1
aE:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == E {
		aj = E
		goto z
	}
	if ai == -1 {
		aj = E
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(h+dj<<1&-4))) = ai
	dk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = dk
z:
	n = *(*int32)(unsafe.Add(a, uint32(b+88)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(ak) <= uint32(n) {
		ar = 0
		goto l
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch int32(uint32(dl)>>3)&15 + -11 {
	case 0:
		F = 1
		goto m
	case 1:
		goto aF
	case 2, 3:
		goto aG
	default:
	}
	F = 0
m:
	bv = b + 84
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = dm + F
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bx = b + 76
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = by
	if uint32(dn) < 248 {
		goto aH
	}
	bz = -1
aI:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bz
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bA = b + 88
	bB = 1
	ao = n + bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao
	*(*int32)(unsafe.Add(a, uint32(bx))) = by + do<<(uint(bB)%32)&14 + 2
	if uint32(ak) <= uint32(ao) {
		goto A
	}
	ap = ao
aJ:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if dp <= -1 {
		goto A
	}
	bC = 1
	aq = ap + bC
	*(*int32)(unsafe.Add(a, uint32(bA))) = aq
	if uint32(ak) <= uint32(aq) {
		ar = bC
		goto l
	}
	ap = aq
	goto aJ
h:
	goto aD
P:
	D = 2
	goto i
Q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	a8 = a7 & 63
	if a7&64 == 0 {
		ad = a8
		goto aK
	}
	ab = 6
	ac = l + 2
	a9 = a8
aL:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bb = int32(int64(ba&63<<(uint(ab)%32)) | int64(a9))
	if ba&64 != 0 {
		ab = ab + 6
		ac = ac + 1
		a9 = bb
		goto aL
	}
	ad = bb
aK:
	bc = 1
	bd = int32(uint32(ad) >> (uint(bc) % 32))
	if ad&bc != 0 {
		goto aM
	}
	be = bd
aN:
	D = be
	goto i
aM:
	be = 0 - bd
	goto aN
R:
	bj = bg
	goto S
s:
	ah = 1
	goto h
aO:
	if ar != 0 {
		E = aj
		goto aE
	}
	goto y
l:
	goto aO
aF:
	F = 2
	goto m
aG:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	bo = bn & 63
	if bn&64 == 0 {
		an = bo
		goto aP
	}
	al = 6
	am = n + 2
	bp = bo
aQ:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	br = int32(int64(bq&63<<(uint(al)%32)) | int64(bp))
	if bq&64 != 0 {
		al = al + 6
		am = am + 1
		bp = br
		goto aQ
	}
	an = br
aP:
	bs = 1
	bt = int32(uint32(an) >> (uint(bs) % 32))
	if an&bs != 0 {
		goto aR
	}
	bu = bt
aS:
	F = bu
	goto m
aR:
	bu = 0 - bt
	goto aS
aH:
	bz = bw
	goto aI
A:
	ar = 1
	goto l
aC:
	G = 2147483647
	s = h
	bE = 0
aT:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as < G {
		goto aU
	}
	bF = G
aV:
	if as < d {
		goto aW
	}
	H = bF
aX:
	at = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if at < H {
		goto aY
	}
	bG = H
aZ:
	if at < d {
		goto a0
	}
	I = bG
a1:
	au = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if au < I {
		goto a2
	}
	bH = I
a3:
	if au < d {
		goto a4
	}
	J = bH
a5:
	av = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if av < J {
		goto a6
	}
	bI = J
a7:
	if av < d {
		goto a8
	}
	K = bI
a9:
	aw = bE + 4
	if g&536870908 != aw {
		G = K
		s = s + 16
		bE = aw
		goto aT
	}
	goto aB
aU:
	bF = as
	goto aV
aW:
	H = G
	goto aX
aY:
	bG = at
	goto aZ
a0:
	I = H
	goto a1
a2:
	bH = au
	goto a3
a4:
	J = I
	goto a5
a6:
	bI = av
	goto a7
a8:
	K = J
	goto a9
ax:
	bM = ay
	goto ay
az:
	az = L
	goto aA
d:
	if -1 < O {
		p = O
		q = P
		i = e
		r = o
		goto c
	}
	if 1 < uint64(cz) {
		goto ba
	}
	bU = -1
	switch base.I32_wrap_i64(cz) {
	default:
	case 1:
		p = bU
		q = 16906847
		i = e
		r = o
		goto c
	}
	p = bU
	q = 16934660
	i = e
	r = o
	goto c
Z:
	if bR == 4 {
		goto d
	}
	goto t
aa:
	cE = f
	goto ab
ac:
	bT = v
	goto ad
ba:
	cF = f + 2
	if 1 < uint64(cF) {
		goto bb
	}
	switch base.I32_wrap_i64(cF) {
	default:
	case 1:
		bV = 16906872
		goto B
	}
	bW = 16928294
bc:
	p = 1
	q = bW
	i = e
	r = o
	goto c
B:
	bW = bV
	goto bc
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&7<<2)+uint32(_consts[10])))
	bV = dw
	goto B
ae:
	dO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dO, q)
	a = m.M
	c = -1
	goto a
aj:
	ca = 17063712
	goto ak
al:
	aF = 0
	dE = *(*int32)(unsafe.Add(a, _consts[9]))
	if cb != 0 {
		goto bd
	}
	cd = dE
be:
	ce = 0
	T = Fn3416(m, w, cd, dC, ce, ce)
	a = m.M
	if T != 0 {
		goto bf
	}
	u = -1
n:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		U = u
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		U = u
		goto k
	}
	Fn2144(m, w)
	a = m.M
	U = u
	goto k
bf:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		u = aF
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		u = aF
		goto n
	}
	Fn2144(m, T)
	a = m.M
	u = aF
	goto n
bd:
	cd = cb
	goto be
ao:
	aK = y >> 3
	goto ap
as:
	if x&1 != 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	cw = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
	goto b
at:
	ct = dK
	goto au
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, bI, bJ, bK, bL, ai, j, bM, bN, bO, A, aj, k, d, e, ak int32
	var bP, bQ, B, b, bR, bS, bT, al, bU, bV, C, bW, bX, D, am, bY int32
	var E, bZ, b0, F, l, an, b1, b2, b3, f, b4, ao, ap, b5, b6, i int32
	var b7, b8, b9, aq, ar, G, as, H, n, I, at, o, au, av, ca, aw int32
	var ax, ay, cb, az, c, J, aA, aB, cc, aC, cd, aD, aE, ce, K, aF int32
	var L, aG, N, p, O, aH, q, aI, aJ, cf, aK, aL, aM, P, aN, aO int32
	var cg, aP, ch, aQ, aR, ci, Q, aS, R, aT, S, r, T, aU, s, aV int32
	var aW, cj, aX, aY, aZ, U, a0, a1, ck, a2, cl, a3, a4, cm, V, a5 int32
	var W, a6, X, t, Y, a7, u, a8, a9, ba, bb, bc, bd, cn, be, co int32
	var bf, cp, bg, v, bh, bi, bj, bk, bl, w, bm, cq, bn, bo, bp, bq int32
	var cr, x, br, cs, bs, bt, bu, bv, ct, y, bw, cu, bx, by, bz, bA int32
	var cv, bB, g, h, bC, cw, cx, bD int32
	var z, bE, cy, Z, aa, bF, cz, ab, ac, bG, cA, ad, ae, bH, cB, af int64
	var ag int64
	_, _ = bK, bO
	if l0 == 0 {
		goto o
	}
	ah = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+87))))
	if bJ&ah != 0 {
		goto p
	}
o:
	bK = 0
	bL = m.G0
	ai = 16
	j = bL - ai
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 2350
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	bO = Fn4108(m, bM, bN, 16879944, j)
	a = m.M
	m.G0 = j + ai
	return -1
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = 3
	k = A & aj
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[11]))))
	e = int32(uint32(A) >> (uint(aj) % 32))
	if e == 0 {
		B = ah
		goto q
	}
	if 572662311 < uint32(A) {
		goto r
	}
	ak = 2
	bP = *(*int32)(unsafe.Add(a, uint32(e<<(uint(ak)%32)+l0+8)))
	bQ = base.I32_div_u_s(e*30+d-base.I32_clz(bP)+1, d)
	B = bQ + base.B2i32(k == ak)
q:
	z = base.I64_extend_i32_u(d)
	if l2 != 0 {
		goto s
	}
	b = B
t:
	if l4 == 0 {
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bR) < 120 {
		goto v
	}
	if b == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if bS-bT < b {
		goto d
	}
c:
	if l5 == 0 {
		goto w
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	aq = b9
x:
	ar = aq + b
	if e == 0 {
		goto y
	}
	G = 0
	as = ar
	H = G
	n = G
	bE = 0
z:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+n<<2))))
	I = H + 30
	at = as
	Z = cy<<(uint(base.I64_extend_i32_u(H))%64) | bE
A:
	o = at + -1
	au = base.I32_wrap_i64(Z & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(au) < 10 {
		goto B
	}
	av = 87
C:
	ca = av + au
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ca)
	aw = I - d
	aa = int64(uint64(Z) >> (uint(z) % 64))
	if n < e+-1 {
		goto D
	}
	ax = base.B2i32(aa != 0)
E:
	if ax != 0 {
		I = aw
		at = o
		Z = aa
		goto A
	}
	ay = n + 1
	if ay != e {
		as = o
		H = aw
		n = ay
		bE = aa
		goto z
	}
	y = o
F:
	if l2 != 0 {
		goto G
	}
	bz = y
H:
	bA = 0
	if k != 2 {
		g = bA
		h = bA
		goto a
	}
	cv = 45
	*(*uint8)(unsafe.Add(a, uint32(bz+-1))) = uint8(cv)
	bB = 0
	g = bB
	h = bB
a:
	if l4 == 0 {
		goto I
	}
	bC = l4 + 20
	cw = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw + b
e:
	bD = 0
J:
	return bD
f:
	if l2 != 0 {
		goto K
	}
	bu = x
L:
	bv = 1
	if k != 2 {
		g = bv
		h = c
		goto a
	}
	ct = 45
	*(*uint8)(unsafe.Add(a, uint32(bu+-1))) = uint8(ct)
	g = bv
	h = c
	goto a
g:
	if l2 != 0 {
		goto M
	}
	bp = w
N:
	bq = 1
	if k != 2 {
		g = bq
		h = c
		goto a
	}
	cr = 45
	*(*uint16)(unsafe.Add(a, uint32(bp+-2))) = uint16(cr)
	g = bq
	h = c
	goto a
h:
	if l2 != 0 {
		goto O
	}
	bk = v
P:
	bl = 1
	if k != 2 {
		g = bl
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk+-4))) = 45
	g = bl
	h = c
	goto a
Q:
	bg = a5 + -4
	*(*int32)(unsafe.Add(a, uint32(bg))) = 48
	v = bg
	goto h
R:
	bf = aS + -2
	cp = 48
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(cp)
	w = bf
	goto g
S:
	be = aF + -1
	co = 48
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(co)
	x = be
	goto f
y:
	bd = ar + -1
	cn = 48
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cn)
	y = bd
	goto F
i:
	switch az + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	if l4 == 0 {
		goto V
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if a0&32 == 0 {
		goto W
	}
	if a0&64 != 0 {
		goto X
	}
	a1 = 28
Y:
	a2 = U + a1
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	V = a2 + cl<<2
j:
	a5 = V + b<<2
	if e == 0 {
		goto Q
	}
	W = 0
	a6 = a5
	X = W
	t = W
	bH = 0
aa:
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+t<<2))))
	Y = X + 30
	a7 = a6
	af = cB<<(uint(base.I64_extend_i32_u(X))%64) | bH
ab:
	u = a7 + -4
	a8 = base.I32_wrap_i64(af & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(a8) < 10 {
		goto ac
	}
	a9 = 87
ad:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_extend8_s(a9 + a8)
	ba = Y - d
	ag = int64(uint64(af) >> (uint(z) % 64))
	if t < e+-1 {
		goto ae
	}
	bb = base.B2i32(ag != 0)
af:
	if bb != 0 {
		Y = ba
		a7 = u
		af = ag
		goto ab
	}
	bc = t + 1
	if bc != e {
		a6 = u
		X = ba
		t = bc
		bH = ag
		goto aa
	}
	v = u
	goto h
w:
	cb = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	az = cb
	c = 0
	goto i
r:
	b8 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, b8, 16802908)
	a = m.M
	return -1
s:
	b = B + 2
	goto t
u:
	if l5 == 0 {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = *(*int32)(unsafe.Add(a, uint32(l5+256)))
	if C == 0 {
		D = l5
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l5+264)))
	if bW == 0 {
		goto ah
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C+20)))
	D = bX
k:
	am = 0
	bY = Fn746(m, l5, b)
	a = m.M
	if bY < am {
		l = am
		goto ai
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5+256)))
	if E == 0 {
		F = l5
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l5+264)))
	if bZ == 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = b0
l:
	l = F + (bV - D)
ai:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	if l != 0 {
		aq = l
		goto x
	}
	return -1
d:
	al = -1
	bU = Fn2996(m, l4, b, 120)
	a = m.M
	if bU != al {
		goto c
	}
	bD = al
	goto J
v:
	if b == 0 {
		goto c
	}
	goto d
ag:
	if b != 0 {
		goto ak
	}
	i = 20275416
b:
	if i != 0 {
		goto al
	}
	return -1
ah:
	D = C + 16
	goto k
aj:
	F = E + 16
	goto l
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	az = int32(uint32(b7)>>2) & 7
	c = i
	goto i
ak:
	an = 1
	if !(-1 < b) {
		b1 = 0
		b2 = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, b2, 16786371)
		a = m.M
		i = b1
		goto b
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(an))%32)))) {
		b3 = Fn4137(m)
		a = m.M
		i = b3
		goto b
	}
	f = Fn2372(m, 20+an*(b+1))
	a = m.M
	if f == 0 {
		b4 = Fn4137(m)
		a = m.M
		i = b4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20225472
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ao {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ao + 1
am:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	ap = f + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5&-256 | 4 | 64 | 32
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+b))) = uint8(b6)
	i = f
	goto b
B:
	av = 48
	goto C
D:
	ax = base.B2i32(d <= G-d+I)
	goto E
U:
	if l4 == 0 {
		goto an
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	aN = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if aN&32 == 0 {
		goto ao
	}
	if aN&64 != 0 {
		goto ap
	}
	aO = 28
aq:
	aP = P + aO
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Q = aP + ch<<1
m:
	aS = Q + b<<1
	if e == 0 {
		goto R
	}
	R = 0
	aT = aS
	S = R
	r = R
	bG = 0
as:
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+r<<2))))
	T = S + 30
	aU = aT
	ad = cA<<(uint(base.I64_extend_i32_u(S))%64) | bG
at:
	s = aU + -2
	aV = base.I32_wrap_i64(ad & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(aV) < 10 {
		goto au
	}
	aW = 87
av:
	cj = base.I32_extend8_s(aW + aV)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(cj)
	aX = T - d
	ae = int64(uint64(ad) >> (uint(z) % 64))
	if r < e+-1 {
		goto aw
	}
	aY = base.B2i32(ae != 0)
ax:
	if aY != 0 {
		T = aX
		aU = s
		ad = ae
		goto at
	}
	aZ = r + 1
	if aZ != e {
		aT = s
		S = aX
		r = aZ
		bG = ae
		goto as
	}
	w = s
	goto g
T:
	if l4 == 0 {
		goto ay
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	aA = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if aA&32 == 0 {
		goto az
	}
	if aA&64 != 0 {
		goto aA
	}
	aB = 28
aB:
	aC = J + aB
aC:
	cd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = aC + cd
n:
	aF = K + b
	if e == 0 {
		goto S
	}
	L = 0
	aG = aF
	N = L
	p = L
	bF = 0
aD:
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l0+12+p<<2))))
	O = N + 30
	aH = aG
	ab = cz<<(uint(base.I64_extend_i32_u(N))%64) | bF
aE:
	q = aH + -1
	aI = base.I32_wrap_i64(ab & base.I64_extend_i32_u(l1+255))
	if base.I32_extend8_s(aI) < 10 {
		goto aF
	}
	aJ = 87
aG:
	cf = aJ + aI
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cf)
	aK = O - d
	ac = int64(uint64(ab) >> (uint(z) % 64))
	if p < e+-1 {
		goto aH
	}
	aL = base.B2i32(ac != 0)
aI:
	if aL != 0 {
		O = aK
		aH = q
		ab = ac
		goto aE
	}
	aM = p + 1
	if aM != e {
		aG = q
		N = aK
		p = aM
		bF = ac
		goto aD
	}
	x = q
	goto f
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aD&32 == 0 {
		goto aJ
	}
	if aD&64 != 0 {
		goto aK
	}
	aE = 28
aL:
	K = c + aE
	goto n
az:
	cc = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aC = cc
	goto aC
aA:
	aB = 20
	goto aB
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = ce
	goto n
aK:
	aE = 20
	goto aL
aF:
	aJ = 48
	goto aG
aH:
	aL = base.B2i32(d <= L-d+O)
	goto aI
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ&32 == 0 {
		goto aM
	}
	if aQ&64 != 0 {
		goto aN
	}
	aR = 28
aO:
	Q = c + aR
	goto m
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aP = cg
	goto ar
ap:
	aO = 20
	goto aq
aM:
	ci = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Q = ci
	goto m
aN:
	aR = 20
	goto aO
au:
	aW = 48
	goto av
aw:
	aY = base.B2i32(d <= R-d+T)
	goto ax
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a3&32 == 0 {
		goto aP
	}
	if a3&64 != 0 {
		goto aQ
	}
	a4 = 28
aR:
	V = c + a4
	goto j
W:
	ck = *(*int32)(unsafe.Add(a, uint32(U+28)))
	a2 = ck
	goto Z
X:
	a1 = 20
	goto Y
aP:
	cm = *(*int32)(unsafe.Add(a, uint32(c+28)))
	V = cm
	goto j
aQ:
	a4 = 20
	goto aR
ac:
	a9 = 48
	goto ad
ae:
	bb = base.B2i32(d <= W-d+Y)
	goto af
O:
	bh = v + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = 48
	if l1 == 8 {
		goto aS
	}
	bi = 98
aT:
	if l1 == 16 {
		goto aU
	}
	bj = bi
aV:
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = bj
	bk = bh
	goto P
aS:
	bi = 111
	goto aT
aU:
	bj = 120
	goto aV
M:
	bm = w + -4
	cq = 48
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cq)
	if l1 == 8 {
		goto aW
	}
	bn = 98
aX:
	if l1 == 16 {
		goto aY
	}
	bo = bn
aZ:
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(bo)
	bp = bm
	goto N
aW:
	bn = 111
	goto aX
aY:
	bo = 120
	goto aZ
K:
	br = x + -2
	cs = 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(cs)
	if l1 == 8 {
		goto a0
	}
	bs = 98
a1:
	if l1 == 16 {
		goto a2
	}
	bt = bs
a3:
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(bt)
	bu = br
	goto L
a0:
	bs = 111
	goto a1
a2:
	bt = 120
	goto a3
G:
	bw = y + -2
	cu = 48
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cu)
	if l1 == 8 {
		goto a4
	}
	bx = 98
a5:
	if l1 == 16 {
		goto a6
	}
	by = bx
a7:
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(by)
	bz = bw
	goto H
a4:
	bx = 111
	goto a5
a6:
	by = 120
	goto a7
I:
	if g == 0 {
		cx = *(*int32)(unsafe.Add(a, uint32(l6)))
		*(*int32)(unsafe.Add(a, uint32(l6))) = cx + b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto e
}
func Fn2659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, aj, g, ak, h, al, i, am, j, an, k, ao, l, ap int32
	var n, aq, o, ar, p, as, q, at, r, au, s, av, t, aw, u, ax int32
	var v, ay, w, az, x, aA, y, aB, z, aC, A, aD, B, aE, C, aF int32
	var D, aG, E, aH, F, aI, G, aJ, H, aK, I, aL, J, aM, K, aN int32
	var L, aO, N, aP, O, aQ, P, aR, Q, aS, R, aT, S, aU, T, aV int32
	var U, aW, V, aX, W, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, X, br, Y, bs, Z, bt, aa, bu, ab, bv, bw, ac, bx, by int32
	var bz, bA, ad, bB, ae, bC, af, bD, ag, bE, ah, c, bF, b, bG, bH int32
	var bI, ai, bJ, bK int32
	_, _, _ = bI, bJ, bK
	d = 65535
	e = l1 & d
	if uint32(e+-5) < 79 {
		goto b
	}
	switch e {
	case 0, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 107, 108:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
		ah = d
	}
h:
	c = ah & 65535
	bF = m.G0
	b = bF - 48
	m.G0 = b
	if 110 < uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16790455
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = Fn4103(m, bH, 17027547, b)
	a = m.M
g:
	m.G0 = b + 48
a:
	return 0
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ag == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	return bE
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if af == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af+8)))
	return bD
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if ae == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	return bC
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if ad == 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	return bB
b:
	switch l1&65535 + -5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	case 20:
		goto D
	case 21:
		goto E
	case 22:
		goto F
	case 23:
		goto G
	case 24:
		goto H
	case 25:
		goto I
	case 26:
		goto J
	case 27:
		goto K
	case 28:
		goto L
	case 29:
		goto M
	case 30:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 34:
		goto R
	case 35:
		goto S
	case 36:
		goto T
	case 37:
		goto U
	case 38:
		goto V
	case 39:
		goto W
	case 40:
		goto X
	case 41:
		goto Y
	case 42:
		goto Z
	case 43:
		goto aa
	case 44:
		goto ab
	case 45:
		goto ac
	case 46:
		goto ad
	case 47:
		goto ae
	case 48:
		goto af
	case 49:
		goto ag
	case 50:
		goto ah
	case 51:
		goto ai
	case 52:
		goto aj
	case 53:
		goto ak
	case 54:
		goto al
	case 55:
		goto am
	case 56:
		goto an
	case 57:
		goto ao
	case 58:
		goto ap
	case 59:
		goto aq
	case 60:
		goto ar
	case 61:
		goto as
	case 62:
		goto at
	case 63:
		goto au
	case 64:
		goto av
	case 65:
		goto aw
	case 66:
		goto ax
	case 67:
		goto ay
	case 68:
		goto az
	case 69:
		goto aA
	case 70:
		goto aB
	case 71:
		goto aC
	case 72:
		goto aD
	case 73:
		goto aE
	case 74:
		goto aF
	case 75:
		goto aG
	case 76:
		goto aH
	case 77:
		goto aI
	case 78:
	default:
		ah = l1
		goto h
	case 83:
		goto c
	case 84:
		goto d
	case 85:
		goto e
	case 86:
		goto f
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if bz&2 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	return bA
aI:
	by = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	return by
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ac == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	return bx
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+196)))
	return bw
aF:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ab == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	return bv
aE:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aa == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	return bu
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if Z == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	return bt
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if Y == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y+140)))
	return bs
aB:
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if X == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(X+136)))
	return br
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	return bq
az:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	return bp
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	return bo
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	return bn
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	return bm
av:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	return bl
au:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	return bk
at:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	return bj
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return bi
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	return bh
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	return bg
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	return bf
ao:
	be = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	return be
an:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	return bd
am:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	return bc
al:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	return bb
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	return ba
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	return a9
ai:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	return a8
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+140)))
	return a7
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	return a6
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+188)))
	return a5
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	return a4
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	return a3
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	return a2
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	return a1
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	return a0
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	return aZ
Y:
	W = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if W == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(W+8)))
	return aY
X:
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if V == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	return aX
W:
	U = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if U == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(U+12)))
	return aW
V:
	T = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if T == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(T+36)))
	return aV
U:
	S = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if S == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S+32)))
	return aU
T:
	R = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if R == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	return aT
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if Q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	return aS
R:
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if P == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P+20)))
	return aR
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if O == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O+56)))
	return aQ
P:
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if N == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(N+120)))
	return aP
O:
	L = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if L == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	return aO
N:
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if K == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K+48)))
	return aN
M:
	J = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if J == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(J+12)))
	return aM
L:
	I = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if I == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I+20)))
	return aL
K:
	H = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if H == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(H+28)))
	return aK
J:
	G = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if G == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G+60)))
	return aJ
I:
	F = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if F == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F+24)))
	return aI
H:
	E = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if E == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+8)))
	return aH
G:
	D = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if D == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D+44)))
	return aG
F:
	C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if C == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C+40)))
	return aF
E:
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if B == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B+64)))
	return aE
D:
	A = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A+108)))
	return aD
C:
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if z == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z+128)))
	return aC
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if y == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y+80)))
	return aB
A:
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if x == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x+100)))
	return aA
z:
	w = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if w == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(w+88)))
	return az
y:
	v = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if v == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v+92)))
	return ay
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if u == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u+112)))
	return ax
w:
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t+84)))
	return aw
v:
	s = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if s == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(s+96)))
	return av
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if r == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(r+124)))
	return au
t:
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if q == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q+104)))
	return at
s:
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if p == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(p+76)))
	return as
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if o == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o+132)))
	return ar
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if n == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n+116)))
	return aq
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l+72)))
	return ap
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if k == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k+16)))
	return ao
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if j == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j+36)))
	return an
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+52)))
	return am
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if h == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	return al
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if g == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+32)))
	return ak
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if f == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	return aj
i:
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == 65535 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
		bJ = Fn4103(m, ai, 17023624, b+16)
		a = m.M
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16790455
	bK = Fn4103(m, ai, 16787010, b+32)
	a = m.M
	goto g
}
func Fn3602(m *base.Module, l0 int32) int32 {
	a := m.M
	var b5, b, b6, c, aF, b7, aG, b8, aH, aI, b9, aJ, ca, aK, P, e int32
	var cb, cc, aL, cd, aM, ce, aN, cf, cg, ch, ci, cj, ck, cl, p, n int32
	var aO, cm, q, Q, cn, co, aP, aQ, aj, cp, aR, aS, x, ak, aT, aU int32
	var r, cq, cr, aV, aW, aX, al, cs, f, R, ct, cu, cv, g, aY, cw int32
	var cx, aZ, cy, l, a0, a1, y, cz, a2, a3, i, j, a4, a5, a6, a7 int32
	var a8, a9, ba, cA, cB, cC, S, bb, cD, am, cE, cF, bc, cG, cH, cI int32
	var T, d, bd, cJ, U, V, W, an, z, be, ao, X, cK, cL, bf, cM int32
	var ap, cN, bg, A, cO, cP, bh, bi, bj, bk, k, aq, ar, bl, bm, bn int32
	var bo, as, Y, B, Z, aa, ab, bp, s, at, cQ, au, bq, br, av, ac int32
	var bs, bt, bu, cR, aw, cS, t, C, cT, ad, D, bv, cU, ax, bw, bx int32
	var ay, ae, by, bz, bA, cV, az, cW, bB, cX, bC, bD, E, cY, bE, bF int32
	var aA, cZ, F, bG, c0, bH, bI, G, H, I, u, bJ, bK, bL, c1, c2 int32
	var c3, aB, bM, c4, c5, bN, c6, bO, bP, c7, bQ, bR, c8, aC, bS, bT int32
	var bU, c9, bV, da, db, bW, bX, bY, af, bZ, b0, v, J, K, L, N int32
	var O, b1, b2, aD, dc, h, ag, dd, de, df, ah, w, o, ai, b3, b4 int32
	var aE int32
	_ = cj
	b5 = m.G0
	b = b5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn451(m, b6, b+64)
	a = m.M
	if c != 67 {
		goto B
	}
	aF = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aG == aF {
		aH = aF
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = b8
C:
	if aH != 0 {
		goto a
	}
	aI = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aJ == aI {
		aK = aI
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = ca
D:
	if aK != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+32)))
	switch cb + -11 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		p = P
		n = 16890089
		goto c
	default:
	case 4:
		goto G
	case 7:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 14:
		goto K
	}
	p = P
	n = 16862490
c:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(e+8)))
	q = Fn3050(m, aO, aO^-1+cm, 0, 16936858, 0)
	a = m.M
	if q == 0 {
		goto a
	}
	Q = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = cn - co
	aQ = -1
	aj = Fn3115(m, q)
	a = m.M
	if aj == Q {
		r = aQ
		goto f
	}
	cp = Fn12685(m, aj)
	a = m.M
	aR = cp + 1
	if aP < aR {
		goto L
	}
	aS = aR
M:
	x = Fn3123(m, aj, aS, 16936858)
	a = m.M
	if x == 0 {
		r = aQ
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		r = ak
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		r = ak
		goto f
	}
	Fn2144(m, x)
	a = m.M
	r = ak
f:
	if r != -1 {
		goto N
	}
	i = 0
	j = Q
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto s
	}
	Fn2144(m, q)
	a = m.M
s:
	if i == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	if j == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
a:
	af = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if af == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bZ {
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	if b0 != 0 {
		goto h
	}
	Fn2144(m, af)
	a = m.M
h:
	aE = 0
t:
	m.G0 = b + 96
	return aE
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if ai == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b4
	if b4 != 0 {
		goto i
	}
	Fn2144(m, ai)
	a = m.M
i:
	if w != 0 {
		aE = o
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	aE = o
	goto t
e:
	b1 = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+56))) = k
	*(*int32)(unsafe.Add(a, uint32(b+52))) = O
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	b2 = 17037654
	aD = 0
	dc = m.G0
	h = dc - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b2
	ag = Fn4648(m, b2, aD)
	a = m.M
	if ag < aD {
		ah = aD
		goto j
	}
	if ag != 0 {
		goto O
	}
	ah = 20198636
j:
	m.G0 = h + 16
	w = v
	o = ah
	goto b
E:
	Fn4116(m, P, 16793461)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(e+2284)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+464)))
	da = *(*int32)(unsafe.Add(a, uint32(e+8)))
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = da - db
	bX = 0
	if bX < bW {
		goto P
	}
	bY = bX
Q:
	Fn4157(m, c9, bV, bY, bV, -1)
	a = m.M
	goto a
B:
	ba = l0 + 12
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cA == 0 {
		goto R
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, cC, 16989013)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	w = c
	o = cB
	goto b
K:
	p = P
	n = 16866770
	goto c
I:
	cl = *(*int32)(unsafe.Add(a, _consts[16]))
	p = cl
	n = 16881221
	goto c
H:
	ck = *(*int32)(unsafe.Add(a, _consts[17]))
	p = ck
	n = 16881170
	goto c
G:
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	cj = Fn1132(m, ci)
	a = m.M
	goto a
F:
	aL = 0
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	aM = *(*int32)(unsafe.Add(a, uint32(cd+88)))
	if aM == aL {
		aN = aL
		goto S
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = ce
S:
	if aN != 0 {
		goto a
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[18]))
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, ch, cg, cf)
	a = m.M
	goto a
J:
	cc = *(*int32)(unsafe.Add(a, _consts[16]))
	p = cc
	n = 16893685
	goto c
N:
	cq = *(*int32)(unsafe.Add(a, uint32(e+2284)))
	cr = *(*int32)(unsafe.Add(a, uint32(e+464)))
	aV = 20198636
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	aW = 16
	*(*int32)(unsafe.Add(a, uint32(b+aW))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	aX = 17037615
	al = 0
	cs = m.G0
	f = cs - aW
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aX
	R = Fn4648(m, aX, al)
	a = m.M
	if R < al {
		g = al
		goto k
	}
	if R != 0 {
		goto T
	}
	g = 20198636
k:
	m.G0 = f + 16
	if g != 0 {
		goto U
	}
	i = 0
	j = Q
	goto d
L:
	aS = aP
	goto M
U:
	aY = Fn12685(m, n)
	a = m.M
	if -1 < aY {
		goto V
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, cx, 16900328)
	a = m.M
	l = cw
W:
	if l == 0 {
		i = g
		j = Q
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
Y:
	y = Fn2574(m, l, g)
	a = m.M
	if y != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4107(m, cz, p, y)
		a = m.M
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		i = g
		j = y
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		i = g
		j = y
		goto d
	}
	Fn2144(m, l)
	a = m.M
	i = g
	j = y
	goto d
T:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ct
	if R == 1 {
		cu = Fn4649(m, f+8, f+4)
		a = m.M
		g = cu
		goto k
	}
	cv = Fn4650(m, f+8, f+4, 0, R)
	a = m.M
	g = cv
	goto k
V:
	aZ = 0
	cy = Fn3050(m, n, aY, 1, aZ, aZ)
	a = m.M
	l = cy
	goto W
R:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bb != 0 {
		goto aa
	}
Z:
	cD = *(*int32)(unsafe.Add(a, _consts[19]))
	d = cD
ab:
	if d != 0 {
		goto ac
	}
	w = c
	o = 0
	goto b
aa:
	am = bb - S
	if -1 < am {
		goto ad
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, cF, 16907809)
	a = m.M
	T = cE
l:
	d = T
	goto ab
ad:
	if S != 0 {
		bc = 0
		cG = Fn3050(m, S, am, 1, bc, bc)
		a = m.M
		T = cG
		goto l
	}
	if am == 0 {
		T = 20275416
		goto l
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, cI, 16907861)
	a = m.M
	T = cH
	goto l
ac:
	switch c {
	case 0:
		goto u
	default:
		U = 0
	case 6:
		goto ae
	}
af:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch c + -60 {
	case 0, 3:
		goto ag
	case 1, 2:
		W = V
		an = U
		goto m
	default:
	}
	if c != 3 {
		W = V
		an = U
		goto m
	}
ag:
	z = V
	be = V + 2712
	ao = U
ah:
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if ao == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	if cK == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	k = cL
	aq = 0
w:
	if k != 0 {
		goto ai
	}
	ar = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		w = c
		o = ar
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		w = c
		o = ar
		goto b
	}
	Fn2144(m, d)
	a = m.M
	w = c
	o = ar
	goto b
m:
	z = W
	be = W + 2708
	ao = an
	goto ah
u:
	U = 1
	goto af
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd+32)))
	if cJ != 11 {
		W = bd
		an = 0
		goto m
	}
	goto u
v:
	bf = 1
	cM = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = cM - X
	if ap < bf {
		bg = ap
		goto aj
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	bg = ap - base.B2i32(cN != 0)
aj:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(z+464)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cO == cP {
		k = A
		aq = bf
		goto w
	}
	if A == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto n
	}
	Fn2144(m, A)
	a = m.M
n:
	bj = 0
	bk = Fn3050(m, X, bg, 0, 16936858, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = bk
	k = bk
	aq = bj
	goto w
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = 468
	switch c + -60 {
	case 0, 3:
		as = bo
		goto x
	case 1, 2:
		goto ak
	default:
	}
	if c == 3 {
		as = bo
		goto x
	}
ak:
	as = 464
x:
	Y = *(*int32)(unsafe.Add(a, uint32(bn+464)))
	B = *(*int32)(unsafe.Add(a, uint32(bn+as)))
	Z = -1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		t = Z
		C = Z
		goto o
	}
	bp = -1
	if uint32(ab) < uint32(X) {
		t = bp
		C = bp
		goto o
	}
	s = ab - X
	if aq != 0 {
		goto al
	}
	at = 0
	cQ = Fn3115(m, k)
	a = m.M
	if s <= at {
		bu = at
		goto am
	}
	au = at
	bq = 0
an:
	br = int32(*(*int8)(unsafe.Add(a, uint32(cQ+au))))
	if -1 < br {
		ac = 1
		goto p
	}
	av = br & 255
	if av&224 != 192 {
		goto ao
	}
	ac = 2
p:
	bs = bq + 1
	bt = au + ac
	if bt < s {
		au = bt
		bq = bs
		goto an
	}
	bu = bs
am:
	aw = bu
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = s - aw
	t = aw
	C = s
o:
	if aa == 0 {
		F = Z
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(cT+2708)))
	if uint32(aa) < uint32(ad) {
		F = Z
		goto q
	}
	D = aa - ad
	if B != Y {
		goto aq
	}
	bv = l0 + 28
	cU = Fn3115(m, k)
	a = m.M
	if D <= C {
		bA = 0
		goto ar
	}
	ax = C
	bw = 0
as:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(cU+ax))))
	if -1 < bx {
		ae = 1
		goto r
	}
	ay = bx & 255
	if ay&224 != 192 {
		goto at
	}
	ae = 2
r:
	by = bw + 1
	bz = ax + ae
	if bz < D {
		ax = bz
		bw = by
		goto as
	}
	bA = by
ar:
	az = bA
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aa - (az + ab) + cW
	F = az + t
q:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = B
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[20])))
	if c0 == 0 {
		v = c
		J = d
		K = B
		L = t
		N = Y
		O = F
		goto e
	}
	if ao == 0 {
		G = B
		H = t
		I = Y
		u = F
		goto av
	}
	bH = 0
	bI = B + 1
	G = bI
	H = bH
	I = bI
	u = bH
av:
	if 48 <= uint32(c+-7) {
		goto aw
	}
	v = 55
	J = d
	K = G
	L = H
	N = I
	O = u
	goto e
al:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = s - cS
	C = s
	goto o
ax:
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cR, 16935622)
	a = m.M
	aw = -1
	goto ap
ao:
	if av&240 == 224 {
		ac = 3
		goto p
	}
	if av&248 != 240 {
		goto ax
	}
	ac = 4
	goto p
aq:
	bB = l0 + 28
	cX = Fn12685(m, ad)
	a = m.M
	bC = cX + 1
	if D < bC {
		goto ay
	}
	bD = bC
az:
	E = Fn3123(m, ad, bD, 16936858)
	a = m.M
	if E != 0 {
		goto aA
	}
	aA = -1
aB:
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = D - aA + cZ
	F = aA
	goto q
aC:
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cV, 16935622)
	a = m.M
	az = -1
	goto au
at:
	if ay&240 == 224 {
		ae = 3
		goto r
	}
	if ay&248 != 240 {
		goto aC
	}
	ae = 4
	goto r
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto y
	}
	Fn2144(m, E)
	a = m.M
y:
	aA = cY
	goto aB
ay:
	bD = D
	goto az
aw:
	if c == 66 {
		goto aD
	}
	if c != 4 {
		v = c
		J = d
		K = G
		L = H
		N = I
		O = u
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto z
	}
	Fn2144(m, d)
	a = m.M
z:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	if c1 != 0 {
		bP = d
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if c3 == 13 {
		goto aF
	}
	aB = 17063705
aG:
	bM = Fn12685(m, aB)
	a = m.M
	if -1 < bM {
		goto aH
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, c5, 16900328)
	a = m.M
	bO = c4
aI:
	bP = bO
aE:
	aC = bP
	bS = u + 1
aJ:
	if aC != 0 {
		v = c
		J = aC
		K = G
		L = H
		N = I
		O = bS
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
aD:
	c7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[21])))
	if c7 != 0 {
		goto aK
	}
	v = 66
	J = d
	K = G
	L = H
	N = I
	O = u
	goto e
aF:
	aB = 17059326
	goto aG
aH:
	bN = 0
	c6 = Fn3050(m, aB, bM, 1, bN, bN)
	a = m.M
	bO = c6
	goto aI
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	c8 = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = c8
	bS = u
	goto aJ
P:
	bY = bW
	goto Q
O:
	dd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dd
	if ag == 1 {
		de = Fn4649(m, h+8, h+4)
		a = m.M
		ah = de
		goto j
	}
	df = Fn4650(m, h+8, h+4, 0, ag)
	a = m.M
	ah = df
	goto j
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dh, h, Z, di, dj, aC, dk, dl, dm, c, dn, aa, do, dp, dq, dr int32
	var ds, w, ab, dt, du, aD, dv, aE, dw, aF, dx, aG, i, ac, dy, aH int32
	var aI, x, aJ, aK, y, aL, aM, aN, dz, z, ad, dA, dB, aO, dC, aP int32
	var dD, aQ, dE, aR, j, ae, dF, aS, aT, A, aU, aV, B, aW, aX, aY int32
	var dG, C, af, dH, dI, aZ, dJ, a0, dK, a1, dL, a2, k, ag, dM, a3 int32
	var a4, D, a5, a6, E, a7, a8, a9, dN, F, ah, dO, dP, ba, dQ, bb int32
	var dR, bc, dS, bd, l, ai, dT, be, bf, G, bg, bh, H, bi, bj, bk int32
	var dU, I, bl, dV, dW, bm, dX, bn, dY, bo, d, dZ, d0, J, bp, d1 int32
	var d2, bq, br, aj, bs, d3, bt, d4, bu, bv, n, ak, d5, bw, bx, K int32
	var by, bz, L, bA, bB, bC, d6, d7, d8, bD, o, d9, ea, al, bE, am int32
	var bF, an, eb, bG, bH, ec, ao, ap, bI, bJ, bK, bL, ed, bM, ee, bN int32
	var ef, N, bO, eg, eh, bP, ei, bQ, ej, bR, e, ek, el, O, bS, em int32
	var en, bT, bU, aq, bV, eo, bW, ep, bX, bY, p, ar, eq, bZ, b0, P int32
	var b1, b2, Q, b3, b4, b5, er, es, et, b6, q, eu, ev, as, b7, at int32
	var b8, au, ew, b9, ca, ex, av, aw, cb, cc, cd, ce, ey, cf, ez, cg int32
	var eA, eB, eC, R, eD, ch, ci, cj, ck, eE, ax, ay, cl, eF, S, cm int32
	var cn, eG, co, T, cp, eH, cq, eI, cr, cs, eJ, ct, eK, cu, cv, eL int32
	var cw, eM, cx, r, cy, eN, eO, cz, eP, eQ, eR, eS, eT, s, cA, cB int32
	var eU, eV, t, eW, eX, cC, cD, g, cE, eY, cF, az, eZ, cG, cH, cI int32
	var cJ, e0, cK, e1, cL, cM, f, e2, e3, U, cN, e4, e5, cO, cP, aA int32
	var cQ, e6, cR, e7, cS, cT, u, aB, e8, cU, cV, V, cW, cX, W, cY int32
	var cZ, c0, e9, X, fa, fb, fc, c1, c2, fd, c3, c4, c5, fe, c6, c7 int32
	var c8, ff, c9, fg, da, fh, fi, fj, fk, db, dc, b int32
	var dd, de float64
	var fl, df, Y, fm, dg, v int64
	_ = fj
	dh = m.G0
	h = dh - 16
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Z&8 == 0 {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, di, 16972189)
	a = m.M
	b = -1
a:
	m.G0 = h + 16
	return b
P:
	dj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = l0 + dj
	if Z&16 == 0 {
		c = aC
		goto Q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+20)))
	dm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aC + (dl*dm+3)&-4
Q:
	if Z&1 != 0 {
		dn = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, dn, 16912682)
		a = m.M
		b = -1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l2 != 0 {
		goto R
	}
	switch aa + -6 {
	case 0, 10:
		goto r
	default:
	}
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, do, 16912783)
	a = m.M
	b = -1
	goto a
b:
	b = 0
	goto a
c:
	if r == 0 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	goto b
S:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fk)
	goto b
T:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fh
	fi = *(*int32)(unsafe.Add(a, _consts[8]))
	fj = Fn4103(m, fi, 16858540, h)
	a = m.M
	b = -1
	goto a
U:
	cM = -1
	f = Fn507(m, l2)
	a = m.M
	if f == 0 {
		b = cM
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if e2&3 != 2 {
		goto V
	}
	e3 = m.G0
	U = e3 - 16
	m.G0 = U
	cN = Fn1653(m, f, U+12)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if e4 == 0 {
		goto W
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, e5, 16900847)
	a = m.M
W:
	m.G0 = U + 16
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto s
	}
	Fn2144(m, f)
	a = m.M
s:
	aA = -1
	if cN != aA {
		goto X
	}
	cQ = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[4]))
	cR = *(*int32)(unsafe.Add(a, uint32(e6+88)))
	if cR == cQ {
		cS = cQ
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	cS = e7
Y:
	if cS != 0 {
		b = aA
		goto a
	}
X:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(cN)
	cT = *(*int32)(unsafe.Add(a, _consts[9]))
	u = Fn3052(m, 16945627)
	a = m.M
	if u != 0 {
		goto Z
	}
	c0 = -1
aa:
	if -1 < c0 {
		goto b
	}
	b = aA
	goto a
ab:
	eV = m.G0
	t = eV - 16
	m.G0 = t
	if l2 != 0 {
		goto ac
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	Y = -1
t:
	m.G0 = t + 16
	if Y != -1 {
		goto u
	}
	cJ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[4]))
	cK = *(*int32)(unsafe.Add(a, uint32(e0+88)))
	if cK == cJ {
		cL = cJ
		goto ad
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = e1
ad:
	if cL == 0 {
		goto u
	}
	b = -1
	goto a
ae:
	eU = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, eU, 16912682)
	a = m.M
	b = -1
	goto a
af:
	cz = Fn3114(m, l2, h+12)
	a = m.M
	if cz == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eP != 1 {
		goto v
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eQ)
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 == 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cy {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cy + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	goto c
R:
	switch aa {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
	case 5, 13:
		goto ae
	case 6, 16:
		goto r
	case 7:
		goto af
	case 8:
		goto am
	case 9:
		goto an
	case 10:
		goto ao
	case 11:
		goto ap
	case 12:
		goto aq
	case 14:
		goto ar
	default:
		goto T
	case 17:
		goto ab
	case 18:
		goto U
	case 19:
		goto as
	}
	de = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(de, float64(-1)) != 0 {
		goto w
	}
	cv = 0
	eL = *(*int32)(unsafe.Add(a, _consts[4]))
	cw = *(*int32)(unsafe.Add(a, uint32(eL+88)))
	if cw == cv {
		cx = cv
		goto at
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cw+4)))
	cx = eM
at:
	if cx == 0 {
		goto w
	}
	b = -1
	goto a
al:
	dd = Fn1341(m, l2)
	a = m.M
	if base.F64_ne(dd, float64(-1)) != 0 {
		goto x
	}
	cs = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[4]))
	ct = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if ct == cs {
		cu = cs
		goto au
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	cu = eK
au:
	if cu == 0 {
		goto x
	}
	b = -1
	goto a
as:
	if l2 != 0 {
		goto av
	}
	Fn4147(m, 16960771, 714)
	a = m.M
y:
	co = -1
aw:
	T = co
z:
	if T != -1 {
		goto ax
	}
	cp = 0
	eH = *(*int32)(unsafe.Add(a, _consts[4]))
	cq = *(*int32)(unsafe.Add(a, uint32(eH+88)))
	if cq == cp {
		cr = cp
		goto ay
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	cr = eI
ay:
	if cr != 0 {
		b = -1
		goto a
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto b
aq:
	e = Fn507(m, l2)
	a = m.M
	if e != 0 {
		goto az
	}
	b = -1
	goto a
ak:
	ef = m.G0
	N = ef - 16
	m.G0 = N
	bO = Fn1653(m, l2, N+12)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if eg == 0 {
		goto aA
	}
	eh = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eh, 16900847)
	a = m.M
aA:
	m.G0 = N + 16
	if bO != -1 {
		goto aB
	}
	bP = 0
	ei = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = *(*int32)(unsafe.Add(a, uint32(ei+88)))
	if bQ == bP {
		bR = bP
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = ej
aC:
	if bR != 0 {
		b = -1
		goto a
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	goto b
ap:
	d = Fn507(m, l2)
	a = m.M
	if d != 0 {
		goto aD
	}
	b = -1
	goto a
aj:
	dU = m.G0
	I = dU - 16
	m.G0 = I
	bl = Fn1653(m, l2, I+12)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dV == 0 {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, dW, 16900847)
	a = m.M
aE:
	m.G0 = I + 16
	if bl != -1 {
		goto aF
	}
	bm = 0
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = *(*int32)(unsafe.Add(a, uint32(dX+88)))
	if bn == bm {
		bo = bm
		goto aG
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = dY
aG:
	if bo != 0 {
		b = -1
		goto a
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	goto b
ao:
	dN = m.G0
	F = dN - 16
	m.G0 = F
	ah = Fn1653(m, l2, F+12)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dO == 0 {
		goto aH
	}
	dP = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, dP, 16900847)
	a = m.M
aH:
	m.G0 = F + 16
	if ah != -1 {
		goto aI
	}
	ba = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = *(*int32)(unsafe.Add(a, uint32(dQ+88)))
	if bb == ba {
		bc = ba
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = dR
aJ:
	if bc != 0 {
		b = -1
		goto a
	}
	dS = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dS)
aK:
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	l = Fn3052(m, 16789402)
	a = m.M
	if l != 0 {
		goto aL
	}
	bk = -1
aM:
	if 0 <= bk {
		goto b
	}
	b = -1
	goto a
ai:
	dG = m.G0
	C = dG - 16
	m.G0 = C
	af = Fn1653(m, l2, C+12)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dH == 0 {
		goto aN
	}
	dI = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, dI, 16900847)
	a = m.M
aN:
	m.G0 = C + 16
	if af != -1 {
		goto aO
	}
	aZ = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if a0 == aZ {
		a1 = aZ
		goto aP
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = dK
aP:
	if a1 != 0 {
		b = -1
		goto a
	}
	dL = 65535
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dL)
	goto b
an:
	dz = m.G0
	z = dz - 16
	m.G0 = z
	ad = Fn1653(m, l2, z+12)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if dA == 0 {
		goto aQ
	}
	dB = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, dB, 16900847)
	a = m.M
aQ:
	m.G0 = z + 16
	if ad != -1 {
		goto aR
	}
	aO = 0
	dC = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = *(*int32)(unsafe.Add(a, uint32(dC+88)))
	if aP == aO {
		aQ = aO
		goto aS
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = dD
aS:
	if aQ != 0 {
		b = -1
		goto a
	}
	dE = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dE)
aT:
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	j = Fn3052(m, 16872629)
	a = m.M
	if j != 0 {
		goto aU
	}
	aY = -1
aV:
	if 0 <= aY {
		goto b
	}
	b = -1
	goto a
am:
	ds = m.G0
	w = ds - 16
	m.G0 = w
	ab = Fn1653(m, l2, w+12)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if dt == 0 {
		goto aW
	}
	du = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, du, 16900847)
	a = m.M
aW:
	m.G0 = w + 16
	if ab != -1 {
		goto aX
	}
	aD = 0
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if aE == aD {
		aF = aD
		goto aY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = dw
aY:
	if aF != 0 {
		b = -1
		goto a
	}
	dx = 255
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dx)
	goto b
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if dp != 20150792 {
		dq = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, dq, 16892664)
		a = m.M
		b = -1
		goto a
	}
	if l2 != 20150616 {
		goto S
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dr)
	goto b
aX:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ab)
	if 4294967039 < uint32(ab+-128) {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	i = Fn3052(m, 16872588)
	a = m.M
	if i != 0 {
		goto aZ
	}
	aN = -1
a0:
	if 0 <= aN {
		goto b
	}
	b = -1
	goto a
aZ:
	ac = 0
	dy = *(*int32)(unsafe.Add(a, _consts[9]))
	if aG != 0 {
		goto a1
	}
	aH = dy
a2:
	aI = 0
	x = Fn3416(m, i, aH, 1, aI, aI)
	a = m.M
	if x != 0 {
		goto a3
	}
	y = -1
e:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto A
	}
	Fn2144(m, i)
	a = m.M
A:
	aN = y
	goto a0
a3:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		y = ac
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		y = ac
		goto e
	}
	Fn2144(m, x)
	a = m.M
	y = ac
	goto e
a1:
	aH = aG
	goto a2
aR:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	if uint32(ad) < 256 {
		goto b
	}
	goto aT
aU:
	ae = 0
	dF = *(*int32)(unsafe.Add(a, _consts[9]))
	if aR != 0 {
		goto a4
	}
	aS = dF
a5:
	aT = 0
	A = Fn3416(m, j, aS, 1, aT, aT)
	a = m.M
	if A != 0 {
		goto a6
	}
	B = -1
f:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto B
	}
	Fn2144(m, j)
	a = m.M
B:
	aY = B
	goto aV
a6:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		B = ae
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		B = ae
		goto f
	}
	Fn2144(m, A)
	a = m.M
	B = ae
	goto f
a4:
	aS = aR
	goto a5
aO:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(af)
	if 4294901759 < uint32(af+-32768) {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	k = Fn3052(m, 16789350)
	a = m.M
	if k != 0 {
		goto a7
	}
	a9 = -1
a8:
	if 0 <= a9 {
		goto b
	}
	b = -1
	goto a
a7:
	ag = 0
	dM = *(*int32)(unsafe.Add(a, _consts[9]))
	if a2 != 0 {
		goto a9
	}
	a3 = dM
ba:
	a4 = 0
	D = Fn3416(m, k, a3, 1, a4, a4)
	a = m.M
	if D != 0 {
		goto bb
	}
	E = -1
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto C
	}
	Fn2144(m, k)
	a = m.M
C:
	a9 = E
	goto a8
bb:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		E = ag
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		E = ag
		goto g
	}
	Fn2144(m, D)
	a = m.M
	E = ag
	goto g
a9:
	a3 = a2
	goto ba
aI:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ah)
	if uint32(ah) < 65536 {
		goto b
	}
	goto aK
aL:
	ai = 0
	dT = *(*int32)(unsafe.Add(a, _consts[9]))
	if bd != 0 {
		goto bc
	}
	be = dT
bd:
	bf = 0
	G = Fn3416(m, l, be, 1, bf, bf)
	a = m.M
	if G != 0 {
		goto be
	}
	H = -1
h:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto D
	}
	Fn2144(m, l)
	a = m.M
D:
	bk = H
	goto aM
be:
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		H = ai
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		H = ai
		goto h
	}
	Fn2144(m, G)
	a = m.M
	H = ai
	goto h
bc:
	be = bd
	goto bd
aD:
	dZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dZ&3 != 2 {
		goto bf
	}
	d0 = m.G0
	J = d0 - 16
	m.G0 = J
	bp = Fn1653(m, d, J+12)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if d1 == 0 {
		goto bg
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, d2, 16900847)
	a = m.M
bg:
	m.G0 = J + 16
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto E
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto E
	}
	Fn2144(m, d)
	a = m.M
E:
	aj = -1
	if bp != aj {
		goto bh
	}
	bs = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = *(*int32)(unsafe.Add(a, uint32(d3+88)))
	if bt == bs {
		bu = bs
		goto bi
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	bu = d4
bi:
	if bu != 0 {
		b = aj
		goto a
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn3052(m, 16945627)
	a = m.M
	if n != 0 {
		goto bj
	}
	bC = -1
bk:
	if -1 < bC {
		goto b
	}
	b = aj
	goto a
bf:
	if d != 0 {
		goto bl
	}
	Fn4147(m, 16960771, 763)
	a = m.M
i:
	ao = -1
F:
	ap = ao
bm:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto G
	}
	Fn2144(m, d)
	a = m.M
G:
	bK = -1
	if ap != bK {
		goto bn
	}
	bL = 0
	ed = *(*int32)(unsafe.Add(a, _consts[4]))
	bM = *(*int32)(unsafe.Add(a, uint32(ed+88)))
	if bM == bL {
		bN = bL
		goto bo
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	bN = ee
bo:
	if bN != 0 {
		b = bK
		goto a
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	goto b
bj:
	ak = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[9]))
	if bv != 0 {
		goto bp
	}
	bw = d5
bq:
	bx = 0
	K = Fn3416(m, n, bw, 1, bx, bx)
	a = m.M
	if K != 0 {
		goto br
	}
	L = -1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto H
	}
	Fn2144(m, n)
	a = m.M
H:
	bC = L
	goto bk
br:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		L = ak
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		L = ak
		goto j
	}
	Fn2144(m, K)
	a = m.M
	L = ak
	goto j
bp:
	bw = bv
	goto bq
bl:
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+87))))
	if d7&1 == 0 {
		d8 = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, d8, 16951298)
		a = m.M
		goto i
	}
	bD = 8
	o = *(*int32)(unsafe.Add(a, uint32(d+bD)))
	if !(uint32(bD) < uint32(o&-5)) {
		d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ap = d9 * (1 - o&3)
		goto bm
	}
	if o&3 == 2 {
		ea = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4116(m, ea, 16791257)
		a = m.M
		goto i
	}
	al = int32(uint32(o) >> 3)
	bE = *(*int32)(unsafe.Add(a, uint32(d+al<<2+8)))
	if uint32(o) < 16 {
		ao = bE
		goto F
	}
	am = al<<2 + d + 4
	bF = al + -1
	an = bE
bs:
	if 3 < uint32(an) {
		goto bt
	}
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	bG = eb | an<<30
	bH = bF + -1
	if 0 < bH {
		am = am + -4
		bF = bH
		an = bG
		goto bs
	}
	ao = bG
	goto F
bt:
	ec = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, ec, 16900796)
	a = m.M
	goto i
az:
	ek = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ek&3 != 2 {
		goto bu
	}
	el = m.G0
	O = el - 16
	m.G0 = O
	bS = Fn1653(m, e, O+12)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if em == 0 {
		goto bv
	}
	en = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, en, 16900847)
	a = m.M
bv:
	m.G0 = O + 16
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto I
	}
	Fn2144(m, e)
	a = m.M
I:
	aq = -1
	if bS != aq {
		goto bw
	}
	bV = 0
	eo = *(*int32)(unsafe.Add(a, _consts[4]))
	bW = *(*int32)(unsafe.Add(a, uint32(eo+88)))
	if bW == bV {
		bX = bV
		goto bx
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	bX = ep
bx:
	if bX != 0 {
		b = aq
		goto a
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	p = Fn3052(m, 16945627)
	a = m.M
	if p != 0 {
		goto by
	}
	b5 = -1
bz:
	if -1 < b5 {
		goto b
	}
	b = aq
	goto a
bu:
	if e != 0 {
		goto bA
	}
	Fn4147(m, 16960771, 763)
	a = m.M
k:
	av = -1
J:
	aw = av
bB:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto K
	}
	Fn2144(m, e)
	a = m.M
K:
	cd = -1
	if aw != cd {
		goto bC
	}
	ce = 0
	ey = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = *(*int32)(unsafe.Add(a, uint32(ey+88)))
	if cf == ce {
		cg = ce
		goto bD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	cg = ez
bD:
	if cg != 0 {
		b = cd
		goto a
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto b
by:
	ar = 0
	eq = *(*int32)(unsafe.Add(a, _consts[9]))
	if bY != 0 {
		goto bE
	}
	bZ = eq
bF:
	b0 = 0
	P = Fn3416(m, p, bZ, 1, b0, b0)
	a = m.M
	if P != 0 {
		goto bG
	}
	Q = -1
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto L
	}
	Fn2144(m, p)
	a = m.M
L:
	b5 = Q
	goto bz
bG:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		Q = ar
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		Q = ar
		goto l
	}
	Fn2144(m, P)
	a = m.M
	Q = ar
	goto l
bE:
	bZ = bY
	goto bF
bA:
	er = *(*int32)(unsafe.Add(a, uint32(e+4)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+87))))
	if es&1 == 0 {
		et = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, et, 16951298)
		a = m.M
		goto k
	}
	b6 = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+b6)))
	if !(uint32(b6) < uint32(q&-5)) {
		eu = *(*int32)(unsafe.Add(a, uint32(e+12)))
		aw = eu * (1 - q&3)
		goto bB
	}
	if q&3 == 2 {
		ev = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4116(m, ev, 16791257)
		a = m.M
		goto k
	}
	as = int32(uint32(q) >> 3)
	b7 = *(*int32)(unsafe.Add(a, uint32(e+as<<2+8)))
	if uint32(q) < 16 {
		av = b7
		goto J
	}
	at = as<<2 + e + 4
	b8 = as + -1
	au = b7
bH:
	if 3 < uint32(au) {
		goto bI
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	b9 = ew | au<<30
	ca = b8 + -1
	if 0 < ca {
		at = at + -4
		b8 = ca
		au = b9
		goto bH
	}
	av = b9
	goto J
bI:
	ex = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, ex, 16900796)
	a = m.M
	goto k
av:
	eA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA+87))))
	if eB&1 == 0 {
		eC = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, eC, 16951298)
		a = m.M
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if !(15 < uint32(R)) {
		eD = *(*int32)(unsafe.Add(a, uint32(l2+12)))
		T = eD * (1 - R&3)
		goto z
	}
	ch = 3
	ci = int32(uint32(R) >> (uint(ch) % 32))
	cj = R & ch
	ck = ci<<2 + l2
	eE = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	ax = eE
	ay = ck + 4
	cl = ci + -1
bJ:
	if 3 < uint32(ax) {
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	S = eF | ax<<30
	cm = cl + -1
	if 0 < cm {
		ax = S
		ay = ay + -4
		cl = cm
		goto bJ
	}
	if S < 0 {
		goto bK
	}
	T = S * (1 - cj)
	goto z
m:
	eG = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, eG, 16803312)
	a = m.M
	goto y
bK:
	if uint32(cj) < 2 {
		goto m
	}
	cn = -2147483648
	if S == cn {
		co = cn
		goto aw
	}
	goto m
x:
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_demote_f64(dd)
	goto b
w:
	*(*float64)(unsafe.Add(a, uint32(c))) = de
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if r != 0 {
		goto c
	}
	if aa != 16 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn4116(m, eN, eO)
	a = m.M
	b = -1
	goto a
v:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[22]))
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	s = Fn3052(m, 16885718)
	a = m.M
	if s == eR {
		goto n
	}
	Fn4107(m, eT, eS, s)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	b = -1
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	goto b
ac:
	eW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+84)))
	cC = eX & 16777216
	if cC != 0 {
		g = l2
		goto M
	}
	cD = Fn507(m, l2)
	a = m.M
	if cD != 0 {
		g = cD
		goto M
	}
	Y = -1
	goto t
M:
	cE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(cE) {
		goto bL
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_s(eY * (1 - cE&3))
	cG = 0
bM:
	if cC != 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	fl = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if cG != 0 {
		goto bN
	}
	df = fl
bO:
	Y = df
	goto t
bL:
	cF = 8
	az = 1
	eZ = Fn1664(m, g, t+cF, cF, az, az, az)
	a = m.M
	cG = int32(uint32(eZ) >> 31)
	goto bM
bN:
	df = -1
	goto bO
V:
	e9 = m.G0
	X = e9 - 16
	m.G0 = X
	if f != 0 {
		goto bP
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	v = -1
p:
	m.G0 = X + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto N
	}
	Fn2144(m, f)
	a = m.M
N:
	if v != -1 {
		goto bQ
	}
	c8 = 0
	ff = *(*int32)(unsafe.Add(a, _consts[4]))
	c9 = *(*int32)(unsafe.Add(a, uint32(ff+88)))
	if c9 == c8 {
		da = c8
		goto bR
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = fg
bR:
	if da != 0 {
		b = cM
		goto a
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	goto b
Z:
	aB = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[9]))
	if cT != 0 {
		goto bS
	}
	cU = e8
bT:
	cV = 0
	V = Fn3416(m, u, cU, 1, cV, cV)
	a = m.M
	if V != 0 {
		goto bU
	}
	W = -1
q:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto O
	}
	Fn2144(m, u)
	a = m.M
O:
	c0 = W
	goto aa
bU:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		W = aB
		goto q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		W = aB
		goto q
	}
	Fn2144(m, V)
	a = m.M
	W = aB
	goto q
bS:
	cU = cT
	goto bT
bP:
	fa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+87))))
	if fb&1 == 0 {
		fc = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, fc, 16951298)
		a = m.M
		v = -1
		goto p
	}
	c1 = 8
	c2 = *(*int32)(unsafe.Add(a, uint32(f+c1)))
	if !(uint32(c1) < uint32(c2&-5)) {
		fd = *(*int32)(unsafe.Add(a, uint32(f+12)))
		v = base.I64_extend_i32_u(fd * (1 - c2&3))
		goto p
	}
	c3 = 8
	c4 = 1
	c5 = 0
	fe = Fn1664(m, f, X+c3, c3, c4, c5, c4)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if fe < c5 {
		goto bV
	}
	dg = fm
bW:
	v = dg
	goto p
bV:
	dg = -1
	goto bW
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, E, e, h, f, g, F, bG, bH, aM, bI, bJ, n, Z, bK, bL int32
	var aa, aN, bM, aO, bN, bO, W, aP, aQ, j, aR, aS, bP, bQ, aT, bR int32
	var aU, G, aV, H, ab, aW, aX, bS, bT, aY, bU, aZ, bV, X, a0, bW int32
	var bX, bY, bZ, b0, Y, a1, o, I, a2, b1, b2, ac, ad, a3, a4, b3 int32
	var b4, b5, b6, a5, J, b7, b8, a6, b9, ca, p, ae, cb, cc, af, a7 int32
	var ag, c, cd, ce, a8, cf, cg, q, ah, ch, ci, ai, a9, cj, ck, ba int32
	var cl, cm, r, aj, cn, co, ak, bb, K, cp, cq, bc, cr, cs, s, al int32
	var ct, cu, am, bd, L, cv, cw, be, cx, cy, t, an, cz, cA, ao, bf int32
	var N, cB, cC, bg, cD, cE, u, ap, cF, cG, aq, bh, O, cH, cI, bi int32
	var cJ, cK, v, ar, cL, cM, as, bj, w, cN, cO, bk, cP, cQ, x, at int32
	var cR, cS, au, bl, cT, P, cU, cV, bm, cW, cX, y, av, cY, cZ, aw int32
	var bn, c0, c1, c2, c3, c4, c5, c6, c7, c8, bo, c9, da, db, Q, dc int32
	var dd, bp, de, df, z, ax, dg, dh, ay, bq, di, br, az, dj, dk, bs int32
	var dl, dm, A, aA, dn, do, aB, bt, dp, dq, bu, dr, ds, bv, aC, aD int32
	var R, bw, dt, du, d, dv, dw, dx, bx, dy, dz, B, aE, dA, dB, aF int32
	var by, dC, dD, bz, dE, dF, C, aG, dG, dH, aH, bA, S, aI, aJ, dI int32
	var dJ, bB, dK, dL, D, bC, T, bD, dM, dN, dO, U, V, aK, dP, dQ int32
	var aL, dR, bE, i, k, bF, b int32
	if !(1 <= l3) {
		return 0
	}
	l = l0 + 4
	E = l4 + 20
	e = l3
	h = 0
S:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F&2 == 0 {
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bG) < uint32(g) {
		goto U
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bH-aM {
		n = aM
		goto i
	}
U:
	bI = Fn2996(m, l4, 1, g)
	a = m.M
	if 0 <= bI {
		goto V
	}
	aN = -1
W:
	if 0 <= aN {
		goto X
	}
	return -4
a:
	return b
Y:
	b = 1
	goto a
b:
	bF = 0
	if bF < i {
		e = i
		h = k
		goto S
	}
	b = bF
	goto a
T:
	switch g + -10 {
	case 0:
		goto Z
	default:
	case 4:
		goto aa
	case 5:
		goto ab
	case 17:
		goto ac
	}
	if uint32(g) < 32 {
		goto e
	}
	br = 1
	if base.I32_extend8_s(g) < 0 {
		b = br
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F&1))))
	if az != 66 {
		goto ad
	}
e:
	dj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dj) < uint32(g) {
		goto ae
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dk-bs {
		A = bs
		goto j
	}
ae:
	dl = Fn2996(m, l4, 1, g)
	a = m.M
	if 0 <= dl {
		goto af
	}
	bt = -1
ag:
	if 0 <= bt {
		goto ah
	}
	return -4
X:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bM + 1
	aO = e + -1
	if 26 < uint32((g+-64)&255) {
		i = aO
		k = h
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bO = bN & 253
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bO)
	i = aO
	k = h
	goto b
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bK + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Z+n<<2))) = g
	aa = n
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aa + 1
	aN = 0
	goto W
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bJ
	goto i
aj:
	*(*uint16)(unsafe.Add(a, uint32(Z+n<<1))) = uint16(g)
	aa = n
	goto k
ai:
	*(*uint8)(unsafe.Add(a, uint32(Z+n))) = uint8(g)
	bL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aa = bL
	goto k
ad:
	if h == 0 {
		goto ak
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dq == az {
		R = h
		goto al
	}
ak:
	bu = 4
	dr = *(*int32)(unsafe.Add(a, uint32(l1+bu)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bu)))
	bv = ds + -16
am:
	aC = bv + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == az {
		goto an
	}
	if aD != 0 {
		bv = aC
		goto am
	}
an:
	if aD == 0 {
		b = br
		goto a
	}
	R = aC
al:
	bw = R + 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if uint32(dt) <= uint32(e) {
		goto ao
	}
	return -2
Z:
	db = F & 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(db)
	Q = 10
	dc = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dc) < uint32(Q) {
		goto ap
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bp = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dd-bp {
		z = bp
		goto l
	}
ap:
	de = Fn2996(m, l4, 1, Q)
	a = m.M
	if 0 <= de {
		goto aq
	}
	bq = -1
ar:
	if 0 <= bq {
		goto as
	}
	return -4
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if c8&1 != 0 {
		goto e
	}
	bo = 1
	c9 = F | bo
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c9)
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + bo
	i = e + -1
	k = h
	goto b
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if c4&1 != 0 {
		goto e
	}
	c5 = F & 252
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	i = e + -1
	k = h
	goto b
ac:
	if e == 1 {
		return -2
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aP = W + -36
	aQ = aP & 255
	if 10 < uint32(aQ) {
		goto m
	}
	if int32(base.Ui32(int32(1077))>>(uint(aQ)%32))&1 == 0 {
		goto m
	}
	j = 1
at:
	if j < e {
		goto au
	}
	return -2
m:
	if W != 78 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5&2 == 0 {
		goto n
	}
	if uint32(e) < 3 {
		b = -2
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	switch b6 + -65 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
		b = -3
		goto a
	case 5:
		goto ax
	}
ay:
	H = j + 1
	switch H {
	case 0:
		goto Y
	default:
		b = H
		goto a
	case 3:
		goto az
	case 4:
		goto aA
	case 6:
		goto aB
	}
au:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if uint32((aR+-64)&255) < 27 {
		goto ay
	}
	aS = 4
	bP = *(*int32)(unsafe.Add(a, uint32(l1+aS)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if bQ&aS != 0 {
		goto aC
	}
	G = j
f:
	aV = 1
	if G < 15 {
		j = G + aV
		goto at
	}
	b = aV
	goto a
aC:
	aT = j + 1
	if !(aT < e) {
		G = j
		goto f
	}
	if aR&255 != 38 {
		G = j
		goto f
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aT))))
	if bR == 64 {
		goto aD
	}
	aU = j
aE:
	G = aU
	goto f
aD:
	aU = j + 2
	goto aE
o:
	*(*uint8)(unsafe.Add(a, uint32(l0+a4))) = uint8(a3)
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + H
	i = e - H
	k = h
	goto b
d:
	a2 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+a2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+a2)))
	ac = b2
aF:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 0 {
		goto aG
	}
	if ad != o&255 {
		ac = ac + 16
		goto aF
	}
aG:
	if ad == 0 {
		b = H
		goto a
	}
	a3 = o
	a4 = I
	goto o
g:
	a1 = 66
	if ab&255 == a1 {
		a3 = a1
		a4 = Y
		goto o
	}
	o = ab
	I = Y
	goto d
aH:
	Y = 1
	goto g
aB:
	X = 6
	a0 = 4
	bW = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bX&a0 == 0 {
		b = X
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if bY != 27 {
		b = X
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if bZ != 36 {
		b = X
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if b0 != 66 {
		b = X
		goto a
	}
	o = 194
	I = 0
	goto d
aA:
	aY = 4
	if W != 36 {
		b = aY
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	aZ = bU | -128
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch bV + -40 {
	case 0:
		o = aZ
		I = 0
		goto d
	case 1:
		goto aI
	default:
		b = aY
		goto a
	}
az:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	switch aP {
	case 0:
		goto aJ
	default:
	case 4:
		Y = 0
		goto g
	case 5:
		goto aH
	}
	aW = 3
	if W != 46 {
		b = aW
		goto a
	}
	aX = 2
	bS = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT&aX != 0 {
		Y = aX
		goto g
	}
	b = aW
	goto a
aJ:
	o = ab | -128
	I = 0
	goto d
aI:
	o = aZ
	I = 1
	goto d
n:
	P = 27
	cU = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cU) < uint32(P) {
		goto aK
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cV-bm {
		y = bm
		goto p
	}
aK:
	cW = Fn2996(m, l4, 1, P)
	a = m.M
	if 0 <= cW {
		goto aL
	}
	bn = -1
aM:
	if 0 <= bn {
		goto aN
	}
	return -4
c:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cT + 3
	i = e + -3
	k = h
	goto b
aw:
	w = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if 0 <= w {
		goto aO
	}
	return 3
ax:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	c = (ag ^ -128) & 255
	if 159 < uint32(c) {
		goto aP
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cd) < uint32(c) {
		goto aQ
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ce-a8 {
		q = a8
		goto q
	}
aQ:
	cf = Fn2996(m, l4, 1, c)
	a = m.M
	if 0 <= cf {
		goto aR
	}
	a9 = -1
aS:
	if 0 <= a9 {
		goto c
	}
	return -4
av:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if !(0 <= a5) {
		return 3
	}
	J = (a5 | 128) & 255
	b7 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(b7) < uint32(J) {
		goto aT
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < b8-a6 {
		p = a6
		goto r
	}
aT:
	b9 = Fn2996(m, l4, 1, J)
	a = m.M
	if 0 <= b9 {
		goto aU
	}
	a7 = -1
aV:
	if 0 <= a7 {
		goto c
	}
	return -4
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cb + -1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ae+p<<2))) = J
	af = p
s:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = af + 1
	a7 = 0
	goto aV
aU:
	ca = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = ca
	goto r
aX:
	*(*uint16)(unsafe.Add(a, uint32(ae+p<<1))) = uint16(J)
	af = p
	goto s
aW:
	*(*uint8)(unsafe.Add(a, uint32(ae+p))) = uint8(J)
	cc = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	af = cc
	goto s
aP:
	if 191 < uint32(c) {
		goto t
	}
	if int32(1)<<(uint(c+-160)%32)&680475593 == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cj) < uint32(c) {
		goto aY
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ba = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ck-ba {
		r = ba
		goto u
	}
aY:
	cl = Fn2996(m, l4, 1, c)
	a = m.M
	if 0 <= cl {
		goto aZ
	}
	bb = -1
a0:
	if 0 <= bb {
		goto c
	}
	return -4
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ch + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah+q<<2))) = c
	ai = q
v:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ai + 1
	a9 = 0
	goto aS
aR:
	cg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = cg
	goto q
a2:
	*(*uint16)(unsafe.Add(a, uint32(ah+q<<1))) = uint16(c)
	ai = q
	goto v
a1:
	*(*uint8)(unsafe.Add(a, uint32(ah+q))) = uint8(c)
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ai = ci
	goto v
t:
	if ag == 127 {
		goto h
	}
	if uint32(c) < 180 {
		goto h
	}
	if 211 < uint32(c) {
		goto a3
	}
	if int32(1)<<(uint(c+-180)%32)&-1073742473 == 0 {
		goto h
	}
a3:
	K = c + 720
	cp = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cp) < uint32(K) {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cq-bc {
		s = bc
		goto w
	}
a4:
	cr = Fn2996(m, l4, 1, K)
	a = m.M
	if 0 <= cr {
		goto a5
	}
	bd = -1
a6:
	if 0 <= bd {
		goto c
	}
	return -4
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cn + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aj+r<<2))) = c
	ak = r
x:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ak + 1
	bb = 0
	goto a0
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	r = cm
	goto u
a8:
	*(*uint16)(unsafe.Add(a, uint32(aj+r<<1))) = uint16(c)
	ak = r
	goto x
a7:
	*(*uint8)(unsafe.Add(a, uint32(aj+r))) = uint8(c)
	co = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ak = co
	goto x
h:
	switch ag + -33 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
		b = 3
		goto a
	case 14:
		goto bb
	}
w:
	al = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ct + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+s<<2))) = K
	am = s
y:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = am + 1
	bd = 0
	goto a6
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = cs
	goto w
bd:
	*(*uint16)(unsafe.Add(a, uint32(al+s<<1))) = uint16(K)
	am = s
	goto y
bc:
	*(*uint8)(unsafe.Add(a, uint32(al+s))) = uint8(K)
	cu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	am = cu
	goto y
bb:
	O = 8213
	cH = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cH) < uint32(O) {
		goto be
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bi = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cI-bi {
		v = bi
		goto z
	}
be:
	cJ = Fn2996(m, l4, 1, O)
	a = m.M
	if 0 <= cJ {
		goto bf
	}
	bj = -1
bg:
	if 0 <= bj {
		goto c
	}
	return -4
ba:
	N = 8217
	cB = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cB) < uint32(N) {
		goto bh
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cC-bg {
		u = bg
		goto A
	}
bh:
	cD = Fn2996(m, l4, 1, N)
	a = m.M
	if 0 <= cD {
		goto bi
	}
	bh = -1
bj:
	if 0 <= bh {
		goto c
	}
	return -4
a9:
	L = 8216
	cv = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cv) < uint32(L) {
		goto bk
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	be = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cw-be {
		t = be
		goto B
	}
bk:
	cx = Fn2996(m, l4, 1, L)
	a = m.M
	if 0 <= cx {
		goto bl
	}
	bf = -1
bm:
	if 0 <= bf {
		goto c
	}
	return -4
B:
	an = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cz + -1 {
	case 0:
		goto bn
	case 1:
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(an+t<<2))) = L
	ao = t
C:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ao + 1
	bf = 0
	goto bm
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = cy
	goto B
bo:
	*(*uint16)(unsafe.Add(a, uint32(an+t<<1))) = uint16(L)
	ao = t
	goto C
bn:
	*(*uint8)(unsafe.Add(a, uint32(an+t))) = uint8(L)
	cA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ao = cA
	goto C
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cF + -1 {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ap+u<<2))) = N
	aq = u
D:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aq + 1
	bh = 0
	goto bj
bi:
	cE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = cE
	goto A
bq:
	*(*uint16)(unsafe.Add(a, uint32(ap+u<<1))) = uint16(N)
	aq = u
	goto D
bp:
	*(*uint8)(unsafe.Add(a, uint32(ap+u))) = uint8(N)
	cG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aq = cG
	goto D
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cL + -1 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ar+v<<2))) = O
	as = v
E:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = as + 1
	bj = 0
	goto bg
bf:
	cK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	v = cK
	goto z
bs:
	*(*uint16)(unsafe.Add(a, uint32(ar+v<<1))) = uint16(O)
	as = v
	goto E
br:
	*(*uint8)(unsafe.Add(a, uint32(ar+v))) = uint8(O)
	cM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	as = cM
	goto E
aO:
	cN = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cN) < uint32(w) {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cO-bk {
		x = bk
		goto F
	}
bt:
	cP = Fn2996(m, l4, 1, w)
	a = m.M
	if 0 <= cP {
		goto bu
	}
	bl = -1
bv:
	if 0 <= bl {
		goto c
	}
	return -4
F:
	at = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cR + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(at+x<<2))) = w
	au = x
G:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = au + 1
	bl = 0
	goto bv
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = cQ
	goto F
bx:
	*(*uint16)(unsafe.Add(a, uint32(at+x<<1))) = uint16(w)
	au = x
	goto G
bw:
	*(*uint8)(unsafe.Add(a, uint32(at+x))) = uint8(w)
	cS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	au = cS
	goto G
aN:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c1 = c0 | 2
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c2 + 1
	i = e + -1
	k = h
	goto b
p:
	av = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cY + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(av+y<<2))) = P
	aw = y
H:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aw + 1
	bn = 0
	goto aM
aL:
	cX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	y = cX
	goto p
bz:
	*(*uint16)(unsafe.Add(a, uint32(av+y<<1))) = uint16(P)
	aw = y
	goto H
by:
	*(*uint8)(unsafe.Add(a, uint32(av+y))) = uint8(P)
	cZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aw = cZ
	goto H
as:
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
	i = e + -1
	k = h
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dg = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dg + -1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ax+z<<2))) = Q
	ay = z
I:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ay + 1
	bq = 0
	goto ar
aq:
	df = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = df
	goto l
bB:
	*(*uint16)(unsafe.Add(a, uint32(ax+z<<1))) = uint16(Q)
	ay = z
	goto I
bA:
	*(*uint8)(unsafe.Add(a, uint32(ax+z))) = uint8(Q)
	dh = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ay = dh
	goto I
ah:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dp + 1
	i = e + -1
	k = h
	goto b
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dn + -1 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA+A<<2))) = g
	aB = A
J:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aB + 1
	bt = 0
	goto ag
af:
	dm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	A = dm
	goto j
bD:
	*(*uint16)(unsafe.Add(a, uint32(aA+A<<1))) = uint16(g)
	aB = A
	goto J
bC:
	*(*uint8)(unsafe.Add(a, uint32(aA+A))) = uint8(g)
	do = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aB = do
	goto J
ao:
	du = *(*int32)(unsafe.Add(a, uint32(R+8)))
	d = m.T0[du].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	if d == 65535 {
		dv = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
		return dv
	}
	if 65535 < uint32(d) {
		goto bE
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dw) < uint32(d) {
		goto bF
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dx-bx {
		B = bx
		goto K
	}
bF:
	dy = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= dy {
		goto bG
	}
	by = -1
bH:
	if !(0 <= by) {
		return -4
	}
L:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dR + bE
	i = e - bE
	k = R
	goto b
bE:
	if 196607 < uint32(d) {
		goto bI
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dC) < uint32(d) {
		goto bJ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < dD-bz {
		C = bz
		goto M
	}
bJ:
	dE = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= dE {
		goto bK
	}
	bA = -1
bL:
	if 0 <= bA {
		goto L
	}
	return -4
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dA = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dA + -1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aE+B<<2))) = d
	aF = B
N:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aF + 1
	by = 0
	goto bH
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	B = dz
	goto K
bN:
	*(*uint16)(unsafe.Add(a, uint32(aE+B<<1))) = uint16(d)
	aF = B
	goto N
bM:
	*(*uint8)(unsafe.Add(a, uint32(aE+B))) = uint8(d)
	dB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aF = dB
	goto N
bI:
	S = int32(uint32(d) >> 16)
	aI = d & 65535
	if uint32(aI) < uint32(S) {
		goto bO
	}
	aJ = aI
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(dI) < uint32(aJ) {
		goto bQ
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1 < dJ-bB {
		D = bB
		goto O
	}
bQ:
	dK = Fn2996(m, l4, 2, aJ)
	a = m.M
	if 0 <= dK {
		goto bR
	}
	return -4
M:
	aG = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	dG = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch dG + -1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aG+C<<2))) = d
	aH = C
P:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aH + 1
	bA = 0
	goto bL
bK:
	dF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	C = dF
	goto M
bT:
	*(*uint16)(unsafe.Add(a, uint32(aG+C<<1))) = uint16(d)
	aH = C
	goto P
bS:
	*(*uint8)(unsafe.Add(a, uint32(aG+C))) = uint8(d)
	dH = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aH = dH
	goto P
O:
	bC = l4 + 4
	T = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = l4 + 8
	dM = *(*int32)(unsafe.Add(a, uint32(bD)))
	switch dM + -1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(T+D<<2))) = S
	U = D
	V = T
Q:
	aK = U + 1
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	switch dP + -1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+aK<<2))) = aI
	aL = U
R:
	*(*int32)(unsafe.Add(a, uint32(E))) = aL + 2
	goto L
bO:
	aJ = S
	goto bP
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	D = dL
	goto O
bV:
	*(*uint16)(unsafe.Add(a, uint32(T+D<<1))) = uint16(S)
	U = D
	V = T
	goto Q
bU:
	*(*uint8)(unsafe.Add(a, uint32(T+D))) = uint8(S)
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	dO = *(*int32)(unsafe.Add(a, uint32(bC)))
	U = dN
	V = dO
	goto Q
bX:
	*(*uint16)(unsafe.Add(a, uint32(V+aK<<1))) = uint16(d)
	aL = U
	goto R
bW:
	*(*uint8)(unsafe.Add(a, uint32(V+aK))) = uint8(d)
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	aL = dQ
	goto R
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, h, cb, F, p, z, am, P, an, aJ, aK, G, ao, ap, aL, Q int32
	var aq, R, aM, aN, ar, S, T, U, V, aO, cc, i, j, q, r, A int32
	var aP, cd, ce, cf, cg, ch, aQ, ci, cj, ck, cl, cm, aR, B, C, aS int32
	var aT, aU, cn, co, cp, cq, cr, cs, k, ct, aV, cu, as, cv, cw, cx int32
	var cy, cz, W, X, H, I, Y, Z, J, aW, cA, cB, cC, s, f, D int32
	var t, u, v, o, l, cD, cE, aa, aX, cF, cG, aY, cH, aZ, cI, a0 int32
	var a1, a2, cJ, cK, ab, a3, cL, cM, a4, cN, a5, cO, a6, a7, a8, ac int32
	var cP, ad, ae, a9, ba, af, at, K, cQ, cR, L, bb, ag, cS, cT, bc int32
	var bd, cU, E, be, cV, cW, bf, bg, bh, bi, bj, ah, cX, au, bk, bl int32
	var av, bm, cY, bn, cZ, bo, c0, aw, c1, ai, ax, c2, c3, ay, c4, c5 int32
	var aj, c6, c7, az, bp, aA, bq, c, e, br, aB, bs, bt, bu, bv, aC int32
	var bw, bx, by, bz, N, c8, w, g, c9, da, bA, bB, bC, bD, aD, bE int32
	var bF, bG, bH, db, dc, dd, d, bI, bJ, aE, bK, bL, de, df, bM, bN int32
	var bO, bP, aF, bQ, bR, bS, bT, bU, aG, bV, bW, bX, aH, bY, bZ, ak int32
	var dg, x, dh, di, dj, y, dk, b0, dl, b1, O, b2, b3, b4, b5, b6 int32
	var b7, aI, dm, al, b8, b9, n, b int32
	_, _, _, _, _, _ = ch, cm, cr, cz, c6, dd
	ca = m.G0
	h = ca - 96
	m.G0 = h
	if l3 == 0 {
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = cb + l2
k:
	p = 0
	z = Fn4244(m, l1, l2, p, l3, 20489144, p, p, p, p, h+64)
	a = m.M
	if z == p {
		b = p
		goto a
	}
	if F == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am != 0 {
		goto J
	}
	G = 20198636
	ao = F
K:
	ap = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if ap != 0 {
		goto L
	}
	Q = 20198636
	aq = ao
M:
	R = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if R == 0 {
		aN = aq
		goto m
	}
	aM = aq + -1
	if aM != 0 {
		aN = aM
		goto m
	}
	S = Q
	T = G
	U = 20198636
	V = R
e:
	i = S
	j = T
	q = U
	r = 20198636
	A = V
N:
	if j == 20198636 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if cd&16 != 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	ch = Fn4103(m, cg, 16857934, h)
	a = m.M
	b = cf
a:
	m.G0 = h + 96
	return b
d:
	if u != 20198636 {
		goto O
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(l0+48))))
	a1 = cD
P:
	a2 = base.B2i32(a1 != 0)
Q:
	if v != 20198636 {
		goto R
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(l0+49))))
	a7 = cJ
S:
	a8 = base.B2i32(a7 != 0)
T:
	ac = 0
	cP = m.G0
	ad = cP - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = l0
	ae = Fn873(m, 20290124, ad+12, -2147483647, ac)
	a = m.M
	if ae != 0 {
		goto U
	}
	af = -1
f:
	m.G0 = ad + 16
	if 0 <= af {
		goto V
	}
	b = 0
	goto a
o:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	Fn4116(m, cC, 16956060)
	a = m.M
	b = 0
	goto a
g:
	aW = 0
	if H|(I|J) != 1 {
		s = W
		f = X
		D = H
		t = I
		u = Y
		v = Z
		o = J
		l = aW
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if cA == 0 {
		s = W
		f = X
		D = H
		t = I
		u = Y
		v = Z
		o = J
		l = aW
		goto d
	}
	goto o
p:
	cc = *(*int32)(unsafe.Add(a, uint32(z+16)))
	i = Q
	j = G
	q = aO
	r = cc
	A = R
	goto N
J:
	aJ = F + -1
	if aJ != 0 {
		G = am
		ao = aJ
		goto K
	}
	aK = 20198636
	S = aK
	T = am
	U = aK
	V = 0
	goto e
l:
	P = 20198636
	an = 0
	W = P
	X = P
	H = an
	I = an
	Y = P
	Z = P
	J = an
	goto g
I:
	if l1 == 0 {
		F = l2
		goto k
	}
	if l2 == 0 {
		goto l
	}
	F = l2
	goto k
L:
	aL = ao + -1
	if aL != 0 {
		Q = ap
		aq = aL
		goto M
	}
	S = ap
	T = G
	U = 20198636
	V = 0
	goto e
m:
	ar = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if ar == 0 {
		aO = 20198636
		goto p
	}
	if 2 <= uint32(aN) {
		aO = ar
		goto p
	}
	S = Q
	T = G
	U = ar
	V = R
	goto e
n:
	if i == 20198636 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if ci&16 == 0 {
		cj = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = cj
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[22]))
		cm = Fn4103(m, cl, 16857874, h+16)
		a = m.M
		b = ck
		goto a
	}
W:
	aR = 20198636
	B = base.B2i32(j != aR)
	C = base.B2i32(i != aR)
	aS = 0
	aT = base.B2i32(A != aS)
	if A == aS {
		W = i
		X = j
		H = aT
		I = B
		Y = q
		Z = r
		J = C
		goto g
	}
	if A == 20198636 {
		W = i
		X = j
		H = aT
		I = B
		Y = q
		Z = r
		J = C
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aU+87))))
	if cn&16 == 0 {
		co = *(*int32)(unsafe.Add(a, uint32(aU+12)))
		*(*int32)(unsafe.Add(a, uint32(h)+32)) = co
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[22]))
		cr = Fn4103(m, cq, 16857996, h+32)
		a = m.M
		b = cp
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if cs != 0 {
		goto o
	}
	k = Fn3114(m, A, 0)
	a = m.M
	if k == 0 {
		b = 0
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ct {
	case 0:
		s = i
		f = j
		D = 1
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	default:
	case 10:
		goto X
	case 13:
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = k
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = Fn4103(m, cy, 16859330, h+48)
	a = m.M
	b = cx
	goto a
Y:
	as = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(k+as))))
	switch cv {
	case 0:
		s = i
		f = j
		D = as
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	default:
		goto h
	case 10:
		goto Z
	}
X:
	aV = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(k+aV))))
	if cu != 0 {
		goto h
	}
	s = i
	f = j
	D = aV
	t = B
	u = q
	v = r
	o = C
	l = k
	goto d
Z:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if cw == 0 {
		s = i
		f = j
		D = as
		t = B
		u = q
		v = r
		o = C
		l = k
		goto d
	}
	goto h
O:
	cE = m.G0
	aa = cE - 16
	m.G0 = aa
	aX = Fn1653(m, u, aa+12)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if cF == 0 {
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, cG, 16900847)
	a = m.M
aa:
	m.G0 = aa + 16
	if aX != -1 {
		a1 = aX
		goto P
	}
	aY = 0
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if aZ == aY {
		a0 = aY
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = cI
ab:
	if a0 != 0 {
		b = 0
		goto a
	}
	a2 = 1
	goto Q
R:
	cK = m.G0
	ab = cK - 16
	m.G0 = ab
	a3 = Fn1653(m, v, ab+12)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cL == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, cM, 16900847)
	a = m.M
ac:
	m.G0 = ab + 16
	if a3 != -1 {
		a7 = a3
		goto S
	}
	a4 = 0
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if a5 == a4 {
		a6 = a4
		goto ad
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = cO
ad:
	if a6 != 0 {
		b = 0
		goto a
	}
	a8 = 1
	goto T
V:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = 0
	if D == 0 {
		goto ae
	}
	at = l0 + 36
	K = *(*int32)(unsafe.Add(a, uint32(at)))
	if l != 0 {
		goto af
	}
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(cQ)
	cR = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+50))) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 0
ah:
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	Fn2144(m, K)
	a = m.M
i:
	bj = 0
ai:
	if 0 <= bj {
		goto q
	}
	b = 0
	goto a
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		af = ac
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba != 0 {
		af = ac
		goto f
	}
	Fn2144(m, ae)
	a = m.M
	af = ac
	goto f
r:
	*(*uint8)(unsafe.Add(a, uint32(l0+49))) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(l0+48))) = uint8(a2)
	b = 20198636
	goto a
q:
	if t != 0 {
		goto aj
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o != 0 {
		au = s
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	au = cX
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bk {
		c = au
		e = ah
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bk + 1
	c = au
	e = ah
s:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
al:
	aB = Fn3114(m, e, 0)
	a = m.M
	if aB != 0 {
		goto am
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	b = 0
	goto a
ae:
	if t|o != 1 {
		goto r
	}
	goto q
af:
	L = Fn3052(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at))) = L
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = K
		bj = -1
		goto ai
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+51))) = uint8(ag)
	cS = base.B2i32(bb == ag)
	*(*uint8)(unsafe.Add(a, uint32(l0+50))) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(base.B2i32(cT != ag))
	if bb == ag {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if bc&32 == 0 {
		goto ao
	}
	if bc&64 != 0 {
		goto ap
	}
	bd = 28
aq:
	E = L + bd
ar:
	be = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(be))) = E
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cV != 10 {
		bg = E
		goto as
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cW != 0 {
		goto at
	}
	bf = 0
au:
	bg = bf
as:
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	goto ah
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(L+28)))
	E = cU
	goto ar
ap:
	bd = 20
	goto aq
at:
	bf = E
	goto au
aj:
	bl = 16928606
	av = 0
	bm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bm&64 == av {
		aw = av
		goto u
	}
	cY = Fn12685(m, bl)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if cY != bn {
		aw = av
		goto u
	}
	if bm&32 == 0 {
		goto av
	}
	bo = f + 20
aw:
	c0 = Fn12675(m, bo, bl, bn)
	a = m.M
	aw = base.B2i32(c0 == 0)
u:
	if aw == 0 {
		goto ax
	}
	c1 = m.G0
	ai = c1 - 16
	m.G0 = ai
	ax = Fn12545(m, 14)
	a = m.M
	if ax == 0 {
		goto ay
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c2 != 0 {
		goto az
	}
ay:
	c3 = Fn2366(m, 17504340)
	a = m.M
	aj = c3
aA:
	if aj != 0 {
		goto aB
	}
aC:
	c6 = Fn4137(m)
	a = m.M
	az = 0
aD:
	m.G0 = ai + 16
	if az != 0 {
		aA = az
		goto j
	}
	b = 0
	goto a
j:
	if o != 0 {
		goto aE
	}
	bq = 20300032
aF:
	c = bq
	e = aA
	goto s
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		aA = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bp + 1
	aA = f
	goto j
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bo = cZ
	goto aw
aB:
	c7 = Fn3047(m, aj, -1)
	a = m.M
	Fn2361(m, aj)
	a = m.M
	az = c7
	goto aD
az:
	ay = 0
	c4 = Fn5220(m, ax, ai+12, ay, ay, 2)
	a = m.M
	if c4 < ay {
		goto aC
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = c5
	goto aA
aE:
	bq = s
	goto aF
aG:
	N = 0
	c8 = m.G0
	w = c8 - 32
	m.G0 = w
	g = Fn3792(m, aB)
	a = m.M
	if g == N {
		d = N
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if c9 != 20216096 {
		goto aH
	}
	d = g
b:
	m.G0 = w + 32
	if d != 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto v
	}
	Fn2144(m, e)
	a = m.M
v:
	aE = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		b = aE
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		b = aE
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = aE
	goto a
w:
	Fn2144(m, c)
	a = m.M
	b = 0
	goto a
am:
	aC = Fn3114(m, c, 0)
	a = m.M
	if aC != 0 {
		goto aG
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aJ
	}
	b = 0
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv == 0 {
		goto w
	}
	b = 0
	goto a
aJ:
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		goto w
	}
	b = 0
	goto a
aI:
	de = Fn7463(m, l0, d, aC)
	a = m.M
	if de != 0 {
		goto aK
	}
	df = Fn7464(m, l0, d, aC)
	a = m.M
	if df == 0 {
		goto aL
	}
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto y
	}
	Fn2144(m, d)
	a = m.M
y:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto z
	}
	Fn2144(m, e)
	a = m.M
z:
	aF = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		b = aF
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		b = aF
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = aF
	goto a
aH:
	da = Fn2158(m, g, 20283076, w+28)
	a = m.M
	if -1 < da {
		goto aM
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = N
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = N
		goto b
	}
	Fn2144(m, g)
	a = m.M
	d = N
	goto b
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if bC == 0 {
		d = g
		goto b
	}
	bD = Fn2163(m, bC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		goto A
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF
	if bF != 0 {
		goto A
	}
	Fn2144(m, aD)
	a = m.M
A:
	if !(bD <= 0) {
		d = g
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto B
	}
	Fn2144(m, g)
	a = m.M
B:
	if bD != 0 {
		d = 0
		goto b
	}
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	dd = Fn4103(m, dc, 16904723, w)
	a = m.M
	d = db
	goto b
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto C
	}
	Fn2144(m, d)
	a = m.M
C:
	bU = l0 + 24
	aG = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bV {
		goto D
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW
	if bW != 0 {
		goto D
	}
	Fn2144(m, aG)
	a = m.M
D:
	bX = l0 + 40
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = c
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ
	if bZ != 0 {
		goto E
	}
	Fn2144(m, aH)
	a = m.M
E:
	ak = 0
	dg = m.G0
	x = dg - 16
	m.G0 = x
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if dh == ak {
		n = ak
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if di == 0 {
		n = ak
		goto c
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(dj)
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y != 0 {
		goto aN
	}
	dk = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dk < dl {
		goto aO
	}
	Fn4116(m, b0, 16801249)
	a = m.M
	n = -1
c:
	m.G0 = x + 16
	if n < 0 {
		b = ak
		goto a
	}
	goto r
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	O = Fn873(m, 20300532, x+4, -2147483647, 0)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto F
	}
	Fn2144(m, y)
	a = m.M
F:
	if O != 0 {
		goto aQ
	}
	n = -1
	goto c
aO:
	Fn4116(m, b0, 16954031)
	a = m.M
	n = -1
	goto c
aQ:
	b4 = Fn2162(m, O, 20252432, 2)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto G
	}
	Fn2144(m, O)
	a = m.M
G:
	b7 = 0
	if !(b7 <= b4) {
		n = -1
		goto c
	}
	if b4 != 0 {
		n = b7
		goto c
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(aI)
	dm = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 20252432
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dm
	al = Fn873(m, 20298988, x+8, -2147483646, aI)
	a = m.M
	if al == aI {
		n = -1
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b9
	if b9 != 0 {
		goto H
	}
	Fn2144(m, al)
	a = m.M
H:
	n = 0
	goto c
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aN, b, q, aO, F, G, g, r, s, t, H, k, u, I, h, v int32
	var c, J, K, aP, L, N, O, P, Q, R, e, S, T, U, V, W int32
	var X, Y, Z, aa, w, aQ, j, i, ab, ac, aR, x, aS, aT, y, aU int32
	var f, ad, l, aV, aW, aX, ae, z, aY, aZ, af, ag, ah, ai, n, a0 int32
	var a1, a2, a3, a4, a5, aj, a6, ak, a7, a8, a9, ba, o, bb, bc, bd int32
	var al, be, am, an, bf, ao, bg, bh, bi, ap, A, bj, bk, aq, ar, as int32
	var bl, bm, bn, bo, bp, bq, at, br, au, bs, bt, bu, bv, bw, bx, by int32
	var B, bz, av, bA, bB, bC, bD, bE, bF, aw, bG, ax, bH, bI, bJ, bK int32
	var ay, C, bL, bM, az, aA, aB, bN, bO, bP, bQ, bR, bS, aC, bT, aD int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, aE, b5, b6, aF, b7 int32
	var b8, aG, d int32
	var aH, aI, aJ, D, aK, b9, E, p int64
	var aL, ca, aM float32
	_ = aU
	aN = m.G0
	b = aN - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	aO = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != aO {
		goto g
	}
	F = l0 + 308
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	g = F
	r = l0 + 312
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	s = l0 + 312
	t = l0 + 308
	H = l0 + 80
	k = l0 + 100
	u = l1 + 68
	I = l0 + 164
	h = l0 + 64
	v = l1 + 56
	c = l0 + 636
	J = l0 + 320
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	aP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = m.T0[aP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, K, l3, b+48)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = 1
	Q = L + 4
	if base.B2i32(uint32(Q) < 5)&int32(base.Ui32(int32(29))>>(uint(Q&255)%32)) != 0 {
		j = P
		goto c
	}
	if l6 == 2 {
		j = P
		goto c
	}
	R = -1
	e = l0
j:
	S = R + 1
	T = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if T != 0 {
		R = S
		e = T
		goto j
	}
	U = 0
	V = base.B2i32(l6 == U) & base.B2i32(l0 == e)
	if V != 0 {
		goto k
	}
	W = 568
l:
	aH = *(*int64)(unsafe.Add(a, uint32(e+W)))
	X = O - N
	aI = base.I64_extend_i32_s(X)
	if uint64(aI^-1) < uint64(aH) {
		j = U
		goto c
	}
	Y = e + 560
	Z = e + 568
	if V != 0 {
		goto m
	}
	aa = Z
n:
	*(*int64)(unsafe.Add(a, uint32(aa))) = aH + aI
	aJ = *(*int64)(unsafe.Add(a, uint32(Z)))
	D = *(*int64)(unsafe.Add(a, uint32(Y)))
	aK = aJ + D
	if D == 0 {
		goto o
	}
	aL = base.F32_div(base.F32_convert_i64_u(aK), base.F32_convert_i64_u(D))
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(e+584)))
	if uint64(aK) < uint64(b9) {
		w = 1
		goto q
	}
	ca = *(*float32)(unsafe.Add(a, uint32(e+580)))
	w = base.F32_le(aL, ca)
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+576)))
	if uint32(aQ) < 2 {
		j = w
		goto c
	}
	Fn8345(m, e, 17063712)
	a = m.M
	Fn8346(m, e, S, N, O, X, 4873, l6)
	a = m.M
	j = w
c:
	if j != 0 {
		goto r
	}
	i = l0
s:
	ab = *(*int32)(unsafe.Add(a, uint32(i+516)))
	if ab != 0 {
		i = ab
		goto s
	}
	ac = 43
	aR = *(*int32)(unsafe.Add(a, uint32(i+576)))
	if aR == 0 {
		d = ac
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(i+568)))
	p = *(*int64)(unsafe.Add(a, uint32(i+560)))
	if p == 0 {
		goto t
	}
	aM = base.F32_div(base.F32_convert_i64_u(E+p), base.F32_convert_i64_u(p))
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(aM)
	x = 16
	*(*int64)(unsafe.Add(a, uint32(b+x))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	aT = m.G0
	y = aT - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	aU = Fn12717(m, aS, 16856936, b)
	a = m.M
	m.G0 = y + x
	d = ac
a:
	m.G0 = b + 64
	return d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	g = G
	r = G + 4
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	d = 4
	goto a
r:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	switch L + 4 {
	case 0, 3:
		goto w
	default:
	case 2:
		goto x
	case 4:
		goto v
	case 10:
		goto y
	case 11:
		goto z
	case 44:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	d = 23
	goto a
k:
	W = 560
	goto l
m:
	aa = Y
	goto n
o:
	aL = base.F32_div(base.F32_convert_i64_u(aJ+22), float32(22))
	goto p
t:
	aM = base.F32_div(base.F32_convert_i64_u(E+22), float32(22))
	goto u
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch b6 + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
E:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	goto i
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, b4, aE, f-aE)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + -1
	goto b
w:
	if l5 != 0 {
		goto G
	}
	d = 20
	goto a
x:
	if l5 != 0 {
		goto H
	}
	d = 6
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(H)))
	if B == 0 {
		goto I
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bz != 0 {
		goto F
	}
	av = f
J:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+52, av, b+60, bB)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + aw
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, bG, ax, bH-ax)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + -1
	if uint32(bD) <= uint32(aw) {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = bK
	goto J
z:
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if an == 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + ao
	bg = 10
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, bh, b+60, ao)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + -1
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if ad == 0 {
		goto L
	}
	l = l0 + 636
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ad].(func(*base.Module, int32))(m, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aX + -1
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	*(*int32)(unsafe.Add(a, uint32(l4))) = al
	be = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if be == 2 {
		goto M
	}
	am = 0
N:
	d = am
	goto a
L:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if ae == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if aY != 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 == aZ {
		ag = s
		ah = t
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	ag = af + 4
	ah = af
P:
	ai = l0 + 64
	n = l0 + 636
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, a1)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5 + aj
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, a6, ak, a7-ak)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ba + -1
	if uint32(aj) < uint32(a3) {
		goto Q
	}
	goto d
O:
	o = l0 + 636
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ae].(func(*base.Module, int32, int32, int32))(m, bc, z, f-z)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bd + -1
	goto d
M:
	am = 35
	goto N
K:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj != 0 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if l1 == bk {
		ar = t
		as = s
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	ar = aq
	as = aq + 4
e:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, bm)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(as))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + at
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, br, au, bs-au)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + -1
	if uint32(at) < uint32(bo) {
		goto e
	}
	goto b
R:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, bx, A, f-A)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by + -1
	goto b
I:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bL != 0 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if l1 == bM {
		aA = t
		aB = s
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	aA = az
	aB = az + 4
f:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, f, b+56, bO)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + aC
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, bT, aD, bU-aD)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + -1
	if uint32(aC) < uint32(bQ) {
		goto f
	}
	goto b
S:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, bZ, C, f-C)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + -1
	goto b
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b1
	d = 0
	goto a
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b2
	d = 0
	goto a
B:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if b8 == 0 {
		goto E
	}
	d = 23
	goto a
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	d = 35
	goto a
D:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
	d = 0
	goto a
}
func Fn8795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a2, b, a3, a4, a5, X, x, a6, Y, Z, a7, q, I, aa, ab, a8 int32
	var ac, ad, J, K, a9, ba, bb, bc, bd, L, be, bf, bg, N, bh, O int32
	var ae, af, bi, r, P, ag, ah, bj, ai, aj, Q, R, bk, bl, bm, bn int32
	var bo, S, bp, t, bq, br, bs, g, ak, o, al, bt, y, am, an, ao int32
	var ap, bu, aq, T, bv, bw, ar, z, bx, by, bz, bA, u, as, at, bB int32
	var bC, bD, bE, A, au, bF, av, d, bG, v, B, aw, w, U, bH, ax int32
	var p, ay, bI, bJ, bK, az, aA, e, aB, aC, aD, bL, V, C, bM, bN int32
	var bO, aE, bP, bQ, aF, aG, aH, aI, bR, aJ, aK, bS, bT, aL, bU, bV int32
	var bW, bX, bY, aM, f, h, bZ, c, b0, b1, b2, b3, D, b4, W, aN int32
	var E, b5, b6, b7, b8, F, s, b9, ca, aO, cb, G, cc, aP, aQ, cd int32
	var ce, cf, cg, i, ch, j, ci, k, cj, l, ck, cl, cm, cn, co, H int32
	var cp, cq, cr, aR, cs, ct, n int32
	var cu, cv, cw, cx, cy, cz, aS, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var aT, cJ, aU, aV, aW, aX, aY, aZ, a0, cK, cL, cM, a1 int64
	_ = bq
	a2 = m.G0
	b = a2 - 192
	m.G0 = b
	Fn8799(m, b+136, l1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 == -1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	cu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a5 != -1 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if X != 0 {
		ak = X
		goto e
	}
c:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co != 0 {
		goto v
	}
	H = Fn12723(m, 16)
	a = m.M
	if H == 0 {
		goto w
	}
	cp = 0
	cK = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(H))) = cL
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq != cp {
		cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, cr)
		a = m.M
	}
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
v:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cs
	cM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 192
	return
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto t
f:
	ct = m.G0
	n = ct - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 191
	a1 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a1)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a1)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= al {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
x:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o+85))))
	if bt&2 == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+432)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		aq = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
	T = y
z:
	if T != 0 {
		e = T
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = bw + 88
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bv
	if z == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	if by == 2 {
		goto B
	}
	bz = 0
	bA = m.G0
	u = bA - 16
	m.G0 = u
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bz
	at = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 191
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	if bB != 2 {
		goto C
	}
	Fn4273(m, at)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = as
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bD == bC {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = u + 16
B:
	bE = *(*int32)(unsafe.Add(a, _consts[30]))
	if bx == bE {
		goto D
	}
	A = b + 104
	au = 0
	bF = m.G0
	av = 48
	d = bF - av
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(au)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bG)
	Fn11411(m, d+36, d+47)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = cD
	m.G0 = d + av
E:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ax = 0
	p = Fn3050(m, 19597120, 23, 1, ax, ax)
	a = m.M
	if p == 0 {
		goto F
	}
	if bH == 0 {
		e = p
		goto a
	}
	if U == 0 {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == 0 {
		goto H
	}
	m.T0[ay].(func(*base.Module, int32))(m, U)
	a = m.M
H:
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bI == 0 {
		e = p
		goto a
	}
	Fn12726(m, U)
	a = m.M
	e = p
a:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	aC = Fn2152(m, e)
	a = m.M
	if aC != 0 {
		goto I
	}
	aD = b + 144
	bL = m.G0
	V = bL - 16
	m.G0 = V
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto J
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	if bN == 2 {
		goto K
	}
	Fn8564(m, V+15)
	a = m.M
K:
	bO = *(*int32)(unsafe.Add(a, _consts[30]))
	if bM == bO {
		goto L
	}
	Fn8565(m, aD, C)
	a = m.M
M:
	m.G0 = V + 16
	cE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cH
	aE = 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	bP = Fn8801(m, e, b+32, b+84, 19618064)
	a = m.M
	if bP != 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ
	cI = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto j
	}
	Fn2144(m, o)
	a = m.M
j:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn8725(m, b+72, bR)
	a = m.M
	aJ = Fn12723(m, 50)
	a = m.M
	if aJ == 0 {
		goto P
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 50
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	bS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bS == -1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+176)
	bT = Fn8682(m, b+32, 19618064, 16780778, b+136)
	a = m.M
	if bT == 0 {
		goto k
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1 + 16
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 < uint32(a6-x) {
		L = x
		goto m
	}
	Y = 2
	Z = 1
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	I = Y + x
	if uint32(Y) <= uint32(I) {
		goto R
	}
	aa = 0
	Fn8633(m, aa, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+32)
	bg = Fn8682(m, b, 19618064, 16963324, b+136)
	a = m.M
	if bg != 0 {
		goto S
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if N == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 41 < uint32(bh-O) {
		S = O
		goto o
	}
	ae = 42
	af = 1
	bi = m.G0
	r = bi - 16
	m.G0 = r
	P = ae + O
	if uint32(ae) <= uint32(P) {
		goto T
	}
	ag = 0
	Fn8633(m, ag, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = 8250
	*(*uint16)(unsafe.Add(a, uint32(be+L))) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 2
	goto l
U:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = bd
	goto m
R:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 8
	ad = ab << 1
	if uint32(I) < uint32(ad) {
		goto V
	}
	J = I
W:
	if uint32(J) < uint32(ac) {
		goto X
	}
	K = J
Y:
	Fn8635(m, q+4, ab, a8, K, Z, Z)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9 != 1 {
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, ba, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	J = ad
	goto W
X:
	K = ac
	goto Y
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	m.G0 = q + 16
	goto U
n:
	if N == 0 {
		goto c
	}
	ak = N
	goto e
S:
	bs = m.G0
	g = bs - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(g))) = 19595047
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 191
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19597104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = bp + S
	bq = 0
	cv = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(t))) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = cz
	br = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(t)+40)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S + 42
	goto n
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = bo
	goto o
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 8
	aj = ah << 1
	if uint32(P) < uint32(aj) {
		goto ab
	}
	Q = P
ac:
	if uint32(Q) < uint32(ai) {
		goto ad
	}
	R = Q
ae:
	Fn8635(m, r+4, ah, bj, R, af, af)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bk != 1 {
		goto af
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Q = aj
	goto ac
ad:
	R = ai
	goto ae
af:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	m.G0 = r + 16
	goto aa
p:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
		Fn12726(m, cl)
		a = m.M
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cm == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12726(m, cn)
	a = m.M
	goto c
ag:
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(l))) = 19595047
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 191
	a0 = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a0)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a0)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 19597144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ci = m.G0
	k = ci - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 28
	*(*int32)(unsafe.Add(a, uint32(k))) = 19598404
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 191
	aZ = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aZ)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aZ)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 19598432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 1, 50)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = m.G0
	j = ch - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 191
	aY = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aY)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aY)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = aq
	goto z
y:
	an = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ao = Fn12692(m, an, 46)
	a = m.M
	if ao != 0 {
		goto ai
	}
	ap = an
aj:
	bu = Fn3052(m, ap)
	a = m.M
	aq = bu
	goto g
ai:
	ap = ao + 1
	goto aj
A:
	v = b + 104
	B = Fn12722(m, 8)
	a = m.M
	if B != 0 {
		goto ak
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11406(m, u+4)
	a = m.M
	goto h
ak:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(B))) = 19765396
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aw)
	goto E
G:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(bJ < bK) {
		Fn8601(m, w)
		a = m.M
		e = p
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		e = p
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		e = p
		goto a
	}
	Fn2144(m, w)
	a = m.M
	e = p
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aE = aB
	goto N
L:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, aD)
	a = m.M
	goto M
k:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = b + 84
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bZ = m.G0
	c = bZ - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if 50 < uint32(h) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c+8)
	b0 = Fn8682(m, aM, 19618064, 16780778, c+32)
	a = m.M
	aO = b0
am:
	m.G0 = c + 48
	if aO != 0 {
		goto ah
	}
	if bY != 0 {
		Fn12726(m, f)
		a = m.M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cJ
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch cc + 1 {
	case 0:
		goto an
	case 1:
		goto b
	default:
	}
	Fn12726(m, G)
	a = m.M
b:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cd == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1 + 28
	aU = 32
	aV = base.I64_extend_i32_u(int32(4631)) << (uint(aU) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aV | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_u(int32(4650))<<(uint(aU)%64) | base.I64_extend_i32_u(b+84)
	ce = Fn8682(m, b, 19618064, 16968216, b+136)
	a = m.M
	if ce != 0 {
		goto ag
	}
	goto p
Q:
	aL = b + 136
	bU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8802(m, aL, bU)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(aL)
	bV = Fn8682(m, b+32, 19618064, 16780778, b+176)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if !(bW < 1) {
		bX = *(*int32)(unsafe.Add(a, uint32(b)+140))
		Fn12726(m, bX)
		a = m.M
	}
	if bV != 0 {
		goto f
	}
	goto k
al:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+25)))
	if b1 <= -65 {
		goto ap
	}
	W = 25
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aN = h + -24
	E = f + aN
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if b5 <= -65 {
		goto aq
	}
	F = 0
d:
	s = F + aN
ar:
	if uint32(s) < uint32(h) {
		goto as
	}
	if h == s {
		goto r
	}
at:
	Fn8634(m, f, h, s, h, 19578152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn8634(m, f, h, 0, D, 19578136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+24)))
	if !(b2 <= -65) {
		W = 24
		goto q
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+23)))
	if -65 < b3 {
		goto av
	}
	D = 22
aw:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(f+D))))
	if b4 <= -65 {
		goto au
	}
	W = D
	goto q
av:
	D = 23
	goto aw
aq:
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if !(b6 <= -65) {
		F = 1
		goto d
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if !(b7 <= -65) {
		F = 2
		goto d
	}
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	if !(-64 <= b8) {
		s = h + -20
		goto ar
	}
	F = 3
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h - s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + s
	aT = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aT | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aT | base.I64_extend_i32_u(c+16)
	ca = Fn8682(m, aM, 19618064, 16777348, c+32)
	a = m.M
	aO = ca
	goto am
as:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if b9 < -64 {
		goto at
	}
	goto r
an:
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, G)
	a = m.M
	goto b
ao:
	aW = base.I64_extend_i32_u(int32(4631)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW | base.I64_extend_i32_u(b+32)
	cf = Fn8682(m, b, 19618064, 16968182, b+136)
	a = m.M
	if cf == 0 {
		goto p
	}
	cg = m.G0
	i = cg - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(i))) = 19595047
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 191
	aX = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aX)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aX)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 19597160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 1, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cl, b, d, u, cm, az, aA, aB, r, s, cn, i, aC, aD, co, cp int32
	var aE, H, aF, cq, n, cr, ai, aG, I, cs, ct, aH, cu, j, cv, aI int32
	var e, aJ, cw, cx, aK, aL, aj, aM, J, cy, cz, aN, aO, aP, cA, aQ int32
	var v, cB, cC, aR, aS, cD, cE, w, cF, cG, aT, aU, aV, K, L, aW int32
	var aX, ak, aY, cH, cI, f, cJ, aZ, N, O, x, k, cK, cL, g, a0 int32
	var cM, cN, a1, a2, al, a3, P, cO, cP, a4, a5, a6, cQ, a7, y, cR int32
	var cS, a8, a9, cT, cU, z, cV, cW, ba, bb, am, cX, Q, cY, o, an int32
	var bc, cZ, bd, ao, c0, c1, c2, c3, c4, A, c5, c, be, c6, bf, bg int32
	var c7, c8, bh, c9, bi, da, bj, db, dc, dd, de, df, R, dg, dh, di int32
	var dj, bk, dk, ap, S, dl, p, aq, bl, bm, dm, bn, bo, ar, as, dn int32
	var do, dp, dq, dr, at, ds, dt, du, bp, bq, dv, dw, br, T, U, bs int32
	var bt, bu, bv, bw, bx, by, V, W, bz, bA, bB, bC, bD, bE, bF, bG int32
	var t, bH, bI, au, X, B, l, dx, dy, h, bJ, dz, dA, bK, bL, av int32
	var bM, Y, dB, dC, bN, bO, bP, dD, bQ, C, dE, dF, bR, bS, dG, dH int32
	var D, dI, dJ, bT, bU, aw, dK, Z, dL, q, ax, bV, dM, bW, ay, dN int32
	var dO, dP, dQ, dR, E, dS, F, aa, bX, bY, ab, bZ, b0, dT, ac, ad int32
	var b1, b2, b3, b4, b5, b6, G, ae, b7, b8, af, b9, ca, dU, ag, ah int32
	var cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int64
	_, _, _ = cK, dh, dx
	cl = m.G0
	b = cl - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if cm == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == az {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	ch = base.I64_extend_i32_u(int32(4630)) << 32
	aA = 4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch | base.I64_extend_i32_u(b+aA)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch | base.I64_extend_i32_u(b+84)
	aB = 8
	Fn8591(m, b+44, 16777635, b+aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	r = l0 + aB
	s = b + 40
	cn = m.G0
	i = cn - 32
	m.G0 = i
	aC = Fn8818(m)
	a = m.M
	Fn8799(m, i+aA, s)
	a = m.M
	if aC == 2 {
		goto P
	}
	Fn4821(m, aC)
	a = m.M
P:
	aD = -1
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[28]))
	aE = cp + aD
	*(*int32)(unsafe.Add(a, _consts[28])) = aE
	H = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if H == co {
		goto m
	}
	if 0 < aE {
		goto Q
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
D:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aV {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
R:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if L == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aW + 1
E:
	if K == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aX {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aX + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 28
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == ak {
		au = ak
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	f = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aZ = 0
	N = aZ
	O = aZ
	x = cI
S:
	if u != N {
		goto T
	}
	k = Fn12723(m, 47)
	a = m.M
	if k == 0 {
		goto U
	}
	cK = 0
	dX = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(k)+39)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(k))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 201863462912
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967249
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if cL != 0 {
		goto V
	}
	g = b + 40
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a0 == 2 {
		goto n
	}
	if a0 != 0 {
		goto W
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cM == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = cN
X:
	Fn12725(m, a7)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if y == 0 {
		goto e
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[28]))
	if cR < cS {
		goto Y
	}
	Fn8601(m, y)
	a = m.M
e:
	cT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cT < 1 {
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, cU)
	a = m.M
Z:
	z = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if z == 0 {
		goto f
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[28]))
	if cV < cW {
		goto aa
	}
	Fn8601(m, z)
	a = m.M
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	F = b + 8
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aa == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto o
	}
	Fn2144(m, aa)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ab == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0
	if b0 != 0 {
		goto p
	}
	Fn2144(m, ab)
	a = m.M
p:
	dT = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dT == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if ad == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b2
	if b2 != 0 {
		goto q
	}
	Fn2144(m, ad)
	a = m.M
q:
	if ac == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4
	if b4 != 0 {
		goto g
	}
	Fn2144(m, ac)
	a = m.M
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
ab:
	Fn2144(m, d)
	a = m.M
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e = b + 40
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aJ == 2 {
		goto r
	}
	if aJ != 0 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cw == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = cx
ae:
	Fn12725(m, aQ)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if v == 0 {
		goto h
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[28]))
	if cB < cC {
		goto af
	}
	Fn8601(m, v)
	a = m.M
h:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cD < 1 {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, cE)
	a = m.M
ag:
	w = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if w == 0 {
		goto i
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[28]))
	if cF < cG {
		goto ah
	}
	Fn8601(m, w)
	a = m.M
ai:
	goto a
m:
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cq != -1 {
		goto aj
	}
	aG = aD
	ck = ci
ak:
	I = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if I == 0 {
		goto s
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[28]))
	if cs < ct {
		goto al
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aF {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aF + 1
	goto m
s:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cu
	dV = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dV
	j = Fn12722(m, 32)
	a = m.M
	if j == 0 {
		goto am
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cv
	dW = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dW
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	m.G0 = i + 32
	goto ac
an:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	n = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if n != 0 {
		goto ao
	}
	cj = 1
ap:
	aG = n
	ck = base.I64_extend_i32_u(n)<<32 | cj
	goto ak
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ai = Fn12722(m, n)
	a = m.M
	if ai == 0 {
		goto an
	}
	if n == 0 {
		goto aq
	}
	base.MemoryCopy(m, ai, cr, n)
aq:
	cj = base.I64_extend_i32_u(ai)
	goto ap
al:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
	goto s
am:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aL == 0 {
		goto ar
	}
	aj = aK
	aM = aL
as:
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[28]))
	if cy < cz {
		goto at
	}
	Fn8601(m, J)
	a = m.M
t:
	aP = aM + -1
	if aP != 0 {
		aj = aj + 4
		aM = aP
		goto as
	}
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cA == 0 {
		goto r
	}
	aQ = aK
	goto ae
at:
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, J)
	a = m.M
	goto t
af:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
	goto h
i:
	goto ai
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
	goto i
b:
	G = b + 8
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ae == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto u
	}
	Fn2144(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if af == 0 {
		goto v
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ca
	if ca != 0 {
		goto v
	}
	Fn2144(m, af)
	a = m.M
v:
	dU = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if dU == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ah == 0 {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto w
	}
	Fn2144(m, ah)
	a = m.M
w:
	if ag == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		goto j
	}
	Fn2144(m, ag)
	a = m.M
j:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto a
	}
	goto ab
au:
	Fn8571(m, 1, 45)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8594(m, 19779544, 81, 19580572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 1, 47)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if uint32(u) <= uint32(au) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+au<<2+16)))
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = B + 1
	if B == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	if B != 0 {
		goto x
	}
	Fn2144(m, X)
	a = m.M
x:
	l = Fn12723(m, 45)
	a = m.M
	if l == 0 {
		goto au
	}
	dx = 0
	ec = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(l)+37)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(l))) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 193273528320
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -4294967251
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if dy != 0 {
		goto aw
	}
	h = b + 40
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ == 2 {
		goto y
	}
	if bJ != 0 {
		goto ax
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dz == 0 {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bQ = dA
ay:
	Fn12725(m, bQ)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if C == 0 {
		goto k
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[28]))
	if dE < dF {
		goto az
	}
	Fn8601(m, C)
	a = m.M
k:
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dG < 1 {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, dH)
	a = m.M
aA:
	D = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if D == 0 {
		goto l
	}
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if dI < dJ {
		goto aB
	}
	Fn8601(m, D)
	a = m.M
aC:
	goto d
aD:
	au = bH
	goto G
T:
	c = *(*int32)(unsafe.Add(a, uint32(d+O+16)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
aE:
	Fn8896(m, b+40, b+8, N)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c6 == 0 {
		goto aF
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg == 0 {
		bw = c
		goto H
	}
	goto b
V:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if am != cX {
		goto I
	}
	Q = l3 + 144
	cY = m.G0
	o = cY - 16
	m.G0 = o
	an = 4
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bd = bc << 1
	if uint32(an) < uint32(bd) {
		goto aG
	}
	ao = an
aH:
	Fn8635(m, o+an, bc, cZ, ao, 4, 36)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c0 != 1 {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, c1, c2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a2 == 0 {
		goto aJ
	}
	al = a1
	a3 = a2
aK:
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
	if cO < cP {
		goto aL
	}
	Fn8601(m, P)
	a = m.M
z:
	a6 = a3 + -1
	if a6 != 0 {
		al = al + 4
		a3 = a6
		goto aK
	}
aJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cQ == 0 {
		goto n
	}
	a7 = a1
	goto X
aL:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	if a5 != 0 {
		goto z
	}
	Fn2144(m, P)
	a = m.M
	goto z
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
	goto e
f:
	goto d
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto f
	}
	Fn2144(m, z)
	a = m.M
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = am + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	A = c4 + am*36
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(A))) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d6
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = c5
	goto d
aG:
	ao = bd
	goto aH
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c3
	m.G0 = o + 16
	goto I
c:
	bH = N + 1
	bI = O + 4
	if aY<<2 != bI {
		N = bH
		O = bI
		x = t
		goto S
	}
	goto aD
J:
	Fn2144(m, bF)
	a = m.M
	t = bG
	goto c
aM:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bh
	W = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bi
	if W == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bA
	if bA != 0 {
		goto A
	}
	Fn2144(m, W)
	a = m.M
A:
	bB = 2
	if V == 0 {
		t = bB
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bC {
		t = bB
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	bE = 2
	if bD != 0 {
		t = bE
		goto c
	}
	bF = V
	bG = bE
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		t = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by == 0 {
		bF = c
		bG = x
		goto J
	}
	t = x
	goto c
H:
	Fn2144(m, bw)
	a = m.M
	goto b
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c7 != 1 {
		goto aN
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = c9
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = c8
	da = *(*int32)(unsafe.Add(a, uint32(cH+O)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	bj = da + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if db != 1 {
		bk = bj
		goto aO
	}
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dc == 3 {
		goto K
	}
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	switch dd {
	default:
	case 2:
		goto aP
	case 3:
		goto K
	}
	de = 0
	df = 2
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(df)
	R = Fn12722(m, 112)
	a = m.M
	if R == de {
		goto aQ
	}
	dg = 32
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967297
	dh = 0
	di = 3
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(di)
	*(*int32)(unsafe.Add(a, _consts[50])) = R
K:
	dj = *(*int32)(unsafe.Add(a, _consts[50]))
	bk = dj + 8
aO:
	if cJ&1 != 0 {
		goto av
	}
	if x&255 == 1 {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dk != ap {
		at = ap
		goto M
	}
	S = 1
	dl = m.G0
	p = dl - 16
	m.G0 = p
	aq = S + ap
	if uint32(S) <= uint32(aq) {
		goto aR
	}
	bl = 0
	Fn8633(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(du)
	Fn8994(m, b+84, bk, b+40, f, l3)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto N
	}
	Fn2144(m, c)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dv == -1 {
		goto aM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dw
	eb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eb
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = br
	T = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bh
	U = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bi
	if U == br {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto B
	}
	Fn2144(m, U)
	a = m.M
B:
	if T == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		goto b
	}
	bw = T
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at + 1
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = 44
	*(*uint8)(unsafe.Add(a, uint32(ds+at))) = uint8(dt)
	goto L
aS:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = dr
	goto M
aR:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = 8
	bo = bm << 1
	if uint32(aq) < uint32(bo) {
		goto aT
	}
	ar = aq
aU:
	if uint32(ar) < uint32(bn) {
		goto aV
	}
	as = ar
aW:
	Fn8635(m, p+4, bm, dm, as, S, S)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dn != 1 {
		goto aX
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, do, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ar = bo
	goto aU
aV:
	as = bn
	goto aW
aX:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dq
	m.G0 = p + 16
	goto aS
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if aw != dK {
		goto O
	}
	Z = l3 + 144
	dL = m.G0
	q = dL - 16
	m.G0 = q
	ax = 4
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bW = bV << 1
	if uint32(ax) < uint32(bW) {
		goto aY
	}
	ay = ax
aZ:
	Fn8635(m, q+ax, bV, dM, ay, 4, 36)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN != 1 {
		goto a0
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dO, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bL == 0 {
		goto a1
	}
	av = bK
	bM = bL
a2:
	Y = *(*int32)(unsafe.Add(a, uint32(av)))
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[28]))
	if dB < dC {
		goto a3
	}
	Fn8601(m, Y)
	a = m.M
C:
	bP = bM + -1
	if bP != 0 {
		av = av + 4
		bM = bP
		goto a2
	}
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dD == 0 {
		goto y
	}
	bQ = bK
	goto ay
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto C
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto C
	}
	Fn2144(m, Y)
	a = m.M
	goto C
az:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
	goto k
l:
	goto aC
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = aw + 1
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	E = dR + aw*36
	ei = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = el
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = dS
	goto d
aY:
	ay = bW
	goto aZ
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dQ
	m.G0 = q + 16
	goto O
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a4, b, a5, a6, R, S, a7, a8, a9, i, ba, s, D, n, E, T int32
	var bb, f, bc, bd, o, U, g, h, F, be, bf, V, t, bg, bh, bi int32
	var bj, p, W, X, bk, bl, bm, bn, Y, bo, Z, e, bp, q, u, aa int32
	var c, ab, ac, bq, ad, br, ae, bs, af, ag, ah, ai, aj, ak, al, am int32
	var bt, an, ao, ap, bu, bv, bw, aq, ar, as, at, bx, by, d, bz, bA int32
	var G, v, bB, j, H, au, av, bC, aw, ax, I, J, bD, bE, bF, bG int32
	var bH, K, bI, bJ, bK, ay, bL, L, w, bM, k, N, az, aA, bN, aB int32
	var aC, O, P, bO, bP, bQ, bR, bS, Q, bT, bU, aD, aE, x, y, aF int32
	var aG, aH, aI, z, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, l, aT int32
	var aU, A, B, aV, aW, aX, aY, C, aZ, a0, a1, a2, r, a3 int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf int64
	a4 = m.G0
	b = a4 - 160
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if a5 != 0 {
		goto v
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if a6&1 == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
x:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 0
	D = 0
y:
	n = S + s
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= T {
		f = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	f = bb
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn8921(m, b+112, a9, a8, b+4, l5)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc != 1 {
		goto A
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn9002(m, l0, b+8)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	a3 = s + 36
	if R*36 != a3 {
		s = a3
		D = r
		goto y
	}
	goto n
B:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ap
	B = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ao
	if B == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	if A == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto f
	}
	Fn2144(m, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = an
	if C == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		r = c
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		r = c
		goto b
	}
	Fn2144(m, c)
	a = m.M
	r = c
	goto b
c:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		r = l
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		r = l
		goto b
	}
	Fn2144(m, f)
	a = m.M
	r = l
	goto b
C:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bt != 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bu == 1 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if aq == 2 {
		goto E
	}
	ar = aq
F:
	if ar&3 == 1 {
		goto G
	}
	as = 0
H:
	at = S + (as + s)
	bx = *(*int32)(unsafe.Add(a, uint32(at+8)))
	by = *(*int32)(unsafe.Add(a, uint32(at+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if bz == 1 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != G {
		K = G
		goto p
	}
	v = 1
	bB = m.G0
	j = bB - 16
	m.G0 = j
	H = v + G
	if uint32(v) <= uint32(H) {
		goto I
	}
	au = 0
	Fn8633(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bd != 1 {
		l = D
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
J:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	F = Fn2167(m, ba, o)
	a = m.M
	if F != 0 {
		c = F
		goto K
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	V = bf + 88
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	if t == 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh == 2 {
		goto M
	}
	bi = 0
	bj = m.G0
	p = bj - 16
	m.G0 = p
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bi
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 159
	bk = *(*int32)(unsafe.Add(a, _consts[27]))
	if bk != 2 {
		goto N
	}
	Fn4273(m, X)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = W
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bm == bl {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = p + 16
M:
	bn = *(*int32)(unsafe.Add(a, _consts[30]))
	if bg == bn {
		goto O
	}
	Y = 0
	bo = m.G0
	Z = 48
	e = bo - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bp)
	Fn11411(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = b2
	m.G0 = e + Z
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
P:
	c = D
K:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto r
	}
	Fn2144(m, o)
	a = m.M
r:
	if F != 0 {
		goto Q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9002(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
O:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	q = b + 80
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, p+4)
	a = m.M
	goto q
R:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	ad = n + 28
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if br != 0 {
		goto S
	}
	ae = 0
T:
	Fn9152(m, b+40, c, bq, a7, ae)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bs != 1 {
		goto C
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	Fn9002(m, l0, b+112)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
S:
	ae = ad
	goto T
D:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g == 0 {
		l = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		l = c
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		l = c
		goto c
	}
	Fn2144(m, g)
	a = m.M
	l = c
	goto c
E:
	ar = bw
	goto F
G:
	as = 16
	goto H
o:
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(bK)
	Fn9023(m, b+112, d, by, bx)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != -1 {
		aE = ay
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != L {
		Q = L
		goto u
	}
	w = 1
	bM = m.G0
	k = bM - 16
	m.G0 = k
	N = w + L
	if uint32(w) <= uint32(N) {
		goto U
	}
	az = 0
	Fn8633(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = 44
	*(*uint8)(unsafe.Add(a, uint32(bI+K))) = uint8(bJ)
	goto o
V:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bH
	goto p
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = 8
	ax = av << 1
	if uint32(H) < uint32(ax) {
		goto W
	}
	I = H
X:
	if uint32(I) < uint32(aw) {
		goto Y
	}
	J = I
Z:
	Fn8635(m, j+4, av, bC, J, v, v)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bD != 1 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	I = ax
	goto X
Y:
	J = aw
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	m.G0 = j + 16
	goto V
t:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	x = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ao
	y = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ap
	if x == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = an
	if z == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + 1
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = 58
	*(*uint8)(unsafe.Add(a, uint32(bT+Q))) = uint8(bU)
	Fn8994(m, b+112, bv+8, b+8, d, l5)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == -1 {
		goto B
	}
	aE = aD
	goto t
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = bS
	goto u
U:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = 8
	aC = aA << 1
	if uint32(N) < uint32(aC) {
		goto ac
	}
	O = N
ad:
	if uint32(O) < uint32(aB) {
		goto ae
	}
	P = O
af:
	Fn8635(m, k+4, aA, bN, P, w, w)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bO != 1 {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	O = aC
	goto ad
ae:
	P = aB
	goto af
ag:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	m.G0 = k + 16
	goto ab
}
func Fn9063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a4, b, a5, a6, R, S, a7, a8, a9, i, ba, s, D, n, E, T int32
	var bb, f, bc, bd, o, U, g, h, F, be, bf, V, t, bg, bh, bi int32
	var bj, p, W, X, bk, bl, bm, bn, Y, bo, Z, e, bp, q, u, aa int32
	var c, ab, ac, bq, ad, br, ae, bs, af, ag, ah, ai, aj, ak, al, am int32
	var bt, an, ao, ap, bu, bv, bw, aq, ar, as, at, bx, by, d, bz, bA int32
	var G, v, bB, j, H, au, av, bC, aw, ax, I, J, bD, bE, bF, bG int32
	var bH, K, bI, bJ, bK, ay, bL, L, w, bM, k, N, az, aA, bN, aB int32
	var aC, O, P, bO, bP, bQ, bR, bS, Q, bT, bU, aD, aE, x, y, aF int32
	var aG, aH, aI, z, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, l, aT int32
	var aU, A, B, aV, aW, aX, aY, C, aZ, a0, a1, a2, r, a3 int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, cf int64
	a4 = m.G0
	b = a4 - 160
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+196)))
	if a5 != 0 {
		goto v
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+195)))
	if a6&1 == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 160
	return
x:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = b + 120
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 0
	D = 0
y:
	n = S + s
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741824 <= T {
		f = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	f = bb
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	Fn8921(m, b+112, a9, a8, b+4, l5)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc != 1 {
		goto A
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn9002(m, l0, b+8)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	a3 = s + 36
	if R*36 != a3 {
		s = a3
		D = r
		goto y
	}
	goto n
B:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ap
	B = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ao
	if B == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	if A == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto f
	}
	Fn2144(m, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = an
	if C == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2144(m, C)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		r = c
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		r = c
		goto b
	}
	Fn2144(m, c)
	a = m.M
	r = c
	goto b
c:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		r = l
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		r = l
		goto b
	}
	Fn2144(m, f)
	a = m.M
	r = l
	goto b
C:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if bt != 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = f
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = g
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bu == 1 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+199)))
	if aq == 2 {
		goto E
	}
	ar = aq
F:
	if ar&3 == 1 {
		goto G
	}
	as = 0
H:
	at = S + (as + s)
	bx = *(*int32)(unsafe.Add(a, uint32(at+8)))
	by = *(*int32)(unsafe.Add(a, uint32(at+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if bz == 1 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA != G {
		K = G
		goto p
	}
	v = 1
	bB = m.G0
	j = bB - 16
	m.G0 = j
	H = v + G
	if uint32(v) <= uint32(H) {
		goto I
	}
	au = 0
	Fn8633(m, au, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bd != 1 {
		l = D
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
J:
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	F = Fn2167(m, ba, o)
	a = m.M
	if F != 0 {
		c = F
		goto K
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	V = bf + 88
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	if t == 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[27]))
	if bh == 2 {
		goto M
	}
	bi = 0
	bj = m.G0
	p = bj - 16
	m.G0 = p
	W = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bi
	X = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 159
	bk = *(*int32)(unsafe.Add(a, _consts[27]))
	if bk != 2 {
		goto N
	}
	Fn4273(m, X)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = W
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bm == bl {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = p + 16
M:
	bn = *(*int32)(unsafe.Add(a, _consts[30]))
	if bg == bn {
		goto O
	}
	Y = 0
	bo = m.G0
	Z = 48
	e = bo - Z
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(Y)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bp)
	Fn11411(m, e+36, e+47)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = b2
	m.G0 = e + Z
	b3 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
P:
	c = D
K:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto r
	}
	Fn2144(m, o)
	a = m.M
r:
	if F != 0 {
		goto Q
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	Fn9002(m, l0, b+112)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if g == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
	goto d
O:
	Fn8570(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	q = b + 80
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, p+4)
	a = m.M
	goto q
R:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+194)))
	ad = n + 28
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if br != 0 {
		goto S
	}
	ae = 0
T:
	Fn9152(m, b+40, c, bq, a7, ae)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bs != 1 {
		goto C
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	Fn9002(m, l0, b+112)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
S:
	ae = ad
	goto T
D:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	if h == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if g == 0 {
		l = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		l = c
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		l = c
		goto c
	}
	Fn2144(m, g)
	a = m.M
	l = c
	goto c
E:
	ar = bw
	goto F
G:
	as = 16
	goto H
o:
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(bK)
	Fn9052(m, b+112, d, by, bx)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != -1 {
		aE = ay
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != L {
		Q = L
		goto u
	}
	w = 1
	bM = m.G0
	k = bM - 16
	m.G0 = k
	N = w + L
	if uint32(w) <= uint32(N) {
		goto U
	}
	az = 0
	Fn8633(m, az, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = 44
	*(*uint8)(unsafe.Add(a, uint32(bI+K))) = uint8(bJ)
	goto o
V:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bH
	goto p
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = 8
	ax = av << 1
	if uint32(H) < uint32(ax) {
		goto W
	}
	I = H
X:
	if uint32(I) < uint32(aw) {
		goto Y
	}
	J = I
Z:
	Fn8635(m, j+4, av, bC, J, v, v)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bD != 1 {
		goto aa
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bE, bF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	I = ax
	goto X
Y:
	J = aw
	goto Z
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	m.G0 = j + 16
	goto V
t:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	x = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	*(*int32)(unsafe.Add(a, uint32(l5)+160)) = ao
	y = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	*(*int32)(unsafe.Add(a, uint32(l5)+164)) = ap
	if x == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto k
	}
	Fn2144(m, x)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+212))
	*(*int32)(unsafe.Add(a, uint32(l5)+212)) = an
	if z == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto m
	}
	Fn2144(m, z)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + 1
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = 58
	*(*uint8)(unsafe.Add(a, uint32(bT+Q))) = uint8(bU)
	Fn8996(m, b+112, bv+8, b+8, d, l5)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == -1 {
		goto B
	}
	aE = aD
	goto t
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = bS
	goto u
U:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = 8
	aC = aA << 1
	if uint32(N) < uint32(aC) {
		goto ac
	}
	O = N
ad:
	if uint32(O) < uint32(aB) {
		goto ae
	}
	P = O
af:
	Fn8635(m, k+4, aA, bN, P, w, w)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bO != 1 {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bP, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	O = aC
	goto ad
ae:
	P = aB
	goto af
ag:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	m.G0 = k + 16
	goto ab
}
func Fn9629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cq, c, al, cr, cs, ct, cu, T, am, aL, cv, aM, aN, aO, aP, aQ int32
	var aR, cw, an, ao, aS, aT, aU, cx, ap, aq, i, aV, aW, aX, ar, as int32
	var o, b, cy, cz, U, V, cA, cB, aY, j, aZ, a0, a1, a2, a3, at int32
	var a4, cC, a5, cD, g, cE, cF, cG, z, au, cH, r, A, a6, cI, B int32
	var cJ, cK, W, cL, cM, cN, X, a7, a8, a9, ba, cO, bb, bc, av, bd int32
	var d, e, C, be, Y, cP, s, D, E, cQ, Z, cR, cS, cT, aa, bf int32
	var bg, bh, bi, bj, cU, cV, F, aw, cW, t, G, bk, cX, H, cY, cZ int32
	var ab, c0, c1, c2, ac, bl, bm, bn, bo, c3, bp, ax, c4, I, bq, c5 int32
	var c6, k, l, br, bs, ay, az, aA, bt, bu, bv, bw, bx, aB, J, c7 int32
	var u, K, L, c8, ad, c9, da, db, ae, by, bz, bA, bB, dc, dd, de int32
	var N, aC, df, v, O, bC, dg, P, dh, di, af, dj, dk, dl, ag, bD int32
	var bE, bF, bG, dm, dn, bH, bI, p, bJ, bK, n, aD, do, dp, dq, bL int32
	var bM, dr, Q, ds, dt, du, bN, ah, dv, dw, dx, dy, w, bO, bP, dz int32
	var dA, dB, dC, bQ, dD, bR, f, dE, x, ai, bS, bT, bU, bV, bW, dF int32
	var aj, dG, q, aE, bX, dH, bY, aF, bZ, dI, dJ, dK, dL, dM, aG, b0 int32
	var dN, h, R, S, b1, b2, b3, aH, b4, aI, b5, b6, b7, dO, b8, b9 int32
	var ca, dP, dQ, dR, aJ, cb, dS, dT, cc, ak, cd, ce, dU, y, dV, dW int32
	var cf, dX, dY, dZ, aK int32
	var cg, ch, ci, d0, d1, d2, d3, cj, d4, d5, d6, d7, d8, ck, d9, ea int64
	var eb, ec, ed, ee, ef, eg, cl, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, cm, er, es, et, eu, cn, ev, ew, ex, ey, ez, eA, eB, eC, eD int64
	var co, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, cp, eU, eV, eW, eX, eY, eZ, e0, e1 int64
	_, _, _ = cv, ds, dX
	cq = m.G0
	c = cq - 384
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	if al <= -1 {
		goto G
	}
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = al + 1
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cs == cr {
		goto H
	}
	ct = 0
	cu = m.G0
	T = cu - 16
	m.G0 = T
	am = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if am == 1 {
		goto I
	}
	aL = am
J:
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(aL)
	if am != 1 {
		goto f
	}
	cv = 0
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(T)+15)) = uint8(aM)
	if aM == aN {
		goto K
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[52]))
	if aP == aO {
		goto L
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[53]))
	cw = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[52])) = aQ
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(aQ)
	an = aO
M:
	ao = *(*int32)(unsafe.Add(a, uint32(aR+an)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT
	if aT != 0 {
		goto g
	}
	Fn2144(m, ao)
	a = m.M
g:
	aU = an + 4
	if aP<<2 != aU {
		an = aU
		goto M
	}
	if cw == 0 {
		goto f
	}
	Fn12725(m, aR)
	a = m.M
f:
	m.G0 = T + 16
H:
	ap = Fn12723(m, 400)
	a = m.M
	if ap == 0 {
		goto N
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 100
	i = c + 344
	aV = 4
	aW = c + 248 | aV
	aX = c + 208 | aV
	ar = ap
	as = aq
	o = aq
O:
	b = c + 64
	switch as {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8:
		goto X
	case 9:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 13:
		goto ac
	case 14:
		goto ad
	case 15:
		goto ae
	case 16:
		goto af
	case 17:
		goto ag
	case 18:
		goto ah
	case 19:
		goto ai
	case 20:
		goto aj
	case 21:
		goto ak
	case 22:
		goto al
	case 23:
		goto am
	case 24:
		goto an
	case 25:
		goto ao
	case 26:
		goto ap
	case 27:
		goto aq
	case 28:
		goto ar
	case 29:
		goto as
	case 30:
		goto at
	case 31:
		goto au
	case 32:
		goto av
	case 33:
		goto aw
	case 34:
		goto ax
	case 35:
		goto ay
	case 36:
		goto az
	case 37:
		goto aA
	case 38:
		goto aB
	case 39:
		goto aC
	case 40:
		goto aD
	case 41:
		goto aE
	case 42:
		goto aF
	case 43:
		goto aG
	case 44:
		goto aH
	case 45:
		goto aI
	case 46:
		goto aJ
	case 47:
		goto aK
	case 48:
		goto aL
	case 49:
		goto aM
	case 50:
		goto aN
	case 51:
		goto aO
	case 52:
		goto aP
	case 53:
		goto aQ
	case 54:
		goto aR
	case 55:
		goto aS
	case 56:
		goto aT
	case 57:
		goto aU
	case 58:
		goto aV
	case 59:
		goto aW
	case 60:
		goto aX
	case 61:
		goto aY
	case 62:
		goto aZ
	case 63:
		goto a0
	case 64:
		goto a1
	case 65:
		goto a2
	case 66:
		goto a3
	case 67:
		goto a4
	case 68:
		goto a5
	case 69:
		goto a6
	case 70:
		goto a7
	case 71:
		goto a8
	case 72:
		goto a9
	case 73:
		goto ba
	case 74:
		goto bb
	case 75:
		goto bc
	case 76:
		goto bd
	case 77:
		goto be
	case 78:
		goto bf
	case 79:
		goto bg
	case 80:
		goto bh
	case 81:
		goto bi
	case 82:
		goto bj
	case 83:
		goto bk
	case 84:
		goto bl
	case 85:
		goto bm
	case 86:
		goto bn
	case 87:
		goto bo
	case 88:
		goto bp
	case 89:
		goto bq
	case 90:
		goto br
	case 91:
		goto bs
	case 92:
		goto bt
	case 93:
		goto bu
	case 94:
		goto bv
	case 95:
		goto bw
	case 96:
		goto bx
	case 97:
		goto by
	case 98:
		goto bz
	case 99:
		goto bA
	case 100:
		goto bB
	case 101:
		goto bC
	case 102:
		goto bD
	case 103:
		goto bE
	case 104:
		goto bF
	case 105:
		goto bG
	case 106:
		goto bH
	case 107:
		goto bI
	case 108:
		goto bJ
	case 109:
		goto bK
	case 110:
		goto bL
	case 111:
		goto bM
	case 112:
		goto bN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cy == -1 {
		goto h
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = d3
	cj = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = cj
	if base.I32_wrap_i64(cj) == -2147483588 {
		b8 = ar
		b9 = o
		goto i
	}
	cz = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55])))
	if V == cz {
		goto bO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[55]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56]))) = cB + -1
	Fn2197(m, V)
	a = m.M
	j = V
bP:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	at = j + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = at
	a4 = j + -4
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | cC&3
	*(*int32)(unsafe.Add(a, uint32(j+28))) = aZ
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aZ
	a5 = a0 + 3824
	cD = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cD + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = at
	g = j
bQ:
	if g == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 292
	cE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cF = Fn9377(m, cE, c+160)
	a = m.M
	if cF != 0 {
		goto bS
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cG
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+292))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = d4
	z = c + 336
	au = c + 144
	cH = m.G0
	r = cH - 48
	m.G0 = r
	A = Fn3049(m, 19763840, 4)
	a = m.M
	if A == 0 {
		goto bT
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(au)+8))
	B = Fn3049(m, a6, cI)
	a = m.M
	if B == 0 {
		goto bU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if cJ == 0 {
		goto bV
	}
	Fn12725(m, a6)
	a = m.M
bV:
	cK = Fn1807(m, g, A, B)
	a = m.M
	if -1 < cK {
		ck = 0
		goto bW
	}
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto bX
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cM = *(*int32)(unsafe.Add(a, _consts[27]))
	if cM == 2 {
		goto bY
	}
	Fn8564(m, r+47)
	a = m.M
bY:
	cN = *(*int32)(unsafe.Add(a, _consts[30]))
	if cL == cN {
		goto bZ
	}
	Fn8565(m, r+8, W)
	a = m.M
b0:
	X = r + 8
	d5 = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = d8
	ck = 1
bW:
	*(*int64)(unsafe.Add(a, uint32(z))) = ck
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto j
	}
	Fn2144(m, B)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto k
	}
	Fn2144(m, A)
	a = m.M
k:
	m.G0 = r + 48
	cO = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if cO == 0 {
		goto b1
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ec
d:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	Fn9357(m, c+104)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if o == 0 {
		goto b2
	}
	aH = b3
	b4 = o
b3:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b6
	if b6 != 0 {
		goto m
	}
	Fn2144(m, aI)
	a = m.M
m:
	b7 = b4 + -1
	if b7 != 0 {
		aH = aH + 4
		b4 = b7
		goto b3
	}
b2:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if dO != 0 {
		Fn12726(m, b3)
		a = m.M
	}
b4:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dR != 1 {
		goto b5
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cb != 0 {
		goto b6
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	cc = dT + 88
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aJ
	if ak == dS {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto e
	}
	Fn2144(m, ak)
	a = m.M
e:
	cf = 0
b7:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = dY + -1
	m.G0 = c + 384
	return cf
G:
	dZ = m.G0
	aK = dZ - 16
	m.G0 = aK
	if al != -1 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aK+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aL = ct
	goto J
L:
	cx = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(cx)
	goto f
K:
	Fn10203(m, T+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 4, 400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9632(m, c+24, c+196, 19599608)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dP != 0 {
		goto b4
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cf = dQ
	goto b7
bN:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483760
	goto a
bM:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483759
	goto a
bL:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483758
	goto a
bK:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483757
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483540
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483541
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483542
	goto a
bG:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483753
	goto a
bF:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483752
	goto a
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483751
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483750
	goto a
bC:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483749
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483748
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483747
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483746
	goto a
by:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483745
	goto a
bx:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483744
	goto a
bw:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483743
	goto a
bv:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483742
	goto a
bu:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483741
	goto a
bt:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483740
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483739
	goto a
br:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483738
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483737
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483736
	goto a
bo:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	goto a
bn:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483734
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483733
	goto a
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483732
	goto a
bk:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483731
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483730
	goto a
bi:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483729
	goto a
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483728
	goto a
bg:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483727
	goto a
bf:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483726
	goto a
be:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483725
	goto a
bd:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483724
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483723
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483722
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483721
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483720
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483719
	goto a
a7:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483718
	goto a
a6:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483717
	goto a
a5:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483716
	goto a
a4:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483715
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483714
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483713
	goto a
a1:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483712
	goto a
a0:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483711
	goto a
aZ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483710
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483709
	goto a
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483708
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483707
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483706
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483705
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483704
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483703
	goto a
aR:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483702
	goto a
aQ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483701
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483700
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483699
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483698
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483697
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483696
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483695
	goto a
aJ:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483694
	goto a
aI:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483693
	goto a
aH:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483692
	goto a
aG:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483691
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483690
	goto a
aE:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483689
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483688
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483687
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483686
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483685
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483684
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483683
	goto a
ax:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483682
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483681
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483680
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483679
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483678
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483677
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483676
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483675
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483674
	goto a
ao:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483673
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cg
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483672
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483625
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483626
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483627
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483666
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483665
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483664
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483663
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483662
	goto a
ac:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483661
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483660
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483659
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483658
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483657
	goto a
X:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483656
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483655
	goto a
V:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483654
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483653
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483652
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483651
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483650
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483649
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	goto a
i:
	Fn9357(m, c+104)
	a = m.M
	ca = as + 1
	if ca != 113 {
		ar = b8
		as = ca
		o = b9
		goto O
	}
	goto h
n:
	eY = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e1
	goto d
o:
	eU = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eX
	goto d
b9:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	dN = m.G0
	h = dN - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 383
	cp = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cp)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cp)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	aY = Fn4220(m, 20190240)
	a = m.M
	if aY != 0 {
		j = aY
		goto bP
	}
	Fn1777(m, 20193444)
	a = m.M
	g = 0
	goto bQ
bZ:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8566(m, r+8)
	a = m.M
	goto b0
b1:
	bb = c + 16
	bc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	av = 37
	if bc < 0 {
		goto cb
	}
	bd = 87
cc:
	switch bd {
	default:
		d = 19584280
		e = av
	case 1:
		goto cd
	case 2:
		goto ce
	case 3:
		goto cf
	case 4:
		goto cg
	case 5:
		goto ch
	case 6:
		goto ci
	case 7:
		goto cj
	case 8:
		goto ck
	case 9:
		goto cl
	case 10:
		goto cm
	case 11:
		goto cn
	case 12:
		goto co
	case 13:
		goto cp
	case 14:
		goto cq
	case 15:
		goto cr
	case 16:
		goto cs
	case 17:
		goto ct
	case 18:
		goto cu
	case 19:
		goto cv
	case 20:
		goto cw
	case 21:
		goto cx
	case 22:
		goto cy
	case 23:
		goto cz
	case 24:
		goto cA
	case 25:
		goto cB
	case 26:
		goto cC
	case 27:
		goto cD
	case 28:
		goto cE
	case 29:
		goto cF
	case 30:
		goto cG
	case 31:
		goto cH
	case 32:
		goto cI
	case 33:
		goto cJ
	case 34:
		goto cK
	case 35, 61:
		goto cL
	case 36:
		goto cM
	case 37:
		goto cN
	case 38:
		goto cO
	case 39:
		goto cP
	case 40:
		goto cQ
	case 41:
		goto cR
	case 42:
		goto cS
	case 43:
		goto cT
	case 44:
		goto cU
	case 45:
		goto cV
	case 46:
		goto cW
	case 47:
		goto cX
	case 48:
		goto cY
	case 49:
		goto cZ
	case 50:
		goto c0
	case 51:
		goto c1
	case 52:
		goto c2
	case 53:
		goto c3
	case 54:
		goto c4
	case 55:
		goto c5
	case 56:
		goto c6
	case 57:
		goto c7
	case 58:
		goto c8
	case 59:
		goto c9
	case 60:
		goto da
	case 62:
		goto db
	case 63:
		goto dc
	case 64:
		goto dd
	case 65:
		goto de
	case 66:
		goto df
	case 67:
		goto dg
	case 68:
		goto dh
	case 69:
		goto di
	case 70:
		goto dj
	case 71:
		goto dk
	case 72:
		goto dl
	case 73:
		goto dm
	case 74:
		goto dn
	case 75:
		goto do
	case 76:
		goto dp
	case 77:
		goto dq
	case 78:
		goto dr
	case 79:
		goto ds
	case 80:
		goto dt
	case 81:
		goto du
	case 82:
		goto dv
	case 83:
		goto dw
	case 84:
		goto dx
	case 85:
		goto dy
	case 86:
		goto dz
	case 87:
		goto dA
	case 88:
		goto dB
	case 89:
		goto dC
	case 90:
		goto dD
	case 91:
		goto dE
	case 92:
		goto dF
	case 93:
		goto dG
	case 94:
		goto dH
	case 95:
		goto dI
	case 96:
		goto dJ
	case 97:
		goto dK
	case 98:
		goto dL
	case 99:
		goto dM
	case 100:
		goto dN
	case 101:
		goto dO
	case 102:
		goto dP
	case 103:
		goto dQ
	case 104:
		goto dR
	case 105:
		goto dS
	case 106:
		goto dT
	case 107:
		goto dU
	case 108:
		goto dV
	case 109:
		goto dW
	case 110:
		goto dX
	case 111:
		goto dY
	case 112:
		goto dZ
	}
b:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(bb))) = d
	C = c + 336
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cP = m.G0
	s = cP - 48
	m.G0 = s
	D = Fn3049(m, 19599504, 23)
	a = m.M
	if D == 0 {
		goto d0
	}
	E = Fn3049(m, be, Y)
	a = m.M
	if E == 0 {
		goto d1
	}
	cQ = Fn1807(m, g, D, E)
	a = m.M
	if -1 < cQ {
		cl = 0
		goto d2
	}
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto d3
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cS = *(*int32)(unsafe.Add(a, _consts[27]))
	if cS == 2 {
		goto d4
	}
	Fn8564(m, s+47)
	a = m.M
d4:
	cT = *(*int32)(unsafe.Add(a, _consts[30]))
	if cR == cT {
		goto d5
	}
	Fn8565(m, s+8, Z)
	a = m.M
d6:
	aa = s + 8
	ed = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eg
	cl = 1
d2:
	*(*int64)(unsafe.Add(a, uint32(C))) = cl
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto p
	}
	Fn2144(m, E)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto q
	}
	Fn2144(m, D)
	a = m.M
q:
	m.G0 = s + 48
	eh = *(*int64)(unsafe.Add(a, uint32(c)+336))
	if eh != 1 {
		goto d7
	}
	ei = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = el
	goto d
dZ:
	d = 19589277
	e = 118
	goto b
dY:
	d = 19589115
	e = 162
	goto b
dX:
	d = 19589086
	e = 29
	goto b
dW:
	d = 19589017
	e = 69
	goto b
dV:
	d = 19588916
	e = 101
	goto b
dU:
	d = 19588830
	e = 86
	goto b
dT:
	d = 19588747
	e = 83
	goto b
dS:
	d = 19588716
	e = 31
	goto b
dR:
	d = 19588649
	e = 67
	goto b
dQ:
	d = 19588609
	e = 40
	goto b
dP:
	d = 19588572
	e = av
	goto b
dO:
	d = 19588521
	e = 51
	goto b
dN:
	d = 19588482
	e = 39
	goto b
dM:
	d = 19588419
	e = 63
	goto b
dL:
	d = 19588372
	e = 47
	goto b
dK:
	d = 19588336
	e = 36
	goto b
dJ:
	d = 19588301
	e = 35
	goto b
dI:
	d = 19588269
	e = 32
	goto b
dH:
	d = 19588228
	e = 41
	goto b
dG:
	d = 19588198
	e = 30
	goto b
dF:
	d = 19588160
	e = 38
	goto b
dE:
	d = 19588133
	e = 27
	goto b
dD:
	d = 19588108
	e = 25
	goto b
dC:
	d = 19588061
	e = 47
	goto b
dB:
	d = 19588004
	e = 57
	goto b
dA:
	d = 19587902
	e = 102
	goto b
dz:
	d = 19587878
	e = 24
	goto b
dy:
	d = 19587841
	e = av
	goto b
dx:
	d = 19587803
	e = 38
	goto b
dw:
	d = 19587770
	e = 33
	goto b
dv:
	d = 19587728
	e = 42
	goto b
du:
	d = 19587695
	e = 33
	goto b
dt:
	d = 19587637
	e = 58
	goto b
ds:
	d = 19587606
	e = 31
	goto b
dr:
	d = 19587571
	e = 35
	goto b
dq:
	d = 19587542
	e = 29
	goto b
dp:
	d = 19587515
	e = 27
	goto b
do:
	d = 19587466
	e = 49
	goto b
dn:
	d = 19587430
	e = 36
	goto b
dm:
	d = 19587389
	e = 41
	goto b
dl:
	d = 19587357
	e = 32
	goto b
dk:
	d = 19587310
	e = 47
	goto b
dj:
	d = 19587282
	e = 28
	goto b
di:
	d = 19587254
	e = 28
	goto b
dh:
	d = 19587228
	e = 26
	goto b
dg:
	d = 19587157
	e = 71
	goto b
df:
	d = 19587108
	e = 49
	goto b
de:
	d = 19587046
	e = 62
	goto b
dd:
	d = 19587018
	e = 28
	goto b
dc:
	d = 19586980
	e = 38
	goto b
db:
	d = 19586942
	e = 38
	goto b
da:
	d = 1
	e = 0
	goto b
c9:
	d = 19586917
	e = 25
	goto b
c8:
	d = 19586897
	e = 20
	goto b
c7:
	d = 19586848
	e = 49
	goto b
c6:
	d = 19586789
	e = 59
	goto b
c5:
	d = 19586729
	e = 60
	goto b
c4:
	d = 19586700
	e = 29
	goto b
c3:
	d = 19586634
	e = 66
	goto b
c2:
	d = 19586604
	e = 30
	goto b
c1:
	d = 19586536
	e = 68
	goto b
c0:
	d = 19586471
	e = 65
	goto b
cZ:
	d = 19586402
	e = 69
	goto b
cY:
	d = 19586371
	e = 31
	goto b
cX:
	d = 19586313
	e = 58
	goto b
cW:
	d = 19586282
	e = 31
	goto b
cV:
	d = 19586254
	e = 28
	goto b
cU:
	d = 19586227
	e = 27
	goto b
cT:
	d = 19586198
	e = 29
	goto b
cS:
	d = 19586169
	e = 29
	goto b
cR:
	d = 19586141
	e = 28
	goto b
cQ:
	d = 19586094
	e = 47
	goto b
cP:
	d = 19586063
	e = 31
	goto b
cO:
	d = 19586028
	e = 35
	goto b
cN:
	d = 19585994
	e = 34
	goto b
cM:
	d = 19585960
	e = 34
	goto b
cL:
	d = 19585934
	e = 26
	goto b
cK:
	d = 19585891
	e = 43
	goto b
cJ:
	d = 19585852
	e = 39
	goto b
cI:
	d = 19585786
	e = 66
	goto b
cH:
	d = 19585719
	e = 67
	goto b
cG:
	d = 19585643
	e = 76
	goto b
cF:
	d = 19585613
	e = 30
	goto b
cE:
	d = 19585570
	e = 43
	goto b
cD:
	d = 19585546
	e = 24
	goto b
cC:
	d = 19585441
	e = 105
	goto b
cB:
	d = 19585335
	e = 106
	goto b
cA:
	d = 19585304
	e = 31
	goto b
cz:
	d = 19585261
	e = 43
	goto b
cy:
	d = 19585219
	e = 42
	goto b
cx:
	d = 19585189
	e = 30
	goto b
cw:
	d = 19585144
	e = 45
	goto b
cv:
	d = 19585111
	e = 33
	goto b
cu:
	d = 19585091
	e = 20
	goto b
ct:
	d = 19585008
	e = 83
	goto b
cs:
	d = 19584936
	e = 72
	goto b
cr:
	d = 19584893
	e = 43
	goto b
cq:
	d = 19584834
	e = 59
	goto b
cp:
	d = 19584767
	e = 67
	goto b
co:
	d = 19584705
	e = 62
	goto b
cn:
	d = 19584670
	e = 35
	goto b
cm:
	d = 19584648
	e = 22
	goto b
cl:
	d = 19584618
	e = 30
	goto b
ck:
	d = 19584600
	e = 18
	goto b
cj:
	d = 19584585
	e = 15
	goto b
ci:
	d = 19584571
	e = 14
	goto b
ch:
	d = 19584520
	e = 51
	goto b
cg:
	d = 19584477
	e = 43
	goto b
cf:
	d = 19584385
	e = 92
	goto b
ce:
	d = 19584338
	e = 47
	goto b
cd:
	d = 19584317
	e = 21
	goto b
cb:
	bd = bc ^ -2147483648
	goto cc
d5:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	Fn8566(m, s+8)
	a = m.M
	goto d6
d7:
	bj = 0
	Fn9376(m, c+208, c+104, bj)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if cU != bj {
		S = c + 208
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cV
	em = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = em
	F = c + 336
	aw = c + 160
	cW = m.G0
	t = cW - 48
	m.G0 = t
	G = Fn3049(m, 19599527, 22)
	a = m.M
	if G == 0 {
		goto d8
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	H = Fn3049(m, bk, cX)
	a = m.M
	if H == 0 {
		goto d9
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cY == 0 {
		goto ea
	}
	Fn12725(m, bk)
	a = m.M
ea:
	cZ = Fn1807(m, g, G, H)
	a = m.M
	if -1 < cZ {
		cm = 0
		goto eb
	}
	ab = Fn4125(m)
	a = m.M
	if ab == 0 {
		goto ec
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c1 = *(*int32)(unsafe.Add(a, _consts[27]))
	if c1 == 2 {
		goto ed
	}
	Fn8564(m, t+47)
	a = m.M
ed:
	c2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c0 == c2 {
		goto ee
	}
	Fn8565(m, t+8, ab)
	a = m.M
ef:
	ac = t + 8
	en = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = eq
	cm = 1
eb:
	*(*int64)(unsafe.Add(a, uint32(F))) = cm
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto r
	}
	Fn2144(m, H)
	a = m.M
r:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto s
	}
	Fn2144(m, G)
	a = m.M
s:
	m.G0 = t + 48
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if c3 == 0 {
		goto eg
	}
	S = c + 336
	goto n
ee:
	Fn8570(m, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	Fn8566(m, t+8)
	a = m.M
	goto ef
eg:
	bp = c + 8
	ax = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c4 = m.G0
	I = c4 - 16
	m.G0 = I
	if ax < 0 {
		goto eh
	}
	bq = 87
ei:
	switch bq + -12 {
	case 0, 1, 2, 24, 25, 26, 27:
		k = 19584114
		l = 25
		goto c
	default:
	case 4:
		goto ej
	case 6:
		goto ek
	case 15, 29, 30, 31, 32, 71:
		goto el
	case 69:
		goto em
	case 70:
		goto en
	case 77:
		goto eo
	}
	Fn9380(m, I+8, ax)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	k = c6
	l = c5
c:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(bp))) = k
	m.G0 = I + 16
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y != bs {
		goto ep
	}
	ay = 0
	if Y == ay {
		aB = ay
		goto t
	}
	az = be
	aA = br
	bt = Y
eq:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bu != bv {
		goto er
	}
	bw = 1
	bx = bt + -1
	if bx != 0 {
		az = az + bw
		aA = aA + bw
		bt = bx
		goto eq
	}
	aB = ay
t:
	if aB == 0 {
		goto u
	}
ep:
	J = c + 336
	c7 = m.G0
	u = c7 - 48
	m.G0 = u
	K = Fn3049(m, 19599549, 21)
	a = m.M
	if K == 0 {
		goto es
	}
	L = Fn3049(m, br, bs)
	a = m.M
	if L == 0 {
		goto et
	}
	c8 = Fn1807(m, g, K, L)
	a = m.M
	if -1 < c8 {
		cn = 0
		goto eu
	}
	ad = Fn4125(m)
	a = m.M
	if ad == 0 {
		goto ev
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	da = *(*int32)(unsafe.Add(a, _consts[27]))
	if da == 2 {
		goto ew
	}
	Fn8564(m, u+47)
	a = m.M
ew:
	db = *(*int32)(unsafe.Add(a, _consts[30]))
	if c9 == db {
		goto ex
	}
	Fn8565(m, u+8, ad)
	a = m.M
ey:
	ae = u + 8
	er = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = eu
	cn = 1
eu:
	*(*int64)(unsafe.Add(a, uint32(J))) = cn
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bz
	if bz != 0 {
		goto v
	}
	Fn2144(m, L)
	a = m.M
v:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto w
	}
	Fn2144(m, K)
	a = m.M
w:
	m.G0 = u + 48
	dc = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if dc == 0 {
		goto ez
	}
	ev = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ey
	goto d
eo:
	k = 19584241
	l = 39
	goto c
en:
	k = 19584171
	l = 41
	goto c
em:
	k = 19584139
	l = 32
	goto c
el:
	k = 19584212
	l = 29
	goto c
ek:
	k = 19584094
	l = 20
	goto c
ej:
	k = 19584057
	l = 37
	goto c
eh:
	bq = ax ^ -2147483648
	goto ei
u:
	Fn9409(m, c+336, c+104)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if dn == 0 {
		goto eA
	}
	eE = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eH
	goto d
er:
	aB = bu - bv
	goto t
ex:
	Fn8570(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	Fn8566(m, u+8)
	a = m.M
	goto ey
ez:
	Fn9376(m, c+248, c+104, 1)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if dd != 0 {
		R = c + 248
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = de
	ez = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = ez
	N = c + 336
	aC = c + 160
	df = m.G0
	v = df - 48
	m.G0 = v
	O = Fn3049(m, 19599570, 20)
	a = m.M
	if O == 0 {
		goto eB
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	P = Fn3049(m, bC, dg)
	a = m.M
	if P == 0 {
		goto eC
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dh == 0 {
		goto eD
	}
	Fn12725(m, bC)
	a = m.M
eD:
	di = Fn1807(m, g, O, P)
	a = m.M
	if -1 < di {
		co = 0
		goto eE
	}
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto eF
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dk = *(*int32)(unsafe.Add(a, _consts[27]))
	if dk == 2 {
		goto eG
	}
	Fn8564(m, v+47)
	a = m.M
eG:
	dl = *(*int32)(unsafe.Add(a, _consts[30]))
	if dj == dl {
		goto eH
	}
	Fn8565(m, v+8, af)
	a = m.M
eI:
	ag = v + 8
	eA = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = eD
	co = 1
eE:
	*(*int64)(unsafe.Add(a, uint32(N))) = co
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto x
	}
	Fn2144(m, P)
	a = m.M
x:
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto y
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto y
	}
	Fn2144(m, O)
	a = m.M
y:
	m.G0 = v + 48
	dm = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if dm == 0 {
		goto u
	}
	R = c + 336
	goto o
eH:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	Fn8566(m, v+8)
	a = m.M
	goto eI
eA:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+340))
	bI = 0
	p = Fn3050(m, 19599590, 15, 1, bI, bI)
	a = m.M
	if p == 0 {
		goto ca
	}
	if bH != 0 {
		n = bH
		goto z
	}
	bJ = 20198636
	bK = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < bK {
		n = bJ
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = bK + 1
	n = bJ
z:
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if do&32 != 0 {
		goto eJ
	}
	if aD == 20193232 {
		goto eK
	}
	dp = Fn2627(m, aD, 20193232)
	a = m.M
	if dp == 0 {
		goto eL
	}
eK:
	dq = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, dq, 16792923)
	a = m.M
	Q = -1
A:
	ds = base.B2i32(-1 < Q)
	if -1 < Q {
		goto B
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = du + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dt
	if ah == 0 {
		goto eM
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dw = *(*int32)(unsafe.Add(a, _consts[27]))
	if dw == 2 {
		goto eN
	}
	dx = 0
	dy = m.G0
	w = dy - 16
	m.G0 = w
	bO = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = dx
	bP = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c + 383
	dz = *(*int32)(unsafe.Add(a, _consts[27]))
	if dz != 2 {
		goto eO
	}
	Fn4273(m, bP)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = bO
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if dB == dA {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = w + 16
eN:
	dC = *(*int32)(unsafe.Add(a, _consts[30]))
	if dv == dC {
		goto b9
	}
	bQ = 0
	dD = m.G0
	bR = 48
	f = dD - bR
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bQ)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dE)
	Fn11411(m, f+36, f+47)
	a = m.M
	eI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = eL
	m.G0 = f + bR
	eM = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = eP
B:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto D
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto D
	}
	Fn2144(m, n)
	a = m.M
D:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto E
	}
	Fn2144(m, p)
	a = m.M
E:
	if -1 < Q {
		goto eP
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eT
	goto d
eJ:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bL + 1
eQ:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
eR:
	dr = Fn1792(m, g, p, n)
	a = m.M
	Q = dr
	goto A
eL:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto A
eM:
	x = c + 304
	ai = Fn12722(m, 8)
	a = m.M
	if ai != 0 {
		goto eS
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn11406(m, w+4)
	a = m.M
	goto C
eS:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ai))) = 19765396
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bS)
	goto B
eP:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if o != dF {
		aG = ar
		goto F
	}
	aj = c + 196
	dG = m.G0
	q = dG - 16
	m.G0 = q
	aE = 4
	bX = *(*int32)(unsafe.Add(a, uint32(aj)))
	dH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bY = bX << 1
	if uint32(aE) < uint32(bY) {
		goto eT
	}
	aF = aE
eU:
	bZ = 4
	Fn8635(m, q+aE, bX, dH, aF, bZ, bZ)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dI != 1 {
		goto eV
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dJ, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(aG+o<<2))) = g
	b0 = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = b0
	b8 = aG
	b9 = b0
	goto i
eW:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aG = dM
	goto F
eT:
	aF = bY
	goto eU
eV:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dL
	m.G0 = q + 16
	goto eW
b6:
	dV = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	Fn8567(m, cb, dV, dW)
	a = m.M
	goto e
b5:
	dU = m.G0
	y = dU - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(y))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(y)
	Fn8594(m, 16780778, y+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bT, b, Y, bU, aJ, j, x, aK, Z, D, aa, aL, ab, r, aM, aN int32
	var ac, s, aO, ad, aP, aQ, aR, ae, aS, aT, aU, aV, bV, bW, bX, bY int32
	var bZ, b0, b1, E, aW, b2, aX, l, k, y, aY, af, F, ag, aZ, ah int32
	var t, a0, a1, ai, u, a2, aj, a3, a4, a5, ak, a6, a7, a8, a9, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, G, H, cb, n, al, ba, bb, cc, bc int32
	var bd, am, an, cd, ce, cf, cg, ch, ao, be, bf, bg, ap, aq, bh, ci int32
	var cj, ck, cl, bi, bj, bk, v, I, J, bl, cm, cn, bm, ar, K, bn int32
	var bo, co, o, bp, cp, bq, br, as, at, cq, cr, cs, ct, cu, bs, au int32
	var cv, cw, cx, g, L, bt, bu, cy, p, bv, cz, bw, bx, av, aw, cA int32
	var cB, cC, cD, cE, by, ax, cF, cG, bz, cH, N, O, ay, az, cI, cJ int32
	var cK, P, bA, bB, cL, q, bC, cM, bD, bE, aA, aB, cN, cO, cP, cQ int32
	var cR, bF, bG, cS, cT, z, e, h, bH, d, Q, R, S, bI, cU, cV int32
	var aC, cW, aD, bJ, bK, cX, T, aE, bL, cY, aF, cZ, aG, c0, aH, A int32
	var U, c1, bM, B, c2, c3, V, C, c4, bN, aI, c5, bO, c6, c7, c8 int32
	var w, c9, da, i, db int32
	var dc, dd, de, df, dg, bP, bQ, dh, di, dj, dk, W, dl, dm, f, c int64
	var bR, X, bS, dn int64
	_, _, _ = cv, cF, cS
	bT = m.G0
	b = bT - 112
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 112
	return
p:
	W = *(*int64)(unsafe.Add(a, uint32(b)+20))
	O = Fn12723(m, 6)
	a = m.M
	if O == 0 {
		goto z
	}
	ay = base.I32_wrap_i64(int64(uint64(W) >> 32))
	az = base.I32_wrap_i64(int64(uint64(W) >> 8))
	cI = 0
	cJ = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	switch base.I32_wrap_i64(W) & 255 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(az)
	bR = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4630))<<(uint(bR)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4662))<<(uint(bR)%64) | base.I64_extend_i32_u(b+28)
	c8 = Fn8682(m, b+36, 19618064, 17022387, b+72)
	a = m.M
	if c8 != 0 {
		goto g
	}
h:
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = db
	dn = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 27917287481
	goto c
i:
	if N == -1 {
		goto p
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
d:
	J = Fn12723(m, 3)
	a = m.M
	if J == 0 {
		goto D
	}
	bl = 0
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(cn)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	bm = v + -1114111
	if uint32(v) < uint32(bm) {
		goto E
	}
	ar = bm
F:
	if ar == 0 {
		goto G
	}
	switch ar + -1 {
	default:
	case 1:
		goto H
	}
	L = b + 36
	bt = 20
	bu = 1
	cy = m.G0
	p = cy - 16
	m.G0 = p
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	cz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bw = 8
	bx = bv << 1
	if uint32(bt) < uint32(bx) {
		goto I
	}
	av = bt
J:
	if uint32(av) < uint32(bw) {
		goto K
	}
	aw = av
L:
	Fn8635(m, p+4, bv, cz, aw, bu, bu)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cA != 1 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8594(m, 19762028, 51, 19612316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8594(m, 19762028, 51, 19612316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
Q:
	if ap == -1 {
		v = aq
		I = l
		goto d
	}
	bi = aq
	bj = ap
	bk = l
	goto q
R:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = bf
	I = cl
	goto d
S:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	switch cj + -43 {
	case 0, 4:
		goto T
	default:
		goto p
	}
y:
	if l3&1 == 0 {
		goto U
	}
	v = 1114112
	I = l3
	goto d
x:
	Fn9648(m, b+16, 19589831, l2, l3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Y != -1 {
		N = Y
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bU&255 == 0 {
		goto S
	}
	N = Y
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 28
	aJ = b + 8
	j = b + 36
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if x != 0 {
		goto V
	}
	aU = x
	aV = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(aU)
	bV = aV & 1
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bW == 0 {
		goto X
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != -1 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b0 == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b1 == 0 {
		goto P
	}
r:
	E = Fn12723(m, 8)
	a = m.M
	if E == 0 {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bX)
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	dc = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	aX = E
	l = aW
Y:
	k = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != 0 {
		goto Z
	}
	a8 = y
	a9 = 0
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a8)
	b3 = a9 & 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b3)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b4 == 0 {
		goto ab
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != b6 {
		ao = aX
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 != -1 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b9 == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ca == 0 {
		goto N
	}
t:
	G = b + 56
	H = 1
	cb = m.G0
	n = cb - 16
	m.G0 = n
	al = H + l
	if uint32(H) <= uint32(al) {
		goto ac
	}
	ba = 0
	Fn8633(m, ba, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(x) < uint32(Z) {
		goto ad
	}
	D = Z
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x - D
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + D
	if Z == 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = aL << 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if uint32((r+-65)&255) < 6 {
		goto ag
	}
	if uint32((r+-97)&255) < 6 {
		goto ah
	}
	aM = r + -48
	if uint32(aM&255) < 10 {
		ac = aM
		goto j
	}
	ad = r
	aP = ab
ai:
	aQ = 255
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad & aQ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aP&aQ | ab&-256
	aS = ad
	aT = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL + 1
	aU = aS
	aV = aT
	goto W
ad:
	D = x
	goto ae
k:
	aS = ae | ac<<4
	aT = 1
	goto aj
ak:
	aR = 1
	Fn8611(m, aR, aR, 19581672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ae = s + -87
	goto k
am:
	ae = s + -55
	goto k
j:
	if D == 1 {
		goto ak
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if uint32((s+-65)&255) < 6 {
		goto am
	}
	if uint32((s+-97)&255) < 6 {
		goto al
	}
	aO = s + -48
	if uint32(aO&255) < 10 {
		ae = aO
		goto k
	}
	ad = s
	aP = ab | 1
	goto ai
ag:
	ac = r + -55
	goto j
af:
	aN = 0
	Fn8611(m, aN, aN, 19581656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ac = r + -87
	goto j
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bh == -1 {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ap != 0 {
		Fn12726(m, aq)
		a = m.M
	}
	v = bh
	I = ci
	goto d
X:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bf != -1 {
		goto R
	}
	bg = 0
	bi = 1
	bj = bg
	bk = bg
	goto q
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(y) < uint32(af) {
		goto an
	}
	F = af
ao:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y - F
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + F
	if af == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = aZ << 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32((t+-65)&255) < 6 {
		goto aq
	}
	if uint32((t+-97)&255) < 6 {
		goto ar
	}
	a0 = t + -48
	if uint32(a0&255) < 10 {
		ai = a0
		goto l
	}
	aj = t
	a3 = ah
as:
	a4 = 255
	*(*int32)(unsafe.Add(a, uint32(aY))) = aj & a4
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = a3&a4 | ah&-256
	a6 = aj
	a7 = 0
at:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aZ + 1
	a8 = a6
	a9 = a7
	goto aa
an:
	F = y
	goto ao
m:
	a6 = ak | ai<<4
	a7 = 1
	goto at
au:
	a5 = 1
	Fn8611(m, a5, a5, 19581672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ak = u + -87
	goto m
aw:
	ak = u + -55
	goto m
l:
	if F == 1 {
		goto au
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if uint32((u+-65)&255) < 6 {
		goto aw
	}
	if uint32((u+-97)&255) < 6 {
		goto av
	}
	a2 = u + -48
	if uint32(a2&255) < 10 {
		ak = a2
		goto m
	}
	aj = u
	a3 = ah | 1
	goto as
aq:
	ai = t + -55
	goto l
ap:
	a1 = 0
	Fn8611(m, a1, a1, 19581656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ai = t + -87
	goto l
s:
	*(*uint8)(unsafe.Add(a, uint32(ao+l))) = uint8(b5)
	be = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	aX = ao
	l = be
	goto Y
ax:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = ch
	goto s
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bc = 8
	bd = bb << 1
	if uint32(al) < uint32(bd) {
		goto ay
	}
	am = al
az:
	if uint32(am) < uint32(bc) {
		goto aA
	}
	an = am
aB:
	Fn8635(m, n+4, bb, cc, an, H, H)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cd != 1 {
		goto aC
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, ce, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	am = bd
	goto az
aA:
	an = bc
	goto aB
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cg
	m.G0 = n + 16
	goto ax
T:
	Fn9648(m, b+16, 19590155, l2, l3)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = ck
	goto i
D:
	Fn8571(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cH
	dj = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 15032385593
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bP = 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4630))<<(uint(bP)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4746))<<(uint(bP)%64) | base.I64_extend_i32_u(b+28)
	cw = Fn8682(m, b+36, 19618064, 16778446, b+72)
	a = m.M
	if cw == 0 {
		goto u
	}
	cx = m.G0
	g = cx - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 111
	bQ = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bQ)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bQ)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ar = bl
	goto F
H:
	K = b + 36
	bn = 21
	bo = 1
	co = m.G0
	o = co - 16
	m.G0 = o
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	cp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bq = 8
	br = bp << 1
	if uint32(bn) < uint32(br) {
		goto aD
	}
	as = bn
aE:
	if uint32(as) < uint32(bq) {
		goto aF
	}
	at = as
aG:
	Fn8635(m, o+4, bp, cp, at, bo, bo)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cq != 1 {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, cr, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = cu + bs
	cv = 0
	de = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(au))) = de
	df = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = df
	dg = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(au)+13)) = dg
	bz = bs + 21
	goto v
aD:
	as = br
	goto aE
aF:
	at = bq
	goto aG
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ct
	m.G0 = o + 16
	goto aI
aJ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ax = cE + by
	cF = 0
	dh = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(ax))) = dh
	di = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = di
	cG = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = cG
	bz = by + 20
	goto v
I:
	av = bx
	goto J
K:
	aw = bw
	goto L
M:
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cD
	m.G0 = p + 16
	goto aJ
g:
	da = m.G0
	i = da - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 111
	bS = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bS)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bS)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	X = 32
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4747))<<(uint(X)%64) | base.I64_extend_i32_u(b+70)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(X)%64) | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4748))<<(uint(X)%64) | base.I64_extend_i32_u(b+56)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4749))<<(uint(X)%64) | base.I64_extend_i32_u(b+69)
	c9 = Fn8682(m, b+36, 19618064, 19624320, b+72)
	a = m.M
	if c9 == 0 {
		goto h
	}
	goto g
aK:
	w = 65533
	goto b
z:
	Fn8571(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+56)
	c7 = Fn8682(m, b+36, 19618064, 16779790, b+72)
	a = m.M
	if c7 == 0 {
		goto h
	}
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(az)
	cT = base.I32_wrap_i64(int64(uint64(W) >> 16))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(az)
	z = b + 72
	e = b + 71
	h = 1
	bH = 0
	d = 0
aL:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	R = base.I32_extend8_s(Q)
	if R < 0 {
		goto aM
	}
	if ((b+74)&-4-e-d)&3 != 0 {
		goto aN
	}
	if uint32(bH) <= uint32(d) {
		A = d
		goto w
	}
	S = d
aO:
	bI = e + S
	cU = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if (cU|cV)&-2139062144 != 0 {
		A = S
		goto w
	}
	aC = S + 8
	if uint32(aC) < uint32(bH) {
		S = aC
		goto aO
	}
	A = aC
w:
	if uint32(h) <= uint32(A) {
		B = A
		goto e
	}
	U = A
aP:
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(e+U))))
	if c1 < 0 {
		B = U
		goto e
	}
	bM = U + 1
	if h != bM {
		U = bM
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
aR:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c2 != 0 {
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c3 != 0 {
		goto aS
	}
	w = 65533
	goto b
C:
	P = b + 36
	bA = 15
	bB = 1
	cL = m.G0
	q = cL - 16
	m.G0 = q
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	cM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bD = 8
	bE = bC << 1
	if uint32(bA) < uint32(bE) {
		goto aT
	}
	aA = bA
aU:
	if uint32(aA) < uint32(bD) {
		goto aV
	}
	aB = aA
aW:
	Fn8635(m, q+4, bC, cM, aB, bB, bB)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cN != 1 {
		goto aX
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, cO, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bG = cR + bF
	cS = 0
	dl = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(bG))) = dl
	dm = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(bG)+7)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF + 15
	goto h
aT:
	aA = bE
	goto aU
aV:
	aB = bD
	goto aW
aX:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cQ
	m.G0 = q + 16
	goto aY
e:
	if uint32(B) < uint32(h) {
		d = B
		goto aL
	}
	goto aQ
aN:
	B = d + 1
	goto e
aM:
	f = 1103806595072
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[70]))))
	switch cW + -2 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto aR
n:
	B = aH + 1
	goto e
f:
	aG = d + 2
	if uint32(h) <= uint32(aG) {
		c = 0
		goto a
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(e+aG))))
	if c0 <= -65 {
		aH = aG
		goto n
	}
	c = 2203318222848
	goto a
a2:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e+bK))))
	switch Q + -240 {
	case 0:
		goto a3
	default:
	case 4:
		goto a4
	}
	if 2 < uint32((R+15)&255) {
		c = f
		goto a
	}
	if aE < -64 {
		goto o
	}
	c = f
	goto a
a5:
	T = int32(*(*int8)(unsafe.Add(a, uint32(e+bJ))))
	switch Q + -224 {
	case 0:
		goto a6
	default:
	case 13:
		goto a7
	}
	if uint32((R+31)&255) < 12 {
		goto a8
	}
	if R&-2 != -18 {
		c = f
		goto a
	}
	if T < -64 {
		goto f
	}
	c = f
	goto a
a9:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(e+aD))))
	if -65 < cX {
		c = f
		goto a
	}
	aH = aD
	goto n
a1:
	bK = d + 1
	if uint32(bK) < uint32(h) {
		goto a2
	}
	c = 0
	goto a
a0:
	bJ = d + 1
	if uint32(bJ) < uint32(h) {
		goto a5
	}
	c = 0
	goto a
aZ:
	aD = d + 1
	if uint32(aD) < uint32(h) {
		goto a9
	}
	c = 0
	goto a
a7:
	if -97 < T {
		c = f
		goto a
	}
	goto f
a6:
	if T&-32 == -96 {
		goto f
	}
	c = f
	goto a
a8:
	if T < -64 {
		goto f
	}
	c = f
	goto a
o:
	bL = d + 2
	if uint32(bL) < uint32(h) {
		goto ba
	}
	c = 0
	goto a
a4:
	if -113 < aE {
		c = f
		goto a
	}
	goto o
a3:
	if uint32((aE+112)&255) < 48 {
		goto o
	}
	c = f
	goto a
ba:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e+bL))))
	if !(cY <= -65) {
		c = 2203318222848
		goto a
	}
	aF = d + 3
	if uint32(h) <= uint32(aF) {
		c = 0
		goto a
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(e+aF))))
	if cZ < -64 {
		aH = aF
		goto n
	}
	c = 3302829850624
	goto a
aS:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if !(C <= -1) {
		w = C & 255
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	bN = c4 & 63
	aI = C & 31
	if !(4294967263 < uint32(C)) {
		w = aI<<6 | bN
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	bO = bN<<6 | c5&63
	if !(4294967280 <= uint32(C)) {
		w = bO | aI<<12
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	w = bO<<6 | c6&63 | aI<<18&1835008
	goto b
}
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aR, aS, b, aT, aU, J, aV, aW, n, K, L, aX, aY, aZ, a0, G int32
	var k, a1, N, a2, g, a3, O, y, a4, a5, a6, z, t, u, a7, o int32
	var a8, P, Q, p, R, S, a9, ba, f, c, bb, bc, bd, T, be, bf int32
	var q, U, V, bg, bh, bi, bj, W, bk, i, bl, bm, X, bn, d, Y int32
	var A, bo, B, bp, bq, br, bs, C, bt, bu, Z, aa, ab, bv, ac, ad int32
	var bw, bx, by, ae, bz, bA, r, af, ag, bB, bC, bD, bE, ah, bF, j int32
	var bG, bH, ai, bI, e, aj, D, bJ, E, bK, bL, bM, bN, F, bO, bP int32
	var ak, al, am, bQ, an, ao, bR, bS, ap, H, aq, ar, as, at, I, s int32
	var bT, bU, bV, au, av, bW, bX, aw, ax, ay, v, az, bY, bZ, aA, aB int32
	var b0, b1, aC, aD, b2, b3, b4, b5, b6, aE, l, h, b7, aF, b8, aG int32
	var aH, b9, ca, aI, aJ, aK, w, cb, cc, aL, aM, cd, ce, aN, aO, aP int32
	var x, aQ int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	_, _, _ = aR, bb, bw
	aR = 0
	aS = m.G0
	b = aS - 288
	m.G0 = b
	cf = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = cf
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b + 287
	if aT == 2 {
		G = 20512996
		goto w
	}
	aU = 20512992
	J = b + 272
	aV = 0
	aW = m.G0
	n = aW - 32
	m.G0 = n
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aV
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = K
	aX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aX
	cg = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cg
	aY = *(*int32)(unsafe.Add(a, _consts[72]))
	if aY != 2 {
		goto x
	}
	Fn4273(m, L)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = K
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if a0 == aZ {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = n + 32
	G = 20512996
w:
	k = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	a2 = m.G0
	g = a2 - 64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	O = Fn1799(m, a1, a3, g+8)
	a = m.M
	if O < N {
		goto y
	}
	if O != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(g+4)
	Fn9433(m, b+64, 16780778, g+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
b:
	m.G0 = g + 64
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 != 1 {
		goto A
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 288
	return
x:
	Fn8670(m, aU, n+8)
	a = m.M
	goto l
B:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1073741824 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	goto b
y:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a5 == 2 {
		goto E
	}
	Fn8564(m, g+63)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if a4 == a6 {
		goto B
	}
	Fn8565(m, g+24, y)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	z = g + 24
	ch = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ck
	goto b
D:
	Fn8566(m, g+24)
	a = m.M
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
A:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	Fn9804(m, b+8, b+52, l2, l3)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a8 != 1 {
		goto G
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
G:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto m
	}
	Fn2144(m, o)
	a = m.M
m:
	Fn10106(m, b+112, l1)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a9 != 1 {
		goto H
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aP + -1
	if aP != 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn9752(m, x+8)
	a = m.M
	if x == -1 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aQ + -1
	if aQ != 1 {
		goto n
	}
	Fn12725(m, x)
	a = m.M
n:
	goto a
H:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bb = 0
	cx = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cx
	bc = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 287
	if bc == 2 {
		W = 20513028
		goto I
	}
	bd = 20513024
	T = b + 56
	be = 0
	bf = m.G0
	q = bf - 32
	m.G0 = q
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = be
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = U
	bg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bg
	cy = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cy
	bh = *(*int32)(unsafe.Add(a, _consts[74]))
	if bh != 2 {
		goto J
	}
	Fn4273(m, V)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = U
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bj == bi {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 32
	W = 20513028
I:
	if l2 != 0 {
		goto K
	}
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(bk)
L:
	ad = 0
M:
	bw = 0
	cH = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cH
	bx = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 287
	if bx == 2 {
		ah = 20513012
		goto N
	}
	by = 20513008
	ae = b + 56
	bz = 0
	bA = m.G0
	r = bA - 32
	m.G0 = r
	af = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bz
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = af
	bB = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bB
	cI = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cI
	bC = *(*int32)(unsafe.Add(a, _consts[76]))
	if bC != 2 {
		goto O
	}
	Fn4273(m, ag)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = af
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bE == bD {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = r + 32
	ah = 20513012
N:
	if l2 != 0 {
		goto P
	}
	bF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(bF)
Q:
	ao = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[28]))
	if bS <= bR {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
T:
	if l2 == 0 {
		goto U
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq < 1073741824 {
		at = aq
		I = H
		goto q
	}
	s = H
r:
	Fn9427(m, b+232, b+112|4)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bT != 1 {
		goto V
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[28]))
	if bU < bV {
		goto W
	}
	Fn8601(m, s)
	a = m.M
s:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[28]))
	if bW < bX {
		goto t
	}
	Fn8601(m, c)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + -1
	if ay != 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+272)))
	Fn9752(m, v+8)
	a = m.M
	if v == -1 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az + -1
	if az != 1 {
		goto g
	}
	Fn12725(m, v)
	a = m.M
g:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	if bY < bZ {
		goto X
	}
	Fn8601(m, c)
	a = m.M
h:
	if f == 0 {
		goto a
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b1 <= b0 {
		aI = f
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
J:
	Fn8670(m, bd, q+8)
	a = m.M
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cX = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	if cb < cc {
		goto Y
	}
	Fn8601(m, c)
	a = m.M
i:
	if f == 0 {
		goto c
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[28]))
	if cd < ce {
		goto Z
	}
	Fn8601(m, f)
	a = m.M
	goto c
K:
	i = b + 152
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 0
	bn = m.G0
	d = bn - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	Y = Fn1799(m, bl, bm, d+44)
	a = m.M
	if Y < X {
		goto aa
	}
	if Y == 0 {
		goto ab
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, A)
	a = m.M
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bo == 0 {
		goto ac
	}
	cz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cC
	Z = 1
ad:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	m.G0 = d + 96
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if bv == 0 {
		goto ae
	}
	w = b + 160
	goto v
af:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bu)
	Z = 0
	goto ad
ab:
	bt = 512
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(bt)
	goto d
aa:
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto ag
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bq = *(*int32)(unsafe.Add(a, _consts[27]))
	if bq == 2 {
		goto ah
	}
	Fn8564(m, d+95)
	a = m.M
ah:
	br = *(*int32)(unsafe.Add(a, _consts[30]))
	if bp == br {
		goto af
	}
	Fn8565(m, d+56, B)
	a = m.M
ai:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bs)
	C = d + 56
	cD = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cG
	goto d
ag:
	Fn8566(m, d+56)
	a = m.M
	goto ai
ae:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if ac != 2 {
		ad = ac
		goto M
	}
	goto L
O:
	Fn8670(m, by, r+8)
	a = m.M
	goto p
P:
	j = b + 192
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	bI = m.G0
	e = bI - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ai
	aj = Fn1799(m, bG, bH, e+44)
	a = m.M
	if aj < ai {
		goto aj
	}
	if aj == 0 {
		goto ak
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, D)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bJ == 0 {
		goto al
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cM
	ak = 1
am:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	if am != 0 {
		goto e
	}
	Fn2144(m, D)
	a = m.M
e:
	m.G0 = e + 96
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if bQ == 0 {
		goto an
	}
	w = b + 200
	goto v
ao:
	Fn8570(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bP)
	ak = 0
	goto am
ak:
	bO = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bO)
	goto e
aj:
	E = Fn4125(m)
	a = m.M
	if E == 0 {
		goto ap
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	if bL == 2 {
		goto aq
	}
	Fn8564(m, e+95)
	a = m.M
aq:
	bM = *(*int32)(unsafe.Add(a, _consts[30]))
	if bK == bM {
		goto ao
	}
	Fn8565(m, e+56, E)
	a = m.M
ar:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bN)
	F = e + 56
	cN = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cQ
	goto e
ap:
	Fn8566(m, e+56)
	a = m.M
	goto ar
an:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if an != 2 {
		ao = an
		goto R
	}
	goto Q
as:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
u:
	Fn8601(m, aI)
	a = m.M
	goto a
j:
	h = Fn12723(m, 112)
	a = m.M
	if h == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 33
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	cW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cW
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b7
	*(*uint8)(unsafe.Add(a, uint32(h)+42)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(h)+41)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if aF < b8 {
		goto au
	}
	Fn8601(m, c)
	a = m.M
k:
	if l == 0 {
		goto a
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	if b9 < ca {
		goto at
	}
	aI = l
	goto u
av:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8594(m, 19765812, 145, 19614440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
	s = I
	goto r
U:
	ar = 20198636
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	if 1073741823 < as {
		s = ar
		goto r
	}
	at = as
	I = ar
	goto q
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	cV = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+56)
	Fn8591(m, b+100, 16967904, b+8)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
		Fn12726(m, b4)
		a = m.M
	}
	if f != 0 {
		goto aw
	}
	l = 0
	goto j
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
	goto f
W:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto s
	}
	Fn2144(m, s)
	a = m.M
	goto s
X:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
	goto h
aw:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b6 <= b5 {
		goto av
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		l = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
	l = f
	goto j
au:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
	goto k
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto i
	}
	Fn2144(m, c)
	a = m.M
	goto i
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
}
func Fn10186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, b, as, bY, q, bZ, at, b0, b1, g, au, av, b2, aw, b3, ax int32
	var b4, ay, b5, az, b6, b7, aA, b8, b9, aB, ca, cb, aC, Q, cc, cd int32
	var ce, cf, C, aD, aE, cg, ch, ci, cj, R, aF, ck, aG, f, cl, D int32
	var S, aH, cm, r, cn, aI, co, cp, h, aJ, aK, cq, aL, cr, aM, cs int32
	var aN, ct, aO, cu, cv, aP, x, cw, l, cx, n, cy, aQ, cz, cA, cB int32
	var aR, aS, cC, cD, aa, cE, ab, aT, G, aU, aV, cF, cG, cH, cI, cJ int32
	var cK, cL, y, z, A, cM, E, ac, aW, cN, cO, cP, aX, aY, cQ, cR int32
	var aZ, cS, s, a0, ad, cT, a1, ae, af, cU, T, cV, a2, cW, H, a3 int32
	var a4, I, U, a5, a6, a7, ag, a8, cX, cY, a9, ba, cZ, J, c0, c1 int32
	var c2, c3, c4, u, V, bb, bc, i, bd, c5, o, c6, p, c7, be, c8 int32
	var c9, da, bf, bg, db, dc, ah, dd, ai, bh, K, bi, bj, de, df, dg int32
	var dh, di, dj, dk, aj, j, bk, bl, dl, dm, dn, bm, do, t, bn, ak int32
	var dp, bo, al, am, dq, W, dr, bp, ds, L, bq, br, N, X, bs, bt int32
	var bu, an, bv, dt, du, bw, bx, dv, O, dw, dx, dy, dz, dA, v, Y int32
	var by, bz, bA, bB, dB, dC, ao, k, bC, bD, dD, w, B, Z, dE, F int32
	var ap, bE, dF, P, dG, bF, bG, c, d, e, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, aq, bH, d6, d7, d8, ar, bI, d9 int64
	var bJ, bK, bL, bM, bN, ea, eb, ec, ed, bO, bP, bQ, bR, bS, ee, ef int64
	var eg, bT, bU, bV, bW, eh, ei, ej, ek int64
	_, _ = dl, dD
	bX = m.G0
	b = bX - 144
	m.G0 = b
	as = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19760452
	bY = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	if bY != 2 {
		goto z
	}
	aA = 20539212
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = Fn862(m, b8, b9)
	a = m.M
	if aB != 0 {
		goto B
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = cb + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca
	if Q == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	if cd == 2 {
		goto D
	}
	ce = 0
	cf = m.G0
	C = cf - 16
	m.G0 = C
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = ce
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b + 143
	cg = *(*int32)(unsafe.Add(a, _consts[27]))
	if cg != 2 {
		goto E
	}
	Fn4273(m, aE)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = aD
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ci == ch {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = C + 16
D:
	cj = *(*int32)(unsafe.Add(a, _consts[30]))
	if cc == cj {
		goto F
	}
	R = b + 96
	aF = 0
	ck = m.G0
	aG = 48
	f = ck - aG
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aF)
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(cl)
	Fn11411(m, f+36, f+47)
	a = m.M
	dO = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = dR
	m.G0 = f + aG
	dS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dV
G:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19598576
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19760452
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	if cm != 2 {
		goto H
	}
	aP = 20539220
I:
	x = *(*int32)(unsafe.Add(a, uint32(aP)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cw == 3 {
		goto J
	}
	l = b + 8
	cx = m.G0
	n = cx - 16
	m.G0 = n
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aQ)
	if cy != aQ {
		goto m
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = cz
	cB = Fn4272(m)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(aR)
	if aR == aS {
		goto K
	}
	Fn4273(m, cB)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cA
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cD == cC {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	aq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if aq == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = aq
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	if 2 < uint32(aa) {
		goto M
	}
	cE = Fn11390(m, aa)
	a = m.M
	G = cE
N:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + -1
	bH = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if aU != 1 {
		goto O
	}
	Fn11391(m, G)
	a = m.M
O:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bH
	if aq == bH {
		goto P
	}
L:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aV)
	cF = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aV
	cG = Fn4272(m)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if cH == 3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	Fn11404(m, b+36, n+8)
	a = m.M
Q:
	Fn4273(m, cG)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = cF
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cJ == cI {
		goto R
	}
	Fn8563(m)
	a = m.M
R:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cK != 1 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cL != 0 {
		goto n
	}
	m.G0 = n + 16
	aZ = b + 32
S:
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	s = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a0 + 1
T:
	ad = 0
	if s == ad {
		u = ad
		goto b
	}
	if x == 0 {
		u = ad
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cT+84)))
	if a1&67108864 == 0 {
		goto U
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = Fn3721(m, af, 2)
	a = m.M
	if cU == ae {
		goto V
	}
	T = af + 88
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	cW = *(*int32)(unsafe.Add(a, _consts[80]))
	H = Fn3052(m, 16924155)
	a = m.M
	if H == a2 {
		goto f
	}
	Fn4107(m, af, cW, H)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto f
	}
	Fn2144(m, H)
	a = m.M
f:
	I = 0
	Fn4119(m, 16924106, I)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cV
	if U == I {
		u = I
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a5 {
		u = I
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a6
	if a6 != 0 {
		u = I
		goto b
	}
	Fn2144(m, U)
	a = m.M
	V = 0
g:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bc
	if bc != 0 {
		goto o
	}
	Fn2144(m, s)
	a = m.M
o:
	if V != 0 {
		goto W
	}
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bd {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
X:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if c5 == 3 {
		goto Y
	}
	o = b + 8
	c6 = m.G0
	p = c6 - 16
	m.G0 = p
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(be)
	if c7 != be {
		goto p
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = c8
	da = Fn4272(m)
	a = m.M
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(bf)
	if bf == bg {
		goto Z
	}
	Fn4273(m, da)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = c9
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if dc == db {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	ar = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if ar == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = ar
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	if 2 < uint32(ah) {
		goto ab
	}
	dd = Fn11390(m, ah)
	a = m.M
	K = dd
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bi + -1
	bI = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if bi != 1 {
		goto ad
	}
	Fn11391(m, K)
	a = m.M
ad:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bI
	if ar == bI {
		goto ae
	}
aa:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bj)
	de = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bj
	df = Fn4272(m)
	a = m.M
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if dg == 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	Fn11404(m, b+36, p+8)
	a = m.M
af:
	Fn4273(m, df)
	a = m.M
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = de
	di = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if di == dh {
		goto ag
	}
	Fn8563(m)
	a = m.M
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if dj != 1 {
		goto q
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if dk != 0 {
		goto q
	}
	m.G0 = p + 16
	bm = b + 32
ah:
	do = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = *(*int32)(unsafe.Add(a, uint32(do)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 1
ai:
	ak = 0
	if t == ak {
		v = ak
		goto c
	}
	if i == 0 {
		v = ak
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(dp+84)))
	if bo&67108864 == 0 {
		goto aj
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	dq = Fn3721(m, am, 2)
	a = m.M
	if dq == al {
		goto ak
	}
	W = am + 88
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bp
	ds = *(*int32)(unsafe.Add(a, _consts[80]))
	L = Fn3052(m, 16924155)
	a = m.M
	if L == bp {
		goto h
	}
	Fn4107(m, am, ds, L)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto h
	}
	Fn2144(m, L)
	a = m.M
h:
	N = 0
	Fn4119(m, 16924106, N)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if X == N {
		v = N
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		v = N
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bt
	if bt != 0 {
		v = N
		goto c
	}
	Fn2144(m, X)
	a = m.M
	Y = 0
i:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto r
	}
	Fn2144(m, t)
	a = m.M
r:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	if Y != 0 {
		goto al
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	dB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 1
	d = dB
	e = dC
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	ee = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eg
t:
	m.G0 = b + 144
	return
am:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bW
	eh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bU
	ej = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bT
	ek = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ek
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dH
	goto t
z:
	q = b + 88
	bZ = 20539208
	at = b + 40
	b0 = 0
	b1 = m.G0
	g = b1 - 64
	m.G0 = g
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b0
	av = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	dI = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(g))) = dI
	b2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b2
	aw = 20539212
	b3 = *(*int32)(unsafe.Add(a, _consts[77]))
	if b3 != 2 {
		goto ap
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aw
	Fn4273(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = au
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if b4 == ax {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = g + 64
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b6 != 0 {
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = b7
	goto A
ap:
	Fn9145(m, g+24, bZ, g)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if dJ == 1 {
		dK = *(*int64)(unsafe.Add(a, uint32(g)+56))
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = dK
		dL = *(*int64)(unsafe.Add(a, uint32(g)+48))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = dL
		dM = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = dM
		dN = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = dN
		*(*int32)(unsafe.Add(a, uint32(q))) = 1
		goto j
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	b5 = *(*int32)(unsafe.Add(a, _consts[81]))
	if b5 != 0 {
		goto aq
	}
	az = ay
ar:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	goto j
aq:
	az = aw
	goto ar
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	goto t
C:
	D = b + 40
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto as
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11406(m, C+4)
	a = m.M
	goto l
as:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+28)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aH)
	goto G
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cQ != 1 {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cR != 0 {
		goto v
	}
	aZ = b + 32
	goto S
at:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	A = 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cM == 0 {
		c = A
		d = y
		e = z
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW == 0 {
		goto av
	}
	m.T0[aW].(func(*base.Module, int32))(m, ac)
	a = m.M
av:
	cN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cN == 0 {
		c = A
		d = y
		e = z
		goto a
	}
	Fn12726(m, ac)
	a = m.M
	c = A
	d = y
	e = z
	goto a
H:
	r = b + 88
	cn = 20539216
	aI = b + 40
	co = 0
	cp = m.G0
	h = cp - 64
	m.G0 = h
	aJ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = co
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aJ
	d0 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(h))) = d0
	cq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cq
	aL = 20539220
	cr = *(*int32)(unsafe.Add(a, _consts[78]))
	if cr != 2 {
		goto aw
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	Fn4273(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = aJ
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cs == aM {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = h + 64
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cu != 0 {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aP = cv
	goto I
aw:
	Fn9145(m, h+24, cn, h)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if d1 == 1 {
		d2 = *(*int64)(unsafe.Add(a, uint32(h)+56))
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(h)+48))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = d3
		d4 = *(*int64)(unsafe.Add(a, uint32(h)+40))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = d4
		d5 = *(*int64)(unsafe.Add(a, uint32(h)+32))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = d5
		*(*int32)(unsafe.Add(a, uint32(r))) = 1
		goto k
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	ct = *(*int32)(unsafe.Add(a, _consts[82]))
	if ct != 0 {
		goto ax
	}
	aO = aN
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aO
	goto k
ax:
	aO = aL
	goto ay
n:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto w
M:
	ab = aa + -8
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
	if aT <= -1 {
		goto w
	}
	G = ab
	goto N
au:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(cO < cP) {
		Fn8601(m, E)
		a = m.M
		c = A
		d = y
		e = z
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		c = A
		d = y
		e = z
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		c = A
		d = y
		e = z
		goto a
	}
	Fn2144(m, E)
	a = m.M
	c = A
	d = y
	e = z
	goto a
b:
	V = u
	goto g
U:
	ba = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if cZ&64 != 0 {
		goto az
	}
	J = s
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+84)))
	if -1 < c1 {
		goto d
	}
	if -1 < a1 {
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if c2&1073741824 == 0 {
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if c3&64 == 0 {
		goto d
	}
	c4 = Fn2627(m, J, x)
	a = m.M
	V = c4
	goto g
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if a7 < 1 {
		u = ae
		goto b
	}
	ag = x + 16
	a8 = a7
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	cY = Fn4118(m, s, cX)
	a = m.M
	if cY != 0 {
		goto aC
	}
	a9 = a8 + -1
	if a9 == 0 {
		u = ae
		goto b
	}
	ag = ag + 4
	a8 = a9
	goto aB
aC:
	V = 1
	goto g
d:
	u = base.B2i32(J == x)
	goto b
az:
	J = ba
	goto aA
x:
	B = 1
	Z = 0
	dE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dE == Z {
		c = Z
		d = B
		e = w
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if bE == 0 {
		goto aE
	}
	m.T0[bE].(func(*base.Module, int32))(m, ap)
	a = m.M
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dF == 0 {
		c = Z
		d = B
		e = w
		goto a
	}
	Fn12726(m, ap)
	a = m.M
	c = Z
	d = B
	e = w
	goto a
Y:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dm != 1 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dn != 0 {
		goto u
	}
	bm = b + 32
	goto ah
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	bl = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d9
	dl = 0
	bJ = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bl
	w = j
	goto x
q:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11405(m, p, p+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10203(m, p+8, 17063712, 20103702, 20103736)
	a = m.M
	goto y
ab:
	ai = ah + -8
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bh + 1
	if bh <= -1 {
		goto y
	}
	K = ai
	goto ac
c:
	Y = v
	goto i
aj:
	bx = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if dv&64 != 0 {
		goto aG
	}
	O = t
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(O+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw+84)))
	if -1 < dx {
		goto e
	}
	if -1 < bo {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if dy&1073741824 == 0 {
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if dz&64 == 0 {
		goto e
	}
	dA = Fn2627(m, O, i)
	a = m.M
	Y = dA
	goto i
ak:
	bu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bu < 1 {
		v = al
		goto c
	}
	an = i + 16
	bv = bu
aI:
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	du = Fn4118(m, t, dt)
	a = m.M
	if du != 0 {
		goto aJ
	}
	bw = bv + -1
	if bw == 0 {
		v = al
		goto c
	}
	an = an + 4
	bv = bw
	goto aI
aJ:
	Y = 1
	goto i
e:
	v = base.B2i32(O == i)
	goto c
aG:
	O = bx
	goto aH
al:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto am
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	bD = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	ed = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ed
	dD = 0
	bO = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bD
	w = k
	goto x
aD:
	P = 0
	dG = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(P < dG) {
		Fn8601(m, F)
		a = m.M
		c = P
		d = B
		e = w
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		c = P
		d = B
		e = w
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		c = P
		d = B
		e = w
		goto a
	}
	Fn2144(m, F)
	a = m.M
	c = P
	d = B
	e = w
	goto a
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, u, al, A, B, am, an, o, ao, ap, C, D, p, h, d int32
	var aq, ar, q, i, as, at, j, k, v, E, e, au, av, aw, ax, ay int32
	var f, az, w, F, aA, aB, aC, r, aD, G, H, aE, aF, l, aG, aH int32
	var I, J, K, L, N, O, aI, P, Q, aJ, aK, x, R, g, aL, s int32
	var y, z, c, S, T, aM, aN, aO, aP, aQ, t, aR, U, V, aS, aT int32
	var n, aU, aV, W, X int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, Y, Z, aa, ab, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, ac, ad, ae, af, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, ag, ah, ai, aj, bq, br, bs, bt, bu, bv int64
	var bw, bx, by int64
	ak = m.G0
	b = ak - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if u == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10267(m, b+40, al+8, l2, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == -1 {
		goto m
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = u
a:
	m.G0 = b + 80
	return
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	h = Fn10359(m, l2, p)
	a = m.M
	if D == 0 {
		goto n
	}
	if h != 0 {
		goto f
	}
	d = Fn10359(m, l2, D)
	a = m.M
	if d == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aq != 2 {
		e = d
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i + 1
	if i == 1073741823 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	if i != 0 {
		e = d
		goto b
	}
	Fn2144(m, q)
	a = m.M
	e = d
b:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn8956(m, b+40, au, av, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ax == 0 {
		goto o
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ab
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aa
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = Z
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Y
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a8
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ay
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10369(m, b+40, am, an, o, A, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ap != -1 {
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
		a1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
		a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
		a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0))) = a4
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto e
g:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if P == 2 {
		goto q
	}
	Q = P
r:
	if Q&1 == 0 {
		goto s
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if aJ&255 == 0 {
		goto t
	}
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10267(m, b+40, aK+8, l2, l3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == -1 {
		goto u
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto a
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	switch as {
	default:
		e = h
		goto b
	case 1:
		goto h
	case 2:
		goto v
	}
n:
	if h == 0 {
		goto g
	}
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(at)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	if j != p {
		e = h
		goto b
	}
	goto h
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn10267(m, b+40, az+8, b, l3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F == -1 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
c:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	Fn10370(m, b+40, p)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 1 {
		goto y
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = af
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae
	be = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ad
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ac
	bg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bg
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
	aC = 0
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aD = *(*int32)(unsafe.Add(a, _consts[28]))
	if aC < aD {
		goto z
	}
	Fn8601(m, r)
	a = m.M
A:
	goto c
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10369(m, b+40, aE, aF, l, w, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH == -1 {
		goto B
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
	goto c
z:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	if H != 0 {
		goto i
	}
	Fn2144(m, r)
	a = m.M
i:
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if aM != 2 {
		goto F
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aN)
F:
	Fn10370(m, b+40, p)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO != 1 {
		goto G
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aj
	bq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ai
	br = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ah
	bs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ag
	bt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bt
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	aQ = 0
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	if aQ < aR {
		goto H
	}
	Fn8601(m, t)
	a = m.M
I:
	goto a
t:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto J
	}
	y = 1
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
K:
	T = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483633
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
q:
	Q = aI
	goto r
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn12723(m, g)
	a = m.M
	if s == 0 {
		goto E
	}
	if g == 0 {
		y = s
		goto j
	}
	base.MemoryCopy(m, s, aL, g)
	y = s
	goto j
G:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn10369(m, b+40, aS, aT, n, x, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == -1 {
		goto C
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	goto I
}
func Fn10353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cs, b, aE, aF, V, s, ct, aG, aH, aI, z, e, cu, cv, W, cw int32
	var cx, cy, aJ, t, aK, X, cz, cA, cB, cC, cD, aL, Y, cE, l, aM int32
	var aN, cF, cG, H, cH, cI, aO, aP, aQ, cJ, cK, cL, Z, cM, cN, cO int32
	var cP, aR, cQ, cR, cS, cT, aS, I, cU, cV, cW, aT, aU, aV, aW, aX int32
	var aa, aY, aZ, J, a0, A, B, ab, u, cX, cY, ac, cZ, c0, c1, a1 int32
	var v, a2, ad, c2, c3, c4, c5, a3, a4, ae, c6, af, c, a5, a6, a7 int32
	var w, a8, c7, c8, c9, K, da, db, a9, ba, bb, L, N, dc, dd, bc int32
	var bd, be, bf, bg, h, bh, de, C, bi, df, dg, bj, dh, di, bk, dj int32
	var dk, dl, bl, bm, i, bn, dm, d, bo, ag, bp, bq, br, dn, do, dp int32
	var bs, bt, bu, dq, dr, bv, bw, ds, dt, du, ah, dv, dw, dx, dy, bx int32
	var dz, dA, dB, dC, by, bz, dD, dE, dF, dG, j, dH, f, O, D, ai int32
	var bA, x, aj, dI, bB, E, ak, bC, al, bD, bE, bF, am, bG, bH, dJ int32
	var bI, an, dK, n, bJ, bK, dL, dM, P, dN, dO, bL, bM, bN, dP, dQ int32
	var dR, bO, ao, dS, o, bP, bQ, dT, dU, Q, dV, dW, bR, bS, bT, dX int32
	var dY, dZ, bU, bV, R, bW, d0, p, ap, bX, aq, bY, d1, bZ, ar, as int32
	var d2, d3, d4, d5, d6, at, b0, b1, d7, d8, k, d9, g, S, F, au int32
	var b2, y, av, ea, b3, G, aw, b4, ax, b5, b6, b7, ay, b8, b9, eb int32
	var ca, az, ec, q, cb, cc, ed, ee, T, ef, eg, cd, ce, cf, eh, ei int32
	var cg, ch, ej, ci, aA, ek, r, cj, ck, el, em, U, en, eo, cl, cm int32
	var cn, ep, eq, aB, aC, aD int32
	var co, er, es, cp, et, eu, cq, ev, ew, cr, ex, ey int64
	_ = ct
	cs = m.G0
	b = cs - 576
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 2 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ct = base.B2i32(4 < uint32(s))
	if 4 < uint32(s) {
		goto B
	}
	aG = s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if 4 < uint32(s) {
		goto D
	}
	aH = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if 4 < uint32(s) {
		goto F
	}
	aI = aF
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	z = b + 144
	e = b + 116
H:
	Fn10746(m, b+256, e)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cu == -2 {
		goto I
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
J:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cL == -2 {
		goto K
	}
	Z = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cM == Z {
		aR = Z
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cP = base.I32_div_u_s(cN-cO, int32(72))
	aR = cP
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cQ == 0 {
		aS = Z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = base.I32_div_u_s(cR-cS, int32(72))
	aS = cT
M:
	I = aS + aR
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU == 2 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV == cW {
		goto n
	}
	aT = 0
	aU = b + 256
N:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	if 29826161 <= uint32(I) {
		goto O
	}
	aV = 3
	if uint32(aV) < uint32(I) {
		goto P
	}
	aW = aV
Q:
	aX = aW + 1
	aa = aX * 72
	if aa == 0 {
		aZ = 0
		J = 8
		goto R
	}
	aY = Fn12723(m, aa)
	a = m.M
	if aY == 0 {
		goto S
	}
	aZ = aX
	J = aY
R:
	base.MemoryCopy(m, J, b+184, int32(72))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	base.MemoryCopy(m, b+256, b+4, int32(168))
	A = b + 396
	B = b + 368
	ab = J
	u = a0
o:
	Fn10746(m, b+504, B)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cX == -2 {
		goto T
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
U:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dt == -2 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u != du {
		at = ab
		goto p
	}
	ah = 0
	dv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dv == ah {
		bx = ah
		goto W
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+380))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dy = base.I32_div_u_s(dw-dx, int32(72))
	bx = dy
W:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dz == 0 {
		by = ah
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dC = base.I32_div_u_s(dA-dB, int32(72))
	by = dC
X:
	bz = by + bx
	dD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dD == 2 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dE == dF {
		goto q
	}
	bU = 0
	bV = b + 504
Y:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	R = b + 172
	bW = bz + 1
	d0 = m.G0
	p = d0 - 16
	m.G0 = p
	ap = bW + u
	if uint32(bW) <= uint32(ap) {
		goto Z
	}
	bX = 0
	Fn8633(m, bX, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 576
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto r
K:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d8 == 2 {
		goto aa
	}
	k = b + 4
	d9 = m.G0
	g = d9 - 32
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(k)+100))
	F = *(*int32)(unsafe.Add(a, uint32(k)+104))
	au = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if F == au {
		goto d
	}
	if 4 < uint32(S) {
		goto ab
	}
	b2 = F
	y = F*24 + k + 4
ac:
	av = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = av
	cq = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cq
	ev = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ew
	if base.I32_wrap_i64(cq) == -1 {
		goto d
	}
	Fn9644(m, y)
	a = m.M
	if au != av {
		b2 = av
		y = y + 24
		goto ac
	}
d:
	if 4 < uint32(S) {
		goto ad
	}
	if S == 0 {
		goto s
	}
	b4 = S
	ax = b + 8
ae:
	Fn9644(m, ax)
	a = m.M
	b5 = b4 + -1
	if b5 != 0 {
		b4 = b5
		ax = ax + 24
		goto ae
	}
s:
	m.G0 = g + 32
aa:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eb == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = base.I32_div_u_s(ca-az, int32(72))
	if ca == az {
		goto af
	}
	q = az
	cb = ec
ag:
	Fn9357(m, q+16)
	a = m.M
	cc = q + 56
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ed == -1 {
		goto ah
	}
	Fn9358(m, cc)
	a = m.M
ah:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if ee != -1 {
		goto ai
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[28]))
	if ef < eg {
		goto aj
	}
	Fn8601(m, T)
	a = m.M
e:
	cf = cb + -1
	if cf != 0 {
		q = q + 72
		cb = cf
		goto ag
	}
af:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh == 0 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12725(m, ei)
	a = m.M
t:
	cg = 0
	ch = 8
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		goto ak
	}
	aB = cg
	aC = ch
	aD = 0
	goto k
S:
	Fn8571(m, 8, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10460(m, l0, d7, l2)
	a = m.M
	goto r
B:
	aG = aF
	goto C
D:
	aH = s
	goto E
F:
	aI = 0
	goto G
al:
	Fn10746(m, b+184, z)
	a = m.M
	goto J
I:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cv == 2 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == cw {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(cx) < 5 {
		aJ = b + 8
		goto am
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = cy
am:
	t = aJ + W*24
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK == -1 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cD == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = base.I32_div_u_s(aL-Y, int32(72))
	if aL == Y {
		goto an
	}
	l = Y
	aM = cE
ao:
	Fn9357(m, l+16)
	a = m.M
	aN = l + 56
	cF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cF == -1 {
		goto ap
	}
	Fn9358(m, aN)
	a = m.M
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if cG != -1 {
		goto aq
	}
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[28]))
	if cH < cI {
		goto ar
	}
	Fn8601(m, H)
	a = m.M
f:
	aQ = aM + -1
	if aQ != 0 {
		l = l + 72
		aM = aQ
		goto ao
	}
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12725(m, cK)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X + cz*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto H
l:
	goto al
aq:
	Fn9645(m, l)
	a = m.M
	goto f
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto f
	}
	Fn2144(m, H)
	a = m.M
	goto f
n:
	aT = I
	aU = b + 504
	goto N
P:
	aW = I
	goto Q
T:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cY == 2 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ac == cZ {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ac + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(c0) < 5 {
		a1 = b + 260
		goto as
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a1 = c1
as:
	v = a1 + ac*24
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2 == -1 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if a3 == 0 {
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+372))
	c6 = base.I32_div_u_s(a4-ae, int32(72))
	if a4 == ae {
		goto au
	}
	af = 0
av:
	c = ae + af*72
	Fn9357(m, c+16)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a5 == -1 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a7 == 0 {
		goto ax
	}
	w = a6
	a8 = a7
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	switch c7 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
c:
	bb = a8 + -1
	if bb != 0 {
		w = w + 16
		a8 = bb
		goto ay
	}
ax:
	if a5 != 0 {
		Fn12726(m, a6)
		a = m.M
	}
aw:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != -1 {
		goto aB
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[28]))
	if dc < dd {
		goto aC
	}
	Fn8601(m, N)
	a = m.M
a:
	bw = af + 1
	if bw != c6 {
		af = bw
		goto av
	}
au:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ds != 0 {
		Fn12726(m, a3)
		a = m.M
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad + c2*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ad
	goto o
m:
	Fn10746(m, b+424, A)
	a = m.M
	goto U
aA:
	K = *(*int32)(unsafe.Add(a, uint32(w+4)))
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	if da < db {
		goto aD
	}
	Fn8601(m, K)
	a = m.M
	goto c
az:
	c8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c8 == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	Fn12726(m, c9)
	a = m.M
	goto c
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto c
	}
	Fn2144(m, K)
	a = m.M
	goto c
aB:
	if L < 0 {
		goto aE
	}
	be = 3
aF:
	switch be {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + -1
	if bg != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bh == 0 {
		goto aJ
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = de
	bi = bh
aK:
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if df < 1 {
		goto aL
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Fn12725(m, dg)
	a = m.M
aL:
	Fn11349(m, C+16)
	a = m.M
	bj = bi + -1
	if bj != 0 {
		C = C + 32
		bi = bj
		goto aK
	}
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dh == 0 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn12725(m, di)
	a = m.M
aM:
	if h == -1 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk + -1
	if bk != 1 {
		goto v
	}
	Fn12725(m, h)
	a = m.M
v:
	goto a
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
	goto a
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm + -1
	if bm != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bn == 0 {
		goto aN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = dm + 4
	bo = bn
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if ag < 0 {
		goto aP
	}
	bp = 3
aQ:
	switch bp {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto aR
	case 5:
		goto aS
	case 6:
		goto aT
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br + -1
	if br != 1 {
		goto b
	}
	Fn9646(m, d)
	a = m.M
b:
	bu = bo + -1
	if bu != 0 {
		d = d + 16
		bo = bu
		goto aO
	}
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dq == 0 {
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn12725(m, dr)
	a = m.M
aU:
	if i == -1 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bv + -1
	if bv != 1 {
		goto w
	}
	Fn12725(m, i)
	a = m.M
w:
	goto a
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dk < 1 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12726(m, dl)
	a = m.M
	goto a
aG:
	if L == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12726(m, dj)
	a = m.M
	goto a
aE:
	be = L ^ -2147483648
	goto aF
aT:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt + -1
	if bt != 1 {
		goto b
	}
	Fn9647(m, d)
	a = m.M
	goto b
aS:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do < 1 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn12725(m, dp)
	a = m.M
	goto b
aR:
	if ag == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12725(m, dn)
	a = m.M
	goto b
aP:
	bp = ag ^ -2147483648
	goto aQ
p:
	b0 = 72
	base.MemoryCopy(m, at+u*b0, b+424, b0)
	b1 = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	ab = at
	u = b1
	goto o
q:
	bU = bz
	bV = b + 500
	goto Y
V:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG == 2 {
		goto aV
	}
	j = b + 256
	dH = m.G0
	f = dH - 32
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(j)+100))
	D = *(*int32)(unsafe.Add(a, uint32(j)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if D == ai {
		goto g
	}
	if 4 < uint32(O) {
		goto aW
	}
	bA = D
	x = D*24 + j + 4
aX:
	aj = bA + 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = co
	er = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = es
	if base.I32_wrap_i64(co) == -1 {
		goto g
	}
	Fn9644(m, x)
	a = m.M
	if ai != aj {
		bA = aj
		x = x + 24
		goto aX
	}
g:
	if 4 < uint32(O) {
		goto aY
	}
	if O == 0 {
		goto x
	}
	bC = O
	al = b + 260
aZ:
	Fn9644(m, al)
	a = m.M
	bD = bC + -1
	if bD != 0 {
		bC = bD
		al = al + 24
		goto aZ
	}
x:
	m.G0 = f + 32
aV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dJ == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dK = base.I32_div_u_s(bI-an, int32(72))
	if bI == an {
		goto a0
	}
	n = an
	bJ = dK
a1:
	Fn9357(m, n+16)
	a = m.M
	bK = n + 56
	dL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dL == -1 {
		goto a2
	}
	Fn9358(m, bK)
	a = m.M
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	if dM != -1 {
		goto a3
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[28]))
	if dN < dO {
		goto a4
	}
	Fn8601(m, P)
	a = m.M
h:
	bN = bJ + -1
	if bN != 0 {
		n = n + 72
		bJ = bN
		goto a1
	}
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dP == 0 {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn12725(m, dQ)
	a = m.M
y:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dR == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dS = base.I32_div_u_s(bO-ao, int32(72))
	if bO == ao {
		goto a5
	}
	o = ao
	bP = dS
a6:
	Fn9357(m, o+16)
	a = m.M
	bQ = o + 56
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dT == -1 {
		goto a7
	}
	Fn9358(m, bQ)
	a = m.M
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if dU != -1 {
		goto a8
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	if dV < dW {
		goto a9
	}
	Fn8601(m, Q)
	a = m.M
i:
	bT = bP + -1
	if bT != 0 {
		o = o + 72
		bP = bT
		goto a6
	}
a5:
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dX == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn12725(m, dY)
	a = m.M
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aB = dZ
	aC = ab
	aD = u
	goto k
aW:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = D
	E = dI + D*24
ba:
	ak = bB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	et = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eu
	if base.I32_wrap_i64(cp) == -1 {
		goto g
	}
	Fn9644(m, f+8)
	a = m.M
	if ai != ak {
		bB = ak
		E = E + 24
		goto ba
	}
	goto g
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if bF == 0 {
		goto bb
	}
	am = bE
	bG = bF
bc:
	Fn9644(m, am)
	a = m.M
	bH = bG + -1
	if bH != 0 {
		am = am + 24
		bG = bH
		goto bc
	}
bb:
	Fn12725(m, bE)
	a = m.M
	goto x
a3:
	Fn9645(m, n)
	a = m.M
	goto h
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto h
	}
	Fn2144(m, P)
	a = m.M
	goto h
a8:
	Fn9645(m, o)
	a = m.M
	goto i
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto i
	}
	Fn2144(m, Q)
	a = m.M
	goto i
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	at = d6
	goto p
Z:
	aq = 4
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bZ = bY << 1
	if uint32(ap) < uint32(bZ) {
		goto be
	}
	ar = ap
bf:
	if uint32(ar) < uint32(aq) {
		goto bg
	}
	as = ar
bh:
	Fn8635(m, p+aq, bY, d1, as, 8, 72)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d2 != 1 {
		goto bi
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ar = bZ
	goto bf
bg:
	as = aq
	goto bh
bi:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d5
	m.G0 = p + 16
	goto bd
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = F
	G = ea + F*24
bj:
	aw = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = aw
	cr = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	ex = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ey
	if base.I32_wrap_i64(cr) == -1 {
		goto d
	}
	Fn9644(m, g+8)
	a = m.M
	if au != aw {
		b3 = aw
		G = G + 24
		goto bj
	}
	goto d
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b7 == 0 {
		goto bk
	}
	ay = b6
	b8 = b7
bl:
	Fn9644(m, ay)
	a = m.M
	b9 = b8 + -1
	if b9 != 0 {
		ay = ay + 24
		b8 = b9
		goto bl
	}
bk:
	Fn12725(m, b6)
	a = m.M
	goto s
ai:
	Fn9645(m, q)
	a = m.M
	goto e
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto e
	}
	Fn2144(m, T)
	a = m.M
	goto e
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ek = base.I32_div_u_s(ci-aA, int32(72))
	if ci == aA {
		goto bm
	}
	r = aA
	cj = ek
bn:
	Fn9357(m, r+16)
	a = m.M
	ck = r + 56
	el = *(*int32)(unsafe.Add(a, uint32(ck)))
	if el == -1 {
		goto bo
	}
	Fn9358(m, ck)
	a = m.M
bo:
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	if em != -1 {
		goto bp
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+4)))
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[28]))
	if en < eo {
		goto bq
	}
	Fn8601(m, U)
	a = m.M
j:
	cn = cj + -1
	if cn != 0 {
		r = r + 72
		cj = cn
		goto bn
	}
bm:
	ep = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ep == 0 {
		goto br
	}
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12725(m, eq)
	a = m.M
br:
	aB = cg
	aC = ch
	aD = 0
	goto k
bp:
	Fn9645(m, r)
	a = m.M
	goto j
bq:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto j
	}
	Fn2144(m, U)
	a = m.M
	goto j
}
func Fn10402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var Q, bm, b, ai, h, bn, c, aj, y, bo, bp, bq, br, z, bs, A int32
	var R, B, f, bt, bu, C, S, t, r, k, i, j, ak, bv, d, al int32
	var D, bw, bx, by, bz, E, bA, bB, F, am, an, ao, u, bC, ap, aq int32
	var bD, bE, T, ar, as, at, l, au, bF, bG, G, bH, bI, av, aw, ax int32
	var bJ, ay, U, e, az, H, aA, bK, I, bL, bM, bN, V, g, aB, aC int32
	var aD, bO, v, bP, J, bQ, n, W, aE, X, aF, bR, aG, Y, Z, bS int32
	var bT, bU, bV, bW, bX, aa, ab, aH, ac, ad, aI, aJ, aK, ae, bY, o int32
	var af, aL, bZ, aM, ag, b0, b1, b2, b3, b4, aN, K, aO, L, aP, aQ int32
	var aR, N, aS, aT, aU, aV, p, aW, b5, b6, O, b7, b8, aX, aY, aZ int32
	var b9, a0, a1, ah, a2, a3, a4, q, a5, ca, cb, P, cc, cd, a6, a7 int32
	var a8, ce, s, w, x, a9, cf, ba, bb, bc int32
	var cg, ch, ci, cj, ck, cl, cm, cn, bd, be, co, cp, cq, cr, bf, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bg, bh, bi, bj, bk, bl int64
	var cT, cU, cV, cW, cX, cY int64
	_ = bL
	Q = 0
	bm = m.G0
	b = bm - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+37)))
	h = b + 24
	bn = m.G0
	c = bn - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aj = Fn597(m, l2, c+8)
	a = m.M
	if aj < Q {
		goto s
	}
	if aj != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
f:
	m.G0 = c + 96
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ai)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	co = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	R = b + 168 | 4
	B = b + 88
	f = base.I32_wrap_i64(bd)
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = b + 336
	S = base.I32_wrap_i64(bf)
	t = bu
	r = A
	k = 8
	i = A
u:
	j = b + 280
	ak = 0
	bv = m.G0
	d = bv - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = Fn597(m, f, d+8)
	a = m.M
	if al < ak {
		goto v
	}
	if al != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
g:
	m.G0 = d + 96
	cA = *(*int64)(unsafe.Add(a, uint32(B)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(B)+8))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(B)+24))
	cF = *(*int64)(unsafe.Add(a, uint32(B)+16))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	if S == 2 {
		goto x
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cM
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = base.B2i32(base.I32_wrap_i64(be)&255 != A) & base.B2i32(F == 2)
	if am != 0 {
		goto y
	}
	an = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l7)+37)) = uint8(an)
	ao = 1
	u = t + ao
	if S&ao != 0 {
		goto A
	}
	Fn10399(m, b+168, l1, bB, l7, l6)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch bC + 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	if F == 2 {
		goto E
	}
	Fn8816(m, b+80)
	a = m.M
E:
	ah = b + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a3 == 0 {
		goto F
	}
	a4 = a3
	q = a2
G:
	Fn9357(m, q+16)
	a = m.M
	a5 = q + 56
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if ca == -1 {
		goto H
	}
	Fn9358(m, a5)
	a = m.M
H:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if cb != -1 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[28]))
	if cc < cd {
		goto J
	}
	Fn8601(m, P)
	a = m.M
b:
	a8 = a4 + -1
	if a8 != 0 {
		a4 = a8
		q = q + 72
		goto G
	}
F:
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ce == 0 {
		goto c
	}
	Fn12725(m, a2)
	a = m.M
c:
	m.G0 = b + 352
	return
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	z = c + 56
	cg = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = cn
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bs
	goto f
K:
	Fn8566(m, c+56)
	a = m.M
	goto j
L:
	Fn8565(m, c+56, y)
	a = m.M
	goto j
t:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto f
s:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[27]))
	if bp == 2 {
		goto M
	}
	Fn8564(m, c+95)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, _consts[30]))
	if bo != bq {
		goto L
	}
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	E = d + 56
	cs = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = cz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bA
	goto g
N:
	Fn8566(m, d+56)
	a = m.M
	goto k
O:
	Fn8565(m, d+56, D)
	a = m.M
	goto k
w:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto g
v:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	if bx == 2 {
		goto P
	}
	Fn8564(m, d+95)
	a = m.M
P:
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	if bw != by {
		goto O
	}
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l8 == 0 {
		bc = x
		goto l
	}
	a9 = 0
	if s == a9 {
		bc = a9
		goto l
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if F == 2 {
		goto c
	}
	Fn8816(m, b+80)
	a = m.M
	goto c
D:
	Fn9637(m, b+168)
	a = m.M
	s = r
	w = k
	x = i
	goto a
Q:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if am != 0 {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) <= uint32(bP-i) {
		goto W
	}
	J = b + 12
	bQ = m.G0
	n = bQ - 16
	m.G0 = n
	W = v + i
	if uint32(v) <= uint32(W) {
		goto X
	}
	aE = 0
	Fn8633(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if l4 != 1 {
		s = r
		w = k
		x = i
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if uint32(bK) <= uint32(l5) {
		s = r
		w = k
		x = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	I = Fn12723(m, 3)
	a = m.M
	if I == 0 {
		goto S
	}
	bL = 0
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[94])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bN)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
Y:
	aC = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l5
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 3
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	cO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cR
	Fn10400(m, b+208|4, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
Z:
	H = Fn12723(m, 48)
	a = m.M
	if H == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	cS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cS
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 2 {
		goto aa
	}
	Fn8816(m, b+80)
	a = m.M
aa:
	if r == 0 {
		goto ab
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bE
	cN = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cN
	ay = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	goto c
y:
	an = ai
	goto z
ab:
	T = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(T)+4))
	as = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if as == 0 {
		goto ad
	}
	at = as
	l = ar
ae:
	Fn9357(m, l+16)
	a = m.M
	au = l + 56
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if bF == -1 {
		goto af
	}
	Fn9358(m, au)
	a = m.M
af:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG != -1 {
		goto ag
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[28]))
	if bH < bI {
		goto ah
	}
	Fn8601(m, G)
	a = m.M
d:
	ax = at + -1
	if ax != 0 {
		at = ax
		l = l + 72
		goto ae
	}
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ == 0 {
		goto ai
	}
	Fn12725(m, ar)
	a = m.M
ai:
	ay = -1
	goto ac
ag:
	Fn9645(m, l)
	a = m.M
	goto d
ah:
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	if aw != 0 {
		goto d
	}
	Fn2144(m, G)
	a = m.M
	goto d
V:
	aT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aU == 0 {
		goto aj
	}
	aV = aU
	p = aT
ak:
	Fn9357(m, p+16)
	a = m.M
	aW = p + 56
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b5 == -1 {
		goto al
	}
	Fn9358(m, aW)
	a = m.M
al:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b6 != -1 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b7 < b8 {
		goto an
	}
	Fn8601(m, O)
	a = m.M
e:
	aZ = aV + -1
	if aZ != 0 {
		aV = aZ
		p = p + 72
		goto ak
	}
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b9 == 0 {
		goto ao
	}
	Fn12725(m, aT)
	a = m.M
ao:
	s = r
	w = k
	x = i
	goto a
o:
	if bO != 0 {
		Fn12726(m, aD)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	s = N
	w = aS
	x = N
	goto a
p:
	aH = 72
	bl = base.I64_extend_i32_u(t)
	ac = aD
	ad = aa + ab*aH
	aI = ab
	aJ = v * aH
ap:
	base.MemoryCopy(m, b+280, ac, int32(72))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aK == -1 {
		goto aq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ae != aK {
		goto q
	}
	bY = m.G0
	o = bY - 16
	m.G0 = o
	af = 4
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aM = aL << 1
	if uint32(af) < uint32(aM) {
		goto ar
	}
	ag = af
as:
	Fn8635(m, o+af, aL, bZ, ag, 8, 16)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b0 != 1 {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, b1, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if v == 0 {
		N = i
		aS = k
		goto o
	}
	aa = k
	ab = i
	goto p
au:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = bW
	ab = bX
	goto p
X:
	X = 4
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = aF << 1
	if uint32(W) < uint32(aG) {
		goto av
	}
	Y = W
aw:
	if uint32(Y) < uint32(X) {
		goto ax
	}
	Z = Y
ay:
	Fn8635(m, n+X, aF, bR, Z, 8, 72)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bS != 1 {
		goto az
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bT, bU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Y = aG
	goto aw
ax:
	Z = X
	goto ay
az:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bV
	m.G0 = n + 16
	goto au
aA:
	N = aQ
	aS = aa
	goto o
r:
	L = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = b + 208
	base.MemoryCopy(m, aP, b+280, L)
	base.MemoryCopy(m, ad, aP, L)
	aQ = aI + 1
	aR = aJ + -72
	if aR != 0 {
		ac = ac + L
		ad = ad + L
		aI = aQ
		aJ = aR
		goto ap
	}
	goto aA
aq:
	K = Fn12723(m, 48)
	a = m.M
	if K == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(K))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	aO = 1
	goto r
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	aN = b4 + ae<<4
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aN))) = 2
	aO = ae + 1
	goto r
ar:
	ag = aM
	goto as
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b3
	m.G0 = o + 16
	goto q
am:
	Fn9645(m, p)
	a = m.M
	goto e
an:
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, O)
	a = m.M
	goto e
I:
	Fn9645(m, q)
	a = m.M
	goto b
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto b
	}
	Fn2144(m, P)
	a = m.M
	goto b
l:
	S = F
	t = u
	r = s
	k = w
	i = bc
	goto u
}
func Fn10442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var Q, bm, b, ai, h, bn, c, aj, y, bo, bp, bq, br, z, bs, A int32
	var R, B, f, bt, bu, C, S, t, r, k, i, j, ak, bv, d, al int32
	var D, bw, bx, by, bz, E, bA, bB, F, am, an, ao, u, bC, ap, aq int32
	var bD, bE, T, ar, as, at, l, au, bF, bG, G, bH, bI, av, aw, ax int32
	var bJ, ay, U, e, az, H, aA, bK, I, bL, bM, V, g, aB, aC, aD int32
	var bN, v, bO, J, bP, n, W, aE, X, aF, bQ, aG, Y, Z, bR, bS int32
	var bT, bU, bV, bW, aa, ab, aH, ac, ad, aI, aJ, aK, ae, bX, o, af int32
	var aL, bY, aM, ag, bZ, b0, b1, b2, b3, aN, K, aO, L, aP, aQ, aR int32
	var N, aS, aT, aU, aV, p, aW, b4, b5, O, b6, b7, aX, aY, aZ, b8 int32
	var a0, a1, ah, a2, a3, a4, q, a5, b9, ca, P, cb, cc, a6, a7, a8 int32
	var cd, s, w, x, a9, ce, ba, bb, bc int32
	var cf, cg, ch, ci, cj, ck, cl, cm, bd, be, cn, co, cp, cq, bf, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bg, bh, bi, bj, bk, cS int64
	var bl, cT, cU, cV, cW, cX, cY int64
	_ = bL
	Q = 0
	bm = m.G0
	b = bm - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 34359738368
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+37)))
	h = b + 24
	bn = m.G0
	c = bn - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	aj = Fn597(m, l2, c+8)
	a = m.M
	if aj < Q {
		goto s
	}
	if aj != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
f:
	m.G0 = c + 96
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ai)
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	cn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bf
	R = b + 168 | 4
	B = b + 88
	f = base.I32_wrap_i64(bd)
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	C = b + 336
	S = base.I32_wrap_i64(bf)
	t = bu
	r = A
	k = 8
	i = A
u:
	j = b + 280
	ak = 0
	bv = m.G0
	d = bv - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = Fn597(m, f, d+8)
	a = m.M
	if al < ak {
		goto v
	}
	if al != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
g:
	m.G0 = d + 96
	cz = *(*int64)(unsafe.Add(a, uint32(B)))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(B)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(B)+24))
	cE = *(*int64)(unsafe.Add(a, uint32(B)+16))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cD
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	if S == 2 {
		goto x
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cL
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = base.B2i32(base.I32_wrap_i64(be)&255 != A) & base.B2i32(F == 2)
	if am != 0 {
		goto y
	}
	an = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l7)+37)) = uint8(an)
	ao = 1
	u = t + ao
	if S&ao != 0 {
		goto A
	}
	Fn10441(m, b+168, l1, bB, l7, l6)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch bC + 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	case 3:
		goto D
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	if F == 2 {
		goto E
	}
	Fn8816(m, b+80)
	a = m.M
E:
	ah = b + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a3 == 0 {
		goto F
	}
	a4 = a3
	q = a2
G:
	Fn9357(m, q+16)
	a = m.M
	a5 = q + 56
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b9 == -1 {
		goto H
	}
	Fn9358(m, a5)
	a = m.M
H:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if ca != -1 {
		goto I
	}
	P = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	if cb < cc {
		goto J
	}
	Fn8601(m, P)
	a = m.M
b:
	a8 = a4 + -1
	if a8 != 0 {
		a4 = a8
		q = q + 72
		goto G
	}
F:
	cd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cd == 0 {
		goto c
	}
	Fn12725(m, a2)
	a = m.M
c:
	m.G0 = b + 352
	return
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	z = c + 56
	cf = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = cm
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bs
	goto f
K:
	Fn8566(m, c+56)
	a = m.M
	goto j
L:
	Fn8565(m, c+56, y)
	a = m.M
	goto j
t:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto f
s:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[27]))
	if bp == 2 {
		goto M
	}
	Fn8564(m, c+95)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, _consts[30]))
	if bo != bq {
		goto L
	}
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	E = d + 56
	cr = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = cy
	bA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bA
	goto g
N:
	Fn8566(m, d+56)
	a = m.M
	goto k
O:
	Fn8565(m, d+56, D)
	a = m.M
	goto k
w:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto g
v:
	D = Fn4125(m)
	a = m.M
	if D == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	if bx == 2 {
		goto P
	}
	Fn8564(m, d+95)
	a = m.M
P:
	by = *(*int32)(unsafe.Add(a, _consts[30]))
	if bw != by {
		goto O
	}
	Fn8570(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l8 == 0 {
		bc = x
		goto l
	}
	a9 = 0
	if s == a9 {
		bc = a9
		goto l
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cY
	ce = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if F == 2 {
		goto c
	}
	Fn8816(m, b+80)
	a = m.M
	goto c
D:
	Fn9637(m, b+168)
	a = m.M
	s = r
	w = k
	x = i
	goto a
Q:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if am != 0 {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) <= uint32(bO-i) {
		goto W
	}
	J = b + 12
	bP = m.G0
	n = bP - 16
	m.G0 = n
	W = v + i
	if uint32(v) <= uint32(W) {
		goto X
	}
	aE = 0
	Fn8633(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if l4 != 1 {
		s = r
		w = k
		x = i
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if uint32(bK) <= uint32(l5) {
		s = r
		w = k
		x = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	I = Fn12723(m, 9)
	a = m.M
	if I == 0 {
		goto S
	}
	bL = 0
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(bM)
	cS = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(I))) = cS
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
Y:
	aC = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l5
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	cN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	Fn10400(m, b+208|4, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
Z:
	H = Fn12723(m, 48)
	a = m.M
	if H == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	cR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cR
	bg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 2 {
		goto aa
	}
	Fn8816(m, b+80)
	a = m.M
aa:
	if r == 0 {
		goto ab
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bE
	cM = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cM
	ay = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	goto c
y:
	an = ai
	goto z
ab:
	T = b + 12
	ar = *(*int32)(unsafe.Add(a, uint32(T)+4))
	as = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if as == 0 {
		goto ad
	}
	at = as
	l = ar
ae:
	Fn9357(m, l+16)
	a = m.M
	au = l + 56
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if bF == -1 {
		goto af
	}
	Fn9358(m, au)
	a = m.M
af:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG != -1 {
		goto ag
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[28]))
	if bH < bI {
		goto ah
	}
	Fn8601(m, G)
	a = m.M
d:
	ax = at + -1
	if ax != 0 {
		at = ax
		l = l + 72
		goto ae
	}
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ == 0 {
		goto ai
	}
	Fn12725(m, ar)
	a = m.M
ai:
	ay = -1
	goto ac
ag:
	Fn9645(m, l)
	a = m.M
	goto d
ah:
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	if aw != 0 {
		goto d
	}
	Fn2144(m, G)
	a = m.M
	goto d
V:
	aT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aU == 0 {
		goto aj
	}
	aV = aU
	p = aT
ak:
	Fn9357(m, p+16)
	a = m.M
	aW = p + 56
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if b4 == -1 {
		goto al
	}
	Fn9358(m, aW)
	a = m.M
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b5 != -1 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b6 < b7 {
		goto an
	}
	Fn8601(m, O)
	a = m.M
e:
	aZ = aV + -1
	if aZ != 0 {
		aV = aZ
		p = p + 72
		goto ak
	}
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b8 == 0 {
		goto ao
	}
	Fn12725(m, aT)
	a = m.M
ao:
	s = r
	w = k
	x = i
	goto a
o:
	if bN != 0 {
		Fn12726(m, aD)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	s = N
	w = aS
	x = N
	goto a
p:
	aH = 72
	bl = base.I64_extend_i32_u(t)
	ac = aD
	ad = aa + ab*aH
	aI = ab
	aJ = v * aH
ap:
	base.MemoryCopy(m, b+280, ac, int32(72))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if aK == -1 {
		goto aq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ae != aK {
		goto q
	}
	bX = m.G0
	o = bX - 16
	m.G0 = o
	af = 4
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aM = aL << 1
	if uint32(af) < uint32(aM) {
		goto ar
	}
	ag = af
as:
	Fn8635(m, o+af, aL, bY, ag, 8, 16)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bZ != 1 {
		goto at
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, b0, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if v == 0 {
		N = i
		aS = k
		goto o
	}
	aa = k
	ab = i
	goto p
au:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = bV
	ab = bW
	goto p
X:
	X = 4
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = aF << 1
	if uint32(W) < uint32(aG) {
		goto av
	}
	Y = W
aw:
	if uint32(Y) < uint32(X) {
		goto ax
	}
	Z = Y
ay:
	Fn8635(m, n+X, aF, bQ, Z, 8, 72)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bR != 1 {
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bS, bT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Y = aG
	goto aw
ax:
	Z = X
	goto ay
az:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = Z
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bU
	m.G0 = n + 16
	goto au
aA:
	N = aQ
	aS = aa
	goto o
r:
	L = 72
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = b + 208
	base.MemoryCopy(m, aP, b+280, L)
	base.MemoryCopy(m, ad, aP, L)
	aQ = aI + 1
	aR = aJ + -72
	if aR != 0 {
		ac = ac + L
		ad = ad + L
		aI = aQ
		aJ = aR
		goto ap
	}
	goto aA
aq:
	K = Fn12723(m, 48)
	a = m.M
	if K == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(K))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 3
	aO = 1
	goto r
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	aN = b3 + ae<<4
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(aN))) = 2
	aO = ae + 1
	goto r
ar:
	ag = aM
	goto as
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b2
	m.G0 = o + 16
	goto q
am:
	Fn9645(m, p)
	a = m.M
	goto e
an:
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto e
	}
	Fn2144(m, O)
	a = m.M
	goto e
I:
	Fn9645(m, q)
	a = m.M
	goto b
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto b
	}
	Fn2144(m, P)
	a = m.M
	goto b
l:
	S = F
	t = u
	r = s
	k = w
	i = bc
	goto u
}
func Fn10565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cs, b, aE, aF, V, s, ct, aG, aH, aI, z, e, cu, cv, W, cw int32
	var cx, cy, aJ, t, aK, X, cz, cA, cB, cC, cD, aL, Y, cE, l, aM int32
	var aN, cF, cG, H, cH, cI, aO, aP, aQ, cJ, cK, cL, Z, cM, cN, cO int32
	var cP, aR, cQ, cR, cS, cT, aS, I, cU, cV, cW, aT, aU, aV, aW, aX int32
	var aa, aY, aZ, J, a0, A, B, ab, u, cX, cY, ac, cZ, c0, c1, a1 int32
	var v, a2, ad, c2, c3, c4, c5, a3, a4, ae, c6, af, c, a5, a6, a7 int32
	var w, a8, c7, c8, c9, K, da, db, a9, ba, bb, L, N, dc, dd, bc int32
	var bd, be, bf, bg, h, bh, de, C, bi, df, dg, bj, dh, di, bk, dj int32
	var dk, dl, bl, bm, i, bn, dm, d, bo, ag, bp, bq, br, dn, do, dp int32
	var bs, bt, bu, dq, dr, bv, bw, ds, dt, du, ah, dv, dw, dx, dy, bx int32
	var dz, dA, dB, dC, by, bz, dD, dE, dF, dG, j, dH, f, O, D, ai int32
	var bA, x, aj, dI, bB, E, ak, bC, al, bD, bE, bF, am, bG, bH, dJ int32
	var bI, an, dK, n, bJ, bK, dL, dM, P, dN, dO, bL, bM, bN, dP, dQ int32
	var dR, bO, ao, dS, o, bP, bQ, dT, dU, Q, dV, dW, bR, bS, bT, dX int32
	var dY, dZ, bU, bV, R, bW, d0, p, ap, bX, aq, bY, d1, bZ, ar, as int32
	var d2, d3, d4, d5, d6, at, b0, b1, d7, d8, k, d9, g, S, F, au int32
	var b2, y, av, ea, b3, G, aw, b4, ax, b5, b6, b7, ay, b8, b9, eb int32
	var ca, az, ec, q, cb, cc, ed, ee, T, ef, eg, cd, ce, cf, eh, ei int32
	var cg, ch, ej, ci, aA, ek, r, cj, ck, el, em, U, en, eo, cl, cm int32
	var cn, ep, eq, aB, aC, aD int32
	var co, er, es, cp, et, eu, cq, ev, ew, cr, ex, ey int64
	_ = ct
	cs = m.G0
	b = cs - 576
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == 2 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ct = base.B2i32(4 < uint32(s))
	if 4 < uint32(s) {
		goto B
	}
	aG = s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if 4 < uint32(s) {
		goto D
	}
	aH = 0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if 4 < uint32(s) {
		goto F
	}
	aI = aF
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	z = b + 144
	e = b + 116
H:
	Fn10746(m, b+256, e)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cu == -2 {
		goto I
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
J:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cL == -2 {
		goto K
	}
	Z = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cM == Z {
		aR = Z
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cP = base.I32_div_u_s(cN-cO, int32(72))
	aR = cP
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cQ == 0 {
		aS = Z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = base.I32_div_u_s(cR-cS, int32(72))
	aS = cT
M:
	I = aS + aR
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU == 2 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cV == cW {
		goto n
	}
	aT = 0
	aU = b + 256
N:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	if 29826161 <= uint32(I) {
		goto O
	}
	aV = 3
	if uint32(aV) < uint32(I) {
		goto P
	}
	aW = aV
Q:
	aX = aW + 1
	aa = aX * 72
	if aa == 0 {
		aZ = 0
		J = 8
		goto R
	}
	aY = Fn12723(m, aa)
	a = m.M
	if aY == 0 {
		goto S
	}
	aZ = aX
	J = aY
R:
	base.MemoryCopy(m, J, b+184, int32(72))
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	base.MemoryCopy(m, b+256, b+4, int32(168))
	A = b + 396
	B = b + 368
	ab = J
	u = a0
o:
	Fn10746(m, b+504, B)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cX == -2 {
		goto T
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
U:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dt == -2 {
		goto V
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u != du {
		at = ab
		goto p
	}
	ah = 0
	dv = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dv == ah {
		bx = ah
		goto W
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+380))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dy = base.I32_div_u_s(dw-dx, int32(72))
	bx = dy
W:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dz == 0 {
		by = ah
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dC = base.I32_div_u_s(dA-dB, int32(72))
	by = dC
X:
	bz = by + bx
	dD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dD == 2 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dE == dF {
		goto q
	}
	bU = 0
	bV = b + 504
Y:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU
	R = b + 172
	bW = bz + 1
	d0 = m.G0
	p = d0 - 16
	m.G0 = p
	ap = bW + u
	if uint32(bW) <= uint32(ap) {
		goto Z
	}
	bX = 0
	Fn8633(m, bX, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 576
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto r
K:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d8 == 2 {
		goto aa
	}
	k = b + 4
	d9 = m.G0
	g = d9 - 32
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(k)+100))
	F = *(*int32)(unsafe.Add(a, uint32(k)+104))
	au = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if F == au {
		goto d
	}
	if 4 < uint32(S) {
		goto ab
	}
	b2 = F
	y = F*24 + k + 4
ac:
	av = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = av
	cq = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cq
	ev = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ew
	if base.I32_wrap_i64(cq) == -1 {
		goto d
	}
	Fn9644(m, y)
	a = m.M
	if au != av {
		b2 = av
		y = y + 24
		goto ac
	}
d:
	if 4 < uint32(S) {
		goto ad
	}
	if S == 0 {
		goto s
	}
	b4 = S
	ax = b + 8
ae:
	Fn9644(m, ax)
	a = m.M
	b5 = b4 + -1
	if b5 != 0 {
		b4 = b5
		ax = ax + 24
		goto ae
	}
s:
	m.G0 = g + 32
aa:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eb == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ec = base.I32_div_u_s(ca-az, int32(72))
	if ca == az {
		goto af
	}
	q = az
	cb = ec
ag:
	Fn9357(m, q+16)
	a = m.M
	cc = q + 56
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ed == -1 {
		goto ah
	}
	Fn9358(m, cc)
	a = m.M
ah:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if ee != -1 {
		goto ai
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[28]))
	if ef < eg {
		goto aj
	}
	Fn8601(m, T)
	a = m.M
e:
	cf = cb + -1
	if cf != 0 {
		q = q + 72
		cb = cf
		goto ag
	}
af:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eh == 0 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12725(m, ei)
	a = m.M
t:
	cg = 0
	ch = 8
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		goto ak
	}
	aB = cg
	aC = ch
	aD = 0
	goto k
S:
	Fn8571(m, 8, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn10607(m, l0, d7, l2)
	a = m.M
	goto r
B:
	aG = aF
	goto C
D:
	aH = s
	goto E
F:
	aI = 0
	goto G
al:
	Fn10746(m, b+184, z)
	a = m.M
	goto J
I:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cv == 2 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == cw {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W + 1
	cx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(cx) < 5 {
		aJ = b + 8
		goto am
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = cy
am:
	t = aJ + W*24
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK == -1 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cD == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = base.I32_div_u_s(aL-Y, int32(72))
	if aL == Y {
		goto an
	}
	l = Y
	aM = cE
ao:
	Fn9357(m, l+16)
	a = m.M
	aN = l + 56
	cF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cF == -1 {
		goto ap
	}
	Fn9358(m, aN)
	a = m.M
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(l)))
	if cG != -1 {
		goto aq
	}
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[28]))
	if cH < cI {
		goto ar
	}
	Fn8601(m, H)
	a = m.M
f:
	aQ = aM + -1
	if aQ != 0 {
		l = l + 72
		aM = aQ
		goto ao
	}
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12725(m, cK)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X + cz*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto H
l:
	goto al
aq:
	Fn9645(m, l)
	a = m.M
	goto f
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aP
	if aP != 0 {
		goto f
	}
	Fn2144(m, H)
	a = m.M
	goto f
n:
	aT = I
	aU = b + 504
	goto N
P:
	aW = I
	goto Q
T:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cY == 2 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if ac == cZ {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ac + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(c0) < 5 {
		a1 = b + 260
		goto as
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a1 = c1
as:
	v = a1 + ac*24
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2 == -1 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if a3 == 0 {
		goto at
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+372))
	c6 = base.I32_div_u_s(a4-ae, int32(72))
	if a4 == ae {
		goto au
	}
	af = 0
av:
	c = ae + af*72
	Fn9357(m, c+16)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a5 == -1 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if a7 == 0 {
		goto ax
	}
	w = a6
	a8 = a7
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	switch c7 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
c:
	bb = a8 + -1
	if bb != 0 {
		w = w + 16
		a8 = bb
		goto ay
	}
ax:
	if a5 != 0 {
		Fn12726(m, a6)
		a = m.M
	}
aw:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != -1 {
		goto aB
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[28]))
	if dc < dd {
		goto aC
	}
	Fn8601(m, N)
	a = m.M
a:
	bw = af + 1
	if bw != c6 {
		af = bw
		goto av
	}
au:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if ds != 0 {
		Fn12726(m, a3)
		a = m.M
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad + c2*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ad
	goto o
m:
	Fn10746(m, b+424, A)
	a = m.M
	goto U
aA:
	K = *(*int32)(unsafe.Add(a, uint32(w+4)))
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[28]))
	if da < db {
		goto aD
	}
	Fn8601(m, K)
	a = m.M
	goto c
az:
	c8 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c8 == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	Fn12726(m, c9)
	a = m.M
	goto c
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto c
	}
	Fn2144(m, K)
	a = m.M
	goto c
aB:
	if L < 0 {
		goto aE
	}
	be = 3
aF:
	switch be {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg + -1
	if bg != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bh == 0 {
		goto aJ
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = de
	bi = bh
aK:
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if df < 1 {
		goto aL
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Fn12725(m, dg)
	a = m.M
aL:
	Fn11349(m, C+16)
	a = m.M
	bj = bi + -1
	if bj != 0 {
		C = C + 32
		bi = bj
		goto aK
	}
aJ:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dh == 0 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn12725(m, di)
	a = m.M
aM:
	if h == -1 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk + -1
	if bk != 1 {
		goto v
	}
	Fn12725(m, h)
	a = m.M
v:
	goto a
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
	goto a
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm + -1
	if bm != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bn == 0 {
		goto aN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = dm + 4
	bo = bn
aO:
	ag = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	if ag < 0 {
		goto aP
	}
	bp = 3
aQ:
	switch bp {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto aR
	case 5:
		goto aS
	case 6:
		goto aT
	default:
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br + -1
	if br != 1 {
		goto b
	}
	Fn9646(m, d)
	a = m.M
b:
	bu = bo + -1
	if bu != 0 {
		d = d + 16
		bo = bu
		goto aO
	}
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dq == 0 {
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn12725(m, dr)
	a = m.M
aU:
	if i == -1 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bv + -1
	if bv != 1 {
		goto w
	}
	Fn12725(m, i)
	a = m.M
w:
	goto a
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dk < 1 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12726(m, dl)
	a = m.M
	goto a
aG:
	if L == 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12726(m, dj)
	a = m.M
	goto a
aE:
	be = L ^ -2147483648
	goto aF
aT:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt + -1
	if bt != 1 {
		goto b
	}
	Fn9647(m, d)
	a = m.M
	goto b
aS:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do < 1 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn12725(m, dp)
	a = m.M
	goto b
aR:
	if ag == 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12725(m, dn)
	a = m.M
	goto b
aP:
	bp = ag ^ -2147483648
	goto aQ
p:
	b0 = 72
	base.MemoryCopy(m, at+u*b0, b+424, b0)
	b1 = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	ab = at
	u = b1
	goto o
q:
	bU = bz
	bV = b + 500
	goto Y
V:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG == 2 {
		goto aV
	}
	j = b + 256
	dH = m.G0
	f = dH - 32
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(j)+100))
	D = *(*int32)(unsafe.Add(a, uint32(j)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if D == ai {
		goto g
	}
	if 4 < uint32(O) {
		goto aW
	}
	bA = D
	x = D*24 + j + 4
aX:
	aj = bA + 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = co
	er = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = er
	es = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = es
	if base.I32_wrap_i64(co) == -1 {
		goto g
	}
	Fn9644(m, x)
	a = m.M
	if ai != aj {
		bA = aj
		x = x + 24
		goto aX
	}
g:
	if 4 < uint32(O) {
		goto aY
	}
	if O == 0 {
		goto x
	}
	bC = O
	al = b + 260
aZ:
	Fn9644(m, al)
	a = m.M
	bD = bC + -1
	if bD != 0 {
		bC = bD
		al = al + 24
		goto aZ
	}
x:
	m.G0 = f + 32
aV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dJ == 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dK = base.I32_div_u_s(bI-an, int32(72))
	if bI == an {
		goto a0
	}
	n = an
	bJ = dK
a1:
	Fn9357(m, n+16)
	a = m.M
	bK = n + 56
	dL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dL == -1 {
		goto a2
	}
	Fn9358(m, bK)
	a = m.M
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	if dM != -1 {
		goto a3
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[28]))
	if dN < dO {
		goto a4
	}
	Fn8601(m, P)
	a = m.M
h:
	bN = bJ + -1
	if bN != 0 {
		n = n + 72
		bJ = bN
		goto a1
	}
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dP == 0 {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn12725(m, dQ)
	a = m.M
y:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dR == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dS = base.I32_div_u_s(bO-ao, int32(72))
	if bO == ao {
		goto a5
	}
	o = ao
	bP = dS
a6:
	Fn9357(m, o+16)
	a = m.M
	bQ = o + 56
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dT == -1 {
		goto a7
	}
	Fn9358(m, bQ)
	a = m.M
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if dU != -1 {
		goto a8
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	if dV < dW {
		goto a9
	}
	Fn8601(m, Q)
	a = m.M
i:
	bT = bP + -1
	if bT != 0 {
		o = o + 72
		bP = bT
		goto a6
	}
a5:
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dX == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn12725(m, dY)
	a = m.M
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aB = dZ
	aC = ab
	aD = u
	goto k
aW:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = D
	E = dI + D*24
ba:
	ak = bB + 1
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = ak
	cp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cp
	et = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eu
	if base.I32_wrap_i64(cp) == -1 {
		goto g
	}
	Fn9644(m, f+8)
	a = m.M
	if ai != ak {
		bB = ak
		E = E + 24
		goto ba
	}
	goto g
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if bF == 0 {
		goto bb
	}
	am = bE
	bG = bF
bc:
	Fn9644(m, am)
	a = m.M
	bH = bG + -1
	if bH != 0 {
		am = am + 24
		bG = bH
		goto bc
	}
bb:
	Fn12725(m, bE)
	a = m.M
	goto x
a3:
	Fn9645(m, n)
	a = m.M
	goto h
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto h
	}
	Fn2144(m, P)
	a = m.M
	goto h
a8:
	Fn9645(m, o)
	a = m.M
	goto i
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto i
	}
	Fn2144(m, Q)
	a = m.M
	goto i
bd:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	at = d6
	goto p
Z:
	aq = 4
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bZ = bY << 1
	if uint32(ap) < uint32(bZ) {
		goto be
	}
	ar = ap
bf:
	if uint32(ar) < uint32(aq) {
		goto bg
	}
	as = ar
bh:
	Fn8635(m, p+aq, bY, d1, as, 8, 72)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d2 != 1 {
		goto bi
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ar = bZ
	goto bf
bg:
	as = aq
	goto bh
bi:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d5
	m.G0 = p + 16
	goto bd
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = F
	G = ea + F*24
bj:
	aw = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = aw
	cr = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cr
	ex = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ey
	if base.I32_wrap_i64(cr) == -1 {
		goto d
	}
	Fn9644(m, g+8)
	a = m.M
	if au != aw {
		b3 = aw
		G = G + 24
		goto bj
	}
	goto d
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b7 == 0 {
		goto bk
	}
	ay = b6
	b8 = b7
bl:
	Fn9644(m, ay)
	a = m.M
	b9 = b8 + -1
	if b9 != 0 {
		ay = ay + 24
		b8 = b9
		goto bl
	}
bk:
	Fn12725(m, b6)
	a = m.M
	goto s
ai:
	Fn9645(m, q)
	a = m.M
	goto e
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto e
	}
	Fn2144(m, T)
	a = m.M
	goto e
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ek = base.I32_div_u_s(ci-aA, int32(72))
	if ci == aA {
		goto bm
	}
	r = aA
	cj = ek
bn:
	Fn9357(m, r+16)
	a = m.M
	ck = r + 56
	el = *(*int32)(unsafe.Add(a, uint32(ck)))
	if el == -1 {
		goto bo
	}
	Fn9358(m, ck)
	a = m.M
bo:
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	if em != -1 {
		goto bp
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+4)))
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[28]))
	if en < eo {
		goto bq
	}
	Fn8601(m, U)
	a = m.M
j:
	cn = cj + -1
	if cn != 0 {
		r = r + 72
		cj = cn
		goto bn
	}
bm:
	ep = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ep == 0 {
		goto br
	}
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12725(m, eq)
	a = m.M
br:
	aB = cg
	aC = ch
	aD = 0
	goto k
bp:
	Fn9645(m, r)
	a = m.M
	goto j
bq:
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cm
	if cm != 0 {
		goto j
	}
	Fn2144(m, U)
	a = m.M
	goto j
}
func Fn10596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, n, O, o, P, Q, R, D, S, T, g, aO, p, aP, aQ int32
	var U, V, j, W, aR, X, E, aS, Y, Z, aa, aT, aU, ab, v, aV int32
	var aW, aX, aY, k, ac, ad, aZ, a0, a1, a2, a3, w, x, a4, a5, q int32
	var a6, ae, y, af, ag, F, G, h, d, r, a7, a8, ah, ai, z, aj int32
	var a9, ak, c, ba, l, H, bb, e, al, am, bc, an, bd, be, bf, ao int32
	var ap, aq, ar, I, as, at, bg, bh, bi, s, f, t, bj, bk, au int32
	var av, A, aw, ax, J, bl, K, bm, ay, B, bn, i, L, az, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, aA, aB, aC, aD, aE, aF, aG, N, bJ, aH, C, aI, u int64
	var bK, bL, bM, bN, bO, aJ, aK, aL, aM, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	_, _, _, _, _ = a6, a7, a8, bj, bk
	aN = m.G0
	b = aN - 144
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < 0 {
		goto o
	}
	O = 2
p:
	switch O {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
a:
	m.G0 = b + 144
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	bg = 0
	bK = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn8835(m, b+88, b+72)
	a = m.M
	if n != bg {
		Fn12726(m, o)
		a = m.M
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh == 0 {
		goto t
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aM
	bP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aL
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aK
	bR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aJ
	bS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bS
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
	Fn9357(m, b)
	a = m.M
	goto a
b:
	if n != 0 {
		Fn12726(m, o)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	goto a
i:
	aI = int64(-9223372036854775807 - 1)
	switch (base.B2i32(uint64(aI) < uint64(C)) - base.B2i32(-1 < C)) & 255 {
	case 0:
		u = aI
		goto b
	case 1:
		goto d
	default:
	}
	u = 0 - C
	goto b
u:
	aF = 0
	I = o
	aG = aF
	as = (int32(uint32(ai+-4)>>2) + 1) & 3
	N = aF
v:
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	aH = bJ<<(uint(N)%64) + aG
	at = as + -1
	if at != 0 {
		I = I + 4
		aG = aH
		as = at
		N = N + 32
		goto v
	}
	C = aH
	goto i
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	goto j
z:
	z = b + 96
	aj = 0
	a9 = m.G0
	ak = 48
	c = a9 - ak
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aj)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ba)
	Fn11411(m, c+36, c+47)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = bH
	m.G0 = c + ak
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	am = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	bI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bI
	bc = 0
	aA = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = am
	if bb == bc {
		goto c
	}
	if H == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an == 0 {
		goto C
	}
	m.T0[an].(func(*base.Module, int32))(m, H)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bd != 0 {
		Fn12726(m, H)
		a = m.M
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto j
D:
	ai = P << 2
	if 4294967291 <= uint32(ai+-9) {
		goto u
	}
	goto d
q:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	goto a
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = m.G0
	p = aO - 16
	m.G0 = p
	if g != 0 {
		goto F
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	B = -1
l:
	m.G0 = p + 16
	if B != -1 {
		goto k
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = aU + 88
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT
	if v == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	if aW == 2 {
		goto G
	}
	aX = 0
	aY = m.G0
	k = aY - 16
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aX
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 143
	aZ = *(*int32)(unsafe.Add(a, _consts[27]))
	if aZ != 2 {
		goto H
	}
	Fn4273(m, ad)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = ac
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if a1 == a0 {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = k + 16
G:
	a2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if aV != a2 {
		goto z
	}
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = 0
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	switch base.I32_wrap_i64(int64(uint64(A)>>32)) & 255 {
	default:
	case 1:
		u = av
		goto b
	case 2:
		goto I
	}
	P = base.I32_wrap_i64(A)
	if P != 0 {
		goto D
	}
	C = 0
	goto i
o:
	O = n ^ -2147483648
	goto p
I:
	Q = base.I32_wrap_i64(A)
	if Q == 0 {
		u = av
		goto b
	}
	R = Q << 2
	if uint32(R+-9) < 4294967291 {
		goto d
	}
	aw = 0
	D = o
	ax = aw
	S = (int32(uint32(R+-4)>>2) + 1) & 3
	J = aw
J:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	K = bl<<(uint(J)%64) + ax
	T = S + -1
	if T != 0 {
		D = D + 4
		ax = K
		S = T
		J = J + 32
		goto J
	}
	if 0 <= K {
		u = K
		goto b
	}
	goto d
F:
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	U = aQ & 16777216
	if U != 0 {
		j = g
		goto n
	}
	V = Fn507(m, g)
	a = m.M
	if V != 0 {
		j = V
		goto n
	}
	B = -1
	goto l
n:
	W = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(W) {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_s(aR * (1 - W&3))
	Y = 0
L:
	if U != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	bm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if Y != 0 {
		goto M
	}
	ay = bm
N:
	B = ay
	goto l
K:
	X = 8
	E = 1
	aS = Fn1664(m, j, p+X, X, E, E, E)
	a = m.M
	Y = int32(uint32(aS) >> 31)
	goto L
M:
	ay = -1
	goto N
H:
	Fn11406(m, k+4)
	a = m.M
	goto m
E:
	if 1024 < uint64(i) {
		goto O
	}
	h = base.I32_wrap_i64(i)<<4 + 20252432
e:
	if h == 0 {
		goto y
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 1073741824 {
		goto P
	}
	a7 = 0
	bo = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ah = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bD
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
O:
	if 1073741823 < uint64(i) {
		goto Q
	}
	a3 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	if x == a3 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99]))) = a5 + -1
	Fn2197(m, x)
	a = m.M
	y = x
S:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = base.I32_wrap_i64(i)
	af = 8
	*(*int32)(unsafe.Add(a, uint32(y+af))) = af
	h = y
	goto e
Q:
	if uint64(i) < 1152921504606846976 {
		goto T
	}
	ag = 3
U:
	F = Fn1646(m, ag)
	a = m.M
	if F != 0 {
		goto V
	}
	h = 0
	goto e
R:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		a6 = Fn4137(m)
		a = m.M
		h = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	ae = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ae + 1
W:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	y = q
	goto S
V:
	L = i
	G = F + 12
X:
	*(*int32)(unsafe.Add(a, uint32(G))) = base.I32_wrap_i64(L) & 1073741823
	az = int64(uint64(L) >> 30)
	if az != 0 {
		L = az
		G = G + 4
		goto X
	}
	h = F
	goto e
T:
	ag = 2
	goto U
P:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	a8 = 0
	bt = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	if r == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
	goto g
B:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(be < bf) {
		Fn8601(m, l)
		a = m.M
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
	goto c
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto Y
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 1073741824 {
		goto Z
	}
	bj = 0
	bT = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	au = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = b8
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	bk = 0
	bY = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	if t == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
	goto h
}
func Fn10689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, b, aM, aa, ab, aN, aO, aP, v, Q, aQ, ac, aR, R, F, ad int32
	var ae, S, af, aS, q, ag, aT, ah, T, ai, aj, ak, aU, aV, al, aW int32
	var aX, aY, r, aZ, G, a0, a1, am, H, a2, a3, a4, a5, y, an, ao int32
	var a6, a7, a8, a9, I, ap, ba, aq, c, bb, z, J, ar, K, bc, as int32
	var at, au, s, A, av, bd, be, bf, bg, aw, bh, B, ax, bi, ay, az int32
	var aA, aB, bj, C, U, bk, w, bl, L, V, aC, D, d, N, W, aD int32
	var aE, bm, bn, bo, aF, aG, x, bp, O, X, e, P, Y int32
	var bq, aH, o, f, g, h, i, j, k, l, t, n, p, u, aI, Z int64
	var aJ, E, br, aK, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	aL = m.G0
	b = aL - 128
	m.G0 = b
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if aa == 2 {
		goto n
	}
	ab = aa
o:
	if ab&1 == 0 {
		goto p
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if aN&255 == 0 {
		goto q
	}
p:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((aO+-1)&255) {
		goto r
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aP)
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if Q == 0 {
		goto b
	}
	Fn10724(m, b+40, l2, l3)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aQ != -1 {
		goto s
	}
	Fn10596(m, b, b+48)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != -1 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if aR == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bq = *(*int64)(unsafe.Add(a, uint32(v)+40))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = bq ^ aH
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	t = (o<<(uint(f)%64) | o&g<<(uint(h)%64) | (o&i<<(uint(j)%64) | o&k<<(uint(l)%64)) | (int64(uint64(o)>>(uint(l)%64))&k | int64(uint64(o)>>(uint(j)%64))&i | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))))) * -6364136223846793006
	n = t<<(uint(f)%64) | t&g<<(uint(h)%64) | (t&i<<(uint(j)%64) | t&k<<(uint(l)%64)) | (int64(uint64(t)>>(uint(l)%64))&k | int64(uint64(t)>>(uint(j)%64))&i | (int64(uint64(t)>>(uint(h)%64))&g | int64(uint64(t)>>(uint(f)%64)))) ^ o*3278503208170049880
	p = *(*int64)(unsafe.Add(a, uint32(v)+32))
	u = (n<<(uint(f)%64) | n&g<<(uint(h)%64) | (n&i<<(uint(j)%64) | n&k<<(uint(l)%64)) | (int64(uint64(n)>>(uint(l)%64))&k | int64(uint64(n)>>(uint(j)%64))&i | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))))) * (p ^ -1)
	aI = base.I64_rotl(u<<(uint(f)%64)|u&g<<(uint(h)%64)|(u&i<<(uint(j)%64)|u&k<<(uint(l)%64))|(int64(uint64(u)>>(uint(l)%64))&k|int64(uint64(u)>>(uint(j)%64))&i|(int64(uint64(u)>>(uint(h)%64))&g|int64(uint64(u)>>(uint(f)%64))))^n*(p<<(uint(f)%64)|p&g<<(uint(h)%64)|(p&i<<(uint(j)%64)|p&k<<(uint(l)%64))|(int64(uint64(p)>>(uint(l)%64))&k|int64(uint64(p)>>(uint(j)%64))&i|(int64(uint64(p)>>(uint(h)%64))&g|int64(uint64(p)>>(uint(f)%64))))), n)
	F = R & base.I32_wrap_i64(aI)
	ad = 0
u:
	Z = *(*int64)(unsafe.Add(a, uint32(Q+F)))
	aJ = Z ^ int64(uint64(aI)>>25)&127*72340172838076673
	E = (aJ ^ -1) & (aJ + -72340172838076673) & -9187201950435737472
v:
	if E == 0 {
		goto w
	}
	ae = Q - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(E)))>>3)+F)&R<<4
	br = *(*int64)(unsafe.Add(a, uint32(ae+-16)))
	if aH != br {
		E = (E + -1) & E
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(ae+-8)))
	af = *(*int32)(unsafe.Add(a, uint32(v)+120))
	if uint32(S) < uint32(af) {
		goto x
	}
	aS = m.G0
	q = aS - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aK | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aK | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19575940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 128
	return
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != 0 {
		goto B
	}
	X = 1
d:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto z
	}
	if l3 == 0 {
		Y = 1
		goto e
	}
	P = Fn12723(m, l3)
	a = m.M
	if P == 0 {
		goto y
	}
	if l3 == 0 {
		Y = P
		goto e
	}
	base.MemoryCopy(m, P, l2, l3)
	Y = P
e:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
n:
	ab = aM
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	if G != 0 {
		goto C
	}
	s = b + 8
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
D:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+28)))
	if bd == 3 {
		goto E
	}
	be = Fn8991(m, s)
	a = m.M
	aw = be
F:
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	B = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ax + 1
G:
	bi = Fn4118(m, B, A)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto h
	}
	Fn2144(m, B)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto i
	}
	Fn2144(m, A)
	a = m.M
i:
	if bi != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bE = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bL
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bj
	goto a
I:
	Fn8570(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto a
b:
	if -1 < l3 {
		goto K
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aV, 16907809)
	a = m.M
	r = aU
c:
	if r == 0 {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = Fn862(m, aZ, r)
	a = m.M
	if G == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	as = 0
	goto f
s:
	Fn9637(m, b+40)
	a = m.M
	goto b
x:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+116))
	ah = aT + S<<2
	T = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741824 <= ai {
		ak = T
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aj == 0 {
		goto b
	}
	ak = aj
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	goto a
w:
	if Z&(Z<<1)&-9187201950435737472 != 0 {
		goto b
	}
	ag = ad + 8
	F = (F + ag) & R
	ad = ag
	goto u
K:
	if l2 != 0 {
		al = 0
		aW = Fn3050(m, l2, l3, 1, al, al)
		a = m.M
		r = aW
		goto c
	}
	if l3 == 0 {
		r = 20275416
		goto c
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aY, 16907861)
	a = m.M
	r = aX
	goto c
L:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	am = a1 + 88
	H = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if H == 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a3 == 2 {
		goto O
	}
	a4 = 0
	a5 = m.G0
	y = a5 - 16
	m.G0 = y
	an = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a4
	ao = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b + 127
	a6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a6 != 2 {
		goto P
	}
	Fn4273(m, ao)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = an
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if a8 == a7 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = y + 16
O:
	a9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if a2 == a9 {
		goto I
	}
	I = b + 88
	ap = 0
	ba = m.G0
	aq = 48
	c = ba - aq
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ap)
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bb)
	Fn11411(m, c+36, c+47)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = bv
	m.G0 = c + aq
Q:
	K = b + 88
	bw = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	as = 1
	goto f
N:
	z = b + 88
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, y+4)
	a = m.M
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ar)
	goto Q
H:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != 0 {
		goto S
	}
	V = 1
k:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483613
	D = b + 40
	d = Fn12722(m, 72)
	a = m.M
	if d == aC {
		goto T
	}
	if l3 == 0 {
		W = 1
		goto l
	}
	N = Fn12722(m, l3)
	a = m.M
	if N == 0 {
		goto U
	}
	if l3 == 0 {
		W = N
		goto l
	}
	base.MemoryCopy(m, N, l2, l3)
	W = N
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	bM = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if bk == 0 {
		goto a
	}
	if U == 0 {
		goto V
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE == 0 {
		goto W
	}
	m.T0[aE].(func(*base.Module, int32))(m, U)
	a = m.M
W:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bm == 0 {
		goto a
	}
	Fn12726(m, U)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
m:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bf != 1 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bg != 0 {
		goto m
	}
	aw = b + 32
	goto F
X:
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn12723(m, w)
	a = m.M
	if L == 0 {
		goto X
	}
	if w == 0 {
		V = L
		goto k
	}
	base.MemoryCopy(m, L, bl, w)
	V = L
	goto k
U:
	Fn8633(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(bn < bo) {
		Fn8601(m, C)
		a = m.M
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
B:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = Fn12723(m, x)
	a = m.M
	if O == 0 {
		goto A
	}
	if x == 0 {
		X = O
		goto d
	}
	base.MemoryCopy(m, O, bp, x)
	X = O
	goto d
}
func Fn10716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cD, b, aN, aO, ac, w, cE, aP, aQ, aR, D, f, cF, cG, ad, cH int32
	var cI, cJ, aS, x, aT, ae, cK, cL, cM, cN, cO, aU, af, cP, n, aV int32
	var aW, cQ, cR, L, cS, cT, aX, aY, aZ, cU, cV, cW, ag, cX, cY, cZ int32
	var c0, a0, c1, c2, c3, c4, a1, N, c5, c6, c7, a2, a3, a4, a5, a6 int32
	var ah, a7, a8, O, a9, E, F, ai, y, c8, c9, aj, da, db, dc, ba int32
	var z, bb, ak, dd, de, df, dg, bc, bd, al, dh, am, c, be, bf, bg int32
	var A, bh, di, dj, dk, P, dl, dm, bi, bj, bk, Q, R, dn, do, bl int32
	var bm, bn, bo, bp, i, bq, dp, G, br, dq, dr, bs, ds, dt, bt, du int32
	var dv, dw, bu, bv, j, bw, dx, e, bx, an, by, bz, bA, dy, dz, dA int32
	var bB, bC, bD, dB, dC, bE, bF, dD, dE, dF, ao, dG, dH, dI, dJ, bG int32
	var dK, dL, dM, dN, bH, bI, dO, dP, dQ, dR, k, dS, g, S, H, ap int32
	var bJ, B, aq, dT, bK, I, ar, bL, as, bM, bN, bO, at, bP, bQ, dU int32
	var bR, au, dV, o, bS, bT, dW, dX, T, dY, dZ, bU, bV, bW, d0, d1 int32
	var d2, bX, av, d3, p, bY, bZ, d4, d5, U, d6, d7, b0, b1, b2, d8 int32
	var d9, ea, b3, b4, V, b5, eb, q, aw, b6, ax, b7, ec, b8, ay, az int32
	var ed, ee, ef, eg, eh, aA, b9, ca, r, ei, d, ej, cb, s, ek, W int32
	var aB, t, el, X, aC, Y, em, en, cc, eo, l, ep, h, Z, J, aD int32
	var cd, C, aE, eq, ce, K, aF, cf, aG, cg, ch, ci, aH, cj, ck, er int32
	var cl, aI, es, u, cm, cn, et, eu, aa, ev, ew, co, cp, cq, ex, ey int32
	var cr, cs, ez, ct, aJ, eA, v, cu, cv, eB, eC, ab, eD, eE, cw, cx int32
	var cy, eF, eG, aK, aL, aM int32
	var cz, eH, eI, cA, eJ, eK, cB, eL, eM, cC, eN, eO int64
	_ = cE
	cD = m.G0
	b = cD - 576
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN == 2 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, b+12, l1+8, int32(92))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	w = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	cE = base.B2i32(4 < uint32(w))
	if 4 < uint32(w) {
		goto E
	}
	aP = w
F:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	if 4 < uint32(w) {
		goto G
	}
	aQ = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	if 4 < uint32(w) {
		goto I
	}
	aR = aO
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	D = b + 144
	f = b + 116
K:
	Fn10746(m, b+256, f)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cF == -2 {
		goto L
	}
	base.MemoryCopy(m, b+184, b+256, int32(72))
M:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cW == -2 {
		goto N
	}
	ag = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cX == ag {
		a0 = ag
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c0 = base.I32_div_u_s(cY-cZ, int32(72))
	a0 = c0
O:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c1 == 0 {
		a1 = ag
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c4 = base.I32_div_u_s(c2-c3, int32(72))
	a1 = c4
P:
	N = a1 + a0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c5 == 2 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c6 == c7 {
		goto n
	}
	a2 = b + 256
	a3 = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if 29826161 <= uint32(N) {
		goto R
	}
	a4 = 3
	if uint32(a4) < uint32(N) {
		goto S
	}
	a5 = a4
T:
	a6 = a5 + 1
	ah = a6 * 72
	if ah == 0 {
		a8 = 0
		O = 8
		goto U
	}
	a7 = Fn12723(m, ah)
	a = m.M
	if a7 == 0 {
		goto V
	}
	a8 = a6
	O = a7
U:
	base.MemoryCopy(m, O, b+184, int32(72))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	base.MemoryCopy(m, b+256, b+4, int32(168))
	E = b + 396
	F = b + 368
	ai = O
	y = a9
o:
	Fn10746(m, b+504, F)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if c8 == -2 {
		goto W
	}
	base.MemoryCopy(m, b+424, b+504, int32(72))
X:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dE == -2 {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y != dF {
		aA = ai
		goto p
	}
	ao = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dG == ao {
		bG = ao
		goto Z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dJ = base.I32_div_u_s(dH-dI, int32(72))
	bG = dJ
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if dK == 0 {
		bH = ao
		goto aa
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dN = base.I32_div_u_s(dL-dM, int32(72))
	bH = dN
aa:
	bI = bH + bG
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dO == 2 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dP == dQ {
		goto q
	}
	b3 = b + 504
	b4 = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	V = b + 172
	b5 = bI + 1
	eb = m.G0
	q = eb - 16
	m.G0 = q
	aw = b5 + y
	if uint32(b5) <= uint32(aw) {
		goto ac
	}
	b6 = 0
	Fn8633(m, b6, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 576
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto r
N:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eo == 2 {
		goto ad
	}
	l = b + 4
	ep = m.G0
	h = ep - 32
	m.G0 = h
	Z = *(*int32)(unsafe.Add(a, uint32(l)+100))
	J = *(*int32)(unsafe.Add(a, uint32(l)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if J == aD {
		goto d
	}
	if 4 < uint32(Z) {
		goto ae
	}
	cd = J
	C = J*24 + l + 4
af:
	aE = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = aE
	cB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cB
	eL = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eM
	if base.I32_wrap_i64(cB) == -1 {
		goto d
	}
	Fn9644(m, C)
	a = m.M
	if aD != aE {
		cd = aE
		C = C + 24
		goto af
	}
d:
	if 4 < uint32(Z) {
		goto ag
	}
	if Z == 0 {
		goto s
	}
	cf = Z
	aG = b + 8
ah:
	Fn9644(m, aG)
	a = m.M
	cg = cf + -1
	if cg != 0 {
		cf = cg
		aG = aG + 24
		goto ah
	}
s:
	m.G0 = h + 32
ad:
	er = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if er == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	es = base.I32_div_u_s(cl-aI, int32(72))
	if cl == aI {
		goto ai
	}
	u = aI
	cm = es
aj:
	Fn9357(m, u+16)
	a = m.M
	cn = u + 56
	et = *(*int32)(unsafe.Add(a, uint32(cn)))
	if et == -1 {
		goto ak
	}
	Fn9358(m, cn)
	a = m.M
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if eu != -1 {
		goto al
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[28]))
	if ev < ew {
		goto am
	}
	Fn8601(m, aa)
	a = m.M
e:
	cq = cm + -1
	if cq != 0 {
		u = u + 72
		cm = cq
		goto aj
	}
ai:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex == 0 {
		goto t
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn12725(m, ey)
	a = m.M
t:
	cr = 0
	cs = 8
	ez = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ez != 0 {
		goto an
	}
	aK = cr
	aL = cs
	aM = 0
	goto k
V:
	Fn8571(m, 8, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ei = m.G0
	d = ei - 80
	m.G0 = d
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if ej == -1 {
		goto ao
	}
	Fn9666(m, d, r)
	a = m.M
	Fn10723(m, l0, d, l2, l3)
	a = m.M
ap:
	m.G0 = d + 80
	goto r
E:
	aP = aO
	goto F
G:
	aQ = w
	goto H
I:
	aR = 0
	goto J
aq:
	Fn10746(m, b+184, D)
	a = m.M
	goto M
L:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cG == 2 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == cH {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(cI) < 5 {
		aS = b + 8
		goto ar
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = cJ
ar:
	x = aS + ad*24
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT == -1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cO == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = base.I32_div_u_s(aU-af, int32(72))
	if aU == af {
		goto as
	}
	n = af
	aV = cP
at:
	Fn9357(m, n+16)
	a = m.M
	aW = n + 56
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cQ == -1 {
		goto au
	}
	Fn9358(m, aW)
	a = m.M
au:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if cR != -1 {
		goto av
	}
	L = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[28]))
	if cS < cT {
		goto aw
	}
	Fn8601(m, L)
	a = m.M
f:
	aZ = aV + -1
	if aZ != 0 {
		n = n + 72
		aV = aZ
		goto at
	}
as:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cU == 0 {
		goto u
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn12725(m, cV)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae + cK*72
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	goto K
l:
	goto aq
av:
	Fn9645(m, n)
	a = m.M
	goto f
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	if aY != 0 {
		goto f
	}
	Fn2144(m, L)
	a = m.M
	goto f
n:
	a2 = b + 504
	a3 = N
	goto Q
S:
	a5 = N
	goto T
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c9 == 2 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	da = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aj == da {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aj + 1
	db = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(db) < 5 {
		ba = b + 260
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ba = dc
ax:
	z = ba + aj*24
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if bb == -1 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bc == 0 {
		goto ay
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	al = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dh = base.I32_div_u_s(bd-al, int32(72))
	if bd == al {
		goto az
	}
	am = 0
aA:
	c = al + am*72
	Fn9357(m, c+16)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if be == -1 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bg == 0 {
		goto aC
	}
	A = bf
	bh = bg
aD:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	switch di {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
c:
	bk = bh + -1
	if bk != 0 {
		A = A + 16
		bh = bk
		goto aD
	}
aC:
	if be != 0 {
		Fn12726(m, bf)
		a = m.M
	}
aB:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != -1 {
		goto aG
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[28]))
	if dn < do {
		goto aH
	}
	Fn8601(m, R)
	a = m.M
a:
	bF = am + 1
	if bF != dh {
		am = bF
		goto aA
	}
az:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if dD != 0 {
		Fn12726(m, bc)
		a = m.M
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ak + dd*72
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ak
	goto o
m:
	Fn10746(m, b+424, E)
	a = m.M
	goto X
aF:
	P = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[28]))
	if dl < dm {
		goto aI
	}
	Fn8601(m, P)
	a = m.M
	goto c
aE:
	dj = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dj == 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(A+8)))
	Fn12726(m, dk)
	a = m.M
	goto c
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto c
	}
	Fn2144(m, P)
	a = m.M
	goto c
aG:
	if Q < 0 {
		goto aJ
	}
	bn = 3
aK:
	switch bn {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto aL
	case 5:
		goto aM
	case 6:
		goto aN
	default:
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp + -1
	if bp != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bq == 0 {
		goto aO
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = dp
	br = bq
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if dq < 1 {
		goto aQ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G+4)))
	Fn12725(m, dr)
	a = m.M
aQ:
	Fn11349(m, G+16)
	a = m.M
	bs = br + -1
	if bs != 0 {
		G = G + 32
		br = bs
		goto aP
	}
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ds == 0 {
		goto aR
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn12725(m, dt)
	a = m.M
aR:
	if i == -1 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bt + -1
	if bt != 1 {
		goto v
	}
	Fn12725(m, i)
	a = m.M
v:
	goto a
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto a
	}
	Fn2144(m, R)
	a = m.M
	goto a
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv + -1
	if bv != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bw == 0 {
		goto aS
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = dx + 4
	bx = bw
aT:
	an = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	if an < 0 {
		goto aU
	}
	by = 3
aV:
	switch by {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + -1
	if bA != 1 {
		goto b
	}
	Fn9646(m, e)
	a = m.M
b:
	bD = bx + -1
	if bD != 0 {
		e = e + 16
		bx = bD
		goto aT
	}
aS:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dB == 0 {
		goto aZ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn12725(m, dC)
	a = m.M
aZ:
	if j == -1 {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bE + -1
	if bE != 1 {
		goto w
	}
	Fn12725(m, j)
	a = m.M
w:
	goto a
aM:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dv < 1 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12726(m, dw)
	a = m.M
	goto a
aL:
	if Q == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12726(m, du)
	a = m.M
	goto a
aJ:
	bn = Q ^ -2147483648
	goto aK
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC + -1
	if bC != 1 {
		goto b
	}
	Fn9647(m, e)
	a = m.M
	goto b
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	if dz < 1 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn12725(m, dA)
	a = m.M
	goto b
aW:
	if an == 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12725(m, dy)
	a = m.M
	goto b
aU:
	by = an ^ -2147483648
	goto aV
p:
	b9 = 72
	base.MemoryCopy(m, aA+y*b9, b+424, b9)
	ca = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ca
	ai = aA
	y = ca
	goto o
q:
	b3 = b + 500
	b4 = bI
	goto ab
Y:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dR == 2 {
		goto a0
	}
	k = b + 256
	dS = m.G0
	g = dS - 32
	m.G0 = g
	S = *(*int32)(unsafe.Add(a, uint32(k)+100))
	H = *(*int32)(unsafe.Add(a, uint32(k)+104))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if H == ap {
		goto g
	}
	if 4 < uint32(S) {
		goto a1
	}
	bJ = H
	B = H*24 + k + 4
a2:
	aq = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = aq
	cz = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cz
	eH = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eI
	if base.I32_wrap_i64(cz) == -1 {
		goto g
	}
	Fn9644(m, B)
	a = m.M
	if ap != aq {
		bJ = aq
		B = B + 24
		goto a2
	}
g:
	if 4 < uint32(S) {
		goto a3
	}
	if S == 0 {
		goto x
	}
	bL = S
	as = b + 260
a4:
	Fn9644(m, as)
	a = m.M
	bM = bL + -1
	if bM != 0 {
		bL = bM
		as = as + 24
		goto a4
	}
x:
	m.G0 = g + 32
a0:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dU == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	au = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dV = base.I32_div_u_s(bR-au, int32(72))
	if bR == au {
		goto a5
	}
	o = au
	bS = dV
a6:
	Fn9357(m, o+16)
	a = m.M
	bT = o + 56
	dW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dW == -1 {
		goto a7
	}
	Fn9358(m, bT)
	a = m.M
a7:
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX != -1 {
		goto a8
	}
	T = *(*int32)(unsafe.Add(a, uint32(o+4)))
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[28]))
	if dY < dZ {
		goto a9
	}
	Fn8601(m, T)
	a = m.M
h:
	bW = bS + -1
	if bW != 0 {
		o = o + 72
		bS = bW
		goto a6
	}
a5:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if d0 == 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn12725(m, d1)
	a = m.M
y:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if d2 == 0 {
		goto z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = base.I32_div_u_s(bX-av, int32(72))
	if bX == av {
		goto ba
	}
	p = av
	bY = d3
bb:
	Fn9357(m, p+16)
	a = m.M
	bZ = p + 56
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if d4 == -1 {
		goto bc
	}
	Fn9358(m, bZ)
	a = m.M
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 != -1 {
		goto bd
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if d6 < d7 {
		goto be
	}
	Fn8601(m, U)
	a = m.M
i:
	b2 = bY + -1
	if b2 != 0 {
		p = p + 72
		bY = b2
		goto bb
	}
ba:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if d8 == 0 {
		goto z
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn12725(m, d9)
	a = m.M
z:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aK = ea
	aL = ai
	aM = y
	goto k
a1:
	dT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bK = H
	I = dT + H*24
bf:
	ar = bK + 1
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = ar
	cA = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cA
	eJ = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eK
	if base.I32_wrap_i64(cA) == -1 {
		goto g
	}
	Fn9644(m, g+8)
	a = m.M
	if ap != ar {
		bK = ar
		I = I + 24
		goto bf
	}
	goto g
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if bO == 0 {
		goto bg
	}
	at = bN
	bP = bO
bh:
	Fn9644(m, at)
	a = m.M
	bQ = bP + -1
	if bQ != 0 {
		at = at + 24
		bP = bQ
		goto bh
	}
bg:
	Fn12725(m, bN)
	a = m.M
	goto x
a8:
	Fn9645(m, o)
	a = m.M
	goto h
a9:
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto h
	}
	Fn2144(m, T)
	a = m.M
	goto h
bd:
	Fn9645(m, p)
	a = m.M
	goto i
be:
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto i
	}
	Fn2144(m, U)
	a = m.M
	goto i
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aA = eh
	goto p
ac:
	ax = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b8 = b7 << 1
	if uint32(aw) < uint32(b8) {
		goto bj
	}
	ay = aw
bk:
	if uint32(ay) < uint32(ax) {
		goto bl
	}
	az = ay
bm:
	Fn8635(m, q+ax, b7, ec, az, 8, 72)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ed != 1 {
		goto bn
	}
	ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ay = b8
	goto bk
bl:
	az = ax
	goto bm
bn:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = az
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eg
	m.G0 = q + 16
	goto bi
bo:
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cb = 1
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == 0 {
		aB = cb
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = Fn12722(m, s)
	a = m.M
	if W == 0 {
		goto bq
	}
	if s == 0 {
		aB = W
		goto A
	}
	base.MemoryCopy(m, W, ek, s)
	aB = W
A:
	t = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if t == 0 {
		aC = cb
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(r)+20))
	X = Fn12722(m, t)
	a = m.M
	if X == 0 {
		goto bp
	}
	if t == 0 {
		aC = X
		goto B
	}
	base.MemoryCopy(m, X, el, t)
	aC = X
B:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if Y == 0 {
		goto C
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[28]))
	if en <= em {
		goto bo
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = -2147483588
	Fn10723(m, l0, d+40, l2, l3)
	a = m.M
	goto ap
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = J
	K = eq + J*24
br:
	aF = ce + 1
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = aF
	cC = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cC
	eN = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eO
	if base.I32_wrap_i64(cC) == -1 {
		goto d
	}
	Fn9644(m, h+8)
	a = m.M
	if aD != aF {
		ce = aF
		K = K + 24
		goto br
	}
	goto d
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ci == 0 {
		goto bs
	}
	aH = ch
	cj = ci
bt:
	Fn9644(m, aH)
	a = m.M
	ck = cj + -1
	if ck != 0 {
		aH = aH + 24
		cj = ck
		goto bt
	}
bs:
	Fn12725(m, ch)
	a = m.M
	goto s
al:
	Fn9645(m, u)
	a = m.M
	goto e
am:
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto e
	}
	Fn2144(m, aa)
	a = m.M
	goto e
an:
	ct = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eA = base.I32_div_u_s(ct-aJ, int32(72))
	if ct == aJ {
		goto bu
	}
	v = aJ
	cu = eA
bv:
	Fn9357(m, v+16)
	a = m.M
	cv = v + 56
	eB = *(*int32)(unsafe.Add(a, uint32(cv)))
	if eB == -1 {
		goto bw
	}
	Fn9358(m, cv)
	a = m.M
bw:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if eC != -1 {
		goto bx
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	if eD < eE {
		goto by
	}
	Fn8601(m, ab)
	a = m.M
j:
	cy = cu + -1
	if cy != 0 {
		v = v + 72
		cu = cy
		goto bv
	}
bu:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if eF == 0 {
		goto bz
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn12725(m, eG)
	a = m.M
bz:
	aK = cr
	aL = cs
	aM = 0
	goto k
bx:
	Fn9645(m, v)
	a = m.M
	goto j
by:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cw {
		goto j
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx
	if cx != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
	goto j
}
func Fn10982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, b, z, aY, aZ, a0, a1, p, A, T, a2, U, V, W, X, Y int32
	var Z, a3, B, C, aa, ab, ac, a4, a5, a6, a7, ad, ae, a8, af, ag int32
	var a9, ba, bb, bc, bd, D, be, d, bf, bg, ah, bh, l, bi, ai, E int32
	var bj, bk, aj, bl, ak, F, bm, bn, al, bo, bp, bq, n, G, c, br int32
	var bs, am, f, bt, bu, an, H, q, I, J, ao, ap, aq, K, ar, bv int32
	var as, L, N, bw, bx, at, g, by, bz, au, O, av, aw, r, P, bA int32
	var ax, ay, bB, bC, az, aA, s, t, aB, aC, aD, aE, bD, Q, aF, bE int32
	var aG, bF, bG, aH, bH, bI, bJ, e, bK, bL, aI, bM, bN, aJ, aK, aL int32
	var u, aM, bO, bP, aN, bQ, h, bR, i, v, w, aO, aP, aQ, aR, bS int32
	var R, aS, bT, bU, bV, bW, x, o, j, bX, bY, aT, y, aU, aV, bZ int32
	var k, b0, b1, aW, b2, b3 int32
	var b4, b5, b6, b7, b8, S, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck int64
	_, _ = a2, b2
	aX = m.G0
	b = aX - 544
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[28]))
	if z <= -1 {
		goto u
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = z + 1
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aZ == aY {
		goto v
	}
	a0 = 0
	a1 = m.G0
	p = a1 - 16
	m.G0 = p
	A = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if A == 1 {
		goto w
	}
	T = A
x:
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(T)
	if A != 1 {
		goto d
	}
	a2 = 0
	U = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(U)
	if U == V {
		goto y
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	if X == W {
		goto z
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	a3 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[52])) = Y
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(Y)
	B = W
A:
	C = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	if ab != 0 {
		goto o
	}
	Fn2144(m, C)
	a = m.M
o:
	ac = B + 4
	if X<<2 != ac {
		B = ac
		goto A
	}
	if a3 == 0 {
		goto d
	}
	Fn12725(m, Z)
	a = m.M
d:
	m.G0 = p + 16
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn8609(m, b+320, 19596980, l1, l2, b+24, 2)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if b4 != 1 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	x = a7
	o = a6
	j = a5
e:
	if x != 1 {
		goto C
	}
	if o != 0 {
		goto D
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = bY + 88
	y = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = j
	if y == bX {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
a:
	aW = 0
E:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = b3 + -1
	m.G0 = b + 544
	return aW
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(ai)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+310)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+294)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(ai)
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 320
	Fn10267(m, b+464, bi+8, b+20, b+280)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bk == -1 {
		goto F
	}
	aj = 8
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9805(m, b+aj, bl+aj)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < F {
		goto G
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bn, 16907809)
	a = m.M
	n = bm
f:
	if n == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = -1
	G = 0
	Fn10243(m, b+80, n, G, b+464, b+504, G, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+308))
	w = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if w == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	if v == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bS == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if R == 0 {
		goto i
	}
	aS = R << 3
	if aS+R != -17 {
		bT = *(*int32)(unsafe.Add(a, uint32(b)+328))
		Fn12726(m, bT-aS+-8)
		a = m.M
	}
i:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = bW
	o = bV
	j = bU
	goto e
p:
	ah = 20504216
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if bh == 3 {
		l = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 20504216
	Fn9434(m, 20504220, b+320)
	a = m.M
	l = ah
	goto b
I:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bg)
	goto p
J:
	be = m.G0
	d = be - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19759420
	bf = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bd = m.G0
	D = bd - 16
	m.G0 = D
	if z != -1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, D+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	T = a0
	goto x
z:
	a4 = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(a4)
	goto d
y:
	Fn10203(m, p+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ae == 0 {
		goto I
	}
	Fn8690(m, b+320, ae)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if a8 != 0 {
		goto L
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(af)
	if af == 0 {
		goto p
	}
	ag = 20504248
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if a9 == 3 {
		l = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 20504248
	Fn9434(m, 20504252, b+320)
	a = m.M
	l = ag
	goto b
L:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b8
	Fn8641(m, b+40, 19594788, 19, b+176)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = bc
	o = bb
	j = ba
	goto e
K:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bR = m.G0
	i = bR - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579831
	Fn11408(m, b+512)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bQ = m.G0
	h = bQ - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 19579831
	Fn11408(m, b+512)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16963262, h+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+468))
	br = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if br == 3 {
		an = 20514768
		goto P
	}
	bs = m.G0
	am = 16
	f = bs - am
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Fn8573(m, b+504, 20514728, 4600, 19579831, 12, f+4)
	a = m.M
	m.G0 = f + am
	bt = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if bt != 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+508))
	an = bu
P:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(an)))
	if H == q {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto Q
	}
	J = H
R:
	if J != q {
		goto S
	}
	N = 1
r:
	if N != 0 {
		goto q
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if bw == 3 {
		au = 20514768
		goto T
	}
	bx = m.G0
	at = 16
	g = bx - at
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn8573(m, b+504, 20514728, 4600, 19579831, 12, g+4)
	a = m.M
	m.G0 = g + at
	by = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if by != 0 {
		goto N
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+508))
	au = bz
T:
	O = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
V:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	if P < bA {
		goto W
	}
	Fn8601(m, c)
	a = m.M
	goto c
G:
	if ak != 0 {
		al = 0
		bo = Fn3050(m, ak, F, 1, al, al)
		a = m.M
		n = bo
		goto f
	}
	if F == 0 {
		n = 20275416
		goto f
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bq, 16907861)
	a = m.M
	n = bp
	goto f
q:
	Fn10491(m, b+176, c+8)
	a = m.M
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	if bB < bC {
		goto X
	}
	Fn8601(m, c)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	t = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if t == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto k
	}
	Fn2144(m, t)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto l
	}
	Fn2144(m, s)
	a = m.M
l:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bD == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if Q == 0 {
		goto s
	}
	aF = Q << 3
	if aF+Q != -17 {
		bE = *(*int32)(unsafe.Add(a, uint32(b)+328))
		Fn12726(m, bE-aF+-8)
		a = m.M
	}
s:
	base.MemoryCopy(m, b+72, b+176, int32(104))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG == 2 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aG
	cd = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	Fn8599(m, b+176, 20217688, l0)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bG != 0 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	base.MemoryCopy(m, aH+8, b+320, int32(104))
	aW = aH
	goto E
m:
	N = L
	goto r
Q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if aq < 1 {
		L = ap
		goto m
	}
	K = I + 16
	ar = aq
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if bv == q {
		goto aa
	}
	as = ar + -1
	if as == 0 {
		L = ap
		goto m
	}
	K = K + 4
	ar = as
	goto Z
ab:
	L = base.B2i32(q == 20217688)
	goto m
S:
	ao = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if ao != 0 {
		J = ao
		goto R
	}
	goto ab
aa:
	N = 1
	goto r
W:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
X:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
	goto j
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	e = b + 320
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bK == 0 {
		goto ac
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn12725(m, bL)
	a = m.M
ac:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if uint32(aI) < 2 {
		goto n
	}
	switch aI + -2 {
	default:
	case 1:
		goto ad
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	x = bJ
	o = bI
	j = bH
	goto e
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if aJ == -1 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+96))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aL == 0 {
		goto af
	}
	u = aK + 20
	aM = aL
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	if bO == 0 {
		goto ah
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn12725(m, bP)
	a = m.M
ah:
	aN = aM + -1
	if aN != 0 {
		u = u + 72
		aM = aN
		goto ag
	}
af:
	if aJ == 0 {
		goto t
	}
	Fn12725(m, aK)
	a = m.M
t:
	goto ae
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bM == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	Fn12725(m, bN)
	a = m.M
	goto n
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8567(m, o, b0, b1)
	a = m.M
	goto a
C:
	bZ = m.G0
	k = bZ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(k))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(k)
	Fn8594(m, 16780778, k+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bq, c2, b, Y, br, bs, c3, bt, bu, Z, c, bv, bw, aa, ab, ac int32
	var ad, ae, I, J, af, bx, by, c4, aD, K, bz, f, bA, bB, c5, c6 int32
	var bC, aE, aF, ag, bD, bE, bF, bG, bH, bI, e, aG, bJ, ah, ai, L int32
	var C, aj, ak, bK, bL, c7, bM, D, E, aH, bN, d, N, c8, bO, c9 int32
	var aI, al, aJ, aK, bP, aL, bQ, bR, bS, aM, da, db, j, k, am, aN int32
	var bT, bU, an, aO, bV, bW, bX, bY, bZ, b0, dc, dd, de, df, ao, ap int32
	var O, aP, b1, b2, aQ, g, dg, b3, dh, di, l, aR, aq, b4, dj, b5 int32
	var ar, P, b6, b7, as, aS, aT, aU, aV, aW, h, aX, Q, aY, b8, dk int32
	var dl, dm, R, b9, ca, aZ, cb, dn, cc, do, dp, n, dq, cd, ce, cf int32
	var F, cg, ch, a0, at, a1, ci, cj, dr, au, a2, ck, cl, ds, a3, cm int32
	var dt, o, du, dv, p, dw, q, dx, r, dy, s, G, av, cn, dz, co int32
	var aw, S, cp, cq, ax, a4, a5, a6, a7, a8, i, a9, T, ba, cr, dA int32
	var dB, dC, U, cs, ct, bb, cu, dD, cv, dE, dF, dG, bc, bd, be, bf int32
	var V, cw, dH, t, dI, u, dJ, v, dK, w, dL, cx, bg, dM, bh, x int32
	var ay, bi, bj, bk, bl, cy, cz, cA, cB, bm, dN, y, az, bn, cC, cD int32
	var aA, bo, cE, cF, cG, cH, cI, cJ, dO, dP, dQ, dR, W, X, H, bp int32
	var cK, cL, aB, aC, cM, dS, dT, z, dU, A, dV, B int32
	var cN, cO, dW, dX, dY, cP, cQ, cR, cS, cT, cU, dZ, d0, d1, cV, cW int64
	var cX, cY, cZ, c0, c1 int64
	bq = 0
	c2 = m.G0
	b = c2 - 64
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+6)))
	if c3 != 1 {
		bu = bq
		goto t
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	bu = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(Z) <= uint32(Y) {
		goto u
	}
	c = l1 + 436
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	ab = 0
	ac = ab
	ad = 4
	ae = ab
	I = ab
	J = ab
	af = bq
b:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = ac
	K = af
j:
	if aD&1 == 0 {
		bz = bv + Y*20
		goto v
	}
	if uint32(aa) <= uint32(K) {
		goto w
	}
	bz = bw + K*9 + 5
v:
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	if f != 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bB == 0 {
		cx = bA
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = bs & 255
	aE = c5
	aF = c6
	ag = bA
	bD = bB
	bE = bx
y:
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = aF + 1
	if uint32(bG) < uint32(ag) {
		goto z
	}
	bH = ag
A:
	bI = bG - bH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	e = *(*int32)(unsafe.Add(a, uint32(aE+aF<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(aG) <= uint32(e) {
		cw = aG
		goto l
	}
	bJ = 0
	ah = aE
	ai = bI
	L = ag
	C = bF
	aj = bE
	ak = aG
B:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if bJ&1 != 0 {
		goto C
	}
	bM = bK + e*20
D:
	D = *(*int32)(unsafe.Add(a, uint32(bM)))
	if D == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(E) <= uint32(D) {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	bN = aH + D*9
	d = *(*int32)(unsafe.Add(a, uint32(bN)+1))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c8 != 1 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = c9
	al = bO
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	if aJ != 0 {
		goto H
	}
	aM = 0
m:
	if aI == 0 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(al+aM<<2)+52))
	aI = aI + -1
	al = da
	goto G
u:
	dV = m.G0
	B = dV - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	c1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = c1 | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = c1 | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dU = m.G0
	A = dU - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	c0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = c0 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = c0 | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19622136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dT = m.G0
	z = dT - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	cZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cZ | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cZ | base.I64_extend_i32_u(z+12)
	Fn8594(m, 16778292, z+16, 19622120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto J
L:
	if J != I {
		W = ad
		X = ae
		H = I
		bp = J
		goto M
	}
	y = b + 8
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11028(m, y)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(bn) <= uint32(az-cC) {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = az - bn
	bo = cC - aA
	if uint32(aA) <= uint32(bo) {
		goto N
	}
	if uint32(bo) <= uint32(cD-az) {
		goto O
	}
N:
	cE = cD - aA
	cF = aA << 2
	if cF == 0 {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = 2
	base.MemoryCopy(m, cG+cE<<(uint(cH)%32), cG+bn<<(uint(cH)%32), cF)
P:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cE
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = dO
	X = dP
	H = dQ
	bp = dR
M:
	cK = X + bp
	if uint32(cK) < uint32(H) {
		goto R
	}
	cL = H
S:
	*(*int32)(unsafe.Add(a, uint32(W+(cK-cL)<<2))) = x
	aB = 1
	aC = bp + aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	Fn11106(m, b+24, x)
	a = m.M
	if bs&255 == 0 {
		ac = aB
		ad = W
		ae = X
		I = H
		J = aC
		af = f
		goto b
	}
	if uint32(Z) <= uint32(x) {
		goto I
	}
	cM = bv + x*20
	dS = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if dS == 0 {
		ac = aB
		ad = W
		ae = X
		I = H
		J = aC
		af = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = 0
	ac = aB
	ad = W
	ae = X
	I = H
	J = aC
	af = f
	goto b
x:
	if uint32(aa) <= uint32(f) {
		goto K
	}
	x = *(*int32)(unsafe.Add(a, uint32(bw+f*9)+1))
	if Y == x {
		aD = 1
		K = f
		goto j
	}
	if c4 == 0 {
		goto e
	}
	if by == 0 {
		goto e
	}
	ay = by
	bi = bx
T:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+50)))
	if bj != 0 {
		goto U
	}
	bm = 0
n:
	if bi == 0 {
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ay+bm<<2)+52))
	ay = dN
	bi = bi + -1
	goto T
f:
	m.G0 = bh + 64
	return
o:
	dM = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn12726(m, dM)
	a = m.M
	bh = bg
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn11108(m, b+24)
	a = m.M
	if cx == 0 {
		bh = b
		goto f
	}
	bg = b
	goto o
V:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cx = dL
	goto k
W:
	dK = m.G0
	w = dK - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	cY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cY | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cY | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19622184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dJ = m.G0
	v = dJ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	cX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cX | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cX | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dI = m.G0
	u = dI - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	cW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cW | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cW | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19622200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dH = m.G0
	t = dH - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	cV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cV | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cV | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cw = V
	goto l
z:
	bH = 0
	goto A
g:
	if uint32(e) < uint32(V) {
		bJ = 1
		ah = bc
		ai = bd
		L = be
		C = bf
		aj = D
		ak = V
		goto B
	}
	goto Y
Z:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	bc = ao
	bd = ap
	be = O
	bf = aQ
	V = dG
	goto g
p:
	Fn11108(m, b+24)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dF == 0 {
		bh = b
		goto f
	}
	bg = b
	goto o
q:
	if uint32(g) <= uint32(e) {
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	cf = e
aa:
	F = *(*int32)(unsafe.Add(a, uint32(ce+cf*20)+12))
	if uint32(ak) <= uint32(F) {
		goto ab
	}
	cg = bK + F*20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch != 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if a0 == 0 {
		goto a
	}
	at = a0
ad:
	if uint32(E) <= uint32(at) {
		goto ae
	}
	a1 = aH + at*9
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32(N) <= uint32(ci) {
		goto af
	}
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+5))
	if cj != 0 {
		at = cj
		goto ad
	}
a:
	if uint32(F) < uint32(g) {
		cf = F
		goto aa
	}
	dt = m.G0
	o = dt - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	cQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cQ | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cQ | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19622216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if C == 0 {
		goto V
	}
	aE = ah
	aF = ai
	ag = L
	bD = C
	bE = D
	goto y
ag:
	dp = m.G0
	n = dp - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	cP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cP | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cP | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(bL) <= uint32(aj) {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	bM = c7 + aj*9 + 5
	goto D
E:
	if bC != 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aq) <= uint32(e) {
		goto ah
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(b4+e*20)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = dj
ai:
	if uint32(ar) <= uint32(P) {
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+P<<3)+4))
	if b6 != 0 {
		P = b6
		goto ai
	}
	if uint32(aq) <= uint32(aR) {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b4+aR*20)+8))
	if b7 == 0 {
		goto al
	}
	aS = b7
	aU = ar << 3
	aW = b5
	aX = ar
	aY = P
	as = aS
	aT = aU
	aV = aW
	h = aX
	Q = aY
am:
	if uint32(h) <= uint32(as) {
		goto an
	}
	b8 = as << 3
	dk = *(*int32)(unsafe.Add(a, uint32(aV+b8)))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h != dl {
		R = aV
		goto ao
	}
	Fn11044(m, l1+472)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = dm
ao:
	b9 = R + aT
	*(*int32)(unsafe.Add(a, uint32(b9))) = dk
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = ca
	aZ = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	if Q == ca {
		goto ap
	}
	if uint32(h) < uint32(Q) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R+Q<<3)+4)) = h
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(R+b8)+4))
	if cc != 0 {
		aS = cc
		aU = aT + 8
		aW = R
		aX = aZ
		aY = h
		as = aS
		aT = aU
		aV = aW
		h = aX
		Q = aY
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	do = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if do == -1 {
		goto r
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
	goto p
c:
	if C != L {
		ao = ah
		ap = ai
		O = L
		aP = C
		goto as
	}
	k = b + 8
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11028(m, k)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aN) <= uint32(am-bT) {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	an = am - aN
	aO = bT - an
	if uint32(an) <= uint32(aO) {
		goto at
	}
	if uint32(aO) <= uint32(bU-am) {
		goto au
	}
at:
	bV = bU - an
	bW = an << 2
	if bW == 0 {
		goto av
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = 2
	base.MemoryCopy(m, bX+bV<<(uint(bY)%32), bX+aN<<(uint(bY)%32), bW)
av:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bV
aw:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = dc
	ap = dd
	O = de
	aP = df
as:
	b1 = ap + aP
	if uint32(b1) < uint32(O) {
		goto ax
	}
	b2 = O
ay:
	*(*int32)(unsafe.Add(a, uint32(ao+(b1-b2)<<2))) = d
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	Fn11106(m, b+24, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if bC == 0 {
		goto q
	}
	if uint32(g) <= uint32(d) {
		goto az
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	b3 = dg + d*20
	dh = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if dh == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = 0
	bc = ao
	bd = ap
	be = O
	bf = aQ
	V = g
	goto g
F:
	db = m.G0
	j = db - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	cN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cN | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cN | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19622152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aK = al + 4
	bP = aJ << 2
	aL = 0
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	bR = (base.B2i32(uint32(bQ) < uint32(d)) - base.B2i32(uint32(d) < uint32(bQ))) & 255
	if bR == 1 {
		goto aB
	}
	if bR != 0 {
		aM = aL
		goto m
	}
	bc = ah
	bd = ai
	be = L
	bf = C
	V = ak
	goto g
aC:
	aM = aJ
	goto m
aB:
	bS = bP + -4
	if bS != 0 {
		aK = aK + 4
		bP = bS
		aL = aL + 1
		goto aA
	}
	goto aC
h:
	goto aw
au:
	bZ = aO << 2
	if bZ == 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, b0+am<<2, b0, bZ)
	goto h
ax:
	b2 = 0
	goto ay
az:
	di = m.G0
	l = di - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	cO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cO | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cO | base.I64_extend_i32_u(l+12)
	Fn8594(m, 16778292, l+16, 19622168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8611(m, e, aq, 19622748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8611(m, P, ar, 19622764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8611(m, aR, aq, 19622780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dn+e*20)+8)) = h
	goto ar
aq:
	Fn8611(m, Q, aZ, 19622812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8611(m, as, h, 19622796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) < uint32(cb) {
		goto aD
	}
	Fn8611(m, e, cb, 19622828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(g) <= uint32(d) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ce+d*20)+12)) = G
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(av) <= uint32(d) {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(cn+d*20)+8))
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = dz
aF:
	if uint32(aw) <= uint32(S) {
		goto aG
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co+S<<3)+4))
	if cp != 0 {
		S = cp
		goto aF
	}
	if uint32(av) <= uint32(G) {
		goto aH
	}
	cq = *(*int32)(unsafe.Add(a, uint32(cn+G*20)+8))
	if cq == 0 {
		goto aI
	}
	a4 = cq
	a6 = aw << 3
	a8 = co
	a9 = aw
	ba = S
	ax = a4
	a5 = a6
	a7 = a8
	i = a9
	T = ba
aJ:
	if uint32(i) <= uint32(ax) {
		goto aK
	}
	cr = ax << 3
	dA = *(*int32)(unsafe.Add(a, uint32(a7+cr)))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != dB {
		U = a7
		goto aL
	}
	Fn11044(m, l1+472)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = dC
aL:
	cs = U + a5
	*(*int32)(unsafe.Add(a, uint32(cs))) = dA
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = ct
	bb = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bb
	if T == ct {
		goto aM
	}
	if uint32(i) < uint32(T) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(U+T<<3)+4)) = i
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(U+cr)+4))
	if cv != 0 {
		a4 = cv
		a6 = a5 + 8
		a8 = U
		a9 = bb
		ba = i
		ax = a4
		a5 = a6
		a7 = a8
		i = a9
		T = ba
		goto aJ
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dE == -1 {
		goto Z
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto p
s:
	G = 1
	goto i
aP:
	dy = m.G0
	s = dy - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = au
	cU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cU | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cU | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	dx = m.G0
	r = dx - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a3
	cT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cT | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cT | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dw = m.G0
	q = dw - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = at
	cS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cS | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cS | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dv = m.G0
	p = dv - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	cR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cR | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cR | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if N != ck {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(a2)+1))
	G = du
	goto i
ac:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+N))))
	a3 = ch + ds
	if uint32(cd) <= uint32(a3) {
		goto aQ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(dq+a3<<2)))
	if cm != 1 {
		G = cm
		goto i
	}
	goto a
af:
	if N != ci {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a1)+1))
	if dr == 1 {
		goto a
	}
	au = a0
aS:
	if uint32(E) <= uint32(au) {
		goto aP
	}
	a2 = aH + au*9
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32(N) <= uint32(ck) {
		goto aR
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a2)+5))
	if cl != 0 {
		au = cl
		goto aS
	}
	goto s
aE:
	Fn8611(m, d, av, 19622748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn8611(m, S, aw, 19622764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8611(m, G, av, 19622780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dD+d*20)+8)) = i
	goto aO
aN:
	Fn8611(m, T, bb, 19622812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn8611(m, ax, i, 19622796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(cu) {
		goto aT
	}
	Fn8611(m, d, cu, 19622828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto L
U:
	bk = 0
	bl = ay + 4
	cy = bj << 2
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(bl)))
	cA = (base.B2i32(uint32(cz) < uint32(x)) - base.B2i32(uint32(x) < uint32(cz))) & 255
	if cA == 1 {
		goto aV
	}
	if cA != 0 {
		bm = bk
		goto n
	}
	aD = 1
	K = f
	goto j
aW:
	bm = bj
	goto n
aV:
	cB = cy + -4
	if cB != 0 {
		bk = bk + 1
		bl = bl + 4
		cy = cB
		goto aU
	}
	goto aW
d:
	goto Q
O:
	cI = bo << 2
	if cI == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryCopy(m, cJ+az<<2, cJ, cI)
	goto d
R:
	cL = 0
	goto S
}
func Fn11311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, b, X, Y, Z, H, aa, k, l, I, ab, v, J, ac, aO, i int32
	var aP, aQ, aR, d, ad, ae, aS, af, aT, ag, aU, ah, aV, ai, aW, aX int32
	var aj, aY, aZ, a0, ak, a1, a2, a3, j, K, a4, a5, al, w, a6, a7 int32
	var a8, a9, n, am, an, ba, bb, bc, bd, be, bf, bg, bh, o, L, ao int32
	var bi, bj, bk, ap, aq, x, ar, bl, as, c, bm, N, y, bn, z, O int32
	var bo, bp, A, bq, at, t, P, br, bs, bt, B, C, bu, bv, u, bw int32
	var au, D, Q, av, aw, R, E, S, p, bx, by, bz, q, T, ax, bA int32
	var bB, bC, ay, az, aA, bD, bE, bF, e, r, F, aB, bG, f, U, aC int32
	var aD, G, bH, bI, bJ, bK, s, V, aE, bL, bM, bN, aF, aG, bO, bP int32
	var g int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, h int64
	var aH, aI, W, aJ, b5, b6, b7, b8, b9, aK, aL, ca, cb, cc, cd, ce int64
	var cf, cg, aM int64
	_ = bw
	aN = m.G0
	b = aN - 160
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11270(m, b+44, X, Y, Z, l2, l3)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I == -1 {
		goto o
	}
	if uint32((l2+-48)&255) < 10 {
		goto f
	}
	ab = l2 & 255
	switch ab + -73 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		goto p
	default:
	}
	if ab == 45 {
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch I + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	m.G0 = b + 160
	return
s:
	bP = m.G0
	g = bP - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 159
	aM = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aM)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aM)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	if K != 0 {
		goto t
	}
	G = b + 72
	cb = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 144
	bI = Fn8814(m, b+104, b)
	a = m.M
	if bI != 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bJ
	cf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if aE == 0 {
		goto v
	}
	m.T0[aE].(func(*base.Module, int32))(m, V)
	a = m.M
v:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bL != 0 {
		Fn12726(m, V)
		a = m.M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	cg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cg
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bH
	goto a
w:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto a
x:
	bG = m.G0
	f = bG - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 159
	aL = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aL)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aL)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	r = b + 72
	F = Fn12722(m, 8)
	a = m.M
	if F != 0 {
		goto z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = m.G0
	e = bF - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 159
	aK = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aK)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aK)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19761104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aA = b + 57
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(bE)
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	if uint32(k) < uint32(l) {
		goto l
	}
	if uint32(Y) < uint32(k) {
		goto l
	}
	v = k - l
	J = X + l
	if aa&1 != 0 {
		goto C
	}
	ac = 7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 19760459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19760452
	aO = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 159
	if aO != 2 {
		goto D
	}
	aj = 20539656
E:
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < v {
		goto F
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a0, 16907809)
	a = m.M
	j = aZ
i:
	if j == 0 {
		goto A
	}
	K = Fn862(m, aY, j)
	a = m.M
	if K != 0 {
		goto g
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	al = a5 + 88
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a4
	if w == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a7 == 2 {
		goto G
	}
	a8 = 0
	a9 = m.G0
	n = a9 - 16
	m.G0 = n
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = a8
	an = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 159
	ba = *(*int32)(unsafe.Add(a, _consts[27]))
	if ba != 2 {
		goto H
	}
	Fn4273(m, an)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = am
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if bc == bb {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = n + 16
G:
	bd = *(*int32)(unsafe.Add(a, _consts[30]))
	if a6 != bd {
		goto I
	}
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11262(m, b+104, J, v, 0, l2, l3)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+112))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == -3 {
		goto w
	}
	switch y + 2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8835(m, b+104, b)
	a = m.M
	if y != 0 {
		Fn12726(m, N)
		a = m.M
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br != 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = bs
	goto h
I:
	x = b + 72
	ar = 0
	bl = m.G0
	as = 48
	c = bl - as
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ar)
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bm)
	Fn11411(m, c+36, c+47)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = b4
	m.G0 = c + as
	goto g
M:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 144
	bf = Fn8814(m, b, b+104)
	a = m.M
	if bf != 0 {
		goto B
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if L == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if ao == 0 {
		goto O
	}
	m.T0[ao].(func(*base.Module, int32))(m, L)
	a = m.M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bi != 0 {
		Fn12726(m, L)
		a = m.M
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
D:
	i = b + 104
	aP = 20539652
	aQ = 0
	aR = m.G0
	d = aR - 64
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aQ
	ae = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	bQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	af = 20539656
	aT = *(*int32)(unsafe.Add(a, _consts[108]))
	if aT != 2 {
		goto P
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	Fn4273(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[28])) = ad
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aU == ag {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = d + 64
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW != 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = aX
	goto E
P:
	Fn11273(m, d+24, aP, d)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if bR == 1 {
		bS = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = bS
		bT = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = bT
		bU = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = bU
		bV = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = bV
		*(*int32)(unsafe.Add(a, uint32(i))) = 1
		goto j
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	aV = *(*int32)(unsafe.Add(a, _consts[109]))
	if aV != 0 {
		goto Q
	}
	ai = ah
R:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	goto j
Q:
	ai = af
	goto R
F:
	if J != 0 {
		ak = 0
		a1 = Fn3050(m, J, v, 1, ak, ak)
		a = m.M
		j = a1
		goto i
	}
	if v == 0 {
		j = 20275416
		goto i
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a3, 16907861)
	a = m.M
	j = a2
	goto i
H:
	Fn11406(m, n+4)
	a = m.M
	goto m
N:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(bj < bk) {
		Fn8601(m, o)
		a = m.M
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
L:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 144
	bx = Fn8814(m, b, b+104)
	a = m.M
	if bx != 0 {
		goto x
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bz == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if T == 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax == 0 {
		goto T
	}
	m.T0[ax].(func(*base.Module, int32))(m, T)
	a = m.M
T:
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bA != 0 {
		Fn12726(m, T)
		a = m.M
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
K:
	if 1029 < uint64(h+5) {
		goto U
	}
	p = base.I32_wrap_i64(h)<<4 + 20252432
e:
	if p != 0 {
		U = p
		goto h
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bn = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	if O == bn {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111]))) = bp + -1
	t = O
n:
	Fn2197(m, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t+8))) = base.F64_reinterpret_i64(h)
	P = t
W:
	if P != 0 {
		U = P
		goto h
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	A = Fn2372(m, 16)
	a = m.M
	if A == 0 {
		bq = Fn4137(m)
		a = m.M
		P = bq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20182860
	at = *(*int32)(unsafe.Add(a, _consts[112]))
	if 1073741823 < at {
		t = A
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = at + 1
	t = A
	goto n
U:
	if 2147483646 < uint64(h+1073741823) {
		goto X
	}
	bt = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	if C == bt {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99]))) = bv + -1
	Fn2197(m, C)
	a = m.M
	D = C
Z:
	Q = base.I32_wrap_i64(h)
	av = Q >> 31
	*(*int32)(unsafe.Add(a, uint32(D+12))) = Q ^ av - av
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(D+aw))) = int32(uint32(Q)>>30)&2 | aw
	p = D
	goto e
X:
	aH = h >> 63
	aI = h ^ aH - aH
	if uint64(aI) < 1152921504606846976 {
		goto aa
	}
	R = 3
ab:
	E = Fn1646(m, R)
	a = m.M
	if E != 0 {
		goto ac
	}
	p = 0
	goto e
Y:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bw = Fn4137(m)
		a = m.M
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	au = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = au + 1
ad:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	D = u
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = R<<3 | base.I32_wrap_i64(int64(uint64(h)>>62))&2
	S = E + 12
	W = aI
ae:
	*(*int32)(unsafe.Add(a, uint32(S))) = base.I32_wrap_i64(W) & 1073741823
	aJ = int64(uint64(W) >> 30)
	if aJ != 0 {
		S = S + 4
		W = aJ
		goto ae
	}
	p = E
	goto e
aa:
	R = 2
	goto ab
S:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(bB < bC) {
		Fn8601(m, q)
		a = m.M
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
	goto d
r:
	if l == 0 {
		goto a
	}
	Fn12726(m, k)
	a = m.M
	goto a
q:
	if l == 0 {
		goto a
	}
	Fn12726(m, k)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(F))) = 19765396
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aB)
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	goto a
u:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	if !(bM < bN) {
		Fn8601(m, s)
		a = m.M
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto b
}
func Fn11707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, am, an, F, G, ao, ap, H, t, u, v, I, aq, o int32
	var ar, as, e, at, au, av, aw, ax, J, K, L, ay, N, az, O, p int32
	var c, d, k, P, aA, aB, w, x, y, Q, R, S, T, U, z, l int32
	var aC, q, aD, A, V, r, aE, W, aF, X, Y, aG, Z, aH, f, aI int32
	var aJ, aa, aK, aL, ab, B, C, D, ac, aM, s, aN, n, aO, aP, aQ int32
	var aR, aS, ad, ae, af, aT, g, aU, aV, h, aW, aX, E, aY, i, aZ int32
	var a0, j, a1 int32
	var a2, a3, a4, a5, a6, a7, ag, ah, a8, a9, ai, ba, aj int64
	ak = m.G0
	b = ak - 96
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al == 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if am == 1 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a2^2|a3 == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if an == 2 {
		goto l
	}
	F = l2 + 216
	G = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+354)))
	if ao != 1 {
		H = 0
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+355)))
	H = ap
m:
	Fn11534(m, b+40, l1, F, l3)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u == 2 {
		o = t
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u&H&1 == 0 {
		J = t
		K = u
		L = v
		goto d
	}
	Fn11533(m, b+12, l3, t, v, v, l1, F)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != 2 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = aq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(ar) < 2 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+80)
	as = m.G0
	e = as - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(aj)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4956))<<(uint(aj)%64) | base.I64_extend_i32_u(b+80)
	a0 = m.G0
	j = a0 - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16778523
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(E) {
		goto b
	}
	if uint32(E+1) < uint32(d) {
		goto b
	}
	aY = m.G0
	i = aY - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19772560
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19772680
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
e:
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aX != 1 {
		goto r
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(ba, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8672(m, 19631636, 43, 19772648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aV = m.G0
	h = aV - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19772560
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19772632
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19779544, 81, 19772664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(ai)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4956))<<(uint(ai)%64) | base.I64_extend_i32_u(b+68)
	aT = m.G0
	g = aT - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16778523
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8672(m, 19631636, 43, 19772696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if Q&1 != 0 {
		goto s
	}
	if ag^2|ah == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aJ == 2 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+354)))
	if aK != 1 {
		ab = 0
		goto z
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+355)))
	ab = aL
z:
	Fn11534(m, b+40, l1, y, l3)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if C == 2 {
		s = B
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C&ab&1 == 0 {
		ad = C
		ae = D
		af = B
		goto h
	}
	Fn11533(m, b+12, l3, B, D, D, l1, y)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 2 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = aM
A:
	aN = m.G0
	n = aN - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(aO) < 2 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(n+4)
	Fn8594(m, 16779917, n+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if A&1 != 0 {
		goto e
	}
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	az = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = ay + (az+-1)&-8 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	P = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, O, p, c, d, k)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aA != 1 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if aB&1 == 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(w) {
		goto b
	}
	if uint32(w+1) < uint32(d) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto a
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = ax
	K = I
	L = aw
	goto d
p:
	Fn12726(m, o)
	a = m.M
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 1 {
		goto H
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(a5, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au != 1 {
		goto F
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(a4, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
I:
	Fn8672(m, 19631636, 43, 19772544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8672(m, 19631636, 43, 19772528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(r) <= uint32(Z) {
		goto E
	}
	aH = m.G0
	f = aH - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767312
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
G:
	x = l1 + 1712
	a6 = *(*int64)(unsafe.Add(a, uint32(x)))
	a7 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if a6^2|a7 == 0 {
		goto q
	}
	y = l2 + 216
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	S = 0
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	T = S
	U = d
	z = S
L:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(l) < uint32(z) {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	if uint32(c) < uint32(l) {
		goto b
	}
	q = l + 1
	if uint32(q) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if aD == 2 {
		goto w
	}
	Fn11702(m, b+40, x, l2+24, b+12, T)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if V == 2 {
		goto D
	}
	if V != 1 {
		X = U
		Y = z
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if uint32(c) < uint32(k) {
		goto f
	}
	if uint32(k+1) < uint32(r) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if Q&1 != 0 {
		goto v
	}
	if ag^2|ah == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aE == 2 {
		goto t
	}
	Fn11703(m, b+80, l1, y, b+40)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 2 {
		goto e
	}
	if W != 1 {
		goto K
	}
	if l == -1 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = q
	Y = aF
M:
	if uint32(k) <= uint32(X) {
		goto c
	}
	if l == -1 {
		goto I
	}
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, O, p, c, q, k)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		T = aC
		U = q
		z = Y
		goto L
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto a
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = ac
	ae = aR
	af = aS
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
x:
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aQ != 1 {
		goto O
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(a9, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
y:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11706(m, b+40, l1, l2, l3)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aP != 1 {
		goto N
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(a8, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
C:
	Fn12725(m, s)
	a = m.M
	m.G0 = n + 16
	goto P
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn11820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, at, E, F, au, av, G, s, t, u, H, aw, o int32
	var ax, I, ay, e, az, aA, aB, aC, aD, J, K, L, aE, N, aF, O int32
	var p, c, d, k, P, aG, aH, v, Q, R, S, T, n, aI, U, V int32
	var W, aJ, w, X, aK, Y, Z, aL, aM, aa, x, ab, y, z, aN, q int32
	var aO, aP, aQ, aR, ac, ad, ae, aS, f, aT, aU, af, ag, aV, aW, ah int32
	var A, B, C, ai, aX, r, aY, l, aZ, a0, a1, a2, aj, ak, al, am int32
	var a3, g, a4, a5, h, a6, a7, D, a8, i, a9, an, ba, j, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, ao, bk, ap int64
	aq = m.G0
	b = aq - 64
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar == 0 {
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if as == 1 {
		goto j
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc^2|bd == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if at == 2 {
		goto l
	}
	E = l2 + 216
	F = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F)+354)))
	if au != 1 {
		G = 0
		goto m
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F)+355)))
	G = av
m:
	Fn11534(m, b, l1, E, l3)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 2 {
		o = s
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&G&1 == 0 {
		J = s
		K = t
		L = u
		goto d
	}
	Fn11533(m, b+48, l3, s, u, u, l1, E)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H != 2 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = aw
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(ax) < 2 {
		goto p
	}
	I = 32
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+I)
	ay = m.G0
	e = ay - I
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	ap = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(ap)%64) | base.I64_extend_i32_u(b+44)
	an = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(ap)%64) | base.I64_extend_i32_u(b+an)
	ba = m.G0
	j = ba - an
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 16778523
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bb)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(D) {
		goto b
	}
	if uint32(D+1) < uint32(d) {
		goto b
	}
	a8 = m.G0
	i = a8 - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19771924
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19772028
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
r:
	Fn11706(m, b, l1, l2, l3)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7 != 1 {
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bk, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+44)
	a5 = m.G0
	h = a5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16779917
	a6 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	ao = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(ao)%64) | base.I64_extend_i32_u(b+44)
	am = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(ao)%64) | base.I64_extend_i32_u(b+am)
	a3 = m.G0
	g = a3 - am
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16778523
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8672(m, 19631636, 43, 19772044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if U&1 != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aU == 2 {
		goto t
	}
	af = l2 + 216
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+354)))
	if aV != 1 {
		ah = 0
		goto z
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+355)))
	ah = aW
z:
	Fn11534(m, b, l1, af, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 2 {
		r = A
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B&ah&1 == 0 {
		aj = A
		ak = B
		al = C
		goto f
	}
	Fn11533(m, b+48, l3, A, C, C, l1, af)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ai != 2 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = aX
A:
	aY = m.G0
	l = aY - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(aZ) < 2 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(l+4)
	Fn8594(m, 16779917, l+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if uint32(c) < uint32(k) {
		goto e
	}
	if uint32(k+1) < uint32(w) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	X = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aK == X {
		goto w
	}
	Y = l2 + 216
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+354)))
	if aL != 1 {
		aa = 0
		goto E
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+355)))
	aa = aM
E:
	Fn11534(m, b+48, l1, Y, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 2 {
		q = x
		goto g
	}
	if ab != 1 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa&1 != 0 {
		goto F
	}
	ac = 1
	ad = y
	ae = x
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = aE + (aF+-1)&-8 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	P = *(*int32)(unsafe.Add(a, uint32(N)+20))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, O, p, c, d, k)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 1 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aH&1 == 0 {
		goto I
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(v) {
		goto b
	}
	if uint32(v+1) < uint32(d) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto a
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = aD
	K = H
	L = aC
	goto d
p:
	Fn12726(m, o)
	a = m.M
	Fn11706(m, b, l1, l2, l3)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB != 1 {
		goto J
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bf, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	Fn11706(m, b, l1, l2, l3)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA != 1 {
		goto H
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(be, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
K:
	Fn8672(m, 19631636, 43, 19772012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
I:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bg^2|bh == 0 {
		goto q
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	R = 0
	S = d
L:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(n) {
		goto b
	}
	if uint32(n+1) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aI == 2 {
		goto x
	}
	Fn11702(m, b+48, l1+656, l2+408, b, R)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if V == 2 {
		goto y
	}
	if V&1 != 0 {
		goto D
	}
	if uint32(k) <= uint32(S) {
		goto c
	}
	if T == -1 {
		goto K
	}
	W = T + 1
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, O, p, c, W, k)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 0 {
		R = n
		S = W
		goto L
	}
	goto c
h:
	aS = m.G0
	f = aS - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19776256
	aT = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19776360
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if z == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = z
	ad = aQ
	ae = aR
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 2 <= uint32(aO) {
		goto v
	}
	Fn12726(m, q)
	a = m.M
	Fn11706(m, b+48, l1, l2, l3)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == 0 {
		goto u
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bi, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	Fn11533(m, b+32, b, x, y, y, l1, Y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 2 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = aN
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	goto a
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aj = a2
	ak = ai
	al = a1
	goto f
N:
	Fn11706(m, b, l1, l2, l3)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a0 != 1 {
		goto O
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bj, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
C:
	Fn12725(m, r)
	a = m.M
	m.G0 = l + 16
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn12205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bI, b, bJ, W, B, X, Y, Z, h, C, D, aa, ab, ac, l, n int32
	var ad, ae, s, af, ag, o, E, F, ah, ai, aj, G, bK, t, bL, g int32
	var ak, H, al, am, an, ao, u, I, ap, p, q, aq, bM, J, ar, bN int32
	var bO, as, at, au, K, L, bP, N, av, aw, O, v, ax, ay, az, aA int32
	var aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM, bQ, bR int32
	var P, Q, aN, aO, aP, aQ, R, aR, j, aS, aT, aU, aV, aW, aX, aY int32
	var x, aZ, a0, a1, a2, bS, bT, k int32
	var bU, bV, bW, bX, bY, c, a3, d, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, e, be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, bZ, y, br, b0, z, bs, b1, bt, b2, bu, S, bv, bw, b3, bx int64
	var by, T, r, bz, b4, bA, b5, A, bB, b6, bC, b7, bD, U, bE, bF int64
	var b8, bG, bH, V int64
	_, _ = bJ, bM
	bI = m.G0
	b = bI - 1520
	m.G0 = b
	if uint32(l1) < 135 {
		v = l1
		goto i
	}
	bJ = 0
	bU = *(*int64)(unsafe.Add(a, _consts[113]))
	bV = *(*int64)(unsafe.Add(a, _consts[114]))
	bW = *(*int64)(unsafe.Add(a, _consts[115]))
	bX = *(*int64)(unsafe.Add(a, _consts[116]))
	bY = *(*int64)(unsafe.Add(a, _consts[117]))
	W = l1
j:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	X = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(X)
	if B == 0 {
		K = X
		goto d
	}
	c = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	a3 = c * 4279965485
	*(*uint32)(unsafe.Add(a, uint32(b)+512)) = uint32(a3)
	d = 32
	a4 = c*329373468 + int64(uint64(a3)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+516)) = uint32(a4)
	a5 = c*4020270615 + int64(uint64(a4)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+520)) = uint32(a5)
	a6 = c*2137533757 + int64(uint64(a5)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+524)) = uint32(a6)
	a7 = c*4287402176 + int64(uint64(a6)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+528)) = uint32(a7)
	a8 = c*1057042919 + int64(uint64(a7)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+532)) = uint32(a8)
	a9 = c*1071430142 + int64(uint64(a8)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+536)) = uint32(a9)
	ba = c*2440757623 + int64(uint64(a9)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+540)) = uint32(ba)
	bb = c*381945767 + int64(uint64(ba)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+544)) = uint32(bb)
	bc = c*46164893 + int64(uint64(bb)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+548)) = uint32(bc)
	bd = int64(uint64(bc) >> (uint(d) % 64))
	if base.B2i32(bd == 0) == 0 {
		goto k
	}
	Z = 10
l:
	if B == 1 {
		K = Z
		goto d
	}
	h = 1
	C = 2
	D = b + 516
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+h<<2)))
	if aa == 0 {
		goto b
	}
	ab = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ab)
	e = base.I64_extend_i32_u(aa)
	be = e * 4279965485
	*(*uint32)(unsafe.Add(a, uint32(b)+1016)) = uint32(be)
	f = 32
	bf = e*329373468 + int64(uint64(be)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1020)) = uint32(bf)
	bg = e*4020270615 + int64(uint64(bf)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1024)) = uint32(bg)
	bh = e*2137533757 + int64(uint64(bg)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1028)) = uint32(bh)
	bi = e*4287402176 + int64(uint64(bh)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1032)) = uint32(bi)
	bj = e*1057042919 + int64(uint64(bi)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1036)) = uint32(bj)
	bk = e*1071430142 + int64(uint64(bj)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1040)) = uint32(bk)
	bl = e*2440757623 + int64(uint64(bk)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1044)) = uint32(bl)
	bm = e*381945767 + int64(uint64(bl)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1048)) = uint32(bm)
	bn = e*46164893 + int64(uint64(bm)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+1052)) = uint32(bn)
	bo = int64(uint64(bn) >> (uint(f) % 64))
	if bo == 0 {
		l = ab
		goto n
	}
	ac = 11
	*(*uint16)(unsafe.Add(a, uint32(b)+1516)) = uint16(ac)
	*(*uint32)(unsafe.Add(a, uint32(b)+1056)) = uint32(bo)
	l = ac
n:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	ad = n - h
	if uint32(n) < uint32(ad) {
		goto o
	}
	ae = ad
p:
	if uint32(l) <= uint32(ae) {
		goto q
	}
	s = h + l
	if 125 < uint32(s) {
		goto e
	}
	if uint32(s) <= uint32(n) {
		goto f
	}
	af = (s - n) << 2
	if af == 0 {
		goto f
	}
	base.MemoryFill(m, b+512+n<<2, int32(0), af)
f:
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(s)
q:
	ag = 0
	o = D
	E = ag
	F = b + 1016
	ah = ag
r:
	ai = h + E
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if uint32(aj) <= uint32(ai) {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	t = G + bK
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	if ah&1 != 0 {
		goto t
	}
	H = base.B2i32(uint32(t) < uint32(G))
u:
	al = 4
	am = E + 1
	if l != am {
		o = o + al
		E = am
		F = F + al
		ah = H
		goto r
	}
	if H == 0 {
		goto b
	}
	an = h + l
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if uint32(ao) <= uint32(an) {
		J = ao
		goto v
	}
	u = b + 512 + an<<2
	I = l + C
	ap = 1
w:
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	q = p + ap
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	bM = base.B2i32(uint32(p) <= uint32(q))
	if uint32(p) <= uint32(q) {
		goto x
	}
	if uint32(I) < uint32(aq) {
		u = u + 4
		I = I + 1
		ap = base.B2i32(uint32(q) < uint32(p))
		goto w
	}
x:
	if uint32(p) <= uint32(q) {
		goto b
	}
	J = aq
v:
	if 124 < uint32(J) {
		goto e
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(b+512+J<<2))) = ar
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	bO = bN + ar
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(bO)
b:
	as = 1
	at = h + as
	if at != B {
		h = at
		C = C + as
		D = D + 4
		goto m
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1012)))
	if au == 0 {
		goto g
	}
	K = au
d:
	L = K
y:
	bP = *(*int32)(unsafe.Add(a, uint32(b+512+L&65535<<2+-4)))
	if bP != 0 {
		goto g
	}
	N = L + -1
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(N)
	if N&65535 != 0 {
		L = N
		goto y
	}
g:
	av = b + 8
	aw = 504
	base.MemoryCopy(m, av, b+512, aw)
	base.MemoryCopy(m, l0, av, aw)
	O = W + -135
	if 134 < uint32(O) {
		W = O
		goto j
	}
	v = O
i:
	if uint32(v) < 13 {
		Q = v
		goto h
	}
	ax = v
z:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if ay == 0 {
		goto c
	}
	az = (ay + -1) & 1073741823
	aA = az + 1
	aB = 3
	aC = aA & aB
	if uint32(az) < uint32(aB) {
		aJ = l0
		bv = 0
		goto A
	}
	i = l0
	bq = 0
	aD = aA & 2147483644
B:
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	y = 1220703125
	br = bZ*y + bq
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(br)
	aE = i + 4
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(aE))))
	z = 32
	bs = b0*y + int64(uint64(br)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(aE))) = uint32(bs)
	aF = i + 8
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	bt = b1*y + int64(uint64(bs)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(aF))) = uint32(bt)
	aG = i + 12
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(aG))))
	bu = b2*y + int64(uint64(bt)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(aG))) = uint32(bu)
	S = int64(uint64(bu) >> (uint(z) % 64))
	aH = i + 16
	aI = aD + -4
	if aI != 0 {
		i = aH
		bq = S
		aD = aI
		goto B
	}
	if aC == 0 {
		T = S
		goto C
	}
	aJ = aH
	bv = S
A:
	w = aJ
	bw = bv
	aK = aC
D:
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	bx = b3*1220703125 + bw
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(bx)
	by = int64(uint64(bx) >> 32)
	aL = aK + -1
	if aL != 0 {
		w = w + 4
		bw = by
		aK = aL
		goto D
	}
	T = by
C:
	if T == 0 {
		goto c
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if uint32(aM) <= 124 {
		goto E
	}
	k = 0
a:
	m.G0 = b + 1520
	return k
k:
	Y = 11
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(Y)
	*(*uint32)(unsafe.Add(a, uint32(b)+552)) = uint32(bd)
	Z = Y
	goto l
e:
	k = 0
	goto a
o:
	ae = 0
	goto p
t:
	ak = t + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	H = base.B2i32(uint32(t) < uint32(G)) | base.B2i32(ak == 0)
	goto u
s:
	bL = m.G0
	g = bL - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	bp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bp | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bp | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 20091452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = 1
	if Q == 0 {
		k = aN
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if aO == 0 {
		k = aN
		goto a
	}
	aP = (aO + -1) & 1073741823
	aQ = aP + 1
	R = 3
	aR = aQ & R
	r = int64(*(*uint32)(unsafe.Add(a, uint32(Q<<(uint(R)%32))+uint32(_consts[118]))))
	if uint32(aP) < uint32(R) {
		aY = l0
		bE = 0
		goto F
	}
	j = l0
	bz = 0
	aS = aQ & 2147483644
G:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	bA = r*b4 + bz
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(bA)
	aT = j + 4
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(aT))))
	A = 32
	bB = r*b5 + int64(uint64(bA)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aT))) = uint32(bB)
	aU = j + 8
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(aU))))
	bC = r*b6 + int64(uint64(bB)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aU))) = uint32(bC)
	aV = j + 12
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(aV))))
	bD = r*b7 + int64(uint64(bC)>>(uint(A)%64))
	*(*uint32)(unsafe.Add(a, uint32(aV))) = uint32(bD)
	U = int64(uint64(bD) >> (uint(A) % 64))
	aW = j + 16
	aX = aS + -4
	if aX != 0 {
		j = aW
		bz = U
		aS = aX
		goto G
	}
	if aR == 0 {
		V = U
		goto H
	}
	aY = aW
	bE = U
F:
	x = aY
	bF = bE
	aZ = aR
I:
	b8 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	bG = r*b8 + bF
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(bG)
	bH = int64(uint64(bG) >> 32)
	a0 = aZ + -1
	if a0 != 0 {
		x = x + 4
		bF = bH
		aZ = a0
		goto I
	}
	V = bH
H:
	if base.B2i32(V == 0) == 0 {
		goto J
	}
	k = 1
	goto a
K:
	Q = P
	goto h
c:
	P = ax + -13
	if 12 < uint32(P) {
		ax = P
		goto z
	}
	goto K
E:
	*(*int32)(unsafe.Add(a, uint32(l0+aM<<2))) = base.I32_wrap_i64(T)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	bR = bQ + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+500)) = uint16(bR)
	goto c
J:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	if !(uint32(a1) <= 124) {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+a1<<2))) = base.I32_wrap_i64(V)
	a2 = 1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	bT = bS + a2
	*(*uint16)(unsafe.Add(a, uint32(l0)+500)) = uint16(bT)
	k = a2
	goto a
}
func Fn12288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, b, aY, aZ, a0, a1, a2, a3, I, a4, a5, a6, J, a7, t, z int32
	var a8, a9, K, L, ba, c, e, f, j, h, bb, ab, g, bc, ac, bd int32
	var ad, be, ae, bf, C, bg, af, bh, N, an, bi, O, bj, ao, A, ag int32
	var P, ah, ap, aq, ar, as, ai, at, au, av, aw, bk, k, aj, ak, Q int32
	var ax, ay, az, l, o, B, aA, R, bl, aB, aC, aD, p, u, D, aE int32
	var S, bm, aF, aG, aH, q, v, E, aI, T, bn, aJ, aK, aL, r, w int32
	var F, aM, U, bo, aN, aO, aP, x, y, V, W, bp, aQ, bq, al, aR int32
	var G, br, i, H, bs, bt, am, bu, bv, X, bw, bx, aS, by, s, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var d int32
	var Y, Z, aa, aT, aU, aV, n, aW int64
	_, _, _, _, _, _, _ = bl, bm, bn, bo, bp, bq, br
	aX = m.G0
	b = aX - 80
	m.G0 = b
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch aY {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = Fn8815(m, l1, aZ, a0)
	a = m.M
	d = a1
a:
	m.G0 = b + 80
	return d
d:
	if ae == 0 {
		goto m
	}
	aA = -1
	if o < 0 {
		p = l
		u = aA
		D = B
		goto e
	}
	R = 4 - o
	bl = base.B2i32(l < R)
	if l < R {
		goto n
	}
	aB = l
o:
	if l < R {
		goto p
	}
	aC = B
q:
	p = aB
	u = aA
	D = aC
e:
	if ad == 0 {
		goto r
	}
	aE = -1
	if u < 0 {
		q = p
		v = aE
		E = D
		goto f
	}
	S = 5 - u
	bm = base.B2i32(p < S)
	if p < S {
		goto s
	}
	aF = p
t:
	if p < S {
		goto u
	}
	aG = D
v:
	q = aF
	v = aE
	E = aG
f:
	if ac == 0 {
		goto w
	}
	aI = -1
	if v < 0 {
		r = q
		w = aI
		F = E
		goto g
	}
	T = 6 - v
	bn = base.B2i32(q < T)
	if q < T {
		goto x
	}
	aJ = q
y:
	if q < T {
		goto z
	}
	aK = E
A:
	r = aJ
	w = aI
	F = aK
g:
	if ab == 0 {
		goto B
	}
	aM = -1
	if w < 0 {
		x = r
		y = aM
		V = F
		goto h
	}
	U = w ^ 7
	bo = base.B2i32(r < U)
	if r < U {
		goto C
	}
	aN = r
D:
	if r < U {
		goto E
	}
	aO = F
F:
	x = aN
	y = aM
	V = aO
h:
	W = 8 - y
	bp = base.B2i32(x < W)
	if x < W {
		goto G
	}
	aQ = V
H:
	bq = base.B2i32(-1 < y)
	if -1 < y {
		goto I
	}
	al = V
J:
	if x < W {
		goto K
	}
	aR = x
L:
	if -1 < y {
		goto M
	}
	G = x
N:
	br = base.B2i32(G < 2)
	if G < 2 {
		goto O
	}
	i = al
P:
	n = base.I64_extend_i32_u(int32(5032)) << 32
	if G < 2 {
		goto Q
	}
	H = al + G
R:
	if H < 8 {
		goto S
	}
	if i != 0 {
		goto T
	}
	bs = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bs != 0 {
		d = e
		goto a
	}
	bt = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bt == 0 {
		goto c
	}
	d = e
	goto a
i:
	ax = -1
	if Q < 0 {
		l = aj
		o = ax
		B = ak
		goto d
	}
	ay = Q ^ 3
	if aj < ay {
		goto U
	}
	az = ak
V:
	l = ay
	o = ax
	B = az
	goto d
W:
	bk = m.G0
	k = bk - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19642092
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 79
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 19642108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20106744, e)
	a = m.M
	if bb != 0 {
		d = e
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+15)))
	g = 8
	bc = ab<<(uint(g)%32) | int32(uint32(ab)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+54)) = uint16(bc)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+13)))
	bd = ac<<(uint(g)%32) | int32(uint32(ac)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(bd)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+11)))
	be = ad<<(uint(g)%32) | int32(uint32(ad)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(be)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+9)))
	bf = ae<<(uint(g)%32) | int32(uint32(ae)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bf)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+7)))
	bg = C<<(uint(g)%32) | int32(uint32(C)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+46)) = uint16(bg)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	bh = af<<(uint(g)%32) | int32(uint32(af)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bh)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	an = 65280
	bi = N<<(uint(g)%32) | int32(uint32(N&an)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bi)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+3)))
	bj = O<<(uint(g)%32) | int32(uint32(O&an)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(bj)
	if af != 0 {
		goto X
	}
	if O&65535 != 0 {
		goto Y
	}
	A = 0
Z:
	if N&65535 != 0 {
		goto aa
	}
	if A < 0 {
		goto ab
	}
	ag = A
ac:
	P = -1
	if C == 0 {
		ar = P
		as = P
		ai = ag
		goto j
	}
	aj = P
	ak = P
	Q = ag
	goto i
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if a3&24 == 0 {
		Y = base.I64_extend_i32_u(int32(4662)) << 32
		I = b + 4
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y | base.I64_extend_i32_u(I|3)
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y | base.I64_extend_i32_u(I|2)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y | base.I64_extend_i32_u(I|1)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y | base.I64_extend_i32_u(I)
		a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		a6 = Fn8682(m, a4, a5, 16777361, b+40)
		a = m.M
		d = a6
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	Z = base.I64_extend_i32_u(int32(4662)) << 32
	J = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z | base.I64_extend_i32_u(J|3)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z | base.I64_extend_i32_u(J|2)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z | base.I64_extend_i32_u(J|1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z | base.I64_extend_i32_u(J)
	a7 = Fn8682(m, b+28, 19642148, 16777361, b+40)
	a = m.M
	if a7 != 0 {
		goto W
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if !(uint32(z) < uint32(t)) {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		a9 = Fn8815(m, l1, a8, t)
		a = m.M
		d = a9
		goto a
	}
	K = 0
	L = 19642076
	ba = m.G0
	c = ba - 32
	m.G0 = c
	if uint32(z) < uint32(K) {
		goto ad
	}
	if uint32(z) < uint32(t) {
		goto ae
	}
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(K) <= uint32(t) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	aU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aU | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	aT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aT | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if C != 0 {
		goto ag
	}
	au = 3
ah:
	av = -1
	if av < A {
		goto ai
	}
	aw = av
aj:
	l = aw
	o = au
	B = A
	goto d
j:
	if ai < 0 {
		goto ak
	}
	at = ai
al:
	l = ar
	o = at
	B = as
	goto d
Y:
	if N&65535 != 0 {
		goto am
	}
	ah = 2
an:
	ap = 0
	aq = 1
	if C != 0 {
		aj = aq
		ak = ap
		Q = ah
		goto i
	}
	ar = aq
	as = ap
	ai = ah
	goto j
X:
	if O&65535 != 0 {
		goto ao
	}
	ao = 1
ap:
	A = ao
	goto Z
ao:
	ao = -1
	goto ap
ab:
	ag = 2
	goto ac
am:
	ah = -1
	goto an
ak:
	at = 3
	goto al
ag:
	au = -1
	goto ah
ai:
	aw = 2 - A
	goto aj
U:
	az = Q
	goto V
m:
	if o < 0 {
		goto aq
	}
	aD = o
ar:
	p = l
	u = aD
	D = B
	goto e
n:
	aB = R
	goto o
p:
	aC = o
	goto q
aq:
	aD = 4
	goto ar
r:
	if u < 0 {
		goto as
	}
	aH = u
at:
	q = p
	v = aH
	E = D
	goto f
s:
	aF = S
	goto t
u:
	aG = u
	goto v
as:
	aH = 5
	goto at
w:
	if v < 0 {
		goto au
	}
	aL = v
av:
	r = q
	w = aL
	F = E
	goto g
x:
	aJ = T
	goto y
z:
	aK = v
	goto A
au:
	aL = 6
	goto av
B:
	if w < 0 {
		goto aw
	}
	aP = w
ax:
	x = r
	y = aP
	V = F
	goto h
C:
	aN = U
	goto D
E:
	aO = w
	goto F
aw:
	aP = 7
	goto ax
G:
	aQ = y
	goto H
I:
	al = aQ
	goto J
K:
	aR = W
	goto L
M:
	G = aR
	goto N
O:
	i = -1
	goto P
c:
	bP = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20106745, 1)
	a = m.M
	d = bP
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+40)
	bz = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bz != 0 {
		d = e
		goto a
	}
	bA = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bA != 0 {
		d = e
		goto a
	}
	if i == 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+42)
	bB = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bB != 0 {
		d = e
		goto a
	}
	bC = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bC != 0 {
		d = e
		goto a
	}
	if i == 2 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+44)
	bD = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bD != 0 {
		d = e
		goto a
	}
	bE = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bE != 0 {
		d = e
		goto a
	}
	if i == 3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+46)
	bF = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bF != 0 {
		d = e
		goto a
	}
	bG = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bG != 0 {
		d = e
		goto a
	}
	if i == 4 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+48)
	bH = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bH != 0 {
		d = e
		goto a
	}
	bI = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bI != 0 {
		d = e
		goto a
	}
	if i == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+50)
	bJ = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bJ != 0 {
		d = e
		goto a
	}
	bK = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bK != 0 {
		d = e
		goto a
	}
	if i == 6 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+52)
	bL = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bL != 0 {
		d = e
		goto a
	}
	bM = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bM != 0 {
		d = e
		goto a
	}
	if i == 7 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+54)
	bN = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bN == 0 {
		goto c
	}
	d = e
	goto a
S:
	am = 0
ay:
	if am != i {
		X = am
		goto az
	}
	bu = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bu != 0 {
		d = e
		goto a
	}
	if i != 0 {
		goto aA
	}
	bv = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bv != 0 {
		d = e
		goto a
	}
aA:
	if 7 < uint32(H) {
		goto aB
	}
	X = H
az:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n | base.I64_extend_i32_u(b+40+X<<1)
	bw = Fn8682(m, f, j, 16780778, b+8)
	a = m.M
	if bw != 0 {
		d = e
		goto a
	}
	if X == 7 {
		goto c
	}
	bx = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bx != 0 {
		d = e
		goto a
	}
	am = X + 1
	goto ay
Q:
	H = -2
	goto R
aB:
	aS = 8
	by = m.G0
	s = by - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	aW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aW | base.I64_extend_i32_u(s+aS)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aW | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 20106472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bO = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20105544, 1)
	a = m.M
	if bO != 0 {
		d = e
		goto a
	}
	goto c
	goto c
}
