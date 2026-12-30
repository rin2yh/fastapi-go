//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p56"
	"unsafe"
)

func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+71197)
	a = m.M
	return 0
}
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, gY, b, cn, aP, co, bo, cp, bp, cq, bq, cr, gZ, g0, br, cs int32
	var bs, ct, bt, cu, aQ, g1, g2, g3, g4, g5, cv, cw, bu, bv, g6, bw int32
	var bx, O, P, g7, g8, g9, ha, cx, hb, cy, cz, k, c, hc, cA, hd int32
	var he, Q, cB, cC, hf, hg, cD, hh, cE, hi, hj, C, cF, hk, hl, cG int32
	var by, cH, cI, hm, cJ, hn, cK, ho, hp, R, bz, cL, cM, hq, hr, cN int32
	var hs, cO, ht, hu, S, cP, cQ, hv, hw, cR, hx, cS, hy, hz, T, cT int32
	var cU, bA, hA, hB, U, hC, hD, hE, cV, hF, bB, hG, ap, cW, cX, hH int32
	var hI, hJ, hK, hL, cY, D, cZ, hM, c0, c1, c2, hN, hO, l, c3, c4 int32
	var hP, c5, hQ, hR, c6, c7, aR, c8, hS, bC, aS, c9, hT, da, bD, db int32
	var dc, aq, hU, hV, hW, hX, hY, dd, hZ, de, df, h0, h1, h2, h3, aT int32
	var dg, aU, dh, bE, di, dj, bF, dk, dl, ar, as, at, dm, dn, h4, o int32
	var do, dp, h5, dq, h6, aV, E, h7, V, h8, au, h9, ia, ib, dr, ds int32
	var dt, du, dv, dw, t, u, v, ic, dx, id, bG, dy, dz, dA, ie, bH int32
	var dB, dC, dD, ig, dE, ih, dF, ii, bI, dG, ij, av, aw, dH, dI, bJ int32
	var bK, dJ, dK, B, aW, F, aX, p, dL, dM, dN, dO, bL, ik, dP, il int32
	var dQ, im, in, io, dR, bM, ip, dS, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, aY, dT, r, iB, dU, iC, dV, iD, iE, n, iF, bN, iG int32
	var dW, dX, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, aZ, iS, iT int32
	var a0, bO, dY, s, dZ, iU, iV, d0, d1, iW, iX, iY, d2, d3, d4, d5 int32
	var ax, d6, d7, d8, d9, ea, eb, iZ, i0, ay, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, a1, e, f, d, i1, el, i2, em, i3, i4, W, en, eo int32
	var ep, i5, i6, eq, i7, er, i8, i9, G, ja, jb, es, et, eu, ev, ew int32
	var ex, jc, ey, jd, je, ez, jf, eA, jg, eB, jh, ji, q, jj, eC, eD int32
	var jk, jl, jm, jn, eE, jo, az, eF, eG, eH, jp, bP, jq, aA, eI, eJ int32
	var jr, js, jt, eK, w, ju, jv, bQ, bR, eL, eM, eN, eO, eP, aB, X int32
	var eQ, H, eR, eS, eT, eU, jw, eV, jx, eW, jy, jz, eX, eY, eZ, e0 int32
	var jA, bS, jB, aC, e1, e2, jC, jD, jE, e3, x, jF, jG, bT, bU, e4 int32
	var e5, e6, e7, e8, aD, Y, e9, I, fa, fb, fc, fd, jH, fe, jI, ff int32
	var jJ, jK, fg, fh, fi, jL, fj, jM, fk, jN, jO, fl, jP, fm, jQ, fn int32
	var jR, jS, Z, fo, fp, jT, jU, fq, jV, fr, jW, jX, fs, jY, ft, jZ int32
	var fu, j0, j1, aa, fv, fw, j2, fx, j3, bV, j4, aE, fy, fz, j5, j6 int32
	var j7, fA, y, j8, j9, bW, bX, fB, fC, fD, fE, fF, aF, ab, fG, J int32
	var fH, fI, fJ, fK, ka, fL, kb, fM, kc, kd, fN, fO, fP, ke, fQ, kf int32
	var fR, kg, kh, ac, fS, fT, ki, fU, kj, bY, kk, aG, fV, fW, kl, km int32
	var kn, fX, z, ko, kp, bZ, b0, fY, fZ, f0, f1, f2, aH, ad, f3, K int32
	var f4, f5, f6, f7, kq, f8, kr, f9, ks, kt, ga, gb, gc, ae, af, ag int32
	var gd, ge, gf, ah, ai, a2, b1, b2, gg, gh, ku, kv, kw, kx, ky, gi int32
	var aI, gj, aJ, b3, b4, b5, b6, b7, gk, gl, b8, b9, ca, aK, cb, gm int32
	var gn, gp, gq, gr, a3, gs, gt, cc, cd, ce, cf, cg, a4, a5, a6, a7 int32
	var a8, gu, gv, L, A, aj, ak, gw, gx, aL, N, aM, a9, ba, bb, bc int32
	var bd, gy, gz, ch, ci, cj, ck, cl, gA, be, gB, gC, bf, bg, gD, g int32
	var h, i, j, gE, al, am, an, ao, gF, gG, gH, gI, gJ, gK, bh, gL int32
	var gM, bi, gN, gO, bj, gP, gQ, aN, bk, kz, kA, kB, bl, gR, gS, bm int32
	var gT, gU, bn, gV, gW, gX, aO int32
	var kC, kD int64
	var kE float64
	_, _, _, _, _ = g3, hX, h2, ky, kB
	cm = 0
	gY = m.G0
	b = gY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cn = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kD
	if l3 == cm {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto h
	}
	if aP == 0 {
		goto M
	}
	co = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 46027
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 27185
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, aQ+122245, b+48)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm == 0 {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gT {
		goto p
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gU
	if gU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bn == 0 {
		goto q
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		goto q
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if gW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	gX = m.G1
	Fn4655(m, gX+46000, 172, gX+2246)
	a = m.M
	aO = 0
j:
	m.G0 = b + 144
	return aO
h:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl == 0 {
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		goto i
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS
	if gS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 46027
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 27185
	kz = m.G10
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, bk+122245, b+80)
	a = m.M
	goto h
aY:
	aN = P + 2
	goto d
aZ:
	aN = P + 3
	goto d
a0:
	aN = l2 + bv
	goto d
k:
	hb = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[2])))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cA == 0 {
		goto a1
	}
	hd = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	Q = hd
a2:
	if Q != 0 {
		goto a3
	}
	gC = 186
a4:
	bf = 0
	bg = gC
r:
	gD = 0
	g = bf
	h = gD
	i = gD
	j = bg
a:
	gE = m.G1
	Fn4655(m, gE+46000, j, gE+2246)
	a = m.M
	al = g
	am = h
	an = i
	ao = 0
P:
	if al == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto t
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		aO = ao
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gP {
		aO = ao
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gQ
	if gQ != 0 {
		aO = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aO = ao
	goto j
Q:
	cv = 3
	cw = l2 & cv
	if cw == cv {
		bx = l2
		goto a5
	}
	bu = b + 104 + l2<<2
	bv = 0
a6:
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if g6 == 0 {
		goto a0
	}
	bw = bv + 1
	if cw^bw != 3 {
		bu = bu + 4
		bv = bw
		goto a6
	}
	bx = l2 + bw
a5:
	if uint32(l2) < 3 {
		goto k
	}
	O = b + 104 + bx<<2
	P = bx
a7:
	g7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g7 == 0 {
		aN = P
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if g8 != 0 {
		goto a8
	}
	aN = P + 1
	goto d
aV:
	g4 = m.G1
	g5 = Fn4764(m, l3, co, b+128, b+104, l2, aP, g4+46027)
	a = m.M
	if g5 < 0 {
		goto h
	}
	goto Q
M:
	if l2 != 3 {
		goto aX
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ct + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	goto k
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cr + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	gZ = m.G1
	g0 = Fn4764(m, l3, co, b+128, b+104, l2, aP, gZ+46027)
	a = m.M
	if g0 < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto Q
O:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cq + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto N
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	goto O
a8:
	g9 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if g9 == 0 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if ha == 0 {
		goto aZ
	}
	cx = P + 4
	if cx != 3 {
		O = O + 16
		P = cx
		goto a7
	}
	goto k
a1:
	he = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	Q = he
	goto a2
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		goto R
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	if cC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	hf = m.G5
	if Q == hf {
		goto e
	}
	hg = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[2])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cE == 0 {
		goto bf
	}
	hi = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	C = hi
bg:
	if C != 0 {
		goto bh
	}
	gC = 187
	goto a4
S:
	g = be
	h = be
	i = be
	j = gB
	goto a
T:
	be = gA
	gB = 194
	goto S
x:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	g = ci
	h = cj
	i = ck
	j = cl
	goto a
U:
	gy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gy {
		g = ba
		h = bb
		i = bc
		j = bd
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gz
	if gz != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		goto a
	}
	ch = a9
	ci = ba
	cj = bb
	ck = bc
	cl = bd
	goto x
f:
	a9 = aL
	ba = N
	bb = N
	bc = N
	bd = aM
	goto U
l:
	if L == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gx
	if gx != 0 {
		g = ak
		h = A
		i = A
		j = aj
		goto a
	}
	ch = L
	ci = ak
	cj = A
	ck = A
	cl = aj
	goto x
W:
	gu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gu {
		L = a4
		A = a6
		aj = a7
		ak = a8
		goto l
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gv
	if gv != 0 {
		L = a4
		A = a6
		aj = a7
		ak = a8
		goto l
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	L = a4
	A = a6
	aj = a7
	ak = a8
	goto l
X:
	if cd == 0 {
		L = cc
		A = ce
		aj = cf
		ak = cg
		goto l
	}
	a4 = cc
	a5 = cd
	a6 = ce
	a7 = cf
	a8 = cg
	goto W
Y:
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gs {
		goto Z
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gt
	if gt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	cc = gm
	cd = gp
	ce = gr
	cf = gq
	cg = gn
	goto X
aa:
	if cb == 0 {
		cc = b8
		cd = b9
		ce = aK
		cf = ca
		cg = aK
		goto X
	}
	gm = b8
	gn = aK
	gp = b9
	gq = ca
	gr = aK
	a3 = cb
	goto Y
y:
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto ab
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	b8 = b3
	b9 = b4
	ca = b5
	aK = b6
	cb = b7
	goto aa
z:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto ac
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ku = Fn4778(m)
	a = m.M
	if ku != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	kv = m.G1
	kw = m.G17
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+52540, b+32)
	a = m.M
bi:
	gi = 195
	aI = 0
	gj = m.G5
	if a2 == aI {
		b8 = aI
		b9 = aI
		ca = gi
		aK = gj
		cb = E
		goto aa
	}
	aJ = a2
	b3 = aI
	b4 = aI
	b5 = gi
	b6 = gj
	b7 = E
	goto y
c:
	a9 = ah
	ba = d
	bb = e
	bc = f
	bd = ai
	goto U
A:
	g = d
	h = e
	i = f
	j = 209
	goto a
B:
	g = d
	h = e
	i = f
	j = 210
	goto a
C:
	g = d
	h = e
	i = f
	j = 217
	goto a
D:
	g = d
	h = e
	i = f
	j = 219
	goto a
g:
	gd = m.G5
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge <= 1073741823 {
		goto bj
	}
	al = ag
	am = ae
	an = af
	ao = gd
	goto P
e:
	hB = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < U {
		goto E
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = U + 1
	if U == 1073741823 {
		goto E
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = U + 2
	if 1073741821 < U {
		goto E
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = U + 3
E:
	cV = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[3])))
	bB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bB, hG)
	a = m.M
	if ap == 0 {
		goto bk
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		D = ap
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW + 1
	D = ap
ad:
	cZ = m.Env.PyObject_IsInstance(m, k, D)
	a = m.M
	hM = m.G5
	if cZ != -1 {
		goto bl
	}
	aL = D
	N = hM
	aM = 194
	goto f
bf:
	hj = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	C = hj
	goto bg
bh:
	cF = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[5])))
	cG = Fn4790(m, C, hl)
	a = m.M
	if !(cF <= cG) {
		by = 0
		aJ = C
		b3 = by
		b4 = by
		b5 = 187
		b6 = cF
		b7 = by
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if cG != 0 {
		goto e
	}
	hm = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[6])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if cK == 0 {
		goto bm
	}
	ho = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	R = ho
bn:
	bz = 0
	if R != 0 {
		goto bo
	}
	bf = bz
	bg = 188
	goto r
bm:
	hp = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	R = hp
	goto bn
bo:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	hq = m.G5
	if R == hq {
		goto e
	}
	hr = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[7])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cO == 0 {
		goto bp
	}
	ht = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	S = ht
bq:
	if S != 0 {
		goto br
	}
	bf = bz
	bg = 189
	goto r
bp:
	hu = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	S = hu
	goto bq
br:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	hv = m.G5
	if S == hv {
		goto e
	}
	hw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[8])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if cS == 0 {
		goto bs
	}
	hy = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	T = hy
bt:
	if T != 0 {
		goto bu
	}
	bf = bz
	bg = 190
	goto r
bs:
	hz = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	T = hz
	goto bt
bu:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	bA = 0
	hA = m.G5
	if T != hA {
		ae = bA
		af = bA
		ag = bA
		goto g
	}
	goto e
bk:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bv
	}
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.G5
	hK = m.Env.PyErr_GivenExceptionMatches(m, cX, hI)
	a = m.M
	if hK == 0 {
		gA = hJ
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	hL = m.G5
	cY = Fn4658(m, bB)
	a = m.M
	if cY == 0 {
		gA = hL
		goto T
	}
	D = cY
	goto ad
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if cZ == 0 {
		goto bw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c2 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = m.Env.PyObject_VectorcallMethod(m, hO, b+128, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hP = m.G5
	if l != 0 {
		goto by
	}
	be = hP
	gB = 195
	goto S
b:
	i1 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[2])))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if em == 0 {
		goto bz
	}
	i3 = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	W = i3
bA:
	en = 204
	if W != 0 {
		goto bB
	}
	g = d
	h = e
	i = f
	j = en
	goto a
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(dF)+64))
	bI = m.G5
	if ii == 0 {
		e = bI
		f = bI
		d = bI
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dG + 1
bC:
	ij = m.G27
	if dF == ij {
		goto bD
	}
	B = 0
	aW = b + 132
	F = k
	aX = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	p = Fn4652(m, F, aW, aX)
	a = m.M
	if B == 0 {
		goto G
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto G
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dN {
		goto ak
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dO
	if dO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	bL = m.G5
	if p != 0 {
		goto bE
	}
	g = bL
	h = bL
	i = bL
	j = 197
	goto a
by:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hQ = m.G29
	if c5 == hQ {
		goto bF
	}
	hR = m.G28
	if c5 != hR {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c6 != 3 {
		aq = c6
		goto al
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c8 {
		bC = c7
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c8 + 1
	hS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = hS
bH:
	aS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		da = bC
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	da = hT
bI:
	bD = *(*int32)(unsafe.Add(a, uint32(da)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bD)))
	if db <= 1073741823 {
		dj = db
		bF = bD
		dk = aS
		dl = aR
		goto am
	}
	ar = bD
	as = aS
	at = aR
an:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		t = ar
		u = as
		v = at
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn == 0 {
		dt = l
		du = ar
		dv = as
		dw = at
		goto ao
	}
	t = ar
	u = as
	v = at
m:
	ic = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < dx {
		e = t
		f = u
		d = v
		goto b
	}
	id = m.G5
	bG = dx + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = bG
	if bG != 0 {
		dA = bG
		goto bJ
	}
	dy = m.G5
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		e = t
		f = u
		d = v
		goto b
	}
	dA = dz
bJ:
	ie = m.G5
	bH = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = bH
	if bH != 0 {
		dD = bH
		goto bK
	}
	dB = m.G5
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		e = t
		f = u
		d = v
		goto b
	}
	dD = dC
bK:
	ig = m.G5
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = dE
	if dE != 0 {
		e = t
		f = u
		d = v
		goto b
	}
	ih = m.G5
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	e = t
	f = u
	d = v
	goto b
ao:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	t = du
	u = dv
	v = dw
	goto m
bG:
	h4 = m.G5
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if o != 0 {
		goto bL
	}
	aL = l
	N = h4
	aM = 195
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(bF))) = dj + 1
	ar = bF
	as = dk
	at = dl
	goto an
bM:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dg {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dg + 1
bN:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dh {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dh + 1
bO:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741824 <= di {
		ar = bE
		as = aU
		at = aT
		goto an
	}
	dj = di
	bF = bE
	dk = aU
	dl = aT
	goto am
al:
	if aq < 4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	hU = m.G1
	hV = m.G17
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, hU+122329, b)
	a = m.M
	hY = m.G5
	aL = l
	N = hY
	aM = 195
	goto f
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dc == 3 {
		goto bM
	}
	aq = dc
	goto al
bP:
	dd = 195
	hZ = m.G5
	if aq < 0 {
		aL = l
		N = hZ
		aM = dd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	de = m.G1
	if aq == 1 {
		goto bQ
	}
	df = 27185
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = de + df
	h0 = m.G17
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, de+52540, b+16)
	a = m.M
	h3 = m.G5
	aL = l
	N = h3
	aM = dd
	goto f
bQ:
	df = 122704
	goto bR
bL:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	h5 = m.G1
	dq = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(h6)+112))
	E = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E == 0 {
		a2 = dq
		b1 = h5 + 27185
		b2 = 0
		goto z
	}
	h7 = m.G1
	V = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		a2 = dq
		b1 = h7 + 122704
		b2 = 1
		goto z
	}
	h8 = m.G1
	au = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if au == 0 {
		a2 = V
		b1 = h8 + 27185
		b2 = 2
		goto z
	}
	h9 = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ia = Fn4782(m, h9, 3)
	a = m.M
	ib = m.G5
	if !(0 <= ia) {
		aJ = V
		b3 = o
		b4 = au
		b5 = 195
		b6 = ib
		b7 = E
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		t = au
		u = V
		v = E
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		t = au
		u = V
		v = E
		goto m
	}
	dt = o
	du = au
	dv = V
	dw = E
	goto ao
bD:
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dI + 1
bT:
	bJ = 2
	bK = b + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		B = aw
		aW = bK
		F = av
		aX = bJ
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		B = aw
		aW = bK
		F = av
		aX = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aw
	aW = bK
	F = av
	aX = bJ
	goto F
bE:
	ik = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < dP {
		goto aq
	}
	il = m.G5
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = dQ
	if dQ != 0 {
		goto aq
	}
	im = m.G5
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aq:
	in = *(*int32)(unsafe.Add(a, uint32(p)+4))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in)+87)))
	dR = m.G5
	if io&16 != 0 {
		e = dR
		f = dR
		d = p
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ip = m.G26
	if bM != ip {
		goto bU
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		r = k
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
	r = k
ar:
	iB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[10])))
	iC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dV == 0 {
		goto bV
	}
	iD = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, p, dU)
	a = m.M
	n = iD
bW:
	iF = m.G5
	if n != 0 {
		goto bX
	}
	d6 = 0
	d7 = iF
bY:
	a4 = d6
	a5 = r
	a6 = d7
	a7 = 199
	a8 = p
	goto W
bU:
	iq = m.G24
	if bM != iq {
		goto bZ
	}
	ir = m.G24
	is = *(*int32)(unsafe.Add(a, uint32(ir)+44))
	it = m.T0[is].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aY = it
as:
	dT = m.G5
	if aY != 0 {
		r = aY
		goto ar
	}
	g = p
	h = dT
	i = dT
	j = 199
	goto a
bZ:
	iu = m.G25
	if bM == iu {
		iv = m.G25
		iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
		ix = m.T0[iw].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aY = ix
		goto as
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[11])))
	iA = m.Env.PyObject_Format(m, k, iz)
	a = m.M
	aY = iA
	goto as
bV:
	iE = m.Env.PyObject_GetAttr(m, p, dU)
	a = m.M
	n = iE
	goto bW
b0:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	iZ = m.G10
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ay = Fn4652(m, i0, b+124, -2147483647)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ee = 199
	ef = m.G5
	if ay != 0 {
		goto b1
	}
	g = p
	h = ef
	i = ef
	j = ee
	goto a
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iG = m.G26
	if bN != iG {
		goto b2
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if dW <= 1073741823 {
		goto b3
	}
	s = n
H:
	dZ = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	iY = m.G5
	d2 = 25
	d3 = 31
	d4 = 2
	d5 = 7
	ax = Fn4770(m, b+128, 4, iX+iW+38, d1<<(uint(d2)%32)>>(uint(d3)%32)+int32(uint32(d1)>>(uint(d4)%32))&d5|(d0<<(uint(d2)%32)>>(uint(d3)%32)+int32(uint32(d0)>>(uint(d4)%32))&d5))
	a = m.M
	if ax != 0 {
		goto b0
	}
	d6 = s
	d7 = iY
	goto bY
aw:
	if 1073741823 < bO {
		s = a0
		goto H
	}
	dY = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dY
	if dY != 0 {
		s = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = a0
	goto H
b2:
	iH = m.G24
	if bN != iH {
		goto b4
	}
	iI = m.G24
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+44))
	iK = m.T0[iJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aZ = iK
ax:
	iS = m.G5
	if aZ != 0 {
		goto b5
	}
	gm = 0
	gn = p
	gp = r
	gq = 199
	gr = iS
	a3 = n
	goto Y
b3:
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	a0 = n
	bO = dX
	goto aw
b4:
	iL = m.G25
	if bN == iL {
		iM = m.G25
		iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
		iO = m.T0[iN].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aZ = iO
		goto ax
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[11])))
	iR = m.Env.PyObject_Format(m, n, iQ)
	a = m.M
	aZ = iR
	goto ax
b5:
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = aZ
	bO = iT
	goto aw
b1:
	eg = 0
	Fn4688(m, ay, eg, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	ei = m.G5
	if !(eh <= 1073741823) {
		g = p
		h = ei
		i = ei
		j = ee
		goto a
	}
	ej = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	ek = 199
	a1 = m.G5
	if ej == 0 {
		ch = ay
		ci = p
		cj = a1
		ck = a1
		cl = ek
		goto x
	}
	g = p
	h = a1
	i = a1
	j = ek
	goto a
bz:
	i4 = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	W = i4
	goto bA
bB:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto ay
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	i5 = m.G5
	if W == i5 {
		goto az
	}
	i6 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[2])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if er == 0 {
		goto b6
	}
	i8 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	G = i8
b7:
	if G != 0 {
		goto b8
	}
	g = d
	h = e
	i = f
	j = en
	goto a
aA:
	jf = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[2])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eB == 0 {
		goto b9
	}
	jh = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	q = jh
ca:
	if q != 0 {
		goto cb
	}
	g = d
	h = e
	i = f
	j = 208
	goto a
az:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[5])))
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[2])))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if ey == 0 {
		goto cc
	}
	jd = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, c, ex, ew)
	a = m.M
	ez = jd
cd:
	if 0 <= ez {
		goto aA
	}
	g = d
	h = e
	i = f
	j = 205
	goto a
b6:
	i9 = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	G = i9
	goto b7
b8:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[5])))
	es = Fn4790(m, G, jb)
	a = m.M
	if !(0 <= es) {
		ah = G
		ai = 204
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	if es == 0 {
		goto aA
	}
	goto az
cc:
	je = m.Env.PyObject_SetAttr(m, c, ex, ew)
	a = m.M
	ez = je
	goto cd
b9:
	ji = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	q = ji
	goto ca
cb:
	jj = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[5])))
	if q != eC {
		goto ce
	}
	az = 1
n:
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	if az == 0 {
		goto aD
	}
	eH = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[3])))
	bP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[14])))
	jq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jp, bP, jq)
	a = m.M
	if aA == 0 {
		goto cf
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		w = aA
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eI + 1
	w = aA
aE:
	ju = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jv = m.G27
	if ju == jv {
		goto cg
	}
	eP = b + 132
	aB = w
	X = 0
	eQ = -2147483646
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	H = Fn4652(m, aB, eP, eQ)
	a = m.M
	if X == 0 {
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eR {
		goto I
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto aF
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	if H == 0 {
		goto A
	}
	jw = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[8])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jx)+76))
	if eW == 0 {
		goto ci
	}
	jy = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, H)
	a = m.M
	eX = jy
cj:
	if 0 <= eX {
		goto ck
	}
	ah = H
	ai = 209
	goto c
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jk = m.G24
	if eD != jk {
		goto cl
	}
	jl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if jl&-6 != 8 {
		az = 0
		goto n
	}
	jo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = base.B2i32(jo == 1)
	goto n
cl:
	jm = m.G25
	if eD == jm {
		kE = *(*float64)(unsafe.Add(a, uint32(q)+8))
		az = base.F64_eq(kE, float64(1))
		goto n
	}
	jn = m.Env.PyObject_RichCompare(m, q, eC, int32(2))
	a = m.M
	eE = Fn4791(m, jn)
	a = m.M
	if 0 <= eE {
		az = eE
		goto n
	}
	ah = q
	ai = 208
	goto c
aD:
	jP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[6])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if fn == 0 {
		goto cm
	}
	jR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	Z = jR
cn:
	if Z != 0 {
		goto co
	}
	g = d
	h = e
	i = f
	j = 214
	goto a
cf:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cp
	}
	jr = m.G13
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, eJ, js)
	a = m.M
	if jt == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	eK = Fn4658(m, bP)
	a = m.M
	if eK == 0 {
		goto A
	}
	w = eK
	goto aE
cg:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eL {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eL + 1
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eM {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eM + 1
cr:
	eN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eN {
		goto aG
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eO
	if eO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	eP = b + 128
	aB = bQ
	X = bR
	eQ = 3
	goto ch
ci:
	jz = m.Env.PyObject_SetAttr(m, c, eV, H)
	a = m.M
	eX = jz
	goto cj
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto aH
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	e0 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[3])))
	bS = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[14])))
	jB = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jA, bS, jB)
	a = m.M
	if aC == 0 {
		goto cs
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		x = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1 + 1
	x = aC
aI:
	jF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jG = m.G27
	if jF == jG {
		goto ct
	}
	e8 = b + 132
	aD = x
	Y = 0
	e9 = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	I = Fn4652(m, aD, e8, e9)
	a = m.M
	if Y == 0 {
		goto J
	}
	fa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fa {
		goto J
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fb
	if fb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	fc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if I == 0 {
		goto B
	}
	jH = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[7])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if ff == 0 {
		goto cv
	}
	jJ = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, I)
	a = m.M
	fg = jJ
cw:
	if 0 <= fg {
		goto cx
	}
	ah = I
	ai = 210
	goto c
