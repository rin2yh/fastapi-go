//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p41"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, hd, b, c, he, hf, cz, cA, hg, hh, hi, cB, cC, hj, bx, hk int32
	var az, cD, cE, hl, hm, hn, cF, by, ho, hp, cG, hq, cH, cI, N, hr int32
	var hs, aW, aX, cJ, cK, cL, cM, cN, ai, cO, aA, cP, aj, cQ, cR, cS int32
	var cT, cU, bz, cV, cW, cX, cY, aY, cZ, c0, bA, c1, c2, bB, ht, bC int32
	var U, hu, c3, bD, c4, bE, c5, hv, n, j, k, V, c6, c7, hw, hx int32
	var c8, c9, da, db, aZ, dc, dd, de, df, dg, dh, a0, di, dj, O, bF int32
	var dk, ak, dl, al, dm, o, E, dn, hy, bG, hz, aB, do, dp, hA, hB int32
	var hC, dq, bH, dr, p, hD, hE, hF, hG, ds, hH, dt, bI, du, bJ, bK int32
	var dv, dw, bL, dx, hI, aC, dy, bM, bN, dz, hJ, dA, bO, am, hK, hL int32
	var hM, a1, bP, dB, bQ, dC, hN, dD, bR, dE, hO, dF, aD, bS, hP, a2 int32
	var dG, dH, dI, hQ, hR, a3, dJ, dK, dL, dM, dN, dO, aE, bT, dP, bU int32
	var hS, dQ, hT, hU, W, dR, dS, hV, dT, hW, bV, hX, aF, dU, dV, hY int32
	var hZ, h0, dW, F, h1, dX, dY, dZ, d0, h2, h3, h4, h5, h6, h7, h8 int32
	var v, bW, d1, d2, h9, ia, an, aG, d3, d4, bX, d5, d6, P, X, a4 int32
	var a5, d7, Y, d8, d9, ea, eb, ec, ib, ed, bY, ic, ee, id, ie, ef int32
	var eg, eh, ei, ej, ek, ig, bZ, ih, aH, el, em, ii, ij, ik, en, G int32
	var il, im, ao, aI, eo, ep, b0, eq, er, Z, a6, a7, a8, es, in, a9 int32
	var et, eu, ev, ew, ex, ey, ez, io, eA, b1, ip, eB, iq, ir, r, eC int32
	var eD, is, it, iu, eE, aJ, eF, b2, eG, eH, eI, eJ, eK, ba, bb, iv int32
	var iw, aa, ix, iy, ap, H, eL, eM, eN, eO, iz, iA, aq, ar, eP, eQ int32
	var b3, eR, eS, ab, aK, bc, bd, eT, b4, eU, eV, be, iB, eW, b5, iC int32
	var eX, iD, iE, I, b6, iF, eY, iG, eZ, iH, iI, ac, e0, e1, b7, iJ int32
	var iK, iL, e2, e3, bf, e4, bg, iM, iN, aL, e5, e6, e7, b8, e8, e9 int32
	var J, s, t, iO, fa, b9, iP, fb, iQ, iR, K, fc, ca, iS, fd, iT int32
	var fe, iU, iV, w, ff, fg, fh, iW, iX, iY, iZ, aM, fi, cb, fj, fk int32
	var fl, fm, fn, fo, i0, fp, cc, i1, fq, i2, i3, ad, fr, fs, i4, i5 int32
	var ft, cd, i6, fu, i7, i8, u, fv, fw, i9, ja, jb, fx, aN, fy, ce int32
	var fz, fA, fB, fC, fD, jc, cf, Q, jd, fE, aO, bh, bi, bj, ae, R int32
	var je, fF, cg, jf, fG, jg, jh, L, ch, ji, fH, jj, fI, jk, jl, y int32
	var fJ, fK, fL, jm, jn, bk, jo, jp, aP, fM, fN, fO, fP, fQ, jq, fR int32
	var ci, jr, fS, js, jt, af, fT, fU, ju, jv, fV, cj, jw, fW, jx, jy int32
	var z, fX, fY, jz, ck, jA, jB, aQ, fZ, f0, f1, f2, f3, jC, jD, jE int32
	var jF, jG, jH, as, f4, bl, f5, jI, cl, at, ag, jJ, f6, cm, jK, f7 int32
	var jL, jM, cn, ah, jN, jO, jP, co, f8, f9, cp, ga, gb, cq, gc, gd int32
	var ge, bm, gf, gg, gh, gi, gj, gk, gl, gm, bn, gn, gp, gq, gr, gs int32
	var gt, cr, gu, cs, jQ, gv, jR, jS, x, gw, jT, jU, jV, jW, gx, gy int32
	var gz, gA, gB, jX, jY, aR, bo, jZ, gC, gD, gE, gF, j0, j1, aS, bp int32
	var j2, gG, gH, gI, gJ, gK, aT, au, av, j3, j4, j5, aw, ax, j6, j7 int32
	var j8, j9, ay, ka, kb, ct, cu, cv, cw, cx, gL, gM, gN, d, e, f int32
	var g, l, h, i, gO, bq, gP, gQ, gR, gS, gT, gU, A, B, C, D int32
	var br, gV, gW, aU, S, aV, T, bs, gX, gY, bt, gZ, g0, bu, g1, g2 int32
	var g3, g4, g5, g6, bv, g7, g8, bw, g9, ha, kc, hb, kd, hc int32
	var cy int64
	_ = hR
	q = 0
	hd = m.G0
	b = hd - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	he = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch he {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	default:
		hc = q
	}
a1:
	m.G0 = b + 64
	return hc
l:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hc = kd
	goto a1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7568(m, l0)
	a = m.M
	goto l
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
m:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bt == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bu == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g5 {
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g6
	if g6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == 0 {
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g7 {
		goto r
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = g8
	if g8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw == 0 {
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g9 {
		goto s
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ha
	if ha != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
s:
	kc = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	if kc == 0 {
		goto b
	}
	hb = m.G1
	Fn7685(m)
	a = m.M
	Fn7555(m, hb+69330, aV, hb+729)
	a = m.M
	goto b
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gV {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gW
	if gW != 0 {
		aU = A
		S = B
		aV = C
		T = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = A
	S = B
	aV = C
	T = D
	goto e
a:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = l
	if bq == 0 {
		goto t
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gP {
		goto t
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gQ
	if gQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		goto u
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gS
	if gS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if i == 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gT {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	if gU != 0 {
		A = d
		B = e
		C = f
		D = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = d
	B = e
	C = f
	D = g
	goto c
W:
	gN = 0
	d = l1
	e = gN
	f = 122
	g = gN
	l = n
	h = j
	i = k
	goto a
X:
	d = l1
	e = gM
	f = 125
	g = 0
	l = n
	h = j
	i = k
	goto a
Y:
	gM = 0
	goto X
v:
	gL = 0
	d = ct
	e = gL
	f = cu
	g = gL
	l = cv
	h = cw
	i = cx
	goto a
d:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7683(m, ae, j6, j7, j8)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7534(m, j9)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	ka = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn7534(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	kb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7534(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	d = ae
	e = aw
	f = ax
	g = 0
	l = bh
	h = bi
	i = bj
	goto a
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	jJ = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[0])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if f7 == 0 {
		goto a3
	}
	jL = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, cm, f6)
	a = m.M
	cn = jL
a4:
	if cn != 0 {
		goto a5
	}
	ah = 0
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	Fn7534(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = Fn7684(m, l1, jO)
	a = m.M
	if jP != 0 {
		goto a6
	}
	aT = 138
j:
	au = 0
	av = aT
f:
	Fn7683(m, l1, at, cl, ag)
	a = m.M
	d = l1
	e = au
	f = av
	g = ah
	l = J
	h = s
	i = t
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
a8:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	f5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f5 + 1
a9:
	jI = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	cl = Q
	at = bl
	ag = jI
	goto Z
w:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	Fn7534(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	Fn7682(m, ae, b+20, b+16, b+12)
	a = m.M
	Fn7681(m, ae, b+32, b+28, b+24)
	a = m.M
	je = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fG == R {
		goto ba
	}
	jg = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, cg, fF)
	a = m.M
	L = jg
bb:
	ch = 133
	if L != 0 {
		goto bc
	}
	aw = 0
	ax = ch
	goto d
aa:
	iO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if fb == 0 {
		goto bd
	}
	iQ = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, b9, fa)
	a = m.M
	K = iQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	fc = 0
	ca = 133
	if K != 0 {
		goto bf
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
ab:
	bB = b + 4
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bC = ht
bg:
	U = *(*int32)(unsafe.Add(a, uint32(bC)))
	if U == 0 {
		goto bh
	}
	hu = m.G5
	if U != hu {
		goto bi
	}
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if c3 != 0 {
		bC = c3
		goto bg
	}
	bD = 0
	n = bD
	j = bD
	k = bD
bj:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	c6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c6 + 1
bk:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	c8 = m.Env.PyObject_VectorcallMethod(m, hx, b, int32(-2147483647), c7)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	if c8 == 0 {
		goto bl
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c8
	if aZ == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if k == 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bm:
	cV = Fn7680(m, l0, aj, b+60)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cV == 1 {
		goto bn
	}
	if cV == 0 {
		goto bo
	}
	aU = l1
	S = 0
	aV = 117
	T = cY
	goto e
z:
	A = l1
	B = bz
	C = 117
	D = 0
	goto c
ae:
	hr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hs = m.G43
	if hr == hs {
		goto bp
	}
	cN = b + 4
	ai = 0
	cO = -2147483648
	aA = N
bq:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = Fn7548(m, aA, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	if ai == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if aj != 0 {
		goto bm
	}
	bz = cS
	goto z
ag:
	bz = 0
	goto z
a0:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = cy
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cy
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hq
	if l2 != 0 {
		J = cI
		s = cG
		t = cH
		goto aa
	}
	bh = cI
	bi = cG
	bj = cH
	goto w
aZ:
	if l2 == 0 {
		goto ag
	}
	goto ab
aY:
	hf = m.G5
	if l2 == hf {
		goto br
	}
	cz = 0
	cA = 116
	if l2 != 0 {
		goto bs
	}
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
br:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	cC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[4])))
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bx, hk)
	a = m.M
	if az == cB {
		goto bt
	}
	cD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	N = az
	goto ae
bs:
	hg = m.G1
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.Env.PyErr_SetString(m, hi, hg+78268)
	a = m.M
	A = l1
	B = cz
	C = cA
	D = 0
	goto c
bt:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cE, hm)
	a = m.M
	if hn != 0 {
		goto bv
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	bz = cF
	goto z
ah:
	by = Fn7558(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	if by != 0 {
		N = by
		goto ae
	}
	goto ag
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	aW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cN = b
	ai = aW
	cO = 1
	aA = aX
	goto bq
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto ab
bn:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
by:
	bE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c5 + 1
bz:
	hv = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	n = U
	j = bE
	k = hv
	goto bj
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	if O != 0 {
		goto bA
	}
	dk = 0
	o = dk
	E = dk
D:
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[3])))
	bG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[5])))
	hz = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bG, hz)
	a = m.M
	if aB == 0 {
		goto bB
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
ak:
	if o == p {
		a2 = 1
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+84))
	if -1 < hE {
		goto F
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if hF&64 == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < ds {
		goto al
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if hH&64 == 0 {
		goto al
	}
	dt = 1
	if o == p {
		aC = dt
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bI == 0 {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= du {
		goto bD
	}
	dy = 0
bE:
	a2 = dy
E:
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto am
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dI
	if O == dI {
		goto an
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if hQ == E {
		goto an
	}
	hR = m.Env.PyException_SetTraceback(m, O, E)
	a = m.M
an:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	if a3 == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	if a2 != 0 {
		goto bF
	}
	d = l1
	e = aE
	f = 119
	g = 0
	l = n
	h = j
	i = k
	goto a
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dl + 1
bG:
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	if al == 0 {
		o = ak
		E = 0
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dm {
		o = ak
		E = al
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dm + 1
	o = ak
	E = al
	goto D
bB:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ao
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto bH
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dq
	dr = dq
bI:
	d = l1
	e = dr
	f = 120
	g = 0
	l = n
	h = j
	i = k
	goto a
ao:
	bH = Fn7558(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	if bH != 0 {
		p = bH
		goto ak
	}
	dr = 0
	goto bI
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
F:
	hP = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	a2 = hP
	goto E
al:
	if ds&67108864 == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= bM {
		goto bJ
	}
	bS = 0
ap:
	a2 = bS
	goto E
g:
	dy = aC
	goto bE
bC:
	bL = o
bK:
	if bL == 0 {
		goto bL
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dx != p {
		bL = dx
		goto bK
	}
	aC = dt
	goto g
bD:
	bJ = bI + 16
	bK = du + -1
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dw = base.B2i32(dv == p)
	if dv == p {
		aC = dw
		goto g
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bM
	}
	aC = dw
	goto g
bL:
	hI = m.G14
	aC = base.B2i32(p == hI)
	goto g
bJ:
	bN = p + 16
	dz = bM
bN:
	hJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if o == hJ {
		goto bO
	}
	dA = dz + -1
	if dA != 0 {
		bN = bN + 4
		dz = dA
		goto bN
	}
	bO = 0
bP:
	am = *(*int32)(unsafe.Add(a, uint32(p+16+bO<<2)))
	hK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto h
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if hM&64 == 0 {
		goto h
	}
	a1 = 1
	if o == am {
		aD = a1
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bP == 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if dB < 1 {
		goto h
	}
	bQ = bP + 16
	dC = dB
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hN == am {
		aD = a1
		goto i
	}
	dD = dC + -1
	if dD == 0 {
		goto h
	}
	bQ = bQ + 4
	dC = dD
	goto bR
bO:
	bS = 1
	goto ap
i:
	bS = aD
	goto ap
bS:
	aD = 0
	goto i
h:
	dF = bO + 1
	if dF != bM {
		bO = dF
		goto bP
	}
	goto bS
bQ:
	bR = o
bT:
	if bR == 0 {
		goto bU
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if dE != am {
		bR = dE
		goto bT
	}
	aD = a1
	goto i
bU:
	hO = m.G14
	if am == hO {
		aD = a1
		goto i
	}
	goto h
bF:
	bT = m.G1
	Fn7555(m, bT+69040, 119, bT+729)
	a = m.M
	Fn7681(m, l1, b+52, b+48, b+56)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if dQ == 0 {
		goto bV
	}
	hT = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bU, dP)
	a = m.M
	W = hT
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	if W != 0 {
		goto bX
	}
	d = l1
	e = aE
	f = 121
	g = 0
	l = n
	h = j
	i = k
	goto a
bV:
	hU = m.Env.PyObject_GetAttr(m, bU, dP)
	a = m.M
	W = hU
	goto bW
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hV = m.G5
	if W != hV {
		goto ar
	}
	dT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[7])))
	hX = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bV, hX)
	a = m.M
	if aF == 0 {
		goto bY
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		F = aF
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU + 1
	F = aF
as:
	h1 = m.G56
	dX = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+52))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if dZ == 0 {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	if d0 == 0 {
		goto at
	}
	h2 = m.G56
	h3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, h2, F)
	a = m.M
	v = h3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bW = 122
	if v != 0 {
		goto bZ
	}
	d = l1
	e = F
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
ar:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[3])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[7])))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bZ, ih)
	a = m.M
	if aH == ej {
		goto b0
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		G = aH
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = el + 1
	G = aH
av:
	il = *(*int32)(unsafe.Add(a, uint32(G)+4))
	im = m.G43
	if il == im {
		goto b1
	}
	Z = G
	a6 = -2147483648
	a7 = 0
	a8 = bB
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	in = Fn7548(m, Z, a8, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = in
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == es {
		goto K
	}
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto K
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ey == 0 {
		gM = ev
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ez
	io = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[6])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if eB == ez {
		goto b2
	}
	iq = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, b1, eA)
	a = m.M
	r = iq
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	eC = 126
	if r == 0 {
		ct = l1
		cu = eC
		cv = n
		cw = j
		cx = k
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eD + 1
b4:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = is
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	eE = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, iu, b, int32(-2147483646), eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto L
	}
	b2 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		eH = b2
		goto b5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
b5:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aJ != 0 {
		goto b6
	}
	d = l1
	e = eE
	f = eC
	g = 0
	l = n
	h = j
	i = k
	goto a
bY:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto b7
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dV, hZ)
	a = m.M
	if h0 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dW = Fn7558(m, bV)
	a = m.M
	if dW == 0 {
		goto W
	}
	F = dW
	goto as
at:
	if dY == 0 {
		goto b8
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	if h4 != 0 {
		h5 = m.G56
		h6 = Fn7559(m, h5, F)
		a = m.M
		v = h6
		goto au
	}
b8:
	h7 = m.G56
	h8 = Fn7560(m, h7, F)
	a = m.M
	v = h8
	goto au
bZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ia = m.G43
	if h9 == ia {
		goto b9
	}
	P = 0
	X = v
	a4 = bB
	a5 = -2147483648
M:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Y = Fn7548(m, X, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if P == d7 {
		goto N
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto N
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		goto ay
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ec
	if Y != 0 {
		goto ca
	}
	d = l1
	e = ec
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
b9:
	an = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d4 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	bX = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d5 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	if d6 != 0 {
		P = aG
		X = an
		a4 = b
		a5 = bX
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	P = aG
	X = an
	a4 = b
	a5 = bX
	goto M
ca:
	ib = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[6])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ic)+76))
	if ee == 0 {
		goto cd
	}
	id = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, bY, ed, Y)
	a = m.M
	ef = id
ce:
	eg = 0
	if eg <= ef {
		goto cf
	}
	d = l1
	e = eg
	f = bW
	g = 0
	l = n
	h = j
	i = k
	goto a
cd:
	ie = m.Env.PyObject_SetAttr(m, bY, ed, Y)
	a = m.M
	ef = ie
	goto ce
cf:
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ar
b0:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto cg
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, em, ij)
	a = m.M
	if ik == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	en = Fn7558(m, bZ)
	a = m.M
	if en == 0 {
		goto Y
	}
	G = en
	goto av
b1:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eo {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo + 1
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep + 1
ci:
	b0 = 1
	eq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eq {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = er
	if er != 0 {
		Z = aI
		a6 = b0
		a7 = ao
		a8 = b
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = aI
	a6 = b0
	a7 = ao
	a8 = b
	goto J
b2:
	ir = m.Env.PyObject_GetAttr(m, b1, eA)
	a = m.M
	r = ir
	goto b3
b6:
	eJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	bb = 127
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[9])))
	aa = Fn7547(m, iw)
	a = m.M
	if aa == 0 {
		d = l1
		e = ba
		f = bb
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[10])))
	ap = Fn7547(m, iy)
	a = m.M
	if ap == 0 {
		d = l1
		e = ba
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	H = Fn7553(m, aa, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if H == 0 {
		d = l1
		e = ap
		f = bb
		g = aa
		l = n
		h = j
		i = k
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eN {
		goto aC
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eO
	if eO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iA = m.G43
	if iz == iA {
		goto cj
	}
	ab = H
	aK = 0
	bc = -2147483648
	bd = bB
O:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	b4 = Fn7548(m, ab, bd, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	Fn7534(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	if b4 != 0 {
		goto ck
	}
	d = l1
	e = be
	f = bb
	g = 0
	l = n
	h = j
	i = k
	goto a
cj:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
cl:
	eQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eQ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eQ + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	b3 = 1
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eR {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eS
	if eS != 0 {
		ab = ar
		aK = aq
		bc = b3
		bd = b
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ab = ar
	aK = aq
	bc = b3
	bd = b
	goto O
ck:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	iB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if eX == 0 {
		goto cn
	}
	iD = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, b5, eW)
	a = m.M
	I = iD
co:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	b6 = 128
	if I != 0 {
		goto cp
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cn:
	iE = m.Env.PyObject_GetAttr(m, b5, eW)
	a = m.M
	I = iE
	goto co
cp:
	iF = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[11])))
	iG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eZ == 0 {
		goto cq
	}
	iH = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, I, eY)
	a = m.M
	ac = iH
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	if ac != 0 {
		goto cs
	}
	d = l1
	e = be
	f = b6
	g = 0
	l = n
	h = j
	i = k
	goto a
cq:
	iI = m.Env.PyObject_GetAttr(m, I, eY)
	a = m.M
	ac = iI
	goto cr
cs:
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto aE
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iL = m.Env.PyObject_SetItem(m, ac, iJ, iK)
	a = m.M
	if !(b7 <= iL) {
		d = l1
		e = b7
		f = b6
		g = 0
		l = n
		h = j
		i = k
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e4 + 1
ct:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[12])))
	aL = m.Env.PyObject_VectorcallMethod(m, iN, b, int32(-2147483647), bg)
	a = m.M
	Fn7534(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	if aL == bg {
		bh = n
		bi = j
		bj = k
		goto w
	}
	e5 = Fn7680(m, l0, aL, b+60)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if e5 == 1 {
		goto a2
	}
	if e5 != 0 {
		bh = n
		bi = j
		bj = k
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	J = n
	s = j
	t = k
	goto aa
bd:
	iR = m.Env.PyObject_GetAttr(m, b9, fa)
	a = m.M
	K = iR
	goto be
bf:
	iS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[11])))
	iT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fe == 0 {
		goto cu
	}
	iU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, K, fd)
	a = m.M
	w = iU
cv:
	if w != 0 {
		goto cw
	}
	d = l1
	e = fc
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cu:
	iV = m.Env.PyObject_GetAttr(m, K, fd)
	a = m.M
	w = iV
	goto cv
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iW
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aM = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if fi < 1073741824 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
P:
	fm = 0
	if aM != 0 {
		goto cz
	}
	d = l1
	e = fm
	f = ca
	g = 0
	l = J
	h = s
	i = t
	goto a
cy:
	cb = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fk = cb
cB:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto P
cA:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj
	goto cB
cz:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	i0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[6])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fq == 0 {
		goto cC
	}
	i2 = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, cc, fp)
	a = m.M
	ad = i2
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if ad != 0 {
		goto cE
	}
	d = l1
	e = fm
	f = 134
	g = 0
	l = J
	h = s
	i = t
	goto a
cC:
	i3 = m.Env.PyObject_GetAttr(m, cc, fp)
	a = m.M
	ad = i3
	goto cD
cE:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	i4 = m.G5
	if ad == i4 {
		goto k
	}
	i5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[6])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fu == 0 {
		goto cF
	}
	i7 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cd, ft)
	a = m.M
	u = i7
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	fv = 135
	if u == 0 {
		ct = l1
		cu = fv
		cv = J
		cw = s
		cx = t
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fw + 1
cH:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	fx = 0
	aN = m.Env.PyObject_VectorcallMethod(m, jb, b, int32(-2147483646), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto Q
	}
	ce = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		fA = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fz {
		goto Q
	}
	fA = fz
cI:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if aN != 0 {
		goto cJ
	}
	d = l1
	e = fx
	f = fv
	g = 0
	l = J
	h = s
	i = t
	goto a
k:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = jc
cK:
	Q = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Q == 0 {
		goto cL
	}
	jd = m.G5
	if Q != jd {
		goto a7
	}
cL:
	fE = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if fE != 0 {
		cf = fE
		goto cK
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	cl = aO
	at = aO
	ag = aO
	goto Z
cF:
	i8 = m.Env.PyObject_GetAttr(m, cd, ft)
	a = m.M
	u = i8
	goto cG
cJ:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto k
ba:
	jh = m.Env.PyObject_GetAttr(m, cg, fF)
	a = m.M
	L = jh
	goto bb
bc:
	ji = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[11])))
	jj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fI == 0 {
		goto cM
	}
	jk = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, L, fH)
	a = m.M
	y = jk
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y == 0 {
		aw = L
		ax = ch
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	jm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jm
	bk = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[13])))
	aP = m.Env.PyObject_VectorcallMethod(m, jp, b, int32(-2147483645), bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	Fn7534(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	if aP == fO {
		aw = bk
		ax = ch
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	jq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[6])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fS == 0 {
		goto cP
	}
	js = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, ci, fR)
	a = m.M
	af = js
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		goto cR
	}
	aw = bk
	ax = 134
	goto d
cM:
	jl = m.Env.PyObject_GetAttr(m, L, fH)
	a = m.M
	y = jl
	goto cN
cP:
	jt = m.Env.PyObject_GetAttr(m, ci, fR)
	a = m.M
	af = jt
	goto cQ
cR:
	fT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ju = m.G5
	if af == ju {
		goto aP
	}
	jv = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[6])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fW == 0 {
		goto cS
	}
	jx = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, cj, fV)
	a = m.M
	z = jx
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	fX = 135
	if z != 0 {
		goto cU
	}
	aw = 0
	ax = fX
	goto d
aP:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn7683(m, ae, jC, jD, jE)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn7584(m, ae, jF, jG, jH)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	ct = ae
	cu = 131
	cv = bh
	cw = bi
	cx = bj
	goto v
cS:
	jy = m.Env.PyObject_GetAttr(m, cj, fV)
	a = m.M
	z = jy
	goto cT
