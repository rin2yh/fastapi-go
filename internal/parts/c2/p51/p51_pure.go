//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p50"
	"unsafe"
)

func Fn273(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115525)
	return b
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, iN, b, c, iO, iP, cS, iQ, iR, iS, cT, iT, b1, X, iU, cU int32
	var b2, cV, b3, cW, iV, cX, cY, cZ, iW, b4, iX, aE, c0, c1, iY, iZ int32
	var i0, b5, b6, aF, c2, aG, aH, Y, Z, i1, i2, R, c3, i3, b7, i4 int32
	var aI, c4, c5, i5, i6, i7, b8, b9, i8, c6, i9, c7, ja, jb, w, c8 int32
	var c9, jc, jd, bg, bh, da, db, dc, dd, de, aJ, df, ca, je, aK, dg int32
	var dh, cb, di, dj, H, jf, jg, jh, ji, jj, jk, aa, jl, dk, jm, dl int32
	var jn, jo, x, dm, dn, do, dp, jp, jq, bi, cc, dq, dr, ds, dt, du int32
	var an, dv, aL, jr, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, aN, js, jt, ju, jv, dJ, dK, ao, dL, dM, jw, jx, bj, dN int32
	var dO, dP, dQ, dR, dS, dT, cd, jy, jz, jA, jB, ab, jC, jD, ac, jE int32
	var dU, jF, dV, jG, jH, f, S, bk, dW, dX, dY, dZ, d0, jI, ce, jJ int32
	var aO, d1, d2, jK, jL, jM, d3, I, jN, d4, jO, d5, jP, jQ, u, d6 int32
	var d7, d8, jR, cf, jS, aP, d9, ea, jT, jU, jV, eb, ap, jW, jX, cg int32
	var ch, ec, ed, ee, ef, aQ, eg, aq, eh, jY, jZ, ei, ej, ek, el, em int32
	var en, eo, j0, j1, j2, bl, ci, ep, eq, er, es, et, eu, ev, aR, j3 int32
	var bm, ew, ex, cj, ey, ez, eA, eB, eC, eD, ck, eE, j4, eF, j5, j6 int32
	var j7, bn, eG, eH, cl, eI, eJ, g, h, i, j, bo, eK, eL, y, T int32
	var J, U, eM, bp, eN, eO, eP, bq, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var j8, ad, V, j9, eY, ka, kb, kc, kd, ke, cm, eZ, cn, e0, kf, e1 int32
	var co, e2, kg, kh, cp, e3, cq, e4, e5, ki, cr, kj, aS, e6, e7, kk int32
	var kl, km, e8, ae, e9, kn, fa, fb, fc, ar, fd, v, ko, kp, z, fe int32
	var ff, br, kq, kr, ks, kt, fg, fh, fi, fj, as, fk, fl, fm, aT, ku int32
	var kv, kw, kx, fn, fo, fp, at, fq, ky, kz, kA, fr, bs, fs, ft, fu int32
	var fv, aU, kB, kC, kD, kE, fw, fx, fy, n, fz, fA, kF, cs, kG, aV int32
	var fB, fC, kH, kI, kJ, fD, d, fE, kK, ct, kL, aW, fF, fG, kM, kN int32
	var kO, fH, K, kP, fI, kQ, fJ, kR, kS, o, fK, fL, fM, kT, fN, kU int32
	var cu, kV, fO, kW, kX, p, af, fP, cv, kY, fQ, fR, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, bt, la, cw, bu, fS, e, ag, cx, lb int32
	var fT, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, aX, k, fU int32
	var fV, fW, aY, lo, lp, cy, fX, fY, fZ, f0, f1, f2, cz, lq, l, ah int32
	var f3, f4, lr, bv, bw, cA, L, cB, f5, ls, f6, f7, cC, lt, aZ, cD int32
	var f8, lu, f9, ga, lv, gb, bx, by, cE, gc, lw, gd, ge, lx, gf, ly int32
	var lz, lA, gg, gh, gi, gj, gk, gl, lB, lC, cF, cG, gm, gn, gp, gq int32
	var au, gr, gs, ai, lD, aj, gt, a0, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, bz, gE, gF, gG, gH, gI, lE, lF, gJ, bA, gK, gL, gM, gN int32
	var gO, av, bB, bC, lG, lH, bD, gP, gQ, gR, gS, gT, gU, bE, gV, gW int32
	var cH, aw, ax, bF, gX, gY, gZ, g0, g1, g2, A, B, C, D, E, F int32
	var G, g3, g4, g5, g6, g7, g8, g9, ha, a1, a2, hb, a3, a4, a5, a6 int32
	var a7, a8, ay, ak, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, N, lI, lJ, ht, hu, hv, cI, hw, a9, hx, cJ int32
	var hy, az, aA, cK, cL, hz, hA, hB, hC, bG, hD, hE, hF, hG, hH, hI int32
	var aB, bH, bI, lK, lL, bJ, hJ, hK, hL, hM, hN, hO, aC, ba, W, hP int32
	var bK, lM, bL, bM, hQ, hR, hS, hT, hU, hV, q, al, bN, hW, hX, hY int32
	var bO, hZ, h0, h1, bP, h2, h3, h4, O, cM, lN, h5, h6, h7, cN, h8 int32
	var bb, h9, cO, ia, P, Q, cP, bc, lO, lP, lQ, lR, ib, ic, am, id int32
	var ie, lS, lT, bQ, ig, ih, bd, ii, bR, ij, ik, il, im, in, io, bS int32
	var ip, iq, bT, ir, is, bU, it, iu, iv, iw, ix, bV, iy, iz, iA, iB int32
	var iC, iD, aD, bW, bX, lU, lV, bY, iE, iF, iG, iH, iI, iJ, r, s int32
	var bZ, iK, iL, be, bf, cQ, lW, iM, b0, cR int32
	_, _, _ = lH, lL, lV
	t = 0
	iN = m.G0
	b = iN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iO {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		cR = t
	}
ar:
	m.G0 = b + 64
	return cR
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2106(m, l0)
	a = m.M
	cR = b0
	goto ar
f:
	cQ = 0
	lW = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if lW == cQ {
		b0 = cQ
		goto h
	}
	iM = m.G1
	Fn2223(m)
	a = m.M
	Fn2093(m, iM+50482, bf, iM+4405)
	a = m.M
	b0 = cQ
	goto h
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bZ == 0 {
		be = r
		bf = s
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		be = r
		bf = s
		goto f
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		be = r
		bf = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	be = r
	bf = s
	goto f
g:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == eM {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == eP {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eQ {
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eR
	if eR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	if U == eS {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	j8 = m.G22
	if eX == 0 {
		ba = y
		W = J
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	V = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ad == V {
		goto u
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j9)+84))
	if eY&67108864 == 0 {
		goto by
	}
	ka = Fn2235(m, ad, V)
	a = m.M
	cp = ka
as:
	if cp == 0 {
		ba = y
		W = J
		goto i
	}
u:
	e3 = m.G1
	Fn2093(m, e3+50462, J, e3+4405)
	a = m.M
	Fn2221(m, y, b+48, b+40, b+44)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[0])))
	cr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[1])))
	kj = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cr, kj)
	a = m.M
	if aS == 0 {
		goto bA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e6 {
		ae = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6 + 1
	ae = aS
at:
	e9 = 642
	kn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fa = m.Env.PyObject_IsInstance(m, kn, ae)
	a = m.M
	if fa != -1 {
		goto bB
	}
	fi = 0
	fj = ae
bC:
	as = 0
	a1 = fi
	a2 = fj
	hb = e9
	a3 = as
	a4 = as
	a5 = as
	a6 = as
	a7 = as
	a8 = as
bD:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	if a4 == ak {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ho {
		goto B
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hp
	if hp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a7 == 0 {
		goto C
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto C
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	N = *(*int32)(unsafe.Add(a, uint32(hs)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hs))) = lI
	if N == 0 {
		goto bE
	}
	lJ = m.G5
	if N != lJ {
		goto bF
	}
bE:
	ht = 0
	if N == ht {
		goto D
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hu {
		goto D
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hv
	if hv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	hy = 0
	az = hy
	aA = hy
	cK = ht
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	Fn2221(m, ay, b+16, b+20, b+24)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hz {
		goto au
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hA
	if hA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
au:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	if bG == hB {
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hD {
		goto E
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hE
	if hE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	if az == 0 {
		goto F
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		goto F
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if aA == 0 {
		goto G
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto G
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI == 0 {
		goto av
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lK == aB {
		goto av
	}
	lL = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = bI
	if bJ == 0 {
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hJ {
		goto H
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hK
	if hK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto I
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hN {
		goto J
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hO
	if hO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	ba = ay
	W = hb
i:
	hP = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(hP)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hS {
		goto L
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hT
	if hT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == al {
		goto N
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto N
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
N:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == hY {
		goto O
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hZ {
		goto O
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h0
	if h0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == h1 {
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto P
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h3
	if h3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h4)))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h4))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	if O == cM {
		goto bH
	}
	lN = m.G5
	if O != lN {
		goto bI
	}
bH:
	h5 = 0
	if O == h5 {
		goto Q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h6 {
		goto Q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h7
	if h7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	ia = 0
	P = ia
	Q = ia
	cP = h5
bJ:
	Fn2221(m, q, b+52, b+56, b+60)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lO = m.G18
	if bc == lO {
		goto aw
	}
	lP = m.G17
	if bc == lP {
		goto aw
	}
	lQ = m.G5
	if bc != lQ {
		goto bK
	}
aw:
	lR = m.G18
	ic = base.B2i32(bc == lR)
bL:
	if ic == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	id = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < id {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = id + 1
bM:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bQ = m.Env.PyObject_VectorcallMethod(m, lT, b+4, int32(-2147483647), ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ig {
		goto ax
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ih
	if ih != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bQ != 0 {
		goto bN
	}
	bd = 664
bO:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = cP
	if bR == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ij {
		goto R
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ik
	if ik != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto S
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto T
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ip {
		goto U
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq
	if iq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT == 0 {
		goto V
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU == 0 {
		r = q
		s = bd
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		r = q
		s = bd
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		r = q
		s = bd
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = q
	s = bd
	goto b
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eK {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eL
	if eL != 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	y = g
	T = h
	J = i
	U = j
	goto g
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[0])))
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[3])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ce, jJ)
	a = m.M
	if aO == dZ {
		goto bQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		I = aO
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	I = aO
az:
	jN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[4])))
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if d5 == 0 {
		goto bR
	}
	jP = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	u = jP
bS:
	if u == 0 {
		g = l1
		h = I
		i = S
		j = f
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aA
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	d8 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[0])))
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5])))
	jS = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cf, jS)
	a = m.M
	if aP == 0 {
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		ap = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9 + 1
	ap = aP
aB:
	jW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jX = m.G12
	if jW == jX {
		goto bU
	}
	aQ = u
	eg = cT
	aq = 0
	eh = -2147483646
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	jY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jY
	jZ = Fn2079(m, aQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jZ
	if aq == 0 {
		goto W
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eo != 0 {
		goto bW
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
k:
	dW = 0
	g = l1
	h = dW
	i = bk
	j = dW
	goto a
aE:
	jE = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[6])))
	jF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dV == 0 {
		goto bX
	}
	jG = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ac, dU)
	a = m.M
	f = jG
bY:
	S = 632
	if f != 0 {
		goto bP
	}
	bk = S
	goto k
bx:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c2
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if l2 != 0 {
		goto bZ
	}
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	Fn2064(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn2064(m, Z)
	a = m.M
	Fn2064(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn2234(m, Y, b+24, b+20, b+16)
	a = m.M
	Fn2221(m, Y, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[3])))
	R = Fn2078(m, i2)
	a = m.M
	if R != 0 {
		goto b0
	}
	cd = c2
aF:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2222(m, Y, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2064(m, jB)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	jC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2064(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	jD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2064(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	g = Y
	h = ab
	i = 636
	j = cd
	goto a
bw:
	iP = m.G5
	if l2 == iP {
		goto b1
	}
	cS = 610
	if l2 == 0 {
		r = l1
		s = cS
		goto b
	}
	iQ = m.G1
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+36591)
	a = m.M
	r = l1
	s = cS
	goto b
b1:
	cT = b + 8
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iT
b2:
	X = *(*int32)(unsafe.Add(a, uint32(b1)))
	if X == 0 {
		goto b3
	}
	iU = m.G5
	if X != iU {
		goto b4
	}
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if cU != 0 {
		b1 = cU
		goto b2
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	cX = b2
b5:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	b4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[3])))
	iX = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b4, iX)
	a = m.M
	if aE == cY {
		goto b6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	ac = aE
	goto aE
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cV + 1
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	cW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cW + 1
b9:
	iV = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	cX = iV
	goto b5
b6:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aG
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto ca
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	g = l1
	h = b5
	i = 632
	j = b5
	goto a
aG:
	b6 = Fn2096(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	if b6 != 0 {
		ac = b6
		goto aE
	}
	bk = 632
	goto k
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	jl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[7])))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dl == 0 {
		goto cb
	}
	jn = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aa, dk)
	a = m.M
	x = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	dm = 636
	if x == 0 {
		bk = dm
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	jp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jq = m.G12
	if jp == jq {
		goto cd
	}
	du = b + 8
	an = dp
	dv = -2147483647
	aL = x
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	jr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	aM = Fn2079(m, aL, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if an == 0 {
		goto X
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dy {
		goto aJ
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dz
	if dz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	if aM != 0 {
		goto cf
	}
	g = l1
	h = 0
	i = dm
	j = dA
	goto a
b0:
	i8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[7])))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if c7 == 0 {
		goto cg
	}
	ja = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, c6)
	a = m.M
	w = ja
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w != 0 {
		goto ci
	}
	cd = R
	goto aF
bZ:
	c3 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[3])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b7, i4)
	a = m.M
	if aI == 0 {
		goto cj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c4 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aa = aI
	goto aH
cj:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aK
	}
	i5 = m.G22
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, c5, i6)
	a = m.M
	if i7 != 0 {
		goto cl
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	g = l1
	h = b8
	i = 636
	j = b8
	goto a
aK:
	b9 = Fn2096(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	if b9 != 0 {
		aa = b9
		goto aH
	}
	bk = 636
	goto k
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cg:
	jb = m.Env.PyObject_GetAttr(m, R, c6)
	a = m.M
	w = jb
	goto ch
ci:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto aL
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jd = m.G12
	if jc == jd {
		goto cm
	}
	de = b + 8
	aJ = w
	df = -2147483647
	ca = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	je = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	aK = Fn2079(m, aJ, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn2064(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto aM
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	if aK == cb {
		cd = cb
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto aN
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dj
	if dj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	jf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2222(m, Y, jf, jg, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2118(m, Y, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	g = Y
	h = H
	i = 634
	j = H
	goto a
cm:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
co:
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < db {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = db + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto aO
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	de = b + 4
	aJ = bh
	df = 2
	ca = bg
	goto cn
cb:
	jo = m.Env.PyObject_GetAttr(m, aa, dk)
	a = m.M
	x = jo
	goto cc
cd:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto aP
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	du = b + 4
	an = cc
	dv = 2
	aL = bi
	goto ce
cf:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aQ
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	if aF == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if aH == 0 {
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if aG == 0 {
		goto aa
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto aa
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	js = m.G18
	if aN == js {
		goto aR
	}
	jt = m.G17
	if aN == jt {
		goto aR
	}
	ju = m.G5
	if aN != ju {
		goto cs
	}
aR:
	jv = m.G18
	dK = base.B2i32(aN == jv)
ct:
	if dK == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL + 1
cu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dM
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	bj = m.Env.PyObject_VectorcallMethod(m, jx, b+4, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto aS
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	if bj != 0 {
		goto cv
	}
	be = l1
	bf = 664
	goto f
cs:
	dJ = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto ct
	}
	r = l1
	s = 663
	goto b
l:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		b0 = dR
		goto h
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	b0 = dT
	goto h
cv:
	dP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto l
bX:
	jH = m.Env.PyObject_GetAttr(m, ac, dU)
	a = m.M
	f = jH
	goto bY
bQ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aT
	}
	jK = m.G22
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, d2, jL)
	a = m.M
	if jM != 0 {
		goto cw
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
aT:
	d3 = Fn2096(m, ce)
	a = m.M
	if d3 != 0 {
		I = d3
		goto az
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bR:
	jQ = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	u = jQ
	goto bS
aU:
	cl = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = l1
	h = cl
	i = S
	j = f
	goto a
bT:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cx
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ea, jU)
	a = m.M
	if jV == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eb = Fn2096(m, cf)
	a = m.M
	if eb == 0 {
		goto aU
	}
	ap = eb
	goto aB
bU:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ed + 1
cz:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aV
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	aQ = cg
	eg = b + 4
	aq = ch
	eh = 3
	goto bV
bW:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j1 = m.G12
	if j0 == j1 {
		goto cA
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = j2
	eu = -2147483647
	ev = cT
	aR = f
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	j3 = Fn2079(m, aR, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bm == 0 {
		goto ab
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aX
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aX:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eC != 0 {
		goto cC
	}
	eD = 0
	y = l1
	T = eD
	J = 632
	U = eD
	goto g
cA:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ep + 1
cD:
	eq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eq + 1
cE:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto aY
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	et = bl
	eu = 2
	ev = b + 4
	aR = ci
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eC
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		eF = ck
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = j4
cF:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j7
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cR = eF
	goto ar
by:
	kb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if -1 < kc {
		goto m
	}
	if -1 < eY {
		goto m
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if kd&1073741824 == 0 {
		goto m
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if ke&64 == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cm == 0 {
		goto cG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if eZ < 1 {
		ba = y
		W = J
		goto i
	}
	cn = cm + 16
	e0 = eZ
cH:
	kf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if kf == V {
		goto u
	}
	e1 = e0 + -1
	if e1 == 0 {
		ba = y
		W = J
		goto i
	}
	cn = cn + 4
	e0 = e1
	goto cH
m:
	kh = m.Env.PyErr_GivenExceptionMatches(m, ad, V)
	a = m.M
	cp = kh
	goto as
cG:
	co = ad
cI:
	if co == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if e2 != V {
		co = e2
		goto cI
	}
	goto u
cJ:
	kg = m.G24
	cp = base.B2i32(V == kg)
	goto as
aZ:
	a1 = g3
	a2 = 0
	hb = g4
	a3 = g5
	a4 = g6
	a5 = g7
	a6 = g8
	a7 = g9
	a8 = ha
	goto bD
c:
	g3 = A
	g4 = B
	g5 = C
	g6 = D
	g7 = E
	g8 = F
	g9 = 0
	ha = G
	goto aZ
a0:
	A = gX
	B = gY
	C = gZ
	D = 0
	E = g0
	F = g1
	G = g2
	goto c
d:
	bF = 0
	gX = aw
	gY = ax
	gZ = bF
	g0 = bF
	g1 = bF
	g2 = bF
	goto a0
a1:
	aw = 0
	ax = 642
	goto d
bA:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	kk = m.G22
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e7, kl)
	a = m.M
	if km == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn2096(m, cr)
	a = m.M
	if e8 == 0 {
		goto a1
	}
	ae = e8
	goto at
a2:
	cH = 0
	A = gV
	B = gW
	C = cH
	D = n
	E = cH
	F = cH
	G = v
	goto c
a3:
	gV = 0
	gW = 650
	goto a2
a4:
	gV = d
	gW = 651
	goto a2
e:
	gO = m.Env.PyThreadState_Get(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == 0 {
		goto a5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if lG == av {
		goto a5
	}
	lH = m.Env.PyException_SetTraceback(m, bC, av)
	a = m.M
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(gO)+88))
	*(*int32)(unsafe.Add(a, uint32(gO)+88)) = bC
	if bD == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gP {
		goto ad
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ
	if gQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ad:
	if bB == 0 {
		goto ae
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gR {
		goto ae
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gS
	if gS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	if av == 0 {
		goto af
	}
	gT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gT {
		goto af
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gU
	if gU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	aw = bE
	ax = 660
	goto d
a6:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto a7
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	if fk == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ku = m.G18
	if aT == ku {
		goto a8
	}
	kv = m.G17
	if aT == kv {
		goto a8
	}
	kw = m.G5
	if aT != kw {
		goto cL
	}
a8:
	kx = m.G18
	fp = base.B2i32(aT == kx)
cM:
	if fp == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fq + 1
cN:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ky
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fr = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kA, b+4, int32(-2147483646), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto a9
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	if bs != 0 {
		goto cO
	}
	aw = fr
	ax = 645
	goto d
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fb {
		goto ba
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fc
	if fc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	if fa == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd + 1
cP:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	z = m.Env.PyObject_VectorcallMethod(m, kp, b+4, int32(-2147483647), v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto bb
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	if z == 0 {
		br = 0
		gX = br
		gY = e9
		gZ = br
		g0 = br
		g1 = br
		g2 = v
		goto a0
	}
	kq = m.G18
	if z == kq {
		goto bc
	}
	kr = m.G17
	if z == kr {
		goto bc
	}
	ks = m.G5
	if z != ks {
		goto cQ
	}
bc:
	kt = m.G18
	fk = base.B2i32(z == kt)
	goto a6
cQ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fg <= fh {
		fk = fh
		goto a6
	}
	fi = fg
	fj = z
	goto bC
cL:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if fn <= fo {
		fp = fo
		goto cM
	}
	aw = fn
	ax = 644
	goto d
n:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kB = m.G18
	if aU == kB {
		goto bd
	}
	kC = m.G17
	if aU == kC {
		goto bd
	}
	kD = m.G5
	if aU != kD {
		goto cR
	}
bd:
	kE = m.G18
	fy = base.B2i32(aU == kE)
cS:
	if fy == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
cT:
	fA = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[0])))
	cs = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[10])))
	kG = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cs, kG)
	a = m.M
	if aV == 0 {
		goto cU
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		d = aV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
	d = aV
be:
	fE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[0])))
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11])))
	kL = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kK, ct, kL)
	a = m.M
	if aW == 0 {
		goto cV
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fF {
		K = aW
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fF + 1
	K = aW
bf:
	kP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[12])))
	kQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fJ == 0 {
		goto cW
	}
	kR = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	o = kR
cX:
	if o != 0 {
		goto cY
	}
	fK = 0
	A = d
	B = 651
	C = fK
	D = n
	E = K
	F = fK
	G = v
	goto c
cO:
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto n
cR:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cS
	}
	aw = fw
	ax = 648
	goto d
cU:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cZ
	}
	kH = m.G22
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fC, kI)
	a = m.M
	if kJ == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fD = Fn2096(m, cs)
	a = m.M
	if fD == 0 {
		goto a3
	}
	d = fD
	goto be
cV:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	kM = m.G22
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, fG, kN)
	a = m.M
	if kO == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn2096(m, ct)
	a = m.M
	if fH == 0 {
		goto a4
	}
	K = fH
	goto bf
cW:
	kS = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	o = kS
	goto cX
cY:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bg
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	kT = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[13])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if fO == 0 {
		goto c1
	}
	kW = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, cu, fN)
	a = m.M
	p = kW
c2:
	af = 652
	if p != 0 {
		goto c3
	}
	fP = 0
	A = d
	B = af
	C = o
	D = n
	E = fP
	F = fP
	G = v
	goto c
c1:
	kX = m.Env.PyObject_GetAttr(m, cu, fN)
	a = m.M
	p = kX
	goto c2
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kY = m.G27
	if cv != kY {
		goto c4
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if fQ <= 1073741823 {
		goto c5
	}
	e = p
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lb = m.G27
	if cx != lb {
		goto c6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		k = ag
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT + 1
	lc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = lc
ah:
	if aX != 0 {
		k = aX
		goto bh
	}
	A = d
	B = af
	C = o
	D = n
	E = 0
	F = e
	G = v
	goto c
bi:
	if 1073741823 < cw {
		e = bu
		goto ag
	}
	fS = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fS
	if fS != 0 {
		e = bu
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bu
	goto ag
c4:
	kZ = m.G26
	if cv != kZ {
		goto c7
	}
	k0 = m.G26
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+44))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bt = k2
bj:
	if bt != 0 {
		goto c8
	}
	A = d
	B = af
	C = o
	D = n
	E = p
	F = 0
	G = v
	goto c
c5:
	fR = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fR
	cw = fR
	bu = p
	goto bi
c7:
	k3 = m.G10
	if cv == k3 {
		k4 = m.G10
		k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
		k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		bt = k6
		goto bj
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[14])))
	k9 = m.Env.PyObject_Format(m, p, k8)
	a = m.M
	bt = k9
	goto bj
c8:
	la = *(*int32)(unsafe.Add(a, uint32(p)))
	cw = la
	bu = bt
	goto bi
bh:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fW = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[15])))
	lo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = 2
	fX = lo + lp + cy
	fY = 25
	fZ = 31
	f0 = 7
	f1 = fV<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fV)>>(uint(cy)%32))&f0 | (fU<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fU)>>(uint(cy)%32))&f0)
	f2 = 4
	if f1 < f2 {
		goto c9
	}
	cz = f2
