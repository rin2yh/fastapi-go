//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p5"
	"unsafe"
)

func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn319(m, a+10, l0, l1, l2)
	return b
}
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gu, b, bX, gv, aD, bY, bh, bZ, bi, b0, gw, b1, gx, bj, b2, bk int32
	var b3, aE, gy, gz, gA, gB, b4, gC, b5, bl, bm, b6, gD, b7, b8, bn int32
	var V, W, gE, gF, gG, gH, b9, ca, bo, s, gI, bp, gJ, ad, cb, cc int32
	var gK, gL, gM, cd, t, gN, ce, gO, cf, gP, gQ, H, cg, ch, ci, cj int32
	var ck, cl, cm, gR, bq, gS, ae, cn, co, gT, gU, gV, cp, u, gW, cq int32
	var gX, cr, gY, gZ, I, cs, ct, g0, g1, cu, cv, cw, C, g2, br, J int32
	var g3, cx, bs, cy, bt, cz, g4, f, aF, g, cA, g5, bu, g6, af, cB int32
	var cC, g7, g8, g9, cD, v, ha, cE, hb, cF, hc, hd, e, cG, cH, cI int32
	var cJ, cK, he, hf, K, cL, cM, cN, hg, bv, hh, ag, cO, cP, hi, hj int32
	var hk, cQ, p, hl, cR, hm, cS, hn, ho, w, aG, cT, hp, hq, ah, ai int32
	var cU, cV, bw, bx, cW, cX, D, aH, L, aI, cY, aj, cZ, c0, c1, c2 int32
	var hr, hs, ak, c3, c4, c5, c6, c7, c8, c9, da, db, aJ, dc, dd, de int32
	var df, dg, dh, di, dj, dk, aK, dl, dm, dn, do, al, ht, N, E, hu int32
	var dp, hv, hw, hx, hy, hz, by, dq, dr, bz, hA, ds, bA, dt, hB, hC int32
	var bB, hD, aL, du, aM, dv, dw, hE, dx, hF, dy, aN, dz, dA, dB, dC int32
	var hG, dD, hH, dE, hI, dF, aO, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var hJ, bC, hK, am, dP, dQ, hL, hM, hN, dR, aP, dS, dT, dU, x, hO int32
	var dV, hP, dW, hQ, hR, O, dX, dY, hS, hT, dZ, d0, d1, F, hU, bD int32
	var P, hV, d2, bE, d3, bF, d4, hW, h, aQ, i, d5, hX, bG, hY, an int32
	var d6, d7, hZ, h0, h1, d8, q, h2, d9, h3, ea, h4, h5, l, aR, eb int32
	var ec, h6, h7, ao, ed, bH, ee, ef, eg, eh, aS, ei, ej, ek, el, em int32
	var en, eo, ap, h8, Q, G, h9, ep, ia, ib, ic, id, ie, bI, eq, er int32
	var bJ, ig, es, bK, et, ih, ii, bL, ij, aT, eu, aU, ev, ew, ik, ex int32
	var il, ey, aV, ez, eA, eB, eC, im, eD, in, eE, io, eF, aW, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, ip, bM, iq, aq, eP, eQ, ir, is, it int32
	var eR, y, iu, eS, iv, eT, iw, ix, j, eU, eV, eW, eX, iy, bN, iz int32
	var ar, eY, eZ, iA, iB, iC, e0, z, iD, e1, iE, e2, iF, iG, n, e3 int32
	var e4, e5, e6, iH, iI, e7, as, e8, bO, e9, fa, fb, iJ, iK, r, fc int32
	var fd, fe, ff, fg, fh, fi, iL, bP, iM, at, fj, fk, iN, iO, iP, fl int32
	var A, iQ, fm, iR, fn, iS, iT, k, fo, fp, fq, fr, fs, iU, bQ, iV int32
	var au, ft, fu, iW, iX, iY, fv, B, iZ, fw, i0, fx, i1, i2, o, fy int32
	var fz, fA, fB, i3, i4, fC, av, fD, bR, fE, fF, fG, i5, i6, X, fH int32
	var fI, fJ, fK, fL, fM, fN, aX, fO, fP, fQ, fR, bS, bT, bU, bV, aY int32
	var aZ, a0, a1, a2, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, i7, a3 int32
	var a4, bW, a5, a6, a7, a8, a9, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var Y, Z, aa, ab, ac, aw, ax, ay, az, aA, gb, gc, R, S, T, U int32
	var gd, ge, gf, gg, gh, gi, ba, bb, d, gj, c, bc, gk, gl, bd, gm int32
	var gn, aB, be, i8, i9, ja, bf, gp, gq, bg, gr, gs, gt, aC int32
	var jb int64
	_, _ = gA, ja
	gu = m.G0
	b = gu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bX = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gv
	jb = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jb
	if l3 == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto h
	}
	if aD == 0 {
		goto T
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto U
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 59886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 21920
	gy = m.G12
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, aE+104287, b)
	a = m.M
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gr {
		goto s
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gs
	if gs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	gt = m.G1
	Fn4346(m, gt+59879, 259, gt+2225)
	a = m.M
	aC = 0
j:
	m.G0 = b + 80
	return aC
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gp {
		goto i
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gq
	if gq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 59886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 21920
	i8 = m.G12
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, be+104287, b+32)
	a = m.M
	goto h
a3:
	aB = V + 2
	goto f
a4:
	aB = V + 3
	goto f
k:
	ca = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[2])))
	bp = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bp, gJ)
	a = m.M
	if ad == 0 {
		goto a5
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		t = ad
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb + 1
	t = ad
V:
	gN = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[4])))
	gO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cf == 0 {
		goto a6
	}
	gP = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, t, ce)
	a = m.M
	H = gP
a7:
	cg = 261
	if H == 0 {
		a3 = t
		a4 = cg
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	cj = m.Env.PyObject_IsInstance(m, s, H)
	a = m.M
	if cj == -1 {
		aP = H
		goto X
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if cj == 0 {
		goto Z
	}
	cm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[2])))
	bq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[3])))
	gS = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bq, gS)
	a = m.M
	if ae == 0 {
		goto a8
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		u = ae
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn + 1
	u = ae
aa:
	gW = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[5])))
	gX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cr == 0 {
		goto a9
	}
	gY = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, cq)
	a = m.M
	I = gY
ba:
	if I == 0 {
		aP = u
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[6])))
	cu = m.Env.PyObject_HasAttrWithError(m, I, g1)
	a = m.M
	if cu == -1 {
		a3 = I
		a4 = cg
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	if cu == 0 {
		goto Z
	}
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+92))
	br = g2
bb:
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	if J == 0 {
		goto bc
	}
	g3 = m.G5
	if J != g3 {
		goto bd
	}
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cx != 0 {
		br = cx
		goto bb
	}
	bs = 0
	f = bs
	aF = bs
	g = bs
be:
	cA = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[3])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bu, g6)
	a = m.M
	if af == 0 {
		goto bf
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		v = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cB + 1
	v = af
ad:
	ha = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[5])))
	hb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if cF == 0 {
		goto bg
	}
	hc = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, v, cE)
	a = m.M
	e = hc
bh:
	if e == 0 {
		aK = v
		goto ae
	}
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ + 1
bj:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	K = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483647), cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if K == 0 {
		goto c
	}
	cN = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	bv = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[3])))
	hh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bv, hh)
	a = m.M
	if ag == 0 {
		goto bk
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		p = ag
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO + 1
	p = ag
ah:
	hl = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[7])))
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cS == 0 {
		goto bl
	}
	hn = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, p, cR)
	a = m.M
	w = hn
bm:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == 0 {
		goto bn
	}
	if 1073741823 < aG {
		goto ai
	}
	cT = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	hp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hq = m.G21
	if hp == hq {
		goto bo
	}
	D = 0
	aH = b + 68
	L = w
	aI = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cY = 0
	aj = Fn4371(m, L, aH, aI, cY)
	a = m.M
	if D == cY {
		goto u
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cZ {
		goto u
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c0
	if c0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if aj == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ak = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483645), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto al
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto am
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if ak == 0 {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = aF
	if aJ == 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		goto w
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = df
	if df != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		c = ak
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		c = ak
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		c = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ak
b:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto x
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gk {
		goto x
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gl
	if gl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aC = c
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gm {
		aC = c
		goto j
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gn
	if gn != 0 {
		aC = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = c
	goto j
ao:
	b5 = (2 - l2) & 3
	if b5 == 0 {
		bn = l2
		goto bp
	}
	bl = l2
	bm = b + 56 + l2<<2
	b6 = b5
bq:
	gD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gD == 0 {
		aB = bl
		goto f
	}
	b7 = bl + 1
	b8 = b6 + -1
	if b8 != 0 {
		bl = b7
		bm = bm + 4
		b6 = b8
		goto bq
	}
	bn = b7
bp:
	if uint32(l2+1) < 3 {
		goto k
	}
	V = bn
	W = b + 56 + bn<<2
br:
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if gE == 0 {
		aB = V
		goto f
	}
	gF = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if gF != 0 {
		goto bs
	}
	aB = V + 1
	goto f
a0:
	gB = m.G1
	b4 = 0
	gC = Fn4490(m, l3, bY, b+64, b+56, l2, aD, gB+59886, b4)
	a = m.M
	if gC < b4 {
		goto h
	}
	goto ao
T:
	if l2 != 2 {
		goto a2
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b3 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	goto k
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	gw = m.G1
	b1 = 0
	gx = Fn4490(m, l3, bY, b+64, b+56, l2, aD, gw+59886, b1)
	a = m.M
	if gx < b1 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ao
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto U
bs:
	gG = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if gG == 0 {
		goto a3
	}
	gH = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if gH == 0 {
		goto a4
	}
	b9 = V + 4
	if b9 != 2 {
		V = b9
		W = W + 16
		goto br
	}
	goto k
a:
	gj = m.G1
	Fn4346(m, gj+59879, d, gj+2225)
	a = m.M
	c = 0
	goto b
a5:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ap
	}
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cc, gL)
	a = m.M
	if gM != 0 {
		goto bx
	}
	d = 261
	goto a
ap:
	cd = Fn4370(m, bp)
	a = m.M
	if cd != 0 {
		t = cd
		goto V
	}
	d = 261
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a6:
	gQ = m.Env.PyObject_GetAttr(m, t, ce)
	a = m.M
	H = gQ
	goto a7
m:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bb
	goto a
n:
	if S == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if U == 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gf {
		goto z
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gg
	if gg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if R == 0 {
		d = T
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gh {
		d = T
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gi
	if gi != 0 {
		d = T
		goto a
	}
	ba = R
	bb = T
	goto m
A:
	gb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gb {
		R = aw
		S = ay
		T = az
		U = aA
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gc
	if gc != 0 {
		R = aw
		S = ay
		T = az
		U = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	R = aw
	S = ay
	T = az
	U = aA
	goto n
g:
	if Z == 0 {
		R = Y
		S = aa
		T = ab
		U = ac
		goto n
	}
	aw = Y
	ax = Z
	ay = aa
	az = ab
	aA = ac
	goto A
aq:
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	Y = f5
	Z = f7
	aa = f8
	ab = f9
	ac = ga
	goto g
ar:
	f2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if f2 <= 1073741823 {
		goto by
	}
	Y = a5
	Z = a7
	aa = 0
	ab = a8
	ac = a9
	goto g
l:
	bW = 0
	a5 = bW
	a6 = a3
	a7 = bW
	a8 = a4
	a9 = bW
	goto ar
as:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	i7 = m.G10
	c = i7
	goto b
B:
	hO = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[5])))
	hP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dW == 0 {
		goto bz
	}
	hQ = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	O = hQ
bA:
	if O != 0 {
		goto bB
	}
	a3 = x
	a4 = 267
	goto l
X:
	dS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dS <= 1073741823 {
		goto bC
	}
	d = 261
	goto a
Z:
	dO = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3])))
	hK = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bC, hK)
	a = m.M
	if am == 0 {
		goto bD
	}
	dP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dP {
		x = am
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dP + 1
	x = am
	goto B
a8:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto at
	}
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, co, gU)
	a = m.M
	if gV != 0 {
		goto bE
	}
	d = 261
	goto a
at:
	cp = Fn4370(m, bq)
	a = m.M
	if cp != 0 {
		u = cp
		goto aa
	}
	d = 261
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
a9:
	gZ = m.Env.PyObject_GetAttr(m, u, cq)
	a = m.M
	I = gZ
	goto ba
bd:
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cy + 1
bF:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
bG:
	g4 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	f = g4
	aF = J
	g = bt
	goto be
d:
	al = *(*int32)(unsafe.Add(a, uint32(C)+88))
	ht = m.G55
	if al == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(al)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ht)))
	if N != E {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = 0
	aM = al
bI:
	dv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dv {
		goto C
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dw
	if dw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	hE = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < dx {
		goto bJ
	}
	hF = m.G10
	*(*int32)(unsafe.Add(a, uint32(hF))) = dx + 1
bJ:
	dy = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aF
	if aN == 0 {
		goto D
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto D
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	hG = m.G10
	if f == 0 {
		c = hG
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	hH = m.G10
	if 1073741823 < dD {
		c = hH
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	hI = m.G10
	if dE != 0 {
		c = hI
		goto b
	}
	f1 = f
	goto as
bf:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bK
	}
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, cC, g8)
	a = m.M
	if g9 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cD = Fn4370(m, bu)
	a = m.M
	if cD == 0 {
		goto d
	}
	v = cD
	goto ad
bg:
	hd = m.Env.PyObject_GetAttr(m, v, cE)
	a = m.M
	e = hd
	goto bh
au:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
ae:
	dl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
av:
	if e == 0 {
		goto d
	}
	goto au
c:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto aw
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if K == 0 {
		goto au
	}
	aK = K
	goto ae
bk:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bL
	}
	hi = m.G16
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, cP, hj)
	a = m.M
	if hk == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cQ = Fn4370(m, bv)
	a = m.M
	if cQ == 0 {
		goto c
	}
	p = cQ
	goto ah
bl:
	ho = m.Env.PyObject_GetAttr(m, p, cR)
	a = m.M
	w = ho
	goto bm
bn:
	if 1073741823 < aG {
		goto c
	}
	di = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU + 1
bM:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV + 1
bN:
	bw = 2
	bx = b + 64
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		D = ai
		aH = bx
		L = ah
		aI = bw
		goto t
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		D = ai
		aH = bx
		L = ah
		aI = bw
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = ai
	aH = bx
	L = ah
	aI = bw
	goto t
o:
	dF = *(*int32)(unsafe.Add(a, uint32(C)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aF
	if aO == 0 {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	dK = 263
	if f == 0 {
		d = dK
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		d = dK
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	dN = 263
	if dM == 0 {
		ba = f
		bb = dN
		goto m
	}
	d = dN
	goto a
bH:
	hu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hu)+84))
	if dp&67108864 == 0 {
		goto bO
	}
	hv = Fn4368(m, N, E)
	a = m.M
	bB = hv
ax:
	if bB == 0 {
		goto o
	}
	hD = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aL = hD
ay:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = du
	if aL == du {
		goto C
	}
	aM = aL
	goto bI
bO:
	hw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	if -1 < hx {
		goto p
	}
	if -1 < dp {
		goto p
	}
	hy = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if hy&1073741824 == 0 {
		goto p
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if hz&64 == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)+172))
	if by == 0 {
		goto bP
	}
	dq = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dq < 1 {
		goto o
	}
	dr = dq
	bz = by + 16
bQ:
	hA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if hA == E {
		aL = al
		goto ay
	}
	ds = dr + -1
	if ds == 0 {
		goto o
	}
	dr = ds
	bz = bz + 4
	goto bQ
p:
	hC = m.Env.PyErr_GivenExceptionMatches(m, N, E)
	a = m.M
	bB = hC
	goto ax
bP:
	bA = N
bR:
	if bA == 0 {
		goto bS
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dt != E {
		bA = dt
		goto bR
	}
	aL = al
	goto ay
bS:
	hB = m.G18
	bB = base.B2i32(E == hB)
	goto ax
bD:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto az
	}
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, dQ, hM)
	a = m.M
	if hN != 0 {
		goto bT
	}
	d = 267
	goto a
az:
	dR = Fn4370(m, bC)
	a = m.M
	if dR != 0 {
		x = dR
		goto B
	}
	d = 267
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bC:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dT
	dU = 261
	if dT != 0 {
		d = dU
		goto a
	}
	ba = aP
	bb = dU
	goto m
bz:
	hR = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	O = hR
	goto bA
bB:
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto aA
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[8])))
	dZ = m.Env.PyObject_HasAttrWithError(m, O, hT)
	a = m.M
	if dZ != -1 {
		goto bU
	}
	fV = O
	fW = 267
bV:
	fX = fV
	fY = fW
	fZ = 0
bW:
	f0 = 0
	aw = f0
	ax = fX
	ay = f0
	az = fY
	aA = fZ
	goto A
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	if dZ == 0 {
		goto bX
	}
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bD = hU
bY:
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	if P == 0 {
		goto bZ
	}
	hV = m.G5
	if P != hV {
		goto b0
	}
bZ:
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if d2 != 0 {
		bD = d2
		goto bY
	}
	bE = 0
	h = bE
	aQ = bE
	i = bE
b1:
	d5 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[3])))
	hY = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bG, hY)
	a = m.M
	if an == 0 {
		goto b2
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d6 {
		q = an
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d6 + 1
	q = an
aC:
	h2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[5])))
	h3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if ea == 0 {
		goto b3
	}
	h4 = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, q, d9)
	a = m.M
	l = h4
b4:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
		goto b5
	}
	if 1073741823 < aR {
		goto aD
	}
	eb = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eb
	if eb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ec + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ao = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto H
	}
	bH = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		ef = bH
		goto b7
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
b7:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if ao == 0 {
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aQ
	if aS == 0 {
		goto I
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if h == 0 {
		c = ao
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		c = ao
		goto b
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en != 0 {
		c = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = ao
	goto b
bX:
	eO = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[2])))
	bM = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[3])))
	iq = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bM, iq)
	a = m.M
	if aq == 0 {
		goto b8
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		y = aq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
	y = aq
aE:
	iu = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[5])))
	iv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eT == 0 {
		goto b9
	}
	iw = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, y, eS)
	a = m.M
	j = iw
ca:
	if j != 0 {
		goto cb
	}
	a3 = y
	a4 = 274
	goto l
b0:
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d3 + 1
cc:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4 + 1
cd:
	hW = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	h = hW
	aQ = P
	i = bF
	goto b1
e:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+88))
	h8 = m.G55
	if ap == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h8)))
	if Q != G {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	aU = ap
cf:
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	ik = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < ex {
		goto cg
	}
	il = m.G10
	*(*int32)(unsafe.Add(a, uint32(il))) = ex + 1
cg:
	ey = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = aQ
	if aV == 0 {
		goto L
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ez {
		goto L
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA
	if eA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eC
	if eC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	im = m.G10
	if h == 0 {
		c = im
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	in = m.G10
	if 1073741823 < eD {
		c = in
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	io = m.G10
	if eE == 0 {
		f1 = h
		goto as
	}
	c = io
	goto b
b2:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto ch
	}
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, d7, h0)
	a = m.M
	if h1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	d8 = Fn4370(m, bG)
	a = m.M
	if d8 == 0 {
		goto e
	}
	q = d8
	goto aC
b3:
	h5 = m.Env.PyObject_GetAttr(m, q, d9)
	a = m.M
	l = h5
	goto b4
b5:
	if 1073741823 < aR {
		goto e
	}
	eo = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
q:
	eF = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aQ
	if aW == 0 {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eG {
		goto N
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eH
	if eH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	eK = 269
	if h == 0 {
		d = eK
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		d = eK
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eM
	eN = 269
	if eM == 0 {
		ba = h
		bb = eN
		goto m
	}
	d = eN
	goto a
ce:
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h9)+84))
	if ep&67108864 == 0 {
		goto ci
	}
	ia = Fn4368(m, Q, G)
	a = m.M
	bL = ia
aF:
	if bL == 0 {
		goto q
	}
	ij = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aT = ij
aG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = eu
	if aT == eu {
		goto K
	}
	aU = aT
	goto cf
ci:
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+84))
	if -1 < ic {
		goto r
	}
	if -1 < ep {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if id&1073741824 == 0 {
		goto r
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if ie&64 == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if bI == 0 {
		goto cj
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eq < 1 {
		goto q
	}
	er = eq
	bJ = bI + 16
ck:
	ig = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ig == G {
		aT = ap
		goto aG
	}
	es = er + -1
	if es == 0 {
		goto q
	}
	er = es
	bJ = bJ + 4
	goto ck
r:
	ii = m.Env.PyErr_GivenExceptionMatches(m, Q, G)
	a = m.M
	bL = ii
	goto aF
cj:
	bK = Q
cl:
	if bK == 0 {
		goto cm
	}
	et = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if et != G {
		bK = et
		goto cl
	}
	aT = ap
	goto aG
cm:
	ih = m.G18
	bL = base.B2i32(G == ih)
	goto aF
b8:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto aH
	}
	ir = m.G16
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eQ, is)
	a = m.M
	if it != 0 {
		goto cn
	}
	d = 274
	goto a
aH:
	eR = Fn4370(m, bM)
	a = m.M
	if eR != 0 {
		y = eR
		goto aE
	}
	d = 274
	goto a
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
b9:
	ix = m.Env.PyObject_GetAttr(m, y, eS)
	a = m.M
	j = ix
	goto ca
cb:
	eU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eW {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
co:
	eX = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[2])))
	bN = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[3])))
	iz = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bN, iz)
	a = m.M
	if ar == 0 {
		goto cp
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eY {
		z = ar
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eY + 1
	z = ar
aJ:
	iD = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[5])))
	iE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e2 == 0 {
		goto cq
	}
	iF = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, z, e1)
	a = m.M
	n = iF
cr:
	e3 = 274
	if n == 0 {
		bU = z
		bV = e3
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e6 + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	e7 = 0
	as = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483646), e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		goto Q
	}
	bO = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		fa = bO
		goto ct
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e9 {
		goto Q
	}
	fa = e9
ct:
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fb
	if fb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if as == 0 {
		bU = e7
		bV = e3
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	r = m.Env.PyObject_VectorcallMethod(m, iK, b+64, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto aL
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fd
	if fd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto aN
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	if r != 0 {
		goto cu
	}
	d = 274
	goto a
aO:
	fS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fS {
		Y = aY
		Z = a0
		aa = a1
		ab = a2
		ac = 0
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fT
	fU = 0
	if fT != 0 {
		Y = aY
		Z = a0
		aa = a1
		ab = a2
		ac = fU
		goto g
	}
	f5 = aY
	f6 = aZ
	f7 = a0
	f8 = a1
	f9 = a2
	ga = fU
	goto aq
P:
	aY = bU
	aZ = j
	a0 = 0
	a1 = j
	a2 = bV
	goto aO
aP:
	bU = 0
	bV = 274
	goto P
cp:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cv
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, eZ, iB)
	a = m.M
	if iC == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	e0 = Fn4370(m, bN)
	a = m.M
	if e0 == 0 {
		goto aP
	}
	z = e0
	goto aJ
cq:
	iG = m.Env.PyObject_GetAttr(m, z, e1)
	a = m.M
	n = iG
	goto cr
cu:
	fi = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[2])))
	bP = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3])))
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bP, iM)
	a = m.M
	if at == 0 {
		goto cw
	}
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fj {
		A = at
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fj + 1
	A = at
aQ:
	iQ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[5])))
	iR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if fn == 0 {
		goto cx
	}
	iS = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, A, fm)
	a = m.M
	k = iS
cy:
	if k != 0 {
		goto cz
	}
	fo = 0
	aY = fo
	aZ = A
	a0 = r
	a1 = fo
	a2 = 275
	goto aO
aR:
	fV = r
	fW = 275
	goto bV
cw:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cA
	}
	iN = m.G16
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, fk, iO)
	a = m.M
	if iP == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	fl = Fn4370(m, bP)
	a = m.M
	if fl == 0 {
		goto aR
	}
	A = fl
	goto aQ
cx:
	iT = m.Env.PyObject_GetAttr(m, A, fm)
	a = m.M
	k = iT
	goto cy
cz:
	fp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fp {
		goto aS
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fq
	if fq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	fr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fr {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fr + 1
cB:
	fs = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	iV = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bQ, iV)
	a = m.M
	if au == 0 {
		goto cC
	}
	ft = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ft {
		B = au
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ft + 1
	B = au
aT:
	iZ = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[5])))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fx == 0 {
		goto cD
	}
	i1 = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, B, fw)
	a = m.M
	o = i1
cE:
	fy = 275
	if o == 0 {
		bS = B
		bT = fy
		goto R
	}
	fz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fB + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	fC = 0
	av = m.Env.PyObject_VectorcallMethod(m, i4, b+64, int32(-2147483646), fC)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fD {
		goto S
	}
	bR = fD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		fF = bR
		goto cG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fE {
		goto S
	}
	fF = fE
