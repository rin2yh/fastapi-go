//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p48"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dx, jU, b, jV, ci, cj, dy, ck, jW, jX, ai, bn, jY, jZ, j0, bo int32
	var dz, s, dA, dB, dC, j1, cl, j2, aI, dD, bp, j3, j4, j5, dE, dF int32
	var dG, j6, j7, j8, dH, cm, dI, W, j9, ka, bq, br, dJ, dK, dL, dM int32
	var dN, aJ, aq, dO, dP, d, dQ, dR, dS, dT, dU, cn, aK, aL, ar, bs int32
	var dV, kb, co, kc, aM, dW, dX, kd, ke, kf, dY, cp, aN, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, kg, cq, kh, aO, d8, d9, ki, kj, kk, ea int32
	var cr, X, kl, km, bt, bu, eb, ec, ed, ee, aP, as, ef, eg, i, eh int32
	var ei, bv, ej, ek, el, Y, em, kn, ko, en, eo, bw, ep, kp, eq, bx int32
	var er, es, aQ, kq, kr, ks, kt, cs, et, eu, ku, kv, kw, aR, ev, aS int32
	var ew, ct, cu, ex, ey, v, ez, eA, cv, kx, cw, at, aT, eB, eC, eD int32
	var eE, ky, eF, eG, kz, kA, kB, eH, kC, kD, cx, eI, eJ, r, O, eK int32
	var eL, kE, kF, eM, by, eN, kG, eO, kH, kI, kJ, cy, bz, eP, eQ, e int32
	var c, eR, eS, kK, kL, eT, K, eU, eV, eW, eX, kM, kN, kO, kP, eY int32
	var eZ, e0, e1, e2, e3, e4, Z, kQ, cz, aj, kR, e5, cA, e6, cB, e7 int32
	var kS, ak, L, N, e8, e9, kT, cC, kU, aU, fa, fb, kV, kW, kX, cD int32
	var cE, cF, aa, kY, kZ, bA, bB, fc, fd, fe, ff, aV, fg, au, fh, j int32
	var fi, fj, bC, fk, fl, fm, k0, k1, fn, fo, bD, fp, k2, fq, cG, fr int32
	var fs, aW, k3, k4, k5, k6, cH, ft, fu, k7, k8, k9, cI, aX, fv, cJ int32
	var fw, cK, fx, fy, fz, w, fA, fB, cL, la, cM, P, fC, fD, fE, fF int32
	var fG, lb, fH, fI, lc, ld, le, lf, lg, fJ, fK, al, fL, fM, bE, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, lh, cN, li, aY, fY, fZ int32
	var lj, lk, ll, f0, cO, ab, lm, ln, bF, bG, f1, f2, f3, f4, f5, aZ int32
	var av, f6, k, f7, f8, bH, f9, ga, gb, ac, gc, lo, lp, gd, ge, bI int32
	var gf, lq, gg, cP, gh, gi, a0, lr, ls, lt, lu, cQ, gj, gk, lv, lw int32
	var lx, a1, gl, cR, gm, cS, gn, gp, x, gq, gr, cT, ly, cU, aw, gs int32
	var gt, gu, gv, gw, lz, gx, gy, lA, lB, lC, gz, lD, lE, gA, gB, bJ int32
	var gC, gD, lF, gE, gF, E, F, bK, gG, gH, gI, gJ, bL, gK, gL, gM int32
	var gN, ad, cV, gO, ax, gP, ay, gQ, Q, f, gR, lG, cW, lH, a2, gS int32
	var gT, lI, lJ, lK, gU, R, lL, gV, lM, gW, lN, lO, h, cX, gX, gY int32
	var lP, lQ, lR, lS, gZ, lT, g0, cY, g1, cZ, c0, g2, g3, c1, g4, lU int32
	var a3, g5, c2, c3, g6, lV, g7, c4, az, lW, lX, lY, bM, c5, g8, c6 int32
	var g9, lZ, ha, c7, hb, l4, hc, a4, c8, l5, bN, hd, he, l6, l7, bO int32
	var hf, hg, hh, hi, hj, hk, a5, bP, l8, c9, l9, a6, hl, hm, ma, mb int32
	var mc, hn, S, md, me, da, db, ho, hp, hq, hr, a7, aA, hs, ht, l int32
	var hu, hv, hw, hx, dc, a8, hy, mf, mg, hz, hA, bQ, hB, mh, hC, dd int32
	var hD, hE, a9, mi, mj, mk, ml, de, hF, hG, mm, mn, mo, bR, hH, df int32
	var hI, dg, hJ, hK, ba, bb, hL, hM, y, bS, hN, hO, hP, mp, dh, ae int32
	var bc, hQ, mq, mr, hR, hS, hT, hU, hV, bd, be, hW, hX, ms, di, mt int32
	var mu, g, n, mv, mw, hY, bT, hZ, mx, h0, my, mz, mA, dj, bU, h1 int32
	var h2, mB, mC, mD, mE, h3, h4, h5, bf, aB, bV, h6, mF, dk, mG, bg int32
	var h7, h8, mH, mI, mJ, h9, dl, bh, ia, ib, ic, id, ie, ig, ih, ii int32
	var mK, dm, mL, bi, ij, ik, mM, mN, mO, il, dn, af, mP, mQ, bW, bX int32
	var im, in, io, ip, bj, aC, iq, ir, o, is, it, bY, iu, iv, iw, ag int32
	var ix, mR, mS, iy, iz, bZ, iA, mT, iB, do, iC, iD, bk, mU, mV, mW int32
	var mX, dp, iE, iF, mY, mZ, m0, bl, iG, dq, iH, dr, iI, iJ, z, iK int32
	var iL, ds, m1, dt, aD, iM, iN, iO, iP, iQ, m2, iR, iS, m3, m4, m5 int32
	var iT, m6, m7, iU, iV, aE, iW, iX, iY, iZ, i0, i1, m8, am, b0, b1 int32
	var b2, i2, i3, m9, du, dv, i4, p, q, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, na, je, jf, nb, nc, nd, jg, aF, aG, aH, jh, b3, b4, b5 int32
	var b6, b7, ji, b8, jj, jk, jl, jm, jn, jo, jp, A, B, C, D, jq int32
	var jr, js, jt, ju, jv, jw, t, u, b9, T, G, U, H, V, ah, I int32
	var J, ca, jx, jy, cb, jz, jA, cc, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, dw, cd, ce, cf, cg, jM, jN, an, ao, ap, jO, jP, jQ int32
	var jR, ch, jS, jT, bm int32
	var ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j5, kt, kw, kB, k6, k9, le, lu, lx, lC, l7, ml, mo, mX, m0
	_, _ = m5, nd
	dx = 0
	jU = m.G0
	b = jU - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	jV = m.G1
	ne = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ne
	if l3 == dx {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci < 0 {
		goto f
	}
	if ci == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 51365
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 106951
	j3 = m.G16
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+106331, b+240)
	a = m.M
f:
	dI = m.G1
	Fn780(m, dI+51338, 1388, dI+2244)
	a = m.M
	bm = 0
m:
	m.G0 = b + 320
	return bm