da:
	lq = *(*int32)(unsafe.Add(a, uint32(fW+246528+cz<<2)))
	l = m.Env.PyUnicode_New(m, fX, lq)
	a = m.M
	if l == 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	ah = cz >> 1
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f3&32 == 0 {
		goto db
	}
	if f3&64 != 0 {
		goto dc
	}
	f4 = 28
dd:
	bv = l + f4
de:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ah) % 32))
	if bw < fX {
		goto o
	}
	cA = int32(1) << (uint(ah) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto ai
	}
	if bw < L {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cB&32 == 0 {
		goto df
	}
	if cB&64 != 0 {
		goto dg
	}
	f5 = 28
dh:
	f6 = e + f5
di:
	if int32(uint32(cB)>>2)&7 != cA {
		goto dj
	}
	f7 = L << (uint(ah) % 32)
	if f7 == 0 {
		goto ai
	}
	base.MemoryCopy(m, bv, f6, f7)
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		bx = L
		goto bk
	}
	if bw-aZ < L {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if cD&32 == 0 {
		goto dk
	}
	if cD&64 != 0 {
		goto dl
	}
	f8 = 28
dm:
	f9 = aY + f8
dn:
	if int32(uint32(cD)>>2)&7 == cA {
		goto do
	}
	ga = 0
	lv = m.Env.PyUnicode_CopyCharacters(m, l, L, aY, ga, aZ)
	a = m.M
	if ga <= lv {
		goto aj
	}
ak:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = d
	B = af
	C = o
	D = n
	E = k
	F = e
	G = v
	goto c
c6:
	ld = m.G26
	if cx == ld {
		le = m.G26
		lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
		lg = m.T0[lf].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lg
		goto ah
	}
	lh = m.G10
	if cx == lh {
		li = m.G10
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lk
		goto ah
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[14])))
	ln = m.Env.PyObject_Format(m, ag, lm)
	a = m.M
	aX = ln
	goto ah
c9:
	cz = f1
	goto da
db:
	lr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = lr
	goto de
dc:
	f4 = 20
	goto dd
p:
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lC = m.G12
	if lB == lC {
		goto dp
	}
	au = d
	gr = -2147483648
	gs = b + 8
	ai = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	lD = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[16])))
	if aj != 0 {
		goto dr
	}
	gE = au
	gF = o
	gG = ai
	gH = l
ds:
	gI = 0
	g3 = gE
	g4 = 650
	g5 = gF
	g6 = n
	g7 = gI
	g8 = gI
	g9 = gG
	ha = gH
	goto aZ
o:
	ly = m.G1
	lz = m.G34
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+55380)
	a = m.M
	goto ak
df:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f6 = ls
	goto di
dg:
	f5 = 20
	goto dh
dj:
	cC = 0
	lt = m.Env.PyUnicode_CopyCharacters(m, l, cC, e, cC, L)
	a = m.M
	if lt < cC {
		goto ak
	}
	goto ai
bk:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if by == 0 {
		goto p
	}
	if bw-by < bx {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cE&32 == 0 {
		goto dt
	}
	if cE&64 != 0 {
		goto du
	}
	gc = 28
dv:
	gd = k + gc
dw:
	if int32(uint32(cE)>>2)&7 == cA {
		goto dx
	}
	ge = 0
	lx = m.Env.PyUnicode_CopyCharacters(m, l, bx, k, ge, by)
	a = m.M
	if lx < ge {
		goto ak
	}
	goto p
dk:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	f9 = lu
	goto dn
dl:
	f8 = 20
	goto dm
aj:
	bx = aZ + L
	goto bk
do:
	gb = aZ << (uint(ah) % 32)
	if gb == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(L<<(uint(ah)%32))), f9, gb)
	goto aj
dt:
	lw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gd = lw
	goto dw
du:
	gc = 20
	goto dv
dx:
	gf = by << (uint(ah) % 32)
	if gf == 0 {
		goto p
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(bx<<(uint(ah)%32))), gd, gf)
	goto p
dp:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gm + 1
dy:
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
dz:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto bn
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	if gq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bn:
	au = cF
	gr = 1
	gs = b + 4
	ai = cG
	goto dq
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	gJ = 0
	bA = m.Env.PyObject_VectorcallMethod(m, lF, b+4, int32(-2147483646), gJ)
	a = m.M
	Fn2064(m, n)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bo:
	if bA != 0 {
		goto dB
	}
	aw = gJ
	ax = 649
	goto d
dr:
	gt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gt {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt + 1
dC:
	a0 = m.Env.PyObject_Vectorcall(m, au, gs, gr, aj)
	a = m.M
	if ai == 0 {
		goto al
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto al
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gv
	if gv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto bp
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gx
	if gx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto bq
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto br
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
br:
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto bs
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	if a0 != 0 {
		goto dA
	}
	bz = 0
	gE = bz
	gF = bz
	gG = bz
	gH = bz
	goto ds
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bF:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hw {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw + 1
dD:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if a9 != 0 {
		goto dE
	}
	cJ = 0
bt:
	az = cI
	aA = cJ
	cK = N
	goto bG
dE:
	hx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hx {
		cJ = a9
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hx + 1
	cJ = a9
	goto bt
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h8 + 1
dF:
	bb = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bb != 0 {
		goto dG
	}
	cO = 0
bu:
	P = cN
	Q = cO
	cP = O
	goto bJ
dG:
	h9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h9 {
		cO = bb
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h9 + 1
	cO = bb
	goto bu
j:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cP
	if bV == 0 {
		goto am
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		goto am
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
am:
	if P == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == 0 {
		goto bv
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lU == aD {
		goto bv
	}
	lV = m.Env.PyException_SetTraceback(m, bX, aD)
	a = m.M
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bX
	if bY == 0 {
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto ap
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ap:
	if bW == 0 {
		goto aq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	if aD == 0 {
		r = q
		s = W
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iI {
		r = q
		s = W
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ
	if iJ != 0 {
		r = q
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	r = q
	s = W
	goto b
bN:
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iv {
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iw
	if iw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
bK:
	ib = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if 0 <= ib {
		ic = ib
		goto bL
	}
	bd = 663
	goto bO
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, hN, b, cu, cv, bs, bt, cw, bu, cx, bv, cy, hO, hP, cz, aL int32
	var cA, aM, hQ, bw, hR, aN, cB, bx, by, cC, bz, cD, aO, cE, al, hS int32
	var cF, cG, hT, hU, hV, n, d, s, am, cH, cI, cJ, hW, bA, hX, an int32
	var cK, cL, hY, hZ, h0, cM, bB, cN, Z, h1, cO, h2, cP, h3, h4, z int32
	var bC, cQ, cR, cS, h5, h6, aP, bD, cT, cU, cV, cW, ad, cX, ao, cY int32
	var A, cZ, c0, c1, c2, c3, h7, h8, h9, ia, c4, c5, c6, c7, c8, c9 int32
	var ib, ic, da, ae, db, dc, dd, de, bE, df, id, bF, ie, ap, dg, dh int32
	var ig, ih, ii, di, H, ij, ik, aQ, bG, dj, dk, dl, dm, dn, do, aq int32
	var dp, il, aR, dq, dr, ds, dt, du, dv, dw, dx, t, f, dy, im, bH int32
	var in, ar, dz, dA, dB, io, ip, iq, bI, ir, bJ, as, dC, dD, dE, dF int32
	var dG, is, bK, it, at, dH, dI, iu, iv, iw, dJ, bL, R, ix, iy, aS int32
	var aT, dK, dL, dM, dN, dO, au, af, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var iz, bM, aU, dX, c, dY, dZ, iA, bN, iB, av, d0, d1, iC, iD, iE int32
	var d2, bO, S, iF, iG, aV, bP, d3, d4, d5, d6, d7, d8, aw, ag, B int32
	var d9, ea, eb, ec, bQ, ed, iH, iI, iJ, iK, ee, ef, eg, eh, ei, ej int32
	var ek, iL, iM, el, bR, em, en, eo, ep, iN, bS, iO, ax, eq, er, iP int32
	var iQ, iR, es, I, iS, et, iT, eu, iU, iV, C, bT, ev, ew, iW, iX int32
	var aW, aX, ex, ey, ez, eA, eB, eC, ay, ah, D, eD, eE, eF, eG, eH int32
	var eI, iY, iZ, i0, i1, eJ, eK, eL, eM, eN, aY, eO, i2, i3, eP, bU int32
	var eQ, eR, eS, i4, i5, T, eT, i6, eU, i7, eV, i8, i9, J, eW, eX int32
	var ja, jb, aZ, bV, eY, eZ, e0, e1, e2, e3, az, e4, jc, jd, e5, e6 int32
	var K, je, jf, jg, jh, e7, e8, e9, fa, fb, fc, fd, ji, jj, fe, bW int32
	var ff, fg, jk, fh, fi, fj, jl, jm, L, fk, jn, jo, a0, bX, fl, fm int32
	var fn, fo, fp, fq, aA, bY, aB, fr, fs, bZ, ft, fu, e, jp, jq, b0 int32
	var fv, fw, b1, fx, fy, b2, a1, jr, js, fz, aC, fA, fB, fC, jt, ju int32
	var b3, fD, fE, fF, fG, jv, jw, N, fH, jx, jy, a2, b4, fI, fJ, fK int32
	var fL, fM, aD, b5, fN, l, fO, fP, fQ, b6, jz, jA, U, jB, jC, b7 int32
	var b8, fR, fS, fT, fU, fV, b9, aE, fW, E, fX, fY, fZ, f0, jD, jE int32
	var jF, jG, f1, f2, f3, f4, f5, f6, jH, f7, jI, f8, jJ, jK, u, V int32
	var f9, jL, jM, ai, aa, ga, ca, gb, gc, gd, ge, jN, jO, v, jP, jQ int32
	var O, jR, jS, a3, cb, gf, gg, gh, gi, aF, cc, gj, gk, aG, gl, gm int32
	var gn, gp, gq, gr, gs, aH, gt, jT, jU, cd, gu, gv, gw, ce, cf, cg int32
	var aI, P, gx, gy, gz, gA, jV, jW, jX, jY, jZ, ch, gB, gC, j0, ci int32
	var j1, j2, j3, gD, j4, j5, j6, j7, j8, aJ, gE, gF, gG, gH, gI, gJ int32
	var gK, j9, ka, kb, kc, kd, cj, gL, gM, ck, gN, gO, gP, ke, kf, W int32
	var kg, gQ, kh, gR, ki, kj, F, gS, gT, gU, kk, gV, kl, gW, km, kn int32
	var a4, ko, kp, kq, a5, cl, gX, gY, gZ, g0, aj, g1, g2, g3, kr, ab int32
	var g4, ks, kt, cm, g5, g6, g7, g8, g9, ha, hb, hc, hd, ku, kv, he int32
	var cn, hf, hg, co, cp, cq, o, p, q, r, hh, hi, hj, hk, g, h int32
	var i, j, k, a6, hl, hm, a7, a8, a9, ba, bb, hn, ho, w, x, y int32
	var G, bc, hp, hq, bd, hr, hs, ht, cr, be, bf, bg, bh, hu, hv, Q int32
	var X, Y, kw, cs, bi, ct, bj, hw, ac, ak, hx, hy, bk, hz, hA, bl int32
	var hB, hC, bm, hD, hE, hF, bn, kx, ky, kz, bo, hG, hH, bp, hI, hJ int32
	var bq, hK, hL, hM, aK int32
	var kA, kB int64
	_, _, _ = hS, hV, kz
	br = 0
	hN = m.G0
	b = hN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cu = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == br {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto h
	}
	if bs == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 42111
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27635
	hS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a7
	}
	cF = al + 6745
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 2 {
		goto a9
	}
	cG = 3
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, al+124861, b)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp == 0 {
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hI {
		goto i
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hJ
	if hJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hK {
		goto j
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hL
	if hL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
j:
	hM = m.G1
	Fn5700(m, hM+42060, 1144, hM+3818)
	a = m.M
	aK = 0
g:
	m.G0 = b + 128
	return aK
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 42111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 27635
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, bn+124861, b+32)
	a = m.M
	goto h
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cI + 1
bc:
	cJ = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20])))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[21])))
	hX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bA, hX)
	a = m.M
	if an == 0 {
		goto bd
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	Z = an
bf:
	h1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[22])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if cP == 0 {
		goto bg
	}
	h3 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, Z, cO)
	a = m.M
	z = h3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bC = 1145
	if z == 0 {
		hh = s
		hi = n
		hj = bC
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h6 = m.G12
	if h5 == h6 {
		goto bi
	}
	ad = cS
	cX = b + 68
	ao = z
	cY = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	A = Fn5687(m, ao, cX, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if ad == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	if A != 0 {
		goto bk
	}
	g = 0
	h = s
	i = c3
	j = n
	k = bC
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		goto l
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hm
	if hm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if i == 0 {
		w = g
		x = h
		y = j
		G = k
		goto c
	}
	a7 = g
	a8 = h
	a9 = i
	ba = j
	bb = k
bl:
	hn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hn {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ho
	if ho != 0 {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a7
	x = a8
	y = ba
	G = bb
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto m
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hp {
		goto m
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hq
	if hq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bd == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	ht = m.G1
	Fn5700(m, ht+42060, G, ht+3818)
	a = m.M
	cr = 0
	if w == cr {
		Q = x
		X = cr
		Y = y
		goto d
	}
	be = w
	bf = x
	bg = cr
	bh = y
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	Q = bf
	X = bg
	Y = bh
d:
	kw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cs = Q
	bi = X
	ct = kw
	bj = Y
bn:
	if 1073741823 < ct {
		ac = bi
		ak = bj
		goto o
	}
	hw = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hw
	if hw != 0 {
		ac = bi
		ak = bj
		goto o
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	ac = bi
	ak = bj
o:
	hx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hx {
		goto L
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hy
	if hy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		aK = ac
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hD {
		aK = ac
		goto g
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hE
	if hE != 0 {
		aK = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aK = ac
	goto g
D:
	switch l2 + -2 {
	case 0:
		bx = br
		goto M
	case 1:
		goto bo
	default:
		goto a6
	}
E:
	hO = m.G1
	hP = Fn5903(m, l3, l1+l2<<2, b+64, b+88, l2, bs, hO+42111)
	a = m.M
	if hP < 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cz != 0 {
		aM = cz
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = aL
bp:
	if 1 < uint32(l2) {
		n = aM
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if hQ == 0 {
		hF = l2
		goto H
	}
	bw = l2 + 1
	if bw == 2 {
		n = aM
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+88+bw<<2)))
	if hR == 0 {
		hF = bw
		goto H
	}
	n = aM
	goto e
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	goto E
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	goto F
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	goto G
M:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cC {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cC + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bx != 0 {
		n = bx
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	n = aO
	goto e
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	bx = aN
	goto M
a7:
	cF = al + 7219
	goto a8
a9:
	cG = 2
	goto ba
bd:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto N
	}
	hY = m.G22
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, cL, hZ)
	a = m.M
	if h0 != 0 {
		goto by
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = cM
bz:
	g = 0
	h = s
	i = cN
	j = n
	k = 1145
	goto a
N:
	bB = Fn5703(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	if bB != 0 {
		Z = bB
		goto bf
	}
	cN = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bg:
	h4 = m.Env.PyObject_GetAttr(m, Z, cO)
	a = m.M
	z = h4
	goto bh
I:
	hk = 0
	g = hk
	h = hh
	i = hk
	j = hi
	k = hj
	goto a
bi:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cT {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cT + 1
bA:
	cU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ad = bD
	cX = b + 64
	ao = aP
	cY = 2
	goto bj
bk:
	h7 = m.G18
	if A == h7 {
		goto P
	}
	h8 = m.G17
	if A == h8 {
		goto P
	}
	h9 = m.G5
	if A != h9 {
		goto bC
	}
P:
	ia = m.G18
	c6 = base.B2i32(A == ia)
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c6 != 0 {
		goto bE
	}
	t = n
	f = s
bF:
	dy = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[20])))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[25])))
	in = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, im, bH, in)
	a = m.M
	if ar == 0 {
		goto bG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dz < 1073741824 {
		goto bH
	}
	if t != ar {
		goto r
	}
R:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[24])))
	it = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, is, bK, it)
	a = m.M
	if at == dF {
		goto bI
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	R = at
bK:
	ix = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iy = m.G12
	if ix == iy {
		goto bL
	}
	dO = -2147483647
	au = R
	af = 0
	dP = b + 68
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dQ = Fn5687(m, au, dP, dO)
	a = m.M
	if af == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	if dQ == dW {
		cq = dT
		goto t
	}
	iz = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = iz
	aU = dQ
bN:
	if 1073741823 < bM {
		c = aU
		goto u
	}
	dX = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		c = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aU
u:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dY
	dZ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[20])))
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[26])))
	iB = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bN, iB)
	a = m.M
	if av == dY {
		goto bO
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d0 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	S = av
bQ:
	iF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iG = m.G12
	if iF == iG {
		goto bR
	}
	d7 = -2147483647
	d8 = b + 68
	aw = S
	ag = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	B = Fn5687(m, aw, d8, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if ag == 0 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto v
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	eb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eb {
		goto T
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ec
	if ec != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	ed = 1153
	if B == bQ {
		o = bQ
		p = c
		q = ed
		r = f
		goto b
	}
	iH = m.G18
	if B == iH {
		goto U
	}
	iI = m.G17
	if B == iI {
		goto U
	}
	iJ = m.G5
	if B != iJ {
		goto bT
	}
U:
	iK = m.G18
	eg = base.B2i32(B == iK)
bU:
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	if eg == ej {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	el = 0
	bR = m.Env.PyObject_VectorcallMethod(m, iM, b+64, int32(-2147483646), el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bR != 0 {
		goto bX
	}
	o = el
	p = c
	q = 1154
	r = f
b:
	g = 0
	h = r
	i = o
	j = p
	k = q
	goto a
bC:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c4 <= c5 {
		c6 = c5
		goto bD
	}
	g = 0
	h = s
	i = c4
	j = n
	k = bC
	goto a
X:
	o = 0
	p = n
	q = 1149
	r = ae
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	da = 0
	ae = m.Env.PyObject_VectorcallMethod(m, ic, b+64, int32(-2147483646), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto Y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ae == 0 {
		g = 0
		h = s
		i = da
		j = n
		k = 1146
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	df = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[20])))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[24])))
	ie = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, id, bF, ie)
	a = m.M
	if ap == bE {
		goto bZ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		H = ap
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg + 1
	H = ap
aa:
	ij = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ik = m.G12
	if ij == ik {
		goto b0
	}
	dn = -2147483647
	do = 0
	aq = H
	dp = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	il = Fn5687(m, aq, dp, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = il
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dv != 0 {
		goto b2
	}
	w = ds
	x = ae
	y = n
	G = 1149
	goto c
bZ:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto b3
	}
	ig = m.G22
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dh, ih)
	a = m.M
	if ii == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	di = Fn5703(m, bF)
	a = m.M
	if di == 0 {
		goto X
	}
	H = di
	goto aa
b0:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dj + 1
b4:
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	dn = 2
	do = aQ
	aq = bG
	dp = b + 64
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = dv
	f = ae
	goto bF
t:
	g = 0
	h = f
	i = cq
	j = t
	k = 1151
	goto a
x:
	cq = 0
	goto t
r:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if dD <= 1073741823 {
		goto b6
	}
	c = t
	goto u
ae:
	if 1073741823 < bJ {
		goto af
	}
	dC = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if t == as {
		goto R
	}
	goto r
bG:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b7
	}
	io = m.G22
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dB, ip)
	a = m.M
	if iq == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	bI = Fn5703(m, bH)
	a = m.M
	if bI == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ir
	as = bI
	goto ae
bH:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	bJ = dA
	as = ar
	goto ae
af:
	if t == as {
		goto R
	}
	goto r
b6:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	bM = dE
	aU = t
	goto bN
bI:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ag
	}
	iu = m.G22
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dI, iv)
	a = m.M
	if iw != 0 {
		goto b8
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	cq = dJ
	goto t
ag:
	bL = Fn5703(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	if bL == 0 {
		goto x
	}
	R = bL
	goto bK
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bL:
	aS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
b9:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	dO = 2
	au = aT
	af = aS
	dP = b + 64
	goto bM
bO:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ai
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d1, iD)
	a = m.M
	if iE != 0 {
		goto cb
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	o = d2
	p = c
	q = 1153
	r = f
	goto b
ai:
	bO = Fn5703(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	if bO != 0 {
		S = bO
		goto bQ
	}
	o = 0
	p = c
	q = 1153
	r = f
	goto b
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d3 + 1
cc:
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	d7 = 2
	d8 = b + 64
	aw = aV
	ag = bP
	goto bS
bT:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if ef < ee {
		o = ee
		p = c
		q = ed
		r = f
		goto b
	}
	eg = ef
	goto bU
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[20])))
	bS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[21])))
	iO = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bS, iO)
	a = m.M
	if ax == eo {
		goto ce
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eq {
		I = ax
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq + 1
	I = ax
ak:
	iS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[28])))
	iT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eu == 0 {
		goto cf
	}
	iU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, I, et)
	a = m.M
	C = iU
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bT = 1156
	if C == 0 {
		o = I
		p = c
		q = bT
		r = f
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iX = m.G12
	if iW == iX {
		goto ch
	}
	eB = -2147483647
	eC = b + 68
	ay = C
	ah = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	D = Fn5687(m, ay, eC, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if ah == 0 {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eG {
		goto am
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH
	if eH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	if D == eI {
		o = eF
		p = c
		q = bT
		r = f
		goto b
	}
	iY = m.G18
	if D == iY {
		goto an
	}
	iZ = m.G17
	if D == iZ {
		goto an
	}
	i0 = m.G5
	if D != i0 {
		goto cj
	}
an:
	i1 = m.G18
	eL = base.B2i32(D == i1)
ck:
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto ao
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eN
	if eN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ao:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if eL == aY {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eP = 0
	bU = m.Env.PyObject_VectorcallMethod(m, i3, b+64, int32(-2147483646), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto ap
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bU != 0 {
		goto cn
	}
	o = eP
	p = c
	q = 1157
	r = f
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bR
	Y = c
	goto d
aq:
	o = 0
	p = c
	q = 1156
	r = f
	goto b
ce:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto co
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, er, iQ)
	a = m.M
	if iR == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	es = Fn5703(m, bS)
	a = m.M
	if es == 0 {
		goto aq
	}
	I = es
	goto ak
cf:
	iV = m.Env.PyObject_GetAttr(m, I, et)
	a = m.M
	C = iV
	goto cg
ch:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex + 1
cp:
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ez = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	eB = 2
	eC = b + 64
	ay = aX
	ah = aW
	goto ci
cj:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eK < eJ {
		o = eJ
		p = c
		q = bT
		r = f
		goto b
	}
	eL = eK
	goto ck
cl:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[21])))
	T = Fn5681(m, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	eT = 1159
	if T == eS {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	i6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[30])))
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eV == 0 {
		goto cr
	}
	i8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, T, eU)
	a = m.M
	J = i8