cs:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cy
	}
	jC = m.G13
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, e2, jD)
	a = m.M
	if jE == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	e3 = Fn4658(m, bS)
	a = m.M
	if e3 == 0 {
		goto B
	}
	x = e3
	goto aI
ct:
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < e4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = e4 + 1
cz:
	e5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e5 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e5 + 1
cA:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	e8 = b + 128
	aD = bT
	Y = bU
	e9 = 3
	goto cu
cv:
	jK = m.Env.PyObject_SetAttr(m, c, fe, I)
	a = m.M
	fg = jK
	goto cw
cx:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aL
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	jL = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[6])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if fk == 0 {
		goto cB
	}
	jN = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, d)
	a = m.M
	fl = jN
cC:
	if 0 <= fl {
		goto aD
	}
	g = d
	h = e
	i = f
	j = 211
	goto a
cB:
	jO = m.Env.PyObject_SetAttr(m, c, fj, d)
	a = m.M
	fl = jO
	goto cC
cm:
	jS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	Z = jS
	goto cn
co:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	jT = m.G5
	if Z != jT {
		goto cD
	}
	jU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[6])))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(jV)+76))
	if fr == 0 {
		goto cE
	}
	jW = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, d)
	a = m.M
	fs = jW
cF:
	if !(0 <= fs) {
		g = d
		h = e
		i = f
		j = 215
		goto a
	}
cD:
	jY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[8])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fu == 0 {
		goto cG
	}
	j0 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c, ft)
	a = m.M
	aa = j0
cH:
	if aa != 0 {
		goto cI
	}
	g = d
	h = e
	i = f
	j = 216
	goto a
cE:
	jX = m.Env.PyObject_SetAttr(m, c, fq, d)
	a = m.M
	fs = jX
	goto cF
cG:
	j1 = m.Env.PyObject_GetAttr(m, c, ft)
	a = m.M
	aa = j1
	goto cH
cI:
	fv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	j2 = m.G5
	if aa != j2 {
		goto o
	}
	fx = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[14])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, j3, bV, j4)
	a = m.M
	if aE == 0 {
		goto cJ
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fy {
		y = aE
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fy + 1
	y = aE
aO:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j9 = m.G27
	if j8 == j9 {
		goto cK
	}
	fF = b + 132
	aF = y
	ab = 0
	fG = -2147483646
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	J = Fn4652(m, aF, fF, fG)
	a = m.M
	if ab == 0 {
		goto K
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fH {
		goto K
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fI
	if fI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	fJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	if J == 0 {
		goto C
	}
	ka = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[8])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kb)+76))
	if fM == 0 {
		goto cM
	}
	kc = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, c, fL, J)
	a = m.M
	fN = kc
cN:
	if 0 <= fN {
		goto cO
	}
	ah = J
	ai = 217
	goto c
o:
	ke = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[7])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fR == 0 {
		goto cP
	}
	kg = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	ac = kg
cQ:
	if ac != 0 {
		goto cR
	}
	g = d
	h = e
	i = f
	j = 218
	goto a
cJ:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cS
	}
	j5 = m.G13
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, fz, j6)
	a = m.M
	if j7 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	fA = Fn4658(m, bV)
	a = m.M
	if fA == 0 {
		goto C
	}
	y = fA
	goto aO
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fB + 1
cT:
	fC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fC {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC + 1
cU:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aQ:
	fF = b + 128
	aF = bW
	ab = bX
	fG = 3
	goto cL
cM:
	kd = m.Env.PyObject_SetAttr(m, c, fL, J)
	a = m.M
	fN = kd
	goto cN
cO:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto o
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto o
cP:
	kh = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	ac = kh
	goto cQ
cR:
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	ki = m.G5
	if ac != ki {
		ae = e
		af = f
		ag = d
		goto g
	}
	fU = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[3])))
	bY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[14])))
	kk = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kj, bY, kk)
	a = m.M
	if aG == 0 {
		goto cV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fV {
		z = aG
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fV + 1
	z = aG
aS:
	ko = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kp = m.G27
	if ko == kp {
		goto cW
	}
	f2 = b + 132
	aH = z
	ad = 0
	f3 = -2147483646
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	K = Fn4652(m, aH, f2, f3)
	a = m.M
	if ad == 0 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f6 {
		goto aT
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f7
	if f7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	if K == 0 {
		goto D
	}
	kq = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[7])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kr)+76))
	if f9 == 0 {
		goto cY
	}
	ks = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, c, f8, K)
	a = m.M
	ga = ks
cZ:
	if 0 <= ga {
		goto c0
	}
	ah = K
	ai = 219
	goto c
cV:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto c1
	}
	kl = m.G13
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fW, km)
	a = m.M
	if kn == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fX = Fn4658(m, bY)
	a = m.M
	if fX == 0 {
		goto D
	}
	z = fX
	goto aS
cW:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fY + 1
c2:
	fZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fZ + 1
c3:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f0 {
		goto aU
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	f2 = b + 128
	aH = bZ
	ad = b0
	f3 = 3
	goto cX
cY:
	kt = m.Env.PyObject_SetAttr(m, c, f8, K)
	a = m.M
	ga = kt
	goto cZ
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gb {
		ae = e
		af = f
		ag = d
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gc
	if gc != 0 {
		ae = e
		af = f
		ag = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ae = e
	af = f
	ag = d
	goto g
bj:
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = ge + 1
	al = ag
	am = ae
	an = af
	ao = gf
	goto P
V:
	g = ak
	h = A
	i = A
	j = aj
	goto a
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gK, b, cg, gL, aU, ch, bh, ci, bi, cj, gM, gN, bj, ck, bk, cl int32
	var aV, gO, gP, gQ, gR, gS, cm, bl, bm, cn, gT, co, cp, bn, R, S int32
	var gU, gV, gW, gX, cq, gY, c, q, gZ, g0, g1, cr, cs, ct, cu, cv int32
	var g2, g3, cw, g4, g5, g6, i, T, g7, am, g8, g9, bo, ha, hb, hc int32
	var cx, v, hd, he, hf, hg, hh, bp, cy, cz, cA, hi, an, cB, cC, cD int32
	var hj, bq, hk, ao, cE, cF, hl, hm, hn, cG, r, cH, ho, hp, cI, hq int32
	var hr, hs, U, ht, hu, br, bs, cJ, cK, cL, cM, ap, cN, V, cO, W int32
	var cP, cQ, cR, cS, cT, cU, cV, hv, hw, hx, cW, cX, cY, cZ, hy, hz int32
	var c0, hA, hB, hC, j, hD, aq, hE, hF, bt, hG, hH, hI, c1, w, hJ int32
	var hK, hL, hM, hN, bu, c2, c3, c4, hO, ar, c5, c6, bv, hP, hQ, c7 int32
	var c8, hR, bw, hS, as, c9, da, hT, hU, hV, db, s, dc, hW, hX, dd int32
	var hY, hZ, h0, X, h1, h2, bx, by, de, df, dg, dh, at, di, Y, dj int32
	var Z, dk, dl, dm, dn, do, dp, dq, h3, h4, h5, dr, ds, dt, du, h6 int32
	var h7, dv, h8, h9, ia, k, ib, au, ic, id, bz, ie, ig, ih, dw, x int32
	var ii, ij, ik, il, im, bA, dx, dy, dz, in, av, dA, dB, dC, dD, io int32
	var ip, aW, g, dE, dF, aw, dG, dH, dI, dJ, iq, bB, ir, ax, dK, dL int32
	var is, it, iu, dM, dN, iv, bC, iw, ay, dO, dP, ix, iy, iz, dQ, y int32
	var iA, iB, bD, bE, dR, dS, dT, dU, az, dV, aa, dW, t, dX, dY, dZ int32
	var d0, bF, iC, iD, iE, iF, d1, d2, d3, d4, d5, d6, d7, iG, bG, iH int32
	var aA, d8, d9, iI, iJ, iK, ea, z, iL, eb, iM, ec, iN, iO, A, ed int32
	var ee, ef, iP, iQ, bH, bI, eg, eh, ei, ej, ab, aB, ek, el, em, aC int32
	var en, eo, ep, eq, er, iR, iS, G, es, et, eu, ev, ew, ex, iT, iU int32
	var H, iV, iW, bJ, bK, ey, ez, eA, eB, aD, eC, bL, eD, ac, eE, eF int32
	var eG, iX, iY, iZ, eH, eI, bM, eJ, i0, i1, eK, i2, i3, i4, N, eL int32
	var i5, i6, eM, eN, eO, eP, i7, i8, I, i9, eQ, ja, eR, jb, jc, B int32
	var eS, eT, jd, je, bN, bO, eU, eV, eW, eX, eY, aE, bP, eZ, aF, e0 int32
	var e1, e2, jf, jg, J, e3, e4, e5, e6, e7, e8, jh, ji, K, jj, jk int32
	var bQ, bR, e9, fa, fb, fc, aG, fd, bS, fe, ad, ff, fg, fh, jl, jm int32
	var jn, fi, fj, bT, fk, jo, jp, fl, jq, jr, js, h, bU, jt, fm, fn int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, aX, bV, jF, aY, bW int32
	var fo, L, jG, jH, aH, fp, fq, fr, jI, jJ, aI, fs, ft, fu, aJ, fv int32
	var fw, fx, aK, fy, fz, bX, n, fA, jK, jL, fB, jM, jN, jO, u, bY int32
	var fC, fD, fE, fF, fG, jP, jQ, jR, jS, O, fH, fI, jT, jU, bZ, b0 int32
	var fJ, fK, fL, fM, ae, fN, fO, aL, P, fP, fQ, fR, fS, fT, fU, fV int32
	var jV, jW, fW, jX, jY, jZ, Q, fX, b1, j0, fY, fZ, f0, f1, f2, b2 int32
	var b3, b4, o, p, f3, aZ, a0, a1, f4, f5, a2, b5, f6, f7, f8, b6 int32
	var b7, b8, b9, ca, cb, f9, C, D, E, F, a3, cc, cd, ce, cf, ga int32
	var gb, gc, gd, ge, gf, a4, a5, a6, a7, aM, gg, gh, aN, aO, aP, aQ int32
	var aR, gi, gj, gk, gl, gm, gn, gp, af, ag, ah, ai, a8, a9, ba, bb int32
	var gq, gr, gs, gt, gu, gv, d, e, f, gw, aj, ak, al, gx, gy, gz int32
	var gA, l, bc, gB, gC, bd, gD, gE, aS, be, j1, j2, j3, bf, gF, gG int32
	var bg, gH, gI, gJ, aT int32
	var j4 int64
	_, _ = gQ, j3
	gK = m.G0
	b = gK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cg = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j4 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j4
	if l3 == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto f
	}
	if aU == 0 {
		goto I
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto J
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 17374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 27185
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aV+122245, b)
	a = m.M
g:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto q
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gH {
		goto q
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI
	if gI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	gJ = m.G1
	Fn4944(m, gJ+17338, 264, gJ+3579)
	a = m.M
	aT = 0
h:
	m.G0 = b + 80
	return aT
f:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gF {
		goto g
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG
	if gG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 17374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 27185
	j1 = m.G10
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, be+122245, b+32)
	a = m.M
	goto f
a3:
	aS = R + 2
	goto e
a4:
	aS = R + 3
	goto e
i:
	gY = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gY == q {
		goto K
	}
	gZ = m.G21
	if q == gZ {
		goto K
	}
	g0 = m.G5
	if q != g0 {
		goto a5
	}
K:
	g1 = m.G22
	ct = base.B2i32(q == g1)
a6:
	if ct != 0 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
	l = c
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto r
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		goto r
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aT = l
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gD {
		aT = l
		goto h
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gE
	if gE != 0 {
		aT = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aT = l
	goto h
L:
	cm = (2 - l2) & 3
	if cm == 0 {
		bn = l2
		goto a8
	}
	bl = l2
	bm = b + 56 + l2<<2
	cn = cm
a9:
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gT == 0 {
		aS = bl
		goto e
	}
	co = bl + 1
	cp = cn + -1
	if cp != 0 {
		bl = co
		bm = bm + 4
		cn = cp
		goto a9
	}
	bn = co
a8:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = bn
	S = b + 56 + bn<<2
ba:
	gU = *(*int32)(unsafe.Add(a, uint32(S)))
	if gU == 0 {
		aS = R
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gV != 0 {
		goto bb
	}
	aS = R + 1
	goto e
a0:
	gR = m.G1
	gS = Fn5146(m, l3, ch, b+64, b+56, l2, aU, gR+17374)
	a = m.M
	if gS < 0 {
		goto f
	}
	goto L
I:
	if l2 != 2 {
		goto a2
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ck + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cl {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cl + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	goto i
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cj + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	gM = m.G1
	gN = Fn5146(m, l3, ch, b+64, b+56, l2, aU, gM+17374)
	a = m.M
	if gN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto L
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto J
bb:
	gW = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gW == 0 {
		goto a3
	}
	gX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gX == 0 {
		goto a4
	}
	cq = R + 4
	if cq != 2 {
		R = cq
		S = S + 16
		goto ba
	}
	goto i
s:
	if ak == 0 {
		goto t
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gx {
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gy
	if gy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if al == 0 {
		l = aj
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		l = aj
		goto c
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		l = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	l = aj
	goto c
a:
	gw = m.G1
	Fn4944(m, gw+17338, f, gw+3579)
	a = m.M
	aj = 0
	ak = d
	al = e
	goto s
a5:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cr <= cs {
		ct = cs
		goto a6
	}
	d = cr
	e = 0
	f = 271
	goto a
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G9
	g3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[17])))
	if cv == g2 {
		goto bg
	}
	g4 = m.G33
	if cv != g4 {
		goto bh
	}
bg:
	g5 = Fn4930(m, c, cw)
	a = m.M
	i = g5
bi:
	T = 0
	if i != 0 {
		goto bj
	}
	d = T
	e = 0
	f = 277
	goto a
bh:
	g6 = m.Env.PyObject_GetItem(m, c, cw)
	a = m.M
	i = g6
	goto bi
bj:
	g7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[18])))
	g8 = m.G5
	if am != g8 {
		goto bk
	}
	g9 = m.G5
	if i != g9 {
		goto j
	}
	an = 1
k:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if an == 0 {
		goto bl
	}
	cD = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19])))
	bq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[20])))
	hk = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bq, hk)
	a = m.M
	if ao == 0 {
		goto bm
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		r = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE + 1
	r = ao
N:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = m.G9
	hp = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[21])))
	if cH == ho {
		goto bn
	}
	hq = m.G33
	if cH != hq {
		goto bo
	}
bn:
	hr = Fn4930(m, c, cI)
	a = m.M
	U = hr
bp:
	if U != 0 {
		goto bq
	}
	f7 = r
	f8 = 278
br:
	b6 = 0
	aN = b6
	aO = f7
	aP = b6
	aQ = b6
	aR = f8
O:
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		af = aN
		ag = aP
		ah = aQ
		ai = aR
		goto l
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		af = aN
		ag = aP
		ah = aQ
		ai = aR
		goto l
	}
	gk = aN
	gl = aO
	gm = aP
	gn = aQ
	gp = aR
bs:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	af = gk
	ag = gm
	ah = gn
	ai = gp
l:
	if af == 0 {
		d = ag
		e = ah
		f = ai
		goto a
	}
	a8 = af
	a9 = ag
	ba = ah
	bb = ai
bt:
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		d = a9
		e = ba
		f = bb
		goto a
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		d = a9
		e = ba
		f = bb
		goto a
	}
	gs = a8
	gt = ba
	gu = a9
	gv = bb
bu:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	d = gu
	e = gt
	f = gv
	goto a
u:
	gg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	if a4 != 0 {
		goto bv
	}
	d = a7
	e = a5
	f = a6
	goto a
Q:
	a4 = 0
	a5 = gc
	a6 = gd
	a7 = ge
	aM = gf
	goto u
R:
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto S
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	if cf != 0 {
		gc = cc
		gd = cd
		ge = ce
		gf = cf
		goto Q
	}
	d = ce
	e = cc
	f = cd
	goto a
d:
	a3 = C
	cc = D
	cd = E
	ce = F
	cf = 0
	goto R
v:
	f9 = 0
	C = ca
	D = f9
	E = cb
	F = f9
	goto d
w:
	C = b7
	D = 0
	E = b8
	F = b9
	goto d
bw:
	hi = m.Env.PyUnicode_Equal(m, i, am)
	a = m.M
	an = base.B2i32(hi != 0)
	goto k
j:
	cx = 277
	v = m.Env.PyObject_RichCompare(m, i, am, int32(2))
	a = m.M
	if v == 0 {
		ca = i
		cb = cx
		goto v
	}
	hd = m.G22
	if v == hd {
		goto T
	}
	he = m.G21
	if v == he {
		goto T
	}
	hf = m.G5
	if v != hf {
		goto bx
	}
T:
	hg = m.G22
	bp = base.B2i32(v == hg)
by:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto U
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cA = 0
	if cA <= bp {
		an = bp
		goto k
	}
	b7 = i
	b8 = cx
	b9 = cA
	goto w
bk:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ha = m.G25
	if bo == ha {
		goto j
	}
	hb = m.G24
	if bo != hb {
		goto bz
	}
	if i != am {
		goto j
	}
	an = 1
	goto k
bz:
	hc = m.G26
	if bo != hc {
		goto j
	}
	if i != am {
		goto bw
	}
	an = 1
	goto k
bx:
	hh = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bp = hh
	goto by
V:
	d = T
	e = 0
	f = 278
	goto a
x:
	f6 = 0
	d = f6
	e = f6
	f = b5
	goto a
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G9
	hz = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[17])))
	if cZ == hy {
		goto bA
	}
	hA = m.G33
	if cZ != hA {
		goto bB
	}
bA:
	hB = Fn4930(m, c, c0)
	a = m.M
	j = hB
bC:
	if j != 0 {
		goto bD
	}
	d = T
	e = 0
	f = 280
	goto a
bm:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bE
	}
	hl = m.G13
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cF, hm)
	a = m.M
	if hn == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cG = Fn4947(m, bq)
	a = m.M
	if cG == 0 {
		goto V
	}
	r = cG
	goto N
bo:
	hs = m.Env.PyObject_GetItem(m, c, cI)
	a = m.M
	U = hs
	goto bp
bq:
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hu = m.G27
	if ht == hu {
		goto bF
	}
	ap = r
	cN = b + 68
	V = 0
	cO = -2147483646
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = Fn4931(m, ap, cN, cO)
	a = m.M
	if V == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		goto X
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	if W != 0 {
		goto bH
	}
	b5 = 278
	goto x
bF:
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cJ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cJ + 1
bI:
	cK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cK + 1
bJ:
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	ap = br
	cN = b + 64
	V = bs
	cO = 3
	goto bG
bH:
	cV = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
	hx = m.Env.PyObject_SetItem(m, c, hw, W)
	a = m.M
	if !(cV <= hx) {
		C = W
		D = 0
		E = 278
		F = cV
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto Z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
	l = c
	goto c
bB:
	hC = m.Env.PyObject_GetItem(m, c, c0)
	a = m.M
	j = hC
	goto bC
bD:
	hD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[22])))
	hE = m.G5
	if aq != hE {
		goto bK
	}
	hF = m.G5
	if j != hF {
		goto m
	}
	ar = 1
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	bv = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[21])))
	c7 = m.Env.PySequence_Contains(m, c, hQ)
	a = m.M
	if bv <= c7 {
		goto bL
	}
	d = 0
	e = bv
	f = 280
	goto a
bM:
	hO = m.Env.PyUnicode_Equal(m, j, aq)
	a = m.M
	ar = base.B2i32(hO != 0)
	goto n
m:
	c1 = 280
	w = m.Env.PyObject_RichCompare(m, j, aq, int32(2))
	a = m.M
	if w == 0 {
		ca = j
		cb = c1
		goto v
	}
	hJ = m.G22
	if w == hJ {
		goto ac
	}
	hK = m.G21
	if w == hK {
		goto ac
	}
	hL = m.G5
	if w != hL {
		goto bN
	}
ac:
	hM = m.G22
	bu = base.B2i32(w == hM)
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	c4 = 0
	if bu < c4 {
		b7 = j
		b8 = c1
		b9 = c4
		goto w
	}
	ar = bu
	goto n
bK:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hG = m.G25
	if bt == hG {
		goto m
	}
	hH = m.G24
	if bt != hH {
		goto bP
	}
	if j != aq {
		goto m
	}
	ar = 1
	goto n
bP:
	hI = m.G26
	if bt != hI {
		goto m
	}
	if j != aq {
		goto bM
	}
	ar = 1
	goto n
bN:
	hN = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bu = hN
	goto bO
ae:
	d = 0
	e = bv
	f = 281
	goto a
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if f4 <= 1073741823 {
		goto bQ
	}
	af = aZ
	ag = 0
	ah = 0
	ai = a1
	goto l
ab:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = m.G9
	h7 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[17])))
	if du == h6 {
		goto bR
	}
	h8 = m.G33
	if du != h8 {
		goto bS
	}
bR:
	h9 = Fn4930(m, c, dv)
	a = m.M
	k = h9
bT:
	if k != 0 {
		goto bU
	}
	d = T
	e = 0
	f = 283
	goto a
bL:
	if c7 != 1 {
		goto ab
	}
	c8 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[19])))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[20])))
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bw, hS)
	a = m.M
	if as == 0 {
		goto bV
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		s = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c9 + 1
	s = as
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = m.G9
	hX = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[21])))
	if dc == hW {
		goto bW
	}
	hY = m.G33
	if dc != hY {
		goto bX
	}
bW:
	hZ = Fn4930(m, c, dd)
	a = m.M
	X = hZ
bY:
	if X != 0 {
		goto bZ
	}
	aZ = 0
	a0 = s
	a1 = 281
	goto af
bV:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b0
	}
	hT = m.G13
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, da, hU)
	a = m.M
	if hV == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	db = Fn4947(m, bw)
	a = m.M
	if db == 0 {
		goto ae
	}
	s = db
	goto ag
bX:
	h0 = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	X = h0
	goto bY
bZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h2 = m.G27
	if h1 == h2 {
		goto b1
	}
	at = s
	di = b + 68
	Y = 0
	dj = -2147483646
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = Fn4931(m, at, di, dj)
	a = m.M
	if Y == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	if Z != 0 {
		goto b3
	}
	b5 = 281
	goto x
b1:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < de {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = de + 1
b4:
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < df {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = df + 1
b5:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	at = bx
	di = b + 64
	Y = by
	dj = 3
	goto b2
b3:
	dq = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[21])))
	h5 = m.Env.PyObject_SetItem(m, c, h4, Z)
	a = m.M
	if !(dq <= h5) {
		C = Z
		D = 0
		E = 281
		F = dq
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
	l = c
	goto c
bS:
	ia = m.Env.PyObject_GetItem(m, c, dv)
	a = m.M
	k = ia
	goto bT
bU:
	ib = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[23])))
	ic = m.G5
	if au != ic {
		goto b6
	}
	id = m.G5
	if k != id {
		goto o
	}
	av = 1
p:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if av == 0 {
		goto b7
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
b8:
	dD = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = 0
	g = m.Env.PyObject_VectorcallMethod(m, ip, b+64, int32(-2147483646), aW)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if g != 0 {
		goto b9
	}
	d = aW
	e = 0
	f = 284
	goto a
ca:
	in = m.Env.PyUnicode_Equal(m, k, au)
	a = m.M
	av = base.B2i32(in != 0)
	goto p
o:
	dw = 283
	x = m.Env.PyObject_RichCompare(m, k, au, int32(2))
	a = m.M
	if x == 0 {
		ca = k
		cb = dw
		goto v
	}
	ii = m.G22
	if x == ii {
		goto an
	}
	ij = m.G21
	if x == ij {
		goto an
	}
	ik = m.G5
	if x != ik {
		goto cb
	}
an:
	il = m.G22
	bA = base.B2i32(x == il)
cc:
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	dz = 0
	if bA < dz {
		b7 = k
		b8 = dw
		b9 = dz
		goto w
	}
	av = bA
	goto p
b6:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ie = m.G25
	if bz == ie {
		goto o
	}
	ig = m.G24
	if bz != ig {
		goto cd
	}
	if k != au {
		goto o
	}
	av = 1
	goto p
cd:
	ih = m.G26
	if bz != ih {
		goto o
	}
	if k != au {
		goto ca
	}
	av = 1
	goto p
cb:
	im = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bA = im
	goto cc
b:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		aj = c
		ak = o
		al = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f3 + 1
	aj = c
	ak = o
	al = p
	goto s
A:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	o = b3
	p = b4
	goto b
B:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = m.G9
	jL = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[26])))
	if fA == jK {
		goto ce
	}
	jM = m.G33
	if fA != jM {
		goto cf
	}
ce:
	jN = Fn4930(m, c, fB)
	a = m.M
	u = jN
cg:
	bY = 0
	fC = 286
	if u == bY {
		gc = g
		gd = fC
		ge = bY
		gf = n
		goto Q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+52))
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+56))
	if fF == 0 {
		goto ap
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if fG == 0 {
		goto ap
	}
	jP = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, u, g)
	a = m.M
	O = jP
aq:
	if O == 0 {
		a4 = u
		a5 = g
		a6 = fC
		a7 = bY
		aM = n
		goto u
	}
	fH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fH {
		goto ar
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fI
	if fI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	jT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jU = m.G27
	if jT == jU {
		goto ch
	}
	ae = 0
	fN = b + 68
	fO = -2147483646
	aL = n
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	P = Fn4931(m, aL, fN, fO)
	a = m.M
	if ae == 0 {
		goto C
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fP {
		goto C
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	if fQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto as
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	fT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fT {
		goto at
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fU
	if fU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	if P != 0 {
		goto cj
	}
	d = 0
	e = g
	f = 285
	goto a
b7:
	dN = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[19])))
	bC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27])))
	iw = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bC, iw)
	a = m.M
	if ay == 0 {
		goto ck
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dO {
		y = ay
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO + 1
	y = ay
au:
	iA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iB = m.G27
	if iA == iB {
		goto cl
	}
	az = y
	dV = b + 68
	aa = 0
	dW = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	t = Fn4931(m, az, dV, dW)
	a = m.M
	if aa == 0 {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	bF = 0
	if t == bF {
		bX = bF
		goto E
	}
	iC = m.G22
	if t == iC {
		goto aw
	}
	iD = m.G21
	if t == iD {
		goto aw
	}
	iE = m.G5
	if t != iE {
		goto cn
	}
aw:
	iF = m.G22
	d3 = base.B2i32(t == iF)
co:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	if d3 == 0 {
		goto cp
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
cq:
	d7 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	bG = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[28])))
	iH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iG, bG, iH)
	a = m.M
	if aA == 0 {
		goto cr
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		z = aA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8 + 1
	z = aA
ay:
	iL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[29])))
	iM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ec == 0 {
		goto cs
	}
	iN = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, z, eb)
	a = m.M
	A = iN