n:
	if ap == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ch == 0 {
		bm = an
		goto m
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jS {
		bm = an
		goto m
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jT
	if jT != 0 {
		bm = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bm = an
	goto m
ah:
	jM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jM {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jN
	if jN != 0 {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	an = ce
	ao = cf
	ap = cg
	goto n
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ca == 0 {
		goto u
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jx {
		goto u
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jy
	if jy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cb == 0 {
		goto v
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jz {
		goto v
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jA
	if jA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cc == 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto w
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	jD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jD {
		goto x
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jE
	if jE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if I == 0 {
		goto y
	}
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto y
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	jL = m.G1
	Fn780(m, jL+51338, ah, jL+2244)
	a = m.M
	dw = 0
	if T == dw {
		an = dw
		ao = U
		ap = V
		goto n
	}
	cd = T
	ce = dw
	cf = U
	cg = V
	goto ah
bz:
	aL = 0
	ar = Fn948(m, s, aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ar
	bs = 1395
	if ar == aL {
		t = aL
		u = bs
		goto b
	}
	dV = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	co = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	kc = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kb, co, kc)
	a = m.M
	if aM == 0 {
		goto bA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aM
	aN = aM
bC:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, aN, ar)
	a = m.M
	if d0 < dZ {
		t = dZ
		u = bs
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto ai
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d5
	if d0 == 1 {
		goto bD
	}
	e = d5
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
bE:
	eS = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	eT = 0
	K = m.Env.PyObject_VectorcallMethod(m, kL, b+312, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eW
	eX = 1398
	if K == eW {
		A = eT
		B = e
		C = c
		D = eX
		goto c
	}
	kM = m.G26
	if K == kM {
		goto al
	}
	kN = m.G14
	if K == kN {
		goto al
	}
	kO = m.G5
	if K != kO {
		goto bF
	}
al:
	kP = m.G26
	e0 = base.B2i32(K == kP)
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto am
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e3
	if e0 == e3 {
		goto bH
	}
	e4 = b + 316
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	cz = kQ
bI:
	aj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aj == 0 {
		goto bJ
	}
	kR = m.G5
	if aj != kR {
		goto bK
	}
bJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e5 != 0 {
		cz = e5
		goto bI
	}
	cA = 0
	ak = cA
	L = cA
	N = cA
bL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e8
	e9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	cC = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[5])))
	kU = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cC, kU)
	a = m.M
	if aU == e8 {
		goto bM
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	aa = aU
bO:
	kY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kZ = m.G32
	if kY == kZ {
		goto bP
	}
	aV = aa
	fg = -2147483647
	au = 0
	fh = e4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	j = Fn772(m, aV, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	if au == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bC
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	if j == 0 {
		cI = bC
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G13
	if fm == k0 {
		goto bR
	}
	k1 = m.G11
	if fm != k1 {
		goto bS
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fn != 2 {
		aW = fn
		goto ao
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fp {
		fq = fo
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fq = k2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	cG = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cG
	cK = bD
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	al = cK
D:
	if e == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fL {
		goto E
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fP
	if L == fP {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if N == 0 {
		g = bE
		n = al
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fU {
		g = bE
		n = al
		goto i
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fV
	if fV != 0 {
		g = bE
		n = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = bE
	n = al
i:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G11
	if mv != mw {
		goto bV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hY <= bT {
		goto as
	}
	if bT <= hY>>1 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = n
o:
	mB = m.G26
	if g == mB {
		goto at
	}
	mC = m.G14
	if g == mC {
		goto at
	}
	mD = m.G5
	if g != mD {
		goto bX
	}
at:
	mE = m.G26
	h5 = base.B2i32(g == mE)
bY:
	if h5 != 0 {
		goto bZ
	}
	am = g
	b0 = n
au:
	b1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b1
	if b1 != 0 {
		goto b0
	}
	b2 = 0
	T = d
	G = b2
	U = am
	H = b2
	V = b0
	ah = 1411
	I = b2
	J = b2
	goto d
H:
	aK = 0
	T = aK
	G = aK
	U = s
	H = cn
	V = aK
	ah = 1394
	I = aK
	J = aK
	goto d
av:
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ka = m.G32
	if j9 == ka {
		goto b1
	}
	dN = b + 316
	aJ = W
	aq = 0
	dO = -2147483648
b2:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aq
	d = Fn772(m, aJ, dN, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	if aq == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	if d != 0 {
		goto bz
	}
	cn = dS
	goto H
b3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	j6 = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, dG, j7)
	a = m.M
	if j8 != 0 {
		goto b4
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dH
	cn = dH
	goto H
b5:
	if ai == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dA + 1
b6:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	cl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, j1, cl, j2)
	a = m.M
	if aI == dB {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aI
	W = aI
	goto av
af:
	if l2 != 1 {
		goto by
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dz + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	s = bo
	goto J
ag:
	ck = 0
	jW = m.G1
	jX = Fn927(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+51365, ck)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if jX < ck {
		goto b5
	}
	if l2 != 0 {
		s = ai
		goto J
	}
	if ai != 0 {
		s = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 51365
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 106951
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+106331, b+272)
	a = m.M
	goto f
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dy + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cj
	goto ag
ax:
	cm = Fn783(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cm
	if cm != 0 {
		W = cm
		goto av
	}
	cn = 0
	goto H
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b1:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dJ + 1
ca:
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	dN = b + 312
	aJ = br
	aq = bq
	dO = 1
	goto b2
b:
	b9 = 0
	T = d
	G = b9
	U = s
	H = t
	V = b9
	ah = u
	I = b9
	J = b9
	goto d
bA:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto az
	}
	kd = m.G20
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, dX, ke)
	a = m.M
	if kf != 0 {
		goto cc
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dY
	t = dY
	u = bs
	goto b
az:
	cp = Fn783(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cp
	if cp == 0 {
		t = aL
		u = bs
		goto b
	}
	aN = cp
	goto bC
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
aA:
	T = d
	G = jr
	U = ju
	H = js
	V = jt
	ah = jv
	I = jw
	J = 0
	goto d
c:
	jq = 0
	jr = jq
	js = A
	jt = B
	ju = C
	jv = D
	jw = jq
	goto aA
aB:
	A = jp
	B = r
	C = O
	D = 1397
	goto c
bD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d6
	d7 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	cq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cq, kh)
	a = m.M
	if aO == d6 {
		goto cd
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	X = aO
cf:
	kl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	km = m.G32
	if kl == km {
		goto cg
	}
	aP = X
	as = 0
	ef = b + 316
	eg = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = as
	i = Fn772(m, aP, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i
	if as == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aC:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = el
	Y = 1396
	if i == el {
		t = bv
		u = Y
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = m.G13
	if em == kn {
		goto ci
	}
	ko = m.G11
	if em != ko {
		goto cj
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en != 2 {
		aQ = en
		goto aD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ep {
		eq = eo
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep + 1
	kp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = kp
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bx
	ct = bw
	cu = bx
aE:
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	r = ct
	O = cu
L:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kF = m.G11
	if kE != kF {
		goto cm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= by {
		goto aH
	}
	if by <= eM>>1 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eN + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	kG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kG+by<<2))) = r
	e = r
	c = O
	goto h
cd:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aI
	}
	ki = m.G20
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, d9, kj)
	a = m.M
	if kk != 0 {
		goto co
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	t = ea
	u = 1396
	goto b
aI:
	cr = Fn783(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cr
	if cr != 0 {
		X = cr
		goto cf
	}
	t = 0
	u = 1396
	goto b
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cg:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eb + 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ec {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ec + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto aJ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	aP = bu
	as = bt
	ef = b + 312
	eg = 2
	goto ch
cj:
	v = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if v == 0 {
		t = bv
		u = Y
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	kx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(kx)+112))
	at = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = at
	if at == cv {
		eB = cv
		goto cr
	}
	aT = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aT
	if aT != 0 {
		goto cs
	}
	eB = 1
cr:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eE = 0
	ky = Fn1035(m)
	a = m.M
	if ky != 0 {
		t = eE
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eB
	eF = m.G1
	if at != 0 {
		goto ct
	}
	eG = 29040
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G34
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+55460, b+224)
	a = m.M
	t = eE
	u = Y
	goto b
cv:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
cw:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		ct = aR
		cu = aS
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew + 1
	ct = aR
	cu = aS
	goto aE
aD:
	if aQ < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	kq = m.G1
	kr = m.G34
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+106415, b+192)
	a = m.M
	t = bv
	u = Y
	goto b
ci:
	es = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if es == 2 {
		goto cv
	}
	aQ = es
	goto aD
cx:
	cs = 0
	if aQ < cs {
		t = cs
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	et = m.G1
	if aQ == 1 {
		goto cy
	}
	eu = 29040
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G34
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+55460, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 106951
	goto cz
cs:
	eH = 0
	kC = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kD = Fn1038(m, kC, 2)
	a = m.M
	if eH <= kD {
		goto cA
	}
	cx = 0
	T = d
	G = cx
	U = s
	H = eH
	V = cx
	ah = Y
	I = cx
	J = v
	goto d
ct:
	eG = 106951
	goto cu
cA:
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		r = at
		O = aT
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		r = at
		O = aT
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = at
	O = aT
	goto L
cm:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	cy = 0
	bz = m.Env.PyObject_VectorcallMethod(m, kJ, b+312, int32(-2147483646), cy)
	a = m.M
	if bz == cy {
		jp = cy
		goto aB
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		e = r
		c = O
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		e = r
		c = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = r
	c = O
	goto h
aH:
	eO = 0
	kH = m.Env.PyList_Append(m, d, r)
	a = m.M
	if eO <= kH {
		e = r
		c = O
		goto h
	}
	jp = eO
	goto aB
bF:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eZ < eY {
		A = eY
		B = e
		C = c
		D = eX
		goto c
	}
	e0 = eZ
	goto bG
p:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ak
	if b8 == 0 {
		goto M
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jj {
		goto M
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jk
	if jk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto N
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jn {
		goto O
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jo
	if jo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	T = d
	G = b7
	U = c
	H = b3
	V = e
	ah = b4
	I = b5
	J = b6
	goto d
g:
	jh = 0
	b3 = aF
	b4 = aG
	b5 = jh
	b6 = jh
	b7 = aH
	goto p
aM:
	jg = 0
	aF = jg
	aG = 1401
	aH = jg
	goto g
aN:
	aF = a5
	aG = 1404
	aH = 0
	goto g
aO:
	jb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jb {
		goto aP
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jc
	if jc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	jd = 0
	na = Fn1035(m)
	a = m.M
	if na != 0 {
		aF = jd
		aG = a8
		aH = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ja
	je = m.G1
	if ae != 0 {
		goto cB
	}
	jf = 29040
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+55460, b+128)
	a = m.M
	aF = jd
	aG = a8
	aH = ae
	goto g
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bK == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
P:
	if F == 0 {
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bL == 0 {
		goto R
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
R:
	if E == 0 {
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ad
	if ad != 0 {
		goto cD
	}
	gO = 0
	Q = gO
	f = gO
T:
	gR = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	cW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[9])))
	lH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cW, lH)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		R = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gS + 1
	R = a2
aQ:
	lL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[10])))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gW == 0 {
		goto cF
	}
	lN = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, R, gV)
	a = m.M
	h = lN
cG:
	if h != 0 {
		goto cH
	}
	cX = 0
	b3 = cX
	b4 = 1401
	b5 = cX
	b6 = R
	b7 = cX
	goto p
bH:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fW
	fX = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[11])))
	li = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cN, li)
	a = m.M
	if aY == fW {
		goto cI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fY + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	ab = aY
cK:
	lm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ln = m.G32
	if lm == ln {
		goto cL
	}
	f5 = b + 316
	aZ = ab
	av = 0
	f6 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = av
	k = Fn772(m, aZ, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	if av == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gb
	ac = 1406
	if k == gb {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lo = m.G13
	if gc == lo {
		goto cN
	}
	lp = m.G11
	if gc != lp {
		goto cO
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gd != 2 {
		a0 = gd
		goto aS
	}
	ge = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gf {
		gg = ge
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gf + 1
	lq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = lq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gh {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gh + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	cS = bI
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bJ = cS
V:
	if e == 0 {
		goto W
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto W
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	g = lF
	n = bJ
	goto i
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
cR:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e7 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e7 + 1
cS:
	kS = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	L = cB
	N = kS
	goto bL
bM:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aW
	}
	kV = m.G20
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fb, kW)
	a = m.M
	if kX != 0 {
		goto cT
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cD
	E = cD
	F = cD
	goto e
aW:
	cE = Fn783(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = 0
	if cE == cF {
		E = cF
		F = cF
		goto e
	}
	aa = cE
	goto bO
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc + 1
cU:
	fd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fd {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fd + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aX
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aX:
	aV = bB
	fg = 2
	au = bA
	fh = b + 312
	goto bQ
bS:
	fz = 0
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if w == fz {
		E = fz
		F = bC
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cL
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(la)+112))
	P = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
	if P == cL {
		fD = cL
		goto cW
	}
	fC = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fC
	if fC != 0 {
		goto cX
	}
	fD = 1
cW:
	fE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fE {
		goto aZ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fF
	if fF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	fG = 0
	lb = Fn1035(m)
	a = m.M
	if lb != 0 {
		E = fG
		F = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fH = m.G1
	if P != 0 {
		goto cY
	}
	fI = 29040
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G34
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+55460, b+176)
	a = m.M
	E = fG
	F = P
	goto e
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv + 1
c1:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cJ
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fw {
		cK = aX
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fw + 1
	cK = aX
	goto ap
C:
	E = 0
	F = cI
	goto e
ao:
	if aW < 3 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	k3 = m.G1
	k4 = m.G34
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+106415, b+144)
	a = m.M
	E = 0
	F = bC
	goto e
bR:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fs == 2 {
		goto c0
	}
	aW = fs
	goto ao
c2:
	cH = 0
	if aW < cH {
		cI = cH
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	ft = m.G1
	if aW == 1 {
		goto c3
	}
	fu = 29040
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+55460, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 106951
	goto c4
cX:
	lf = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lg = Fn1038(m, lf, 2)
	a = m.M
	if 0 <= lg {
		goto c5
	}
	E = w
	F = P
	goto e
cY:
	fI = 106951
	goto cZ
c5:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		al = P
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		al = P
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	al = P
	goto D
cI:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	lj = m.G20
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fZ, lk)
	a = m.M
	if ll != 0 {
		goto c6
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f0
	A = f0
	B = e
	C = c
	D = 1406
	goto c
a0:
	cO = Fn783(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cO
	if cO != 0 {
		ab = cO
		goto cK
	}
	A = 0
	B = e
	C = c
	D = 1406
	goto c
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f1 + 1
c7:
	f2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a1:
	f5 = b + 312
	aZ = bG
	av = bF
	f6 = 2
	goto cM
cO:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	ly = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ly)+112))
	aw = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aw
	if aw == cT {
		gt = cT
		goto c9
	}
	gs = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gs
	if gs != 0 {
		goto da
	}
	gt = 1
c9:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a3
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	gw = 0
	lz = Fn1035(m)
	a = m.M
	if lz != 0 {
		A = gw
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	gx = m.G1
	if aw != 0 {
		goto db
	}
	gy = 29040
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G34
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+55460, b+80)
	a = m.M
	A = gw
	B = e
	C = c
	D = ac
	goto c
dd:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gl {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gl + 1
de:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cR
	gm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gm {
		cS = a1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gm + 1
	cS = a1
	goto aT
aS:
	if a0 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lr = m.G1
	ls = m.G34
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_Format(m, lt, lr+106415, b+48)
	a = m.M
	A = bH
	B = e
	C = c
	D = ac
	goto c
cN:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gi == 2 {
		goto dd
	}
	a0 = gi
	goto aS
df:
	cQ = 0
	if a0 < cQ {
		A = cQ
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	gj = m.G1
	if a0 == 1 {
		goto dg
	}
	gk = 29040
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+55460, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 106951
	goto dh
da:
	gz = 0
	lD = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lE = Fn1038(m, lD, 2)
	a = m.M
	if gz <= lE {
		goto di
	}
	jr = 0
	js = gz
	jt = e
	ju = c
	jv = ac
	jw = x
	goto aA
db:
	gy = 106951
	goto dc
di:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		bJ = aw
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		bJ = aw
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bJ = aw
	goto V
cD:
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
	gP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gP + 1
dj:
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
	if ay == 0 {
		Q = 0
		f = ax
		goto T
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		Q = ay
		f = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
	Q = ay
	f = ax
	goto T
cE:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto dk
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gT, lJ)
	a = m.M
	if lK == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gU = Fn783(m, cW)
	a = m.M
	if gU == 0 {
		goto aM
	}
	R = gU
	goto aQ
cF:
	lO = m.Env.PyObject_GetAttr(m, R, gV)
	a = m.M
	h = lO
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	if f == h {
		bN = 1
		goto X
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto Y
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if lR&64 == 0 {
		goto Y
	}
	lS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < gZ {
		goto a5
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lT&64 == 0 {
		goto a5
	}
	g0 = 1
	if f == h {
		a3 = g0
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY == 0 {
		goto dl
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if 1 <= g1 {
		goto dm
	}
	g5 = 0
dn:
	bN = g5
X:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto a6
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	if ad == 0 {
		goto a7
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if l6 == Q {
		goto a7
	}
	l7 = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ad
	if bO == 0 {
		goto Z
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto aa
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hi
	if hi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if Q == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	if bN != 0 {
		goto do
	}
	aF = a5
	aG = 1400
	aH = 0
	goto g
Y:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	bN = l5
	goto X
a5:
	if gZ&67108864 == 0 {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= c2 {
		goto dp
	}
	c8 = 0
a8:
	bN = c8
	goto X
j:
	g5 = a3
	goto dn
dl:
	c1 = f
dq:
	if c1 == 0 {
		goto dr
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if g4 != h {
		c1 = g4
		goto dq
	}
	a3 = g0
	goto j
dm:
	cZ = cY + 16
	c0 = g1 + -1
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g3 = base.B2i32(g2 == h)
	if g2 == h {
		a3 = g3
		goto j
	}
	if c0 != 0 {
		cZ = cZ + 4
		c0 = c0 + -1
		goto ds
	}
	a3 = g3
	goto j
dr:
	lU = m.G23
	a3 = base.B2i32(h == lU)
	goto j
dp:
	c3 = h + 16
	g6 = c2
dt:
	lV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if f == lV {
		goto du
	}
	g7 = g6 + -1
	if g7 != 0 {
		c3 = c3 + 4
		g6 = g7
		goto dt
	}
	c4 = 0
dv:
	az = *(*int32)(unsafe.Add(a, uint32(h+16+c4<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lY&64 == 0 {
		goto k
	}
	bM = 1
	if f == az {
		a4 = bM
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c5 == 0 {
		goto dw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if g8 < 1 {
		goto k
	}
	c6 = c5 + 16
	g9 = g8
dx:
	lZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if lZ == az {
		a4 = bM
		goto l
	}
	ha = g9 + -1
	if ha == 0 {
		goto k
	}
	c6 = c6 + 4
	g9 = ha
	goto dx
du:
	c8 = 1
	goto a8
l:
	c8 = a4
	goto a8
dy:
	a4 = 0
	goto l
k:
	hc = c4 + 1
	if hc != c2 {
		c4 = hc
		goto dv
	}
	goto dy
dw:
	c7 = f
dz:
	if c7 == 0 {
		goto dA
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if hb != az {
		c7 = hb
		goto dz
	}
	a4 = bM
	goto l
dA:
	l4 = m.G23
	if az == l4 {
		a4 = bM
		goto l
	}
	goto k
do:
	bP = m.G1
	Fn780(m, bP+51338, 1400, bP+2244)
	a = m.M
	Fn941(m, Z, b+304, b+308, b+300)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[11])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, c9, l9)
	a = m.M
	if a6 == 0 {
		goto dB
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		S = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl + 1
	S = a6
a9:
	md = *(*int32)(unsafe.Add(a, uint32(S)+4))
	me = m.G32
	if md == me {
		goto dC
	}
	a7 = S
	aA = 0
	hs = -2147483647
	ht = e4
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
	l = Fn772(m, a7, ht, hs)
	a = m.M
	if aA == 0 {
		goto ac
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	dc = 0
	a8 = 1404
	if l != 0 {
		goto dE
	}
	aF = dc
	aG = a8
	aH = 0
	goto g
dB:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dF
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hm, mb)
	a = m.M
	if mc == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	hn = Fn783(m, c9)
	a = m.M
	if hn == 0 {
		goto aN
	}
	S = hn
	goto a9
dC:
	da = *(*int32)(unsafe.Add(a, uint32(S)+8))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ho {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ho + 1
dG:
	hp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hp {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hp + 1
dH:
	hq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bb:
	a7 = da
	aA = db
	hs = 2
	ht = b + 312
	goto dD
dE:
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mf = m.G13
	if hy == mf {
		goto dI
	}
	mg = m.G11
	if hy != mg {
		goto dJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hz != 2 {
		a9 = hz
		goto bc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hB {
		hC = hA
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hB + 1
	mh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = mh
dK:
	dd = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hD <= 1073741823 {
		dg = dd
		hJ = hD
		hK = bQ
		goto bd
	}
	ba = dd
	bb = bQ
be:
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		bd = ba
		be = bb
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM == 0 {
		hT = ba
		hU = l
		hV = bb
		goto bf
	}
	bd = ba
	be = bb
q:
	Fn746(m, e)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn746(m, ms)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = di
	mt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn746(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = di
	mu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn746(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	Fn1040(m, Z, L, ak, N)
	a = m.M
	g = bd
	n = be
	goto i
bf:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	bd = hT
	be = hV
	goto q
dL:
	hO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hO {
		goto bh
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hP
	if hP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	mp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	ae = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto dM
	}
	ja = 0
	goto aO
r:
	hN = 0
	b3 = bS
	b4 = a8
	b5 = l
	b6 = hN
	b7 = hN
	goto p
dJ:
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto dL
	}
	bS = dc
	goto r
bd:
	*(*int32)(unsafe.Add(a, uint32(dg))) = hJ + 1
	ba = dg
	bb = hK
	goto be
dN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hH + 1
dO:
	df = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= hI {
		ba = df
		bb = bR
		goto be
	}
	dg = df
	hJ = hI
	hK = bR
	goto bd
bc:
	if a9 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mi = m.G1
	mj = m.G34
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+106415, b+96)
	a = m.M
	bS = dc
	goto r
dI:
	hE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hE == 2 {
		goto dN
	}
	a9 = hE
	goto bc
dP:
	de = 0
	if a9 < de {
		bS = de
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	hF = m.G1
	if a9 == 1 {
		goto dQ
	}
	hG = 29040
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G34
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+55460, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 106951
	goto dR
dM:
	bc = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		ja = 1
		goto aO
	}
	hQ = 0
	mq = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mr = Fn1038(m, mq, 2)
	a = m.M
	if !(hQ <= mr) {
		b3 = y
		b4 = a8
		b5 = hQ
		b6 = bc
		b7 = ae
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		bd = bc
		be = ae
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		bd = bc
		be = ae
		goto q
	}
	hT = bc
	hU = y
	hV = ae
	goto bf
bi:
	T = d
	G = i6
	U = g
	H = i7
	V = n
	ah = i8
	I = i9
	J = 0
	goto d
a:
	i5 = 0
	i6 = i5
	i7 = p
	i8 = q
	i9 = i5
	goto bi
bj:
	p = i4
	q = 1407
	goto a
bV:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	dj = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+312, int32(-2147483646), dj)
	a = m.M
	if bU == dj {
		i4 = dj
		goto bj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto o
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h2
	if h2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto o
as:
	h0 = 0
	my = m.Env.PyList_Append(m, d, n)
	a = m.M
	if h0 <= my {
		goto o
	}
	i4 = h0
	goto bj
bX:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto bY
	}
	p = h3
	q = 1408
	goto a
dS:
	dv = 0
	T = d
	G = dv
	U = iZ
	H = iY
	V = aE
	ah = 1410
	I = dv
	J = dv
	goto d
bZ:
	bf = 0
	aB = Fn948(m, g, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bV = 1408
	if aB == bf {
		p = bf
		q = bV
		goto a
	}
	h6 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[1])))
	dk = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[2])))
	mG = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mF, dk, mG)
	a = m.M
	if bg == 0 {
		goto dT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h7 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bg
	bh = bg
dV:
	ia = 0
	ib = m.Env.PySequence_Contains(m, bh, aB)
	a = m.M
	if ib < ia {
		p = ia
		q = bV
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ie {
		goto bl
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig
	if ig != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	if ib == 1 {
		goto dW
	}
	am = g
	b0 = n
	goto au
dT:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto bm
	}
	mH = m.G20
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_GivenExceptionMatches(m, h8, mI)
	a = m.M
	if mJ != 0 {
		goto dX
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	p = h9
	q = bV
	goto a
bm:
	dl = Fn783(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	if dl == 0 {
		p = bf
		q = bV
		goto a
	}
	bh = dl
	goto dV
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dW:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	dm = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[7])))
	mL = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dm, mL)
	a = m.M
	if bi == ih {
		goto dY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bi
	af = bi
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto d1
	}
	bj = af
	aC = 0
	iq = b + 316
	ir = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	o = Fn772(m, bj, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	if aC == 0 {
		goto ad
	}
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		goto ad
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bY
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto bn
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iv
	if iv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bn:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iw
	ag = 1409
	if o == iw {
		p = bY
		q = ag
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mR = m.G13
	if ix == mR {
		goto d3
	}
	mS = m.G11
	if ix != mS {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iy != 2 {
		bk = iy
		goto bo
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		iB = iz
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iA + 1
	mT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	iB = mT
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	do = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iC {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iC + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = do
	dr = bZ
bp:
	iI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	aE = dr
ae:
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto br
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iX
	if iX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto bs
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	m8 = Fn1026(m, d, aE)
	a = m.M
	if m8 == -1 {
		goto dS
	}
	am = iZ
	b0 = aE
	goto au
dY:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bt
	}
	mM = m.G20
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, ik, mN)
	a = m.M
	if mO != 0 {
		goto d7
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	p = il
	q = 1409
	goto a
bt:
	dn = Fn783(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dn
	if dn != 0 {
		af = dn
		goto d0
	}
	p = 0
	q = 1409
	goto a
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
d1:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < in {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = in + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bu
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bu:
	bj = bX
	aC = bW
	iq = b + 312
	ir = 2
	goto d2
d4:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		p = bY
		q = ag
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bv:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ds
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aD = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	if aD == ds {
		iN = ds
		goto ea
	}
	iM = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	if iM != 0 {
		goto eb
	}
	iN = 1
ea:
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto bw
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iP
	if iP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	iQ = 0
	m2 = Fn1035(m)
	a = m.M
	if m2 != 0 {
		p = iQ
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iR = m.G1
	if aD != 0 {
		goto ec
	}
	iS = 29040
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+55460, b+32)
	a = m.M
	p = iQ
	q = ag
	goto a
ee:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	iG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iG {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iG + 1
ef:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dq
	iH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iH {
		dr = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iH + 1
	dr = bl
	goto bp
bo:
	if bk < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mU = m.G1
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+106415, b)
	a = m.M
	p = bY
	q = ag
	goto a
d3:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iD == 2 {
		goto ee
	}
	bk = iD
	goto bo
eg:
	dp = 0
	if bk < dp {
		p = dp
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	iE = m.G1
	if bk == 1 {
		goto eh
	}
	iF = 29040
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+55460, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 106951
	goto ei
eb:
	iT = 0
	m6 = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = Fn1038(m, m6, 2)
	a = m.M
	if iT <= m7 {
		goto ej
	}
	i6 = 0
	i7 = iT
	i8 = ag
	i9 = z
	goto bi
ec:
	iS = 106951
	goto ed
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iU {
		aE = aD
		goto ae
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iV
	if iV != 0 {
		aE = aD
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aE = aD
	goto ae
b0:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i2 + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		du = b1
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	du = m9
el:
	*(*int32)(unsafe.Add(a, uint32(du)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	cd = d
	ce = du
	cf = am
	cg = b0
	goto ah
cB:
	jf = 106951
	goto cC
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, j4, b, j5, ct, cu, dr, cv, j6, j7, ak, bJ, j8, j9, ka, bK int32
	var ds, d, dt, du, kb, cw, kc, a2, dv, bL, kd, ke, kf, dw, dx, dy int32
	var kg, kh, ki, dz, L, kj, kk, cx, cy, dA, dB, dC, dD, aB, a3, dE int32
	var dF, dG, l, dH, dI, dJ, dK, kl, dL, km, kn, ko, kp, kq, dM, dN int32
	var kr, dO, dP, ks, kt, ku, U, kv, dQ, kw, dR, kx, ky, C, kz, dS int32
	var dT, kA, aC, dU, kB, kC, dV, V, dW, dX, kD, dY, kE, kF, dZ, kG int32
	var kH, kI, kJ, d0, kK, kL, kM, cz, cA, d1, d2, d3, d4, cB, a4, d5 int32
	var d6, a5, d7, d8, d9, ea, eb, kN, cC, ec, ed, kO, ee, ef, cD, eg int32
	var cE, kP, al, eh, kQ, cF, kR, a6, ei, ej, kS, kT, kU, kV, kW, ek int32
	var am, el, em, kX, en, eo, ep, eq, kY, er, kZ, cG, k0, a7, es, et int32
	var k1, k2, k3, k4, k5, eu, N, k6, k7, cH, cI, ev, ew, ex, ey, a8 int32
	var ez, aD, eA, p, eB, eC, eD, eE, eF, k8, eG, k9, la, eH, eI, bM int32
	var eJ, lb, eK, cJ, eL, eM, a9, lc, ld, le, lf, lg, cK, lh, eN, eO int32
	var eP, li, lj, lk, ll, bN, eQ, cL, eR, cM, eS, eT, ba, bb, eU, eV int32
	var lm, y, eW, eX, eY, ln, cN, W, bc, eZ, lo, lp, lq, e0, e1, e2 int32
	var e3, e4, r, x, lr, e5, ls, e6, lt, e7, e8, lu, lv, lw, lx, e9 int32
	var fa, g, c, cO, s, ly, lz, X, lA, fb, lB, fc, lC, lD, D, cP int32
	var fd, fe, lE, aE, ff, lF, lG, fg, Y, fh, fi, fj, lH, lI, fk, lJ int32
	var lK, lL, lM, fl, lN, lO, cQ, cR, fm, fn, fo, fp, fq, cS, fr, bd int32
	var be, fs, ft, fu, fv, fw, cT, fx, fy, cU, cV, fz, lP, fA, lQ, lR int32
	var lS, lT, bf, cW, fB, fC, lU, fD, lV, lW, lX, lY, lZ, fE, l4, fF int32
	var l5, bg, fG, l6, fH, bh, fI, fJ, cX, an, fK, l7, cY, l8, bi, fL int32
	var fM, l9, ma, mb, fN, ao, fO, fP, fQ, fR, fS, fT, mc, md, Z, me int32
	var fU, mf, fV, mg, mh, E, fW, fX, mi, aF, fY, mj, mk, cZ, aa, fZ int32
	var f0, f1, f2, ml, mm, f3, mn, mo, mp, mq, mr, ms, c0, c1, f4, f5 int32
	var f6, f7, bj, c2, f8, f9, bk, ga, gb, gc, gd, ge, c3, gf, gg, gh int32
	var gi, c4, gj, mt, c5, mu, bl, gk, gl, mv, mw, mx, gm, O, my, mz int32
	var c6, c7, gn, gp, gq, gr, aG, bm, gs, gt, q, gu, gv, gw, gx, gy int32
	var mA, mB, gz, gA, bO, gB, mC, gC, c8, gD, gE, bn, mD, mE, mF, mG int32
	var c9, gF, gG, gH, mH, mI, mJ, bP, gI, da, gJ, db, gK, gL, bo, bp int32
	var gM, gN, z, gO, gP, mK, dc, ab, bq, gQ, mL, mM, gR, gS, gT, gU int32
	var gV, f, e, gW, gX, mN, mO, mP, mQ, gY, gZ, g0, g1, g2, mR, mS int32
	var ac, mT, g3, mU, g4, mV, mW, F, g5, g6, g7, mX, aH, g8, mY, mZ int32
	var ad, g9, ha, hb, m0, m1, hc, m2, m3, m4, m5, m6, m7, dd, de, hd int32
	var he, hf, hg, df, br, hh, hi, bs, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, m8, hs, ap, ht, m9, dg, na, bt, hu, hv, nb, nc, nd, hw, aq int32
	var hx, hy, hz, hA, hB, t, hC, ne, hD, ae, hE, hF, hG, nf, ng, nh int32
	var ni, nj, nk, nl, nm, hH, hI, hJ, hK, hL, nn, hM, hN, hO, no, np int32
	var nq, nr, ns, nt, nu, nv, hP, hQ, nw, hR, nx, hS, hT, ny, nz, hU int32
	var bQ, hV, nA, nB, hW, nC, nD, hX, bR, nE, hY, nF, hZ, nG, nH, v int32
	var n, w, h0, nI, dh, nJ, bu, h1, h2, nK, nL, nM, h3, P, nN, nO int32
	var di, dj, h4, h5, h6, h7, bv, h8, aI, h9, o, ia, ib, ic, id, ie int32
	var nP, nQ, ig, ih, bS, ii, nR, ij, dk, ik, il, bw, nS, nT, nU, nV int32
	var im, in, io, nW, nX, nY, bT, ip, dl, iq, dm, ir, is, bx, by, it int32
	var iu, A, iv, iw, nZ, dn, ar, bz, ix, n0, n1, iy, iz, iA, iB, iC int32
	var B, u, iD, iE, iF, iG, n2, as, iH, n3, iI, iJ, iK, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, iL, iM, oc, od, iN, bU, iO, oe, of, og, oh int32
	var iP, bV, iQ, iR, bW, iS, iT, bX, bY, bZ, b0, b1, iU, iV, iW, oi int32
	var iX, iY, oj, ok, ol, af, ag, ah, ai, aj, iZ, b2, b3, b4, Q, R int32
	var S, T, i0, i1, i2, i3, i4, om, i5, i6, on, oo, op, b5, b6, b7 int32
	var b8, b9, i7, i8, i9, ja, jb, oq, or, jc, jd, os, ot, ou, ov, ca int32
	var cb, cc, cd, ce, je, jf, h, i, j, k, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, aJ int32
	var cf, cg, ch, ci, cj, ck, cl, jB, jC, at, au, av, aw, ax, ay, az int32
	var jD, jE, jF, jG, jH, jI, aK, aL, aM, aN, aO, aP, aQ, jJ, jK, bA int32
	var bB, bC, bD, bE, bF, aR, aS, aT, aU, aV, aW, jL, jM, aX, aY, aZ int32
	var a0, a1, G, H, I, J, K, jN, jO, cm, cn, co, cp, jP, jQ, jR int32
	var jS, do, dp, bG, bH, jT, jU, jV, jW, jX, jY, cq, cr, jZ, j0, aA int32
	var cs, j1, j2, j3, bI int32
	var ow int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, kf, kJ, lf, lk, lM, mq, mG, mJ, m5, nj, ns, nV, nY, n8, ol
	_, _ = op, ou
	dq = 0
	j4 = m.G0
	b = j4 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	j5 = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ow
	if l3 == dq {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct < 0 {
		goto e
	}
	if ct == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL + 44630
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL + 106951
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bL+106331, b+256)
	a = m.M
e:
	j3 = m.G1
	Fn780(m, j3+44603, 1806, j3+2244)
	a = m.M
	bI = 0
j:
	m.G0 = b + 320
	return bI
k:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cs == 0 {
		bI = aA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j1 {
		bI = aA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2
	if j2 != 0 {
		bI = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bI = aA
	goto j
Q:
	jZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jZ {
		aA = cr
		goto k
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j0
	if j0 != 0 {
		aA = cr
		goto k
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aA = cr
	goto k
R:
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jT {
		goto S
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jU
	if jU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bG == 0 {
		goto C
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jV {
		goto C
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jW
	if jW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bH == 0 {
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jX {
		goto D
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jY
	if jY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if do == 0 {
		aA = dp
		goto k
	}
	cq = do
	cr = dp
	goto Q
T:
	do = jQ
	dp = 0
	bG = jR
	bH = jS
	goto R
l:
	jP = m.G1
	Fn780(m, jP+44603, cp, jP+2244)
	a = m.M
	jQ = cm
	jR = cn
	jS = co
	goto T
c:
	jN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jN {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jO
	if jO != 0 {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cm = G
	cn = I
	co = J
	cp = K
	goto l
g:
	if aY == 0 {
		cm = aX
		cn = aZ
		co = a0
		cp = a1
		goto l
	}
	G = aX
	H = aY
	I = aZ
	J = a0
	K = a1
	goto c
m:
	jL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jL {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM
	if jM != 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aX = aR
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	goto g
n:
	if bD == 0 {
		aX = bA
		aY = bB
		aZ = bC
		a0 = bE
		a1 = bF
		goto g
	}
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	aW = bF
	goto m
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jJ {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jK
	if jK != 0 {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bA = aK
	bB = aL
	bC = aM
	bD = aN
	bE = aO
	bF = aQ
	goto n
U:
	jI = 0
	aK = jD
	aL = jE
	aM = jF
	aN = jI
	aO = jI
	aP = jG
	aQ = jH
	goto o
f:
	if ay == 0 {
		bA = at
		bB = au
		bC = av
		bD = aw
		bE = ax
		bF = az
		goto n
	}
	aK = at
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
	aQ = az
	goto o
p:
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	at = ci
	au = cf
	av = cg
	aw = ch
	ax = cl
	ay = ck
	az = cj
	goto f
W:
	jA = 0
	aJ = ju
	cf = jA
	cg = jv
	ch = jA
	ci = jw
	cj = jx
	ck = jy
	cl = jz
	goto p
X:
	ju = jq
	jv = jr
	jw = jp
	jx = js
	jy = 0
	jz = jt
	goto W
Y:
	jp = d
	jq = al
	jr = jo
	js = 1816
	jt = 0
	goto X
Z:
	aJ = jh
	cf = ji
	cg = jj
	ch = 0
	ci = jk
	cj = jl
	ck = jm
	cl = jn
	goto p
a:
	jg = m.G1
	Fn780(m, jg+44603, i, jg+2244)
	a = m.M
	jQ = h
	jR = j
	jS = k
	goto T
aa:
	if dP != 0 {
		goto by
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[9])))
	ku = m.G5
	U = Fn769(m, kt)
	a = m.M
	if U != 0 {
		goto bz
	}
	h = d
	i = 1814
	j = ku
	k = 0
	goto a
E:
	dO = m.G1
	Fn780(m, dO+44603, 1810, dO+2244)
	a = m.M
	cq = d
	cr = 0
	goto Q
F:
	kj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kk = m.G32
	if kj == kk {
		goto bA
	}
	aB = 0
	a3 = L
	dE = b + 316
	dF = -2147483648
bB:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aB
	l = Fn772(m, a3, dE, dF)
	a = m.M
	if aB == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	if l == 0 {
		goto E
	}
	kl = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < dL {
		goto bC
	}
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(km))) = dL + 1
bC:
	kn = m.G26
	if d == kn {
		goto ac
	}
	ko = m.G14
	if d == ko {
		goto ac
	}
	kp = m.G5
	if d != kp {
		goto bD
	}
ac:
	kq = m.G26
	dP = base.B2i32(d == kq)
	goto aa
bE:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bF
	}
	kg = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, dy, kh)
	a = m.M
	if ki == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dz = Fn783(m, cw)
	a = m.M
	if dz == 0 {
		goto E
	}
	L = dz
	goto F
bG:
	if ak == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bH:
	du = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	cw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[12])))
	kc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cw, kc)
	a = m.M
	if a2 == 0 {
		goto bE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		L = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dv + 1
	L = a2
	goto F
O:
	if l2 != 1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bK
	d = bK
	goto H
P:
	cv = 0
	j6 = m.G1
	j7 = Fn927(m, l3, l1+l2<<2, b+312, cv, b+308, l2, ct, j6+44630, cv)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if j7 < cv {
		goto bG
	}
	if l2 != 0 {
		d = ak
		goto H
	}
	if ak != 0 {
		d = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+304))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bJ + 44630
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bJ + 106951
	j8 = m.G16
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, bJ+106331, b+288)
	a = m.M
	goto e
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cu
	goto P
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dA + 1
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	aB = cy
	a3 = cx
	dE = b + 312
	dF = 1
	goto bB
bD:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	kr = m.G5
	if dM <= dN {
		dP = dN
		goto aa
	}
	h = d
	i = 1813
	j = kr
	k = dM
	goto a
ae:
	h = d
	i = 1817
	j = jf
	k = 0
	goto a
q:
	je = 0
	at = ca
	au = je
	av = cb
	aw = je
	ax = cc
	ay = ce
	az = cd
	goto f
af:
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i8 {
		goto ag
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i9
	if i9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ja = 1817
	jb = 0
	oq = m.G5
	or = Fn1035(m)
	a = m.M
	if or != 0 {
		ca = d
		cb = oq
		cc = jb
		cd = ja
		ce = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i7
	jc = m.G1
	if W != 0 {
		goto bM
	}
	jd = 29040
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jc + jd
	os = m.G34
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jc+55460, b+240)
	a = m.M
	ov = m.G5
	ca = d
	cb = ov
	cc = jb
	cd = ja
	ce = W
	goto q
ah:
	G = g
	H = an
	I = c
	J = 0
	K = 1822
	goto c
I:
	h = g
	i = 1825
	j = c
	k = 0
	goto a
r:
	aR = b5
	aS = 0
	aT = b6
	aU = b7
	aV = b8
	aW = b9
	goto m
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	i3 = 1825
	i4 = 0
	om = Fn1035(m)
	a = m.M
	if om != 0 {
		ca = g
		cb = c
		cc = i4
		cd = i3
		ce = ab
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i0
	i5 = m.G1
	if ab != 0 {
		goto bO
	}
	i6 = 29040
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i5 + i6
	on = m.G34
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, i5+55460, b+192)
	a = m.M
	ca = g
	cb = c
	cc = i4
	cd = i3
	ce = ab
	goto q
b:
	h = Q
	i = R
	j = S
	k = T
	goto a
s:
	aR = f
	aS = b2
	aT = c
	aU = b3
	aV = e
	aW = b4
	goto m
ak:
	b2 = 0
	b3 = ap
	b4 = 1830
	goto s
al:
	Q = f
	R = 1835
	S = iZ
	T = e
	goto b
J:
	Q = v
	R = 1836
	S = n
	T = w
	goto b
d:
	G = af
	H = ag
	I = ah
	J = aj
	K = ai
	goto c
am:
	iV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iV {
		goto an
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iW
	if iW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	oi = Fn1035(m)
	a = m.M
	if oi != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iU
	iX = m.G1
	if ar != 0 {
		goto bR
	}
	iY = 29040
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iX + iY
	oj = m.G34
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, iX+55460, b+80)
	a = m.M
bQ:
	at = v
	au = 0
	av = n
	aw = 0
	ax = w
	ay = ar
	az = 1836
	goto f
ao:
	h = B
	i = 1839
	j = n
	k = u
	goto a
t:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	h = bX
	i = bY
	j = bZ
	k = b0
	goto a
by:
	cE = 0
	kP = m.G5
	al = Fn948(m, d, cE, cE)
	a = m.M
	if al != 0 {
		goto bT
	}
	h = d
	i = 1816
	j = kP
	k = cE
	goto a
bz:
	kv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[10])))
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if dR == 0 {
		goto bU
	}
	kx = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, U, dQ)
	a = m.M
	C = kx
bV:
	kz = m.G5
	if C != 0 {
		goto bW
	}
	jD = d
	jE = 0
	jF = kz
	jG = U
	jH = 1814
	goto U
bU:
	ky = m.Env.PyObject_GetAttr(m, U, dQ)
	a = m.M
	C = ky
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	kA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[13])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	dV = 0
	V = m.Env.PyObject_VectorcallMethod(m, kC, b+312, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	kD = m.G5
	if V == 0 {
		G = d
		H = C
		I = kD
		J = dV
		K = 1815
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kE = m.G33
	if dY == kE {
		goto bY
	}
	kF = m.G5
	if V != kF {
		dZ = m.G1
		kG = *(*int32)(unsafe.Add(a, uint32(dY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = dZ + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kG
		kH = m.G16
		kI = *(*int32)(unsafe.Add(a, uint32(kH)))
		kJ = m.Env.PyErr_Format(m, kI, dZ+28805, b)
		a = m.M
		d0 = 0
		kK = m.G5
		at = d
		au = C
		av = kK
		aw = d0
		ax = d0
		ay = V
		az = 1815
		goto f
	}
bY:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G32
	if kL == kM {
		goto bZ
	}
	cB = 0
	a4 = C
	d5 = b + 316
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = V
	a5 = Fn772(m, a4, d5, d6)
	a = m.M
	Fn746(m, cB)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto ar
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
as:
	eb = 1814
	kN = m.G5
	cC = 0
	if a5 == cC {
		h = d
		i = eb
		j = kN
		k = cC
		goto a
	}
	ec = 0
	Fn815(m, a5, ec, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a5)))
	kO = m.G5
	if 1073741823 < ed {
		h = d
		i = eb
		j = kO
		k = cC
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ee
	ef = 1814
	cD = 0
	eg = m.G5
	if ee == cD {
		bX = d
		bY = ef
		bZ = eg
		b0 = cD
		b1 = a5
		goto t
	}
	h = d
	i = ef
	j = eg
	k = cD
	goto a
bZ:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
b2:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	cB = cA
	a4 = cz
	d5 = b + 312
	d6 = 2
	goto b0
bT:
	eh = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	cF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	kR = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cF, kR)
	a = m.M
	if a6 == 0 {
		goto b3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		am = a6
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ei + 1
	am = a6
au:
	el = 0
	em = m.Env.PySequence_Contains(m, am, al)
	a = m.M
	kX = m.G5
	if el <= em {
		goto b4
	}
	jh = al
	ji = am
	jj = kX
	jk = d
	jl = 1816
	jm = 0
	jn = el
	goto Z
b3:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto b5
	}
	kS = m.G20
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, ej, kT)
	a = m.M
	if kV == 0 {
		jo = kU
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kW = m.G5
	ek = Fn783(m, cF)
	a = m.M
	if ek == 0 {
		jo = kW
		goto Y
	}
	am = ek
	goto au
b4:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	kY = m.G5
	if em != 1 {
		g = d
		c = kY
		goto ax
	}
	er = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	cG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[7])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cG, k0)
	a = m.M
	if a7 == 0 {
		goto b6
	}
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		N = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
	N = a7
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k7 = m.G32
	if k6 == k7 {
		goto b7
	}
	a8 = N
	ez = b + 316
	aD = 0
	eA = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aD
	p = Fn772(m, a8, ez, eA)
	a = m.M
	if aD == 0 {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	eF = 0
	k8 = m.G5
	if p != 0 {
		goto b9
	}
	h = d
	i = 1817
	j = k8
	k = eF
	goto a
h:
	h0 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	dh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[15])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dh, nJ)
	a = m.M
	if bu == 0 {
		goto ca
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		P = bu
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1 + 1
	P = bu
aA:
	nN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nO = m.G32
	if nN == nO {
		goto cb
	}
	bv = P
	h8 = b + 316
	aI = 0
	h9 = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	o = Fn772(m, bv, h8, h9)
	a = m.M
	if aI == 0 {
		goto L
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ia {
		goto L
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	if ib != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		goto aB
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = id
	if id != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if o == 0 {
		goto J
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nP = m.G13
	if ie == nP {
		goto cd
	}
	nQ = m.G11
	if ie != nQ {
		goto ce
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ig != 2 {
		bw = ig
		goto aC
	}
	ih = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ii {
		ij = ih
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii + 1
	nR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ij = nR
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ik <= 1073741823 {
		dm = dk
		ir = ik
		is = bS
		goto aD
	}
	bx = dk
	by = bS
aE:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		B = bx
		u = by
		goto u
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu == 0 {
		iA = bx
		iB = o
		iC = by
		goto aF
	}
	B = bx
	u = by
u:
	if w == 0 {
		goto M
	}
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iD {
		goto M
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iE
	if iE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto aG
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	n2 = m.G5
	if n == n2 {
		goto v
	}
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as != 0 {
		goto cg
	}
	h = B
	i = 1838
	j = n
	k = u
	goto a
aH:
	if g2 != 0 {
		goto ch
	}
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	ac = Fn769(m, mS)
	a = m.M
	if ac != 0 {
		goto ci
	}
	Q = f
	R = 1827
	S = c
	T = e
	goto b
cj:
	gZ = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gZ
	g0 = 1819
	g1 = 0
	if gZ != 0 {
		h = r
		i = g0
		j = x
		k = g1
		goto a
	}
	bX = r
	bY = g0
	bZ = x
	b0 = g1
	b1 = be
	goto t
ck:
	fz = 0
	lP = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[16])))
	if s == fA {
		bh = fz
		goto w
	}
	lQ = m.G5
	if s != lQ {
		goto cl
	}
	bh = 1
w:
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aI
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if bh != 0 {
		goto cm
	}
	v = g
	n = c
	w = 0
	goto h
cn:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[9])))
	X = Fn769(m, lz)
	a = m.M
	if X != 0 {
		goto co
	}
	cU = 1819
	cV = eF
aJ:
	h = r
	i = cU
	j = x
	k = cV
	goto a
ax:
	cO = 0
	s = Fn948(m, g, cO, cO)
	a = m.M
	if s != 0 {
		goto ck
	}
	h = g
	i = 1821
	j = c
	k = cO
	goto a
b6:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cp
	}
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.G5
	k4 = m.Env.PyErr_GivenExceptionMatches(m, et, k2)
	a = m.M
	if k4 == 0 {
		jf = k3
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	k5 = m.G5
	eu = Fn783(m, cG)
	a = m.M
	if eu == 0 {
		jf = k5
		goto ae
	}
	N = eu
	goto ay
b7:
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ev {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ev + 1
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ew {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ew + 1
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aK
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	a8 = cH
	ez = b + 312
	aD = cI
	eA = 2
	goto b8
b9:
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k9 = m.G13
	if eG == k9 {
		goto cs
	}
	la = m.G11
	if eG != la {
		goto ct
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eH != 2 {
		a9 = eH
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eJ {
		eK = eI
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eJ + 1
	lb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eK = lb
cu:
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if eL <= 1073741823 {
		cM = cJ
		eS = eL
		eT = bM
		goto aM
	}
	ba = cJ
	bb = bM
aN:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		r = ba
		x = bb
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV == 0 {
		e2 = ba
		e3 = p
		e4 = bb
		goto aO
	}
	r = ba
	x = bb
x:
	lr = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < e5 {
		goto aP
	}
	ls = m.G5
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = e6
	if e6 != 0 {
		goto aP
	}
	lt = m.G5
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
aP:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	lu = m.G26
	if r == lu {
		goto aR
	}
	lv = m.G14
	if r == lv {
		goto aR
	}
	lw = m.G5
	if r != lw {
		goto cv
	}
aR:
	lx = m.G26
	fa = base.B2i32(r == lx)
cw:
	if fa == 0 {
		goto cn
	}
	g = r
	c = x
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	r = e2
	x = e4
	goto x
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ln = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	W = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if W != 0 {
		goto cy
	}
	i7 = 0
	goto af
aT:
	G = d
	H = p
	I = eW
	J = 0
	K = 1817
	goto c
ct:
	lm = m.G5
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y != 0 {
		goto cx
	}
	eW = lm
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eS + 1
	ba = cM
	bb = eT
	goto aN
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eQ + 1
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= eR {
		ba = cL
		bb = bN
		goto aN
	}
	cM = cL
	eS = eR
	eT = bN
	goto aM
aL:
	if a9 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	lc = m.G1
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, lc+106415, b+208)
	a = m.M
	lg = m.G5
	eW = lg
	goto aT
cs:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eM == 2 {
		goto cz
	}
	a9 = eM
	goto aL
cB:
	cK = 0
	lh = m.G5
	eN = 1817
	if a9 < cK {
		G = d
		H = p
		I = lh
		J = cK
		K = eN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	eO = m.G1
	if a9 == 1 {
		goto cC
	}
	eP = 29040
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eO + eP
	li = m.G34
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, eO+55460, b+224)
	a = m.M
	ll = m.G5
	G = d
	H = p
	I = ll
	J = cK
	K = eN
	goto c
cC:
	eP = 106951
	goto cD
cy:
	bc = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		i7 = 1
		goto af
	}
	eZ = 0
	lo = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	lp = Fn1038(m, lo, 2)
	a = m.M
	lq = m.G5
	if !(eZ <= lp) {
		aJ = bc
		cf = 0
		cg = lq
		ch = y
		ci = d
		cj = 1817
		ck = W
		cl = eZ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		r = bc
		x = W
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		r = bc
		x = W
		goto x
	}
	e2 = bc
	e3 = y
	e4 = W
	goto aO
cv:
	e9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= e9 {
		fa = e9
		goto cw
	}
	h = r
	i = 1818
	j = x
	k = 0
	goto a
co:
	lA = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[10])))
	lB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fc == 0 {
		goto cE
	}
	lC = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, X, fb)
	a = m.M
	D = lC
cF:
	if D != 0 {
		goto cG
	}
	cP = 0
	aK = r
	aL = cP
	aM = x
	aN = cP
	aO = cP
	aP = X
	aQ = 1819
	goto o
cE:
	lD = m.Env.PyObject_GetAttr(m, X, fb)
	a = m.M
	D = lD
	goto cF
cG:
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	lE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[13])))
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = x
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aE
	fg = 0
	Y = m.Env.PyObject_VectorcallMethod(m, lG, b+312, int32(-2147483646), fg)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fh {
		goto aV
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fi
	if fi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	if Y == 0 {
		b5 = r
		b6 = x
		b7 = D
		b8 = fg
		b9 = 1820
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lH = m.G33
	if fj == lH {
		goto cI
	}
	lI = m.G5
	if Y != lI {
		fk = m.G1
		lJ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ
		lK = m.G16
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, fk+28805, b+16)
		a = m.M
		fl = 0
		at = r
		au = fl
		av = x
		aw = D
		ax = fl
		ay = Y
		az = 1820
		goto f
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lO = m.G32
	if lN == lO {
		goto cJ
	}
	fq = b + 316
	cS = 0
	fr = -2147483647
	bd = D
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	be = Fn772(m, bd, fq, fr)
	a = m.M
	Fn746(m, cS)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto aX
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	fw = 1819
	cT = 0
	if be == cT {
		cU = fw
		cV = cT
		goto aJ
	}
	fx = 0
	Fn815(m, be, fx, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if fy <= 1073741823 {
		goto cj
	}
	cU = fw
	cV = cT
	goto aJ
cJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	fq = b + 312
	cS = cR
	fr = 2
	bd = cQ
	goto cK
cl:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G33
	if lR != lS {
		goto cN
	}
	lT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lT != 1 {
		goto cO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cW = bf & 32
	fB = int32(uint32(bf)>>2) & 7
	if fB == 1 {
		goto cP
	}
	if fB != 2 {
		goto cQ
	}
	if cW == 0 {
		goto cR
	}
	if bf&64 != 0 {
		goto cS
	}
	fC = 28
cT:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(s+fC))))
	bg = lU
y:
	if bg == 60 {
		bh = fz
		goto w
	}
cO:
	bh = 1
	goto w
cN:
	fG = 0
	l6 = m.Env.PyObject_RichCompare(m, s, fA, int32(3))
	a = m.M
	fH = Fn963(m, l6)
	a = m.M
	if fH < fG {
		aX = g
		aY = s
		aZ = c
		a0 = fG
		a1 = 1821
		goto g
	}
	bh = fH
	goto w
cQ:
	if cW == 0 {
		goto cU
	}
	if bf&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	fF = s + fE
cX:
	l5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	bg = l5
	goto y
cR:
	lY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	bg = lZ
	goto y
cP:
	if cW == 0 {
		goto cY
	}
	if bf&64 != 0 {
		goto cZ
	}
	fD = 28
c0:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(s+fD))))
	bg = lV
	goto y
cS:
	fC = 20
	goto cT
cY:
	lW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	bg = lX
	goto y
cZ:
	fD = 20
	goto c0
cU:
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fF = l4
	goto cX
cV:
	fE = 20
	goto cW
cm:
	cX = 0
	an = Fn948(m, g, cX, cX)
	a = m.M
	if an == 0 {
		h = g
		i = 1822
		j = c
		k = cX
		goto a
	}
	fK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	cY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[17])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, cY, l8)
	a = m.M
	if bi == 0 {
		goto c1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fL {
		ao = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL + 1
	ao = bi
aZ:
	fO = 0
	fP = m.Env.PySequence_Contains(m, ao, an)
	a = m.M
	if fO <= fP {
		goto c2
	}
	aR = g
	aS = an
	aT = c
	aU = ao
	aV = fO
	aW = 1822
	goto m
c1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c3
	}
	l9 = m.G20
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, fM, ma)
	a = m.M
	if mb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fN = Fn783(m, cY)
	a = m.M
	if fN == 0 {
		goto ah
	}
	ao = fN
	goto aZ
c2:
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto a0
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	if fP != 1 {
		goto c4
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[9])))
	Z = Fn769(m, md)
	a = m.M
	if Z != 0 {
		goto c5
	}
	h = g
	i = 1823
	j = c
	k = 0
	goto a
c4:
	gj = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[18])))
	mu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mt, c5, mu)
	a = m.M
	if bl == 0 {
		goto c6
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		O = bl
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gk + 1
	O = bl
a2:
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mz = m.G32
	if my == mz {
		goto c7
	}
	aG = 0
	bm = O
	gs = b + 316
	gt = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aG
	q = Fn772(m, bm, gs, gt)
	a = m.M
	if aG == 0 {
		goto N
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gu {
		goto N
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gv
	if gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a3:
	if q == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G13
	if gy == mA {
		goto c9
	}
	mB = m.G11
	if gy != mB {
		goto da
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gz != 2 {
		bn = gz
		goto a4
	}
	gA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gB {
		gC = gA
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gB + 1
	mC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gC = mC
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gD <= 1073741823 {
		db = c8
		gK = gD
		gL = bO
		goto a5
	}
	bo = c8
	bp = bO
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		f = bo
		e = bp
		goto z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN == 0 {
		gT = bo
		gU = q
		gV = bp
		goto a7
	}
	f = bo
	e = bp
z:
	gW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	mN = m.G26
	if f == mN {
		goto a9
	}
	mO = m.G14
	if f == mO {
		goto a9
	}
	mP = m.G5
	if f != mP {
		goto dc
	}
a9:
	mQ = m.G26
	g2 = base.B2i32(f == mQ)
	goto aH
c5:
	me = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[10])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if fV == 0 {
		goto dd
	}
	mg = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Z, fU)
	a = m.M
	E = mg
de:
	if E != 0 {
		goto df
	}
	jD = g
	jE = 0
	jF = c
	jG = Z
	jH = 1823
	goto U
dd:
	mh = m.Env.PyObject_GetAttr(m, Z, fU)
	a = m.M
	E = mh
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fW {
		goto ba
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fX
	if fX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	mi = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[13])))
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
	cZ = 0
	aa = m.Env.PyObject_VectorcallMethod(m, mk, b+312, int32(-2147483646), cZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fZ {
		goto bb
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f0
	if f0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	f1 = 1824
	if aa == 0 {
		jp = g
		jq = E
		jr = c
		js = f1
		jt = cZ
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ml = m.G33
	if f2 == ml {
		goto dh
	}
	mm = m.G5
	if aa != mm {
		f3 = m.G1
		mn = *(*int32)(unsafe.Add(a, uint32(f2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f3 + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
		mo = m.G16
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, f3+28805, b+96)
		a = m.M
		ju = E
		jv = c
		jw = g
		jx = f1
		jy = aa
		jz = cZ
		goto W
	}
dh:
	mr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ms = m.G32
	if mr == ms {
		goto di
	}
	bj = E
	c2 = 0
	f8 = b + 316
	f9 = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aa
	bk = Fn772(m, bj, f8, f9)
	a = m.M
	Fn746(m, c2)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ga {
		goto bc
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gb
	if gb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bd:
	ge = 1823
	c3 = 0
	if bk == c3 {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gf = 0
	Fn815(m, bk, gf, gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	gi = 1823
	c4 = 0
	if gh == c4 {
		bX = g
		bY = gi
		bZ = c
		b0 = c4
		b1 = bk
		goto t
	}
	h = g
	i = gi
	j = c
	k = c4
	goto a
di:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = f4 + 1
dk:
	f5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f5 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f5 + 1
dl:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto be
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	bj = c0
	c2 = c1
	f8 = b + 312
	f9 = 2
	goto dj
c6:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto dm
	}
	mv = m.G20
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gl, mw)
	a = m.M
	if mx == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gm = Fn783(m, c5)
	a = m.M
	if gm == 0 {
		goto I
	}
	O = gm
	goto a2
c7:
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gn {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gn + 1
dn:
	gp = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gp {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gp + 1
do:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bf:
	aG = c7
	bm = c6
	gs = b + 312
	gt = 2
	goto c8
a7:
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	f = gT
	e = gV
	goto z
dp:
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	ab = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ab != 0 {
		goto dq
	}
	i0 = 0
	goto ai
bh:
	b5 = g
	b6 = c
	b7 = q
	b8 = 0
	b9 = 1825
	goto r
da:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto dp
	}
	goto bh
a5:
	*(*int32)(unsafe.Add(a, uint32(db))) = gK + 1
	bo = db
	bp = gL
	goto a6
dr:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gI {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gI + 1
ds:
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= gJ {
		bo = da
		bp = bP
		goto a6
	}
	db = da
	gK = gJ
	gL = bP
	goto a5
a4:
	if bn < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	mD = m.G1
	mE = m.G34
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+106415, b+160)
	a = m.M
	goto bh
c9:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gE == 2 {
		goto dr
	}
	bn = gE
	goto a4
dt:
	c9 = 0
	gF = 1825
	if bn < c9 {
		b5 = g
		b6 = c
		b7 = q
		b8 = c9
		b9 = gF
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	gG = m.G1
	if bn == 1 {
		goto du
	}
	gH = 29040
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG + gH
	mH = m.G34
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gG+55460, b+176)
	a = m.M
	b5 = g
	b6 = c
	b7 = q
	b8 = c9
	b9 = gF
	goto r
du:
	gH = 106951
	goto dv
dq:
	bq = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bq == 0 {
		i0 = 1
		goto ai
	}
	gQ = 0
	mL = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	mM = Fn1038(m, mL, 2)
	a = m.M
	if !(gQ <= mM) {
		jh = bq
		ji = z
		jj = c
		jk = g
		jl = 1825
		jm = ab
		jn = gQ
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		f = bq
		e = ab
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		f = bq
		e = ab
		goto z
	}
	gT = bq
	gU = z
	gV = ab
	goto a7
dc:
	gY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gY {
		g2 = gY
		goto aH
	}
	Q = f
	R = 1826
	S = c
	T = e
	goto b
ch:
	m8 = m.G5
	if c == m8 {
		goto A
	}
	hs = 0
	ap = Fn948(m, e, hs, hs)
	a = m.M
	if ap != 0 {
		goto dw
	}
	Q = f
	R = 1830
	S = c
	T = e
	goto b
ci:
	mT = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[10])))
	mU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if g4 == 0 {
		goto dx
	}
	mV = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, ac, g3)
	a = m.M
	F = mV
dy:
	if F != 0 {
		goto dz
	}
	g5 = 0
	aK = f
	aL = g5
	aM = c
	aN = g5
	aO = e
	aP = ac
	aQ = 1827
	goto o
dx:
	mW = m.Env.PyObject_GetAttr(m, ac, g3)
	a = m.M
	F = mW
	goto dy
dz:
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	mX = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[13])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g8 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
	ad = m.Env.PyObject_VectorcallMethod(m, mZ, b+312, int32(-2147483646), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	if ad == 0 {
		af = f
		ag = F
		ah = c
		ai = 1828
		aj = e
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m0 = m.G33
	if hb == m0 {
		goto dB
	}
	m1 = m.G5
	if ad != m1 {
		hc = m.G1
		m2 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = hc + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = m2
		m3 = m.G16
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, hc+28805, b+112)
		a = m.M
		at = f
		au = F
		av = c
		aw = 0
		ax = e
		ay = ad
		az = 1828
		goto f
	}
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m7 = m.G32
	if m6 == m7 {
		goto dC
	}
	df = 0
	br = F
	hh = b + 316
	hi = -2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ad
	bs = Fn772(m, br, hh, hi)
	a = m.M
	Fn746(m, df)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hj {
		goto bk
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hk
	if hk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bk:
	hl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bl:
	hn = 1827
	if bs == 0 {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	ho = 0
	Fn815(m, bs, ho, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hp {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hq
	hr = 1827
	if hq == 0 {
		bX = f
		bY = hr
		bZ = c
		b0 = e
		b1 = bs
		goto t
	}
	h = f
	i = hr
	j = c
	k = e
	goto a
dC:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hd {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hd + 1
dE:
	he = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < he {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = he + 1
dF:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	df = de
	br = dd
	hh = b + 312
	hi = 2
	goto dD
A:
	ny = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G11
	if ny != nz {
		goto dG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU <= bQ {
		goto bn
	}
	if bQ <= hU>>1 {
		goto bn
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hV + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ + 1
	nA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(nA+bQ<<2))) = e
dI:
	nH = m.G5
	v = f
	n = nH
	w = e
	goto h
dw:
	ht = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	dg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[19])))
	na = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, m9, dg, na)
	a = m.M
	if bt == 0 {
		goto dJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aq = bt
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu + 1
	aq = bt
bo:
	hx = m.Env.PyObject_IsInstance(m, ap, aq)
	a = m.M
	if hx != -1 {
		goto dK
	}
	b2 = aq
	b3 = ap
	b4 = 1830
	goto s
dJ:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto dL
	}
	nb = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, hv, nc)
	a = m.M
	if nd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hw = Fn783(m, dg)
	a = m.M
	if hw == 0 {
		goto ak
	}
	aq = hw
	goto bo
dK:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto bp
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	hA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hA {
		goto bq
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hB
	if hB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if hx == 0 {
		goto dM
	}
	if t != 0 {
		goto dN
	}
	Q = f
	R = 1831
	S = c
	T = e
	goto b
i:
	nw = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < hR {
		goto dO
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = hR + 1
dO:
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto A
br:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
dM:
	if t != 0 {
		goto dP
	}
	Q = f
	R = 1833
	S = c
	T = e
	goto b
dN:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hC + 1
dQ:
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(ne))) = c
	hD = 0
	ae = Fn948(m, e, hD, hD)
	a = m.M
	if ae == 0 {
		af = f
		ag = t
		ah = c
		ai = 1831
		aj = e
		goto d
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+56))
	if hF == 0 {
		goto dR
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if hG != 0 {
		goto dS
	}
dR:
	nf = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nf
	ng = m.G1
	nh = m.G16
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+10588, b+144)
	a = m.M
	b2 = t
	b3 = ae
	b4 = 1831
	goto s
dS:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[20])))
	nm = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, nl, t)
	a = m.M
	if !(0 <= nm) {
		b2 = t
		b3 = ae
		b4 = 1831
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hH {
		goto bs
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hI
	if hI != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bs:
	hJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hJ {
		goto i
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hK
	if hK == 0 {
		goto br
	}
	goto i
dP:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(nn))) = c
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	if hN == 0 {
		goto dU
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	if hO != 0 {
		goto dV
	}
dU:
	no = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = no
	np = m.G1
	nq = m.G16
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+10588, b+128)
	a = m.M
	af = f
	ag = t
	ah = c
	ai = 1833
	aj = e
	goto d
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[20])))
	nv = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, e, nu, t)
	a = m.M
	if !(0 <= nv) {
		af = f
		ag = t
		ah = c
		ai = 1833
		aj = e
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto i
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto i
	}
	goto br
dG:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	hX = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nD, b+312, int32(-2147483646), hX)
	a = m.M
	nE = m.G5
	if bR == hX {
		iZ = nE
		goto al
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bR)))
	nF = m.G5
	if 1073741823 < hY {
		v = f
		n = nF
		w = e
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hZ
	nG = m.G5
	if hZ != 0 {
		v = f
		n = nG
		w = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto dI
bn:
	nB = m.Env.PyList_Append(m, l, e)
	a = m.M
	hW = m.G5
	if 0 <= nB {
		v = f
		n = hW
		w = e
		goto h
	}
	iZ = hW
	goto al
ca:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto dW
	}
	nK = m.G20
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, h2, nL)
	a = m.M
	if nM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	h3 = Fn783(m, dh)
	a = m.M
	if h3 == 0 {
		goto J
	}
	P = h3
	goto aA
cb:
	di = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h4 + 1
dX:
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h5 + 1
dY:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	bv = di
	h8 = b + 312
	aI = dj
	h9 = 2
	goto cc
aF:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	B = iA
	u = iC
	goto u
ce:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dZ
	}
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ir + 1
	bx = dm
	by = is
	goto aE
d0:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ip {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip + 1
d1:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= iq {
		bx = dl
		by = bT
		goto aE
	}
	dm = dl
	ir = iq
	is = bT
	goto aD
aC:
	if bw < 3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	nS = m.G1
	nT = m.G34
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+106415, b+48)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
cd:
	il = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if il == 2 {
		goto d0
	}
	bw = il
	goto aC
d2:
	im = 1836
	if bw < 0 {
		af = v
		ag = o
		ah = n
		ai = im
		aj = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	in = m.G1
	if bw == 1 {
		goto d3
	}
	io = 29040
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in + io
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, in+55460, b+64)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = im
	aj = w
	goto d
d3:
	io = 106951
	goto d4
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iv {
		goto bu
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iw
	if iw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ar = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ar == 0 {
		iU = 0
		goto am
	}
	bz = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bz == 0 {
		iU = 1
		goto am
	}
	ix = 0
	n0 = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n1 = Fn1038(m, n0, 2)
	a = m.M
	if !(ix <= n1) {
		aJ = A
		cf = ix
		cg = n
		ch = bz
		ci = v
		cj = 1836
		ck = ar
		cl = w
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		B = bz
		u = ar
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		B = bz
		u = ar
		goto u
	}
	iA = bz
	iB = A
	iC = ar
	goto aF
v:
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	od = m.G11
	if oc != od {
		goto d5
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iN <= bU {
		goto bv
	}
	if bU <= iN>>1 {
		goto bv
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iO {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iO + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU + 1
	oe = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oe+bU<<2))) = u
B:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto d7
	}
	h = B
	i = 1840
	j = n
	k = u
	goto a
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
d8:
	n3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n
	iI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == 0 {
		goto d9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	if iK != 0 {
		goto ea
	}
d9:
	n4 = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n4
	n5 = m.G1
	n6 = m.G16
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, n5+10588, b+32)
	a = m.M
eb:
	G = B
	H = as
	I = n
	J = u
	K = 1838
	goto c
ec:
	iL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto v
ea:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[20])))
	ob = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, u, oa, as)
	a = m.M
	if 0 <= ob {
		goto ec
	}
	goto eb
d5:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	iP = 0
	bV = m.Env.PyObject_VectorcallMethod(m, oh, b+312, int32(-2147483646), iP)
	a = m.M
	if bV == iP {
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iQ {
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iR
	if iR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto B
bv:
	of = m.Env.PyList_Append(m, l, u)
	a = m.M
	if 0 <= of {
		goto B
	}
	goto ao
d7:
	iS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iS + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = l
	iT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iT {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iT + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = B
	do = B
	dp = bW
	bG = n
	bH = u
	goto R
bR:
	iY = 106951
	goto bS
bO:
	i6 = 106951
	goto bP
bM:
	jd = 106951
	goto bN
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k3, b, eq, k4, er, c7, c8, es, c9, et, k5, k6, eu, b8, ev, da int32
	var k7, b9, k8, k9, la, ca, ew, ex, cb, ey, db, dc, ez, cc, eA, i int32
	var d, eB, aj, ak, lb, dd, al, lc, eC, de, aG, ld, eD, eE, eF, le int32
	var lf, lg, cd, eG, eH, eI, eJ, df, eK, lh, aH, J, K, li, lj, eL int32
	var eM, lk, ll, ce, eN, eO, eP, eQ, eR, lm, eS, ln, lo, dg, lp, lq int32
	var eT, lr, eU, ls, lt, lu, lv, a7, eV, eW, eX, eY, u, eZ, e0, e1 int32
	var e2, e3, e4, e5, cf, lw, lx, j, e6, e7, e8, e9, fa, ly, dh, lz int32
	var a8, fb, fc, lA, lB, lC, fd, am, fe, ff, fg, fh, fi, lD, di, lE int32
	var a9, fj, fk, lF, lG, lH, fl, G, fm, fn, fo, fp, lI, lJ, lK, lL int32
	var aI, fq, fr, fs, ft, dj, an, lM, dk, ao, lN, fu, dl, fv, dm, fw int32
	var lO, ap, v, w, fx, lP, dn, lQ, ba, fy, fz, lR, lS, lT, fA, H int32
	var lU, fB, lV, fC, lW, lX, L, cg, fD, lY, lZ, do, dp, fE, fF, fG int32
	var fH, bb, fI, aJ, fJ, N, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var I, ch, fQ, fR, l8, dq, l9, bc, fS, fT, ma, mb, mc, fU, O, md int32
	var fV, me, fW, mf, mg, P, fX, fY, fZ, mh, mi, dr, ds, f0, f1, f2 int32
	var f3, f4, aK, bd, f5, be, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, bf, mj, ci, cj, aq, X, mk, gl, ml, mm, mn int32
	var mo, mp, dt, gm, du, gn, mq, gp, dv, gq, mr, ms, dw, gr, mt, ck int32
	var gs, cl, gt, gu, gv, cm, gw, gx, gy, gz, gA, gB, gC, gD, dx, dy int32
	var dz, c, e, mu, gE, mv, gF, mw, mx, gG, dA, gH, my, dB, mz, bg int32
	var gI, gJ, mA, mB, mC, gK, Q, mD, gL, mE, gM, mF, mG, x, gN, gO int32
	var gP, mH, gQ, mI, gR, mJ, mK, R, gS, mL, dC, mM, bh, gT, gU, mN int32
	var mO, mP, gV, bi, gW, mQ, dD, mR, bj, gX, gY, mS, mT, mU, gZ, cn int32
	var Y, mV, g0, mW, mX, mY, mZ, dE, dF, g1, g2, g3, g4, bk, g5, aL int32
	var g6, k, g7, g8, g9, ha, hb, hc, hd, he, hf, m0, m1, hg, hh, co int32
	var hi, m2, dG, cp, hj, m3, hk, dH, hl, hm, bl, m4, m5, m6, m7, dI int32
	var hn, ho, hp, m8, m9, na, cq, hq, cr, hr, dJ, hs, dK, ht, hu, hv int32
	var bm, bn, bo, hw, hx, y, hy, hz, nb, nc, cs, aM, hA, nd, aN, ne int32
	var bp, hB, nf, ng, hC, hD, hE, hF, hG, hH, hI, t, f, g, nh, ni int32
	var nj, nk, hJ, hK, nl, hL, nm, hM, nn, no, bq, hN, hO, h, np, hP int32
	var nq, hQ, nr, ns, hR, nt, hS, nu, hT, nv, nw, hU, nx, ny, Z, nz int32
	var hV, nA, hW, nB, nC, S, hX, hY, nD, nE, dL, dM, hZ, h0, h1, h2 int32
	var dN, br, h3, h4, ar, h5, h6, nF, h7, nG, h8, nH, nI, h9, ia, ib int32
	var nJ, nK, aa, nL, ic, nM, id, nN, nO, B, ie, ig, nP, ih, nQ, ii int32
	var nR, nS, as, nT, ij, nU, ik, nV, nW, aO, dO, nX, nY, dP, dQ, il int32
	var im, in, io, ip, bs, iq, dR, at, ir, is, it, iu, iv, iw, nZ, ix int32
	var n0, iy, n1, n2, iz, iA, iB, n3, n4, ab, n5, iC, n6, iD, n7, n8 int32
	var C, dS, iE, iF, n9, iG, oa, iH, ob, oc, au, od, iI, oe, iJ, of int32
	var og, aP, iK, oh, oi, dT, dU, iL, iM, iN, iO, bt, iP, dV, iQ, av int32
	var iR, iS, iT, iU, iV, iW, oj, iX, ok, iY, ol, om, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, ct, dW, dX, dY, i7, i8, on, oo, op, oq, or, cu int32
	var dZ, d0, i9, aQ, aR, aS, aT, aU, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, d1, jr, aV, aW, aX, js, cv int32
	var jt, ju, jv, jw, jx, jy, jz, bu, jA, jB, jC, jD, jE, jF, aY, cw int32
	var cx, cy, d2, d3, d4, d5, d6, jG, d7, jH, os, jI, aw, ac, ot, jJ int32
	var ou, ov, ow, ox, oy, d8, jK, jL, d9, oz, jM, ea, jN, oA, oB, eb int32
	var jO, z, jP, jQ, oC, jR, A, jS, D, jT, jU, jV, jW, bv, jX, jY int32
	var jZ, j0, E, T, F, j1, j2, j3, oD, ec, oE, bw, j4, j5, oF, oG int32
	var oH, j6, U, oI, j7, oJ, j8, oK, oL, V, bx, j9, ka, oM, oN, ed int32
	var ee, kb, kc, kd, ke, by, kf, kg, aZ, bz, kh, ki, kj, kk, bA, kl int32
	var km, ef, ad, ae, af, ag, ah, kn, cz, ko, kp, kq, kr, ks, kt, W int32
	var cA, cB, cC, cD, cE, cF, cG, a0, cH, cI, ku, kv, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bB, cJ, a1, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, kw, kx, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ky, kz, bN, bO, bP int32
	var bQ, bR, bS, ax, bT, bU, bV, kA, kB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, kC, kD, ay, az, aA, aB, aC, aD, aE, aF, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, l, n, o, p, q, r, s, kO, b5, a2 int32
	var a3, ai, a4, a5, a6, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, c5 int32
	var kZ, k0, c6, k1, k2, b6, b7 int32
	var oO int64
	_, _, _, _, _, _ = la, ld, lg, m7, na, or
	k3 = m.G0
	b = k3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	eq = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	oO = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oO
	er = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto p
	}
	if c7 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 86808
	ld = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bx
	}
	eD = aG + 7696
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bz
	}
	eE = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bB
	}
	eF = aG + 29040
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, aG+106331, b)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	eI = m.G1
	Fn1541(m, eI+83051, 239, eI+1088)
	a = m.M
	b6 = 0
	b7 = b
i:
	m.G0 = b7 + 128
	return b6
ae:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+87)))
	if lj&16 == 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eL + 1
bE:
	eM = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ce = m.Env.PyObject_VectorcallMethod(m, ll, b+112, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ce != 0 {
		goto bF
	}
	d7 = 246
bG:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	os = m.G56
	jI = 0
	if jH == jI {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(os)))
	if aw == ac {
		goto r
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if jJ&67108864 == 0 {
		goto bH
	}
	ou = Fn1605(m, aw, ac)
	a = m.M
	eb = ou
ag:
	if eb == 0 {
		goto j
	}
r:
	jO = m.G1
	Fn1541(m, jO+83051, d7, jO+1088)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = jP
	if z != 0 {
		goto bI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	oC = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	E = jR
	T = oC
	F = jP
f:
	if T == 0 {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j1 {
		goto s
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j2
	if j2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	j3 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[25])))
	ec = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[26])))
	oE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oD, ec, oE)
	a = m.M
	if bw == 0 {
		goto bJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j4 {
		U = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = j4 + 1
	U = bw
ah:
	oI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[27])))
	oJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if j8 == 0 {
		goto bK
	}
	oK = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, U, j7)
	a = m.M
	V = oK
bL:
	bx = 250
	if V == 0 {
		ad = z
		ae = E
		af = F
		ag = U
		ah = bx
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	oM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oN = m.G32
	if oM == oN {
		goto bM
	}
	by = V
	kf = -2147483647
	kg = aj
	aZ = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bz = Fn1568(m, by, kg, kf)
	a = m.M
	if aZ == 0 {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kh {
		goto t
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ki
	if ki != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	kj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bA = 0
	if bz == bA {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	Fn1590(m, bz)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kl {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = km
	if km != 0 {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ad = z
	ae = E
	af = F
	ag = bA
	ah = bx
d:
	kn = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = aH
	if cz == 0 {
		goto u
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto v
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kr
	if kr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto w
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kt
	if kt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	W = 0
	if af == W {
		eg = i
		eh = ad
		ei = ae
		ej = W
		ek = b
		el = W
		em = W
		en = ag
		eo = W
		ep = ah
		goto bO
	}
	cA = i
	cB = ad
	cC = ae
	cD = W
	cE = W
	cF = W
	cG = W
	a0 = af
	cH = ag
	cI = ah
x:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto ak
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	eg = cA
	eh = cB
	ei = cC
	ej = cE
	ek = b
	el = cD
	em = cG
	en = cH
	eo = cF
	ep = cI
bO:
	bB = 0
	if eh == bB {
		bC = eg
		bD = ei
		bE = ej
		bF = ek
		bG = el
		bH = bB
		bI = em
		bJ = bB
		bK = en
		bL = eo
		bM = ep
		goto y
	}
	cJ = eg
	a1 = eh
	cK = ei
	cL = ej
	cM = ek
	cN = el
	cO = bB
	cP = em
	cQ = bB
	cR = en
	cS = eo
	cT = ep
z:
	kw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kw {
		goto al
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kx
	if kx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
al:
	bC = cJ
	bD = cK
	bE = cL
	bF = cM
	bG = cN
	bH = cO
	bI = cP
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
y:
	if bD == 0 {
		bN = bC
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		ax = bJ
		bT = bK
		bU = bL
		bV = bM
		goto A
	}
	cU = bC
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
bP:
	ky = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ky {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kz
	if kz != 0 {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bN = cU
	bO = cW
	bP = cX
	bQ = cY
	bR = cZ
	bS = c0
	ax = c1
	bT = c2
	bU = c3
	bV = c4
A:
	if ax == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if bT == 0 {
		ay = bN
		az = bO
		aA = bP
		aB = bQ
		aC = bR
		aD = bS
		aE = bU
		aF = bV
		goto C
	}
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
am:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	aE = b3
	aF = b4
C:
	if aC == 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kE {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kF
	if kF != 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kG = ay
	kH = az
	kI = aA
	kJ = aB
	kK = aC
	kL = aD
	kM = aE
	kN = aF
bQ:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	l = kG
	n = kH
	o = kI
	p = kJ
	q = kL
	r = kM
	s = kN
a:
	kO = m.G1
	Fn1541(m, kO+83051, s, kO+1088)
	a = m.M
	b5 = l
	a2 = 0
	a3 = n
	ai = o
	a4 = p
	a5 = q
	a6 = r
an:
	if a4 == 0 {
		goto D
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kP {
		goto D
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kQ
	if kQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto E
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kT {
		goto F
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kU
	if kU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if a5 == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kV {
		goto G
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kW
	if kW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	kX = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kX {
		goto ao
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kY
	if kY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if c5 == 0 {
		goto H
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kZ {
		goto H
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k0
	if k0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	if c6 == 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k1 {
		b6 = a2
		b7 = ai
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k2
	if k2 != 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	b6 = a2
	b7 = ai
	goto i
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bT:
	lh = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	aH = al
	J = df
	K = lh
	goto ae
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bU:
	aj = b + 116
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	dd = lb
bV:
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	if al == 0 {
		goto bW
	}
	lc = m.G5
	if al != lc {
		goto bR
	}
bW:
	eC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if eC != 0 {
		dd = eC
		goto bV
	}
	de = 0
	aH = de
	J = de
	K = de
	goto ae
ab:
	switch l2 + -1 {
	case 0:
		db = 0
		goto ap
	case 1:
		goto bX
	default:
		goto bw
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ew {
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex
	if ex != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto h
ac:
	k5 = m.G1
	k6 = Fn1588(m, l3, l1+l2<<2, b+112, b+104, l2, c7, k5+86808)
	a = m.M
	if k6 < 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu != 0 {
		da = eu
		goto bY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ev {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	da = b8
bY:
	if l2 != 0 {
		i = da
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k7 != 0 {
		i = da
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 106951
	k8 = m.G16
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, b9+106331, b+80)
	a = m.M
	goto p
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	goto ac
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	goto ad
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ez {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ez + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	if db != 0 {
		i = db
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(er)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	i = cc
	goto k
bX:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ey {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ey + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	db = cb
	goto ap
bx:
	eD = aG + 8377
	goto by
bz:
	eE = 1
	goto bA
bB:
	eF = aG + 106951
	goto bC
g:
	if J == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e5 + 1
b5:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	j = m.Env.PyObject_VectorcallMethod(m, lx, b+112, int32(-2147483647), cf)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if j != 0 {
		goto b6
	}
	cw = u
	cx = cf
	cy = 251
L:
	d2 = cw
	d3 = 0
	d4 = b
	d5 = cx
	d6 = cy
ar:
	jG = 0
	l = d2
	n = d3
	o = d4
	p = d5
	q = jG
	r = jG
	s = d6
	goto a
as:
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	u = eX
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eR = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lm
	eS = b + 116
	ln = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[29])))
	lo = m.G33
	dg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	if ln != dg {
		goto b7
	}
	eT = 24
b8:
	lr = m.G33
	eU = *(*int32)(unsafe.Add(a, uint32(lr+eT)))
	if eU == 0 {
		goto at
	}
	ls = m.G33
	lt = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, ls, eS, -2147483646, 0)
	a = m.M
	a7 = lt
b9:
	if a7 != 0 {
		goto ca
	}
	d7 = 248
	goto bG
bF:
	eP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eP {
		u = i
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eQ
	if eQ == 0 {
		eX = i
		eY = ce
		goto as
	}
	u = i
	goto g
at:
	lu = m.G33
	lv = m.Env.PyObject_VectorcallDict(m, lu, eS, int32(-2147483646), int32(0))
	a = m.M
	a7 = lv
	goto b9
b7:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+85)))
	if lp&8 == 0 {
		goto at
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	eT = lq
	goto b8
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(eV <= 1073741823) {
		u = a7
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		u = a7
		goto g
	}
	eX = a7
	eY = i
	goto as
b6:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto au
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	fa = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[25])))
	dh = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[30])))
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dh, lz)
	a = m.M
	if a8 == 0 {
		goto cb
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		am = a8
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fb + 1
	am = a8
av:
	fe = 0
	ff = m.Env.PySequence_Contains(m, am, j)
	a = m.M
	if fe <= ff {
		goto cc
	}
	jA = am
	jB = 255
cd:
	jC = j
	jD = jA
	jE = fe
	jF = jB
ce:
	aY = 0
	cU = jC
	cV = jD
	cW = aY
	cX = b
	cY = jE
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = aY
	c3 = aY
	c4 = jF
	goto bP
aw:
	cw = j
	cx = cf
	cy = 255
	goto L
cb:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cf
	}
	lA = m.G20
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, fc, lB)
	a = m.M
	if lC == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fd = Fn1543(m, dh)
	a = m.M
	if fd == 0 {
		goto aw
	}
	am = fd
	goto av
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto ax
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	if ff != 1 {
		goto cg
	}
	fi = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[25])))
	di = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[30])))
	lE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lD, di, lE)
	a = m.M
	if a9 == 0 {
		goto ch
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		G = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
	G = a9
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if fo == 0 {
		goto az
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto az
	}
	lI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, j)
	a = m.M
	aI = lI
aA:
	if aI != 0 {
		goto ci
	}
	jA = G
	jB = 256
	goto cd
aB:
	cw = j
	cx = 0
	cy = 256
	goto L
e:
	js = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ap
	if cv == 0 {
		goto M
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jt {
		goto M
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ju
	if ju != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if w == 0 {
		goto N
	}
	jv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jv {
		goto N
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	jx = 0
	if v == jx {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bu = 0
	bC = j
	bD = aV
	bE = bu
	bF = b
	bG = aW
	bH = jx
	bI = bu
	bJ = bu
	bK = bu
	bL = bu
	bM = aX
	goto y
aC:
	aV = 0
	aW = I
	aX = jr
	goto e
aD:
	jr = 263
	goto aC
b:
	mu = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[31])))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if gF == 0 {
		goto cj
	}
	mw = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, c)
	a = m.M
	gG = mw
ck:
	dA = 0
	if dA <= gG {
		goto cl
	}
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 264
	goto ar
P:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dx
	e = dy
	goto b
cg:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(an)+92))
	dk = lM
cm:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto cn
	}
	lN = m.G5
	if ao != lN {
		goto co
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if fu != 0 {
		dk = fu
		goto cm
	}
	dl = 0
	ap = dl
	v = dl
	w = dl
cp:
	fx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[25])))
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[32])))
	lQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lP, dn, lQ)
	a = m.M
	if ba == 0 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		H = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy + 1
	H = ba
aE:
	lU = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[33])))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if fC == 0 {
		goto cr
	}
	lW = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, H, fB)
	a = m.M
	L = lW
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if L == 0 {
		goto ct
	}
	if 1073741823 < cg {
		goto aF
	}
	fD = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lZ = m.G32
	if lY == lZ {
		goto cu
	}
	bb = L
	fI = -2147483647
	aJ = 0
	fJ = aj
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	N = Fn1568(m, bb, fJ, fI)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fK {
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL
	if fL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	if N == 0 {
		goto c
	}
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[34])))
	l5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fP == 0 {
		goto cw
	}
	l6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, N, fO)
	a = m.M
	I = l6
cx:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == 0 {
		goto cy
	}
	if 1073741823 < ch {
		goto aH
	}
	fQ = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	fR = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[25])))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[30])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dq, l9)
	a = m.M
	if bc == 0 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fS {
		O = bc
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fS + 1
	O = bc
aI:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[35])))
	me = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto cA
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, O, fV)
	a = m.M
	P = mf
cB:
	fX = 263
	if P == 0 {
		aV = O
		aW = I
		aX = fX
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mi = m.G32
	if mh == mi {
		goto cC
	}
	f4 = -2147483646
	aK = 0
	bd = P
	f5 = aj
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	be = Fn1568(m, bd, f5, f4)
	a = m.M
	if aK == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if be == 0 {
		jr = fX
		goto aC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if w == 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if v == 0 {
		c = be
		e = I
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		c = be
		e = I
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh == 0 {
		dx = be
		dy = I
		dz = v
		goto P
	}
	c = be
	e = I
	goto b
ch:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cE
	}
	lF = m.G20
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, fk, lG)
	a = m.M
	if lH == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fl = Fn1543(m, di)
	a = m.M
	if fl == 0 {
		goto aB
	}
	G = fl
	goto ay
az:
	if fn == 0 {
		goto cF
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if lJ != 0 {
		lK = Fn1603(m, G, j)
		a = m.M
		aI = lK
		goto aA
	}
cF:
	lL = Fn1604(m, G, j)
	a = m.M
	aI = lL
	goto aA
ci:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		c = aI
		e = 0
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	dj = 0
	if ft == dj {
		dx = aI
		dy = dj
		dz = j
		goto P
	}
	c = aI
	e = dj
	goto b
co:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fw + 1
cH:
	lO = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	v = lO
	w = dm
	goto cp
c:
	bf = *(*int32)(unsafe.Add(a, uint32(an)+88))
	mj = m.G52
	ci = 259
	cj = 0
	if bf != 0 {
		goto cI
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cq:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cJ
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fz, lS)
	a = m.M
	if lT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fA = Fn1543(m, dn)
	a = m.M
	if fA == 0 {
		goto c
	}
	H = fA
	goto aE
cr:
	lX = m.Env.PyObject_GetAttr(m, H, fB)
	a = m.M
	L = lX
	goto cs
aN:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto c
cy:
	if 1073741823 < ch {
		goto c
	}
	gj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto c
	}
	gk = N
	goto aN
ct:
	if 1073741823 < cg {
		goto c
	}
	gi = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gi
	if gi == 0 {
		gk = H
		goto aN
	}
	goto c
cu:
	do = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fE + 1
cK:
	fF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fF + 1
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	bb = do
	fI = 2
	aJ = dp
	fJ = b + 112
	goto cv
cw:
	l7 = m.Env.PyObject_GetAttr(m, N, fO)
	a = m.M
	I = l7
	goto cx
cz:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cM
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fT, mb)
	a = m.M
	if mc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fU = Fn1543(m, dq)
	a = m.M
	if fU == 0 {
		goto aD
	}
	O = fU
	goto aI
cA:
	mg = m.Env.PyObject_GetAttr(m, O, fV)
	a = m.M
	P = mg
	goto cB
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < f0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = f0 + 1
cN:
	f1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	f4 = 3
	aK = ds
	bd = dr
	f5 = b + 112
	goto cD
cI:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	if aq != X {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cl = bf
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
U:
	gv = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	if cm == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gA = 0
	if v != 0 {
		goto cR
	}
	c = j
	e = gA
	goto b
cP:
	mk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if gl&67108864 == 0 {
		goto cS
	}
	ml = Fn1605(m, aq, X)
	a = m.M
	dw = ml
aQ:
	gr = 0
	if dw == gr {
		aV = cj
		aW = gr
		aX = ci
		goto e
	}
	mt = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ck = mt
aR:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = gs
	if ck == gs {
		goto U
	}
	cl = ck
	goto cQ
cS:
	mm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+84))
	if -1 < mn {
		goto l
	}
	if -1 < gl {
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if mo&1073741824 == 0 {
		goto l
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if mp&64 == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto cT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= gm {
		goto cU
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
l:
	ms = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = ms
	goto aQ
cT:
	dv = aq
cV:
	if dv == 0 {
		goto cW
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gq != X {
		dv = gq
		goto cV
	}
	ck = bf
	goto aR
cU:
	du = dt + 16
	gn = gm
cX:
	mq = *(*int32)(unsafe.Add(a, uint32(du)))
	if mq == X {
		ck = bf
		goto aR
	}
	gp = gn + -1
	if gp != 0 {
		du = du + 4
		gn = gp
		goto cX
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cW:
	mr = m.G23
	dw = base.B2i32(X == mr)
	goto aQ
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(gB <= 1073741823) {
		c = j
		e = gA
		goto b
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gC
	gD = 0
	if gC != 0 {
		c = j
		e = gD
		goto b
	}
	dx = j
	dy = gD
	dz = v
	goto P
cj:
	mx = m.Env.PyObject_SetAttr(m, d, gE, c)
	a = m.M
	gG = mx
	goto ck
cl:
	gH = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[25])))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[36])))
	mz = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, my, dB, mz)
	a = m.M
	if bg == 0 {
		goto cY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		Q = bg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI + 1
	Q = bg
aS:
	mD = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[35])))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gM == 0 {
		goto cZ
	}
	mF = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, Q, gL)
	a = m.M
	x = mF
