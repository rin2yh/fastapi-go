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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 51677
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 107829
	j3 = m.G16
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+107209, b+240)
	a = m.M
f:
	dI = m.G1
	Fn780(m, dI+51650, 1388, dI+2244)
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
	Fn780(m, jL+51650, ah, jL+2244)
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
	jX = Fn927(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+51677, ck)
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
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 51677
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 107829
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+107209, b+272)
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
	eG = 29282
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G34
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+56032, b+224)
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
	kt = m.Env.PyErr_Format(m, ks, kq+107293, b+192)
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
	eu = 29282
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G34
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+56032, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 107829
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
	eG = 107829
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
	jf = 29282
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+56032, b+128)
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
	fI = 29282
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G34
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+56032, b+176)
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
	k6 = m.Env.PyErr_Format(m, k5, k3+107293, b+144)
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
	fu = 29282
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+56032, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 107829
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
	fI = 107829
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
	gy = 29282
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G34
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+56032, b+80)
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
	lu = m.Env.PyErr_Format(m, lt, lr+107293, b+48)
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
	gk = 29282
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+56032, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 107829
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
	gy = 107829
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
	Fn780(m, bP+51650, 1400, bP+2244)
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
	ml = m.Env.PyErr_Format(m, mk, mi+107293, b+96)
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
	hG = 29282
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G34
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+56032, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 107829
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
	iS = 29282
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+56032, b+32)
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
	mX = m.Env.PyErr_Format(m, mW, mU+107293, b)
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
	iF = 29282
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+56032, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 107829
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
	iS = 107829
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
	jf = 107829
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
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL + 44885
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL + 107829
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bL+107209, b+256)
	a = m.M
e:
	j3 = m.G1
	Fn780(m, j3+44858, 1806, j3+2244)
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
	Fn780(m, jP+44858, cp, jP+2244)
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
	Fn780(m, jg+44858, i, jg+2244)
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
	Fn780(m, dO+44858, 1810, dO+2244)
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
	j7 = Fn927(m, l3, l1+l2<<2, b+312, cv, b+308, l2, ct, j6+44885, cv)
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
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bJ + 44885
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bJ + 107829
	j8 = m.G16
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, bJ+107209, b+288)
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
	jd = 29282
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jc + jd
	os = m.G34
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jc+56032, b+240)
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
	i6 = 29282
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i5 + i6
	on = m.G34
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, i5+56032, b+192)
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
	iY = 29282
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iX + iY
	oj = m.G34
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, iX+56032, b+80)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = dZ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kG
		kH = m.G16
		kI = *(*int32)(unsafe.Add(a, uint32(kH)))
		kJ = m.Env.PyErr_Format(m, kI, dZ+29047, b)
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
	lf = m.Env.PyErr_Format(m, le, lc+107293, b+208)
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
	eP = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eO + eP
	li = m.G34
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, eO+56032, b+224)
	a = m.M
	ll = m.G5
	G = d
	H = p
	I = ll
	J = cK
	K = eN
	goto c
cC:
	eP = 107829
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ
		lK = m.G16
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, fk+29047, b+16)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f3 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
		mo = m.G16
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, f3+29047, b+96)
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
	mG = m.Env.PyErr_Format(m, mF, mD+107293, b+160)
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
	gH = 29282
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG + gH
	mH = m.G34
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gG+56032, b+176)
	a = m.M
	b5 = g
	b6 = c
	b7 = q
	b8 = c9
	b9 = gF
	goto r
du:
	gH = 107829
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
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = hc + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = m2
		m3 = m.G16
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, hc+29047, b+112)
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
	nj = m.Env.PyErr_Format(m, ni, ng+10760, b+144)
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
	ns = m.Env.PyErr_Format(m, nr, np+10760, b+128)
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
	nV = m.Env.PyErr_Format(m, nU, nS+107293, b+48)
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
	io = 29282
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in + io
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, in+56032, b+64)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = im
	aj = w
	goto d
d3:
	io = 107829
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
	n8 = m.Env.PyErr_Format(m, n7, n5+10760, b+32)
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
	iY = 107829
	goto bS
bO:
	i6 = 107829
	goto bP
bM:
	jd = 107829
	goto bN
}
func Fn1151(m *base.Module, l0 int32) int32 {
	a := m.M
	var dh, j8, b, di, dj, j9, b5, ka, aN, dk, dl, kb, kc, kd, dm, b6 int32
	var ab, ke, kf, br, b7, dn, do, dp, dq, aO, at, dr, ds, dt, c, du int32
	var dv, dw, dx, dy, b8, aP, kg, kh, ki, kj, dz, dA, dB, kk, dC, kl int32
	var dD, km, kn, q, aQ, am, dE, ko, b9, kp, aR, dF, dG, kq, kr, ks int32
	var dH, O, kt, dI, ku, dJ, kv, kw, F, dK, dL, kx, ky, bs, ca, dM int32
	var dN, dO, dP, dQ, au, aS, dR, kz, kA, G, dS, dT, dU, dV, cb, kB int32
	var kC, dW, bt, dX, kD, dY, kE, kF, kG, cc, bu, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aT, ac, kH, cd, an, kI, d7, ce, d8, cf, d9, kJ, ao int32
	var r, s, ea, eb, kK, cg, kL, aU, ec, ed, kM, kN, kO, ch, ci, cj int32
	var ad, kP, kQ, bv, bw, ee, ef, eg, eh, aV, ei, av, ej, j, ek, el int32
	var bx, em, en, eo, kR, kS, ep, eq, by, er, kT, es, bz, et, eu, aW int32
	var kU, kV, kW, kX, ck, ev, ew, kY, kZ, k0, cl, aX, ex, aY, ey, cm int32
	var cn, ez, eA, eB, t, eC, eD, co, k1, cp, ae, aZ, eE, eF, eG, eH int32
	var k2, eI, eJ, k3, k4, k5, k6, k7, eK, eL, k, af, eM, eN, k8, k9 int32
	var eO, bA, eP, la, eQ, lb, lc, ld, cq, bB, eR, eS, le, eT, lf, eU int32
	var lg, lh, z, bC, eV, cr, li, lj, A, eW, cs, eX, eY, eZ, e0, e1 int32
	var lk, ll, ap, e2, ct, e3, e4, e5, cu, lm, e6, ln, e7, lo, lp, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, a0, a1, cv, B, C int32
	var bD, fk, fl, fm, fn, bE, fo, fp, fq, fr, ag, cw, fs, aw, ft, ax int32
	var fu, P, g, fv, lq, cx, lr, a2, fw, fx, ls, lt, lu, fy, Q, lv int32
	var fz, lw, fA, lx, ly, h, fB, fC, fD, lz, lA, lB, lC, fE, lD, fF int32
	var cy, fG, cz, cA, fH, fI, cB, fJ, lE, a3, fK, cC, cD, fL, lF, fM int32
	var cE, ay, lG, lH, lI, bF, cF, fN, cG, fO, lJ, fP, cH, fQ, lK, fR int32
	var a4, cI, lL, bG, fS, fT, lM, lN, bH, fU, fV, fW, fX, fY, fZ, ah int32
	var cJ, f0, lO, f1, lP, lQ, i, f2, lR, cK, lS, a5, f3, f4, lT, lU int32
	var lV, f5, R, lW, f6, lX, f7, lY, lZ, D, f8, f9, l1, az, ga, l2 int32
	var l3, cL, ai, gb, gc, gd, ge, l4, l5, gf, l6, l7, l8, l9, ma, mb int32
	var cM, cN, gg, gh, gi, gj, gk, aA, a6, gl, H, gm, gn, gp, gq, gr int32
	var gs, mc, md, gt, bI, gu, me, gv, mf, mg, mh, gw, bJ, gx, gy, gz int32
	var gA, gB, gC, gD, bK, gE, gF, gG, bL, gH, gI, gJ, bM, gK, gL, gM int32
	var bN, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, I, n, mi, mj int32
	var mk, ml, gY, gZ, cO, g0, d, o, mm, mn, mo, mp, g1, g2, g3, mq int32
	var g4, mr, g5, ms, mt, cP, a7, aq, g6, g7, mu, cQ, mv, a8, g8, g9 int32
	var mw, mx, my, ha, S, mz, hb, mA, hc, mB, mC, T, hd, he, hf, mD int32
	var mE, bO, cR, hg, hh, hi, hj, hk, a9, hl, hm, mF, mG, mH, bP, hn int32
	var ho, hp, hq, U, J, mI, mJ, hr, bQ, hs, mK, ht, mL, mM, mN, cS int32
	var bR, hu, hv, hw, hx, hy, hz, aB, aC, bS, hA, mO, cT, mP, ba, hB int32
	var hC, mQ, mR, mS, hD, cU, bb, bT, hE, hF, hG, hH, hI, hJ, hK, mT int32
	var cV, mU, bc, hL, hM, mV, mW, mX, hN, K, cW, cX, cY, hO, mY, mZ int32
	var m0, bU, cZ, hP, hQ, hR, hS, hT, hU, bd, hV, m1, m2, m3, bV, hW int32
	var hX, c0, hY, hZ, h0, h1, c1, V, m4, m5, h2, bW, h3, m6, h4, m7 int32
	var m8, m9, h5, bX, h6, h7, h8, h9, ia, ib, ic, id, ie, na, nb, nc int32
	var nd, ne, ig, nf, ng, c2, ih, ii, ij, nh, c3, ni, be, ik, il, nj int32
	var nk, nl, im, c4, in, io, aj, nm, nn, bY, c5, ip, iq, ir, is, it int32
	var bf, aD, iu, l, iv, iw, ix, iy, bg, ak, iz, no, np, iA, iB, bh int32
	var iC, nq, iD, c6, iE, iF, bi, nr, ns, nt, nu, c7, iG, iH, nv, nw int32
	var nx, bj, iI, c8, iJ, iK, iL, c9, bk, bl, iM, u, iN, iO, da, ny int32
	var db, aE, bm, iP, iQ, iR, dc, nz, iS, iT, nA, nB, nC, iU, nD, nE int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, p, bn, W, i5, i6, i7 int32
	var i8, i9, nF, nG, ja, bZ, jb, nH, jc, nI, nJ, nK, jd, b0, je, jf int32
	var jg, jh, dd, e, f, ji, jj, jk, jl, jm, jn, de, jo, df, dg, jp int32
	var jq, jr, js, jt, aF, aG, aH, aI, aJ, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b1, jC, jD, jE, jF, jG, jH, ar, as, jI, jJ, jK, jL, jM, jN int32
	var L, v, w, E, x, N, X, y, b2, jO, jP, jQ, jR, b3, jS, jT int32
	var jU, jV, b4, jW, jX, jY, jZ, j0, j1, j2, nL, aK, aL, bo, bp, aM int32
	var j3, Y, Z, aa, j4, j5, al, bq, j6, j7 int32
	_, _, _, _, _, _, _, _, _ = kX, k0, k5, lN, l9, ne, nu, nx, nC
	dh = 0
	j8 = m.G0
	b = j8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bA:
	dj = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21])))
	ka = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b5, ka)
	a = m.M
	if aN == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = aN
bD:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kf = m.G32
	if ke == kf {
		goto bE
	}
	aO = ab
	at = 0
	dr = -2147483648
	ds = b + 124
bF:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	c = Fn772(m, aO, ds, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if at == dt {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	if c != 0 {
		goto bG
	}
	b8 = dy
al:
	aP = 0
	L = l0
	v = aP
	w = b8
	E = aP
	x = aP
	N = aP
	X = 2794
	y = aP
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == 0 {
		goto v
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jO {
		goto v
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jP
	if jP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 == 0 {
		goto z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jW {
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jX
	if jX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jY {
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	if jZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	j2 = m.G1
	Fn780(m, j2+44150, X, j2+2244)
	a = m.M
	if E != 0 {
		goto bH
	}
	Y = L
	Z = 0
	aa = N
g:
	if aa == 0 {
		al = Y
		bq = Z
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		al = Y
		bq = Z
		goto l
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		al = Y
		bq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	al = Y
	bq = Z
l:
	if al == 0 {
		goto C
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto C
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	m.G0 = b + 144
	return bq
m:
	if 1073741823 < bo {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	j3 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3
	if j3 != 0 {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kg = m.G26
	if l0 == kg {
		goto am
	}
	kh = m.G14
	if l0 == kh {
		goto am
	}
	ki = m.G5
	if l0 != ki {
		goto bI
	}
am:
	kj = m.G26
	dB = base.B2i32(l0 == kj)
bJ:
	if dB != 0 {
		goto bK
	}
	kk = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[22])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dD == 0 {
		goto bL
	}
	km = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	q = km
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	aQ = 0
	am = 2796
	if q == aQ {
		ar = aQ
		as = am
		goto d
	}
	dE = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[9])))
	kp = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ko, b9, kp)
	a = m.M
	if aR == 0 {
		goto bN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		O = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF + 1
	O = aR
an:
	kt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[23])))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if dJ == 0 {
		goto bO
	}
	kv = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	F = kv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	if F != 0 {
		goto bQ
	}
	jJ = O
	jK = aQ
	jL = am
	jM = 0
bR:
	jN = 0
	L = l0
	v = jJ
	w = jK
	E = c
	x = jN
	N = jN
	X = jL
	y = jM
	goto b
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ao
	}
	kb = m.G20
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dl, kc)
	a = m.M
	if kd != 0 {
		goto bS
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	b8 = dm
	goto al
ao:
	b6 = Fn783(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if b6 != 0 {
		ab = b6
		goto bD
	}
	b8 = 0
	goto al
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bE:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dn + 1
bT:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	aO = br
	at = b7
	dr = 1
	ds = b + 120
	goto bF
d:
	jI = 0
	jJ = jI
	jK = ar
	jL = as
	jM = jI
	goto bR
bI:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bJ
	}
	ar = dz
	as = 2795
	goto d
bK:
	aT = b + 124
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cd = kH
bV:
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto bW
	}
	kI = m.G5
	if an != kI {
		goto bX
	}
bW:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d7 != 0 {
		cd = d7
		goto bV
	}
	ce = 0
	ao = ce
	r = ce
	s = ce
bY:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[24])))
	kL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cg, kL)
	a = m.M
	if aU == ea {
		goto bZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ad = aU
b1:
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kQ = m.G32
	if kP == kQ {
		goto b2
	}
	aV = ad
	ei = -2147483647
	av = 0
	ej = aT
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	j = Fn772(m, aV, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if av == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	if j == 0 {
		cl = bx
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G13
	if eo == kR {
		goto b4
	}
	kS = m.G11
	if eo != kS {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != 2 {
		aW = ep
		goto ar
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		es = eq
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = kT
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = et + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	cm = by
	cn = bz
as:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = cm
	af = cn
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eM {
		goto au
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	if eN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = m.G11
	if k8 != k9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eO <= bA {
		goto av
	}
	if bA <= eO>>1 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bA<<2))) = k
n:
	le = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[25])))
	lf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eU == 0 {
		goto ca
	}
	lg = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, k, eT)
	a = m.M
	z = lg
cb:
	bC = 2806
	if z != 0 {
		goto cc
	}
	a0 = 0
	a1 = bC
o:
	cv = 0
	ju = cv
	jv = a0
	jw = cv
	jx = k
	jy = a1
	jz = cv
	jA = af
cd:
	jB = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ao
	if b1 == 0 {
		goto G
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jC {
		goto G
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jD
	if jD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jE {
		goto H
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jF
	if jF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto I
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	L = jA
	v = ju
	w = jv
	E = c
	x = jw
	N = jx
	X = jy
	y = jz
	goto b
bL:
	kn = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	q = kn
	goto bM
bN:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ce
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, dG, kr)
	a = m.M
	if ks == 0 {
		ar = aQ
		as = am
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dH = Fn783(m, b9)
	a = m.M
	if dH == 0 {
		ar = aQ
		as = am
		goto d
	}
	O = dH
	goto an
bO:
	kw = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	F = kw
	goto bP
bQ:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ky = m.G32
	if kx == ky {
		goto cf
	}
	dQ = b + 124
	au = 0
	aS = F
	dR = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kA
	G = Fn772(m, aS, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if au == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	if G == cb {
		ar = cb
		as = am
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G11
	if kB != kC {
		goto ch
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dW <= bt {
		goto ay
	}
	if bt <= dW>>1 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + 1
	kD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(kD+bt<<2))) = G
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= 1073741823 {
		goto cj
	}
	al = l0
	bq = c
	goto l
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
ck:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dN + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	dQ = b + 120
	au = ca
	aS = bs
	dR = 2
	goto cg
ch:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, kG, b+120, int32(-2147483646), cc)
	a = m.M
	if bu == cc {
		ar = cc
		as = am
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto p
ay:
	dY = 0
	kE = m.Env.PyList_Append(m, q, G)
	a = m.M
	if kE < dY {
		ar = dY
		as = am
		goto d
	}
	goto p
cj:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aK = l0
	aL = c
	bo = d6
	bp = c
	aM = 0
	goto m
bX:
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d8 + 1
cm:
	cf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cn:
	kJ = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	r = cf
	s = kJ
	goto bY
f:
	ju = aF
	jv = aG
	jw = aH
	jx = 0
	jy = aI
	jz = aJ
	jA = l0
	goto cd
aC:
	aF = jq
	aG = jr
	aH = 0
	aI = js
	aJ = jt
	goto f
K:
	jp = 0
	jq = jp
	jr = df
	js = dg
	jt = jp
	goto aC
aD:
	df = 0
	dg = 2801
	goto K
L:
	jo = 0
	aF = jo
	aG = de
	aH = i
	aI = 2802
	aJ = jo
	goto f
e:
	mi = m.G26
	if n == mi {
		goto aE
	}
	mj = m.G14
	if n == mj {
		goto aE
	}
	mk = m.G5
	if n != mk {
		goto co
	}
aE:
	ml = m.G26
	g0 = base.B2i32(n == ml)
cp:
	if g0 == 0 {
		goto cq
	}
	d = n
	o = I
h:
	mm = m.G26
	if d == mm {
		goto aF
	}
	mn = m.G14
	if d == mn {
		goto aF
	}
	mo = m.G5
	if d != mo {
		goto cr
	}
aF:
	mp = m.G26
	g3 = base.B2i32(d == mp)
cs:
	if g3 == 0 {
		goto ct
	}
	mq = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[22])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if g5 == 0 {
		goto cu
	}
	ms = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	cP = ms
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	a7 = 0
	aq = 2810
	if cP == a7 {
		e = a7
		f = aq
		goto a
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g6
	g7 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[9])))
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cQ, mv)
	a = m.M
	if a8 == g6 {
		goto cw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g8 {
		S = a8
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g8 + 1
	S = a8
aG:
	mz = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[27])))
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if hc == 0 {
		goto cx
	}
	mB = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	T = mB