cs:
	if J == 0 {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G12
	if ja == jb {
		goto ct
	}
	e2 = -2147483647
	e3 = 0
	az = J
	e4 = b + 68
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	jc = Fn5687(m, az, e4, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5650(m, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K != 0 {
		goto cv
	}
	w = 0
	x = f
	y = c
	G = 1159
	goto c
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bU
	Y = c
	goto d
cr:
	i9 = m.Env.PyObject_GetAttr(m, T, eU)
	a = m.M
	J = i9
	goto cs
ct:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eY + 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eZ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eZ + 1
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto au
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	e2 = 2
	e3 = aZ
	az = bV
	e4 = b + 64
	goto cu
cv:
	je = m.G18
	if K == je {
		goto av
	}
	jf = m.G17
	if K == jf {
		goto av
	}
	jg = m.G5
	if K != jg {
		goto cy
	}
av:
	jh = m.G18
	e9 = base.B2i32(K == jh)
cz:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fc
	if e9 == fc {
		goto cA
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fd + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = 0
	bW = m.Env.PyObject_VectorcallMethod(m, jj, b+64, int32(-2147483646), fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto ax
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fg
	if fg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	if bW != 0 {
		goto cC
	}
	w = fe
	x = f
	y = c
	G = 1160
	goto c
cy:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto cz
	}
	o = e7
	p = c
	q = 1159
	r = f
	goto b
cA:
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if fh&536870912 == 0 {
		goto cD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if fi <= 1073741823 {
		goto cE
	}
	ac = f
	ak = c
	goto o
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bW
	Y = c
	goto d
cD:
	if fh&268435456 != 0 {
		goto cF
	}
	e = f
z:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[32])))
	b0 = Fn5681(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	if b0 != 0 {
		goto cG
	}
	w = 0
	x = e
	y = c
	G = 1169
	goto c
cE:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	cs = f
	bi = f
	ct = fj
	bj = c
	goto bn
cF:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[32])))
	L = Fn5681(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	fk = 1167
	if L == 0 {
		o = 0
		p = c
		q = fk
		r = f
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jo = m.G12
	if jn == jo {
		goto cH
	}
	fp = -2147483647
	fq = b + 68
	aA = L
	bY = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	aB = Fn5687(m, aA, fq, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	Fn5650(m, bY)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	if aB == bZ {
		o = bZ
		p = c
		q = fk
		r = f
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		e = aB
		goto z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		e = aB
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = aB
	goto z
cH:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fl {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fl + 1
cJ:
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	fp = 2
	fq = b + 64
	aA = a0
	bY = bX
	goto cI
cG:
	fv = m.Env.PyObject_IsInstance(m, e, b0)
	a = m.M
	if fv == -1 {
		fw = 0
		g = fw
		h = e
		i = fw
		j = c
		k = 1169
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if fv == b2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	if a1 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 2
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fz = 0
	aC = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fC = 1170
	if aC != 0 {
		goto cM
	}
	g = 0
	h = e
	i = fz
	j = c
	k = fC
	goto a
cL:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[34])))
	N = Fn5681(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	fH = 1172
	if N != 0 {
		goto cN
	}
	g = 0
	h = e
	i = b2
	j = c
	k = fH
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b3 = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aD
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if b3 == 0 {
		hh = e
		hi = c
		hj = fC
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = e
	X = b3
	Y = c
	goto d
cN:
	jx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jy = m.G12
	if jx == jy {
		goto cO
	}
	fM = b + 68
	aD = N
	b5 = 0
	fN = -2147483648
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	l = Fn5687(m, aD, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	Fn5650(m, b5)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	if l != 0 {
		goto cQ
	}
	g = 0
	h = e
	i = fQ
	j = c
	k = fH
	goto a
cO:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fI {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fI + 1
cR:
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	fM = b + 64
	aD = a2
	b5 = b4
	fN = 1
	goto cP
cQ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[36])))
	U = Fn5681(m, jA)
	a = m.M
	if U == 0 {
		w = l
		x = e
		y = c
		G = 1174
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jC = m.G12
	if jB == jC {
		goto cT
	}
	fV = b + 68
	b9 = b6
	aE = U
	fW = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	E = Fn5687(m, aE, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	Fn5650(m, b9)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto aH
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fZ
	if fZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	f0 = 1174
	if E == 0 {
		g = l
		h = e
		i = fX
		j = c
		k = f0
		goto a
	}
	jD = m.G18
	if E == jD {
		goto aI
	}
	jE = m.G17
	if E == jE {
		goto aI
	}
	jF = m.G5
	if E != jF {
		goto cV
	}
aI:
	jG = m.G18
	f3 = base.B2i32(E == jG)
cW:
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
	if f3 == f6 {
		goto aK
	}
	jH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[37])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if f8 == 0 {
		goto cX
	}
	jJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	u = jJ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	V = 1175
	if u != 0 {
		goto cZ
	}
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
cT:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fR {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fR + 1
c0:
	fS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fS {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fS + 1
c1:
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aL:
	fV = b + 64
	b9 = b8
	aE = b7
	fW = 3
	goto cU
cV:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f2 < f1 {
		g = l
		h = e
		i = f1
		j = c
		k = f0
		goto a
	}
	f3 = f2
	goto cW
A:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	be = l
	bf = e
	bg = co
	bh = c
	goto bm
aK:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[38])))
	cj = Fn5681(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	gL = 1178
	if cj != 0 {
		goto c2
	}
	g = l
	h = e
	i = 0
	j = c
	k = gL
	goto a
cX:
	jK = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	u = jK
	goto cY
cZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f9 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ai = 0
	aa = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483646), ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto B
	}
	ca = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		gc = ca
		goto c4
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gb {
		goto B
	}
	gc = gb
c4:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	if aa == ge {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[40])))
	v = Fn6021(m, aa, jO)
	a = m.M
	if v == 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[41])))
	O = Fn6021(m, aa, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aM
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jS = m.G12
	if jR == jS {
		goto c5
	}
	aF = O
	cc = 0
	gj = b + 68
	gk = -2147483648
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	aG = Fn5687(m, aF, gj, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	Fn5650(m, cc)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gn
	if aG == gn {
		goto aM
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gp {
		goto aO
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gq
	if gq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aP
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, aH, b+112, b+108, b+104)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cd = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cd != 0 {
		goto c8
	}
	gw = m.G1
	Fn5700(m, gw+42060, 1176, gw+3818)
	a = m.M
	Fn6011(m, aH, b+124, b+116, b+120)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	aI = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aI == 0 {
		goto C
	}
	P = Fn5736(m, v, aI)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gx {
		goto aR
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gy
	if gy != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	gz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gz {
		goto aS
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gA
	if gA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	if P == 0 {
		goto C
	}
	jV = m.G18
	if P == jV {
		goto aT
	}
	jW = m.G17
	if P == jW {
		goto aT
	}
	jX = m.G5
	if P != jX {
		goto c9
	}
aT:
	jY = m.G18
	ch = base.B2i32(P == jY)
da:
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	if ch < 0 {
		goto C
	}
	if ch != 0 {
		goto db
	}
	j0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, j0, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
C:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6015(m, aH, j1, j2, j3)
	a = m.M
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
db:
	Fn5650(m, ce)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	Fn5650(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gK
	Fn5650(m, cg)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6015(m, aH, j9, ka, kb)
	a = m.M
	goto aK
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = l
	h = e
	i = ai
	j = c
	k = V
	goto a
c5:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gf + 1
dc:
	gg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gg + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	gh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	aF = a3
	cc = cb
	gj = b + 64
	gk = 1
	goto c6
c8:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn6015(m, aH, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[43])))
	aJ = Fn5736(m, v, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if aJ == 0 {
		g = l
		h = e
		i = gD
		j = c
		k = V
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	co = cd
	cp = b + 104
	goto A
c9:
	jZ = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ch = jZ
	goto da
c2:
	gM = m.Env.PyObject_IsInstance(m, e, cj)
	a = m.M
	if gM == -1 {
		g = l
		h = e
		i = 0
		j = c
		k = gL
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aY:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	if gM == gP {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[44])))
	W = Fn5681(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W != 0 {
		goto df
	}
	w = l
	x = e
	y = c
	G = 1179
	goto c
dg:
	co = hb
	cp = b + 120
	goto A
de:
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hd {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hd + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	he = 0
	cn = m.Env.PyObject_VectorcallMethod(m, kv, b+64, int32(-2147483645), he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	if cn != 0 {
		co = cn
		cp = b + 120
		goto A
	}
	g = l
	h = e
	i = he
	j = c
	k = 1181
	goto a
df:
	kg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[46])))
	kh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gR == 0 {
		goto di
	}
	ki = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, W, gQ)
	a = m.M
	F = ki
dj:
	if F != 0 {
		goto dk
	}
	g = l
	h = e
	i = 0
	j = c
	k = 1179
	goto a
di:
	kj = m.Env.PyObject_GetAttr(m, W, gQ)
	a = m.M
	F = kj
	goto dj
dk:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto a0
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a0:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gU
	kk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[47])))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gW == gU {
		goto dl
	}
	km = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, e, gV)
	a = m.M
	a4 = km
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	if a4 != 0 {
		goto dn
	}
	a7 = l
	a8 = e
	a9 = F
	ba = c
	bb = 1179
	goto bl
dl:
	kn = m.Env.PyObject_GetAttr(m, e, gV)
	a = m.M
	a4 = kn
	goto dm
dn:
	ko = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kp = m.G12
	if ko == kp {
		goto do
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aj = F
	g1 = kq
	g2 = b + 68
	g3 = -2147483648
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g1
	kr = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[48])))
	if ab == 0 {
		hc = aj
		goto dq
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = g4 + 1
dr:
	ks = m.Env.PyObject_Vectorcall(m, aj, g2, g3, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5650(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g9 {
		goto a3
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ha
	if ha != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a3:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hb != 0 {
		goto dg
	}
	hc = 0
dq:
	g = l
	h = e
	i = hc
	j = c
	k = 1179
	goto a
do:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	cl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX + 1
ds:
	gY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gY {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY + 1
dt:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	aj = cl
	g1 = a5
	g2 = b + 64
	g3 = 1
	goto dp
}
func Fn6865(m *base.Module, l0 int32) int32 {
	a := m.M
	var hM, c, hN, cJ, hO, hP, hQ, cK, cL, bP, b4, cM, cN, cO, cP, cQ int32
	var cR, b5, hR, hS, hT, hU, b6, cS, b7, cT, hV, cU, b8, hW, cV, hX int32
	var cW, cX, cY, cZ, c0, c1, c2, b9, u, a8, c3, c4, ca, hY, hZ, ax int32
	var bQ, ap, h0, h1, c5, c6, h2, c7, c8, cb, a9, h3, h4, cc, bR, cd int32
	var ce, bS, bT, cf, cg, bU, ch, h5, c9, da, bV, h6, bW, db, dc, h7 int32
	var dd, de, ci, bX, df, h8, dg, dh, cj, ck, di, dj, dk, dl, dm, cl int32
	var cm, h9, ia, ib, dn, ba, ic, do, id, dp, dq, ie, dr, ig, ih, ds int32
	var bb, dt, du, dv, dw, ii, ij, dx, ik, il, cn, im, dy, in, io, ip int32
	var co, iq, ir, is, it, cp, iu, iv, dz, iw, ix, iy, dA, iz, dB, dC int32
	var iA, iB, iC, iD, iE, iF, iG, aj, iH, iI, bY, ay, dD, dE, iJ, iK int32
	var iL, dF, dG, dH, cq, cr, iM, q, bZ, dI, dJ, dK, ak, dL, az, dM int32
	var iN, iO, iP, dN, dO, aA, dP, iQ, iR, iS, dQ, dR, aB, dS, iT, iU int32
	var iV, dT, dU, aC, dV, iW, iX, iY, dW, dX, dY, dZ, aD, iZ, i0, i1 int32
	var i2, i3, cs, i4, n, bc, d0, d1, d2, d3, J, d4, aE, d5, i5, i6 int32
	var i7, d6, d7, aF, d8, i8, i9, ja, d9, ea, aG, eb, jb, jc, jd, ec int32
	var ed, aH, ee, je, jf, jg, ef, eg, aI, eh, jh, ji, jj, ei, ej, ek int32
	var el, bd, jk, jl, aJ, em, jm, jn, jo, en, eo, ep, eq, jp, ct, jq int32
	var aq, er, jr, es, aK, et, js, jt, ju, eu, ev, ew, ex, ey, jv, cu int32
	var jw, ar, ez, jx, eA, aL, eB, jy, jz, jA, eC, eD, eE, eF, cv, jB int32
	var jC, eG, jD, as, eH, jE, eI, aM, eJ, jF, jG, jH, eK, eL, eM, eN int32
	var jI, jJ, K, jK, jL, jM, jN, eO, eP, eQ, eR, eS, eT, jO, jP, L int32
	var aN, be, jQ, jR, at, jS, jT, aO, aP, eU, eV, eW, eX, jU, aQ, eY int32
	var eZ, aR, e0, e1, e2, e3, cw, e4, jV, jW, jX, e5, e6, jY, jZ, r int32
	var j0, j1, al, j2, j3, aS, j4, aT, e7, e8, T, e9, fa, fb, fc, bf int32
	var b0, j5, j6, aU, j7, aV, fd, fe, j8, aW, ff, fg, N, fh, fi, fj int32
	var fk, j9, ka, au, kb, kc, aX, kd, aY, fl, fm, fn, fo, ke, aZ, fp int32
	var fq, a0, fr, fs, ft, fu, a1, fv, fw, fx, fy, fz, fA, kf, kg, kh int32
	var fB, fC, fD, ki, o, fE, b1, p, fF, fG, fH, fI, t, fJ, cx, fK int32
	var kj, kk, s, fL, kl, km, fM, fN, U, fO, fP, kn, ko, kp, bg, kq int32
	var kr, ks, kt, V, ku, bh, kv, kw, kx, fQ, ky, kz, fR, fS, fT, kA int32
	var kB, av, kC, fU, kD, kE, kF, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var cy, kG, f4, kH, b, kI, kJ, f5, f6, f7, kK, kL, f8, cz, cA, W int32
	var f9, kM, kN, kO, bi, kP, kQ, kR, kS, X, kT, bj, kU, kV, kW, ga int32
	var kX, kY, gb, gc, gd, ge, Y, gf, gg, kZ, k0, k1, bk, k2, k3, k4 int32
	var k5, Z, k6, bl, k7, k8, k9, gh, la, lb, gi, gj, gk, b2, F, gl int32
	var lc, ld, le, gm, lf, lg, lh, bm, li, lj, lk, ll, aa, lm, bn, ln int32
	var lo, lp, gn, lq, lr, gp, gq, gr, gs, G, gt, cB, gu, ls, lt, lu int32
	var gv, lv, lw, lx, bo, ly, lz, lA, lB, ab, lC, bp, lD, lE, lF, gw int32
	var lG, lH, gx, gy, gz, bq, v, gA, lI, lJ, lK, gB, lL, lM, lN, gC int32
	var lO, lP, lQ, br, lR, lS, lT, lU, ac, lV, bs, lW, lX, lY, gD, lZ int32
	var l1, gE, gF, gG, gH, ad, gI, gJ, l2, l3, l4, bt, l5, l6, l7, l8 int32
	var ae, l9, bu, ma, mb, mc, gK, md, me, gL, gM, gN, cC, af, gO, mf int32
	var mg, mh, bv, mi, mj, mk, ml, ag, mm, bw, mn, mo, mp, gP, mq, mr int32
	var gQ, gR, gS, gT, ah, gU, gV, ms, mt, mu, bx, mv, mw, mx, my, ai int32
	var mz, by, mA, mB, mC, gW, mD, mE, gX, gY, gZ, g0, mF, mG, g1, mH int32
	var aw, mI, g2, mJ, mK, mL, g3, g4, g5, g6, H, g7, cD, g8, mM, mN int32
	var mO, g9, mP, mQ, mR, bz, mS, mT, mU, mV, am, mW, bA, ha, mX, mY int32
	var mZ, hb, hc, a2, hd, m0, m1, m2, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, an, ao, cE, w, x, y, z, hp, bB, bC, bD, hq, A int32
	var B, C, D, E, O, I, P, Q, R, S, hr, hs, a3, a4, a5, a6 int32
	var a7, ht, hu, bE, bF, bG, bH, i, j, k, l, hv, hw, bI, bJ, bK int32
	var f, g, h, hx, hy, bL, bM, bN, bO, hz, hA, hB, m3, m4, m5, cF int32
	var cG, hC, hD, hE, hF, hG, d, e, m6, hH, m7, m8, cH, hI, b3, m9 int32
	var hJ, hK, na, nb, nc, nd, ne, nf, hL, cI int32
	var ng, nh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hV, ku, kC, kT, k6, lm, lC, lV, l9, mm, mz, mI, mW
	hM = m.G0
	c = hM - 256
	m.G0 = c
	hN = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[49])))
	if cJ == 0 {
		goto aT
	}
	if cJ != l0 {
		goto aU
	}
	cI = 0
z:
	m.G0 = c + 256
	return cI
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK + 1
aV:
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49]))) = l0
	bP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[50]))) = bP
	b4 = 0
	if bP != 0 {
		goto aW
	}
	d = b4
	e = 1
a:
	m6 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[49])))
	if hH == 0 {
		goto aX
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[50])))
	if d^1|base.B2i32(m8 == 0) != 0 {
		b3 = hH
		goto aY
	}
	cH = m.G1
	Fn6885(m, cH+36002, e, cH+2570)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	if hI == 0 {
		goto g
	}
	b3 = hI
aY:
	m9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[49]))) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hJ {
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hK
	if hK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[49])))
	if nf != 0 {
		goto aZ
	}
	hL = -1
a0:
	cI = hL
	goto z
aU:
	hO = m.G1
	hP = m.G6
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.Env.PyErr_SetString(m, hQ, hO+121320)
	a = m.M
	cI = -1
	goto z
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + 1
a1:
	cN = m.G1
	cO = m.Env.PyImport_AddModuleRef(m, cN+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[51]))) = cO
	if cO == 0 {
		d = b4
		e = 1
		goto a
	}
	cP = m.G1
	cQ = m.Env.PyImport_AddModuleRef(m, cP+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[52]))) = cQ
	if cQ == 0 {
		d = b4
		e = 1
		goto a
	}
	cR = 0
	b5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	hS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[51])))
	hT = m.Env.PyObject_SetAttrString(m, hR, b5+95811, hS)
	a = m.M
	if !(cR <= hT) {
		d = cR
		e = 1
		goto a
	}
	hU = m.G7
	b6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if b6&-65536 == 51314688 {
		goto a2
	}
	cS = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(b6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(b6)>>(uint(cS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7 + 36007
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7 + 54375
	cT = c + 48
	hV = m.Env.PyOS_snprintf(m, cT, int32(200), b7+72655, c+cS)
	a = m.M
	cU = 1
	b8 = 0
	hW = m.Env.PyErr_WarnEx(m, b8, cT, cU)
	a = m.M
	if hW < b8 {
		d = b8
		e = cU
		goto a
	}
a2:
	cV = 0
	hX = m.G1
	cW = m.Env.PyTuple_New(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[53]))) = cW
	if cW == 0 {
		d = cV
		e = 1
		goto a
	}
	cX = 0
	cY = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, cY+125320, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[54]))) = cZ
	if cZ == 0 {
		d = cX
		e = 1
		goto a
	}
	c0 = 0
	c1 = m.G1
	c2 = m.Env.PyUnicode_FromStringAndSize(m, c1+125320, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[55]))) = c2
	if c2 == 0 {
		d = c0
		e = 1
		goto a
	}
	b9 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, b9, int32(2127))
	a = m.M
	if u == b9 {
		d = b9
		e = 1
		goto a
	}
	a8 = u + 16
	c3 = 0
	c4 = c3
	ca = c3
a3:
	hY = m.G1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+470928+ca))))
	ax = c4
	bQ = hZ | 65280
	ap = ca + 1
a4:
	if bQ&1 == 0 {
		goto a5
	}
	h0 = m.G1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+470928+ap))))
	*(*uint8)(unsafe.Add(a, uint32(a8+ax))) = uint8(h1)
	c5 = 1
	bS = ax + c5
	bT = ap + c5
a6:
	if 2127 <= uint32(bS) {
		goto a7
	}
	if bQ&512 == 0 {
		c4 = bS
		ca = bT
		goto a3
	}
	ax = bS
	bQ = int32(uint32(bQ) >> 1)
	ap = bT
	goto a4
a7:
	if bT != 1530 {
		goto a8
	}
	cf = 0
	cg = cf
	bU = cf
	ch = cf
a9:
	h5 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+470352+bU))))
	da = 0
	bV = m.Env.PyUnicode_DecodeUTF8(m, a8+cg, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bV
	if bV == da {
		bW = bV
		goto A
	}
	if uint32(ch) < 28 {
		bW = bV
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = h6
A:
	if bW != 0 {
		goto ba
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	hG = 1
bb:
	d = 0
	e = hG
	goto a
a5:
	c6 = ap + 2
	h2 = m.G1
	c7 = h2 + 470928 + ap
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	cb = c8 & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+1))))
	if c8 <= -1 {
		goto bc
	}
	cc = c6
	bR = a9
	cd = cb
C:
	ce = bR + 3
	if ce == 0 {
		goto bd
	}
	base.MemoryCopy(m, a8+ax, a8+(ax-(cd+bR))+-3, ce)
bd:
	bS = ce + ax
	bT = cc
	goto a6
bc:
	if !(base.I32_extend8_s(a9) < 0) {
		cc = c6
		bR = a9 & 31
		cd = a9<<2&384 + cb
		goto C
	}
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+470928+ap+2))))
	cc = ap + 3
	bR = h4
	cd = a9<<7&16256 + cb
	goto C
D:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = hE
	e = hF
	goto a
a8:
	m3 = m.G1
	m4 = m.G6
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetString(m, m5, m3+71636)
	a = m.M
	cF = 1
	cG = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		d = cG
		e = cF
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		d = cG
		e = cF
		goto a
	}
	hE = cG
	hF = cF
	goto D
be:
	ci = dd
	bX = -48
bf:
	df = m.G1
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(df+470880+bX+48))))
	dg = h8 & 511
	dh = m.Env.PyBytes_FromStringAndSize(m, a8+ci, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df+1014404+bX+744))) = dh
	if dh != 0 {
		goto bg
	}
	cj = 1
	ck = 0
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		d = ck
		e = cj
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj == 0 {
		hE = ck
		hF = cj
		goto D
	}
	d = ck
	e = cj
	goto a
ba:
	h7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h7+1014404+bU+176))) = bW
	dd = cg + c9
	de = ch + 1
	if de != 130 {
		cg = dd
		bU = bU + 4
		ch = de
		goto a9
	}
	goto be