cG:
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fG
	if fG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if av == 0 {
		bS = fC
		bT = fy
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	X = m.Env.PyObject_VectorcallMethod(m, i6, b+64, int32(-2147483646), int32(0))
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fH {
		goto aV
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fI
	if fI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	fJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fJ {
		goto aW
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fK
	if fK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aW:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto aX
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	fN = 0
	if X != 0 {
		goto cH
	}
	fX = r
	fY = 275
	fZ = fN
	goto bW
R:
	a5 = bS
	a6 = k
	a7 = r
	a8 = bT
	a9 = k
	goto ar
aY:
	bS = 0
	bT = 275
	goto R
cC:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cI
	}
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, fu, iX)
	a = m.M
	if iY == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fv = Fn4370(m, bQ)
	a = m.M
	if fv == 0 {
		goto aY
	}
	B = fv
	goto aT
cD:
	i2 = m.Env.PyObject_GetAttr(m, B, fw)
	a = m.M
	o = i2
	goto cE
cH:
	aX = Fn4517(m, r, X)
	a = m.M
	if aX == 0 {
		aw = 0
		ax = r
		ay = X
		az = 274
		aA = fN
		goto A
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fO {
		goto aZ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fP
	if fP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fQ {
		c = aX
		goto b
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fR
	if fR != 0 {
		c = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = aX
	goto b
by:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f3
	f4 = 0
	if f3 != 0 {
		Y = a5
		Z = a7
		aa = f4
		ab = a8
		ac = a9
		goto g
	}
	f5 = a5
	f6 = a6
	f7 = a7
	f8 = f4
	f9 = a8
	ga = a9
	goto aq
}
func Fn5874(m *base.Module, l0 int32) int32 {
	a := m.M
	var Mb, b, Mc, oX, Md, Me, Mf, oY, oZ, kP, lJ, o0, o1, o2, o3, o4 int32
	var o5, lK, Mg, Mh, Mi, Mj, lL, o6, lM, o7, Mk, o8, lN, Ml, o9, Mm int32
	var pa, pb, pc, pd, pe, pf, pg, lO, bg, gZ, ph, pi, lP, Mn, Mo, ga int32
	var kQ, e5, Mp, Mq, pj, pk, Mr, pl, pm, lQ, g0, Ms, Mt, lR, kR, lS int32
	var lT, kS, kT, lU, lV, kU, lW, Mu, pn, po, kV, Mv, kW, pp, pq, Mw int32
	var pr, ps, lX, kX, pt, Mx, pu, pv, lY, lZ, pw, px, py, pz, pA, l1 int32
	var l2, My, Mz, MA, pB, eo, MB, pC, MC, pD, g1, MD, pE, ME, pF, MF int32
	var pG, MG, pH, pI, MH, g2, g3, pJ, pK, pL, pM, pN, MI, pO, MJ, MK int32
	var ML, MM, pP, g4, pQ, pR, pS, pT, MN, MO, l3, MP, MQ, MR, pU, pV int32
	var pW, pX, pY, pZ, p0, MS, MT, MU, l4, MV, p1, MW, MX, MY, l5, MZ int32
	var M0, M1, M2, l6, M3, M4, p2, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd int32
	var Ne, Nf, Ng, j, l7, Nh, Ni, gb, p3, Nj, Nk, Nl, p4, p5, e6, Nm int32
	var Nn, No, Np, Nq, gc, gd, Nr, Ns, Nt, Nu, l8, p6, ge, Nv, Nw, Nx int32
	var p7, p8, p9, qa, qb, qc, Ny, Nz, e7, qd, NA, qe, gf, qf, NB, NC int32
	var ND, qg, qh, qi, qj, NE, qk, e8, ql, NF, qm, gg, qn, NG, NH, NI int32
	var qo, qp, qq, qr, gh, NJ, NK, NL, NM, NN, gi, g5, NO, NP, NQ, NR int32
	var l9, qs, gj, NS, NT, NU, qt, qu, qv, qw, qx, g6, NV, NW, NX, NY int32
	var NZ, aX, kY, qy, qz, qA, ep, qB, gk, qC, N0, N1, N2, qD, qE, gl int32
	var qF, N3, N4, N5, qG, qH, gm, qI, N6, N7, N8, qJ, qK, gn, qL, N9 int32
	var Oa, Ob, qM, qN, qO, qP, qQ, Oc, Od, e9, qR, Oe, qS, gp, qT, Of int32
	var Og, Oh, qU, qV, qW, qX, qY, Oi, Oj, fa, qZ, Ok, q0, gq, q1, Ol int32
	var Om, On, q2, q3, q4, q5, q6, Oo, Op, fb, q7, Oq, q8, gr, q9, Or int32
	var Os, Ot, ra, rb, rc, rd, Ou, Ov, gs, ma, re, aJ, rf, rg, rh, aY int32
	var kZ, ri, rj, bj, rk, fc, rl, rm, Ow, ba, mb, rn, Ox, Oy, ro, rp int32
	var bA, rq, rr, Oz, OA, OB, rs, rt, OC, OD, OE, OF, OG, OH, ru, OI int32
	var OJ, rv, rw, rx, ry, OK, OL, fd, OM, rz, rA, ON, OO, OP, rB, rC int32
	var rD, rE, rF, rG, rH, rI, OQ, OR, g7, rJ, OS, OT, gt, rK, rL, rM int32
	var rN, OU, OV, OW, rO, rP, OX, OY, gu, mc, OZ, rQ, O0, fe, rR, gv int32
	var rS, rT, rU, rV, rW, rX, O1, O2, O3, rY, rZ, md, me, O4, r0, O5 int32
	var c, bb, r1, g8, r2, O6, O7, O8, r3, r4, O9, Pa, Pb, r5, r6, Pc int32
	var Pd, Pe, r7, r8, Pf, Pg, Ph, mf, g9, Pi, Pj, Pk, Pl, bN, Pm, Pn int32
	var mg, r9, ha, Po, Pp, Pq, sa, Pr, Ps, sb, sc, sd, se, mh, eq, sf int32
	var sg, Pt, Pu, Pv, mi, hb, Pw, Px, Py, Pz, ff, PA, hc, mj, PB, PC int32
	var fg, sh, si, PD, PE, PF, sj, PG, PH, sk, sl, sm, sn, b5, so, sp int32
	var sq, PI, PJ, PK, mk, hd, PL, PM, PN, PO, fh, PP, he, ml, PQ, PR int32
	var fi, sr, ss, PS, PT, PU, st, PV, PW, su, sv, sw, sx, k0, b6, sy int32
	var PX, PY, PZ, hf, sz, P0, P1, P2, P3, fj, P4, hg, mm, P5, P6, fk int32
	var sA, sB, P7, P8, P9, sC, Qa, Qb, sD, sE, sF, sG, mn, er, sH, sI int32
	var Qc, Qd, Qe, mo, hh, Qf, Qg, Qh, Qi, fl, Qj, hi, mp, Qk, Ql, fm int32
	var sJ, sK, Qm, Qn, Qo, sL, Qp, Qq, sM, sN, sO, sP, b7, sQ, sR, sS int32
	var Qr, Qs, Qt, mq, hj, Qu, Qv, Qw, Qx, fn, Qy, hk, mr, Qz, QA, fo int32
	var sT, sU, QB, QC, QD, sV, QE, QF, sW, sX, sY, sZ, k1, b8, s0, QG int32
	var QH, QI, hl, s1, QJ, QK, QL, QM, fp, QN, hm, ms, QO, QP, fq, s2 int32
	var s3, QQ, QR, QS, s4, QT, QU, s5, s6, s7, s8, mt, es, s9, ta, QV int32
	var QW, QX, mu, hn, QY, QZ, Q0, Q1, fr, Q2, ho, mv, Q3, Q4, fs, tb int32
	var tc, Q5, Q6, Q7, td, Q8, Q9, te, tf, tg, th, b9, ti, tj, tk, Ra int32
	var Rb, Rc, mw, hp, Rd, Re, Rf, Rg, ft, Rh, hq, mx, Ri, Rj, fu, tl int32
	var tm, Rk, Rl, Rm, tn, Rn, Ro, to, tp, tq, tr, k2, ca, ts, Rp, Rq int32
	var Rr, hr, tt, Rs, Rt, Ru, Rv, fv, Rw, hs, my, Rx, Ry, fw, tu, tv int32
	var Rz, RA, RB, tw, RC, RD, tx, ty, tz, tA, mz, et, tB, tC, RE, RF int32
	var RG, mA, ht, RH, RI, RJ, RK, fx, RL, hu, mB, RM, RN, fy, tD, tE int32
	var RO, RP, RQ, tF, RR, RS, tG, tH, tI, tJ, cb, tK, tL, tM, RT, RU int32
	var RV, mC, hv, RW, RX, RY, RZ, fz, R0, hw, mD, R1, R2, fA, tN, tO int32
	var R3, R4, R5, tP, R6, R7, tQ, tR, tS, tT, cc, tU, tV, R8, R9, Sa int32
	var tW, tX, Sb, Sc, Sd, mE, hx, Se, Sf, Sg, Sh, cd, Si, hy, Sj, Sk int32
	var Sl, tY, Sm, Sn, tZ, t0, t1, t2, t3, ce, t4, t5, So, Sp, Sq, t6 int32
	var t7, Sr, Ss, St, mF, hz, Su, Sv, Sw, Sx, cf, Sy, hA, Sz, SA, SB int32
	var t8, SC, SD, t9, ua, ub, uc, cg, ud, ue, SE, SF, SG, uf, ug, SH int32
	var SI, SJ, mG, hB, SK, SL, SM, SN, ch, SO, hC, SP, SQ, SR, uh, SS int32
	var ST, ui, uj, uk, ul, um, ci, un, uo, SU, SV, SW, up, uq, SX, SY int32
	var SZ, mH, hD, S0, S1, S2, S3, cj, S4, hE, S5, S6, S7, ur, S8, S9 int32
	var us, ut, uu, uv, ck, uw, ux, Ta, Tb, Tc, uy, uz, Td, Te, Tf, mI int32
	var hF, Tg, Th, Ti, Tj, cl, Tk, hG, Tl, Tm, Tn, uA, To, Tp, uB, uC int32
	var uD, uE, uF, cm, uG, uH, Tq, Tr, Ts, uI, uJ, Tt, Tu, Tv, mJ, hH int32
	var Tw, Tx, Ty, Tz, cn, TA, hI, TB, TC, TD, uK, TE, TF, uL, uM, uN int32
	var uO, eu, uP, uQ, TG, TH, TI, mK, hJ, TJ, TK, TL, TM, co, TN, hK int32
	var TO, TP, TQ, uR, TR, TS, uS, uT, uU, uV, uW, ev, uX, uY, TT, TU int32
	var TV, mL, hL, TW, TX, TY, TZ, cp, T0, hM, T1, T2, T3, uZ, T4, T5 int32
	var u0, u1, u2, u3, u4, T6, T7, T8, fB, T9, mM, u5, Ua, Ub, Uc, u6 int32
	var u7, u8, u9, Ud, aK, va, aL, vb, vc, bh, mN, mO, mP, vd, Ue, Uf int32
	var au, Ug, Uh, ve, vf, bB, vg, Ui, Uj, Uk, vh, Ul, Um, Un, vi, Uo int32
	var Up, Uq, vj, Ur, Us, Ut, hN, Uu, Uv, Uw, Ux, cq, Uy, Uz, mQ, vk int32
	var hO, vl, UA, UB, UC, vm, vn, bt, vo, vp, UD, UE, UF, vq, vr, UG int32
	var UH, UI, vs, vt, UJ, UK, UL, vu, vv, UM, UN, UO, hP, UP, UQ, UR int32
	var US, bO, UT, UU, mR, vw, hQ, UV, UW, UX, vx, UY, UZ, vy, vz, vA int32
	var vB, cr, vC, U0, U1, U2, vD, U3, U4, U5, hR, vE, U6, U7, U8, U9 int32
	var cs, Va, hS, Vb, Vc, Vd, vF, Ve, Vf, vG, vH, vI, vJ, Vg, Vh, fC int32
	var vK, Vi, vL, vM, Vj, Vk, Vl, vN, vO, vP, vQ, vR, vS, vT, vU, vV int32
	var k3, Vm, vW, Vn, Vo, U, ew, vX, vY, Vp, Vq, Vr, hT, Vs, Vt, Vu int32
	var Vv, ct, vZ, Vw, hU, Vx, Vy, Vz, v0, VA, VB, v1, v2, v3, v4, mS int32
	var cu, v5, VC, VD, VE, hV, v6, VF, VG, VH, VI, cv, VJ, hW, VK, VL int32
	var VM, v7, VN, VO, v8, v9, wa, wb, ex, wc, wd, VP, VQ, VR, hX, VS int32
	var VT, VU, VV, cw, we, VW, hY, VX, VY, VZ, wf, V0, V1, wg, wh, wi int32
	var wj, mT, cx, wk, V2, V3, V4, hZ, wl, V5, V6, V7, V8, cy, V9, h0 int32
	var Wa, Wb, Wc, wm, Wd, We, wn, wo, wp, wq, wr, Wf, Wg, Wh, fD, Wi int32
	var ws, wt, Wj, Wk, Wl, wu, wv, ww, wx, Wm, Wn, gw, Wo, gx, wy, wz int32
	var aM, wA, wB, wC, wD, R, wE, wF, T, wG, wH, wI, Wp, x, wJ, Wq int32
	var Wr, wK, wL, wM, k4, cz, k5, k6, k7, k8, wN, wO, wP, Ws, Wt, Wu int32
	var mU, h1, Wv, Ww, Wx, Wy, cA, Wz, h2, WA, WB, WC, wQ, WD, WE, wR int32
	var mV, wS, wT, k9, cB, wU, wV, WF, WG, WH, mW, h3, WI, WJ, WK, WL int32
	var cC, WM, h4, WN, WO, WP, wW, WQ, WR, wX, mX, wY, wZ, h5, bC, w0 int32
	var w1, WS, WT, WU, w2, w3, WV, WW, WX, mY, h6, WY, WZ, W0, W1, cD int32
	var W2, h7, W3, W4, W5, w4, W6, W7, w5, mZ, w6, w7, la, cE, w8, w9 int32
	var W8, W9, Xa, m0, h8, Xb, Xc, Xd, Xe, cF, Xf, h9, Xg, Xh, Xi, xa int32
	var Xj, Xk, xb, m1, xc, xd, lb, cG, xe, xf, Xl, Xm, Xn, m2, ia, Xo int32
	var Xp, Xq, Xr, cH, Xs, ib, Xt, Xu, Xv, xg, Xw, Xx, xh, m3, xi, xj int32
	var lc, cI, xk, xl, Xy, Xz, XA, m4, ic, XB, XC, XD, XE, cJ, XF, id int32
	var XG, XH, XI, xm, XJ, XK, xn, m5, xo, xp, xq, XL, XM, fE, XN, xr int32
	var XO, XP, XQ, m6, xs, xt, xu, xv, xw, xx, xy, xz, XR, XS, cK, XT int32
	var XU, fF, xA, XV, XW, gy, gz, xB, xC, xD, xE, gA, xF, xG, xH, xI int32
	var xJ, xK, aN, ld, xL, xM, xN, y, le, xO, xP, H, xQ, fG, xR, xS int32
	var XX, e, xT, xU, XY, XZ, xV, xW, cL, xX, xY, X0, X1, X2, X3, X4 int32
	var X5, xZ, X6, X7, x0, x1, x2, x3, bP, x4, x5, X8, X9, Ya, x6, x7 int32
	var Yb, Yc, Yd, x8, x9, Ye, Yf, Yg, m7, ie, Yh, Yi, Yj, Yk, cM, Yl int32
	var ig, Ym, Yn, Yo, ya, Yp, Yq, yb, m8, yc, yd, cN, ye, yf, Yr, Ys int32
	var Yt, yg, yh, Yu, Yv, Yw, m9, ih, Yx, Yy, Yz, YA, cO, YB, ii, YC int32
	var YD, YE, yi, YF, YG, yj, na, yk, yl, ey, ym, yn, YH, YI, YJ, nb int32
	var ij, YK, YL, YM, YN, cP, YO, ik, YP, YQ, YR, yo, YS, YT, yp, nc int32
	var yq, yr, ez, ys, yt, YU, YV, YW, nd, il, YX, YY, YZ, Y0, cQ, Y1 int32
	var im, Y2, Y3, Y4, yu, Y5, Y6, yv, ne, yw, yx, eA, yy, yz, Y7, Y8 int32
	var Y9, nf, in, Za, Zb, Zc, Zd, cR, Ze, io, Zf, Zg, Zh, yA, Zi, Zj int32
	var yB, ng, yC, yD, eB, yE, yF, Zk, Zl, Zm, nh, ip, Zn, Zo, Zp, Zq int32
	var cS, Zr, iq, Zs, Zt, Zu, yG, Zv, Zw, yH, ni, yI, yJ, cT, yK, yL int32
	var Zx, Zy, Zz, yM, yN, ZA, ZB, ZC, nj, ir, ZD, ZE, ZF, ZG, cU, ZH int32
	var is, ZI, ZJ, ZK, yO, ZL, ZM, yP, nk, yQ, yR, cV, yS, yT, ZN, ZO int32
	var ZP, yU, yV, ZQ, ZR, ZS, nl, it, ZT, ZU, ZV, ZW, cW, ZX, iu, ZY int32
	var ZZ, Z0, yW, Z1, Z2, yX, nm, yY, yZ, eC, y0, y1, Z3, Z4, Z5, nn int32
	var iv, Z6, Z7, Z8, Z9, cX, aaa, iw, aab, aac, aad, y2, aae, aaf, y3, no int32
	var y4, y5, eD, y6, y7, aag, aah, aai, np, ix, aaj, aak, aal, aam, cY, aan int32
	var iy, aao, aap, aaq, y8, aar, aas, y9, nq, za, zb, cZ, zc, zd, aat, aau int32
	var aav, ze, zf, aaw, aax, aay, nr, iz, aaz, aaA, aaB, aaC, c0, aaD, iA, aaE int32
	var aaF, aaG, zg, aaH, aaI, zh, ns, zi, zj, eE, zk, zl, aaJ, aaK, aaL, nt int32
	var iB, aaM, aaN, aaO, aaP, c1, aaQ, iC, aaR, aaS, aaT, zm, aaU, aaV, zn, nu int32
	var zo, zp, aaW, aaX, fH, aaY, zq, aaZ, aa0, aa1, nv, zr, zs, zt, zu, zv int32
	var zw, zx, zy, aa2, aa3, c2, aa4, aa5, fI, zz, zA, aa6, aa7, gB, gC, zB int32
	var zC, zD, zE, gD, zF, zG, zH, zI, aO, zJ, zK, zL, zM, h, zN, zO int32
	var k, zP, zQ, zR, aa8, d, zS, aa9, aba, zT, zU, gE, bk, zV, zW, abb int32
	var abc, abd, zX, zY, abe, abf, abg, zZ, z0, abh, abi, abj, nw, iD, abk, abl int32
	var abm, abn, c3, abo, iE, abp, abq, abr, z1, abs, abt, z2, nx, z3, z4, iF int32
	var bD, z5, z6, abu, abv, abw, z7, z8, abx, aby, abz, ny, iG, abA, abB, abC int32
	var abD, c4, abE, iH, abF, abG, abH, z9, abI, abJ, Aa, nz, Ab, Ac, gF, bl int32
	var Ad, Ae, abK, abL, abM, Af, Ag, abN, abO, abP, Ah, Ai, abQ, abR, abS, nA int32
	var iI, abT, abU, abV, abW, bQ, abX, abY, nB, Aj, iJ, abZ, ab0, ab1, Ak, ab2 int32
	var ab3, Al, nC, Am, An, lf, c5, Ao, Ap, ab4, ab5, ab6, nD, iK, ab7, ab8 int32
	var ab9, aca, c6, acb, iL, acc, acd, ace, Aq, acf, acg, Ar, nE, As, At, iM int32
	var bE, Au, Av, ach, aci, acj, Aw, Ax, ack, acl, acm, nF, iN, acn, aco, acp int32
	var acq, c7, acr, iO, acs, act, acu, Ay, acv, acw, Az, nG, AA, AB, lg, c8 int32
	var AC, AD, acx, acy, acz, nH, iP, acA, acB, acC, acD, c9, acE, iQ, acF, acG int32
	var acH, AE, acI, acJ, AF, nI, AG, AH, gG, bm, AI, AJ, acK, acL, acM, AK int32
	var AL, acN, acO, acP, AM, AN, acQ, acR, acS, nJ, iR, acT, acU, acV, acW, bR int32
	var acX, acY, nK, AO, iS, acZ, ac0, ac1, AP, ac2, ac3, AQ, nL, AR, AS, gH int32
	var bn, AT, ac4, ac5, ac6, AU, ac7, ac8, ac9, AV, ada, adb, adc, iT, AW, add int32
	var ade, adf, adg, da, adh, iU, adi, adj, adk, AX, adl, adm, AY, nM, AZ, A0 int32
	var nN, bS, A1, A2, adn, ado, adp, A3, A4, adq, adr, ads, A5, A6, adt, adu int32
	var adv, nO, iV, adw, adx, ady, adz, db, adA, iW, adB, adC, adD, A7, adE, adF int32
	var A8, nP, A9, Ba, gI, bo, Bb, adG, adH, adI, Bc, adJ, adK, adL, Bd, adM int32
	var adN, adO, iX, Be, adP, adQ, adR, adS, dc, adT, iY, adU, adV, adW, Bf, adX int32
	var adY, Bg, nQ, Bh, Bi, Bj, adZ, ad0, fJ, ad1, Bk, ad2, ad3, ad4, nR, Bl int32
	var Bm, Bn, Bo, Bp, Bq, Br, Bs, ad5, ad6, fK, ad7, gJ, Bt, gK, Bu, Bv int32
	var Bw, Bx, By, aP, lh, Bz, BA, BB, ab, li, BC, BD, av, iZ, nS, BE int32
	var ad8, ad9, V, BF, aea, aeb, BG, BH, nT, aZ, BI, bT, BJ, aec, aed, aee int32
	var BK, aef, aeg, aeh, BL, aei, aej, aek, i0, BM, ael, aem, aen, aeo, bU, aep int32
	var aeq, i1, aer, aes, aet, BN, aeu, aev, BO, BP, BQ, BR, eF, BS, BT, aew int32
	var aex, aey, nU, i2, aez, aeA, aeB, aeC, dd, aeD, i3, aeE, aeF, aeG, BU, aeH int32
	var aeI, BV, BW, BX, BY, eG, BZ, aeJ, aeK, aeL, i4, B0, aeM, aeN, aeO, aeP int32
	var de, aeQ, i5, aeR, aeS, aeT, B1, aeU, aeV, B2, B3, B4, B5, aeW, aeX, eH int32
	var aeY, B6, B7, B8, B9, aeZ, ae0, ae1, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch int32
	var Ci, Cj, lj, ae2, Ck, ae3, ae4, t, bp, Cl, ae5, ae6, ae7, ae8, Cm, ae9 int32
	var afa, afb, afc, nV, afd, afe, aff, afg, bi, Cn, Co, afh, afi, afj, Cp, Cq int32
	var afk, afl, afm, Cr, Cs, afn, afo, afp, Ct, Cu, afq, afr, afs, Cv, Cw, aft int32
	var afu, afv, Cx, i6, afw, afx, afy, afz, bV, nW, afA, Cy, Cz, CA, CB, CC int32
	var CD, afB, afC, afD, CE, afE, afF, CF, CG, CH, df, CI, CJ, CK, afG, afH int32
	var afI, CL, i7, afJ, afK, afL, afM, fL, afN, i8, CM, afO, afP, fM, CN, CO int32
	var afQ, afR, afS, CP, afT, afU, CQ, CR, CS, eI, CT, CU, afV, afW, afX, i9 int32
	var CV, afY, afZ, af0, af1, fN, af2, ja, CW, af3, af4, fO, CX, CY, af5, af6 int32
	var af7, CZ, af8, af9, C0, C1, C2, C3, dg, C4, aga, agb, agc, C5, agd, age int32
	var agf, jb, C6, agg, agh, agi, agj, dh, agk, jc, agl, agm, agn, C7, ago, agp int32
	var C8, C9, Da, Db, di, Dc, Dd, agq, agr, ags, nX, De, agt, agu, agv, jd int32
	var agw, agx, agy, agz, dj, agA, je, agB, agC, agD, Df, agE, agF, Dg, Dh, Di int32
	var Dj, Dk, dk, Dl, agG, agH, agI, Dm, agJ, agK, agL, jf, agM, agN, agO, agP int32
	var bW, agQ, agR, nY, Dn, jg, agS, agT, agU, Do, agV, agW, Dp, Dq, Dr, Ds int32
	var dl, Dt, Du, agX, agY, agZ, nZ, Dv, ag0, ag1, ag2, jh, ag3, ag4, ag5, ag6 int32
	var dm, ag7, ji, ag8, ag9, aha, Dw, ahb, ahc, Dx, Dy, Dz, DA, DB, eJ, DC int32
	var ahd, ahe, ahf, jj, ahg, ahh, ahi, ahj, dn, ahk, jk, ahl, ahm, ahn, DD, aho int32
	var ahp, DE, DF, DG, DH, eK, DI, DJ, ahq, ahr, ahs, n0, jl, aht, ahu, ahv int32
	var ahw, do, ahx, jm, ahy, ahz, ahA, DK, ahB, ahC, DL, DM, DN, DO, DP, ahD int32
	var ahE, DQ, ahF, fP, ahG, DR, ahH, ahI, ahJ, DS, DT, DU, DV, ahK, ahL, dp int32
	var ahM, ahN, gL, ahO, gM, DW, DX, ahP, gN, DY, DZ, D0, gO, D1, D2, D3 int32
	var D4, D5, aQ, D6, D7, D8, aw, lk, D9, Ea, aR, jn, n1, Eb, ahQ, ahR int32
	var ap, Ec, ahS, ahT, Ed, Ee, Ef, bq, bX, Eg, ahU, ahV, ahW, Eh, ahX, ahY int32
	var ahZ, Ei, ah0, ah1, ah2, jo, Ej, ah3, ah4, ah5, ah6, bY, ah7, ah8, jp, ah9 int32
	var aia, aib, Ek, aic, aid, El, Em, En, Eo, eL, Ep, aie, aif, aig, jq, aih int32
	var aii, aij, aik, dq, ail, jr, aim, ain, aio, Eq, aip, aiq, Er, Es, Et, Eu int32
	var air, ais, eM, ait, Ev, Ew, Ex, aiu, aiv, aiw, n2, Ey, Ez, EA, EB, EC int32
	var ED, EE, EF, aix, aiy, fQ, aiz, gP, EG, gQ, EH, EI, EJ, EK, EL, aS int32
	var EM, EN, EO, ll, z, js, EP, EQ, I, n3, ER, aiA, aiB, f, aiC, aiD int32
	var ES, ET, bF, EU, aiE, aiF, aiG, EV, aiH, aiI, aiJ, EW, aiK, aiL, aiM, EX int32
	var aiN, aiO, aiP, jt, EY, aiQ, aiR, aiS, aiT, bZ, aiU, aiV, n4, EZ, ju, aiW int32
	var aiX, aiY, E0, aiZ, ai0, E1, E2, E3, E4, lm, eN, E5, ai1, ai2, ai3, jv int32
	var E6, ai4, ai5, ai6, ai7, fR, ai8, jw, E7, ai9, aja, fS, E8, E9, ajb, ajc int32
	var ajd, Fa, aje, ajf, Fb, Fc, Fd, Fe, n5, eO, Ff, ajg, ajh, aji, jx, Fg int32
	var ajj, ajk, ajl, ajm, dr, ajn, jy, ajo, ajp, ajq, Fh, ajr, ajs, Fi, Fj, Fk int32
	var Fl, n6, eP, Fm, ajt, aju, ajv, jz, Fn, ajw, ajx, ajy, ajz, ds, ajA, jA int32
	var ajB, ajC, ajD, Fo, ajE, ajF, Fp, Fq, Fr, Fs, n7, eQ, Ft, ajG, ajH, ajI int32
	var jB, Fu, ajJ, ajK, ajL, ajM, dt, ajN, jC, ajO, ajP, ajQ, Fv, ajR, ajS, Fw int32
	var Fx, Fy, Fz, n8, du, FA, ajT, ajU, ajV, FB, ajW, ajX, ajY, jD, FC, ajZ int32
	var aj0, aj1, aj2, dv, aj3, jE, aj4, aj5, aj6, FD, aj7, aj8, FE, FF, FG, FH int32
	var n9, eR, FI, aj9, aka, akb, jF, FJ, akc, akd, ake, akf, dw, akg, jG, akh int32
	var aki, akj, FK, akk, akl, FL, FM, FN, FO, oa, dx, FP, akm, akn, ako, FQ int32
	var akp, akq, akr, jH, FR, aks, akt, aku, akv, dy, akw, jI, akx, aky, akz, FS int32
	var akA, akB, FT, FU, FV, FW, ob, dz, FX, akC, akD, akE, FY, akF, akG, akH int32
	var jJ, FZ, akI, akJ, akK, akL, dA, akM, jK, akN, akO, akP, F0, akQ, akR, F1 int32
	var F2, F3, F4, oc, eS, F5, akS, akT, akU, jL, F6, akV, akW, akX, akY, dB int32
	var akZ, jM, ak0, ak1, ak2, F7, ak3, ak4, F8, F9, Ga, Gb, od, eT, Gc, ak5 int32
	var ak6, ak7, jN, Gd, ak8, ak9, ala, alb, dC, alc, jO, ald, ale, alf, Ge, alg int32
	var alh, Gf, Gg, Gh, Gi, oe, dD, Gj, ali, alj, alk, Gk, all, alm, aln, jP int32
	var Gl, alo, alp, alq, alr, dE, als, jQ, alt, alu, alv, Gm, alw, alx, Gn, Go int32
	var Gp, Gq, of, eU, Gr, aly, alz, alA, jR, Gs, alB, alC, alD, alE, dF, alF int32
	var jS, alG, alH, alI, Gt, alJ, alK, Gu, Gv, Gw, Gx, Gy, alL, alM, fT, alN int32
	var Gz, alO, alP, alQ, GA, GB, GC, GD, GE, GF, GG, GH, GI, alR, alS, gR int32
	var aT, ln, lo, GJ, GK, GL, GM, lp, W, GN, GO, GP, aq, GQ, GR, alT int32
	var GS, J, alU, alV, GT, GU, b0, GV, alW, alX, alY, GW, alZ, al0, al1, GX int32
	var al2, al3, al4, jT, GY, al5, al6, al7, al8, dG, al9, jU, ama, amb, amc, GZ int32
	var amd, ame, G2, G4, Ha, Hb, dH, Hc, amf, amg, amh, Hd, ami, amj, amk, jV int32
	var He, aml, amm, amn, amo, dI, amp, jW, amq, amr, ams, Hf, amt, amu, Hg, Hh int32
	var Hi, Hj, dJ, Hk, amv, amw, amx, Hl, amy, amz, amA, jX, Hm, amB, amC, amD int32
	var amE, dK, amF, jY, amG, amH, amI, Hn, amJ, amK, Ho, Hp, Hq, Hr, dL, Hs int32
	var amL, amM, amN, Ht, amO, amP, amQ, jZ, Hu, amR, amS, amT, amU, dM, amV, j0 int32
	var amW, amX, amY, Hv, amZ, am0, Hw, Hx, Hy, Hz, eV, HA, HB, am1, am2, am3 int32
	var og, j1, am4, am5, am6, am7, fU, am8, j2, HC, am9, ana, fV, HD, HE, anb int32
	var anc, and, HF, ane, anf, HG, HH, HI, HJ, b1, HK, ang, anh, ani, HL, anj int32
	var ank, anl, HM, anm, ann, ano, j3, HN, anp, anq, anr, ans, dN, ant, j4, anu int32
	var anv, anw, HO, anx, anz, HP, HQ, HR, dO, HS, anA, anB, anC, HT, anD, anE int32
	var anF, j5, HU, anG, anH, anI, anJ, dP, anK, j6, anL, anM, anN, HV, anO, anP int32
	var HW, HX, HY, HZ, bG, H0, anQ, anR, anS, H1, anT, anU, anV, H2, anW, anX int32
	var anY, j7, anZ, an0, an1, an2, dQ, H3, an3, j8, an4, an5, an6, H4, an7, an8 int32
	var H5, H6, H7, dR, H8, an9, aoa, aob, H9, aoc, aod, aoe, j9, Ia, aof, aog int32
	var aoh, aoi, dS, aoj, ka, aok, aol, aom, Ib, aon, aoo, Ic, Id, Ie, If, aop int32
	var aoq, fW, aor, Ig, Ih, aos, aot, aou, Ii, Ij, Ik, Il, Im, In, Io, Ip int32
	var lq, aov, Iq, aow, aox, g, S, eW, Ir, aoy, aoz, aoA, aoB, aoC, aoD, Is int32
	var aoE, aoF, It, Iu, Iv, Iw, eX, Ix, aoG, aoH, aoI, kb, Iy, aoJ, aoK, aoL int32
	var aoM, bH, aoN, aoO, aoP, oh, Iz, kc, aoQ, aoR, aoS, IA, aoT, aoU, IB, IC int32
	var ID, IE, b2, IF, aoV, aoW, aoX, IG, aoY, aoZ, ao0, IH, ao1, ao2, ao3, kd int32
	var II, ao4, ao5, ao6, ao7, dT, ao8, ke, ao9, apa, apb, IJ, apc, apd, IK, IL int32
	var IM, IN, dU, IO, ape, apf, apg, IP, aph, api, apj, kf, IQ, apk, apl, apm int32
	var apn, dV, apo, kg, app, apq, apr, IR, aps, apt, IS, IT, IU, IV, dW, IW int32
	var apu, apv, apw, IX, apx, apy, apz, kh, IY, apA, apB, apC, apD, dX, apE, ki int32
	var apF, apG, apH, IZ, apI, apJ, I0, I1, I2, I3, dY, I4, apK, apL, apM, I5 int32
	var apN, apO, apP, kj, I6, apQ, apR, apS, apT, dZ, apU, kk, apV, apW, apX, I7 int32
	var apY, apZ, I8, I9, Ja, Jb, b3, Jc, ap0, ap1, ap2, Jd, ap3, ap4, ap5, Je int32
	var ap6, ap7, ap8, kl, Jf, ap9, aqa, aqb, aqc, d0, aqd, km, aqe, aqf, aqg, Jg int32
	var aqh, aqi, Jh, Ji, Jj, Jk, d1, Jl, aqj, aqk, aql, Jm, aqm, aqn, aqo, kn int32
	var Jn, aqp, aqq, aqr, aqs, d2, aqt, ko, aqu, aqv, aqw, Jo, aqx, aqy, Jp, Jq int32
	var Jr, Js, eY, Jt, aqz, aqA, aqB, kp, Ju, aqC, aqD, aqE, aqF, d3, aqG, kq int32
	var aqH, aqI, aqJ, Jv, aqK, aqL, Jw, Jx, Jy, Jz, eZ, JA, aqM, aqN, aqO, kr int32
	var JB, aqP, aqQ, aqR, aqS, d4, aqT, ks, aqU, aqV, aqW, JC, aqX, aqY, JD, JE int32
	var JF, JG, JH, aqZ, aq0, aq1, e0, oi, JI, aq2, JJ, JK, JL, JM, aq3, aq4 int32
	var aq5, JN, JO, JP, JQ, gS, JR, JS, aq6, aq7, aq8, JT, JU, oj, ok, ol int32
	var JV, om, on, oo, op, JW, JX, JY, JZ, J0, J1, fX, fY, fZ, b4, J2 int32
	var J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, bc, bd, be, bf, Ke int32
	var Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq, Kr, oq, or, lr int32
	var Ks, Kt, kt, Ku, ls, Kv, Kw, Kx, Ky, Kz, lt, KA, d5, d6, d7, d8 int32
	var d9, os, gT, gU, gV, gW, gX, gY, KB, KC, KD, KE, ot, KF, KG, KH int32
	var ou, KI, KJ, ov, ow, KK, KL, KM, KN, ox, lu, KO, KP, KQ, KR, KS int32
	var KT, ax, ay, az, aA, a0, a1, a2, a3, a4, KU, KV, KW, oy, KX, KY int32
	var KZ, K0, ar, as, at, K1, K2, K3, K4, K5, K6, lv, K7, lw, lx, ly int32
	var K8, K9, La, Lb, Lc, Ld, oz, oA, Le, oB, oC, oD, Lf, oE, oF, oG int32
	var Lg, lz, lA, lB, Lh, oH, oI, Li, Lj, Lk, Ll, Lm, Ln, br, bs, oJ int32
	var Lo, Lp, bI, e1, e2, e3, e4, oK, ea, eb, ec, ed, oL, aU, aV, aW int32
	var oM, bu, bv, bw, bx, by, bz, Lq, oN, K, L, N, O, P, Q, Lr int32
	var Ls, Lt, Lu, X, Y, Z, aa, a5, a6, a7, a8, a9, Lv, bJ, bK, bL int32
	var bM, Lw, ee, ef, oO, oP, oQ, oR, Lx, lC, lD, lE, lF, lG, lH, Ly int32
	var Lz, LA, LB, LC, f0, f1, f2, f3, f4, LD, LE, LF, LG, LH, LI, eg int32
	var eh, ei, ej, ek, el, em, l, n, o, p, q, i, r, s, LJ, LK int32
	var A, B, C, D, E, F, G, LL, LM, ku, kv, kw, kx, ky, kz, kA int32
	var kB, aB, aC, aD, aE, aF, aG, aH, aI, LN, LO, kC, kD, kE, kF, kG int32
	var kH, kI, ac, ad, ae, af, ag, ah, ai, LP, LQ, kJ, kK, kL, kM, kN int32
	var kO, aj, ak, al, am, an, ao, LR, LS, f5, f6, f7, f8, f9, LT, LU int32
	var LV, LW, LX, aq9, ara, arb, oS, oT, LY, LZ, v, u, w, arc, L0, ard int32
	var are, oU, L3, lI, arf, L5, L7, arg, arh, ari, arj, en, ark, arl, Ma, oV int32
	var oW int32
	var arm, arn, aro, arp, arq, arr, ars, art int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mk, OM, Pm, PA, PP, P4, Qj, Qy, QN, Q2, Rh, Rw, RL, R0, Si, Sy
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SO, S4, Tk, TA, TN, T0, T9, Uy, UT, Va, Vi, Vw, VJ, VW, V9, Wi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Wz, WM, W2, Xf, Xs, XF, XN, Yl, YB, YO, Y1, Ze, Zr, ZH, ZX, aaa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aan, aaD, aaQ, aaY, abo, abE, abX, acb, acr, acE, acX, adh, adA, adT, ad1, aep
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aeq, aeD, aeQ, aeY, afA, afN, af2, agk, agA, agQ, ag7, ahk, ahx, ahG, ah7, ah8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ail, ait, aiU, ai8, ajn, ajA, ajN, aj3, akg, akw, akM, akZ, alc, als, alF, alN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al9, amp, amF, amV, am8, ant, anK, an3, aoj, aor, aoN, aoO, ao8, apo, apE, apU
	_, _, _, _, _ = aqd, aqt, aqG, aqT, aq2
	Mb = m.G0
	b = Mb - 256
	m.G0 = b
	Mc = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[11])))
	if oX == 0 {
		goto g9
	}
	if oX != l0 {
		goto ha
	}
	oV = 0
	oW = b
ci:
	m.G0 = oW + 256
	return oV
g9:
	oY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oY {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oY + 1
hb:
	oZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[11]))) = l0
	kP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[12]))) = kP
	lJ = 0
	if kP != 0 {
		goto hc
	}
	v = lJ
	u = b
	w = 1
b:
	arc = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(arc)+uint32(_consts[11])))
	if L0 == 0 {
		goto hd
	}
	ard = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[12])))
	if v^1|base.B2i32(are == 0) != 0 {
		lI = L0
		goto he
	}
	oU = m.G1
	Fn5898(m, oU+19779, w, oU+1745)
	a = m.M
	L3 = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[11])))
	if L3 == 0 {
		en = u
		goto x
	}
	lI = L3
he:
	arf = m.G1
	*(*int32)(unsafe.Add(a, uint32(arf)+uint32(_consts[11]))) = 0
	L5 = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < L5 {
		en = u
		goto x
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = L7
	if L7 != 0 {
		en = u
		goto x
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
	en = u
x:
	ark = m.G1
	arl = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[11])))
	if arl != 0 {
		goto hf
	}
	Ma = -1
hg:
	oV = Ma
	oW = en
	goto ci
ha:
	Md = m.G1
	Me = m.G6
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)))
	m.Env.PyErr_SetString(m, Mf, Md+100981)
	a = m.M
	oV = -1
	oW = b
	goto ci
hc:
	o0 = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < o0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = o0 + 1
hh:
	o1 = m.G1
	o2 = m.Env.PyImport_AddModuleRef(m, o1+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[13]))) = o2
	if o2 == 0 {
		v = lJ
		u = b
		w = 1
		goto b
	}
	o3 = m.G1
	o4 = m.Env.PyImport_AddModuleRef(m, o3+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[14]))) = o4
	if o4 == 0 {
		v = lJ
		u = b
		w = 1
		goto b
	}
	o5 = 0
	lK = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[11])))
	Mh = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[13])))
	Mi = m.Env.PyObject_SetAttrString(m, Mg, lK+84169, Mh)
	a = m.M
	if !(o5 <= Mi) {
		v = o5
		u = b
		w = 1
		goto b
	}
	Mj = m.G7
	lL = *(*int32)(unsafe.Add(a, uint32(Mj)))
	if lL&-65536 == 51314688 {
		goto hi
	}
	o6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(lL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(lL)>>(uint(o6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lM + 19784
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lM + 46433
	o7 = b + 48
	Mk = m.Env.PyOS_snprintf(m, o7, int32(200), lM+68343, b+o6)
	a = m.M
	o8 = 1
	lN = 0
	Ml = m.Env.PyErr_WarnEx(m, lN, o7, o8)
	a = m.M
	if Ml < lN {
		v = lN
		u = b
		w = o8
		goto b
	}
hi:
	o9 = 0
	Mm = m.G1
	pa = m.Env.PyTuple_New(m, o9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[15]))) = pa
	if pa == 0 {
		v = o9
		u = b
		w = 1
		goto b
	}
	pb = 0
	pc = m.G1
	pd = m.Env.PyBytes_FromStringAndSize(m, pc+104833, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[16]))) = pd
	if pd == 0 {
		v = pb
		u = b
		w = 1
		goto b
	}
	pe = 0
	pf = m.G1
	pg = m.Env.PyUnicode_FromStringAndSize(m, pf+104833, pe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[17]))) = pg
	if pg == 0 {
		v = pe
		u = b
		w = 1
		goto b
	}
	lO = 0
	bg = m.Env.PyBytes_FromStringAndSize(m, lO, int32(10513))
	a = m.M
	if bg == lO {
		v = lO
		u = b
		w = 1
		goto b
	}
	gZ = bg + 16
	ph = 0
	pi = ph
	lP = ph
hj:
	Mn = m.G1
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(Mn+430432+lP))))
	ga = pi
	kQ = Mo | 65280
	e5 = lP + 1
hk:
	if kQ&1 == 0 {
		goto hl
	}
	Mp = m.G1
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(Mp+430432+e5))))
	*(*uint8)(unsafe.Add(a, uint32(gZ+ga))) = uint8(Mq)
	pj = 1
	kS = ga + pj
	kT = e5 + pj
hm:
	if 10513 <= uint32(kS) {
		goto hn
	}
	if kQ&512 == 0 {
		pi = kS
		lP = kT
		goto hj
	}
	ga = kS
	kQ = int32(uint32(kQ) >> 1)
	e5 = kT
	goto hk
hn:
	if kT != 6419 {
		goto ho
	}
	lU = 0
	lV = lU
	kU = lU
	lW = lU
hp:
	Mu = m.G1
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(Mu+428384+kU))))
	po = 0
	kV = m.Env.PyUnicode_DecodeUTF8(m, gZ+lV, pn, po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kV
	if kV == po {
		kW = kV
		goto cj
	}
	if uint32(lW) < 86 {
		kW = kV
		goto cj
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kW = Mv
cj:
	if kW != 0 {
		goto hq
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pp {
		goto ck
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pq
	if pq != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ck:
	v = 0
	u = b
	w = 1
	goto b
hl:
	pk = e5 + 2
	Mr = m.G1
	pl = Mr + 430432 + e5
	pm = int32(*(*int8)(unsafe.Add(a, uint32(pl))))
	lQ = pm & 255
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(pl+1))))
	if pm <= -1 {
		goto hr
	}
	lR = pk
	kR = g0
	lS = lQ
cl:
	lT = kR + 3
	if lT == 0 {
		goto hs
	}
	base.MemoryCopy(m, gZ+ga, gZ+(ga-(lS+kR))+-3, lT)
hs:
	kS = lT + ga
	kT = lR
	goto hm
hr:
	if !(base.I32_extend8_s(g0) < 0) {
		lR = pk
		kR = g0 & 31
		lS = g0<<2&384 + lQ
		goto cl
	}
	Ms = m.G1
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(Ms+430432+e5+2))))
	lR = e5 + 3
	kR = Mt
	lS = g0<<7&16256 + lQ
	goto cl
ho:
	aq9 = m.G1
	ara = m.G6
	arb = *(*int32)(unsafe.Add(a, uint32(ara)))
	m.Env.PyErr_SetString(m, arb, aq9+67512)
	a = m.M
	oS = 1
	oT = 0
	LY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < LY {
		v = oT
		u = b
		w = oS
		goto b
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = LZ
	if LZ != 0 {
		v = oT
		u = b
		w = oS
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	v = oT
	u = b
	w = oS
	goto b
ht:
	lX = pr
	kX = -352
hu:
	pt = m.G1
	Mx = int32(*(*uint16)(unsafe.Add(a, uint32(pt+430080+kX+352))))
	pu = Mx & 511
	pv = m.Env.PyBytes_FromStringAndSize(m, gZ+lX, pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pt+925908+kX+2688))) = pv
	if pv != 0 {
		goto hv
	}
	lY = 1
	lZ = 0
	pw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pw {
		v = lZ
		u = b
		w = lY
		goto b
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = px
	if px != 0 {
		v = lZ
		u = b
		w = lY
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	v = lZ
	u = b
	w = lY
	goto b
hq:
	Mw = m.G1
	*(*int32)(unsafe.Add(a, uint32(Mw+925908+kU+652))) = kW
	pr = lV + pn
	ps = lW + 1
	if ps != 421 {
		lV = pr
		kU = kU + 4
		lW = ps
		goto hp
	}
	goto ht
hw:
	pz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pz {
		goto cm
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pA
	if pA != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cm:
	l1 = 652
hx:
	l2 = 1
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My+925908+l1)))
	MA = m.Env.PyObject_Hash(m, Mz)
	a = m.M
	if MA == -1 {
		goto hy
	}
	pB = l1 + 4
	if pB == 2688 {
		goto hz
	}
	l1 = pB
	goto hx
hv:
	py = kX + 4
	if py != 0 {
		lX = lX + pu
		kX = py
		goto hu
	}
	goto hw
hz:
	eo = 0
	MB = m.G1
	pC = m.Env.PyLong_FromLong(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[18]))) = pC
	if pC == eo {
		v = eo
		u = b
		w = l2
		goto b
	}
	MC = m.G1
	pD = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[19]))) = pD
	if pD == 0 {
		v = eo
		u = b
		w = l2
		goto b
	}
	g1 = 1
	MD = m.G1
	pE = m.Env.PyLong_FromLong(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[20]))) = pE
	if pE == 0 {
		v = eo
		u = b
		w = g1
		goto b
	}
	ME = m.G1
	pF = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[21]))) = pF
	if pF == 0 {
		v = eo
		u = b
		w = g1
		goto b
	}
	MF = m.G1
	pG = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[22]))) = pG
	if pG == 0 {
		v = eo
		u = b
		w = g1
		goto b
	}
	MG = m.G1
	pH = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[23]))) = pH
	if pH == 0 {
		v = eo
		u = b
		w = g1
		goto b
	}
	pI = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if pI == 0 {
		goto G
	}
	MH = m.G1
	g2 = m.Env.PyUnicode_FromStringAndSize(m, MH+94257, int32(9))
	a = m.M
	if g2 == 0 {
		goto G
	}
	g3 = m.Env.PyObject_GetItem(m, pI, g2)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < pJ {
		goto cn
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = pK
	if pK != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
cn:
	if g3 == 0 {
		goto G
	}
	pL = m.Env.PyObject_IsTrue(m, g3)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < pM {
		goto co
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = pN
	if pN != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
co:
	if pL == -1 {
		goto G
	}
	MI = m.G1
	*(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[24]))) = pL
hA:
	ML = m.Env.PyErr_Occurred(m)
	a = m.M
	if ML != 0 {
		goto j
	}
	MM = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = MM
	pP = 1
	g4 = m.Env.PyTuple_Pack(m, pP, b)
	a = m.M
	if g4 == 0 {
		goto hB
	}
	pQ = m.G1
	pR = Fn5875(m, 0, pQ+764696, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[25]))) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < pS {
		l3 = pR
		goto hC
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = pT
	if pT != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
hD:
	MN = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[25])))
	l3 = MO
hC:
	if l3 != 0 {
		pU = l3
		goto cp
	}
hB:
	MP = m.Env.PyErr_Occurred(m)
	a = m.M
	if MP == 0 {
		goto hE
	}
	v = pP
	u = b
	w = 1
	goto b
hy:
	v = 0
	u = b
	w = l2
	goto b
G:
	pO = 1
	MJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[24]))) = pO
	MK = m.Env.PyErr_Occurred(m)
	a = m.M
	if MK == 0 {
		goto hA
	}
	v = pO
	u = b
	w = 1
	goto b
j:
	LX = 1
	v = LX
	u = b
	w = LX
	goto b
cp:
	pV = m.G1
	pW = 0
	pX = Fn5875(m, pU, pV+764776, pW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[26]))) = pX
	if pX == pW {
		goto hF
	}
	pY = m.G1
	pZ = 0
	p0 = Fn5875(m, pZ, pY+764796, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[27]))) = p0
	if p0 != 0 {
		goto hG
	}