ct:
	if A != 0 {
		goto cu
	}
	ed = 0
	aN = c
	aO = z
	aP = ed
	aQ = ed
	aR = 290
	goto O
b9:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw < 1073741824 {
		goto cv
	}
	dG = m.G5
	if g == dG {
		o = 0
		p = dG
		goto b
	}
az:
	dJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	bB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	ir = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bB, ir)
	a = m.M
	if ax == 0 {
		goto cw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		n = ax
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dK + 1
	n = ax
	goto B
cv:
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	if aw == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dH = m.G5
	if g != dH {
		goto az
	}
	o = 0
	p = dH
	goto b
aA:
	dI = m.G5
	if g != dI {
		goto az
	}
	o = 0
	p = dI
	goto b
cw:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aB
	}
	is = m.G13
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, dL, it)
	a = m.M
	if iu != 0 {
		goto cx
	}
	d = aW
	e = g
	f = 285
	goto a
aB:
	dM = Fn4947(m, bB)
	a = m.M
	if dM != 0 {
		n = dM
		goto B
	}
	d = aW
	e = g
	f = 285
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
E:
	d = bX
	e = 0
	f = 289
	goto a
ck:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cy
	}
	ix = m.G13
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, dP, iy)
	a = m.M
	if iz == 0 {
		bX = T
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	dQ = Fn4947(m, bC)
	a = m.M
	if dQ == 0 {
		bX = T
		goto E
	}
	y = dQ
	goto au
cl:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dR {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dR + 1
cz:
	dS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dS {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dS + 1
cA:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto aC
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	az = bD
	dV = b + 64
	aa = bE
	dW = 2
	goto cm
cn:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d1 <= d2 {
		d3 = d2
		goto co
	}
	C = t
	D = 0
	E = 289
	F = d1
	goto d
aD:
	fz = 0
	a8 = c
	a9 = fz
	ba = fz
	bb = fy
	goto bt
F:
	fy = 290
	goto aD
cp:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = m.G9
	i1 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[17])))
	if eJ == i0 {
		goto cB
	}
	i2 = m.G33
	if eJ != i2 {
		goto cC
	}
cB:
	i3 = Fn4930(m, c, eK)
	a = m.M
	N = i3
cD:
	if N != 0 {
		goto cE
	}
	d = bF
	e = 0
	f = 292
	goto a
cr:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cF
	}
	iI = m.G13
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, d9, iJ)
	a = m.M
	if iK == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	ea = Fn4947(m, bG)
	a = m.M
	if ea == 0 {
		goto F
	}
	z = ea
	goto ay
cs:
	iO = m.Env.PyObject_GetAttr(m, z, eb)
	a = m.M
	A = iO
	goto ct
cu:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G27
	if iP == iQ {
		goto cG
	}
	ab = 0
	aB = A
	ek = b + 68
	el = -2147483648
cH:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	aC = Fn4931(m, aB, ek, el)
	a = m.M
	if ab == em {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		goto aF
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq
	if eq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	if aC == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	er = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, iS, b+64, int32(-2147483645), int32(0))
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	eu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	ew = 0
	if G != 0 {
		goto cI
	}
	d = 0
	e = ew
	f = 290
	goto a
cG:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eg {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eg + 1
cJ:
	eh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eh {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh + 1
cK:
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto aI
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	ab = bI
	aB = bH
	ek = b + 64
	el = 1
	goto cH
cI:
	ex = 291
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[30])))
	H = Fn4925(m, iU)
	a = m.M
	if H == 0 {
		d = G
		e = ew
		f = ex
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iW = m.G27
	if iV == iW {
		goto cL
	}
	aD = H
	eC = b + 68
	bL = 0
	eD = -2147483646
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	ac = Fn4931(m, aD, eC, eD)
	a = m.M
	Fn4894(m, bL)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eE {
		goto aJ
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eF
	if eF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if ac != 0 {
		goto cN
	}
	d = G
	e = 0
	f = ex
	goto a
cL:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ey {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ey + 1
cO:
	ez = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ez + 1
cP:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aK:
	aD = bJ
	eC = b + 64
	bL = bK
	eD = 3
	goto cM
cN:
	eG = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[26])))
	iZ = m.Env.PyObject_SetItem(m, c, iY, ac)
	a = m.M
	if !(eG <= iZ) {
		C = ac
		D = eG
		E = 291
		F = G
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(eH <= 1073741823) {
		o = G
		p = 0
		goto b
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eI
	bM = 0
	if eI == bM {
		b2 = ac
		b3 = G
		b4 = bM
		goto A
	}
	o = G
	p = bM
	goto b
cC:
	i4 = m.Env.PyObject_GetItem(m, c, eK)
	a = m.M
	N = i4
	goto cD
cE:
	eL = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[31])))
	eM = Fn5158(m, N, i6)
	a = m.M
	if !(eL <= eM) {
		C = N
		D = 0
		E = 292
		F = eL
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if eM == 0 {
		goto cQ
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
cR:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[28])))
	I = Fn4925(m, i8)
	a = m.M
	if I == 0 {
		goto aM
	}
	i9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[29])))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if eR == 0 {
		goto cS
	}
	jb = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, I, eQ)
	a = m.M
	B = jb
cT:
	if B != 0 {
		goto cU
	}
	aZ = c
	a0 = I
	a1 = 293
	goto af
aM:
	fy = 293
	goto aD
cQ:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = m.G9
	jp = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[17])))
	if fk == jo {
		goto cV
	}
	jq = m.G33
	if fk != jq {
		goto cW
	}
cV:
	jr = Fn4930(m, c, fl)
	a = m.M
	h = jr
cX:
	if h != 0 {
		goto cY
	}
	b5 = 297
	goto x
cS:
	jc = m.Env.PyObject_GetAttr(m, I, eQ)
	a = m.M
	B = jc
	goto cT
cU:
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eS {
		goto aN
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eT
	if eT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aN:
	jd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	je = m.G27
	if jd == je {
		goto cZ
	}
	eY = b + 68
	aE = B
	bP = 0
	eZ = -2147483648
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	aF = Fn4931(m, aE, eY, eZ)
	a = m.M
	Fn4894(m, bP)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	e2 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, jg, b+64, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto aP
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	e7 = 0
	if J != 0 {
		goto c1
	}
	d = 0
	e = e7
	f = 293
	goto a
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
c2:
	eV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eV + 1
c3:
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eW {
		goto aR
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	eY = b + 64
	aE = bN
	bP = bO
	eZ = 1
	goto c0
c1:
	e8 = 294
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[30])))
	K = Fn4925(m, ji)
	a = m.M
	if K == 0 {
		d = J
		e = e7
		f = e8
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jk = m.G27
	if jj == jk {
		goto c4
	}
	aG = K
	fd = b + 68
	bS = 0
	fe = -2147483646
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	ad = Fn4931(m, aG, fd, fe)
	a = m.M
	Fn4894(m, bS)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aS:
	if ad != 0 {
		goto c6
	}
	d = J
	e = 0
	f = e8
	goto a
c4:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = e9 + 1
c7:
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fa {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fa + 1
c8:
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	aG = bQ
	fd = b + 64
	bS = bR
	fe = 3
	goto c5
c6:
	fh = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[32])))
	jn = m.Env.PyObject_SetItem(m, c, jm, ad)
	a = m.M
	if !(fh <= jn) {
		C = ad
		D = fh
		E = 294
		F = J
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if !(fi <= 1073741823) {
		o = J
		p = 0
		goto b
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	bT = 0
	if fj == bT {
		b2 = ad
		b3 = J
		b4 = bT
		goto A
	}
	o = J
	p = bT
	goto b
cW:
	js = m.Env.PyObject_GetItem(m, c, fl)
	a = m.M
	h = js
	goto cX
cY:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G26
	if bU != jt {
		goto c9
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)))
	if fm <= 1073741823 {
		goto da
	}
	L = h
H:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[33])))
	aH = m.Env.PyUnicode_Concat(m, jH, L)
	a = m.M
	if aH != 0 {
		goto db
	}
	f7 = L
	f8 = 297
	goto br
aU:
	if 1073741823 < bW {
		L = aY
		goto H
	}
	fo = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	if fo != 0 {
		L = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aY
	goto H
c9:
	ju = m.G24
	if bU != ju {
		goto dc
	}
	jv = m.G24
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
	jx = m.T0[jw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aX = jx
aV:
	if aX != 0 {
		goto dd
	}
	bV = 0
	a4 = bV
	a5 = bV
	a6 = 297
	a7 = bV
	aM = h
	goto u
da:
	fn = fm + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = fn
	aY = h
	bW = fn
	goto aU
dc:
	jy = m.G25
	if bU == jy {
		jz = m.G25
		jA = *(*int32)(unsafe.Add(a, uint32(jz)+44))
		jB = m.T0[jA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aX = jB
		goto aV
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[34])))
	jE = m.Env.PyObject_Format(m, h, jD)
	a = m.M
	aX = jE
	goto aV
dd:
	jF = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = aX
	bW = jF
	goto aU
db:
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto aW
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	jI = m.G10
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aI = Fn4931(m, jJ, b+68, -2147483647)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fs {
		goto aX
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ft
	if ft != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	fu = 296
	if aI == 0 {
		d = fr
		e = 0
		f = fu
		goto a
	}
	aJ = 0
	Fn4979(m, aI, aJ, aJ, aJ)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		d = aJ
		e = aJ
		f = fu
		goto a
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	fx = 296
	aK = 0
	if fw == aK {
		gs = aI
		gt = aK
		gu = aK
		gv = fx
		goto bu
	}
	d = aK
	e = aK
	f = fx
	goto a
cf:
	jO = m.Env.PyObject_GetItem(m, c, fB)
	a = m.M
	u = jO
	goto cg
ap:
	if fE == 0 {
		goto de
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	if jQ != 0 {
		jR = Fn4948(m, u, g)
		a = m.M
		O = jR
		goto aq
	}
de:
	jS = Fn4949(m, u, g)
	a = m.M
	O = jS
	goto aq
ch:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fJ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fJ + 1
df:
	fK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fK + 1
dg:
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aY:
	ae = b0
	fN = b + 64
	fO = 3
	aL = bZ
	goto ci
cj:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G9
	jW = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[26])))
	if fV == jV {
		goto dh
	}
	jX = m.G33
	if fV != jX {
		goto di
	}
dh:
	jY = Fn4930(m, c, fW)
	a = m.M
	Q = jY