bh:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cl = 176
bi:
	cm = 1
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9+1014404+cl)))
	ib = m.Env.PyObject_Hash(m, ia)
	a = m.M
	if ib == -1 {
		hG = cm
		goto bb
	}
	dn = cl + 4
	if dn != 744 {
		cl = dn
		goto bi
	}
	ba = 0
	ic = m.G1
	do = m.Env.PyLong_FromLong(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[56]))) = do
	if do == ba {
		d = ba
		e = cm
		goto a
	}
	id = m.G1
	dp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[57]))) = dp
	if dp == 0 {
		d = ba
		e = cm
		goto a
	}
	dq = 1
	ie = m.G1
	dr = m.Env.PyLong_FromLong(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[58]))) = dr
	if dr == 0 {
		d = ba
		e = dq
		goto a
	}
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig != 0 {
		goto d
	}
	ih = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ih
	ds = 1
	bb = m.Env.PyTuple_Pack(m, ds, c)
	a = m.M
	if bb == 0 {
		goto bj
	}
	dt = m.G1
	du = Fn6866(m, 0, dt+869360, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dv {
		dx = du
		goto bk
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dw
	if dw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	dx = ij
bk:
	if dx != 0 {
		goto F
	}
bj:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto F
	}
	d = ds
	e = 1
	goto a
bg:
	dk = bX + 4
	if dk != 0 {
		ci = ci + dg
		bX = dk
		goto bf
	}
	goto bh
d:
	hB = 1
	d = hB
	e = hB
	goto a
F:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	cn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[59])))
	dy = Fn6866(m, im, cn+869448, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[60]))) = dy
	if dy != 0 {
		goto bm
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto d
	}
bm:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[61])))
	if ip == 0 {
		goto bn
	}
	co = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[49])))
	ir = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[62])))
	is = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[63])))
	it = m.Env.PyObject_SetAttr(m, iq, ir, is)
	a = m.M
	if it < 0 {
		goto d
	}
bn:
	cp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cp == 0 {
		goto d
	}
	iu = m.G1
	iv = m.Env.PyDict_GetItemString(m, cp, iu+36007)
	a = m.M
	if iv != 0 {
		goto bo
	}
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	ix = m.Env.PyDict_SetItemString(m, cp, dz+36007, iw)
	a = m.M
	if ix < 0 {
		goto d
	}
bo:
	iy = Fn6867(m)
	a = m.M
	if iy < 0 {
		goto d
	}
	dA = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iz
	dB = 1
	dC = m.Env.PyTuple_FromArray(m, c+48, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[65]))) = dC
	if dC == 0 {
		d = dB
		e = 1
		goto a
	}
	iA = Fn6868(m)
	a = m.M
	if iA < 0 {
		goto d
	}
	iB = Fn6869(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn6870(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn6871(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = Fn6872(m)
	a = m.M
	if iE < 0 {
		goto d
	}
	iF = Fn6873(m)
	a = m.M
	if iF < 0 {
		goto d
	}
	iG = Fn6874(m)
	a = m.M
	if iG < 0 {
		goto d
	}
	aj = 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[66])))
	bY = 0
	ay = Fn6875(m, iI, bY, bY, bY, bY)
	a = m.M
	if ay == 0 {
		d = aj
		e = 5
		goto a
	}
	dD = 0
	dE = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[50])))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[66])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ay)
	a = m.M
	if dD <= iL {
		goto bp
	}
	dF = 0
	A = 5
	B = ay
	C = dD
	D = dF
	E = dF
f:
	O = A
	I = B
	P = 0
	Q = C
	R = D
	S = E
h:
	hr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hr {
		goto G
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hs
	if hs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if P == 0 {
		bE = O
		bF = Q
		bG = R
		bH = S
		goto l
	}
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
m:
	ht = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ht {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hu
	if hu != 0 {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bE = a3
	bF = a5
	bG = a6
	bH = a7
l:
	if bG == 0 {
		bI = bE
		bJ = bF
		bK = bH
		goto n
	}
	i = bE
	j = bF
	k = bG
	l = bH
c:
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bI = i
	bJ = j
	bK = l
n:
	if bK == 0 {
		bL = bI
		bM = bJ
		goto o
	}
	f = bI
	g = bJ
	h = bK
b:
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hx {
		bL = f
		bM = g
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hy
	if hy != 0 {
		bL = f
		bM = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bL = f
	bM = g
o:
	if bM == 0 {
		d = aj
		e = bL
		goto a
	}
	bN = bL
	bO = bM
H:
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		d = aj
		e = bN
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		d = aj
		e = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	d = aj
	e = bN
	goto a
bp:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	cq = m.G1
	ng = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nh
	cr = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[69])))
	q = Fn6875(m, iM, c+48, 4, cr, cr)
	a = m.M
	if q == 0 {
		d = aj
		e = 6
		goto a
	}
	bZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[70])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[71])))
	ak = 6
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[67])))
	az = Fn6876(m, q, dL)
	a = m.M
	if az == 0 {
		bB = ak
		bC = q
		bD = cr
		goto j
	}
	dM = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[50])))
	iP = m.Env.PyDict_SetItem(m, iO, dL, az)
	a = m.M
	if iP < dM {
		w = ak
		x = q
		y = az
		z = dM
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	aA = Fn6876(m, q, dK)
	a = m.M
	if aA == 0 {
		an = ak
		ao = q
		goto i
	}
	dP = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[50])))
	iS = m.Env.PyDict_SetItem(m, iR, dK, aA)
	a = m.M
	if iS < dP {
		w = ak
		x = q
		y = aA
		z = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	aB = Fn6876(m, q, dJ)
	a = m.M
	if aB == 0 {
		an = ak
		ao = q
		goto i
	}
	dS = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[50])))
	iV = m.Env.PyDict_SetItem(m, iU, dJ, aB)
	a = m.M
	if iV < dS {
		w = ak
		x = q
		y = aB
		z = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	aC = Fn6876(m, q, dI)
	a = m.M
	if aC == 0 {
		an = ak
		ao = q
		goto i
	}
	dV = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[50])))
	iY = m.Env.PyDict_SetItem(m, iX, dI, aC)
	a = m.M
	if iY < dV {
		w = ak
		x = q
		y = aC
		z = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	aD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	cs = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[77])))
	n = Fn6875(m, i4, c+48, 5, cs, cs)
	a = m.M
	if n != 0 {
		goto bq
	}
	d = aj
	e = 7
	goto a
j:
	hq = 0
	A = bB
	B = bC
	C = bD
	D = hq
	E = hq
	goto f
e:
	hp = 0
	O = w
	I = x
	P = y
	Q = z
	R = hp
	S = hp
	goto h
i:
	cE = 0
	A = an
	B = ao
	C = cE
	D = cE
	E = cE
	goto f
bq:
	bc = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[76])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[74])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	J = 7
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	aE = Fn6876(m, n, d4)
	a = m.M
	if aE == 0 {
		bB = J
		bC = n
		bD = cs
		goto j
	}
	d5 = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[50])))
	i7 = m.Env.PyDict_SetItem(m, i6, d4, aE)
	a = m.M
	if i7 < d5 {
		w = J
		x = n
		y = aE
		z = d5
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	aF = Fn6876(m, n, d3)
	a = m.M
	if aF == 0 {
		an = J
		ao = n
		goto i
	}
	d8 = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[50])))
	ja = m.Env.PyDict_SetItem(m, i9, d3, aF)
	a = m.M
	if ja < d8 {
		w = J
		x = n
		y = aF
		z = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	aG = Fn6876(m, n, d2)
	a = m.M
	if aG == 0 {
		an = J
		ao = n
		goto i
	}
	eb = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[50])))
	jd = m.Env.PyDict_SetItem(m, jc, d2, aG)
	a = m.M
	if jd < eb {
		w = J
		x = n
		y = aG
		z = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	aH = Fn6876(m, n, d1)
	a = m.M
	if aH == 0 {
		an = J
		ao = n
		goto i
	}
	ee = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[50])))
	jg = m.Env.PyDict_SetItem(m, jf, d1, aH)
	a = m.M
	if jg < ee {
		w = J
		x = n
		y = aH
		z = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	aI = Fn6876(m, n, d0)
	a = m.M
	if aI == 0 {
		an = J
		ao = n
		goto i
	}
	eh = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[50])))
	jj = m.Env.PyDict_SetItem(m, ji, d0, aI)
	a = m.M
	if jj < eh {
		w = J
		x = n
		y = aI
		z = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto T
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bd = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[78])))
	aJ = Fn6875(m, jl, bd, bd, bd, bd)
	a = m.M
	if aJ == 0 {
		d = aj
		e = 9
		goto a
	}
	em = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	jn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[78])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aJ)
	a = m.M
	if !(0 <= jo) {
		en = 0
		A = 9
		B = aJ
		C = bd
		D = en
		E = en
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	eq = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jp
	ct = 0
	jq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[80])))
	aq = Fn6875(m, jq, c+48, 1, ct, ct)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	er = 10
	jr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[79])))
	aK = Fn6876(m, aq, es)
	a = m.M
	if aK == 0 {
		bB = er
		bC = aq
		bD = ct
		goto j
	}
	et = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[50])))
	ju = m.Env.PyDict_SetItem(m, jt, es, aK)
	a = m.M
	if ju < et {
		w = er
		x = aq
		y = aK
		z = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ey = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jv
	cu = 0
	jw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[82])))
	ar = Fn6875(m, jw, c+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	ez = 11
	jx = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[81])))
	aL = Fn6876(m, ar, eA)
	a = m.M
	if aL == 0 {
		bB = ez
		bC = ar
		bD = cu
		goto j
	}
	eB = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[50])))
	jA = m.Env.PyDict_SetItem(m, jz, eA, aL)
	a = m.M
	if jA < eB {
		w = ez
		x = ar
		y = aL
		z = eB
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	cv = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	eG = 1
	jD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	as = Fn6875(m, jC, c+48, eG, jD, eG)
	a = m.M
	if as == 0 {
		d = 1
		e = 13
		goto a
	}
	eH = 13
	jE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[83])))
	aM = Fn6876(m, as, eI)
	a = m.M
	if aM == 0 {
		an = eH
		ao = as
		goto i
	}
	eJ = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[50])))
	jH = m.Env.PyDict_SetItem(m, jG, eI, aM)
	a = m.M
	if jH < eJ {
		w = eH
		x = as
		y = aM
		z = eJ
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[72])))
	K = Fn6877(m, jJ)
	a = m.M
	if K == 0 {
		d = 1
		e = 15
		goto a
	}
	jK = m.G18
	if K == jK {
		goto ab
	}
	jL = m.G17
	if K == jL {
		goto ab
	}
	jM = m.G5
	if K != jM {
		goto br
	}
ab:
	jN = m.G18
	eR = base.B2i32(K == jN)
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if eR == 0 {
		goto k
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[70])))
	L = Fn6877(m, jP)
	a = m.M
	if L != 0 {
		goto bt
	}
	d = 1
	e = 16
	goto a
br:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eO <= eP {
		eR = eP
		goto bs
	}
	eQ = 0
	A = 15
	B = K
	C = eO
	D = eQ
	E = eQ
	goto f
ad:
	A = hl
	B = hm
	C = hn
	D = 0
	E = ho
	goto f
ae:
	i = 17
	j = 0
	k = hk
	l = r
	goto c
af:
	A = 17
	B = hi
	C = 0
	D = hj
	E = r
	goto f
ag:
	a3 = 17
	a4 = hg
	a5 = 0
	a6 = hh
	a7 = r
	goto m
k:
	ki = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ki
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o != 0 {
		goto bu
	}
	d = 1
	e = 20
	goto a
bt:
	aN = 0
	be = 16
	jQ = m.G5
	jR = m.G27
	at = m.Env.PyNumber_Or(m, jR, jQ)
	a = m.M
	if at == aN {
		bB = be
		bC = L
		bD = aN
		goto j
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[73])))
	aO = Fn6877(m, jT)
	a = m.M
	if aO == 0 {
		w = be
		x = L
		y = at
		z = aN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aP == 0 {
		O = be
		I = L
		P = at
		Q = aN
		R = aO
		S = 0
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	jU = m.G13
	aQ = Fn6878(m, jU, aP)
	a = m.M
	if aQ == 0 {
		hl = be
		hm = L
		hn = aN
		ho = aP
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	aR = Fn6878(m, L, aQ)
	a = m.M
	if aR == 0 {
		A = be
		B = L
		C = aN
		D = aQ
		E = 0
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	cw = 0
	e4 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[50])))
	jW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[86])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aR)
	a = m.M
	if !(cw <= jX) {
		f = 16
		g = cw
		h = aR
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[70])))
	r = Fn6877(m, jZ)
	a = m.M
	if r == 0 {
		d = 1
		e = 17
		goto a
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[73])))
	al = Fn6877(m, j1)
	a = m.M
	if al == 0 {
		f = 17
		g = cw
		h = r
		goto b
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[73])))
	aS = Fn6877(m, j3)
	a = m.M
	if aS == 0 {
		hk = al
		goto ae
	}
	j4 = m.G13
	aT = Fn6878(m, j4, aS)
	a = m.M
	if aT == 0 {
		hi = aS
		hj = al
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
an:
	T = Fn6879(m, al, aT)
	a = m.M
	if T == 0 {
		hg = aT
		hh = al
		goto ag
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto ao
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	fb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fb {
		goto ap
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc
	if fc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	bf = 0
	b0 = 17
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[73])))
	aU = Fn6877(m, j6)
	a = m.M
	if aU == bf {
		hl = b0
		hm = T
		hn = bf
		ho = r
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	j7 = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aV == 0 {
		O = b0
		I = T
		P = aU
		Q = bf
		R = 0
		S = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	j8 = m.G13
	aW = Fn6878(m, j8, aV)
	a = m.M
	if aW == 0 {
		A = b0
		B = T
		C = bf
		D = aV
		E = r
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	N = Fn6879(m, T, aW)
	a = m.M
	if N == 0 {
		O = b0
		I = T
		P = aW
		Q = bf
		R = 0
		S = r
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[73])))
	au = Fn6877(m, ka)
	a = m.M
	if au == 0 {
		hk = N
		goto ae
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[73])))
	aX = Fn6877(m, kc)
	a = m.M
	if aX == 0 {
		hg = au
		hh = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	kd = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kd
	aY = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aY == 0 {
		O = 17
		I = aX
		P = au
		Q = 0
		R = N
		S = r
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		goto au
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	ke = m.G13
	aZ = Fn6878(m, ke, aY)
	a = m.M
	if aZ == 0 {
		i = 17
		j = aY
		k = N
		l = r
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto aw
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aw:
	a0 = Fn6879(m, N, aZ)
	a = m.M
	if a0 == 0 {
		hi = aZ
		hj = N
		goto af
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto ay
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	a1 = Fn6878(m, r, a0)
	a = m.M
	if a1 == 0 {
		f = 17
		g = a0
		h = r
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto az
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aA:
	fz = 0
	fA = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[50])))
	kg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[87])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, a1)
	a = m.M
	if !(fz <= kh) {
		fB = 0
		A = 17
		B = a1
		C = fz
		D = fB
		E = fB
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto k
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fE + 1
bv:
	b1 = 20
	p = Fn6880(m, o)
	a = m.M
	if p == 0 {
		fF = 0
		A = b1
		B = o
		C = o
		D = fF
		E = fF
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	fI = 0
	t = Fn6881(m, p)
	a = m.M
	if t == 0 {
		fJ = 0
		O = b1
		I = o
		P = fI
		Q = fJ
		R = fJ
		S = p
		goto h
	}
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[88])))
	kj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	kk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	s = Fn6882(m, t, p, fK, fK, kj, kk)
	a = m.M
	if s == 0 {
		O = b1
		I = o
		P = fI
		Q = t
		R = 0
		S = p
		goto h
	}
	if p == o {
		goto bw
	}
	fL = 0
	kl = m.G1
	km = m.Env.PyDict_SetItemString(m, s, kl+96764, o)
	a = m.M
	if km < fL {
		O = b1
		I = o
		P = fL
		Q = t
		R = s
		S = p
		goto h
	}
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 25
		j = t
		k = s
		l = p
		goto c
	}
	fO = 25
	fP = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[91])))
	ko = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[92])))
	kp = m.Env.PyDict_SetItem(m, U, kn, ko)
	a = m.M
	if kp < 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	bg = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[93])))
	kr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	ks = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[50])))
	kt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[94])))
	V = Fn6883(m, bg+869200, kq, kr, ks, kt)
	a = m.M
	if V == 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = U
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh + 1
	if bh == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kw = m.G16
	kx = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[95])))
	if kv != kw {
		goto bx
	}
	ky = m.Env.PyDict_SetItem(m, s, fQ, V)
	a = m.M
	fR = ky
by:
	if 0 <= fR {
		goto bz
	}
	a3 = 25
	a4 = V
	a5 = t
	a6 = s
	a7 = p
	goto m
bx:
	kz = m.Env.PyObject_SetItem(m, s, fQ, V)
	a = m.M
	fR = kz
	goto by
bz:
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[88])))
	av = Fn6884(m, t, kB, p, s)
	a = m.M
	if av == 0 {
		i = 20
		j = t
		k = s
		l = p
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	fU = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[50])))
	kE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[88])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, av)
	a = m.M
	if !(0 <= kF) {
		a3 = 20
		a4 = av
		a5 = t
		a6 = s
		a7 = p
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aE:
	fX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	f3 = 0
	cy = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[53])))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[96])))
	kH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[89])))
	b = Fn6882(m, f3, kG, f4, f4, kH, f3)
	a = m.M
	if b == 0 {
		d = 1
		e = 29
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = m.G16
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[53])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[97])))
	if kI != kJ {
		goto bA
	}
	kK = m.Env.PyDict_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kK
bB:
	cz = 0
	if cz <= f8 {
		goto bC
	}
	f = 35
	g = cz
	h = b
	goto b
bA:
	kL = m.Env.PyObject_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kL
	goto bB
bC:
	cA = 37
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		f = cA
		g = cz
		h = b
		goto b
	}
	f9 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[91])))
	kN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[86])))
	kO = m.Env.PyDict_SetItem(m, W, kM, kN)
	a = m.M
	if !(0 <= kO) {
		f = cA
		g = W
		h = b
		goto b
	}
	bi = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[98])))
	kQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
	kR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[50])))
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[99])))
	X = Fn6883(m, bi+869216, kP, kQ, kR, kS)
	a = m.M
	if X == 0 {
		f = cA
		g = W
		h = b
		goto b
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj + 1
	if bj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G16
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[100])))
	if kU != kV {
		goto bD
	}
	kX = m.Env.PyDict_SetItem(m, b, ga, X)
	a = m.M
	gb = kX
bE:
	gc = 0
	if gc <= gb {
		goto bF
	}
	i = 37
	j = gc
	k = X
	l = b
	goto c
bD:
	kY = m.Env.PyObject_SetItem(m, b, ga, X)
	a = m.M
	gb = kY
	goto bE
bF:
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aI:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		f = 50
		g = 0
		h = b
		goto b
	}
	gf = 50
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[91])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[92])))
	k1 = m.Env.PyDict_SetItem(m, Y, kZ, k0)
	a = m.M
	if !(0 <= k1) {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	bk = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[101])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[89])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[50])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[102])))
	Z = Fn6883(m, bk+869232, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl + 1
	if bl == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G16
	k9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[103])))
	if k7 != k8 {
		goto bG
	}
	la = m.Env.PyDict_SetItem(m, b, gh, Z)
	a = m.M
	gi = la
bH:
	if 0 <= gi {
		goto bI
	}
	f = 50
	g = Z
	h = b
	goto b
bG:
	lb = m.Env.PyObject_SetItem(m, b, gh, Z)
	a = m.M
	gi = lb
	goto bH
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	b2 = 54
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		f = b2
		g = 0
		h = b
		goto b
	}
	gl = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[104])))
	ld = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[73])))
	le = m.Env.PyDict_SetItem(m, F, lc, ld)
	a = m.M
	if le < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	gm = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[91])))
	lg = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[92])))
	lh = m.Env.PyDict_SetItem(m, F, lf, lg)
	a = m.M
	if lh < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	bm = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[105])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[50])))
	ll = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[106])))
	aa = Fn6883(m, bm+869248, li, lj, lk, ll)
	a = m.M
	if aa == 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
	if bn == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lo = m.G16
	lp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[107])))
	if ln != lo {
		goto bJ
	}
	lq = m.Env.PyDict_SetItem(m, b, gn, aa)
	a = m.M
	gp = lq
bK:
	gq = 0
	if gq <= gp {
		goto bL
	}
	i = 54
	j = gq
	k = aa
	l = b
	goto c
bJ:
	lr = m.Env.PyObject_SetItem(m, b, gn, aa)
	a = m.M
	gp = lr
	goto bK
bL:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aK
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 59
		g = 0
		h = b
		goto b
	}
	gt = 0
	cB = 59
	gu = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[108])))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[92])))
	lu = m.Env.PyDict_SetItem(m, G, ls, lt)
	a = m.M
	if lu < gt {
		i = cB
		j = gt
		k = G
		l = b
		goto c
	}
	gv = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[91])))
	lw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[92])))
	lx = m.Env.PyDict_SetItem(m, G, lv, lw)
	a = m.M
	if !(0 <= lx) {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	bo = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[109])))
	lz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[89])))
	lA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[50])))
	lB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[110])))
	ab = Fn6883(m, bo+869264, ly, lz, lA, lB)
	a = m.M
	if ab == 0 {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
	if bp == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G16
	lF = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[111])))
	if lD != lE {
		goto bM
	}
	lG = m.Env.PyDict_SetItem(m, b, gw, ab)
	a = m.M
	gx = lG
bN:
	if 0 <= gx {
		goto bO
	}
	f = 59
	g = ab
	h = b
	goto b
bM:
	lH = m.Env.PyObject_SetItem(m, b, gw, ab)
	a = m.M
	gx = lH
	goto bN
bO:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	bq = 62
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = bq
		g = 0
		h = b
		goto b
	}
	gA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[112])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[113])))
	lK = m.Env.PyDict_SetItem(m, v, lI, lJ)
	a = m.M
	if lK < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gB = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[114])))
	lM = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[73])))
	lN = m.Env.PyDict_SetItem(m, v, lL, lM)
	a = m.M
	if lN < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gC = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[91])))
	lP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[115])))
	lQ = m.Env.PyDict_SetItem(m, v, lO, lP)
	a = m.M
	if lQ < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	br = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[116])))
	lS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	lT = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	lU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[117])))
	ac = Fn6883(m, br+869280, lR, lS, lT, lU)
	a = m.M
	if ac == 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = v
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
	if bs == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G16
	lY = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[118])))
	if lW != lX {
		goto bP
	}
	lZ = m.Env.PyDict_SetItem(m, b, gD, ac)
	a = m.M
	gE = lZ
bQ:
	gF = 0
	if gF <= gE {
		goto bR
	}
	i = 62
	j = gF
	k = ac
	l = b
	goto c
bP:
	l1 = m.Env.PyObject_SetItem(m, b, gD, ac)
	a = m.M
	gE = l1
	goto bQ
bR:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		f = 75
		g = 0
		h = b
		goto b
	}
	gI = 75
	gJ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[91])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[87])))
	l4 = m.Env.PyDict_SetItem(m, ad, l2, l3)
	a = m.M
	if !(0 <= l4) {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	bt = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[119])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	ae = Fn6883(m, bt+869296, l5, l6, l7, l8)
	a = m.M
	if ae == 0 {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G16
	mc = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[121])))
	if ma != mb {
		goto bS
	}
	md = m.Env.PyDict_SetItem(m, b, gK, ae)
	a = m.M
	gL = md