cy:
	if T != 0 {
		goto cz
	}
	hd = 0
	L = d
	v = S
	w = a7
	E = c
	x = hd
	N = o
	X = aq
	y = hd
	goto b
aH:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = gW
	n = gX
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD == 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fk {
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fl
	if fl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if C == 0 {
		goto P
	}
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		goto P
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ag != 0 {
		goto cA
	}
	fs = 0
	P = fs
	g = fs
Q:
	fv = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[9])))
	lr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cx, lr)
	a = m.M
	if a2 == 0 {
		goto cB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		Q = a2
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw + 1
	Q = a2
aI:
	lv = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[10])))
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fA == 0 {
		goto cC
	}
	lx = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, Q, fz)
	a = m.M
	h = lx
cD:
	if h != 0 {
		goto cE
	}
	fB = 0
	jq = Q
	jr = fB
	js = 2801
	jt = fB
	goto aC
bZ:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aJ
	}
	kM = m.G20
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, ed, kN)
	a = m.M
	if kO != 0 {
		goto cF
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
	goto c
aJ:
	ci = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = 0
	if ci == cj {
		B = cj
		C = cj
		goto c
	}
	ad = ci
	goto b1
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ee {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee + 1
cG:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	aV = bw
	ei = 2
	av = bv
	ej = b + 120
	goto b3
b5:
	eB = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == eB {
		B = eB
		C = bx
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	k1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	ae = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ae == co {
		eE = co
		goto cI
	}
	aZ = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		goto cJ
	}
	eE = 1
cI:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	eH = 0
	k2 = Fn1035(m)
	a = m.M
	if k2 != 0 {
		B = eH
		C = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eI = m.G1
	if ae != 0 {
		goto cK
	}
	eJ = 29282
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI + eJ
	k3 = m.G34
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, eI+56032, b+112)
	a = m.M
	B = eH
	C = ae
	goto c
cM:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
cN:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		cm = aX
		cn = aY
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey + 1
	cm = aX
	cn = aY
	goto as
E:
	B = 0
	C = cl
	goto c
ar:
	if aW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	kU = m.G1
	kV = m.G34
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+107293, b+80)
	a = m.M
	B = 0
	C = bx
	goto c
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eu == 2 {
		goto cM
	}
	aW = eu
	goto ar
cO:
	ck = 0
	if aW < ck {
		cl = ck
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	ev = m.G1
	if aW == 1 {
		goto cP
	}
	ew = 29282
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev + ew
	kY = m.G34
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, ev+56032, b+96)
	a = m.M
	cl = ck
	goto E
cP:
	ew = 107829
	goto cQ
cJ:
	k6 = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k7 = Fn1038(m, k6, 2)
	a = m.M
	if 0 <= k7 {
		goto cR
	}
	B = t
	C = ae
	goto c
cK:
	eJ = 107829
	goto cL
cR:
	eK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eK {
		k = ae
		af = aZ
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eL
	if eL != 0 {
		k = ae
		af = aZ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = ae
	af = aZ
	goto F
aN:
	a0 = fj
	a1 = 2805
	goto o
b8:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cq = 0
	bB = m.Env.PyObject_VectorcallMethod(m, ld, b+120, int32(-2147483646), cq)
	a = m.M
	if bB == cq {
		fj = cq
		goto aN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto n
av:
	eQ = 0
	lb = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eQ <= lb {
		goto n
	}
	fj = eQ
	goto aN
ca:
	lh = m.Env.PyObject_GetAttr(m, k, eT)
	a = m.M
	z = lh
	goto cb
cc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eV + 1
cS:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	A = m.Env.PyObject_VectorcallMethod(m, lj, b+120, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto R
	}
	cs = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		eY = cs
		goto cT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
cT:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if A == 0 {
		a0 = cr
		a1 = bC
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e0 + 1
cU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ap = m.Env.PyObject_VectorcallMethod(m, ll, b+120, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e2 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
S:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if ap == cu {
		a0 = cu
		a1 = bC
		goto o
	}
	lm = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[30])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if e7 == 0 {
		goto cW
	}
	lo = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, c, e6, ap)
	a = m.M
	e8 = lo
cX:
	e9 = 0
	if e8 < e9 {
		a0 = e9
		a1 = bC
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if r == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	if s == 0 {
		I = k
		n = af
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		I = k
		n = af
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi == 0 {
		gW = k
		gX = af
		goto aH
	}
	I = k
	n = af
	goto e
cV:
	ct = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e4 = ct
cZ:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto S
cY:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3
	goto cZ
cW:
	lp = m.Env.PyObject_SetAttr(m, c, e6, ap)
	a = m.M
	e8 = lp
	goto cX
cA:
	aw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax == 0 {
		P = 0
		g = aw
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fu {
		P = ax
		g = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu + 1
	P = ax
	g = aw
	goto Q
cB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c1
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fx, lt)
	a = m.M
	if lu == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fy = Fn783(m, cx)
	a = m.M
	if fy == 0 {
		goto aD
	}
	Q = fy
	goto aI
cC:
	ly = m.Env.PyObject_GetAttr(m, Q, fz)
	a = m.M
	h = ly
	goto cD
cE:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	if g == h {
		bG = 1
		goto V
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto W
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lB&64 == 0 {
		goto W
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lC)+84))
	if -1 < fE {
		goto aQ
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lD&64 == 0 {
		goto aQ
	}
	fF = 1
	if g == h {
		a3 = fF
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto c2
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fG {
		goto c3
	}
	fK = 0
c4:
	bG = fK
V:
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if ag == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if lM == P {
		goto aS
	}
	lN = m.Env.PyException_SetTraceback(m, ag, P)
	a = m.M
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ag
	if bH == 0 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if P == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	if bG != 0 {
		goto c5
	}
	df = ah
	dg = 2800
	goto K
W:
	lL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bG = lL
	goto V
aQ:
	if fE&67108864 == 0 {
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
aT:
	bG = cI
	goto V
i:
	fK = a3
	goto c4
c2:
	cB = g
c7:
	if cB == 0 {
		goto c8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fJ != h {
		cB = fJ
		goto c7
	}
	a3 = fF
	goto i
c3:
	cz = cy + 16
	cA = fG + -1
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	fI = base.B2i32(fH == h)
	if fH == h {
		a3 = fI
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	a3 = fI
	goto i
c8:
	lE = m.G23
	a3 = base.B2i32(h == lE)
	goto i
c6:
	cD = h + 16
	fL = cC
da:
	lF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g == lF {
		goto db
	}
	fM = fL + -1
	if fM != 0 {
		cD = cD + 4
		fL = fM
		goto da
	}
	cE = 0
dc:
	ay = *(*int32)(unsafe.Add(a, uint32(h+16+cE<<2)))
	lG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if -1 < lH {
		goto j
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lI&64 == 0 {
		goto j
	}
	bF = 1
	if g == ay {
		a4 = bF
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cF == 0 {
		goto dd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fN < 1 {
		goto j
	}
	cG = cF + 16
	fO = fN
de:
	lJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lJ == ay {
		a4 = bF
		goto k
	}
	fP = fO + -1
	if fP == 0 {
		goto j
	}
	cG = cG + 4
	fO = fP
	goto de
db:
	cI = 1
	goto aT
k:
	cI = a4
	goto aT
df:
	a4 = 0
	goto k
j:
	fR = cE + 1
	if fR != cC {
		cE = fR
		goto dc
	}
	goto df
dd:
	cH = g
dg:
	if cH == 0 {
		goto dh
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if fQ != ay {
		cH = fQ
		goto dg
	}
	a4 = bF
	goto k
dh:
	lK = m.G23
	if ay == lK {
		a4 = bF
		goto k
	}
	goto j
c5:
	cJ = m.G1
	Fn780(m, cJ+44150, 2800, cJ+2244)
	a = m.M
	Fn941(m, ac, b+140, b+132, b+136)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[22])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if f1 == 0 {
		goto di
	}
	lP = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	i = lP
dj:
	if i != 0 {
		goto dk
	}
	df = ah
	dg = 2802
	goto K
di:
	lQ = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	i = lQ
	goto dj
dk:
	f2 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[9])))
	lS = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cK, lS)
	a = m.M
	if a5 == 0 {
		goto dl
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		R = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f3 + 1
	R = a5
aU:
	lW = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[27])))
	lX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if f7 == 0 {
		goto dm
	}
	lY = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, R, f6)
	a = m.M
	D = lY
dn:
	if D != 0 {
		goto do
	}
	aF = 0
	aG = ah
	aH = i
	aI = 2802
	aJ = R
	goto f
dl:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dp
	}
	lT = m.G20
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, f4, lU)
	a = m.M
	if lV == 0 {
		de = ah
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	f5 = Fn783(m, cK)
	a = m.M
	if f5 == 0 {
		de = ah
		goto L
	}
	R = f5
	goto aU
dm:
	lZ = m.Env.PyObject_GetAttr(m, R, f6)
	a = m.M
	D = lZ
	goto dn
do:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	l1 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[31])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ga {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ga + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cL = 0
	ai = m.Env.PyObject_VectorcallMethod(m, l3, b+120, int32(-2147483646), cL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	gd = 2803
	if ai == 0 {
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = 0
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l4 = m.G33
	if ge == l4 {
		goto dr
	}
	l5 = m.G5
	if ai != l5 {
		gf = m.G1
		l6 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
		l7 = m.G16
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
		l9 = m.Env.PyErr_Format(m, l8, gf+29047, b+64)
		a = m.M
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = ai
		goto f
	}
dr:
	ma = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mb = m.G32
	if ma == mb {
		goto ds
	}
	gk = -2147483647
	aA = 0
	a6 = D
	gl = aT
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	H = Fn772(m, a6, gl, gk)
	a = m.M
	if aA == 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto aY
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	if H != 0 {
		goto du
	}
	de = 0
	goto L
ds:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gg {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg + 1
dv:
	gh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gh + 1
dw:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gk = 2
	aA = cN
	a6 = cM
	gl = b + 120
	goto dt
du:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G11
	if mc != md {
		goto dx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gt <= bI {
		goto a0
	}
	if bI <= gt>>1 {
		goto a0
	}
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gu + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(me+bI<<2))) = H
q:
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a2
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto ab
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gG {
		goto ac
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == gJ {
		goto ad
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		goto ad
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = ao
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gN
	if bN == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ae:
	if r == 0 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gS = 0
	if s != 0 {
		goto dz
	}
	I = gS
	n = l0
	goto e
dA:
	gy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto q
a3:
	aF = H
	aG = gx
	aH = i
	aI = 2802
	aJ = 0
	goto f
dx:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	gw = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, mh, b+120, int32(-2147483646), gw)
	a = m.M
	if bJ != 0 {
		goto dA
	}
	gx = gw
	goto a3
a0:
	gv = 0
	mf = m.Env.PyList_Append(m, i, H)
	a = m.M
	if mf < gv {
		gx = gv
		goto a3
	}
	goto q
dz:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(gT <= 1073741823) {
		I = gS
		n = l0
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	gV = 0
	if gU != 0 {
		I = gV
		n = l0
		goto e
	}
	gW = gV
	gX = l0
	goto aH
co:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto cp
	}
	cO = 0
	L = n
	v = cO
	w = gY
	E = c
	x = cO
	N = I
	X = 2807
	y = cO
	goto b
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm <= 1073741823 {
		goto dB
	}
	Y = n
	Z = c
	aa = I
	goto g
a4:
	jl = 0
	L = d
	v = jl
	w = ji
	E = c
	x = jl
	N = o
	X = jj
	y = jk
	goto b
a:
	ji = e
	jj = f
	jk = 0
	goto a4
dC:
	e = bT
	f = 2813
	goto a
cr:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto cs
	}
	e = g1
	f = 2809
	goto a
a5:
	goto dC
a6:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nn = m.G32
	if nm == nn {
		goto dD
	}
	it = -2147483647
	bf = aj
	aD = 0
	iu = aT
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn772(m, bf, iu, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	if aD == 0 {
		goto ag
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iv {
		goto ag
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iw
	if iw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto a7
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	ak = 2816
	if l == bg {
		e = bg
		f = ak
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G13
	if iz == no {
		goto dF
	}
	np = m.G11
	if iz != np {
		goto dG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iA != 2 {
		bi = iA
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		iD = iB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iD = nq
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if iE <= 1073741823 {
		iK = bh
		iL = iE
		c9 = c6
		goto a9
	}
	bk = bh
	bl = c6
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if iM <= 1073741823 {
		goto dI
	}
	p = bk
	bn = b + 136
	W = bl
r:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = i5
	if o == i5 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto ah
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G11
	if nF != nG {
		goto dJ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ja <= bZ {
		goto bc
	}
	if bZ <= ja>>1 {
		goto bc
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bZ + 1
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nH+bZ<<2))) = p
dL:
	d = W
	o = p
	goto h
ct:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in <= 1073741823 {
		goto dM
	}
	Y = d
	Z = c
	aa = o
	goto g
cu:
	mt = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	cP = mt
	goto cv
cw:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dN
	}
	mw = m.G20
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, g9, mx)
	a = m.M
	if my == 0 {
		e = a7
		f = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	ha = Fn783(m, cQ)
	a = m.M
	if ha == 0 {
		e = a7
		f = aq
		goto a
	}
	S = ha
	goto aG
cx:
	mC = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	T = mC
	goto cy
cz:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mE = m.G32
	if mD == mE {
		goto dO
	}
	hk = 0
	a9 = T
	hl = -2147483647
	hm = aT
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mG
	mH = Fn772(m, a9, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hp {
		goto be
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hq
	if hq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
be:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		goto dQ
	}
	e = 0
	f = aq
	goto a
dO:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hg {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg + 1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
dS:
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	hk = bO
	a9 = cR
	hl = 2
	hm = b + 120
	goto dP
dQ:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mJ = m.G11
	if mI != mJ {
		goto dT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr <= bQ {
		goto bg
	}
	if bQ <= hr>>1 {
		goto bg
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(mK+bQ<<2))) = U
s:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto bh
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto bi
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bi:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = Fn948(m, d, aB, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bS = 2812
	if aC == aB {
		e = aB
		f = bS
		goto a
	}
	hA = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[17])))
	mP = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mO, cT, mP)
	a = m.M
	if ba == 0 {
		goto dV
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hB {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hB + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = ba
dX:
	bT = 0
	hE = m.Env.PySequence_Contains(m, bb, aC)
	a = m.M
	if hE < bT {
		e = bT
		f = bS
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if hE != 1 {
		goto dY
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hJ
	hK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	cV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[33])))
	mU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mT, cV, mU)
	a = m.M
	if bc == hJ {
		goto dZ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		K = bc
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hL + 1
	K = bc
bl:
	cW = 0
	cX = Fn948(m, d, cW, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = 2813
	if cX != 0 {
		goto d0
	}
	hO = 0
	L = d
	v = hO
	w = cW
	E = c
	x = K
	N = o
	X = cY
	y = hO
	goto b
dT:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cS = 0
	bR = m.Env.PyObject_VectorcallMethod(m, mN, b+120, int32(-2147483646), cS)
	a = m.M
	if bR == cS {
		e = cS
		f = aq
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hv
	if hv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto s
bg:
	ht = 0
	mL = m.Env.PyList_Append(m, J, U)
	a = m.M
	if mL < ht {
		e = ht
		f = aq
		goto a
	}
	goto s
dV:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto bm
	}
	mQ = m.G20
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_GivenExceptionMatches(m, hC, mR)
	a = m.M
	if mS != 0 {
		goto d1
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hD
	e = hD
	f = bS
	goto a
bm:
	cU = Fn783(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if cU == 0 {
		e = aB
		f = bS
		goto a
	}
	bb = cU
	goto dX
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dY:
	ij = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[34])))
	ni = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, c3, ni)
	a = m.M
	if be == 0 {
		goto d2
	}
	ik = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ik {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ik + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	aj = be
	goto a6
dZ:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto d4
	}
	mV = m.G20
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, hM, mW)
	a = m.M
	if mX == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	hN = Fn783(m, cV)
	a = m.M
	if hN == 0 {
		goto a5
	}
	K = hN
	goto bl
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mZ = m.G32
	if mY == mZ {
		goto d5
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = m0
	hU = -2147483646
	bd = K
	hV = aT
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = Fn772(m, bd, hV, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = m3
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bV == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hW {
		goto aj
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hX
	if hX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hY {
		goto bn
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hZ
	if hZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		goto bo
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = h1
	if h1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	c1 = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == c1 {
		e = c1
		f = cY
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m5 = m.G11
	if m4 != m5 {
		goto d7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 <= bW {
		goto bp
	}
	if bW <= h2>>1 {
		goto bp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h3 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m6+bW<<2))) = V
t:
	h9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h9 {
		goto bq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ia
	if ia != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+56))
	if id == ib {
		goto d9
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if ie != 0 {
		goto ea
	}
d9:
	na = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = na
	nb = m.G1
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, nb+72129, b)
	a = m.M
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	e = ig
	f = 2814
	goto a
d5:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP + 1
eb:
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hQ + 1
ec:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto br
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
br:
	hT = bU
	hU = 3
	bd = cZ
	hV = b + 120
	goto d6
ed:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto t
bs:
	ji = 0
	jj = cY
	jk = h6
	goto a4
d7:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h5 = 0
	bX = m.Env.PyObject_VectorcallMethod(m, m9, b+120, int32(-2147483646), h5)
	a = m.M
	if bX != 0 {
		goto ed
	}
	h6 = h5
	goto bs
bp:
	h4 = 0
	m7 = m.Env.PyList_Append(m, c, V)
	a = m.M
	if m7 < h4 {
		h6 = h4
		goto bs
	}
	goto t
ea:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[36])))
	c2 = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	if c2 == 0 {
		e = c1
		f = 2814
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bt
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = c2
	goto h
d2:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bu
	}
	nj = m.G20
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, il, nk)
	a = m.M
	if nl != 0 {
		goto ee
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = im
	e = im
	f = 2816
	goto a
bu:
	c4 = Fn783(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 != 0 {
		aj = c4
		goto a6
	}
	e = bT
	f = 2816
	goto a
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dM:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	aK = d
	aL = c
	bo = io
	bp = c
	aM = o
	goto m
dD:
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ip {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ip + 1
ef:
	iq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ir = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ir {
		goto bv
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = is
	if is != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	it = 2
	bf = bY
	aD = c5
	iu = b + 120
	goto dE
bw:
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	p = i2
	bn = i3
	W = i4
	goto r
dI:
	iZ = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iZ
	i0 = b + 136
	if iZ != 0 {
		p = bk
		bn = i0
		W = bl
		goto r
	}
	i1 = l
	i2 = bk
	i3 = i0
	i4 = bl
	goto bw
dG:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		e = bg
		f = ak
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iN {
		goto bx
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iO
	if iO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bx:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	ny = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	aE = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == da {
		iP = da
		goto eh
	}
	bm = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bm != 0 {
		goto ei
	}
	iP = 1
eh:
	iQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iQ {
		goto by
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	if iR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	nz = Fn1035(m)
	a = m.M
	if nz != 0 {
		e = dc
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	iS = m.G1
	if aE != 0 {
		goto ej
	}
	iT = 29282
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS + iT
	nA = m.G34
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, iS+56032, b+48)
	a = m.M
	e = dc
	f = ak
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
	bk = iK
	bl = c9
	goto ba
el:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	iI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iI + 1
em:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= iJ {
		bk = bj
		bl = c8
		goto ba
	}
	iK = bj
	iL = iJ
	c9 = c8
	goto a9
a8:
	if bi < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	nr = m.G1
	ns = m.G34
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+107293, b+16)
	a = m.M
	e = bg
	f = ak
	goto a
dF:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iF == 2 {
		goto el
	}
	bi = iF
	goto a8
en:
	c7 = 0
	if bi < c7 {
		e = c7
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	iG = m.G1
	if bi == 1 {
		goto eo
	}
	iH = 29282
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG + iH
	nv = m.G34
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, iG+56032, b+32)
	a = m.M
	e = c7
	f = ak
	goto a
eo:
	iH = 107829
	goto ep
ei:
	iU = 0
	nD = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nE = Fn1038(m, nD, 2)
	a = m.M
	if iU <= nE {
		goto eq
	}
	iV = 0
	L = d
	v = iV
	w = iU
	E = c
	x = bm
	N = o
	X = ak
	y = iV
	goto b
ej:
	iT = 107829
	goto ek
eq:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(iW <= 1073741823) {
		p = aE
		bn = b + 132
		W = bm
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	iY = b + 132
	if iX == 0 {
		i1 = u
		i2 = aE
		i3 = iY
		i4 = bm
		goto bw
	}
	p = aE
	bn = iY
	W = bm
	goto r
bz:
	dd = 0
	L = W
	v = dd
	w = jg
	E = c
	x = dd
	N = p
	X = jh
	y = dd
	goto b
dJ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	jd = 0
	b0 = m.Env.PyObject_VectorcallMethod(m, nK, b+120, int32(-2147483646), jd)
	a = m.M
	if b0 != 0 {
		goto er
	}
	jg = jd
	jh = 2817
	goto bz
bc:
	jc = 0
	nI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if jc <= nI {
		d = W
		o = p
		goto h
	}
	jg = jc
	jh = 2817
	goto bz
er:
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		d = W
		o = p
		goto h
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		d = W
		o = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto dL
dB:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	aK = n
	aL = c
	bo = jn
	bp = c
	aM = I
	goto m
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = L
	aL = 0
	bo = nL
	bp = E
	aM = N
	goto m
}
func Fn6990(m *base.Module, l0 int32) int32 {
	a := m.M
	var jc, b, jd, dd, je, jf, jg, de, df, b4, cs, dg, dh, di, dj, dk int32
	var dl, ct, jh, ji, jj, jk, cu, dm, cv, dn, jl, do, cw, jm, dp, jn int32
	var dq, dr, ds, dt, du, dv, dw, cx, ah, bj, dx, dy, cy, jo, jp, aZ int32
	var b5, aP, jq, jr, dz, dA, js, dB, dC, cz, bk, jt, ju, cA, b6, cB int32
	var cC, b7, b8, cD, b9, cE, cF, jv, jw, dD, dE, ca, jx, cb, dF, dG int32
	var jy, dH, dI, jz, a0, dJ, jA, dK, jB, dL, jC, dM, jD, dN, jE, dO int32
	var dP, dQ, cG, jF, jG, jH, dR, jI, dS, bl, dT, dU, dV, dW, jJ, jK int32
	var dX, jL, jM, cH, jN, dY, dZ, d0, d1, d2, jO, jP, jQ, cI, jR, jS int32
	var jT, jU, cJ, jV, jW, d3, jX, jY, jZ, j0, j1, j2, j3, j4, j5, d4 int32
	var j6, d5, j7, aQ, d6, j8, d7, a1, d8, j9, ka, kb, d9, ea, eb, ec int32
	var ed, kc, cK, kd, aR, ee, ke, ef, a2, eg, kf, kg, kh, eh, ei, ej int32
	var ek, cL, ki, kj, kk, av, el, em, cc, en, a3, eo, kl, km, kn, ep int32
	var eq, a4, er, ko, kp, kq, es, et, eu, ev, ew, kr, ex, ks, aS, ey int32
	var kt, ez, a5, eA, ku, kv, kw, eB, eC, eD, eE, eF, kx, eG, ky, aT int32
	var eH, kz, eI, a6, eJ, kA, kB, kC, eK, eL, eM, eN, eO, kD, eP, kE int32
	var aU, eQ, kF, eR, a7, eS, kG, kH, kI, eT, eU, eV, eW, eX, kJ, cM int32
	var kK, aV, eY, kL, eZ, a8, e0, kM, kN, kO, e1, e2, e3, e4, kP, kQ int32
	var a9, cN, e5, S, e6, e7, e8, A, cd, e9, fa, W, ce, fb, ba, fc int32
	var fd, kR, k, cO, fe, kS, kT, ff, fg, aw, fh, fi, kU, kV, kW, kX int32
	var kY, kZ, fj, k0, k1, fk, fl, fm, fn, an, fo, fp, k2, k3, k4, fq int32
	var fr, k5, k6, k7, fs, ft, k8, k9, la, fu, fv, lb, lc, ld, fw, fx int32
	var le, lf, lg, cP, bm, lh, li, lj, lk, ax, ll, bn, lm, ln, lo, fy int32
	var lp, lq, fz, fA, fB, fC, aF, fD, fE, lr, ls, lt, cQ, bo, lu, lv int32
	var lw, lx, ay, ly, bp, lz, lA, lB, fF, lC, lD, fG, fH, fI, fJ, az int32
	var fK, fL, lE, lF, lG, fM, fN, lH, lI, lJ, cR, bq, lK, lL, lM, lN int32
	var aA, lO, br, lP, lQ, lR, fO, lS, lT, fP, fQ, fR, fS, lU, lV, aW int32
	var lW, fT, fU, lX, lY, lZ, fV, fW, fX, fY, fZ, f0, f1, f2, l1, l2 int32
	var bb, T, cf, f3, f4, f5, cg, j, ch, f6, f7, f8, o, cS, cT, f9 int32
	var l3, l4, g, ga, l5, l6, gb, gc, gd, y, ao, B, ge, l7, l8, l9 int32
	var ma, gf, mb, mc, md, me, cU, mf, mg, mh, mi, X, gg, gh, mj, mk int32
	var ml, gi, gj, mm, mn, mo, gk, gl, mp, mq, mr, gm, gn, ms, mt, mu int32
	var cV, bs, mv, mw, mx, my, ap, mz, mA, gp, gq, gr, gs, gt, gu, mB int32
	var mC, mD, gv, mE, mF, gw, gx, gy, gz, bt, aq, gA, gB, mG, mH, mI int32
	var cW, gC, mJ, mK, mL, bu, mM, mN, mO, mP, aB, mQ, bv, mR, mS, mT int32
	var gD, mU, mV, gE, gF, gG, gH, mW, mX, aG, gI, mY, gJ, gK, gL, gM int32
	var mZ, m0, m1, gN, gO, gP, gQ, gR, gS, gT, gU, m2, m3, bc, U, cX int32
	var gV, gW, gX, ci, h, cY, gY, gZ, l, cZ, c0, g0, m4, m5, c, g1 int32
	var m6, m7, g2, g3, g4, w, C, g5, aC, m8, m9, na, nb, g6, nc, nd int32
	var ne, nf, c1, ng, nh, ni, nj, Y, g7, g8, nk, nl, nm, g9, ha, nn int32
	var no, np, hb, hc, nq, nr, ns, hd, he, nt, nu, nv, bw, nw, nx, ny int32
	var nz, ar, nA, nB, hf, hg, hh, hi, hj, hk, nC, nD, nE, hl, nF, nG int32
	var hm, hn, ho, hp, as, hq, c2, hr, nH, nI, nJ, hs, nK, nL, nM, bx int32
	var nN, nO, nP, nQ, aD, nR, by, nS, nT, nU, ht, nV, nW, hu, hv, hw int32
	var nX, nY, aH, nZ, hx, hy, hz, n0, n1, n2, hA, hB, hC, hD, hE, hF int32
	var hG, hH, n3, n4, bd, V, hI, hJ, hK, hL, cj, i, hM, hN, hO, n int32
	var hP, c3, hQ, n5, n6, d, n7, n8, hR, hS, x, D, ck, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, Z, bz, hT, ol, om, on, hU int32
	var oo, op, oq, hV, or, os, ot, hW, ou, ov, ow, bA, hX, ox, oy, oz int32
	var oA, at, oB, oC, hY, hZ, h0, h1, h2, h3, oD, oE, oF, h4, oG, oH int32
	var h5, h6, h7, h8, au, h9, c4, ia, oI, oJ, oK, c5, ib, oL, oM, oN int32
	var bB, oO, oP, oQ, oR, aE, oS, bC, oT, oU, oV, ic, oW, oX, id, ie int32
	var ig, ih, oY, oZ, aI, o0, ii, ij, ik, il, o1, o2, o3, im, in, io int32
	var ip, iq, ir, is, it, be, iu, iv, o4, o5, o6, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, c6, iG, bf, bD, bE, bF, bG, bH, iH, bg, bh int32
	var bi, iI, aJ, aK, aL, aM, cl, aN, aO, iJ, iK, iL, cm, p, q, r int32
	var s, t, u, v, E, z, F, G, H, I, J, K, iM, iN, aa, ab int32
	var ac, ad, ae, af, ag, iO, iP, bI, bJ, bK, bL, bM, bN, L, N, O int32
	var P, Q, R, iQ, iR, bO, bP, bQ, bR, bS, ai, aj, ak, al, am, iS int32
	var iT, bT, bU, bV, bW, bX, bY, bZ, b0, iU, iV, b1, b2, b3, cn, co int32
	var cp, iW, iX, aX, aY, cq, iY, iZ, i0, c7, c8, i1, i2, o7, o8, o9 int32
	var c9, da, i3, i4, i5, i6, e, f, pa, i7, pb, pc, db, i8, cr, pd int32
	var i9, ja, pe, pf, pg, ph, pi, pj, jb, dc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, ll, ly, lO, lW, mz, mA, mQ, mY, nA, nB, nR, nZ, oB, oC, oS
	_ = o0
	jc = m.G0
	b = jc - 256
	m.G0 = b
	jd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[37])))
	if dd == 0 {
		goto aZ
	}
	if dd != l0 {
		goto a0
	}
	dc = 0
C:
	m.G0 = b + 256
	return dc
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < de {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = de + 1
a1:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[37]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[38]))) = b4
	cs = 0
	if b4 != 0 {
		goto a2
	}
	e = cs
	f = 1
a:
	pa = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[37])))
	if i7 == 0 {
		goto a3
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[38])))
	if e^1|base.B2i32(pc == 0) != 0 {
		cr = i7
		goto a4
	}
	db = m.G1
	Fn7008(m, db+3782, f, db+808)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[37])))
	if i8 == 0 {
		goto h
	}
	cr = i8
a4:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[37]))) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto h
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ja
	if ja != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
h:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[37])))
	if pj != 0 {
		goto a5
	}
	jb = -1
a6:
	dc = jb
	goto C
a0:
	je = m.G1
	jf = m.G6
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	m.Env.PyErr_SetString(m, jg, je+100310)
	a = m.M
	dc = -1
	goto C
a2:
	dg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dg + 1
a7:
	dh = m.G1
	di = m.Env.PyImport_AddModuleRef(m, dh+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[39]))) = di
	if di == 0 {
		e = cs
		f = 1
		goto a
	}
	dj = m.G1
	dk = m.Env.PyImport_AddModuleRef(m, dj+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[40]))) = dk
	if dk == 0 {
		e = cs
		f = 1
		goto a
	}
	dl = 0
	ct = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[37])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[39])))
	jj = m.Env.PyObject_SetAttrString(m, jh, ct+88977, ji)
	a = m.M
	if !(dl <= jj) {
		e = dl
		f = 1
		goto a
	}
	jk = m.G7
	cu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if cu&-65536 == 51314688 {
		goto a8
	}
	dm = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cu)>>(uint(dm)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cv + 3787
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv + 58431
	dn = b + 48
	jl = m.Env.PyOS_snprintf(m, dn, int32(200), cv+79963, b+dm)
	a = m.M
	do = 1
	cw = 0
	jm = m.Env.PyErr_WarnEx(m, cw, dn, do)
	a = m.M
	if jm < cw {
		e = cw
		f = do
		goto a
	}
a8:
	dp = 0
	jn = m.G1
	dq = m.Env.PyTuple_New(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[41]))) = dq
	if dq == 0 {
		e = dp
		f = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyBytes_FromStringAndSize(m, ds+107829, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[42]))) = dt
	if dt == 0 {
		e = dr
		f = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyUnicode_FromStringAndSize(m, dv+107829, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[43]))) = dw
	if dw == 0 {
		e = du
		f = 1
		goto a
	}
	cx = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, cx, int32(6421))
	a = m.M
	if ah == cx {
		e = cx
		f = 1
		goto a
	}
	bj = ah + 16
	dx = 0
	dy = dx
	cy = dx
a9:
	jo = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo+419232+cy))))
	aZ = dy
	b5 = jp | 65280
	aP = cy + 1
ba:
	if b5&1 == 0 {
		goto bb
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+419232+aP))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aZ))) = uint8(jr)
	dz = 1
	b7 = aZ + dz
	b8 = aP + dz
bc:
	if 6421 <= uint32(b7) {
		goto bd
	}
	if b5&512 == 0 {
		dy = b7
		cy = b8
		goto a9
	}
	aZ = b7
	b5 = int32(uint32(b5) >> 1)
	aP = b8
	goto ba
bd:
	if b8 != 2202 {
		goto be
	}
	cD = 0
	b9 = cD
	cE = cD
	cF = cD