dj:
	fX = 285
	b1 = 0
	if Q == b1 {
		C = P
		D = g
		E = fX
		F = b1
		goto d
	}
	j0 = m.Env.PyObject_SetItem(m, Q, g, P)
	a = m.M
	if j0 < 0 {
		a3 = P
		cc = g
		cd = fX
		ce = b1
		cf = Q
		goto R
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fY {
		goto aZ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ
	if fZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aZ:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f0 <= 1073741823 {
		goto dk
	}
	o = 0
	p = g
	goto b
di:
	jZ = m.Env.PyObject_GetItem(m, c, fW)
	a = m.M
	Q = jZ
	goto dj
dk:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	f2 = 0
	if f1 != 0 {
		o = f2
		p = g
		goto b
	}
	b2 = P
	b3 = f2
	b4 = g
	goto A
bQ:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f5
	a2 = 0
	if f5 != 0 {
		af = aZ
		ag = a2
		ah = a2
		ai = a1
		goto l
	}
	gk = aZ
	gl = a0
	gm = a2
	gn = a2
	gp = a1
	goto bs
bv:
	aN = 0
	aO = a4
	aP = a7
	aQ = a5
	aR = a6
	goto O
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, hv, d, c7, bh, c8, bO, c9, bP, da, bQ, db, bR, hw, hx, bS int32
	var dc, bT, dd, bU, de, bi, hy, hz, hA, bV, hB, hC, df, dg, bW, bX int32
	var hD, bY, bZ, az, aA, hE, hF, hG, hH, dh, hI, B, hJ, b0, b1, hK int32
	var di, hL, dj, hM, dk, hN, hO, hP, dl, hQ, hR, dm, hS, dn, do, dp int32
	var dq, W, dr, ds, hT, dt, hU, hV, b2, b3, du, dv, hW, bj, bk, aS int32
	var b4, b5, hX, dw, dx, dy, aT, hY, n, e, b, f, h, o, g, aB int32
	var aC, i, j, k, b6, hZ, c, dz, dA, dB, l, dC, dD, dE, h0, b7 int32
	var h1, aU, dF, dG, h2, h3, h4, dH, b8, dI, dJ, dK, h5, h6, h7, h8 int32
	var dL, dM, dN, dO, dP, h9, ia, dQ, w, dR, dS, ib, ic, id, ie, dT int32
	var dU, dV, dW, dX, b9, ig, X, aV, dY, ca, ih, cb, dZ, d0, d1, aW int32
	var cc, aX, cd, d2, d3, ii, ij, bl, d4, d5, d6, d7, bm, ik, aD, d8 int32
	var t, d9, il, ce, ea, eb, cf, aY, cg, aE, ch, F, ci, ec, ed, aF int32
	var ee, im, G, ef, eg, eh, ei, ej, in, io, x, ek, el, cj, ip, iq int32
	var ir, is, em, en, eo, ep, eq, er, it, iu, aG, es, et, ck, eu, iv int32
	var ev, ew, cl, ex, ey, bn, bo, ez, iw, ix, iy, eA, eB, eC, eD, bp int32
	var bq, eE, iz, iA, iB, eF, eG, eH, eI, eJ, cm, aZ, aH, eK, eL, eM int32
	var eN, iC, cn, iD, a0, eO, eP, iE, iF, iG, co, a1, eQ, eR, eS, eT int32
	var iH, iI, y, eU, eV, cp, iJ, iK, iL, iM, eW, eX, eY, eZ, e0, cq int32
	var iN, e1, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, br, iZ, a2 int32
	var i0, i1, cr, i2, i3, i4, i5, e2, C, i6, i7, i8, i9, ja, cs, e3 int32
	var e4, e5, e6, e7, jb, jc, a3, e8, e9, fa, fb, ct, jd, cu, je, jf int32
	var jg, jh, aI, bs, fc, fd, ji, D, jj, jk, cv, jl, fe, cw, E, jm int32
	var jn, jo, jp, jq, bt, ff, fg, jr, a4, cx, fh, cy, fi, fj, fk, fl int32
	var a5, fm, fn, cz, cA, cB, js, jt, cC, fo, ju, jv, a6, fp, jw, jx int32
	var a7, fq, fr, bu, fs, jy, bv, jz, jA, jB, ft, jC, fu, fv, jD, jE int32
	var jF, jG, fw, fx, jH, fy, fz, jI, fA, jJ, fB, jK, fC, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, cD, jV, fD, jW, fE, fF, fG, jX, fH int32
	var fI, jY, jZ, fJ, j0, fK, fL, j1, j2, fM, j3, fN, fO, j4, j5, fP int32
	var fQ, j6, fR, j7, fS, j8, fT, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, z, fU, fV, aJ, Y, p, fW, fX, fY, fZ, kj, kk, Z, f0, kl int32
	var km, cE, f1, f2, f3, f4, cF, f5, kn, cG, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, cH, cI, bw, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, bx, gn, u, ko, gp, kp, gq, kq, kr int32
	var q, aa, cS, cT, ks, gr, gs, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, by, kE, cU, bz, gt, A, gu, kF, kG, gv, kH, kI, gw, gx int32
	var gy, gz, gA, a8, gB, gC, gD, gE, gF, kJ, kK, aK, gG, gH, gI, gJ int32
	var gK, bA, bB, ab, gL, r, s, aL, aM, aN, aO, aP, ac, ad, ae, af int32
	var ag, ah, ai, gM, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var gN, gO, gP, gQ, gR, gS, gT, cV, H, I, J, K, L, N, O, P int32
	var cW, a9, av, aQ, aw, ba, bb, bC, bc, bd, ax, ay, bD, gU, gV, bE int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, kL, cX, cY, bF, cZ, bG, c0 int32
	var c1, c2, c3, g5, Q, v, R, S, T, U, V, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, bH, hg, hh, bI, hi, hj, bJ, hk, hl, be, bK int32
	var kM, kN, kO, bL, hm, hn, bM, ho, hp, bN, hq, hr, hs, bf, bg int32
	var kP, kQ int64
	var aR, kR, kS, ht, c4, kT, hu, c5, kU float64
	_, _, _, _, _, _, _ = hA, hP, ij, im, jT, kh, kO
	c6 = 0
	hv = m.G0
	d = hv - 160
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = c6
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	c7 = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = kQ
	if l3 == c6 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto l
	}
	if bh == 0 {
		goto ae
	}
	c8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi + 22339
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bi + 4357
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bi + 27185
	hy = m.G10
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, bi+122245, d+48)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bM == 0 {
		goto y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bN == 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hq {
		goto z
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hr
	if hr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	hs = m.G1
	Fn6592(m, hs+22302, 205, hs+1845)
	a = m.M
	bf = d
	bg = 0
n:
	m.G0 = bf + 160
	return bg
l:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if bL == 0 {
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hm {
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hn
	if hn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(d+96))) = be
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bK + 22339
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bK + 4357
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bK + 27185
	kM = m.G10
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, bK+122245, d+80)
	a = m.M
	goto l
bd:
	be = aA + 2
	goto i
be:
	be = aA + 3
	goto i
bf:
	be = l2 + bX
	goto i
o:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	B = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = b0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = b0
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 != 0 {
		goto bg
	}
	gP = b0
	gQ = 214
bh:
	gR = 0
	gS = gP
	gT = gQ
bi:
	cV = 0
	H = gR
	I = d
	J = b1
	K = gS
	L = cV
	N = gT
	O = cV
	P = cV
c:
	cW = 0
	a9 = H
	av = I
	aQ = J
	aw = cW
	ba = K
	bb = L
	bC = N
	bc = O
	bd = P
	ax = cW
	ay = cW
A:
	bD = *(*int32)(unsafe.Add(a, uint32(av)+152))
	if bD == 0 {
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gU {
		goto B
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gV
	if gV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
B:
	bE = *(*int32)(unsafe.Add(a, uint32(av)+148))
	if bE == 0 {
		goto C
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gW {
		goto C
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gX
	if gX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gY {
		goto D
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gZ
	if gZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	if ay == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	if ax == 0 {
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g2 {
		goto F
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g3
	if g3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	g4 = m.G1
	Fn6592(m, g4+22302, bC, g4+1845)
	a = m.M
	if aQ != 0 {
		goto bj
	}
	Q = a9
	v = av
	R = 0
	S = ba
	T = bb
	U = bc
	V = bd
p:
	if S == 0 {
		goto G
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g6 {
		goto G
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g7
	if g7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g8 {
		goto H
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g9
	if g9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if V == 0 {
		goto I
	}
	ha = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ha {
		goto I
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hb
	if hb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if U == 0 {
		goto J
	}
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto J
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if T == 0 {
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < he {
		goto K
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hf
	if hf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if bH == 0 {
		goto L
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hg {
		goto L
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hh
	if hh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if bI == 0 {
		goto M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hi {
		goto M
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hj
	if hj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if bJ == 0 {
		bf = v
		bg = R
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hk {
		bf = v
		bg = R
		goto n
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hl
	if hl != 0 {
		bf = v
		bg = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bf = v
	bg = R
	goto n
ah:
	df = 3
	dg = l2 & df
	if dg == df {
		bZ = l2
		goto bk
	}
	bW = d + 104 + l2<<2
	bX = 0
bl:
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hD == 0 {
		goto bf
	}
	bY = bX + 1
	if dg^bY != 3 {
		bW = bW + 4
		bX = bY
		goto bl
	}
	bZ = l2 + bY
bk:
	if uint32(l2) < 3 {
		goto o
	}
	az = d + 104 + bZ<<2
	aA = bZ
bm:
	hE = *(*int32)(unsafe.Add(a, uint32(az)))
	if hE == 0 {
		be = aA
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if hF != 0 {
		goto bn
	}
	be = aA + 1
	goto i
ba:
	bV = 0
	hB = m.G1
	hC = Fn6643(m, l3, c8, d+128, bV, d+104, l2, bh, hB+22339, bV)
	a = m.M
	if hC < bV {
		goto l
	}
	goto ah
ae:
	if l2 != 3 {
		goto bc
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dd {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dd + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < de {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = de + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bU
	goto o
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < db {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = db + 1
br:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bQ
	bR = 0
	hw = m.G1
	hx = Fn6643(m, l3, c8, d+128, bR, d+104, l2, bh, hw+22339, bR)
	a = m.M
	if hx < bR {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto ah
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < da {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = da + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bP
	goto af
bb:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bO
	goto ag
bn:
	hG = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if hG == 0 {
		goto bd
	}
	hH = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if hH == 0 {
		goto be
	}
	dh = aA + 4
	if dh != 3 {
		az = az + 16
		aA = dh
		goto bm
	}
	goto o
N:
	if 1073741823 < bF {
		goto ai
	}
	g5 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g5
	if g5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ai:
	Q = cX
	v = cZ
	R = cY
	S = c0
	T = c1
	U = c2
	V = c3
	goto p
bg:
	hK = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < di {
		goto bu
	}
	hL = m.G5
	*(*int32)(unsafe.Add(a, uint32(hL))) = di + 1
bu:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dj
	hM = m.G5
	if B != hM {
		goto bv
	}
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 19817
	hN = m.G4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dk+122409, d)
	a = m.M
	ds = dj
bw:
	hT = m.G5
	gR = ds
	gS = hT
	gT = 216
	goto bi
aj:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aT
	hY = m.G5
	n = dw
	e = hJ
	b = d
	f = b1
	h = hY
	o = aT
	g = hI
	aB = dx
	aC = dy
	i = aT
	j = aT
	k = aT
ak:
	b6 = 0
	hZ = Fn6669(m, n, aB, b+156, b+152, b+148, aC)
	a = m.M
	switch hZ + 1 {
	case 0:
		aj = k
		ak = n
		al = b
		am = f
		an = b6
		ao = h
		ap = o
		aq = 216
		ar = i
		as = j
		at = b6
		au = b6
		goto q
	case 1:
		goto bx
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if k == 0 {
		goto O
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dB
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if j == dB {
		goto P
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dE = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[37])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[38])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, h0, b7, h1)
	a = m.M
	if aU == 0 {
		goto by
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aZ = aU
bA:
	aH = 217
	eK = m.Env.PyObject_IsInstance(m, l, aZ)
	a = m.M
	if eK == -1 {
		r = o
		s = aH
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eK != 0 {
		goto Q
	}
	eN = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[37])))
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[39])))
	iD = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cn, iD)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eO + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	a1 = a0
bD:
	eQ = m.Env.PyObject_IsInstance(m, l, a1)
	a = m.M
	if eQ == -1 {
		r = o
		s = aH
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eR {
		goto am
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eS
	if eS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eQ != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	y = m.Env.PyObject_VectorcallMethod(m, iI, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto an
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	if y == cp {
		bA = cp
		bB = aH
		goto r
	}
	iJ = m.G22
	if y == iJ {
		goto ao
	}
	iK = m.G21
	if y == iK {
		goto ao
	}
	iL = m.G5
	if y != iL {
		goto bF
	}
ao:
	iM = m.G22
	eY = base.B2i32(y == iM)
bG:
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto ap
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e0
	if e0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eY != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = m.G26
	if cq != iN {
		goto bH
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		u = c
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + 1
	u = c
aq:
	ko = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[41])))
	kp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if gq == 0 {
		goto bI
	}
	kq = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l, gp)
	a = m.M
	q = kq
bJ:
	aa = 218
	cS = 0
	if q != 0 {
		goto bK
	}
	ac = c
	ad = n
	ae = u
	af = cS
	ag = aa
	ah = i
	ai = l
g:
	gM = 0
	aj = ac
	ak = ad
	al = b
	am = f
	an = ae
	ao = h
	ap = af
	aq = ag
	ar = ah
	as = ai
	at = gM
	au = gM
q:
	gN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gN {
		a9 = aj
		av = al
		aQ = am
		aw = an
		ba = ao
		bb = ap
		bC = aq
		bc = ar
		bd = as
		ax = at
		ay = au
		goto A
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gO
	if gO != 0 {
		a9 = aj
		av = al
		aQ = am
		aw = an
		ba = ao
		bb = ap
		bC = aq
		bc = ar
		bd = as
		ax = at
		ay = au
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	a9 = aj
	av = al
	aQ = am
	aw = an
	ba = ao
	bb = ap
	bC = aq
	bc = ar
	bd = as
	ax = at
	ay = au
	goto A
ar:
	dw = W
	dx = 0
	dy = dq
	goto aj
R:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aS
	hX = m.G5
	if aS != 0 {
		dw = aS
		dx = b4
		dy = b5
		goto aj
	}
	gP = hX
	gQ = 216
	goto bh
s:
	aS = bj
	b4 = bk
	b5 = 0
	goto R
bL:
	hW = m.Env.PyObject_GetIter(m, B)
	a = m.M
	bj = hW
	bk = 0
	goto s
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hU = m.G29
	if dt == hU {
		goto ar
	}
	hV = m.G28
	if dt == hV {
		goto ar
	}
	b2 = m.Env.PyObject_GetIter(m, W)
	a = m.M
	b3 = 0
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < du {
		bj = b2
		bk = b3
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dv
	if dv != 0 {
		bj = b2
		bk = b3
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bj = b2
	bk = b3
	goto s
bv:
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hQ = m.G9
	hR = m.G1
	if dl == hQ {
		goto bN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[42])))
	hS = m.G33
	if dl != hS {
		goto bO
	}
bN:
	dn = m.Env.PyDict_Size(m, B)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		aS = B
		b4 = dn
		b5 = 1
		goto R
	}
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = do + dp
	aS = B
	b4 = dn
	b5 = dp
	goto R
bO:
	if dm == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = B
	dq = 0
	W = m.Env.PyObject_VectorcallMethod(m, dm, d+128, int32(-2147483647), dq)
	a = m.M
	if W != 0 {
		goto bM
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = dr
	ds = dr
	goto bw
h:
	ac = aL
	ad = aM
	ae = 0
	af = aN
	ag = aO
	ah = i
	ai = aP
	goto g
a:
	aL = c
	aM = n
	aN = r
	aO = s
	aP = l
	goto h
d:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gL
	r = gL
	s = ab
	goto a
r:
	ac = c
	ad = n
	ae = bA
	af = 0
	ag = bB
	ah = i
	ai = l
	goto g
as:
	ac = c
	ad = n
	ae = gn
	af = 0
	ag = 228
	ah = p
	ai = l
	goto g
bP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	aj = c
	ak = n
	al = b
	am = f
	an = bx
	ao = h
	ap = bx
	aq = 228
	ar = p
	as = l
	at = bx
	au = e
	goto q
bx:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	h5 = m.G22
	if h == h5 {
		goto au
	}
	h6 = m.G21
	if h == h6 {
		goto au
	}
	h7 = m.G5
	if h != h7 {
		goto bQ
	}
au:
	h8 = m.G22
	dN = base.B2i32(h == h8)
bR:
	if dN != 0 {
		goto bS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if dO <= 1073741823 {
		goto bT
	}
	Q = k
	v = b
	R = f
	S = h
	T = 0
	U = i
	V = j
	goto p
by:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto av
	}
	h2 = m.G13
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dG, h3)
	a = m.M
	if h4 != 0 {
		goto bU
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = dH
bV:
	r = dI
	s = 217
	goto a
av:
	b8 = Fn6594(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	if b8 != 0 {
		aZ = b8
		goto bA
	}
	dI = o
	goto bV
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bQ:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bR
	}
	H = k
	I = b
	J = f
	K = h
	L = dL
	N = 230
	O = i
	P = j
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	cX = eJ
	cY = f
	bF = cm
	cZ = b
	bG = f
	c0 = h
	c1 = 0
	c2 = i
	c3 = j
	goto N
bS:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dP + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	dQ = 0
	w = m.Env.PyObject_VectorcallMethod(m, ia, b+128, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if w != 0 {
		goto bX
	}
	H = k
	I = b
	J = f
	K = h
	L = dQ
	N = 232
	O = i
	P = j
	goto c
bT:
	eJ = k
	cm = dO + 1
	goto aw
bX:
	ib = m.G22
	if w == ib {
		goto ay
	}
	ic = m.G21
	if w == ic {
		goto ay
	}
	id = m.G5
	if w != id {
		goto bY
	}
ay:
	ie = m.G22
	dV = base.B2i32(w == ie)
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto az
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	if dV == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	ig = m.G50
	X = Fn6585(m, ig, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	if X != 0 {
		goto b1
	}
	H = k
	I = b
	J = f
	K = h
	L = b9
	N = 233
	O = i
	P = j
	goto c
bY:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bZ
	}
	aL = k
	aM = w
	aN = dT
	aO = 232
	aP = j
	goto h
aA:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aB
	}
	iz = m.G18
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = Fn6663(m, eE, iA)
	a = m.M
	if iB != 0 {
		goto b2
	}
	H = bp
	I = b
	J = f
	K = h
	L = 0
	N = 233
	O = i
	P = j
	goto c
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	ik = m.G50
	aD = Fn6585(m, ik, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	d8 = 236
	if aD == bm {
		H = k
		I = b
		J = f
		K = h
		L = bm
		N = d8
		O = i
		P = j
		goto c
	}
	t = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if t == 0 {
		H = k
		I = b
		J = f
		K = h
		L = bm
		N = d8
		O = i
		P = j
		goto c
	}
	d9 = 236
	il = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if ce != 0 {
		goto b3
	}
	aL = k
	aM = t
	aN = 0
	aO = d9
	aP = j
	goto h
b1:
	aV = m.Env.PyObject_GetIter(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	dY = 233
	ca = 0
	if aV == ca {
		aL = k
		aM = X
		aN = ca
		aO = dY
		aP = j
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	if cb == 0 {
		aL = k
		aM = X
		aN = ca
		aO = dY
		aP = j
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	d1 = m.T0[cb].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	if d1 == 0 {
		bp = k
		bq = aV
		goto aA
	}
	cc = k
	cd = d1
	aW = cc
	aX = cd
b4:
	if aW == 0 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	ii = m.G47
	ij = m.Env.PyDict_SetDefaultRef(m, f, aX, ii, b+128)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl == 0 {
		H = aX
		I = b
		J = f
		K = h
		L = 0
		N = 234
		O = i
		P = j
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aD:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	d7 = m.T0[cb].(func(*base.Module, int32) int32)(m, d6)
	a = m.M
	if d7 != 0 {
		cc = aX
		cd = d7
		aW = cc
		aX = cd
		goto b4
	}
	bp = aX
	bq = d6
	goto aA
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ea {
		goto aE
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eb
	if eb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	if cf != 0 {
		goto b5
	}
	bn = k
	bo = 0
b6:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto b7
	}
	iw = m.G18
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = Fn6663(m, ez, ix)
	a = m.M
	if iy == 0 {
		aL = bn
		aM = t
		aN = bo
		aO = d9
		aP = j
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eA {
		goto aF
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	if eB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		Q = bn
		v = b
		R = f
		S = h
		T = bo
		U = i
		V = j
		goto p
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	cX = bn
	cY = f
	bF = eD
	cZ = b
	bG = f
	c0 = h
	c1 = bo
	c2 = i
	c3 = j
	goto N
b5:
	cg = k
	ch = 0
	ci = cf
	aY = cg
	aE = ch
	F = ci
b8:
	if aY == 0 {
		goto T
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
T:
	aF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	ee = 0
	if aF == ee {
		goto aG
	}
	im = m.Env.PyDict_SetDefaultRef(m, f, F, aF, b+128)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	if G == 0 {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aH:
	if aE == 0 {
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	x = m.Env.PyObject_VectorcallMethod(m, io, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		goto aI
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	if x == cj {
		ey = cj
		goto aJ
	}
	ip = m.G22
	if x == ip {
		goto aK
	}
	iq = m.G21
	if x == iq {
		goto aK
	}
	ir = m.G5
	if x != ir {
		goto ca
	}
aK:
	is = m.G22
	eo = base.B2i32(x == is)
cb:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto aL
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if eo != 0 {
		goto cc
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	aG = m.Env.PyObject_VectorcallMethod(m, iu, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto aM
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	if aG == ck {
		ex = ck
		goto aN
	}
	eu = 0
	iv = m.Env.PyDict_SetItem(m, f, F, aG)
	a = m.M
	if iv < eu {
		ex = eu
		goto aN
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto aO
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
cc:
	cl = m.T0[ce].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cl
	if cl == 0 {
		bn = F
		bo = G
		goto b6
	}
	cg = F
	ch = G
	ci = cl
	aY = cg
	aE = ch
	F = ci
	goto b8
aG:
	ac = F
	ad = t
	ae = ee
	af = aE
	ag = 237
	ah = i
	ai = j
	goto g
aJ:
	ac = F
	ad = t
	ae = ey
	af = G
	ag = 238
	ah = i
	ai = j
	goto g
ce:
	ac = F
	ad = t
	ae = ex
	af = G
	ag = 239
	ah = i
	ai = j
	goto g
ca:
	em = 0
	en = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if en < em {
		ey = em
		goto aJ
	}
	eo = en
	goto cb
aN:
	goto ce
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aP:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		Q = bp
		v = b
		R = f
		S = h
		T = eH
		U = i
		V = j
		goto p
	}
	eJ = bp
	cm = eI + 1
	goto aw
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
Q:
	iZ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[44])))
	i0 = m.G5
	if a2 != i0 {
		goto cf
	}
	i1 = m.G5
	if c != i1 {
		goto t
	}
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e7 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	a3 = m.Env.PyObject_VectorcallMethod(m, jc, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aQ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	if a3 != 0 {
		goto ch
	}
	r = o
	s = 220
	goto a
bB:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto ci
	}
	iE = m.G13
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eP, iF)
	a = m.M
	if iG == 0 {
		ab = aH
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	co = Fn6594(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = co
	if co == 0 {
		r = o
		s = aH
		goto a
	}
	a1 = co
	goto bD
bF:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eX < eW {
		bA = eW
		bB = aH
		goto r
	}
	eY = eX
	goto bG
bH:
	iO = m.G24
	if cq != iO {
		goto cj
	}
	iP = m.G24
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+44))
	iR = m.T0[iQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	br = iR
aR:
	if br != 0 {
		u = br
		goto aq
	}
	r = 0
	s = 218
	goto a
cj:
	iS = m.G25
	if cq == iS {
		iT = m.G25
		iU = *(*int32)(unsafe.Add(a, uint32(iT)+44))
		iV = m.T0[iU].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		br = iV
		goto aR
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[46])))
	iY = m.Env.PyObject_Format(m, c, iX)
	a = m.M
	br = iY
	goto aR
W:
	*(*int32)(unsafe.Add(a, uint32(bw)+148)) = 0
	n = cH
	e = cI
	b = bw
	f = cJ
	h = cK
	o = cL
	g = cM
	aB = cN
	aC = cO
	i = cP
	j = cQ
	k = cR
	goto ak
aS:
	cH = gc
	cI = gd
	bw = ge
	cJ = gf
	cK = gb
	cL = gg
	cM = gh
	cN = gi
	cO = gj
	cP = gk
	cQ = gl
	cR = gm
	goto W
aT:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	gb = f8
	gc = n
	gd = e
	ge = b
	gf = f
	gg = o
	gh = g
	gi = aB
	gj = aC
	gk = ga
	gl = l
	gm = c
	goto aS
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if jd&1 != 0 {
		goto cl
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jf
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	aI = Fn6585(m, jh, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	bs = 223
	if aI == cu {
		r = cu
		s = bs
		goto a
	}
	Fn6684(m, aI)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fc {
		ab = bs
		goto d
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	if fd != 0 {
		ab = bs
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ab = bs
	goto d
aU:
	if e6 == 0 {
		goto ck
	}
	goto V
t:
	e2 = 219
	C = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if C == 0 {
		r = o
		s = e2
		goto a
	}
	i6 = m.G22
	if C == i6 {
		goto aV
	}
	i7 = m.G21
	if C == i7 {
		goto aV
	}
	i8 = m.G5
	if C != i8 {
		goto cm
	}
aV:
	i9 = m.G22
	cs = base.B2i32(C == i9)
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto aW
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	e5 = 0
	if cs < e5 {
		bA = e5
		bB = e2
		goto r
	}
	e6 = cs
	goto aU
cf:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G25
	if cr == i2 {
		goto t
	}
	i3 = m.G24
	if cr != i3 {
		goto co
	}
	if c == a2 {
		goto V
	}
	goto t
co:
	i4 = m.G26
	if cr != i4 {
		goto t
	}
	if c == a2 {
		goto V
	}
	i5 = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	e6 = base.B2i32(i5 != 0)
	goto aU
cm:
	ja = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cs = ja
	goto cn
ch:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		gb = a3
		gc = n
		gd = e
		ge = b
		gf = f
		gg = o
		gh = g
		gi = aB
		gj = aC
		gk = i
		gl = l
		gm = c
		goto aS
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb == 0 {
		f8 = a3
		f9 = h
		ga = i
		goto aT
	}
	cH = n
	cI = e
	bw = b
	cJ = f
	cK = a3
	cL = o
	cM = g
	cN = aB
	cO = aC
	cP = i
	cQ = l
	cR = c
	goto W
cl:
	ji = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[48])))
	jj = m.G5
	if D == jj {
		goto aX
	}
	if c == D {
		goto e
	}
	jk = m.G25
	if ct != jk {
		goto cp
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(cv) {
		goto cq
	}
	jl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_lt(aR, base.F64_convert_i32_s(jl*(1-cv&3))) != 0 {
		goto j
	}
e:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		p = c
		goto f
	}
	aJ = fV
	Y = c
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aJ + 1
	p = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if i == 0 {
		goto X
	}
	fW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fW {
		goto X
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fX
	if fX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
cr:
	fZ = m.Env.PyDict_GetItemWithError(m, f, p)
	a = m.M
	if fZ != 0 {
		Z = fZ
		goto cs
	}
	kj = m.G5
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto bP
	}
	Z = kj
cs:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, km, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		goto aY
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f3 {
		goto aZ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f4
	if f4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	if cE == cF {
		gn = cF
		goto as
	}
	f5 = 0
	kn = m.Env.PyDict_SetItem(m, f, p, cE)
	a = m.M
	if kn < f5 {
		gn = f5
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if f6 <= 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	i = p
	j = l
	k = c
	goto ak
a0:
	bA = fU
	bB = 227
	goto r
j:
	fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jy = m.G25
	if fs != jy {
		goto cv
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = m.G25
	if bv != jz {
		goto cw
	}
	kR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kS = *(*float64)(unsafe.Add(a, uint32(g)+8))
	jA = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, kS))
	a = m.M
	z = jA
b:
	if z != 0 {
		p = z
		goto f
	}
a1:
	r = o
	s = 227
	goto a
u:
	if bu == 0 {
		goto e
	}
	goto j
a2:
	bu = int32(uint32(fr) >> 31)
	goto u
Y:
	if a7 == 0 {
		goto e
	}
	if a4&2 != 0 {
		goto cx
	}
	fq = a7
cy:
	fr = fq
	goto a2
cz:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a7 = jw - jx
	goto Y
v:
	fp = 0
	if a6 < fp {
		fU = fp
		goto a0
	}
	bu = a6
	goto u
aX:
	ju = m.Env.PyObject_RichCompare(m, c, D, int32(0))
	a = m.M
	jv = Fn6654(m, ju)
	a = m.M
	a6 = jv
	goto v
cp:
	jr = m.G24
	if ct != jr {
		goto aX
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if a4 != cx {
		goto cA
	}
	a5 = int32(uint32(a4) >> 3)
cB:
	if a5 == 0 {
		goto e
	}
	if a5 == 1 {
		goto cz
	}
	fm = a5 << 2
	fn = 8
	cz = a5
	cA = c + fm + fn
	cB = D + fm + fn
cC:
	js = *(*int32)(unsafe.Add(a, uint32(cA)))
	jt = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = js - jt
	if uint32(cz) < 2 {
		a7 = cC
		goto Y
	}
	fo = -4
	if cC == 0 {
		cz = cz + -1
		cA = cA + fo
		cB = cB + fo
		goto cC
	}
	a7 = cC
	goto Y
cq:
	if uint64(base.I64_reinterpret_f64(aR)<<1) < 18437736874454810624 {
		goto cD
	}
	if base.F64_lt(aR, float64(0)) == 0 {
		goto e
	}
	goto j
cD:
	fe = cv & 3
	if base.F64_ge(aR, float64(0)) == 0 {
		goto cE
	}
	if 1 < uint32(fe) {
		goto e
	}
	if base.F64_lt(aR, float64(1.073741824e+09)) != 0 {
		goto j
	}
cF:
	cw = 0
	E = m.Env.PyObject_RichCompare(m, c, D, cw)
	a = m.M
	if E == cw {
		fU = cw
		goto a0
	}
	jm = m.G22
	if E == jm {
		goto a3
	}
	jn = m.G21
	if E == jn {
		goto a3
	}
	jo = m.G5
	if E != jo {
		goto cG
	}
a3:
	jp = m.G22
	bt = base.B2i32(E == jp)
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		a6 = bt
		goto v
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fg
	if fg != 0 {
		a6 = bt
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	a6 = bt
	goto v
cE:
	if fe == 0 {
		goto j
	}
	if base.F64_gt(aR, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto cF
cG:
	jq = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bt = jq
	goto cH
cA:
	fh = 3
	cy = a4 & fh
	fi = cx & fh
	if !(uint32(cy) <= uint32(fi)) {
		bu = 1
		goto u
	}
	if !(uint32(fi) <= uint32(cy)) {
		bu = 0
		goto u
	}
	fj = 3
	fk = int32(uint32(a4) >> (uint(fj) % 32))
	fl = (fk - int32(uint32(cx)>>(uint(fj)%32))) * (1 - cy)
	if fl != 0 {
		fr = fl
		goto a2
	}
	a5 = fk
	goto cB
cx:
	fq = 0 - a7
	goto cy
cv:
	jU = m.G24
	if fs != jU {
		goto cI
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G24
	if cD != jV {
		goto cJ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fD) {
		goto cK
	}
	jW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fE = jW * (1 - fD&3)
	if fE != 0 {
		goto cL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if fF < 1073741824 {
		aJ = fF
		Y = c
		goto k
	}
	p = c
	goto f
cw:
	jB = m.G24
	if bv != jB {
		goto cM
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ft) {
		goto cN
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fu = jC * (1 - ft&3)
	if fu != 0 {
		goto cO
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	if fv < 1073741824 {
		aJ = fv
		Y = g
		goto k
	}
	p = g
	goto f
cM:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if jF&1 == 0 {
		goto Z
	}
	jG = m.G25
	fw = *(*int32)(unsafe.Add(a, uint32(jG)+48))
	if fw == 0 {
		goto Z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx == 0 {
		goto Z
	}
	jH = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	z = jH
	goto b
aa:
	kT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	jE = m.Env.PyFloat_FromDouble(m, base.F64_add(c4, kT))
	a = m.M
	z = jE
	goto b
cO:
	c4 = base.F64_convert_i32_s(fu)
	goto aa
cN:
	ht = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ht, float64(-1)) != 0 {
		c4 = ht
		goto aa
	}
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		c4 = float64(-1)
		goto aa
	}
	goto a1
Z:
	fy = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	if fy == 0 {
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz == 0 {
		goto w
	}
	jI = m.G32
	fA = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if jI != fA {
		z = fA
		goto b
	}
	jJ = m.G32
	fB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < fB {
		goto w
	}
	jK = m.G32
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = fC
	if fC != 0 {
		goto w
	}
	jL = m.G32
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jN
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	jR = m.G10
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, jQ+122549, b+16)
	a = m.M
	r = o
	s = 227
	goto a
cI:
	ki = m.Env.PyNumber_Add(m, g, c)
	a = m.M
	z = ki
	goto b
ab:
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if fP == 0 {
		goto x
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto x
	}
	j6 = m.G32
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if j6 != fR {
		z = fR
		goto b
	}
	j7 = m.G32
	fS = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < fS {
		goto x
	}
	j8 = m.G32
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = fT
	if fT != 0 {
		goto x
	}
	j9 = m.G32
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kb
	ke = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	kf = m.G10
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+122549, b+32)
	a = m.M
	r = o
	s = 227
	goto a
cJ:
	j2 = m.G25
	if cD != j2 {
		goto ab
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fM) {
		goto cP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = j3 * (1 - fM&3)
	if fN != 0 {
		goto cQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= fO {
		p = c
		goto f
	}
	aJ = fO
	Y = c
	goto k
a4:
	j0 = m.G24
	fK = *(*int32)(unsafe.Add(a, uint32(j0)+48))
	if fK == 0 {
		goto ab
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL == 0 {
		goto ab
	}
	j1 = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	z = j1
	goto b
cK:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if jZ&1 == 0 {
		goto a4
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if fJ < 1073741824 {
		aJ = fJ
		Y = g
		goto k
	}
	p = g
	goto f
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fG) {
		goto a4
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = jX * (1 - fG&3)
	if fH != 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if fI < 1073741824 {
		aJ = fI
		Y = g
		goto k
	}
	p = g
	goto f
cR:
	jY = m.Env.PyLong_FromSsize_t(m, fH+fE)
	a = m.M
	z = jY
	goto b
ac:
	kU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j5 = m.Env.PyFloat_FromDouble(m, base.F64_add(c5, kU))
	a = m.M
	z = j5
	goto b
cQ:
	c5 = base.F64_convert_i32_s(fN)
	goto ac
cP:
	hu = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(hu, float64(-1)) != 0 {
		c5 = hu
		goto ac
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto a1
	}
	c5 = float64(-1)
	goto ac
cu:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = f7
	if f7 != 0 {
		cH = n
		cI = e
		bw = b
		cJ = f
		cK = h
		cL = o
		cM = g
		cN = aB
		cO = aC
		cP = p
		cQ = l
		cR = c
		goto W
	}
	f8 = h
	f9 = cG
	ga = p
	goto aT
bI:
	kr = m.Env.PyObject_GetAttr(m, l, gp)
	a = m.M
	q = kr
	goto bJ
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ks = m.G26
	if cT != ks {
		goto cS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if gr <= 1073741823 {
		goto cT
	}
	A = q
ad:
	gu = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	gv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	kH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gx = 25
	gy = 31
	gz = 2
	gA = 7
	a8 = Fn6685(m, b+128, 4, kH+kI+46, gw<<(uint(gx)%32)>>(uint(gy)%32)+int32(uint32(gw)>>(uint(gz)%32))&gA|(gv<<(uint(gx)%32)>>(uint(gy)%32)+int32(uint32(gv)>>(uint(gz)%32))&gA))
	a = m.M
	if a8 != 0 {
		goto cU
	}
	aj = c
	ak = n
	al = b
	am = f
	an = u
	ao = h
	ap = cS
	aq = aa
	ar = i
	as = l
	at = A
	au = 0
	goto q
a5:
	if 1073741823 < cU {
		A = bz
		goto ad
	}
	gt = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		A = bz
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	A = bz
	goto ad
cS:
	kt = m.G24
	if cT != kt {
		goto cV
	}
	ku = m.G24
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+44))
	kw = m.T0[kv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	by = kw
a6:
	if by != 0 {
		goto cW
	}
	aj = c
	ak = n
	al = b
	am = f
	an = u
	ao = h
	ap = cS
	aq = aa
	ar = i
	as = l
	at = 0
	au = q
	goto q
cT:
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	cU = gs
	bz = q
	goto a5
cV:
	kx = m.G25
	if cT == kx {
		ky = m.G25
		kz = *(*int32)(unsafe.Add(a, uint32(ky)+44))
		kA = m.T0[kz].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		by = kA
		goto a6
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[46])))
	kD = m.Env.PyObject_Format(m, q, kC)
	a = m.M
	by = kD
	goto a6
cW:
	kE = *(*int32)(unsafe.Add(a, uint32(q)))
	cU = kE
	bz = by
	goto a5
cU:
	gB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gB {
		goto a7
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gC
	if gC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto a8
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gE
	if gE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	kJ = m.G10
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	aK = Fn6585(m, kK, b+124, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	Fn6571(m, gF)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a9
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a9:
	if aK == 0 {
		r = gG
		s = aa
		goto a
	}
	Fn6684(m, aK)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		ab = aa
		goto d
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ab = aa
	goto d
bj:
	kL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cX = a9
	cY = 0
	bF = kL
	cZ = av
	bG = aQ
	c0 = ba
	c1 = bb
	c2 = bc
	c3 = bd
	goto N
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hs, b, cR, ht, bc, cS, bM, cT, bN, cU, hu, hv, bO, cV, bP, cW int32
	var bd, hw, hx, hy, hz, hA, cX, bQ, bR, cY, hB, cZ, c0, bS, aw, ax int32
	var hC, hD, hE, hF, c1, ad, c, c2, c3, c4, hG, hH, c5, hI, hJ, hK int32
	var ay, hL, hM, g, c6, c7, c8, c9, da, hN, hO, aM, f, db, dc, az int32
	var dd, hP, bT, hQ, aN, de, df, dg, hR, hS, hT, be, hU, aO, bU, dh int32
	var di, hV, bV, hW, aP, dj, dk, dl, hX, hY, hZ, bf, h0, aQ, bW, dm int32
	var dn, do, dp, bX, h1, dq, h2, dr, h3, h4, o, bY, h5, aR, h6, h7 int32
	var bZ, h8, h9, ia, s, ib, ic, id, ie, ig, b0, ds, dt, du, ih, aS int32
	var dv, dw, dx, dy, ii, b1, ij, aT, dz, dA, ik, il, im, dB, b2, G int32
	var dC, in, io, dD, ip, iq, ir, ae, dE, is, it, bg, b3, dF, dG, dH int32
	var dI, aU, dJ, aA, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, iu, iv, dX, d, dY, dZ, d0, b4, b5, d1, d2, iw, ix, iy int32
	var iz, d3, d4, iA, b6, d5, d6, iB, d7, d8, iC, iD, d9, af, ea, eb int32
	var iE, b7, b8, ec, iF, iG, ed, iH, b9, ee, iI, iJ, ef, iK, ca, eg int32
	var eh, ei, ej, iL, t, iM, cb, ag, iN, ek, cc, el, cd, em, iO, H int32
	var I, J, en, iP, iQ, aB, aC, eo, ep, ce, cf, eq, er, K, ah, bh int32
	var bi, es, et, eu, ev, ew, aV, ex, ey, h, l, n, ez, iR, cg, iS int32
	var aW, eA, ch, iT, iU, iV, eB, eC, eD, iW, ci, bj, iX, iY, iZ, eE int32
	var L, eF, i0, i1, eG, i2, eH, aX, eI, eJ, eK, i3, i4, bk, eL, eM int32
	var eN, eO, cj, eP, eQ, eR, ck, eS, eT, cl, eU, eV, cm, eW, eX, eY int32
	var eZ, i5, i6, i7, e0, cn, ai, i8, e1, i9, e2, ja, jb, u, bl, co int32
	var e3, e4, jc, e5, jd, e6, je, jf, aj, e7, e8, e9, fa, fb, fc, cp int32
	var fd, aD, jg, cq, ak, jh, fe, cr, ff, cs, fg, ji, al, am, an, bm int32
	var jj, fh, fi, fj, fk, fl, fm, fn, fo, fp, aY, jk, jl, jm, bn, fq int32
	var fr, fs, j, N, jn, ct, ao, jo, ft, cu, fu, cv, fv, jp, ap, aq int32
	var ar, fw, jq, jr, aZ, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var js, jt, ju, fI, O, cw, fJ, aE, fK, aF, fL, v, i, fM, jv, cx int32
	var jw, a0, fN, fO, jx, jy, jz, fP, w, jA, fQ, jB, fR, jC, jD, k int32
	var fS, fT, jE, jF, jG, jH, fU, jI, fV, cy, fW, cz, cA, fX, fY, cB int32
	var fZ, jJ, a1, f0, cC, cD, f1, jK, f2, cE, aG, jL, jM, jN, bo, cF int32
	var f3, cG, f4, jO, f5, cH, f6, jP, f7, a2, cI, jQ, bp, f8, f9, jR int32
	var jS, bq, ga, gb, gc, gd, ge, gf, a3, gg, gh, cJ, jT, gi, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, br, gj, gk, gl, gm, gn, gp int32
	var gq, x, gr, j5, j6, j7, gs, a4, gt, gu, gv, j8, j9, bs, gw, gx int32
	var gy, gz, gA, gB, gC, cK, gD, gE, cL, gF, gG, cM, gH, gI, gJ, gK int32
	var gL, a5, a6, a7, P, Q, R, S, T, gM, U, V, W, X, Y, Z int32
	var aa, gN, gO, gP, gQ, gR, y, z, a8, ab, A, B, C, D, E, p int32
	var ac, q, r, bt, gS, gT, bu, gU, gV, gW, gX, bv, gY, gZ, g0, g1 int32
	var g2, g3, g4, cN, g5, g6, g7, cO, g8, g9, ka, bw, bx, by, cP, bz int32
	var bA, cQ, ha, aH, aI, aJ, aK, aL, bB, bC, bD, bE, bF, bG, hb, hc int32
	var as, at, F, au, av, hd, he, hf, hg, hh, hi, bH, hj, hk, bI, hl int32
	var hm, a9, bJ, kb, kc, kd, bK, hn, ho, bL, hp, hq, hr, ba, bb int32
	var ke int64
	_, _, _ = hy, jS, kd
	hs = m.G0
	b = hs - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ht
	ke = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ke
	if l3 == 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto k
	}
	if bc == 0 {
		goto Y
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto a8
	case 1:
		goto Z
	case 2:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 74393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 27185
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, bd+122245, b)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bL == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	hr = m.G1
	Fn8000(m, hr+74353, 1314, hr+3548)
	a = m.M
	ba = 0
	bb = b
m:
	m.G0 = bb + 112
	return ba
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == 0 {
		goto l
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hn {
		goto l
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ho
	if ho != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 74393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27185
	kb = m.G10
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, bJ+122245, b+32)
	a = m.M
	goto k
bb:
	a9 = aw + 2
	goto e
bc:
	a9 = aw + 3
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hG = m.G9
	hH = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[53])))
	if c4 == hG {
		goto be
	}
	hI = m.G33
	if c4 != hI {
		goto bf
	}
be:
	hJ = Fn8158(m, ad, c5)
	a = m.M
	ay = hJ
bg:
	if ay == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	g = m.Env.PyObject_VectorcallMethod(m, hM, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if g == 0 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aM = 0
	f = m.Env.PyObject_VectorcallMethod(m, hO, b+88, int32(-2147483646), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if f != 0 {
		goto bi
	}
	az = 0
	A = az
	B = az
	C = g
	D = az
	E = az
	p = aM
	ac = 1325
	q = az
	r = az
d:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bt == 0 {
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gS {
		goto t
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gT
	if gT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gU {
		goto u
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gV
	if gV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gW {
		goto v
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gX
	if gX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto w
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gY {
		goto w
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gZ
	if gZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g0 {
		goto x
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g1
	if g1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto y
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	g4 = m.G1
	Fn8000(m, g4+74353, ac, g4+3548)
	a = m.M
	cN = 0
	if C == cN {
		aH = A
		aI = B
		aJ = cN
		aK = D
		aL = E
		goto o
	}
	g5 = A
	g6 = B
	g7 = cN
	cO = C
	g8 = D
	g9 = E
bj:
	ka = *(*int32)(unsafe.Add(a, uint32(cO)))
	bw = g5
	bx = g6
	by = g7
	cP = cO
	bz = g8
	bA = g9
	cQ = ka
bk:
	if 1073741823 < cQ {
		aH = bw
		aI = bx
		aJ = by
		aK = bz
		aL = bA
		goto o
	}
	ha = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ha
	if ha != 0 {
		aH = bw
		aI = bx
		aJ = by
		aK = bz
		aL = bA
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	aH = bw
	aI = bx
	aJ = by
	aK = bz
	aL = bA
o:
	if aH == 0 {
		as = aI
		at = aJ
		F = b
		au = aK
		av = aL
		goto z
	}
	bB = aH
	bC = aI
	bD = aJ
	bE = b
	bF = aK
	bG = aL
bl:
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		as = bC
		at = bD
		F = bE
		au = bF
		av = bG
		goto z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		as = bC
		at = bD
		F = bE
		au = bF
		av = bG
		goto z
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	as = bC
	at = bD
	F = bE
	au = bF
	av = bG
z:
	if av == 0 {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hd {
		goto A
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = he
	if he != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	if as == 0 {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(F)+64))
	if bH == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if bI == 0 {
		ba = at
		bb = F
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hl {
		ba = at
		bb = F
		goto m
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm
	if hm != 0 {
		ba = at
		bb = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ba = at
	bb = F
	goto m
ae:
	cX = (2 - l2) & 3
	if cX == 0 {
		bS = l2
		goto bm
	}
	bQ = l2
	bR = b + 64 + l2<<2
	cY = cX
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hB == 0 {
		a9 = bQ
		goto e
	}
	cZ = bQ + 1
	c0 = cY + -1
	if c0 != 0 {
		bQ = cZ
		bR = bR + 4
		cY = c0
		goto bn
	}
	bS = cZ
bm:
	if uint32(l2+1) < 3 {
		goto n
	}
	aw = bS
	ax = b + 64 + bS<<2
bo:
	hC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hC == 0 {
		a9 = aw
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if hD != 0 {
		goto bp
	}
	a9 = aw + 1
	goto e
a8:
	hz = m.G1
	hA = Fn8137(m, l3, cS, b+88, b+64, l2, bc, hz+74393)
	a = m.M
	if hA < 0 {
		goto k
	}
	goto ae
Y:
	if l2 != 2 {
		goto ba
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cV {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cV + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	goto n
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	hu = m.G1
	hv = Fn8137(m, l3, cS, b+88, b+64, l2, bc, hu+74393)
	a = m.M
	if hv < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ae
a9:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	goto Z
bp:
	hE = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if hE == 0 {
		goto bb
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if hF == 0 {
		goto bc
	}
	c1 = aw + 4
	if c1 != 2 {
		aw = c1
		ax = ax + 16
		goto bo
	}
	goto n
bf:
	hK = m.Env.PyObject_GetItem(m, ad, c5)
	a = m.M
	ay = hK
	goto bg
aa:
	ab = 0
	A = ab
	B = ab
	C = ab
	D = ab
	E = ab
	p = ab
	ac = 1323
	q = ab
	r = ab
	goto d
bi:
	dd = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	bT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[57])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hP, bT, hQ)
	a = m.M
	if aN == 0 {
		goto bu
	}
	de = *(*int32)(unsafe.Add(a, uint32(aN)))
	if de < 1073741824 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aN {
		goto E
	}
f:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if dn <= 1073741823 {
		goto bw
	}
	do = 0
	bB = f
	bC = do
	bD = g
	bE = b
	bF = 0
	bG = do
	goto bl
a:
	a8 = 0
	A = f
	B = a8
	C = g
	D = a8
	E = a8
	p = y
	ac = z
	q = a8
	r = a8
	goto d
af:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	y = gR
	z = 1326
	goto a
ag:
	y = aM
	z = 1326
	goto a
ah:
	g5 = gN
	g6 = gO
	g7 = g
	cO = g
	g8 = gP
	g9 = gQ
	goto bj
b:
	A = U
	B = 0
	C = g
	D = V
	E = W
	p = X
	ac = Y
	q = Z
	r = aa
	goto d
c:
	gM = 0
	U = P
	V = Q
	W = R
	X = S
	Y = T
	Z = gM
	aa = gM
	goto b
g:
	Fn8173(m, N, ar, ap, aq)
	a = m.M
	U = j
	V = l
	W = n
	X = a5
	Y = a6
	Z = 0
	aa = a7
	goto b
ai:
	gL = 0
	a5 = gL
	a6 = gK
	a7 = gL
	goto g
aj:
	gK = 1366
	goto ai
F:
	gr = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	j7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a4 = Fn8172(m, b+88, 3, j7+75, gs<<25>>31+int32(uint32(gs)>>2)&7)
	a = m.M
	if a4 != 0 {
		goto bx
	}
	a5 = x
	a6 = 1369
	a7 = c
	goto g
ak:
	bw = gl
	bx = gm
	by = g
	cP = g
	bz = gn
	bA = gp
	cQ = gq
	goto bk
G:
	h1 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[60])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dr == 0 {
		goto by
	}
	h3 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	o = h3
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	bY = 1332
	if o == 0 {
		y = aM
		z = bY
		goto a
	}
	h5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[61])))
	h6 = m.G5
	if aR != h6 {
		goto bA
	}
	h7 = m.G5
	if o != h7 {
		goto p
	}
	aS = 1
q:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	if aS != 0 {
		goto bB
	}
	h = f
	l = dx
	n = 0
r:
	ez = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[56])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	iS = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cg, iS)
	a = m.M
	if aW == 0 {
		goto bC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	ai = aW
bE:
	i8 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[63])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if e2 == 0 {
		goto bF
	}
	ja = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, ai, e1)
	a = m.M
	u = ja
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bl = 1357
	co = 0
	if u == co {
		P = h
		Q = l
		R = n
		S = co
		T = bl
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
am:
	jc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[64])))
	jd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if e6 == 0 {
		goto bH
	}
	je = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, u, e5)
	a = m.M
	aj = je
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	if aj == 0 {
		P = h
		Q = l
		R = n
		S = co
		T = bl
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	fa = m.Env.PyObject_IsInstance(m, h, aj)
	a = m.M
	if fa == -1 {
		P = h
		Q = l
		R = n
		S = e9
		T = bl
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if fa == cp {
		j = h
		goto H
	}
	fd = m.Env.PyObject_Size(m, h)
	a = m.M
	if fd == -1 {
		P = h
		Q = l
		R = n
		S = cp
		T = bl
		goto c
	}
	if fd < 2 {
		j = h
		goto H
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	cq = jg
bJ:
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ak == 0 {
		goto bK
	}
	jh = m.G5
	if ak != jh {
		goto bL
	}
bK:
	fe = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if fe != 0 {
		cq = fe
		goto bJ
	}
	cr = 0
	al = cr
	am = cr
	an = cr
bM:
	bm = m.Env.PySequence_List(m, h)
	a = m.M
	if bm == 0 {
		goto ap
	}
	jj = m.Env.PyList_Sort(m, bm)
	a = m.M
	if jj < 0 {
		goto ap
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fj
	if al == fj {
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	fm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fm {
		goto J
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fn
	if fn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	j = bm
H:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ct = jn
bN:
	ao = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ao == 0 {
		goto bO
	}
	jo = m.G5
	if ao != jo {
		goto bP
	}
bO:
	ft = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if ft != 0 {
		ct = ft
		goto bN
	}
	cu = 0
	ap = cu
	aq = cu
	ar = cu
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fw + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aZ = m.Env.PyObject_VectorcallMethod(m, jr, b+88, int32(-2147483646), int32(0))
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fz
	if aZ == fz {
		goto bS
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	if ar == fA {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if ap == 0 {
		goto M
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto M
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if aq == 0 {
		goto N
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fF {
		goto N
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fG
	if fG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	fH = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[66])))
	ju = m.Env.PyObject_SetItem(m, g, jt, aZ)
	a = m.M
	if fH <= ju {
		goto bT
	}
	fI = 0
	A = j
	B = aZ
	C = g
	D = l
	E = n
	p = fH
	ac = 1374
	q = fI
	r = fI
	goto d
E:
	di = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[56])))
	bV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[67])))
	hW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bV, hW)
	a = m.M
	if aP == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dj < 1073741824 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f == aP {
		goto f
	}
	goto G
as:
	if 1073741823 < bU {
		goto at
	}
	dh = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aO {
		goto E
	}
	goto f
bu:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bW
	}
	hR = m.G13
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dg, hS)
	a = m.M
	if hT == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	be = Fn8003(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	if be == 0 {
		goto ag
	}
	hU = *(*int32)(unsafe.Add(a, uint32(be)))
	aO = be
	bU = hU
	goto as
bv:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = df
	aO = aN
	bU = df
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f == aO {
		goto f
	}
	goto E
au:
	if 1073741823 < bW {
		goto av
	}
	dm = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aQ {
		goto G
	}
	goto f
bU:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bX
	}
	hX = m.G13
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dl, hY)
	a = m.M
	if hZ == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	bf = Fn8003(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if bf == 0 {
		goto ag
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	aQ = bf
	bW = h0
	goto au
bV:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dk
	aQ = aP
	bW = dk
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aQ {
		goto G
	}
	goto f
bw:
	dp = dn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	bX = 0
	gl = f
	gm = bX
	gn = bX
	gp = bX
	gq = dp
	goto ak
by:
	h4 = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	o = h4
	goto bz
bY:
	ih = m.Env.PyUnicode_Equal(m, o, aR)
	a = m.M
	aS = base.B2i32(ih != 0)
	goto q
p:
	s = m.Env.PyObject_RichCompare(m, o, aR, int32(2))
	a = m.M
	if s == 0 {
		y = aM
		z = bY
		goto a
	}
	ib = m.G22
	if s == ib {
		goto aw
	}
	ic = m.G21
	if s == ic {
		goto aw
	}
	id = m.G5
	if s != id {
		goto bZ
	}
aw:
	ie = m.G22
	b0 = base.B2i32(s == ie)
b0:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		goto ax
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	du = 0
	if b0 < du {
		y = du
		z = bY
		goto a
	}
	aS = b0
	goto q
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h8 = m.G25
	if bZ == h8 {
		goto p
	}
	h9 = m.G24
	if bZ != h9 {
		goto b1
	}
	if o != aR {
		goto p
	}
	aS = 1
	goto q
b1:
	ia = m.G26
	if bZ != ia {
		goto p
	}
	if o != aR {
		goto bY
	}
	aS = 1
	goto q
bZ:
	ig = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b0 = ig
	goto b0
bC:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto ay
	}
	i5 = m.G13
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eZ, i6)
	a = m.M
	if i7 != 0 {
		goto b2
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	P = h
	Q = l
	R = n
	S = e0
	T = 1357
	goto c
b3:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	iT = m.G13
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn8170(m, t, iU)
	a = m.M
	if iV != 0 {
		goto b4
	}
	eB = 0
	Fn8173(m, t, I, H, J)
	a = m.M
	U = f
	V = d
	W = e
	X = eB
	Y = 1341
	Z = aV
	aa = eB
	goto b
bB:
	dy = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[56])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[68])))
	ij = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ii, b1, ij)
	a = m.M
	if aT == 0 {
		goto b5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dz {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dz + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	G = aT
b7:
	dC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	in = m.G9
	io = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[53])))
	if dC == in {
		goto b8
	}
	ip = m.G33
	if dC != ip {
		goto b9
	}
b8:
	iq = Fn8158(m, ad, dD)
	a = m.M
	ae = iq
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	dE = 1334
	if ae != 0 {
		goto cb
	}
	y = 0
	z = dE
	goto a
b5:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto az
	}
	ik = m.G13
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, dA, il)
	a = m.M
	if im != 0 {
		goto cc
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dB
	y = dB
	z = 1334
	goto a
az:
	b2 = Fn8003(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	if b2 != 0 {
		G = b2
		goto b7
	}
	y = 0
	z = 1334
	goto a
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b9:
	ir = m.Env.PyObject_GetItem(m, ad, dD)
	a = m.M
	ae = ir
	goto ca
cb:
	is = *(*int32)(unsafe.Add(a, uint32(G)+4))
	it = m.G27
	if is == it {
		goto cd
	}
	aU = G
	dJ = b + 92
	aA = 0
	dK = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	e = Fn7993(m, aU, dJ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if aA == 0 {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dN {
		goto aA
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dO
	if dO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dQ {
		goto aB
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dR
	if dR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	if e == dS {
		y = dP
		z = dE
		goto a
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	dU = m.G5
	if e != dU {
		goto cf
	}
	h = f
	l = dT
	n = dU
	goto r
cd:
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dF + 1
cg:
	dG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dG + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto aC
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	aU = bg
	dJ = b + 88
	aA = b3
	dK = 2
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dV + 1
ci:
	dW = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	dX = 0
	d = m.Env.PyObject_VectorcallMethod(m, iv, b+88, int32(-2147483646), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d0 = 1337
	if d == 0 {
		b4 = 0
		U = f
		V = b4
		W = e
		X = dX
		Y = d0
		Z = b4
		aa = b4
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		d2 = b5
		goto cj
	}
	d1 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	d2 = d1
cj:
	iw = m.G22
	if d == iw {
		goto aE
	}
	ix = m.G21
	if d == ix {
		goto aE
	}
	iy = m.G5
	if d != iy {
		goto ck
	}
aE:
	iz = m.G22
	b6 = d2
	d5 = base.B2i32(d != iz)
cl:
	if 1073741823 < b6 {
		goto aF
	}
	d6 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d5 != 0 {
		h = f
		l = d
		n = e
		goto r
	}
	iB = m.G5
	if f != iB {
		goto aG
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
cm:
	d8 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	d9 = 0
	af = m.Env.PyObject_VectorcallMethod(m, iD, b+88, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iE = m.G5
	b7 = 1338
	if af != 0 {
		goto cn
	}
	b8 = 0
	A = iE
	B = b8
	C = g
	D = d
	E = e
	p = d9
	ac = b7
	q = b8
	r = b8
	goto d
ck:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if d4 < d3 {
		P = f
		Q = d
		R = e
		S = d3
		T = d0
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = iA
	d5 = base.B2i32(d4 == 0)
	goto cl
aG:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iM
co:
	ag = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ag == 0 {
		goto cp
	}
	iN = m.G5
	if ag != iN {
		goto cq
	}
cp:
	ek = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if ek != 0 {
		cb = ek
		goto co
	}
	cc = 0
	H = cc
	I = cc
	J = cc
cr:
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = en + 1
cs:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G27
	if iP == iQ {
		goto ct
	}
	K = 0
	ah = d
	bh = -2147483647
	bi = b + 92
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	es = Fn7993(m, ah, bi, bh)
	a = m.M
	if K == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ev {
		goto aI
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew
	if ew != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if es == aV {
		goto b3
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn7968(m, I)
	a = m.M
	Fn7968(m, H)
	a = m.M
	Fn7968(m, J)
	a = m.M
	h = es
	l = d
	n = e
	goto r
cn:
	ec = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[72])))
	ed = Fn8163(m, af, iG)
	a = m.M
	iH = m.G5
	if !(ec <= ed) {
		b9 = 0
		A = iH
		B = b9
		C = g
		D = d
		E = e
		p = ec
		ac = b7
		q = b9
		r = b9
		goto d
	}
	if ed != 0 {
		eg = 1
		goto aK
	}
	ee = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[73])))
	ef = Fn8163(m, af, iJ)
	a = m.M
	iK = m.G5
	if ee <= ef {
		goto cu
	}
	ca = 0
	A = iK
	B = ca
	C = g
	D = d
	E = e
	p = ee
	ac = b7
	q = ca
	r = ca
	goto d
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto aL
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	iL = m.G5
	if eg == ej {
		goto aG
	}
	h = iL
	l = d
	n = e
	goto r
cu:
	eg = base.B2i32(ef != 0)
	goto aK
cq:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = el + 1
cv:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < em {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = em + 1
cw:
	iO = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	H = ag
	I = cd
	J = iO
	goto cr
ct:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo + 1
cx:
	ep = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ep {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	ce = 2
	cf = b + 88
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		K = aB
		ah = aC
		bh = ce
		bi = cf
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	if er != 0 {
		K = aB
		ah = aC
		bh = ce
		bi = cf
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = aB
	ah = aC
	bh = ce
	bi = cf
	goto P
b4:
	eC = m.G1
	Fn8000(m, eC+74353, 1341, eC+3548)
	a = m.M
	Fn8152(m, t, b+108, b+100, b+104)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
cz:
	iW = m.G1
	ci = 1351
	bj = m.Env.PyObject_Repr(m, f)
	a = m.M
	if bj == 0 {
		Fn8173(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = c
		Y = ci
		Z = aV
		aa = 0
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[74])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	iZ = m.G26
	if iY == iZ {
		L = bj
		goto aM
	}
	eE = Fn8171(m, bj, iX)
	a = m.M
	if eE != 0 {
		L = eE
		goto aM
	}
	Fn8173(m, t, I, H, J)
	a = m.M
	U = f
	V = d
	W = e
	X = c
	Y = ci
	Z = aV
	aa = 0
	goto b
aM:
	eF = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	eG = 88
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aX = Fn8172(m, b+eG, 3, i2+eG, eH<<25>>31+int32(uint32(eH)>>2)&7)
	a = m.M
	if aX == 0 {
		Fn8173(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = c
		Y = ci
		Z = L
		aa = 0
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	eK = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, i4, b+76, int32(-2147483645), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eN {
		goto aP
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO
	if eO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aP:
	if bk == 0 {
		cj = 0
		Fn8173(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = cj
		Y = 1349
		Z = cj
		aa = cj
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aQ:
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
cA:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eU {
		goto aS
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV
	if eV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aT:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	Fn8173(m, t, I, H, J)
	a = m.M
	gN = f
	gO = eY
	gP = d
	gQ = e
	goto ah
ay:
	cn = Fn8003(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	if cn != 0 {
		ai = cn
		goto bE
	}
	P = h
	Q = l
	R = n
	S = 0
	T = 1357
	goto c
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bF:
	jb = m.Env.PyObject_GetAttr(m, ai, e1)
	a = m.M
	u = jb
	goto bG
bH:
	jf = m.Env.PyObject_GetAttr(m, u, e5)
	a = m.M
	aj = jf
	goto bI
bP:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fu {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fu + 1
cB:
	cv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fv {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fv + 1
cC:
	jp = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	aq = jp
	ar = cv
	goto bQ
cD:
	Fn8173(m, aD, al, an, am)
	a = m.M
	P = h
	Q = l
	R = n
	S = aY
	T = 1359
	goto c
bL:
	ff = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ff {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ff + 1
cE:
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fg + 1
cF:
	ji = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	al = cs
	am = ji
	an = ak
	goto bM
ap:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	Fn7968(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	jk = m.G10
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = Fn8170(m, aD, jl)
	a = m.M
	if jm == aY {
		goto cD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = fq
	if bn == fq {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
R:
	Fn8173(m, aD, al, an, am)
	a = m.M
	j = h
	goto H
bT:
	gj = *(*int32)(unsafe.Add(a, uint32(g)))
	if gj <= 1073741823 {
		goto cG
	}
	aH = j
	aI = aZ
	aJ = g
	aK = l
	aL = n
	goto o
bS:
	O = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O != 0 {
		goto cH
	}
	fJ = 0
	v = fJ
	i = fJ
S:
	fM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[56])))
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[79])))
	jw = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cx, jw)
	a = m.M
	if a0 == 0 {
		goto cI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		w = a0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fN + 1
	w = a0
aU:
	jA = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[80])))
	jB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fR == 0 {
		goto cJ
	}
	jC = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, w, fQ)
	a = m.M
	k = jC
cK:
	if k != 0 {
		goto cL
	}
	a5 = 0
	a6 = 1366
	a7 = w
	goto g
cH:
	aE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fK + 1
cM:
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	if aF == 0 {
		v = 0
		i = aE
		goto S
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fL {
		v = aF
		i = aE
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fL + 1
	v = aF
	i = aE
	goto S
cI:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cN
	}
	jx = m.G13
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fO, jy)
	a = m.M
	if jz == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fP = Fn8003(m, cx)
	a = m.M
	if fP == 0 {
		goto aj
	}
	w = fP
	goto aU
cJ:
	jD = m.Env.PyObject_GetAttr(m, w, fQ)
	a = m.M
	k = jD
	goto cK
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aV:
	if i == k {
		bp = 1
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto U
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jG&64 == 0 {
		goto U
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if -1 < fU {
		goto aW
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jI&64 == 0 {
		goto aW
	}
	fV = 1
	if i == k {
		a1 = fV
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cy == 0 {
		goto cO
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fW {
		goto cP
	}
	f0 = 0
cQ:
	bp = f0
T:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f8 {
		goto aX
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f9
	if f9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	if O == 0 {
		goto aY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if jR == v {
		goto aY
	}
	jS = m.Env.PyException_SetTraceback(m, O, v)
	a = m.M
aY:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = O
	if bq == 0 {
		goto V
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if i == 0 {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if bp != 0 {
		goto cR
	}
	a5 = a3
	a6 = 1365
	a7 = 0
	goto g
U:
	jQ = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	bp = jQ
	goto T
aW:
	if fU&67108864 == 0 {
		goto U
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= cC {
		goto cS
	}
	cI = 0
aZ:
	bp = cI
	goto T
h:
	f0 = a1
	goto cQ
cO:
	cB = i
cT:
	if cB == 0 {
		goto cU
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fZ != k {
		cB = fZ
		goto cT
	}
	a1 = fV
	goto h
cP:
	cz = cy + 16
	cA = fW + -1
cV:
	fX = *(*int32)(unsafe.Add(a, uint32(cz)))
	fY = base.B2i32(fX == k)
	if fX == k {
		a1 = fY
		goto h
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto cV
	}
	a1 = fY
	goto h
cU:
	jJ = m.G15
	a1 = base.B2i32(k == jJ)
	goto h
cS:
	cD = k + 16
	f1 = cC
cW:
	jK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if i == jK {
		goto cX
	}
	f2 = f1 + -1
	if f2 != 0 {
		cD = cD + 4
		f1 = f2
		goto cW
	}
	cE = 0
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(k+16+cE<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < jM {
		goto i
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if jN&64 == 0 {
		goto i
	}
	bo = 1
	if i == aG {
		a2 = bo
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cF == 0 {
		goto cZ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if f3 < 1 {
		goto i
	}
	cG = cF + 16
	f4 = f3
c0:
	jO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jO == aG {
		a2 = bo
		goto j
	}
	f5 = f4 + -1
	if f5 == 0 {
		goto i
	}
	cG = cG + 4
	f4 = f5
	goto c0
cX:
	cI = 1
	goto aZ
j:
	cI = a2
	goto aZ
c1:
	a2 = 0
	goto j
i:
	f7 = cE + 1
	if f7 != cC {
		cE = f7
		goto cY
	}
	goto c1
cZ:
	cH = i
c2:
	if cH == 0 {
		goto c3
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if f6 != aG {
		cH = f6
		goto c2
	}
	a2 = bo
	goto j
c3:
	jP = m.G15
	if aG == jP {
		a2 = bo
		goto j
	}
	goto i
cR:
	gg = m.G1
	Fn8000(m, gg+74353, 1365, gg+3548)
	a = m.M
	Fn8152(m, N, b+108, b+100, b+104)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
c4:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jT = m.G26
	if cJ != jT {
		goto c5
	}
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		x = j
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gi + 1
	x = j
	goto F
c5:
	jU = m.G24
	if cJ != jU {
		goto c6
	}
	jV = m.G24
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+44))
	jX = m.T0[jW].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	br = jX
a0:
	if br != 0 {
		x = br
		goto F
	}
	a5 = a3
	a6 = 1369
	a7 = c
	goto g
c6:
	jY = m.G25
	if cJ == jY {
		jZ = m.G25
		j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+44))
		j1 = m.T0[j0].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		br = j1
		goto a0
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[74])))
	j4 = m.Env.PyObject_Format(m, j, j3)
	a = m.M
	br = j4
	goto a0
cG:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gk
	gl = j
	gm = aZ
	gn = l
	gp = n
	gq = gk
	goto ak
bx:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto a1
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	gv = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, j9, b+76, int32(-2147483645), int32(0))
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gy {
		goto a3
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz
	if gz != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	if bs == 0 {
		gK = 1367
		goto ai
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gC {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gC + 1
c7:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
a7:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gJ
	Fn8173(m, N, ar, ap, aq)
	a = m.M
	gN = j
	gO = gJ
	gP = l
	gQ = n
	goto ah
}
func Fn8372(m *base.Module) int32 {
	a := m.M
	var ce, b, aM, c, j, cf, cg, ch, ci, cj, ck, cl, aN, k, cm, cn int32
	var co, cp, cq, cr, cs, aO, Z, ct, cu, cv, cw, aP, x, cx, cy, cz int32
	var cA, cB, cC, aQ, i, cD, cE, cF, cG, cH, cI, cJ, aR, G, cK, cL int32
	var cM, cN, cO, aS, aa, cP, cQ, cR, cS, aT, ab, cT, cU, cV, cW, aU int32
	var ac, cX, cY, cZ, c0, aV, ad, c1, c2, c3, c4, aW, ae, c5, c6, c7 int32
	var c8, aX, af, c9, da, db, dc, aY, ag, dd, de, df, dg, aZ, ah, dh int32
	var di, dj, dk, a0, ai, dl, dm, dn, do, a1, aj, dp, dq, dr, ds, a2 int32
	var ak, dt, du, dv, dw, a3, al, dx, dy, dz, dA, a4, am, dB, dC, dD int32
	var dE, a5, an, dF, dG, dH, dI, a6, H, dJ, dK, dL, dM, dN, a7, I int32
	var dO, dP, dQ, dR, dS, a8, J, dT, dU, dV, dW, dX, a9, K, dY, dZ int32
	var d0, d1, d2, ba, L, d3, d4, d5, d6, d7, bb, N, d8, d9, ea, eb int32
	var ec, bc, ao, ed, ee, ef, eg, bd, ap, eh, ei, ej, ek, be, g, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, bf, y, ex, ey, ez int32
	var eA, eB, eC, bg, l, eD, eE, eF, bh, eG, eH, eI, bi, n, eJ, eK int32
	var eL, eM, eN, eO, eP, bj, O, eQ, eR, eS, eT, eU, bk, aq, eV, eW int32
	var eX, eY, bl, ar, eZ, e0, e1, e2, bm, as, e3, e4, e5, e6, bn, at int32
	var e7, e8, e9, fa, bo, au, fb, fc, fd, fe, bp, av, ff, fg, fh, fi int32
	var bq, aw, fj, fk, fl, fm, br, ax, fn, fo, fp, fq, bs, ay, fr, fs int32
	var ft, fu, bt, az, fv, fw, fx, fy, bu, P, fz, fA, fB, fC, fD, bv int32
	var Q, fE, fF, fG, fH, fI, bw, aA, fJ, fK, fL, fM, bx, aB, fN, fO int32
	var fP, fQ, by, d, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, bz, e, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var bA, f, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bB int32
	var z, gv, gw, gx, gy, gz, gA, bC, o, gB, gC, gD, bD, gE, gF, gG int32
	var bE, p, gH, gI, gJ, gK, gL, gM, gN, bF, aC, gO, gP, gQ, gR, bG int32
	var aD, gS, gT, gU, gV, bH, aE, gW, gX, gY, gZ, bI, aF, g0, g1, g2 int32
	var g3, bJ, aG, g4, g5, g6, g7, bK, aH, g8, g9, ha, hb, bL, A, hc int32
	var hd, he, hf, hg, hh, bM, q, hi, hj, hk, hl, hm, hn, ho, bN, R int32
	var hp, hq, hr, hs, ht, bO, B, hu, hv, hw, hx, hy, hz, bP, S, hA int32
	var hB, hC, hD, hE, bQ, r, hF, hG, hH, hI, hJ, hK, hL, bR, C, hM int32
	var hN, hO, hP, hQ, hR, bS, s, hS, hT, hU, hV, hW, hX, hY, bT, aI int32
	var hZ, h0, h1, h2, bU, T, h3, h4, h5, h6, h7, bV, t, h8, h9, ia int32
	var ib, ic, id, ie, bW, D, ig, ih, ii, ij, ik, il, bX, U, im, in int32
	var io, ip, iq, bY, V, ir, is, it, iu, iv, bZ, u, iw, ix, iy, iz int32
	var iA, iB, iC, b0, E, iD, iE, iF, iG, iH, iI, b1, W, iJ, iK, iL int32
	var iM, iN, b2, X, iO, iP, iQ, iR, iS, b3, v, iT, iU, iV, iW, iX int32
	var iY, iZ, b4, F, i0, i1, i2, i3, i4, i5, b5, Y, i6, i7, i8, i9 int32
	var ja, b6, w, jb, jc, jd, je, jf, jg, jh, b7, h, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, b8, b9, ca, aK, cb, aL, cc, cd, aJ int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int64
	var kL, kM, kN, kO int64
	ce = m.G0
	b = ce - 704
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aJ = aM
		goto b
	}
	j = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ci
	jt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jt
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	aN = Fn8390(m, b+648, b+656, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cp
	ju = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ju
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	aO = Fn8390(m, b+640, b+656, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ct
	jv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jv
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[86])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[94])))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
	aP = Fn8390(m, b+632, b+656, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[96]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cz
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jw
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	aQ = Fn8390(m, b+624, b+656, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cF
	jx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = jy
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = cG
	jz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jz
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	aR = Fn8390(m, b+616, b+656, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cL
	jA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jA
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	aS = Fn8390(m, b+608, b+656, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116]))) = aS
	if aS == 0 {
		goto a
	}
	aa = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cP
	jB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jB
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[86])))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	aT = Fn8390(m, b+600, b+656, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[120]))) = aT
	if aT == 0 {
		goto a
	}
	ab = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cT
	jC = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jC
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[86])))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[123])))
	aU = Fn8390(m, b+592, b+656, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[124]))) = aU
	if aU == 0 {
		goto a
	}
	ac = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cX
	jD = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jD
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[86])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[126])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	aV = Fn8390(m, b+584, b+656, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[127]))) = aV
	if aV == 0 {
		goto a
	}
	ad = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c1
	jE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jE
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[86])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[129])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[130])))
	aW = Fn8390(m, b+576, b+656, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[131]))) = aW
	if aW == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c5
	jF = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jF
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[133])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[134])))
	aX = Fn8390(m, b+568, b+656, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[135]))) = aX
	if aX == 0 {
		goto a
	}
	af = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c9
	jG = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jG
	da = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	db = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[138])))
	aY = Fn8390(m, b+560, b+656, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[139]))) = aY
	if aY == 0 {
		goto a
	}
	ag = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dd
	jH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jH
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[141])))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[138])))
	aZ = Fn8390(m, b+552, b+656, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[142]))) = aZ
	if aZ == 0 {
		goto a
	}
	ah = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dh
	jI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jI
	di = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[86])))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	dk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145])))
	a0 = Fn8390(m, b+544, b+656, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146]))) = a0
	if a0 == 0 {
		goto a
	}
	ai = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dl
	jJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jJ
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[86])))
	dn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[148])))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	a1 = Fn8390(m, b+536, b+656, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150]))) = a1
	if a1 == 0 {
		goto a
	}
	aj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dp
	jK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jK
	dq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	a2 = Fn8390(m, b+528, b+656, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[153]))) = a2
	if a2 == 0 {
		goto a
	}
	ak = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dt
	jL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jL
	du = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155])))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[156])))
	a3 = Fn8390(m, b+520, b+656, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[157]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dx
	jM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jM
	dy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[86])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	dA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	a4 = Fn8390(m, b+512, b+656, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[161]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dB
	jN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jN
	dC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	dD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	a5 = Fn8390(m, b+504, b+656, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[165]))) = a5
	if a5 == 0 {
		goto a
	}
	an = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dF
	jO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jO
	dG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[86])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[167])))
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[168])))
	a6 = Fn8390(m, b+496, b+656, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	jP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jP
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[172])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	a7 = Fn8390(m, b+488, b+656, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dP
	jQ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jQ
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	a8 = Fn8390(m, b+480, b+656, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[179]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dU
	jR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jR
	dV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[182])))
	a9 = Fn8390(m, b+472, b+656, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183]))) = a9
	if a9 == 0 {
		goto a
	}
	K = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dZ
	jS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jS
	d0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[182])))
	ba = Fn8390(m, b+464, b+656, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[186]))) = ba
	if ba == 0 {
		goto a
	}
	L = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d4
	jT = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jT
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[188])))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[178])))
	bb = Fn8390(m, b+456, b+656, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189]))) = bb
	if bb == 0 {
		goto a
	}
	N = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d9
	jU = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jU
	ea = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[191])))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	bc = Fn8390(m, b+448, b+656, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192]))) = bc
	if bc == 0 {
		goto a
	}
	ao = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ed
	jV = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jV
	ee = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[86])))
	ef = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[94])))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[194])))
	bd = Fn8390(m, b+440, b+656, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[195]))) = bd
	if bd == 0 {
		goto a
	}
	ap = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eh
	jW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jW
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[86])))
	ej = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[197])))
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[198])))
	be = Fn8390(m, b+432, b+656, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[199]))) = be
	if be == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = et
	jX = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jX
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	bf = Fn8390(m, b+424, b+656, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204]))) = bf
	if bf == 0 {
		goto a
	}
	y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ez
	jY = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jY
	eA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	bg = Fn8390(m, b+416, b+656, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209]))) = bg
	if bg == 0 {
		goto a
	}
	l = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eF
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bh
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jZ
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	bi = Fn8390(m, b+408, b+656, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212]))) = bi
	if bi == 0 {
		goto a
	}
	n = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eM
	j0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	eP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	bj = Fn8390(m, b+400, b+656, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218]))) = bj
	if bj == 0 {
		goto a
	}
	O = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eR
	j1 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[86])))
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[220])))
	bk = Fn8390(m, b+392, b+656, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[221]))) = bk
	if bk == 0 {
		goto a
	}
	aq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eV
	j2 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j2
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[118])))
	eY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[119])))
	bl = Fn8390(m, b+384, b+656, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[223]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eZ
	j3 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j3
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[86])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	bm = Fn8390(m, b+376, b+656, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[225]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e3
	j4 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j4
	e4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	e5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	e6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	bn = Fn8390(m, b+368, b+656, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e7
	j5 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j5
	e8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[86])))
	e9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[148])))
	fa = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
	bo = Fn8390(m, b+360, b+656, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[229]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fb
	j6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j6
	fc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[86])))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[152])))
	fe = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	bp = Fn8390(m, b+352, b+656, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[231]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ff
	j7 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j7
	fg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[86])))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[233])))
	fi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[234])))
	bq = Fn8390(m, b+344, b+656, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[235]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fj
	j8 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j8
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[159])))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[160])))
	br = Fn8390(m, b+336, b+656, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[237]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fn
	j9 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j9
	fo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[86])))
	fp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[155])))
	fq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
	bs = Fn8390(m, b+328, b+656, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[240]))) = bs
	if bs == 0 {
		goto a
	}
	ay = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fr
	ka = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ka
	fs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
	ft = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[163])))
	fu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[164])))
	bt = Fn8390(m, b+320, b+656, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242]))) = bt
	if bt == 0 {
		goto a
	}
	az = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	kb = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kb
	fw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[86])))
	fx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[167])))
	fy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[168])))
	bu = Fn8390(m, b+312, b+656, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[244]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fA
	kc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kc
	fB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	bv = Fn8390(m, b+304, b+656, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[246]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fF
	kd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kd
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[177])))
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[178])))
	bw = Fn8390(m, b+296, b+656, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[248]))) = bw
	if bw == 0 {
		goto a
	}
	aA = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fJ
	ke = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ke
	fK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[86])))
	fL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	fM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[194])))
	bx = Fn8390(m, b+288, b+656, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250]))) = bx
	if bx == 0 {
		goto a
	}
	aB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fN
	kf = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kf
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[86])))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[197])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198])))
	by = Fn8390(m, b+280, b+656, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[252]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = f0
	kg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kg
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	bz = Fn8390(m, b+272, b+656, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255]))) = bz
	if bz == 0 {
		goto a
	}
	e = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gd
	kh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kh
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	bA = Fn8390(m, b+264, b+656, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258]))) = bA
	if bA == 0 {
		goto a
	}
	f = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gr
	ki = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ki
	gs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	bB = Fn8390(m, b+256, b+656, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261]))) = bB
	if bB == 0 {
		goto a
	}
	z = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gx
	kj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kj
	gy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86])))
	gz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	bC = Fn8390(m, b+248, b+656, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263]))) = bC
	if bC == 0 {
		goto a
	}
	o = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bD
	kk = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kk
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	bE = Fn8390(m, b+240, b+656, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266]))) = bE
	if bE == 0 {
		goto a
	}
	p = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gK
	kl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kl
	gL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	gM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	gN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	bF = Fn8390(m, b+232, b+656, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268]))) = bF
	if bF == 0 {
		goto a
	}
	aC = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gO
	km = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = km
	gP = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[86])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[270])))
	gR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[271])))
	bG = Fn8390(m, b+224, b+656, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[272]))) = bG
	if bG == 0 {
		goto a
	}
	aD = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gS
	kn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kn
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[86])))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[129])))
	gV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[274])))
	bH = Fn8390(m, b+216, b+656, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[275]))) = bH
	if bH == 0 {
		goto a
	}
	aE = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gW
	ko = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ko
	gX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	gY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[129])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[274])))
	bI = Fn8390(m, b+208, b+656, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[277]))) = bI
	if bI == 0 {
		goto a
	}
	aF = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g0
	kp = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kp
	g1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[86])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[129])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[274])))
	bJ = Fn8390(m, b+200, b+656, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[279]))) = bJ
	if bJ == 0 {
		goto a
	}
	aG = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g4
	kq = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kq
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[86])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[129])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[274])))
	bK = Fn8390(m, b+192, b+656, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[281]))) = bK
	if bK == 0 {
		goto a
	}
	aH = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g8
	kr = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kr
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[86])))
	ha = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[284])))
	hb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[285])))
	bL = Fn8390(m, b+184, b+656, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[286]))) = bL
	if bL == 0 {
		goto a
	}
	A = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = he
	ks = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ks
	hf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	hg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	hh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[290])))
	bM = Fn8390(m, b+176, b+656, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[291]))) = bM
	if bM == 0 {
		goto a
	}
	q = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hl
	kt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kt
	hm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	hn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	ho = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	bN = Fn8390(m, b+168, b+656, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295]))) = bN
	if bN == 0 {
		goto a
	}
	R = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hq
	ku = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ku
	hr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[298])))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[299])))
	bO = Fn8390(m, b+160, b+656, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[300]))) = bO
	if bO == 0 {
		goto a
	}
	B = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hw
	kv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kv
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[304])))
	bP = Fn8390(m, b+152, b+656, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[305]))) = bP
	if bP == 0 {
		goto a
	}
	S = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hB
	kw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kw
	hC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	hD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[177])))
	hE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[307])))
	bQ = Fn8390(m, b+144, b+656, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[308]))) = bQ
	if bQ == 0 {
		goto a
	}
	r = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hI
	kx = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kx
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	hK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	hL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[310])))
	bR = Fn8390(m, b+136, b+656, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[311]))) = bR
	if bR == 0 {
		goto a
	}
	C = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hO
	ky = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ky
	hP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	hR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	bS = Fn8390(m, b+128, b+656, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[314]))) = bS
	if bS == 0 {
		goto a
	}
	s = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hV
	kz = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kz
	hW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	hX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	hY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316])))
	bT = Fn8390(m, b+120, b+656, hW, hX, hY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[317]))) = bT
	if bT == 0 {
		goto a
	}
	aI = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hZ
	kA = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	h0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[86])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[163])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[319])))
	bU = Fn8390(m, b+112, b+656, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[320]))) = bU
	if bU == 0 {
		goto a
	}
	T = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h4
	kB = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kB
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86])))
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[322])))
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[323])))
	bV = Fn8390(m, b+104, b+656, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[324]))) = bV
	if bV == 0 {
		goto a
	}
	t = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ib
	kC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	ic = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[86])))
	id = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	ie = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	bW = Fn8390(m, b+96, b+656, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[327]))) = bW
	if bW == 0 {
		goto a
	}
	D = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ii
	kD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kD
	ij = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	ik = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	il = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[329])))
	bX = Fn8390(m, b+88, b+656, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[330]))) = bX
	if bX == 0 {
		goto a
	}
	U = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = im
	in = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = in
	kE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kE
	io = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[86])))
	ip = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[298])))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[332])))
	bY = Fn8390(m, b+80, b+656, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[333]))) = bY
	if bY == 0 {
		goto a
	}
	V = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = is
	kF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kF
	it = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[86])))
	iu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[322])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[335])))
	bZ = Fn8390(m, b+72, b+656, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[336]))) = bZ
	if bZ == 0 {
		goto a
	}
	u = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iz
	kG = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kG
	iA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	iB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	iC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326])))
	b0 = Fn8390(m, b+64, b+656, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338]))) = b0
	if b0 == 0 {
		goto a
	}
	E = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iF
	kH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kH
	iG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[329])))
	b1 = Fn8390(m, b+56, b+656, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[340]))) = b1
	if b1 == 0 {
		goto a
	}
	W = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iK
	kI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kI
	iL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	iM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[298])))
	iN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[342])))
	b2 = Fn8390(m, b+48, b+656, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[343]))) = b2
	if b2 == 0 {
		goto a
	}
	X = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iP
	kJ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kJ
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[322])))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[345])))
	b3 = Fn8390(m, b+40, b+656, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[346]))) = b3
	if b3 == 0 {
		goto a
	}
	v = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iW
	kK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kK
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86])))
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[326])))
	b4 = Fn8390(m, b+32, b+656, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[348]))) = b4
	if b4 == 0 {
		goto a
	}
	F = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = i2
	kL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kL
	i3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	i4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	i5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329])))
	b5 = Fn8390(m, b+24, b+656, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[350]))) = b5
	if b5 == 0 {
		goto a
	}
	Y = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i7
	kM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kM
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[298])))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[342])))
	b6 = Fn8390(m, b+16, b+656, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[352]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = je
	kN = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	jf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	jg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[358])))
	jh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359])))
	b7 = Fn8390(m, b+8, b+656, jf, jg, jh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[360]))) = b7
	if b7 == 0 {
		goto a
	}
	h = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[366])))
	kO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kO
	b8 = Fn8390(m, b, b+656, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368]))) = b8
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		aJ = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	aK = 0
	if ca == aK {
		cd = aK
		goto c
	}
	aJ = aK