cU:
	fY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fY + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	jz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[14])))
	aQ = m.Env.PyObject_VectorcallMethod(m, jB, b, int32(-2147483646), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	Fn7534(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto aQ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f1
	if aQ == f1 {
		aw = ck
		ax = fX
		goto d
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f2 {
		goto aR
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f3
	if f3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto aP
a3:
	jM = m.Env.PyObject_GetAttr(m, cm, f6)
	a = m.M
	cn = jM
	goto a4
a6:
	cr = m.G1
	Fn7555(m, cr+69040, 138, cr+729)
	a = m.M
	Fn7681(m, l1, b+36, b+44, b+40)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if gv == 0 {
		goto cW
	}
	jR = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, cs, gu)
	a = m.M
	x = jR
cX:
	gw = 140
	if x == 0 {
		aT = gw
		goto j
	}
	jT = m.G31
	if x == jT {
		goto aS
	}
	jU = m.G30
	if x == jU {
		goto aS
	}
	jV = m.G5
	if x != jV {
		goto cY
	}
aS:
	jW = m.G31
	gy = base.B2i32(x == jW)
cZ:
	gz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	if gy == 0 {
		goto c0
	}
	gB = 141
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[16])))
	aR = Fn7547(m, jY)
	a = m.M
	if aR == 0 {
		aT = gB
		goto j
	}
	bo = 0
	jZ = m.G5
	Fn7589(m, aR, bo, bo, jZ)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gC {
		au = bo
		av = gB
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gD
	gE = 141
	if gD == 0 {
		gJ = aR
		gK = gE
		goto aU
	}
	au = bo
	av = gE
	goto f
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ga = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ga {
		goto aW
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gb
	if gb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gc {
		goto aX
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gd
	if gd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aX:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cl
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	if bm == gf {
		goto R
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gg {
		goto R
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gh
	if gh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	if at == 0 {
		goto S
	}
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto S
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	if ag == 0 {
		goto T
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gk {
		goto T
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gl
	if gl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = J
	if bn == 0 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gn {
		goto U
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gp
	if gp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	if s == 0 {
		goto V
	}
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto V
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if t == 0 {
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto b
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
cW:
	jS = m.Env.PyObject_GetAttr(m, cs, gu)
	a = m.M
	x = jS
	goto cX
cY:
	gx = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gx < 0 {
		au = x
		av = gw
		goto f
	}
	gy = gx
	goto cZ
aU:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	aT = gK
	goto j
c0:
	gF = 143
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[17])))
	aS = Fn7547(m, j1)
	a = m.M
	if aS == 0 {
		aT = gF
		goto j
	}
	bp = 0
	j2 = m.G5
	Fn7589(m, aS, bp, bp, j2)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gG {
		au = bp
		av = gF
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gH
	gI = 143
	if gH != 0 {
		au = bp
		av = gI
		goto f
	}
	gJ = aS
	gK = gI
	goto aU
}
func Fn10262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hv, b, c, hw, hx, cf, hy, hz, hA, hB, cg, bw, hC, ch, hD int32
	var hE, R, hF, ci, cj, X, hG, ck, cl, cm, S, hH, cn, co, Y, cp int32
	var cq, cr, aO, hI, Z, cs, hJ, aP, bx, ct, cu, cv, cw, aA, an, cx int32
	var cy, cz, ao, cA, cB, cC, cD, cE, cF, cG, cH, by, hK, aQ, cI, cJ int32
	var bz, hL, cK, cL, bA, bB, aR, cM, aa, bC, cN, cO, hM, bD, ab, hN int32
	var cP, bE, cQ, bF, cR, hO, aB, aC, aD, ac, cS, cT, hP, hQ, ap, cU int32
	var cV, cW, cX, cY, cZ, c0, bG, c1, c2, aS, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, hR, hS, hT, bH, bI, bJ, di int32
	var dj, dk, dl, dm, dn, do, hU, hV, ad, bK, dp, dq, hW, hX, d, e int32
	var f, g, hY, dr, bL, hZ, ds, h0, h1, aT, h2, dt, bM, h3, du, h4 int32
	var h5, v, bN, dv, h6, h7, aq, bO, dw, dx, dy, h8, h9, ia, ib, ic int32
	var id, ie, ig, dz, dA, ih, ae, ar, dB, dC, dD, ii, dE, bP, ij, dF int32
	var ik, il, dG, dH, dI, T, dJ, im, in, as, bQ, dK, dL, dM, io, ip int32
	var iq, ir, is, it, iu, iv, dN, dO, iw, af, aE, ix, dP, bR, iy, dQ int32
	var iz, iA, ag, dR, dS, dT, dU, dV, dW, B, aU, dX, iB, iC, at, dY int32
	var dZ, d0, d1, d2, d3, d4, bS, d5, d6, aV, d7, d8, d9, iD, iE, au int32
	var ea, eb, ec, ed, ee, ef, eg, bT, eh, ei, ej, D, h, w, x, bU int32
	var ek, iF, el, em, iG, en, bV, iH, eo, iI, iJ, y, ep, eq, iK, iL int32
	var er, bW, iM, es, et, iN, iO, iP, iQ, iR, iS, iT, iU, eu, ev, iV int32
	var z, ew, ex, ey, iW, ez, bX, iX, eA, iY, iZ, eB, eC, eD, ah, eE int32
	var eF, i0, i1, aW, eG, eH, eI, eJ, eK, aX, eL, eM, eN, eO, eP, eQ int32
	var eR, bY, eS, i2, eT, i3, eU, i4, i5, i6, eV, i7, i8, i9, ja, ai int32
	var eW, eX, eY, eZ, e0, e1, e2, jb, aY, e3, e4, bZ, b0, aZ, e5, aF int32
	var l, n, o, p, A, H, a0, a1, e6, e7, e8, a2, e9, fa, fb, a3 int32
	var fc, fd, fe, I, b1, jc, ff, fg, fh, b2, fi, aG, fj, b3, fk, J int32
	var K, b4, jd, fl, b5, je, fm, jf, jg, q, b6, fn, jh, ji, fo, b7 int32
	var jj, fp, fq, jk, jl, jm, jn, jo, jp, jq, jr, fr, fs, js, C, ft int32
	var fu, fv, jt, fw, b8, ju, fx, jv, jw, fy, fz, fA, fB, aj, fC, b9 int32
	var jx, jy, aH, fD, fE, fF, fG, fH, a4, fI, fJ, fK, fL, fM, fN, fO int32
	var av, a5, a6, jz, jA, a7, fP, fQ, fR, fS, fT, fU, ca, aI, aJ, fV int32
	var a8, fW, fX, fY, fZ, f0, f1, a9, f2, f3, f4, ba, f5, f6, f7, bb int32
	var f8, f9, ga, bc, bd, be, bf, bg, bh, bi, gb, gc, r, s, k, t int32
	var u, E, gd, bj, ge, gf, gg, bk, gh, gi, gj, gk, jB, jC, jD, aw int32
	var jE, gl, jF, jG, jH, gm, jI, jJ, jK, jL, ak, gn, gp, gq, gr, gs int32
	var gt, gu, jM, gv, gw, jN, jO, jP, al, F, aK, L, U, V, jQ, jR int32
	var jS, jT, jU, cb, gx, gy, jV, jW, jX, jY, cc, G, ax, N, O, gz int32
	var bl, gA, gB, gC, gD, bm, gE, gF, bn, gG, gH, gI, bo, gJ, gK, gL int32
	var bp, gM, gN, gO, bq, gP, gQ, gR, gS, gT, gU, gV, jZ, gW, j0, gX int32
	var j1, j2, j3, gY, j4, j5, j6, j7, am, gZ, g0, g1, g2, g3, g4, g5 int32
	var j8, br, g6, g7, cd, ce, g8, g9, ha, j9, i, j, bs, hb, hc, ay int32
	var aL, W, aM, bt, hd, he, bu, hf, hg, ka, hh, az, aN, P, kb, hi int32
	var hj int32
	var hk, hl, hm, bv, kc, kd, hn, ho, ke, kf, hp, hq, kg, kh, hr, hs int64
	var ki, kj, ht, hu int64
	var kk, kl, km, kn float64
	_ = jA
	Q = 0
	hv = m.G0
	b = hv - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hw {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	default:
		hi = b
		hj = Q
	}
a6:
	m.G0 = hi + 48
	return hj
d:
	kb = *(*int32)(unsafe.Add(a, uint32(P)+44))
	hi = P
	hj = kb
	goto a6
g:
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = -1
	Fn10033(m, az)
	a = m.M
	P = aN
	goto d
h:
	bt = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if bt == 0 {
		goto r
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hd {
		goto r
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = he
	if he != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if bu == 0 {
		goto s
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hf {
		goto s
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hg
	if hg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	ka = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if ka == 0 {
		az = ay
		aN = W
		goto g
	}
	hh = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, hh+14406, aM, hh+1738)
	a = m.M
	az = ay
	aN = W
	goto g
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs == 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hb {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hc
	if hc != 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ay = l0
	aL = i
	W = b
	aM = j
	goto h
i:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		az = l0
		aN = b
		goto g
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = ha + 1
	az = l0
	aN = b
	goto g
ae:
	if 1073741823 < ce {
		goto i
	}
	g8 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g8
	if g8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto i
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == 0 {
		goto t
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto t
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
t:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo == gI {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bp == gL {
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto v
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	gO = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = aK
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gP
	if bq == gP {
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gQ {
		goto w
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gR
	if gR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	gS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gS {
		goto x
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gT
	if gT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if V == 0 {
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gU {
		goto y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gV
	if gV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if L == 0 {
		goto i
	}
	jZ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[18])))
	j0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(j0)+64))
	if gX != 0 {
		goto a8
	}
	j1 = m.Env.PyObject_Call(m, L, gW, int32(0))
	a = m.M
	am = j1
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto ag
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	g1 = 518
	if am == 0 {
		i = al
		j = g1
		goto a
	}
	g2 = Fn10201(m, l0, am, b+44)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto ah
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if g2 == 1 {
		goto a9
	}
	if g2 != 0 {
		i = al
		j = g1
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cd = g5
	ce = j8
	goto ae
f:
	gz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ax
	if bl == 0 {
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gA {
		goto z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gB
	if gB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gC {
		goto A
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	if gD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bm = 518
	if O == 0 {
		i = G
		j = bm
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gE {
		i = G
		j = bm
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gF
	if gF != 0 {
		i = G
		j = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = G
	j = bm
	goto a
B:
	jQ = m.G31
	if F == jQ {
		goto ai
	}
	jR = m.G30
	if F == jR {
		goto ai
	}
	jS = m.G5
	if F != jS {
		goto ba
	}
ai:
	jT = m.G31
	cb = base.B2i32(F == jT)
bb:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if cb < 0 {
		G = al
		ax = aK
		N = U
		O = V
		goto f
	}
	if cb != 0 {
		goto a7
	}
	jV = m.Env.PyThreadState_Get(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10050(m, jV, jW, jX, jY)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	G = al
	ax = aK
	N = U
	O = V
	goto f
c:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gd
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == gd {
		goto C
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ge {
		goto C
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf
	if gf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == gg {
		goto D
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto D
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gj
	gk = m.G1
	Fn10022(m, gk+14248, E, gk+1738)
	a = m.M
	Fn10204(m, r, b+40, b+36, b+32)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jD
	aw = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if aw == gj {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jE)+64))
	if gl != 0 {
		goto bc
	}
	jF = m.Env.PyObject_Call(m, k, aw, int32(0))
	a = m.M
	ak = jF
ak:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
am:
	if ak == 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	gs = Fn10201(m, l0, ak, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	if gs == 1 {
		goto bd
	}
	if gs != 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	al = r
	F = jM
	aK = s
	L = gv
	U = t
	V = u
	goto B
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	r = bc
	s = be
	k = bf
	t = bg
	u = bh
	E = bi
	goto c
b:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1 == a0 {
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a2 == e8 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
F:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a3 == fb {
		goto G
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	fe = *(*int32)(unsafe.Add(a, uint32(H)+92))
	I = *(*int32)(unsafe.Add(a, uint32(fe)))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	if I == b1 {
		goto be
	}
	jc = m.G5
	if I != jc {
		goto bf
	}
be:
	ff = 0
	if I == ff {
		goto H
	}
	fg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fg {
		goto H
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fh
	if fh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	fk = 0
	J = fk
	K = fk
	b4 = ff
bg:
	Fn10204(m, H, b+28, b+24, b+20)
	a = m.M
	jd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[19])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	je = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fm == 0 {
		goto bh
	}
	jf = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, b5, fl)
	a = m.M
	q = jf
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	b6 = 530
	if q != 0 {
		goto bj
	}
	aI = 0
	aJ = b6
I:
	fV = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = b4
	if a8 == 0 {
		goto J
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fW {
		goto J
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fX
	if fX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if J == 0 {
		goto L
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a9 == 0 {
		goto M
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
M:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ba == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f7
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bb == f7 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga
	if aI == ga {
		r = H
		s = l
		k = n
		t = o
		u = p
		E = aJ
		goto c
	}
	bc = H
	bd = aI
	be = l
	bf = n
	bg = o
	bh = p
	bi = aJ
	goto ao
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	az = l0
	aN = b
	goto g
ap:
	if 1073741823 < b0 {
		aF = aZ
		goto j
	}
	e5 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e5
	if e5 != 0 {
		aF = aZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aF = aZ
	goto j
e:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ek {
		el = bU
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ek + 1
	iF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	el = iF
bk:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = em
	iG = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[19])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if eo == em {
		goto bl
	}
	iI = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, bV, en)
	a = m.M
	y = iI
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	ep = 530
	if y == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iK = m.G36
	iL = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[20])))
	if eq != iK {
		goto bn
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bW&1 == 0 {
		goto bo
	}
	iM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	z = iM
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if z == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey
	iW = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[19])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if eA == ey {
		goto bp
	}
	iY = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, bX, ez, z)
	a = m.M
	eB = iY
bq:
	if 0 <= eB {
		goto br
	}
	bc = l1
	bd = z
	be = D
	bf = h
	bg = w
	bh = x
	bi = 530
	goto ao
ar:
	hY = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[19])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if ds == 0 {
		goto bs
	}
	h0 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, bL, dr)
	a = m.M
	aT = h0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	if aT != 0 {
		goto bu
	}
	l = d
	n = e
	o = f
	p = g
	A = 521
	goto b
p:
	i = l1
	j = 518
	goto a
bv:
	hW = m.G4
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	m.Env.PyErr_SetObject(m, hX, cj)
	a = m.M
	goto p
l:
	bK = 518
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		i = l1
		j = bK
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		i = l1
		j = bK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = l1
	j = bK
	goto a
bw:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetObject(m, hV, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ad = S
	goto l
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dm
	if l2 == dm {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dn {
		aF = dl
		goto j
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = do
	bZ = l2
	b0 = do
	aZ = dl
	goto ap
a4:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk
	cd = l2
	ce = dk
	goto ae
a3:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bv
	hS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	if l2 == 0 {
		G = l1
		ax = bH
		N = bI
		O = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < di {
		al = l1
		F = l2
		aK = bH
		L = dh
		U = bI
		V = bJ
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
	al = l1
	F = l2
	aK = bH
	L = dh
	U = bI
	V = bJ
	goto B
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hm
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hm
	if l2 != 0 {
		D = dg
		h = de
		w = dd
		x = df
		goto e
	}
	l = dg
	n = de
	o = dd
	p = df
	A = 527
	goto b
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hl
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hl
	if l2 != 0 {
		D = dc
		h = da
		w = c9
		x = db
		goto e
	}
	l = dc
	n = da
	o = c9
	p = db
	A = 525
	goto b
a0:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hk
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hk
	if l2 != 0 {
		d = c8
		e = c6
		f = c5
		g = c7
		goto ar
	}
	r = l1
	s = c8
	k = c6
	t = c5
	u = c7
	E = 519
	goto c
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cN {
		goto as
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	if cO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bD = hM
bx:
	ab = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ab == 0 {
		goto by
	}
	hN = m.G5
	if ab != hN {
		goto bz
	}
by:
	cP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if cP != 0 {
		bD = cP
		goto bx
	}
	bE = 0
	aB = bE
	aC = bE
	aD = bE
bA:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS + 1
bB:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, hQ, b+8, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	cX = 519
	if ap == cW {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	cY = Fn10201(m, l0, ap, b+44)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if cY == 1 {
		goto bC
	}
	if cY != 0 {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c1 {
		goto av
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = c2
	if c2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aB
	e = aa
	f = aC
	g = aD
	goto ar
aw:
	if 1073741823 < bB {
		aa = aR
		goto q
	}
	cM = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM
	if cM != 0 {
		aa = aR
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aa = aR
	goto q
aZ:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if l2 == 0 {
		ad = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cK {
		aa = bz
		goto q
	}
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cL
	bA = l2
	bB = cL
	aR = bz
	goto aw
aY:
	hx = m.G5
	if l2 == hx {
		goto bD
	}
	cf = 511
	if l2 == 0 {
		i = l1
		j = cf
		goto a
	}
	hy = m.G1
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+78268)
	a = m.M
	i = l1
	j = cf
	goto a
bD:
	hB = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[22])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if ch == 0 {
		goto bE
	}
	hD = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bw, cg)
	a = m.M
	R = hD
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto bG
	}
	ay = l0
	aL = l1
	W = b
	aM = 518
	goto h
bE:
	hE = m.Env.PyObject_GetAttr(m, bw, cg)
	a = m.M
	R = hE
	goto bF
bG:
	hF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[23])))
	X = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if X == 0 {
		goto bv
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hG)+136))
	if ck != 0 {
		goto bH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		S = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cl + 1
	S = X
ax:
	hH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[24])))
	Y = m.Env.X_PyType_Lookup(m, cn, co)
	a = m.M
	if Y == 0 {
		goto bw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+136))
	if cq != 0 {
		goto bI
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = Y
	cs = cp
bK:
	hJ = m.G43
	if cs == hJ {
		goto bL
	}
	aA = Z
	an = 0
	cx = b + 12
	cy = -2147483648
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn10021(m, aA, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if an == cz {
		goto P
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	cC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cC {
		goto ay
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD
	if cD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE
	if ao == cE {
		ad = S
		goto l
	}
	cF = Fn10201(m, l0, ao, b+44)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto az
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cF == 1 {
		goto bN
	}
	if cF != 0 {
		ad = S
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = by
	bB = hK
	aR = S
	goto aw
bH:
	cm = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, X, R, ci)
	a = m.M
	if cm == 0 {
		goto p
	}
	S = cm
	goto ax
bI:
	aO = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, Y, R, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO == 0 {
		ad = S
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Z = aO
	cs = hI
	goto bK
bL:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ct {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct + 1
bO:
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto aA
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	aA = aP
	an = bx
	cx = b + 8
	cy = 1
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
bQ:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
bR:
	hO = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	aB = ab
	aC = bF
	aD = hO
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bs:
	h1 = m.Env.PyObject_GetAttr(m, bL, dr)
	a = m.M
	aT = h1
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	h2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[19])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if du == 0 {
		goto bS
	}
	h4 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, bM, dt)
	a = m.M
	v = h4
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bN = 522
	if v == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = m.G36
	h7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[20])))
	if dv != h6 {
		goto bU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bO&1 == 0 {
		goto bV
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = aq
bX:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	ii = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[19])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if dF == dD {
		goto bY
	}
	ik = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, bP, dE, ar)
	a = m.M
	dG = ik
bZ:
	if dG < 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto aC
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	im = m.G36
	in = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[20])))
	if dJ != im {
		goto b0
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bQ&1 == 0 {
		goto b1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dK + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	aE = as
b3:
	ix = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[25])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dQ == 0 {
		goto b4
	}
	iz = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bR, dP)
	a = m.M
	ag = iz
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	dR = 523
	if ag == 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dS = Fn10263(m, aE, ag)
	a = m.M
	if dS < 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		goto b6
	}
	if 1073741823 < aU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
b7:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dX
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	at = m.Env.PyObject_VectorcallMethod(m, iC, b+8, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0
	d1 = 525
	if at == d0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	d2 = Fn10201(m, l0, at, b+44)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto aG
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d2 == 1 {
		goto b8
	}
	if d2 != 0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d5 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6
	if d6 != 0 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ej = bS
b9:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	D = d
	h = e
	w = f
	x = g
	goto e
bS:
	h5 = m.Env.PyObject_GetAttr(m, bM, dt)
	a = m.M
	v = h5
	goto bT
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if ae == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	ar = ae
	goto bX
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dx != 0 {
		goto cb
	}
	dA = dz
cc:
	ih = m.Env.PyLong_FromLong(m, dA+1)
	a = m.M
	ae = ih
	goto m
bU:
	id = m.G35
	if dv != id {
		goto cd
	}
	kk = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(kk, float64(1)))
	a = m.M
	ae = ie
	goto m
bV:
	dx = bO & 2
	dy = int32(uint32(bO) >> 3)
	if dy == 1 {
		goto ca
	}
	if dy != 2 {
		goto ce
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	hn = kc<<30 | kd
	if dx != 0 {
		goto cf
	}
	ho = hn
cg:
	h8 = m.Env.PyLong_FromLongLong(m, ho+1)
	a = m.M
	ae = h8
	goto m
ce:
	h9 = m.G36
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, v, aq)
	a = m.M
	ae = ic
	goto m
cf:
	ho = 0 - hn
	goto cg
cd:
	ig = m.Env.PyNumber_InPlaceAdd(m, v, aq)
	a = m.M
	ae = ig
	goto m
cb:
	dA = 0 - dz
	goto cc
bY:
	il = m.Env.PyObject_SetAttr(m, bP, dE, ar)
	a = m.M
	dG = il
	goto bZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		aE = af
		goto b3
	}
	l = d
	n = e
	o = f
	p = g
	A = 523
	goto b
ch:
	dN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dL != 0 {
		goto ci
	}
	dO = dN
cj:
	iw = m.Env.PyLong_FromLong(m, dO+1)
	a = m.M
	af = iw
	goto n
b0:
	it = m.G35
	if dJ != it {
		goto ck
	}
	kl = *(*float64)(unsafe.Add(a, uint32(T)+8))
	iu = m.Env.PyFloat_FromDouble(m, base.F64_add(kl, float64(1)))
	a = m.M
	af = iu
	goto n
b1:
	dL = bQ & 2
	dM = int32(uint32(bQ) >> 3)
	if dM == 1 {
		goto ch
	}
	if dM != 2 {
		goto cl
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(T)+16)))
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(T)+12)))
	hp = ke<<30 | kf
	if dL != 0 {
		goto cm
	}
	hq = hp
cn:
	io = m.Env.PyLong_FromLongLong(m, hq+1)
	a = m.M
	af = io
	goto n
cl:
	ip = m.G36
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+48))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, as)
	a = m.M
	af = is
	goto n
cm:
	hq = 0 - hp
	goto cn
ck:
	iv = m.Env.PyNumber_Add(m, T, as)
	a = m.M
	af = iv
	goto n
ci:
	dO = 0 - dN
	goto cj
b4:
	iA = m.Env.PyObject_GetAttr(m, bR, dP)
	a = m.M
	ag = iA
	goto b5
b6:
	if 1073741823 < aU {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
co:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	au = m.Env.PyObject_VectorcallMethod(m, iE, b+8, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	ed = 527
	if au == ec {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	ee = Fn10201(m, l0, au, b+44)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ee == 1 {
		goto cp
	}
	if ee != 0 {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eh {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ei
	if ei == 0 {
		ej = bT
		goto b9
	}
	D = d
	h = e
	w = f
	x = g
	goto e
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		goto S
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d8
	if d8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn10043(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
bl:
	iJ = m.Env.PyObject_GetAttr(m, bV, en)
	a = m.M
	y = iJ
	goto bm
cq:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if es != 0 {
		goto cr
	}
	ev = eu
cs:
	iV = m.Env.PyLong_FromLong(m, ev+-1)
	a = m.M
	z = iV
	goto k
bn:
	iS = m.G35
	if eq != iS {
		goto ct
	}
	km = *(*float64)(unsafe.Add(a, uint32(y)+8))
	iT = m.Env.PyFloat_FromDouble(m, base.F64_add(km, float64(-1)))
	a = m.M
	z = iT
	goto k
bo:
	es = bW & 2
	et = int32(uint32(bW) >> 3)
	if et == 1 {
		goto cq
	}
	if et != 2 {
		goto cu
	}
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hr = kg<<30 | kh
	if es != 0 {
		goto cv
	}
	hs = hr
cw:
	iN = m.Env.PyLong_FromLongLong(m, hs+-1)
	a = m.M
	z = iN
	goto k
cu:
	iO = m.G36
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+48))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iR = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, y, er)
	a = m.M
	z = iR
	goto k
cv:
	hs = 0 - hr
	goto cw
ct:
	iU = m.Env.PyNumber_InPlaceSubtract(m, y, er)
	a = m.M
	z = iU
	goto k
cr:
	ev = 0 - eu
	goto cs
bp:
	iZ = m.Env.PyObject_SetAttr(m, bX, ez, z)
	a = m.M
	eB = iZ
	goto bq
br:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE + 1
cx:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	aW = m.Env.PyObject_VectorcallMethod(m, i1, b+8, int32(-2147483647), eF)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eG {
		goto aK
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if aW == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = 532
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if aX == eL {
		goto T
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		goto T
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if h == eS {
		aF = bY
		goto j
	}
	i2 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[18])))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i3)+64))
	if eU != 0 {
		goto cy
	}
	i4 = m.Env.PyObject_Call(m, h, eT, int32(0))
	a = m.M
	ai = i4
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto aN
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	eY = 518
	if ai == 0 {
		i = l1
		j = eY
		goto a
	}
	eZ = Fn10201(m, l0, ai, b+44)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	if eZ == 1 {
		goto cz
	}
	if eZ != 0 {
		i = l1
		j = eY
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(e2)))
	bZ = e2
	b0 = jb
	aZ = bY
	goto ap
cy:
	i5 = m.G1
	i6 = m.Env.Py_EnterRecursiveCall(m, i5+19374)
	a = m.M
	if i6 != 0 {
		goto aP
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, h, eT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		ai = eV
		goto aM
	}
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 != 0 {
		goto aP
	}
	i8 = m.G1
	i9 = m.G12
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	m.Env.PyErr_SetString(m, ja, i8+55649)
	a = m.M
aP:
	ai = 0
	goto aM
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto W
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fi + 1
cA:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != 0 {
		goto cB
	}
	b3 = 0
aQ:
	J = b3
	K = b2
	b4 = I
	goto bg
cB:
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		b3 = aG
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fj + 1
	b3 = aG
	goto aQ
bh:
	jg = m.Env.PyObject_GetAttr(m, b5, fl)
	a = m.M
	q = jg
	goto bi
bj:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jh = m.G36
	ji = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[20])))
	if fn != jh {
		goto cC
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b7&1 == 0 {
		goto cD
	}
	jj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	C = jj
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C == 0 {
		aI = q
		aJ = b6
		goto I
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ft {
		goto aR
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fu
	if fu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	jt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[19])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if fx == fv {
		goto cE
	}
	jv = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, b8, fw, C)
	a = m.M
	fy = jv
cF:
	fz = 0
	if fy < fz {
		aI = fz
		aJ = b6
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fC + 1
cG:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	aH = m.Env.PyObject_VectorcallMethod(m, jy, b+8, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fD {
		goto aT
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fE
	if fE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aH != 0 {
		goto cH
	}
	aI = b9
	aJ = 532
	goto I
cI:
	fr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fp != 0 {
		goto cJ
	}
	fs = fr
cK:
	js = m.Env.PyLong_FromLong(m, fs+-1)
	a = m.M
	C = js
	goto o
cC:
	jp = m.G35
	if fn != jp {
		goto cL
	}
	kn = *(*float64)(unsafe.Add(a, uint32(q)+8))
	jq = m.Env.PyFloat_FromDouble(m, base.F64_add(kn, float64(-1)))
	a = m.M
	C = jq
	goto o
cD:
	fp = b7 & 2
	fq = int32(uint32(b7) >> 3)
	if fq == 1 {
		goto cI
	}
	if fq != 2 {
		goto cM
	}
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	ht = ki<<30 | kj
	if fp != 0 {
		goto cN
	}
	hu = ht
cO:
	jk = m.Env.PyLong_FromLongLong(m, hu+-1)
	a = m.M
	C = jk
	goto o
cM:
	jl = m.G36
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+48))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jo = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, q, fo)
	a = m.M
	C = jo
	goto o
cN:
	hu = 0 - ht
	goto cO
cL:
	jr = m.Env.PyNumber_InPlaceSubtract(m, q, fo)
	a = m.M
	C = jr
	goto o
cJ:
	fs = 0 - fr
	goto cK
cE:
	jw = m.Env.PyObject_SetAttr(m, b8, fw, C)
	a = m.M
	fy = jw
	goto cF
cH:
	fF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fF {
		goto aU
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fG
	if fG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	fH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = b4
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	if a4 == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	if K == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if J == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 == 0 {
		goto aV
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if jz == av {
		goto aV
	}
	jA = m.Env.PyException_SetTraceback(m, a6, av)
	a = m.M
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = a6
	if a7 == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if a5 == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if av == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	r = H
	s = l
	k = n
	t = o
	u = p
	E = A
	goto c
bc:
	jG = m.G1
	jH = m.Env.Py_EnterRecursiveCall(m, jG+19374)
	a = m.M
	if jH != 0 {
		goto aW
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, k, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ak = gm
		goto ak
	}
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		goto aW
	}
	jJ = m.G1
	jK = m.G12
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.Env.PyErr_SetString(m, jL, jJ+55649)
	a = m.M
aW:
	ak = 0
	goto ak
bd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gw
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	jP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jP
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
ba:
	jU = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cb = jU
	goto bb
a8:
	j2 = m.G1
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+19374)
	a = m.M
	if j3 != 0 {
		goto aX
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, L, gW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gY != 0 {
		am = gY
		goto af
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto aX
	}
	j5 = m.G1
	j6 = m.G12
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+55649)
	a = m.M
aX:
	am = 0
	goto af
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g6 {
		goto ad
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g7
	if g7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
}
func Fn11057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gK, b, bX, gL, aM, bY, bg, bZ, bh, b0, gM, gN, bi, b1, bj, b2 int32
	var aN, gO, gP, gQ, gR, gS, b3, bk, bl, b4, gT, b5, b6, bm, aa, ab int32
	var gU, gV, gW, gX, b7, c, d, F, b8, bn, gY, gZ, g0, g1, aO, g2 int32
	var b9, g3, ca, g4, cb, g5, g6, O, bo, bp, g7, as, cc, g8, g9, ha int32
	var bq, at, cd, ce, cf, hb, hc, au, cg, ch, aP, hd, he, ac, ci, cj int32
	var aQ, ck, cl, hf, cm, hg, cn, hh, hi, u, co, hj, hk, hl, hm, cp int32
	var cq, cr, cs, ct, br, hn, ho, hp, hq, ad, aR, ae, cu, cv, hr, cw int32
	var hs, cx, ht, hu, Q, cy, cz, bs, hv, cA, hw, hx, hy, hz, af, aS int32
	var ag, cB, cC, hA, hB, hC, hD, cD, cE, cF, cG, cH, cI, hE, cJ, hF int32
	var cK, hG, hH, v, hI, hJ, hK, hL, cL, cM, cN, cO, cP, cQ, hM, aT int32
	var hN, cR, hO, hP, R, cS, hQ, bt, hR, av, cT, cU, hS, hT, hU, cV int32
	var G, hV, cW, hW, cX, hX, hY, S, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, hZ, bu, h0, aw, da, db, h1, h2, h3, dc, H, h4 int32
	var dd, h5, de, h6, h7, D, df, dg, dh, h8, h9, aU, aV, di, dj, dk int32
	var dl, ax, ah, dm, dn, ia, ib, ay, do, dp, dq, dr, ds, dt, du, ic int32
	var dv, id, dw, ie, ig, l, dx, bv, dy, ih, ii, ai, bw, dz, dA, dB int32
	var ij, ik, il, im, in, io, ip, iq, dC, dD, ir, T, is, dE, it, iu int32
	var w, dF, dG, iv, iw, ix, iy, dH, dI, dJ, dK, dL, bx, x, iz, by int32
	var U, iA, dM, bz, dN, bA, dO, iB, P, n, o, iC, dP, iD, dQ, iE int32
	var iF, y, dR, iG, iH, i, dS, bB, dT, dU, dV, dW, aj, bC, dX, iI int32
	var iJ, iK, dY, dZ, d0, d1, iL, az, bD, d2, d3, ak, iM, aW, d4, d5 int32
	var p, d6, d7, d8, d9, iN, iO, iP, iQ, ea, aA, aB, iR, k, iS, V int32
	var iT, z, iU, iV, iW, aC, bE, bF, eb, ec, bG, bH, ed, bI, iX, bJ int32
	var ee, iY, ef, bK, eg, bL, bM, eh, ei, bN, ej, iZ, q, aX, i0, i1 int32
	var i2, i3, aY, ek, W, el, em, en, eo, aZ, ep, eq, er, es, et, eu int32
	var i4, ev, i5, i6, i7, i8, i9, ew, ex, ey, ez, ja, jb, jc, jd, je int32
	var jf, jg, eA, r, eB, eC, eD, jh, ji, a0, eE, eF, eG, eH, jj, eI int32
	var jk, bO, eJ, eK, bP, eL, eM, eN, bQ, eO, eP, eQ, eR, a1, eS, eT int32
	var jl, jm, jn, jo, jp, jq, bR, eU, eV, eW, eX, eY, eZ, a2, al, am int32
	var an, e0, jr, e1, js, e2, e3, e4, e5, e6, e7, aD, aE, e8, a3, e9 int32
	var fa, fb, fc, jt, fd, ju, fe, jv, jw, ff, fg, s, t, fh, jx, fi int32
	var jy, fj, jz, jA, X, fk, bS, jB, fl, jC, fm, jD, jE, ao, jF, jG int32
	var aF, fn, fo, fp, fq, fr, fs, ft, fu, fv, A, j, jH, fw, jI, fx int32
	var jJ, jK, E, fy, jL, jM, fz, a4, fA, jN, fB, jO, jP, jQ, bT, a5 int32
	var fC, fD, bU, fE, fF, jR, fG, jS, fH, jT, jU, bV, fI, ap, aG, Y int32
	var fJ, fK, fL, fM, jV, fN, jW, fO, jX, jY, fP, fQ, fR, fS, fT, bW int32
	var jZ, j0, aH, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aq, f3, f4, f5 int32
	var j1, f6, j2, f7, j3, j4, f8, f9, ga, gb, gc, gd, ge, gf, gg, ar int32
	var aI, I, J, e, f, g, h, j5, gh, aJ, gi, gj, gk, gl, gm, a6 int32
	var Z, a7, a8, a9, gn, gp, gq, gr, ba, gs, gt, gu, K, L, N, gv int32
	var gw, B, C, gx, gy, bb, gz, gA, bc, gB, gC, aK, bd, j6, j7, j8 int32
	var be, gD, gE, bf, gF, gG, gH, aL int32
	var j9, ka, kb, gI, gJ int64
	var kc float64
	_, _ = gQ, j8
	gK = m.G0
	b = gK - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bX = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j9 = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	if l3 == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 30434
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aN+123345, b)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	gH = m.G1
	Fn10781(m, gH+70342, 1060, gH+933)
	a = m.M
	aL = 0
l:
	m.G0 = b + 112
	return aL
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gD {
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gE
	if gE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 30434
	j6 = m.G10
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, bd+123345, b+32)
	a = m.M
	goto j
aS:
	aK = aa + 2
	goto g
aT:
	aK = aa + 3
	goto g
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 + 1
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	gZ = m.G38
	if bn == gZ {
		goto n
	}
	if gY&134217728 != 0 {
		goto n
	}
	g0 = m.G38
	g1 = m.Env.PyType_IsSubtype(m, bn, g0)
	a = m.M
	if g1 != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = m.G82
	if aO == g2 {
		goto n
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	g3 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[31])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if cb == b9 {
		goto aV
	}
	g5 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, aO, ca)
	a = m.M
	O = g5
aW:
	bo = 0
	bp = 1063
	if O != 0 {
		goto aX
	}
	e = d
	f = 0
	g = bo
	h = bp
a:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gh = e
	aJ = j5
	gi = f
	gj = g
	gk = h
aY:
	if aJ == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	a6 = gh
	Z = gi
	a7 = gj
	a8 = gk
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 0 {
		goto v
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gn {
		goto v
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto w
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto x
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gs {
		goto x
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gt
	if gt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	gu = m.G1
	Fn10781(m, gu+70342, a8, gu+933)
	a = m.M
	K = a6
	L = 0
	N = a7
h:
	if N == 0 {
		B = K
		C = L
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		B = K
		C = L
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		B = K
		C = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = K
	C = L
d:
	if B == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == 0 {
		aL = C
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		aL = C
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		aL = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = C
	goto l
Q:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bm = l2
		goto aZ
	}
	bk = l2
	bl = b + 56 + l2<<2
	b4 = b3
a0:
	gT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gT == 0 {
		aK = bk
		goto g
	}
	b5 = bk + 1
	b6 = b4 + -1
	if b6 != 0 {
		bk = b5
		bl = bl + 4
		b4 = b6
		goto a0
	}
	bm = b5
aZ:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bm
	ab = b + 56 + bm<<2
a1:
	gU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gU == 0 {
		aK = aa
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gV != 0 {
		goto a2
	}
	aK = aa + 1
	goto g
aP:
	gR = m.G1
	gS = Fn10947(m, l3, bY, b+64, b+56, l2, aM, gR+70611)
	a = m.M
	if gS < 0 {
		goto j
	}
	goto Q
O:
	if l2 != 2 {
		goto aR
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b1 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	goto m
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	gM = m.G1
	gN = Fn10947(m, l3, bY, b+64, b+56, l2, aM, gM+70611)
	a = m.M
	if gN < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bZ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	goto P
a2:
	gW = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gW == 0 {
		goto aS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gX == 0 {
		goto aT
	}
	b7 = aa + 4
	if b7 != 2 {
		aa = b7
		ab = ab + 16
		goto a1
	}
	goto m
c:
	a6 = d
	Z = 0
	a7 = I
	a8 = J
	goto u
n:
	hf = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[32])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cn == 0 {
		goto a7
	}
	hh = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	u = hh
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	co = 0
	if u != 0 {
		goto a9
	}
	I = co
	J = 1064
	goto c
aV:
	g6 = m.Env.PyObject_GetAttr(m, aO, ca)
	a = m.M
	O = g6
	goto aW
aX:
	g7 = m.G1
	as = m.Env.PyObject_Repr(m, O)
	a = m.M
	if as == 0 {
		cc = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
		e = d
		f = O
		g = cc
		h = bp
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[33])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ha = m.G17
	if g9 != ha {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = as
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	cf = 1062
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[34])))
	au = m.Env.PyUnicode_Concat(m, hc, at)
	a = m.M
	if au != 0 {
		goto bc
	}
	e = d
	f = 0
	g = bo
	h = cf
	goto a
ba:
	bq = Fn10985(m, as, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	if bq == 0 {
		e = d
		f = O
		g = bo
		h = bp
		goto a
	}
	at = bq
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	ac = Fn10786(m, he, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	if ac == 0 {
		e = d
		f = aP
		g = 0
		h = cf
		goto a
	}
	aQ = 0
	Fn10831(m, ac, aQ, aQ, aQ)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = aQ
	J = 1062
	goto c
a7:
	hi = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	u = hi
	goto a8
a9:
	hj = m.G31
	if u == hj {
		goto V
	}
	hk = m.G30
	if u == hk {
		goto V
	}
	hl = m.G5
	if u != hl {
		goto bd
	}
V:
	hm = m.G31
	cr = base.B2i32(u == hm)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cr == 0 {
		goto bf
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	ad = Fn10786(m, hq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	aR = 1065
	if ad == br {
		I = br
		J = aR
		goto c
	}
	ae = 0
	Fn10831(m, ad, ae, ae, ae)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		ar = ae
		aI = aR
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		ar = ae
		aI = aR
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = ae
	aI = aR
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	I = ar
	J = aI
	goto c
bd:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cp <= cq {
		cr = cq
		goto be
	}
	e = d
	f = cp
	g = 0
	h = 1064
	goto a
bf:
	hr = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[36])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cx == 0 {
		goto bg
	}
	ht = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	Q = ht
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q != 0 {
		goto bi
	}
	I = co
	J = 1066
	goto c
bg:
	hu = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	Q = hu
	goto bh
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	hv = m.G5
	if Q == hv {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	af = Fn10786(m, hz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	aS = 1067
	if af == cA {
		I = bs
		J = aS
		goto c
	}
	ag = 0
	Fn10831(m, af, ag, ag, ag)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		ar = ag
		aI = aS
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		ar = ag
		aI = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = ag
	J = aS
	goto c
bj:
	hA = m.G31
	if d == hA {
		goto Y
	}
	hB = m.G30
	if d == hB {
		goto Y
	}
	hC = m.G5
	if d != hC {
		goto bk
	}
Y:
	hD = m.G31
	cF = base.B2i32(d == hD)
bl:
	if cF != 0 {
		goto bm
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		B = d
		C = cG
		goto d
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	B = d
	C = cI
	goto d
bk:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cD <= cE {
		cF = cE
		goto bl
	}
	e = d
	f = cD
	g = 0
	h = 1068
	goto a
bm:
	hE = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[38])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if cK == 0 {
		goto bn
	}
	hG = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	v = hG
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bp
	}
	I = bs
	J = 1071
	goto c
bn:
	hH = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	v = hH
	goto bo
bp:
	hI = m.G31
	if v == hI {
		goto Z
	}
	hJ = m.G30
	if v == hJ {
		goto Z
	}
	hK = m.G5
	if v != hK {
		goto bq
	}
Z:
	hL = m.G31
	cN = base.B2i32(v == hL)
br:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cN == cQ {
		goto bs
	}
	hN = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[38])))
	if aT == 0 {
		goto bt
	}
	hO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	R = hO
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bv
	}
	I = 0
	J = 1072
	goto c
bq:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cL <= cM {
		cN = cM
		goto br
	}
	e = d
	f = cL
	g = 0
	h = 1071
	goto a
ab:
	gg = 0
	e = d
	f = gg
	g = gg
	h = 1072
	goto a
ac:
	gf = 0
	e = d
	f = gf
	g = gf
	h = 1073
	goto a
ad:
	f3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f3 {
		goto ae
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f4
	if f4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f5
	j1 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[38])))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j2)+76))
	if f7 == f5 {
		goto bw
	}
	j3 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, c, f6, aq)
	a = m.M
	f8 = j3
bx:
	f9 = 0
	if f9 <= f8 {
		goto by
	}
	e = d
	f = f9
	g = 0
	h = bv
	goto a
bs:
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[39])))
	if aT == 0 {
		goto bz
	}
	it = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	w = it
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	dF = 1077
	if w != 0 {
		goto bB
	}
	dG = 0
	e = d
	f = dG
	g = dG
	h = dF
	goto a