bf:
	jv = m.G1
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+418816+b9))))
	dD = jw & 1023
	dE = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bj+cE, dD, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	if ca == dE {
		cb = ca
		goto D
	}
	if uint32(cF) < 21 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = jx
D:
	if cb != 0 {
		goto bg
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	e = 0
	f = 1
	goto a
bb:
	dA = aP + 2
	js = m.G1
	dB = js + 419232 + aP
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	cz = dC & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dB+1))))
	if dC <= -1 {
		goto bh
	}
	cA = dA
	b6 = bk
	cB = cz
E:
	cC = b6 + 3
	if cC == 0 {
		goto bi
	}
	base.MemoryCopy(m, bj+aZ, bj+(aZ-(cB+b6))+-3, cC)
bi:
	b7 = cC + aZ
	b8 = cA
	goto bc
bh:
	if !(base.I32_extend8_s(bk) < 0) {
		cA = dA
		b6 = bk & 31
		cB = bk<<2&384 + cz
		goto E
	}
	jt = m.G1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt+419232+aP+2))))
	cA = aP + 3
	b6 = ju
	cB = bk<<7&16256 + cz
	goto E
F:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = i5
	f = i6
	goto a
be:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+78467)
	a = m.M
	c9 = 1
	da = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i3 {
		e = da
		f = c9
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i4
	if i4 != 0 {
		e = da
		f = c9
		goto a
	}
	i5 = da
	i6 = c9
	goto F
bj:
	jz = m.G1
	a0 = bj + dH
	dJ = m.Env.PyBytes_FromStringAndSize(m, a0, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[44]))) = dJ
	if dJ == 0 {
		goto k
	}
	jA = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, a0+63, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[45]))) = dK
	if dK == 0 {
		goto k
	}
	jB = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, a0+127, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[46]))) = dL
	if dL == 0 {
		goto k
	}
	jC = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, a0+193, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[47]))) = dM
	if dM == 0 {
		goto k
	}
	jD = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, a0+234, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[48]))) = dN
	if dN == 0 {
		goto k
	}
	jE = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, a0+266, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[49]))) = dO
	if dO == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto G
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	cG = 156
bk:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF+973220+cG)))
	jH = m.Env.PyObject_Hash(m, jG)
	a = m.M
	if jH == -1 {
		goto t
	}
	dR = cG + 4
	if dR != 592 {
		cG = dR
		goto bk
	}
	jI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	dS = 1
	bl = m.Env.PyTuple_Pack(m, dS, b)
	a = m.M
	if bl == 0 {
		goto bl
	}
	dT = m.G1
	dU = Fn6991(m, 0, dT+821808, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[50]))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		dX = dU
		goto bm
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dW
	if dW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bn:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[50])))
	dX = jK
bm:
	if dX != 0 {
		goto H
	}
bl:
	jL = m.Env.PyErr_Occurred(m)
	a = m.M
	if jL == 0 {
		goto H
	}
	e = dS
	f = 1
	goto a
bg:
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(jy+973220+b9+156))) = cb
	dH = cE + dD
	dI = cF + 1
	if dI != 103 {
		b9 = b9 + 4
		cE = dH
		cF = dI
		goto bf
	}
	goto bj
k:
	c7 = 1
	c8 = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i1 {
		e = c8
		f = c7
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i2
	if i2 == 0 {
		i5 = c8
		i6 = c7
		goto F
	}
	e = c8
	f = c7
	goto a
H:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto e
	}
	cH = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[50])))
	dY = 0
	dZ = Fn6991(m, jN, cH+821896, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[51]))) = dZ
	if dZ == dY {
		goto bo
	}
	d0 = m.G1
	d1 = 0
	d2 = Fn6991(m, d1, d0+821916, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[52]))) = d2
	if d2 != 0 {
		goto bp
	}
bo:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		goto e
	}
bp:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[53])))
	if jQ == 0 {
		goto bq
	}
	cI = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	jS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[54])))
	jT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	jU = m.Env.PyObject_SetAttr(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		goto e
	}
bq:
	cJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cJ == 0 {
		goto e
	}
	jV = m.G1
	jW = m.Env.PyDict_GetItemString(m, cJ, jV+3787)
	a = m.M
	if jW != 0 {
		goto br
	}
	d3 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[37])))
	jY = m.Env.PyDict_SetItemString(m, cJ, d3+3787, jX)
	a = m.M
	if jY < 0 {
		goto e
	}
br:
	jZ = Fn6992(m)
	a = m.M
	if jZ < 0 {
		goto e
	}
	j0 = Fn6993(m)
	a = m.M
	if j0 < 0 {
		goto e
	}
	j1 = Fn6994(m)
	a = m.M
	if j1 < 0 {
		goto e
	}
	j2 = Fn6995(m)
	a = m.M
	if j2 < 0 {
		goto e
	}
	j3 = Fn6996(m)
	a = m.M
	if j3 < 0 {
		goto e
	}
	j4 = Fn6997(m)
	a = m.M
	if j4 < 0 {
		goto e
	}
	j5 = Fn6998(m)
	a = m.M
	if j5 < 0 {
		goto e
	}
	d4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	d5 = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[57])))
	aQ = Fn6999(m, j7, b+48, d5)
	a = m.M
	if aQ != 0 {
		goto bs
	}
	e = d5
	f = 1
	goto a
e:
	i0 = 1
	e = i0
	f = i0
	goto a
bs:
	d6 = 1
	j8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[56])))
	a1 = Fn7000(m, aQ, d7)
	a = m.M
	if a1 == 0 {
		aN = aQ
		aO = d6
		goto i
	}
	d8 = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[38])))
	kb = m.Env.PyDict_SetItem(m, ka, d7, a1)
	a = m.M
	if kb < d8 {
		aJ = aQ
		aK = d6
		aL = d8
		aM = a1
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		goto I
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	ed = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	cK = 1
	kd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[59])))
	aR = Fn6999(m, kd, b+48, cK)
	a = m.M
	if aR != 0 {
		goto bt
	}
	e = cK
	f = 3
	goto a
n:
	cq = 1
	if aY == 0 {
		e = cq
		f = aX
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		e = cq
		f = aX
		goto a
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		e = cq
		f = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = cq
	f = aX
	goto a
K:
	iW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iW {
		aX = cn
		aY = co
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iX
	if iX != 0 {
		aX = cn
		aY = co
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aX = cn
	aY = co
	goto n
o:
	if b3 == 0 {
		aX = b1
		aY = b2
		goto n
	}
	cn = b1
	co = b2
	cp = b3
	goto K
u:
	iU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iU {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iV
	if iV != 0 {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b1 = bX
	b2 = bY
	b3 = bZ
	goto o
p:
	if bW == 0 {
		b1 = bT
		b2 = bU
		b3 = bV
		goto o
	}
	bX = bT
	bY = bU
	bZ = bV
	b0 = bW
	goto u
g:
	iS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iS {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iT
	if iT != 0 {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bT = ai
	bU = aj
	bV = ak
	bW = am
	goto p
q:
	if bR == 0 {
		bT = bO
		bU = bP
		bV = bQ
		bW = bS
		goto p
	}
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto g
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iQ {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iR
	if iR != 0 {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	goto q
r:
	if bI == 0 {
		bO = bJ
		bP = bK
		bQ = bL
		bR = bM
		bS = bN
		goto q
	}
	L = bI
	N = bJ
	O = bK
	P = bL
	Q = bM
	R = bN
	goto d
f:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = af
	bN = ag
	goto r
c:
	iM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if I == 0 {
		bI = E
		bJ = F
		bK = G
		bL = H
		bM = J
		bN = K
		goto r
	}
	aa = E
	ab = F
	ac = G
	ad = H
	ae = I
	af = J
	ag = K
	goto f
b:
	E = p
	z = q
	F = r
	G = s
	H = t
	I = 0
	J = u
	K = v
	goto c
M:
	cm = 0
	p = cm
	q = iJ
	r = iK
	s = iL
	t = cm
	u = cm
	v = cm
	goto b
i:
	iJ = aN
	iK = aO
	iL = 0
	goto M
j:
	cl = 0
	E = cl
	z = aJ
	F = aK
	G = aL
	H = cl
	I = aM
	J = cl
	K = cl
	goto c
bt:
	ee = 3
	ke = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[58])))
	a2 = Fn7000(m, aR, ef)
	a = m.M
	if a2 == 0 {
		aN = aR
		aO = ee
		goto i
	}
	eg = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[38])))
	kh = m.Env.PyDict_SetItem(m, kg, ef, a2)
	a = m.M
	if kh < eg {
		aJ = aR
		aK = ee
		aL = eg
		aM = a2
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eh {
		goto N
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ei
	if ei != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto O
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	cL = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[62])))
	av = Fn6999(m, kk, b+48, 2)
	a = m.M
	if av == 0 {
		e = cK
		f = 4
		goto a
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61])))
	cc = 4
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[60])))
	a3 = Fn7000(m, av, en)
	a = m.M
	if a3 == 0 {
		aN = av
		aO = cc
		goto i
	}
	eo = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[38])))
	kn = m.Env.PyDict_SetItem(m, km, en, a3)
	a = m.M
	if kn < eo {
		aJ = av
		aK = cc
		aL = eo
		aM = a3
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ep {
		goto P
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eq
	if eq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn7000(m, av, em)
	a = m.M
	if a4 == 0 {
		aN = av
		aO = cc
		goto i
	}
	er = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[38])))
	kq = m.Env.PyDict_SetItem(m, kp, em, a4)
	a = m.M
	if kq < er {
		aJ = av
		aK = cc
		aL = er
		aM = a4
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto Q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = et
	if et != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	ew = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kr
	ex = 1
	ks = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[64])))
	aS = Fn6999(m, ks, b+48, ex)
	a = m.M
	if aS == 0 {
		e = ex
		f = 5
		goto a
	}
	ey = 5
	kt = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[63])))
	a5 = Fn7000(m, aS, ez)
	a = m.M
	if a5 == 0 {
		aN = aS
		aO = ey
		goto i
	}
	eA = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[38])))
	kw = m.Env.PyDict_SetItem(m, kv, ez, a5)
	a = m.M
	if kw < eA {
		aJ = aS
		aK = ey
		aL = eA
		aM = a5
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	eF = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	eG = 1
	ky = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[66])))
	aT = Fn6999(m, ky, b+48, eG)
	a = m.M
	if aT == 0 {
		e = eG
		f = 6
		goto a
	}
	eH = 6
	kz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[65])))
	a6 = Fn7000(m, aT, eI)
	a = m.M
	if a6 == 0 {
		aN = aT
		aO = eH
		goto i
	}
	eJ = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[38])))
	kC = m.Env.PyDict_SetItem(m, kB, eI, a6)
	a = m.M
	if kC < eJ {
		aJ = aT
		aK = eH
		aL = eJ
		aM = a6
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	eO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	eP = 1
	kE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[68])))
	aU = Fn6999(m, kE, b+48, eP)
	a = m.M
	if aU == 0 {
		e = eP
		f = 7
		goto a
	}
	eQ = 7
	kF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[67])))
	a7 = Fn7000(m, aU, eR)
	a = m.M
	if a7 == 0 {
		aN = aU
		aO = eQ
		goto i
	}
	eS = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[38])))
	kI = m.Env.PyDict_SetItem(m, kH, eR, a7)
	a = m.M
	if kI < eS {
		aJ = aU
		aK = eQ
		aL = eS
		aM = a7
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
X:
	eX = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	cM = 1
	kK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[70])))
	aV = Fn6999(m, kK, b+48, cM)
	a = m.M
	if aV == 0 {
		e = cM
		f = 8
		goto a
	}
	eY = 8
	kL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[69])))
	a8 = Fn7000(m, aV, eZ)
	a = m.M
	if a8 == 0 {
		aN = aV
		aO = eY
		goto i
	}
	e0 = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[38])))
	kO = m.Env.PyDict_SetItem(m, kN, eZ, a8)
	a = m.M
	if kO < e0 {
		aJ = aV
		aK = eY
		aL = e0
		aM = a8
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Z:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[63])))
	a9 = Fn7001(m, kQ)
	a = m.M
	if a9 == 0 {
		e = cM
		f = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	cN = 0
	e5 = 11
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == cN {
		iJ = a9
		iK = e5
		iL = cN
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e8 + 1
bu:
	A = Fn7002(m, S)
	a = m.M
	if A == 0 {
		cd = 0
		E = cd
		z = S
		F = e5
		G = cN
		H = cd
		I = S
		J = cd
		K = cd
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	W = Fn7003(m, A)
	a = m.M
	if W == 0 {
		ce = 0
		aa = A
		ab = 11
		ac = ce
		ad = ce
		ae = S
		af = ce
		ag = ce
		goto f
	}
	fb = 0
	ba = 11
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[71])))
	kR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[72])))
	k = Fn7004(m, W, A, fd, fd, kR, fb)
	a = m.M
	if k == 0 {
		cO = 0
		E = A
		z = W
		F = ba
		G = fb
		H = cO
		I = S
		J = cO
		K = cO
		goto c
	}
	if A == S {
		goto bv
	}
	fe = 0
	kS = m.G1
	kT = m.Env.PyDict_SetItemString(m, k, kS+89309, S)
	a = m.M
	if kT < fe {
		bg = ba
		bh = fe
		bi = S
		goto l
	}
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	fh = 0
	fi = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[73])))
	kV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[60])))
	kW = m.Env.PyDict_SetItem(m, aw, kU, kV)
	a = m.M
	if kW < fh {
		bg = ba
		bh = fh
		bi = aw
		goto l
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kY = m.G9
	kZ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[74])))
	if kX != kY {
		goto bw
	}
	k0 = m.Env.PyDict_SetItem(m, k, fj, aw)
	a = m.M
	fk = k0
bx:
	fl = 0
	if fk < fl {
		bg = ba
		bh = fl
		bi = aw
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		goto ae
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an != 0 {
		goto by
	}
	bD = A
	bE = W
	bF = 14
	bG = 0
	bH = k
s:
	iH = 0
	p = bD
	q = bE
	r = bF
	s = bG
	t = iH
	u = bH
	v = iH
	goto b
l:
	iI = 0
	E = A
	z = W
	F = bg
	G = bh
	H = iI
	I = bi
	J = k
	K = iI
	goto c
ad:
	bD = A
	bE = W
	bF = ba
	bG = 0
	bH = k
	goto s
bw:
	k1 = m.Env.PyObject_SetItem(m, k, fj, aw)
	a = m.M
	fk = k1
	goto bx
by:
	fo = 0
	fp = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[75])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[61])))
	k4 = m.Env.PyDict_SetItem(m, an, k2, k3)
	a = m.M
	if k4 < fo {
		bf = fo
		goto m
	}
	fq = 0
	fr = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[76])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[77])))
	k7 = m.Env.PyDict_SetItem(m, an, k5, k6)
	a = m.M
	if k7 < fq {
		bf = fq
		goto m
	}
	fs = 0
	ft = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[78])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[79])))
	la = m.Env.PyDict_SetItem(m, an, k8, k9)
	a = m.M
	if la < fs {
		bf = fs
		goto m
	}
	fu = 0
	fv = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[80])))
	lc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[79])))
	ld = m.Env.PyDict_SetItem(m, an, lb, lc)
	a = m.M
	if ld < fu {
		bf = fu
		goto m
	}
	fw = 0
	fx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[81])))
	lf = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[82])))
	lg = m.Env.PyDict_SetItem(m, an, le, lf)
	a = m.M
	if lg < fw {
		bf = fw
		goto m
	}
	cP = 0
	bm = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[72])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[38])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	ax = Fn7005(m, bm+821664, cP, lh, li, lj, lk)
	a = m.M
	if ax == cP {
		bf = cP
		goto m
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
	if bn == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	lm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ln = m.G9
	lo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[85])))
	if lm != ln {
		goto bz
	}
	lp = m.Env.PyDict_SetItem(m, k, fy, ax)
	a = m.M
	fz = lp
bA:
	fA = 0
	if fA <= fz {
		goto bB
	}
	p = A
	q = W
	r = 14
	s = fA
	t = 0
	u = k
	v = ax
	goto b
m:
	bg = 14
	bh = bf
	bi = an
	goto l
bz:
	lq = m.Env.PyObject_SetItem(m, k, fy, ax)
	a = m.M
	fz = lq
	goto bA
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto af
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		bD = A
		bE = W
		bF = 31
		bG = 0
		bH = k
		goto s
	}
	fD = 0
	fE = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[86])))
	ls = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[65])))
	lt = m.Env.PyDict_SetItem(m, aF, lr, ls)
	a = m.M
	if lt < fD {
		iG = fD
		goto ag
	}
	cQ = 0
	bo = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[87])))
	lv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	lw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[38])))
	lx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[88])))
	ay = Fn7005(m, bo+821680, cQ, lu, lv, lw, lx)
	a = m.M
	if ay == cQ {
		iG = cQ
		goto ag
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
	if bp == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	lz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lA = m.G9
	lB = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[89])))
	if lz != lA {
		goto bC
	}
	lC = m.Env.PyDict_SetItem(m, k, fF, ay)
	a = m.M
	fG = lC
bD:
	fH = 0
	if fH <= fG {
		goto bE
	}
	bg = 31
	bh = fH
	bi = ay
	goto l
ag:
	p = A
	q = W
	r = 31
	s = iG
	t = 0
	u = k
	v = aF
	goto b