c0:
	if x != 0 {
		goto c1
	}
	gN = 0
	jc = Q
	jd = gN
	je = gN
	jf = 268
c2:
	jg = jc
	jh = jd
	ji = je
	jj = 0
	jk = jf
c3:
	jl = jg
	jm = jh
	jn = ji
	jo = 0
	jp = jj
	jq = jk
c4:
	d1 = 0
	cJ = c
	a1 = jl
	cK = jm
	cL = d1
	cM = b
	cN = e
	cO = jn
	cP = d1
	cQ = jo
	cR = jp
	cS = d1
	cT = jq
	goto z
aT:
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 268
	goto ar
cY:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto c5
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gJ, mB)
	a = m.M
	if mC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gK = Fn1543(m, dB)
	a = m.M
	if gK == 0 {
		goto aT
	}
	Q = gK
	goto aS
cZ:
	mG = m.Env.PyObject_GetAttr(m, Q, gL)
	a = m.M
	x = mG
	goto c0
c1:
	gO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gO {
		goto aU
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gP
	if gP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	mH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[31])))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gR == 0 {
		goto c6
	}
	mJ = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	R = mJ
c7:
	if R != 0 {
		goto c8
	}
	jC = c
	jD = x
	jE = e
	jF = 268
	goto ce
c6:
	mK = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	R = mK
	goto c7