bT:
	if 0 <= gL {
		goto bU
	}
	f = 75
	g = ae
	h = b
	goto b
bS:
	me = m.Env.PyObject_SetItem(m, b, gK, ae)
	a = m.M
	gL = me
	goto bT
bU:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	cC = 83
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		f = cC
		g = 0
		h = b
		goto b
	}
	gO = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[91])))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[92])))
	mh = m.Env.PyDict_SetItem(m, af, mf, mg)
	a = m.M
	if mh < 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	bv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[122])))
	mj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	mk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[50])))
	ml = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	ag = Fn6883(m, bv+869312, mi, mj, mk, ml)
	a = m.M
	if ag == 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G16
	mp = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[124])))
	if mn != mo {
		goto bV
	}
	mq = m.Env.PyDict_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mq
bW:
	gR = 0
	if gR <= gQ {
		goto bX
	}
	i = 83
	j = gR
	k = ag
	l = b
	goto c
bV:
	mr = m.Env.PyObject_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mr
	goto bW
bX:
	gS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f = 86
		g = 0
		h = b
		goto b
	}
	gU = 86
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[91])))
	mt = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[92])))
	mu = m.Env.PyDict_SetItem(m, ah, ms, mt)
	a = m.M
	if !(0 <= mu) {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	bx = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[50])))
	my = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	ai = Fn6883(m, bx+869328, mv, mw, mx, my)
	a = m.M
	if ai == 0 {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G16
	mC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[95])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, b, gW, ai)
	a = m.M
	gX = mD
bZ:
	if 0 <= gX {
		goto b0
	}
	f = 86
	g = ai
	h = b
	goto b
bY:
	mE = m.Env.PyObject_SetItem(m, b, gW, ai)
	a = m.M
	gX = mE
	goto bZ
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aP
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	g0 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[53])))
	mG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[96])))
	g1 = 29
	mH = m.G8
	aw = Fn6884(m, mH, mG, mF, b)
	a = m.M
	if aw == 0 {
		f = g1
		g = 0
		h = b
		goto b
	}
	mI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	g2 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[50])))
	mK = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[96])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, aw)
	a = m.M
	if mL < 0 {
		f = g1
		g = aw
		h = b
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g3 {
		goto aQ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g4
	if g4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 1
		e = 90
		goto a
	}
	g7 = 0
	cD = 90
	g8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[127])))
	mN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[73])))
	mO = m.Env.PyDict_SetItem(m, H, mM, mN)
	a = m.M
	if mO < g7 {
		f = cD
		g = g7
		h = H
		goto b
	}
	g9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[91])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[92])))
	mR = m.Env.PyDict_SetItem(m, H, mP, mQ)
	a = m.M
	if !(0 <= mR) {
		f = cD
		g = 0
		h = H
		goto b
	}
	bz = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[128])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[50])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[129])))
	am = Fn6883(m, bz+869344, mS, mT, mU, mV)
	a = m.M
	if am == 0 {
		f = cD
		g = 0
		h = H
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	ha = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[50])))
	mY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[128])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, am)
	a = m.M
	if !(0 <= mZ) {
		bN = 90
		bO = am
		goto H
	}
	hb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hb {
		goto aS
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hc
	if hc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	hd = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[50])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[130])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, a2)
	a = m.M
	if !(0 <= m2) {
		bN = 1
		bO = a2
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < he {
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hf
	if hf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
aX:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na != 0 {
		goto g
	}
	nb = m.G1
	nc = m.G3
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+36002)
	a = m.M
	goto g
aZ:
	hL = 0
	goto a0
}
func Fn7088(m *base.Module, l0 int32) int32 {
	a := m.M
	var iU, b, iV, dm, iW, iX, iY, dn, do, bW, cp, dp, dq, dr, ds, dt int32
	var du, cq, iZ, i0, i1, i2, cr, dv, cs, dw, i3, dx, ct, i4, dy, i5 int32
	var dz, dA, dB, dC, dD, dE, dF, cu, y, bj, dG, dH, cv, i6, i7, aR int32
	var bX, at, i8, i9, dI, dJ, ja, dK, dL, cw, bk, jb, jc, cx, bY, cy int32
	var cz, bZ, b0, cA, b1, cB, cC, jd, je, dM, dN, b2, jf, b3, dO, dP int32
	var jg, dQ, dR, jh, O, dS, ji, dT, jj, dU, jk, dV, jl, dW, jm, dX int32
	var jn, dY, jo, dZ, jp, d0, d1, d2, cD, jq, jr, js, d3, jt, ju, d4 int32
	var bl, d5, d6, d7, d8, jv, jw, d9, jx, jy, jz, jA, cE, jB, jC, jD int32
	var jE, cF, jF, jG, ea, jH, jI, jJ, eb, jK, ec, ed, jL, jM, ee, jN int32
	var cG, au, jO, av, ef, jP, eg, aS, eh, jQ, jR, jS, ei, ej, ek, el int32
	var b4, jT, jU, jV, cH, jW, z, cI, em, en, aT, eo, aU, ep, jX, jY int32
	var jZ, eq, er, aV, es, j0, j1, j2, et, eu, aW, ev, j3, j4, j5, ew int32
	var ex, ey, ez, eA, j6, cJ, j7, aw, eB, j8, eC, aX, eD, j9, ka, kb int32
	var eE, eF, eG, eH, b5, kc, kd, ke, eI, kf, H, eJ, eK, b6, eL, aY int32
	var eM, kg, kh, ki, eN, eO, aZ, eP, kj, kk, kl, eQ, eR, eS, eT, km int32
	var kn, I, ko, kp, kq, kr, eU, eV, eW, eX, eY, b7, ks, kt, ku, eZ int32
	var kv, J, e0, e1, b8, e2, a0, e3, kw, kx, ky, e4, e5, a1, e6, kz int32
	var kA, kB, e7, e8, e9, fa, cK, kC, kD, fb, kE, ax, fc, kF, fd, a2 int32
	var fe, kG, kH, kI, ff, fg, fh, fi, cL, kJ, kK, fj, kL, ay, fk, kM int32
	var fl, a3, fm, kN, kO, kP, fn, fo, fp, fq, cM, kQ, kR, fr, kS, az int32
	var fs, kT, ft, a4, fu, kU, kV, kW, fv, fw, fx, fy, kX, kY, B, aA int32
	var a5, kZ, k0, aB, k1, k2, a6, aC, fz, fA, fB, fC, k3, k4, a7, fD int32
	var a8, cN, fE, fF, fG, fH, a9, fI, fJ, fK, fL, cO, fM, k5, k6, k7 int32
	var fN, fO, k8, k9, K, la, lb, ba, aD, fP, fQ, fR, fS, lc, ld, bb int32
	var fT, bc, fU, fV, fW, fX, bd, fY, fZ, f0, f1, f2, f3, le, lf, lg int32
	var f4, f5, lh, li, be, f6, f7, q, f8, f9, ga, gb, p, gc, gd, s int32
	var cP, ge, lj, lk, h, gf, ll, lm, gg, gh, bf, A, gi, gj, ln, lo int32
	var lp, gk, gl, lq, lr, ls, cQ, gm, lt, lu, lv, bm, lw, lx, ly, lz int32
	var P, lA, bn, lB, lC, lD, gn, lE, lF, gp, gq, gr, gs, bo, C, gt int32
	var gu, lG, lH, lI, cR, gv, lJ, lK, lL, bp, lM, lN, lO, lP, Q, lQ int32
	var bq, lR, lS, lT, gw, lU, lV, gx, gy, gz, gA, br, D, gB, gC, lW int32
	var lX, lY, cS, gD, lZ, l1, l2, bs, l3, l4, l5, l6, R, l7, bt, l8 int32
	var l9, ma, gE, mb, mc, gF, gG, gH, gI, gJ, md, me, aE, mf, gK, gL int32
	var mg, mh, mi, gM, gN, gO, gP, gQ, gR, gS, gT, mj, mk, bg, r, gU int32
	var gV, gW, f, gX, gY, gZ, g, cT, g0, ml, mm, c, g1, mn, mo, g2 int32
	var g3, aF, t, g4, g5, mp, mq, mr, g6, g7, ms, mt, mu, g8, g9, mv int32
	var mw, mx, cU, ha, my, mz, mA, bu, mB, mC, mD, mE, L, mF, mG, cV int32
	var hb, bv, mH, mI, mJ, hc, mK, mL, hd, he, hf, hg, bw, E, hh, hi int32
	var mM, mN, mO, cW, hj, mP, mQ, mR, bx, mS, mT, mU, mV, S, mW, by int32
	var mX, mY, mZ, hk, m0, m1, hl, hm, hn, ho, b9, T, cX, hp, m2, m3 int32
	var m4, bz, m5, m6, m7, m8, U, m9, bA, na, nb, nc, hq, nd, ne, hr int32
	var hs, ht, hu, bB, F, hv, hw, nf, ng, nh, cY, hx, ni, nj, nk, bC int32
	var nl, nm, nn, no, V, np, bD, nq, nr, ns, hy, nt, nu, hz, hA, hB int32
	var hC, bE, W, cZ, hD, nv, nw, nx, bF, ny, nz, nA, nB, aG, nC, bG int32
	var hE, nD, nE, aH, hF, hG, nF, nG, nH, hH, nI, nJ, hI, hJ, hK, hL int32
	var bH, G, hM, hN, nK, nL, nM, c0, hO, nN, nO, nP, bI, nQ, nR, nS int32
	var nT, X, nU, bJ, nV, nW, nX, hP, nY, nZ, hQ, hR, hS, hT, n0, n1 int32
	var aI, hU, n2, hV, hW, n3, n4, n5, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var bh, h5, h6, n6, n7, n8, h7, h8, ak, al, am, h9, bi, ia, an, ao int32
	var ap, aq, ar, as, ib, i, j, k, l, n, o, ic, Y, Z, aa, id int32
	var ca, ie, ig, ih, ii, ij, ik, il, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, im, da, db, dc, dd, cb, cc, cd, ce, cf, de, ab, ac, u, v int32
	var w, x, cg, aJ, aK, aL, df, in, io, ip, iq, ir, is, it, ad, ae int32
	var af, ag, ah, N, ai, aj, iu, iv, ch, ci, cj, ck, cl, cm, cn, iw int32
	var ix, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, iy, iz, aM int32
	var aN, aO, aP, aQ, iA, iB, iC, iD, iE, iF, iG, iH, iI, dg, dh, iJ int32
	var iK, n9, oa, ob, di, dj, iL, iM, iN, iO, d, e, oc, iP, od, oe int32
	var dk, iQ, co, of, iR, iS, og, oh, oi, oj, ok, ol, iT, dl int32
	_, _, _, _, _, _, _, _, _, _, _, _ = i3, lA, lQ, l7, mf, mF, mW, m9, np, nC, nU, n2
	iU = m.G0
	b = iU - 256
	m.G0 = b
	iV = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[131])))
	if dm == 0 {
		goto a0
	}
	if dm != l0 {
		goto a1
	}
	dl = 0
J:
	m.G0 = b + 256
	return dl
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dn + 1
a2:
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[131]))) = l0
	bW = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[132]))) = bW
	cp = 0
	if bW != 0 {
		goto a3
	}
	d = cp
	e = 1
a:
	oc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[131])))
	if iP == 0 {
		goto a4
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[132])))
	if d^1|base.B2i32(oe == 0) != 0 {
		co = iP
		goto a5
	}
	dk = m.G1
	Fn7104(m, dk+71454, e, dk+3592)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[131])))
	if iQ == 0 {
		goto h
	}
	co = iQ
a5:
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[131]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iR {
		goto h
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iS
	if iS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
h:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[131])))
	if ol != 0 {
		goto a6
	}
	iT = -1
a7:
	dl = iT
	goto J
a1:
	iW = m.G1
	iX = m.G6
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetString(m, iY, iW+124036)
	a = m.M
	dl = -1
	goto J
a3:
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
a8:
	dq = m.G1
	dr = m.Env.PyImport_AddModuleRef(m, dq+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[133]))) = dr
	if dr == 0 {
		d = cp
		e = 1
		goto a
	}
	ds = m.G1
	dt = m.Env.PyImport_AddModuleRef(m, ds+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[134]))) = dt
	if dt == 0 {
		d = cp
		e = 1
		goto a
	}
	du = 0
	cq = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[131])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[133])))
	i1 = m.Env.PyObject_SetAttrString(m, iZ, cq+95811, i0)
	a = m.M
	if !(du <= i1) {
		d = du
		e = 1
		goto a
	}
	i2 = m.G7
	cr = *(*int32)(unsafe.Add(a, uint32(i2)))
	if cr&-65536 == 51314688 {
		goto a9
	}
	dv = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cr)>>(uint(dv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cs + 71459
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cs + 54375
	dw = b + 48
	i3 = m.Env.PyOS_snprintf(m, dw, int32(200), cs+72655, b+dv)
	a = m.M
	dx = 1
	ct = 0
	i4 = m.Env.PyErr_WarnEx(m, ct, dw, dx)
	a = m.M
	if i4 < ct {
		d = ct
		e = dx
		goto a
	}
a9:
	dy = 0
	i5 = m.G1
	dz = m.Env.PyTuple_New(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[135]))) = dz
	if dz == 0 {
		d = dy
		e = 1
		goto a
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyBytes_FromStringAndSize(m, dB+125320, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[136]))) = dC
	if dC == 0 {
		d = dA
		e = 1
		goto a
	}
	dD = 0
	dE = m.G1
	dF = m.Env.PyUnicode_FromStringAndSize(m, dE+125320, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[137]))) = dF
	if dF == 0 {
		d = dD
		e = 1
		goto a
	}
	cu = 0
	y = m.Env.PyBytes_FromStringAndSize(m, cu, int32(2807))
	a = m.M
	if y == cu {
		d = cu
		e = 1
		goto a
	}
	bj = y + 16
	dG = 0
	dH = dG
	cv = dG
ba:
	i6 = m.G1
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6+475120+cv))))
	aR = dH
	bX = i7 | 65280
	at = cv + 1
bb:
	if bX&1 == 0 {
		goto bc
	}
	i8 = m.G1
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8+475120+at))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aR))) = uint8(i9)
	dI = 1
	bZ = aR + dI
	b0 = at + dI
bd:
	if 2807 <= uint32(bZ) {
		goto be
	}
	if bX&512 == 0 {
		dH = bZ
		cv = b0
		goto ba
	}
	aR = bZ
	bX = int32(uint32(bX) >> 1)
	at = b0
	goto bb
be:
	if b0 != 1631 {
		goto bf
	}
	cA = 0
	b1 = cA
	cB = cA
	cC = cA
bg:
	jd = m.G1
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd+474688+b1))))
	dM = je & 511
	dN = 0
	b2 = m.Env.PyUnicode_DecodeUTF8(m, bj+cB, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if b2 == dN {
		b3 = b2
		goto K
	}
	if uint32(cC) < 20 {
		b3 = b2
		goto K
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = jf
K:
	if b3 != 0 {
		goto bh
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	d = 0
	e = 1
	goto a
bc:
	dJ = at + 2
	ja = m.G1
	dK = ja + 475120 + at
	dL = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	cw = dL & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dK+1))))
	if dL <= -1 {
		goto bi
	}
	cx = dJ
	bY = bk
	cy = cw
L:
	cz = bY + 3
	if cz == 0 {
		goto bj
	}
	base.MemoryCopy(m, bj+aR, bj+(aR-(cy+bY))+-3, cz)
bj:
	bZ = cz + aR
	b0 = cx
	goto bd
bi:
	if !(base.I32_extend8_s(bk) < 0) {
		cx = dJ
		bY = bk & 31
		cy = bk<<2&384 + cw
		goto L
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+475120+at+2))))
	cx = at + 3
	bY = jc
	cy = bk<<7&16256 + cw
	goto L
M:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = iN
	e = iO
	goto a
bf:
	n9 = m.G1
	oa = m.G6
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	m.Env.PyErr_SetString(m, ob, n9+71636)
	a = m.M
	di = 1
	dj = 0
	iL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iL {
		d = dj
		e = di
		goto a
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iM
	if iM != 0 {
		d = dj
		e = di
		goto a
	}
	iN = dj
	iO = di
	goto M
bk:
	jh = m.G1
	O = bj + dQ
	dS = m.Env.PyBytes_FromStringAndSize(m, O, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[138]))) = dS
	if dS == 0 {
		goto d
	}
	ji = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, O+20, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[139]))) = dT
	if dT == 0 {
		goto d
	}
	jj = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, O+58, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[140]))) = dU
	if dU == 0 {
		goto d
	}
	jk = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, O+143, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[141]))) = dV
	if dV == 0 {
		goto d
	}
	jl = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, O+162, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[142]))) = dW
	if dW == 0 {
		goto d
	}
	jm = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, O+177, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[143]))) = dX
	if dX == 0 {
		goto d
	}
	jn = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, O+199, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[144]))) = dY
	if dY == 0 {
		goto d
	}
	jo = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, O+244, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[145]))) = dZ
	if dZ == 0 {
		goto d
	}
	jp = m.G1
	d0 = m.Env.PyBytes_FromStringAndSize(m, O+358, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[146]))) = d0
	if d0 == 0 {
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	cD = 124
bl:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+1015716+cD)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		goto s
	}
	d3 = cD + 4
	if d3 != 592 {
		cD = d3
		goto bl
	}
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt != 0 {
		goto e
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ju
	d4 = 1
	bl = m.Env.PyTuple_Pack(m, d4, b)
	a = m.M
	if bl == 0 {
		goto bm
	}
	d5 = m.G1
	d6 = Fn7089(m, 0, d5+872640, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[147]))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		d9 = d6
		goto bn
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8
	if d8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bo:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[147])))
	d9 = jw
bn:
	if d9 != 0 {
		goto O
	}
bm:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto O
	}
	d = d4
	e = 1
	goto a
bh:
	jg = m.G1
	*(*int32)(unsafe.Add(a, uint32(jg+1015716+b1+124))) = b3
	dQ = cB + dM
	dR = cC + 1
	if dR != 108 {
		b1 = b1 + 4
		cB = dQ
		cC = dR
		goto bg
	}
	goto bk
d:
	dg = 1
	dh = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		d = dh
		e = dg
		goto a
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK == 0 {
		iN = dh
		iO = dg
		goto M
	}
	d = dh
	e = dg
	goto a
e:
	iI = 1
	d = iI
	e = iI
	goto a
O:
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto e
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[148])))
	if jA == 0 {
		goto bp
	}
	cE = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[131])))
	jC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[149])))
	jD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[150])))
	jE = m.Env.PyObject_SetAttr(m, jB, jC, jD)
	a = m.M
	if jE < 0 {
		goto e
	}
bp:
	cF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cF == 0 {
		goto e
	}
	jF = m.G1
	jG = m.Env.PyDict_GetItemString(m, cF, jF+71459)
	a = m.M
	if jG != 0 {
		goto bq
	}
	ea = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[131])))
	jI = m.Env.PyDict_SetItemString(m, cF, ea+71459, jH)
	a = m.M
	if jI < 0 {
		goto e
	}
bq:
	jJ = Fn7090(m)
	a = m.M
	if jJ < 0 {
		goto e
	}
	eb = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jK
	ec = 1
	ed = m.Env.PyTuple_FromArray(m, b+48, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[152]))) = ed
	if ed == 0 {
		d = ec
		e = 1
		goto a
	}
	jL = Fn7091(m)
	a = m.M
	if jL < 0 {
		goto e
	}
	jM = Fn7092(m)
	a = m.M
	if jM < 0 {
		goto e
	}
	ee = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jN
	cG = 0
	au = 1
	jO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[154])))
	av = Fn7093(m, jO, b+48, au, cG, cG)
	a = m.M
	if av == 0 {
		d = au
		e = 5
		goto a
	}
	ef = 5
	jP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[153])))
	aS = Fn7094(m, av, eg)
	a = m.M
	if aS == 0 {
		aJ = ef
		aK = cG
		aL = av
		goto l
	}
	eh = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[132])))
	jS = m.Env.PyDict_SetItem(m, jR, eg, aS)
	a = m.M
	if jS < eh {
		u = aS
		v = ef
		w = eh
		x = av
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	b4 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	cH = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[158])))
	z = Fn7093(m, jW, b+48, 3, cH, cH)
	a = m.M
	if z != 0 {
		goto br
	}
	d = au
	e = 6
	goto a
n:
	if aQ == 0 {
		goto t
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto t
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	if aP == 0 {
		goto u
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iC {
		goto u
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iD
	if iD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	if aN == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if aO == 0 {
		d = au
		e = aM
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iG {
		d = au
		e = aM
		goto a
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iH
	if iH != 0 {
		d = au
		e = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = au
	e = aM
	goto a
w:
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		aM = bQ
		aN = bR
		aO = bS
		aP = bT
		aQ = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	aM = bQ
	aN = bR
	aO = bS
	aP = bT
	aQ = bU
	goto n
o:
	if bP == 0 {
		aM = bK
		aN = bL
		aO = bM
		aP = bN
		aQ = bO
		goto n
	}
	bQ = bK
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
	goto w
R:
	iw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iw {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ix
	if ix != 0 {
		bK = ci
		bL = cj
		bM = ck
		bN = cl
		bO = cm
		bP = cn
		goto o
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bK = ci
	bL = cj
	bM = ck
	bN = cl
	bO = cm
	bP = cn
	goto o
i:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto S
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	if ad == 0 {
		bK = ae
		bL = af
		bM = ag
		bN = ah
		bO = ai
		bP = aj
		goto o
	}
	ch = ad
	ci = ae
	cj = af
	ck = ag
	cl = ah
	cm = ai
	cn = aj
	goto R
T:
	it = 0
	ad = it
	ae = in
	af = io
	ag = ip
	ah = iq
	N = ir
	ai = is
	aj = it
	goto i
l:
	df = 0
	in = aJ
	io = df
	ip = aK
	iq = df
	ir = aL
	is = df
	goto T
c:
	cg = 0
	ad = u
	ae = v
	af = cg
	ag = w
	ah = cg
	N = x
	ai = cg
	aj = cg
	goto i
br:
	cI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[157])))
	en = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[156])))
	aT = 6
	eo = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[155])))
	aU = Fn7094(m, z, eo)
	a = m.M
	if aU == 0 {
		aJ = aT
		aK = cH
		aL = z
		goto l
	}
	ep = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[132])))
	jZ = m.Env.PyDict_SetItem(m, jY, eo, aU)
	a = m.M
	if jZ < ep {
		u = aU
		v = aT
		w = ep
		x = z
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto U
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = er
	if er != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	aV = Fn7094(m, z, en)
	a = m.M
	if aV == 0 {
		ab = aT
		ac = z
		goto f
	}
	es = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[132])))
	j2 = m.Env.PyDict_SetItem(m, j1, en, aV)
	a = m.M
	if j2 < es {
		u = aV
		v = aT
		w = es
		x = z
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	aW = Fn7094(m, z, em)
	a = m.M
	if aW == 0 {
		ab = aT
		ac = z
		goto f
	}
	ev = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[132])))
	j5 = m.Env.PyDict_SetItem(m, j4, em, aW)
	a = m.M
	if j5 < ev {
		u = aW
		v = aT
		w = ev
		x = z
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	eA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	cJ = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[160])))
	aw = Fn7093(m, j7, b+48, 1, cJ, cJ)
	a = m.M
	if aw != 0 {
		goto bs
	}
	d = 1
	e = 8
	goto a
f:
	aJ = ab
	aK = 0
	aL = ac
	goto l