hF:
	MS = m.Env.PyErr_Occurred(m)
	a = m.M
	if MS != 0 {
		goto j
	}
hG:
	MT = m.Env.PyErr_Occurred(m)
	a = m.M
	if MT != 0 {
		goto j
	}
	MU = m.Env.PyErr_Occurred(m)
	a = m.M
	if MU != 0 {
		goto j
	}
	l4 = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[25])))
	p1 = Fn5875(m, MV, l4+765376, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[28]))) = p1
	if p1 != 0 {
		goto hH
	}
	MW = m.Env.PyErr_Occurred(m)
	a = m.M
	if MW != 0 {
		goto j
	}
hH:
	MX = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[29])))
	if MY == 0 {
		goto hI
	}
	l5 = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[11])))
	M0 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[30])))
	M1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[31])))
	M2 = m.Env.PyObject_SetAttr(m, MZ, M0, M1)
	a = m.M
	if M2 < 0 {
		goto j
	}
hI:
	l6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if l6 == 0 {
		goto j
	}
	M3 = m.G1
	M4 = m.Env.PyDict_GetItemString(m, l6, M3+19784)
	a = m.M
	if M4 != 0 {
		goto hJ
	}
	p2 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[11])))
	M6 = m.Env.PyDict_SetItemString(m, l6, p2+19784, M5)
	a = m.M
	if M6 < 0 {
		goto j
	}
hJ:
	M7 = Fn5876(m)
	a = m.M
	if M7 < 0 {
		goto j
	}
	M8 = Fn5877(m)
	a = m.M
	if M8 < 0 {
		goto j
	}
	M9 = Fn5878(m)
	a = m.M
	if M9 < 0 {
		goto j
	}
	Na = Fn5879(m)
	a = m.M
	if Na < 0 {
		goto j
	}
	Nb = Fn5880(m)
	a = m.M
	if Nb < 0 {
		goto j
	}
	Nc = Fn5881(m)
	a = m.M
	if Nc < 0 {
		goto j
	}
	Nd = Fn5882(m)
	a = m.M
	if Nd < 0 {
		goto j
	}
	Ne = Fn5883(m)
	a = m.M
	if Ne < 0 {
		goto j
	}
	Nf = Fn5884(m)
	a = m.M
	if Nf < 0 {
		goto j
	}
	Ng = Fn5885(m)
	a = m.M
	if Ng < 0 {
		goto j
	}
	j = 1
	l7 = 0
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[32])))
	gb = Fn5886(m, Ni, l7, l7)
	a = m.M
	if gb != 0 {
		goto hK
	}
	v = j
	u = b
	w = 3
	goto b
hE:
	MQ = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[25])))
	pU = MR
	goto cp
hK:
	p3 = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[12])))
	Nk = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[32])))
	Nl = m.Env.PyDict_SetItem(m, Nj, Nk, gb)
	a = m.M
	if 0 <= Nl {
		goto hL
	}
	Lz = 3
	LA = l7
	LB = gb
hM:
	LC = 0
	f0 = Lz
	f1 = LC
	f2 = LA
	f3 = LB
	f4 = LC
B:
	LD = f0
	LE = f1
	LF = f2
	LG = 0
	LH = f3
	LI = f4
hN:
	eg = LD
	eh = LE
	ei = LF
	ej = LG
	ek = LH
	el = LI
	em = 0
y:
	l = eg
	n = 0
	o = eh
	p = ei
	q = ej
	i = ek
	r = el
	s = em
a:
	LJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < LJ {
		goto cq
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = LK
	if LK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cq:
	if n == 0 {
		ku = j
		kv = b
		kw = l
		kx = o
		ky = p
		kz = q
		kA = r
		kB = s
		goto W
	}
	A = l
	B = n
	C = o
	D = p
	E = q
	F = r
	G = s
c:
	LL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < LL {
		ku = j
		kv = b
		kw = A
		kx = C
		ky = D
		kz = E
		kA = F
		kB = G
		goto W
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = LM
	if LM != 0 {
		ku = j
		kv = b
		kw = A
		kx = C
		ky = D
		kz = E
		kA = F
		kB = G
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ku = j
	kv = b
	kw = A
	kx = C
	ky = D
	kz = E
	kA = F
	kB = G
W:
	if kB == 0 {
		kC = ku
		kD = kv
		kE = kw
		kF = kx
		kG = ky
		kH = kz
		kI = kA
		goto X
	}
	aB = ku
	aC = kv
	aD = kw
	aE = kx
	aF = ky
	aG = kz
	aH = kA
	aI = kB
n:
	LN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < LN {
		kC = aB
		kD = aC
		kE = aD
		kF = aE
		kG = aF
		kH = aG
		kI = aH
		goto X
	}
	LO = LN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = LO
	if LO != 0 {
		kC = aB
		kD = aC
		kE = aD
		kF = aE
		kG = aF
		kH = aG
		kI = aH
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	kC = aB
	kD = aC
	kE = aD
	kF = aE
	kG = aF
	kH = aG
	kI = aH
X:
	if kH == 0 {
		kJ = kC
		kK = kD
		kL = kE
		kM = kF
		kN = kG
		kO = kI
		goto Y
	}
	ac = kC
	ad = kD
	ae = kE
	af = kF
	ag = kG
	ah = kH
	ai = kI
g:
	LP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < LP {
		kJ = ac
		kK = ad
		kL = ae
		kM = af
		kN = ag
		kO = ai
		goto Y
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = LQ
	if LQ != 0 {
		kJ = ac
		kK = ad
		kL = ae
		kM = af
		kN = ag
		kO = ai
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	kJ = ac
	kK = ad
	kL = ae
	kM = af
	kN = ag
	kO = ai
Y:
	if kO == 0 {
		f5 = kJ
		f6 = kK
		f7 = kL
		f8 = kM
		f9 = kN
		goto Z
	}
	aj = kJ
	ak = kK
	al = kL
	am = kM
	an = kN
	ao = kO
h:
	LR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < LR {
		f5 = aj
		f6 = ak
		f7 = al
		f8 = am
		f9 = an
		goto Z
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = LS
	if LS != 0 {
		f5 = aj
		f6 = ak
		f7 = al
		f8 = am
		f9 = an
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	f5 = aj
	f6 = ak
	f7 = al
	f8 = am
	f9 = an
Z:
	if f8 == 0 {
		goto aa
	}
	LT = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < LT {
		goto aa
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = LU
	if LU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aa:
	if f9 == 0 {
		v = f5
		u = f6
		w = f7
		goto b
	}
	LV = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < LV {
		v = f5
		u = f6
		w = f7
		goto b
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = LW
	if LW != 0 {
		v = f5
		u = f6
		w = f7
		goto b
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	v = f5
	u = f6
	w = f7
	goto b
hL:
	p4 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < p4 {
		goto cr
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = p5
	if p5 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
cr:
	e6 = m.G1
	arm = *(*int64)(unsafe.Add(a, uint32(e6)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = arm
	arn = *(*int64)(unsafe.Add(a, uint32(e6)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = arn
	Nm = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Nm
	Nn = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nn
	No = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = No
	Np = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Np
	Nq = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[39])))
	gc = Fn5886(m, Nq, b+48, 8)
	a = m.M
	if gc == 0 {
		v = j
		u = b
		w = 4
		goto b
	}
	gd = m.G1
	aro = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aro
	arp = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = arp
	Nr = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Nr
	Ns = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ns
	Nt = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Nt
	Nu = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Nu
	l8 = 0
hO:
	p6 = *(*int32)(unsafe.Add(a, uint32(b+48+l8)))
	ge = Fn5887(m, gc, p6)
	a = m.M
	if ge == 0 {
		goto cs
	}
	Nv = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[12])))
	Nx = m.Env.PyDict_SetItem(m, Nw, p6, ge)
	a = m.M
	if Nx < 0 {
		goto cs
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < p7 {
		goto ct
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = p8
	if p8 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ct:
	p9 = l8 + 4
	if p9 != 32 {
		l8 = p9
		goto hO
	}
	qa = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < qa {
		goto cu
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = qb
	if qb != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
cu:
	qc = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ny
	Nz = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[41])))
	e7 = Fn5886(m, Nz, b+48, 1)
	a = m.M
	if e7 != 0 {
		goto hP
	}
	v = 1
	u = b
	w = 5
	goto b
H:
	Ly = 0
	l = lC
	n = lD
	o = lE
	p = lF
	q = Ly
	i = lG
	r = lH
	s = Ly
	goto a
ab:
	Lx = 0
	lC = oO
	lD = oP
	lE = Lx
	lF = oQ
	lG = oR
	lH = Lx
	goto H
hP:
	qd = 5
	NA = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[40])))
	gf = Fn5887(m, e7, qe)
	a = m.M
	if gf == 0 {
		ee = qd
		ef = e7
		goto u
	}
	qf = 0
	NB = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[12])))
	ND = m.Env.PyDict_SetItem(m, NC, qe, gf)
	a = m.M
	if ND < qf {
		bJ = qd
		bK = gf
		bL = e7
		bM = qf
		goto r
	}
	qg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < qg {
		goto cv
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = qh
	if qh != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
cv:
	qi = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < qi {
		goto cw
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = qj
	if qj != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cw:
	NE = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	e8 = Fn5886(m, qk, b+48, 1)
	a = m.M
	if e8 != 0 {
		goto hQ
	}
	v = 1
	u = b
	w = 6
	goto b
cs:
	oO = 4
	oP = ge
	oQ = 0
	oR = gc
	goto ab
u:
	Lz = ee
	LA = 0
	LB = ef
	goto hM
r:
	Lw = 0
	lC = bJ
	lD = bK
	lE = Lw
	lF = Lw
	lG = bL
	lH = bM
	goto H
hQ:
	ql = 6
	NF = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[42])))
	gg = Fn5887(m, e8, qm)
	a = m.M
	if gg == 0 {
		ee = ql
		ef = e8
		goto u
	}
	qn = 0
	NG = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[12])))
	NI = m.Env.PyDict_SetItem(m, NH, qm, gg)
	a = m.M
	if NI < qn {
		bJ = ql
		bK = gg
		bL = e8
		bM = qn
		goto r
	}
	qo = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qo {
		goto cx
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = qp
	if qp != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cx:
	qq = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < qq {
		goto cy
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = qr
	if qr != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cy:
	gh = m.G1
	arq = *(*int64)(unsafe.Add(a, uint32(gh)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = arq
	NJ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NJ
	NK = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NK
	NL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NL
	NM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NM
	NN = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[48])))
	gi = Fn5886(m, NN, b+48, 6)
	a = m.M
	if gi == 0 {
		v = 1
		u = b
		w = 7
		goto b
	}
	g5 = m.G1
	arr = *(*int64)(unsafe.Add(a, uint32(g5)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = arr
	NO = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NO
	NP = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NP
	NQ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = NQ
	NR = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NR
	l9 = 0
hR:
	qs = *(*int32)(unsafe.Add(a, uint32(b+48+l9)))
	gj = Fn5887(m, gi, qs)
	a = m.M
	if gj == 0 {
		goto cz
	}
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[12])))
	NU = m.Env.PyDict_SetItem(m, NT, qs, gj)
	a = m.M
	if NU < 0 {
		goto cz
	}
	qt = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qt {
		goto cA
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qu
	if qu != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
cA:
	qv = l9 + 4
	if qv != 24 {
		l9 = qv
		goto hR
	}
	qw = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < qw {
		goto cB
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = qx
	if qx != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
cB:
	g6 = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NV
	NW = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = NW
	NX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NX
	NY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = NY
	NZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[53])))
	aX = Fn5886(m, NZ, b+48, 4)
	a = m.M
	if aX != 0 {
		goto hS
	}
	v = 1
	u = b
	w = 8
	goto b
l:
	Lv = 0
	A = a5
	B = a6
	C = Lv
	D = Lv
	E = a7
	F = a8
	G = a9
	goto c
e:
	a5 = X
	a6 = Y
	a7 = Z
	a8 = 0
	a9 = aa
	goto l
cC:
	X = Ls
	Y = Lt
	Z = 0
	aa = Lu
	goto e
d:
	Lr = 0
	l = K
	n = L
	o = Lr
	p = Lr
	q = N
	i = O
	r = P
	s = Q
	goto a
cD:
	oN = 0
	eg = fc
	eh = oN
	ei = oN
	ej = ba
	ek = bj
	el = oN
	em = aY
	goto y
q:
	Lq = 0
	l = bu
	n = bv
	o = Lq
	p = Lq
	q = bw
	i = bx
	r = by
	s = bz
	goto a
cE:
	v = 1
	u = b
	w = 20
	goto b
k:
	oM = 0
	aB = j
	aC = b
	aD = aU
	aE = oM
	aF = aV
	aG = oM
	aH = oM
	aI = aW
	goto n
cF:
	v = 1
	u = b
	w = 24
	goto b
v:
	oL = 0
	eg = ea
	eh = oL
	ei = oL
	ej = oL
	ek = eb
	el = ec
	em = ed
	goto y
z:
	oK = 0
	eg = e1
	eh = oK
	ei = oK
	ej = oK
	ek = e2
	el = e3
	em = e4
	goto y
s:
	aU = bI
	aV = 0
	aW = c
	goto k
cG:
	Lp = 0
	aB = j
	aC = b
	aD = mh
	aE = Lp
	aF = Lp
	aG = eq
	aH = Lo
	aI = c
	goto n
p:
	oJ = 0
	aB = j
	aC = b
	aD = br
	aE = oJ
	aF = oJ
	aG = oJ
	aH = bs
	aI = c
	goto n
cH:
	Ln = 0
	aB = j
	aC = b
	aD = mn
	aE = Ln
	aF = Ln
	aG = er
	aH = Lm
	aI = c
	goto n
cI:
	Ll = 0
	aB = j
	aC = b
	aD = mt
	aE = Ll
	aF = Ll
	aG = es
	aH = Lk
	aI = c
	goto n
cJ:
	Lj = 0
	aB = j
	aC = b
	aD = mz
	aE = Lj
	aF = Lj
	aG = et
	aH = Li
	aI = c
	goto n
ac:
	oI = 0
	A = 120
	B = cc
	C = oI
	D = oI
	E = oI
	F = oH
	G = c
	goto c
I:
	Lh = 0
	aB = j
	aC = b
	aD = lz
	aE = Lh
	aF = lA
	aG = lB
	aH = Lh
	aI = c
	goto n
ad:
	Lg = 0
	aB = j
	aC = b
	aD = t3
	aE = Lg
	aF = Lg
	aG = ce
	aH = oG
	aI = c
	goto n
ae:
	oF = 0
	A = 163
	B = cg
	C = oF
	D = oF
	E = oF
	F = oE
	G = c
	goto c
af:
	Lf = 0
	aB = j
	aC = b
	aD = um
	aE = Lf
	aF = Lf
	aG = ci
	aH = oD
	aI = c
	goto n
ag:
	oC = 0
	A = 173
	B = ck
	C = oC
	D = oC
	E = oC
	F = oB
	G = c
	goto c
ah:
	Le = 0
	aB = j
	aC = b
	aD = uF
	aE = Le
	aF = Le
	aG = cm
	aH = oA
	aI = c
	goto n
cK:
	oz = 0
	A = 185
	B = eu
	C = oz
	D = oz
	E = oz
	F = Ld
	G = c
	goto c
cL:
	Lc = 0
	aB = j
	aC = b
	aD = uW
	aE = Lc
	aF = Lc
	aG = ev
	aH = Lb
	aI = c
	goto n
cM:
	La = 0
	A = 201
	B = bh
	C = La
	D = La
	E = aL
	F = au
	G = K9
	goto c
D:
	K9 = bB
	goto cM
J:
	K8 = 0
	l = lw
	n = bh
	o = K8
	p = lx
	q = aL
	i = ly
	r = au
	s = K8
	goto a
K:
	K7 = 0
	l = 209
	n = bh
	o = K7
	p = K7
	q = aL
	i = bt
	r = au
	s = lv
	goto a
cN:
	K6 = 0
	A = 213
	B = bh
	C = K6
	D = K6
	E = aL
	F = au
	G = K5
	goto c
ai:
	K5 = cr
	goto cN
cO:
	K4 = 0
	A = 235
	B = ew
	C = K4
	D = K4
	E = U
	F = K2
	G = K3
	goto c
f:
	K1 = 0
	ac = j
	ad = b
	ae = ar
	af = K1
	ag = K1
	ah = as
	ai = at
	goto g
cP:
	ar = K0
	as = U
	at = 0
	goto f
cQ:
	KZ = 0
	A = 242
	B = ex
	C = KZ
	D = KZ
	E = U
	F = KX
	G = KY
	goto c
cR:
	oy = 0
	A = 249
	B = KU
	C = oy
	D = oy
	E = KV
	F = oy
	G = KW
	goto c
m:
	lC = a0
	lD = a1
	lE = a2
	lF = 0
	lG = a3
	lH = a4
	goto H
i:
	a0 = ax
	a1 = ay
	a2 = 0
	a3 = az
	a4 = aA
	goto m
cS:
	KT = 0
	a5 = KQ
	a6 = KR
	a7 = KT
	a8 = KS
	a9 = KT
	goto l
cT:
	ar = 277
	as = KO
	at = KP
	goto f
L:
	K = 280
	L = e
	N = bP
	O = H
	P = y
	Q = lu
	goto d
aj:
	K = 308
	L = e
	N = ox
	O = H
	P = y
	Q = cN
	goto d
cU:
	K = 311
	L = e
	N = ey
	O = H
	P = y
	Q = KN
	goto d
cV:
	K = 314
	L = e
	N = KM
	O = H
	P = y
	Q = ez
	goto d
cW:
	K = 317
	L = e
	N = eA
	O = H
	P = y
	Q = KL
	goto d
cX:
	K = 320
	L = e
	N = KK
	O = H
	P = y
	Q = eB
	goto d
ak:
	K = 323
	L = e
	N = cT
	O = H
	P = y
	Q = ow
	goto d
al:
	K = 326
	L = e
	N = ov
	O = H
	P = y
	Q = cV
	goto d
cY:
	K = 329
	L = e
	N = eC
	O = H
	P = y
	Q = KJ
	goto d
cZ:
	K = 332
	L = e
	N = KI
	O = H
	P = y
	Q = eD
	goto d
am:
	K = 335
	L = e
	N = cZ
	O = H
	P = y
	Q = ou
	goto d
c0:
	K = 340
	L = e
	N = KH
	O = H
	P = y
	Q = eE
	goto d
c1:
	ar = 346
	as = KF
	at = KG
	goto f
c2:
	ot = 0
	A = 346
	B = KC
	C = ot
	D = ot
	E = KD
	F = ot
	G = KE
	goto c
C:
	KB = 0
	l = gT
	n = gU
	o = gV
	p = KB
	q = gW
	i = gX
	r = gY
	s = KB
	goto a
w:
	os = 0
	l = d5
	n = d6
	o = os
	p = os
	q = os
	i = d7
	r = d8
	s = d9
	goto a
M:
	KA = 0
	l = nN
	n = k
	o = KA
	p = KA
	q = bS
	i = d
	r = h
	s = lt
	goto a
c3:
	KQ = 402
	KR = Ky
	KS = Kz
	goto cS
N:
	Kx = 0
	l = 407
	n = aZ
	o = Kx
	p = Kx
	q = V
	i = av
	r = ab
	s = bT
	goto a
c4:
	l = 425
	n = aZ
	o = eF
	p = 0
	q = V
	i = av
	r = ab
	s = Kw
	goto a
c5:
	bu = 428
	bv = aZ
	bw = V
	bx = av
	by = ab
	bz = eG
	goto q
c6:
	aj = j
	ak = b
	al = 439
	am = Kv
	an = 0
	ao = t
	goto h
O:
	e1 = 439
	e2 = bp
	e3 = t
	e4 = ls
	goto z
E:
	Ku = 0
	eg = 439
	eh = Ku
	ei = Ku
	ej = bi
	ek = bp
	el = t
	em = kt
	goto y
c7:
	Kt = 0
	ac = j
	ad = b
	ae = 460
	af = Kt
	ag = Kt
	ah = eI
	ai = t
	goto g
P:
	Ks = 0
	aj = j
	ak = b
	al = lr
	am = Ks
	an = Ks
	ao = t
	goto h
an:
	aj = j
	ak = b
	al = C3
	am = dg
	an = 0
	ao = t
	goto h
ao:
	e1 = 475
	e2 = di
	e3 = t
	e4 = or
	goto z
ap:
	aj = j
	ak = b
	al = Dk
	am = dk
	an = 0
	ao = t
	goto h
aq:
	bJ = 490
	bK = oq
	bL = dl
	bM = t
	goto r
c8:
	aj = j
	ak = b
	al = DB
	am = eJ
	an = 0
	ao = t
	goto h
c9:
	bJ = 502
	bK = Kr
	bL = eK
	bM = t
	goto r
da:
	aj = j
	ak = b
	al = 506
	am = Kp
	an = 0
	ao = Kq
	goto h
Q:
	Ko = 0
	l = 511
	n = ap
	o = bq
	p = Ko
	q = bX
	i = aR
	r = aw
	s = Ko
	goto a
db:
	Kn = 0
	l = 518
	n = ap
	o = bq
	p = Kn
	q = Kn
	i = aR
	r = aw
	s = eL
	goto a
dc:
	Km = 0
	l = Kg
	n = Kh
	o = Km
	p = Ki
	q = Kj
	i = Kk
	r = Kl
	s = Km
	goto a
dd:
	Kg = Ke
	Kh = I
	Ki = 0
	Kj = f
	Kk = Kf
	Kl = z
	goto dc
F:
	Ke = 529
	Kf = bF
	goto dd
o:
	a5 = bc
	a6 = bd
	a7 = be
	a8 = bf
	a9 = 0
	goto l
de:
	a5 = lm
	a6 = I
	a7 = f
	a8 = z
	a9 = eN
	goto l
df:
	Kd = 0
	A = n5
	B = I
	C = eO
	D = Kd
	E = f
	F = z
	G = Kd
	goto c
dg:
	Kc = 0
	A = n6
	B = I
	C = Kc
	D = eP
	E = f
	F = z
	G = Kc
	goto c
dh:
	Kb = 0
	A = n7
	B = I
	C = eQ
	D = Kb
	E = f
	F = z
	G = Kb
	goto c
ar:
	Ka = 0
	A = n8
	B = I
	C = Ka
	D = du
	E = f
	F = z
	G = Ka
	goto c
di:
	J9 = 0
	A = n9
	B = I
	C = eR
	D = J9
	E = f
	F = z
	G = J9
	goto c
as:
	J8 = 0
	A = oa
	B = I
	C = J8
	D = dx
	E = f
	F = z
	G = J8
	goto c
at:
	J7 = 0
	A = ob
	B = I
	C = dz
	D = J7
	E = f
	F = z
	G = J7
	goto c
dj:
	J6 = 0
	A = oc
	B = I
	C = J6
	D = eS
	E = f
	F = z
	G = J6
	goto c
dk:
	J5 = 0
	A = od
	B = I
	C = eT
	D = J5
	E = f
	F = z
	G = J5
	goto c
au:
	J4 = 0
	A = oe
	B = I
	C = J4
	D = dD
	E = f
	F = z
	G = J4
	goto c
dl:
	J3 = 0
	A = of
	B = I
	C = eU
	D = J3
	E = f
	F = z
	G = J3
	goto c
R:
	J2 = 0
	A = 602
	B = b0
	C = J2
	D = J
	E = W
	F = aq
	G = J2
	goto c
t:
	ac = j
	ad = b
	ae = b4
	af = 0
	ag = J
	ah = W
	ai = aq
	goto g
av:
	ac = j
	ad = b
	ae = Hb
	af = dH
	ag = J
	ah = W
	ai = aq
	goto g
A:
	A = fX
	B = fY
	C = 0
	D = J
	E = W
	F = aq
	G = fZ
	goto c
aw:
	J1 = 0
	A = 638
	B = dJ
	C = J1
	D = J
	E = W
	F = aq
	G = J1
	goto c
ax:
	ac = j
	ad = b
	ae = Hr
	af = dL
	ag = J
	ah = W
	ai = aq
	goto g
dm:
	b4 = 651
	goto t
dn:
	Kg = 651
	Kh = J0
	Ki = J
	Kj = W
	Kk = eV
	Kl = aq
	goto dc
S:
	JZ = 0
	A = 655
	B = b1
	C = JZ
	D = J
	E = W
	F = aq
	G = JZ
	goto c
do:
	aB = j
	aC = b
	aD = JX
	aE = 0
	aF = J
	aG = W
	aH = aq
	aI = JY
	goto n
ay:
	aB = j
	aC = b
	aD = 669
	aE = 0
	aF = J
	aG = W
	aH = aq
	aI = dO
	goto n
az:
	JW = 0
	A = 673
	B = bG
	C = JW
	D = J
	E = W
	F = aq
	G = JW
	goto c
aA:
	aB = j
	aC = b
	aD = 681
	aE = 0
	aF = J
	aG = W
	aH = aq
	aI = dR
	goto n
dp:
	ac = j
	ad = b
	ae = 685
	af = 0
	ag = eW
	ah = g
	ai = S
	goto g
dq:
	ac = j
	ad = b
	ae = Iw
	af = 0
	ag = eX
	ah = g
	ai = S
	goto g
T:
	op = 0
	A = 699
	B = b2
	C = op
	D = op
	E = g
	F = S
	G = op
	goto c
aB:
	ac = j
	ad = b
	ae = IN
	af = 0
	ag = dU
	ah = g
	ai = S
	goto g
aC:
	oo = 0
	A = 709
	B = dW
	C = oo
	D = oo
	E = g
	F = S
	G = oo
	goto c
aD:
	ac = j
	ad = b
	ae = I3
	af = 0
	ag = dY
	ah = g
	ai = S
	goto g
U:
	on = 0
	A = 715
	B = b3
	C = on
	D = on
	E = g
	F = S
	G = on
	goto c
aE:
	ac = j
	ad = b
	ae = Jk
	af = 0
	ag = d1
	ah = g
	ai = S
	goto g
dr:
	om = 0
	A = 721
	B = eY
	C = om
	D = om
	E = g
	F = S
	G = om
	goto c
ds:
	ac = j
	ad = b
	ae = Jz
	af = 0
	ag = eZ
	ah = g
	ai = S
	goto g
cz:
	oO = 7
	oP = gj
	oQ = 0
	oR = gi
	goto ab
hS:
	kY = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[52])))
	qz = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[51])))
	qA = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[50])))
	ep = 8
	qB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[49])))
	gk = Fn5887(m, aX, qB)
	a = m.M
	if gk == 0 {
		ee = ep
		ef = aX
		goto u
	}
	qC = 0
	N0 = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[12])))
	N2 = m.Env.PyDict_SetItem(m, N1, qB, gk)
	a = m.M
	if N2 < qC {
		k5 = ep
		k6 = gk
		k7 = aX
		k8 = qC
		goto V
	}
	qD = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < qD {
		goto dt
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = qE
	if qE != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
dt:
	gl = Fn5887(m, aX, qA)
	a = m.M
	if gl == 0 {
		ee = ep
		ef = aX
		goto u
	}
	qF = 0
	N3 = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(N3)+uint32(_consts[12])))
	N5 = m.Env.PyDict_SetItem(m, N4, qA, gl)
	a = m.M
	if N5 < qF {
		k5 = ep
		k6 = gl
		k7 = aX
		k8 = qF
		goto V
	}
	qG = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < qG {
		goto du
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = qH
	if qH != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
du:
	gm = Fn5887(m, aX, qz)
	a = m.M
	if gm == 0 {
		ee = ep
		ef = aX
		goto u
	}
	qI = 0
	N6 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[12])))
	N8 = m.Env.PyDict_SetItem(m, N7, qz, gm)
	a = m.M
	if N8 < qI {
		k5 = ep
		k6 = gm
		k7 = aX
		k8 = qI
		goto V
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < qJ {
		goto dv
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = qK
	if qK != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
dv:
	gn = Fn5887(m, aX, qy)
	a = m.M
	if gn == 0 {
		ee = ep
		ef = aX
		goto u
	}
	qL = 0
	N9 = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[12])))
	Ob = m.Env.PyDict_SetItem(m, Oa, qy, gn)
	a = m.M
	if Ob < qL {
		bJ = ep
		bK = gn
		bL = aX
		bM = qL
		goto r
	}
	qM = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < qM {
		goto dw
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = qN
	if qN != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
dw:
	qO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qO {
		goto dx
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qP
	if qP != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dx:
	qQ = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oc
	Od = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[55])))
	e9 = Fn5886(m, Od, b+48, 1)
	a = m.M
	if e9 != 0 {
		goto hT
	}
	v = 1
	u = b
	w = 10
	goto b
aF:
	JV = 0
	f0 = oj
	f1 = JV
	f2 = JV
	f3 = ok
	f4 = ol
	goto B
hU:
	oj = 24
	ok = gu
	ol = mc
	goto aF
hV:
	wO = 0
	wP = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[56])))
	Wt = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[57])))
	Wu = m.Env.PyDict_SetItem(m, cz, Ws, Wt)
	a = m.M
	if Wu < wO {
		K = k4
		L = T
		N = cz
		O = x
		P = R
		Q = wO
		goto d
	}
	mU = 0
	h1 = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[58])))
	Ww = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[59])))
	Wx = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[12])))
	Wy = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[60])))
	cA = Fn5894(m, h1+763520, mU, Wv, Ww, Wx, Wy)
	a = m.M
	if cA == mU {
		K = k4
		L = T
		N = cz
		O = x
		P = R
		Q = mU
		goto d
	}
	Wz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = cz
	h2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h2 + 1
	if h2 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h2
	if h2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aG:
	WA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	WB = m.G11
	WC = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[61])))
	if WA != WB {
		goto hW
	}
	WD = m.Env.PyDict_SetItem(m, x, wQ, cA)
	a = m.M
	wR = WD
hX:
	if 0 <= wR {
		goto hY
	}
	mV = 0
	l = k4
	n = T
	o = mV
	p = mV
	q = mV
	i = x
	r = R
	s = cA
	goto a
V:
	wN = 0
	lC = k5
	lD = k6
	lE = wN
	lF = wN
	lG = k7
	lH = k8
	goto H
hT:
	qR = 10
	Oe = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[54])))
	gp = Fn5887(m, e9, qS)
	a = m.M
	if gp == 0 {
		ee = qR
		ef = e9
		goto u
	}
	qT = 0
	Of = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[12])))
	Oh = m.Env.PyDict_SetItem(m, Og, qS, gp)
	a = m.M
	if Oh < qT {
		bJ = qR
		bK = gp
		bL = e9
		bM = qT
		goto r
	}
	qU = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < qU {
		goto dy
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = qV
	if qV != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
dy:
	qW = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qW {
		goto dz
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qX
	if qX != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dz:
	qY = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oi
	Oj = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[63])))
	fa = Fn5886(m, Oj, b+48, 1)
	a = m.M
	if fa == 0 {
		v = 1
		u = b
		w = 11
		goto b
	}
	qZ = 11
	Ok = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[62])))
	gq = Fn5887(m, fa, q0)
	a = m.M
	if gq == 0 {
		ee = qZ
		ef = fa
		goto u
	}
	q1 = 0
	Ol = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[12])))
	On = m.Env.PyDict_SetItem(m, Om, q0, gq)
	a = m.M
	if On < q1 {
		bJ = qZ
		bK = gq
		bL = fa
		bM = q1
		goto r
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < q2 {
		goto dA
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = q3
	if q3 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
dA:
	q4 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < q4 {
		goto dB
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = q5
	if q5 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dB:
	q6 = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Oo
	Op = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[65])))
	fb = Fn5886(m, Op, b+48, 1)
	a = m.M
	if fb == 0 {
		v = 1
		u = b
		w = 12
		goto b
	}
	q7 = 12
	Oq = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[64])))
	gr = Fn5887(m, fb, q8)
	a = m.M
	if gr == 0 {
		ee = q7
		ef = fb
		goto u
	}
	q9 = 0
	Or = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(Or)+uint32(_consts[12])))
	Ot = m.Env.PyDict_SetItem(m, Os, q8, gr)
	a = m.M
	if Ot < q9 {
		bJ = q7
		bK = gr
		bL = fb
		bM = q9
		goto r
	}
	ra = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ra {
		goto dC
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = rb
	if rb != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
dC:
	rc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < rc {
		goto dD
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = rd
	if rd != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dD:
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[45])))
	gs = Fn5888(m, Ov)
	a = m.M
	if gs == 0 {
		v = 1
		u = b
		w = 15
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gs
	ma = 0
	re = 15
	aJ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aJ == ma {
		oj = re
		ok = gs
		ol = ma
		goto aF
	}
	rf = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rf {
		goto dE
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rg
	if rg != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
dE:
	rh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rh {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rh + 1
hZ:
	aY = Fn5889(m, aJ)
	a = m.M
	if aY == 0 {
		kZ = 0
		l = re
		n = aJ
		o = kZ
		p = kZ
		q = kZ
		i = aJ
		r = ma
		s = kZ
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ri {
		goto dF
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rj
	if rj != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dF:
	bj = Fn5890(m, aY)
	a = m.M
	if bj == 0 {
		Ls = 15
		Lt = aJ
		Lu = aY
		goto cC
	}
	rk = 0
	fc = 15
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[66])))
	Ow = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[59])))
	ba = Fn5891(m, bj, aY, rm, rm, Ow, rk)
	a = m.M
	if ba == 0 {
		mb = 0
		l = fc
		n = aJ
		o = mb
		p = mb
		q = mb
		i = bj
		r = rk
		s = aY
		goto a
	}
	if aY == aJ {
		goto h0
	}
	rn = 0
	Ox = m.G1
	Oy = m.Env.PyDict_SetItemString(m, ba, Ox+84701, aJ)
	a = m.M
	if Oy < rn {
		K = fc
		L = aJ
		N = ba
		O = bj
		P = rn
		Q = aY
		goto d
	}
h0:
	ro = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ro {
		goto dG
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rp
	if rp != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dG:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		goto cD
	}
	rq = 0
	rr = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[67])))
	OA = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[68])))
	OB = m.Env.PyDict_SetItem(m, bA, Oz, OA)
	a = m.M
	if OB < rq {
		K = fc
		L = bA
		N = ba
		O = bj
		P = rq
		Q = aY
		goto d
	}
	rs = 0
	rt = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[69])))
	OD = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[70])))
	OE = m.Env.PyDict_SetItem(m, bA, OC, OD)
	a = m.M
	if OE < rs {
		K = fc
		L = bA
		N = ba
		O = bj
		P = rs
		Q = aY
		goto d
	}
	OF = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	OG = m.G11
	OH = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[71])))
	if OF != OG {
		goto h1
	}
	OI = m.Env.PyDict_SetItem(m, ba, ru, bA)
	a = m.M
	rv = OI
h2:
	rw = 0
	if rv < rw {
		K = fc
		L = bA
		N = ba
		O = bj
		P = rw
		Q = aY
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rx {
		goto dH
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ry
	if ry != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dH:
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[66])))
	fd = Fn5892(m, bj, OL, aY, ba)
	a = m.M
	if fd == 0 {
		goto cD
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	rz = 0
	rA = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[12])))
	OO = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[66])))
	OP = m.Env.PyDict_SetItem(m, ON, OO, fd)
	a = m.M
	if OP < rz {
		bu = fc
		bv = fd
		bw = ba
		bx = bj
		by = rz
		bz = aY
		goto q
	}
	rB = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < rB {
		goto dI
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = rC
	if rC != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dI:
	rD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rD {
		goto dJ
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rE
	if rE != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dJ:
	rF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rF {
		goto dK
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rG
	if rG != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dK:
	rH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rH {
		goto dL
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rI
	if rI != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dL:
	OQ = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[46])))
	g7 = Fn5888(m, OR)
	a = m.M
	if g7 == 0 {
		goto cE
	}
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rJ
	OS = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = OT
	gt = Fn5893(m, g7, b+52, -2147483647, rJ)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < rK {
		goto dM
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = rL
	if rL != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
dM:
	if gt == 0 {
		goto cE
	}
	rM = 0
	rN = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[12])))
	OV = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[72])))
	OW = m.Env.PyDict_SetItem(m, OU, OV, gt)
	a = m.M
	if rM <= OW {
		goto h3
	}
	aU = 20
	aV = rM
	aW = gt
	goto k
h1:
	OJ = m.Env.PyObject_SetItem(m, ba, ru, bA)
	a = m.M
	rv = OJ
	goto h2