bt:
	hP = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	R = hP
	goto bu
bv:
	cS = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[40])))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41])))
	hR = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, bt, hR)
	a = m.M
	if av == 0 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cT {
		G = av
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cT + 1
	G = av
af:
	hV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[42])))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cX == 0 {
		goto bD
	}
	hX = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, G, cW)
	a = m.M
	S = hX
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = 1072
	if S != 0 {
		goto bF
	}
	e = d
	f = G
	g = 0
	h = cY
	goto a
bC:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bG
	}
	hS = m.G11
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, cU, hT)
	a = m.M
	if hU == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cV = Fn10802(m, bt)
	a = m.M
	if cV == 0 {
		goto ab
	}
	G = cV
	goto af
bD:
	hY = m.Env.PyObject_GetAttr(m, G, cW)
	a = m.M
	S = hY
	goto bE
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	c1 = 0
	c2 = Fn11058(m, R, S)
	a = m.M
	if !(c1 <= c2) {
		e = d
		f = c1
		g = 0
		h = cY
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	if c2 == c7 {
		goto p
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	c9 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[40])))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hZ, bu, h0)
	a = m.M
	if aw == c8 {
		goto bH
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		H = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = da + 1
	H = aw
aj:
	h4 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[44])))
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if de == 0 {
		goto bI
	}
	h6 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, H, dd)
	a = m.M
	D = h6
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	df = 1073
	if D != 0 {
		goto bK
	}
	e = d
	f = H
	g = 0
	h = df
	goto a
p:
	ic = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[38])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if dw == 0 {
		goto bL
	}
	ie = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	l = ie
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	dx = 0
	bv = 1074
	if l != 0 {
		goto bN
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bH:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bO
	}
	h1 = m.G11
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, db, h2)
	a = m.M
	if h3 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dc = Fn10802(m, bu)
	a = m.M
	if dc == 0 {
		goto ac
	}
	H = dc
	goto aj
bI:
	h7 = m.Env.PyObject_GetAttr(m, H, dd)
	a = m.M
	D = h7
	goto bJ