bs:
	eB = 8
	j8 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[159])))
	aX = Fn7094(m, aw, eC)
	a = m.M
	if aX == 0 {
		aJ = eB
		aK = cJ
		aL = aw
		goto l
	}
	eD = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[132])))
	kb = m.Env.PyDict_SetItem(m, ka, eC, aX)
	a = m.M
	if kb < eD {
		u = aX
		v = eB
		w = eD
		x = aw
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	b5 = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[163])))
	eI = 2
	kf = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[164])))
	H = Fn7093(m, ke, b+48, eI, kf, eI)
	a = m.M
	if H == 0 {
		d = 1
		e = 10
		goto a
	}
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[162])))
	b6 = 10
	eL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[161])))
	aY = Fn7094(m, H, eL)
	a = m.M
	if aY == 0 {
		ab = b6
		ac = H
		goto f
	}
	eM = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[132])))
	ki = m.Env.PyDict_SetItem(m, kh, eL, aY)
	a = m.M
	if ki < eM {
		u = aY
		v = b6
		w = eM
		x = H
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aa:
	aZ = Fn7094(m, H, eK)
	a = m.M
	if aZ == 0 {
		ab = b6
		ac = H
		goto f
	}
	eP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[132])))
	kl = m.Env.PyDict_SetItem(m, kk, eK, aZ)
	a = m.M
	if kl < eP {
		u = aZ
		v = b6
		w = eP
		x = H
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		goto ab
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[155])))
	I = Fn7095(m, kn)
	a = m.M
	if I == 0 {
		d = 1
		e = 12
		goto a
	}
	ko = m.G18
	if I == ko {
		goto ad
	}
	kp = m.G17
	if I == kp {
		goto ad
	}
	kq = m.G5
	if I != kq {
		goto bt
	}
ad:
	kr = m.G18
	eW = base.B2i32(I == kr)
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto ae
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if eW == 0 {
		goto p
	}
	b7 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[167])))
	eZ = 2
	kv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[168])))
	J = Fn7093(m, ku, b+48, eZ, kv, eZ)
	a = m.M
	if J != 0 {
		goto bv
	}
	d = 1
	e = 13
	goto a
bt:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if eU <= eV {
		eW = eV
		goto bu
	}
	aJ = 12
	aK = eU
	aL = I
	goto l
q:
	de = 0
	ad = cb
	ae = cc
	af = de
	ag = cd
	ah = de
	N = ce
	ai = de
	aj = cf
	goto i
x:
	dd = 0
	bQ = da
	bR = dd
	bS = db
	bT = dd
	bU = dd
	bV = dc
	goto w
y:
	im = 0
	ch = c5
	ci = c6
	cj = im
	ck = im
	cl = c7
	cm = c8
	cn = c9
	goto R
z:
	c5 = c1
	c6 = c2
	c7 = 0
	c8 = c3
	c9 = c4
	goto y
af:
	c1 = ik
	c2 = 19
	c3 = 0
	c4 = il
	goto z
ag:
	ij = 0
	bQ = ie
	bR = ij
	bS = ig
	bT = ij
	bU = ih
	bV = ii
	goto w
r:
	cb = s
	cc = ca
	cd = 0
	ce = h
	cf = p
	goto q
g:
	id = 0
	ad = s
	ae = Y
	af = id
	ag = Z
	ah = id
	N = h
	ai = aa
	aj = p
	goto i
b:
	ic = 0
	ad = i
	ae = j
	af = ic
	ag = k
	ah = l
	N = n
	ai = ic
	aj = o
	goto i
j:
	ib = 0
	ad = ib
	ae = an
	af = ao
	ag = ap
	ah = aq
	N = ar
	ai = ib
	aj = as
	goto i
p:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[162])))
	be = Fn7095(m, li)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = 1
	e = 22
	goto a
bv:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[166])))
	b8 = 13
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[165])))
	a0 = Fn7094(m, J, e2)
	a = m.M
	if a0 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e3 = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[132])))
	ky = m.Env.PyDict_SetItem(m, kx, e2, a0)
	a = m.M
	if ky < e3 {
		u = a0
		v = b8
		w = e3
		x = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e4 {
		goto ah
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5
	if e5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	a1 = Fn7094(m, J, e1)
	a = m.M
	if a1 == 0 {
		ab = b8
		ac = J
		goto f
	}
	e6 = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[132])))
	kB = m.Env.PyDict_SetItem(m, kA, e1, a1)
	a = m.M
	if kB < e6 {
		u = a1
		v = b8
		w = e6
		x = J
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	cK = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[170])))
	fb = 1
	kE = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[171])))
	ax = Fn7093(m, kD, b+48, fb, kE, fb)
	a = m.M
	if ax == 0 {
		d = 1
		e = 14
		goto a
	}
	fc = 14
	kF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[169])))
	a2 = Fn7094(m, ax, fd)
	a = m.M
	if a2 == 0 {
		ab = fc
		ac = ax
		goto f
	}
	fe = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[132])))
	kI = m.Env.PyDict_SetItem(m, kH, fd, a2)
	a = m.M
	if kI < fe {
		u = a2
		v = fc
		w = fe
		x = ax
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	cL = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[173])))
	fj = 1
	kL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[174])))
	ay = Fn7093(m, kK, b+48, fj, kL, fj)
	a = m.M
	if ay == 0 {
		d = 1
		e = 15
		goto a
	}
	fk = 15
	kM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[172])))
	a3 = Fn7094(m, ay, fl)
	a = m.M
	if a3 == 0 {
		ab = fk
		ac = ay
		goto f
	}
	fm = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[132])))
	kP = m.Env.PyDict_SetItem(m, kO, fl, a3)
	a = m.M
	if kP < fm {
		u = a3
		v = fk
		w = fm
		x = ay
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
am:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	cM = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[176])))
	fr = 1
	kS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[177])))
	az = Fn7093(m, kR, b+48, fr, kS, fr)
	a = m.M
	if az == 0 {
		d = 1
		e = 16
		goto a
	}
	fs = 16
	kT = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[175])))
	a4 = Fn7094(m, az, ft)
	a = m.M
	if a4 == 0 {
		ab = fs
		ac = az
		goto f
	}
	fu = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[132])))
	kW = m.Env.PyDict_SetItem(m, kV, ft, a4)
	a = m.M
	if kW < fu {
		u = a4
		v = fs
		w = fu
		x = az
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		goto ap
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fy
	if fy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[153])))
	B = Fn7095(m, kY)
	a = m.M
	if B == 0 {
		d = 1
		e = 18
		goto a
	}
	aA = 0
	a5 = 18
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[169])))
	aB = Fn7095(m, k0)
	a = m.M
	if aB == aA {
		aJ = a5
		aK = aA
		aL = B
		goto l
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[162])))
	a6 = Fn7095(m, k2)
	a = m.M
	if a6 == 0 {
		u = aB
		v = a5
		w = aA
		x = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = Fn7096(m, b+48, 2)
	a = m.M
	if aC == 0 {
		cb = aB
		cc = a5
		cd = aA
		ce = B
		cf = a6
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fB {
		goto ar
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fC
	if fC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ar:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[166])))
	a7 = Fn7095(m, k4)
	a = m.M
	if a7 == 0 {
		fD = 0
		in = a5
		io = fD
		ip = aA
		iq = fD
		ir = B
		is = aC
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		cN = 0
		ad = cN
		ae = a5
		af = cN
		ag = aA
		ah = cN
		N = B
		ai = aC
		aj = a7
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto as
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
as:
	fG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fG {
		goto at
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fH
	if fH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
at:
	a9 = Fn7097(m, B, a8)
	a = m.M
	if a9 == 0 {
		u = a8
		v = a5
		w = aA
		x = B
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto au
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	fK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fK {
		goto av
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fL
	if fL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
av:
	cO = 0
	fM = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[132])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[178])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, a9)
	a = m.M
	if !(cO <= k7) {
		da = 18
		db = cO
		dc = a9
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fN {
		goto aw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[153])))
	K = Fn7095(m, k9)
	a = m.M
	if K == 0 {
		d = 1
		e = 19
		goto a
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[169])))
	ba = Fn7095(m, lb)
	a = m.M
	if ba == 0 {
		da = 19
		db = cO
		dc = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	aD = Fn7096(m, b+48, 1)
	a = m.M
	if aD == 0 {
		ik = ba
		il = K
		goto af
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fP {
		goto ax
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fQ
	if fQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ax:
	fR = 0
	fS = 19
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[166])))
	bb = Fn7095(m, ld)
	a = m.M
	if bb == 0 {
		fT = 0
		an = fS
		ao = fT
		ap = fR
		aq = fT
		ar = aD
		as = K
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bc == 0 {
		cb = bb
		cc = fS
		cd = fR
		ce = aD
		cf = K
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto ay
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto az
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
az:
	bd = Fn7097(m, K, bc)
	a = m.M
	if bd == 0 {
		ie = 19
		ig = 0
		ih = bc
		ii = K
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aA
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	f0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f0 {
		goto aB
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f1
	if f1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	f2 = 0
	f3 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[132])))
	lf = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[179])))
	lg = m.Env.PyDict_SetItem(m, le, lf, bd)
	a = m.M
	if lg < f2 {
		ik = bd
		il = f2
		goto af
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto p
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	f6 = 22
	f7 = 0
	q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if q == 0 {
		f8 = 0
		c5 = be
		c6 = f6
		c7 = f7
		c8 = f8
		c9 = f8
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f9 {
		goto aC
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ga
	if ga != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aC:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gb {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gb + 1
bx:
	p = Fn7098(m, q)
	a = m.M
	if p == 0 {
		c5 = q
		c6 = f6
		c7 = f7
		c8 = q
		c9 = 0
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto aD
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	s = Fn7099(m, p)
	a = m.M
	if s == 0 {
		ie = 22
		ig = 0
		ih = q
		ii = p
		goto ag
	}
	cP = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[180])))
	lj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[181])))
	lk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[182])))
	h = Fn7100(m, s, p, ge, ge, lj, lk)
	a = m.M
	if h == 0 {
		c1 = s
		c2 = 22
		c3 = q
		c4 = p
		goto z
	}
	if p == q {
		goto by
	}
	gf = 0
	ll = m.G1
	lm = m.Env.PyDict_SetItemString(m, h, ll+96764, q)
	a = m.M
	if !(gf <= lm) {
		Y = 22
		Z = gf
		aa = q
		goto g
	}
by:
	gg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gg {
		goto aE
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gh
	if gh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	bf = 32
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		ca = bf
		goto r
	}
	gi = 0
	gj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[183])))
	lo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[165])))
	lp = m.Env.PyDict_SetItem(m, A, ln, lo)
	a = m.M
	if lp < gi {
		Y = bf
		Z = gi
		aa = A
		goto g
	}
	gk = 0
	gl = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[184])))
	lr = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[185])))
	ls = m.Env.PyDict_SetItem(m, A, lq, lr)
	a = m.M
	if ls < gk {
		Y = bf
		Z = gk
		aa = A
		goto g
	}
	cQ = 0
	gm = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[186])))
	lu = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[187])))
	lv = m.Env.PyDict_SetItem(m, A, lt, lu)
	a = m.M
	if lv < cQ {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	bm = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[188])))
	lx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[181])))
	ly = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[132])))
	lz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[189])))
	P = Fn7101(m, bm+872496, lw, lx, ly, lz)
	a = m.M
	if P == 0 {
		Y = bf
		Z = cQ
		aa = A
		goto g
	}
	lA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	if bn == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	lB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lC = m.G16
	lD = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[190])))
	if lB != lC {
		goto bz
	}
	lE = m.Env.PyDict_SetItem(m, h, gn, P)
	a = m.M
	gp = lE
bA:
	gq = 0
	if gp < gq {
		i = s
		j = bf
		k = gq
		l = P
		n = h
		o = p
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	bo = 37
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		ca = bo
		goto r
	}
	gt = 0
	gu = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[159])))
	lH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[169])))
	lI = m.Env.PyDict_SetItem(m, C, lG, lH)
	a = m.M
	if lI < gt {
		i = s
		j = bo
		k = gt
		l = C
		n = h
		o = p
		goto b
	}
	cR = 0
	gv = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[186])))
	lK = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[166])))
	lL = m.Env.PyDict_SetItem(m, C, lJ, lK)
	a = m.M
	if lL < cR {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	bp = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[191])))
	lN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[181])))
	lO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[132])))
	lP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[192])))
	Q = Fn7101(m, bp+872512, lM, lN, lO, lP)
	a = m.M
	if Q == 0 {
		i = s
		j = bo
		k = cR
		l = C
		n = h
		o = p
		goto b
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
	if bq == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	lR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lS = m.G16
	lT = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[193])))
	if lR != lS {
		goto bB
	}
	lU = m.Env.PyDict_SetItem(m, h, gw, Q)
	a = m.M
	gx = lU
bC:
	gy = 0
	if gx < gy {
		Y = bo
		Z = gy
		aa = Q
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto aG
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	br = 40
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ca = br
		goto r
	}
	gB = 0
	gC = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[194])))
	lX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[166])))
	lY = m.Env.PyDict_SetItem(m, D, lW, lX)
	a = m.M
	if lY < gB {
		Y = br
		Z = gB
		aa = D
		goto g
	}
	cS = 0
	gD = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[186])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[166])))
	l2 = m.Env.PyDict_SetItem(m, D, lZ, l1)
	a = m.M
	if l2 < cS {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	bs = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[195])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[181])))
	l5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[132])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[196])))
	R = Fn7101(m, bs+872528, l3, l4, l5, l6)
	a = m.M
	if R == 0 {
		Y = br
		Z = cS
		aa = D
		goto g
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = D
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	if bt == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l9 = m.G16
	ma = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[197])))
	if l8 != l9 {
		goto bD
	}
	mb = m.Env.PyDict_SetItem(m, h, gE, R)
	a = m.M
	gF = mb
bE:
	gG = 0
	if gF < gG {
		i = s
		j = br
		k = gG
		l = R
		n = h
		o = p
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aH
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	gJ = 22
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[180])))
	aE = Fn7102(m, s, me, p, h)
	a = m.M
	if aE == 0 {
		ca = gJ
		goto r
	}
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gK = 0
	gL = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[132])))
	mh = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[180])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, aE)
	a = m.M
	if mi < gK {
		i = s
		j = gJ
		k = gK
		l = aE
		n = h
		o = p
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gM {
		goto aI
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gN
	if gN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto aJ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gP
	if gP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gQ {
		goto aK
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gR
	if gR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gS {
		goto aL
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gT
	if gT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[161])))
	bg = Fn7095(m, mk)
	a = m.M
	if bg != 0 {
		goto bF
	}
	d = 1
	e = 66
	goto a
bz:
	lF = m.Env.PyObject_SetItem(m, h, gn, P)
	a = m.M
	gp = lF
	goto bA
bB:
	lV = m.Env.PyObject_SetItem(m, h, gw, Q)
	a = m.M
	gx = lV
	goto bC
bD:
	mc = m.Env.PyObject_SetItem(m, h, gE, R)
	a = m.M
	gF = mc
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	r = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if r == 0 {
		da = 66
		db = 0
		dc = bg
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gU {
		goto aM
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gV
	if gV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	gW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gW + 1
bG:
	f = Fn7098(m, r)
	a = m.M
	if f == 0 {
		c1 = r
		c2 = 66
		c3 = 0
		c4 = r
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aN:
	gZ = 0
	g = Fn7099(m, f)
	a = m.M
	if g == 0 {
		u = r
		v = 66
		w = gZ
		x = f
		goto c
	}
	cT = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[198])))
	ml = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[181])))
	mm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[199])))
	c = Fn7100(m, g, f, g0, g0, ml, mm)
	a = m.M
	if c == 0 {
		cb = r
		cc = 66
		cd = gZ
		ce = f
		cf = g
		goto q
	}
	if f == r {
		goto bH
	}
	g1 = 0
	mn = m.G1
	mo = m.Env.PyDict_SetItemString(m, c, mn+96764, r)
	a = m.M
	if !(g1 <= mo) {
		i = r
		j = 66
		k = g1
		l = c
		n = f
		o = g
		goto b
	}
bH:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		goto aO
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	aF = 73
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bi = aF
		goto m
	}
	g4 = 0
	g5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[200])))
	mq = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[201])))
	mr = m.Env.PyDict_SetItem(m, t, mp, mq)
	a = m.M
	if mr < g4 {
		i = t
		j = aF
		k = g4
		l = c
		n = f
		o = g
		goto b
	}
	g6 = 0
	g7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[202])))
	mt = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[172])))
	mu = m.Env.PyDict_SetItem(m, t, ms, mt)
	a = m.M
	if mu < g6 {
		i = t
		j = aF
		k = g6
		l = c
		n = f
		o = g
		goto b
	}
	g8 = 0
	g9 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[203])))
	mw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[204])))
	mx = m.Env.PyDict_SetItem(m, t, mv, mw)
	a = m.M
	if mx < g8 {
		i = t
		j = aF
		k = g8
		l = c
		n = f
		o = g
		goto b
	}
	cU = 0
	ha = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[186])))
	mz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[187])))
	mA = m.Env.PyDict_SetItem(m, t, my, mz)
	a = m.M
	if mA < cU {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	bu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[205])))
	mC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[181])))
	mD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[132])))
	mE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[206])))
	L = Fn7101(m, bu+872544, mB, mC, mD, mE)
	a = m.M
	if L == 0 {
		i = t
		j = aF
		k = cU
		l = c
		n = f
		o = g
		goto b
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mG = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = cV
	hb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = t
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv + 1
	if bv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G16
	mJ = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[190])))
	if mH != mI {
		goto bJ
	}
	mK = m.Env.PyDict_SetItem(m, c, hc, L)
	a = m.M
	hd = mK
bK:
	he = 0
	if hd < he {
		ak = aF
		al = he
		am = L
		goto k
	}
	hf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hf {
		goto aP
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hg
	if hg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	bw = 83
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bi = bw
		goto m
	}
	hh = 0
	hi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[207])))
	mN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[156])))
	mO = m.Env.PyDict_SetItem(m, E, mM, mN)
	a = m.M
	if mO < hh {
		ak = bw
		al = hh
		am = E
		goto k
	}
	cW = 0
	hj = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[186])))
	mQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[208])))
	mR = m.Env.PyDict_SetItem(m, E, mP, mQ)
	a = m.M
	if mR < cW {
		ak = bw
		al = cW
		am = E
		goto k
	}
	bx = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[209])))
	mT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[181])))
	mU = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[132])))
	mV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[210])))
	S = Fn7101(m, bx+872560, mS, mT, mU, mV)
	a = m.M
	if S == 0 {
		ak = bw
		al = cW
		am = E
		goto k
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = E
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = m.G16
	mZ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[193])))
	if mX != mY {
		goto bL
	}
	m0 = m.Env.PyDict_SetItem(m, c, hk, S)
	a = m.M
	hl = m0
bM:
	hm = 0
	if hl < hm {
		i = S
		j = bw
		k = hm
		l = c
		n = f
		o = g
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hn {
		goto aQ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ho
	if ho != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	b9 = 93
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		bi = b9
		goto m
	}
	cX = 0
	hp = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[186])))
	m3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[175])))
	m4 = m.Env.PyDict_SetItem(m, T, m2, m3)
	a = m.M
	if m4 < cX {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	bz = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[211])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[181])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[132])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[212])))
	U = Fn7101(m, bz+872576, m5, m6, m7, m8)
	a = m.M
	if U == 0 {
		i = T
		j = b9
		k = cX
		l = c
		n = f
		o = g
		goto b
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA + 1
	if bA == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nb = m.G16
	nc = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[213])))
	if na != nb {
		goto bN
	}
	nd = m.Env.PyDict_SetItem(m, c, hq, U)
	a = m.M
	hr = nd
bO:
	hs = 0
	if hr < hs {
		ak = b9
		al = hs
		am = U
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	bB = 96
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		bi = bB
		goto m
	}
	hv = 0
	hw = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[207])))
	ng = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[156])))
	nh = m.Env.PyDict_SetItem(m, F, nf, ng)
	a = m.M
	if nh < hv {
		ak = bB
		al = hv
		am = F
		goto k
	}
	cY = 0
	hx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[186])))
	nj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[208])))
	nk = m.Env.PyDict_SetItem(m, F, ni, nj)
	a = m.M
	if nk < cY {
		ak = bB
		al = cY
		am = F
		goto k
	}
	bC = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[214])))
	nm = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[181])))
	nn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[132])))
	no = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	V = Fn7101(m, bC+872592, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		ak = bB
		al = cY
		am = F
		goto k
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = F
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD + 1
	if bD == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = m.G16
	ns = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[202])))
	if nq != nr {
		goto bP
	}
	nt = m.Env.PyDict_SetItem(m, c, hy, V)
	a = m.M
	hz = nt
bQ:
	hA = 0
	if hz < hA {
		i = V
		j = bB
		k = hA
		l = c
		n = f
		o = g
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hB {
		goto aS
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hC
	if hC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	bE = 99
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		bi = bE
		goto m
	}
	cZ = 0
	hD = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[186])))
	nw = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[216])))
	nx = m.Env.PyDict_SetItem(m, W, nv, nw)
	a = m.M
	if nx < cZ {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	bF = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[217])))
	nz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[181])))
	nA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	nB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[218])))
	aG = Fn7101(m, bF+872608, ny, nz, nA, nB)
	a = m.M
	if aG == 0 {
		an = bE
		ao = W
		ap = cZ
		aq = c
		ar = f
		as = g
		goto j
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = W
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	if bG == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = Fn7103(m, nE, b+52, -2147483647)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	if aH != 0 {
		goto bR
	}
	an = bE
	ao = 0
	ap = hE
	aq = c
	ar = f
	as = g
	goto j
m:
	ia = 0
	an = bi
	ao = ia
	ap = ia
	aq = c
	ar = f
	as = g
	goto j
bJ:
	mL = m.Env.PyObject_SetItem(m, c, hc, L)
	a = m.M
	hd = mL
	goto bK
k:
	h9 = 0
	ad = h9
	ae = ak
	af = h9
	ag = al
	ah = c
	N = f
	ai = am
	aj = g
	goto i
bL:
	m1 = m.Env.PyObject_SetItem(m, c, hk, S)
	a = m.M
	hl = m1
	goto bM
bN:
	ne = m.Env.PyObject_SetItem(m, c, hq, U)
	a = m.M
	hr = ne
	goto bO
bP:
	nu = m.Env.PyObject_SetItem(m, c, hy, V)
	a = m.M
	hz = nu
	goto bQ
bR:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G16
	nH = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[220])))
	if nF != nG {
		goto bS
	}
	nI = m.Env.PyDict_SetItem(m, c, hH, aH)
	a = m.M
	hI = nI
bT:
	hJ = 0
	if hI < hJ {
		i = aH
		j = bE
		k = hJ
		l = c
		n = f
		o = g
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hK {
		goto aU
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hL
	if hL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	bH = 103
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		bi = bH
		goto m
	}
	hM = 0
	hN = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[221])))
	nL = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[208])))
	nM = m.Env.PyDict_SetItem(m, G, nK, nL)
	a = m.M
	if nM < hM {
		i = G
		j = bH
		k = hM
		l = c
		n = f
		o = g
		goto b
	}
	c0 = 0
	hO = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[186])))
	nO = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[208])))
	nP = m.Env.PyDict_SetItem(m, G, nN, nO)
	a = m.M
	if nP < c0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	bI = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
	nR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[181])))
	nS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[132])))
	nT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223])))
	X = Fn7101(m, bI+872624, nQ, nR, nS, nT)
	a = m.M
	if X == 0 {
		i = G
		j = bH
		k = c0
		l = c
		n = f
		o = g
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = G
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nW = m.G16
	nX = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[197])))
	if nV != nW {
		goto bU
	}
	nY = m.Env.PyDict_SetItem(m, c, hP, X)
	a = m.M
	hQ = nY