h3:
	rO = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < rO {
		goto dN
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rP
	if rP != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
dN:
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[46])))
	gu = Fn5888(m, OY)
	a = m.M
	if gu == 0 {
		goto cF
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mc
	OZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OZ
	rQ = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O0
	fe = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[74])))
	if fe == mc {
		goto hU
	}
	rR = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < rR {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = rR + 1
h4:
	gv = m.Env.PyObject_Vectorcall(m, gu, b+52, int32(-2147483647), fe)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < rS {
		goto dO
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = rT
	if rT != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dO:
	rU = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < rU {
		goto dP
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = rV
	if rV != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dP:
	if gv == 0 {
		goto cF
	}
	rW = 0
	rX = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[12])))
	O2 = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[73])))
	O3 = m.Env.PyDict_SetItem(m, O1, O2, gv)
	a = m.M
	if !(rW <= O3) {
		aU = 24
		aV = rW
		aW = gv
		goto k
	}
	rY = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < rY {
		goto dQ
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rZ
	if rZ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
dQ:
	md = 0
	me = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[15])))
	r0 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[75])))
	O5 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[59])))
	c = Fn5891(m, md, O4, r0, r0, O5, md)
	a = m.M
	if c == 0 {
		v = 1
		u = b
		w = 27
		goto b
	}
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		aU = 28
		aV = md
		aW = c
		goto k
	}
	r1 = 0
	g8 = 28
	r2 = m.G1
	O6 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[76])))
	O7 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[68])))
	O8 = m.Env.PyDict_SetItem(m, bb, O6, O7)
	a = m.M
	if O8 < r1 {
		ea = g8
		eb = bb
		ec = r1
		ed = c
		goto v
	}
	r3 = 0
	r4 = m.G1
	O9 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[77])))
	Pa = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[78])))
	Pb = m.Env.PyDict_SetItem(m, bb, O9, Pa)
	a = m.M
	if Pb < r3 {
		ea = g8
		eb = bb
		ec = r3
		ed = c
		goto v
	}
	r5 = 0
	r6 = m.G1
	Pc = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[79])))
	Pd = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[43])))
	Pe = m.Env.PyDict_SetItem(m, bb, Pc, Pd)
	a = m.M
	if Pe < r5 {
		ea = g8
		eb = bb
		ec = r5
		ed = c
		goto v
	}
	r7 = 0
	r8 = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[80])))
	Pg = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[81])))
	Ph = m.Env.PyDict_SetItem(m, bb, Pf, Pg)
	a = m.M
	if Ph < r7 {
		ea = g8
		eb = bb
		ec = r7
		ed = c
		goto v
	}
	mf = 0
	g9 = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[82])))
	Pj = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[59])))
	Pk = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[12])))
	Pl = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[83])))
	bN = Fn5894(m, g9+763088, mf, Pi, Pj, Pk, Pl)
	a = m.M
	if bN == mf {
		e1 = g8
		e2 = bb
		e3 = mf
		e4 = c
		goto z
	}
	Pm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	Pn = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(bN)+64)) = mg
	r9 = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < r9 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = r9 + 1
h5:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = bb
	ha = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ha {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ha + 1
	if ha == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ha
	if ha != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aH:
	Po = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Pp = m.G11
	Pq = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[61])))
	if Po != Pp {
		goto h6
	}
	Pr = m.Env.PyDict_SetItem(m, c, sa, bN)
	a = m.M
	sb = Pr
h7:
	sc = 0
	if sc <= sb {
		goto h8
	}
	X = 28
	Y = bN
	Z = sc
	aa = c
	goto e
h6:
	Ps = m.Env.PyObject_SetItem(m, c, sa, bN)
	a = m.M
	sb = Ps
	goto h7
h8:
	sd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sd {
		goto dR
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = se
	if se != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dR:
	mh = 74
	eq = m.Env.PyDict_New(m)
	a = m.M
	if eq == 0 {
		bI = mh
		goto s
	}
	sf = 0
	sg = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[80])))
	Pu = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[49])))
	Pv = m.Env.PyDict_SetItem(m, eq, Pt, Pu)
	a = m.M
	if Pv < sf {
		Lo = sf
		goto cG
	}
	mi = 0
	hb = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[85])))
	Px = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	Py = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[12])))
	Pz = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[86])))
	ff = Fn5894(m, hb+763104, mi, Pw, Px, Py, Pz)
	a = m.M
	if ff == mi {
		Lo = mi
		goto cG
	}
	PA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+76)) = eq
	hc = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hc + 1
	if hc == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hc
	if hc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aI:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mj
	PB = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = Fn5893(m, PC, b+52, -2147483647, mj)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < sh {
		goto dS
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = si
	if si != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dS:
	if fg == 0 {
		br = mh
		bs = mj
		goto p
	}
	PD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PE = m.G11
	PF = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[79])))
	if PD != PE {
		goto h9
	}
	PG = m.Env.PyDict_SetItem(m, c, sj, fg)
	a = m.M
	sk = PG
ia:
	sl = 0
	if sl <= sk {
		goto ib
	}
	X = 74
	Y = fg
	Z = sl
	aa = c
	goto e
h9:
	PH = m.Env.PyObject_SetItem(m, c, sj, fg)
	a = m.M
	sk = PH
	goto ia
ib:
	sm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < sm {
		goto dT
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = sn
	if sn != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
dT:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		aU = 80
		aV = 0
		aW = c
		goto k
	}
	so = 0
	sp = 80
	sq = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[80])))
	PJ = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[68])))
	PK = m.Env.PyDict_SetItem(m, b5, PI, PJ)
	a = m.M
	if PK < so {
		ea = sp
		eb = b5
		ec = so
		ed = c
		goto v
	}
	mk = 0
	hd = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[88])))
	PM = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[59])))
	PN = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[12])))
	PO = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[89])))
	fh = Fn5894(m, hd+763120, mk, PL, PM, PN, PO)
	a = m.M
	if fh == mk {
		e1 = sp
		e2 = b5
		e3 = mk
		e4 = c
		goto z
	}
	PP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+76)) = b5
	he = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < he {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = he + 1
	if he == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = he
	if he != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aJ:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ml
	PQ = m.G1
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fh
	fi = Fn5893(m, PR, b+52, -2147483647, ml)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < sr {
		goto dU
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ss
	if ss != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dU:
	if fi == 0 {
		aU = 80
		aV = ml
		aW = c
		goto k
	}
	PS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	PT = m.G11
	PU = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[90])))
	if PS != PT {
		goto ic
	}
	PV = m.Env.PyDict_SetItem(m, c, st, fi)
	a = m.M
	su = PV
id:
	sv = 0
	if sv <= su {
		goto ie
	}
	X = 80
	Y = fi
	Z = sv
	aa = c
	goto e
ic:
	PW = m.Env.PyObject_SetItem(m, c, st, fi)
	a = m.M
	su = PW
	goto id
ie:
	sw = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < sw {
		goto dV
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = sx
	if sx != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dV:
	k0 = 84
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		bI = k0
		goto s
	}
	sy = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[80])))
	PY = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[68])))
	PZ = m.Env.PyDict_SetItem(m, b6, PX, PY)
	a = m.M
	if PZ < 0 {
		br = k0
		bs = b6
		goto p
	}
	hf = m.G1
	sz = 0
	P0 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[91])))
	P1 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[59])))
	P2 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[12])))
	P3 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[92])))
	fj = Fn5894(m, hf+763136, sz, P0, P1, P2, P3)
	a = m.M
	if fj == sz {
		br = k0
		bs = b6
		goto p
	}
	P4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+76)) = b6
	hg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hg {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hg + 1
	if hg == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hg
	if hg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aK:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mm
	P5 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fj
	fk = Fn5893(m, P6, b+52, -2147483647, mm)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < sA {
		goto dW
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = sB
	if sB != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dW:
	if fk == 0 {
		br = k0
		bs = mm
		goto p
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P8 = m.G11
	P9 = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[93])))
	if P7 != P8 {
		goto ig
	}
	Qa = m.Env.PyDict_SetItem(m, c, sC, fk)
	a = m.M
	sD = Qa
ih:
	sE = 0
	if sE <= sD {
		goto ii
	}
	X = 84
	Y = fk
	Z = sE
	aa = c
	goto e
ig:
	Qb = m.Env.PyObject_SetItem(m, c, sC, fk)
	a = m.M
	sD = Qb
	goto ih
ii:
	sF = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < sF {
		goto dX
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = sG
	if sG != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dX:
	mn = 88
	er = m.Env.PyDict_New(m)
	a = m.M
	if er == 0 {
		bI = mn
		goto s
	}
	sH = 0
	sI = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[80])))
	Qd = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[68])))
	Qe = m.Env.PyDict_SetItem(m, er, Qc, Qd)
	a = m.M
	if Qe < sH {
		Lm = sH
		goto cH
	}
	mo = 0
	hh = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[94])))
	Qg = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[59])))
	Qh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[12])))
	Qi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[95])))
	fl = Fn5894(m, hh+763152, mo, Qf, Qg, Qh, Qi)
	a = m.M
	if fl == mo {
		Lm = mo
		goto cH
	}
	Qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+76)) = er
	hi = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < hi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hi + 1
	if hi == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hi
	if hi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aL:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mp
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	fm = Fn5893(m, Ql, b+52, -2147483647, mp)
	a = m.M
	sJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < sJ {
		goto dY
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = sK
	if sK != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
dY:
	if fm == 0 {
		br = mn
		bs = mp
		goto p
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Qn = m.G11
	Qo = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[96])))
	if Qm != Qn {
		goto ij
	}
	Qp = m.Env.PyDict_SetItem(m, c, sL, fm)
	a = m.M
	sM = Qp
ik:
	sN = 0
	if sN <= sM {
		goto il
	}
	X = 88
	Y = fm
	Z = sN
	aa = c
	goto e
ij:
	Qq = m.Env.PyObject_SetItem(m, c, sL, fm)
	a = m.M
	sM = Qq
	goto ik
il:
	sO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < sO {
		goto dZ
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = sP
	if sP != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
dZ:
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		aU = 92
		aV = 0
		aW = c
		goto k
	}
	sQ = 0
	sR = 92
	sS = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[80])))
	Qs = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[68])))
	Qt = m.Env.PyDict_SetItem(m, b7, Qr, Qs)
	a = m.M
	if Qt < sQ {
		ea = sR
		eb = b7
		ec = sQ
		ed = c
		goto v
	}
	mq = 0
	hj = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[97])))
	Qv = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[59])))
	Qw = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[12])))
	Qx = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[98])))
	fn = Fn5894(m, hj+763168, mq, Qu, Qv, Qw, Qx)
	a = m.M
	if fn == mq {
		e1 = sR
		e2 = b7
		e3 = mq
		e4 = c
		goto z
	}
	Qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+76)) = b7
	hk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hk + 1
	if hk == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aM:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mr
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	fo = Fn5893(m, QA, b+52, -2147483647, mr)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < sT {
		goto d0
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = sU
	if sU != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
d0:
	if fo == 0 {
		aU = 92
		aV = mr
		aW = c
		goto k
	}
	QB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QC = m.G11
	QD = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[99])))
	if QB != QC {
		goto im
	}
	QE = m.Env.PyDict_SetItem(m, c, sV, fo)
	a = m.M
	sW = QE
in:
	sX = 0
	if sX <= sW {
		goto io
	}
	X = 92
	Y = fo
	Z = sX
	aa = c
	goto e
im:
	QF = m.Env.PyObject_SetItem(m, c, sV, fo)
	a = m.M
	sW = QF
	goto in
io:
	sY = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < sY {
		goto d1
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = sZ
	if sZ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
d1:
	k1 = 96
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		bI = k1
		goto s
	}
	s0 = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[80])))
	QH = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[68])))
	QI = m.Env.PyDict_SetItem(m, b8, QG, QH)
	a = m.M
	if QI < 0 {
		br = k1
		bs = b8
		goto p
	}
	hl = m.G1
	s1 = 0
	QJ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[100])))
	QK = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[59])))
	QL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[12])))
	QM = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[101])))
	fp = Fn5894(m, hl+763184, s1, QJ, QK, QL, QM)
	a = m.M
	if fp == s1 {
		br = k1
		bs = b8
		goto p
	}
	QN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+76)) = b8
	hm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hm + 1
	if hm == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hm
	if hm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aN:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ms
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	fq = Fn5893(m, QP, b+52, -2147483647, ms)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < s2 {
		goto d2
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = s3
	if s3 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
d2:
	if fq == 0 {
		br = k1
		bs = ms
		goto p
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	QR = m.G11
	QS = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[102])))
	if QQ != QR {
		goto ip
	}
	QT = m.Env.PyDict_SetItem(m, c, s4, fq)
	a = m.M
	s5 = QT
iq:
	s6 = 0
	if s6 <= s5 {
		goto ir
	}
	X = 96
	Y = fq
	Z = s6
	aa = c
	goto e
ip:
	QU = m.Env.PyObject_SetItem(m, c, s4, fq)
	a = m.M
	s5 = QU
	goto iq
ir:
	s7 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < s7 {
		goto d3
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = s8
	if s8 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
d3:
	mt = 100
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		bI = mt
		goto s
	}
	s9 = 0
	ta = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[80])))
	QW = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[103])))
	QX = m.Env.PyDict_SetItem(m, es, QV, QW)
	a = m.M
	if QX < s9 {
		Lk = s9
		goto cI
	}
	mu = 0
	hn = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[104])))
	QZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[59])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[12])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[105])))
	fr = Fn5894(m, hn+763200, mu, QY, QZ, Q0, Q1)
	a = m.M
	if fr == mu {
		Lk = mu
		goto cI
	}
	Q2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+76)) = es
	ho = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ho {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ho + 1
	if ho == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ho
	if ho != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aO:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	Q3 = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = Fn5893(m, Q4, b+52, -2147483647, mv)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < tb {
		goto d4
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = tc
	if tc != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
d4:
	if fs == 0 {
		br = mt
		bs = mv
		goto p
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q6 = m.G11
	Q7 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[106])))
	if Q5 != Q6 {
		goto is
	}
	Q8 = m.Env.PyDict_SetItem(m, c, td, fs)
	a = m.M
	te = Q8
it:
	tf = 0
	if tf <= te {
		goto iu
	}
	X = 100
	Y = fs
	Z = tf
	aa = c
	goto e
is:
	Q9 = m.Env.PyObject_SetItem(m, c, td, fs)
	a = m.M
	te = Q9
	goto it
iu:
	tg = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < tg {
		goto d5
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = th
	if th != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
d5:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		aU = 104
		aV = 0
		aW = c
		goto k
	}
	ti = 0
	tj = 104
	tk = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[80])))
	Rb = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[103])))
	Rc = m.Env.PyDict_SetItem(m, b9, Ra, Rb)
	a = m.M
	if Rc < ti {
		ea = tj
		eb = b9
		ec = ti
		ed = c
		goto v
	}
	mw = 0
	hp = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[107])))
	Re = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[59])))
	Rf = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[12])))
	Rg = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[108])))
	ft = Fn5894(m, hp+763216, mw, Rd, Re, Rf, Rg)
	a = m.M
	if ft == mw {
		e1 = tj
		e2 = b9
		e3 = mw
		e4 = c
		goto z
	}
	Rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+76)) = b9
	hq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hq + 1
	if hq == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hq
	if hq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aP:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mx
	Ri = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	fu = Fn5893(m, Rj, b+52, -2147483647, mx)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < tl {
		goto d6
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = tm
	if tm != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
d6:
	if fu == 0 {
		aU = 104
		aV = mx
		aW = c
		goto k
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Rl = m.G11
	Rm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[109])))
	if Rk != Rl {
		goto iv
	}
	Rn = m.Env.PyDict_SetItem(m, c, tn, fu)
	a = m.M
	to = Rn
iw:
	tp = 0
	if tp <= to {
		goto ix
	}
	X = 104
	Y = fu
	Z = tp
	aa = c
	goto e
iv:
	Ro = m.Env.PyObject_SetItem(m, c, tn, fu)
	a = m.M
	to = Ro
	goto iw
ix:
	tq = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < tq {
		goto d7
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = tr
	if tr != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
d7:
	k2 = 108
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		bI = k2
		goto s
	}
	ts = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[80])))
	Rq = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[103])))
	Rr = m.Env.PyDict_SetItem(m, ca, Rp, Rq)
	a = m.M
	if Rr < 0 {
		br = k2
		bs = ca
		goto p
	}
	hr = m.G1
	tt = 0
	Rs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[110])))
	Rt = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[59])))
	Ru = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[12])))
	Rv = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[111])))
	fv = Fn5894(m, hr+763232, tt, Rs, Rt, Ru, Rv)
	a = m.M
	if fv == tt {
		br = k2
		bs = ca
		goto p
	}
	Rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv)+76)) = ca
	hs = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hs {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hs + 1
	if hs == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hs
	if hs != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aQ:
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = my
	Rx = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	fw = Fn5893(m, Ry, b+52, -2147483647, my)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < tu {
		goto d8
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = tv
	if tv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
d8:
	if fw == 0 {
		br = k2
		bs = my
		goto p
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RA = m.G11
	RB = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[112])))
	if Rz != RA {
		goto iy
	}
	RC = m.Env.PyDict_SetItem(m, c, tw, fw)
	a = m.M
	tx = RC
iz:
	ty = 0
	if ty <= tx {
		goto iA
	}
	X = 108
	Y = fw
	Z = ty
	aa = c
	goto e
iy:
	RD = m.Env.PyObject_SetItem(m, c, tw, fw)
	a = m.M
	tx = RD
	goto iz
iA:
	tz = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < tz {
		goto d9
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = tA
	if tA != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
d9:
	mz = 112
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		bI = mz
		goto s
	}
	tB = 0
	tC = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[80])))
	RF = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[113])))
	RG = m.Env.PyDict_SetItem(m, et, RE, RF)
	a = m.M
	if RG < tB {
		Li = tB
		goto cJ
	}
	mA = 0
	ht = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[114])))
	RI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[59])))
	RJ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[12])))
	RK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[115])))
	fx = Fn5894(m, ht+763248, mA, RH, RI, RJ, RK)
	a = m.M
	if fx == mA {
		Li = mA
		goto cJ
	}
	RL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+76)) = et
	hu = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hu + 1
	if hu == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aR:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mB
	RM = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fx
	fy = Fn5893(m, RN, b+52, -2147483647, mB)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < tD {
		goto ea
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = tE
	if tE != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
ea:
	if fy == 0 {
		br = mz
		bs = mB
		goto p
	}
	RO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	RP = m.G11
	RQ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[69])))
	if RO != RP {
		goto iB
	}
	RR = m.Env.PyDict_SetItem(m, c, tF, fy)
	a = m.M
	tG = RR
iC:
	tH = 0
	if tH <= tG {
		goto iD
	}
	X = 112
	Y = fy
	Z = tH
	aa = c
	goto e
iB:
	RS = m.Env.PyObject_SetItem(m, c, tF, fy)
	a = m.M
	tG = RS
	goto iC
iD:
	tI = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < tI {
		goto eb
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = tJ
	if tJ != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
eb:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		aU = 116
		aV = 0
		aW = c
		goto k
	}
	tK = 0
	tL = 116
	tM = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[80])))
	RU = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[116])))
	RV = m.Env.PyDict_SetItem(m, cb, RT, RU)
	a = m.M
	if RV < tK {
		ea = tL
		eb = cb
		ec = tK
		ed = c
		goto v
	}
	mC = 0
	hv = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[117])))
	RX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[59])))
	RY = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[12])))
	RZ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[118])))
	fz = Fn5894(m, hv+763264, mC, RW, RX, RY, RZ)
	a = m.M
	if fz == mC {
		e1 = tL
		e2 = cb
		e3 = mC
		e4 = c
		goto z
	}
	R0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+76)) = cb
	hw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hw + 1
	if hw == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hw
	if hw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aS:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mD
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fz
	fA = Fn5893(m, R2, b+52, -2147483647, mD)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < tN {
		goto ec
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = tO
	if tO != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
ec:
	if fA == 0 {
		aU = 116
		aV = mD
		aW = c
		goto k
	}
	R3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R4 = m.G11
	R5 = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(R5)+uint32(_consts[119])))
	if R3 != R4 {
		goto iE
	}
	R6 = m.Env.PyDict_SetItem(m, c, tP, fA)
	a = m.M
	tQ = R6
iF:
	tR = 0
	if tR <= tQ {
		goto iG
	}
	X = 116
	Y = fA
	Z = tR
	aa = c
	goto e
iE:
	R7 = m.Env.PyObject_SetItem(m, c, tP, fA)
	a = m.M
	tQ = R7
	goto iF
iG:
	tS = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < tS {
		goto ed
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = tT
	if tT != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
ed:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		aU = 120
		aV = 0
		aW = c
		goto k
	}
	tU = 0
	tV = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[120])))
	R9 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[43])))
	Sa = m.Env.PyDict_SetItem(m, cc, R8, R9)
	a = m.M
	if Sa < tU {
		oH = tU
		goto ac
	}
	tW = 0
	tX = m.G1
	Sb = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[80])))
	Sc = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[75])))
	Sd = m.Env.PyDict_SetItem(m, cc, Sb, Sc)
	a = m.M
	if Sd < tW {
		oH = tW
		goto ac
	}
	mE = 0
	hx = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[121])))
	Sf = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[59])))
	Sg = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[12])))
	Sh = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[122])))
	cd = Fn5894(m, hx+763280, mE, Se, Sf, Sg, Sh)
	a = m.M
	if cd == mE {
		oH = mE
		goto ac
	}
	Si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hy + 1
	if hy == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hy
	if hy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aT:
	Sj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Sk = m.G11
	Sl = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[123])))
	if Sj != Sk {
		goto iH
	}
	Sm = m.Env.PyDict_SetItem(m, c, tY, cd)
	a = m.M
	tZ = Sm
iI:
	t0 = 0
	if t0 <= tZ {
		goto iJ
	}
	lz = 120
	lA = t0
	lB = cd
	goto I
iH:
	Sn = m.Env.PyObject_SetItem(m, c, tY, cd)
	a = m.M
	tZ = Sn
	goto iI
iJ:
	t1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < t1 {
		goto ee
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = t2
	if t2 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ee:
	t3 = 155
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		bI = t3
		goto s
	}
	t4 = 0
	t5 = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[124])))
	Sp = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[125])))
	Sq = m.Env.PyDict_SetItem(m, ce, So, Sp)
	a = m.M
	if Sq < t4 {
		oG = t4
		goto ad
	}
	t6 = 0
	t7 = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[80])))
	Ss = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[75])))
	St = m.Env.PyDict_SetItem(m, ce, Sr, Ss)
	a = m.M
	if St < t6 {
		oG = t6
		goto ad
	}
	mF = 0
	hz = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[126])))
	Sv = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[59])))
	Sw = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[12])))
	Sx = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[127])))
	cf = Fn5894(m, hz+763296, mF, Su, Sv, Sw, Sx)
	a = m.M
	if cf == mF {
		oG = mF
		goto ad
	}
	Sy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = ce
	hA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hA + 1
	if hA == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hA
	if hA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aU:
	Sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SA = m.G11
	SB = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[128])))
	if Sz != SA {
		goto iK
	}
	SC = m.Env.PyDict_SetItem(m, c, t8, cf)
	a = m.M
	t9 = SC
iL:
	ua = 0
	if ua <= t9 {
		goto iM
	}
	X = 155
	Y = cf
	Z = ua
	aa = c
	goto e
iK:
	SD = m.Env.PyObject_SetItem(m, c, t8, cf)
	a = m.M
	t9 = SD
	goto iL
iM:
	ub = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ub {
		goto ef
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uc
	if uc != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ef:
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		aU = 163
		aV = 0
		aW = c
		goto k
	}
	ud = 0
	ue = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[120])))
	SF = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[43])))
	SG = m.Env.PyDict_SetItem(m, cg, SE, SF)
	a = m.M
	if SG < ud {
		oE = ud
		goto ae
	}
	uf = 0
	ug = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[80])))
	SI = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[75])))
	SJ = m.Env.PyDict_SetItem(m, cg, SH, SI)
	a = m.M
	if SJ < uf {
		oE = uf
		goto ae
	}
	mG = 0
	hB = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[129])))
	SL = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[59])))
	SM = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[12])))
	SN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[130])))
	ch = Fn5894(m, hB+763312, mG, SK, SL, SM, SN)
	a = m.M
	if ch == mG {
		oE = mG
		goto ae
	}
	SO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = cg
	hC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hC + 1
	if hC == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hC
	if hC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aV:
	SP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	SQ = m.G11
	SR = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[131])))
	if SP != SQ {
		goto iN
	}
	SS = m.Env.PyDict_SetItem(m, c, uh, ch)
	a = m.M
	ui = SS
iO:
	uj = 0
	if uj <= ui {
		goto iP
	}
	lz = 163
	lA = uj
	lB = ch
	goto I
iN:
	ST = m.Env.PyObject_SetItem(m, c, uh, ch)
	a = m.M
	ui = ST
	goto iO
iP:
	uk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uk {
		goto eg
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ul
	if ul != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
eg:
	um = 169
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		bI = um
		goto s
	}
	un = 0
	uo = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[120])))
	SV = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[43])))
	SW = m.Env.PyDict_SetItem(m, ci, SU, SV)
	a = m.M
	if SW < un {
		oD = un
		goto af
	}
	up = 0
	uq = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[80])))
	SY = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[75])))
	SZ = m.Env.PyDict_SetItem(m, ci, SX, SY)
	a = m.M
	if SZ < up {
		oD = up
		goto af
	}
	mH = 0
	hD = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[132])))
	S1 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[59])))
	S2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[12])))
	S3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[133])))
	cj = Fn5894(m, hD+763328, mH, S0, S1, S2, S3)
	a = m.M
	if cj == mH {
		oD = mH
		goto af
	}
	S4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = ci
	hE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hE + 1
	if hE == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hE
	if hE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aW:
	S5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S6 = m.G11
	S7 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[134])))
	if S5 != S6 {
		goto iQ
	}
	S8 = m.Env.PyDict_SetItem(m, c, ur, cj)
	a = m.M
	us = S8
iR:
	ut = 0
	if ut <= us {
		goto iS
	}
	X = 169
	Y = cj
	Z = ut
	aa = c
	goto e
iQ:
	S9 = m.Env.PyObject_SetItem(m, c, ur, cj)
	a = m.M
	us = S9
	goto iR
iS:
	uu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uu {
		goto eh
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uv
	if uv != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
eh:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		aU = 173
		aV = 0
		aW = c
		goto k
	}
	uw = 0
	ux = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[135])))
	Tb = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[57])))
	Tc = m.Env.PyDict_SetItem(m, ck, Ta, Tb)
	a = m.M
	if Tc < uw {
		oB = uw
		goto ag
	}
	uy = 0
	uz = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[80])))
	Te = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[75])))
	Tf = m.Env.PyDict_SetItem(m, ck, Td, Te)
	a = m.M
	if Tf < uy {
		oB = uy
		goto ag
	}
	mI = 0
	hF = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[136])))
	Th = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[59])))
	Ti = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[12])))
	Tj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[137])))
	cl = Fn5894(m, hF+763344, mI, Tg, Th, Ti, Tj)
	a = m.M
	if cl == mI {
		oB = mI
		goto ag
	}
	Tk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = ck
	hG = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hG + 1
	if hG == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hG
	if hG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aX:
	Tl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Tm = m.G11
	Tn = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[138])))
	if Tl != Tm {
		goto iT
	}
	To = m.Env.PyDict_SetItem(m, c, uA, cl)
	a = m.M
	uB = To
iU:
	uC = 0
	if uC <= uB {
		goto iV
	}
	lz = 173
	lA = uC
	lB = cl
	goto I
iT:
	Tp = m.Env.PyObject_SetItem(m, c, uA, cl)
	a = m.M
	uB = Tp
	goto iU
iV:
	uD = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < uD {
		goto ei
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = uE
	if uE != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ei:
	uF = 182
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		bI = uF
		goto s
	}
	uG = 0
	uH = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[139])))
	Tr = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[43])))
	Ts = m.Env.PyDict_SetItem(m, cm, Tq, Tr)
	a = m.M
	if Ts < uG {
		oA = uG
		goto ah
	}
	uI = 0
	uJ = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[80])))
	Tu = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[116])))
	Tv = m.Env.PyDict_SetItem(m, cm, Tt, Tu)
	a = m.M
	if Tv < uI {
		oA = uI
		goto ah
	}
	mJ = 0
	hH = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[140])))
	Tx = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[59])))
	Ty = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[12])))
	Tz = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[141])))
	cn = Fn5894(m, hH+763360, mJ, Tw, Tx, Ty, Tz)
	a = m.M
	if cn == mJ {
		oA = mJ
		goto ah
	}
	TA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = cm
	hI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hI + 1
	if hI == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hI
	if hI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aY:
	TB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TC = m.G11
	TD = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[142])))
	if TB != TC {
		goto iW
	}
	TE = m.Env.PyDict_SetItem(m, c, uK, cn)
	a = m.M
	uL = TE
iX:
	uM = 0
	if uM <= uL {
		goto iY
	}
	X = 182
	Y = cn
	Z = uM
	aa = c
	goto e
iW:
	TF = m.Env.PyObject_SetItem(m, c, uK, cn)
	a = m.M
	uL = TF
	goto iX
iY:
	uN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < uN {
		goto ej
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = uO
	if uO != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ej:
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		aU = 185
		aV = 0
		aW = c
		goto k
	}
	uP = 0
	uQ = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[80])))
	TH = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[68])))
	TI = m.Env.PyDict_SetItem(m, eu, TG, TH)
	a = m.M
	if TI < uP {
		Ld = uP
		goto cK
	}
	mK = 0
	hJ = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[143])))
	TK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[59])))
	TL = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[12])))
	TM = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[144])))
	co = Fn5894(m, hJ+763376, mK, TJ, TK, TL, TM)
	a = m.M
	if co == mK {
		Ld = mK
		goto cK
	}
	TN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = eu
	hK = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hK {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = hK + 1
	if hK == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aZ:
	TO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	TP = m.G11
	TQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[145])))
	if TO != TP {
		goto iZ
	}
	TR = m.Env.PyDict_SetItem(m, c, uR, co)
	a = m.M
	uS = TR
i0:
	uT = 0
	if uT <= uS {
		goto i1
	}
	lz = 185
	lA = uT
	lB = co
	goto I
iZ:
	TS = m.Env.PyObject_SetItem(m, c, uR, co)
	a = m.M
	uS = TS
	goto i0
i1:
	uU = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < uU {
		goto ek
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = uV
	if uV != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ek:
	uW = 188
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		bI = uW
		goto s
	}
	uX = 0
	uY = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[80])))
	TU = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[68])))
	TV = m.Env.PyDict_SetItem(m, ev, TT, TU)
	a = m.M
	if TV < uX {
		Lb = uX
		goto cL
	}
	mL = 0
	hL = m.G1
	TW = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[146])))
	TX = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[59])))
	TY = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[12])))
	TZ = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[147])))
	cp = Fn5894(m, hL+763392, mL, TW, TX, TY, TZ)
	a = m.M
	if cp == mL {
		Lb = mL
		goto cL
	}
	T0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = ev
	hM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = hM + 1
	if hM == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = hM
	if hM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
a0:
	T1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T2 = m.G11
	T3 = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[148])))
	if T1 != T2 {
		goto i2
	}
	T4 = m.Env.PyDict_SetItem(m, c, uZ, cp)
	a = m.M
	u0 = T4
i3:
	u1 = 0
	if u1 <= u0 {
		goto i4
	}
	X = 188
	Y = cp
	Z = u1
	aa = c
	goto e
i2:
	T5 = m.Env.PyObject_SetItem(m, c, uZ, cp)
	a = m.M
	u0 = T5
	goto i3
i4:
	u2 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < u2 {
		goto el
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = u3
	if u3 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
el:
	u4 = m.G1
	T6 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[15])))
	T7 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[75])))
	T8 = m.G8
	fB = Fn5892(m, T8, T7, T6, c)
	a = m.M
	if fB == 0 {
		aU = 27
		aV = 0
		aW = c
		goto k
	}
	T9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	mM = 0
	u5 = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[12])))
	Ub = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[75])))
	Uc = m.Env.PyDict_SetItem(m, Ua, Ub, fB)
	a = m.M
	if !(mM <= Uc) {
		X = 27
		Y = fB
		Z = mM
		aa = c
		goto e
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < u6 {
		goto em
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = u7
	if u7 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
em:
	u8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u8 {
		goto en
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u9
	if u9 != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
en:
	Ud = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ud
	aK = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aK == 0 {
		v = 1
		u = b
		w = 195
		goto b
	}
	va = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < va {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = va + 1
i5:
	aL = Fn5889(m, aK)
	a = m.M
	if aL == 0 {
		X = 195
		Y = aK
		Z = mM
		aa = aK
		goto e
	}
	vb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vb {
		goto eo
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vc
	if vc != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
eo:
	bh = Fn5890(m, aL)
	a = m.M
	if bh == 0 {
		mN = 0
		aB = j
		aC = b
		aD = 195
		aE = mN
		aF = mN
		aG = aL
		aH = mN
		aI = aK
		goto n
	}
	mO = 195
	mP = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[149])))
	Ue = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[59])))
	Uf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[150])))
	au = Fn5891(m, bh, aL, vd, vd, Ue, Uf)
	a = m.M
	if au == 0 {
		a5 = mO
		a6 = bh
		a7 = aL
		a8 = 0
		a9 = aK
		goto l
	}
	if aL == aK {
		goto i6
	}
	Ug = m.G1
	Uh = m.Env.PyDict_SetItemString(m, au, Ug+84701, aK)
	a = m.M
	if !(0 <= Uh) {
		a5 = mO
		a6 = bh
		a7 = aL
		a8 = au
		a9 = aK
		goto l
	}
i6:
	ve = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ve {
		goto ep
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vf
	if vf != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ep:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		K9 = 0
		goto cM
	}
	vg = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[96])))
	Uj = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[68])))
	Uk = m.Env.PyDict_SetItem(m, bB, Ui, Uj)
	a = m.M
	if Uk < 0 {
		goto D
	}
	vh = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[151])))
	Um = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[152])))
	Un = m.Env.PyDict_SetItem(m, bB, Ul, Um)
	a = m.M
	if Un < 0 {
		goto D
	}
	vi = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[67])))
	Up = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[68])))
	Uq = m.Env.PyDict_SetItem(m, bB, Uo, Up)
	a = m.M
	if Uq < 0 {
		goto D
	}
	vj = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[80])))
	Us = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[149])))
	Ut = m.Env.PyDict_SetItem(m, bB, Ur, Us)
	a = m.M
	if Ut < 0 {
		goto D
	}
	hN = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[153])))
	Uv = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[59])))
	Uw = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[12])))
	Ux = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[154])))
	cq = Fn5894(m, hN+763408, 1, Uu, Uv, Uw, Ux)
	a = m.M
	if cq == 0 {
		goto D
	}
	Uy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	Uz = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = mQ
	vk = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < vk {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = vk + 1
i7:
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = bB
	hO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO + 1
	if hO == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO
	if hO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a1:
	vl = 0
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[156])))
	UC = Fn5895(m, au, UB, cq)
	a = m.M
	if !(vl <= UC) {
		lw = 201
		lx = vl
		ly = cq
		goto J
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < vm {
		goto eq
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = vn
	if vn != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
eq:
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt != 0 {
		goto i8
	}
	vK = 209
i9:
	a5 = vK
	a6 = bh
	a7 = aL
	a8 = au
	a9 = 0
	goto l
ja:
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	vL = 0
	vM = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[12])))
	Vk = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[149])))
	Vl = m.Env.PyDict_SetItem(m, Vj, Vk, fC)
	a = m.M
	if vL <= Vl {
		goto jb
	}
	lw = 195
	lx = vL
	ly = fC
	goto J
i8:
	vo = 0
	vp = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[96])))
	UE = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[68])))
	UF = m.Env.PyDict_SetItem(m, bt, UD, UE)
	a = m.M
	if UF < vo {
		lv = vo
		goto K
	}
	vq = 0
	vr = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[151])))
	UH = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[152])))
	UI = m.Env.PyDict_SetItem(m, bt, UG, UH)
	a = m.M
	if UI < vq {
		lv = vq
		goto K
	}
	vs = 0
	vt = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[67])))
	UK = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[68])))
	UL = m.Env.PyDict_SetItem(m, bt, UJ, UK)
	a = m.M
	if UL < vs {
		lv = vs
		goto K
	}
	vu = 0
	vv = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[80])))
	UN = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[81])))
	UO = m.Env.PyDict_SetItem(m, bt, UM, UN)
	a = m.M
	if UO < vu {
		lv = vu
		goto K
	}
	hP = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[157])))
	UQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[59])))
	UR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[12])))
	US = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[158])))
	bO = Fn5894(m, hP+763424, 0, UP, UQ, UR, US)
	a = m.M
	if bO == 0 {
		lw = 209
		lx = 0
		ly = bt
		goto J
	}
	UT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	UU = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = mR
	vw = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < vw {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = vw + 1
jc:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hQ + 1
	if hQ == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hQ
	if hQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a2:
	UV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	UW = m.G11
	UX = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[61])))
	if UV != UW {
		goto jd
	}
	UY = m.Env.PyDict_SetItem(m, au, vx, bO)
	a = m.M
	vy = UY
je:
	vz = 0
	if vz <= vy {
		goto jf
	}
	A = 209
	B = bh
	C = vz
	D = 0
	E = aL
	F = au
	G = bO
	goto c
jd:
	UZ = m.Env.PyObject_SetItem(m, au, vx, bO)
	a = m.M
	vy = UZ
	goto je
jf:
	vA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < vA {
		goto er
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = vB
	if vB != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
er:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		K5 = 0
		goto cN
	}
	vC = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[159])))
	U1 = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[160])))
	U2 = m.Env.PyDict_SetItem(m, cr, U0, U1)
	a = m.M
	if U2 < 0 {
		goto ai
	}
	vD = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[80])))
	U4 = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[75])))
	U5 = m.Env.PyDict_SetItem(m, cr, U3, U4)
	a = m.M
	if U5 < 0 {
		goto ai
	}
	hR = m.G1
	vE = 0
	U6 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[161])))
	U7 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[59])))
	U8 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[12])))
	U9 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[162])))
	cs = Fn5894(m, hR+763440, vE, U6, U7, U8, U9)
	a = m.M
	if cs == vE {
		goto ai
	}
	Va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = cr
	hS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hS + 1
	if hS == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hS
	if hS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a3:
	Vb = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Vc = m.G11
	Vd = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[163])))
	if Vb != Vc {
		goto jg
	}
	Ve = m.Env.PyDict_SetItem(m, au, vF, cs)
	a = m.M
	vG = Ve