b:
	m.G0 = b + 704
	return aJ
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = cd
	goto b
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		aJ = aM
		goto b
	}
	aL = -1
	cc = cb + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		aJ = aL
		goto b
	}
	cd = aL
	goto c
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, gt, b, bJ, bK, bL, cD, bM, cE, bN, cF, bO, cG, bP, cH, gu int32
	var gv, cI, gw, cJ, gx, cK, af, gy, bQ, gz, bR, gA, bS, gB, a0, cL int32
	var bT, bU, cM, bV, cN, bW, cO, bX, cP, gC, cQ, gD, cR, ar, gE, cS int32
	var cT, gF, gG, gH, L, cU, gI, gJ, c, f, gK, bY, gL, as, cV, cW int32
	var gM, gN, gO, cX, bZ, cY, y, gP, gQ, a1, b0, cZ, c0, c1, c2, at int32
	var c3, ag, c4, gR, gS, i, c5, c6, c7, c8, c9, gT, b1, gU, au, da int32
	var db, gV, gW, gX, dc, p, gY, gZ, b2, b3, dd, de, df, dg, av, ah int32
	var dh, di, g0, g1, g2, dj, dk, dl, dm, l, aw, g3, dn, g4, do, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, dp, hh, ax, dq, hi int32
	var hj, dr, hk, b4, b5, ay, hl, d, b6, ds, q, az, hm, hn, dt, ho int32
	var hp, hq, hr, b7, hs, ht, du, hu, r, hv, hw, hx, hy, hz, a2, dv int32
	var dw, hA, dx, hB, dy, hC, hD, a3, b8, dz, dA, dB, dC, aA, a4, b9 int32
	var hE, hF, hG, dD, hH, ca, hI, hJ, dE, hK, s, hL, hM, hN, hO, hP int32
	var a5, dF, dG, hQ, dH, hR, hS, hT, hU, hV, hW, dI, hX, dJ, hY, hZ int32
	var h0, h1, h2, dK, h3, dL, h4, h5, h6, h7, h8, t, h9, ia, ib, ic int32
	var id, a6, dM, dN, cb, cc, z, dO, ie, ig, ih, A, ii, aB, ai, aj int32
	var dP, ij, aC, ik, il, cd, im, in, io, dQ, u, ip, iq, ir, is, it int32
	var ce, dR, dS, dT, iu, aD, dU, dV, dW, iv, iw, ix, cf, a7, dX, iy int32
	var iz, dY, dZ, d0, iA, iB, iC, iD, iE, iF, d1, d2, d3, d4, iG, j int32
	var d5, iH, iI, d6, iJ, aE, cg, d7, d8, d9, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, ak, N, ea, eb, ec, ed, iS, aF, iT, iU, ch, iV, iW, iX int32
	var iY, ee, v, iZ, i0, i1, i2, i3, ci, ef, eg, eh, ei, ej, i4, cj int32
	var i5, aG, ek, el, i6, i7, i8, em, O, al, en, eo, ep, eq, i9, ck int32
	var ja, aH, er, es, jb, jc, jd, et, P, a8, eu, ev, ew, ex, ey, ez int32
	var je, jf, a9, eA, eB, cl, g, eC, jg, cm, jh, aI, eD, eE, ji, jj int32
	var jk, cn, co, eF, B, jl, jm, ba, cp, eG, eH, eI, eJ, eK, am, aJ int32
	var eL, e, eM, eN, eO, eP, bb, aK, eQ, jn, jo, eR, eS, aL, eT, jp int32
	var cq, bc, eU, jq, eV, cr, eW, eX, aM, jr, js, jt, ju, cs, eY, eZ int32
	var jv, jw, jx, aN, e0, bd, e1, ct, e2, e3, cu, e4, e5, aO, aP, aQ int32
	var e6, e7, h, e8, e9, jy, be, aR, jz, fa, jA, an, jB, aS, jC, jD int32
	var fb, fc, fd, fe, ff, fg, Q, R, S, fh, fi, jE, cv, jF, aT, fj int32
	var fk, jG, jH, jI, fl, w, jJ, jK, cw, cx, fm, fn, fo, fp, fq, ao int32
	var aU, fr, fs, ft, fu, fv, fw, fx, cy, cz, bf, fy, fz, jL, jM, jN int32
	var jO, jP, C, fA, T, U, V, cA, fB, fC, D, E, bg, aV, W, bh int32
	var bi, bj, bk, ap, bl, fD, fE, fF, fG, bm, fH, fI, X, n, F, o int32
	var x, G, H, I, J, Y, K, bn, fJ, fK, fL, fM, fN, fO, fP, cB int32
	var bo, bp, bq, br, bs, bt, bu, bv, fQ, fR, Z, k, aa, ab, ac, ad int32
	var ae, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bw, f2, f3, bx, f4 int32
	var f5, by, f6, f7, bz, f8, f9, bA, ga, gb, bB, bC, jQ, jR, jS, bD int32
	var gc, gd, bE, ge, gf, bF, gg, gh, bG, gi, gj, bH, gk, gl, gm, aW int32
	var aX int32
	var gn, jT, jU, jV, jW, jX, gp, gq, gr, gs int64
	var jY, jZ, j0, j1, j2, aq, cC, j3, j4, aY, aZ, j5 float64
	_, _, _, _, _, _ = gE, gH, ju, jx, jP, jS
	bI = 0
	gn = 0
	gt = m.G0
	b = gt - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gn
	bJ = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jV
	if l3 == bI {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto w
	}
	if bK == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 50732
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 27185
	gE = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aZ
	}
	cS = ar + 6388
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 4 {
		goto a1
	}
	cT = 5
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	gF = m.G10
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, ar+122245, b)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bE == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
x:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
y:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bG == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bH == 0 {
		goto A
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gk {
		goto A
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gl
	if gl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
A:
	gm = m.G1
	Fn9512(m, gm+50714, 321, gm+2533)
	a = m.M
	aW = 0
	aX = b
l:
	m.G0 = aX + 176
	return aW
w:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bD == 0 {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 50732
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 27185
	jQ = m.G10
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bC+122245, b+80)
	a = m.M
	goto w
d:
	cU = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[372])))
	bY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[373])))
	gL = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bY, gL)
	a = m.M
	if as == 0 {
		goto a3
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	y = as
a5:
	gP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gQ = m.G27
	if gP == gQ {
		goto a6
	}
	at = y
	c3 = b + 116
	ag = 0
	c4 = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gS
	i = Fn9505(m, at, c3, c4)
	a = m.M
	if ag == 0 {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i != 0 {
		goto a8
	}
	fH = 0
	fI = 325
a9:
	X = 0
	n = X
	F = X
	o = fH
	x = b
	G = X
	H = X
	I = X
	J = X
	Y = fI
	K = X
f:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if bn == 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fJ {
		goto C
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fK
	if fK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto D
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto E
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	fP = m.G1
	Fn9512(m, fP+50714, Y, fP+2533)
	a = m.M
	cB = 0
	if F == cB {
		Z = cB
		k = x
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto F
	}
	bo = cB
	bp = F
	bq = x
	br = G
	bs = H
	bt = I
	bu = J
	bv = K
ba:
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		Z = bo
		k = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		Z = bo
		k = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Z = bo
	k = bq
	aa = br
	ab = bs
	ac = bt
	ad = bu
	ae = bv
F:
	if ad == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if ae == 0 {
		goto I
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto I
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	if aa == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if bw == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
L:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bx == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if by == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bz == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if bA == 0 {
		aW = Z
		aX = k
		goto l
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ga {
		aW = Z
		aX = k
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb
	if gb != 0 {
		aW = Z
		aX = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aW = Z
	aX = k
	goto l
ac:
	switch l2 + -4 {
	case 0:
		bT = bI
		goto aj
	case 1:
		goto bb
	default:
		goto aY
	}
ad:
	gu = m.G1
	gv = Fn9645(m, l3, l1+l2<<2, b+112, b+144, l2, bK, gu+50732)
	a = m.M
	if gv < 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cI != 0 {
		af = cI
		goto bc
	}
	gw = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cJ {
		goto bd
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cJ + 1
bd:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	af = cK
bc:
	if 3 < uint32(l2) {
		L = af
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gy != 0 {
		goto be
	}
	bB = l2
	goto m
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	goto ad
af:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cG {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cG + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bO
	goto ae
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cF + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	goto af
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cE {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cE + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	goto ag
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	goto ah
be:
	bQ = l2 + 1
	if bQ == 4 {
		L = af
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b+144+bQ<<2)))
	if gz == 0 {
		bB = bQ
		goto m
	}
	bR = l2 + 2
	if bR == 4 {
		L = af
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+144+bR<<2)))
	if gA == 0 {
		bB = bR
		goto m
	}
	bS = l2 + 3
	if bS == 4 {
		L = af
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b+144+bS<<2)))
	if gB == 0 {
		bB = bS
		goto m
	}
	L = af
	goto d
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cP + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bX
	if bT != 0 {
		L = bT
		goto d
	}
	gC = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cQ {
		goto bo
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cQ + 1
bo:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	L = cR
	goto d
bb:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	bT = a0
	goto aj
aZ:
	cS = ar + 6849
	goto a0
a1:
	cT = 4
	goto a2
a3:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ak
	}
	gM = m.G13
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cW, gN)
	a = m.M
	if gO != 0 {
		goto bq
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	cY = cX
br:
	fH = cY
	fI = 325
	goto a9
ak:
	bZ = Fn9515(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	if bZ != 0 {
		y = bZ
		goto a5
	}
	cY = 0
	goto br
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cZ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cZ + 1
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	at = a1
	c3 = b + 112
	ag = b0
	c4 = 3
	goto a7
a8:
	c9 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[372])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[373])))
	gU = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gT, b1, gU)
	a = m.M
	if au == 0 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		p = au
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = da + 1
	p = au
am:
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gZ = m.G27
	if gY == gZ {
		goto bv
	}
	av = p
	ah = 0
	dh = b + 116
	di = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = Fn9505(m, av, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g2
	if ah == 0 {
		goto P
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	l = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g3 = m.G25
	if aw != g3 {
		goto bx
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		d = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dn + 1
	d = f
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		q = b6
		goto by
	}
	ds = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	q = ds
by:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G25
	if az != hm {
		goto bz
	}
	hn = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ho = m.G25
	if dt != ho {
		goto bA
	}
	hp = m.G5
	j3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j4 = *(*float64)(unsafe.Add(a, uint32(hp)+8))
	if base.F64_ne(j3, j4) != 0 {
		goto a
	}
	aB = q
n:
	ai = aB
	aj = c
o:
	if 1073741823 < ai {
		goto ao
	}
	dP = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
bB:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G24
	ix = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[375])))
	if iv != iw {
		goto bC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7&1 == 0 {
		goto bD
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		dY = cf
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dX + 1
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[375])))
	dY = iz
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	aE = d
	cg = a7
	d7 = dY