bK:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bP
	}
	ax = D
	ah = 0
	dm = b + 68
	dn = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ay = Fn10786(m, ax, dm, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ah == 0 {
		goto A
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto A
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay != 0 {
		goto bR
	}
	e = d
	f = dq
	g = 0
	h = df
	goto a
bP:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = di + 1
bS:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dj + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	ax = aV
	ah = aU
	dm = b + 64
	dn = 2
	goto bQ
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bL:
	ig = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	l = ig
	goto bM
bN:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ih = m.G36
	ii = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[46])))
	if dy != ih {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bw&1 == 0 {
		goto bV
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aq = ai
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T != 0 {
		aq = T
		goto ad
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bX:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dA != 0 {
		goto bY
	}
	dD = dC
bZ:
	ir = m.Env.PyLong_FromLong(m, dD+1)
	a = m.M
	T = ir
	goto i
bU:
	io = m.G35
	if dy != io {
		goto b0
	}
	kc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ip = m.Env.PyFloat_FromDouble(m, base.F64_add(kc, float64(1)))
	a = m.M
	T = ip
	goto i
bV:
	dA = bw & 2
	dB = int32(uint32(bw) >> 3)
	if dB == 1 {
		goto bX
	}
	if dB != 2 {
		goto b1
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	gI = ka<<30 | kb
	if dA != 0 {
		goto b2
	}
	gJ = gI
b3:
	ij = m.Env.PyLong_FromLongLong(m, gJ+1)
	a = m.M
	T = ij
	goto i
b1:
	ik = m.G36
	il = *(*int32)(unsafe.Add(a, uint32(ik)+48))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.T0[im].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	T = in
	goto i
b2:
	gJ = 0 - gI
	goto b3
b0:
	iq = m.Env.PyNumber_InPlaceAdd(m, l, ai)
	a = m.M
	T = iq
	goto i
bY:
	dD = 0 - dC
	goto bZ
bz:
	iu = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	w = iu
	goto bA
bB:
	iv = m.G31
	if w == iv {
		goto an
	}
	iw = m.G30
	if w == iw {
		goto an
	}
	ix = m.G5
	if w != ix {
		goto b4
	}
an:
	iy = m.G31
	dJ = base.B2i32(w == iy)
b5:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	if dJ == bx {
		goto b6
	}
	A = bx
	j = d
B:
	jH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[39])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fx == 0 {
		goto b7
	}
	jJ = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	E = jJ
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	fy = 0
	if E != 0 {
		goto b9
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1096
	goto u
b4:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto b5
	}
	e = d
	f = dH
	g = 0
	h = dF
	goto a
b6:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = iz
ca:
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	if U == 0 {
		goto cb
	}
	iA = m.G5
	if U != iA {
		goto cc
	}
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dM != 0 {
		by = dM
		goto ca
	}
	bz = 0
	P = bz
	n = bz
	o = bz
cd:
	iC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[47])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dQ == 0 {
		goto ce
	}
	iE = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	y = iE
cf:
	if y == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dR + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	i = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if dS < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dW
	if i == dW {
		goto ap
	}
	aj = m.Env.PyMemoryView_FromObject(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	bC = 1089
	if aj == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	iI = m.G5
	if i != iI {
		goto cj
	}
	aW = 0
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	p = m.Env.PySequence_GetSlice(m, aj, aW, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iN = m.G31
	if p == iN {
		goto at
	}
	iO = m.G30
	if p == iO {
		goto at
	}
	iP = m.G5
	if p != iP {
		goto ck
	}
at:
	iQ = m.G31
	e0 = base.B2i32(p == iQ)
cl:
	if e0 != 0 {
		goto cm
	}
	jr = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e1 {
		goto cn
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = e1 + 1
cn:
	aD = p
	aE = i
co:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = P
	if a3 == 0 {
		goto E
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e9 {
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fa
	if fa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	jt = m.G5
	if o == 0 {
		K = aD
		L = jt
		N = aE
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	ju = m.G5
	if 1073741823 < fd {
		K = aD
		L = ju
		N = aE
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fe
	jv = m.G5
	if fe != 0 {
		K = aD
		L = jv
		N = aE
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	jw = m.G5
	K = aD
	L = jw
	N = aE
	goto h
cc:
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dN + 1
cp:
	bA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dO + 1
cq:
	iB = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	P = U
	n = bA
	o = iB
	goto cd
ce:
	iF = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	y = iF
	goto cf
e:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cr:
	jx = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[49])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fj == 0 {
		goto cs
	}
	jz = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	X = jz
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	fk = 0
	bS = 1093
	if X != 0 {
		goto cu
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
au:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = ff
	t = fg
	goto e
f:
	Fn10783(m, x, n, P, o)
	a = m.M
	e = al
	f = 0
	g = am
	h = an
	goto a
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if aB == aA {
		k = aA
		goto cv
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = iR
cv:
	iS = m.G80
	V = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = m.G79
	if k == V {
		W = aB
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(iT)))
	if k == z {
		W = aB
		goto G
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto av
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if iW&64 == 0 {
		goto av
	}
	if V == 0 {
		goto cw
	}
	aC = 1
	if k == V {
		q = aC
		goto b
	}
	if k == z {
		q = aC
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bE != 0 {
		goto cx
	}
	bF = k
cy:
	if bF == 0 {
		goto cz
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eb != V {
		bF = eb
		goto cy
	}
	q = aC
b:
	aX = q
H:
	aY = aB
	ek = aX
cA:
	if ek == 0 {
		goto cB
	}
	W = aY
G:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = el
	if W == el {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto I
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = P
	if aZ == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	et = 0
	if o != 0 {
		goto cC
	}
	s = et
	t = d
	goto e
ch:
	bB = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dU = bB
cE:
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto C
cD:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT
	goto cE
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+87)))
	if iK&1 == 0 {
		goto cF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dZ = int32(uint32(dY) >> 3)
	switch dZ {
	case 0:
		aW = dZ
		goto D
	case 1:
		goto cG
	default:
	}
	iL = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	ak = iL
q:
	if ak != -1 {
		aW = ak
		goto D
	}
cH:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM != 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	aW = -1
	goto D
cF:
	az = m.Env.PyNumber_Index(m, i)
	a = m.M
	if az == 0 {
		goto cH
	}
	bD = Fn11059(m, az)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		ak = bD
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		ak = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ak = bD
	goto q
cG:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dY&2 != 0 {
		goto cI
	}
	d1 = d0
cJ:
	ak = d1
	goto q
cI:
	d1 = 0 - d0
	goto cJ
ck:
	ea = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ea {
		e0 = ea
		goto cl
	}
	al = p
	am = i
	an = 1090
	goto f
aw:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(eX))) = a2
	*(*int32)(unsafe.Add(a, uint32(eZ))) = a2
	*(*int32)(unsafe.Add(a, uint32(eW))) = a2
	al = d
	am = a2
	an = eY
	goto f
cK:
	eU = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eU
	eV = 0
	if eU != 0 {
		s = eV
		t = d
		goto e
	}
	ff = eV
	fg = d
	goto au
cB:
	if aY != 0 {
		goto cL
	}
	ev = 0
cM:
	i5 = m.G75
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.G74
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn10835(m, ev, i8, i6)
	a = m.M
	if i9 == 0 {
		goto cN
	}
	ew = m.G1
	Fn10781(m, ew+70342, 1080, ew+933)
	a = m.M
	ex = b + 108
	ey = b + 100
	ez = b + 104
	Fn10782(m, x, ex, ey, ez)
	a = m.M
	ja = m.Env.PyThreadState_Get(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, ja, jb, jc, jd)
	a = m.M
	eW = ez
	eX = ey
	eY = 1084
	eZ = ex
	goto aw
av:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, k, V)
	a = m.M
	if i0 == 0 {
		goto cO
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	W = i1
	goto G
cw:
	ef = 1
	if k == z {
		q = ef
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bK == 0 {
		goto cP
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= eg {
		goto cQ
	}
	aX = 0
	goto H
cz:
	iX = m.G14
	if V == iX {
		q = aC
		goto b
	}
	bJ = k
cR:
	if bJ == 0 {
		goto cS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ee != z {
		bJ = ee
		goto cR
	}
	q = aC
	goto b
cx:
	ec = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if !(1 <= ec) {
		aX = 0
		goto H
	}
	bG = bE + 16
	bH = ec + -1
cT:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = base.B2i32(ed == V) | base.B2i32(ed == z)
	if bI != 0 {
		q = bI
		goto b
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cT
	}
	q = bI
	goto b
cS:
	iY = m.G14
	aX = base.B2i32(z == iY)
	goto H
cP:
	bN = k
cU:
	if bN == 0 {
		goto cV
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ej != z {
		bN = ej
		goto cU
	}
	q = ef
	goto b
cQ:
	bL = bK + 16
	bM = eg + -1
cW:
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = base.B2i32(eh == z)
	if eh == z {
		q = ei
		goto b
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cW
	}
	q = ei
	goto b
cV:
	iZ = m.G14
	q = base.B2i32(z == iZ)
	goto b
cO:
	i2 = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aY = i3
	ek = i2
	goto cA
cC:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if eu <= 1073741823 {
		goto cK
	}
	s = et
	t = d
	goto e
cL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ev = i4
	goto cM
cN:
	je = m.G70
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn10780(m, x, jf)
	a = m.M
	if jg == 0 {
		al = d
		am = 0
		an = 1080
		goto f
	}
	eA = m.G1
	Fn10781(m, eA+70342, 1080, eA+933)
	a = m.M
	Fn10782(m, x, b+104, b+100, b+108)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB + 1
cX:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	eD = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a0 = m.Env.PyObject_VectorcallMethod(m, ji, b+64, int32(-2147483645), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto ax
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if a0 == 0 {
		goto cZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto ay
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ay:
	jj = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eI {
		goto c0
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = eI + 1
c0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if eN < 1073741824 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
L:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	aD = d
	aE = eR
	goto co
cZ:
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10976(m, a1, b+84, b+80, b+76)
	a = m.M
	Fn10782(m, a1, b+96, b+92, b+88)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10783(m, a1, jl, jm, jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10827(m, a1, jo, jp, jq)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	eW = b + 76
	eX = b + 80
	eY = 1086
	eZ = b + 84
	goto aw
c1:
	bQ = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eP = bQ
c3:
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto L
c2:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO
	goto c3
cm:
	if n == 0 {
		goto M
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto M
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e3
	if e3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if P == 0 {
		goto N
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto N
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	if o == 0 {
		s = i
		t = p
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e6 {
		s = i
		t = p
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	if e7 == 0 {
		ff = i
		fg = p
		goto au
	}
	s = i
	t = p
	goto e
cs:
	jA = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	X = jA
	goto ct
cu:
	jB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[52])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fm == 0 {
		goto c4
	}
	jD = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	ao = jD
c5:
	if ao != 0 {
		goto c6
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
c4:
	jE = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	ao = jE
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto aE
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aE:
	if aF == 0 {
		e = t
		f = fr
		g = s
		h = bS
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		A = s
		j = t
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		A = s
		j = t
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = s
	j = t
	goto B
b7:
	jK = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	E = jK
	goto b8
b9:
	jL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jM = m.G20
	if jL != jM {
		goto c7
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fz <= a4 {
		goto aF
	}
	if a4 <= fz>>1 {
		goto aF
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fA + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a4 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(jN+a4<<2))) = j
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto aG
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	jR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[54])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if fH == 0 {
		goto c9
	}
	jT = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	bV = jT
da:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	if bV != 0 {
		goto db
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1097
	goto u
aH:
	e = j
	f = f2
	g = A
	h = 1096
	goto a
c7:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bT = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, jQ, b+64, int32(-2147483646), bT)
	a = m.M
	if a5 == bT {
		f2 = bT
		goto aH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto r
aF:
	fB = 0
	jO = m.Env.PyList_Append(m, E, j)
	a = m.M
	if fB <= jO {
		goto r
	}
	f2 = fB
	goto aH
c9:
	jU = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	bV = jU
	goto da
db:
	fI = m.Env.PyObject_Size(m, j)
	a = m.M
	if fI == -1 {
		goto aI
	}
	ap = m.Env.PyLong_FromSsize_t(m, fI)
	a = m.M
	if ap == 0 {
		goto aI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = Fn11060(m, aG, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y != 0 {
		goto dc
	}
	gh = j
	aJ = aG
	gi = ap
	gj = A
	gk = 1097
	goto aY
aI:
	e = j
	f = 0
	g = A
	h = 1097
	goto a
dc:
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	jV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[54])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if fO == 0 {
		goto dd
	}
	jX = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, c, fN, Y)
	a = m.M
	fP = jX
de:
	fQ = 0
	if fQ <= fP {
		goto df
	}
	e = j
	f = fQ
	g = A
	h = 1097
	goto a
dd:
	jY = m.Env.PyObject_SetAttr(m, c, fN, Y)
	a = m.M
	fP = jY
	goto de
df:
	fR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fR {
		goto aL
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fS
	if fS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fT {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fT + 1
dg:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, j0, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto aM
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	if fV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if aH == 0 {
		e = j
		f = bW
		g = A
		h = 1098
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aN
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fY = m.G5
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < fZ {
		f1 = fY
		goto dh
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = fZ + 1
	f1 = f0
dh:
	K = j
	L = f1
	N = A
	goto h
bw:
	j4 = m.Env.PyObject_SetAttr(m, c, f6, aq)
	a = m.M
	f8 = j4
	goto bx
by:
	ga = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		B = d
		C = gc
		goto d
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	B = d
	C = ge
	goto d
}
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ho, b, cS, hp, cT, bY, bZ, cU, b0, cV, b1, hq, hr, cW, a5, cX int32
	var b2, hs, a6, ht, hu, hv, a7, cY, cZ, a8, c0, b3, b4, c1, a9, c2 int32
	var R, k, c, c3, F, c4, hw, hx, hy, al, hz, c5, c6, c7, hA, hB int32
	var hC, ba, c8, c9, da, db, hD, hE, am, b5, dc, dd, de, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, df, dg, hN, an, b6, bb, dh, di, hO, dj, hP int32
	var b7, hQ, av, dk, dl, hR, hS, hT, dm, G, hU, dn, hV, do, hW, hX int32
	var H, aw, dp, dq, hY, hZ, b8, b9, dr, ds, dt, du, ao, ax, dv, dw int32
	var dx, bc, dy, dz, dA, dB, dC, dD, L, dE, h0, h1, h2, h3, dF, bd int32
	var h4, h5, z, dG, dH, h6, h7, h8, h9, dI, dJ, dK, dL, dM, dN, ca int32
	var ia, ib, A, dO, dP, ic, id, ie, ig, dQ, dR, ap, dS, ih, ii, ij int32
	var ik, il, im, in, dT, dU, dV, dW, dX, cb, io, ip, B, dY, dZ, iq int32
	var ir, is, it, d0, d1, d2, d3, d4, be, N, iu, iv, C, d5, d6, d7 int32
	var iw, cc, ix, ay, d8, d9, iy, iz, iA, ea, q, iB, iC, iD, cd, ce int32
	var eb, ec, ed, ee, aq, az, ef, eg, iE, eh, bf, ei, ej, ek, el, cf int32
	var em, en, S, eo, iF, iG, iH, ep, iI, iJ, eq, bg, er, es, et, eu int32
	var ev, ew, ex, ey, bh, iK, iL, T, ez, eA, eB, iM, iN, I, iO, eC int32
	var iP, iQ, iR, cg, iS, iT, ch, ci, eD, eE, eF, eG, cj, eH, eI, aA int32
	var iU, bi, eJ, eK, ck, eL, eM, U, eN, iV, iW, iX, eO, iY, iZ, eP int32
	var bj, eQ, eR, eS, eT, eU, eV, eW, eX, f, O, eY, i0, i1, i2, i3 int32
	var P, i4, eZ, i5, i6, i7, bk, cl, e0, e1, cm, e2, e3, e4, i8, i9 int32
	var ja, cn, e5, e6, aB, e7, co, cp, cq, jb, jc, cr, e8, jd, je, cs int32
	var jf, jg, ct, e9, fa, bl, e, fb, l, fc, jh, ji, jj, jk, jl, jm int32
	var jn, cu, fd, fe, jo, cv, bm, n, cw, ff, jp, d, fg, fh, fi, fj int32
	var fk, jq, jr, D, fl, fm, fn, aC, js, jt, ju, jv, fo, fp, fq, fr int32
	var fs, ft, jw, cx, jx, aD, fu, fv, jy, jz, jA, fw, J, jB, fx, jC int32
	var fy, jD, jE, E, fz, fA, fB, jF, fC, jG, fD, jH, jI, ar, fE, fF int32
	var jJ, jK, cy, fG, jL, jM, jN, fH, jO, fI, jP, jQ, cz, fJ, fK, jR int32
	var jS, cA, fL, fM, fN, fO, jT, fP, fQ, jU, jV, bn, fR, fS, jW, jX int32
	var fT, fU, fV, as, jY, jZ, cB, cC, fW, fX, fY, fZ, at, f0, aE, f1 int32
	var f2, aF, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, o, ge, bo int32
	var gf, j0, j1, gg, j2, j3, cD, g, p, gh, bp, gi, j4, j5, j6, j7 int32
	var gj, j8, gk, j9, ka, r, kb, kc, kd, ke, gl, gm, gn, gp, gq, gr int32
	var gs, kf, kg, au, gt, gu, V, gv, kh, ki, kj, gw, kk, kl, bq, gx int32
	var gy, gz, gA, W, gB, km, kn, ko, gC, kp, kq, br, gD, gE, gF, gG int32
	var bs, bt, bu, gH, gI, aG, aH, aI, aJ, gJ, gK, gL, gM, bv, bw, gN int32
	var gO, cE, gP, gQ, gR, gS, cF, kr, ks, bx, gT, gU, gV, gW, gX, gY int32
	var gZ, cG, cH, cI, by, X, Y, Z, aa, ab, ac, ad, ae, cJ, cK, bz int32
	var cL, cM, cN, cO, cP, cQ, g0, g1, bA, bB, bC, bD, bE, bF, bG, bH int32
	var g2, g3, aK, aL, aM, aN, aO, aP, aQ, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, g4, g5, bQ, bR, bS, bT, bU, bV, af, g6, g7, cR, g8, h, i int32
	var j, s, t, u, v, w, x, g9, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ha, hb, ag, ah, ai, aj, ak, hc, hd, he, hf, Q int32
	var K, y, hg, hh, bW, hi, hj, bX, hk, hl, a3, a4 int32
	var kt, ku, kv, hm, hn int64
	var kw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hz, hC, h2, ij, iH, iR, iX, i2, ja, jj, j6, kj, ko
	ho = m.G0
	b = ho - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	cS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	kt = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kt
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY < 0 {
		goto r
	}
	if bY == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 60345
	hz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	c5 = al + 6331
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	if l2 < 1 {
		goto a7
	}
	c6 = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	if l2 < 1 {
		goto a9
	}
	c7 = al + 30434
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, al+123345, b)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ba == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	da = m.G1
	Fn11698(m, da+60324, 838, da+1714)
	a = m.M
	a3 = 0
	a4 = b
h:
	m.G0 = a4 + 272
	return a3
e:
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto N
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+248))
	if bW == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
t:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+252))
	if bX == 0 {
		a3 = K
		a4 = y
		goto h
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hk {
		a3 = K
		a4 = y
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hl
	if hl != 0 {
		a3 = K
		a4 = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	a3 = K
	a4 = y
	goto h
i:
	if ak == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if aj == 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < he {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf
	if hf != 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = ag
	K = ah
	y = ai
	goto e
v:
	ha = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ha {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hb
	if hb != 0 {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	goto i
j:
	if aW == 0 {
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		goto i
	}
	aX = aR
	aY = aS
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	goto v
b:
	g9 = m.G1
	Fn11698(m, g9+60324, x, g9+1714)
	a = m.M
	aR = s
	aS = 0
	aT = t
	aU = u
	aV = v
	aW = w
	goto j
a:
	s = c
	t = b
	u = 0
	v = h
	w = i
	x = j
	goto b
w:
	g8 = 0
	h = g8
	i = g8
	j = cR
	goto a
x:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b6
	if bb == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	hO = m.G5
	if R == hO {
		goto k
	}
	dj = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[59])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[60])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hP, b7, hQ)
	a = m.M
	if av == 0 {
		goto bb
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		G = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	G = av
O:
	hU = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[61])))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if do == 0 {
		goto bc
	}
	hW = m.T0[do].(func(*base.Module, int32, int32) int32)(m, G, dn)
	a = m.M
	H = hW
bd:
	if H != 0 {
		goto be
	}
	aw = 0
	bA = G
	bB = c
	bC = aw
	bD = aw
	bE = 843
	bF = aw
	bG = aw
	bH = aw
bf:
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g2 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g3
	if g3 != 0 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	aQ = bH
z:
	if aP == 0 {
		bQ = aK
		bR = b
		bS = aL
		bT = aM
		bU = aN
		bV = aO
		af = aQ
		goto A
	}
	bI = aK
	bJ = b
	bK = aL
	bL = aM
	bM = aN
	bN = aO
	bO = aP
	bP = aQ
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g4 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g5
	if g5 != 0 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
	bU = bM
	bV = bN
	af = bP
A:
	if af == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	s = bQ
	t = bR
	u = bV
	v = bT
	w = bS
	x = bU
	goto b
P:
	cR = 840
	goto w
bh:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hD = m.G36
	hE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[62])))
	if db != hD {
		goto bi
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b5&1 == 0 {
		goto bj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		b6 = am
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dc + 1
	b6 = am
	goto x
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bk:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != 0 {
		goto bh
	}
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4 + 90341
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, c4+76954, b+32)
	a = m.M
	goto P
K:
	switch l2 + -1 {
	case 0:
		b3 = 0
		goto Q
	case 1:
		goto bl
	default:
		goto a4
	}
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == 0 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cY {
		goto g
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cZ
	if cZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
L:
	b1 = 0
	hq = m.G1
	hr = Fn11866(m, l3, l1+l2<<2, b+256, b1, b+248, l2, bY, hq+60345, b1)
	a = m.M
	if hr < b1 {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cW != 0 {
		b2 = cW
		goto bm
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a5
	b2 = a5
bm:
	if l2 != 0 {
		R = b2
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hs != 0 {
		R = b2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a6 + 60345
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a6 + 123923
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, a6+123345, b+224)
	a = m.M
	goto r
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cV + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	goto L
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cU + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bZ
	goto M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	if b3 != 0 {
		R = b3
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	R = a9
	goto l
bl:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
	b3 = a8
	goto Q
a5:
	c5 = al + 7301
	goto a6
a7:
	c6 = 1
	goto a8
a9:
	c7 = al + 123923
	goto ba
f:
	if an != 0 {
		b6 = an
		goto x
	}
	goto P
bt:
	df = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dd != 0 {
		goto bu
	}
	dg = df
bv:
	hN = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	an = hN
	goto f
bi:
	hK = m.G35
	if db != hK {
		goto bw
	}
	kw = *(*float64)(unsafe.Add(a, uint32(F)+8))
	hL = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	an = hL
	goto f
bj:
	dd = b5 & 2
	de = int32(uint32(b5) >> 3)
	if de == 1 {
		goto bt
	}
	if de != 2 {
		goto bx
	}
	ku = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	hm = ku<<30 | kv
	if dd != 0 {
		goto by
	}
	hn = hm
bz:
	hF = m.Env.PyLong_FromLongLong(m, hn+1)
	a = m.M
	an = hF
	goto f
bx:
	hG = m.G36
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, F, am)
	a = m.M
	an = hJ
	goto f
by:
	hn = 0 - hm
	goto bz
bw:
	hM = m.Env.PyNumber_InPlaceAdd(m, F, am)
	a = m.M
	an = hM
	goto f
bu:
	dg = 0 - df
	goto bv
C:
	cR = 843
	goto w
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if L != 0 {
		goto bA
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE + 36520
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, dE+76954, b+48)
	a = m.M
	cR = 845
	goto w
bb:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bB
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dl, hS)
	a = m.M
	if hT == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	dm = Fn11701(m, b7)
	a = m.M
	if dm == 0 {
		goto C
	}
	G = dm
	goto O
bc:
	hX = m.Env.PyObject_GetAttr(m, G, dn)
	a = m.M
	H = hX
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	hY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hZ = m.G43
	if hY == hZ {
		goto bC
	}
	ao = 0
	ax = H
	dv = b + 260
	dw = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ao
	dx = 0
	bc = Fn11686(m, ax, dv, dw, dx)
	a = m.M
	if ao == dx {
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		goto D
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	if dz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto S
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if bc == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto k
bC:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dr + 1
bE:
	ds = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ds + 1
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	ao = b9
	ax = b8
	dv = b + 256
	dw = 3
	goto bD
bA:
	h3 = m.G5
	if L == h3 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dF + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	z = m.Env.PyObject_VectorcallMethod(m, h5, b+256, int32(-2147483647), bd)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if z != 0 {
		goto bH
	}
	h = 0
	i = bd
	j = 845
	goto a
W:
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g0 {
		goto X
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g1
	if g1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if cJ == 0 {
		aK = cK
		aL = cL
		aM = cM
		aN = cN
		aO = cO
		aP = cP
		aQ = cQ
		goto z
	}
	bA = cJ
	bB = cK
	bC = cL
	bD = cM
	bE = cN
	bF = cO
	bG = cP
	bH = cQ
	goto bf
c:
	cJ = X
	cK = Y
	bz = Z
	cL = aa
	cM = ab
	cN = ac
	cO = ad
	cP = ae
	cQ = 0
	goto W
E:
	by = 0
	X = by
	Y = c
	Z = cG
	aa = cH
	ab = by
	ac = cI
	ad = by
	ae = by
	goto c
Y:
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	if gP != 0 {
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gS + 1
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	bx = m.Env.PyObject_VectorcallMethod(m, ks, b+256, int32(-2147483647), cF)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto aa
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if bx != 0 {
		goto bJ
	}
	h = 0
	i = cF
	j = 848
	goto a
bK:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ap != 0 {
		goto bL
	}
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS + 24191
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dS+76954, b+64)
	a = m.M
	dV = bd
bM:
	h = 0
	i = dV
	j = 851
	goto a
U:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bN:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ca
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ib, b+256, int32(-2147483647), ca)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto ab
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if A != 0 {
		goto bO
	}
	h = 0
	i = ca
	j = 846
	goto a
bH:
	h6 = m.G31
	if z == h6 {
		goto ac
	}
	h7 = m.G30
	if z == h7 {
		goto ac
	}
	h8 = m.G5
	if z != h8 {
		goto bP
	}
ac:
	h9 = m.G31
	dK = base.B2i32(z == h9)
bQ:
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if dK == 0 {
		goto bK
	}
	goto U
bP:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bQ
	}
	cG = z
	cH = dI
	cI = 845
	goto E
bO:
	ic = m.G31
	if A == ic {
		goto ae
	}
	id = m.G30
	if A == id {
		goto ae
	}
	ie = m.G5
	if A != ie {
		goto bR
	}
ae:
	ig = m.G31
	gP = base.B2i32(A == ig)
	goto Y
bR:
	dQ = 0
	dR = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dQ <= dR {
		gP = dR
		goto Y
	}
	cG = A
	cH = dQ
	cI = 846
	goto E
af:
	if dW != 0 {
		f = 0
		goto ag
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ip, b+256, int32(-2147483647), cb)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if B != 0 {
		goto bT
	}
	h = 0
	i = cb
	j = 852
	goto a
bL:
	ik = m.G31
	if ap == ik {
		goto ai
	}
	il = m.G30
	if ap == il {
		goto ai
	}
	im = m.G5
	if ap != im {
		goto bU
	}
ai:
	in = m.G31
	dW = base.B2i32(ap == in)
	goto af
bU:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if dT <= dU {
		dW = dU
		goto af
	}
	dV = dT
	goto bM
F:
	h = cE
	i = C
	j = 858
	goto a
aj:
	h = gO
	i = T
	j = 864
	goto a
ak:
	aR = c
	aS = gN
	aT = b
	aU = 0
	aV = 0
	aW = T
	goto j
n:
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = bv
	ad = bw
	ae = aC
	goto c
al:
	bv = 881
	bw = n
	goto n
am:
	cJ = 0
	cK = d
	bz = l
	cL = f
	cM = e
	cN = gM
	cO = n
	cP = aC
	cQ = E
	goto W
o:
	gJ = m.G5
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK <= 1073741823 {
		goto bV
	}
	aR = aH
	aS = gJ
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
an:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	aG = gH
	aH = g
	aI = p
	aJ = e
	goto o
p:
	aG = f
	aH = bs
	aI = bt
	aJ = bu
	goto o
bW:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l != 0 {
		goto bX
	}
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc + 51663
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, fc+76954, b+96)
	a = m.M
	s = c
	t = b
	u = bl
	v = e
	w = f
	x = 873
	goto b
ao:
	fb = 0
	bs = c
	bt = fb
	bu = fb
	goto p
q:
	bl = 0
	e = m.Env.PyList_New(m, bl)
	a = m.M
	if e != 0 {
		goto bW
	}
	s = c
	t = b
	u = bl
	v = 0
	w = f
	x = 871
	goto b
ap:
	if fa == 0 {
		goto ao
	}
	goto q
aq:
	e9 = 0
	if e9 <= ct {
		fa = ct
		goto ap
	}
	h = e9
	i = f
	j = 868
	goto a
ar:
	jf = m.Env.PyObject_RichCompare(m, P, O, int32(2))
	a = m.M
	jg = Fn11885(m, jf)
	a = m.M
	ct = jg
	goto aq
as:
	if aB == 0 {
		goto q
	}
	if aB == 1 {
		goto bY
	}
	e7 = aB<<2 + 8
	co = O + e7
	cp = aB
	cq = P + e7
bZ:
	jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	jc = *(*int32)(unsafe.Add(a, uint32(co)))
	cr = jb - jc
	if uint32(cp) < 2 {
		cs = cr
		goto at
	}
	e8 = -4
	if cr == 0 {
		co = co + e8
		cp = cp + -1
		cq = cq + e8
		goto bZ
	}
	cs = cr
at:
	fa = base.B2i32(cs == 0)
	goto ap
b0:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e4 + 51663
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, e4+76954, b+192)
	a = m.M
	cn = 858
	e5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e5 {
		h = N
		i = C
		j = cn
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		h = N
		i = C
		j = cn
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = N
	i = C
	j = cn
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if O != 0 {
		goto b1
	}
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY + 20494
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, eY+76954, b+80)
	a = m.M
	h = 0
	i = f
	j = 868
	goto a
bT:
	iq = m.G31
	if B == iq {
		goto au
	}
	ir = m.G30
	if B == ir {
		goto au
	}
	is = m.G5
	if B != is {
		goto b2
	}
au:
	it = m.G31
	d2 = base.B2i32(B == it)
b3:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2 == 0 {
		goto b4
	}
	if 1073741823 < be {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b5:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	C = m.Env.PyObject_VectorcallMethod(m, iv, b+256, int32(-2147483647), N)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if C != 0 {
		goto b6
	}
	h = N
	i = 0
	j = 856
	goto a
b2:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto b3
	}
	cG = B
	cH = d0
	cI = 852
	goto E
b4:
	if 1073741823 < be {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b7:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bh
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	T = m.Env.PyObject_VectorcallMethod(m, iL, b+256, int32(-2147483647), bh)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if T != 0 {
		goto b8
	}
	h = bh
	i = 0
	j = 862
	goto a
b6:
	d7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[59])))
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[67])))
	ix = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cc, ix)
	a = m.M
	if ay == 0 {
		goto b9
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		q = ay
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
	q = ay
ay:
	iB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB == 0 {
		goto b0
	}
	iC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iD = m.G43
	if iC == iD {
		goto ca
	}
	aq = 0
	az = q
	ef = b + 260
	eg = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	iE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iE
	eh = 0
	bf = Fn11686(m, az, ef, eg, eh)
	a = m.M
	if aq == eh {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	cf = 0
	if bf == cf {
		cE = cf
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aA:
	S = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if S != 0 {
		goto cc
	}
	eo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo + 36520
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, eo+76954, b+208)
	a = m.M
	h = cf
	i = C
	j = 859
	goto a
b9:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cd
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d9, iz)
	a = m.M
	if iA == 0 {
		cE = N
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ea = Fn11701(m, cc)
	a = m.M
	if ea == 0 {
		cE = N
		goto F
	}
	q = ea
	goto ay
ca:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ec + 1
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	aq = ce
	az = cd
	ef = b + 256
	eg = 3
	goto cb
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = C
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = S
	eq = 0
	bg = m.Env.PyObject_VectorcallMethod(m, iJ, b+256, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if bg == 0 {
		h = eq
		i = C
		j = 859
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aD:
	ev = 0
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if !(ex <= 1073741823) {
		aX = c
		aY = ew
		aZ = b
		a0 = 0
		a1 = ev
		a2 = C
		goto v
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex + 1
	aX = c
	aY = ey
	aZ = b
	a0 = 0
	a1 = ev
	a2 = C
	goto v
b8:
	eB = m.G5
	if T == eB {
		f = eB
		goto ag
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[67])))
	I = Fn11685(m, iN)
	a = m.M
	if I == 0 {
		gO = bh
		goto aj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iO == 0 {
		eC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC + 51663
		iP = m.G15
		iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
		iR = m.Env.PyErr_Format(m, iQ, eC+76954, b+160)
		a = m.M
		cg = 0
		bI = c
		bJ = b
		bK = T
		bL = cg
		bM = 864
		bN = cg
		bO = I
		bP = cg
		goto bg
	}
	iS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iT = m.G43
	if iS == iT {
		goto ch
	}
	cj = 0
	eH = b + 260
	eI = -2147483646
	aA = I
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj
	iU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iU
	bi = Fn11686(m, aA, eH, eI, 0)
	a = m.M
	Fn11661(m, cj)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ck = 0
	if bi == ck {
		gO = ck
		goto aj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U != 0 {
		goto cj
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eN + 36520
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, eN+76954, b+176)
	a = m.M
	eS = ck
ck:
	h = eS
	i = T
	j = 865
	goto a
ch:
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eD {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eD + 1
cl:
	eE = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eE + 1
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	cj = ci
	eH = b + 256
	eI = 3
	aA = ch
	goto ci
cn:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aH:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		gN = eV
		goto ak
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	gN = eX
	goto ak
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = T
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = U
	eP = 0
	bj = m.Env.PyObject_VectorcallMethod(m, iZ, b+256, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	if bj != 0 {
		goto cn
	}
	eS = eP
	goto ck
b1:
	i3 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != i3 {
		goto cp
	}
	i4 = m.G5
	if P == i4 {
		goto q
	}
	goto ar
cp:
	if P == O {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i5 = m.G35
	if eZ == i5 {
		i6 = Fn11880(m, P, O)
		a = m.M
		ct = i6
		goto aq
	}
	i7 = m.G36
	if eZ != i7 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bk == cl {
		aB = int32(uint32(bk) >> 3)
		goto as
	}
	e0 = 3
	e1 = bk & e0
	if e1 != cl&e0 {
		goto ao
	}
	cm = 0
	e2 = 3
	e3 = int32(uint32(bk) >> (uint(e2) % 32))
	if base.B2i32(e3-int32(uint32(cl)>>(uint(e2)%32)) != cm)&base.B2i32(e1 != 1) == cm {
		aB = e3
		goto as
	}
	bs = c
	bt = cm
	bu = 0
	goto p
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	je = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cs = jd - je
	goto at
bX:
	jk = m.G5
	if l == jk {
		jl = m.G1
		jm = m.G10
		jn = *(*int32)(unsafe.Add(a, uint32(jm)))
		m.Env.PyErr_SetString(m, jn, jl+81601)
		a = m.M
		s = c
		t = b
		u = bl
		v = e
		w = f
		x = 873
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		fe = cu
		goto cq
	}
	fd = cu + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	fe = fd
cq:
	jo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= jo {
		goto cr
	}
	cD = fe
	g = c
	p = 0
cs:
	if 1073741823 < cD {
		goto aJ
	}
	gh = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bp != 0 {
		goto ct
	}
	gi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi + 36520
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, gi+76954, b+112)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cr:
	cv = 0
	bm = c
	n = cv
	cw = cv
	ff = cv
cu:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = *(*int32)(unsafe.Add(a, uint32(jp+cw)))
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fg + 1
cv:
	fh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fj + 1
cw:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fk
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	D = m.Env.PyObject_VectorcallMethod(m, jr, b+256, int32(-2147483647), fk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	fn = 874
	aC = 0
	if D == aC {
		bv = fn
		bw = n
		goto n
	}
	js = m.G31
	if D == js {
		goto aM
	}
	jt = m.G30
	if D == jt {
		goto aM
	}
	ju = m.G5
	if D != ju {
		goto cx
	}
aM:
	jv = m.G31
	fq = base.B2i32(D == jv)
cy:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	if fq == 0 {
		goto cz
	}
	ft = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	cx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[69])))
	jx = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cx, jx)
	a = m.M
	if aD == 0 {
		goto cA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		J = aD
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	J = aD
aO:
	jB = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[70])))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fy == 0 {
		goto cB
	}
	jD = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	E = jD
cC:
	fz = 881
	if E != 0 {
		goto cD
	}
	X = J
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = aC
	goto c
cE:
	j3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cD = j3
	g = d
	p = o
	goto cs
cx:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fo <= fp {
		fq = fp
		goto cy
	}
	X = fo
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fn
	ad = n
	ae = D
	goto c
d:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ge <= bo {
		goto aP
	}
	if bo <= ge>>1 {
		goto aP
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j0+bo<<2))) = o
cG:
	gg = ff + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gg < j2 {
		bm = d
		n = o
		cw = cw + 4
		ff = gg
		goto cu
	}
	goto cE
aQ:
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	o = gc
	goto d
H:
	jY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jZ = m.G43
	if jY == jZ {
		goto cH
	}
	at = 0
	f0 = -2147483647
	aE = E
	f1 = b + 260
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
	f2 = 0
	aF = Fn11686(m, aE, f1, f0, f2)
	a = m.M
	if at == f2 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	f7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	if aF != 0 {
		goto cJ
	}
	f9 = 0
	X = f9
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = f9
	goto c
cz:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fK
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	cA = m.Env.PyObject_VectorcallMethod(m, jS, b+256, int32(-2147483647), fK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if cA != 0 {
		goto cL
	}
	bv = 885
	bw = n
	goto n
cA:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cM
	}
	jy = m.G11
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fv, jz)
	a = m.M
	if jA == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fw = Fn11701(m, cx)
	a = m.M
	if fw == 0 {
		goto al
	}
	J = fw
	goto aO
cB:
	jE = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	E = jE
	goto cC
cD:
	fA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	jF = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[71])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fD == 0 {
		goto cN
	}
	jH = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	ar = jH
cO:
	if ar != 0 {
		goto cP
	}
	gM = 882
	goto am
cN:
	jI = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	ar = jI
	goto cO
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aV:
	jJ = m.G5
	if ar != jJ {
		goto cQ
	}
	jK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[72])))
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		as = cy
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[72])))
	as = jM
	goto H
cQ:
	jN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[71])))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fI == 0 {
		goto cR
	}
	jP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, d, fH)
	a = m.M
	cz = jP
cS:
	if cz != 0 {
		as = cz
		goto H
	}
	gM = 883
	goto am
cR:
	jQ = m.Env.PyObject_GetAttr(m, d, fH)
	a = m.M
	cz = jQ
	goto cS
cL:
	if n == 0 {
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto J
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	jT = m.G5
	if cA != jT {
		o = cA
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fP + 1
cT:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fQ
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, jV, b+256, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	jW = m.G5
	if bn == 0 {
		bv = 887
		bw = jW
		goto n
	}
	jX = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < fT {
		o = bn
		goto d
	}
	fU = m.G5
	fV = fT + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	if fV != 0 {
		o = bn
		goto d
	}
	gc = bn
	gd = fU
	goto aQ
cH:
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fW {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fW + 1
cU:
	fX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fX {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fX + 1
cV:
	fY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fY {
		goto aX
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ
	if fZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	at = cC
	f0 = 2
	aE = cB
	f1 = b + 256
	goto cI
cJ:
	if n == 0 {
		o = aF
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ga {
		o = aF
		goto d
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gb
	if gb != 0 {
		o = aF
		goto d
	}
	gc = aF
	gd = n
	goto aQ
aP:
	j1 = m.Env.PyList_Append(m, e, o)
	a = m.M
	if j1 != -1 {
		goto cG
	}
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = 888
	ad = o
	ae = aC
	goto c
ct:
	j7 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[74])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gk == 0 {
		goto cW
	}
	j9 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, bp, gj)
	a = m.M
	r = j9
cX:
	if r != 0 {
		goto cY
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cW:
	ka = m.Env.PyObject_GetAttr(m, bp, gj)
	a = m.M
	r = ka
	goto cX
cY:
	kb = m.G31
	if r == kb {
		goto aY
	}
	kc = m.G30
	if r == kc {
		goto aY
	}
	kd = m.G5
	if r != kd {
		goto cZ
	}
aY:
	ke = m.G31
	gn = base.B2i32(r == ke)
c0:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	if gn == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gr + 1
c2:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	au = m.Env.PyObject_VectorcallMethod(m, kg, b+256, int32(-2147483647), gs)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto a0
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	if au != 0 {
		goto c3
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 894
	goto b
cZ:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gl <= gm {
		gn = gm
		goto c0
	}
	X = gl
	Y = g
	Z = r
	aa = f
	ab = e
	ac = 890
	ad = p
	ae = 0
	goto c
c1:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		goto c4
	}
	gB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB + 36520
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, gB+76954, b+128)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 897
	goto b
c3:
	Fn11661(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		goto c5
	}
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv + 36520
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, gv+76954, b+144)
	a = m.M
c6:
	s = g
	t = b
	u = p
	v = e
	w = au
	x = 895
	goto b
c7:
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gH = au
	gI = bq
	goto an
c5:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gw + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	bq = m.Env.PyObject_VectorcallMethod(m, kl, b+256, int32(-2147483646), int32(0))
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto a1
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	if bq != 0 {
		goto c7
	}
	goto c6
c4:
	gC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gC {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gC + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	br = m.Env.PyObject_VectorcallMethod(m, kq, b+256, int32(-2147483646), int32(0))
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	if br == 0 {
		s = g
		t = b
		u = p
		v = e
		w = f
		x = 897
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		bs = g
		bt = p
		bu = e
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG == 0 {
		gH = f
		gI = br
		goto an
	}
	bs = g
	bt = p
	bu = e
	goto p
bV:
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = gK + 1
	aR = aH
	aS = gL
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
m:
	gX = m.G5
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < gY {
		Q = c
		K = gX
		y = b
		goto e
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gY + 1
	Q = c
	K = gZ
	y = b
	goto e
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gV {
		goto m
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto m
}
func Fn12669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, hq, b, hr, bt, bu, cp, bv, hs, ht, V, aR, hu, hv, hw, aS int32
	var cq, c, ak, hx, hy, aT, hz, hA, hB, cr, cs, hC, ct, hD, cu, hE int32
	var hF, v, cv, hG, hH, hI, hJ, cw, cx, cy, cz, cA, cB, hK, hL, hM int32
	var hN, cC, cD, cE, w, hO, bw, W, hP, cF, bx, cG, by, cH, hQ, J int32
	var i, j, cI, hR, bz, hS, aq, cJ, cK, hT, hU, hV, bA, K, hW, cL int32
	var hX, cM, hY, hZ, x, cN, cO, h0, cP, h1, cQ, h2, h3, ar, h4, cR int32
	var h5, cS, h6, h7, aU, h8, h9, as, at, cT, cU, bB, bC, cV, cW, L int32
	var aV, aW, X, cX, ia, cY, cZ, bD, c0, c1, bE, c2, c3, c4, c5, d int32
	var ib, c6, ic, c7, id, ie, Y, aX, aY, c8, c9, da, q, ig, ih, db int32
	var ii, ij, ik, aZ, bF, dc, dd, de, df, dg, au, dh, bG, bH, bI, il int32
	var im, di, dj, in, io, bJ, dk, dl, dm, dn, a0, a1, do, dp, ip, iq int32
	var N, dq, dr, al, ir, ds, is, dt, it, iu, r, du, dv, bK, iv, iw int32
	var av, dw, bL, dx, dy, dz, dA, dB, dC, dD, ix, dE, iy, dF, iz, iA int32
	var n, bM, dG, iB, dH, iC, dI, iD, iE, Z, iF, iG, aw, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, a2, iH, iI, ax, dS, dT, dU, dV, iJ, dW int32
	var iK, dX, iL, iM, y, dY, iN, iO, iP, iQ, dZ, d0, d1, d2, d3, d4 int32
	var iR, d5, iS, d6, iT, iU, o, bN, d7, iV, d8, iW, d9, iX, iY, aa int32
	var iZ, i0, ay, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, i1, i2, i3 int32
	var ek, az, el, em, en, eo, i4, ep, i5, eq, a3, er, es, et, eu, i6 int32
	var ev, i7, ew, i8, i9, ja, jb, ex, jc, ey, jd, ez, je, jf, O, a4 int32
	var eA, bO, jg, eB, aA, eC, jh, ji, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, jj, jk, jl, jm, jn, eN, ab, eO, eP, eQ, a5, eR, eS, bP int32
	var aB, jo, k, jp, ac, jq, z, jr, js, jt, aC, bQ, bR, eT, eU, bS int32
	var bT, eV, bU, ju, bV, eW, jv, eX, bW, eY, bX, bY, eZ, e0, bZ, e1 int32
	var jw, s, a6, jx, jy, jz, jA, a7, e2, ad, e3, e4, e5, jB, l, jC int32
	var ae, jD, A, jE, jF, jG, aD, b0, b1, e6, e7, b2, b3, e8, b4, jH int32
	var b5, e9, jI, fa, b6, fb, b7, b8, fc, fd, b9, fe, jJ, t, a8, jK int32
	var jL, ff, fg, fh, am, a9, ba, jM, jN, bb, fi, fj, fk, fl, fm, fn int32
	var bc, fo, jO, bd, aE, af, P, jP, fp, jQ, jR, jS, jT, jU, ca, fq int32
	var cb, fr, jV, fs, cc, ft, jW, jX, cd, fu, fv, G, fw, jY, fx, jZ int32
	var fy, j0, j1, B, fz, fA, H, j2, j3, be, fB, ce, fC, fD, fE, fF int32
	var fG, j4, fH, j5, fI, j6, j7, h, ag, fJ, j8, j9, an, cf, fK, fL int32
	var fM, fN, ka, kb, kc, fO, kd, fP, fQ, fR, fS, fT, u, fU, fV, ke int32
	var fW, kf, fX, kg, kh, fY, fZ, f0, f1, ki, f2, kj, f3, kk, kl, p int32
	var cg, ch, f4, km, f5, kn, f6, ko, kp, ao, kq, kr, bf, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, ks, kt, gi, bg, gj, gk, gl, gm int32
	var gn, gp, ku, ci, kv, kw, gq, bh, gr, gs, gt, gu, cj, gv, gw, ck int32
	var aF, aG, ah, ai, aj, aH, aI, gx, aJ, aK, bi, gy, gz, gA, gB, gC int32
	var gD, gE, I, cl, kx, gF, gG, cm, gH, aL, gI, cn, gJ, aM, gK, aN int32
	var gL, gM, gN, bj, gO, gP, gQ, gR, gS, gT, ap, bk, bl, ky, kz, bm int32
	var gU, gV, gW, gX, gY, gZ, bn, C, D, e, f, g, g0, bo, g1, g2 int32
	var g3, g4, g5, g6, Q, R, S, bp, g7, g8, T, aO, aP, bq, g9, ha int32
	var hb, hc, br, hd, he, hf, hg, U, hh, hi, hj, E, F, hk, hl, bs int32
	var hm, hn, aQ int32
	var kA, kB, kC, ho, hp int64
	var kD float64
	_, _, _, _, _ = hw, hB, jn, jN, kz
	co = 0
	hq = m.G0
	b = hq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	hr = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(hr)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	if l3 == co {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto i
	}
	if bt == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 3783
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 123923
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aT+123345, b+16)
	a = m.M
i:
	cE = m.G1
	Fn12445(m, cE+3739, 753, cE+903)
	a = m.M
	aQ = 0
o:
	m.G0 = b + 112
	return aQ
e:
	if F == 0 {
		goto s
	}
	hk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hk {
		goto s
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hl
	if hl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs == 0 {
		aQ = E
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		aQ = E
		goto o
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		aQ = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aQ = E
	goto o
f:
	hh = m.G5
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = hh
		F = U
		goto e
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = hi + 1
	E = hj
	F = U
	goto e
ae:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	U = hg
	goto f
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bq == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	hf = m.G1
	Fn12445(m, hf+3739, aP, hf+903)
	a = m.M
	E = 0
	F = aO
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g7 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g8
	if g8 != 0 {
		T = Q
		aO = R
		aP = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = Q
	aO = R
	aP = S
	goto k
af:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bw = hO
a8:
	W = *(*int32)(unsafe.Add(a, uint32(bw)))
	if W == 0 {
		goto a9
	}
	hP = m.G5
	if W != hP {
		goto ba
	}
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cF != 0 {
		bw = cF
		goto a8
	}
	bx = 0
	J = bx
	i = bx
	j = bx
bb:
	cI = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[77])))
	bz = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[78])))
	hS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bz, hS)
	a = m.M
	if aq == 0 {
		goto bc
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	K = aq
be:
	hW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[79])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cM == 0 {
		goto bf
	}
	hY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, K, cL)
	a = m.M
	x = hY
bg:
	if x == 0 {
		dl = K
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	h0 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[80])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if cQ == 0 {
		goto bh
	}
	h2 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	ar = h2
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		eN = x
		goto ai
	}
	h4 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[81])))
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cS == 0 {
		goto bj
	}
	h6 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	aU = h6
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if aU == 0 {
		dl = ar
		goto ag
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bl
	}
	L = 0
	aV = b + 76
	aW = -2147483646
	X = x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cX = 0
	ia = Fn12434(m, X, aV, aW, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ia
	if L == cX {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto bm
	}
	ib = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if c7 == 0 {
		goto bn
	}
	id = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = id
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	aX = 770
	aY = 0
	if Y == aY {
		e = aY
		f = d
		g = aX
		goto a
	}
	c8 = m.Env.PyObject_Size(m, Y)
	a = m.M
	if c8 == -1 {
		e = aY
		f = d
		g = aX
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	q = m.Env.PyLong_FromSsize_t(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q == 0 {
		e = aY
		f = d
		g = aX
		goto a
	}
	ig = m.G5
	if q != ig {
		goto bp
	}
	ih = m.G5
	if d != ih {
		goto an
	}
	N = 1
g:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if N == al {
		goto bq
	}
	ir = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[81])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dt == 0 {
		goto br
	}
	it = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	r = it
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	du = 771
	if r == 0 {
		C = d
		D = du
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dv + 1
bt:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	av = m.Env.PyObject_VectorcallMethod(m, iw, b+72, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	bL = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		dy = bL
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto y
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if av == dA {
		e = bK
		f = d
		g = du
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ix = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[83])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dF == dD {
		goto bv
	}
	iz = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	n = iz
bw:
	bM = 772
	if n == 0 {
		C = d
		D = bM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bx:
	iB = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[80])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dI == 0 {
		goto by
	}
	iD = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	Z = iD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		e = n
		f = d
		g = bM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	aw = m.Env.PyObject_VectorcallMethod(m, iG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if aw == 0 {
		C = d
		D = bM
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bA:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, iI, b+72, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if ax != 0 {
		goto bB
	}
	e = a2
	f = d
	g = 773
a:
	g0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = J
	if bo == 0 {
		goto z
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto z
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		goto A
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if j == 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		Q = e
		R = f
		S = g
		goto l
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		Q = e
		R = f
		S = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	Q = e
	R = f
	S = g
	goto l
bC:
	hC = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[81])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cu == 0 {
		goto bD
	}
	hE = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	v = hE
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bF
	}
	cv = 0
	T = cv
	aO = cv
	aP = 754
	goto k
bG:
	if V == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
B:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[86])))
	if hy != 0 {
		goto bC
	}
	goto af
ac:
	if l2 != 1 {
		goto a7
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cq {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cq + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	c = aS
	goto B
ad:
	bv = 0
	hs = m.G1
	ht = Fn12564(m, l3, l1+l2<<2, b+72, bv, b+68, l2, bt, hs+3783, bv)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ht < bv {
		goto bG
	}
	if l2 != 0 {
		c = V
		goto B
	}
	if V != 0 {
		c = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 3783
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 123923
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aR+123345, b+48)
	a = m.M
	goto i
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	goto ad
bD:
	hF = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	v = hF
	goto bE
bF:
	hG = m.G31
	if v == hG {
		goto av
	}
	hH = m.G30
	if v == hH {
		goto av
	}
	hI = m.G5
	if v != hI {
		goto bJ
	}
av:
	hJ = m.G31
	cy = base.B2i32(v == hJ)
bK:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	if cy != 0 {
		goto af
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[87])))
	hM = m.G23
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	cC = 0
	Fn12435(m, hN, hL, cC, cC)
	a = m.M
	cD = cB
bL:
	Q = 0
	R = cD
	S = 754
	goto l
bJ:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cx < cw {
		cD = cw
		goto bL
	}
	cy = cx
	goto bK
ba:
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cG + 1
bM:
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bN:
	hQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	J = W
	i = by
	j = hQ
	goto bb
d:
	e = 0
	f = C
	g = D
	goto a
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	aB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aB == bP {
		k = bP
		goto bO
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = jo
bO:
	jp = m.G80
	ac = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = m.G79
	if k == ac {
		ad = aB
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(jq)))
	if k == z {
		ad = aB
		goto D
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if -1 < js {
		goto ax
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jt&64 == 0 {
		goto ax
	}
	if ac == 0 {
		goto bP
	}
	aC = 1
	if k == ac {
		s = aC
		goto b
	}
	if k == z {
		s = aC
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bQ != 0 {
		goto bQ
	}
	bR = k
bR:
	if bR == 0 {
		goto bS
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if eT != ac {
		bR = eT
		goto bR
	}
	s = aC
b:
	a6 = s
E:
	a7 = aB
	e2 = a6
bT:
	if e2 == 0 {
		goto bU
	}
	ad = a7
D:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = e3
	if ad == e3 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e4 {
		goto p
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e5
	if e5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = J
	if bh == 0 {
		goto F
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gr {
		goto F
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gs
	if gs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gu
	if gu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	cj = 0
	if j == cj {
		U = cj
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		U = cj
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gw
	ck = 0
	if gw == ck {
		hg = ck
		goto ae
	}
	U = ck
	goto f
q:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ab == eO {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ab = eN
	goto q
ay:
	eN = 0
	goto ai
bc:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bV
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, cK, hU)
	a = m.M
	if hV == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	bA = Fn12448(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		goto ay
	}
	K = bA
	goto be
bf:
	hZ = m.Env.PyObject_GetAttr(m, K, cL)
	a = m.M
	x = hZ
	goto bg
bW:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = base.B2i32(ip-iq == 0)
	goto g
az:
	do = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < do {
		ab = a1
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dp
	if dp != 0 {
		ab = a1
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ab = a1
	goto q
bm:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dn == dm {
		goto m
	}
	a0 = dn
	a1 = dm
	goto az
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a0 = dl
	a1 = x
	goto az
bh:
	h3 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	ar = h3
	goto bi
bj:
	h7 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	aU = h7
	goto bk
bl:
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cT + 1
bX:
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cU + 1
bY:
	bB = 3
	bC = b + 72
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		L = at
		aV = bC
		aW = bB
		X = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = at
	aV = bC
	aW = bB
	X = as
	goto w
bn:
	ie = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = ie
	goto bo
aA:
	dk = 0
	if bJ < dk {
		e = dk
		f = d
		g = aX
		goto a
	}
	N = bJ
	goto g
an:
	in = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	io = Fn12562(m, in)
	a = m.M
	bJ = io
	goto aA
bp:
	if d == q {
		N = 1
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G35
	if db == ii {
		ij = Fn12585(m, d, q)
		a = m.M
		bJ = ij
		goto aA
	}
	ik = m.G36
	if db != ik {
		goto an
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aZ != bF {
		goto bZ
	}
	au = int32(uint32(aZ) >> 3)
b0:
	if au == 0 {
		N = 1
		goto g
	}
	if au == 1 {
		goto bW
	}
	dh = au<<2 + 8
	bG = au
	bH = d + dh
	bI = q + dh
b1:
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(bI)))
	di = il - im
	if uint32(bG) < 2 {
		goto b2
	}
	dj = -4
	if di == 0 {
		bG = bG + -1
		bH = bH + dj
		bI = bI + dj
		goto b1
	}
b2:
	N = base.B2i32(di == 0)
	goto g
bZ:
	dc = 3
	dd = aZ & dc
	if dd != bF&dc {
		N = 0
		goto g
	}
	de = 0
	df = 3
	dg = int32(uint32(aZ) >> (uint(df) % 32))
	if base.B2i32(dg-int32(uint32(bF)>>(uint(df)%32)) != de)&base.B2i32(dd != 1) != 0 {
		N = de
		goto g
	}
	au = dg
	goto b0
bq:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[88])))
	ex = Fn12664(m, d, jb)
	a = m.M
	if 0 <= ex {
		goto b3
	}
	e = al
	f = d
	g = 778
	goto a
br:
	iu = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	r = iu
	goto bs
bv:
	iA = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	n = iA
	goto bw
by:
	iE = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	Z = iE
	goto bz
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	iJ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[89])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dX == 0 {
		goto b4
	}
	iL = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	y = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	dY = 774
	if y == 0 {
		e = a2
		f = d
		g = dY
		goto a
	}
	iN = m.G31
	if y == iN {
		goto aC
	}
	iO = m.G30
	if y == iO {
		goto aC
	}
	iP = m.G5
	if y != iP {
		goto b6
	}
aC:
	iQ = m.G31
	d1 = base.B2i32(y == iQ)
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	if d1 == d4 {
		goto aE
	}
	iR = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[83])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if d6 == 0 {
		goto b8
	}
	iT = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	o = iT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bN = 775
	if o == 0 {
		C = d
		D = bN
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d7 + 1
ca:
	iV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[80])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d9 == 0 {
		goto cb
	}
	iX = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	aa = iX
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa == 0 {
		e = o
		f = d
		g = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	ay = m.Env.PyObject_VectorcallMethod(m, i0, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aH
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if ay == eg {
		C = d
		D = bN
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
cd:
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ek = 0
	az = m.Env.PyObject_VectorcallMethod(m, i3, b+72, int32(-2147483646), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if az != 0 {
		goto ce
	}
	e = ek
	f = d
	g = 776
	goto a
b4:
	iM = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	y = iM
	goto b5
b6:
	dZ = 0
	d0 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d0 < dZ {
		e = dZ
		f = d
		g = dY
		goto a
	}
	d1 = d0
	goto b7
aE:
	i4 = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ep {
		goto cf
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = ep + 1
cf:
	eq = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = J
	if a3 == 0 {
		goto H
	}
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto I
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	i6 = m.G5
	if j == 0 {
		E = i6
		F = d
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	i7 = m.G5
	if 1073741823 < ev {
		E = i7
		F = d
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	i8 = m.G5
	if ew != 0 {
		E = i8
		F = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i9 = m.G5
	E = i9
	F = d
	goto e
b8:
	iU = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	o = iU
	goto b9
cb:
	iY = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	aa = iY
	goto cc
ce:
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
b3:
	if ex == 0 {
		goto cg
	}
	jc = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[81])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ez == 0 {
		goto ch
	}
	je = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	O = je
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	a4 = 779
	if O == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if bO == 0 {
		goto aL
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if jg == 0 {
		goto aL
	}
	eB = m.G5
	aA = m.Env.PySlice_New(m, eB, d, eB)
	a = m.M
	if aA == 0 {
		e = al
		f = d
		g = a4
		goto a
	}
	eC = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	ji = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, O, aA, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if ji < 0 {
		e = eC
		f = d
		g = a4
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
cg:
	if i == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if j == 0 {
		U = d
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		U = d
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		U = d
		goto f
	}
	hg = d
	goto ae
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = m.G1
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+49892, b)
	a = m.M
	e = al
	f = d
	g = a4
	goto a
ch:
	jf = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	O = jf
	goto ci
aO:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if aI == bi {
		goto L
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto L
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gz
	if gz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	if aJ == 0 {
		goto M
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gA {
		goto M
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gB
	if gB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gE)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cl
	if I == cl {
		goto cj
	}
	kx = m.G5
	if I != kx {
		goto ck
	}
cj:
	if I == 0 {
		goto O
	}
	gF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gF {
		goto O
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gG
	if gG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	gJ = 0
	aM = gJ
	gK = cl
	aN = gJ
cl:
	Fn12582(m, aK, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gL {
		goto aP
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gM
	if gM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	gN = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bj == 0 {
		goto P
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto P
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
P:
	if aN == 0 {
		goto Q
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gQ {
		goto Q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gR
	if gR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if aM == 0 {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto aQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if ky == ap {
		goto aQ
	}
	kz = m.Env.PyException_SetTraceback(m, bl, ap)
	a = m.M
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bl
	if bm == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
S:
	if bk == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	if ap == 0 {
		goto U
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gY {
		goto U
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gZ
	if gZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	C = bn
	D = gx
	goto d
h:
	aH = ah
	aI = ai
	gx = aj
	aJ = 0
	goto aO
n:
	ah = 0
	ai = aF
	aj = aG
	goto h
bU:
	if a7 != 0 {
		goto cm
	}
	l = 0
cn:
	jC = m.G74
	ae = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = m.G75
	if l == ae {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(jD)))
	if l == A {
		goto V
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto aR
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jG&64 == 0 {
		goto aR
	}
	if ae == 0 {
		goto co
	}
	aD = 1
	if l == ae {
		t = aD
		goto c
	}
	if l == A {
		t = aD
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b0 != 0 {
		goto cp
	}
	b1 = l
cq:
	if b1 == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if e6 != ae {
		b1 = e6
		goto cq
	}
	t = aD
c:
	a8 = t
W:
	ff = a8
cs:
	if ff == 0 {
		goto ct
	}
V:
	fg = m.G1
	Fn12445(m, fg+3739, 757, fg+903)
	a = m.M
	Fn12582(m, w, b+108, b+104, b+100)
	a = m.M
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto aS
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if jM == am {
		goto aS
	}
	jN = m.Env.PyException_SetTraceback(m, ba, am)
	a = m.M
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(fh)+88))
	*(*int32)(unsafe.Add(a, uint32(fh)+88)) = ba
	if bb == 0 {
		goto X
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto X
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	if a9 == 0 {
		goto Y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fk {
		goto Y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fl
	if fl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if am == 0 {
		goto Z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	C = bc
	D = 761
	goto d
ax:
	jx = m.Env.PyErr_GivenExceptionMatches(m, k, ac)
	a = m.M
	if jx == 0 {
		goto cu
	}
	jy = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ad = jy
	goto D
bP:
	eX = 1
	if k == z {
		s = eX
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bW == 0 {
		goto cv
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= eY {
		goto cw
	}
	a6 = 0
	goto E
bS:
	ju = m.G14
	if ac == ju {
		s = aC
		goto b
	}
	bV = k
cx:
	if bV == 0 {
		goto cy
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if eW != z {
		bV = eW
		goto cx
	}
	s = aC
	goto b
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if !(1 <= eU) {
		a6 = 0
		goto E
	}
	bS = bQ + 16
	bT = eU + -1
cz:
	eV = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = base.B2i32(eV == ac) | base.B2i32(eV == z)
	if bU != 0 {
		s = bU
		goto b
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cz
	}
	s = bU
	goto b
cy:
	jv = m.G14
	a6 = base.B2i32(z == jv)
	goto E
cv:
	bZ = k
cA:
	if bZ == 0 {
		goto cB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if e1 != z {
		bZ = e1
		goto cA
	}
	s = eX
	goto b
cw:
	bX = bW + 16
	bY = eY + -1
cC:
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	e0 = base.B2i32(eZ == z)
	if eZ == z {
		s = e0
		goto b
	}
	if bY != 0 {
		bX = bX + 4
		bY = bY + -1
		goto cC
	}
	s = e0
	goto b
cB:
	jw = m.G14
	s = base.B2i32(z == jw)
	goto b
cu:
	jz = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a7 = jA
	e2 = jz
	goto bT
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l = jB
	goto cn
ct:
	fo = *(*int32)(unsafe.Add(a, uint32(w)+88))
	jO = m.G70
	bd = 757
	aE = 0
	if fo == aE {
		C = aE
		D = bd
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jO)))
	if af == P {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if fp&67108864 == 0 {
		goto cD
	}
	jQ = Fn12571(m, af, P)
	a = m.M
	cd = jQ
aT:
	fu = 0
	if cd == fu {
		e = fu
		f = aE
		g = bd
		goto a
	}
aa:
	fv = m.G1
	Fn12445(m, fv+3739, 757, fv+903)
	a = m.M
	Fn12582(m, w, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fw + 1
cE:
	jY = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[81])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fy == 0 {
		goto cF
	}
	j0 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	B = j0
cG:
	fz = 763
	if B == 0 {
		gd = fz
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fA + 1
cH:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	be = m.Env.PyObject_VectorcallMethod(m, j3, b+72, int32(-2147483647), H)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto ab
	}
	ce = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		fD = ce
		goto cI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC
cI:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if be == 0 {
		aF = H
		aG = fz
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	j4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[92])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fI == 0 {
		goto cJ
	}
	j6 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, fH)
	a = m.M
	h = j6
cK:
	ag = 764
	if h == 0 {
		aF = H
		aG = ag
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[93])))
	if fJ != j8 {
		goto cL
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cf&1 == 0 {
		goto cM
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		u = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fK + 1
	u = an
j:
	fU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	ke = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[92])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kf)+76))
	if fX == 0 {
		goto cN
	}
	kg = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, c, fW, u)
	a = m.M
	fY = kg
cO:
	fZ = 0
	if fZ <= fY {
		goto cP
	}
	ah = fZ
	ai = u
	aj = ag
	goto h
aR:
	jK = m.Env.PyErr_GivenExceptionMatches(m, l, ae)
	a = m.M
	if jK != 0 {
		goto V
	}
	jL = m.Env.PyErr_GivenExceptionMatches(m, l, A)
	a = m.M
	ff = jL
	goto cs
co:
	fa = 1
	if l == A {
		t = fa
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if b6 == 0 {
		goto cQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if 1 <= fb {
		goto cR
	}
	a8 = 0
	goto W
cr:
	jH = m.G14
	if ae == jH {
		t = aD
		goto c
	}
	b5 = l
cS:
	if b5 == 0 {
		goto cT
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if e9 != A {
		b5 = e9
		goto cS
	}
	t = aD
	goto c
cp:
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if !(1 <= e7) {
		a8 = 0
		goto W
	}
	b2 = b0 + 16
	b3 = e7 + -1
cU:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = base.B2i32(e8 == ae) | base.B2i32(e8 == A)
	if b4 != 0 {
		t = b4
		goto c
	}
	if b3 != 0 {
		b2 = b2 + 4
		b3 = b3 + -1
		goto cU
	}
	t = b4
	goto c
cT:
	jI = m.G14
	a8 = base.B2i32(A == jI)
	goto W
cQ:
	b9 = l
cV:
	if b9 == 0 {
		goto cW
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if fe != A {
		b9 = fe
		goto cV
	}
	t = fa
	goto c
cR:
	b7 = b6 + 16
	b8 = fb + -1
cX:
	fc = *(*int32)(unsafe.Add(a, uint32(b7)))
	fd = base.B2i32(fc == A)
	if fc == A {
		t = fd
		goto c
	}
	if b8 != 0 {
		b7 = b7 + 4
		b8 = b8 + -1
		goto cX
	}
	t = fd
	goto c
cW:
	jJ = m.G14
	t = base.B2i32(A == jJ)
	goto c
cD:
	jR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if -1 < jS {
		goto r
	}
	if -1 < fp {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jT&1073741824 == 0 {
		goto r
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jU&64 == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ca == 0 {
		goto cY
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if fq < 1 {
		C = aE
		D = bd
		goto d
	}
	cb = ca + 16
	fr = fq
cZ:
	jV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jV == P {
		goto aa
	}
	fs = fr + -1
	if fs == 0 {
		C = aE
		D = bd
		goto d
	}
	cb = cb + 4
	fr = fs
	goto cZ
r:
	jX = m.Env.PyErr_GivenExceptionMatches(m, af, P)
	a = m.M
	cd = jX
	goto aT
cY:
	cc = af
c0:
	if cc == 0 {
		goto c1
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if ft != P {
		cc = ft
		goto c0
	}
	goto aa
c1:
	jW = m.G14
	cd = base.B2i32(P == jW)
	goto aT
cF:
	j1 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	B = j1
	goto cG
c2:
	ge = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	gh = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gi = 0
	bg = m.Env.PyObject_VectorcallMethod(m, kt, b+72, int32(-2147483645), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto aY
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if bg != 0 {
		goto c4
	}
	aF = gi
	aG = 768
	goto n
aU:
	aF = 0
	aG = gd
	goto n
cJ:
	j7 = m.Env.PyObject_GetAttr(m, c, fH)
	a = m.M
	h = j7
	goto cK
c5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fL != 0 {
		goto c6
	}
	fS = fR
c7:
	fT = m.Env.PyLong_FromLong(m, fS+1)
	a = m.M
	if fT == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fT
	goto j
cL:
	kd = m.G35
	if fJ != kd {
		goto c8
	}
	kD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fP = m.Env.PyFloat_FromDouble(m, base.F64_add(kD, float64(1)))
	a = m.M
	if fP == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fP
	goto j
cM:
	fL = cf & 2
	fM = int32(uint32(cf) >> 3)
	if fM == 1 {
		goto c5
	}
	if fM != 2 {
		goto c9
	}
	kB = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ho = kB<<30 | kC
	if fL != 0 {
		goto da
	}
	hp = ho
db:
	fN = m.Env.PyLong_FromLongLong(m, hp+1)
	a = m.M
	if fN == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fN
	goto j
c9:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	fO = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	if fO == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fO
	goto j
da:
	hp = 0 - ho
	goto db
c8:
	fQ = m.Env.PyNumber_InPlaceAdd(m, h, an)
	a = m.M
	if fQ == 0 {
		ah = h
		ai = H
		aj = ag
		goto h
	}
	u = fQ
	goto j
c6:
	fS = 0 - fR
	goto c7
cN:
	kh = m.Env.PyObject_SetAttr(m, c, fW, u)
	a = m.M
	fY = kh
	goto cO
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	ki = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[83])))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if f3 == 0 {
		goto dc
	}
	kk = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, c, f2)
	a = m.M
	p = kk
dd:
	cg = 767
	ch = 0
	if p == ch {
		aF = ch
		aG = cg
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f4 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f4 + 1
de:
	km = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[80])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f6 == 0 {
		goto df
	}
	ko = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	ao = ko
dg:
	if ao != 0 {
		goto dh
	}
	aH = p
	aI = ch
	gx = cg
	aJ = p
	goto aO
dc:
	kl = m.Env.PyObject_GetAttr(m, c, f2)
	a = m.M
	p = kl
	goto dd
df:
	kp = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	ao = kp
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	bf = m.Env.PyObject_VectorcallMethod(m, kr, b+72, int32(-2147483646), int32(0))
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto a0
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	f9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f9 {
		goto a1
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga
	if ga != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto a2
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bf != 0 {
		goto c2
	}
	gd = cg
	goto aU
c4:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a3:
	gn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a4:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn12417(m, ku)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	kv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12417(m, kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	kw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn12417(m, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	goto p
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gH + 1
di:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aL != 0 {
		goto dj
	}
	cn = 0
a5:
	aM = cn
	gK = I
	aN = cm
	goto cl
dj:
	gI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gI {
		cn = aL
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gI + 1
	cn = aL
	goto a5
}
func Fn13417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, ge, b, c, gf, gg, bN, gh, gi, gj, gk, H, bO, gl, gm, gn int32
	var bP, ba, gp, gq, aC, bQ, bR, bS, bT, gr, V, bU, gs, gt, gu, gv int32
	var gw, gx, gy, bV, bW, bX, bY, W, bZ, gz, gA, gB, gC, gD, gE, gF int32
	var b0, b1, X, b2, gG, gH, gI, b3, gJ, gK, b4, b5, aD, gL, b6, l int32
	var b7, bb, s, gM, gN, b8, gO, bc, b9, bd, ca, cb, be, bf, cc, cd int32
	var gP, gQ, gR, ce, cf, cg, ch, ci, cj, aE, aF, ck, cl, Y, cm, cn int32
	var gS, gT, aG, co, cp, cq, cr, cs, gU, aH, ct, gV, gW, gX, cu, gY int32
	var gZ, C, g0, g1, bg, bh, cv, cw, cx, cy, cz, al, cA, Z, cB, g int32
	var cC, cD, cE, cF, h, cG, cH, aI, cI, cJ, g2, g3, g4, g5, cK, cL int32
	var cM, cN, cO, g6, o, cP, g7, g8, g9, cQ, cR, cS, cT, cU, i, cV int32
	var cW, cX, aJ, cY, cZ, ha, hb, hc, hd, c0, c1, bi, he, hf, hg, hh int32
	var hi, c2, c3, c4, hj, p, c5, hk, hl, hm, c6, aK, c7, hn, ho, hp int32
	var hq, c8, hr, c9, hs, ht, t, bj, hu, hv, da, hw, hx, hy, D, hz int32
	var bk, db, hA, hB, dc, I, dd, hC, hD, hE, hF, hG, de, df, dg, J int32
	var q, dh, di, dj, dk, hH, dl, hI, hJ, bl, dm, hK, hL, hM, hN, bm int32
	var dn, am, do, dp, dq, dr, hO, hP, aL, ds, dt, du, dv, dw, dx, hQ int32
	var dy, dz, hR, hS, hT, hU, dA, hV, aM, hW, r, dB, dC, hX, hY, hZ int32
	var dD, n, h0, E, dE, h1, h2, h3, h4, h5, dF, h6, dG, h7, h8, h9 int32
	var ia, K, dH, ib, ic, bn, bo, dI, dJ, dK, dL, an, dM, aa, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, aN, dV, dW, dX, dY, id, ie, ig, dZ, d int32
	var ih, F, d0, ii, ij, ik, il, im, d1, in, d2, io, ip, iq, ir, j int32
	var aO, L, d3, is, it, d4, iu, iv, iw, d5, ix, bp, iy, ao, d6, d7 int32
	var iz, iA, iB, d8, u, iC, d9, iD, ea, iE, iF, v, eb, ec, iG, iH int32
	var bq, br, ed, ee, ef, eg, ab, eh, ei, ap, ej, ac, ek, el, em, en int32
	var eo, iI, iJ, aq, bs, ep, eq, iK, iL, bt, bu, er, es, et, eu, ar int32
	var ev, ad, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aP, eG, eH, bv int32
	var ae, af, eI, bw, bx, by, bz, ag, ah, ai, eJ, eK, eL, eM, aQ, e int32
	var f, eN, eO, eP, eQ, eR, eS, eT, as, at, au, av, aw, eU, eV, eW int32
	var eX, eY, eZ, e0, N, O, P, aR, Q, R, S, T, G, aS, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, w, bA, iM int32
	var fg, fh, bB, fi, ax, fj, bC, fk, x, y, bD, iN, U, fl, iO, iP int32
	var iQ, fm, iR, iS, fn, fo, fp, aT, iT, fq, k, bE, aU, z, iU, iV int32
	var fr, iW, bF, fs, bG, ft, fu, bH, bI, fv, fw, iX, iY, iZ, fx, fy int32
	var fz, aV, fA, fB, fC, fD, fE, fF, aj, aW, aX, i0, i1, aY, fG, fH int32
	var fI, fJ, fK, fL, fM, aZ, a0, fN, fO, ak, fP, fQ, i2, i3, a1, fR int32
	var fS, fT, fU, fV, a2, a3, fW, a4, fX, fY, fZ, f0, f1, f2, a5, f3 int32
	var f4, f5, a6, f6, f7, f8, a7, f9, ga, bJ, bK, bL, ay, az, aA, gb int32
	var gc, A, B, bM, i4, gd, a8, a9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gn, gu, gB, gI, gX, g9, hi, hm, hp, hy, hE, hT, h3, ik, iw, iQ
	_ = i1
	aB = 0
	ge = m.G0
	b = ge - 272
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aB
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gf {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		a9 = aB
	}
l:
	m.G0 = b + 272
	return a9
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	a9 = a8
	goto l
b:
	bM = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if i4 == bM {
		a8 = bM
		goto h
	}
	gd = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, gd+34178, B, gd+2568)
	a = m.M
	a8 = bM
	goto h
m:
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		A = ay
		B = aA
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		A = ay
		B = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ay
	B = aA
	goto b
Z:
	if bK == 0 {
		A = bJ
		B = bL
		goto b
	}
	ay = bJ
	az = bK
	aA = bL
	goto m
i:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aS
	if N == aS {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if P == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	ff = *(*int32)(unsafe.Add(a, uint32(G)+92))
	w = *(*int32)(unsafe.Add(a, uint32(ff)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(ff))) = bA
	if w == bA {
		goto a3
	}
	iM = m.G5
	if w != iM {
		goto a4
	}
a3:
	if w == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	fk = 0
	x = fk
	y = fk
	bD = bA
a5:
	Fn13334(m, G, b+268, b+264, b+260)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(iN)+24))
	if U != 0 {
		goto a6
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fl + 26544
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, fl+76954, b)
	a = m.M
	fV = 0
a7:
	a2 = fV
	a3 = 676
v:
	fW = *(*int32)(unsafe.Add(a, uint32(G)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = bD
	if a4 == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f1 {
		goto y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	if f2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		goto z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f4
	if f4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == f5 {
		goto A
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f6 {
		goto A
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f7
	if f7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f8
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == f8 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bJ = G
	bK = a2
	bL = a3
	goto Z
aa:
	e0 = 0
	N = e0
	O = eU
	P = eV
	aR = eW
	Q = e0
	R = eX
	S = eY
	T = eZ
	goto i
f:
	eU = as
	eV = at
	eW = au
	eX = av
	eY = aw
	eZ = 0
	goto aa
ab:
	as = eQ
	at = eR
	au = eS
	av = 0
	aw = eT
	goto f
ac:
	eQ = eN
	eR = 0
	eS = eO
	eT = eP
	goto ab
a:
	eN = e
	eO = f
	eP = 0
	goto ac
ad:
	aQ = 0
	N = eJ
	O = eK
	P = aQ
	aR = eL
	Q = aQ
	R = aQ
	S = eM
	T = aQ
	goto i
c:
	eJ = ag
	eK = ah
	eL = ai
	eM = 0
	goto ad
C:
	N = p
	O = bw
	P = bx
	aR = bj
	Q = t
	R = by
	S = bz
	T = 0
	goto i
d:
	eI = 0
	bw = ae
	bx = eI
	by = eI
	bz = af
	goto C
D:
	e = 0
	f = bv
	goto a
E:
	e = 0
	f = 672
	goto a
F:
	e = 0
	f = 674
	goto a
g:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(gr)+24))
	if V != 0 {
		goto a8
	}
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU + 26544
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, bU+76954, b+32)
	a = m.M
	e = 0
	f = 663
	goto a
a2:
	if l2 == 0 {
		goto F
	}
	goto g
a1:
	if l2 != 0 {
		goto g
	}
	goto E
a0:
	gg = m.G5
	if l2 == gg {
		goto a9
	}
	bN = 659
	if l2 == 0 {
		A = l1
		B = bN
		goto b
	}
	gh = m.G1
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.Env.PyErr_SetString(m, gj, gh+34336)
	a = m.M
	A = l1
	B = bN
	goto b
a9:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(gk)+24))
	if H == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO + 26544
		gl = m.G15
		gm = *(*int32)(unsafe.Add(a, uint32(gl)))
		gn = m.Env.PyErr_Format(m, gm, bO+76954, b+16)
		a = m.M
		e = 0
		f = 662
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bP + 1
ba:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ba
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
	aC = m.Env.PyObject_VectorcallMethod(m, gq, b+248, int32(-2147483647), ba)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto ae
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if aC == 0 {
		e = ba
		f = 662
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto g
a8:
	gv = m.G31
	if V == gv {
		goto af
	}
	gw = m.G30
	if V == gw {
		goto af
	}
	gx = m.G5
	if V != gx {
		goto bb
	}
af:
	gy = m.G31
	bX = base.B2i32(V == gy)
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 0 {
		goto bd
	}
	W = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if W != 0 {
		goto be
	}
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ + 66808
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, bZ+76954, b+64)
	a = m.M
	e = 0
	f = 665
	goto a
bb:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if bV <= bW {
		bX = bW
		goto bc
	}
	e = bV
	f = 663
	goto a
ag:
	if cs == 0 {
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(gU)+16))
	if aH != 0 {
		goto bf
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct + 66616
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ct+76954, b+144)
	a = m.M
	e = 0
	f = 666
	goto a
bd:
	X = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	if X != 0 {
		goto bg
	}
	b2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2 + 26544
	gG = m.G15
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, b2+76954, b+48)
	a = m.M
	A = l1
	B = 676
	goto b
be:
	gC = m.G31
	if W == gC {
		goto ah
	}
	gD = m.G30
	if W == gD {
		goto ah
	}
	gE = m.G5
	if W != gE {
		goto bh
	}
ah:
	gF = m.G31
	cs = base.B2i32(W == gF)
	goto ag
bh:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if b0 <= b1 {
		cs = b1
		goto ag
	}
	e = b0
	f = 665
	goto a
bg:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gJ = m.G20
	if b3 == gJ {
		goto bi
	}
	gK = m.G21
	if b3 != gK {
		goto bj
	}
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		b5 = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
	b5 = 0
bk:
	l = X
	b7 = 0
	bb = b5
bl:
	s = b7
G:
	if bb != 0 {
		goto bm
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gN = m.G20
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gM != gN {
		goto bn
	}
	if b8 <= s {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gO+s<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b9 < 1073741824 {
		cb = b9
		be = bc
		goto ai
	}
	bf = bc
aj:
	cj = bf
	aE = s + 1
bo:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj
	if aF == 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cl
	if cl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
bp:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cn
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Y
	aG = m.Env.PyObject_VectorcallMethod(m, gT, b+248, int32(-2147483647), cn)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	if aG != 0 {
		goto bq
	}
	bJ = l1
	bK = l
	bL = 677
	goto Z
bj:
	aD = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if aD == 0 {
		A = l1
		B = 676
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(gL)+112))
	if b6 != 0 {
		l = aD
		b7 = -1
		bb = b6
		goto bl
	}
	ay = l1
	az = aD
	aA = 676
	goto m
j:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto al
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		a8 = cg
		goto h
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	a8 = ci
	goto h
bm:
	cc = m.T0[bb].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if cc != 0 {
		cj = cc
		aE = s
		goto bo
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto j
	}
	gP = m.G22
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn13226(m, cd, gQ)
	a = m.M
	if gR != 0 {
		goto br
	}
	ay = l1
	az = l
	aA = 676
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(be))) = cb + 1
	bf = be
	goto aj
bn:
	if b8 <= s {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+16+s<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		bf = bd
		goto aj
	}
	cb = ca
	be = bd
	goto ai
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bq:
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cq {
		s = aE
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cr
	if cr != 0 {
		s = aE
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	s = aE
	goto G
e:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(hQ)+32))
	if dy != 0 {
		goto bs
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dz + 6250
	hR = m.G15
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, dz+76954, b+80)
	a = m.M
	e = 0
	f = 671
	goto a
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		C = aH
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cu + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+16))
	C = gZ
bt:
	g0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g1 = m.G43
	if g0 == g1 {
		goto bu
	}
	cz = b + 252
	al = C
	cA = -2147483648
	Z = 0
bv:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	g = Fn13193(m, al, cz, cA)
	a = m.M
	if Z == cB {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto I
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	h = 0
	cG = 666
	if g == h {
		e = h
		f = cG
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
bw:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if aI == 0 {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cI {
		goto J
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	g2 = m.G31
	if g == g2 {
		goto an
	}
	g3 = m.G30
	if g == g3 {
		goto an
	}
	g4 = m.G5
	if g != g4 {
		goto bx
	}
an:
	g5 = m.G31
	cM = base.B2i32(g == g5)
by:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto ao
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	if cM == 0 {
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g6)+36))
	if o != 0 {
		goto bz
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP + 28860
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, cP+76954, b+160)
	a = m.M
	e = h
	f = 667
	goto a
bu:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
bA:
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cw + 1
bB:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ap
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	cz = b + 248
	al = bg
	cA = 1
	Z = bh
	goto bv
bx:
	cK = 0
	cL = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cK <= cL {
		cM = cL
		goto by
	}
	eJ = g
	eK = 0
	eL = cG
	eM = cK
	goto ad
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ + 1
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+112))
	if cS == 0 {
		goto bD
	}
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cT != 0 {
		i = cT
		goto aq
	}
	cU = Fn13419(m)
	a = m.M
	if cU != 0 {
		i = cU
		goto aq
	}
	ag = o
	ah = h
	ai = 667
	goto c
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto as
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	if c2 == 0 {
		goto e
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(hj)+24))
	if p != 0 {
		goto bE
	}
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5 + 26544
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, c5+76954, b+192)
	a = m.M
	e = h
	f = 669
	goto a
bD:
	he = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = he
	hf = m.G1
	hg = m.G10
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+34194, b+176)
	a = m.M
	ag = o
	ah = h
	ai = 667
	goto c
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto at
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if aJ == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	ha = m.G31
	if i == ha {
		goto au
	}
	hb = m.G30
	if i == hb {
		goto au
	}
	hc = m.G5
	if i != hc {
		goto bG
	}
au:
	hd = m.G31
	c2 = base.B2i32(i == hd)
	goto ar
bG:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto ar
	}
	bi = 0
	eU = bi
	eV = bi
	eW = 667
	eX = bi
	eY = c0
	eZ = i
	goto aa
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c6 + 1
bH:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK == 0 {
		c7 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = c7 + 33959
		hn = m.G27
		ho = *(*int32)(unsafe.Add(a, uint32(hn)))
		hp = m.Env.PyErr_Format(m, ho, c7+11168, b+208)
		a = m.M
		ag = p
		ah = h
		ai = 669
		goto c
	}
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[98])))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if c9 == 0 {
		goto bI
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, aK, c8)
	a = m.M
	t = hs
bJ:
	bj = 669
	if t == 0 {
		ag = p
		ah = h
		ai = bj
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	if hv != 0 {
		goto bK
	}
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = da + 51597
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, da+76954, b+224)
	a = m.M
	ae = h
	af = 0
	goto d
bI:
	ht = m.Env.PyObject_GetAttr(m, aK, c8)
	a = m.M
	t = ht
	goto bJ
bK:
	D = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if D == 0 {
		ae = h
		af = 0
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < db {
		dc = bk
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = db + 1
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	dc = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = dc
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		goto bM
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dd + 26371
	hC = m.G27
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, dd+11168, b+240)
	a = m.M
bN:
	dg = 0
	bw = h
	bx = dg
	by = D
	bz = dg
	goto C
L:
	q = m.Env.PyNumber_Add(m, D, J)
	a = m.M
	if q != 0 {
		goto bO
	}
	bw = h
	bx = J
	by = D
	bz = 0
	goto C
bM:
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hG = m.G21
	if hF != hG {
		goto bP
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		J = I
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = de + 1
	J = I
	goto L
bP:
	df = m.Env.PySequence_Tuple(m, I)
	a = m.M
	if df != 0 {
		J = df
		goto L
	}
	goto bN
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dh {
		goto av
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = di
	if di != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if dl == 0 {
		goto bQ
	}
	hI = m.G1
	hJ = m.Env.Py_EnterRecursiveCall(m, hI+19374)
	a = m.M
	if hJ != 0 {
		ae = h
		af = q
		goto d
	}
	bl = 0
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, t, q, bl)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		am = dm
		goto ax
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK != 0 {
		ae = bl
		af = q
		goto d
	}
	hL = m.G1
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	m.Env.PyErr_SetString(m, hN, hL+55649)
	a = m.M
	ae = bl
	af = q
	goto d
ax:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto ay
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto az
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = am
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	aL = m.Env.PyObject_VectorcallMethod(m, hP, b+248, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aA
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aB:
	if aL == 0 {
		bv = bj
		goto D
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
bQ:
	bm = 0
	dn = m.Env.PyObject_Call(m, t, q, bm)
	a = m.M
	if dn == bm {
		ae = bm
		af = q
		goto d
	}
	am = dn
	goto ax
bs:
	hU = m.G5
	dA = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[100])))
	aM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[101])))
	hW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, hV, aM, hW)
	a = m.M
	if dy != hU {
		goto bR
	}
	if r == 0 {
		goto bS
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		n = r
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
	n = r
aC:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h0)+24))
	if E != 0 {
		goto bT
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE + 26544
	h1 = m.G15
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, dE+76954, b+96)
	a = m.M
	ag = n
	ah = 0
	ai = 672
	goto c
bR:
	if r == 0 {
		goto bU
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		d = r
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dX + 1
	d = r
aD:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ih)+24))
	if F != 0 {
		goto bV
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d0 + 26544
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, d0+76954, b+112)
	a = m.M
	eN = 0
	eO = 674
	eP = d
	goto ac
bS:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bW
	}
	hX = m.G11
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dC, hY)
	a = m.M
	if hZ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dD = Fn13206(m, aM)
	a = m.M
	if dD == 0 {
		goto E
	}
	n = dD
	goto aC
bT:
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h5 = m.G20
	if h4 != h5 {
		goto bX
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dF <= h6>>1 {
		goto bY
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dG
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+dG<<2)))
	K = h8
aE:
	dH = 672
	if K != 0 {
		goto bZ
	}
	ag = n
	ah = 0
	ai = dH
	goto c
bX:
	ia = Fn13368(m, E)
	a = m.M
	K = ia
	goto aE
bY:
	h9 = Fn13367(m, E)
	a = m.M
	K = h9
	goto aE
bZ:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G43
	if ib == ic {
		goto b0
	}
	an = n
	dM = b + 252
	aa = 0
	dN = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	dO = Fn13193(m, an, dM, dN)
	a = m.M
	if aa == 0 {
		goto M
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto aF
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto aG
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dU
	if dU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	if dO == 0 {
		bv = dH
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a9 = dO
	goto l
b0:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dI + 1
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dJ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ + 1
b3:
	dK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	an = bn
	dM = b + 248
	aa = bo
	dN = 2
	goto b1
bU:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto b4
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dY, ie)
	a = m.M
	if ig == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dZ = Fn13206(m, aM)
	a = m.M
	if dZ == 0 {
		goto F
	}
	d = dZ
	goto aD
bV:
	il = *(*int32)(unsafe.Add(a, uint32(F)+4))
	im = m.G20
	if il != im {
		goto b5
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	in = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if d1 <= in>>1 {
		goto b6
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d2
	io = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(io+d2<<2)))
	j = ip
aI:
	aO = 0
	L = 674
	if j != 0 {
		goto b7
	}
	d3 = 0
	as = d3
	at = d3
	au = L
	av = aO
	aw = d
	goto f
b5:
	ir = Fn13368(m, F)
	a = m.M
	j = ir
	goto aI
b6:
	iq = Fn13367(m, F)
	a = m.M
	j = iq
	goto aI
b7:
	is = *(*int32)(unsafe.Add(a, uint32(c)+8))
	it = *(*int32)(unsafe.Add(a, uint32(is)+12))
	if it == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4 + 78923
		iu = m.G15
		iv = *(*int32)(unsafe.Add(a, uint32(iu)))
		iw = m.Env.PyErr_Format(m, iv, d4+76954, b+128)
		a = m.M
		as = 0
		at = j
		au = L
		av = aO
		aw = d
		goto f
	}
	d5 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[100])))
	bp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[102])))
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ix, bp, iy)
	a = m.M
	if ao == 0 {
		goto b8
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		u = ao
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6 + 1
	u = ao
aJ:
	iC = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[103])))
	iD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ea == 0 {
		goto b9
	}
	iE = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, u, d9)
	a = m.M
	v = iE