bC:
	lD = m.Env.PyObject_SetItem(m, k, fF, ay)
	a = m.M
	fG = lD
	goto bD
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto ah
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fJ
	if fJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bD = A
		bE = W
		bF = 47
		bG = 0
		bH = k
		goto s
	}
	fK = 0
	fL = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[90])))
	lF = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[79])))
	lG = m.Env.PyDict_SetItem(m, az, lE, lF)
	a = m.M
	if lG < fK {
		c6 = fK
		goto x
	}
	fM = 0
	fN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[86])))
	lI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[79])))
	lJ = m.Env.PyDict_SetItem(m, az, lH, lI)
	a = m.M
	if lJ < fM {
		c6 = fM
		goto x
	}
	cR = 0
	bq = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[91])))
	lL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	lM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[38])))
	lN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[92])))
	aA = Fn7005(m, bq+821696, cR, lK, lL, lM, lN)
	a = m.M
	if aA == cR {
		c6 = cR
		goto x
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
	if br == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	lP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lQ = m.G9
	lR = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[93])))
	if lP != lQ {
		goto bF
	}
	lS = m.Env.PyDict_SetItem(m, k, fO, aA)
	a = m.M
	fP = lS
bG:
	fQ = 0
	if fQ <= fP {
		goto bH
	}
	p = A
	q = W
	r = 47
	s = fQ
	t = 0
	u = k
	v = aA
	goto b
x:
	bg = 47
	bh = c6
	bi = az
	goto l
bF:
	lT = m.Env.PyObject_SetItem(m, k, fO, aA)
	a = m.M
	fP = lT
	goto bG
bH:
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[71])))
	aW = Fn7006(m, W, lV, A, k)
	a = m.M
	if aW == 0 {
		goto ad
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fT = 0
	fU = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[38])))
	lY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[71])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aW)
	a = m.M
	if lZ < fT {
		iA = A
		iB = W
		iC = ba
		iD = fT
		iE = k
		iF = aW
		goto aj
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fZ {
		goto am
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f0
	if f0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto an
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71])))
	bb = Fn7001(m, l2)
	a = m.M
	if bb != 0 {
		goto bI
	}
	e = 1
	f = 55
	goto a
aj:
	p = iA
	q = iB
	r = iC
	s = iD
	t = 0
	u = iE
	v = iF
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		cf = 0
		L = bb
		N = 55
		O = cf
		P = cf
		Q = cf
		R = cf
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f5 + 1
bJ:
	cg = 55
	j = Fn7002(m, T)
	a = m.M
	if j == 0 {
		ch = 0
		p = T
		q = T
		r = cg
		s = ch
		t = ch
		u = ch
		v = ch
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	f8 = 0
	o = Fn7003(m, j)
	a = m.M
	if o == 0 {
		cS = 0
		p = cS
		q = T
		r = cg
		s = f8
		t = cS
		u = j
		v = cS
		goto b
	}
	cT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[94])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[72])))
	l4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[95])))
	g = Fn7004(m, o, j, f9, f9, l3, l4)
	a = m.M
	if g == 0 {
		bD = o
		bE = T
		bF = cg
		bG = f8
		bH = j
		goto s
	}
	if j == T {
		goto bK
	}
	ga = 0
	l5 = m.G1
	l6 = m.Env.PyDict_SetItemString(m, g, l5+89309, T)
	a = m.M
	if l6 < ga {
		iA = o
		iB = T
		iC = cg
		iD = ga
		iE = j
		iF = g
		goto aj
	}
bK:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto aq
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	gd = 0
	y = m.Env.PyList_New(m, gd)
	a = m.M
	if y == 0 {
		L = o
		N = 55
		O = gd
		P = 0
		Q = j
		R = g
		goto d
	}
	ao = 87
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		iy = ao
		goto ar
	}
	ge = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[80])))
	l9 = m.G5
	ma = m.Env.PyDict_SetItem(m, B, l8, l9)
	a = m.M
	if ge <= ma {
		goto bL
	}
	E = o
	z = y
	F = ao
	G = ge
	H = 0
	I = B
	J = j
	K = g
	goto c
ar:
	iz = 0
	p = o
	q = y
	r = iy
	s = iz
	t = iz
	u = j
	v = g
	goto b
bL:
	gf = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[78])))
	md = m.G5
	me = m.Env.PyDict_SetItem(m, B, mc, md)
	a = m.M
	if !(gf <= me) {
		E = o
		z = y
		F = ao
		G = gf
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	cU = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[81])))
	mh = m.G26
	mi = m.Env.PyDict_SetItem(m, B, mg, mh)
	a = m.M
	if !(cU <= mi) {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	gg = 0
	gh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[76])))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[96])))
	ml = m.Env.PyDict_SetItem(m, X, mj, mk)
	a = m.M
	if ml < gg {
		E = o
		z = y
		F = ao
		G = gg
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gi = 0
	gj = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[80])))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[97])))
	mo = m.Env.PyDict_SetItem(m, X, mm, mn)
	a = m.M
	if mo < gi {
		E = o
		z = y
		F = ao
		G = gi
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gk = 0
	gl = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	mq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[98])))
	mr = m.Env.PyDict_SetItem(m, X, mp, mq)
	a = m.M
	if mr < gk {
		E = o
		z = y
		F = ao
		G = gk
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gm = 0
	gn = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[81])))
	mt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[99])))
	mu = m.Env.PyDict_SetItem(m, X, ms, mt)
	a = m.M
	if mu < gm {
		E = o
		z = y
		F = ao
		G = gm
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	cV = 0
	bs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	mw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	mx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[38])))
	my = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	ap = Fn7005(m, bs+821712, cV, mv, mw, mx, my)
	a = m.M
	if ap == cV {
		E = o
		z = y
		F = ao
		G = cV
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	mA = m.Env.PyList_Append(m, y, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = B
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = X
	gq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gq + 1
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mC = m.G9
	mD = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[85])))
	if mB != mC {
		goto bO
	}
	mE = m.Env.PyDict_SetItem(m, g, gv, ap)
	a = m.M
	gw = mE
bP:
	gx = 0
	if gx <= gw {
		goto bQ
	}
	p = o
	q = y
	r = ao
	s = ap
	t = gx
	u = j
	v = g
	goto b
bO:
	mF = m.Env.PyObject_SetItem(m, g, gv, ap)
	a = m.M
	gw = mF
	goto bP
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gy {
		goto au
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gz
	if gz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bt = 142
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		iy = bt
		goto ar
	}
	gA = 0
	gB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[102])))
	mH = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[67])))
	mI = m.Env.PyDict_SetItem(m, aq, mG, mH)
	a = m.M
	if mI < gA {
		p = o
		q = y
		r = bt
		s = aq
		t = gA
		u = j
		v = g
		goto b
	}
	cW = 0
	gC = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[86])))
	mK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[79])))
	mL = m.Env.PyDict_SetItem(m, aq, mJ, mK)
	a = m.M
	if mL < cW {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	bu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	mN = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[72])))
	mO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	mP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
	aB = Fn7005(m, bu+821728, 8, mM, mN, mO, mP)
	a = m.M
	if aB == 0 {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	if bv == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[105])))
	if mR != mS {
		goto bR
	}
	mU = m.Env.PyDict_SetItem(m, g, gD, aB)
	a = m.M
	gE = mU
bS:
	gF = 0
	if gF <= gE {
		goto bT
	}
	p = o
	q = y
	r = bt
	s = gF
	t = aB
	u = j
	v = g
	goto b
bR:
	mV = m.Env.PyObject_SetItem(m, g, gD, aB)
	a = m.M
	gE = mV
	goto bS
bT:
	gG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[94])))
	aG = Fn7006(m, o, mX, j, g)
	a = m.M
	if aG == 0 {
		gI = 0
		p = o
		q = y
		r = 55
		s = gI
		t = gI
		u = j
		v = g
		goto b
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn7007(m, y, aG)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gJ {
		goto aw
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gK
	if gK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gL = 0
	gM = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[38])))
	m0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[94])))
	m1 = m.Env.PyDict_SetItem(m, mZ, m0, aG)
	a = m.M
	if !(gL <= m1) {
		L = o
		N = 55
		O = gL
		P = aG
		Q = j
		R = g
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		goto ay
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto az
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto aA
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	if gU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[71])))
	bc = Fn7001(m, m3)
	a = m.M
	if bc == 0 {
		e = 1
		f = 147
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		cX = 0
		ai = 147
		aj = cX
		ak = cX
		al = bc
		am = cX
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gV {
		goto aB
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gW
	if gW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gX + 1
bU:
	ci = 147
	h = Fn7002(m, U)
	a = m.M
	if h == 0 {
		cY = 0
		L = U
		N = ci
		O = cY
		P = cY
		Q = U
		R = cY
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	l = Fn7003(m, h)
	a = m.M
	if l == 0 {
		cZ = 0
		L = U
		N = ci
		O = cZ
		P = cZ
		Q = cZ
		R = h
		goto d
	}
	c0 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[106])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[72])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[107])))
	c = Fn7004(m, l, h, g0, g0, m4, m5)
	a = m.M
	if c == 0 {
		g1 = 0
		L = U
		N = ci
		O = g1
		P = g1
		Q = l
		R = h
		goto d
	}
	if h == U {
		goto bV
	}
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, c, m6+89309, U)
	a = m.M
	if !(0 <= m7) {
		L = U
		N = ci
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
bV:
	g2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	g4 = 0
	w = m.Env.PyList_New(m, g4)
	a = m.M
	if w == 0 {
		ai = 147
		aj = g4
		ak = c
		al = l
		am = h
		goto g
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		L = w
		N = 179
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	g5 = 0
	aC = 179
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[80])))
	na = m.G5
	nb = m.Env.PyDict_SetItem(m, C, m9, na)
	a = m.M
	if nb < g5 {
		p = w
		q = C
		r = aC
		s = g5
		t = c
		u = l
		v = h
		goto b
	}
	g6 = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[78])))
	ne = m.G5
	nf = m.Env.PyDict_SetItem(m, C, nd, ne)
	a = m.M
	if nf < g6 {
		p = w
		q = C
		r = aC
		s = g6
		t = c
		u = l
		v = h
		goto b
	}
	c1 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[81])))
	ni = m.G26
	nj = m.Env.PyDict_SetItem(m, C, nh, ni)
	a = m.M
	if nj < c1 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	g7 = 0
	g8 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[76])))
	nl = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[108])))
	nm = m.Env.PyDict_SetItem(m, Y, nk, nl)
	a = m.M
	if !(g7 <= nm) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g7
		J = l
		K = h
		goto c
	}
	g9 = 0
	ha = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[80])))
	no = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[97])))
	np = m.Env.PyDict_SetItem(m, Y, nn, no)
	a = m.M
	if !(g9 <= np) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g9
		J = l
		K = h
		goto c
	}
	hb = 0
	hc = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[78])))
	nr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[98])))
	ns = m.Env.PyDict_SetItem(m, Y, nq, nr)
	a = m.M
	if !(hb <= ns) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hb
		J = l
		K = h
		goto c
	}
	hd = 0
	he = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[81])))
	nu = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[109])))
	nv = m.Env.PyDict_SetItem(m, Y, nt, nu)
	a = m.M
	if !(hd <= nv) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hd
		J = l
		K = h
		goto c
	}
	bw = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[110])))
	nx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	ny = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[38])))
	nz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[111])))
	ar = Fn7005(m, bw+821744, 0, nw, nx, ny, nz)
	a = m.M
	if ar == 0 {
		p = w
		q = C
		r = aC
		s = Y
		t = c
		u = l
		v = h
		goto b
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nB = m.Env.PyList_Append(m, w, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = C
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hf + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hg + 1
bX:
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nD = m.G9
	nE = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[85])))
	if nC != nD {
		goto bY
	}
	nF = m.Env.PyDict_SetItem(m, c, hl, ar)
	a = m.M
	hm = nF
bZ:
	hn = 0
	if hn <= hm {
		goto b0
	}
	aa = w
	ab = 179
	ac = hn
	ad = c
	ae = ar
	af = l
	ag = h
	goto f
bY:
	nG = m.Env.PyObject_SetItem(m, c, hl, ar)
	a = m.M
	hm = nG
	goto bZ
b0:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto aG
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		L = w
		N = 230
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	hq = 0
	c2 = 230
	hr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[102])))
	nI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[67])))
	nJ = m.Env.PyDict_SetItem(m, as, nH, nI)
	a = m.M
	if nJ < hq {
		aa = w
		ab = c2
		ac = hq
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	hs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[86])))
	nL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[79])))
	nM = m.Env.PyDict_SetItem(m, as, nK, nL)
	a = m.M
	if !(0 <= nM) {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	bx = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[112])))
	nO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[72])))
	nP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[38])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[113])))
	aD = Fn7005(m, bx+821760, 8, nN, nO, nP, nQ)
	a = m.M
	if aD == 0 {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = as
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nT = m.G9
	nU = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[105])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, c, ht, aD)
	a = m.M
	hu = nV
b2:
	if 0 <= hu {
		goto b3
	}
	L = w
	N = 230
	O = aD
	P = c
	Q = l
	R = h
	goto d
b1:
	nW = m.Env.PyObject_SetItem(m, c, ht, aD)
	a = m.M
	hu = nW
	goto b2
b3:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[106])))
	aH = Fn7006(m, l, nY, h, c)
	a = m.M
	if aH == 0 {
		L = w
		N = 147
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn7007(m, w, aH)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	hz = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[38])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[106])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, aH)
	a = m.M
	if !(0 <= n2) {
		ai = 147
		aj = aH
		ak = c
		al = l
		am = h
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hE {
		goto aL
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hF
	if hF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	hG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hG {
		goto aM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hH
	if hH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[71])))
	bd = Fn7001(m, n4)
	a = m.M
	if bd == 0 {
		e = 1
		f = 235
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hI = 0
		bX = 235
		bY = hI
		bZ = hI
		b0 = bd
		goto u
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
b4:
	cj = 235
	i = Fn7002(m, V)
	a = m.M
	if i == 0 {
		hM = 0
		ai = cj
		aj = hM
		ak = hM
		al = V
		am = V
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	n = Fn7003(m, i)
	a = m.M
	if n == 0 {
		hP = 0
		ai = cj
		aj = hP
		ak = i
		al = V
		am = hP
		goto g
	}
	c3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[114])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[72])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[115])))
	d = Fn7004(m, n, i, hQ, hQ, n5, n6)
	a = m.M
	if d == 0 {
		ai = cj
		aj = 0
		ak = i
		al = V
		am = n
		goto g
	}
	if i == V {
		goto b5
	}
	n7 = m.G1
	n8 = m.Env.PyDict_SetItemString(m, d, n7+89309, V)
	a = m.M
	if n8 < 0 {
		ai = cj
		aj = d
		ak = i
		al = V
		am = n
		goto g
	}
b5:
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	if x == 0 {
		bX = 235
		bY = d
		bZ = i
		b0 = n
		goto u
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ai = 267
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	ck = 267
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[80])))
	ob = m.G5
	oc = m.Env.PyDict_SetItem(m, D, oa, ob)
	a = m.M
	if oc < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[78])))
	of = m.G5
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if og < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[81])))
	oj = m.G26
	ok = m.Env.PyDict_SetItem(m, D, oi, oj)
	a = m.M
	if ok < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	bz = 267
	hT = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[76])))
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[116])))
	on = m.Env.PyDict_SetItem(m, Z, ol, om)
	a = m.M
	if on < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hU = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[97])))
	oq = m.Env.PyDict_SetItem(m, Z, oo, op)
	a = m.M
	if oq < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hV = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[78])))
	os = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[98])))
	ot = m.Env.PyDict_SetItem(m, Z, or, os)
	a = m.M
	if ot < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hW = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[81])))
	ov = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[117])))
	ow = m.Env.PyDict_SetItem(m, Z, ou, ov)
	a = m.M
	if ow < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	bA = m.G1
	hX = 0
	ox = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[118])))
	oy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	oz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	oA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[119])))
	at = Fn7005(m, bA+821776, hX, ox, oy, oz, oA)
	a = m.M
	if at == hX {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	oC = m.Env.PyList_Append(m, x, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = D
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hY + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Z
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hZ + 1
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h0 {
		goto aQ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h1
	if h1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto aR
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h3
	if h3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	oD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oE = m.G9
	oF = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[85])))
	if oD != oE {
		goto b8
	}
	oG = m.Env.PyDict_SetItem(m, d, h4, at)
	a = m.M
	h5 = oG
b9:
	h6 = 0
	if h6 <= h5 {
		goto ca
	}
	p = h6
	q = at
	r = 267
	s = d
	t = i
	u = x
	v = n
	goto b
b8:
	oH = m.Env.PyObject_SetItem(m, d, h4, at)
	a = m.M
	h5 = oH
	goto b9
ca:
	h7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		ai = 318
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	h9 = 0
	c4 = 318
	ia = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[102])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[67])))
	oK = m.Env.PyDict_SetItem(m, au, oI, oJ)
	a = m.M
	if oK < h9 {
		p = h9
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	c5 = 0
	ib = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[86])))
	oM = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[79])))
	oN = m.Env.PyDict_SetItem(m, au, oL, oM)
	a = m.M
	if oN < c5 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	bB = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[120])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[72])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[38])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	aE = Fn7005(m, bB+821792, 8, oO, oP, oQ, oR)
	a = m.M
	if aE == 0 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
	if bC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	oT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oU = m.G9
	oV = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[105])))
	if oT != oU {
		goto cb
	}
	oW = m.Env.PyDict_SetItem(m, d, ic, aE)
	a = m.M
	id = oW