bF:
	if cg&-8 != 8 {
		goto bG
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cg&3 != 0 {
		goto bH
	}
	d9 = d8
bI:
	iK = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(d9), float64(360)))
	a = m.M
	ak = aE
	N = iK
S:
	if N == 0 {
		goto ap
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		g = N
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed == 0 {
		cl = N
		goto T
	}
	g = N
g:
	eC = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[372])))
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[376])))
	jh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cm, jh)
	a = m.M
	if aI == 0 {
		goto bJ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	B = aI
bL:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jm = m.G27
	if jl == jm {
		goto bM
	}
	eK = b + 112 | 4
	am = 0
	aJ = B
	eL = -2147483645
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	e = Fn9505(m, aJ, eK, eL)
	a = m.M
	if am == 0 {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ar:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bb
	aK = 336
	if e != 0 {
		goto bO
	}
	T = 0
	U = bb
	V = aK
h:
	cA = 0
	n = T
	F = i
	o = U
	x = b
	G = cA
	H = g
	I = cA
	J = l
	Y = V
	K = cA
	goto f
p:
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	if W == 0 {
		goto V
	}
	fF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fF {
		goto V
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	if fG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	bm = 0
	n = bm
	F = bl
	o = bh
	x = b
	G = bm
	H = bi
	I = bm
	J = bj
	Y = bk
	K = bm
	goto f
Q:
	aV = 0
	W = aV
	bh = aV
	bi = aV
	bj = aV
	bk = 325
	ap = i
	bl = aV
	goto p
bu:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bP
	}
	gV = m.G13
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, db, gW)
	a = m.M
	if gX == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dc = Fn9515(m, b1)
	a = m.M
	if dc == 0 {
		goto Q
	}
	p = dc
	goto am
bv:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dd {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dd + 1
bQ:
	de = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < de {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = de + 1
bR:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	av = b2
	ah = b3
	dh = b + 112
	di = 3
	goto bw
bx:
	g4 = m.G24
	if aw != g4 {
		goto bS
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(do) {
		goto bT
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = base.F64_convert_i32_s(g5 * (1 - do&3))
au:
	hh = m.Env.PyFloat_FromDouble(m, cC)
	a = m.M
	ax = hh
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	dq = 327
	if ax != 0 {
		goto bV
	}
	b4 = 0
	b5 = dq
av:
	ay = 0
	n = ay
	F = i
	o = b4
	x = b
	G = ay
	H = ay
	I = ay
	J = l
	Y = b5
	K = ay
	goto f
bW:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d = hl
	goto R
j:
	if base.F64_ne(aq, float64(-1)) != 0 {
		cC = aq
		goto au
	}
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		cC = float64(-1)
		goto au
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	b4 = dp
	b5 = 327
	goto av
bT:
	j2 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	aq = j2
	goto j
bS:
	g6 = m.G26
	if aw != g6 {
		goto bX
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g7&64 == 0 {
		goto bY
	}
	g8 = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+112)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jY = Fn9697(m, f, g8, g9)
	a = m.M
	aq = jY
	goto j
bX:
	ha = m.G30
	if aw != ha {
		goto bZ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j0 = Fn9697(m, f, f+16, hb)
	a = m.M
	aq = j0
	goto j
bY:
	jZ = Fn9698(m, f)
	a = m.M
	aq = jZ
	goto j
bZ:
	hc = m.G31
	if aw == hc {
		hd = *(*int32)(unsafe.Add(a, uint32(f)+20))
		he = *(*int32)(unsafe.Add(a, uint32(f)+8))
		j1 = Fn9697(m, f, hd, he)
		a = m.M
		aq = j1
		goto j
	}
	hf = m.Env.PyNumber_Float(m, f)
	a = m.M
	ax = hf
	goto bU
bV:
	hi = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hj = m.G25
	if hi == hj {
		d = ax
		goto R
	}
	dr = 0
	hk = Fn9703(m, b+172)
	a = m.M
	if dr <= hk {
		goto bW
	}
	b4 = dr
	b5 = dq
	goto av
b:
	bg = 0
	n = bg
	F = i
	o = D
	x = b
	G = bg
	H = d
	I = bg
	J = l
	Y = E
	K = bg
	goto f
W:
	D = 0
	E = 328
	goto b
aw:
	D = 0
	E = fC
	goto b
ap:
	D = 0
	E = 329
	goto b
q:
	D = 0
	E = 331
	goto b
ax:
	W = en
	bh = 0
	bi = d
	bj = l
	bk = 331
	ap = fB
	bl = i
	goto p
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = cl
	goto g
b0:
	iS = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[377])))
	iT = m.G5
	if aF != iT {
		goto b1
	}
	iU = m.G5
	if c != iU {
		goto r
	}
X:
	ej = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[372])))
	cj = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[378])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cj, i5)
	a = m.M
	if aG == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ek {
		O = aG
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek + 1
	O = aG
ay:
	al = m.Env.PyNumber_Remainder(m, d, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	en = 0
	if al == en {
		fB = O
		goto ax
	}
	eo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eo {
		goto az
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ep
	if ep != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	eq = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[372])))
	ck = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[378])))
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, i9, ck, ja)
	a = m.M
	if aH == 0 {
		goto b3
	}
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		P = aH
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = er + 1
	P = aH