c8:
	gS = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[37])))
	mM = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dC, mM)
	a = m.M
	if bh == 0 {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		bi = bh
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT + 1
	bi = bh
aV:
	gW = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[25])))
	dD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[38])))
	mR = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, dD, mR)
	a = m.M
	if bj == 0 {
		goto da
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		cn = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
	cn = bj
aW:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto db
	}
	jl = R
	jm = x
	jn = bi
	jo = cn
	jp = 0
	jq = 269
	goto c4
aX:
	jc = R
	jd = x
	je = 0
	jf = 269
	goto c2
c9:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dc
	}
	mN = m.G20
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gU, mO)
	a = m.M
	if mP == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gV = Fn1543(m, dC)
	a = m.M
	if gV == 0 {
		goto aX
	}
	bi = gV
	goto aV
aY:
	jg = R
	jh = x
	ji = bi
	jj = 0
	jk = 269
	goto c3
da:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dd
	}
	mS = m.G20
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, gY, mT)
	a = m.M
	if mU == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	gZ = Fn1543(m, dD)
	a = m.M
	if gZ == 0 {
		goto aY
	}
	cn = gZ
	goto aW
db:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	mV = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g0 {
		goto de
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = g0 + 1
de:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = m.G32
	if mY == mZ {
		goto df
	}
	bk = x
	g5 = -2147483646
	aL = 0
	g6 = aj
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	k = Fn1568(m, bk, g6, g5)
	a = m.M
	if aL == 0 {
		goto X
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto X
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto a0
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hc
	if hc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto a1
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	if k != 0 {
		goto dh
	}
	cw = c
	cx = e
	cy = 268
	goto L
df:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1 + 1
di:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g3 {
		goto a2
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g4
	if g4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	bk = dE
	g5 = 3
	aL = dF
	g6 = b + 112
	goto dg
dh:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m0 = m.G13
	if hf == m0 {
		goto dk
	}
	m1 = m.G11
	if hf != m1 {
		goto dl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hg != 3 {
		bl = hg
		goto a3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		dG = hh
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = m2
dm:
	cp = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hj {
		hk = dG
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hj + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = m3
dn:
	dH = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hl <= 1073741823 {
		dK = dH
		ht = hl
		hu = co
		hv = cp
		goto a4
	}
	bm = dH
	bn = co
	bo = cp
a5:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		t = bm
		f = bn
		g = bo
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx == 0 {
		hF = bm
		hG = bn
		hH = k
		hI = bo
		goto a6
	}
	t = bm
	f = bn
	g = bo
m:
	nh = m.G26
	if t == nh {
		goto a7
	}
	ni = m.G14
	if t == ni {
		goto a7
	}
	nj = m.G5
	if t != nj {
		goto do
	}
a7:
	nk = m.G26
	hK = base.B2i32(t == nk)
dp:
	if hK == 0 {
		goto dq
	}
	h = t
Y:
	np = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[39])))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if hQ == 0 {
		goto dr
	}
	nr = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, d, hP, f)
	a = m.M
	hR = nr
ds:
	if 0 <= hR {
		goto dt
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 273
	goto a
n:
	ja = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ja {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jb
	if jb != 0 {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	kG = c
	kH = aQ
	kI = b
	kJ = e
	kK = aR
	kL = aS
	kM = aT
	kN = aU
	goto bQ
Z:
	i9 = 0
	aQ = i9
	aR = k
	aS = dZ
	aT = i9
	aU = d0
	goto n
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i7 {
		goto a8
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i8
	if i8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	on = Fn1607(m)
	a = m.M
	if on != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	oo = m.G1
	op = m.G34
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+55460, b+64)
	a = m.M
du:
	cu = 0
	bC = c
	bD = aM
	bE = cu
	bF = b
	bG = e
	bH = 0
	bI = cu
	bJ = cu
	bK = dY
	bL = cu
	bM = 268
	goto y
a6:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	t = hF
	f = hG
	g = hI
	goto m
dv:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto a9
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	aM = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aM != 0 {
		goto dw
	}
	hA = 0
	dW = nb + 29040
	dX = hA
	dY = hA
	goto aa
ba:
	dZ = 0
	d0 = 268
	goto Z
dl:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dv
	}
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + 1
	bm = dK
	bn = hu
	bo = hv
	goto a5
dx:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hq + 1
dy:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hr + 1
dz:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= hs {
		bm = dJ
		bn = cq
		bo = cr
		goto a5
	}
	dK = dJ
	ht = hs
	hu = cq
	hv = cr
	goto a4
a3:
	if bl < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	m4 = m.G1
	m5 = m.G34
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+106415, b+32)
	a = m.M
	goto ba
dk:
	hm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hm == 3 {
		goto dx
	}
	bl = hm
	goto a3
dA:
	dI = 0
	hn = 268
	if bl < dI {
		dZ = dI
		d0 = hn
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	ho = m.G1
	if bl == 1 {
		goto dB
	}
	hp = 29040
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho + hp
	m8 = m.G34
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, ho+55460, b+48)
	a = m.M
	dZ = dI
	d0 = hn
	goto Z
dB:
	hp = 106951
	goto dC
dw:
	nd = m.G1
	aN = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aN == 0 {
		dW = nd + 106951
		dX = 1
		dY = 0
		goto aa
	}
	ne = m.G1
	bp = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bp == 0 {
		dW = ne + 29040
		dX = 2
		dY = aN
		goto aa
	}
	hB = 0
	nf = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ng = Fn1606(m, nf)
	a = m.M
	if !(hB <= ng) {
		hC = 0
		cA = c
		cB = bp
		cC = aM
		cD = e
		cE = hB
		cF = hC
		cG = hC
		a0 = y
		cH = aN
		cI = 268
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hF = bp
	hG = aM
	hH = y
	hI = aN
	goto a6
do:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto dp
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 270
	goto a
dq:
	nl = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[31])))
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hM == 0 {
		goto dD
	}
	nn = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, d, hL)
	a = m.M
	bq = nn
dE:
	if bq != 0 {
		goto dF
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 271
	goto a
dD:
	no = m.Env.PyObject_GetAttr(m, d, hL)
	a = m.M
	bq = no
	goto dE
dF:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		h = bq
		goto Y
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		h = bq
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = bq
	goto Y
dr:
	ns = m.Env.PyObject_SetAttr(m, d, hP, f)
	a = m.M
	hR = ns
	goto ds
dt:
	nt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[40])))
	nu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nu)+76))
	if hT == 0 {
		goto dG
	}
	nv = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, d, hS, g)
	a = m.M
	hU = nv
dH:
	if 0 <= hU {
		goto dI
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 274
	goto a
dG:
	nw = m.Env.PyObject_SetAttr(m, d, hS, g)
	a = m.M
	hU = nw
	goto dH
dI:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[30])))
	Z = Fn1536(m, ny)
	a = m.M
	if Z == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 275
		goto a
	}
	nz = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[35])))
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hW == 0 {
		goto dJ
	}
	nB = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, Z, hV)
	a = m.M
	S = nB