jh:
	vH = 0
	if vH <= vG {
		goto ji
	}
	lw = 213
	lx = vH
	ly = cs
	goto J
jg:
	Vf = m.Env.PyObject_SetItem(m, au, vF, cs)
	a = m.M
	vG = Vf
	goto jh
ji:
	vI = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < vI {
		goto es
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = vJ
	if vJ != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
es:
	Vg = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[149])))
	fC = Fn5892(m, bh, Vh, aL, au)
	a = m.M
	if fC != 0 {
		goto ja
	}
	vK = mO
	goto i9
jb:
	vN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < vN {
		goto et
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = vO
	if vO != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
et:
	vP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vP {
		goto eu
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = vQ
	if vQ != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
eu:
	vR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < vR {
		goto ev
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = vS
	if vS != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ev:
	vT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < vT {
		goto ew
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = vU
	if vU != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ew:
	vV = 0
	k3 = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[15])))
	vW = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[164])))
	Vn = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[59])))
	Vo = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[165])))
	U = Fn5891(m, vV, Vm, vW, vW, Vn, Vo)
	a = m.M
	if U == 0 {
		v = 1
		u = b
		w = 229
		goto b
	}
	ew = m.Env.PyDict_New(m)
	a = m.M
	if ew == 0 {
		ar = 235
		as = U
		at = vV
		goto f
	}
	vX = 0
	vY = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[56])))
	Vq = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[68])))
	Vr = m.Env.PyDict_SetItem(m, ew, Vp, Vq)
	a = m.M
	if !(vX <= Vr) {
		K2 = vX
		K3 = 0
		goto cO
	}
	hT = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[166])))
	Vt = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[59])))
	Vu = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[12])))
	Vv = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[167])))
	ct = Fn5894(m, hT+763456, 0, Vs, Vt, Vu, Vv)
	a = m.M
	if ct == 0 {
		vZ = 0
		K2 = vZ
		K3 = vZ
		goto cO
	}
	Vw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = ew
	hU = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = hU + 1
	if hU == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = hU
	if hU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
a4:
	Vx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Vy = m.G11
	Vz = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[61])))
	if Vx != Vy {
		goto jj
	}
	VA = m.Env.PyDict_SetItem(m, U, v0, ct)
	a = m.M
	v1 = VA
jk:
	v2 = 0
	if v2 <= v1 {
		goto jl
	}
	ac = j
	ad = b
	ae = 235
	af = v2
	ag = 0
	ah = U
	ai = ct
	goto g
jj:
	VB = m.Env.PyObject_SetItem(m, U, v0, ct)
	a = m.M
	v1 = VB
	goto jk
jl:
	v3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < v3 {
		goto ex
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = v4
	if v4 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ex:
	mS = 238
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		K0 = mS
		goto cP
	}
	v5 = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[80])))
	VD = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[68])))
	VE = m.Env.PyDict_SetItem(m, cu, VC, VD)
	a = m.M
	if VE < 0 {
		ar = mS
		as = U
		at = cu
		goto f
	}
	hV = m.G1
	v6 = 0
	VF = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[168])))
	VG = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[59])))
	VH = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[12])))
	VI = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[169])))
	cv = Fn5894(m, hV+763472, v6, VF, VG, VH, VI)
	a = m.M
	if cv == v6 {
		ar = mS
		as = U
		at = cu
		goto f
	}
	VJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = cu
	hW = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hW + 1
	if hW == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hW
	if hW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a5:
	VK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	VL = m.G11
	VM = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[148])))
	if VK != VL {
		goto jm
	}
	VN = m.Env.PyDict_SetItem(m, U, v7, cv)
	a = m.M
	v8 = VN
jn:
	v9 = 0
	if v9 <= v8 {
		goto jo
	}
	X = 238
	Y = cv
	Z = U
	aa = v9
	goto e
jm:
	VO = m.Env.PyObject_SetItem(m, U, v7, cv)
	a = m.M
	v8 = VO
	goto jn
jo:
	wa = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < wa {
		goto ey
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = wb
	if wb != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ey:
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex == 0 {
		ar = 242
		as = U
		at = 0
		goto f
	}
	wc = 0
	wd = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[80])))
	VQ = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[68])))
	VR = m.Env.PyDict_SetItem(m, ex, VP, VQ)
	a = m.M
	if !(wc <= VR) {
		KX = wc
		KY = 0
		goto cQ
	}
	hX = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[170])))
	VT = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[59])))
	VU = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[12])))
	VV = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[171])))
	cw = Fn5894(m, hX+763488, 0, VS, VT, VU, VV)
	a = m.M
	if cw == 0 {
		we = 0
		KX = we
		KY = we
		goto cQ
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = ex
	hY = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hY + 1
	if hY == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hY
	if hY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
a6:
	VX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	VY = m.G11
	VZ = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[145])))
	if VX != VY {
		goto jp
	}
	V0 = m.Env.PyDict_SetItem(m, U, wf, cw)
	a = m.M
	wg = V0
jq:
	wh = 0
	if wh <= wg {
		goto jr
	}
	ac = j
	ad = b
	ae = 242
	af = wh
	ag = 0
	ah = U
	ai = cw
	goto g
jp:
	V1 = m.Env.PyObject_SetItem(m, U, wf, cw)
	a = m.M
	wg = V1
	goto jq
jr:
	wi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < wi {
		goto ez
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = wj
	if wj != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ez:
	mT = 245
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		K0 = mT
		goto cP
	}
	wk = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[80])))
	V3 = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[116])))
	V4 = m.Env.PyDict_SetItem(m, cx, V2, V3)
	a = m.M
	if V4 < 0 {
		ar = mT
		as = U
		at = cx
		goto f
	}
	hZ = m.G1
	wl = 0
	V5 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[172])))
	V6 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[59])))
	V7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[12])))
	V8 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[173])))
	cy = Fn5894(m, hZ+763504, wl, V5, V6, V7, V8)
	a = m.M
	if cy == wl {
		ar = mT
		as = U
		at = cx
		goto f
	}
	V9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = cx
	h0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < h0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = h0 + 1
	if h0 == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = h0
	if h0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a7:
	Wa = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Wb = m.G11
	Wc = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[174])))
	if Wa != Wb {
		goto js
	}
	Wd = m.Env.PyDict_SetItem(m, U, wm, cy)
	a = m.M
	wn = Wd
jt:
	wo = 0
	if wo <= wn {
		goto ju
	}
	X = 245
	Y = cy
	Z = U
	aa = wo
	goto e
js:
	We = m.Env.PyObject_SetItem(m, U, wm, cy)
	a = m.M
	wn = We
	goto jt
ju:
	wp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < wp {
		goto eA
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = wq
	if wq != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
eA:
	wr = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[15])))
	Wg = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[164])))
	Wh = m.G8
	fD = Fn5892(m, Wh, Wg, Wf, U)
	a = m.M
	if fD == 0 {
		ar = 229
		as = U
		at = 0
		goto f
	}
	Wi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	ws = 0
	wt = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[12])))
	Wk = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[164])))
	Wl = m.Env.PyDict_SetItem(m, Wj, Wk, fD)
	a = m.M
	if !(ws <= Wl) {
		X = 229
		Y = fD
		Z = U
		aa = ws
		goto e
	}
	wu = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < wu {
		goto eB
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = wv
	if wv != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
eB:
	ww = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ww {
		goto eC
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = wx
	if wx != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eC:
	Wm = m.G1
	Wn = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[37])))
	gw = Fn5888(m, Wn)
	a = m.M
	if gw == 0 {
		v = 1
		u = b
		w = 249
		goto b
	}
	Wo = m.G27
	gx = Fn5896(m, gw, Wo)
	a = m.M
	if gx == 0 {
		ar = 249
		as = gw
		at = 0
		goto f
	}
	wy = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < wy {
		goto eD
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = wz
	if wz != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gx
	aM = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aM == 0 {
		wA = 0
		KU = gx
		KV = wA
		KW = wA
		goto cR
	}
	wB = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < wB {
		goto eE
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = wC
	if wC != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
eE:
	wD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wD {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = wD + 1
jv:
	R = Fn5889(m, aM)
	a = m.M
	if R == 0 {
		KU = aM
		KV = aM
		KW = 0
		goto cR
	}
	wE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wE {
		goto eF
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wF
	if wF != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eF:
	T = Fn5890(m, R)
	a = m.M
	if T == 0 {
		ar = 249
		as = aM
		at = R
		goto f
	}
	wG = 0
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[175])))
	Wp = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[59])))
	x = Fn5891(m, T, R, wI, wI, Wp, wG)
	a = m.M
	if x == 0 {
		a5 = 249
		a6 = T
		a7 = aM
		a8 = R
		a9 = wG
		goto l
	}
	if R == aM {
		goto jw
	}
	wJ = 0
	Wq = m.G1
	Wr = m.Env.PyDict_SetItemString(m, x, Wq+84701, aM)
	a = m.M
	if !(wJ <= Wr) {
		wK = 0
		l = 249
		n = T
		o = wK
		p = wJ
		q = aM
		i = x
		r = R
		s = wK
		goto a
	}
jw:
	wL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < wL {
		goto eG
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = wM
	if wM != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eG:
	k4 = 250
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz != 0 {
		goto hV
	}
	k5 = k4
	k6 = T
	k7 = x
	k8 = R
	goto V
hW:
	WE = m.Env.PyObject_SetItem(m, x, wQ, cA)
	a = m.M
	wR = WE
	goto hX
hY:
	wS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < wS {
		goto eH
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = wT
	if wT != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
eH:
	k9 = 259
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		ax = k9
		ay = T
		az = x
		aA = R
		goto i
	}
	wU = 0
	wV = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[80])))
	WG = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[70])))
	WH = m.Env.PyDict_SetItem(m, cB, WF, WG)
	a = m.M
	if WH < wU {
		K = k9
		L = T
		N = wU
		O = x
		P = R
		Q = cB
		goto d
	}
	mW = 0
	h3 = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[176])))
	WJ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[59])))
	WK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[12])))
	WL = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[177])))
	cC = Fn5894(m, h3+763536, mW, WI, WJ, WK, WL)
	a = m.M
	if cC == mW {
		K = k9
		L = T
		N = mW
		O = x
		P = R
		Q = cB
		goto d
	}
	WM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = cB
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = h4 + 1
	if h4 == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = h4
	if h4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a8:
	WN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	WO = m.G11
	WP = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[178])))
	if WN != WO {
		goto jx
	}
	WQ = m.Env.PyDict_SetItem(m, x, wW, cC)
	a = m.M
	wX = WQ
jy:
	if 0 <= wX {
		goto jz
	}
	mX = 0
	l = k9
	n = T
	o = mX
	p = mX
	q = cC
	i = x
	r = R
	s = mX
	goto a
jx:
	WR = m.Env.PyObject_SetItem(m, x, wW, cC)
	a = m.M
	wX = WR
	goto jy
jz:
	wY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < wY {
		goto eI
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = wZ
	if wZ != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
eI:
	h5 = 262
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		ax = h5
		ay = T
		az = x
		aA = R
		goto i
	}
	w0 = 0
	w1 = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[179])))
	WT = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[180])))
	WU = m.Env.PyDict_SetItem(m, bC, WS, WT)
	a = m.M
	if WU < w0 {
		K = h5
		L = T
		N = bC
		O = x
		P = R
		Q = w0
		goto d
	}
	w2 = 0
	w3 = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[80])))
	WW = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[43])))
	WX = m.Env.PyDict_SetItem(m, bC, WV, WW)
	a = m.M
	if WX < w2 {
		K = h5
		L = T
		N = bC
		O = x
		P = R
		Q = w2
		goto d
	}
	mY = 0
	h6 = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[181])))
	WZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[59])))
	W0 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[12])))
	W1 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[182])))
	cD = Fn5894(m, h6+763552, mY, WY, WZ, W0, W1)
	a = m.M
	if cD == mY {
		K = h5
		L = T
		N = bC
		O = x
		P = R
		Q = mY
		goto d
	}
	W2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = bC
	h7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h7 + 1
	if h7 == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h7
	if h7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a9:
	W3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	W4 = m.G11
	W5 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[183])))
	if W3 != W4 {
		goto jA
	}
	W6 = m.Env.PyDict_SetItem(m, x, w4, cD)
	a = m.M
	w5 = W6
jB:
	if 0 <= w5 {
		goto jC
	}
	mZ = 0
	l = h5
	n = T
	o = mZ
	p = mZ
	q = mZ
	i = x
	r = R
	s = cD
	goto a
jA:
	W7 = m.Env.PyObject_SetItem(m, x, w4, cD)
	a = m.M
	w5 = W7
	goto jB
jC:
	w6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < w6 {
		goto eJ
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = w7
	if w7 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
eJ:
	la = 265
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		ax = la
		ay = T
		az = x
		aA = R
		goto i
	}
	w8 = 0
	w9 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[80])))
	W9 = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[184])))
	Xa = m.Env.PyDict_SetItem(m, cE, W8, W9)
	a = m.M
	if Xa < w8 {
		K = la
		L = T
		N = w8
		O = x
		P = R
		Q = cE
		goto d
	}
	m0 = 0
	h8 = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[185])))
	Xc = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[59])))
	Xd = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[12])))
	Xe = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[186])))
	cF = Fn5894(m, h8+763568, m0, Xb, Xc, Xd, Xe)
	a = m.M
	if cF == m0 {
		K = la
		L = T
		N = m0
		O = x
		P = R
		Q = cE
		goto d
	}
	Xf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = cE
	h9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < h9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = h9 + 1
	if h9 == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ba:
	Xg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Xh = m.G11
	Xi = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[187])))
	if Xg != Xh {
		goto jD
	}
	Xj = m.Env.PyDict_SetItem(m, x, xa, cF)
	a = m.M
	xb = Xj
jE:
	if 0 <= xb {
		goto jF
	}
	m1 = 0
	l = la
	n = T
	o = m1
	p = m1
	q = cF
	i = x
	r = R
	s = m1
	goto a
jD:
	Xk = m.Env.PyObject_SetItem(m, x, xa, cF)
	a = m.M
	xb = Xk
	goto jE
jF:
	xc = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < xc {
		goto eK
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = xd
	if xd != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
eK:
	lb = 268
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		ax = lb
		ay = T
		az = x
		aA = R
		goto i
	}
	xe = 0
	xf = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[80])))
	Xm = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[68])))
	Xn = m.Env.PyDict_SetItem(m, cG, Xl, Xm)
	a = m.M
	if Xn < xe {
		K = lb
		L = T
		N = cG
		O = x
		P = R
		Q = xe
		goto d
	}
	m2 = 0
	ia = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[188])))
	Xp = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[59])))
	Xq = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[12])))
	Xr = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[189])))
	cH = Fn5894(m, ia+763584, m2, Xo, Xp, Xq, Xr)
	a = m.M
	if cH == m2 {
		K = lb
		L = T
		N = cG
		O = x
		P = R
		Q = m2
		goto d
	}
	Xs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = cG
	ib = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ib {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ib + 1
	if ib == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ib
	if ib != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bb:
	Xt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Xu = m.G11
	Xv = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[148])))
	if Xt != Xu {
		goto jG
	}
	Xw = m.Env.PyDict_SetItem(m, x, xg, cH)
	a = m.M
	xh = Xw
jH:
	if 0 <= xh {
		goto jI
	}
	m3 = 0
	l = lb
	n = T
	o = m3
	p = m3
	q = m3
	i = x
	r = R
	s = cH
	goto a
jG:
	Xx = m.Env.PyObject_SetItem(m, x, xg, cH)
	a = m.M
	xh = Xx
	goto jH
jI:
	xi = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < xi {
		goto eL
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = xj
	if xj != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eL:
	lc = 273
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		ax = lc
		ay = T
		az = x
		aA = R
		goto i
	}
	xk = 0
	xl = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[80])))
	Xz = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[68])))
	XA = m.Env.PyDict_SetItem(m, cI, Xy, Xz)
	a = m.M
	if XA < xk {
		K = lc
		L = T
		N = xk
		O = x
		P = R
		Q = cI
		goto d
	}
	m4 = 0
	ic = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[190])))
	XC = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[59])))
	XD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[12])))
	XE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[191])))
	cJ = Fn5894(m, ic+763600, m4, XB, XC, XD, XE)
	a = m.M
	if cJ == m4 {
		K = lc
		L = T
		N = m4
		O = x
		P = R
		Q = cI
		goto d
	}
	XF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	id = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < id {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = id + 1
	if id == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = id
	if id != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bc:
	XG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	XH = m.G11
	XI = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[145])))
	if XG != XH {
		goto jJ
	}
	XJ = m.Env.PyDict_SetItem(m, x, xm, cJ)
	a = m.M
	xn = XJ
jK:
	if 0 <= xn {
		goto jL
	}
	m5 = 0
	l = lc
	n = T
	o = m5
	p = m5
	q = cJ
	i = x
	r = R
	s = m5
	goto a
jJ:
	XK = m.Env.PyObject_SetItem(m, x, xm, cJ)
	a = m.M
	xn = XK
	goto jK
jL:
	xo = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < xo {
		goto eM
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = xp
	if xp != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eM:
	xq = 249
	XL = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[175])))
	fE = Fn5892(m, T, XM, R, x)
	a = m.M
	if fE == 0 {
		ax = xq
		ay = T
		az = x
		aA = R
		goto i
	}
	XN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	xr = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[12])))
	XP = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[175])))
	XQ = m.Env.PyDict_SetItem(m, XO, XP, fE)
	a = m.M
	if !(0 <= XQ) {
		m6 = 0
		l = xq
		n = T
		o = m6
		p = m6
		q = fE
		i = x
		r = R
		s = m6
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < xs {
		goto eN
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = xt
	if xt != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
eN:
	xu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < xu {
		goto eO
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = xv
	if xv != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
eO:
	xw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < xw {
		goto eP
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = xx
	if xx != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
eP:
	xy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < xy {
		goto eQ
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = xz
	if xz != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eQ:
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[35])))
	cK = Fn5888(m, XS)
	a = m.M
	if cK == 0 {
		v = 1
		u = b
		w = 277
		goto b
	}
	XT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[72])))
	fF = Fn5888(m, XU)
	a = m.M
	if fF == 0 {
		xA = 0
		aj = j
		ak = b
		al = 277
		am = xA
		an = xA
		ao = cK
		goto h
	}
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[73])))
	gy = Fn5888(m, XW)
	a = m.M
	if gy == 0 {
		KQ = 277
		KR = fF
		KS = cK
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	gz = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gz == 0 {
		a0 = 277
		a1 = fF
		a2 = 0
		a3 = gy
		a4 = cK
		goto m
	}
	xB = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < xB {
		goto eR
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = xC
	if xC != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
eR:
	xD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < xD {
		goto eS
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = xE
	if xE != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
eS:
	gA = Fn5896(m, cK, gz)
	a = m.M
	if gA == 0 {
		KO = gz
		KP = cK
		goto cT
	}
	xF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < xF {
		goto eT
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = xG
	if xG != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
eT:
	xH = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xH {
		goto eU
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xI
	if xI != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gA
	xJ = 0
	xK = 277
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aN == 0 {
		ld = 0
		eg = xK
		eh = ld
		ei = ld
		ej = ld
		ek = gA
		el = ld
		em = xJ
		goto y
	}
	xL = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < xL {
		goto eV
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = xM
	if xM != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
eV:
	xN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < xN {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = xN + 1
jM:
	y = Fn5889(m, aN)
	a = m.M
	if y == 0 {
		le = 0
		l = xK
		n = le
		o = le
		p = le
		q = aN
		i = aN
		r = le
		s = xJ
		goto a
	}
	xO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < xO {
		goto eW
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = xP
	if xP != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
eW:
	H = Fn5890(m, y)
	a = m.M
	if H == 0 {
		KO = aN
		KP = y
		goto cT
	}
	xQ = 0
	fG = 277
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[192])))
	XX = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[59])))
	e = Fn5891(m, H, y, xS, xS, XX, xQ)
	a = m.M
	if e == 0 {
		xT = 0
		eg = fG
		eh = xT
		ei = xT
		ej = aN
		ek = H
		el = y
		em = xQ
		goto y
	}
	if y == aN {
		goto jN
	}
	xU = 0
	XY = m.G1
	XZ = m.Env.PyDict_SetItemString(m, e, XY+84701, aN)
	a = m.M
	if XZ < xU {
		K = fG
		L = e
		N = aN
		O = H
		P = y
		Q = xU
		goto d
	}
jN:
	xV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < xV {
		goto eX
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = xW
	if xW != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
eX:
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		ax = fG
		ay = e
		az = H
		aA = y
		goto i
	}
	xX = 0
	xY = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[193])))
	X1 = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[194])))
	X2 = m.Env.PyDict_SetItem(m, cL, X0, X1)
	a = m.M
	if X2 < xX {
		K = fG
		L = e
		N = cL
		O = H
		P = y
		Q = xX
		goto d
	}
	X3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X4 = m.G11
	X5 = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[71])))
	if X3 != X4 {
		goto jO
	}
	X6 = m.Env.PyDict_SetItem(m, e, xZ, cL)
	a = m.M
	x0 = X6
jP:
	x1 = 0
	if x0 < x1 {
		K = fG
		L = e
		N = cL
		O = H
		P = y
		Q = x1
		goto d
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < x2 {
		goto eY
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = x3
	if x3 != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
eY:
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP != 0 {
		goto jQ
	}
	a0 = 280
	a1 = e
	a2 = 0
	a3 = H
	a4 = y
	goto m
jO:
	X7 = m.Env.PyObject_SetItem(m, e, xZ, cL)
	a = m.M
	x0 = X7
	goto jP
jQ:
	x4 = 0
	x5 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[195])))
	X9 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[196])))
	Ya = m.Env.PyDict_SetItem(m, bP, X8, X9)
	a = m.M
	if Ya < x4 {
		lu = x4
		goto L
	}
	x6 = 0
	x7 = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[120])))
	Yc = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[43])))
	Yd = m.Env.PyDict_SetItem(m, bP, Yb, Yc)
	a = m.M
	if Yd < x6 {
		lu = x6
		goto L
	}
	x8 = 0
	x9 = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[80])))
	Yf = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[81])))
	Yg = m.Env.PyDict_SetItem(m, bP, Ye, Yf)
	a = m.M
	if Yg < x8 {
		lu = x8
		goto L
	}
	m7 = 0
	ie = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[197])))
	Yi = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[59])))
	Yj = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[12])))
	Yk = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[198])))
	cM = Fn5894(m, ie+763616, m7, Yh, Yi, Yj, Yk)
	a = m.M
	if cM == m7 {
		lu = m7
		goto L
	}
	Yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = bP
	ig = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ig {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig + 1
	if ig == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig
	if ig != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bd:
	Ym = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Yn = m.G11
	Yo = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[61])))
	if Ym != Yn {
		goto jR
	}
	Yp = m.Env.PyDict_SetItem(m, e, ya, cM)
	a = m.M
	yb = Yp
jS:
	if 0 <= yb {
		goto jT
	}
	m8 = 0
	l = 280
	n = e
	o = m8
	p = m8
	q = m8
	i = H
	r = y
	s = cM
	goto a
jR:
	Yq = m.Env.PyObject_SetItem(m, e, ya, cM)
	a = m.M
	yb = Yq
	goto jS
jT:
	yc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < yc {
		goto eZ
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = yd
	if yd != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
eZ:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		a0 = 308
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	ye = 0
	yf = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[199])))
	Ys = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[43])))
	Yt = m.Env.PyDict_SetItem(m, cN, Yr, Ys)
	a = m.M
	if Yt < ye {
		ox = ye
		goto aj
	}
	yg = 0
	yh = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[80])))
	Yv = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[200])))
	Yw = m.Env.PyDict_SetItem(m, cN, Yu, Yv)
	a = m.M
	if Yw < yg {
		ox = yg
		goto aj
	}
	m9 = 0
	ih = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[201])))
	Yy = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[59])))
	Yz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[12])))
	YA = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[202])))
	cO = Fn5894(m, ih+763632, m9, Yx, Yy, Yz, YA)
	a = m.M
	if cO == m9 {
		ox = m9
		goto aj
	}
	YB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = cN
	ii = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ii {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ii + 1
	if ii == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
be:
	YC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	YD = m.G11
	YE = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[203])))
	if YC != YD {
		goto jU
	}
	YF = m.Env.PyDict_SetItem(m, e, yi, cO)
	a = m.M
	yj = YF
jV:
	if 0 <= yj {
		goto jW
	}
	na = 0
	l = 308
	n = e
	o = na
	p = na
	q = cO
	i = H
	r = y
	s = na
	goto a
jU:
	YG = m.Env.PyObject_SetItem(m, e, yi, cO)
	a = m.M
	yj = YG
	goto jV
jW:
	yk = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < yk {
		goto e0
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = yl
	if yl != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
e0:
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		a0 = 311
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	ym = 0
	yn = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[80])))
	YI = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[204])))
	YJ = m.Env.PyDict_SetItem(m, ey, YH, YI)
	a = m.M
	if YJ < ym {
		KN = ym
		goto cU
	}
	nb = 0
	ij = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[205])))
	YL = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[59])))
	YM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[12])))
	YN = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[206])))
	cP = Fn5894(m, ij+763648, nb, YK, YL, YM, YN)
	a = m.M
	if cP == nb {
		KN = nb
		goto cU
	}
	YO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = ey
	ik = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ik {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ik + 1
	if ik == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ik
	if ik != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bf:
	YP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	YQ = m.G11
	YR = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(YR)+uint32(_consts[135])))
	if YP != YQ {
		goto jX
	}
	YS = m.Env.PyDict_SetItem(m, e, yo, cP)
	a = m.M
	yp = YS
jY:
	if 0 <= yp {
		goto jZ
	}
	nc = 0
	l = 311
	n = e
	o = nc
	p = nc
	q = nc
	i = H
	r = y
	s = cP
	goto a
jX:
	YT = m.Env.PyObject_SetItem(m, e, yo, cP)
	a = m.M
	yp = YT
	goto jY
jZ:
	yq = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < yq {
		goto e1
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = yr
	if yr != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
e1:
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		a0 = 314
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	ys = 0
	yt = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[80])))
	YV = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[207])))
	YW = m.Env.PyDict_SetItem(m, ez, YU, YV)
	a = m.M
	if YW < ys {
		KM = ys
		goto cV
	}
	nd = 0
	il = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[208])))
	YY = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[59])))
	YZ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[12])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[209])))
	cQ = Fn5894(m, il+763664, nd, YX, YY, YZ, Y0)
	a = m.M
	if cQ == nd {
		KM = nd
		goto cV
	}
	Y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = ez
	im = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < im {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = im + 1
	if im == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = im
	if im != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bg:
	Y2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y3 = m.G11
	Y4 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[210])))
	if Y2 != Y3 {
		goto j0
	}
	Y5 = m.Env.PyDict_SetItem(m, e, yu, cQ)
	a = m.M
	yv = Y5
j1:
	if 0 <= yv {
		goto j2
	}
	ne = 0
	l = 314
	n = e
	o = ne
	p = ne
	q = cQ
	i = H
	r = y
	s = ne
	goto a
j0:
	Y6 = m.Env.PyObject_SetItem(m, e, yu, cQ)
	a = m.M
	yv = Y6
	goto j1
j2:
	yw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < yw {
		goto e2
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = yx
	if yx != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
e2:
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		a0 = 317
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	yy = 0
	yz = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[80])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[211])))
	Y9 = m.Env.PyDict_SetItem(m, eA, Y7, Y8)
	a = m.M
	if Y9 < yy {
		KL = yy
		goto cW
	}
	nf = 0
	in = m.G1
	Za = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[212])))
	Zb = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[59])))
	Zc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[12])))
	Zd = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[213])))
	cR = Fn5894(m, in+763680, nf, Za, Zb, Zc, Zd)
	a = m.M
	if cR == nf {
		KL = nf
		goto cW
	}
	Ze = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = eA
	io = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < io {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = io + 1
	if io == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = io
	if io != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bh:
	Zf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Zg = m.G11
	Zh = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[214])))
	if Zf != Zg {
		goto j3
	}
	Zi = m.Env.PyDict_SetItem(m, e, yA, cR)
	a = m.M
	yB = Zi
j4:
	if 0 <= yB {
		goto j5
	}
	ng = 0
	l = 317
	n = e
	o = ng
	p = ng
	q = ng
	i = H
	r = y
	s = cR
	goto a
j3:
	Zj = m.Env.PyObject_SetItem(m, e, yA, cR)
	a = m.M
	yB = Zj
	goto j4
j5:
	yC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yC {
		goto e3
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yD
	if yD != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
e3:
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		a0 = 320
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	yE = 0
	yF = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[80])))
	Zl = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[215])))
	Zm = m.Env.PyDict_SetItem(m, eB, Zk, Zl)
	a = m.M
	if Zm < yE {
		KK = yE
		goto cX
	}
	nh = 0
	ip = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[216])))
	Zo = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[59])))
	Zp = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[12])))
	Zq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[217])))
	cS = Fn5894(m, ip+763696, nh, Zn, Zo, Zp, Zq)
	a = m.M
	if cS == nh {
		KK = nh
		goto cX
	}
	Zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = eB
	iq = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iq {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iq + 1
	if iq == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iq
	if iq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bi:
	Zs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Zt = m.G11
	Zu = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[218])))
	if Zs != Zt {
		goto j6
	}
	Zv = m.Env.PyDict_SetItem(m, e, yG, cS)
	a = m.M
	yH = Zv
j7:
	if 0 <= yH {
		goto j8
	}
	ni = 0
	l = 320
	n = e
	o = ni
	p = ni
	q = cS
	i = H
	r = y
	s = ni
	goto a
j6:
	Zw = m.Env.PyObject_SetItem(m, e, yG, cS)
	a = m.M
	yH = Zw
	goto j7
j8:
	yI = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < yI {
		goto e4
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = yJ
	if yJ != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
e4:
	cT = m.Env.PyDict_New(m)
	a = m.M
	if cT == 0 {
		a0 = 323
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	yK = 0
	yL = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[199])))
	Zy = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[72])))
	Zz = m.Env.PyDict_SetItem(m, cT, Zx, Zy)
	a = m.M
	if Zz < yK {
		ow = yK
		goto ak
	}
	yM = 0
	yN = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[80])))
	ZB = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[73])))
	ZC = m.Env.PyDict_SetItem(m, cT, ZA, ZB)
	a = m.M
	if ZC < yM {
		ow = yM
		goto ak
	}
	nj = 0
	ir = m.G1
	ZD = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[219])))
	ZE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[59])))
	ZF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[12])))
	ZG = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[220])))
	cU = Fn5894(m, ir+763712, nj, ZD, ZE, ZF, ZG)
	a = m.M
	if cU == nj {
		ow = nj
		goto ak
	}
	ZH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = cT
	is = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < is {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = is + 1
	if is == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = is
	if is != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bj:
	ZI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ZJ = m.G11
	ZK = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[183])))
	if ZI != ZJ {
		goto j9
	}
	ZL = m.Env.PyDict_SetItem(m, e, yO, cU)
	a = m.M
	yP = ZL
ka:
	if 0 <= yP {
		goto kb
	}
	nk = 0
	l = 323
	n = e
	o = nk
	p = nk
	q = nk
	i = H
	r = y
	s = cU
	goto a
j9:
	ZM = m.Env.PyObject_SetItem(m, e, yO, cU)
	a = m.M
	yP = ZM
	goto ka
kb:
	yQ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < yQ {
		goto e5
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = yR
	if yR != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
e5:
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		a0 = 326
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	yS = 0
	yT = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[199])))
	ZO = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[43])))
	ZP = m.Env.PyDict_SetItem(m, cV, ZN, ZO)
	a = m.M
	if ZP < yS {
		ov = yS
		goto al
	}
	yU = 0
	yV = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[80])))
	ZR = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[116])))
	ZS = m.Env.PyDict_SetItem(m, cV, ZQ, ZR)
	a = m.M
	if ZS < yU {
		ov = yU
		goto al
	}
	nl = 0
	it = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[221])))
	ZU = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	ZV = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[12])))
	ZW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[222])))
	cW = Fn5894(m, it+763728, nl, ZT, ZU, ZV, ZW)
	a = m.M
	if cW == nl {
		ov = nl
		goto al
	}
	ZX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = cV
	iu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iu {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = iu + 1
	if iu == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = iu
	if iu != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bk:
	ZY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ZZ = m.G11
	Z0 = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[223])))
	if ZY != ZZ {
		goto kc
	}
	Z1 = m.Env.PyDict_SetItem(m, e, yW, cW)
	a = m.M
	yX = Z1
kd:
	if 0 <= yX {
		goto ke
	}
	nm = 0
	l = 326
	n = e
	o = nm
	p = nm
	q = cW
	i = H
	r = y
	s = nm
	goto a
kc:
	Z2 = m.Env.PyObject_SetItem(m, e, yW, cW)
	a = m.M
	yX = Z2
	goto kd
ke:
	yY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < yY {
		goto e6
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = yZ
	if yZ != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
e6:
	eC = m.Env.PyDict_New(m)
	a = m.M
	if eC == 0 {
		a0 = 329
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	y0 = 0
	y1 = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[80])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[224])))
	Z5 = m.Env.PyDict_SetItem(m, eC, Z3, Z4)
	a = m.M
	if Z5 < y0 {
		KJ = y0
		goto cY
	}
	nn = 0
	iv = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[225])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[59])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[12])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[226])))
	cX = Fn5894(m, iv+763744, nn, Z6, Z7, Z8, Z9)
	a = m.M
	if cX == nn {
		KJ = nn
		goto cY
	}
	aaa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+76)) = eC
	iw = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iw + 1
	if iw == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iw
	if iw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bl:
	aab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aac = m.G11
	aad = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[187])))
	if aab != aac {
		goto kf
	}
	aae = m.Env.PyDict_SetItem(m, e, y2, cX)
	a = m.M
	y3 = aae
kg:
	if 0 <= y3 {
		goto kh
	}
	no = 0
	l = 329
	n = e
	o = no
	p = no
	q = no
	i = H
	r = y
	s = cX
	goto a
kf:
	aaf = m.Env.PyObject_SetItem(m, e, y2, cX)
	a = m.M
	y3 = aaf
	goto kg
kh:
	y4 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < y4 {
		goto e7
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = y5
	if y5 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
e7:
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD == 0 {
		a0 = 332
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	y6 = 0
	y7 = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[80])))
	aah = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[70])))
	aai = m.Env.PyDict_SetItem(m, eD, aag, aah)
	a = m.M
	if aai < y6 {
		KI = y6
		goto cZ
	}
	np = 0
	ix = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[227])))
	aak = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[59])))
	aal = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[12])))
	aam = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[228])))
	cY = Fn5894(m, ix+763760, np, aaj, aak, aal, aam)
	a = m.M
	if cY == np {
		KI = np
		goto cZ
	}
	aan = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = eD
	iy = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = iy + 1
	if iy == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = iy
	if iy != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bm:
	aao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aap = m.G11
	aaq = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[178])))
	if aao != aap {
		goto ki
	}
	aar = m.Env.PyDict_SetItem(m, e, y8, cY)
	a = m.M
	y9 = aar
kj:
	if 0 <= y9 {
		goto kk
	}
	nq = 0
	l = 332
	n = e
	o = nq
	p = nq
	q = cY
	i = H
	r = y
	s = nq
	goto a
ki:
	aas = m.Env.PyObject_SetItem(m, e, y8, cY)
	a = m.M
	y9 = aas
	goto kj
kk:
	za = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < za {
		goto e8
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = zb
	if zb != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
e8:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		a0 = 335
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	zc = 0
	zd = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[139])))
	aau = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[43])))
	aav = m.Env.PyDict_SetItem(m, cZ, aat, aau)
	a = m.M
	if aav < zc {
		ou = zc
		goto am
	}
	ze = 0
	zf = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[80])))
	aax = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[116])))
	aay = m.Env.PyDict_SetItem(m, cZ, aaw, aax)
	a = m.M
	if aay < ze {
		ou = ze
		goto am
	}
	nr = 0
	iz = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[229])))
	aaA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[59])))
	aaB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[12])))
	aaC = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[230])))
	c0 = Fn5894(m, iz+763776, nr, aaz, aaA, aaB, aaC)
	a = m.M
	if c0 == nr {
		ou = nr
		goto am
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = cZ
	iA = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iA {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iA + 1
	if iA == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iA
	if iA != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bn:
	aaE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aaF = m.G11
	aaG = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[142])))
	if aaE != aaF {
		goto kl
	}
	aaH = m.Env.PyDict_SetItem(m, e, zg, c0)
	a = m.M
	zh = aaH
km:
	if 0 <= zh {
		goto kn
	}
	ns = 0
	l = 335
	n = e
	o = ns
	p = ns
	q = ns
	i = H
	r = y
	s = c0
	goto a
kl:
	aaI = m.Env.PyObject_SetItem(m, e, zg, c0)
	a = m.M
	zh = aaI
	goto km