aA:
	a8 = m.Env.PyNumber_TrueDivide(m, al, P)
	a = m.M
	if a8 == 0 {
		fB = P
		goto ax
	}
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		g = a8
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez == 0 {
		cl = a8
		goto T
	}
	g = a8
	goto g
a:
	ij = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[379])))
	ik = m.G5
	if aC != ik {
		goto b4
	}
	il = m.G5
	if c != il {
		goto s
	}
	aD = 1
t:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	if aD == dW {
		goto b0
	}
	goto bB
c:
	if A == 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = ii
	goto n
b5:
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	A = base.B2i32(ig-ih == 0)
	goto c
e:
	dO = 0
	if dO <= z {
		A = z
		goto c
	}
	D = dO
	E = 328
	goto b
Y:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	z = cc
	goto e
i:
	h8 = m.G5
	t = m.Env.PyObject_RichCompare(m, c, h8, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	h9 = m.G22
	if t == h9 {
		goto aE
	}
	ia = m.G21
	if t == ia {
		goto aE
	}
	ib = m.G5
	if t != ib {
		goto b6
	}
aE:
	ic = m.G22
	a6 = base.B2i32(t == ic)
b7:
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		z = a6
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		z = a6
		goto e
	}
	cb = t
	cc = a6
	goto Y
bz:
	hA = m.G24
	if az != hA {
		goto b8
	}
	dx = m.G5
	if c == dx {
		ai = q
		aj = dx
		goto o
	}
	hB = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = m.G24
	if dy != hC {
		goto b9
	}
	hD = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if a3 != b8 {
		goto ca
	}
	aA = int32(uint32(a3) >> 3)
cb:
	if aA == 0 {
		aB = q
		goto n
	}
	if aA == 1 {
		goto b5
	}
	a4 = aA<<2 + 8
	b9 = aA
cc:
	hE = m.G5
	hF = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hE+a4)))
	dD = hF - hG
	if uint32(b9) < 2 {
		goto cd
	}
	if dD == 0 {
		a4 = a4 + -4
		b9 = b9 + -1
		goto cc
	}
cd:
	A = base.B2i32(dD == 0)
	goto c
bA:
	hq = m.G24
	if dt != hq {
		goto i
	}
	hr = m.G5
	aY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	if 15 < uint32(b7) {
		goto ce
	}
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	if base.F64_ne(aY, base.F64_convert_i32_s(ht*(1-b7&3))) != 0 {
		goto a
	}
	aB = q
	goto n
ce:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aY)<<1) {
		goto a
	}
	du = b7 & 3
	if base.F64_ge(aY, float64(0)) == 0 {
		goto cf
	}
	if 1 < uint32(du) {
		goto a
	}
	if base.F64_lt(aY, float64(1.073741824e+09)) != 0 {
		goto a
	}
cg:
	hu = m.G5
	r = m.Env.PyObject_RichCompare(m, c, hu, int32(2))
	a = m.M
	if r == 0 {
		goto W
	}
	hv = m.G22
	if r == hv {
		goto aF
	}
	hw = m.G21
	if r == hw {
		goto aF
	}
	hx = m.G5
	if r != hx {
		goto ch
	}
aF:
	hy = m.G22
	a2 = base.B2i32(r == hy)
ci:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		z = a2
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw == 0 {
		cb = r
		cc = a2
		goto Y
	}
	z = a2
	goto e
cf:
	if du == 0 {
		goto a
	}
	if base.F64_gt(aY, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cg
ch:
	hz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a2 = hz
	goto ci
b8:
	hQ = m.G26
	if az != hQ {
		goto cj
	}
	dH = m.G5
	if c == dH {
		ai = q
		aj = dH
		goto o
	}
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	hT = m.G26
	if hS != hT {
		goto i
	}
	hU = m.G5
	hV = m.Env.PyUnicode_Equal(m, c, hU)
	a = m.M
	A = base.B2i32(hV != 0)
	goto c
b9:
	hH = m.G25
	if dy != hH {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hI = m.G5
	aZ = *(*float64)(unsafe.Add(a, uint32(hI)+8))
	if 15 < uint32(ca) {
		goto ck
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(aZ, base.F64_convert_i32_s(hJ*(1-ca&3))) != 0 {
		aB = q
		goto n
	}
	goto a
ca:
	dz = 3
	dA = a3 & dz
	if dA != b8&dz {
		goto a
	}
	dB = 3
	dC = int32(uint32(a3) >> (uint(dB) % 32))
	if base.B2i32(dC-int32(uint32(b8)>>(uint(dB)%32)) != 0)&base.B2i32(dA != 1) != 0 {
		goto a
	}
	aA = dC
	goto cb
ck:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aZ)<<1) {
		goto a
	}
	dE = ca & 3
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto cl
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(aZ, float64(1.073741824e+09)) != 0 {
		goto a
	}
cm:
	hK = m.G5
	s = m.Env.PyObject_RichCompare(m, c, hK, int32(2))
	a = m.M
	if s == 0 {
		goto W
	}
	hL = m.G22
	if s == hL {
		goto aG
	}
	hM = m.G21
	if s == hM {
		goto aG
	}
	hN = m.G5
	if s != hN {
		goto cn
	}
aG:
	hO = m.G22
	a5 = base.B2i32(s == hO)
co:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		z = a5
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG == 0 {
		cb = s
		cc = a5
		goto Y
	}
	z = a5
	goto e
cl:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(aZ, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cm
cn:
	hP = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a5 = hP
	goto co
cj:
	hW = m.G30
	if az != hW {
		goto cp
	}
	dI = m.G5
	if c == dI {
		ai = q
		aj = dI
		goto o
	}
	hX = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	hY = m.G30
	if dJ != hY {
		goto cq
	}
	hZ = Fn9704(m, c)
	a = m.M
	A = hZ
	goto c
cp:
	h2 = m.G31
	if az != h2 {
		goto i
	}
	dK = m.G5
	if c == dK {
		ai = q
		aj = dK
		goto o
	}
	h3 = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	h4 = m.G31
	if dL != h4 {
		goto cr
	}
	h5 = Fn9706(m, c)
	a = m.M
	A = h5
	goto c
cq:
	h0 = m.G31
	if dJ != h0 {
		goto i
	}
	h1 = Fn9705(m, c)
	a = m.M
	A = h1
	goto c
cr:
	h6 = m.G30
	if dL != h6 {
		goto i
	}
	h7 = Fn9707(m, c)
	a = m.M
	A = h7
	goto c
b6:
	id = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a6 = id
	goto b7
cs:
	iu = m.Env.PyUnicode_Equal(m, c, aC)
	a = m.M
	aD = base.B2i32(iu != 0)
	goto t
s:
	dQ = 328
	u = m.Env.PyObject_RichCompare(m, c, aC, int32(2))
	a = m.M
	if u == 0 {
		fC = dQ
		goto aw
	}
	ip = m.G22
	if u == ip {
		goto aH
	}
	iq = m.G21
	if u == iq {
		goto aH
	}
	ir = m.G5
	if u != ir {
		goto ct
	}
aH:
	is = m.G22
	ce = base.B2i32(u == is)
cu:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto aI
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	dT = 0
	if dT <= ce {
		aD = ce
		goto t
	}
	D = dT
	E = dQ
	goto b
b4:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = m.G25
	if cd == im {
		goto s
	}
	in = m.G24
	if cd != in {
		goto cv
	}
	if c != aC {
		goto s
	}
	aD = 1
	goto t
cv:
	io = m.G26
	if cd != io {
		goto s
	}
	if c != aC {
		goto cs
	}
	aD = 1
	goto t
ct:
	it = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ce = it
	goto cu
cw:
	iP = m.G25
	if d5 != iP {
		goto cx
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_div(j5, float64(360)))
	a = m.M
	ak = j
	N = iQ
	goto S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	if j == 0 {
		goto ap
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iH = m.G24
	iI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[375])))
	if d5 != iH {
		goto cw
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = j
	cg = iJ
	d7 = d6
	goto bF
cy:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dZ != 0 {
		goto cz
	}
	d2 = d1
cA:
	d3 = 360
	d4 = base.I32_rem_s(d2, d3)
	iG = m.Env.PyLong_FromLong(m, d4>>31&d3+d4)
	a = m.M
	j = iG
	goto u
bC:
	iF = m.Env.PyNumber_Remainder(m, d, cf)
	a = m.M
	j = iF
	goto u
bD:
	dZ = a7 & 2
	d0 = int32(uint32(a7) >> 3)
	if d0 == 1 {
		goto cy
	}
	if d0 != 2 {
		goto cB
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	gp = jW<<30 | jX
	if dZ != 0 {
		goto cC
	}
	gq = gp
cD:
	gr = 360
	gs = base.I64_rem_s(gq, gr)
	iA = m.Env.PyLong_FromLongLong(m, gs>>63&gr+gs)
	a = m.M
	j = iA
	goto u
cB:
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+48))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	iE = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, d, cf)
	a = m.M
	j = iE
	goto u
cC:
	gq = 0 - gp
	goto cD
cz:
	d2 = 0 - d1
	goto cA
bG:
	iL = m.G24
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+48))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+120))
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, aE, d7)
	a = m.M
	ak = aE
	N = iO
	goto S
bH:
	d9 = 0 - d8
	goto bI
cx:
	iR = m.Env.PyNumber_TrueDivide(m, j, d6)
	a = m.M
	ak = j
	N = iR
	goto S
cE:
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[380])))
	a9 = Fn9708(m, d, jf, 1)
	a = m.M
	if a9 != 0 {
		goto cF
	}
	D = 0
	E = 334
	goto b
aJ:
	if ei == 0 {
		goto cE
	}
	goto X
r:
	ee = 330
	v = m.Env.PyObject_RichCompare(m, c, aF, int32(2))
	a = m.M
	if v == 0 {
		fC = ee
		goto aw
	}
	iZ = m.G22
	if v == iZ {
		goto aK
	}
	i0 = m.G21
	if v == i0 {
		goto aK
	}
	i1 = m.G5
	if v != i1 {
		goto cG
	}
aK:
	i2 = m.G22
	ci = base.B2i32(v == i2)
cH:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto aL
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eh = 0
	if ci < eh {
		D = eh
		E = ee
		goto b
	}
	ei = ci
	goto aJ
b1:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = m.G25
	if ch == iV {
		goto r
	}
	iW = m.G24
	if ch != iW {
		goto cI
	}
	if c == aF {
		goto X
	}
	goto r
cI:
	iX = m.G26
	if ch != iX {
		goto r
	}
	if c == aF {
		goto X
	}
	iY = m.Env.PyUnicode_Equal(m, c, aF)
	a = m.M
	ei = base.B2i32(iY != 0)
	goto aJ
cG:
	i3 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ci = i3
	goto cH
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cJ
	}
	i6 = m.G13
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, el, i7)
	a = m.M
	if i8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	em = Fn9515(m, cj)
	a = m.M
	if em == 0 {
		goto q
	}
	O = em
	goto ay
b3:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cK
	}
	jb = m.G13
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	et = Fn9515(m, ck)
	a = m.M
	if et == 0 {
		goto q
	}
	P = et
	goto aA
cF:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		g = a9
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		g = a9
		goto g
	}
	cl = a9
	goto T
bJ:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aM
	}
	ji = m.G13
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eE, jj)
	a = m.M
	if jk != 0 {
		goto cL
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cn
	T = cn
	U = cn
	V = 336
	goto h
aM:
	co = Fn9515(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	if co != 0 {
		B = co
		goto bL
	}
	eF = 0
	T = eF
	U = eF
	V = 336
	goto h
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bM:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eG + 1
cM:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eH + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aN:
	eK = b + 112
	am = cp
	aJ = ba
	eL = 4
	goto bN
bO:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jn = m.G29
	if eQ == jn {
		goto cO
	}
	jo = m.G28
	if eQ != jo {
		goto cP
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 3 {
		aM = eR
		goto aO
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		cq = eS
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT + 1
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cq = jp
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	bc = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		eV = cq
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU + 1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eV = jq
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eW <= 1073741823 {
		e3 = eW
		cu = cr
		e4 = aL
		e5 = bc
		goto aP
	}
	aO = cr
	aP = aL
	aQ = bc
aQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		Q = aO
		R = aP
		S = aQ
		goto v
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		fd = e
		fe = aO
		ff = aP
		fg = aQ
		goto aR
	}
	Q = aO
	R = aP
	S = aQ
v:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fh
	fi = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[372])))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[381])))
	jF = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cv, jF)
	a = m.M
	if aT == fh {
		goto cS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fj {
		w = aT
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj + 1
	w = aT
aS:
	jJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jK = m.G27
	if jJ == jK {
		goto cT
	}
	fq = b + 112 | 4
	ao = 0
	aU = w
	fr = -2147483644
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	fs = Fn9505(m, aU, fq, fr)
	a = m.M
	if ao == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ft {
		goto Z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fu
	if fu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		goto aT
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	if fs == 0 {
		goto aa
	}
	bo = fs
	bp = i
	bq = b
	br = S
	bs = g
	bt = Q
	bu = l
	bv = R
	goto ba
ab:
	fy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fy {
		goto aU
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	jL = Fn9522(m)
	a = m.M
	if jL != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	jM = m.G1
	jN = m.G17
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+52540, b+64)
	a = m.M
cV:
	C = 0
	fA = 336
	if bf == C {
		n = C
		F = i
		o = C
		x = b
		G = C
		H = g
		I = C
		J = l
		Y = fA
		K = C
		goto f
	}
	W = C
	bh = C
	bi = g
	bj = l
	bk = fA
	ap = bf
	bl = i
	goto p
aR:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	Q = fe
	R = ff
	S = fg
	goto v
cP:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h == 0 {
		T = e
		U = bb
		V = aK
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aV
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	jy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(jy)+112))
	aR = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jz = m.G1
	if aR != 0 {
		goto cW
	}
	fa = 0
	cy = jz + 27185
	cz = fa
	bf = fa
	goto ab
aP:
	*(*int32)(unsafe.Add(a, uint32(cu))) = e3 + 1
	aO = cu
	aP = e4
	aQ = e5
	goto aQ
cX:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e0 + 1
cY:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = e1 + 1
cZ:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741824 <= e2 {
		aO = ct
		aP = aN
		aQ = bd
		goto aQ
	}
	e3 = e2
	cu = ct
	e4 = aN
	e5 = bd
	goto aP
aO:
	if aM < 4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	jr = m.G1
	js = m.G17
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, jr+122329, b+32)
	a = m.M
	T = e
	U = bb
	V = aK
	goto h
cO:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eX == 3 {
		goto cX
	}
	aM = eX
	goto aO
c0:
	cs = 0
	if aM < cs {
		T = e
		U = cs
		V = aK
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	eY = m.G1
	if aM == 1 {
		goto c1
	}
	eZ = 27185
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eY + eZ
	jv = m.G17
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, eY+52540, b+48)
	a = m.M
	T = e
	U = cs
	V = aK
	goto h
c1:
	eZ = 122704
	goto c2
cW:
	jA = m.G1
	an = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if an == 0 {
		cy = jA + 122704
		cz = 1
		bf = 0
		goto ab
	}
	jB = m.G1
	aS = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS == 0 {
		cy = jB + 27185
		cz = 2
		bf = an
		goto ab
	}
	jC = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	jD = Fn9669(m, jC, 3)
	a = m.M
	if !(0 <= jD) {
		W = aS
		bh = h
		bi = g
		bj = l
		bk = 336
		ap = an
		bl = i
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		Q = aS
		R = aR
		S = an
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		Q = aS
		R = aR
		S = an
		goto v
	}
	fd = h
	fe = aS
	ff = aR
	fg = an
	goto aR
aa:
	fx = 0
	n = fx
	F = i
	o = fx
	x = b
	G = S
	H = g
	I = Q
	J = l
	Y = 337
	K = R
	goto f
cS:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto c3
	}
	jG = m.G13
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, fk, jH)
	a = m.M
	if jI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fl = Fn9515(m, cv)
	a = m.M
	if fl == 0 {
		goto aa
	}
	w = fl
	goto aS