cc:
	ie = 0
	if ie <= id {
		goto cd
	}
	aa = ie
	ab = 318
	ac = d
	ad = i
	ae = aE
	af = x
	ag = n
	goto f
cb:
	oX = m.Env.PyObject_SetItem(m, d, ic, aE)
	a = m.M
	id = oX
	goto cc
cd:
	ig = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ig {
		goto aT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ih
	if ih != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[114])))
	aI = Fn7006(m, n, oZ, i, d)
	a = m.M
	if aI == 0 {
		ai = 235
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Fn7007(m, x, aI)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	ik = 0
	il = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[38])))
	o2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[114])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aI)
	a = m.M
	if !(ik <= o3) {
		aa = ik
		ab = 235
		ac = d
		ad = i
		ae = aI
		af = 0
		ag = n
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < is {
		goto aY
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto e
	}
	iu = 0
	iv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[38])))
	o5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[122])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, be)
	a = m.M
	if !(iu <= o6) {
		cn = 1
		co = iu
		cp = be
		goto K
	}
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto h
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
a3:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto h
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+3782)
	a = m.M
	goto h
a5:
	jb = 0
	goto a6
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, ji, b, c, bD, dC, jj, jk, jl, dD, jm, S, jn, dE, jo, jp int32
	var jq, jr, js, bE, bF, dF, dG, dH, dI, dJ, dK, dL, dM, jt, k, bG int32
	var dN, dO, bi, cw, dP, dQ, cx, T, cy, dR, ju, jv, jw, jx, dS, dT int32
	var aF, jy, dU, dV, jz, jA, dW, e, dX, jB, dY, dZ, d0, aG, d1, d2 int32
	var d3, bH, jC, aH, d4, jD, bI, bJ, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, bK, bL, ee, ef, cz, eg, eh, ei, ej, ek, cA, bj, jE, cB, aI int32
	var jF, el, cC, em, cD, en, jG, aa, s, t, eo, bM, ep, jH, jI, jJ int32
	var eq, jK, U, jL, jM, bN, bO, er, es, et, eu, ev, ew, ex, ey, d int32
	var bP, ez, eA, aT, cE, eB, eC, jN, eD, jO, jP, eE, eF, bQ, eG, jQ int32
	var cF, bk, eH, jR, cG, bl, eI, jS, eJ, bR, eK, eL, bm, jT, jU, jV int32
	var jW, cH, eM, eN, eO, jX, jY, jZ, bS, eP, bn, eQ, bo, eR, bT, eS int32
	var eT, v, j0, j1, bp, ab, j2, bq, j3, br, j4, bs, j5, j6, eU, eV int32
	var i, j, u, g, bt, j7, j8, cI, j9, ka, eW, eX, kb, kc, kd, ke int32
	var D, bU, cJ, kf, kg, eY, eZ, kh, ki, kj, e0, kk, kl, cK, km, kn int32
	var e1, e2, ko, kp, kq, cL, kr, ks, e3, V, e4, kt, ku, kv, e5, kw int32
	var kx, aU, cM, e6, e7, e8, ky, kz, kA, kB, kC, kD, kE, kF, W, e9 int32
	var kG, kH, kI, kJ, fa, kK, kL, aV, cN, fb, fc, fd, kM, kN, kO, kP int32
	var kQ, kR, kS, kT, kU, kV, cO, cP, fe, ff, fg, fh, kW, fi, fj, kX int32
	var aW, aX, ac, aJ, kY, cQ, bV, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var kZ, ft, k0, fu, k1, k2, k3, fv, k4, k5, k6, k7, aY, fw, fx, k8 int32
	var ad, fy, bu, k9, fz, O, fA, aK, cR, bW, fB, fC, fD, fE, bX, fF int32
	var fG, fH, fI, fJ, fK, la, fL, lb, fM, lc, ld, le, fN, lf, lg, lh int32
	var li, aZ, fO, fP, cS, fQ, fR, fS, bY, bZ, fT, fU, lj, lk, ll, lm int32
	var ln, fV, fW, fX, fY, fZ, f0, f1, f2, cT, ae, af, ag, bv, l, n int32
	var o, p, q, F, r, w, b0, f3, f4, f5, f6, f7, b1, f8, f9, b2 int32
	var ga, gb, gc, a0, a1, a2, a3, lo, gd, lp, lq, lr, ge, ls, lt, lu int32
	var lv, G, gf, gg, gh, gi, lw, lx, ly, lz, lA, cU, gj, gk, lB, cV int32
	var gl, b3, gm, gn, gp, gq, bw, b4, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, b5, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, f, x, y, h, z, A, lC, gQ, lD, lE, lF, aL, cW, cX int32
	var cY, lG, gR, lH, lI, cZ, lJ, lK, lL, lM, gS, c0, E, gT, gU, gV int32
	var gW, gX, c1, gY, lN, lO, lP, lQ, gZ, g0, aM, lR, g1, g2, lS, lT int32
	var g3, B, g4, lU, g5, g6, g7, aN, g8, g9, ha, b6, lV, hb, aO, lW int32
	var b7, b8, hc, hd, he, hf, hg, hh, hi, hj, hk, bx, b9, hl, hm, c2 int32
	var hn, ho, hp, hq, hr, ca, lX, c3, aP, lY, hs, c4, ht, c5, hu, lZ int32
	var aQ, aR, aS, c6, hv, l3, l4, l5, l6, l7, l8, l9, hw, hx, hy, a4 int32
	var hz, ma, mb, mc, md, me, mf, mg, hA, hB, mh, mi, c7, c8, hC, hD int32
	var cb, cc, hE, hF, a5, hG, mj, mk, ml, hH, mm, C, hI, mn, mo, by int32
	var mp, mq, mr, c9, ms, mt, mu, P, mv, mw, ah, da, hJ, mx, my, mz int32
	var mA, cd, mB, mC, mD, mE, db, hK, mF, mG, mH, mI, mJ, mK, mL, ce int32
	var mM, dc, hL, mN, mO, mP, mQ, mR, mS, mT, hM, mU, hN, hO, hP, hQ int32
	var mV, mW, mX, mY, X, hR, mZ, hS, m0, m1, m2, H, dd, hT, hU, de int32
	var hV, m3, m4, df, hW, hX, m5, dg, hY, m6, hZ, cf, bz, m7, m8, h0 int32
	var h1, m9, na, nb, cg, nc, nd, dh, h2, ne, nf, ng, nh, ni, nj, nk int32
	var h3, nl, h4, ch, h5, nm, nn, no, h6, np, Y, nq, nr, a6, a7, h7 int32
	var h8, di, dj, h9, ia, ci, cj, ck, cl, ib, ai, ns, dk, ic, id, cm int32
	var dl, ie, ig, ih, ii, nt, nu, nv, dm, ij, ik, nw, bA, dn, do, dp int32
	var dq, dr, il, im, in, io, ip, iq, nx, ny, cn, ir, is, it, iu, iv int32
	var aj, ak, al, iw, ix, ds, co, cp, iy, cq, cr, cs, dt, I, J, K int32
	var L, Q, N, R, du, nz, nA, iz, dv, dw, dx, bB, Z, iA, iB, iC int32
	var iD, nB, nC, nD, nE, nF, dy, iE, iF, nG, dz, dA, iG, iH, iI, iJ int32
	var iK, iL, am, an, ao, ap, aq, ar, as, at, iM, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, ct, iN, iO, cu, iP, iQ, cv, iR, iS, iT int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, dB, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var nH, nI, je, jf, nJ, nK, jg, jh int64
	var nL, nM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, jq, jw, jJ, jW, jZ, kd, kj, kq, kv, kI, ln, lF, lP, l5, mc
	_, _, _, _, _, _, _, _, _ = ml, mH, mP, mX, m2, nb, ng, no, nv
	bC = 0
	ji = m.G0
	b = ji - 432
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bC
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bD != 0 {
		goto bd
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dC + 3895
	jj = m.G17
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, dC+68169, b)
	a = m.M
	cx = bC
ao:
	T = 0
	au = T
	av = T
	aw = T
	ax = cx
	ay = T
	az = T
	aA = T
	aB = T
	aC = 654
	aD = T
	aE = T
f:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ct == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
p:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cu == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if cv == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
r:
	iT = m.G1
	Fn8914(m, iT+41831, aC, iT+1770)
	a = m.M
	a8 = au
	a9 = av
	ba = aw
	bb = ax
	bc = ay
	bd = az
	be = aA
	bf = aB
	bg = aD
	bh = aE
	dB = 0
ap:
	if bc == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if be == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if bh == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i2 {
		goto w
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i3
	if i3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ba == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	m.G0 = b + 432
	return dB
be:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cy != 0 {
		goto bf
	}
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 55676
	ju = m.G17
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, dR+68169, b+32)
	a = m.M
	aW = bi
	aX = 656
i:
	ac = 0
	au = ac
	av = ac
	aw = ac
	ax = aW
	ay = k
	az = ac
	aA = ac
	aB = ac
	aC = aX
	aD = ac
	aE = ac
	goto f
bd:
	dD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dD {
		S = bD
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dD + 1
	jm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = jm
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = S
	jn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if jn == 0 {
		dE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dE + 78136
		jo = m.G17
		jp = *(*int32)(unsafe.Add(a, uint32(jo)))
		jq = m.Env.PyErr_Format(m, jp, dE+68169, b+16)
		a = m.M
		cx = 0
		goto ao
	}
	jr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	js = m.G32
	if jr == js {
		goto bh
	}
	dJ = S
	dK = 0
	dL = b + 400 | 4
	dM = -2147483645
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dK
	jt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jt
	k = Fn8902(m, dJ, dL, dM)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bG == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bi
	cw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	dP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if k != 0 {
		goto be
	}
	cx = bi
	goto ao
bh:
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dF {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dF + 1
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bF
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	dJ = bF
	dK = bE
	dL = b + 400
	dM = 4
	goto bi
c:
	iM = 0
	au = am
	av = iM
	aw = iM
	ax = an
	ay = k
	az = at
	aA = ao
	aB = ap
	aC = aq
	aD = ar
	aE = as
	goto f
g:
	lC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if lC != 0 {
		goto bl
	}
	gQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ + 48775
	lD = m.G17
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, gQ+68169, b+48)
	a = m.M
	am = f
	an = 0
	ao = x
	ap = y
	aq = 671
	ar = h
	as = z
	at = A
	goto c
as:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	f = gJ
	x = gK
	y = gL
	h = gM
	z = gN
	A = gP
	goto g
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if b0 == 0 {
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < f3 {
		goto D
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = f4
	if f4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
D:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f5
	if w == f5 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if b1 == 0 {
		goto F
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f8 {
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9
	if f9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b2 == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	gc = m.G1
	Fn8914(m, gc+41831, F, gc+1770)
	a = m.M
	Fn9126(m, bj, b+420, b+428, b+424)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = a2
	a3 = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if a3 == 0 {
		goto H
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lo)+64))
	if gd != 0 {
		goto bm
	}
	lp = m.Env.PyObject_Call(m, e, a3, int32(0))
	a = m.M
	G = lp
at:
	gf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto av
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if G == 0 {
		goto H
	}
	lw = m.G26
	if G == lw {
		goto aw
	}
	lx = m.G14
	if G == lx {
		goto aw
	}
	ly = m.G5
	if G != ly {
		goto bn
	}
aw:
	lz = m.G26
	cU = base.B2i32(G == lz)
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto bp
	}
	lB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8923(m, lB, a0, a1, a2)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cV
H:
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = aa
	if b3 == 0 {
		goto I
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gm {
		goto I
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gn
	if gn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto J
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bw = 0
	b4 = 656
	if t == bw {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		am = l
		an = bw
		ao = n
		ap = o
		aq = b4
		ar = p
		as = q
		at = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	am = l
	an = bw
	ao = n
	ap = o
	aq = b4
	ar = p
	as = q
	at = r
	goto c
d:
	bv = 0
	l = ae
	n = af
	o = bv
	p = bv
	q = bv
	F = ag
	r = bv
	w = bv
	goto a
ay:
	cT = 0
	l = d
	n = f0
	o = f1
	p = cT
	q = cT
	F = eT
	r = cT
	w = f2
	goto a
az:
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	f0 = 0
	f1 = 0
	f2 = fX
	goto ay
l:
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto aB
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	lj = Fn9110(m)
	a = m.M
	if lj != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bY
	lk = m.G1
	ll = m.G34
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, lk+56032, b+384)
	a = m.M
bq:
	fV = 0
	if ab != 0 {
		fX = fV
		goto az
	}
	fW = 0
	f0 = fW
	f1 = fW
	f2 = fV
	goto ay
K:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cR
	if bW == 0 {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fD + 1
br:
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aa
	if bX == 0 {
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fF {
		goto M
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fG
	if fG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto N
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if t == 0 {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[123])))
	lb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+64))
	if fM != 0 {
		goto bs
	}
	lc = m.Env.PyObject_Call(m, e, fL, int32(0))
	a = m.M
	aZ = lc
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aD
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	if aZ != 0 {
		goto bt
	}
	cS = 0
	au = d
	av = cS
	aw = cS
	ax = cS
	ay = k
	az = g
	aA = i
	aB = j
	aC = 656
	aD = D
	aE = u
	goto f
aE:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 667
	r = g
	w = cL
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aK
	if aK != 0 {
		cR = aK
		goto K
	}
	goto aE
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cQ
	if bV == 0 {
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fk {
		goto Q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fl
	if fl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fm
	if s == fm {
		goto R
	}
	fn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fn {
		goto R
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fo
	if fo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if aa == 0 {
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto S
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	kZ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k0)+64))
	if fu != 0 {
		goto bu
	}
	k1 = m.Env.PyObject_Call(m, e, ft, int32(0))
	a = m.M
	aY = k1
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto aG
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	k8 = m.G5
	if aY != 0 {
		goto bv
	}
	ad = 0
	au = k8
	av = ad
	aw = ad
	ax = ad
	ay = k
	az = ad
	aA = ad
	aB = ad
	aC = 656
	aD = ad
	aE = ad
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aJ
	kY = m.G5
	if aJ != 0 {
		cQ = aJ
		goto P
	}
	ae = kY
	af = aT
	ag = 669
	goto d
bf:
	jx = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[124])))
	aF = m.Env.X_PyType_Lookup(m, dS, dT)
	a = m.M
	if aF == 0 {
		goto bw
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(jy)+136))
	if dU != 0 {
		goto bx
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		e = aF
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV + 1
	e = aF
aH:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dX
	jB = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[125])))
	aG = m.Env.X_PyType_Lookup(m, dZ, d0)
	a = m.M
	if aG == dX {
		goto by
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+136))
	if d2 != 0 {
		goto bz
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aG
	aH = aG
	d4 = d1
bB:
	jD = m.G32
	if d4 == jD {
		goto bC
	}
	d9 = aH
	ea = 0
	eb = b + 404
	ec = -2147483648
bD:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ea
	bK = Fn8902(m, d9, eb, ec)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if bL == ed {
		goto U
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+428))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aI:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ei
	if bK == ei {
		goto V
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	cA = b + 404
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cB = jE
bE:
	aI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if aI == 0 {
		goto bF
	}
	jF = m.G5
	if aI != jF {
		goto bG
	}
bF:
	el = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if el != 0 {
		cB = el
		goto bE
	}
	cC = 0
	aa = cC
	s = cC
	t = cC
bH:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eo
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bM != 0 {
		goto bI
	}
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep + 13400
	jH = m.G17
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, ep+68169, b+256)
	a = m.M
	ae = eo
	af = 0
	ag = 657
	goto d
bx:
	dW = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, aF, cy, dS)
	a = m.M
	if dW != 0 {
		e = dW
		goto aH
	}
	aW = bi
	aX = 656
	goto i
bw:
	jz = m.G4
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.Env.PyErr_SetObject(m, jA, dT)
	a = m.M
	aW = bi
	aX = 656
	goto i
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if fc != 0 {
		goto bK
	}
	fj = fi
bL:
	kX = m.Env.PyLong_FromLong(m, fj+1)
	a = m.M
	aJ = kX
	goto k
bM:
	fg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if e7 != 0 {
		goto bN
	}
	fh = fg
bO:
	kW = m.Env.PyLong_FromLong(m, fh+1)
	a = m.M
	aK = kW
	goto j
V:
	cO = 0
	cP = 656
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		aW = cO
		aX = cP
		goto i
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		aW = cO
		aX = cP
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aW = cO
	aX = cP
	goto i