kn:
	zi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < zi {
		goto e9
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = zj
	if zj != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
e9:
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		a0 = 340
		a1 = e
		a2 = 0
		a3 = H
		a4 = y
		goto m
	}
	zk = 0
	zl = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[80])))
	aaK = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[68])))
	aaL = m.Env.PyDict_SetItem(m, eE, aaJ, aaK)
	a = m.M
	if aaL < zk {
		KH = zk
		goto c0
	}
	nt = 0
	iB = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[231])))
	aaN = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[59])))
	aaO = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[12])))
	aaP = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[232])))
	c1 = Fn5894(m, iB+763792, nt, aaM, aaN, aaO, aaP)
	a = m.M
	if c1 == nt {
		KH = nt
		goto c0
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = eE
	iC = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < iC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = iC + 1
	if iC == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = iC
	if iC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bo:
	aaR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aaS = m.G11
	aaT = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[148])))
	if aaR != aaS {
		goto ko
	}
	aaU = m.Env.PyDict_SetItem(m, e, zm, c1)
	a = m.M
	zn = aaU
kp:
	if 0 <= zn {
		goto kq
	}
	nu = 0
	l = 340
	n = e
	o = nu
	p = nu
	q = c1
	i = H
	r = y
	s = nu
	goto a
ko:
	aaV = m.Env.PyObject_SetItem(m, e, zm, c1)
	a = m.M
	zn = aaV
	goto kp
kq:
	zo = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < zo {
		goto fa
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = zp
	if zp != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
fa:
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[192])))
	fH = Fn5892(m, H, aaX, y, e)
	a = m.M
	if fH == 0 {
		ax = fG
		ay = e
		az = H
		aA = y
		goto i
	}
	aaY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	zq = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[12])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[192])))
	aa1 = m.Env.PyDict_SetItem(m, aaZ, aa0, fH)
	a = m.M
	if !(0 <= aa1) {
		nv = 0
		l = fG
		n = e
		o = nv
		p = nv
		q = fH
		i = H
		r = y
		s = nv
		goto a
	}
	zr = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < zr {
		goto fb
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = zs
	if zs != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
fb:
	zt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < zt {
		goto fc
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = zu
	if zu != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
fc:
	zv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < zv {
		goto fd
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = zw
	if zw != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
fd:
	zx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < zx {
		goto fe
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = zy
	if zy != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
fe:
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[192])))
	c2 = Fn5888(m, aa3)
	a = m.M
	if c2 == 0 {
		v = 1
		u = b
		w = 346
		goto b
	}
	aa4 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[43])))
	fI = Fn5888(m, aa5)
	a = m.M
	if fI == 0 {
		zz = 0
		aj = j
		ak = b
		al = 346
		am = zz
		an = zz
		ao = c2
		goto h
	}
	zA = 0
	aa6 = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[43])))
	gB = Fn5888(m, aa7)
	a = m.M
	if gB == 0 {
		ea = 346
		eb = fI
		ec = c2
		ed = zA
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	gC = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gC == 0 {
		d5 = 346
		d6 = gB
		d7 = fI
		d8 = c2
		d9 = zA
		goto w
	}
	zB = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < zB {
		goto ff
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = zC
	if zC != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
ff:
	zD = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < zD {
		goto fg
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = zE
	if zE != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
fg:
	gD = Fn5896(m, c2, gC)
	a = m.M
	if gD == 0 {
		KF = gC
		KG = c2
		goto c1
	}
	zF = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < zF {
		goto fh
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = zG
	if zG != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fh:
	zH = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < zH {
		goto fi
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = zI
	if zI != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aO == 0 {
		zJ = 0
		KC = gD
		KD = zJ
		KE = zJ
		goto c2
	}
	zK = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < zK {
		goto fj
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = zL
	if zL != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
fj:
	zM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < zM {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = zM + 1
kr:
	h = Fn5889(m, aO)
	a = m.M
	if h == 0 {
		KC = aO
		KD = aO
		KE = 0
		goto c2
	}
	zN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < zN {
		goto fk
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = zO
	if zO != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
fk:
	k = Fn5890(m, h)
	a = m.M
	if k == 0 {
		KF = aO
		KG = h
		goto c1
	}
	zP = 0
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[233])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[59])))
	d = Fn5891(m, k, h, zR, zR, aa8, zP)
	a = m.M
	if d == 0 {
		a5 = 346
		a6 = k
		a7 = aO
		a8 = h
		a9 = zP
		goto l
	}
	if h == aO {
		goto ks
	}
	zS = 0
	aa9 = m.G1
	aba = m.Env.PyDict_SetItemString(m, d, aa9+84701, aO)
	a = m.M
	if !(zS <= aba) {
		gT = 346
		gU = k
		gV = zS
		gW = aO
		gX = d
		gY = h
		goto C
	}
ks:
	zT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < zT {
		goto fl
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = zU
	if zU != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
fl:
	gE = 347
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		ax = gE
		ay = k
		az = d
		aA = h
		goto i
	}
	zV = 0
	zW = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[199])))
	abc = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[43])))
	abd = m.Env.PyDict_SetItem(m, bk, abb, abc)
	a = m.M
	if abd < zV {
		K = gE
		L = k
		N = bk
		O = d
		P = h
		Q = zV
		goto d
	}
	zX = 0
	zY = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[56])))
	abf = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[43])))
	abg = m.Env.PyDict_SetItem(m, bk, abe, abf)
	a = m.M
	if abg < zX {
		K = gE
		L = k
		N = bk
		O = d
		P = h
		Q = zX
		goto d
	}
	zZ = 0
	z0 = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[80])))
	abi = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[81])))
	abj = m.Env.PyDict_SetItem(m, bk, abh, abi)
	a = m.M
	if abj < zZ {
		K = gE
		L = k
		N = bk
		O = d
		P = h
		Q = zZ
		goto d
	}
	nw = 0
	iD = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[234])))
	abl = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[59])))
	abm = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[12])))
	abn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[235])))
	c3 = Fn5894(m, iD+763808, nw, abk, abl, abm, abn)
	a = m.M
	if c3 == nw {
		K = gE
		L = k
		N = bk
		O = d
		P = h
		Q = nw
		goto d
	}
	abo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = bk
	iE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iE {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iE + 1
	if iE == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iE
	if iE != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bp:
	abp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abq = m.G11
	abr = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[236])))
	if abp != abq {
		goto kt
	}
	abs = m.Env.PyDict_SetItem(m, d, z1, c3)
	a = m.M
	z2 = abs
ku:
	if 0 <= z2 {
		goto kv
	}
	nx = 0
	l = gE
	n = k
	o = nx
	p = nx
	q = nx
	i = d
	r = h
	s = c3
	goto a
kt:
	abt = m.Env.PyObject_SetItem(m, d, z1, c3)
	a = m.M
	z2 = abt
	goto ku
kv:
	z3 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < z3 {
		goto fm
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = z4
	if z4 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fm:
	iF = 350
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		ax = iF
		ay = k
		az = d
		aA = h
		goto i
	}
	z5 = 0
	z6 = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[199])))
	abv = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[43])))
	abw = m.Env.PyDict_SetItem(m, bD, abu, abv)
	a = m.M
	if abw < z5 {
		K = iF
		L = k
		N = z5
		O = d
		P = h
		Q = bD
		goto d
	}
	z7 = 0
	z8 = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[80])))
	aby = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[81])))
	abz = m.Env.PyDict_SetItem(m, bD, abx, aby)
	a = m.M
	if abz < z7 {
		K = iF
		L = k
		N = z7
		O = d
		P = h
		Q = bD
		goto d
	}
	ny = 0
	iG = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[237])))
	abB = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[59])))
	abC = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[12])))
	abD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[238])))
	c4 = Fn5894(m, iG+763824, ny, abA, abB, abC, abD)
	a = m.M
	if c4 == ny {
		K = iF
		L = k
		N = ny
		O = d
		P = h
		Q = bD
		goto d
	}
	abE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bD
	iH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iH {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = iH + 1
	if iH == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = iH
	if iH != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bq:
	abF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	abG = m.G11
	abH = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[239])))
	if abF != abG {
		goto kw
	}
	abI = m.Env.PyDict_SetItem(m, d, z9, c4)
	a = m.M
	Aa = abI
kx:
	if 0 <= Aa {
		goto ky
	}
	nz = 0
	l = iF
	n = k
	o = nz
	p = nz
	q = c4
	i = d
	r = h
	s = nz
	goto a
kw:
	abJ = m.Env.PyObject_SetItem(m, d, z9, c4)
	a = m.M
	Aa = abJ
	goto kx
ky:
	Ab = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < Ab {
		goto fn
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = Ac
	if Ac != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fn:
	gF = 354
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		ax = gF
		ay = k
		az = d
		aA = h
		goto i
	}
	Ad = 0
	Ae = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[199])))
	abL = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[43])))
	abM = m.Env.PyDict_SetItem(m, bl, abK, abL)
	a = m.M
	if abM < Ad {
		K = gF
		L = k
		N = bl
		O = d
		P = h
		Q = Ad
		goto d
	}
	Af = 0
	Ag = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[240])))
	abO = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[43])))
	abP = m.Env.PyDict_SetItem(m, bl, abN, abO)
	a = m.M
	if abP < Af {
		K = gF
		L = k
		N = bl
		O = d
		P = h
		Q = Af
		goto d
	}
	Ah = 0
	Ai = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[80])))
	abR = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[43])))
	abS = m.Env.PyDict_SetItem(m, bl, abQ, abR)
	a = m.M
	if abS < Ah {
		K = gF
		L = k
		N = bl
		O = d
		P = h
		Q = Ah
		goto d
	}
	nA = 0
	iI = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[241])))
	abU = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[59])))
	abV = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[12])))
	abW = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[242])))
	bQ = Fn5894(m, iI+763840, nA, abT, abU, abV, abW)
	a = m.M
	if bQ == nA {
		K = gF
		L = k
		N = bl
		O = d
		P = h
		Q = nA
		goto d
	}
	abX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	abY = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = nB
	Aj = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < Aj {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(nB))) = Aj + 1
kz:
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = bl
	iJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iJ + 1
	if iJ == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iJ
	if iJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
br:
	abZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab0 = m.G11
	ab1 = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[244])))
	if abZ != ab0 {
		goto kA
	}
	ab2 = m.Env.PyDict_SetItem(m, d, Ak, bQ)
	a = m.M
	Al = ab2
kB:
	if 0 <= Al {
		goto kC
	}
	nC = 0
	l = gF
	n = k
	o = nC
	p = nC
	q = nC
	i = d
	r = h
	s = bQ
	goto a
kA:
	ab3 = m.Env.PyObject_SetItem(m, d, Ak, bQ)
	a = m.M
	Al = ab3
	goto kB
kC:
	Am = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Am {
		goto fo
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = An
	if An != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
fo:
	lf = 358
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		ax = lf
		ay = k
		az = d
		aA = h
		goto i
	}
	Ao = 0
	Ap = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[80])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[245])))
	ab6 = m.Env.PyDict_SetItem(m, c5, ab4, ab5)
	a = m.M
	if ab6 < Ao {
		K = lf
		L = k
		N = Ao
		O = d
		P = h
		Q = c5
		goto d
	}
	nD = 0
	iK = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[246])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[59])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[12])))
	aca = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[247])))
	c6 = Fn5894(m, iK+763856, nD, ab7, ab8, ab9, aca)
	a = m.M
	if c6 == nD {
		K = lf
		L = k
		N = nD
		O = d
		P = h
		Q = c5
		goto d
	}
	acb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+76)) = c5
	iL = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < iL {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iL + 1
	if iL == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iL
	if iL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bs:
	acc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acd = m.G11
	ace = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[248])))
	if acc != acd {
		goto kD
	}
	acf = m.Env.PyDict_SetItem(m, d, Aq, c6)
	a = m.M
	Ar = acf
kE:
	if 0 <= Ar {
		goto kF
	}
	nE = 0
	l = lf
	n = k
	o = nE
	p = nE
	q = c6
	i = d
	r = h
	s = nE
	goto a
kD:
	acg = m.Env.PyObject_SetItem(m, d, Aq, c6)
	a = m.M
	Ar = acg
	goto kE
kF:
	As = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < As {
		goto fp
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = At
	if At != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fp:
	iM = 363
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		ax = iM
		ay = k
		az = d
		aA = h
		goto i
	}
	Au = 0
	Av = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[199])))
	aci = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[43])))
	acj = m.Env.PyDict_SetItem(m, bE, ach, aci)
	a = m.M
	if acj < Au {
		K = iM
		L = k
		N = bE
		O = d
		P = h
		Q = Au
		goto d
	}
	Aw = 0
	Ax = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[80])))
	acl = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[249])))
	acm = m.Env.PyDict_SetItem(m, bE, ack, acl)
	a = m.M
	if acm < Aw {
		bu = iM
		bv = k
		bw = bE
		bx = d
		by = h
		bz = Aw
		goto q
	}
	nF = 0
	iN = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[250])))
	aco = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[59])))
	acp = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[12])))
	acq = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[251])))
	c7 = Fn5894(m, iN+763872, nF, acn, aco, acp, acq)
	a = m.M
	if c7 == nF {
		bu = iM
		bv = k
		bw = bE
		bx = d
		by = h
		bz = nF
		goto q
	}
	acr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+76)) = bE
	iO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iO + 1
	if iO == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iO
	if iO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bt:
	acs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	act = m.G11
	acu = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[252])))
	if acs != act {
		goto kG
	}
	acv = m.Env.PyDict_SetItem(m, d, Ay, c7)
	a = m.M
	Az = acv
kH:
	if 0 <= Az {
		goto kI
	}
	nG = 0
	l = iM
	n = k
	o = nG
	p = nG
	q = nG
	i = d
	r = h
	s = c7
	goto a
kG:
	acw = m.Env.PyObject_SetItem(m, d, Ay, c7)
	a = m.M
	Az = acw
	goto kH
kI:
	AA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < AA {
		goto fq
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = AB
	if AB != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
fq:
	lg = 368
	c8 = m.Env.PyDict_New(m)
	a = m.M
	if c8 == 0 {
		ax = lg
		ay = k
		az = d
		aA = h
		goto i
	}
	AC = 0
	AD = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[80])))
	acy = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[81])))
	acz = m.Env.PyDict_SetItem(m, c8, acx, acy)
	a = m.M
	if acz < AC {
		bu = lg
		bv = k
		bw = AC
		bx = d
		by = h
		bz = c8
		goto q
	}
	nH = 0
	iP = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[253])))
	acB = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[59])))
	acC = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[12])))
	acD = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[254])))
	c9 = Fn5894(m, iP+763888, nH, acA, acB, acC, acD)
	a = m.M
	if c9 == nH {
		bu = lg
		bv = k
		bw = nH
		bx = d
		by = h
		bz = c8
		goto q
	}
	acE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+76)) = c8
	iQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iQ + 1
	if iQ == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iQ
	if iQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bu:
	acF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	acG = m.G11
	acH = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[255])))
	if acF != acG {
		goto kJ
	}
	acI = m.Env.PyDict_SetItem(m, d, AE, c9)
	a = m.M
	AF = acI
kK:
	if 0 <= AF {
		goto kL
	}
	nI = 0
	l = lg
	n = k
	o = nI
	p = nI
	q = c9
	i = d
	r = h
	s = nI
	goto a
kJ:
	acJ = m.Env.PyObject_SetItem(m, d, AE, c9)
	a = m.M
	AF = acJ
	goto kK
kL:
	AG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < AG {
		goto fr
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = AH
	if AH != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
fr:
	gG = 372
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		ax = gG
		ay = k
		az = d
		aA = h
		goto i
	}
	AI = 0
	AJ = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[199])))
	acL = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[43])))
	acM = m.Env.PyDict_SetItem(m, bm, acK, acL)
	a = m.M
	if acM < AI {
		bu = gG
		bv = k
		bw = bm
		bx = d
		by = h
		bz = AI
		goto q
	}
	AK = 0
	AL = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[240])))
	acO = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[43])))
	acP = m.Env.PyDict_SetItem(m, bm, acN, acO)
	a = m.M
	if acP < AK {
		bu = gG
		bv = k
		bw = bm
		bx = d
		by = h
		bz = AK
		goto q
	}
	AM = 0
	AN = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[80])))
	acR = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[43])))
	acS = m.Env.PyDict_SetItem(m, bm, acQ, acR)
	a = m.M
	if acS < AM {
		bu = gG
		bv = k
		bw = bm
		bx = d
		by = h
		bz = AM
		goto q
	}
	nJ = 0
	iR = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[256])))
	acU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[59])))
	acV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[12])))
	acW = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[257])))
	bR = Fn5894(m, iR+763904, nJ, acT, acU, acV, acW)
	a = m.M
	if bR == nJ {
		bu = gG
		bv = k
		bw = bm
		bx = d
		by = h
		bz = nJ
		goto q
	}
	acX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	acY = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(bR)+64)) = nK
	AO = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < AO {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = AO + 1
kM:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = bm
	iS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iS + 1
	if iS == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iS
	if iS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bv:
	acZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac0 = m.G11
	ac1 = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[258])))
	if acZ != ac0 {
		goto kN
	}
	ac2 = m.Env.PyDict_SetItem(m, d, AP, bR)
	a = m.M
	AQ = ac2
kO:
	if 0 <= AQ {
		goto kP
	}
	nL = 0
	l = gG
	n = k
	o = nL
	p = nL
	q = nL
	i = d
	r = h
	s = bR
	goto a
kN:
	ac3 = m.Env.PyObject_SetItem(m, d, AP, bR)
	a = m.M
	AQ = ac3
	goto kO
kP:
	AR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < AR {
		goto fs
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = AS
	if AS != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
fs:
	gH = 379
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		ax = gH
		ay = k
		az = d
		aA = h
		goto i
	}
	AT = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[199])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[43])))
	ac6 = m.Env.PyDict_SetItem(m, bn, ac4, ac5)
	a = m.M
	if ac6 < 0 {
		d5 = gH
		d6 = k
		d7 = d
		d8 = h
		d9 = bn
		goto w
	}
	AU = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[210])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[249])))
	ac9 = m.Env.PyDict_SetItem(m, bn, ac7, ac8)
	a = m.M
	if ac9 < 0 {
		d5 = gH
		d6 = k
		d7 = d
		d8 = h
		d9 = bn
		goto w
	}
	AV = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[80])))
	adb = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[81])))
	adc = m.Env.PyDict_SetItem(m, bn, ada, adb)
	a = m.M
	if adc < 0 {
		d5 = gH
		d6 = k
		d7 = d
		d8 = h
		d9 = bn
		goto w
	}
	iT = m.G1
	AW = 0
	add = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[259])))
	ade = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[59])))
	adf = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[12])))
	adg = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[260])))
	da = Fn5894(m, iT+763920, AW, add, ade, adf, adg)
	a = m.M
	if da == AW {
		d5 = gH
		d6 = k
		d7 = d
		d8 = h
		d9 = bn
		goto w
	}
	adh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+76)) = bn
	iU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iU + 1
	if iU == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iU
	if iU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	adi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	adj = m.G11
	adk = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[261])))
	if adi != adj {
		goto kQ
	}
	adl = m.Env.PyDict_SetItem(m, d, AX, da)
	a = m.M
	AY = adl
kR:
	if 0 <= AY {
		goto kS
	}
	nM = 0
	l = gH
	n = k
	o = nM
	p = nM
	q = da
	i = d
	r = h
	s = nM
	goto a
kQ:
	adm = m.Env.PyObject_SetItem(m, d, AX, da)
	a = m.M
	AY = adm
	goto kR
kS:
	AZ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < AZ {
		goto ft
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = A0
	if A0 != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ft:
	nN = 387
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		ax = nN
		ay = k
		az = d
		aA = h
		goto i
	}
	A1 = 0
	A2 = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[199])))
	ado = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[43])))
	adp = m.Env.PyDict_SetItem(m, bS, adn, ado)
	a = m.M
	if adp < A1 {
		lt = A1
		goto M
	}
	A3 = 0
	A4 = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[56])))
	adr = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[43])))
	ads = m.Env.PyDict_SetItem(m, bS, adq, adr)
	a = m.M
	if ads < A3 {
		lt = A3
		goto M
	}
	A5 = 0
	A6 = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[80])))
	adu = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[81])))
	adv = m.Env.PyDict_SetItem(m, bS, adt, adu)
	a = m.M
	if adv < A5 {
		lt = A5
		goto M
	}
	nO = 0
	iV = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[262])))
	adx = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[59])))
	ady = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[12])))
	adz = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[263])))
	db = Fn5894(m, iV+763936, nO, adw, adx, ady, adz)
	a = m.M
	if db == nO {
		lt = nO
		goto M
	}
	adA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = bS
	iW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iW + 1
	if iW == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iW
	if iW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bx:
	adB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	adC = m.G11
	adD = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[264])))
	if adB != adC {
		goto kT
	}
	adE = m.Env.PyDict_SetItem(m, d, A7, db)
	a = m.M
	A8 = adE
kU:
	if 0 <= A8 {
		goto kV
	}
	nP = 0
	l = nN
	n = k
	o = nP
	p = nP
	q = nP
	i = d
	r = h
	s = db
	goto a
kT:
	adF = m.Env.PyObject_SetItem(m, d, A7, db)
	a = m.M
	A8 = adF
	goto kU
kV:
	A9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < A9 {
		goto fu
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Ba
	if Ba != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
fu:
	gI = 391
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		ax = gI
		ay = k
		az = d
		aA = h
		goto i
	}
	Bb = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[195])))
	adH = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[265])))
	adI = m.Env.PyDict_SetItem(m, bo, adG, adH)
	a = m.M
	if adI < 0 {
		d5 = gI
		d6 = k
		d7 = d
		d8 = h
		d9 = bo
		goto w
	}
	Bc = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[120])))
	adK = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[43])))
	adL = m.Env.PyDict_SetItem(m, bo, adJ, adK)
	a = m.M
	if adL < 0 {
		d5 = gI
		d6 = k
		d7 = d
		d8 = h
		d9 = bo
		goto w
	}
	Bd = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[80])))
	adN = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[81])))
	adO = m.Env.PyDict_SetItem(m, bo, adM, adN)
	a = m.M
	if adO < 0 {
		d5 = gI
		d6 = k
		d7 = d
		d8 = h
		d9 = bo
		goto w
	}
	iX = m.G1
	Be = 0
	adP = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[266])))
	adQ = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[59])))
	adR = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[12])))
	adS = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[267])))
	dc = Fn5894(m, iX+763952, Be, adP, adQ, adR, adS)
	a = m.M
	if dc == Be {
		d5 = gI
		d6 = k
		d7 = d
		d8 = h
		d9 = bo
		goto w
	}
	adT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+76)) = bo
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iY + 1
	if iY == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iY
	if iY != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
by:
	adU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	adV = m.G11
	adW = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[268])))
	if adU != adV {
		goto kW
	}
	adX = m.Env.PyDict_SetItem(m, d, Bf, dc)
	a = m.M
	Bg = adX
kX:
	if 0 <= Bg {
		goto kY
	}
	nQ = 0
	l = gI
	n = k
	o = nQ
	p = nQ
	q = dc
	i = d
	r = h
	s = nQ
	goto a
kW:
	adY = m.Env.PyObject_SetItem(m, d, Bf, dc)
	a = m.M
	Bg = adY
	goto kX
kY:
	Bh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Bh {
		goto fv
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Bi
	if Bi != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
fv:
	Bj = 346
	adZ = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[233])))
	fJ = Fn5892(m, k, ad0, h, d)
	a = m.M
	if fJ == 0 {
		ax = Bj
		ay = k
		az = d
		aA = h
		goto i
	}
	ad1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fJ)
	a = m.M
	Bk = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[12])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[233])))
	ad4 = m.Env.PyDict_SetItem(m, ad2, ad3, fJ)
	a = m.M
	if !(0 <= ad4) {
		nR = 0
		l = Bj
		n = k
		o = nR
		p = nR
		q = fJ
		i = d
		r = h
		s = nR
		goto a
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Bl {
		goto fw
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Bm
	if Bm != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
fw:
	Bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Bn {
		goto fx
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Bo
	if Bo != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
fx:
	Bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Bp {
		goto fy
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Bq
	if Bq != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
fy:
	Br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Br {
		goto fz
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Bs
	if Bs != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
fz:
	ad5 = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(ad5)+uint32(_consts[192])))
	fK = Fn5888(m, ad6)
	a = m.M
	if fK == 0 {
		v = 1
		u = b
		w = 402
		goto b
	}
	ad7 = m.G1
	ars = *(*int64)(unsafe.Add(a, uint32(ad7)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ars
	gJ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gJ == 0 {
		Bt = 0
		aj = j
		ak = b
		al = 402
		am = Bt
		an = Bt
		ao = fK
		goto h
	}
	gK = Fn5896(m, fK, gJ)
	a = m.M
	if gK == 0 {
		Ky = gJ
		Kz = fK
		goto c3
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Bu {
		goto fA
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Bv
	if Bv != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
fA:
	Bw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Bw {
		goto fB
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Bx
	if Bx != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gK
	By = 0
	aP = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aP == 0 {
		lh = 0
		eg = 402
		eh = lh
		ei = lh
		ej = lh
		ek = gK
		el = lh
		em = By
		goto y
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Bz {
		goto fC
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = BA
	if BA != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
fC:
	BB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < BB {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = BB + 1
kZ:
	ab = Fn5889(m, aP)
	a = m.M
	if ab == 0 {
		li = 0
		l = 402
		n = aP
		o = li
		p = li
		q = li
		i = aP
		r = li
		s = By
		goto a
	}
	BC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < BC {
		goto fD
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = BD
	if BD != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
fD:
	av = Fn5890(m, ab)
	a = m.M
	if av == 0 {
		Ky = aP
		Kz = ab
		goto c3
	}
	iZ = 402
	nS = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[270])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[59])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[271])))
	V = Fn5891(m, av, ab, BE, BE, ad8, ad9)
	a = m.M
	if V == 0 {
		ax = iZ
		ay = aP
		az = av
		aA = ab
		goto i
	}
	if ab == aP {
		goto k0
	}
	BF = 0
	aea = m.G1
	aeb = m.Env.PyDict_SetItemString(m, V, aea+84701, aP)
	a = m.M
	if aeb < BF {
		bu = iZ
		bv = aP
		bw = V
		bx = av
		by = ab
		bz = BF
		goto q
	}
k0:
	BG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < BG {
		goto fE
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = BH
	if BH != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
fE:
	nT = 0
	aZ = m.Env.PyList_New(m, nT)
	a = m.M
	if aZ == 0 {
		BI = 0
		eg = iZ
		eh = BI
		ei = BI
		ej = V
		ek = av
		el = ab
		em = nT
		goto y
	}
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		bu = 407
		bv = aZ
		bw = V
		bx = av
		by = ab
		bz = nT
		goto q
	}
	BJ = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[195])))
	aed = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[272])))
	aee = m.Env.PyDict_SetItem(m, bT, aec, aed)
	a = m.M
	if aee < 0 {
		goto N
	}
	BK = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[120])))
	aeg = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[43])))
	aeh = m.Env.PyDict_SetItem(m, bT, aef, aeg)
	a = m.M
	if aeh < 0 {
		goto N
	}
	BL = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[80])))
	aej = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[81])))
	aek = m.Env.PyDict_SetItem(m, bT, aei, aej)
	a = m.M
	if aek < 0 {
		goto N
	}
	i0 = m.G1
	BM = 0
	ael = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[273])))
	aem = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[59])))
	aen = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[12])))
	aeo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[274])))
	bU = Fn5894(m, i0+763968, BM, ael, aem, aen, aeo)
	a = m.M
	if bU == BM {
		goto N
	}
	aep = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	aeq = m.Env.PyList_Append(m, aZ, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = bT
	i1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i1 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = i1 + 1
	if i1 == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = i1
	if i1 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bz:
	aer = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aes = m.G11
	aet = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[61])))
	if aer != aes {
		goto k1
	}
	aeu = m.Env.PyDict_SetItem(m, V, BN, bU)
	a = m.M
	BO = aeu
k2:
	if 0 <= BO {
		goto k3
	}
	BP = 0
	l = 407
	n = aZ
	o = bU
	p = BP
	q = V
	i = av
	r = ab
	s = BP
	goto a
k1:
	aev = m.Env.PyObject_SetItem(m, V, BN, bU)
	a = m.M
	BO = aev
	goto k2
k3:
	BQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < BQ {
		goto fF
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = BR
	if BR != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
fF:
	eF = m.Env.PyDict_New(m)
	a = m.M
	if eF == 0 {
		gT = 425
		gU = aZ
		gV = 0
		gW = V
		gX = av
		gY = ab
		goto C
	}
	BS = 0
	BT = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[80])))
	aex = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[68])))
	aey = m.Env.PyDict_SetItem(m, eF, aew, aex)
	a = m.M
	if aey < BS {
		Kw = BS
		goto c4
	}
	nU = 0
	i2 = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[275])))
	aeA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[59])))
	aeB = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[12])))
	aeC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[276])))
	dd = Fn5894(m, i2+763984, nU, aez, aeA, aeB, aeC)
	a = m.M
	if dd == nU {
		Kw = nU
		goto c4
	}
	aeD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = eF
	i3 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < i3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = i3 + 1
	if i3 == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = i3
	if i3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bA:
	aeE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aeF = m.G11
	aeG = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[145])))
	if aeE != aeF {
		goto k4
	}
	aeH = m.Env.PyDict_SetItem(m, V, BU, dd)
	a = m.M
	BV = aeH
k5:
	if 0 <= BV {
		goto k6
	}
	BW = 0
	l = 425
	n = aZ
	o = BW
	p = BW
	q = V
	i = av
	r = ab
	s = dd
	goto a
k4:
	aeI = m.Env.PyObject_SetItem(m, V, BU, dd)
	a = m.M
	BV = aeI
	goto k5
k6:
	BX = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < BX {
		goto fG
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = BY
	if BY != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
fG:
	eG = m.Env.PyDict_New(m)
	a = m.M
	if eG == 0 {
		gT = 428
		gU = aZ
		gV = 0
		gW = V
		gX = av
		gY = ab
		goto C
	}
	BZ = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[80])))
	aeK = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[68])))
	aeL = m.Env.PyDict_SetItem(m, eG, aeJ, aeK)
	a = m.M
	if aeL < 0 {
		goto c5
	}
	i4 = m.G1
	B0 = 0
	aeM = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[277])))
	aeN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[59])))
	aeO = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[12])))
	aeP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[278])))
	de = Fn5894(m, i4+764000, B0, aeM, aeN, aeO, aeP)
	a = m.M
	if de == B0 {
		goto c5
	}
	aeQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = eG
	i5 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < i5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = i5 + 1
	if i5 == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bB:
	aeR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aeS = m.G11
	aeT = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[148])))
	if aeR != aeS {
		goto k7
	}
	aeU = m.Env.PyDict_SetItem(m, V, B1, de)
	a = m.M
	B2 = aeU
k8:
	if 0 <= B2 {
		goto k9
	}
	B3 = 0
	l = 428
	n = aZ
	o = de
	p = B3
	q = V
	i = av
	r = ab
	s = B3
	goto a
k7:
	aeV = m.Env.PyObject_SetItem(m, V, B1, de)
	a = m.M
	B2 = aeV
	goto k8
k9:
	B4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < B4 {
		goto fH
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = B5
	if B5 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
fH:
	aeW = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[270])))
	eH = Fn5892(m, av, aeX, ab, V)
	a = m.M
	if eH == 0 {
		gT = iZ
		gU = aZ
		gV = 0
		gW = V
		gX = av
		gY = ab
		goto C
	}
	aeY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	Fn5897(m, aZ, eH)
	a = m.M
	B6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < B6 {
		goto fI
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = B7
	if B7 != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
fI:
	B8 = 0
	B9 = m.G1
	aeZ = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[12])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[270])))
	ae1 = m.Env.PyDict_SetItem(m, aeZ, ae0, eH)
	a = m.M
	if !(B8 <= ae1) {
		Ca = 0
		l = iZ
		n = B8
		o = eH
		p = Ca
		q = V
		i = av
		r = ab
		s = Ca
		goto a
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Cb {
		goto fJ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = Cc
	if Cc != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
fJ:
	Cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Cd {
		goto fK
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Ce
	if Ce != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
fK:
	Cf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Cf {
		goto fL
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Cg
	if Cg != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
fL:
	Ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < Ch {
		goto fM
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Ci
	if Ci != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fM:
	Cj = 0
	lj = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[15])))
	Ck = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[279])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[59])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[280])))
	t = Fn5891(m, Cj, ae2, Ck, Ck, ae3, ae4)
	a = m.M
	if t == 0 {
		v = 1
		u = b
		w = 434
		goto b
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		Kv = Cj
		goto c6
	}
	Cl = 0
	ae5 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[281])))
	ae7 = m.G5
	ae8 = m.Env.PyDict_SetItem(m, bp, ae6, ae7)
	a = m.M
	if ae8 < Cl {
		ls = Cl
		goto O
	}
	Cm = 0
	ae9 = m.G1
	afa = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[282])))
	afb = m.G5
	afc = m.Env.PyDict_SetItem(m, bp, afa, afb)
	a = m.M
	if afc < Cm {
		ls = Cm
		goto O
	}
	nV = 0
	afd = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(afd)+uint32(_consts[283])))
	aff = m.G5
	afg = m.Env.PyDict_SetItem(m, bp, afe, aff)
	a = m.M
	if afg < nV {
		ls = nV
		goto O
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		ls = nV
		goto O
	}
	Cn = 0
	Co = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[284])))
	afi = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[285])))
	afj = m.Env.PyDict_SetItem(m, bi, afh, afi)
	a = m.M
	if afj < Cn {
		kt = Cn
		goto E
	}
	Cp = 0
	Cq = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[281])))
	afl = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[113])))
	afm = m.Env.PyDict_SetItem(m, bi, afk, afl)
	a = m.M
	if afm < Cp {
		kt = Cp
		goto E
	}
	Cr = 0
	Cs = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[282])))
	afo = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[286])))
	afp = m.Env.PyDict_SetItem(m, bi, afn, afo)
	a = m.M
	if afp < Cr {
		kt = Cr
		goto E
	}
	Ct = 0
	Cu = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[283])))
	afr = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[287])))
	afs = m.Env.PyDict_SetItem(m, bi, afq, afr)
	a = m.M
	if afs < Ct {
		kt = Ct
		goto E
	}
	Cv = 0
	Cw = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[80])))
	afu = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[81])))
	afv = m.Env.PyDict_SetItem(m, bi, aft, afu)
	a = m.M
	if afv < Cv {
		kt = Cv
		goto E
	}
	Cx = 0
	i6 = m.G1
	afw = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[288])))
	afx = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[59])))
	afy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[12])))
	afz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[289])))
	bV = Fn5894(m, i6+764016, Cx, afw, afx, afy, afz)
	a = m.M
	if bV == 0 {
		nW = 0
		l = 439
		n = Cx
		o = nW
		p = nW
		q = bi
		i = bp
		r = t
		s = nW
		goto a
	}
	afA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+68)) = bp
	Cy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Cy {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = Cy + 1
la:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = bi
	Cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Cz {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = Cz + 1
lb:
	CA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < CA {
		goto fN
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = CB
	if CB != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
fN:
	CC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < CC {
		goto fO
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = CD
	if CD != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
fO:
	afB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	afC = m.G11
	afD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[61])))
	if afB != afC {
		goto lc
	}
	afE = m.Env.PyDict_SetItem(m, t, CE, bV)
	a = m.M
	CF = afE
ld:
	if CF < 0 {
		Kv = bV
		goto c6
	}
	CG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < CG {
		goto fP
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = CH
	if CH != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
fP:
	df = m.Env.PyDict_New(m)
	a = m.M
	if df != 0 {
		goto le
	}
	CI = 0
	aj = j
	ak = b
	al = 456
	am = CI
	an = CI
	ao = t
	goto h
lc:
	afF = m.Env.PyObject_SetItem(m, t, CE, bV)
	a = m.M
	CF = afF
	goto ld
le:
	CJ = 0
	CK = m.G1
	afG = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[80])))
	afH = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[286])))
	afI = m.Env.PyDict_SetItem(m, df, afG, afH)
	a = m.M
	if !(CJ <= afI) {
		e1 = 456
		e2 = df
		e3 = t
		e4 = CJ
		goto z
	}
	CL = 0
	i7 = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[290])))
	afK = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[59])))
	afL = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[12])))
	afM = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[291])))
	fL = Fn5894(m, i7+764032, CL, afJ, afK, afL, afM)
	a = m.M
	if fL == 0 {
		bJ = 456
		bK = CL
		bL = df
		bM = t
		goto r
	}
	afN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+76)) = df
	i8 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < i8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i8 + 1
	if i8 == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i8
	if i8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bC:
	CM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CM
	afO = m.G1
	afP = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fL
	fM = Fn5893(m, afP, b+52, -2147483647, CM)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < CN {
		goto fQ
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = CO
	if CO != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
fQ:
	if fM != 0 {
		goto lf
	}
	ln = 456
	lo = t
bD:
	GJ = 0
	aj = j
	ak = b
	al = ln
	am = GJ
	an = GJ
	ao = lo
	goto h
lg:
	GK = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < GK {
		goto fR
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = GL
	if GL != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
fR:
	GM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < GM {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = GM + 1
lh:
	lp = 601
	W = Fn5889(m, aT)
	a = m.M
	if W != 0 {
		goto li
	}
	GN = 0
	a5 = lp
	a6 = aT
	a7 = GN
	a8 = aT
	a9 = GN
	goto l
lf:
	afQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	afR = m.G11
	afS = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[292])))
	if afQ != afR {
		goto lj
	}
	afT = m.Env.PyDict_SetItem(m, t, CP, fM)
	a = m.M
	CQ = afT