bV:
	hR = 0
	if hR <= hQ {
		goto bW
	}
	an = bH
	ao = hR
	ap = X
	aq = c
	ar = f
	as = g
	goto j
bS:
	nJ = m.Env.PyObject_SetItem(m, c, hH, aH)
	a = m.M
	hI = nJ
	goto bT
bU:
	nZ = m.Env.PyObject_SetItem(m, c, hP, X)
	a = m.M
	hQ = nZ
	goto bV
bW:
	hS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aV:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[198])))
	aI = Fn7102(m, g, n1, f, c)
	a = m.M
	if aI == 0 {
		hU = 0
		an = 66
		ao = hU
		ap = hU
		aq = c
		ar = f
		as = g
		goto j
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	hV = 0
	hW = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[132])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[198])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, aI)
	a = m.M
	if !(hV <= n5) {
		an = 66
		ao = hV
		ap = aI
		aq = c
		ar = f
		as = g
		goto j
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hZ {
		goto aX
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h0
	if h0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	h1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h1 {
		goto aY
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h2
	if h2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aY:
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h3 {
		goto aZ
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	if h4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		goto e
	}
	h5 = 0
	h6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[132])))
	n7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[224])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, bh)
	a = m.M
	if !(h5 <= n8) {
		aJ = 1
		aK = h5
		aL = bh
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h7 {
		goto h
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h8
	if h8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
a4:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og != 0 {
		goto h
	}
	oh = m.G1
	oi = m.G3
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	m.Env.PyErr_SetString(m, oj, oh+71454)
	a = m.M
	goto h
a6:
	iT = 0
	goto a7
}
func Fn10473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jT = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 51208
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 27635
	gE = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aZ
	}
	cS = ar + 6745
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 4 {
		goto a1
	}
	cT = 5
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	gF = m.G15
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, ar+124861, b)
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
	Fn10282(m, gm+51190, 321, gm+2765)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 51208
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 27635
	jQ = m.G15
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bC+124861, b+80)
	a = m.M
	goto w
d:
	cU = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[228])))
	bY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[229])))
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
	gQ = m.G12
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gS
	i = Fn10275(m, at, c3, c4)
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
	Fn10282(m, fP+51190, Y, fP+2765)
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
	gv = Fn10416(m, l3, l1+l2<<2, b+112, b+144, l2, bK, gu+51208)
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
	cS = ar + 7219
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
	gM = m.G22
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
	bZ = Fn10285(m, bY)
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
	gT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[228])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[229])))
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
	gZ = m.G12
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = Fn10275(m, av, dh, di)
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
	g3 = m.G10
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
	hm = m.G10
	if az != hm {
		goto bz
	}
	hn = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ho = m.G10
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
	iw = m.G26
	ix = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[231])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[231])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[228])))
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[232])))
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
	jm = m.G12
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
	e = Fn10275(m, aJ, eK, eL)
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
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, db, gW)
	a = m.M
	if gX == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dc = Fn10285(m, b1)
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
	g4 = m.G26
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
	g6 = m.G27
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
	jY = Fn10468(m, f, g8, g9)
	a = m.M
	aq = jY
	goto j
bX:
	ha = m.G31
	if aw != ha {
		goto bZ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j0 = Fn10468(m, f, f+16, hb)
	a = m.M
	aq = j0
	goto j
bY:
	jZ = Fn10469(m, f)
	a = m.M
	aq = jZ
	goto j
bZ:
	hc = m.G32
	if aw == hc {
		hd = *(*int32)(unsafe.Add(a, uint32(f)+20))
		he = *(*int32)(unsafe.Add(a, uint32(f)+8))
		j1 = Fn10468(m, f, hd, he)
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
	hj = m.G10
	if hi == hj {
		d = ax
		goto R
	}
	dr = 0
	hk = Fn10474(m, b+172)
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
	aF = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[233])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[228])))
	cj = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[234])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[228])))
	ck = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[234])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[235])))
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
	h9 = m.G18
	if t == h9 {
		goto aE
	}
	ia = m.G17
	if t == ia {
		goto aE
	}
	ib = m.G5
	if t != ib {
		goto b6
	}
aE:
	ic = m.G18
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
	hA = m.G26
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
	hC = m.G26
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
	hq = m.G26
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
	hv = m.G18
	if r == hv {
		goto aF
	}
	hw = m.G17
	if r == hw {
		goto aF
	}
	hx = m.G5
	if r != hx {
		goto ch
	}
aF:
	hy = m.G18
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
	hQ = m.G27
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
	hT = m.G27
	if hS != hT {
		goto i
	}
	hU = m.G5
	hV = m.Env.PyUnicode_Equal(m, c, hU)
	a = m.M
	A = base.B2i32(hV != 0)
	goto c
b9:
	hH = m.G10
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
	hL = m.G18
	if s == hL {
		goto aG
	}
	hM = m.G17
	if s == hM {
		goto aG
	}
	hN = m.G5
	if s != hN {
		goto cn
	}
aG:
	hO = m.G18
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
	hW = m.G31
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
	hY = m.G31
	if dJ != hY {
		goto cq
	}
	hZ = Fn10475(m, c)
	a = m.M
	A = hZ
	goto c
cp:
	h2 = m.G32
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
	h4 = m.G32
	if dL != h4 {
		goto cr
	}
	h5 = Fn10477(m, c)
	a = m.M
	A = h5
	goto c
cq:
	h0 = m.G32
	if dJ != h0 {
		goto i
	}
	h1 = Fn10476(m, c)
	a = m.M
	A = h1
	goto c
cr:
	h6 = m.G31
	if dL != h6 {
		goto i
	}
	h7 = Fn10478(m, c)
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
	ip = m.G18
	if u == ip {
		goto aH
	}
	iq = m.G17
	if u == iq {
		goto aH
	}
	ir = m.G5
	if u != ir {
		goto ct
	}
aH:
	is = m.G18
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
	im = m.G10
	if cd == im {
		goto s
	}
	in = m.G26
	if cd != in {
		goto cv
	}
	if c != aC {
		goto s
	}
	aD = 1
	goto t
cv:
	io = m.G27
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
	iP = m.G10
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
	iH = m.G26
	iI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[231])))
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
	iB = m.G26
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
	iL = m.G26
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[236])))
	a9 = Fn10479(m, d, jf, 1)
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
	iZ = m.G18
	if v == iZ {
		goto aK
	}
	i0 = m.G17
	if v == i0 {
		goto aK
	}
	i1 = m.G5
	if v != i1 {
		goto cG
	}
aK:
	i2 = m.G18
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
	iV = m.G10
	if ch == iV {
		goto r
	}
	iW = m.G26
	if ch != iW {
		goto cI
	}
	if c == aF {
		goto X
	}
	goto r
cI:
	iX = m.G27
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
	i6 = m.G22
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, el, i7)
	a = m.M
	if i8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	em = Fn10285(m, cj)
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
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	et = Fn10285(m, ck)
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
	ji = m.G22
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
	co = Fn10285(m, cm)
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
	jn = m.G13
	if eQ == jn {
		goto cO
	}
	jo = m.G14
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
	jE = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[228])))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[237])))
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
	jK = m.G12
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
	fs = Fn10275(m, aU, fq, fr)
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
	jL = Fn10292(m)
	a = m.M
	if jL != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	jM = m.G1
	jN = m.G9
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+53039, b+64)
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
	cy = jz + 27635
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
	js = m.G9
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, jr+124945, b+32)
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
	eZ = 27635
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eY + eZ
	jv = m.G9
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, eY+53039, b+48)
	a = m.M
	T = e
	U = cs
	V = aK
	goto h
c1:
	eZ = 125320
	goto c2
cW:
	jA = m.G1
	an = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if an == 0 {
		cy = jA + 125320
		cz = 1
		bf = 0
		goto ab
	}
	jB = m.G1
	aS = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS == 0 {
		cy = jB + 27635
		cz = 2
		bf = an
		goto ab
	}
	jC = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	jD = Fn10440(m, jC, 3)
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
	jG = m.G22
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, fk, jH)
	a = m.M
	if jI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fl = Fn10285(m, cv)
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
func Fn10777(m *base.Module, l0 int32) int32 {
	a := m.M
	var by, hm, b, hn, co, ho, hp, hq, cp, cq, be, T, cr, cs, ct, cu int32
	var cv, cw, bz, hr, hs, ht, hu, bA, cx, bB, cy, hv, bC, hw, cz, hx int32
	var cA, cB, cC, cD, cE, cF, cG, cH, q, aQ, cI, cJ, bD, hy, hz, ap int32
	var bf, ah, hA, hB, cK, cL, hC, cM, cN, bE, aR, hD, hE, bF, bg, bG int32
	var bH, bh, bi, bI, bj, bJ, bK, hF, cO, cP, bk, hG, bl, cQ, cR, hH int32
	var cS, cT, hI, ai, cU, hJ, cV, hK, cW, hL, cX, hM, cY, hN, cZ, hO int32
	var c0, c1, c2, bL, bM, hP, hQ, hR, c3, hS, c4, hT, c5, c6, aS, bN int32
	var bO, hU, hV, hW, bP, c7, c8, bm, hX, hY, c9, aT, da, db, dc, dd int32
	var hZ, h0, de, h1, h2, h3, h4, bQ, h5, h6, h7, h8, bR, h9, ia, df int32
	var dg, ib, ic, N, bS, dh, id, di, ie, dj, O, ig, bT, ih, ii, aq int32
	var dk, dl, ij, ik, il, dm, dn, bn, im, do, in, l, aU, dp, dq, dr int32
	var ds, I, dt, ar, du, io, ip, iq, dv, dw, as, dx, ir, is, it, dy int32
	var dz, at, dA, iu, iv, iw, dB, dC, au, dD, ix, iy, iz, dE, dF, av int32
	var dG, iA, iB, iC, dH, dI, dJ, dK, bo, iD, iE, iF, o, bp, dL, dM int32
	var dN, U, dO, aw, dP, iG, iH, iI, dQ, dR, ax, dS, iJ, iK, iL, dT int32
	var dU, ay, dV, iM, iN, iO, dW, dX, az, dY, iP, iQ, iR, dZ, d0, d1 int32
	var d2, d3, iS, iT, aj, d4, iU, d5, aA, d6, iV, iW, iX, d7, d8, d9 int32
	var ea, eb, bU, iY, iZ, i0, i1, bV, bW, i2, i3, i4, i5, i6, i7, V int32
	var i8, ec, i9, ed, ja, jb, P, ee, ef, eg, bX, jc, jd, y, bY, je int32
	var eh, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bq, ei, ej, jq int32
	var jr, aV, bZ, ek, el, em, aB, en, eo, ep, eq, er, es, js, jt, ju int32
	var et, eu, jv, jw, W, jx, ev, jy, ew, jz, jA, ak, ex, ey, jB, jC int32
	var aW, aC, ez, eA, eB, eC, eD, eE, jD, jE, jF, eF, eG, jG, jH, X int32
	var jI, eH, jJ, eI, jK, jL, C, eJ, eK, b0, b1, jM, jN, z, b2, jO int32
	var eL, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, br, eM, eN, j0 int32
	var j1, r, b3, j2, eO, eP, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, bs, ke, bt, b4, eQ, J, b5, kf, kg, eR, kh, ki, eS, eT, eU int32
	var eV, eW, aX, b6, eX, eY, eZ, e0, aD, e1, e2, e3, e4, e5, e6, kj int32
	var kk, kl, e7, e8, km, kn, Y, ko, e9, kp, fa, kq, kr, aE, fb, fc int32
	var fd, ks, kt, aF, fe, ff, fg, fh, ku, kv, kw, fi, fj, kx, ky, Z int32
	var kz, fk, kA, fl, kB, kC, aG, fm, fn, fo, kD, kE, aH, fp, fq, fr int32
	var fs, kF, kG, kH, ft, fu, kI, kJ, aI, fv, kK, kL, aJ, fw, fx, fy int32
	var fz, kM, kN, kO, fA, fB, kP, aK, kQ, kR, fC, fD, al, fE, fF, kS int32
	var kT, kU, fG, fH, kV, aL, kW, kX, fI, fJ, am, fK, fL, kY, kZ, k0 int32
	var fM, fN, k1, k2, an, fO, aM, aN, fP, fQ, fR, fS, fT, fU, k3, k4 int32
	var k5, fV, fW, s, fX, bu, fY, k6, k7, k8, fZ, f0, k9, la, lb, b7 int32
	var f1, lc, ld, le, aY, lf, lg, lh, li, aa, lj, aZ, f2, f3, lk, ll int32
	var lm, f4, f5, D, f6, b8, f7, ln, lo, lp, b9, f8, lq, lr, ls, a0 int32
	var lt, lu, lv, lw, ab, lx, a1, f9, ga, ly, lz, lA, gb, gc, t, gd int32
	var bv, ge, lB, lC, lD, gf, gg, lE, lF, lG, ca, gh, lH, lI, lJ, a2 int32
	var lK, lL, lM, lN, ac, lO, a3, gi, gj, lP, lQ, lR, gk, gl, E, gm int32
	var cb, gn, lS, lT, lU, cc, gp, lV, lW, lX, a4, lY, lZ, l1, l2, ad int32
	var l3, a5, gq, gr, l4, l5, l6, gs, gt, F, gu, cd, gv, l7, l8, l9 int32
	var ce, gw, ma, mb, mc, a6, md, me, mf, mg, ae, mh, a7, gx, gy, mi int32
	var mj, mk, gz, gA, G, gB, cf, gC, ml, mm, mn, cg, gD, mo, mp, mq int32
	var a8, mr, ms, mt, mu, af, mv, a9, gE, gF, mw, mx, my, gG, gH, H int32
	var gI, ch, gJ, mz, mA, mB, ci, gK, mC, mD, mE, ba, mF, mG, mH, mI int32
	var ag, mJ, bb, gL, gM, mK, mL, mM, gN, gO, aO, gP, gQ, mN, mO, mP int32
	var gR, gS, gT, gU, K, L, f, g, h, u, v, p, w, gV, gW, i int32
	var j, k, gX, gY, bc, bd, A, x, B, gZ, g0, cj, Q, R, S, g1 int32
	var g2, n, aP, g3, ck, g4, g5, g6, mQ, mR, mS, cl, g7, g8, g9, ha int32
	var hb, ao, hc, c, d, e, bw, hd, he, hf, hg, mT, hh, mU, mV, cm int32
	var hi, bx, mW, hj, hk, mX, mY, mZ, m0, m1, m2, hl, cn int32
	var m3, m4, m5, m6 int64
	_, _, _, _, _, _, _, _ = hv, lj, lx, lO, l3, mh, mv, mJ
	by = 0
	hm = m.G0
	b = hm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	hn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[238])))
	if co == by {
		goto aQ
	}
	if co == l0 {
		cn = by
		goto y
	}
	ho = m.G1
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+123393)
	a = m.M
	cn = -1
y:
	m.G0 = b + 272
	return cn
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
aR:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[238]))) = l0
	be = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[239]))) = be
	T = 1
	if be == 0 {
		ao = T
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
aS:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[240]))) = ct
	if ct == 0 {
		ao = T
		goto i
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[241]))) = cv
	if cv == 0 {
		ao = T
		goto i
	}
	cw = 0
	bz = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[238])))
	hs = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[240])))
	ht = m.Env.PyObject_SetAttrString(m, hr, bz+95811, hs)
	a = m.M
	if cw <= ht {
		goto aT
	}
	c = cw
	d = T
	e = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto m
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto m
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto n
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[238])))
	if hh == 0 {
		goto aU
	}
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[239])))
	if e^1|base.B2i32(mV == 0) != 0 {
		bx = hh
		goto aV
	}
	cm = m.G1
	Fn10791(m, cm+61000, d, cm+3429)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[238])))
	if hi == 0 {
		goto h
	}
	bx = hi
aV:
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[238]))) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
h:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[238])))
	if m2 != 0 {
		goto aW
	}
	hl = -1
aX:
	cn = hl
	goto y
i:
	hc = 0
	c = hc
	d = ao
	e = hc
	goto a
aT:
	hu = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(hu)))
	if bA&-65536 == 51314688 {
		goto aY
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bA)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB + 61005
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 54375
	cy = b + 64
	hv = m.Env.PyOS_snprintf(m, cy, int32(200), bB+72655, b+cx)
	a = m.M
	bC = 0
	hw = m.Env.PyErr_WarnEx(m, bC, cy, int32(1))
	a = m.M
	if hw < bC {
		hb = bC
		goto z
	}
aY:
	cz = 0
	hx = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[242]))) = cA
	if cA != 0 {
		goto aZ
	}
	c = cz
	d = T
	e = 0
	goto a
z:
	c = hb
	d = 1
	e = 0
	goto a
aZ:
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+125320, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[243]))) = cD
	if cD == 0 {
		c = cB
		d = T
		e = 0
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+125320, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[244]))) = cG
	if cG == 0 {
		c = cE
		d = T
		e = 0
		goto a
	}
	cH = 0
	q = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2800))
	a = m.M
	if q == 0 {
		c = cH
		d = T
		e = 0
		goto a
	}
	aQ = q + 16
	cI = 0
	cJ = cI
	bD = cI
a0:
	hy = m.G1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+729920+bD))))
	ap = cJ
	bf = hz | 65280
	ah = bD + 1
a1:
	if bf&1 == 0 {
		goto a2
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+729920+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+ap))) = uint8(hB)
	cK = 1
	bh = ap + cK
	bi = ah + cK
a3:
	if 2800 <= uint32(bh) {
		goto a4
	}
	if bf&512 == 0 {
		cJ = bh
		bD = bi
		goto a0
	}
	ap = bh
	bf = int32(uint32(bf) >> 1)
	ah = bi
	goto a1
a4:
	if bi != 1837 {
		goto a5
	}
	bI = 0
	bj = bI
	bJ = bI
	bK = bI
a6:
	hF = m.G1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(hF+729488+bj))))
	cP = 0
	bk = m.Env.PyUnicode_DecodeUTF8(m, aQ+bJ, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	if bk == cP {
		bl = bk
		goto A
	}
	if uint32(bK) < 23 {
		bl = bk
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = hG
A:
	if bl != 0 {
		goto a7
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	hb = 0
	goto z
a2:
	cL = ah + 2
	hC = m.G1
	cM = hC + 729920 + ah
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	bE = cN & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	if cN <= -1 {
		goto a8
	}
	bF = cL
	bg = aR
	bG = bE
B:
	bH = bg + 3
	if bH == 0 {
		goto a9
	}
	base.MemoryCopy(m, aQ+ap, aQ+(ap-(bG+bg))+-3, bH)
a9:
	bh = bH + ap
	bi = bF
	goto a3
a8:
	if !(base.I32_extend8_s(aR) < 0) {
		bF = cL
		bg = aR & 31
		bG = aR<<2&384 + bE
		goto B
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+729920+ah+2))))
	bF = ah + 3
	bg = hE
	bG = aR<<7&16256 + bE
	goto B
C:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ao = ha
	goto i
a5:
	mQ = m.G1
	mR = m.G6
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	m.Env.PyErr_SetString(m, mS, mQ+71636)
	a = m.M
	cl = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g7 <= 1073741823 {
		goto ba
	}
	c = 0
	d = cl
	e = 0
	goto a
bb:
	hI = m.G1
	ai = aQ + cS
	cU = m.Env.PyBytes_FromStringAndSize(m, ai, int32(182))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[245]))) = cU
	if cU == 0 {
		goto j
	}
	hJ = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ai+182, int32(264))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[246]))) = cV
	if cV == 0 {
		goto j
	}
	hK = m.G1
	cW = m.Env.PyBytes_FromStringAndSize(m, ai+446, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[247]))) = cW
	if cW == 0 {
		goto j
	}
	hL = m.G1
	cX = m.Env.PyBytes_FromStringAndSize(m, ai+511, int32(289))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[248]))) = cX
	if cX == 0 {
		goto j
	}
	hM = m.G1
	cY = m.Env.PyBytes_FromStringAndSize(m, ai+800, int32(235))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[249]))) = cY
	if cY == 0 {
		goto j
	}
	hN = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, ai+1035, int32(135))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[250]))) = cZ
	if cZ == 0 {
		goto j
	}
	hO = m.G1
	c0 = m.Env.PyBytes_FromStringAndSize(m, ai+1170, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[251]))) = c0
	if c0 == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bL = 144
bc:
	bM = 1
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+1057124+bL)))
	hR = m.Env.PyObject_Hash(m, hQ)
	a = m.M
	if hR == -1 {
		ao = bM
		goto i
	}
	c3 = bL + 4
	if c3 != 600 {
		bL = c3
		goto bc
	}
	hS = m.G1
	c4 = m.Env.PyFloat_FromDouble(m, float64(2e+10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[252]))) = c4
	if c4 == 0 {
		ao = bM
		goto i
	}
	hT = m.G1
	c5 = m.Env.PyFloat_FromDouble(m, float64(3e+20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[253]))) = c5
	if c5 == 0 {
		ao = bM
		goto i
	}
	c6 = m.G1
	aS = 0
	bN = c6 + 1057732
	bO = c6 + 731752
bd:
	if 6 < uint32(aS) {
		goto be
	}
	hU = m.G1
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU+731758+aS))))
	bP = hV
E:
	c7 = m.Env.PyLong_FromLong(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN))) = c7
	if c7 == 0 {
		goto o
	}
	c8 = aS + 1
	if c8 != 10 {
		aS = c8
		bN = bN + 4
		bO = bO + 2
		goto bd
	}
	bm = 0
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		aP = bm
		goto l
	}
	hY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hY
	c9 = 1
	aT = m.Env.PyTuple_Pack(m, c9, b)
	a = m.M
	if aT == 0 {
		goto bf
	}
	da = m.G1
	db = Fn10778(m, 0, da+929536, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[254]))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dc {
		de = db
		goto bg
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dd
	if dd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bh:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[254])))
	de = h0
bg:
	if de != 0 {
		goto F
	}
bf:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto F
	}
	c = bm
	d = c9
	e = 1
	goto a
a7:
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(hH+1057124+bj+144))) = bl
	cS = bJ + cO
	cT = bK + 1
	if cT != 107 {
		bj = bj + 4
		bJ = cS
		bK = cT
		goto a6
	}
	goto bb
j:
	ck = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g4 <= 1073741823 {
		goto bi
	}
	c = 0
	d = ck
	e = 0
	goto a
be:
	if aS == 9 {
		bP = 86400
		goto E
	}
	hW = int32(*(*int16)(unsafe.Add(a, uint32(bO))))
	bP = hW
	goto E
l:
	g3 = 1
	c = aP
	d = g3
	e = g3
	goto a
F:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		aP = bm
		goto l
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[255])))
	if h4 == 0 {
		goto bj
	}
	bQ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[238])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[256])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[257])))
	h8 = m.Env.PyObject_SetAttr(m, h5, h6, h7)
	a = m.M
	if h8 < 0 {
		goto G
	}
bj:
	bR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bR == 0 {
		aP = bm
		goto l
	}
	h9 = m.G1
	ia = m.Env.PyDict_GetItemString(m, bR, h9+61005)
	a = m.M
	if ia != 0 {
		goto bk
	}
	df = 0
	dg = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[238])))
	ic = m.Env.PyDict_SetItemString(m, bR, dg+61005, ib)
	a = m.M
	if ic < df {
		aP = df
		goto l
	}