cT:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fm {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fm + 1
c4:
	fn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fn {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fn + 1
c5:
	fo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fo {
		goto aW
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fp
	if fp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	fq = b + 112
	ao = cx
	aU = cw
	fr = 5
	goto cU
}
func Fn9973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gR, b, bz, gS, aZ, cv, bA, cw, bB, cx, bC, cy, bD, cz, bE, gT int32
	var gU, bF, cA, bG, cB, bH, cC, bI, cD, a0, gV, gW, gX, bJ, gY, gZ int32
	var cE, cF, bK, cG, bL, g0, cH, cI, bM, aa, ab, g1, g2, g3, g4, cJ int32
	var cK, g5, g6, bN, d, bO, cL, a1, cM, g7, cN, cO, ac, g8, g9, cP int32
	var cQ, cR, cS, cT, cU, c, cV, ha, cW, hb, cX, hc, hd, a2, bP, bQ int32
	var cY, he, bR, hf, aw, cZ, c0, hg, hh, hi, c1, A, hj, hk, a3, bS int32
	var c2, c3, c4, c5, c6, c7, ax, c8, hl, c9, hm, a4, da, db, bT, dc int32
	var dd, a5, I, p, de, df, hn, ho, hp, dg, dh, hq, hr, hs, di, dj int32
	var ht, hu, hv, dk, dl, hw, hx, hy, bU, ay, hz, hA, hB, hC, Q, az int32
	var hD, hE, a6, bV, dm, dn, do, dp, dq, ad, aA, dr, ds, bW, dt, du int32
	var dv, dw, dx, dy, dz, dA, aB, hF, hG, hH, dB, ae, hI, bX, R, hJ int32
	var dC, bY, dD, bZ, dE, hK, J, K, L, hL, dF, hM, dG, hN, hO, B int32
	var hP, dH, hQ, dI, hR, hS, b0, dJ, dK, b1, dL, dM, dN, dO, dP, dQ int32
	var aC, hT, hU, hV, b2, dR, hW, dS, hX, hY, b3, hZ, h0, dT, h1, h2 int32
	var dU, h3, h4, N, dV, h5, h6, aD, aE, dW, dX, b4, b5, dY, dZ, aF int32
	var S, a7, a8, h7, C, d0, d1, b6, d2, q, d3, d4, h8, h9, ia, d5 int32
	var d6, ib, ic, id, d7, d8, ie, ig, ih, d9, ea, ii, ij, ik, b7, aG int32
	var il, im, in, io, af, aH, ip, iq, ag, ah, eb, ec, b8, b9, ed, ee int32
	var aI, T, a9, ba, ef, aJ, eg, eh, ei, ej, bb, U, ek, ir, is, it int32
	var el, em, en, iu, iv, iw, ca, eo, ix, cb, iy, aK, ep, eq, iz, iA int32
	var iB, er, D, iC, iD, bc, cc, es, et, eu, ev, ew, ex, aL, ey, iE int32
	var ez, r, bd, eA, eB, cd, eC, eD, ce, cf, o, eE, eF, iF, iG, iH int32
	var eG, eH, iI, iJ, iK, eI, eJ, iL, iM, iN, eK, eL, iO, iP, iQ, eM int32
	var aM, iR, iS, iT, iU, V, aN, iV, iW, iX, be, cg, eN, eO, eP, eQ int32
	var eR, aO, ch, eS, eT, aP, eU, eV, eW, eX, eY, iY, iZ, i0, h, i int32
	var i1, i2, E, eZ, i3, i4, bf, ci, e0, e1, e2, e3, cj, aQ, e4, e5 int32
	var i5, i6, ai, e6, e7, ck, i7, i8, i9, e8, e9, fa, ja, jb, jc, jd int32
	var fb, je, jf, O, jg, jh, cl, cm, fc, fd, fe, ff, cn, aR, fg, fh int32
	var ji, fi, aj, fj, fk, aS, fl, jj, jk, jl, fm, fn, jm, jn, ak, fo int32
	var jo, jp, jq, fp, fq, co, jr, js, al, fr, cp, jt, ju, am, fs, ft int32
	var fu, jv, jw, jx, fv, fw, cq, jy, jz, aT, P, jA, jB, an, fx, fy int32
	var fz, jC, jD, jE, fA, fB, jF, fC, jG, fD, jH, jI, F, W, jJ, fE int32
	var jK, fF, jL, jM, G, fG, fH, jN, fI, jO, fJ, jP, jQ, s, fK, fL int32
	var jR, jS, jT, jU, fM, fN, fO, fP, fQ, fR, jV, fS, jW, fT, jX, jY int32
	var H, cr, jZ, fU, j0, fV, j1, j2, t, fW, fX, j3, j4, j5, j6, fY int32
	var fZ, f0, f1, f2, cs, f3, j7, j8, ao, j9, ka, kb, f4, f5, f6, f7 int32
	var f8, f, g, bg, f9, ga, gb, gc, gd, ge, gf, aU, ct, aV, X, Y int32
	var Z, ap, aq, ar, as, gg, u, v, w, x, y, z, bh, gh, gi, bi int32
	var bj, bk, bl, bm, bn, gj, gk, j, k, e, l, n, bo, gl, gm, bp int32
	var gn, gp, gq, gr, gs, aW, at, au, av, gt, gu, gv, gw, gx, gy, bq int32
	var gz, gA, br, gB, gC, bs, gD, gE, bt, gF, gG, aX, bu, kc, kd, ke int32
	var bv, gH, gI, bw, gJ, gK, bx, gL, gM, by, gN, gO, gP, aY int32
	var gQ, kf, kg, cu int64
	_, _, _ = gX, g8, ke
	gR = m.G0
	b = gR - 128
	m.G0 = b
	gQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gQ
	bz = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	kf = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kg
	if l3 == 0 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto i
	}
	if aZ == 0 {
		goto N
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto aL
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 23347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 27185
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, a0+122245, b)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bw == 0 {
		goto p
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gJ {
		goto p
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gK
	if gK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bx == 0 {
		goto q
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gL {
		goto q
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gM
	if gM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if by == 0 {
		goto r
	}
	gN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gN {
		goto r
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gO
	if gO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	gP = m.G1
	Fn9830(m, gP+23323, 278, gP+2063)
	a = m.M
	aY = 0
k:
	m.G0 = b + 128
	return aY
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bv == 0 {
		goto j
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		goto j
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 23347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 27185
	kc = m.G10
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, bu+122245, b+32)
	a = m.M
	goto i
aO:
	aX = ab + 2
	goto f
aP:
	aX = ab + 3
	goto f
l:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	cL = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[385])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[386])))
	if cM < 1 {
		goto R
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if g7 != 24 {
		goto R
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[386]))) = cO
	ac = *(*int32)(unsafe.Add(a, uint32(cN+995652+cO<<2)+1564))
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(ac))) = cu
	g8 = m.Env.PyObject_Init(m, ac, a1)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	c = ac
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
aR:
	ha = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[387])))
	hb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if cX == 0 {
		goto aS
	}
	hc = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, cW)
	a = m.M
	a2 = hc
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	if a2 != 0 {
		goto aU
	}
	bP = 0
	j = c
	k = bP
	e = bP
	l = bP
	n = 289
b:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo == 0 {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gl {
		goto s
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gm
	if gm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bp == 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gn {
		goto t
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gp
	if gp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	gs = m.G1
	Fn9830(m, gs+23323, n, gs+2063)
	a = m.M
	aW = j
	at = k
	au = 0
	av = l
S:
	if av == 0 {
		goto v
	}
	gt = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gt {
		goto v
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gu
	if gu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	if at == 0 {
		goto w
	}
	gv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gv {
		goto w
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gw
	if gw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	gx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gx {
		goto T
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gy
	if gy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		goto x
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gB {
		goto y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gC
	if gC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
z:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bt == 0 {
		aY = au
		goto k
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gF {
		aY = au
		goto k
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gG
	if gG != 0 {
		aY = au
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aY = au
	goto k
U:
	cE = 0
	cF = (cE - l2) & 3
	if cF == cE {
		bM = l2
		goto aV
	}
	bK = b + 96 + l2<<2
	cG = cF
	bL = l2
aW:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if g0 == 0 {
		aX = bL
		goto f
	}
	cH = bL + 1
	cI = cG + -1
	if cI != 0 {
		bK = bK + 4
		cG = cI
		bL = cH
		goto aW
	}
	bM = cH
aV:
	if uint32(l2+-1) < 3 {
		goto l
	}
	aa = b + 96 + bM<<2
	ab = bM
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if g1 == 0 {
		aX = ab
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if g2 != 0 {
		goto aY
	}
	aX = ab + 1
	goto f
aL:
	bJ = 0
	gY = m.G1
	gZ = Fn9948(m, l3, cv, b+64, bJ, b+96, l2, aZ, gY+23347, bJ)
	a = m.M
	if gZ < bJ {
		goto i
	}
	goto U
N:
	if l2 != 4 {
		goto aN
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cC + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cD + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	goto l
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cz + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = 0
	gT = m.G1
	gU = Fn9948(m, l3, cv, b+64, bE, b+96, l2, aZ, gT+23347, bE)
	a = m.M
	if gU < bE {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto U
P:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cy {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cy + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	goto O
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cx + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	goto P
aM:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cw + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	goto Q
aY:
	g3 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if g3 == 0 {
		goto aO
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if g4 == 0 {
		goto aP
	}
	cJ = 4
	cK = ab + cJ
	if cK != cJ {
		aa = aa + 16
		ab = cK
		goto aX
	}
	goto l
V:
	gj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gj {
		j = bi
		k = bj
		e = bk
		l = bm
		n = bn
		goto b
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gk
	if gk != 0 {
		j = bi
		k = bj
		e = bk
		l = bm
		n = bn
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	j = bi
	k = bj
	e = bk
	l = bm
	n = bn
	goto b
c:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bh == 0 {
		goto A
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gh {
		goto A
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gi
	if gi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	if x == 0 {
		j = u
		k = v
		e = w
		l = y
		n = z
		goto b
	}
	bi = u
	bj = v
	bk = w
	bl = x
	bm = y
	bn = z
	goto V
e:
	gg = 0
	u = ap
	v = gg
	w = aq
	x = ar
	y = gg
	z = as
	goto c
d:
	ap = X
	aq = Y
	ar = 0
	as = Z
	goto e
R:
	g9 = *(*int32)(unsafe.Add(a, uint32(a1)+152))
	cP = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, a1, 0)
	a = m.M
	if cP != 0 {
		c = cP
		goto aQ
	}
	cQ = 0
	cR = 278
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		X = cS
		Y = cQ
		Z = cR
		goto d
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	X = cU
	Y = cQ
	Z = cR
	goto d
aS:
	hd = m.Env.PyObject_GetAttr(m, d, cW)
	a = m.M
	a2 = hd
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	cY = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[388])))
	bR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[389])))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, he, bR, hf)
	a = m.M
	if aw == bQ {
		goto a7
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cZ {
		A = aw
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cZ + 1
	A = aw
W:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hk = m.G27
	if hj == hk {
		goto a8
	}
	c6 = b + 68
	c7 = 0
	ax = A
	c8 = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	hl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	c9 = 0
	hm = Fn9827(m, ax, c6, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hm
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a4 == c9 {
		goto B
	}
	da = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < da {
		goto B
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = db
	if db != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
B:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dc {
		goto X
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd
	if dd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	a5 = 291
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		X = c
		Y = bT
		Z = a5
		goto d
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		X = c
		Y = bT
		Z = a5
		goto d
	}
	de = 0
	df = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[390])))
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[391])))
	hp = m.Env.PyDict_SetItem(m, p, hn, ho)
	a = m.M
	if hp < de {
		aV = de
		goto g
	}
	dg = 0
	dh = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[392])))
	hr = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[393])))
	hs = m.Env.PyDict_SetItem(m, p, hq, hr)
	a = m.M
	if hs < dg {
		aV = dg
		goto g
	}
	di = 0
	dj = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[394])))
	hu = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[393])))
	hv = m.Env.PyDict_SetItem(m, p, ht, hu)
	a = m.M
	if hv < di {
		aV = di
		goto g
	}
	dk = 0
	dl = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[395])))
	hx = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[396])))
	hy = m.Env.PyDict_SetItem(m, p, hw, hx)
	a = m.M
	if hy < dk {
		aV = dk
		goto g
	}
	bU = 0
	ay = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[397])))
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[398])))
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[388])))
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[399])))
	Q = Fn9823(m, ay+879412, bU, hz, c, hA, hB, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if Q == bU {
		aV = bU
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = p
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az + 1
	if az == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	hD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hE = m.G27
	if hD == hE {
		goto ba
	}
	dq = b + 68
	ad = 0
	aA = I
	dr = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ds = 0
	bW = Fn9827(m, aA, dq, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	if ad == ds {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dv {
		goto Y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dw
	if dw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto Z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Z:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dA
	if bW == dA {
		X = c
		Y = dx
		Z = a5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[400])))
	hH = m.Env.PyObject_HasAttrWithError(m, d, hG)
	a = m.M
	switch hH + 1 {
	case 0:
		j = c
		k = aB
		e = aB
		l = aB
		n = 306
		goto b
	case 1:
		goto bc
	default:
	}
	dB = b + 68
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	bX = hI
bd:
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	if R == 0 {
		goto be
	}
	hJ = m.G5
	if R != hJ {
		goto bf
	}
be:
	dC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dC != 0 {
		bX = dC
		goto bd
	}
	bY = 0
	J = bY
	K = bY
	L = bY
bg:
	hL = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[400])))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dG == 0 {
		goto bh
	}
	hN = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	B = hN
bi:
	if B == 0 {
		goto aa
	}
	hP = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[401])))
	hQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dI == 0 {
		goto bj
	}
	hR = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, B, dH)
	a = m.M
	b0 = hR
bk:
	if b0 == 0 {
		goto aa
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b0
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	if K == b1 {
		goto E
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto E
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto F
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if L == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ
	if dQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dU
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[389])))
	N = Fn9819(m, h4)
	a = m.M
	if N != 0 {
		goto bl
	}
	dV = 0
	j = c
	k = dU
	e = dV
	l = dV
	n = 312
	goto b
ac:
	X = c
	Y = 0
	Z = 291
	goto d
a7:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bm
	}
	hg = m.G13
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, c0, hh)
	a = m.M
	if hi == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c1 = Fn9836(m, bR)
	a = m.M
	if c1 == 0 {
		goto ac
	}
	A = c1
	goto W
a8:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	bS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c2 + 1
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c3 + 1
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	c6 = b + 64
	c7 = a3
	ax = bS
	c8 = 2
	goto a9
g:
	ap = c
	aq = p
	ar = aV
	as = a5
	goto e
ba:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dn + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto ae
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dq = b + 64
	ad = bV
	aA = a6
	dr = 2
	goto bb
G:
	ap = c
	aq = 0
	ar = ct
	as = d2
	goto e
h:
	ap = c
	aq = q
	ar = aU
	as = d2
	goto e
af:
	gf = 0
	u = c
	v = gf
	w = gf
	x = gd
	y = aJ
	z = ge
	goto c
H:
	X = c
	Y = 0
	Z = 330
	goto d
ag:
	gc = 0
	u = c
	v = f9
	w = gc
	x = ga
	y = gc
	z = gb
	goto c
n:
	u = c
	v = bg
	w = o
	x = r
	y = 0
	z = ce
	goto c
a:
	u = c
	v = h
	w = f
	x = 0
	y = i
	z = g
	goto c
ah:
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto ai
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fR
	if fO == fR {
		goto o
	}
	jV = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[402])))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fT == 0 {
		goto br
	}
	jX = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, d, fS)
	a = m.M
	H = jX
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	cr = 0
	if H == cr {
		f = cr
		g = W
		goto a
	}
	jZ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[403])))
	j0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if fV == 0 {
		goto bt
	}
	j1 = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, H, fU)
	a = m.M
	t = j1
bu:
	if t == 0 {
		f = cr
		g = W
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto aj
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	j3 = m.G22
	if t == j3 {
		goto ak
	}
	j4 = m.G21
	if t == j4 {
		goto ak
	}
	j5 = m.G5
	if t != j5 {
		goto bv
	}
ak:
	j6 = m.G22
	f0 = base.B2i32(t == j6)
bw:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f1 {
		goto al
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f2
	if f2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if f0 != 0 {
		goto o
	}
	cs = 0
	f3 = 363
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[404])))
	ao = Fn9819(m, j8)
	a = m.M
	if ao == cs {
		f = cs
		g = f3
		goto a
	}
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[405])))
	kb = m.Env.PyObject_SetAttr(m, d, ka, ao)
	a = m.M
	if kb == -1 {
		u = c
		v = h
		w = cs
		x = ao
		y = i
		z = f3
		goto c
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f4 {
		goto o
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f5
	if f5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	f6 = m.G5
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < f7 {
		aW = c
		at = h
		au = f6
		av = i
		goto S
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f8))) = f7 + 1
	aW = c
	at = h
	au = f8
	av = i
	goto S
bx:
	f9 = aP
	ga = eY
	gb = 353
	goto ag
am:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[406])))
	E = Fn9819(m, i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	eZ = 355
	if E == 0 {
		j = c
		k = h
		e = aB
		l = i
		n = eZ
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i4 = m.G27
	if i3 == i4 {
		goto by
	}
	cj = 0
	aQ = E
	e4 = b + 68
	e5 = -2147483646
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g6
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i6
	ai = Fn9827(m, aQ, e4, e5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	Fn9801(m, cj)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e6 {
		goto an
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e7
	if e7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	if ai == ck {
		j = c
		k = h
		e = ck
		l = i
		n = eZ
		goto b
	}
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[407])))
	i9 = m.Env.PyObject_SetAttr(m, d, i8, ai)
	a = m.M
	if i9 != -1 {
		goto bA
	}
	f = 0
	g = 355
	goto a
bc:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	eo = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[388])))
	cb = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[389])))
	iy = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cb, iy)
	a = m.M
	if aK == ca {
		goto bB
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ep {
		D = aK
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep + 1
	D = aK
ao:
	iC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iD = m.G27
	if iC == iD {
		goto bC
	}
	ew = b + 68
	ex = 0
	aL = D
	ey = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	iE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	ez = 0
	r = Fn9827(m, aL, ew, ey, ez)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == ez {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
I:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ap:
	ce = 330
	if r != 0 {
		goto bE
	}
	cf = 0
	u = c
	v = cd
	w = cf
	x = cf
	y = cf
	z = ce
	goto c
bf:
	dD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dD + 1
bF:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dE {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dE + 1
bG:
	hK = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	J = R
	K = bZ
	L = hK
	goto bg
bh:
	hO = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	B = hO
	goto bi
aa:
	Fn9801(m, B)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	hT = m.G4
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = Fn9817(m, ae, hU)
	a = m.M
	if hV != 0 {
		goto bH
	}
	Fn9818(m, ae, K, J, L)
	a = m.M
	ap = c
	aq = 0
	ar = aC
	as = 308
	goto e
bj:
	hS = m.Env.PyObject_GetAttr(m, B, dH)
	a = m.M
	b0 = hS
	goto bk
bH:
	b2 = m.G1
	Fn9830(m, b2+23323, 308, b2+2063)
	a = m.M
	Fn9964(m, ae, b+120, b+124, b+116)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[400])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dS == 0 {
		goto bI
	}
	hX = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, d, dR)
	a = m.M
	b3 = hX
bJ:
	if b3 != 0 {
		goto bK
	}
	Fn9818(m, ae, K, J, L)
	a = m.M
	ap = c
	aq = 0
	ar = aC
	as = 310
	goto e
bI:
	hY = m.Env.PyObject_GetAttr(m, d, dR)
	a = m.M
	b3 = hY
	goto bJ
bK:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b3
	Fn9801(m, hZ)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9801(m, h0)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dT
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9801(m, h1)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9801(m, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	Fn9818(m, ae, K, J, L)
	a = m.M
	goto m
bl:
	h5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h6 = m.G27
	if h5 == h6 {
		goto bL
	}
	aF = 0
	S = N
	a7 = -2147483647
	a8 = dB
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h7
	C = Fn9827(m, S, a8, a7, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9801(m, aF)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto aq
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	b6 = 0
	d2 = 312
	if C == b6 {
		ct = b6
		goto G
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ct = b6
		goto G
	}
	d3 = 0
	d4 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[390])))
	h9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[391])))
	ia = m.Env.PyDict_SetItem(m, q, h8, h9)
	a = m.M
	if ia < d3 {
		aU = d3
		goto h
	}
	d5 = 0
	d6 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[392])))
	ic = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[393])))
	id = m.Env.PyDict_SetItem(m, q, ib, ic)
	a = m.M
	if id < d5 {
		aU = d5
		goto h
	}
	d7 = 0
	d8 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[394])))
	ig = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[393])))
	ih = m.Env.PyDict_SetItem(m, q, ie, ig)
	a = m.M
	if ih < d7 {
		aU = d7
		goto h
	}
	d9 = 0
	ea = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[395])))
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[396])))
	ik = m.Env.PyDict_SetItem(m, q, ii, ij)
	a = m.M
	if ik < d9 {
		aU = d9
		goto h
	}
	b7 = 0
	aG = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[408])))
	im = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[398])))
	in = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[388])))
	io = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[409])))
	af = Fn9823(m, aG+879428, b7, il, c, im, in, io)
	a = m.M
	if af == b7 {
		aU = b7
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = q
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	if aH == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	ip = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iq = m.G27
	if ip == iq {
		goto bM
	}
	aI = 0
	T = C
	a9 = -2147483647
	ba = dB
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ef = 0
	aJ = Fn9827(m, T, ba, a9, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	Fn9801(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto ar
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	if aJ == bb {
		ct = bb
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ek + 1
bN:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[387])))
	it = m.Env.PyObject_SetAttr(m, d, is, U)
	a = m.M
	if it != -1 {
		goto bO
	}
	gd = bb
	ge = 325
	goto af
bL:
	aD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dW + 1
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dX {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX + 1
bQ:
	b4 = 2
	b5 = b + 64
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		aF = aE
		S = aD
		a7 = b4
		a8 = b5
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	if dZ != 0 {
		aF = aE
		S = aD
		a7 = b4
		a8 = b5
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aF = aE
	S = aD
	a7 = b4
	a8 = b5
	goto J
bM:
	ag = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eb {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eb + 1
bR:
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ec {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ec + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	b8 = 2
	b9 = b + 64
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		aI = ag
		T = ah
		a9 = b8
		ba = b9
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		aI = ag
		T = ah
		a9 = b8
		ba = b9
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aI = ag
	T = ah
	a9 = b8
	ba = b9
	goto L
bO:
	el = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < el {
		goto at
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = em
	if em != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[400])))
	iw = m.Env.PyObject_SetAttr(m, d, iv, aJ)
	a = m.M
	if iw != -1 {
		h = 0
		i = aJ
		goto am
	}
	gd = en
	ge = 326
	goto af
bB:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto bT
	}
	iz = m.G13
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, eq, iA)
	a = m.M
	if iB == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	er = Fn9836(m, cb)
	a = m.M
	if er == 0 {
		goto H
	}
	D = er
	goto ao
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < es {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = es + 1
bU:
	et = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < et {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = et + 1
bV:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto au
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	ew = b + 64
	ex = bc
	aL = cc
	ey = 2
	goto bD
bE:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f9 = cd
		ga = r
		gb = ce
		goto ag
	}
	eE = 0
	eF = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[390])))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[391])))
	iH = m.Env.PyDict_SetItem(m, o, iF, iG)
	a = m.M
	if iH < eE {
		bg = eE
		goto n
	}
	eG = 0
	eH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[392])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[393])))
	iK = m.Env.PyDict_SetItem(m, o, iI, iJ)
	a = m.M
	if iK < eG {
		bg = eG
		goto n
	}
	eI = 0
	eJ = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[394])))
	iM = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[393])))
	iN = m.Env.PyDict_SetItem(m, o, iL, iM)
	a = m.M
	if iN < eI {
		bg = eI
		goto n
	}
	eK = 0
	eL = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[395])))
	iP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[396])))
	iQ = m.Env.PyDict_SetItem(m, o, iO, iP)
	a = m.M
	if iQ < eK {
		bg = eK
		goto n
	}
	eM = 0
	aM = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[410])))
	iS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[398])))
	iT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[388])))
	iU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[411])))
	V = Fn9823(m, aM+879444, eM, iR, c, iS, iT, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	if V == 0 {
		bi = c
		bj = eM
		bk = o
		bl = r
		bm = 0
		bn = 330
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
	if aN == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	iV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iW = m.G27
	if iV == iW {
		goto bW
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eR = b + 68
	aO = r
	ch = iX
	eS = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	eT = 0
	aP = Fn9827(m, aO, eR, eS, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	Fn9801(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aw:
	if aP == 0 {
		goto H
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[387])))
	i0 = m.Env.PyObject_SetAttr(m, d, iZ, aP)
	a = m.M
	if i0 == -1 {
		goto bx
	}
	h = aP
	i = 0
	goto am
bW:
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eN + 1
bY:
	eO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eO + 1
bZ:
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	eR = b + 64
	aO = cg
	ch = be
	eS = 2
	goto bX
by:
	bf = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < e0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = e0 + 1
b0:
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e1 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	e2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	cj = ci
	aQ = bf
	e4 = b + 64
	e5 = 3
	goto bz
bA:
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto az
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
az:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[412])))
	jc = m.G21
	jd = m.Env.PyObject_SetAttr(m, d, jb, jc)
	a = m.M
	if jd == -1 {
		f = fa
		g = 356
		goto a
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fb
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[413])))
	O = Fn9819(m, jf)
	a = m.M
	if O == 0 {
		j = c
		k = h
		e = fb
		l = i
		n = 357
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jh = m.G27
	if jg == jh {
		goto b2
	}
	cn = 0
	aR = O
	fg = b + 64 | 4
	fh = -2147483645
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	ji = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ji
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g5
	fi = 0
	aj = Fn9827(m, aR, fg, fh, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	Fn9801(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aA:
	aS = 0
	fl = 357
	if aj == aS {
		f = aS
		g = fl
		goto a
	}
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[414])))
	jl = m.Env.PyObject_SetAttr(m, d, jk, aj)
	a = m.M
	if jl == -1 {
		f = aS
		g = fl
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[415])))
	ak = Fn9819(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	fo = 358
	if ak == 0 {
		f = aS
		g = fo
		goto a
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[416])))
	jq = m.Env.PyObject_SetAttr(m, d, jp, ak)
	a = m.M
	if jq == -1 {
		f = aS
		g = fo
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[417])))
	al = Fn9819(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	fr = 359
	if al == co {
		j = c
		k = h
		e = co
		l = i
		n = fr
		goto b
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = Fn9827(m, ju, b+68, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fu
	if am == fu {
		j = c
		k = h
		e = cp
		l = i
		n = fr
		goto b
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[419])))
	jx = m.Env.PyObject_SetAttr(m, d, jw, am)
	a = m.M
	if jx != -1 {
		goto b4
	}
	f = 0
	g = 359
	goto a
b2:
	cl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fc + 1
b5:
	fd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fd + 1
b6:
	fe = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fe {
		goto aE
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ff
	if ff != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aE:
	cn = cm
	aR = cl
	fg = b + 64
	fh = 4
	goto b3
b4:
	fv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fv {
		goto aF
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fw
	if fw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[420])))
	aT = Fn9819(m, jz)
	a = m.M
	if aT == 0 {
		j = c
		k = h
		e = cq
		l = i
		n = 360
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	an = Fn9827(m, jB, b+68, -2147483647, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	fx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fx {
		goto aG
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fy
	if fy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	fz = 360
	if an == 0 {
		f = P
		g = fz
		goto a
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[421])))
	jE = m.Env.PyObject_SetAttr(m, d, jD, an)
	a = m.M
	if jE == -1 {
		f = P
		g = fz
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aH:
	jF = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[414])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fD == 0 {
		goto b7
	}
	jH = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	F = jH
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	W = 362
	if F == 0 {
		f = P
		g = W
		goto a
	}
	jJ = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[422])))
	jK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if fF == 0 {
		goto b9
	}
	jL = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, F, fE)
	a = m.M
	G = jL
ca:
	if G == 0 {
		f = P
		g = W
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	jN = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[423])))
	jO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fJ == 0 {
		goto cb
	}
	jP = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, G, fI)
	a = m.M
	s = jP
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		u = c
		v = h
		w = P
		x = G
		y = i
		z = W
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fK {
		goto aJ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	jR = m.G22
	if s == jR {
		goto aK
	}
	jS = m.G21
	if s == jS {
		goto aK
	}
	jT = m.G5
	if s != jT {
		goto cd
	}
aK:
	jU = m.G22
	fO = base.B2i32(s == jU)
	goto ah
b7:
	jI = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	F = jI
	goto b8
b9:
	jM = m.Env.PyObject_GetAttr(m, F, fE)
	a = m.M
	G = jM
	goto ca
cb:
	jQ = m.Env.PyObject_GetAttr(m, G, fI)
	a = m.M
	s = jQ
	goto cc
cd:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fN < fM {
		f = fM
		g = W
		goto a
	}
	fO = fN
	goto ah
br:
	jY = m.Env.PyObject_GetAttr(m, d, fS)
	a = m.M
	H = jY
	goto bs
bt:
	j2 = m.Env.PyObject_GetAttr(m, H, fU)
	a = m.M
	t = j2
	goto bu
bv:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fZ < fY {
		u = c
		v = h
		w = fY
		x = t
		y = i
		z = W
		goto c
	}
	f0 = fZ
	goto bw
}