lk:
	if 0 <= CQ {
		goto ll
	}
	aj = j
	ak = b
	al = 456
	am = fM
	an = 0
	ao = t
	goto h
lj:
	afU = m.Env.PyObject_SetItem(m, t, CP, fM)
	a = m.M
	CQ = afU
	goto lk
ll:
	CR = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < CR {
		goto fS
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = CS
	if CS != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
fS:
	eI = m.Env.PyDict_New(m)
	a = m.M
	if eI == 0 {
		CT = 0
		aj = j
		ak = b
		al = 460
		am = CT
		an = CT
		ao = t
		goto h
	}
	CU = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[80])))
	afW = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[116])))
	afX = m.Env.PyDict_SetItem(m, eI, afV, afW)
	a = m.M
	if afX < 0 {
		goto c7
	}
	i9 = m.G1
	CV = 0
	afY = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[293])))
	afZ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[59])))
	af0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[12])))
	af1 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[294])))
	fN = Fn5894(m, i9+764048, CV, afY, afZ, af0, af1)
	a = m.M
	if fN == CV {
		goto c7
	}
	af2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+76)) = eI
	ja = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ja {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = ja + 1
	if ja == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = ja
	if ja != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bE:
	CW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CW
	af3 = m.G1
	af4 = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fN
	fO = Fn5893(m, af4, b+52, -2147483647, CW)
	a = m.M
	CX = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < CX {
		goto fT
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = CY
	if CY != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
fT:
	if fO == 0 {
		ln = 460
		lo = t
		goto bD
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af6 = m.G11
	af7 = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[295])))
	if af5 != af6 {
		goto lm
	}
	af8 = m.Env.PyDict_SetItem(m, t, CZ, fO)
	a = m.M
	C0 = af8
ln:
	if 0 <= C0 {
		goto lo
	}
	aj = j
	ak = b
	al = 460
	am = fO
	an = 0
	ao = t
	goto h
lm:
	af9 = m.Env.PyObject_SetItem(m, t, CZ, fO)
	a = m.M
	C0 = af9
	goto ln
lo:
	C1 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < C1 {
		goto fU
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = C2
	if C2 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
fU:
	C3 = 466
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		lr = C3
		goto P
	}
	C4 = m.G1
	aga = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[296])))
	agb = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[70])))
	agc = m.Env.PyDict_SetItem(m, dg, aga, agb)
	a = m.M
	if agc < 0 {
		goto an
	}
	C5 = m.G1
	agd = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[80])))
	age = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[116])))
	agf = m.Env.PyDict_SetItem(m, dg, agd, age)
	a = m.M
	if agf < 0 {
		goto an
	}
	jb = m.G1
	C6 = 0
	agg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[297])))
	agh = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[59])))
	agi = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[12])))
	agj = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[298])))
	dh = Fn5894(m, jb+764064, C6, agg, agh, agi, agj)
	a = m.M
	if dh == C6 {
		goto an
	}
	agk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+76)) = dg
	jc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jc + 1
	if jc == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jc
	if jc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bF:
	agl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	agm = m.G11
	agn = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[299])))
	if agl != agm {
		goto lp
	}
	ago = m.Env.PyDict_SetItem(m, t, C7, dh)
	a = m.M
	C8 = ago
lq:
	C9 = 0
	if C9 <= C8 {
		goto lr
	}
	f0 = 466
	f1 = C9
	f2 = 0
	f3 = dh
	f4 = t
	goto B
lp:
	agp = m.Env.PyObject_SetItem(m, t, C7, dh)
	a = m.M
	C8 = agp
	goto lq
lr:
	Da = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Da {
		goto fV
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Db
	if Db != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
fV:
	di = m.Env.PyDict_New(m)
	a = m.M
	if di != 0 {
		goto ls
	}
	Dh = 0
lt:
	aj = j
	ak = b
	al = 475
	am = Dh
	an = 0
	ao = t
	goto h
lu:
	Di = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Di {
		goto fW
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Dj
	if Dj != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
fW:
	Dk = 485
	dk = m.Env.PyDict_New(m)
	a = m.M
	if dk == 0 {
		lr = Dk
		goto P
	}
	Dl = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[281])))
	agH = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[70])))
	agI = m.Env.PyDict_SetItem(m, dk, agG, agH)
	a = m.M
	if agI < 0 {
		goto ap
	}
	Dm = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[80])))
	agK = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[300])))
	agL = m.Env.PyDict_SetItem(m, dk, agJ, agK)
	a = m.M
	if agL < 0 {
		goto ap
	}
	jf = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[301])))
	agN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[59])))
	agO = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[12])))
	agP = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[302])))
	bW = Fn5894(m, jf+764096, 8, agM, agN, agO, agP)
	a = m.M
	if bW == 0 {
		goto ap
	}
	agQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	agR = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(bW)+64)) = nY
	Dn = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < Dn {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(nY))) = Dn + 1
lv:
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = dk
	jg = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jg + 1
	if jg == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jg
	if jg != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bG:
	agS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	agT = m.G11
	agU = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(agU)+uint32(_consts[304])))
	if agS != agT {
		goto lw
	}
	agV = m.Env.PyDict_SetItem(m, t, Do, bW)
	a = m.M
	Dp = agV
lx:
	Dq = 0
	if Dq <= Dp {
		goto ly
	}
	f0 = 485
	f1 = Dq
	f2 = 0
	f3 = bW
	f4 = t
	goto B
ls:
	Dc = 0
	Dd = m.G1
	agq = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[305])))
	agr = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[300])))
	ags = m.Env.PyDict_SetItem(m, di, agq, agr)
	a = m.M
	if ags < Dc {
		or = Dc
		goto ao
	}
	nX = 0
	De = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[80])))
	agu = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[81])))
	agv = m.Env.PyDict_SetItem(m, di, agt, agu)
	a = m.M
	if agv < nX {
		or = nX
		goto ao
	}
	jd = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[306])))
	agx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[59])))
	agy = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[12])))
	agz = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[307])))
	dj = Fn5894(m, jd+764080, 8, agw, agx, agy, agz)
	a = m.M
	if dj == 0 {
		or = nX
		goto ao
	}
	agA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+76)) = di
	je = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < je {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = je + 1
	if je == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = je
	if je != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bH:
	agB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	agC = m.G11
	agD = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[308])))
	if agB != agC {
		goto lz
	}
	agE = m.Env.PyDict_SetItem(m, t, Df, dj)
	a = m.M
	Dg = agE
lA:
	if 0 <= Dg {
		goto lu
	}
	Dh = dj
	goto lt
lz:
	agF = m.Env.PyObject_SetItem(m, t, Df, dj)
	a = m.M
	Dg = agF
	goto lA
lw:
	agW = m.Env.PyObject_SetItem(m, t, Do, bW)
	a = m.M
	Dp = agW
	goto lx
ly:
	Dr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Dr {
		goto fX
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ds
	if Ds != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
fX:
	dl = m.Env.PyDict_New(m)
	a = m.M
	if dl != 0 {
		goto lB
	}
	Dy = 0
lC:
	aj = j
	ak = b
	al = 490
	am = Dy
	an = 0
	ao = t
	goto h
lD:
	Dz = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < Dz {
		goto fY
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = DA
	if DA != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
fY:
	DB = 496
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		lr = DB
		goto P
	}
	DC = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[80])))
	ahe = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[81])))
	ahf = m.Env.PyDict_SetItem(m, eJ, ahd, ahe)
	a = m.M
	if ahf < 0 {
		goto c8
	}
	jj = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[309])))
	ahh = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[59])))
	ahi = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[12])))
	ahj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[310])))
	dn = Fn5894(m, jj+764128, 8, ahg, ahh, ahi, ahj)
	a = m.M
	if dn == 0 {
		goto c8
	}
	ahk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = eJ
	jk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jk {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jk + 1
	if jk == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jk
	if jk != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bI:
	ahl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ahm = m.G11
	ahn = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[311])))
	if ahl != ahm {
		goto lE
	}
	aho = m.Env.PyDict_SetItem(m, t, DD, dn)
	a = m.M
	DE = aho
lF:
	DF = 0
	if DF <= DE {
		goto lG
	}
	f0 = 496
	f1 = DF
	f2 = 0
	f3 = dn
	f4 = t
	goto B
lB:
	Dt = 0
	Du = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[312])))
	agY = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[70])))
	agZ = m.Env.PyDict_SetItem(m, dl, agX, agY)
	a = m.M
	if agZ < Dt {
		oq = Dt
		goto aq
	}
	nZ = 0
	Dv = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[80])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[81])))
	ag2 = m.Env.PyDict_SetItem(m, dl, ag0, ag1)
	a = m.M
	if ag2 < nZ {
		oq = nZ
		goto aq
	}
	jh = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[313])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[59])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[12])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[314])))
	dm = Fn5894(m, jh+764112, 8, ag3, ag4, ag5, ag6)
	a = m.M
	if dm == 0 {
		oq = nZ
		goto aq
	}
	ag7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = dl
	ji = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ji {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ji + 1
	if ji == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ji
	if ji != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bJ:
	ag8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag9 = m.G11
	aha = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[315])))
	if ag8 != ag9 {
		goto lH
	}
	ahb = m.Env.PyDict_SetItem(m, t, Dw, dm)
	a = m.M
	Dx = ahb
lI:
	if 0 <= Dx {
		goto lD
	}
	Dy = dm
	goto lC
lH:
	ahc = m.Env.PyObject_SetItem(m, t, Dw, dm)
	a = m.M
	Dx = ahc
	goto lI
lE:
	ahp = m.Env.PyObject_SetItem(m, t, DD, dn)
	a = m.M
	DE = ahp
	goto lF
lG:
	DG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < DG {
		goto fZ
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = DH
	if DH != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fZ:
	eK = m.Env.PyDict_New(m)
	a = m.M
	if eK != 0 {
		goto lJ
	}
	DM = 0
lK:
	aj = j
	ak = b
	al = 502
	am = DM
	an = 0
	ao = t
	goto h
lL:
	DN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < DN {
		goto f0
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = DO
	if DO != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
f0:
	DP = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[15])))
	ahE = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[279])))
	DQ = 434
	ahF = m.G8
	fP = Fn5892(m, ahF, ahE, ahD, t)
	a = m.M
	if fP == 0 {
		lr = DQ
		goto P
	}
	ahG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	DR = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[12])))
	ahI = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[279])))
	ahJ = m.Env.PyDict_SetItem(m, ahH, ahI, fP)
	a = m.M
	if 0 <= ahJ {
		goto lM
	}
	aj = j
	ak = b
	al = DQ
	am = fP
	an = 0
	ao = t
	goto h
lJ:
	DI = 0
	DJ = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[80])))
	ahr = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[68])))
	ahs = m.Env.PyDict_SetItem(m, eK, ahq, ahr)
	a = m.M
	if ahs < DI {
		Kr = DI
		goto c9
	}
	n0 = 0
	jl = m.G1
	aht = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[316])))
	ahu = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[59])))
	ahv = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[12])))
	ahw = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[317])))
	do = Fn5894(m, jl+764144, n0, aht, ahu, ahv, ahw)
	a = m.M
	if do == n0 {
		Kr = n0
		goto c9
	}
	ahx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = eK
	jm = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jm + 1
	if jm == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jm
	if jm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bK:
	ahy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ahz = m.G11
	ahA = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[148])))
	if ahy != ahz {
		goto lN
	}
	ahB = m.Env.PyDict_SetItem(m, t, DK, do)
	a = m.M
	DL = ahB
lO:
	if 0 <= DL {
		goto lL
	}
	DM = do
	goto lK
lN:
	ahC = m.Env.PyObject_SetItem(m, t, DK, do)
	a = m.M
	DL = ahC
	goto lO
lM:
	DS = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < DS {
		goto f1
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = DT
	if DT != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
f1:
	DU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < DU {
		goto f2
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = DV
	if DV != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f2:
	ahK = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[192])))
	dp = Fn5888(m, ahL)
	a = m.M
	if dp == 0 {
		v = 1
		u = b
		w = 506
		goto b
	}
	ahM = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[279])))
	gL = Fn5888(m, ahN)
	a = m.M
	if gL == 0 {
		ln = 506
		lo = dp
		goto bD
	}
	ahO = m.G27
	gM = m.Env.PyNumber_Or(m, gL, ahO)
	a = m.M
	if gM == 0 {
		aj = j
		ak = b
		al = 506
		am = gL
		an = 0
		ao = dp
		goto h
	}
	DW = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < DW {
		goto f3
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = DX
	if DX != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gM
	ahP = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ahP
	gN = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gN == 0 {
		DY = 0
		f0 = 506
		f1 = DY
		f2 = DY
		f3 = gM
		f4 = dp
		goto B
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < DZ {
		goto f4
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = D0
	if D0 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
f4:
	gO = Fn5896(m, dp, gN)
	a = m.M
	if gO == 0 {
		Kp = gN
		Kq = dp
		goto da
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < D1 {
		goto f5
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = D2
	if D2 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
f5:
	D3 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < D3 {
		goto f6
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = D4
	if D4 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gO
	D5 = 0
	aQ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aQ == 0 {
		oO = 506
		oP = D5
		oQ = 0
		oR = gO
		goto ab
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < D6 {
		goto f7
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = D7
	if D7 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
f7:
	D8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < D8 {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D8 + 1
lP:
	aw = Fn5889(m, aQ)
	a = m.M
	if aw == 0 {
		lk = 0
		l = 506
		n = D5
		o = aQ
		p = lk
		q = lk
		i = aQ
		r = lk
		s = lk
		goto a
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < D9 {
		goto f8
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Ea
	if Ea != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f8:
	aR = Fn5890(m, aw)
	a = m.M
	if aR == 0 {
		Kp = aQ
		Kq = aw
		goto da
	}
	jn = 506
	n1 = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[318])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[59])))
	ahR = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[319])))
	ap = Fn5891(m, aR, aw, Eb, Eb, ahQ, ahR)
	a = m.M
	if ap == 0 {
		Ec = 0
		LD = jn
		LE = aQ
		LF = Ec
		LG = Ec
		LH = aR
		LI = aw
		goto hN
	}
	if aw == aQ {
		goto lQ
	}
	ahS = m.G1
	ahT = m.Env.PyDict_SetItemString(m, ap, ahS+84701, aQ)
	a = m.M
	if ahT < 0 {
		a0 = jn
		a1 = ap
		a2 = aQ
		a3 = aR
		a4 = aw
		goto m
	}
lQ:
	Ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Ed {
		goto f9
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Ee
	if Ee != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f9:
	Ef = 0
	bq = m.Env.PyList_New(m, Ef)
	a = m.M
	if bq == Ef {
		bJ = jn
		bK = ap
		bL = aR
		bM = aw
		goto r
	}
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		a0 = 511
		a1 = ap
		a2 = bq
		a3 = aR
		a4 = aw
		goto m
	}
	Eg = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[195])))
	ahV = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[320])))
	ahW = m.Env.PyDict_SetItem(m, bX, ahU, ahV)
	a = m.M
	if ahW < 0 {
		goto Q
	}
	Eh = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[120])))
	ahY = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[321])))
	ahZ = m.Env.PyDict_SetItem(m, bX, ahX, ahY)
	a = m.M
	if ahZ < 0 {
		goto Q
	}
	Ei = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[80])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[81])))
	ah2 = m.Env.PyDict_SetItem(m, bX, ah0, ah1)
	a = m.M
	if ah2 < 0 {
		goto Q
	}
	jo = m.G1
	Ej = 0
	ah3 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[322])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[59])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[12])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[323])))
	bY = Fn5894(m, jo+764160, Ej, ah3, ah4, ah5, ah6)
	a = m.M
	if bY == Ej {
		goto Q
	}
	ah7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	ah8 = m.Env.PyList_Append(m, bq, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bX
	jp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jp {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jp + 1
	if jp == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jp
	if jp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bL:
	ah9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aia = m.G11
	aib = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[61])))
	if ah9 != aia {
		goto lR
	}
	aic = m.Env.PyDict_SetItem(m, ap, Ek, bY)
	a = m.M
	El = aic
lS:
	if 0 <= El {
		goto lT
	}
	Em = 0
	l = 511
	n = ap
	o = bq
	p = Em
	q = Em
	i = aR
	r = aw
	s = bY
	goto a
lR:
	aid = m.Env.PyObject_SetItem(m, ap, Ek, bY)
	a = m.M
	El = aid
	goto lS
lT:
	En = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < En {
		goto ga
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Eo
	if Eo != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ga:
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		gT = 518
		gU = ap
		gV = bq
		gW = 0
		gX = aR
		gY = aw
		goto C
	}
	Ep = m.G1
	aie = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[80])))
	aif = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[81])))
	aig = m.Env.PyDict_SetItem(m, eL, aie, aif)
	a = m.M
	if aig < 0 {
		goto db
	}
	jq = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[324])))
	aii = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[59])))
	aij = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[12])))
	aik = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[325])))
	dq = Fn5894(m, jq+764176, 8, aih, aii, aij, aik)
	a = m.M
	if dq == 0 {
		goto db
	}
	ail = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = eL
	jr = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jr {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jr + 1
	if jr == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jr
	if jr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bM:
	aim = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ain = m.G11
	aio = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[311])))
	if aim != ain {
		goto lU
	}
	aip = m.Env.PyDict_SetItem(m, ap, Eq, dq)
	a = m.M
	Er = aip
lV:
	if 0 <= Er {
		goto lW
	}
	Es = 0
	l = 518
	n = ap
	o = bq
	p = Es
	q = dq
	i = aR
	r = aw
	s = Es
	goto a
lU:
	aiq = m.Env.PyObject_SetItem(m, ap, Eq, dq)
	a = m.M
	Er = aiq
	goto lV
lW:
	Et = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Et {
		goto gb
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Eu
	if Eu != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
gb:
	air = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[318])))
	eM = Fn5892(m, aR, ais, aw, ap)
	a = m.M
	if eM == 0 {
		gT = jn
		gU = ap
		gV = bq
		gW = 0
		gX = aR
		gY = aw
		goto C
	}
	ait = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	Fn5897(m, bq, eM)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Ev {
		goto gc
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ew
	if Ew != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gc:
	Ex = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[12])))
	aiv = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[318])))
	aiw = m.Env.PyDict_SetItem(m, aiu, aiv, eM)
	a = m.M
	if !(0 <= aiw) {
		n2 = 0
		l = jn
		n = ap
		o = n2
		p = n2
		q = eM
		i = aR
		r = aw
		s = n2
		goto a
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Ey {
		goto gd
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = Ez
	if Ez != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
gd:
	EA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < EA {
		goto ge
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = EB
	if EB != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ge:
	EC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < EC {
		goto gf
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ED
	if ED != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
gf:
	EE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < EE {
		goto gg
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = EF
	if EF != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gg:
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[35])))
	fQ = Fn5888(m, aiy)
	a = m.M
	if fQ == 0 {
		v = 1
		u = b
		w = 524
		goto b
	}
	aiz = m.G1
	art = *(*int64)(unsafe.Add(a, uint32(aiz)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = art
	gP = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gP == 0 {
		EG = 0
		aj = j
		ak = b
		al = 524
		am = EG
		an = EG
		ao = fQ
		goto h
	}
	gQ = Fn5896(m, fQ, gP)
	a = m.M
	if gQ == 0 {
		EH = 0
		f0 = 524
		f1 = EH
		f2 = EH
		f3 = gP
		f4 = fQ
		goto B
	}
	EI = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < EI {
		goto gh
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = EJ
	if EJ != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
gh:
	EK = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < EK {
		goto gi
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = EL
	if EL != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ
	aS = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aS == 0 {
		Ls = 524
		Lt = gQ
		Lu = 0
		goto cC
	}
	EM = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < EM {
		goto gj
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = EN
	if EN != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
gj:
	EO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < EO {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = EO + 1
lX:
	ll = 524
	z = Fn5889(m, aS)
	a = m.M
	if z == 0 {
		js = 0
		l = ll
		n = aS
		o = js
		p = js
		q = js
		i = aS
		r = js
		s = js
		goto a
	}
	EP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < EP {
		goto gk
	}
	EQ = EP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = EQ
	if EQ != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
gk:
	I = Fn5890(m, z)
	a = m.M
	if I == 0 {
		oj = ll
		ok = aS
		ol = z
		goto aF
	}
	n3 = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[326])))
	aiA = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[59])))
	aiB = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[327])))
	f = Fn5891(m, I, z, ER, ER, aiA, aiB)
	a = m.M
	if f == 0 {
		bJ = ll
		bK = I
		bL = aS
		bM = z
		goto r
	}
	if z == aS {
		goto lY
	}
	aiC = m.G1
	aiD = m.Env.PyDict_SetItemString(m, f, aiC+84701, aS)
	a = m.M
	if aiD < 0 {
		Ke = ll
		Kf = aS
		goto dd
	}
lY:
	ES = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ES {
		goto gl
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ET
	if ET != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
gl:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		a5 = 529
		a6 = I
		a7 = f
		a8 = z
		a9 = 0
		goto l
	}
	EU = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[283])))
	aiF = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[328])))
	aiG = m.Env.PyDict_SetItem(m, bF, aiE, aiF)
	a = m.M
	if aiG < 0 {
		goto F
	}
	EV = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[329])))
	aiI = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[330])))
	aiJ = m.Env.PyDict_SetItem(m, bF, aiH, aiI)
	a = m.M
	if aiJ < 0 {
		goto F
	}
	EW = m.G1
	aiK = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[77])))
	aiL = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[331])))
	aiM = m.Env.PyDict_SetItem(m, bF, aiK, aiL)
	a = m.M
	if aiM < 0 {
		goto F
	}
	EX = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[80])))
	aiO = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[81])))
	aiP = m.Env.PyDict_SetItem(m, bF, aiN, aiO)
	a = m.M
	if aiP < 0 {
		goto F
	}
	jt = m.G1
	EY = 0
	aiQ = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[332])))
	aiR = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[59])))
	aiS = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[12])))
	aiT = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[333])))
	bZ = Fn5894(m, jt+764200, EY, aiQ, aiR, aiS, aiT)
	a = m.M
	if bZ == EY {
		goto F
	}
	aiU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	aiV = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+64)) = n4
	EZ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < EZ {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = EZ + 1
lZ:
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bF
	ju = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ju {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ju + 1
	if ju == 1073741823 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ju
	if ju != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bN:
	aiW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aiX = m.G11
	aiY = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(aiY)+uint32(_consts[61])))
	if aiW != aiX {
		goto l0
	}
	aiZ = m.Env.PyDict_SetItem(m, f, E0, bZ)
	a = m.M
	E1 = aiZ
l1:
	E2 = 0
	if E2 <= E1 {
		goto l2
	}
	A = 529
	B = I
	C = bZ
	D = 0
	E = f
	F = z
	G = E2
	goto c
l0:
	ai0 = m.Env.PyObject_SetItem(m, f, E0, bZ)
	a = m.M
	E1 = ai0
	goto l1
l2:
	E3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < E3 {
		goto gm
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = E4
	if E4 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
gm:
	lm = 548
	eN = m.Env.PyDict_New(m)
	a = m.M
	if eN == 0 {
		bc = lm
		bd = I
		be = f
		bf = z
		goto o
	}
	E5 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[80])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[335])))
	ai3 = m.Env.PyDict_SetItem(m, eN, ai1, ai2)
	a = m.M
	if ai3 < 0 {
		goto de
	}
	jv = m.G1
	E6 = 0
	ai4 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[336])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[59])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[12])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[337])))
	fR = Fn5894(m, jv+764216, E6, ai4, ai5, ai6, ai7)
	a = m.M
	if fR == E6 {
		goto de
	}
	ai8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+76)) = eN
	jw = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < jw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = jw + 1
	if jw == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = jw
	if jw != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bO:
	E7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E7
	ai9 = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fR
	fS = Fn5893(m, aja, b+52, -2147483647, E7)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < E8 {
		goto gn
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = E9
	if E9 != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
gn:
	if fS == 0 {
		bc = lm
		bd = I
		be = f
		bf = z
		goto o
	}
	ajb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ajc = m.G11
	ajd = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[329])))
	if ajb != ajc {
		goto l3
	}
	aje = m.Env.PyDict_SetItem(m, f, Fa, fS)
	a = m.M
	Fb = aje
l4:
	if 0 <= Fb {
		goto l5
	}
	Fc = 0
	A = lm
	B = I
	C = fS
	D = Fc
	E = f
	F = z
	G = Fc
	goto c
l3:
	ajf = m.Env.PyObject_SetItem(m, f, Fa, fS)
	a = m.M
	Fb = ajf
	goto l4
l5:
	Fd = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < Fd {
		goto gp
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = Fe
	if Fe != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
gp:
	n5 = 552
	eO = m.Env.PyDict_New(m)
	a = m.M
	if eO == 0 {
		bc = n5
		bd = I
		be = f
		bf = z
		goto o
	}
	Ff = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[80])))
	ajh = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[338])))
	aji = m.Env.PyDict_SetItem(m, eO, ajg, ajh)
	a = m.M
	if aji < 0 {
		goto df
	}
	jx = m.G1
	Fg = 0
	ajj = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[339])))
	ajk = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[59])))
	ajl = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[12])))
	ajm = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[340])))
	dr = Fn5894(m, jx+764232, Fg, ajj, ajk, ajl, ajm)
	a = m.M
	if dr == Fg {
		goto df
	}
	ajn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = eO
	jy = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jy {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jy + 1
	if jy == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jy
	if jy != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bP:
	ajo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ajp = m.G11
	ajq = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(ajq)+uint32(_consts[135])))
	if ajo != ajp {
		goto l6
	}
	ajr = m.Env.PyDict_SetItem(m, f, Fh, dr)
	a = m.M
	Fi = ajr
l7:
	if 0 <= Fi {
		goto l8
	}
	Fj = 0
	A = n5
	B = I
	C = Fj
	D = dr
	E = f
	F = z
	G = Fj
	goto c
l6:
	ajs = m.Env.PyObject_SetItem(m, f, Fh, dr)
	a = m.M
	Fi = ajs
	goto l7
l8:
	Fk = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Fk {
		goto gq
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Fl
	if Fl != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
gq:
	n6 = 555
	eP = m.Env.PyDict_New(m)
	a = m.M
	if eP == 0 {
		bc = n6
		bd = I
		be = f
		bf = z
		goto o
	}
	Fm = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[80])))
	aju = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[338])))
	ajv = m.Env.PyDict_SetItem(m, eP, ajt, aju)
	a = m.M
	if ajv < 0 {
		goto dg
	}
	jz = m.G1
	Fn = 0
	ajw = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[341])))
	ajx = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[59])))
	ajy = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[12])))
	ajz = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[342])))
	ds = Fn5894(m, jz+764248, Fn, ajw, ajx, ajy, ajz)
	a = m.M
	if ds == Fn {
		goto dg
	}
	ajA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = eP
	jA = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jA + 1
	if jA == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jA
	if jA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bQ:
	ajB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ajC = m.G11
	ajD = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[210])))
	if ajB != ajC {
		goto l9
	}
	ajE = m.Env.PyDict_SetItem(m, f, Fo, ds)
	a = m.M
	Fp = ajE
ma:
	if 0 <= Fp {
		goto mb
	}
	Fq = 0
	A = n6
	B = I
	C = ds
	D = Fq
	E = f
	F = z
	G = Fq
	goto c
l9:
	ajF = m.Env.PyObject_SetItem(m, f, Fo, ds)
	a = m.M
	Fp = ajF
	goto ma
mb:
	Fr = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Fr {
		goto gr
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Fs
	if Fs != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
gr:
	n7 = 558
	eQ = m.Env.PyDict_New(m)
	a = m.M
	if eQ == 0 {
		bc = n7
		bd = I
		be = f
		bf = z
		goto o
	}
	Ft = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[80])))
	ajH = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[343])))
	ajI = m.Env.PyDict_SetItem(m, eQ, ajG, ajH)
	a = m.M
	if ajI < 0 {
		goto dh
	}
	jB = m.G1
	Fu = 0
	ajJ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[344])))
	ajK = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[59])))
	ajL = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[12])))
	ajM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[345])))
	dt = Fn5894(m, jB+764264, Fu, ajJ, ajK, ajL, ajM)
	a = m.M
	if dt == Fu {
		goto dh
	}
	ajN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+76)) = eQ
	jC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jC {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jC + 1
	if jC == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bR:
	ajO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ajP = m.G11
	ajQ = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[214])))
	if ajO != ajP {
		goto mc
	}
	ajR = m.Env.PyDict_SetItem(m, f, Fv, dt)
	a = m.M
	Fw = ajR
md:
	if 0 <= Fw {
		goto me
	}
	Fx = 0
	A = n7
	B = I
	C = Fx
	D = dt
	E = f
	F = z
	G = Fx
	goto c
mc:
	ajS = m.Env.PyObject_SetItem(m, f, Fv, dt)
	a = m.M
	Fw = ajS
	goto md
me:
	Fy = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Fy {
		goto gs
	}
	Fz = Fy + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Fz
	if Fz != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
gs:
	n8 = 561
	du = m.Env.PyDict_New(m)
	a = m.M
	if du == 0 {
		bc = n8
		bd = I
		be = f
		bf = z
		goto o
	}
	FA = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[199])))
	ajU = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[68])))
	ajV = m.Env.PyDict_SetItem(m, du, ajT, ajU)
	a = m.M
	if ajV < 0 {
		goto ar
	}
	FB = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[80])))
	ajX = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[338])))
	ajY = m.Env.PyDict_SetItem(m, du, ajW, ajX)
	a = m.M
	if ajY < 0 {
		goto ar
	}
	jD = m.G1
	FC = 0
	ajZ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[346])))
	aj0 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[59])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[12])))
	aj2 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[347])))
	dv = Fn5894(m, jD+764280, FC, ajZ, aj0, aj1, aj2)
	a = m.M
	if dv == FC {
		goto ar
	}
	aj3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = du
	jE = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jE + 1
	if jE == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jE
	if jE != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bS:
	aj4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj5 = m.G11
	aj6 = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[203])))
	if aj4 != aj5 {
		goto mf
	}
	aj7 = m.Env.PyDict_SetItem(m, f, FD, dv)
	a = m.M
	FE = aj7
mg:
	if 0 <= FE {
		goto mh
	}
	FF = 0
	A = n8
	B = I
	C = dv
	D = FF
	E = f
	F = z
	G = FF
	goto c
mf:
	aj8 = m.Env.PyObject_SetItem(m, f, FD, dv)
	a = m.M
	FE = aj8
	goto mg
mh:
	FG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < FG {
		goto gt
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = FH
	if FH != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
gt:
	n9 = 565
	eR = m.Env.PyDict_New(m)
	a = m.M
	if eR == 0 {
		bc = n9
		bd = I
		be = f
		bf = z
		goto o
	}
	FI = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[80])))
	aka = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[348])))
	akb = m.Env.PyDict_SetItem(m, eR, aj9, aka)
	a = m.M
	if akb < 0 {
		goto di
	}
	jF = m.G1
	FJ = 0
	akc = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[349])))
	akd = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[59])))
	ake = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[12])))
	akf = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[350])))
	dw = Fn5894(m, jF+764296, FJ, akc, akd, ake, akf)
	a = m.M
	if dw == FJ {
		goto di
	}
	akg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+76)) = eR
	jG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jG {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jG + 1
	if jG == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jG
	if jG != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bT:
	akh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aki = m.G11
	akj = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[351])))
	if akh != aki {
		goto mi
	}
	akk = m.Env.PyDict_SetItem(m, f, FK, dw)
	a = m.M
	FL = akk
mj:
	if 0 <= FL {
		goto mk
	}
	FM = 0
	A = n9
	B = I
	C = FM
	D = dw
	E = f
	F = z
	G = FM
	goto c
mi:
	akl = m.Env.PyObject_SetItem(m, f, FK, dw)
	a = m.M
	FL = akl
	goto mj
mk:
	FN = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < FN {
		goto gu
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = FO
	if FO != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
gu:
	oa = 568
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		bc = oa
		bd = I
		be = f
		bf = z
		goto o
	}
	FP = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[199])))
	akn = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[68])))
	ako = m.Env.PyDict_SetItem(m, dx, akm, akn)
	a = m.M
	if ako < 0 {
		goto as
	}
	FQ = m.G1
	akp = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[80])))
	akq = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[68])))
	akr = m.Env.PyDict_SetItem(m, dx, akp, akq)
	a = m.M
	if akr < 0 {
		goto as
	}
	jH = m.G1
	FR = 0
	aks = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[352])))
	akt = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[59])))
	aku = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[12])))
	akv = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[353])))
	dy = Fn5894(m, jH+764312, FR, aks, akt, aku, akv)
	a = m.M
	if dy == FR {
		goto as
	}
	akw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = dx
	jI = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jI {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jI + 1
	if jI == 1073741823 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jI
	if jI != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bU:
	akx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aky = m.G11
	akz = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[183])))
	if akx != aky {
		goto ml
	}
	akA = m.Env.PyDict_SetItem(m, f, FS, dy)
	a = m.M
	FT = akA
mm:
	if 0 <= FT {
		goto mn
	}
	FU = 0
	A = oa
	B = I
	C = dy
	D = FU
	E = f
	F = z
	G = FU
	goto c
ml:
	akB = m.Env.PyObject_SetItem(m, f, FS, dy)
	a = m.M
	FT = akB
	goto mm
mn:
	FV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < FV {
		goto gv
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = FW
	if FW != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
gv:
	ob = 575
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		bc = ob
		bd = I
		be = f
		bf = z
		goto o
	}
	FX = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[199])))
	akD = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[43])))
	akE = m.Env.PyDict_SetItem(m, dz, akC, akD)
	a = m.M
	if akE < 0 {
		goto at
	}
	FY = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[80])))
	akG = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[116])))
	akH = m.Env.PyDict_SetItem(m, dz, akF, akG)
	a = m.M
	if akH < 0 {
		goto at
	}
	jJ = m.G1
	FZ = 0
	akI = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[354])))
	akJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[59])))
	akK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[12])))
	akL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[355])))
	dA = Fn5894(m, jJ+764328, FZ, akI, akJ, akK, akL)
	a = m.M
	if dA == FZ {
		goto at
	}
	akM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = dz
	jK = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jK + 1
	if jK == 1073741823 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jK
	if jK != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bV:
	akN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	akO = m.G11
	akP = m.G1
	F0 = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[223])))
	if akN != akO {
		goto mo
	}
	akQ = m.Env.PyDict_SetItem(m, f, F0, dA)
	a = m.M
	F1 = akQ
mp:
	if 0 <= F1 {
		goto mq
	}
	F2 = 0
	A = ob
	B = I
	C = F2
	D = dA
	E = f
	F = z
	G = F2
	goto c
mo:
	akR = m.Env.PyObject_SetItem(m, f, F0, dA)
	a = m.M
	F1 = akR
	goto mp
mq:
	F3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < F3 {
		goto gw
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = F4
	if F4 != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
gw:
	oc = 582
	eS = m.Env.PyDict_New(m)
	a = m.M
	if eS == 0 {
		bc = oc
		bd = I
		be = f
		bf = z
		goto o
	}
	F5 = m.G1
	akS = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[80])))
	akT = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[356])))
	akU = m.Env.PyDict_SetItem(m, eS, akS, akT)
	a = m.M
	if akU < 0 {
		goto dj
	}
	jL = m.G1
	F6 = 0
	akV = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[357])))
	akW = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[59])))
	akX = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[12])))
	akY = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[358])))
	dB = Fn5894(m, jL+764344, F6, akV, akW, akX, akY)
	a = m.M
	if dB == F6 {
		goto dj
	}
	akZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = eS
	jM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jM + 1
	if jM == 1073741823 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jM
	if jM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bW:
	ak0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak1 = m.G11
	ak2 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[187])))
	if ak0 != ak1 {
		goto mr
	}
	ak3 = m.Env.PyDict_SetItem(m, f, F7, dB)
	a = m.M
	F8 = ak3
ms:
	if 0 <= F8 {
		goto mt
	}
	F9 = 0
	A = oc
	B = I
	C = dB
	D = F9
	E = f
	F = z
	G = F9
	goto c
mr:
	ak4 = m.Env.PyObject_SetItem(m, f, F7, dB)
	a = m.M
	F8 = ak4
	goto ms
mt:
	Ga = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ga {
		goto gx
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Gb
	if Gb != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gx:
	od = 585
	eT = m.Env.PyDict_New(m)
	a = m.M
	if eT == 0 {
		bc = od
		bd = I
		be = f
		bf = z
		goto o
	}
	Gc = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[80])))
	ak6 = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[70])))
	ak7 = m.Env.PyDict_SetItem(m, eT, ak5, ak6)
	a = m.M
	if ak7 < 0 {
		goto dk
	}
	jN = m.G1
	Gd = 0
	ak8 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[359])))
	ak9 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[59])))
	ala = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[12])))
	alb = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[360])))
	dC = Fn5894(m, jN+764360, Gd, ak8, ak9, ala, alb)
	a = m.M
	if dC == Gd {
		goto dk
	}
	alc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+76)) = eT
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO + 1
	if jO == 1073741823 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO
	if jO != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bX:
	ald = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ale = m.G11
	alf = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[178])))
	if ald != ale {
		goto mu
	}
	alg = m.Env.PyDict_SetItem(m, f, Ge, dC)
	a = m.M
	Gf = alg