dK:
	if S != 0 {
		goto dL
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = Z
	b3 = g
	b4 = 275
	goto am
dJ:
	nC = m.Env.PyObject_GetAttr(m, Z, hV)
	a = m.M
	S = nC
	goto dK
dL:
	hX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bb:
	nD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nE = m.G32
	if nD == nE {
		goto dM
	}
	dN = 0
	br = S
	h3 = -2147483646
	h4 = aj
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	ar = Fn1568(m, br, h4, h3)
	a = m.M
	Fn1526(m, dN)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto bc
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bc:
	if ar != 0 {
		goto dO
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 275
	goto a
dM:
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hZ {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hZ + 1
dP:
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < h0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = h0 + 1
dQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h1 {
		goto bd
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h2
	if h2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	dN = dM
	br = dL
	h3 = 3
	h4 = b + 112
	goto dN
dO:
	nF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[41])))
	nG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if h8 == 0 {
		goto dR
	}
	nH = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, ar)
	a = m.M
	h9 = nH
dS:
	if 0 <= h9 {
		goto dT
	}
	aQ = f
	aR = ar
	aS = h
	aT = g
	aU = 275
	goto n
dR:
	nI = m.Env.PyObject_SetAttr(m, d, h7, ar)
	a = m.M
	h9 = nI
	goto dS
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ia {
		goto be
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ib
	if ib != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
be:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[42])))
	aa = Fn1536(m, nK)
	a = m.M
	if aa == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 278
		goto a
	}
	nL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[35])))
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if id == 0 {
		goto dU
	}
	nN = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aa, ic)
	a = m.M
	B = nN
dV:
	if B != 0 {
		goto dW
	}
	i5 = aa
	i6 = 278
dX:
	ct = 0
	cJ = c
	a1 = i5
	cK = ct
	cL = f
	cM = b
	cN = e
	cO = ct
	cP = h
	cQ = ct
	cR = ct
	cS = g
	cT = i6
	goto z
dU:
	nO = m.Env.PyObject_GetAttr(m, aa, ic)
	a = m.M
	B = nO
	goto dV
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	nP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[31])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ii == 0 {
		goto dY
	}
	nR = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	as = nR
dZ:
	if as != 0 {
		goto d0
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = B
	b3 = g
	b4 = 278
	goto am
dY:
	nS = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	as = nS
	goto dZ
d0:
	nT = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[31])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if ik == 0 {
		goto d1
	}
	nV = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, d, ij)
	a = m.M
	aO = nV
d2:
	if aO != 0 {
		goto d3
	}
	dO = 0
	cJ = c
	a1 = as
	cK = dO
	cL = f
	cM = b
	cN = e
	cO = dO
	cP = h
	cQ = dO
	cR = B
	cS = g
	cT = 279
	goto z
d1:
	nW = m.Env.PyObject_GetAttr(m, d, ij)
	a = m.M
	aO = nW
	goto d2
d3:
	nX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nY = m.G32
	if nX == nY {
		goto d4
	}
	ip = -2147483646
	bs = B
	iq = aj
	dR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = Fn1568(m, bs, iq, ip)
	a = m.M
	Fn1526(m, dR)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ir {
		goto bg
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = is
	if is != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	it = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < it {
		goto bh
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iu
	if iu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	iv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iv {
		goto bi
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iw
	if iw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	if at != 0 {
		goto d6
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 278
	goto a
d4:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
d7:
	im = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	ip = 3
	bs = dP
	iq = b + 112
	dR = dQ
	goto d5
d6:
	nZ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[43])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if iy == 0 {
		goto d9
	}
	n1 = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, d, ix, at)
	a = m.M
	iz = n1
ea:
	if 0 <= iz {
		goto eb
	}
	aQ = f
	aR = at
	aS = h
	aT = g
	aU = 278
	goto n
d9:
	n2 = m.Env.PyObject_SetAttr(m, d, ix, at)
	a = m.M
	iz = n2
	goto ea
eb:
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto bk
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[42])))
	ab = Fn1536(m, n4)
	a = m.M
	if ab == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 280
		goto a
	}
	n5 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[35])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if iD == 0 {
		goto ec
	}
	n7 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ab, iC)
	a = m.M
	C = n7
ed:
	if C != 0 {
		goto ee
	}
	dS = 0
	cA = c
	cB = dS
	cC = dS
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = ab
	cH = dS
	cI = 280
	goto x
ec:
	n8 = m.Env.PyObject_GetAttr(m, ab, iC)
	a = m.M
	C = n8
	goto ed
ee:
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bl:
	n9 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[41])))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if iH == 0 {
		goto ef
	}
	ob = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	au = ob
eg:
	if au != 0 {
		goto eh
	}
	i5 = C
	i6 = 280
	goto dX
ef:
	oc = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	au = oc
	goto eg
eh:
	od = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[41])))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if iJ == 0 {
		goto ei
	}
	of = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, d, iI)
	a = m.M
	aP = of
ej:
	if aP != 0 {
		goto ek
	}
	iK = 0
	cA = c
	cB = C
	cC = iK
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = au
	cH = iK
	cI = 281
	goto x
ei:
	og = m.Env.PyObject_GetAttr(m, d, iI)
	a = m.M
	aP = og
	goto ej
ek:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oi = m.G32
	if oh == oi {
		goto el
	}
	bt = C
	iP = -2147483646
	dV = 0
	iQ = aj
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = Fn1568(m, bt, iQ, iP)
	a = m.M
	Fn1526(m, dV)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bn:
	iV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iV {
		goto bo
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iW
	if iW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	if av != 0 {
		goto en
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 280
	goto a
el:
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iL {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iL + 1
eo:
	iM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bp:
	bt = dT
	iP = 3
	dV = dU
	iQ = b + 112
	goto em
en:
	oj = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[44])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ok)+76))
	if iY == 0 {
		goto eq
	}
	ol = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, d, iX, av)
	a = m.M
	iZ = ol
er:
	if 0 <= iZ {
		goto es
	}
	aQ = f
	aR = av
	aS = h
	aT = g
	aU = 280
	goto n