by:
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	goto V
bz:
	bH = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, aG, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bH
	if bH == 0 {
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aH = bH
	d4 = jC
	goto bB
bC:
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d5 + 1
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d6 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto aK
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	d9 = bJ
	ea = bI
	eb = b + 400
	ec = 1
	goto bD
bG:
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = em + 1
bR:
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < en {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = en + 1
bS:
	jG = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aa = aI
	s = cD
	t = jG
	goto bH
bI:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eq {
		U = bM
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eq + 1
	jK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = jK
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = U
	jL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jM = m.G32
	if jL == jM {
		goto bU
	}
	ev = 0
	ew = U
	ex = cA
	ey = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ev
	d = Fn8902(m, ew, ex, ey)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if bP == 0 {
		goto W
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
W:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	if d != 0 {
		goto bW
	}
	ae = 0
	af = aT
	ag = 657
	goto d
bU:
	bN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	er = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < er {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = er + 1
bX:
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = es + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bO
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto aM
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	ev = bN
	ew = bO
	ex = b + 400
	ey = 2
	goto bV
bW:
	jN = m.G5
	if d == jN {
		goto bZ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G13
	if eD == jO {
		goto b0
	}
	jP = m.G11
	if eD != jP {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eE != 4 {
		bm = eE
		goto aN
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eG {
		cF = eF
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eG + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = jQ
b2:
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		cG = cF
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = jR
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		eJ = cG
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eJ = jS
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bl
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		i = bQ
		j = bk
		u = bl
		g = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
	i = bQ
	j = bk
	u = bl
	g = bR
h:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bt
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j8 = Fn9172(m, i, j7, j)
	a = m.M
	if bt <= j8 {
		goto b5
	}
	l = d
	n = i
	o = j
	p = bt
	q = u
	F = 661
	r = g
	w = 0
	goto a
bZ:
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if W != 0 {
		goto b6
	}
	e9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e9 + 25101
	kG = m.G17
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, e9+68169, b+272)
	a = m.M
	kJ = m.G5
	ae = kJ
	af = aT
	ag = 669
	goto d
b1:
	eT = 660
	v = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if v == 0 {
		ae = d
		af = aT
		ag = eT
		goto d
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(j1)+112))
	ab = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ab != 0 {
		goto b7
	}
	bY = j0 + 29282
	bZ = 0
	goto l
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eP + 1
b9:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bn
	eQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eQ + 1
ca:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bo
	eR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eR + 1
cb:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eS {
		i = bS
		j = bn
		u = bo
		g = bT
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS + 1
	i = bS
	j = bn
	u = bo
	g = bT
	goto h
aN:
	if bm < 5 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 4
	jT = m.G1
	jU = m.G34
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+107293, b+352)
	a = m.M
	ae = d
	af = aT
	ag = 660
	goto d
b0:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eL == 4 {
		goto b8
	}
	bm = eL
	goto aN
cc:
	cH = 0
	eM = 660
	if bm < cH {
		ae = d
		af = cH
		ag = eM
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bm
	eN = m.G1
	if bm == 1 {
		goto cd
	}
	eO = 29282
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eN + eO
	jX = m.G34
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, eN+56032, b+368)
	a = m.M
	ae = d
	af = cH
	ag = eM
	goto d
cd:
	eO = 107829
	goto ce
b7:
	j2 = m.G1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bq == 0 {
		bY = j2 + 107829
		bZ = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bq
	j3 = m.G1
	br = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if br == 0 {
		bY = j3 + 29282
		bZ = 2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = br
	j4 = m.G1
	bs = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bs == 0 {
		bY = j4 + 29282
		bZ = 3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bs
	j5 = m.T0[bp].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j6 = Fn9108(m, j5, 4)
	a = m.M
	if j6 < 0 {
		fX = v
		goto az
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		i = ab
		j = bq
		u = br
		g = bs
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = ab
	j = bq
	u = br
	g = bs
	goto h
b5:
	cI = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ka = Fn9172(m, j, j9, i)
	a = m.M
	if !(cI <= ka) {
		l = d
		n = i
		o = j
		p = cI
		q = u
		F = 662
		r = g
		w = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eW != 0 {
		goto cf
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eX + 9151
	kb = m.G17
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+68169, b+288)
	a = m.M
cg:
	l = d
	n = i
	o = j
	p = cI
	q = u
	F = 663
	r = g
	w = 0
	goto a
ch:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bU
	cJ = 664
	kf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kg = Fn9172(m, D, kf, d)
	a = m.M
	if bU <= kg {
		goto ci
	}
	l = d
	n = i
	o = j
	p = D
	q = u
	F = cJ
	r = g
	w = bU
	goto a
cf:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = Fn9112(m, eW, ke, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = D
	if D != 0 {
		goto ch
	}
	goto cg
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eY == 0 {
		eZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ + 9151
		kh = m.G17
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, eZ+68169, b+304)
		a = m.M
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = bU
		goto a
	}
	e0 = 0
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kl = Fn9172(m, eY, kk, d)
	a = m.M
	if !(e0 <= kl) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = cJ
		r = g
		w = e0
		goto a
	}
	cK = 0
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kn = Fn9172(m, d, km, D)
	a = m.M
	if !(cK <= kn) {
		l = d
		n = i
		o = j
		p = D
		q = u
		F = 665
		r = g
		w = cK
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if e1 != 0 {
		goto cj
	}
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = e2 + 9151
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_Format(m, kp, e2+68169, b+320)
	a = m.M
	e3 = cK
ck:
	l = d
	n = i
	o = j
	p = D
	q = u
	F = 666
	r = g
	w = e3
	goto a
cl:
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V != 0 {
		goto cm
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e4 + 17963
	kt = m.G17
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, e4+68169, b+336)
	a = m.M
	goto aE
cj:
	cL = 0
	kr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = Fn9172(m, d, kr, e1)
	a = m.M
	if cL <= ks {
		goto cl
	}
	e3 = cL
	goto ck
cm:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kw = m.G27
	kx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[126])))
	if e5 != kw {
		goto cn
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if cM&1 == 0 {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		cR = aU
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e6 + 1
	cR = aU
	goto K
cn:
	kD = m.G25
	if e5 != kD {
		goto cp
	}
	nL = *(*float64)(unsafe.Add(a, uint32(V)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(nL, float64(1)))
	a = m.M
	aK = kE
	goto j
co:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto bM
	}
	if e8 != 2 {
		goto cq
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	je = nH<<30 | nI
	if e7 != 0 {
		goto cr
	}
	jf = je
cs:
	ky = m.Env.PyLong_FromLongLong(m, jf+1)
	a = m.M
	aK = ky
	goto j
cq:
	kz = m.G27
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, aU)
	a = m.M
	aK = kC
	goto j
cr:
	jf = 0 - je
	goto cs
cp:
	kF = m.Env.PyNumber_InPlaceAdd(m, V, aU)
	a = m.M
	aK = kF
	goto j
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kK = m.G27
	kL = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[126])))
	if fa != kK {
		goto ct
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cN&1 == 0 {
		goto cu
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fb {
		cQ = aV
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb + 1
	cQ = aV
	goto P
ct:
	kR = m.G25
	if fa != kR {
		goto cv
	}
	nM = *(*float64)(unsafe.Add(a, uint32(W)+8))
	kS = m.Env.PyFloat_FromDouble(m, base.F64_add(nM, float64(1)))
	a = m.M
	aJ = kS
	goto k
cu:
	fc = cN & 2
	fd = int32(uint32(cN) >> 3)
	if fd == 1 {
		goto bJ
	}
	if fd != 2 {
		goto cw
	}
	nJ = int64(*(*uint32)(unsafe.Add(a, uint32(W)+16)))
	nK = int64(*(*uint32)(unsafe.Add(a, uint32(W)+12)))
	jg = nJ<<30 | nK
	if fc != 0 {
		goto cx
	}
	jh = jg
cy:
	kM = m.Env.PyLong_FromLongLong(m, jh+1)
	a = m.M
	aJ = kM
	goto k
cw:
	kN = m.G27
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	aJ = kQ
	goto k
cx:
	jh = 0 - jg
	goto cy
cv:
	kT = m.Env.PyNumber_InPlaceAdd(m, W, aV)
	a = m.M
	aJ = kT
	goto k
bN:
	fh = 0 - fg
	goto bO
bK:
	fj = 0 - fi
	goto bL
bu:
	k2 = m.G1
	k3 = m.Env.Py_EnterRecursiveCall(m, k2+14230)
	a = m.M
	if k3 != 0 {
		goto aO
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, e, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		aY = fv
		goto aF
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto aO
	}
	k5 = m.G1
	k6 = m.G24
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+53462)
	a = m.M
aO:
	aY = 0
	goto aF
bv:
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	bu = 0
	k9 = m.G5
	if 1073741823 < fy {
		f = k9
		x = bu
		y = bu
		h = bu
		z = bu
		A = bu
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fz
	O = 0
	fA = m.G5
	if fz != 0 {
		f = fA
		x = O
		y = O
		h = O
		z = O
		A = O
		goto g
	}
	gJ = fA
	gK = O
	gL = O
	gM = O
	gN = O
	gO = aY
	gP = O
	goto as
bs:
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+14230)
	a = m.M
	if le != 0 {
		goto aP
	}
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, e, fL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fN != 0 {
		aZ = fN
		goto aC
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto aP
	}
	lg = m.G1
	lh = m.G24
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+53462)
	a = m.M
aP:
	aZ = 0
	goto aC
bt:
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	fS = 0
	a8 = d
	a9 = fS
	ba = fS
	bb = 0
	bc = k
	bd = g
	be = i
	bf = j
	bg = D
	bh = u
	dB = g
	goto ap
bp:
	if a0 == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gv
	if a1 == gv {
		goto Y
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto Y
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gy
	if a2 == gy {
		goto Z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto Z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	gB = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aa
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gC
	if b5 == gC {
		goto aa
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gD {
		goto aa
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gE
	if gE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	gF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if t == 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gH {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gI
	if gI != 0 {
		f = l
		x = n
		y = o
		h = p
		z = q
		A = r
		goto g
	}
	gJ = l
	gK = n
	gL = o
	gM = p
	gN = q
	gO = t
	gP = r
	goto as
bm:
	lq = m.G1
	lr = m.Env.Py_EnterRecursiveCall(m, lq+14230)
	a = m.M
	if lr != 0 {
		goto aR
	}
	ge = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, e, a3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ge != 0 {
		G = ge
		goto at
	}
	ls = m.Env.PyErr_Occurred(m)
	a = m.M
	if ls != 0 {
		goto aR
	}
	lt = m.G1
	lu = m.G24
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetString(m, lv, lt+53462)
	a = m.M
aR:
	G = 0
	goto at
bn:
	lA = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cU = lA
	goto bo
bl:
	aL = m.Env.PyDict_Copy(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = aL
	cW = 0
	cX = 671
	if aL == cW {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	if gR == 0 {
		goto cz
	}
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+14230)
	a = m.M
	if lI != 0 {
		goto ac
	}
	cZ = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, cY, l1, aL)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ == 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cZ
	E = cZ
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	if A == gV {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if c1 != 0 {
		goto cC
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY + 55676
	lN = m.G17
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, gY+68169, b+64)
	a = m.M
aT:
	cb = 0
	cc = 673
ae:
	hE = 0
	au = f
	av = hE
	aw = hE
	ax = cb
	ay = k
	az = E
	aA = x
	aB = y
	aC = cc
	aD = h
	aE = z
	goto f
cz:
	c0 = m.Env.PyObject_Call(m, cY, l1, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c0
	if c0 == 0 {
		am = f
		an = cW
		ao = x
		ap = y
		aq = cX
		ar = h
		as = z
		at = A
		goto c
	}
	E = c0
	goto cB
ac:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gS
	am = f
	an = gS
	ao = x
	ap = y
	aq = cX
	ar = h
	as = z
	at = A
	goto c
cA:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ac
	}
	lK = m.G1
	lL = m.G24
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+53462)
	a = m.M
	goto ac
aU:
	iL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iL + 1
cD:
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = k
	bd = E
	be = x
	bf = y
	bg = iK
	bh = z
	dB = E
	goto ap
b:
	du = 0
	Fn8873(m, du)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn8873(m, nz)
	a = m.M
	Fn8873(m, du)
	a = m.M
	Fn8873(m, Q)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+424))
	Fn8873(m, nA)
	a = m.M
	iz = m.G1
	Fn8914(m, iz+41831, R, iz+1770)
	a = m.M
	Fn9126(m, ca, b+424, b+428, b+420)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dx
	bB = m.Env.PyTuple_FromArray(m, b+400, int32(3))
	a = m.M
	if bB == du {
		goto af
	}
	Z = Fn8911(m, B, bB, 0)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iA {
		goto aV
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iB
	if iB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto aW
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iD
	if iD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aW:
	if Z == 0 {
		goto af
	}
	nB = m.G26
	if Z == nB {
		goto aX
	}
	nC = m.G14
	if Z == nC {
		goto aX
	}
	nD = m.G5
	if Z != nD {
		goto cE
	}
aX:
	nE = m.G26
	dy = base.B2i32(Z == nE)
cF:
	iE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iE {
		goto aY
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iF
	if iF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	if dy < 0 {
		goto af
	}
	if dy != 0 {
		goto cG
	}
	nG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8923(m, nG, dv, dw, dx)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dz
af:
	Fn8905(m, ca, aR, aQ, aS)
	a = m.M
	au = I
	av = J
	aw = K
	ax = L
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = N
	aE = z
	goto f
m:
	dt = 0
	I = f
	J = dt
	K = dt
	L = dt
	Q = cr
	N = h
	R = cs
	goto b
n:
	cr = 0
	cs = cq
	goto m
o:
	iy = 0
	I = f
	J = iy
	K = C
	L = iy
	Q = co
	N = h
	R = cp
	goto b
ag:
	I = f
	J = P
	K = C
	L = ah
	Q = ds
	N = h
	R = 699
	goto b
aZ:
	I = f
	J = P
	K = C
	L = ah
	Q = ix
	N = h
	R = 704
	goto b
e:
	iw = 0
	I = H
	J = iw
	K = iw
	L = aj
	Q = ak
	N = X
	R = al
	goto b
a0:
	aj = 0
	ak = iv
	al = bz
	goto e
a1:
	if aR == 0 {
		goto ah
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto ah
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ah:
	if aQ == 0 {
		goto ai
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		goto ai
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	if aS == 0 {
		goto aj
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[123])))
	cn = Fn8911(m, B, ny, 0)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ir {
		goto a2
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = is
	if is != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	if cn != 0 {
		goto cH
	}
	au = dr
	av = dn
	aw = do
	ax = dp
	ay = k
	az = E
	aA = x
	aB = y
	aC = 673
	aD = dq
	aE = z
	goto f
cI:
	if a5 != 0 {
		goto cJ
	}
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hQ + 9151
	mV = m.G17
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, hQ+68169, b+112)
	a = m.M
	cq = 708
	goto n
a3:
	dn = hN
	do = hO
	dp = hP
	dq = h
	dr = f
	goto a1
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if hF == 0 {
		goto cI
	}
	if a5 != 0 {
		goto cK
	}
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hG + 9151
	mj = m.G17
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, hG+68169, b+208)
	a = m.M
	cq = 683
	goto n
ak:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = g4
	lU = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[125])))
	aN = m.Env.X_PyType_Lookup(m, g6, g7)
	a = m.M
	if aN == g4 {
		goto cL
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+136))
	if g9 != 0 {
		goto cM
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ha + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = aN
	hb = g8
	aO = aN
cO:
	lW = m.G32
	if hb == lW {
		goto cP
	}
	hg = -2147483648
	hh = aO
	hi = cA
	hj = 0
cQ:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hj
	bx = Fn8902(m, hh, hi, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bx
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if b9 == hk {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hp
	if bx == hp {
		goto am
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hq {
		goto a6
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hr
	if hr != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	c3 = lX
cR:
	aP = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aP == 0 {
		goto cS
	}
	lY = m.G5
	if aP != lY {
		goto cT
	}
cS:
	hs = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if hs != 0 {
		c3 = hs
		goto cR
	}
	c4 = 0
	aQ = c4
	aR = c4
	aS = c4
cU:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c6 != 0 {
		goto cV
	}
	hv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hv + 72633
	l3 = m.G17
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, hv+68169, b+80)
	a = m.M
cW:
	cq = 674
	goto n
cC:
	lQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[124])))
	aM = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aM == 0 {
		goto cX
	}
	lR = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(lR)+136))
	if g1 != 0 {
		goto cY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g2 {
		B = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = g2 + 1
	B = aM
	goto ak
cY:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aM, c1, gZ)
	a = m.M
	if g3 != 0 {
		B = g3
		goto ak
	}
	goto aT
cX:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, g0)
	a = m.M
	goto aT
am:
	c7 = 0
	c8 = 673
	hC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hC {
		cb = c7
		cc = c8
		goto ae
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hD
	if hD != 0 {
		cb = c7
		cc = c8
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cb = c7
	cc = c8
	goto ae
cL:
	mh = m.G4
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	m.Env.PyErr_SetObject(m, mi, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	goto am
cM:
	b6 = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, aN, g5, g6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b6
	if b6 == 0 {
		goto am
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	hb = lV
	aO = b6
	goto cO
cP:
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hc + 1
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b8
	he = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < he {
		goto a7
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hf
	if hf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hg = 1
	hh = b8
	hi = b + 400
	hj = b7
	goto cQ
cT:
	ht = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ht {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ht + 1
c1:
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hu + 1
c2:
	lZ = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aQ = aP
	aR = c5
	aS = lZ
	goto cU
c3:
	hw = 0
	hx = m.Env.PyDict_Contains(m, c6, k)
	a = m.M
	if hw <= hx {
		goto c4
	}
	cr = hw
	cs = 674
	goto m
cV:
	l6 = m.G5
	if c6 != l6 {
		goto c3
	}
	l7 = m.G1
	l8 = m.G16
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+71904)
	a = m.M
	goto cW
c4:
	if hx == 1 {
		hy = 0
		hN = hy
		hO = hy
		hP = 0
		goto a3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a4 == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hz + 53304
		ma = m.G17
		mb = *(*int32)(unsafe.Add(a, uint32(ma)))
		mc = m.Env.PyErr_Format(m, mb, hz+68169, b+96)
		a = m.M
		cq = 681
		goto n
	}
	md = m.G26
	if a4 == md {
		goto a8
	}
	me = m.G14
	if a4 == me {
		goto a8
	}
	mf = m.G5
	if a4 != mf {
		goto c5
	}
a8:
	mg = m.G26
	hF = base.B2i32(a4 == mg)
	goto a4
c5:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if hA <= hB {
		hF = hB
		goto a4
	}
	cr = hA
	cs = 681
	goto m
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hH {
		C = a5
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hH + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = mm
c6:
	hI = 0
	mn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mo = Fn9172(m, C, mn, k)
	a = m.M
	if !(hI <= mo) {
		co = hI
		cp = 684
		goto o
	}
	by = 0
	mp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mq = Fn9172(m, C, mp, E)
	a = m.M
	if !(by <= mq) {
		co = by
		cp = 685
		goto o
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = Fn9112(m, C, mr, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	if c9 == 0 {
		co = by
		cp = 693
		goto o
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c9
	Fn8873(m, ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn9112(m, mt, mu, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	if P == 0 {
		co = by
		cp = 694
		goto o
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = Fn9112(m, mv, mw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ah
	if ah == 0 {
		I = f
		J = P
		K = C
		L = 0
		Q = by
		N = h
		R = 695
		goto b
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = da
	hJ = 696
	mx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	my = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mz = m.G5
	mA = Fn9172(m, mx, my, mz)
	a = m.M
	if mA < da {
		I = f
		J = P
		K = C
		L = ah
		Q = da
		N = h
		R = hJ
		goto b
	}
	cd = 0
	mB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mD = m.G5
	mE = Fn9172(m, mB, mC, mD)
	a = m.M
	if mE < cd {
		I = f
		J = P
		K = C
		L = ah
		Q = cd
		N = h
		R = hJ
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if db == 0 {
		hK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = hK + 72633
		mF = m.G17
		mG = *(*int32)(unsafe.Add(a, uint32(mF)))
		mH = m.Env.PyErr_Format(m, mG, hK+68169, b+224)
		a = m.M
		ds = cd
		goto ag
	}
	mI = m.G5
	if db == mI {
		mJ = m.G1
		mK = m.G16
		mL = *(*int32)(unsafe.Add(a, uint32(mK)))
		m.Env.PyErr_SetString(m, mL, mJ+71756)
		a = m.M
		ds = cd
		goto ag
	}
	ce = 0
	mM = m.Env.PyDict_DelItem(m, db, P)
	a = m.M
	if mM < ce {
		ds = ce
		goto ag
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dc == 0 {
		hL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = hL + 72633
		mN = m.G17
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, hL+68169, b+240)
		a = m.M
		I = f
		J = P
		K = C
		L = ah
		Q = ce
		N = h
		R = 704
		goto b
	}
	mQ = m.G5
	if dc == mQ {
		mR = m.G1
		mS = m.G16
		mT = *(*int32)(unsafe.Add(a, uint32(mS)))
		m.Env.PyErr_SetString(m, mT, mR+71756)
		a = m.M
		ix = ce
		goto aZ
	}
	hM = 0
	mU = m.Env.PyDict_SetItem(m, dc, k, C)
	a = m.M
	if mU < hM {
		ix = hM
		goto aZ
	}
	hN = P
	hO = C
	hP = ah
	goto a3
cJ:
	mY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = Fn9112(m, a5, mY, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = X
	hR = 0
	if X == 0 {
		cr = hR
		cs = 708
		goto m
	}
	Fn8873(m, h)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if mZ != 0 {
		goto c7
	}
	hS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hS + 9151
	m0 = m.G17
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, hS+68169, b+128)
	a = m.M
c8:
	dd = 0
	I = f
	J = dd
	K = dd
	L = dd
	Q = hR
	N = X
	R = 709
	goto b
c9:
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hT + 1
da:
	hU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(hU))) = X
	de = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hV {
		df = hU
		hW = de
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hV + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	df = m3
	hW = m4
db:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		dg = df
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hX + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dg = m5
dc:
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = k
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		hZ = dg
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hY + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hZ = m6
dd:
	*(*int32)(unsafe.Add(a, uint32(hZ)+12)) = E
	Fn8873(m, f)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cf
	bz = 710
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m8 = Fn9172(m, X, m7, H)
	a = m.M
	if m8 < cf {
		iv = cf
		goto a0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h0 != 0 {
		goto de
	}
	h1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h1 + 9151
	m9 = m.G17
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, h1+68169, b+144)
	a = m.M
	aj = 0
	ak = cf
	al = bz
	goto e
c7:
	H = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = H
	if H != 0 {
		goto c9
	}
	goto c8
de:
	cg = 0
	nc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nd = Fn9172(m, h0, nc, H)
	a = m.M
	if nd < cg {
		iv = cg
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dh == 0 {
		h2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = h2 + 72633
		ne = m.G17
		nf = *(*int32)(unsafe.Add(a, uint32(ne)))
		ng = m.Env.PyErr_Format(m, nf, h2+68169, b+160)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	nh = m.G5
	if dh == nh {
		ni = m.G1
		nj = m.G16
		nk = *(*int32)(unsafe.Add(a, uint32(nj)))
		m.Env.PyErr_SetString(m, nk, ni+71756)
		a = m.M
		aj = 0
		ak = cg
		al = bz
		goto e
	}
	h3 = 0
	nl = m.Env.PyDict_SetItem(m, dh, k, H)
	a = m.M
	if nl < h3 {
		ie = h3
		ig = bz
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h4
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ch != 0 {
		goto df
	}
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h5 + 51058
	nm = m.G17
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, h5+68169, b+176)
	a = m.M
	aj = 0
	ak = h4
	al = 714
	goto e
dg:
	ih = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ih != 0 {
		goto dh
	}
	ii = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii + 59955
	nt = m.G17
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, ii+68169, b+192)
	a = m.M
	aj = cm
	ak = ai
	al = dl
	goto e
a9:
	aj = ie
	ak = 0
	al = ig
	goto e
df:
	h6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < h6 {
		Y = ch
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = h6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = np
di:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = Y
	nq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nr = m.G32
	if nq == nr {
		goto dj
	}
	ci = -2147483648
	cj = Y
	ck = 0
	cl = cA
an:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ck
	ai = Fn8902(m, cj, cl, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ai
	ns = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn8873(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ib
	dk = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ic = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ba:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cm
	dl = 714
	if ai != 0 {
		goto dg
	}
	ie = cm
	ig = dl
	goto a9
dj:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h7 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = h7 + 1
dk:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = a7
	di = 1
	dj = b + 400
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h9 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	if ia != 0 {
		ci = di
		cj = a7
		ck = a6
		cl = dj
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ci = di
	cj = a7
	ck = a6
	cl = dj
	goto an
dh:
	dm = Fn9173(m, ai, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dm
	if dm == 0 {
		aj = cm
		ak = ai
		al = dl
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bA
	Fn8873(m, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	dn = bA
	do = bA
	dp = bA
	dq = X
	dr = H
	goto a1
cH:
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bc:
	iG = dr
	iH = dn
	iI = do
	iJ = dp
	iK = dq
	goto aU
cG:
	Fn8873(m, dv)
	a = m.M
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dA
	Fn8873(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dA
	Fn8873(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dA
	Fn8905(m, ca, aR, aQ, aS)
	a = m.M
	iG = I
	iH = J
	iI = K
	iJ = L
	iK = N
	goto aU
cE:
	nF = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	dy = nF
	goto cF
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, cw, b, X, Y, Z, az, aa, aA, ab, aB, ac, aC, ad, aD, cx int32
	var cy, aE, cz, aF, cA, aG, q, cB, ae, cC, af, cD, ag, cE, E, aH int32
	var ah, ai, aI, aj, aJ, ak, aK, al, aL, cF, aM, cG, aN, u, cH, aO int32
	var aP, cI, cJ, cK, g, aQ, cL, cM, aR, cN, cO, am, cP, v, aS, aT int32
	var cQ, cR, cS, aU, j, cT, cU, an, ao, aV, aW, aX, aY, w, r, aZ int32
	var a0, c, a1, a2, a3, a4, cV, cW, cX, cY, a5, a6, a7, a8, cZ, ap int32
	var c0, x, a9, ba, c1, c2, c3, bb, k, c4, c5, aq, ar, bc, bd, be int32
	var bf, bg, s, bh, y, f, bi, bj, bk, bl, bm, c6, c7, c8, c9, bn int32
	var bo, bp, bq, br, F, bs, da, bt, bu, n, db, dc, bv, bw, bx, by int32
	var bz, bA, bB, o, bC, dd, z, de, df, dg, dh, di, bD, bE, bF, bG int32
	var bH, h, bI, dj, as, dk, A, bJ, B, bK, bL, bM, bN, bO, bP, dl int32
	var dm, dn, bQ, i, do, bR, dp, bS, dq, dr, l, G, bT, ds, dt, at int32
	var au, bU, bV, bW, bX, bY, t, bZ, C, b0, b1, b2, b3, b4, b5, b6 int32
	var av, aw, ax, d, e, b7, H, I, b8, b9, p, J, ca, cb, K, cc int32
	var cd, L, ce, cf, N, cg, ch, O, ci, cj, P, Q, du, dv, dw, R int32
	var ck, cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct, cu, D int32
	var cv, dx, dy, dz, ay int64
	_, _, _, _ = cH, cK, db, dw
	W = 0
	cw = m.G0
	b = cw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	X = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	if l3 == W {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 98790
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29282
	cH = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto X
	}
	aO = u + 7868
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 4 {
		goto Z
	}
	aP = 5
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	cI = m.G16
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, u+107209, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto i
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cu = m.G1
	Fn9258(m, cu+98785, 135, cu+3054)
	a = m.M
	D = 0
d:
	m.G0 = b + 128
	return D
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 98790
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 29282
	du = m.G16
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, Q+107209, b+32)
	a = m.M
	goto f
b:
	aQ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	am = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cO, am, cP)
	a = m.M
	if v == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		j = v
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	j = v
B:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G32
	if cT == cU {
		goto ac
	}
	w = j
	r = 0
	aZ = b + 64 | 4
	a0 = -2147483645
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn9251(m, w, aZ, a0)
	a = m.M
	if r == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	if c == 0 {
		goto l
	}
	cV = m.G26
	if g == cV {
		goto D
	}
	cW = m.G14
	if g == cW {
		goto D
	}
	cX = m.G5
	if g != cX {
		goto ae
	}
D:
	cY = m.G26
	a7 = base.B2i32(g == cY)
af:
	if a7 != 0 {
		h = c
		goto E
	}
	a8 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[130])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ap, c0)
	a = m.M
	if x == 0 {
		goto ag
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		k = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a9 + 1
	k = x
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = m.G32
	if c4 == c5 {
		goto ah
	}
	bg = b + 68
	s = 0
	bh = -2147483647
	y = k
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = Fn9251(m, y, bg, bh)
	a = m.M
	if s == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bm = 137
	if f == 0 {
		d = bm
		e = c
		goto a
	}
	c6 = m.G26
	if f == c6 {
		goto H
	}
	c7 = m.G14
	if f == c7 {
		goto H
	}
	c8 = m.G5
	if f != c8 {
		goto aj
	}
H:
	c9 = m.G26
	bo = base.B2i32(f == c9)
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if bo != 0 {
		h = c
		goto E
	}
	br = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[133])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[134])))
	if bs < 1 {
		goto J
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if da != 28 {
		goto J
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[134]))) = bu
	n = *(*int32)(unsafe.Add(a, uint32(bt+991300+bu<<2)+1556))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(n))) = ay
	db = m.Env.PyObject_Init(m, n, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	o = n
al:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
am:
	dd = m.G2
	z = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	df = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	di = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	bD = Fn9421(m, de, dd+5319, df, o, dg, dh, di)
	a = m.M
	if bD == 0 {
		B = o
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	h = bD
E:
	bI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[130])))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	dk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dj, as, dk)
	a = m.M
	if A == 0 {
		goto an
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		i = A
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
	i = A
M:
	do = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[141])))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bS == 0 {
		goto ao
	}
	dq = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, i, bR)
	a = m.M
	l = dq
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto N
	}
	bT = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	ds = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dt = m.G32
	if ds == dt {
		goto ar
	}
	bY = b + 68
	t = 0
	bZ = -2147483646
	C = l
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b0 = Fn9251(m, C, bY, bZ)
	a = m.M
	if t == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if b0 != 0 {
		H = b0
		I = h
		goto at
	}
	d = 139
	e = h
a:
	b7 = m.G1
	Fn9258(m, b7+98785, d, b7+3054)
	a = m.M
	H = 0
	I = e
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		p = H
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		p = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = H
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if J == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O == 0 {
		D = p
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		D = p
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = p
	goto d
v:
	switch l2 + -4 {
	case 0:
		ah = W
		goto P
	case 1:
		goto au
	default:
		goto W
	}
w:
	cx = m.G1
	cy = Fn9409(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cx+98790)
	a = m.M
	if cy < 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE != 0 {
		q = aE
		goto av
	}
	cz = m.G14
	aF = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aF {
		goto aw
	}
	cA = m.G14
	*(*int32)(unsafe.Add(a, uint32(cA))) = aF + 1
aw:
	aG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	q = aG
av:
	if 3 < uint32(l2) {
		g = q
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cB != 0 {
		goto ax
	}
	P = l2
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	goto z
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto A
ax:
	ae = l2 + 1
	if ae == 4 {
		g = q
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b+96+ae<<2)))
	if cC == 0 {
		P = ae
		goto e
	}
	af = l2 + 2
	if af == 4 {
		g = q
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cD == 0 {
		P = af
		goto e
	}
	ag = l2 + 3
	if ag == 4 {
		g = q
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+96+ag<<2)))
	if cE == 0 {
		P = ag
		goto e
	}
	g = q
	goto b
P:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ah != 0 {
		g = ah
		goto b
	}
	cF = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aH
	}
	cG = m.G14
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aH:
	aN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	g = aN
	goto b
au:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ah = E
	goto P
X:
	aO = u + 8549
	goto Y
Z:
	aP = 4
	goto aa
l:
	a6 = m.G1
	Fn9258(m, a6+98785, 136, a6+3054)
	a = m.M
	p = 0
	goto p
ab:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto aJ
	}
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aT, cR)
	a = m.M
	if cS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	aU = Fn9265(m, am)
	a = m.M
	if aU == 0 {
		goto l
	}
	j = aU
	goto B
ac:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto Q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	w = an
	r = ao
	aZ = b + 64
	a0 = 4
	goto ad
ae:
	a5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= a5 {
		a7 = a5
		goto af
	}
	d = 137
	e = c
	goto a
u:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	d = aw
	e = ax
	goto a
an:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	dl = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bP, dm)
	a = m.M
	if dn != 0 {
		goto aM
	}
	d = 139
	e = h
	goto a
n:
	bK = 138
	bL = m.G1
	Fn9258(m, bL+37290, bK, bL+3054)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		d = bK
		e = c
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 138
	if bN == 0 {
		av = B
		aw = bO
		ax = c
		goto u
	}
	d = bO
	e = c
	goto a
ag:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto S
	}
	c1 = m.G20
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, ba, c2)
	a = m.M
	if c3 != 0 {
		goto aN
	}
	d = 137
	e = c
	goto a
S:
	bb = Fn9265(m, ap)
	a = m.M
	if bb != 0 {
		k = bb
		goto F
	}
	d = 137
	e = c
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bc + 1
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + 1
aP:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto T
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	bg = b + 64
	s = ar
	bh = 2
	y = aq
	goto ai
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		d = bm
		e = c
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	bB = 137
	if bA == 0 {
		av = f
		aw = bB
		ax = c
		goto u
	}
	d = bB
	e = c
	goto a
aj:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bn < 0 {
		goto aQ
	}
	bo = bn
	goto ak
J:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+152))
	bv = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if bv != 0 {
		o = bv
		goto al
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		B = bw
		goto n
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	B = by
	goto n
R:
	bQ = Fn9265(m, as)
	a = m.M
	if bQ != 0 {
		i = bQ
		goto M
	}
	d = 139
	e = h
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ao:
	dr = m.Env.PyObject_GetAttr(m, i, bR)
	a = m.M
	l = dr
	goto ap
aq:
	if G <= 1073741823 {
		goto aR
	}
	d = 139
	e = h
	goto a
ar:
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bY = b + 64
	t = au
	bZ = 3
	C = at
	goto as
aR:
	b5 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	b6 = 139
	if b5 != 0 {
		d = b6
		e = h
		goto a
	}
	av = i
	aw = b6
	ax = h
	goto u
}