mv:
	if 0 <= Gf {
		goto mw
	}
	Gg = 0
	A = od
	B = I
	C = Gg
	D = dC
	E = f
	F = z
	G = Gg
	goto c
mu:
	alh = m.Env.PyObject_SetItem(m, f, Ge, dC)
	a = m.M
	Gf = alh
	goto mv
mw:
	Gh = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Gh {
		goto gy
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Gi
	if Gi != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
gy:
	oe = 588
	dD = m.Env.PyDict_New(m)
	a = m.M
	if dD == 0 {
		bc = oe
		bd = I
		be = f
		bf = z
		goto o
	}
	Gj = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[139])))
	alj = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[43])))
	alk = m.Env.PyDict_SetItem(m, dD, ali, alj)
	a = m.M
	if alk < 0 {
		goto au
	}
	Gk = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[80])))
	alm = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[116])))
	aln = m.Env.PyDict_SetItem(m, dD, all, alm)
	a = m.M
	if aln < 0 {
		goto au
	}
	jP = m.G1
	Gl = 0
	alo = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[361])))
	alp = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[59])))
	alq = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[12])))
	alr = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[362])))
	dE = Fn5894(m, jP+764376, Gl, alo, alp, alq, alr)
	a = m.M
	if dE == Gl {
		goto au
	}
	als = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+76)) = dD
	jQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < jQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = jQ + 1
	if jQ == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = jQ
	if jQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bY:
	alt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	alu = m.G11
	alv = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[142])))
	if alt != alu {
		goto mx
	}
	alw = m.Env.PyDict_SetItem(m, f, Gm, dE)
	a = m.M
	Gn = alw
my:
	if 0 <= Gn {
		goto mz
	}
	Go = 0
	A = oe
	B = I
	C = dE
	D = Go
	E = f
	F = z
	G = Go
	goto c
mx:
	alx = m.Env.PyObject_SetItem(m, f, Gm, dE)
	a = m.M
	Gn = alx
	goto my
mz:
	Gp = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Gp {
		goto gz
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Gq
	if Gq != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gz:
	of = 593
	eU = m.Env.PyDict_New(m)
	a = m.M
	if eU == 0 {
		bc = of
		bd = I
		be = f
		bf = z
		goto o
	}
	Gr = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[80])))
	alz = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[68])))
	alA = m.Env.PyDict_SetItem(m, eU, aly, alz)
	a = m.M
	if alA < 0 {
		goto dl
	}
	jR = m.G1
	Gs = 0
	alB = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[363])))
	alC = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[59])))
	alD = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[12])))
	alE = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[364])))
	dF = Fn5894(m, jR+764392, Gs, alB, alC, alD, alE)
	a = m.M
	if dF == Gs {
		goto dl
	}
	alF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = eU
	jS = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jS {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jS + 1
	if jS == 1073741823 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jS
	if jS != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bZ:
	alG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	alH = m.G11
	alI = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[148])))
	if alG != alH {
		goto mA
	}
	alJ = m.Env.PyDict_SetItem(m, f, Gt, dF)
	a = m.M
	Gu = alJ
mB:
	if 0 <= Gu {
		goto mC
	}
	Gv = 0
	A = of
	B = I
	C = Gv
	D = dF
	E = f
	F = z
	G = Gv
	goto c
mA:
	alK = m.Env.PyObject_SetItem(m, f, Gt, dF)
	a = m.M
	Gu = alK
	goto mB
mC:
	Gw = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Gw {
		goto gA
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Gx
	if Gx != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
gA:
	Gy = 524
	alL = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[326])))
	fT = Fn5892(m, I, alM, z, f)
	a = m.M
	if fT == 0 {
		bc = Gy
		bd = I
		be = f
		bf = z
		goto o
	}
	alN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fT)
	a = m.M
	Gz = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[12])))
	alP = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[326])))
	alQ = m.Env.PyDict_SetItem(m, alO, alP, fT)
	a = m.M
	if !(0 <= alQ) {
		GA = 0
		A = Gy
		B = I
		C = GA
		D = fT
		E = f
		F = z
		G = GA
		goto c
	}
	GB = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < GB {
		goto gB
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = GC
	if GC != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
gB:
	GD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < GD {
		goto gC
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = GE
	if GE != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
gC:
	GF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < GF {
		goto gD
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = GG
	if GG != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
gD:
	GH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < GH {
		goto gE
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = GI
	if GI != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
gE:
	alR = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(alR)+uint32(_consts[326])))
	gR = Fn5888(m, alS)
	a = m.M
	if gR == 0 {
		v = 1
		u = b
		w = 601
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	aT = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aT != 0 {
		goto lg
	}
	ln = 601
	lo = gR
	goto bD
li:
	GO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < GO {
		goto gF
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = GP
	if GP != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gF:
	aq = Fn5890(m, W)
	a = m.M
	if aq == 0 {
		X = lp
		Y = aT
		Z = W
		aa = 0
		goto e
	}
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[348])))
	alT = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[59])))
	GS = 0
	J = Fn5891(m, aq, W, GR, GR, alT, GS)
	a = m.M
	if J == GS {
		bc = lp
		bd = aT
		be = W
		bf = aq
		goto o
	}
	if W == aT {
		goto mD
	}
	alU = m.G1
	alV = m.Env.PyDict_SetItemString(m, J, alU+84701, aT)
	a = m.M
	if !(0 <= alV) {
		fX = lp
		fY = aT
		fZ = 0
		goto A
	}
mD:
	GT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < GT {
		goto gG
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = GU
	if GU != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
gG:
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		b4 = 602
		goto t
	}
	GV = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[199])))
	alX = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[68])))
	alY = m.Env.PyDict_SetItem(m, b0, alW, alX)
	a = m.M
	if alY < 0 {
		goto R
	}
	GW = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[56])))
	al0 = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[68])))
	al1 = m.Env.PyDict_SetItem(m, b0, alZ, al0)
	a = m.M
	if al1 < 0 {
		goto R
	}
	GX = m.G1
	al2 = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[80])))
	al3 = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[81])))
	al4 = m.Env.PyDict_SetItem(m, b0, al2, al3)
	a = m.M
	if al4 < 0 {
		goto R
	}
	jT = m.G1
	GY = 0
	al5 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[365])))
	al6 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[59])))
	al7 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[12])))
	al8 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[366])))
	dG = Fn5894(m, jT+764408, GY, al5, al6, al7, al8)
	a = m.M
	if dG == GY {
		goto R
	}
	al9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = b0
	jU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jU + 1
	if jU == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jU
	if jU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b0:
	ama = *(*int32)(unsafe.Add(a, uint32(J)+4))
	amb = m.G11
	amc = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[236])))
	if ama != amb {
		goto mE
	}
	amd = m.Env.PyDict_SetItem(m, J, GZ, dG)
	a = m.M
	G2 = amd
mF:
	if 0 <= G2 {
		goto mG
	}
	ac = j
	ad = b
	ae = 602
	af = dG
	ag = J
	ah = W
	ai = aq
	goto g
mE:
	ame = m.Env.PyObject_SetItem(m, J, GZ, dG)
	a = m.M
	G2 = ame
	goto mF
mG:
	G4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < G4 {
		goto gH
	}
	Ha = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Ha
	if Ha != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gH:
	Hb = 624
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		b4 = Hb
		goto t
	}
	Hc = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[199])))
	amg = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[68])))
	amh = m.Env.PyDict_SetItem(m, dH, amf, amg)
	a = m.M
	if amh < 0 {
		goto av
	}
	Hd = m.G1
	ami = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[80])))
	amj = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[81])))
	amk = m.Env.PyDict_SetItem(m, dH, ami, amj)
	a = m.M
	if amk < 0 {
		goto av
	}
	jV = m.G1
	He = 0
	aml = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[367])))
	amm = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[59])))
	amn = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[12])))
	amo = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[368])))
	dI = Fn5894(m, jV+764424, He, aml, amm, amn, amo)
	a = m.M
	if dI == He {
		goto av
	}
	amp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = dH
	jW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < jW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = jW + 1
	if jW == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = jW
	if jW != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b1:
	amq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	amr = m.G11
	ams = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(ams)+uint32(_consts[239])))
	if amq != amr {
		goto mH
	}
	amt = m.Env.PyDict_SetItem(m, J, Hf, dI)
	a = m.M
	Hg = amt
mI:
	Hh = 0
	if Hh <= Hg {
		goto mJ
	}
	fX = 624
	fY = dI
	fZ = Hh
	goto A
mH:
	amu = m.Env.PyObject_SetItem(m, J, Hf, dI)
	a = m.M
	Hg = amu
	goto mI
mJ:
	Hi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Hi {
		goto gI
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Hj
	if Hj != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
gI:
	dJ = m.Env.PyDict_New(m)
	a = m.M
	if dJ == 0 {
		b4 = 638
		goto t
	}
	Hk = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[139])))
	amw = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[369])))
	amx = m.Env.PyDict_SetItem(m, dJ, amv, amw)
	a = m.M
	if amx < 0 {
		goto aw
	}
	Hl = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[80])))
	amz = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[348])))
	amA = m.Env.PyDict_SetItem(m, dJ, amy, amz)
	a = m.M
	if amA < 0 {
		goto aw
	}
	jX = m.G1
	Hm = 0
	amB = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[370])))
	amC = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[59])))
	amD = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[12])))
	amE = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[371])))
	dK = Fn5894(m, jX+764440, Hm, amB, amC, amD, amE)
	a = m.M
	if dK == Hm {
		goto aw
	}
	amF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = dJ
	jY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jY {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jY + 1
	if jY == 1073741823 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jY
	if jY != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b2:
	amG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	amH = m.G11
	amI = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[372])))
	if amG != amH {
		goto mK
	}
	amJ = m.Env.PyDict_SetItem(m, J, Hn, dK)
	a = m.M
	Ho = amJ
mL:
	if 0 <= Ho {
		goto mM
	}
	ac = j
	ad = b
	ae = 638
	af = dK
	ag = J
	ah = W
	ai = aq
	goto g
mK:
	amK = m.Env.PyObject_SetItem(m, J, Hn, dK)
	a = m.M
	Ho = amK
	goto mL
mM:
	Hp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Hp {
		goto gJ
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Hq
	if Hq != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gJ:
	Hr = 644
	dL = m.Env.PyDict_New(m)
	a = m.M
	if dL == 0 {
		b4 = Hr
		goto t
	}
	Hs = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[139])))
	amM = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[369])))
	amN = m.Env.PyDict_SetItem(m, dL, amL, amM)
	a = m.M
	if amN < 0 {
		goto ax
	}
	Ht = m.G1
	amO = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[80])))
	amP = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[348])))
	amQ = m.Env.PyDict_SetItem(m, dL, amO, amP)
	a = m.M
	if amQ < 0 {
		goto ax
	}
	jZ = m.G1
	Hu = 0
	amR = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[373])))
	amS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[59])))
	amT = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[12])))
	amU = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[374])))
	dM = Fn5894(m, jZ+764456, Hu, amR, amS, amT, amU)
	a = m.M
	if dM == Hu {
		goto ax
	}
	amV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = dL
	j0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < j0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = j0 + 1
	if j0 == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = j0
	if j0 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
b3:
	amW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	amX = m.G11
	amY = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[375])))
	if amW != amX {
		goto mN
	}
	amZ = m.Env.PyDict_SetItem(m, J, Hv, dM)
	a = m.M
	Hw = amZ
mO:
	Hx = 0
	if Hx <= Hw {
		goto mP
	}
	fX = 644
	fY = dM
	fZ = Hx
	goto A
mN:
	am0 = m.Env.PyObject_SetItem(m, J, Hv, dM)
	a = m.M
	Hw = am0
	goto mO
mP:
	Hy = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Hy {
		goto gK
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Hz
	if Hz != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
gK:
	eV = m.Env.PyDict_New(m)
	a = m.M
	if eV == 0 {
		goto dm
	}
	HA = 0
	HB = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[80])))
	am2 = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[335])))
	am3 = m.Env.PyDict_SetItem(m, eV, am1, am2)
	a = m.M
	if am3 < HA {
		J0 = HA
		goto dn
	}
	og = 0
	j1 = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[376])))
	am5 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[59])))
	am6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[12])))
	am7 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[377])))
	fU = Fn5894(m, j1+764472, og, am4, am5, am6, am7)
	a = m.M
	if fU == og {
		J0 = og
		goto dn
	}
	am8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+76)) = eV
	j2 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < j2 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = j2 + 1
	if j2 == 1073741823 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = j2
	if j2 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
b4:
	HC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HC
	am9 = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fU
	fV = Fn5893(m, ana, b+52, -2147483647, HC)
	a = m.M
	HD = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < HD {
		goto gL
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = HE
	if HE != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
gL:
	if fV == 0 {
		goto dm
	}
	anb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	anc = m.G11
	and = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(and)+uint32(_consts[329])))
	if anb != anc {
		goto mQ
	}
	ane = m.Env.PyDict_SetItem(m, J, HF, fV)
	a = m.M
	HG = ane
mR:
	HH = 0
	if HH <= HG {
		goto mS
	}
	fX = 651
	fY = fV
	fZ = HH
	goto A
mQ:
	anf = m.Env.PyObject_SetItem(m, J, HF, fV)
	a = m.M
	HG = anf
	goto mR
mS:
	HI = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < HI {
		goto gM
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = HJ
	if HJ != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
gM:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		b4 = 655
		goto t
	}
	HK = m.G1
	ang = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[199])))
	anh = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[68])))
	ani = m.Env.PyDict_SetItem(m, b1, ang, anh)
	a = m.M
	if ani < 0 {
		goto S
	}
	HL = m.G1
	anj = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[56])))
	ank = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[68])))
	anl = m.Env.PyDict_SetItem(m, b1, anj, ank)
	a = m.M
	if anl < 0 {
		goto S
	}
	HM = m.G1
	anm = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[80])))
	ann = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[68])))
	ano = m.Env.PyDict_SetItem(m, b1, anm, ann)
	a = m.M
	if ano < 0 {
		goto S
	}
	j3 = m.G1
	HN = 0
	anp = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[378])))
	anq = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[59])))
	anr = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[12])))
	ans = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[379])))
	dN = Fn5894(m, j3+764488, HN, anp, anq, anr, ans)
	a = m.M
	if dN == HN {
		goto S
	}
	ant = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = b1
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = j4 + 1
	if j4 == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = j4
	if j4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
b5:
	anu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	anv = m.G11
	anw = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[258])))
	if anu != anv {
		goto mT
	}
	anx = m.Env.PyDict_SetItem(m, J, HO, dN)
	a = m.M
	HP = anx
mU:
	if 0 <= HP {
		goto mV
	}
	JX = 655
	JY = dN
	goto do
mT:
	anz = m.Env.PyObject_SetItem(m, J, HO, dN)
	a = m.M
	HP = anz
	goto mU
mV:
	HQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < HQ {
		goto gN
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = HR
	if HR != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
gN:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		b4 = 669
		goto t
	}
	HS = m.G1
	anA = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[139])))
	anB = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[369])))
	anC = m.Env.PyDict_SetItem(m, dO, anA, anB)
	a = m.M
	if anC < 0 {
		goto ay
	}
	HT = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[80])))
	anE = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[81])))
	anF = m.Env.PyDict_SetItem(m, dO, anD, anE)
	a = m.M
	if anF < 0 {
		goto ay
	}
	j5 = m.G1
	HU = 0
	anG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[380])))
	anH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[59])))
	anI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[12])))
	anJ = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[381])))
	dP = Fn5894(m, j5+764504, HU, anG, anH, anI, anJ)
	a = m.M
	if dP == HU {
		goto ay
	}
	anK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = dO
	j6 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < j6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = j6 + 1
	if j6 == 1073741823 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = j6
	if j6 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
b6:
	anL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	anM = m.G11
	anN = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(anN)+uint32(_consts[268])))
	if anL != anM {
		goto mW
	}
	anO = m.Env.PyDict_SetItem(m, J, HV, dP)
	a = m.M
	HW = anO
mX:
	HX = 0
	if HX <= HW {
		goto mY
	}
	fX = 669
	fY = dP
	fZ = HX
	goto A
mW:
	anP = m.Env.PyObject_SetItem(m, J, HV, dP)
	a = m.M
	HW = anP
	goto mX
mY:
	HY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < HY {
		goto gO
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = HZ
	if HZ != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gO:
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		b4 = 673
		goto t
	}
	H0 = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[199])))
	anR = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[68])))
	anS = m.Env.PyDict_SetItem(m, bG, anQ, anR)
	a = m.M
	if anS < 0 {
		goto az
	}
	H1 = m.G1
	anT = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[56])))
	anU = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[68])))
	anV = m.Env.PyDict_SetItem(m, bG, anT, anU)
	a = m.M
	if anV < 0 {
		goto az
	}
	H2 = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[80])))
	anX = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[81])))
	anY = m.Env.PyDict_SetItem(m, bG, anW, anX)
	a = m.M
	if anY < 0 {
		goto az
	}
	j7 = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[382])))
	an0 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[59])))
	an1 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[12])))
	an2 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[383])))
	dQ = Fn5894(m, j7+764520, 0, anZ, an0, an1, an2)
	a = m.M
	if dQ == 0 {
		H3 = 0
		A = 673
		B = bG
		C = H3
		D = J
		E = W
		F = aq
		G = H3
		goto c
	}
	an3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+76)) = bG
	j8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8 + 1
	if j8 == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8
	if j8 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b7:
	an4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an5 = m.G11
	an6 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[264])))
	if an4 != an5 {
		goto mZ
	}
	an7 = m.Env.PyDict_SetItem(m, J, H4, dQ)
	a = m.M
	H5 = an7
m0:
	if 0 <= H5 {
		goto m1
	}
	JX = 673
	JY = dQ
	goto do
mZ:
	an8 = m.Env.PyObject_SetItem(m, J, H4, dQ)
	a = m.M
	H5 = an8
	goto m0
m1:
	H6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < H6 {
		goto gP
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = H7
	if H7 != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
gP:
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		b4 = 681
		goto t
	}
	H8 = m.G1
	an9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[384])))
	aoa = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[68])))
	aob = m.Env.PyDict_SetItem(m, dR, an9, aoa)
	a = m.M
	if aob < 0 {
		goto aA
	}
	H9 = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[80])))
	aod = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[81])))
	aoe = m.Env.PyDict_SetItem(m, dR, aoc, aod)
	a = m.M
	if aoe < 0 {
		goto aA
	}
	j9 = m.G1
	Ia = 0
	aof = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[385])))
	aog = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[59])))
	aoh = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[12])))
	aoi = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[386])))
	dS = Fn5894(m, j9+764536, Ia, aof, aog, aoh, aoi)
	a = m.M
	if dS == Ia {
		goto aA
	}
	aoj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = dR
	ka = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ka {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ka + 1
	if ka == 1073741823 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ka
	if ka != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
b8:
	aok = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aol = m.G11
	aom = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[387])))
	if aok != aol {
		goto m2
	}
	aon = m.Env.PyDict_SetItem(m, J, Ib, dS)
	a = m.M
	Ic = aon
m3:
	Id = 0
	if Id <= Ic {
		goto m4
	}
	fX = 681
	fY = dS
	fZ = Id
	goto A
m2:
	aoo = m.Env.PyObject_SetItem(m, J, Ib, dS)
	a = m.M
	Ic = aoo
	goto m3
m4:
	Ie = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Ie {
		goto gQ
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = If
	if If != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
gQ:
	aop = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(aop)+uint32(_consts[348])))
	fW = Fn5892(m, aq, aoq, W, J)
	a = m.M
	if fW == 0 {
		b4 = 601
		goto t
	}
	aor = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	Ig = 0
	Ih = m.G1
	aos = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[12])))
	aot = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[348])))
	aou = m.Env.PyDict_SetItem(m, aos, aot, fW)
	a = m.M
	if !(Ig <= aou) {
		fX = 601
		fY = fW
		fZ = Ig
		goto A
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Ii {
		goto gR
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Ij
	if Ij != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
gR:
	Ik = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Ik {
		goto gS
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Il
	if Il != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
gS:
	Im = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Im {
		goto gT
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = In
	if In != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
gT:
	Io = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Io {
		goto gU
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Ip
	if Ip != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
gU:
	lq = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[15])))
	Iq = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[388])))
	aow = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[59])))
	aox = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[389])))
	g = Fn5891(m, 0, aov, Iq, Iq, aow, aox)
	a = m.M
	if g == 0 {
		v = 1
		u = b
		w = 685
		goto b
	}
	S = m.Env.PyList_New(m, int32(0))
	a = m.M
	if S != 0 {
		goto m5
	}
	oi = 0
gV:
	JI = 0
	ac = j
	ad = b
	ae = 685
	af = JI
	ag = JI
	ah = g
	ai = oi
	goto g
m6:
	aq2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	Fn5897(m, S, e0)
	a = m.M
	JJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < JJ {
		goto gW
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = JK
	if JK != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
gW:
	JL = 0
	JM = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[12])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[388])))
	aq5 = m.Env.PyDict_SetItem(m, aq3, aq4, e0)
	a = m.M
	if JL <= aq5 {
		goto m7
	}
	X = 685
	Y = e0
	Z = g
	aa = JL
	goto e
m5:
	eW = m.Env.PyDict_New(m)
	a = m.M
	if eW == 0 {
		oi = S
		goto gV
	}
	Ir = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[390])))
	aoz = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[391])))
	aoA = m.Env.PyDict_SetItem(m, eW, aoy, aoz)
	a = m.M
	if aoA < 0 {
		goto dp
	}
	aoB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aoC = m.G11
	aoD = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[71])))
	if aoB != aoC {
		goto m8
	}
	aoE = m.Env.PyDict_SetItem(m, g, Is, eW)
	a = m.M
	It = aoE
m9:
	if It < 0 {
		goto dp
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Iu {
		goto gX
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Iv
	if Iv != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
gX:
	Iw = 694
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		ar = Iw
		as = g
		at = S
		goto f
	}
	Ix = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[392])))
	aoH = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[393])))
	aoI = m.Env.PyDict_SetItem(m, eX, aoG, aoH)
	a = m.M
	if aoI < 0 {
		goto dq
	}
	kb = m.G1
	Iy = 0
	aoJ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[394])))
	aoK = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[59])))
	aoL = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[12])))
	aoM = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[395])))
	bH = Fn5894(m, kb+764552, Iy, aoJ, aoK, aoL, aoM)
	a = m.M
	if bH == Iy {
		goto dq
	}
	aoN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	aoO = m.Env.PyList_Append(m, S, bH)
	a = m.M
	aoP = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(aoP)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(bH)+64)) = oh
	Iz = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < Iz {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(oh))) = Iz + 1
na:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = eX
	kc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kc {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kc + 1
	if kc == 1073741823 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kc
	if kc != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
b9:
	aoQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aoR = m.G11
	aoS = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[61])))
	if aoQ != aoR {
		goto nb
	}
	aoT = m.Env.PyDict_SetItem(m, g, IA, bH)
	a = m.M
	IB = aoT
nc:
	IC = 0
	if IC <= IB {
		goto nd
	}
	a5 = 694
	a6 = bH
	a7 = g
	a8 = S
	a9 = IC
	goto l
m8:
	aoF = m.Env.PyObject_SetItem(m, g, Is, eW)
	a = m.M
	It = aoF
	goto m9
nb:
	aoU = m.Env.PyObject_SetItem(m, g, IA, bH)
	a = m.M
	IB = aoU
	goto nc
nd:
	ID = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ID {
		goto gY
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = IE
	if IE != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
gY:
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		ar = 699
		as = g
		at = S
		goto f
	}
	IF = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[199])))
	aoW = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[43])))
	aoX = m.Env.PyDict_SetItem(m, b2, aoV, aoW)
	a = m.M
	if aoX < 0 {
		goto T
	}
	IG = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[56])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[43])))
	ao0 = m.Env.PyDict_SetItem(m, b2, aoY, aoZ)
	a = m.M
	if ao0 < 0 {
		goto T
	}
	IH = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[80])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[81])))
	ao3 = m.Env.PyDict_SetItem(m, b2, ao1, ao2)
	a = m.M
	if ao3 < 0 {
		goto T
	}
	kd = m.G1
	II = 0
	ao4 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[396])))
	ao5 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[59])))
	ao6 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[12])))
	ao7 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[397])))
	dT = Fn5894(m, kd+764568, II, ao4, ao5, ao6, ao7)
	a = m.M
	if dT == II {
		goto T
	}
	ao8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = b2
	ke = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ke {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ke + 1
	if ke == 1073741823 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ke
	if ke != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ca:
	ao9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apa = m.G11
	apb = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(apb)+uint32(_consts[398])))
	if ao9 != apa {
		goto ne
	}
	apc = m.Env.PyDict_SetItem(m, g, IJ, dT)
	a = m.M
	IK = apc
nf:
	if 0 <= IK {
		goto ng
	}
	ac = j
	ad = b
	ae = 699
	af = 0
	ag = dT
	ah = g
	ai = S
	goto g
ne:
	apd = m.Env.PyObject_SetItem(m, g, IJ, dT)
	a = m.M
	IK = apd
	goto nf
ng:
	IL = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < IL {
		goto gZ
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = IM
	if IM != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gZ:
	IN = 702
	dU = m.Env.PyDict_New(m)
	a = m.M
	if dU == 0 {
		ar = IN
		as = g
		at = S
		goto f
	}
	IO = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[199])))
	apf = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[43])))
	apg = m.Env.PyDict_SetItem(m, dU, ape, apf)
	a = m.M
	if apg < 0 {
		goto aB
	}
	IP = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[80])))
	api = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[43])))
	apj = m.Env.PyDict_SetItem(m, dU, aph, api)
	a = m.M
	if apj < 0 {
		goto aB
	}
	kf = m.G1
	IQ = 0
	apk = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[399])))
	apl = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[59])))
	apm = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[12])))
	apn = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[400])))
	dV = Fn5894(m, kf+764584, IQ, apk, apl, apm, apn)
	a = m.M
	if dV == IQ {
		goto aB
	}
	apo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = dU
	kg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kg {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = kg + 1
	if kg == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = kg
	if kg != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cb:
	app = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apq = m.G11
	apr = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[401])))
	if app != apq {
		goto nh
	}
	aps = m.Env.PyDict_SetItem(m, g, IR, dV)
	a = m.M
	IS = aps
ni:
	IT = 0
	if IT <= IS {
		goto nj
	}
	a5 = 702
	a6 = dV
	a7 = g
	a8 = S
	a9 = IT
	goto l
nh:
	apt = m.Env.PyObject_SetItem(m, g, IR, dV)
	a = m.M
	IS = apt
	goto ni
nj:
	IU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < IU {
		goto g0
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = IV
	if IV != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
g0:
	dW = m.Env.PyDict_New(m)
	a = m.M
	if dW == 0 {
		ar = 709
		as = g
		at = S
		goto f
	}
	IW = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[199])))
	apv = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[43])))
	apw = m.Env.PyDict_SetItem(m, dW, apu, apv)
	a = m.M
	if apw < 0 {
		goto aC
	}
	IX = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[80])))
	apy = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[81])))
	apz = m.Env.PyDict_SetItem(m, dW, apx, apy)
	a = m.M
	if apz < 0 {
		goto aC
	}
	kh = m.G1
	IY = 0
	apA = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[402])))
	apB = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[59])))
	apC = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[12])))
	apD = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[403])))
	dX = Fn5894(m, kh+764600, IY, apA, apB, apC, apD)
	a = m.M
	if dX == IY {
		goto aC
	}
	apE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+76)) = dW
	ki = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ki {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = ki + 1
	if ki == 1073741823 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = ki
	if ki != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cc:
	apF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apG = m.G11
	apH = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(apH)+uint32(_consts[404])))
	if apF != apG {
		goto nk
	}
	apI = m.Env.PyDict_SetItem(m, g, IZ, dX)
	a = m.M
	I0 = apI
nl:
	if 0 <= I0 {
		goto nm
	}
	ac = j
	ad = b
	ae = 709
	af = 0
	ag = dX
	ah = g
	ai = S
	goto g
nk:
	apJ = m.Env.PyObject_SetItem(m, g, IZ, dX)
	a = m.M
	I0 = apJ
	goto nl
nm:
	I1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < I1 {
		goto g1
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = I2
	if I2 != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
g1:
	I3 = 712
	dY = m.Env.PyDict_New(m)
	a = m.M
	if dY == 0 {
		ar = I3
		as = g
		at = S
		goto f
	}
	I4 = m.G1
	apK = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[199])))
	apL = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[68])))
	apM = m.Env.PyDict_SetItem(m, dY, apK, apL)
	a = m.M
	if apM < 0 {
		goto aD
	}
	I5 = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[80])))
	apO = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[43])))
	apP = m.Env.PyDict_SetItem(m, dY, apN, apO)
	a = m.M
	if apP < 0 {
		goto aD
	}
	kj = m.G1
	I6 = 0
	apQ = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[405])))
	apR = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[59])))
	apS = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[12])))
	apT = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[406])))
	dZ = Fn5894(m, kj+764616, I6, apQ, apR, apS, apT)
	a = m.M
	if dZ == I6 {
		goto aD
	}
	apU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+76)) = dY
	kk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kk + 1
	if kk == 1073741823 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kk
	if kk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cd:
	apV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	apW = m.G11
	apX = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[183])))
	if apV != apW {
		goto nn
	}
	apY = m.Env.PyDict_SetItem(m, g, I7, dZ)
	a = m.M
	I8 = apY
no:
	I9 = 0
	if I9 <= I8 {
		goto np
	}
	a5 = 712
	a6 = dZ
	a7 = g
	a8 = S
	a9 = I9
	goto l
nn:
	apZ = m.Env.PyObject_SetItem(m, g, I7, dZ)
	a = m.M
	I8 = apZ
	goto no
np:
	Ja = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Ja {
		goto g2
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Jb
	if Jb != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
g2:
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		ar = 715
		as = g
		at = S
		goto f
	}
	Jc = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[199])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[68])))
	ap2 = m.Env.PyDict_SetItem(m, b3, ap0, ap1)
	a = m.M
	if ap2 < 0 {
		goto U
	}
	Jd = m.G1
	ap3 = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[56])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[43])))
	ap5 = m.Env.PyDict_SetItem(m, b3, ap3, ap4)
	a = m.M
	if ap5 < 0 {
		goto U
	}
	Je = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[80])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[81])))
	ap8 = m.Env.PyDict_SetItem(m, b3, ap6, ap7)
	a = m.M
	if ap8 < 0 {
		goto U
	}
	kl = m.G1
	Jf = 0
	ap9 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[407])))
	aqa = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[59])))
	aqb = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[12])))
	aqc = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[408])))
	d0 = Fn5894(m, kl+764632, Jf, ap9, aqa, aqb, aqc)
	a = m.M
	if d0 == Jf {
		goto U
	}
	aqd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = b3
	km = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < km {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = km + 1
	if km == 1073741823 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = km
	if km != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ce:
	aqe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqf = m.G11
	aqg = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[236])))
	if aqe != aqf {
		goto nq
	}
	aqh = m.Env.PyDict_SetItem(m, g, Jg, d0)
	a = m.M
	Jh = aqh
nr:
	if 0 <= Jh {
		goto ns
	}
	ac = j
	ad = b
	ae = 715
	af = 0
	ag = d0
	ah = g
	ai = S
	goto g
nq:
	aqi = m.Env.PyObject_SetItem(m, g, Jg, d0)
	a = m.M
	Jh = aqi
	goto nr
ns:
	Ji = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ji {
		goto g3
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Jj
	if Jj != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
g3:
	Jk = 718
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		ar = Jk
		as = g
		at = S
		goto f
	}
	Jl = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[199])))
	aqk = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[68])))
	aql = m.Env.PyDict_SetItem(m, d1, aqj, aqk)
	a = m.M
	if aql < 0 {
		goto aE
	}
	Jm = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[80])))
	aqn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[81])))
	aqo = m.Env.PyDict_SetItem(m, d1, aqm, aqn)
	a = m.M
	if aqo < 0 {
		goto aE
	}
	kn = m.G1
	Jn = 0
	aqp = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[409])))
	aqq = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[59])))
	aqr = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[12])))
	aqs = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[410])))
	d2 = Fn5894(m, kn+764648, Jn, aqp, aqq, aqr, aqs)
	a = m.M
	if d2 == Jn {
		goto aE
	}
	aqt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = d1
	ko = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ko {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ko + 1
	if ko == 1073741823 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ko
	if ko != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
cf:
	aqu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqv = m.G11
	aqw = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[239])))
	if aqu != aqv {
		goto nt
	}
	aqx = m.Env.PyDict_SetItem(m, g, Jo, d2)
	a = m.M
	Jp = aqx
nu:
	Jq = 0
	if Jq <= Jp {
		goto nv
	}
	a5 = 718
	a6 = d2
	a7 = g
	a8 = S
	a9 = Jq
	goto l
nt:
	aqy = m.Env.PyObject_SetItem(m, g, Jo, d2)
	a = m.M
	Jp = aqy
	goto nu
nv:
	Jr = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Jr {
		goto g4
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Js
	if Js != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
g4:
	eY = m.Env.PyDict_New(m)
	a = m.M
	if eY == 0 {
		ar = 721
		as = g
		at = S
		goto f
	}
	Jt = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[80])))
	aqA = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[184])))
	aqB = m.Env.PyDict_SetItem(m, eY, aqz, aqA)
	a = m.M
	if aqB < 0 {
		goto dr
	}
	kp = m.G1
	Ju = 0
	aqC = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[411])))
	aqD = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[59])))
	aqE = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[12])))
	aqF = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[412])))
	d3 = Fn5894(m, kp+764664, Ju, aqC, aqD, aqE, aqF)
	a = m.M
	if d3 == Ju {
		goto dr
	}
	aqG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = eY
	kq = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kq {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kq + 1
	if kq == 1073741823 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kq
	if kq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cg:
	aqH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqI = m.G11
	aqJ = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[187])))
	if aqH != aqI {
		goto nw
	}
	aqK = m.Env.PyDict_SetItem(m, g, Jv, d3)
	a = m.M
	Jw = aqK
nx:
	if 0 <= Jw {
		goto ny
	}
	ac = j
	ad = b
	ae = 721
	af = 0
	ag = d3
	ah = g
	ai = S
	goto g
nw:
	aqL = m.Env.PyObject_SetItem(m, g, Jv, d3)
	a = m.M
	Jw = aqL
	goto nx
ny:
	Jx = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Jx {
		goto g5
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Jy
	if Jy != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
g5:
	Jz = 724
	eZ = m.Env.PyDict_New(m)
	a = m.M
	if eZ == 0 {
		ar = Jz
		as = g
		at = S
		goto f
	}
	JA = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[80])))
	aqN = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[70])))
	aqO = m.Env.PyDict_SetItem(m, eZ, aqM, aqN)
	a = m.M
	if aqO < 0 {
		goto ds
	}
	kr = m.G1
	JB = 0
	aqP = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[413])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[59])))
	aqR = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[12])))
	aqS = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[414])))
	d4 = Fn5894(m, kr+764680, JB, aqP, aqQ, aqR, aqS)
	a = m.M
	if d4 == JB {
		goto ds
	}
	aqT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = eZ
	ks = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ks {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ks + 1
	if ks == 1073741823 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ks
	if ks != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ch:
	aqU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aqV = m.G11
	aqW = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(aqW)+uint32(_consts[178])))
	if aqU != aqV {
		goto nz
	}
	aqX = m.Env.PyDict_SetItem(m, g, JC, d4)
	a = m.M
	JD = aqX
nA:
	JE = 0
	if JE <= JD {
		goto nB
	}
	a5 = 724
	a6 = d4
	a7 = g
	a8 = S
	a9 = JE
	goto l
nz:
	aqY = m.Env.PyObject_SetItem(m, g, JC, d4)
	a = m.M
	JD = aqY
	goto nA
nB:
	JF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < JF {
		goto g6
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = JG
	if JG != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
g6:
	JH = m.G1
	aqZ = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[15])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[388])))
	aq1 = m.G8
	e0 = Fn5892(m, aq1, aq0, aqZ, g)
	a = m.M
	if e0 != 0 {
		goto m6
	}
	oi = S
	goto gV
m7:
	JN = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < JN {
		goto g7
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = JO
	if JO != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
g7:
	JP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < JP {
		goto g8
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = JQ
	if JQ != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g8:
	gS = m.Env.PyDict_New(m)
	a = m.M
	if gS == 0 {
		goto j
	}
	JR = 0
	JS = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[12])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[415])))
	aq8 = m.Env.PyDict_SetItem(m, aq6, aq7, gS)
	a = m.M
	if !(JR <= aq8) {
		ar = 1
		as = gS
		at = JR
		goto f
	}
	JT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < JT {
		en = b
		goto x
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = JU
	if JU != 0 {
		en = b
		goto x
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	en = b
	goto x
hd:
	arg = m.Env.PyErr_Occurred(m)
	a = m.M
	if arg != 0 {
		en = u
		goto x
	}
	arh = m.G1
	ari = m.G3
	arj = *(*int32)(unsafe.Add(a, uint32(ari)))
	m.Env.PyErr_SetString(m, arj, arh+19779)
	a = m.M
	en = u
	goto x
hf:
	Ma = 0
	goto hg
}