ca:
	if v != 0 {
		goto cb
	}
	as = u
	at = j
	au = L
	av = aO
	aw = d
	goto f
aK:
	as = 0
	at = j
	au = L
	av = aO
	aw = d
	goto f
b8:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto cc
	}
	iz = m.G11
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, d7, iA)
	a = m.M
	if iB == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d8 = Fn13206(m, bp)
	a = m.M
	if d8 == 0 {
		goto aK
	}
	u = d8
	goto aJ
b9:
	iF = m.Env.PyObject_GetAttr(m, u, d9)
	a = m.M
	v = iF
	goto ca
cb:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto aL
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ec
	if ec != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	iG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iH = m.G43
	if iG == iH {
		goto cd
	}
	ab = 0
	eh = b + 252
	ei = -2147483648
	ap = v
ce:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = Fn13193(m, ap, eh, ei)
	a = m.M
	if ab == ej {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < em {
		goto aM
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = en
	if en != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	eo = 0
	if ac != 0 {
		goto cf
	}
	eQ = eo
	eR = j
	eS = L
	eT = d
	goto ab
cd:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ed + 1
cg:
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee + 1
ch:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto aN
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	ab = br
	eh = b + 248
	ei = 1
	ap = bq
	goto ce
cf:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	aq = Fn13380(m, iJ, ac)
	a = m.M
	if aq == 0 {
		bs = 0
		N = bs
		O = eo
		P = j
		aR = L
		Q = ac
		R = bs
		S = d
		T = bs
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ep {
		goto aO
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eq
	if eq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iL = m.G43
	if iK == iL {
		goto ci
	}
	ar = d
	ev = b + 252
	ad = 0
	ew = -2147483646
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ad
	ex = Fn13193(m, ar, ev, ew)
	a = m.M
	if ad == 0 {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto aP
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto aQ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto aR
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	if ex == 0 {
		bv = L
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a9 = ex
	goto l
ci:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er + 1
ck:
	es = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < es {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = es + 1
cl:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	ar = bt
	ev = b + 248
	ad = bu
	ew = 3
	goto cj
a4:
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fi + 1
cm:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ax != 0 {
		goto cn
	}
	bC = 0
aT:
	x = bC
	y = bB
	bD = w
	goto a5
cn:
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fj {
		bC = ax
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj + 1
	bC = ax
	goto aT
a6:
	fm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iR = m.G20
	if fm == iR {
		goto co
	}
	iS = m.G21
	if fm != iS {
		goto cp
	}
co:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if fn <= 1073741823 {
		goto cq
	}
	k = U
	bE = 0
	aU = 0
aU:
	z = bE
R:
	if aU != 0 {
		goto cr
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iU != iV {
		goto cs
	}
	if fr <= z {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(iW+z<<2)))
	fs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if fs < 1073741824 {
		fu = fs
		bH = bF
		goto aV
	}
	bI = bF
aW:
	fM = bI
	aZ = z + 1
ct:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fM
	if a0 == 0 {
		goto S
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto S
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fO
	if fO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
S:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fP + 1
cu:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fQ
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
	a1 = m.Env.PyObject_VectorcallMethod(m, i3, b+248, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fR {
		goto aX
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fS
	if fS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	if a1 != 0 {
		goto cv
	}
	a2 = k
	a3 = 677
	goto v
cp:
	fp = 676
	aT = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aT != 0 {
		goto cw
	}
	a2 = 0
	a3 = fp
	goto v
cq:
	*(*int32)(unsafe.Add(a, uint32(U))) = fn + 1
	fo = 0
	k = U
	bE = fo
	aU = fo
	goto aU
cw:
	iT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	if fq == 0 {
		a2 = aT
		a3 = fp
		goto v
	}
	k = aT
	bE = -1
	aU = fq
	goto aU
k:
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bD
	if aV == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto V
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aX == 0 {
		goto aZ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if i0 == aj {
		goto aZ
	}
	i1 = m.Env.PyException_SetTraceback(m, aX, aj)
	a = m.M
aZ:
	aY = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = aX
	if aY == 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	if aW == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
X:
	if aj == 0 {
		goto Y
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto Y
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	A = G
	B = aR
	goto b
cr:
	fv = m.T0[aU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if fv != 0 {
		fM = fv
		aZ = z
		goto ct
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto k
	}
	iX = m.G22
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = Fn13226(m, fw, iY)
	a = m.M
	if iZ == 0 {
		fV = k
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aV:
	*(*int32)(unsafe.Add(a, uint32(bH))) = fu + 1
	bI = bH
	goto aW
cs:
	if fr <= z {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k+16+z<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ft {
		bI = bG
		goto aW
	}
	fu = ft
	bH = bG
	goto aV
cv:
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		z = aZ
		goto R
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fU
	if fU != 0 {
		z = aZ
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	z = aZ
	goto R
}
func Fn14367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hr, b, cX, hs, aY, cY, b2, cZ, b3, c0, ht, hu, b4, c1, b5, c2 int32
	var aZ, hv, hw, hx, hy, hz, c3, b6, b7, c4, hA, c5, c6, b8, ag, ah int32
	var hB, hC, hD, hE, c7, D, o, U, hF, hG, c8, hH, hI, c9, da, hJ int32
	var hK, hL, db, hM, dc, hN, hO, c, hP, dd, hQ, de, hR, hS, p, a0 int32
	var a1, b9, df, hT, hU, dg, dh, di, a2, dj, hV, dk, hW, a3, ca, a4 int32
	var a5, dl, a6, a7, aI, dm, dn, s, V, E, j, hX, hY, do, hZ, cb int32
	var dp, cc, dq, cd, dr, ce, ds, dt, h0, h1, h2, aJ, du, dv, h3, ai int32
	var dw, dx, dy, dz, g, dA, dB, cf, q, h4, h5, h6, h7, dC, h8, dD int32
	var h9, ia, k, dE, ib, cg, ic, aK, dF, dG, id, ie, ig, ch, h, ih int32
	var ii, dH, ij, dI, ik, dJ, dK, dL, il, dM, dN, im, dO, in, dP, dQ int32
	var io, dR, dS, ip, dT, iq, dU, ir, dV, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, dW, dX, iB, iC, aj, aL, ci, a8, t, dY, dZ, d0, d1, iD int32
	var iE, iF, iG, d2, d3, d4, d5, d6, d7, iH, d8, iI, d9, iJ, iK, u int32
	var ea, eb, ec, iL, cj, iM, aM, ed, ee, iN, iO, iP, ef, ck, eg, aN int32
	var eh, ei, ej, ek, el, iQ, em, iR, en, iS, iT, W, eo, ep, eq, cl int32
	var er, es, d, e, iU, iV, et, eu, ev, ew, iW, ex, iX, ey, iY, iZ int32
	var X, cm, a9, i0, ba, i1, i2, i3, ez, J, eA, eB, eC, i4, i5, i6 int32
	var eD, ak, eE, eF, cn, i7, i8, al, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var i9, ja, co, cp, eO, eP, cq, cr, eQ, eR, bb, bc, aO, bd, cs, eS int32
	var eT, eU, eV, eW, n, be, bf, ct, eX, eY, jb, l, eZ, aP, jc, cu int32
	var Y, jd, e0, cv, e1, cw, e2, je, Z, v, w, jf, e3, jg, e4, jh int32
	var ji, f, K, jj, jk, jl, jm, jn, jo, e5, cx, jp, e6, jq, jr, aa int32
	var e7, cy, e8, e9, cz, js, fa, jt, ju, ab, cA, fb, fc, fd, fe, jv int32
	var jw, jx, jy, ff, jz, fg, r, fh, fi, cB, jA, jB, bg, fj, aQ, ac int32
	var fk, fl, cC, cD, jC, jD, jE, jF, am, fm, fn, fo, fp, fq, fr, jG int32
	var jH, an, ao, fs, ft, cE, cF, fu, fv, L, ad, bh, bi, fw, ap, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, cG, fJ, jI, x, jJ int32
	var jK, jL, jM, fK, fL, fM, fN, fO, jN, fP, jO, fQ, jP, jQ, N, O int32
	var jR, bj, jS, jT, jU, fR, F, fS, fT, cH, jV, fU, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, bk, aq, j7, fV, j8, fW, j9, ka, cI int32
	var kb, kc, kd, bl, fX, fY, fZ, ke, f0, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, cJ, ko, kp, f1, kq, cK, kr, ks, i, kt, ku, kv, kw, f2 int32
	var f3, f4, f5, kx, bm, ky, y, f6, f7, kz, kA, kB, f8, cL, f9, ga int32
	var kC, kD, kE, gb, cM, gc, aR, gd, ge, cN, gf, aS, gg, gh, kF, cO int32
	var gi, G, gj, kG, kH, gk, kI, kJ, gl, gm, gn, gp, gq, aT, gr, gs int32
	var gt, gu, aU, kK, kL, aV, gv, gw, kM, gx, gy, bn, gz, H, I, gA int32
	var z, A, B, C, gB, bo, gC, gD, gE, gF, gG, gH, cP, cQ, kN, P int32
	var Q, R, S, T, cR, cS, cT, cU, cV, cW, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, ar, as, at, au, av, aw, ax, ay, az, gQ, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gR, gS, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ae, af, bU int32
	var gT, gU, bV, gV, gW, bW, gX, gY, gZ, g0, g1, g2, g3, aA, aB, aC int32
	var aD, aE, aF, aG, aH, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, bX, hi, hj, bY, hk, hl, aW, bZ, kO, kP, kQ, b0, hm int32
	var hn, b1, ho, hp, hq, aX int32
	var kR int64
	_, _, _ = hx, iA, kQ
	hr = m.G0
	b = hr - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hs
	kR = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kR
	if l3 == 0 {
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto h
	}
	if aY == 0 {
		goto aa
	}
	cY = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto ab
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 4647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 30434
	hv = m.G10
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, aZ+123345, b+16)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b1 == 0 {
		goto r
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		goto r
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
r:
	hq = m.G1
	Fn14309(m, hq+4639, 60, hq+2550)
	a = m.M
	aX = 0
j:
	m.G0 = b + 144
	return aX
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b0 == 0 {
		goto i
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hm {
		goto i
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn
	if hn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ + 4647
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ + 30434
	kO = m.G10
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bZ+123345, b+48)
	a = m.M
	goto h
a3:
	aW = ag + 2
	goto d
a4:
	aW = ag + 3
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[106])))
	if hG == U {
		goto ac
	}
	c8 = 61
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[107])))
	c9 = Fn14368(m, D, hI)
	a = m.M
	if 0 <= c9 {
		goto a5
	}
	a0 = c8
	a1 = 0
s:
	b9 = 0
	P = b9
	Q = b9
	R = a0
	S = a1
	T = b9
c:
	cR = P
	cS = 0
	cT = Q
	cU = R
	cV = S
	cW = T
ad:
	gI = 0
	gJ = cR
	gK = cS
	gL = cT
	gM = cU
	gN = cV
	gO = cW
a6:
	gP = 0
	ar = gI
	as = gJ
	at = gK
	au = gL
	av = gM
	aw = gN
	ax = gO
	ay = gP
	az = gP
e:
	bM = ar
	bN = as
	bO = at
	bP = au
	bQ = av
	bR = aw
	bS = ax
	bT = ay
	ae = az
	af = 0
t:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bU == 0 {
		goto u
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gT {
		goto u
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gU
	if gU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
u:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV == 0 {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gV {
		goto v
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gW
	if gW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
v:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto w
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto w
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gZ {
		goto x
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g0
	if g0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g1 {
		goto y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g2
	if g2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	g3 = m.G1
	Fn14309(m, g3+4639, bQ, g3+2550)
	a = m.M
	aA = bM
	aB = 0
	aC = bN
	aD = bO
	aE = bP
	aF = bR
	aG = bS
	aH = bT
ae:
	if aF == 0 {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g6 {
		goto A
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g7
	if g7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aG == 0 {
		goto C
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ha {
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hb
	if hb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hc {
		goto D
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hd
	if hd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aA == 0 {
		goto E
	}
	he = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < he {
		goto E
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hf
	if hf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hg {
		goto F
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hh
	if hh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bX == 0 {
		goto G
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hi {
		goto G
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hj
	if hj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
G:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bY == 0 {
		aX = aB
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hk {
		aX = aB
		goto j
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hl
	if hl != 0 {
		aX = aB
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aX = aB
	goto j
af:
	c3 = (2 - l2) & 3
	if c3 == 0 {
		b8 = l2
		goto a7
	}
	b6 = l2
	b7 = b + 80 + l2<<2
	c4 = c3
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if hA == 0 {
		aW = b6
		goto d
	}
	c5 = b6 + 1
	c6 = c4 + -1
	if c6 != 0 {
		b6 = c5
		b7 = b7 + 4
		c4 = c6
		goto a8
	}
	b8 = c5
a7:
	if uint32(l2+1) < 3 {
		goto k
	}
	ag = b8
	ah = b + 80 + b8<<2
a9:
	hB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hB == 0 {
		aW = ag
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hC != 0 {
		goto ba
	}
	aW = ag + 1
	goto d
a0:
	hy = m.G1
	hz = Fn14349(m, l3, cY, b+112, b+80, l2, aY, hy+4647)
	a = m.M
	if hz < 0 {
		goto h
	}
	goto af
aa:
	if l2 != 2 {
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c1 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	goto k
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c0 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	ht = m.G1
	hu = Fn14349(m, l3, cY, b+112, b+80, l2, aY, ht+4647)
	a = m.M
	if hu < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto af
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cZ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	goto ab
ba:
	hD = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hD == 0 {
		goto a3
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hE == 0 {
		goto a4
	}
	c7 = ag + 4
	if c7 != 2 {
		ag = c7
		ah = ah + 16
		goto a9
	}
	goto k
l:
	bM = bE
	bN = bF
	bO = bG
	bP = bH
	bQ = bI
	bR = c
	bS = bJ
	bT = 0
	ae = bL
	af = bK
	goto t
ag:
	gR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gR {
		bE = bv
		bF = bw
		bG = bx
		bH = by
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto l
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gS
	if gS != 0 {
		bE = bv
		bF = bw
		bG = bx
		bH = by
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	goto l
m:
	bu = 0
	bv = bu
	bw = bp
	bx = bu
	by = bq
	bz = br
	bA = bs
	bB = bt
	bC = bu
	bD = bu
	goto ag
ah:
	gQ = 0
	bp = dj
	bq = gQ
	br = p
	bs = 63
	bt = gQ
	goto m
bf:
	df = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hT = m.G20
	if df == hT {
		goto bg
	}
	hU = m.G21
	if df != hU {
		goto bh
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if dg <= 1073741823 {
		goto bi
	}
	a6 = 0
	a7 = p
	aI = 0
H:
	dm = b + 116
	dn = 0
	s = dn
	V = a6
	E = a7
	j = dn
bj:
	if aI != 0 {
		goto bk
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hY = m.G20
	do = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if hX != hY {
		goto bl
	}
	if do <= V {
		goto n
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hZ+V<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dp < 1073741824 {
		cd = cb
		dr = dp
		goto ai
	}
	ce = cb
aj:
	dz = V + 1
	g = ce
bm:
	if s == 0 {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	cf = 64
	q = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[108])))
	h6 = m.Env.PyObject_HasAttrWithError(m, g, h5)
	a = m.M
	switch h6 + 1 {
	case 0:
		bM = q
		bN = g
		bO = q
		bP = j
		bQ = cf
		bR = c
		bS = q
		bT = q
		ae = q
		af = q
		goto t
	case 1:
		goto bn
	default:
	}
	h7 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[108])))
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dD == 0 {
		goto bo
	}
	h9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, g, dC)
	a = m.M
	k = h9
bp:
	if k == 0 {
		P = g
		Q = j
		R = cf
		S = c
		T = q
		goto c
	}
	dE = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[109])))
	cg = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[110])))
	ic = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ib, cg, ic)
	a = m.M
	if aK == 0 {
		goto bq
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	h = aK
bs:
	ih = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ii = m.G36
	if ih != ii {
		goto bt
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ij = m.G36
	if dH != ij {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(dI) {
		goto bu
	}
	ik = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dJ = ik * (1 - dI&3)
	if dJ != 0 {
		goto bv
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if dK < 1073741824 {
		aL = k
		ci = dK
		goto K
	}
	a8 = k
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	t = a8
al:
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iD = m.G31
	if t == iD {
		goto ao
	}
	iE = m.G30
	if t == iE {
		goto ao
	}
	iF = m.G5
	if t != iF {
		goto bw
	}
ao:
	iG = m.G31
	d4 = base.B2i32(t == iG)
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if d4 == d7 {
		eq = j
		goto aq
	}
bn:
	iH = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[111])))
	iI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if d9 == 0 {
		goto by
	}
	iJ = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, g, d8)
	a = m.M
	u = iJ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u != 0 {
		goto bA
	}
	P = g
	Q = j
	R = 66
	S = c
	T = q
	goto c
ac:
	hL = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[112])))
	hM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dc == 0 {
		goto bB
	}
	hN = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, o, db)
	a = m.M
	c = hN
bC:
	if c != 0 {
		goto bD
	}
	a0 = 62
	a1 = 0
	goto s
a5:
	if c9 != 0 {
		goto ac
	}
	da = 0
	hJ = m.G23
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	Fn14350(m, hK, da)
	a = m.M
	a0 = c8
	a1 = da
	goto s
bB:
	hO = m.Env.PyObject_GetAttr(m, o, db)
	a = m.M
	c = hO
	goto bC
bD:
	hP = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[113])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if de == 0 {
		goto bE
	}
	hR = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	p = hR
bF:
	if p != 0 {
		goto bf
	}
	a0 = 63
	a1 = c
	goto s
bE:
	hS = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	p = hS
	goto bF
ar:
	if 1073741823 < ca {
		a6 = a3
		a7 = a4
		aI = a5
		goto H
	}
	dl = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		a6 = a3
		a7 = a4
		aI = a5
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	a6 = a3
	a7 = a4
	aI = a5
	goto H
bh:
	a2 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	dj = 0
	if a2 == dj {
		goto ah
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hV)+112))
	if dk == 0 {
		goto ah
	}
	hW = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = -1
	ca = hW
	a4 = a2
	a5 = dk
	goto ar
bi:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	di = 0
	a3 = di
	ca = dh
	a4 = p
	a5 = di
	goto ar
as:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	s = g
	V = dz
	E = kN
	j = u
	goto bj
L:
	P = g
	Q = u
	R = cP
	S = c
	T = cQ
	goto c
f:
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[114])))
	if d != iV {
		goto bG
	}
	et = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < eu {
		n = et
		goto at
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ev))) = eu + 1
	n = ev
at:
	be = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = 0
	if be != 0 {
		goto bH
	}
	ct = 0
	ar = ct
	as = d
	at = ct
	au = e
	av = 77
	aw = c
	ax = n
	ay = ct
	az = bf
	goto e
n:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto au
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[114])))
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw + 1
bI:
	if s == 0 {
		d = ai
		e = j
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dx {
		d = ai
		e = j
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dy
	if dy != 0 {
		d = ai
		e = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = ai
	e = j
	goto f
bk:
	ds = m.T0[aI].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ds != 0 {
		dz = V
		g = ds
		goto bm
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto n
	}
	h0 = m.G22
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = Fn14369(m, dt, h1)
	a = m.M
	if h2 != 0 {
		goto bJ
	}
	aJ = 0
	ar = aJ
	as = s
	at = aJ
	au = j
	av = 63
	aw = c
	ax = aJ
	ay = aJ
	az = aJ
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dr + 1
	ce = cd
	goto aj
bl:
	if do <= V {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E+V<<2+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		ce = cc
		goto aj
	}
	cd = cc
	dr = dq
	goto ai
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aq:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < er {
		goto av
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = es
	if es != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d = g
	e = eq
	goto f
bo:
	ia = m.Env.PyObject_GetAttr(m, g, dC)
	a = m.M
	k = ia
	goto bp
aw:
	bp = g
	bq = j
	br = k
	bs = 64
	bt = 0
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(aL))) = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	t = aL
	goto al
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	if aj == 0 {
		goto aw
	}
	t = aj
	goto al
bK:
	iC = m.Env.PyLong_FromSsize_t(m, dM&dJ)
	a = m.M
	aj = iC
	goto o
bt:
	iB = m.Env.PyNumber_And(m, k, h)
	a = m.M
	aj = iB
	goto o
ax:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	bp = g
	bq = j
	br = k
	bs = 64
	bt = dX
	goto m
bq:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ay
	}
	id = m.G11
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dG, ie)
	a = m.M
	if ig != 0 {
		goto bL
	}
	dW = b + 136
	goto ax
ay:
	ch = Fn14315(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	if ch == 0 {
		goto aw
	}
	h = ch
	goto bs
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
J:
	dR = *(*int32)(unsafe.Add(a, uint32(dH)+48))
	if dR == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+52))
	if dS == 0 {
		goto p
	}
	ip = m.G41
	dT = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, k, h)
	a = m.M
	if ip != dT {
		aj = dT
		goto o
	}
	iq = m.G41
	dU = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < dU {
		goto p
	}
	ir = m.G41
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = dV
	if dV != 0 {
		goto p
	}
	is = m.G41
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 38
	it = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	iy = m.G10
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, ix+123706, b)
	a = m.M
	dW = b + 132
	goto ax
az:
	in = m.G36
	dP = *(*int32)(unsafe.Add(a, uint32(in)+48))
	if dP == 0 {
		goto J
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+52))
	if dQ == 0 {
		goto J
	}
	io = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, k, h)
	a = m.M
	aj = io
	goto o
bu:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if im&1 == 0 {
		goto az
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= dO {
		a8 = h
		goto ak
	}
	aL = h
	ci = dO
	goto K
bv:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dL) {
		goto az
	}
	il = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = il * (1 - dL&3)
	if dM != 0 {
		goto bK
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= dN {
		a8 = h
		goto ak
	}
	aL = h
	ci = dN
	goto K
bw:
	d2 = 0
	d3 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d2 <= d3 {
		d4 = d3
		goto bx
	}
	cR = g
	cS = d2
	cT = j
	cU = cf
	cV = c
	cW = 0
	goto ad
by:
	iK = m.Env.PyObject_GetAttr(m, g, d8)
	a = m.M
	u = iK
	goto bz
bA:
	if j == 0 {
		goto M
	}
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ea {
		goto M
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	ec = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[109])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[115])))
	iM = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iL, cj, iM)
	a = m.M
	if aM == 0 {
		goto bM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ed + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	aN = aM
bO:
	eh = 67
	ei = m.Env.PyObject_IsInstance(m, u, aN)
	a = m.M
	if ei == -1 {
		cP = eh
		cQ = q
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aA:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if ei == el {
		goto as
	}
	iQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[116])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if en == 0 {
		goto bP
	}
	iS = m.T0[en].(func(*base.Module, int32, int32) int32)(m, u, em)
	a = m.M
	W = iS
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W == 0 {
		cP = eh
		cQ = q
		goto L
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if W != g {
		goto as
	}
	eq = u
	goto aq
bM:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aC
	}
	iN = m.G11
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, ee, iO)
	a = m.M
	if iP != 0 {
		goto bR
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	eg = ef
bS:
	cP = 67
	cQ = eg
	goto L
aC:
	ck = Fn14315(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	if ck != 0 {
		aN = ck
		goto bO
	}
	eg = q
	goto bS
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bP:
	iT = m.Env.PyObject_GetAttr(m, u, em)
	a = m.M
	W = iT
	goto bQ
bG:
	if d != c {
		goto bT
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ew
	iW = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[117])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ey == ew {
		goto bU
	}
	iY = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, c, ex)
	a = m.M
	X = iY
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	cm = 75
	a9 = 0
	if X == a9 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	i0 = m.G1
	ba = m.Env.PyObject_Repr(m, X)
	a = m.M
	if ba == 0 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[118])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	i3 = m.G17
	if i2 == i3 {
		J = ba
		goto bW
	}
	ez = Fn14370(m, ba, i1)
	a = m.M
	if ez == 0 {
		P = d
		Q = e
		R = cm
		S = c
		T = a9
		goto c
	}
	J = ez
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eA {
		goto aD
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eB
	if eB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	eC = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn14371(m, b+112, 3, i6+21, eD<<25>>31+int32(uint32(eD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	if ak != 0 {
		goto bX
	}
	bp = d
	bq = e
	br = J
	bs = 75
	bt = 0
	goto m
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ja = m.G43
	if i9 != ja {
		bb = -2147483647
		bc = dm
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eO + 1
bZ:
	eP = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eP {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eP + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
	cq = 2
	cr = b + 112
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		bb = cq
		bc = cr
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		bb = cq
		bc = cr
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bb = cq
	bc = cr
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cs = Fn14308(m, bd, bc, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	if aO == 0 {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eS {
		goto O
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eT
	if eT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if cs != 0 {
		n = cs
		goto at
	}
	cR = d
	cS = eU
	cT = e
	cU = 76
	cV = c
	cW = 0
	goto ad
bU:
	iZ = m.Env.PyObject_GetAttr(m, c, ex)
	a = m.M
	X = iZ
	goto bV
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	i7 = m.G10
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	al = Fn14308(m, i8, b+96, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	eG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eI = 75
	if al == 0 {
		eJ = 0
		gI = cn
		gJ = d
		gK = eJ
		gL = e
		gM = eI
		gN = c
		gO = eJ
		goto a6
	}
	eK = 0
	Fn14350(m, al, eK)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	P = d
	Q = e
	R = eI
	S = c
	T = eK
	goto c
bH:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = c
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		l = be
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = jb
b2:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eZ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = n
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	cu = jc
b4:
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	if Y == 0 {
		goto b5
	}
	jd = m.G5
	if Y != jd {
		goto b6
	}
b5:
	e0 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if e0 != 0 {
		cu = e0
		goto b4
	}
	cv = 0
	Z = cv
	v = cv
	w = cv
b7:
	jf = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[121])))
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if e4 == 0 {
		goto b8
	}
	jh = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, o, e3)
	a = m.M
	f = jh
b9:
	if f != 0 {
		goto ca
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	jj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn14299(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	jk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn14299(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	jl = m.G4
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn14372(m, aP, jm)
	a = m.M
	if jn != 0 {
		goto cb
	}
	bn = 79
P:
	gz = 0
	z = K
	A = bn
	B = gz
	C = gz
b:
	gB = *(*int32)(unsafe.Add(a, uint32(aP)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = Z
	if bo == 0 {
		goto Q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gC {
		goto Q
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gD
	if gD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Q:
	if v == 0 {
		goto R
	}
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		goto R
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	gG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gG {
		goto S
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gH
	if gH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if z == 0 {
		bE = f
		bF = d
		bG = l
		bH = e
		bI = A
		bJ = n
		bK = B
		bL = C
		goto l
	}
	bv = f
	bw = d
	bx = l
	by = e
	bz = z
	bA = A
	bB = n
	bC = B
	bD = C
	goto ag
b6:
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e1 + 1
cc:
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e2 + 1
cd:
	je = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	v = cw
	w = je
	goto b7
b8:
	ji = m.Env.PyObject_GetAttr(m, o, e3)
	a = m.M
	f = ji
	goto b9
a:
	gA = 0
	z = gA
	A = H
	B = I
	C = gA
	goto b
T:
	gj = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	gk = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	kI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gm = 25
	gn = 31
	gp = 2
	gq = 7
	aT = Fn14371(m, b+112, 4, kI+kJ+116, gl<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gl)>>(uint(gp)%32))&gq|(gk<<(uint(gm)%32)>>(uint(gn)%32)+int32(uint32(gk)>>(uint(gp)%32))&gq))
	a = m.M
	if aT != 0 {
		goto ce
	}
	z = K
	A = O
	B = G
	C = F
	goto b
g:
	kt = m.G31
	if i == kt {
		goto aI
	}
	ku = m.G30
	if i == ku {
		goto aI
	}
	kv = m.G5
	if i != kv {
		goto cf
	}
aI:
	kw = m.G31
	f4 = base.B2i32(i == kw)
cg:
	f5 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[109])))
	bm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[123])))
	ky = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, kx, bm, ky)
	a = m.M
	if f4 == 0 {
		goto ch
	}
	if y == 0 {
		goto ci
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f6 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	gf = y
ck:
	aS = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	if aS == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gg + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = l
	gh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gh {
		cO = aS
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gh + 1
	kF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cO = kF
cm:
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = i
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gi
	aA = f
	aB = cO
	aC = d
	aD = l
	aE = e
	aF = c
	aG = n
	aH = i
	goto ae
cb:
	cG = m.G1
	Fn14309(m, cG+4639, 79, cG+2550)
	a = m.M
	Fn14373(m, aP, b+132, b+136, b+140)
	a = m.M
	fJ = 81
	jI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[124])))
	x = Fn14374(m, o, jI)
	a = m.M
	if x == 0 {
		bn = fJ
		goto P
	}
	jJ = m.G31
	if x == jJ {
		goto aK
	}
	jK = m.G30
	if x == jK {
		goto aK
	}
	jL = m.G5
	if x != jL {
		goto cn
	}
aK:
	jM = m.G31
	fM = base.B2i32(x == jM)
co:
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto aL
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	if fM == 0 {
		goto cp
	}
	jN = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[117])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fQ == 0 {
		goto cq
	}
	jP = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	N = jP
cr:
	O = 82
	if N == 0 {
		bn = O
		goto P
	}
	jR = m.G1
	bj = m.Env.PyObject_Repr(m, N)
	a = m.M
	if bj != 0 {
		goto cs
	}
	z = K
	A = O
	B = N
	C = 0
	goto b
ca:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[121])))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto ct
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, cx, e5)
	a = m.M
	aa = jq
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	e7 = 91
	cy = 0
	if aa == cy {
		H = e7
		I = cy
		goto a
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[121])))
	cz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[114])))
	js = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fa == 0 {
		goto cv
	}
	jt = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, cz, e9)
	a = m.M
	ab = jt
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	cA = 0
	if ab == cA {
		z = cA
		A = e7
		B = cy
		C = cA
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fb {
		goto aM
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fc
	if fc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa != ab {
		goto aO
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[124])))
	jx = m.Env.PyObject_GetOptionalAttr(m, o, jw, b+112)
	a = m.M
	if jx != 0 {
		goto cx
	}
	jy = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ff {
		goto cy
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = ff + 1
cy:
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fg
	aQ = 0
	ac = fg
q:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aP
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cC
	if aQ == cC {
		goto aO
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cD
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jD
	jE = m.G10
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	am = Fn14308(m, jF, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	fm = 93
	if am == cD {
		H = fm
		I = cC
		goto a
	}
	fn = 0
	Fn14350(m, am, fn)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto aQ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	H = fm
	I = fn
	goto a
ct:
	jr = m.Env.PyObject_GetAttr(m, cx, e5)
	a = m.M
	aa = jr
	goto cu
cv:
	ju = m.Env.PyObject_GetAttr(m, cz, e9)
	a = m.M
	ab = ju
	goto cw
aO:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fr {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fr + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	jG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jH = m.G43
	if jG == jH {
		goto cA
	}
	L = fq
	ad = f
	bh = dm
	bi = -2147483648
U:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ap = Fn14308(m, ad, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if L == fw {
		goto V
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto V
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		goto aR
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fB
	if ap != 0 {
		goto cB
	}
	H = 95
	I = fB
	goto a
cx:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fh = 92
	if r == 0 {
		H = fh
		I = 0
		goto a
	}
	fi = m.G31
	cB = base.B2i32(r == fi)
	if r == fi {
		aQ = cB
		ac = r
		goto q
	}
	jA = m.G30
	if r == jA {
		aQ = cB
		ac = r
		goto q
	}
	jB = m.G5
	if r == jB {
		aQ = cB
		ac = r
		goto q
	}
	bg = 0
	fj = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fj < bg {
		z = bg
		A = fh
		B = bg
		C = bg
		goto b
	}
	aQ = fj
	ac = r
	goto q
cA:
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fs {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fs + 1
cC:
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ft {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	cE = 1
	cF = b + 112
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fu {
		L = an
		ad = ao
		bh = cF
		bi = cE
		goto U
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fv
	if fv != 0 {
		L = an
		ad = ao
		bh = cF
		bi = cE
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	L = an
	ad = ao
	bh = cF
	bi = cE
	goto U
cB:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fC
	if v == fC {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto W
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	if Z == 0 {
		goto X
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto X
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	if w == 0 {
		i = ap
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fH {
		i = ap
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fI
	if fI != 0 {
		i = ap
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = ap
	goto g
cn:
	fK = 0
	fL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fK <= fL {
		fM = fL
		goto co
	}
	z = x
	A = fJ
	B = fK
	C = 0
	goto b
cp:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn14375(m, aq, b+108, b+104, b+100)
	a = m.M
	j7 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[126])))
	j8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fW == 0 {
		goto cE
	}
	j9 = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, o, fV)
	a = m.M
	cI = j9
cF:
	if cI != 0 {
		goto cG
	}
	kb = m.G4
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn14372(m, aq, kc)
	a = m.M
	if kd == 0 {
		goto cH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = fX
	if bl == fX {
		goto Y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fY {
		goto Y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fZ
	if fZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	ke = m.G5
	f0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f0 {
		goto cI
	}
	kf = m.G5
	*(*int32)(unsafe.Add(a, uint32(kf))) = f0 + 1
cI:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14376(m, aq, kg, kh, ki)
	a = m.M
	kj = m.G5
	f1 = kj
cJ:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn14299(m, kq)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	kr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn14299(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	ks = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn14299(m, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	Fn14376(m, aP, v, Z, w)
	a = m.M
	i = f1
	goto g
cq:
	jQ = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	N = jQ
	goto cr
cs:
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[118])))
	jT = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	jU = m.G17
	if jT == jU {
		F = bj
		goto aS
	}
	fR = Fn14370(m, bj, jS)
	a = m.M
	if fR != 0 {
		F = fR
		goto aS
	}
	z = K
	A = O
	B = N
	C = 0
	goto b
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	cH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jV = m.G17
	if cH != jV {
		goto cK
	}
	fU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fU {
		G = D
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fU + 1
	G = D
	goto T
cK:
	jW = m.G36
	if cH != jW {
		goto cL
	}
	jX = m.G36
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
	jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	bk = jZ
aU:
	if bk != 0 {
		G = bk
		goto T
	}
	z = K
	A = 85
	B = 0
	C = F
	goto b
cL:
	j0 = m.G35
	if cH == j0 {
		j1 = m.G35
		j2 = *(*int32)(unsafe.Add(a, uint32(j1)+44))
		j3 = m.T0[j2].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		bk = j3
		goto aU
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[118])))
	j6 = m.Env.PyObject_Format(m, D, j5)
	a = m.M
	bk = j6
	goto aU
cE:
	ka = m.Env.PyObject_GetAttr(m, o, fV)
	a = m.M
	cI = ka
	goto cF
cG:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn14299(m, kn)
	a = m.M
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	ko = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn14299(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	kp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14299(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cJ
	f1 = cI
	goto cJ
cH:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	km = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn14376(m, aq, kk, kl, km)
	a = m.M
	bn = 87
	goto P
cf:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cg
	}
	bM = f
	bN = d
	bO = l
	bP = e
	bQ = 96
	bR = c
	bS = n
	bT = i
	ae = 0
	af = f2
	goto t
aJ:
	ar = f
	as = d
	at = l
	au = e
	av = 97
	aw = c
	ax = n
	ay = i
	az = bf
	goto e
ch:
	if y == 0 {
		goto cM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f9 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	gc = y
cO:
	aR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	if aR == 0 {
		cN = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gd + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = l
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ge
	aA = f
	aB = aR
	aC = d
	aD = l
	aE = e
	aF = c
	aG = n
	aH = i
	goto ae
ci:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto aV
	}
	kz = m.G11
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, f7, kA)
	a = m.M
	if kB != 0 {
		goto cQ
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f8
	ar = f
	as = d
	at = l
	au = e
	av = 97
	aw = c
	ax = n
	ay = i
	az = f8
	goto e
aV:
	cL = Fn14315(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	if cL != 0 {
		gf = cL
		goto ck
	}
	goto aJ
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
Z:
	ar = f
	as = d
	at = l
	au = e
	av = 99
	aw = c
	ax = n
	ay = i
	az = cN
	goto e
cM:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto aW
	}
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, ga, kD)
	a = m.M
	if kE != 0 {
		goto cR
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	cN = gb
	goto Z
aW:
	cM = Fn14315(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cM
	if cM == 0 {
		cN = bf
		goto Z
	}
	gc = cM
	goto cO
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aX
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gt {
		goto aY
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gu
	if gu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	kK = m.G10
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	aV = Fn14308(m, kL, b+96, -2147483647)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if aV == 0 {
		H = O
		I = aU
		goto a
	}
	kM = m.G5
	Fn14350(m, aV, kM)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gx {
		H = O
		I = aU
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gy
	if gy != 0 {
		H = O
		I = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	H = O
	I = aU
	goto a
}