eq:
	om = m.Env.PyObject_SetAttr(m, d, iX, av)
	a = m.M
	iZ = om
	goto er
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto bq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	i2 = m.G5
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < i3 {
		b5 = c
		a2 = i2
		a3 = f
		ai = b
		a4 = e
		a5 = h
		a6 = g
		goto an
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3 + 1
	b5 = c
	a2 = i4
	a3 = f
	ai = b
	a4 = e
	a5 = h
	a6 = g
	goto an
j:
	ef = 0
	ad = ef
	ae = ef
	af = jI
	ag = ef
	ah = d7
	goto d
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto o
	}
	if -1 < jJ {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if ox&1073741824 == 0 {
		goto o
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if oy&64 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if d8 == 0 {
		goto et
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if jK < 1 {
		goto j
	}
	jL = jK
	d9 = d8 + 16
eu:
	oz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if oz == ac {
		goto r
	}
	jM = jL + -1
	if jM == 0 {
		goto j
	}
	jL = jM
	d9 = d9 + 4
	goto eu
o:
	oB = m.Env.PyErr_GivenExceptionMatches(m, aw, ac)
	a = m.M
	eb = oB
	goto ag
et:
	ea = aw
ev:
	if ea == 0 {
		goto ew
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if jN != ac {
		ea = jN
		goto ev
	}
	goto r
ew:
	oA = m.G23
	eb = base.B2i32(ac == oA)
	goto ag
bI:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jS + 1
ex:
	D = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	if D == 0 {
		goto br
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jT + 1
br:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jU + 1
ey:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jV + 1
ez:
	jW = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = z
	jX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jX {
		goto bs
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jY
	if jY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	if D == 0 {
		E = 0
		T = bv
		F = A
		goto f
	}
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jZ {
		E = D
		T = bv
		F = A
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j0
	if j0 != 0 {
		E = D
		T = bv
		F = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = D
	T = bv
	F = A
	goto f
bs:
	if D != 0 {
		goto eA
	}
	E = 0
	T = bv
	F = A
	goto f
bt:
	ad = z
	ae = E
	af = F
	ag = 0
	ah = 250
	goto d
bJ:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto eB
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, j5, oG)
	a = m.M
	if oH == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	j6 = Fn1543(m, ec)
	a = m.M
	if j6 == 0 {
		goto bt
	}
	U = j6
	goto ah
bK:
	oL = m.Env.PyObject_GetAttr(m, U, j7)
	a = m.M
	V = oL
	goto bL
bM:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kb + 1
eC:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = kc + 1
eD:
	kd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kd {
		goto bu
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ke
	if ke != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	by = ed
	kf = 2
	kg = b + 112
	aZ = ee
	goto bN
}
func Fn2727(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, kG, b, z, d7, bF, kH, kI, aK, d8, d9, ea, eb, ec, H, C int32
	var q, ed, ee, ef, eg, kJ, kK, eh, ei, bG, bH, kL, ej, cK, ek, el int32
	var em, en, a5, bI, f, cL, cM, bJ, I, D, J, K, L, kM, kN, eo int32
	var kO, cN, ep, cO, eq, cP, er, bK, cQ, es, kP, kQ, kR, bL, et, eu int32
	var bM, kS, kT, kU, kV, a6, a7, ev, ew, bN, bO, ex, ey, ez, eA, eB int32
	var eC, d, aL, eD, eE, eF, eG, kW, kX, N, eH, eI, cR, eJ, kY, kZ int32
	var k0, k1, eK, eL, eM, eN, eO, eP, eQ, eR, k2, k3, E, eS, eT, cS int32
	var S, eU, eV, k4, k5, g, eW, cT, eX, eY, eZ, T, e0, k6, k7, e1 int32
	var e2, bP, e3, k8, cU, cV, e4, k9, e5, cW, e6, e7, a8, la, lb, lc int32
	var ld, cX, e8, e9, le, lf, lg, a9, fa, cY, fb, cZ, fc, c0, fd, fe int32
	var r, ff, fg, fh, lh, bQ, ba, li, fi, lj, fj, lk, fk, ll, lm, fl int32
	var fm, fn, k, fo, fp, fq, s, fr, fs, ft, t, fu, fv, aM, ln, c1 int32
	var ae, lo, fw, c2, fx, c3, fy, lp, u, v, bR, fz, fA, lq, af, fB int32
	var lr, bS, fC, fD, fE, fF, fG, fH, bT, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, ls, lt, fS, fT, fU, bU, fV, fW, c4, bV, fX, fY, c5 int32
	var fZ, lu, ag, Y, lv, f0, lw, lx, ly, lz, lA, c6, f1, f2, c7, lB int32
	var f3, c8, f4, lC, lD, c9, f5, da, f6, f7, db, f8, f9, ga, bW, gb int32
	var gc, gd, bX, ge, gf, gg, gh, gi, gj, gk, gl, bY, gm, gn, gp, gq int32
	var bZ, gr, gs, gt, gu, b0, bb, lE, gv, dc, l, b1, gw, U, e, Z int32
	var h, lF, lG, gx, lH, dd, gy, de, gz, df, gA, b2, dg, gB, lI, lJ int32
	var lK, dh, gC, gD, c, di, gE, gF, lL, lM, lN, lO, gG, gH, gI, bc int32
	var lP, lQ, lR, lS, aN, gJ, dj, gK, gL, gM, gN, lT, lU, w, gO, gP int32
	var dk, dl, lV, ah, lW, lX, dm, lY, lZ, l1, dn, l2, l3, l4, do, gQ int32
	var l5, V, l6, l7, l8, l9, ma, dp, gR, gS, gT, b3, b4, gU, ai, gV int32
	var gW, aa, mb, dq, aj, mc, gX, dr, gY, ds, gZ, md, ak, x, A, g0 int32
	var g1, me, dt, mf, bd, g2, g3, mg, mh, mi, du, ab, mj, g4, mk, g5 int32
	var ml, mm, O, g6, g7, g8, mn, mo, aO, aP, g9, ha, dv, dw, hb, hc int32
	var ac, al, b5, b6, aQ, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, b7, hs, ht, hu, b8, hv, hw, b9, hx, hy, ca, hz int32
	var hA, ad, dx, hB, aR, hC, aS, hD, W, i, hE, mp, dy, mq, be, hF int32
	var hG, mr, ms, mt, hH, dz, hI, hJ, hK, aT, mu, mv, hL, cb, am, mw int32
	var hM, mx, hN, my, mz, n, hO, hP, mA, mB, mC, mD, hQ, mE, hR, dA int32
	var hS, dB, dC, hT, hU, dD, hV, mF, bf, hW, dE, dF, hX, mG, hY, dG int32
	var aU, mH, mI, mJ, cc, dH, hZ, dI, h0, mK, h1, dJ, h2, mL, h3, bg int32
	var dK, mM, cd, h4, h5, mN, mO, ce, h6, h7, h8, h9, ia, ib, cf, ic int32
	var bh, cg, y, id, mP, mQ, ie, dL, mR, ig, ih, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, ii, ij, m0, j, ik, il, im, m1, m2, in, io, ip, iq int32
	var ir, m3, m4, m5, m6, dM, m7, dN, ch, is, p, it, m8, m9, iu, dO int32
	var iv, iw, ix, na, nb, nc, nd, ne, nf, ng, nh, bi, iy, iz, iA, F int32
	var iB, ni, nj, aV, dP, iC, iD, iE, nk, nl, nm, nn, no, np, nq, nr int32
	var iF, iG, ns, aW, o, iH, iI, nt, nu, nv, iJ, dQ, iK, iL, iM, nw int32
	var nx, ny, nz, nA, nB, iN, dR, iO, nC, aX, iP, G, iQ, iR, iS, iT int32
	var iU, iV, nD, dS, nE, bj, iW, iX, nF, nG, nH, iY, X, nI, iZ, nJ int32
	var i0, nK, nL, B, bk, i1, i2, i3, dT, nM, i4, bl, nN, bm, i5, i6 int32
	var nO, nP, dU, dV, i7, i8, i9, ja, aY, bn, jb, jc, nQ, jd, je, jf int32
	var jg, jh, ji, ci, jj, jk, jl, cj, jm, jn, jo, ck, jp, jq, jr, cl int32
	var js, jt, ju, cm, jv, jw, jx, jy, jz, jA, jB, nR, nS, nT, nU, nV int32
	var bo, bp, bq, jC, jD, jE, jF, jG, jH, jI, an, ao, ap, aq, ar, jJ int32
	var cn, jK, jL, jM, jN, jO, jP, jQ, jR, dW, dX, aZ, P, jS, co, jT int32
	var nW, nX, dY, dZ, d0, jU, br, bs, bt, cp, d1, d2, jV, jW, jX, nY int32
	var nZ, n0, n1, n2, Q, R, d3, jY, jZ, j0, j1, j2, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, cq, d4, cr, a0, a1, a2, a3, cs, ct, cu, cv, cw, cx, j3 int32
	var j4, j5, j6, cy, j7, j8, cz, j9, ka, cA, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, d5, cB, cC, cD, cE, cF, cG, cH, cI, kk, kl, aD, aE int32
	var cJ, aF, aG, aH, aI, aJ, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz int32
	var n3, n4, kA, kB, n5, n6, kC, kD, n7, n8, kE, d6, kF int64
	var n9, oa, ob float64
	_, _, _, _, _ = ld, lg, mO, nV, n2
	a4 = 0
	kG = m.G0
	b = kG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	z = m.Env.PyList_New(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto bS
	}
	eb = a4
	ec = 112
bT:
	H = 0
	cq = eb
	d4 = ec
	cr = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	cs = H
	ct = H
	cu = H
	cv = H
	cw = H
aK:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cx == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cy == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
z:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cz == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
A:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cA == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kf {
		goto D
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kg
	if kg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a0 == 0 {
		goto E
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kh {
		goto E
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ki
	if ki != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	kj = m.G1
	Fn2591(m, kj+5748, d4, kj+2886)
	a = m.M
	d5 = 0
	if z == d5 {
		aD = cq
		aE = cr
		cJ = d5
		aF = cs
		aG = ct
		aH = cu
		aI = cv
		aJ = cw
		goto F
	}
	cB = cq
	cC = cr
	cD = d5
	cE = cs
	cF = ct
	cG = cu
	cH = cv
	cI = cw
bU:
	kk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kk {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kl
	if kl != 0 {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aD = cB
	aE = cC
	cJ = cD
	aF = cE
	aG = cF
	aH = cG
	aI = cH
	aJ = cI
F:
	if aJ == 0 {
		goto G
	}
	km = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < km {
		goto G
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kn
	if kn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ko {
		goto H
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kp
	if kp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kq {
		goto I
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	if kr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ks {
		goto J
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kt
	if kt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aG == 0 {
		goto K
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto K
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if aF == 0 {
		goto L
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto L
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ky {
		goto M
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kz
	if kz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	m.G0 = b + 96
	return cJ
bV:
	C = 0
	q = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if q == C {
		cq = bF
		d4 = ea
		cr = C
		a0 = C
		a1 = C
		a2 = C
		a3 = C
		cs = C
		ct = C
		cu = C
		cv = C
		cw = C
		goto aK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G11
	if eg == kJ {
		goto bW
	}
	kK = m.G13
	if eg != kK {
		goto bX
	}
bW:
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		bI = ef
		f = q
		cL = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eh + 1
	ei = 0
	bI = ei
	f = q
	cL = ei
aM:
	cM = b + 72
	bJ = 0
	I = bJ
	D = cL
	J = bJ
	K = bJ
	L = bJ
f:
	if bI != 0 {
		goto bY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kM != kN {
		goto bZ
	}
	if eo <= D {
		goto q
	}
	kO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(kO+D<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ep < 1073741824 {
		cP = cN
		er = ep
		goto aN
	}
	bK = cN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	d = bK
	aL = D + 1
b0:
	if I == 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		goto N
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b1:
	eG = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	N = m.Env.PyObject_VectorcallMethod(m, kX, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aP
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	eJ = 115
	if N == cR {
		Q = cR
		R = eJ
		goto a
	}
	kY = m.G26
	if N == kY {
		goto aQ
	}
	kZ = m.G14
	if N == kZ {
		goto aQ
	}
	k0 = m.G5
	if N != k0 {
		goto b2
	}
aQ:
	k1 = m.G26
	eM = base.B2i32(N == k1)
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aR
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if eM == eP {
		I = d
		D = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ + 1
b4:
	eR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	E = m.Env.PyObject_VectorcallMethod(m, k3, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aS
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	S = 116
	if E == cS {
		Q = cS
		R = S
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eU + 1
b5:
	eV = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	g = m.Env.PyObject_VectorcallMethod(m, k5, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if eW < 1073741824 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if g == T {
		Q = T
		R = S
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k6 = m.G13
	if e0 == k6 {
		goto b7
	}
	k7 = m.G11
	if e0 != k7 {
		goto b8
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e1 != 3 {
		a8 = e1
		goto aT
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e3 {
		cU = e2
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cU = k8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e4 {
		e5 = cU
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = e4 + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e5 = k9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	c0 = bP
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = c0
P:
	if L == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == fq {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == ft {
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto S
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	c1 = ln
cc:
	ae = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ae == 0 {
		goto cd
	}
	lo = m.G5
	if ae != lo {
		goto ce
	}
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if fw != 0 {
		c1 = fw
		goto cc
	}
	c2 = 0
	u = c2
	v = c2
	bR = c2
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	fA = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lq
	af = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[51])))
	if af == fz {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fB + 1
ch:
	lr = m.G27
	bS = m.Env.PyObject_Vectorcall(m, lr, cM, int32(-2147483647), af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto aW
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fD
	if fD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fE
	if bS == fE {
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aX:
	fH = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bR
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fI
	if bT == fI {
		goto T
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fJ {
		goto T
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fK
	if fK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fL {
		goto U
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fM
	if fM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto V
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fN {
		goto V
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fO
	if fO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ls = m.G11
	if fR == ls {
		goto ci
	}
	lt = m.G13
	if fR != lt {
		goto cj
	}
ci:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		dc = fS
		l = q
		b1 = fS
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
	fU = 0
	dc = fU
	l = q
	b1 = fU
aZ:
	gw = 0
	U = d
	e = gw
	Z = dc
	h = gw
a0:
	if b1 != 0 {
		goto ck
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lG = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lF != lG {
		goto cl
	}
	if gx <= Z {
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(lH+Z<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gy < 1073741824 {
		df = dd
		gA = gy
		goto a1
	}
	b2 = dd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	c = b2
	di = Z + 1
cm:
	gE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gE {
		goto a3
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lL = m.G26
	if c == lL {
		goto a4
	}
	lM = m.G14
	if c == lM {
		goto a4
	}
	lN = m.G5
	if c != lN {
		goto cn
	}
a4:
	lO = m.G26
	gI = base.B2i32(c == lO)
co:
	if gI != 0 {
		goto cp
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	lR = m.G34
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	aN = Fn2583(m, lS, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn2567(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	gJ = 127
	if aN == bc {
		b3 = gJ
		b4 = bc
		goto W
	}
	dj = 0
	Fn2626(m, aN, dj, dj)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gK {
		goto a5
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gL
	if gL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	b3 = gJ
	b4 = dj
W:
	gU = 0
	as = e
	at = b3
	au = c
	av = b4
	aw = gU
	ax = gU
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
c:
	cq = as
	d4 = at
	cr = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	cs = az
	ct = aA
	cu = aB
	cv = aC
	cw = q
	goto aK
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d7 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7 + 1
cq:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	aK = m.Env.PyObject_VectorcallMethod(m, kI, b+68, int32(-2147483647), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto a6
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	if d9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a6:
	ea = 113
	if aK != 0 {
		goto bV
	}
	eb = bF
	ec = ea
	goto bT
bX:
	bG = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bG != 0 {
		goto cr
	}
	bH = 0
	ek = bH
	el = bH
	em = bH
	en = bH
cs:
	a5 = 0
	as = 0
	at = 114
	au = a5
	av = ek
	aw = el
	ax = em
	ay = en
	az = a5
	aA = a5
	aB = a5
	aC = a5
	goto c
cr:
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if ej != 0 {
		bI = ej
		f = bG
		cL = -1
		goto aM
	}
	cK = 0
	ek = cK
	el = cK
	em = cK
	en = bG
	goto cs
h:
	as = bv
	at = bw
	au = bu
	av = bx
	aw = by
	ax = bz
	ay = bA
	az = bB
	aA = bC
	aB = bD
	aC = bE
	goto c
a7:
	bu = d
	bv = jY
	bw = jZ
	bx = j0
	by = j1
	bz = j2
	bA = f
	bB = 0
	bC = J
	bD = K
	bE = L
	goto h
a:
	d3 = 0
	jY = Q
	jZ = R
	j0 = d3
	j1 = d3
	j2 = d3
	goto a7
X:
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jV {
		goto a8
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jW
	if jW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	jX = 0
	nY = Fn2729(m)
	a = m.M
	if nY != 0 {
		Q = jX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	nZ = m.G1
	n0 = m.G34
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, nZ+55460, b+48)
	a = m.M
	Q = jX
	R = S
	goto a
i:
	cp = 0
	bu = d
	bv = br
	bw = bs
	bx = cp
	by = cp
	bz = cp
	bA = bt
	bB = cp
	bC = t
	bD = s
	bE = k
	goto h
cj:
	gt = 125
	gu = 0
	b0 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b0 != 0 {
		goto ct
	}
	bb = 0
	bu = d
	bv = gu
	bw = gt
	bx = bb
	by = bb
	bz = bb
	bA = bb
	bB = bb
	bC = t
	bD = s
	bE = k
	goto h
cu:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bR
	if bY == 0 {
		goto Y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gm {
		goto Y
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gn
	if gn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if u == 0 {
		goto Z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gp {
		goto Z
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gq
	if gq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bZ = 118
	if v == 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gr {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gs
	if gs != 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	br = T
	bs = bZ
	bt = f
	goto i
a9:
	as = ex
	at = ey
	au = I
	av = ez
	aw = eA
	ax = eB
	ay = eC
	az = 0
	aA = J
	aB = K
	aC = L
	goto c
q:
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto ba
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kT
	kU = m.G34
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	a6 = Fn2583(m, kV, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if a6 == bM {
		bN = bM
		goto aa
	}
	a7 = 0
	Fn2626(m, a6, a7, a7)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ev {
		bN = a7
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ew
	if ew != 0 {
		bN = a7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	bN = a7
aa:
	bO = 0
	ex = bN
	ey = 124
	ez = bO
	eA = bO
	eB = bO
	eC = bO
	goto a9
bY:
	cQ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	if cQ != 0 {
		d = cQ
		aL = D
		goto b0
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto q
	}
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn2615(m, es, kQ)
	a = m.M
	if kR != 0 {
		goto cv
	}
	bL = 0
	ex = bL
	ey = 114
	ez = bL
	eA = bL
	eB = bL
	eC = f
	goto a9
aN:
	*(*int32)(unsafe.Add(a, uint32(cP))) = er + 1
	bK = cP
	goto aO
bZ:
	if eo <= D {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16+D<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eq {
		bK = cO
		goto aO
	}
	cP = cO
	er = eq
	goto aN
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b2:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if eL < eK {
		Q = eK
		R = eJ
		goto a
	}
	eM = eL
	goto b3
b6:
	cT = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eY = cT
cx:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eZ
	if eZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX
	goto cx
b8:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		Q = T
		R = S
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto bb
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bb:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	lh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	ba = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	li = m.G1
	if ba != 0 {
		goto cy
	}
	d1 = fh
	d2 = li + 29040
	goto X
cz:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fa {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fa + 1
cA:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cB:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	fc = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fc {
		c0 = a9
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fc + 1
	c0 = a9
	goto aU
aT:
	if a8 < 4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	la = m.G1
	lb = m.G34
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, la+106415, b+16)
	a = m.M
	Q = T
	R = S
	goto a
b7:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e7 == 3 {
		goto cz
	}
	a8 = e7
	goto aT
cC:
	cX = 0
	if a8 < cX {
		Q = cX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	e8 = m.G1
	if a8 == 1 {
		goto cD
	}
	e9 = 29040
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 + e9
	le = m.G34
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, e8+55460, b+32)
	a = m.M
	Q = cX
	R = S
	goto a
cD:
	e9 = 106951
	goto cE
cy:
	fi = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	lj = m.G1
	if fi == 0 {
		d1 = 1
		d2 = lj + 106951
		goto X
	}
	fj = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	lk = m.G1
	if fj == 0 {
		d1 = 2
		d2 = lk + 29040
		goto X
	}
	fk = 0
	ll = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	lm = Fn2728(m, ll, 3)
	a = m.M
	if !(fk <= lm) {
		fl = 0
		jY = fl
		jZ = S
		j0 = fk
		j1 = fl
		j2 = r
		goto a7
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fm {
		k = ba
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fn
	if fn != 0 {
		k = ba
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = ba
	goto P
ce:
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx + 1
cF:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fy {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fy + 1
cG:
	lp = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	u = c3
	v = lp
	bR = ae
	goto cf
g:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bV == c4 {
		goto ab
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto ab
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fY
	if fY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ab:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	lu = m.G34
	if fZ == c5 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lu)))
	if ag == Y {
		goto ac
	}
	lv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lv)+84))
	if f0&67108864 == 0 {
		goto cH
	}
	lw = Fn2704(m, ag, Y)
	a = m.M
	c9 = lw
bc:
	if c9 == 0 {
		goto s
	}
ac:
	f5 = m.G1
	Fn2591(m, f5+5748, 118, f5+2886)
	a = m.M
	Fn2705(m, aM, b+92, b+88, b+80)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f6 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < f6 {
		goto bd
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = f7
	if f7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f8 {
		goto be
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f9
	if f9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
be:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ga
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW == ga {
		goto ad
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gb {
		goto ad
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gc
	if gc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ad:
	gd = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bR
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	if bX == ge {
		goto ae
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gf {
		goto ae
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ae:
	if u == 0 {
		goto af
	}
	gh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if v == 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gj {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gk
	if gk != 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	I = d
	D = aL
	J = t
	K = s
	L = k
	goto f
cg:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fV {
		goto g
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fW
	if fW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto g
s:
	goto cu
cH:
	lx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto t
	}
	if -1 < f0 {
		goto t
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if lz&1073741824 == 0 {
		goto t
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lA&64 == 0 {
		goto t
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if c6 == 0 {
		goto cI
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if f1 < 1 {
		goto s
	}
	f2 = f1
	c7 = c6 + 16
cJ:
	lB = *(*int32)(unsafe.Add(a, uint32(c7)))
	if lB == Y {
		goto ac
	}
	f3 = f2 + -1
	if f3 == 0 {
		goto s
	}
	f2 = f3
	c7 = c7 + 4
	goto cJ
t:
	lD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	c9 = lD
	goto bc
cI:
	c8 = ag
cK:
	if c8 == 0 {
		goto cL
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if f4 != Y {
		c8 = f4
		goto cK
	}
	goto ac
cL:
	lC = m.G23
	c9 = base.B2i32(Y == lC)
	goto bc
ct:
	lE = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lE)+112))
	if gv == 0 {
		br = gu
		bs = gt
		bt = b0
		goto i
	}
	dc = -1
	l = b0
	b1 = gv
	goto aZ
ag:
	jU = 0
	as = dY
	at = dZ
	au = c
	av = jU
	aw = dk
	ax = jU
	ay = l
	az = d0
	aA = t
	aB = s
	aC = k
	goto c
bf:
	dY = aZ
	dZ = 136
	d0 = P
	goto ag
u:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	co = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jS <= co {
		goto bg
	}
	if co <= jS>>1 {
		goto bg
	}
	jT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jT {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jT + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = co + 1
	nW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(nW+co<<2))) = P
	U = c
	e = aZ
	Z = di
	h = P
	goto a0
ah:
	aZ = dW
	P = dX
	goto u
bh:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dW = jQ
	dX = jR
	goto ah
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ak
	if cn == 0 {
		goto ai
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jK {
		goto ai
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jL
	if jL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ai:
	if x == 0 {
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jM {
		goto aj
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jN
	if jN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if A == 0 {
		goto ak
	}
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jO {
		goto ak
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jP
	if jP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bi:
	jI = 0
	an = jF
	ao = jG
	ap = jI
	aq = jI
	ar = jH
	goto d
bj:
	jF = jD
	jG = jE
	jH = e
	goto bi
bk:
	jD = 132
	jE = jC
	goto bj
bl:
	jC = 0
	goto bk
bm:
	mw = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[55])))
	mx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if hN == 0 {
		goto cN
	}
	my = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, am, hM)
	a = m.M
	n = my
cO:
	if n == 0 {
		goto bl
	}
	hO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hO {
		goto bn
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hP
	if hP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if i == n {
		cd = 1
		goto al
	}
	mA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+84))
	if -1 < mB {
		goto am
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if mC&64 == 0 {
		goto am
	}
	mD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(mD)+84))
	if -1 < hQ {
		goto bo
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if mE&64 == 0 {
		goto bo
	}
	hR = 1
	if i == n {
		bf = hR
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dA == 0 {
		goto cP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if 1 <= hS {
		goto cQ
	}
	hW = 0
cR:
	cd = hW
al:
	h4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h4 {
		goto bp
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h5
	if h5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bp:
	if ad == 0 {
		goto bq
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if mN == W {
		goto bq
	}
	mO = m.Env.PyException_SetTraceback(m, ad, W)
	a = m.M
bq:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = ad
	if ce == 0 {
		goto an
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto an
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
an:
	if i == 0 {
		goto ao
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto ao
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if W == 0 {
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ia {
		goto ap
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ib
	if ib != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	if cd != 0 {
		goto cS
	}
	jD = 131
	jE = cf
	goto bj
k:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[56])))
	hL = m.Env.PyBytes_Join(m, mv, z)
	a = m.M
	if hL == 0 {
		goto cT
	}
	cB = e
	cC = aT
	cD = hL
	cE = h
	cF = t
	cG = s
	cH = k
	cI = q
	goto bU
br:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aT = hK
	goto k
r:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		aT = U
		goto k
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gD
	if gD == 0 {
		hK = U
		goto br
	}
	aT = U
	goto k
ck:
	dg = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	if dg != 0 {
		c = dg
		di = Z
		goto cm
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto r
	}
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = Fn2615(m, gB, lJ)
	a = m.M
	if lK != 0 {
		goto cU
	}
	dh = 0
	bu = U
	bv = e
	bw = 125
	bx = dh
	by = dh
	bz = dh
	bA = l
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
	b2 = df
	goto a2
cl:
	if gx <= Z {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(l+16+Z<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gz {
		b2 = de
		goto a2
	}
	df = de
	gA = gz
	goto a1
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
b:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto bs
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ai != 0 {
		goto cV
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	dq = mb
cW:
	aj = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aj == 0 {
		goto cX
	}
	mc = m.G5
	if aj != mc {
		goto cY
	}
cX:
	gX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if gX != 0 {
		dq = gX
		goto cW
	}
	dr = 0
	ak = dr
	x = dr
	A = dr
cZ:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
	g1 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[57])))
	dt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[58])))
	mf = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, me, dt, mf)
	a = m.M
	if bd == g0 {
		goto c0
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g2 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g2 + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	ab = bd
c2:
	mj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[59])))
	mk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g5 == 0 {
		goto c3
	}
	ml = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ab, g4)
	a = m.M
	O = ml
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		b7 = ab
		goto bt
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g6 {
		goto bu
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g7
	if g7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bu:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g8
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G32
	if mn == mo {
		goto c5
	}
	ac = g8
	al = O
	b5 = -2147483647
	b6 = cM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	aQ = Fn2583(m, al, b6, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if ac == 0 {
		goto ar
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hd {
		goto ar
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = he
	if he != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto bv
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bv:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	if aQ == hh {
		goto c6
	}
	if h == 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hi {
		goto as
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hj
	if hj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	if x == hk {
		goto at
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hl {
		goto at
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	if hm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	if ak == 0 {
		goto au
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hn {
		goto au
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ho
	if ho != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if A == 0 {
		dW = e
		dX = aQ
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		dW = e
		dX = aQ
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		aZ = e
		P = aQ
		goto u
	}
	jQ = e
	jR = aQ
	goto bh
cn:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gG <= gH {
		gI = gH
		goto co
	}
	b3 = 126
	b4 = gG
	goto W
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gM + 1
c7:
	gN = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	w = m.Env.PyObject_VectorcallMethod(m, lU, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto bw
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = 128
	if w == dk {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	lV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[62])))
	lW = m.G5
	if ah != lW {
		goto c8
	}
	lX = m.G5
	if w == lX {
		ai = 1
		goto b
	}
av:
	V = m.Env.PyObject_RichCompare(m, w, ah, int32(2))
	a = m.M
	if V == 0 {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	l6 = m.G26
	if V == l6 {
		goto bx
	}
	l7 = m.G14
	if V == l7 {
		goto bx
	}
	l8 = m.G5
	if V != l8 {
		goto c9
	}
bx:
	l9 = m.G26
	dp = base.B2i32(V == l9)
da:
	gR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gR {
		goto by
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gS
	if gS != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	gT = 0
	if gT <= dp {
		ai = dp
		goto b
	}
	b3 = dl
	b4 = gT
	goto W
c8:
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lY = m.G25
	if dm == lY {
		goto av
	}
	lZ = m.G27
	if dm != lZ {
		goto db
	}
	if w != ah {
		goto av
	}
	ai = 1
	goto b
db:
	l1 = m.G42
	if dm != l1 {
		goto av
	}
	if w == ah {
		ai = 1
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if dn != l2 {
		goto bz
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if l3 != l4 {
		goto bz
	}
	do = 1
	if dn == do {
		ai = do
		goto b
	}
	gQ = 16
	l5 = m.Env.Memcmp(m, w+gQ, ah+gQ, dn)
	a = m.M
	if l5 == 0 {
		ai = do
		goto b
	}
bz:
	ai = 0
	goto b
c9:
	ma = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dp = ma
	goto da
cV:
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if hI <= 1073741823 {
		goto dc
	}
	aT = c
	goto k
cY:
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY + 1
dd:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gZ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gZ + 1
de:
	md = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	x = ds
	A = md
	goto cZ
e:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hu
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b8 == hu {
		goto aw
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b9 == 0 {
		goto ax
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hx {
		goto ax
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hy
	if hy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ca == 0 {
		goto ay
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hz {
		goto ay
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hA
	if hA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	if ad != 0 {
		goto df
	}
	hB = 0
	W = hB
	i = hB
az:
	hE = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[57])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[58])))
	mq = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dy, mq)
	a = m.M
	if be == 0 {
		goto dg
	}
	hF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hF {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hF + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	am = be
	goto bm
c0:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto di
	}
	mg = m.G20
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, g3, mh)
	a = m.M
	if mi == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	du = Fn2594(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	if du == 0 {
		goto e
	}
	ab = du
	goto c2
c3:
	mm = m.Env.PyObject_GetAttr(m, ab, g4)
	a = m.M
	O = mm
	goto c4
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		goto e
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto e
c5:
	aO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g9 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = g9 + 1
dj:
	ha = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ha {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ha + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	dv = 2
	dw = b + 68
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = aO
	al = aP
	b5 = dv
	b6 = dw
	goto aq
c6:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hr == 0 {
		goto e
	}
	b7 = hr
	goto bt
df:
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hC + 1
dl:
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if aS == 0 {
		W = 0
		i = aR
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hD {
		W = aS
		i = aR
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hD + 1
	W = aS
	i = aR
	goto az
dg:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto bA
	}
	mr = m.G20
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, hG, ms)
	a = m.M
	if mt != 0 {
		goto dm
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hH
	jC = hH
	goto bk
bA:
	dz = Fn2594(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dz
	if dz != 0 {
		am = dz
		goto bm
	}
	goto bl
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
dc:
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		aT = c
		goto k
	}
	hK = c
	goto br
cT:
	cb = 0
	bu = aT
	bv = e
	bw = 138
	bx = cb
	by = cb
	bz = cb
	bA = cb
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
cN:
	mz = m.Env.PyObject_GetAttr(m, am, hM)
	a = m.M
	n = mz
	goto cO
am:
	mM = m.Env.PyErr_GivenExceptionMatches(m, i, n)
	a = m.M
	cd = mM
	goto al
bo:
	if hQ&67108864 == 0 {
		goto am
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= dE {
		goto dn
	}
	dK = 0
bB:
	cd = dK
	goto al
j:
	hW = bf
	goto cR
cP:
	dD = i
do:
	if dD == 0 {
		goto dp
	}
	hV = *(*int32)(unsafe.Add(a, uint32(dD)+128))
	if hV != n {
		dD = hV
		goto do
	}
	bf = hR
	goto j
cQ:
	dB = dA + 16
	dC = hS + -1
dq:
	hT = *(*int32)(unsafe.Add(a, uint32(dB)))
	hU = base.B2i32(hT == n)
	if hT == n {
		bf = hU
		goto j
	}
	if dC != 0 {
		dB = dB + 4
		dC = dC + -1
		goto dq
	}
	bf = hU
	goto j
dp:
	mF = m.G23
	bf = base.B2i32(n == mF)
	goto j
dn:
	dF = n + 16
	hX = dE
dr:
	mG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if i == mG {
		goto ds
	}
	hY = hX + -1
	if hY != 0 {
		dF = dF + 4
		hX = hY
		goto dr
	}
	dG = 0
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+dG<<2)))
	mH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto l
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if mJ&64 == 0 {
		goto l
	}
	cc = 1
	if i == aU {
		bg = cc
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dH == 0 {
		goto du
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if hZ < 1 {
		goto l
	}
	dI = dH + 16
	h0 = hZ
dv:
	mK = *(*int32)(unsafe.Add(a, uint32(dI)))
	if mK == aU {
		bg = cc
		goto m
	}
	h1 = h0 + -1
	if h1 == 0 {
		goto l
	}
	dI = dI + 4
	h0 = h1
	goto dv
ds:
	dK = 1
	goto bB
m:
	dK = bg
	goto bB
dw:
	bg = 0
	goto m
l:
	h3 = dG + 1
	if h3 != dE {
		dG = h3
		goto dt
	}
	goto dw
du:
	dJ = i
dx:
	if dJ == 0 {
		goto dy
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if h2 != aU {
		dJ = h2
		goto dx
	}
	bg = cc
	goto m
dy:
	mL = m.G23
	if aU == mL {
		bg = cc
		goto m
	}
	goto l
cS:
	ic = m.G1
	Fn2591(m, ic+5748, 131, ic+2886)
	a = m.M
	Fn2705(m, aa, b+88, b+84, b+80)
	a = m.M
	bh = 0
	cg = 134
	y = Fn2708(m, c, bh, bh)
	a = m.M
	if y == bh {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G27
	mQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[63])))
	if id != mP {
		goto dz
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dL&1 == 0 {
		goto dA
	}
	mR = m.Env.PyLong_FromLong(m, int32(-32))
	a = m.M
	j = mR
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto dB
	}
	ik = 0
	an = cg
	ao = ik
	ap = ik
	aq = y
	ar = e
	goto d
o:
	an = bo
	ao = bp
	ap = 0
	aq = bh
	ar = bq
	goto d
aA:
	bo = cg
	bp = 0
	bq = e
	goto o
dC:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ig != 0 {
		goto dD
	}
	ij = ii
dE:
	m0 = m.Env.PyLong_FromLong(m, ij+-32)
	a = m.M
	j = m0
	goto n
dz:
	mX = m.G25
	if id != mX {
		goto dF
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(y)+8))
	mY = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(-32)))
	a = m.M
	j = mY
	goto n
dA:
	ig = dL & 2
	ih = int32(uint32(dL) >> 3)
	if ih == 1 {
		goto dC
	}
	if ih != 2 {
		goto dG
	}
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	kA = n3<<30 | n4
	if ig != 0 {
		goto dH
	}
	kB = kA
dI:
	mS = m.Env.PyLong_FromLongLong(m, kB+-32)
	a = m.M
	j = mS
	goto n
dG:
	mT = m.G27
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+48))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	mW = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, y, ie)
	a = m.M
	j = mW
	goto n
dH:
	kB = 0 - kA
	goto dI
dF:
	mZ = m.Env.PyNumber_Subtract(m, y, ie)
	a = m.M
	j = mZ
	goto n
dD:
	ij = 0 - ii
	goto dE
dB:
	il = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m2 = m.G27
	if m1 != m2 {
		goto dJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if in&1 == 0 {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if io <= 1073741823 {
		goto dL
	}
	p = j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G27
	m9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[64])))
	if it != m8 {
		goto dM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dO&1 == 0 {
		goto dN
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iv {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = iv + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
dP:
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iz {
		goto bD
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iA
	if iA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bD:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ni = m.G27
	nj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[65])))
	if iB != ni {
		goto dQ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dP&1 == 0 {
		goto dR
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		o = aV
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iC + 1
	o = aV
bE:
	iH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iH {
		goto bF
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iI
	if iI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nu = m.G27
	nv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[66])))
	if nt != nu {
		goto dS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dQ&1 == 0 {
		goto dT
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iK + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	G = o
dV:
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iQ {
		goto bG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iR
	if iR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bG:
	if e == 0 {
		goto aC
	}
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iS {
		goto aC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iT
	if iT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iU
	iV = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[57])))
	dS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[58])))
	nE = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dS, nE)
	a = m.M
	if bj == iU {
		goto dW
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iW {
		X = bj
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iW + 1
	X = bj
bH:
	nI = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[59])))
	nJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if i0 == 0 {
		goto dX
	}
	nK = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, X, iZ)
	a = m.M
	B = nK
dY:
	bk = 135
	if B != 0 {
		goto dZ
	}
	an = bk
	ao = 0
	ap = X
	aq = bh
	ar = G
	goto d
bI:
	if 1073741823 < dN {
		p = ch
		goto aB
	}
	is = dN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		p = ch
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = ch
	goto aB
bJ:
	if dM == 0 {
		goto aA
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = m7
	ch = dM
	goto bI
dJ:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[67])))
	m6 = m.Env.PyNumber_And(m, j, m5)
	a = m.M
	dM = m6
	goto bJ
dK:
	iq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if in&2 == 0 {
		ir = iq
		goto d0
	}
	ir = 1073741824 - iq
d0:
	m3 = m.Env.PyLong_FromLong(m, ir&63)
	a = m.M
	dM = m3
	goto bJ
dL:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	dN = ip
	ch = j
	goto bI
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if bi != 0 {
		goto dP
	}
	iy = 0
	an = cg
	ao = iy
	ap = iy
	aq = p
	ar = e
	goto d
d1:
	ne = m.G27
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+48))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	nh = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, p, iu)
	a = m.M
	bi = nh
	goto v
dM:
	nb = m.G25
	if it != nb {
		goto d2
	}
	oa = *(*float64)(unsafe.Add(a, uint32(p)+8))
	nc = m.Env.PyFloat_FromDouble(m, base.F64_mul(oa, float64(4)))
	a = m.M
	bi = nc
	goto v
dN:
	if dO&-8 != 8 {
		goto d1
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dO&2 != 0 {
		goto d3
	}
	ix = iw
d4:
	na = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ix)<<2)
	a = m.M
	bi = na
	goto v
d3:
	ix = 0 - iw
	goto d4
d2:
	nd = m.Env.PyNumber_Multiply(m, p, iu)
	a = m.M
	bi = nd
	goto v
p:
	if aW == 0 {
		goto aA
	}
	o = aW
	goto bE
d5:
	iF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iD != 0 {
		goto d6
	}
	iG = iF
d7:
	ns = m.Env.PyLong_FromLong(m, iG+5)
	a = m.M
	aW = ns
	goto p
dQ:
	np = m.G25
	if iB != np {
		goto d8
	}
	ob = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nq = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(5)))
	a = m.M
	aW = nq
	goto p
dR:
	iD = dP & 2
	iE = int32(uint32(dP) >> 3)
	if iE == 1 {
		goto d5
	}
	if iE != 2 {
		goto d9
	}
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	kC = n5<<30 | n6
	if iD != 0 {
		goto ea
	}
	kD = kC
eb:
	nk = m.Env.PyLong_FromLongLong(m, kD+5)
	a = m.M
	aW = nk
	goto p
d9:
	nl = m.G27
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, F, aV)
	a = m.M
	aW = no
	goto p
ea:
	kD = 0 - kC
	goto eb
d8:
	nr = m.Env.PyNumber_Add(m, F, aV)
	a = m.M
	aW = nr
	goto p
d6:
	iG = 0 - iF
	goto d7
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if aX != 0 {
		G = aX
		goto dV
	}
	iP = 0
	an = cg
	ao = iP
	ap = iP
	aq = o
	ar = e
	goto d
ec:
	iN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iL != 0 {
		goto ed
	}
	dR = iN
ee:
	iO = base.I32_div_s(dR, int32(3))
	nC = m.Env.PyLong_FromLong(m, (iO*-3+dR)>>31+iO)
	a = m.M
	aX = nC
	goto w
dS:
	nB = m.Env.PyNumber_FloorDivide(m, o, iJ)
	a = m.M
	aX = nB
	goto w
dT:
	iL = dQ & 2
	iM = int32(uint32(dQ) >> 3)
	if iM == 1 {
		goto ec
	}
	if iM != 2 {
		goto ef
	}
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	kE = n7<<30 | n8
	if iL != 0 {
		goto eg
	}
	d6 = kE
eh:
	kF = base.I64_div_s(d6, int64(3))
	nw = m.Env.PyLong_FromLongLong(m, (kF*-3+d6)>>63+kF)
	a = m.M
	aX = nw
	goto w
ef:
	nx = m.G27
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+116))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, o, iJ)
	a = m.M
	aX = nA
	goto w
eg:
	d6 = 0 - kE
	goto eh
ed:
	dR = 0 - iN
	goto ee
bK:
	bo = 135
	bp = 0
	bq = G
	goto o
dW:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto ei
	}
	nF = m.G20
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, iX, nG)
	a = m.M
	if nH == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iY = Fn2594(m, dS)
	a = m.M
	if iY == 0 {
		goto bK
	}
	X = iY
	goto bH
dX:
	nL = m.Env.PyObject_GetAttr(m, X, iZ)
	a = m.M
	B = nL
	goto dY
dZ:
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bL:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i3)+56))
	if dT == 0 {
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if nM == 0 {
		goto bM
	}
	i4 = m.G5
	bl = m.Env.PySlice_New(m, i4, G, i4)
	a = m.M
	if bl == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bm = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i5 {
		goto bN
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = i6
	if i6 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bN:
	if bm == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nP = m.G32
	if nO == nP {
		goto ej
	}
	aY = 0
	bn = B
	jb = -2147483647
	jc = cM
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	nQ = Fn2583(m, bn, jc, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nQ
	if aY == 0 {
		goto aD
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jd {
		goto aD
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = je
	if je != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aD:
	jf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jf {
		goto bO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jg
	if jg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bO:
	jh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jh {
		goto bP
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ji
	if ji != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bP:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci != 0 {
		goto el
	}
	jF = bk
	jG = 0
	jH = G
	goto bi
bQ:
	aZ = G
	P = ci
	goto u
bM:
	nR = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nR
	nS = m.G1
	nT = m.G16
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+71358, b)
	a = m.M
	bo = bk
	bp = B
	bq = G
	goto o
ej:
	dU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < i7 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = i7 + 1
em:
	i8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < i8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = i8 + 1
en:
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto bR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ja
	if ja != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bR:
	aY = dV
	bn = dU
	jb = 2
	jc = b + 68
	goto ek
el:
	if h == 0 {
		goto aE
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jj {
		goto aE
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jk
	if jk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jl
	cj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == jl {
		goto aF
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jm {
		goto aF
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jn
	if jn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aF:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jo
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ck == jo {
		goto aG
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jp {
		goto aG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jq
	if jq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aG:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	cl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cl == jr {
		goto aH
	}
	js = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aH:
	ju = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ak
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jv
	if cm == jv {
		goto aI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jw {
		goto aI
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jx
	if jx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aI:
	if x == 0 {
		goto aJ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jy {
		goto aJ
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jz
	if jz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	if A == 0 {
		goto bQ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto bQ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jB
	if jB == 0 {
		jQ = G
		jR = ci
		goto bh
	}
	aZ = G
	P = ci
	goto u
ak:
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bg:
	nX = m.Env.PyList_Append(m, z, P)
	a = m.M
	if nX != -1 {
		U = c
		e = aZ
		Z = di
		h = P
		goto a0
	}
	goto bf
	goto bf
}
func Fn8354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kU, b, eo, kV, cl, ep, dj, eq, dk, er, kW, kX, dl, es, dm, et int32
	var cm, kY, kZ, k0, k1, k2, eu, dn, do, ev, k3, ew, ex, dp, aM, aN int32
	var k4, k5, k6, k7, ey, k8, k, aO, k9, ez, la, eA, lb, lc, D, eB int32
	var eC, eD, ld, le, cn, eE, dq, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var lf, dr, lg, bu, eO, eP, lh, li, lj, eQ, N, lk, eR, ll, eS, lm int32
	var ln, O, co, eT, eU, lo, lp, ds, dt, eV, eW, eX, eY, eZ, e0, aP int32
	var bv, e1, l, e2, e3, e4, e5, e6, lq, lr, e7, e8, cp, e9, ls, du int32
	var cq, fa, lt, fb, dv, fc, fd, bw, lu, lv, lw, lx, dw, fe, ff, fg int32
	var ly, lz, lA, cr, fh, cs, fi, dx, fj, fk, dy, fl, fm, bx, by, bz int32
	var fn, fo, x, fp, fq, lB, lC, ct, aQ, fr, lD, aR, lE, bA, fs, lF int32
	var lG, ft, fu, fv, fw, fx, fy, bB, fz, fA, fB, fC, fD, fE, c, h int32
	var g, lH, lI, lJ, lK, fF, fG, fH, fI, lL, dz, lM, bC, fJ, fK, lN int32
	var lO, lP, fL, P, lQ, fM, lR, fN, lS, lT, w, fO, fP, fQ, lU, lV int32
	var aS, dA, fR, fS, fT, lW, lX, lY, lZ, l4, l5, l6, l7, fU, fV, fW int32
	var fX, fY, l8, aT, aU, I, fZ, dB, l9, bD, ma, bE, f0, f1, mb, bF int32
	var f2, f3, f4, f5, mc, md, dC, dD, f6, f7, f8, f9, aV, ga, bG, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, d, gk, me, mf, aW, dE, gl, gm int32
	var gn, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, gp, gq int32
	var mt, aX, cu, ah, gr, dF, mu, gs, gt, bH, mv, e, gu, gv, gw, gx int32
	var dG, mw, mx, gy, gz, my, dH, mz, bI, gA, gB, mA, mB, mC, gC, Q int32
	var mD, mE, dI, dJ, gD, gE, gF, gG, bJ, aY, gH, gI, dK, i, gJ, gK int32
	var gL, gM, mF, gN, mG, gO, mH, mI, an, mJ, gP, gQ, gR, gS, bK, mK int32
	var gT, mL, gU, mM, mN, p, gV, gW, C, gX, gY, gZ, mO, mP, mQ, dL int32
	var mR, mS, mT, g0, mU, mV, g1, mW, mX, mY, ao, g2, mZ, m0, m1, g3 int32
	var g4, m2, m3, cv, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, m4, m5 int32
	var ai, m6, hf, m7, hg, m8, m9, R, cw, hh, hi, na, nb, dM, dN, hj int32
	var hk, hl, hm, bL, dO, hn, ho, hp, E, hq, hr, hs, ht, nc, nd, hu int32
	var bM, hv, hw, ne, nf, n, hx, hy, hz, hA, hB, hC, dP, ng, hD, nh int32
	var hE, ni, nj, F, hF, hG, nk, nl, hH, cx, hI, dQ, hJ, hK, hL, hM int32
	var hN, hO, nm, hP, nn, hQ, no, np, S, hR, hS, hT, nq, hU, nr, hV int32
	var ns, nt, aZ, hW, hX, nu, nv, cy, hY, hZ, h0, h1, h2, h3, dR, cz int32
	var nw, nx, h4, h5, ny, dS, nz, bN, h6, h7, nA, nB, nC, h8, T, nD int32
	var h9, nE, ia, nF, nG, U, bO, ib, ic, nH, nI, dT, dU, id, ie, ig int32
	var ih, a0, ii, bP, ij, nJ, ik, j, il, im, in, io, ip, iq, ir, dV int32
	var nK, nL, J, is, it, nM, nN, nO, nP, iu, iv, iw, dW, bQ, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, ix, iy, iz, nQ, iA, nR, iB, nS, nT int32
	var G, iC, iD, nU, nV, iE, f, iF, d6, iG, iH, iI, bR, iJ, iK, iL int32
	var iM, iN, iO, cA, nW, nX, iP, nY, cB, nZ, iQ, n0, n1, o, iR, d7 int32
	var K, iS, iT, n2, n3, n4, d8, n5, n6, n7, iU, n8, n9, iV, oa, ob int32
	var oc, ap, iW, od, oe, of, iX, iY, og, oh, cC, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, bS, oi, i7, oj, ok, H, i8, i9, cD, ol, om, cE, ja int32
	var d9, jb, jc, jd, je, jf, on, jg, oo, jh, op, oq, y, ji, aq, ea int32
	var jj, jk, or, os, ot, ou, ov, cF, jl, jm, jn, jo, jp, jq, jr, js int32
	var cG, ow, ox, oy, oz, oA, jt, ju, jv, jw, jx, eb, jy, jz, jA, jB int32
	var jC, ar, jD, jE, jF, oB, oC, cH, jG, jH, jI, jJ, jK, jL, jM, cI int32
	var cJ, cK, cL, cM, jN, z, A, B, jO, jP, jQ, jR, jS, jT, ec, jU int32
	var ed, cN, cO, aj, ak, jV, bT, bU, bV, jW, cP, q, r, s, t, u int32
	var v, jX, ee, ef, eg, jY, jZ, oD, oE, oF, oG, oH, al, eh, ei, ej int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, cQ int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ek, kf, kg, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, kh, ki, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, el, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, kj, kk, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, kl, km, bd, be, bf, ci, bg int32
	var bh, bi, bj, bk, am, kn, ko, kp, em, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, kq, kr, aE, aF, aG, aH, aI, aJ, aK, aL, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, en, kG, L, de, kH, kI int32
	var df, kJ, kK, cj, dg, oI, oJ, oK, dh, kL, kM, di, kN, kO, kP, ck int32
	var oL, oM, oN, kQ, kR, oO, oP, kS, kT int64
	var oQ, oR float64
	_, _, _, _, _, _, _ = k0, lx, lA, ms, oA, oH, oK
	kU = m.G0
	b = kU - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	eo = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kV
	oL = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oL
	if l3 == 0 {
		goto aa
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto k
	}
	if cl == 0 {
		goto aa
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bt
	case 1:
		goto ab
	case 2:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 68819
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 29040
	kY = m.G16
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, cm+106331, b+80)
	a = m.M
l:
	di = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if di == 0 {
		goto t
	}
	kN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kN {
		goto t
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kO
	if kO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
t:
	kP = m.G1
	Fn8159(m, kP+68796, 116, kP+1010)
	a = m.M
	ck = 0
m:
	m.G0 = b + 160
	return ck
k:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dh == 0 {
		goto l
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kL {
		goto l
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = kM
	if kM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg + 68819
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg + 29040
	oI = m.G16
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, dg+106331, b+112)
	a = m.M
	goto k
bw:
	cj = aM + 2
	goto f
bx:
	cj = aM + 3
	goto f
n:
	k8 = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if k8 != aO {
		goto by
	}
	k9 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[70])))
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if eA == 0 {
		goto bz
	}
	lb = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, k, ez)
	a = m.M
	D = lb
bA:
	eB = 118
	if D == 0 {
		en = eB
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eC + 1
bB:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	cn = m.Env.PyObject_VectorcallMethod(m, le, b+144, int32(-2147483647), eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto v
	}
	dq = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		eG = dq
		goto bC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto v
	}
	eG = eF
bC:
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if cn == 0 {
		en = eB
		goto u
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eI {
		goto ac
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eJ
	if eJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ac:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		L = eK
		goto e
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	L = eM
e:
	de = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if de == 0 {
		goto w
	}
	kH = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kH {
		goto w
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kI
	if kI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if df == 0 {
		ck = L
		goto m
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kJ {
		ck = L
		goto m
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kK
	if kK != 0 {
		ck = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	ck = L
	goto m
ad:
	eu = (2 - l2) & 3
	if eu == 0 {
		dp = l2
		goto bD
	}
	dn = l2
	do = b + 136 + l2<<2
	ev = eu
bE:
	k3 = *(*int32)(unsafe.Add(a, uint32(do)))
	if k3 == 0 {
		cj = dn
		goto f
	}
	ew = dn + 1
	ex = ev + -1
	if ex != 0 {
		dn = ew
		do = do + 4
		ev = ex
		goto bE
	}
	dp = ew
bD:
	if uint32(l2+1) < 3 {
		goto n
	}
	aM = dp
	aN = b + 136 + dp<<2
bF:
	k4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if k4 == 0 {
		cj = aM
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if k5 != 0 {
		goto bG
	}
	cj = aM + 1
	goto f
bt:
	k1 = m.G1
	k2 = Fn8325(m, l3, ep, b+144, b+136, l2, cl, k1+68819)
	a = m.M
	if k2 < 0 {
		goto k
	}
	goto ad
aa:
	if l2 != 2 {
		goto bv
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = et + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dm
	goto n
ab:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = er + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	kW = m.G1
	kX = Fn8325(m, l3, ep, b+144, b+136, l2, cl, kW+68819)
	a = m.M
	if kX < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ad
bu:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < eq {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = eq + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	goto ab
bG:
	k6 = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if k6 == 0 {
		goto bw
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if k7 == 0 {
		goto bx
	}
	ey = aM + 4
	if ey != 2 {
		aM = ey
		aN = aN + 16
		goto bF
	}
	goto n
u:
	kG = m.G1
	Fn8159(m, kG+68796, en, kG+1010)
	a = m.M
	L = 0
	goto e
by:
	eN = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[72])))
	dr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[73])))
	lg = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, lf, dr, lg)
	a = m.M
	if bu == 0 {
		goto bL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eO {
		N = bu
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eO + 1
	N = bu
ae:
	lk = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[74])))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if eS == 0 {
		goto bM
	}
	lm = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, N, eR)
	a = m.M
	O = lm
bN:
	if O != 0 {
		goto bO
	}
	co = 0
	ft = co
	fu = N
	fv = co
	fw = 120
	fx = co
	fy = co
bP:
	bB = 0
	dW = ft
	bQ = fu
	dX = bB
	dY = bB
	dZ = fv
	d0 = fw
	d1 = fx
	d2 = fy
	d3 = bB
	d4 = bB
	d5 = bB
af:
	ix = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ix {
		goto ag
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iy
	if iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ag:
	iz = 0
	a1 = dW
	a2 = iz
	a3 = dX
	a4 = dY
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d4
	bb = d5
	bc = iz
o:
	if a7 == 0 {
		bW = a1
		bX = a2
		bY = a3
		bZ = a4
		b0 = a5
		b1 = a6
		b2 = a8
		b3 = a9
		b4 = ba
		b5 = bb
		b6 = bc
		goto x
	}
	cR = a1
	cS = a2
	cT = a3
	cU = a4
	cV = a5
	cW = a6
	cX = a7
	cY = a8
	cZ = a9
	c0 = ba
	c1 = bb
	c2 = bc
bQ:
	kh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kh {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ki
	if ki != 0 {
		bW = cR
		bX = cS
		bY = cT
		bZ = cU
		b0 = cV
		b1 = cW
		b2 = cY
		b3 = cZ
		b4 = c0
		b5 = c1
		b6 = c2
		goto x
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bW = cR
	bX = cS
	bY = cT
	bZ = cU
	b0 = cV
	b1 = cW
	b2 = cY
	b3 = cZ
	b4 = c0
	b5 = c1
	b6 = c2
x:
	el = 0
	if bW == el {
		b7 = bX
		b8 = bY
		b9 = bZ
		ca = b0
		cb = b1
		cc = el
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b6
		goto y
	}
	as = bW
	at = bX
	au = bY
	av = bZ
	aw = b0
	ax = b1
	ay = el
	az = b2
	aA = b3
	aB = b4
	aC = b5
	aD = b6
p:
	kj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kj {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kk
	if kk != 0 {
		b7 = at
		b8 = au
		b9 = av
		ca = aw
		cb = ax
		cc = ay
		cd = az
		ce = aA
		cf = aB
		cg = aC
		ch = aD
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	b7 = at
	b8 = au
	b9 = av
	ca = aw
	cb = ax
	cc = ay
	cd = az
	ce = aA
	cf = aB
	cg = aC
	ch = aD
y:
	if ca == 0 {
		bd = b7
		be = b8
		bf = b9
		ci = cb
		bg = cc
		bh = cd
		bi = ce
		bj = cf
		bk = cg
		am = ch
		goto q
	}
	c3 = b7
	c4 = b8
	c5 = b9
	c6 = ca
	c7 = cb
	c8 = cc
	c9 = cd
	da = ce
	db = cf
	dc = cg
	dd = ch
bR:
	kl = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kl {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = km
	if km != 0 {
		bd = c3
		be = c4
		bf = c5
		ci = c7
		bg = c8
		bh = c9
		bi = da
		bj = db
		bk = dc
		am = dd
		goto q
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bd = c3
	be = c4
	bf = c5
	ci = c7
	bg = c8
	bh = c9
	bi = da
	bj = db
	bk = dc
	am = dd
q:
	if am == 0 {
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kn {
		goto z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ko
	if ko != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	kp = m.G1
	Fn8159(m, kp+68796, ci, kp+1010)
	a = m.M
	em = 0
	if bi == em {
		aE = em
		aF = bd
		aG = be
		aH = bf
		aI = bg
		aJ = bh
		aK = bj
		aL = bk
		goto A
	}
	bl = em
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
B:
	kq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kq {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kr
	if kr != 0 {
		aE = bl
		aF = bm
		aG = bn
		aH = bo
		aI = bp
		aJ = bq
		aK = bs
		aL = bt
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aE = bl
	aF = bm
	aG = bn
	aH = bo
	aI = bp
	aJ = bq
	aK = bs
	aL = bt
A:
	if aK == 0 {
		goto C
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ks {
		goto C
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kt
	if kt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if aG == 0 {
		goto D
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto D
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
D:
	if aL == 0 {
		goto E
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kw {
		goto E
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kx
	if kx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if aH == 0 {
		goto F
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ky {
		goto F
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kz
	if kz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
F:
	if aF == 0 {
		goto G
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kA {
		goto G
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kB
	if kB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kC {
		goto H
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kD
	if kD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if aJ == 0 {
		L = aE
		goto e
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kE {
		L = aE
		goto e
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kF
	if kF != 0 {
		L = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	L = aE
	goto e
bz:
	lc = m.Env.PyObject_GetAttr(m, k, ez)
	a = m.M
	D = lc
	goto bA
I:
	en = 120
	goto u
bL:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto bS
	}
	lh = m.G20
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eP, li)
	a = m.M
	if lj == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eQ = Fn8162(m, dr)
	a = m.M
	if eQ == 0 {
		goto I
	}
	N = eQ
	goto ae
bM:
	ln = m.Env.PyObject_GetAttr(m, N, eR)
	a = m.M
	O = ln
	goto bN
d:
	ek = 0
	kf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kf {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kg
	if kg != 0 {
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ek
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a1 = W
	a2 = X
	a3 = Y
	a4 = Z
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ek
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	goto o
ah:
	cQ = 0
	V = j7
	W = cQ
	X = j8
	Y = j9
	Z = ka
	aa = cQ
	ab = kb
	ac = cQ
	ad = kc
	ae = kd
	af = ke
	ag = cQ
	goto d
ai:
	j6 = 0
	j7 = j0
	j8 = j6
	j9 = j1
	ka = j6
	kb = j2
	kc = j3
	kd = j4
	ke = j5
	goto ah
J:
	ej = 0
	j0 = l
	j1 = ej
	j2 = eh
	j3 = ei
	j4 = ej
	j5 = ej
	goto ai
K:
	jY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jY {
		goto aj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jZ
	if jZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	oD = Fn8358(m)
	a = m.M
	if oD != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	oE = m.G1
	oF = m.G34
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+55460, b+64)
	a = m.M
bT:
	al = 0
	a1 = aQ
	a2 = al
	a3 = al
	a4 = al
	a5 = al
	a6 = 120
	a7 = eg
	a8 = al
	a9 = al
	ba = al
	bb = al
	bc = 0
	goto o
a:
	jX = m.G1
	Fn8159(m, jX+68796, q, jX+1010)
	a = m.M
	bl = 0
	bm = r
	bn = c
	bo = s
	bp = t
	bq = u
	br = h
	bs = g
	bt = v
	goto B
ak:
	cP = 0
	q = 121
	r = cP
	s = cP
	t = cP
	u = jW
	v = cP
	goto a
L:
	jW = 0
	goto ak
g:
	bV = 0
	as = bT
	at = bV
	au = c
	av = bV
	aw = bU
	ax = 121
	ay = bV
	az = bV
	aA = h
	aB = g
	aC = bV
	aD = 0
	goto p
al:
	j7 = ah
	j8 = gs
	j9 = c
	ka = 0
	kb = 122
	kc = h
	kd = g
	ke = d
	goto ah
c:
	jV = 0
	q = aj
	r = jV
	s = e
	t = jV
	u = ak
	v = d
	goto a
am:
	aj = 124
	ak = dG
	goto c
r:
	V = p
	W = 0
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = cN
	ad = h
	ae = g
	af = d
	ag = cO
	goto d
M:
	q = 126
	r = i
	s = e
	t = 0
	u = ed
	v = d
	goto a
an:
	jU = 0
	V = ec
	W = jU
	X = jR
	Y = c
	Z = e
	aa = jU
	ab = jS
	ac = jT
	ad = h
	ae = g
	af = d
	ag = ec
	goto d
ao:
	aj = 130
	ak = cz
	goto c
b:
	jO = m.G5
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		bl = jO
		bm = z
		bn = c
		bo = e
		bp = A
		bq = B
		br = h
		bs = g
		bt = d
		goto B
	}
	jQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jP + 1
	bl = jQ
	bm = z
	bn = c
	bo = e
	bp = A
	bq = B
	br = h
	bs = g
	bt = d
	goto B
ap:
	jN = 0
	z = jN
	A = jN
	B = j
	goto b
s:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	z = cK
	A = cL
	B = cM
	goto b
aq:
	jA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jA {
		goto ar
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	if jz != 0 {
		goto ap
	}
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jC + 1
bU:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar != 0 {
		goto bV
	}
	jD = 0
	bd = jD
	be = c
	bf = e
	ci = 132
	bg = jD
	bh = j
	bi = h
	bj = g
	bk = d
	am = j
	goto q
as:
	q = 135
	r = f
	s = e
	t = 0
	u = jy
	v = d
	goto a
N:
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = 0
	ab = d7
	ac = eb
	ad = h
	ae = g
	af = d
	ag = o
	goto d
at:
	jx = 0
	z = f
	A = jx
	B = jx
	goto b
au:
	q = 138
	r = f
	s = e
	t = 0
	u = jw
	v = d
	goto a
av:
	V = y
	W = y
	X = f
	Y = c
	Z = e
	aa = jt
	ab = 138
	ac = ju
	ad = h
	ae = g
	af = d
	ag = jv
	goto d
aw:
	ow = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ow
	ox = m.G1
	oy = m.G16
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_Format(m, oz, ox+71358, b)
	a = m.M
	j0 = ah
	j1 = c
	j2 = 122
	j3 = h
	j4 = g
	j5 = d
	goto ai
bW:
	nQ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[75])))
	nR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if iB == 0 {
		goto bX
	}
	nS = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, k, iA)
	a = m.M
	G = nS
bY:
	iC = 133
	if G == 0 {
		aj = iC
		ak = cz
		goto c
	}
	iD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iD {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iD + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	iE = 0
	f = m.Env.PyObject_VectorcallMethod(m, nV, b+144, int32(-2147483646), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iF {
		goto O
	}
	d6 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d6
	if d6 != 0 {
		iH = d6
		goto b0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG
b0:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iI
	if iI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if f == 0 {
		aj = iC
		ak = iE
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR < 1073741824 {
		goto b1
	}
	iJ = m.G5
	if f != iJ {
		goto P
	}
	iK = 0
	z = iJ
	A = iK
	B = iK
	goto b
h:
	lH = m.G26
	if c == lH {
		goto ax
	}
	lI = m.G14
	if c == lI {
		goto ax
	}
	lJ = m.G5
	if c != lJ {
		goto b2
	}
ax:
	lK = m.G26
	fH = base.B2i32(c == lK)
b3:
	if fH == 0 {
		goto b4
	}
	fI = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[72])))
	dz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[77])))
	lM = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dz, lM)
	a = m.M
	if bC == 0 {
		goto b5
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		P = bC
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fJ + 1
	P = bC
ay:
	lQ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[78])))
	lR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fN == 0 {
		goto b6
	}
	lS = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, P, fM)
	a = m.M
	w = lS
b7:
	if w != 0 {
		goto b8
	}
	bT = P
	bU = 0
	goto g
az:
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	c = fC
	h = fD
	g = fE
	goto h
b9:
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		c = bA
		h = aQ
		g = aR
		goto h
	}
	fB = x
	fC = bA
	fD = aQ
	fE = aR
	goto az
bO:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto aA
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	lo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lp = m.G32
	if lo == lp {
		goto ca
	}
	eZ = b + 148
	e0 = -2147483647
	aP = 0
	bv = O
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	e1 = 0
	l = Fn8152(m, bv, eZ, e0, e1)
	a = m.M
	if aP == e1 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	e4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e4 {
		goto aB
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e5
	if e5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if l == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lq = m.G13
	if e6 == lq {
		goto cc
	}
	lr = m.G11
	if e6 != lr {
		goto cd
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e7 != 3 {
		bw = e7
		goto aC
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e9 {
		du = e8
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e9 + 1
	ls = *(*int32)(unsafe.Add(a, uint32(l)+12))
	du = ls
ce:
	cq = *(*int32)(unsafe.Add(a, uint32(du)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fa {
		fb = du
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fa + 1
	lt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fb = lt
cf:
	dv = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fc <= 1073741823 {
		fk = fc
		dy = dv
		fl = cp
		fm = cq
		goto aD
	}
	bx = dv
	by = cp
	bz = cq
aE:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fn {
		c = bx
		h = by
		g = bz
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	if fo == 0 {
		fB = l
		fC = bx
		fD = by
		fE = bz
		goto az
	}
	c = bx
	h = by
	g = bz
	goto h
ca:
	ds = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eV + 1
cg:
	eW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eW {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eW + 1
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eZ = b + 144
	e0 = 2
	aP = dt
	bv = ds
	goto cb
ci:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(lC)+112))
	aQ = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aQ != 0 {
		goto cj
	}
	fr = 0
	ee = lB + 29040
	ef = fr
	eg = fr
	goto K
aH:
	eh = 120
	ei = 0
	goto J
cd:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto ci
	}
	goto aH
aD:
	*(*int32)(unsafe.Add(a, uint32(dy))) = fk + 1
	bx = dy
	by = fl
	bz = fm
	goto aE
ck:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fh + 1
cl:
	cs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fi = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fi + 1
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fj = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741824 <= fj {
		bx = dx
		by = cr
		bz = cs
		goto aE
	}
	fk = fj
	dy = dx
	fl = cr
	fm = cs
	goto aD
aC:
	if bw < 4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	lu = m.G1
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, lu+106415, b+32)
	a = m.M
	goto aH
cc:
	fd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fd == 3 {
		goto ck
	}
	bw = fd
	goto aC
cn:
	dw = 0
	fe = 120
	if bw < dw {
		eh = fe
		ei = dw
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	ff = m.G1
	if bw == 1 {
		goto co
	}
	fg = 29040
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff + fg
	ly = m.G34
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, ff+55460, b+48)
	a = m.M
	eh = fe
	ei = dw
	goto J
co:
	fg = 106951
	goto cp
cj:
	lD = m.G1
	aR = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aR == 0 {
		ee = lD + 106951
		ef = 1
		eg = 0
		goto K
	}
	lE = m.G1
	bA = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bA == 0 {
		ee = lE + 29040
		ef = 2
		eg = aR
		goto K
	}
	fs = 0
	lF = m.T0[ct].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lG = Fn8355(m, lF, 3)
	a = m.M
	if fs <= lG {
		goto b9
	}
	ft = aQ
	fu = bA
	fv = x
	fw = 120
	fx = aR
	fy = fs
	goto bP
b2:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fG < fF {
		jW = fF
		goto ak
	}
	fH = fG
	goto b3
R:
	gr = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gr)+56))
	if dF == 0 {
		goto aw
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mu == 0 {
		goto aw
	}
	gs = 0
	gt = m.G5
	bH = m.Env.PySlice_New(m, ah, gt, gt)
	a = m.M
	if bH == gs {
		goto al
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	e = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, aO, bH)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aI:
	if e == 0 {
		goto al
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto aJ
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gx
	if gx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	dG = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[79])))
	gy = Fn8356(m, h, mx)
	a = m.M
	if dG <= gy {
		goto cq
	}
	aj = 123
	ak = dG
	goto c
i:
	if aX != 0 {
		ah = aX
		goto R
	}
	cu = 0
	q = 122
	r = cu
	s = cu
	t = cu
	u = cu
	v = d
	goto a
cr:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gm != 0 {
		goto cs
	}
	gq = gp
ct:
	mt = m.Env.PyLong_FromLong(m, gq+9)
	a = m.M
	aX = mt
	goto i
aK:
	mo = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mo
	mp = m.G1
	mq = m.G16
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, mp+71358, b+16)
	a = m.M
	bT = I
	bU = w
	goto g
S:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	me = m.G27
	mf = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[80])))
	if gk != me {
		goto cu
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dE&1 == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gl {
		ah = aW
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gl + 1
	ah = aW
	goto R
T:
	fZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(fZ)+56))
	if dB == 0 {
		goto aK
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if l9 == 0 {
		goto aK
	}
	bD = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bD == 0 {
		bT = I
		bU = w
		goto g
	}
	ma = m.G5
	bE = m.Env.PySlice_New(m, bD, I, ma)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	if bE == 0 {
		bT = I
		bU = w
		goto g
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bF = m.T0[mb].(func(*base.Module, int32, int32) int32)(m, aO, bE)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f2 {
		goto aM
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f3
	if f3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	if bF == 0 {
		bT = I
		bU = w
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto aN
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aN:
	mc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	md = m.G32
	if mc == md {
		goto cw
	}
	aV = 0
	ga = b + 148
	bG = w
	gb = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	gc = 0
	gd = Fn8152(m, bG, ga, gb, gc)
	a = m.M
	if aV == gc {
		goto U
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ge {
		goto U
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf
	if gf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto aO
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gi {
		goto aP
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj
	if gj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aP:
	if gd == 0 {
		goto L
	}
	d = gd
	goto S
j:
	if aT != 0 {
		I = aT
		goto T
	}
	aU = 0
	c3 = aU
	c4 = c
	c5 = aU
	c6 = w
	c7 = 121
	c8 = aU
	c9 = aU
	da = h
	db = g
	dc = aU
	dd = aU
	goto bR
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fS != 0 {
		goto cz
	}
	fY = fX
cA:
	l8 = m.Env.PyLong_FromLong(m, fY+9)
	a = m.M
	aT = l8
	goto j
b4:
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		d = fU
		goto S
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	d = fW
	goto S
b5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cB
	}
	lN = m.G20
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fK, lO)
	a = m.M
	if lP == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fL = Fn8162(m, dz)
	a = m.M
	if fL == 0 {
		goto L
	}
	P = fL
	goto ay
b6:
	lT = m.Env.PyObject_GetAttr(m, P, fM)
	a = m.M
	w = lT
	goto b7
b8:
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aQ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G27
	lV = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[80])))
	if fQ != lU {
		goto cC
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dA&1 == 0 {
		goto cD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fR {
		I = aS
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fR + 1
	I = aS
	goto T
cC:
	l5 = m.G25
	if fQ != l5 {
		goto cE
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(oQ, float64(9)))
	a = m.M
	aT = l6
	goto j
cD:
	fS = dA & 2
	fT = int32(uint32(dA) >> 3)
	if fT == 1 {
		goto cy
	}
	if fT != 2 {
		goto cF
	}
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kQ = oM<<30 | oN
	if fS != 0 {
		goto cG
	}
	kR = kQ
cH:
	lW = m.Env.PyLong_FromLongLong(m, kR+9)
	a = m.M
	aT = lW
	goto j
cF:
	lX = m.G27
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, aS, c)
	a = m.M
	aT = l4
	goto j
cG:
	kR = 0 - kQ
	goto cH
cE:
	l7 = m.Env.PyNumber_Add(m, aS, c)
	a = m.M
	aT = l7
	goto j
cz:
	fY = 0 - fX
	goto cA
cw:
	dC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < f6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = f6 + 1
cI:
	f7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	aV = dD
	ga = b + 144
	bG = dC
	gb = 2
	goto cx
cu:
	ml = m.G25
	if gk != ml {
		goto cK
	}
	oR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oR, float64(9)))
	a = m.M
	aX = mm
	goto i
cv:
	gm = dE & 2
	gn = int32(uint32(dE) >> 3)
	if gn == 1 {
		goto cr
	}
	if gn != 2 {
		goto cL
	}
	oO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kS = oO<<30 | oP
	if gm != 0 {
		goto cM
	}
	kT = kS
cN:
	mg = m.Env.PyLong_FromLongLong(m, kT+9)
	a = m.M
	aX = mg
	goto i
cL:
	mh = m.G27
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, aW, c)
	a = m.M
	aX = mk
	goto i
cM:
	kT = 0 - kS
	goto cN
cK:
	mn = m.Env.PyNumber_Add(m, aW, c)
	a = m.M
	aX = mn
	goto i
cs:
	gq = 0 - gp
	goto ct
cq:
	if gy == 0 {
		goto cO
	}
	gz = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[72])))
	dH = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[81])))
	mz = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, my, dH, mz)
	a = m.M
	if bI == 0 {
		goto cP
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gA {
		Q = bI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gA + 1
	Q = bI
aS:
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mE = m.G32
	if mD == mE {
		goto cQ
	}
	bJ = Q
	aY = 0
	gH = b + 148
	gI = -2147483648
cR:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	i = Fn8152(m, bJ, gH, gI, dK)
	a = m.M
	if aY == dK {
		goto V
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
V:
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aT:
	if i != 0 {
		goto cS
	}
	aj = 124
	ak = 0
	goto c
cO:
	cz = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[82])))
	h4 = Fn8356(m, h, nx)
	a = m.M
	if cz <= h4 {
		goto cT
	}
	aj = 129
	ak = cz
	goto c
cP:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto cU
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gB, mB)
	a = m.M
	if mC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	gC = Fn8162(m, dH)
	a = m.M
	if gC == 0 {
		goto am
	}
	Q = gC
	goto aS
cQ:
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
cV:
	gE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < gE {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = gE + 1
cW:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto aU
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	bJ = dI
	aY = dJ
	gH = b + 144
	gI = 1
	goto cR
cS:
	mF = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[75])))
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gO == 0 {
		goto cX
	}
	mH = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, k, gN)
	a = m.M
	an = mH
cY:
	if an != 0 {
		goto cZ
	}
	gP = 0
c0:
	gQ = 0
	dW = 0
	bQ = i
	dX = c
	dY = e
	dZ = gP
	d0 = 124
	d1 = gQ
	d2 = gQ
	d3 = h
	d4 = g
	d5 = d
	goto af
cX:
	mI = m.Env.PyObject_GetAttr(m, k, gN)
	a = m.M
	an = mI
	goto cY
c1:
	gR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
	if bK == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	mK = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[83])))
	mL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if gU == 0 {
		goto c2
	}
	mM = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, i, gT)
	a = m.M
	p = mM
c3:
	if p != 0 {
		goto c4
	}
	hc = 0
c5:
	q = 125
	r = i
	s = e
	t = 0
	u = hc
	v = d
	goto a
cZ:
	mJ = m.Env.PyObject_SetItem(m, an, g, i)
	a = m.M
	if 0 <= mJ {
		goto c1
	}
	gP = an
	goto c0
c2:
	mN = m.Env.PyObject_GetAttr(m, i, gT)
	a = m.M
	p = mN
	goto c3
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hd {
		goto aW
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = he
	if he != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[84])))
	ai = Fn8151(m, m5)
	a = m.M
	if ai == 0 {
		ed = hb
		goto M
	}
	m6 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[85])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hg == 0 {
		goto c7
	}
	m8 = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ai, hf)
	a = m.M
	R = m8
c8:
	if R != 0 {
		goto c9
	}
	cw = 0
	cR = cw
	cS = i
	cT = c
	cU = e
	cV = cw
	cW = 126
	cX = ai
	cY = cw
	cZ = h
	c0 = g
	c1 = d
	c2 = cw
	goto bQ
c4:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gV + 1
da:
	gW = 125
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		gX = 0
		cN = gX
		cO = gX
		goto r
	}
	gY = 0
	gZ = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[86])))
	mP = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[87])))
	mQ = m.Env.PyDict_SetItem(m, C, mO, mP)
	a = m.M
	if mQ < gY {
		cN = gY
		cO = C
		goto r
	}
	dL = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[88])))
	mT = m.Env.PyDict_SetItem(m, C, mS, e)
	a = m.M
	if mT < dL {
		cN = dL
		cO = C
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mU = m.G9
	mV = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[89])))
	if g0 == mU {
		goto db
	}
	mW = m.G10
	if g0 != mW {
		goto dc
	}
db:
	mX = Fn8357(m, d, g1)
	a = m.M
	ao = mX
dd:
	if ao == 0 {
		cN = dL
		cO = C
		goto r
	}
	g2 = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[90])))
	m1 = m.Env.PyDict_SetItem(m, C, m0, ao)
	a = m.M
	if g2 <= m1 {
		goto de
	}
	V = p
	W = g2
	X = i
	Y = c
	Z = e
	aa = p
	ab = gW
	ac = ao
	ad = h
	ae = g
	af = d
	ag = C
	goto d
dc:
	mY = m.Env.PyObject_GetItem(m, d, g1)
	a = m.M
	ao = mY
	goto dd
de:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cv = m.Env.PyObject_VectorcallMethod(m, m3, b+144, int32(-2147483646), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g9 {
		goto a0
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ha
	if ha != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	hb = 0
	if cv != 0 {
		goto c6
	}
	hc = hb
	goto c5
c7:
	m9 = m.Env.PyObject_GetAttr(m, ai, hf)
	a = m.M
	R = m9
	goto c8
c9:
	hh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hh {
		goto a1
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hi
	if hi != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a1:
	na = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nb = m.G32
	if na == nb {
		goto df
	}
	bL = R
	dO = 0
	hn = b + 148
	ho = -2147483648
dg:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	E = Fn8152(m, bL, hn, ho, hp)
	a = m.M
	Fn8127(m, dO)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a2:
	if E != 0 {
		goto dh
	}
	ed = 0
	goto M
df:
	dM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hj {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hj + 1
di:
	hk = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hk {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hk + 1
dj:
	hl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hl {
		goto a3
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hm
	if hm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	bL = dM
	dO = dN
	hn = b + 144
	ho = 1
	goto dg
dh:
	hs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hs {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hs + 1
dk:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ht + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	hu = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nd, b+144, int32(-2147483644), hu)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto a4
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	if bM == 0 {
		jR = i
		jS = 126
		jT = hu
		ec = E
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	n = m.Env.PyObject_VectorcallMethod(m, nf, b+144, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto a5
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	hz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hz {
		goto a6
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hA
	if hA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a6:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hB {
		goto a7
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hC
	if hC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	dP = 0
	if n == dP {
		ed = dP
		goto M
	}
	ng = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[94])))
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if hE == 0 {
		goto dm
	}
	ni = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, k, hD)
	a = m.M
	F = ni
dn:
	hF = 127
	if F == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = dP
		v = d
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	hH = 0
	cx = m.Env.PyObject_VectorcallMethod(m, nl, b+144, int32(-2147483646), hH)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hI {
		goto X
	}
	dQ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		hK = dQ
		goto dp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto X
	}
	hK = hJ
dp:
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hL
	if hL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if cx == 0 {
		q = hF
		r = i
		s = e
		t = n
		u = hH
		v = d
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hM {
		goto a8
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hN
	if hN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a8:
	hO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hO + 1
dq:
	nm = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[94])))
	nn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if hQ == 0 {
		goto dr
	}
	no = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, k, hP)
	a = m.M
	S = no
ds:
	hR = 128
	hS = 0
	if S != 0 {
		goto dt
	}
	hT = 0
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = hT
	aA = h
	aB = g
	aC = d
	aD = hT
	goto p
dm:
	nj = m.Env.PyObject_GetAttr(m, k, hD)
	a = m.M
	F = nj
	goto dn
dr:
	np = m.Env.PyObject_GetAttr(m, k, hP)
	a = m.M
	S = np
	goto ds
dt:
	nq = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[96])))
	nr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if hV == 0 {
		goto du
	}
	ns = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, S, hU)
	a = m.M
	aZ = ns
dv:
	if aZ != 0 {
		goto dw
	}
	as = n
	at = i
	au = c
	av = e
	aw = hS
	ax = hR
	ay = n
	az = 0
	aA = h
	aB = g
	aC = d
	aD = S
	goto p
du:
	nt = m.Env.PyObject_GetAttr(m, S, hU)
	a = m.M
	aZ = nt
	goto dv
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hW {
		goto a9
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hX
	if hX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cy = m.Env.PyObject_VectorcallMethod(m, nv, b+144, int32(-2147483646), int32(0))
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hY {
		goto ba
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ
	if hZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto bb
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h1
	if h1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bb:
	if cy == 0 {
		q = 128
		r = i
		s = e
		t = n
		u = 0
		v = d
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if !(h2 <= 1073741823) {
		z = i
		A = n
		B = 0
		goto b
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = h3
	dR = 0
	if h3 == dR {
		cJ = cy
		cK = i
		cL = n
		cM = dR
		goto s
	}
	z = i
	A = n
	B = dR
	goto b
cT:
	if h4 == 0 {
		goto bW
	}
	h5 = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[72])))
	dS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[98])))
	nz = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dS, nz)
	a = m.M
	if bN == 0 {
		goto dx
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h6 {
		T = bN
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6 + 1
	T = bN
bc:
	nD = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[99])))
	nE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if ia == 0 {
		goto dy
	}
	nF = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, T, h9)
	a = m.M
	U = nF
dz:
	if U != 0 {
		goto dA
	}
	bO = 0
	as = T
	at = bO
	au = c
	av = e
	aw = bO
	ax = 130
	ay = bO
	az = bO
	aA = h
	aB = g
	aC = d
	aD = bO
	goto p
dx:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto dB
	}
	nA = m.G20
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, h7, nB)
	a = m.M
	if nC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	h8 = Fn8162(m, dS)
	a = m.M
	if h8 == 0 {
		goto ao
	}
	T = h8
	goto bc
dy:
	nG = m.Env.PyObject_GetAttr(m, T, h9)
	a = m.M
	U = nG
	goto dz
dA:
	ib = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ib {
		goto bd
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	if ic != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bd:
	nH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nI = m.G32
	if nH == nI {
		goto dC
	}
	a0 = 0
	ii = b + 148
	bP = U
	ij = -2147483646
dD:
	nJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nJ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	ik = 0
	j = Fn8152(m, bP, ii, ij, ik)
	a = m.M
	if a0 == ik {
		goto Y
	}
	il = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < il {
		goto Y
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = im
	if im != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	in = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
be:
	if j != 0 {
		goto dE
	}
	aj = 130
	ak = 0
	goto c
dC:
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(U)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < id {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = id + 1
dF:
	ie = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ie {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ie + 1
dG:
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ig {
		goto bf
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ih
	if ih != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	a0 = dU
	ii = b + 144
	bP = dT
	ij = 3
	goto dD
dE:
	ip = m.G5
	if j == ip {
		iq = 0
		z = iq
		A = iq
		B = ip
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ir + 1
dH:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	J = m.Env.PyObject_VectorcallMethod(m, nL, b+144, int32(-2147483647), dV)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < is {
		goto bg
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = it
	if it != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	if J == 0 {
		q = 131
		r = 0
		s = e
		t = dV
		u = j
		v = d
		goto a
	}
	nM = m.G26
	if J == nM {
		goto bh
	}
	nN = m.G14
	if J == nN {
		goto bh
	}
	nO = m.G5
	if J != nO {
		goto dI
	}
bh:
	nP = m.G26
	jz = base.B2i32(J == nP)
	goto aq
dI:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if iu <= iv {
		jz = iv
		goto aq
	}
	iw = 0
	dW = iu
	bQ = J
	dX = c
	dY = e
	dZ = iw
	d0 = 131
	d1 = iw
	d2 = j
	d3 = h
	d4 = g
	d5 = d
	goto af
bX:
	nT = m.Env.PyObject_GetAttr(m, k, iA)
	a = m.M
	G = nT
	goto bY
P:
	cA = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[101])))
	iP = Fn8356(m, h, nX)
	a = m.M
	if cA <= iP {
		goto dJ
	}
	q = 134
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
	if bR == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	iL = m.G5
	if f != iL {
		goto P
	}
	iM = 0
	z = iL
	A = iM
	B = iM
	goto b
bi:
	iN = m.G5
	if f != iN {
		goto P
	}
	iO = 0
	z = iN
	A = iO
	B = iO
	goto b
dJ:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iP == 0 {
		goto dK
	}
	nZ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[83])))
	if cB == 0 {
		goto dL
	}
	n0 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, iQ)
	a = m.M
	o = n0
dM:
	if o == 0 {
		jy = cA
		goto as
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iR + 1
dN:
	d7 = 135
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto dO
	}
	jR = f
	jS = d7
	jT = 0
	ec = o
	goto an
dK:
	oi = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[102])))
	if cB == 0 {
		goto dP
	}
	oj = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, f, i7)
	a = m.M
	H = oj
dQ:
	i8 = 137
	if H != 0 {
		goto dR
	}
	q = i8
	r = f
	s = e
	t = 0
	u = cA
	v = d
	goto a
dL:
	n1 = m.Env.PyObject_GetAttr(m, f, iQ)
	a = m.M
	o = n1
	goto dM
dO:
	iS = 0
	iT = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[86])))
	n3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[87])))
	n4 = m.Env.PyDict_SetItem(m, K, n2, n3)
	a = m.M
	if n4 < iS {
		eb = iS
		goto N
	}
	d8 = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[88])))
	n7 = m.Env.PyDict_SetItem(m, K, n6, e)
	a = m.M
	if n7 < d8 {
		eb = d8
		goto N
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n8 = m.G9
	n9 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[89])))
	if iU == n8 {
		goto dS
	}
	oa = m.G10
	if iU != oa {
		goto dT
	}
dS:
	ob = Fn8357(m, d, iV)
	a = m.M
	ap = ob
dU:
	if ap == 0 {
		eb = d8
		goto N
	}
	iW = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[90])))
	of = m.Env.PyDict_SetItem(m, K, oe, ap)
	a = m.M
	if iW <= of {
		goto dV
	}
	V = o
	W = K
	X = f
	Y = c
	Z = e
	aa = ap
	ab = d7
	ac = iW
	ad = h
	ae = g
	af = d
	ag = o
	goto d
dT:
	oc = m.Env.PyObject_GetItem(m, d, iV)
	a = m.M
	ap = oc
	goto dU
dV:
	iX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iX {
		goto bj
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iY
	if iY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	cC = m.Env.PyObject_VectorcallMethod(m, oh, b+144, int32(-2147483646), int32(0))
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bk:
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		goto bl
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	if cC == 0 {
		jy = 0
		goto as
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto at
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	bS = 0
	if i6 == bS {
		cJ = cC
		cK = f
		cL = bS
		cM = bS
		goto s
	}
	z = f
	A = bS
	B = bS
	goto b
dP:
	ok = m.Env.PyObject_GetAttr(m, f, i7)
	a = m.M
	H = ok
	goto dQ
dR:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i9 + 1
dW:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cD
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	cE = m.Env.PyObject_VectorcallMethod(m, om, b+144, int32(-2147483647), cD)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ja {
		goto Z
	}
	d9 = ja + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if d9 != 0 {
		jc = d9
		goto dX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jb {
		goto Z
	}
	jc = jb
dX:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jd
	if jd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if cE == 0 {
		q = i8
		r = f
		s = e
		t = 0
		u = cD
		v = d
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < je {
		goto bn
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jf
	if jf != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	on = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[83])))
	oo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if jh == 0 {
		goto dY
	}
	op = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, f, jg)
	a = m.M
	y = op
dZ:
	if y == 0 {
		jw = cD
		goto au
	}
	ji = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ji {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ji + 1
d0:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq != 0 {
		goto d1
	}
	ea = 0
	jt = ea
	ju = ea
	jv = ea
	goto av
dY:
	oq = m.Env.PyObject_GetAttr(m, f, jg)
	a = m.M
	y = oq
	goto dZ
d1:
	jj = 0
	jk = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[86])))
	os = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[103])))
	ot = m.Env.PyDict_SetItem(m, aq, or, os)
	a = m.M
	if !(jj <= ot) {
		jt = 0
		ju = jj
		jv = aq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	cF = m.Env.PyObject_VectorcallMethod(m, ov, b+144, int32(-2147483646), int32(0))
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jl {
		goto bo
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jm
	if jm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bo:
	jn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jn {
		goto bp
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jo
	if jo != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bp:
	jp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jp {
		goto bq
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jq
	if jq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	if cF == 0 {
		jw = 0
		goto au
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jr {
		goto at
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = js
	cG = 0
	if js != 0 {
		z = f
		A = cG
		B = cG
		goto b
	}
	cJ = cF
	cK = f
	cL = cG
	cM = cG
	goto s
bV:
	jE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jE {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jE + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d
	jF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jF {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jF + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ar
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	cH = m.Env.PyObject_VectorcallMethod(m, oC, b+144, int32(-2147483646), int32(0))
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jG {
		goto br
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jH
	if jH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	jI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	if cH == 0 {
		jK = 0
		q = 132
		r = jK
		s = e
		t = jK
		u = j
		v = d
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jL {
		goto ap
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jM
	cI = 0
	if jM != 0 {
		z = cI
		A = cI
		B = j
		goto b
	}
	cJ = cH
	cK = cI
	cL = cI
	cM = j
	goto s
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, b, a6, dm, ag, a7, aH, a8, aI, a9, dn, do, aJ, ba, aK, bb int32
	var ah, dp, dq, dr, ds, dt, bc, aL, aM, bd, du, be, bf, aN, B, C int32
	var dv, dw, dx, dy, bg, dz, ai, aO, t, aP, aj, dA, j, bh, bi, dB int32
	var P, bj, ak, o, p, dC, dD, aQ, bk, dE, l, aR, bl, dF, d, bm int32
	var bn, bo, bp, bq, br, dG, dH, c, bs, bt, aS, bu, bv, dI, bw, dJ int32
	var bx, dK, dL, u, by, aT, bz, bA, bB, al, Q, dM, dN, n, dO, am int32
	var dP, dQ, dR, bC, D, dS, dT, R, bD, bE, dU, dV, E, S, bF, bG int32
	var aU, aV, bH, bI, v, an, T, ao, F, bJ, bK, bL, bM, ap, bN, bO int32
	var bP, dW, aW, dX, U, bQ, bR, dY, dZ, d0, bS, q, d1, d2, aX, aY int32
	var bT, bU, bV, bW, G, V, bX, bY, d3, bZ, b0, b1, b2, b3, W, r int32
	var d4, d5, d6, d7, b4, b5, b6, b7, d8, b8, d9, ea, eb, b9, ca, aq int32
	var cb, ec, cc, ed, cd, ce, cf, cg, ch, ci, cj, ee, ef, eg, ck, cl int32
	var cm, cn, co, aZ, eh, ei, k, ej, X, ek, el, em, a0, cp, en, w int32
	var eo, ar, ep, eq, er, cq, s, cr, es, et, cs, eu, ev, ct, cu, cv int32
	var cw, cx, Y, cy, cz, cA, cB, cC, ew, ex, Z, aa, cD, cE, a1, a2 int32
	var cF, cG, x, as, ab, at, H, cH, cI, cJ, cK, au, cL, cM, cN, cO int32
	var cP, cQ, I, J, K, cR, cS, cT, e, f, g, h, i, cU, cV, av int32
	var aw, ax, ay, az, aA, cW, cX, a3, ac, a4, cY, ad, aB, cZ, c0, c1 int32
	var c2, c3, c4, c5, a5, L, N, O, c6, c7, y, z, A, c8, c9, da int32
	var db, aC, dc, dd, aD, de, df, ae, aE, ey, ez, eA, aF, dg, dh, aG int32
	var di, dj, dk, af int32
	var eB int64
	_, _ = dr, eA
	dl = m.G0
	b = dl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	eB = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eB
	if l3 == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto y
	}
	a7 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto z
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 63410
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 29040
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ah+106331, b)
	a = m.M
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
h:
	dk = m.G1
	Fn10294(m, dk+63373, 335, dk+2132)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 63410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 29040
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, aE+106331, b+32)
	a = m.M
	goto d
ac:
	ae = B + 2
	goto c
ad:
	ae = B + 3
	goto c
g:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto ae
	}
	aP = 0
	av = aO
	aw = aP
	ax = aP
	ay = 336
	az = aP
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto j
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	if cX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	a3 = av
	ac = aw
	a4 = ax
	cY = ay
	ad = az
af:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
k:
	if ad == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	if ac == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
m:
	c5 = m.G1
	Fn10294(m, c5+63373, cY, c5+2132)
	a = m.M
	a5 = 0
	if t == a5 {
		y = a3
		z = a5
		A = a4
		goto n
	}
	L = a3
	N = a5
	O = a4
o:
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		y = L
		z = N
		A = O
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		y = L
		z = N
		A = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = L
	z = N
	A = O
n:
	if y == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		af = z
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		af = z
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		af = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	af = z
	goto f
A:
	bc = (2 - l2) & 3
	if bc == 0 {
		aN = l2
		goto ag
	}
	aL = l2
	aM = b + 64 + l2<<2
	bd = bc
ah:
	du = *(*int32)(unsafe.Add(a, uint32(aM)))
	if du == 0 {
		ae = aL
		goto c
	}
	be = aL + 1
	bf = bd + -1
	if bf != 0 {
		aL = be
		aM = aM + 4
		bd = bf
		goto ah
	}
	aN = be
ag:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aN
	C = b + 64 + aN<<2
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if dv == 0 {
		ae = B
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dw != 0 {
		goto aj
	}
	ae = B + 1
	goto c
Z:
	ds = m.G1
	dt = Fn10386(m, l3, a7, b+80, b+64, l2, ag, ds+63410)
	a = m.M
	if dt < 0 {
		goto d
	}
	goto A
y:
	if l2 != 2 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ba {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ba + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	goto g
z:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a9 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a9 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	dn = m.G1
	do = Fn10386(m, l3, a7, b+80, b+64, l2, ag, dn+63410)
	a = m.M
	if do < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto A
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a8 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto z
aj:
	dx = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dx == 0 {
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dy == 0 {
		goto ad
	}
	bg = B + 4
	if bg != 2 {
		B = bg
		C = C + 16
		goto ai
	}
	goto g
ae:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	dA = m.G9
	j = Fn10286(m, dA, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		bh = m.G1
		Fn10294(m, bh+63373, 337, bh+2132)
		a = m.M
		bi = 0
		L = aj
		N = bi
		O = bi
		goto o
	}
	dB = m.Env.PyDict_Size(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	if P == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bj = b + 84
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	o = ak
	p = ak
ao:
	dC = m.Env.PyDict_Size(m, j)
	a = m.M
	if dB != dC {
		goto ap
	}
	dD = m.Env.PyDict_Next(m, j, b+108, b+80, b+72)
	a = m.M
	if dD == 0 {
		goto aq
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		l = aQ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = dE
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		d = aR
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
	dF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = dF
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if o == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bq + 1
at:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = m.Env.PyObject_VectorcallMethod(m, dH, b+80, int32(-2147483647), br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	if c != 0 {
		goto au
	}
	e = l
	f = aS
	g = d
	h = 338
	i = 0
a:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		av = e
		aw = f
		ax = g
		ay = h
		az = i
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		av = e
		aw = f
		ax = g
		ay = h
		az = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	av = e
	aw = f
	ax = g
	ay = h
	az = i
	goto i
C:
	cT = 0
	e = c
	f = cT
	g = d
	h = cS
	i = cT
	goto a
D:
	e = c
	f = aT
	g = d
	h = 341
	i = 0
	goto a
b:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	e = c
	f = cR
	g = d
	h = J
	i = K
	goto a
E:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	I = b + 104
	J = cQ
	K = 0
	goto b
F:
	eo = m.G1
	ar = m.Env.PyObject_Repr(m, d)
	a = m.M
	if ar != 0 {
		goto av
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
aw:
	e = c
	f = cp
	g = d
	h = 344
	i = 0
	goto a
G:
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cm {
		goto H
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	if cl == co {
		goto ax
	}
	aZ = 342
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[108])))
	k = Fn10284(m, ei)
	a = m.M
	if k != 0 {
		goto ay
	}
	e = c
	f = W
	g = d
	h = aZ
	i = 0
	goto a
ap:
	ee = m.G1
	ef = m.G6
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+49159)
	a = m.M
	ck = 0
	e = o
	f = ck
	g = p
	h = 337
	i = ck
	goto a
az:
	ci = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	cj = 340
	if ci != 0 {
		I = bN
		J = cj
		K = ap
		goto b
	}
	cP = F
	cQ = cj
	goto E
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto I
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	d8 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < b8 {
		goto aA
	}
	d9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(d9))) = b8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[109])))
	b9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = 0
	aq = m.Env.PyObject_VectorcallMethod(m, eb, b+80, int32(-2147483645), ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cb {
		goto J
	}
	ec = m.G9
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = cc
	if cc != 0 {
		goto J
	}
	ed = m.G9
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aq != 0 {
		goto aB
	}
	a3 = o
	ac = ca
	a4 = p
	cY = 345
	ad = 0
	goto af
au:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dI = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[110])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bx == 0 {
		goto aC
	}
	dK = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, ai, bw)
	a = m.M
	u = dK
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	by = 339
	if u != 0 {
		goto aE
	}
	e = c
	f = aS
	g = d
	h = by
	i = 0
	goto a
aC:
	dL = m.Env.PyObject_GetAttr(m, ai, bw)
	a = m.M
	u = dL
	goto aD
aE:
	aT = 0
	bz = m.Env.PySequence_Contains(m, u, c)
	a = m.M
	if !(aT <= bz) {
		e = c
		f = aT
		g = d
		h = by
		i = 0
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bz != 0 {
		goto aF
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	Q = 340
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[108])))
	n = Fn10284(m, dN)
	a = m.M
	if n != 0 {
		goto aG
	}
	e = c
	f = al
	g = d
	h = Q
	i = 0
	goto a
aF:
	bP = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	aW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[112])))
	dX = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dW, aW, dX)
	a = m.M
	if U == 0 {
		goto aH
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		q = U
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ + 1
	q = U
M:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	G = 0
	V = q
	bX = -2147483646
	bY = bj
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	d3 = Fn10286(m, V, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d3
	if G == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
N:
	b3 = 341
	W = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r != 0 {
		goto aK
	}
	e = c
	f = W
	g = d
	h = b3
	i = 0
	goto a
aG:
	dO = m.G1
	am = m.Env.PyObject_Repr(m, c)
	a = m.M
	if am == 0 {
		e = c
		f = al
		g = d
		h = Q
		i = n
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[113])))
	dQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dR = m.G33
	if dQ == dR {
		D = am
		goto aL
	}
	bC = Fn10404(m, am, dP)
	a = m.M
	if bC == 0 {
		e = c
		f = al
		g = d
		h = Q
		i = n
		goto a
	}
	D = bC
aL:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[114])))
	R = m.Env.PyUnicode_Concat(m, dT, D)
	a = m.M
	if R == 0 {
		e = c
		f = D
		g = d
		h = Q
		i = n
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dV = m.G32
	if dU == dV {
		goto aM
	}
	v = n
	an = -2147483647
	T = 0
	ao = bj
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	F = Fn10286(m, v, ao, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	Fn10268(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if F == 0 {
		cS = Q
		goto C
	}
	ap = 0
	Fn10325(m, F, ap, ap)
	a = m.M
	bN = b + 104
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if bO <= 1073741823 {
		goto az
	}
	I = bN
	J = 340
	K = ap
	goto b
aM:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bF + 1
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
aO:
	aU = 2
	aV = b + 80
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		v = S
		an = aU
		T = E
		ao = aV
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		v = S
		an = aU
		T = E
		ao = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = S
	an = aU
	T = E
	ao = aV
	goto w
aH:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aP
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bR, dZ)
	a = m.M
	if d0 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bS = Fn10287(m, aW)
	a = m.M
	if bS == 0 {
		goto D
	}
	q = bS
	goto M
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bU + 1
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	G = aY
	V = aX
	bX = 3
	bY = b + 80
	goto aJ
aK:
	d4 = m.G26
	if r == d4 {
		goto S
	}
	d5 = m.G14
	if r == d5 {
		goto S
	}
	d6 = m.G5
	if r != d6 {
		goto aS
	}
S:
	d7 = m.G26
	cl = base.B2i32(r == d7)
	goto G
aS:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if b4 <= b5 {
		cl = b5
		goto G
	}
	e = c
	f = 0
	g = d
	h = b3
	i = b4
	goto a
aB:
	cd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		L = o
		N = cf
		O = p
		goto o
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	L = o
	N = ch
	O = p
	goto o
ax:
	cp = 0
	en = m.Env.PyDict_SetItem(m, t, c, d)
	a = m.M
	if cp <= en {
		o = c
		p = d
		goto ao
	}
	goto aw
ay:
	ej = m.G1
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X == 0 {
		I = b + 100
		J = 343
		K = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[113])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+4))
	em = m.G33
	if el == em {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
		w = X
		goto F
	}
	a0 = Fn10404(m, X, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	if a0 != 0 {
		w = a0
		goto F
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
av:
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[113])))
	eq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	er = m.G33
	if eq == er {
		s = ar
		goto U
	}
	cq = Fn10404(m, ar, ep)
	a = m.M
	if cq != 0 {
		s = cq
		goto U
	}
	e = c
	f = W
	g = d
	h = 343
	i = k
	goto a
U:
	cr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	cs = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	eu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cu = 25
	cv = 31
	cw = 2
	cx = 7
	Y = Fn10405(m, b+80, 4, eu+ev+47, ct<<(uint(cu)%32)>>(uint(cv)%32)+int32(uint32(ct)>>(uint(cw)%32))&cx|(cs<<(uint(cu)%32)>>(uint(cv)%32)+int32(uint32(cs)>>(uint(cw)%32))&cx))
	a = m.M
	if Y == 0 {
		e = c
		f = s
		g = d
		h = aZ
		i = k
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto W
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	ew = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ex = m.G32
	if ew == ex {
		goto aT
	}
	x = k
	as = -2147483647
	ab = cA
	at = b + 76
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	H = Fn10286(m, x, at, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	Fn10268(m, ab)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if H == 0 {
		cS = aZ
		goto C
	}
	au = 0
	Fn10325(m, H, au, au)
	a = m.M
	cL = b + 104
	cM = *(*int32)(unsafe.Add(a, uint32(H)))
	if cM <= 1073741823 {
		goto aU
	}
	I = cL
	J = 342
	K = au
	goto b
aT:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE + 1
aW:
	a1 = 2
	a2 = b + 72
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		x = Z
		as = a1
		ab = aa
		at = a2
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		x = Z
		as = a1
		ab = aa
		at = a2
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = Z
	as = a1
	ab = aa
	at = a2
	goto x
aU:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cN
	cO = 342
	if cN != 0 {
		I = cL
		J = cO
		K = au
		goto b
	}
	cP = H
	cQ = cO
	goto E
}