bk:
	N = m.G1
	bS = m.G16
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[258]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[259]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[260]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[261]))) = N + 1057692
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[262]))) = N + 1057604
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263]))) = N + 1057528
	dh = 0
	id = Fn10779(m)
	a = m.M
	if id < dh {
		aP = dh
		goto l
	}
	di = 0
	ie = Fn10780(m)
	a = m.M
	if ie < di {
		aP = di
		goto l
	}
	dj = 0
	O = 1
	ig = Fn10781(m)
	a = m.M
	if dj <= ig {
		goto bl
	}
	c = dj
	d = 1
	e = O
	goto a
d:
	c = 0
	d = n
	e = 1
	goto a
G:
	n = 1
	goto d
bl:
	bT = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[264])))
	aq = Fn10782(m, ii, bT, bT)
	a = m.M
	if aq == 0 {
		c = bT
		d = 17
		e = O
		goto a
	}
	dk = 0
	dl = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[239])))
	ik = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[264])))
	il = m.Env.PyDict_SetItem(m, ij, ik, aq)
	a = m.M
	if dk <= il {
		goto bm
	}
	f = 17
	g = aq
	h = dk
b:
	u = 0
	v = f
	p = g
	w = h
e:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto H
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if u == 0 {
		bc = v
		bd = w
		goto p
	}
	i = u
	j = v
	k = w
c:
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		bc = j
		bd = k
		goto p
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		bc = j
		bd = k
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bc = j
	bd = k
p:
	if bd != 0 {
		A = bc
		x = bd
		B = 0
		goto f
	}
	c = 0
	d = bc
	e = O
	goto a
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g1 {
		c = Q
		d = R
		e = O
		goto a
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g2
	if g2 != 0 {
		c = Q
		d = R
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = Q
	d = R
	e = O
	goto a
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gZ {
		goto I
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g0
	if g0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	cj = 0
	if B == cj {
		c = cj
		d = A
		e = O
		goto a
	}
	Q = cj
	R = A
	S = B
	goto k
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	bn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = im
	do = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	in = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = in
	m3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = m3
	l = Fn10782(m, do, b+64, 5)
	a = m.M
	if l == 0 {
		c = 0
		d = 18
		e = O
		goto a
	}
	aU = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[269])))
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[268])))
	dr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[267])))
	ds = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[266])))
	I = 18
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[265])))
	ar = Fn10783(m, l, dt)
	a = m.M
	if ar == 0 {
		K = I
		L = l
		goto g
	}
	du = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[239])))
	iq = m.Env.PyDict_SetItem(m, ip, dt, ar)
	a = m.M
	if iq < du {
		u = ar
		v = I
		p = l
		w = du
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	as = Fn10783(m, l, ds)
	a = m.M
	if as == 0 {
		K = I
		L = l
		goto g
	}
	dx = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[239])))
	it = m.Env.PyDict_SetItem(m, is, ds, as)
	a = m.M
	if it < dx {
		u = as
		v = I
		p = l
		w = dx
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	at = Fn10783(m, l, dr)
	a = m.M
	if at == 0 {
		K = I
		L = l
		goto g
	}
	dA = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[239])))
	iw = m.Env.PyDict_SetItem(m, iv, dr, at)
	a = m.M
	if iw < dA {
		u = at
		v = I
		p = l
		w = dA
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto M
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	au = Fn10783(m, l, dq)
	a = m.M
	if au == 0 {
		K = I
		L = l
		goto g
	}
	dD = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[239])))
	iz = m.Env.PyDict_SetItem(m, iy, dq, au)
	a = m.M
	if iz < dD {
		u = au
		v = I
		p = l
		w = dD
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
N:
	av = Fn10783(m, l, dp)
	a = m.M
	if av == 0 {
		K = I
		L = l
		goto g
	}
	dG = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[239])))
	iC = m.Env.PyDict_SetItem(m, iB, dp, av)
	a = m.M
	if iC < dG {
		u = av
		v = I
		p = l
		w = dG
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto O
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bo = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	m4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m4
	iF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[273])))
	o = Fn10782(m, iF, b+64, 4)
	a = m.M
	if o != 0 {
		goto bn
	}
	c = 0
	d = 19
	e = O
	goto a
g:
	f = K
	g = L
	h = 0
	goto b
bn:
	bp = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[274])))
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[272])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[271])))
	U = 19
	dO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[270])))
	aw = Fn10783(m, o, dO)
	a = m.M
	if aw == 0 {
		K = U
		L = o
		goto g
	}
	dP = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[239])))
	iI = m.Env.PyDict_SetItem(m, iH, dO, aw)
	a = m.M
	if iI < dP {
		u = aw
		v = U
		p = o
		w = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	ax = Fn10783(m, o, dN)
	a = m.M
	if ax == 0 {
		K = U
		L = o
		goto g
	}
	dS = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[239])))
	iL = m.Env.PyDict_SetItem(m, iK, dN, ax)
	a = m.M
	if iL < dS {
		u = ax
		v = U
		p = o
		w = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	ay = Fn10783(m, o, dM)
	a = m.M
	if ay == 0 {
		K = U
		L = o
		goto g
	}
	dV = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[239])))
	iO = m.Env.PyDict_SetItem(m, iN, dM, ay)
	a = m.M
	if iO < dV {
		u = ay
		v = U
		p = o
		w = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	az = Fn10783(m, o, dL)
	a = m.M
	if az == 0 {
		K = U
		L = o
		goto g
	}
	dY = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[239])))
	iR = m.Env.PyDict_SetItem(m, iQ, dL, az)
	a = m.M
	if iR < dY {
		u = az
		v = U
		p = o
		w = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	d3 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[276])))
	aj = Fn10782(m, iT, b+64, 1)
	a = m.M
	if aj == 0 {
		n = 21
		goto d
	}
	d4 = 21
	iU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[275])))
	aA = Fn10783(m, aj, d5)
	a = m.M
	if aA == 0 {
		K = d4
		L = aj
		goto g
	}
	d6 = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[239])))
	iX = m.Env.PyDict_SetItem(m, iW, d5, aA)
	a = m.M
	if iX < d6 {
		u = aA
		v = d4
		p = aj
		w = d6
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	eb = 0
	bU = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[239])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[277])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[278])))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if !(eb <= i1) {
		c = eb
		d = 23
		e = 1
		goto a
	}
	bV = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[239])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[279])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[280])))
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if !(bV <= i5) {
		c = bV
		d = 24
		e = 1
		goto a
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[264])))
	V = Fn10784(m, i7)
	a = m.M
	if V == 0 {
		c = bV
		d = 30
		e = 1
		goto a
	}
	i8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[281])))
	i9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ed == 0 {
		goto bo
	}
	ja = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, V, ec)
	a = m.M
	P = ja
bp:
	if P != 0 {
		goto bq
	}
	gT = V
	gU = 0
br:
	A = 30
	x = gT
	B = gU
	goto f
bo:
	jb = m.Env.PyObject_GetAttr(m, V, ec)
	a = m.M
	P = jb
	goto bp
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	eg = 30
	bX = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[277])))
	y = Fn10784(m, jd)
	a = m.M
	if y == bX {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G27
	if bY != je {
		goto bs
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eh + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[282])))
	aV = Fn10785(m, b+60, jr)
	a = m.M
	if aV == 0 {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto Z
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = el
	if el != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aB = Fn10786(m, P, b+68, -2147483647)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto aa
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo
	if eo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto ab
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if aB != 0 {
		goto bv
	}
	n = 30
	goto d
bs:
	jf = m.G26
	if bY != jf {
		goto bw
	}
	jg = m.G26
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+44))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bq = ji
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		gT = y
		gU = P
		goto br
	}
	goto bu
bw:
	jj = m.G10
	if bY == jj {
		jk = m.G10
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		bq = jm
		goto ac
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[244])))
	jp = m.Env.PyObject_Format(m, y, jo)
	a = m.M
	bq = jp
	goto ac
bv:
	er = 0
	es = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[239])))
	jt = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[283])))
	ju = m.Env.PyDict_SetItem(m, js, jt, aB)
	a = m.M
	if !(er <= ju) {
		f = 30
		g = aB
		h = er
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[264])))
	W = Fn10784(m, jw)
	a = m.M
	if W == 0 {
		goto ae
	}
	jx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[281])))
	jy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if ew == 0 {
		goto bx
	}
	jz = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, W, ev)
	a = m.M
	ak = jz
by:
	if ak != 0 {
		goto bz
	}
	A = 31
	x = W
	B = 0
	goto f
ae:
	n = 31
	goto d
bx:
	jA = m.Env.PyObject_GetAttr(m, W, ev)
	a = m.M
	ak = jA
	goto by
bz:
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[279])))
	aW = Fn10784(m, jC)
	a = m.M
	if aW == 0 {
		i = ak
		j = 31
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aC = Fn10786(m, ak, b+68, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eB {
		goto ah
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	if aC == 0 {
		goto ae
	}
	eD = 0
	eE = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[239])))
	jE = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[284])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, aC)
	a = m.M
	if !(eD <= jF) {
		f = 31
		g = aC
		h = eD
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eF {
		goto ai
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eG
	if eG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[264])))
	X = Fn10784(m, jH)
	a = m.M
	if X == 0 {
		goto aj
	}
	jI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[281])))
	jJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eI == 0 {
		goto bA
	}
	jK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	C = jK
bB:
	if C != 0 {
		goto bC
	}
	A = 32
	x = X
	B = 0
	goto f
aj:
	n = 32
	goto d
bA:
	jL = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	C = jL
	goto bB
bC:
	eJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eJ {
		goto ak
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eK
	if eK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	b0 = 32
	b1 = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[277])))
	z = Fn10784(m, jN)
	a = m.M
	if z == b1 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jO = m.G27
	if b2 != jO {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eL + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
bF:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto al
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[279])))
	r = Fn10784(m, j1)
	a = m.M
	if r == 0 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j2 = m.G27
	if b3 != j2 {
		goto bG
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if eO <= 1073741823 {
		goto bH
	}
	J = r
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kg
	eR = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eT = 25
	eU = 31
	eV = 2
	eW = 7
	aX = Fn10787(m, b+48, kh+ki+4, eS<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eS)>>(uint(eV)%32))&eW|(eR<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eR)>>(uint(eV)%32))&eW))
	a = m.M
	if aX == 0 {
		Q = J
		R = b0
		S = C
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto an
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aD = Fn10786(m, C, b+68, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e1 {
		goto ao
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2
	if e2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ao:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto ap
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if aD == 0 {
		goto aj
	}
	e5 = 0
	e6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[239])))
	kk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[286])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if e5 <= kl {
		goto bI
	}
	f = 32
	g = aD
	h = e5
	goto b
bD:
	jP = m.G26
	if b2 != jP {
		goto bJ
	}
	jQ = m.G26
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+44))
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	br = jS
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br != 0 {
		goto bF
	}
	A = 32
	x = z
	B = C
	goto f
bJ:
	jT = m.G10
	if b2 == jT {
		jU = m.G10
		jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
		jW = m.T0[jV].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		br = jW
		goto aq
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[244])))
	jZ = m.Env.PyObject_Format(m, z, jY)
	a = m.M
	br = jZ
	goto aq
ar:
	if 1073741823 < b4 {
		J = bt
		goto q
	}
	eQ = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		J = bt
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = bt
	goto q
bG:
	j3 = m.G26
	if b3 != j3 {
		goto bK
	}
	j4 = m.G26
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+44))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bs = j6
as:
	if bs != 0 {
		goto bL
	}
	A = 32
	x = r
	B = C
	goto f
bH:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eP
	bt = r
	b4 = eP
	goto ar
bK:
	j7 = m.G10
	if b3 == j7 {
		j8 = m.G10
		j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
		ka = m.T0[j9].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bs = ka
		goto as
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[244])))
	kd = m.Env.PyObject_Format(m, r, kc)
	a = m.M
	bs = kd
	goto as
bL:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = bs
	b4 = ke
	goto ar
bI:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[264])))
	Y = Fn10784(m, kn)
	a = m.M
	if Y == 0 {
		n = 34
		goto d
	}
	ko = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[281])))
	kp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fa == 0 {
		goto bM
	}
	kq = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, Y, e9)
	a = m.M
	aE = kq
bN:
	if aE != 0 {
		goto bO
	}
	A = 34
	x = Y
	B = 0
	goto f
bM:
	kr = m.Env.PyObject_GetAttr(m, Y, e9)
	a = m.M
	aE = kr
	goto bN
bO:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto au
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt
	aF = Fn10786(m, aE, b+68, -2147483647)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fe {
		goto av
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff
	if ff != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if aF == 0 {
		c = fd
		d = 34
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[239])))
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[288])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, aF)
	a = m.M
	if !(fg <= kw) {
		f = 34
		g = aF
		h = fg
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[264])))
	Z = Fn10784(m, ky)
	a = m.M
	if Z == 0 {
		n = 45
		goto d
	}
	kz = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[281])))
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fl == 0 {
		goto bP
	}
	kB = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Z, fk)
	a = m.M
	aG = kB
bQ:
	if aG != 0 {
		goto bR
	}
	Q = 0
	R = 45
	S = Z
	goto k
bP:
	kC = m.Env.PyObject_GetAttr(m, Z, fk)
	a = m.M
	aG = kC
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto ax
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kE
	aH = Fn10786(m, aG, b+68, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fp {
		goto ay
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	if aH == 0 {
		c = fo
		d = 45
		e = 1
		goto a
	}
	fr = 0
	fs = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[239])))
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[290])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fr <= kH) {
		f = 45
		g = aH
		h = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[266])))
	aI = Fn10784(m, kJ)
	a = m.M
	if aI == 0 {
		n = 57
		goto d
	}
	fv = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[291])))
	aJ = Fn10788(m, aI, kL, fv)
	a = m.M
	if aJ == 0 {
		f = 57
		g = aI
		h = fv
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aA:
	fy = 0
	fz = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[239])))
	kN = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[292])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aJ)
	a = m.M
	if !(fy <= kO) {
		A = 57
		x = aJ
		B = fy
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fA {
		goto aB
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fB
	if fB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	kP = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[252])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kR = m.G26
	if kQ != kR {
		goto bS
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		al = aK
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC + 1
	al = aK
aC:
	fE = 0
	fF = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[239])))
	kT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[293])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, al)
	a = m.M
	if fE <= kU {
		goto bT
	}
	A = 60
	x = al
	B = fE
	goto f
bS:
	fD = m.Env.PyNumber_Long(m, aK)
	a = m.M
	if fD != 0 {
		al = fD
		goto aC
	}
	n = 60
	goto d
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fG {
		goto aD
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fH
	if fH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	kV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[253])))
	kW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kX = m.G26
	if kW != kX {
		goto bU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fI {
		am = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fI + 1
	am = aL
aE:
	fK = 0
	fL = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[239])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[294])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, am)
	a = m.M
	if fK <= k0 {
		goto bV
	}
	A = 62
	x = am
	B = fK
	goto f
bU:
	fJ = m.Env.PyNumber_Long(m, aL)
	a = m.M
	if fJ != 0 {
		am = fJ
		goto aE
	}
	n = 62
	goto d
bV:
	fM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[274])))
	an = Fn10784(m, k2)
	a = m.M
	if an == 0 {
		n = 63
		goto d
	}
	fO = m.G1
	m5 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m6
	aM = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if aM == 0 {
		A = 63
		x = an
		B = 0
		goto f
	}
	aN = Fn10789(m, an, aM)
	a = m.M
	if aN == 0 {
		u = 0
		v = 63
		p = aM
		w = an
		goto e
	}
	fP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	fT = 0
	fU = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[239])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[297])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, aN)
	a = m.M
	if !(fT <= k5) {
		i = aN
		j = 63
		k = fT
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		goto aI
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		n = 66
		goto d
	}
	fX = 0
	bu = 66
	fY = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[298])))
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[297])))
	k8 = m.Env.PyDict_SetItem(m, s, k6, k7)
	a = m.M
	if k8 < fX {
		i = s
		j = bu
		k = fX
		goto c
	}
	fZ = 0
	f0 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[299])))
	la = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[300])))
	lb = m.Env.PyDict_SetItem(m, s, k9, la)
	a = m.M
	if lb < fZ {
		i = s
		j = bu
		k = fZ
		goto c
	}
	b7 = 0
	f1 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[301])))
	ld = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[302])))
	le = m.Env.PyDict_SetItem(m, s, lc, ld)
	a = m.M
	if le < b7 {
		i = s
		j = bu
		k = b7
		goto c
	}
	aY = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[303])))
	lg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[304])))
	lh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[239])))
	li = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[305])))
	aa = Fn10790(m, aY+929424, lf, lg, lh, li)
	a = m.M
	if aa == 0 {
		i = s
		j = bu
		k = b7
		goto c
	}
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	f2 = 0
	f3 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[239])))
	ll = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[303])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aa)
	a = m.M
	if !(f2 <= lm) {
		f = 66
		g = aa
		h = f2
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		n = 77
		goto d
	}
	f6 = 0
	b8 = 77
	f7 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[306])))
	lo = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[307])))
	lp = m.Env.PyDict_SetItem(m, D, ln, lo)
	a = m.M
	if lp < f6 {
		f = b8
		g = D
		h = f6
		goto b
	}
	b9 = 0
	f8 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[301])))
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[266])))
	ls = m.Env.PyDict_SetItem(m, D, lq, lr)
	a = m.M
	if ls < b9 {
		f = b8
		g = D
		h = b9
		goto b
	}
	a0 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[308])))
	lu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[304])))
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[239])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[309])))
	ab = Fn10790(m, a0+929440, lt, lu, lv, lw)
	a = m.M
	if ab == 0 {
		f = b8
		g = D
		h = b9
		goto b
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = D
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1 + 1
	if a1 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	f9 = 0
	ga = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[239])))
	lz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[308])))
	lA = m.Env.PyDict_SetItem(m, ly, lz, ab)
	a = m.M
	if !(f9 <= lA) {
		i = ab
		j = 77
		k = f9
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		goto aK
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		n = 89
		goto d
	}
	gd = 0
	bv = 89
	ge = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[298])))
	lC = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[310])))
	lD = m.Env.PyDict_SetItem(m, t, lB, lC)
	a = m.M
	if lD < gd {
		i = t
		j = bv
		k = gd
		goto c
	}
	gf = 0
	gg = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[311])))
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[312])))
	lG = m.Env.PyDict_SetItem(m, t, lE, lF)
	a = m.M
	if lG < gf {
		i = t
		j = bv
		k = gf
		goto c
	}
	ca = 0
	gh = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[301])))
	lI = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[313])))
	lJ = m.Env.PyDict_SetItem(m, t, lH, lI)
	a = m.M
	if lJ < ca {
		i = t
		j = bv
		k = ca
		goto c
	}
	a2 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[314])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[304])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[239])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[315])))
	ac = Fn10790(m, a2+929456, lK, lL, lM, lN)
	a = m.M
	if ac == 0 {
		i = t
		j = bv
		k = ca
		goto c
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = t
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	if a3 == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	gi = 0
	gj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[239])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[314])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, ac)
	a = m.M
	if !(gi <= lR) {
		f = 89
		g = ac
		h = gi
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		n = 105
		goto d
	}
	gm = 0
	cb = 105
	gn = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[298])))
	lT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[316])))
	lU = m.Env.PyDict_SetItem(m, E, lS, lT)
	a = m.M
	if lU < gm {
		f = cb
		g = E
		h = gm
		goto b
	}
	cc = 0
	gp = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[301])))
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[265])))
	lX = m.Env.PyDict_SetItem(m, E, lV, lW)
	a = m.M
	if lX < cc {
		f = cb
		g = E
		h = cc
		goto b
	}
	a4 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[317])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[304])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[239])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[318])))
	ad = Fn10790(m, a4+929472, lY, lZ, l1, l2)
	a = m.M
	if ad == 0 {
		f = cb
		g = E
		h = cc
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
	if a5 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	gq = 0
	gr = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[239])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[317])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ad)
	a = m.M
	if !(gq <= l6) {
		i = ad
		j = 105
		k = gq
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aM
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		n = 137
		goto d
	}
	gu = 0
	cd = 137
	gv = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[298])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[319])))
	l9 = m.Env.PyDict_SetItem(m, F, l7, l8)
	a = m.M
	if l9 < gu {
		i = F
		j = cd
		k = gu
		goto c
	}
	ce = 0
	gw = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[301])))
	mb = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[267])))
	mc = m.Env.PyDict_SetItem(m, F, ma, mb)
	a = m.M
	if mc < ce {
		i = F
		j = cd
		k = ce
		goto c
	}
	a6 = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[320])))
	me = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[304])))
	mf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[239])))
	mg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[321])))
	ae = Fn10790(m, a6+929488, md, me, mf, mg)
	a = m.M
	if ae == 0 {
		i = F
		j = cd
		k = ce
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = F
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	if a7 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	gx = 0
	gy = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[239])))
	mj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[320])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ae)
	a = m.M
	if !(gx <= mk) {
		f = 137
		g = ae
		h = gx
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		n = 175
		goto d
	}
	gB = 0
	cf = 175
	gC = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[298])))
	mm = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[322])))
	mn = m.Env.PyDict_SetItem(m, G, ml, mm)
	a = m.M
	if mn < gB {
		f = cf
		g = G
		h = gB
		goto b
	}
	cg = 0
	gD = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[301])))
	mp = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[266])))
	mq = m.Env.PyDict_SetItem(m, G, mo, mp)
	a = m.M
	if mq < cg {
		f = cf
		g = G
		h = cg
		goto b
	}
	a8 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[323])))
	ms = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[304])))
	mt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[239])))
	mu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[324])))
	af = Fn10790(m, a8+929504, mr, ms, mt, mu)
	a = m.M
	if af == 0 {
		f = cf
		g = G
		h = cg
		goto b
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	if a9 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	gE = 0
	gF = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[239])))
	mx = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[323])))
	my = m.Env.PyDict_SetItem(m, mw, mx, af)
	a = m.M
	if !(gE <= my) {
		i = af
		j = 175
		k = gE
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		n = 213
		goto d
	}
	gI = 0
	ch = 213
	gJ = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[298])))
	mA = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[297])))
	mB = m.Env.PyDict_SetItem(m, H, mz, mA)
	a = m.M
	if mB < gI {
		i = H
		j = ch
		k = gI
		goto c
	}
	ci = 0
	gK = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[301])))
	mD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[268])))
	mE = m.Env.PyDict_SetItem(m, H, mC, mD)
	a = m.M
	if mE < ci {
		i = H
		j = ch
		k = ci
		goto c
	}
	ba = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[325])))
	mG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[304])))
	mH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[239])))
	mI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[326])))
	ag = Fn10790(m, ba+929520, mF, mG, mH, mI)
	a = m.M
	if ag == 0 {
		i = H
		j = ch
		k = ci
		goto c
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = H
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
	if bb == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	gL = 0
	gM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[239])))
	mL = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[325])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, ag)
	a = m.M
	if !(gL <= mM) {
		f = 213
		g = ag
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto aP
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		goto G
	}
	gP = 0
	gQ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[239])))
	mO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[327])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aO)
	a = m.M
	if !(gP <= mP) {
		f = 1
		g = aO
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gR {
		goto h
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gS
	if gS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto h
bi:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g5
	g6 = 0
	if g5 == g6 {
		ha = ck
		goto C
	}
	c = g6
	d = ck
	e = 0
	goto a
ba:
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g8
	g9 = 0
	if g8 == g9 {
		ha = cl
		goto C
	}
	c = g9
	d = cl
	e = 0
	goto a
aU:
	mX = m.Env.PyErr_Occurred(m)
	a = m.M
	if mX != 0 {
		goto h
	}
	mY = m.G1
	mZ = m.G3
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m.Env.PyErr_SetString(m, m0, mY+61000)
	a = m.M
	goto h
aW:
	hl = 0
	goto aX
}
