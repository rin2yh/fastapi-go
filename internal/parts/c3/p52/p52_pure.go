//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p51"
	"unsafe"
)

func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn319(m, a+12, l0, l1, l2)
	return b
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, iF, b, iG, b2, b3, da, b4, iH, iI, ab, bp, iJ, iK, iL, bq int32
	var db, f, aE, dc, dd, iM, b5, iN, aF, de, iO, br, iP, iQ, iR, df int32
	var dg, dh, di, iS, iT, iU, dj, bs, iV, b6, aG, dk, iW, iX, dl, dm int32
	var iY, b7, iZ, aH, dn, do, i0, i1, i2, dp, b8, R, i3, i4, bt, bu int32
	var dq, dr, ds, dt, aI, aj, du, dv, b9, aJ, dw, dx, dy, dz, dA, dB int32
	var dC, aK, ca, dD, y, dE, i5, cb, i6, aL, dF, dG, i7, i8, i9, dH int32
	var cc, A, ja, cd, dI, jb, aM, ce, dJ, cf, dK, dL, dM, dN, aN, dO int32
	var cg, ch, ci, jc, jd, cj, dP, je, jf, jg, jh, ck, dQ, ji, jj, aO int32
	var dR, bv, aP, dS, dT, dU, dV, ak, dW, jk, jl, S, bw, jm, dX, jn int32
	var dY, jo, jp, I, dZ, d0, jq, jr, bx, cl, d1, d2, d3, d4, aQ, d5 int32
	var d6, d7, cm, js, jt, d8, d9, aR, by, ea, eb, ec, ju, cn, jv, aS int32
	var ed, ee, jw, jx, jy, ef, co, ac, jz, eg, jA, eh, jB, jC, D, ei int32
	var ej, ek, jD, jE, bz, cp, el, em, en, eo, ep, al, aT, eq, er, d int32
	var es, et, eu, ev, ew, jF, ex, jG, jH, jI, jJ, jK, ey, ez, jL, eA int32
	var jM, eB, aU, jN, jO, n, eC, eD, eE, jP, T, eF, jQ, jR, eG, eH int32
	var aV, eI, jS, eJ, cq, eK, eL, aW, jT, jU, jV, jW, jX, cr, jY, eM int32
	var eN, jZ, j0, j1, j2, aX, eO, cs, eP, eQ, eR, ct, aY, aZ, eS, z int32
	var j3, eT, eU, cu, j4, cv, am, a0, eV, eW, eX, bA, j5, j6, a1, eY int32
	var j7, j8, j9, bB, eZ, e0, e1, e2, e3, ka, kb, kc, kd, e4, e5, e6 int32
	var e7, e8, e9, a2, a3, a4, ke, fa, kf, fb, kg, fc, fd, g, c, fe int32
	var cw, kh, ki, ff, fg, fh, kj, e, ad, kk, cx, ae, kl, fi, cy, fj int32
	var cz, fk, km, an, J, K, fl, kn, cA, ko, a5, fm, fn, kp, kq, kr int32
	var fo, cB, fp, af, ks, fq, kt, fr, ku, kv, E, fs, ft, kw, kx, bC int32
	var cC, fu, fv, fw, fx, ag, a6, fy, fz, ky, kz, U, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, i, fK, fL, fM, fN, fO, fP, fQ, a7, kA int32
	var kB, kC, kD, fR, kE, fS, kF, kG, F, fT, fU, fV, kH, kI, kJ, bD int32
	var kK, kL, kM, kN, kO, kP, kQ, fW, fX, fY, fZ, kR, kS, cD, G, f0 int32
	var f1, f2, cE, kT, f3, a8, kU, B, f4, f5, f6, f7, cF, kV, f8, a9 int32
	var kW, C, f9, ga, gb, kX, kY, kZ, k0, k1, gc, gd, k2, k3, k4, k5 int32
	var k6, ge, gf, gg, k7, k8, ah, gh, cG, gi, gj, gk, cH, k9, la, lb int32
	var lc, gl, gm, gn, gp, gq, gr, cI, bE, bF, cJ, gs, ba, cK, cL, cM int32
	var gt, gu, ld, gv, le, gw, lf, lg, H, bb, ao, gx, gy, bc, bG, gz int32
	var gA, bH, gB, gC, cN, gD, gE, gF, cO, cP, cQ, cR, gG, ai, bI, gH int32
	var gI, V, gJ, bJ, gK, gL, gM, bK, gN, gO, gP, gQ, gR, W, cS, gS int32
	var ap, gT, aq, gU, L, h, gV, lh, cT, li, bd, gW, gX, lj, lk, ll int32
	var gY, N, lm, gZ, ln, g0, lo, lp, j, g1, g2, lq, lr, ls, lt, g3 int32
	var lu, g4, cU, g5, cV, cW, g6, g7, cX, g8, lv, be, g9, cY, cZ, ha int32
	var lw, hb, c0, ar, lx, ly, lz, bL, c1, hc, c2, hd, lA, he, c3, hf int32
	var lB, hg, bf, c4, lC, bM, hh, hi, lD, lE, bN, hj, hk, hl, hm, hn int32
	var ho, bO, hp, as, hq, hr, lF, c5, lG, bg, hs, ht, lH, lI, lJ, hu int32
	var O, lK, hv, lL, hw, lM, lN, at, hx, hy, bh, hz, hA, P, bi, bP int32
	var hB, hC, hD, Q, hE, lO, hF, hG, hH, c6, hI, bj, hJ, c7, hK, bk int32
	var bl, hL, hM, hN, hO, bQ, hP, hQ, hR, hS, hT, hU, au, bR, bS, lP int32
	var lQ, bT, hV, hW, hX, hY, hZ, h0, bU, bV, bW, h1, bX, h2, h3, h4 int32
	var h5, h6, h7, h8, c8, X, Y, Z, aa, bm, k, l, h9, ia, ib, av int32
	var p, q, r, s, t, u, v, o, w, x, bY, ic, id, bZ, ie, ig int32
	var b0, ih, ii, ij, ik, il, bn, aw, ax, ay, az, aA, aB, aC, aD, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, b1 int32
	var iC, iD, iE, bo int32
	var lR int64
	_, _, _, _, _, _, _, _, _ = iL, iR, jW, j1, kc, k1, k6, lE, lQ
	c9 = 0
	iF = m.G0
	b = iF - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	iG = m.G1
	lR = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lR
	if l3 == c9 {
		goto ag
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto d
	}
	if b2 == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 43768
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 104833
	iP = m.G12
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, br+104287, b+80)
	a = m.M
d:
	iE = m.G1
	Fn543(m, iE+43747, 711, iE+1637)
	a = m.M
	bo = 0
i:
	m.G0 = b + 176
	return bo
o:
	if aw == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	if aA == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	if az == 0 {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if aB == 0 {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < is {
		goto s
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = it
	if it != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	if ax == 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iu {
		goto t
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iv
	if iv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if ay == 0 {
		goto u
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iw {
		goto u
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ix
	if ix != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	if aD == 0 {
		goto v
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iy {
		goto v
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iz
	if iz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	iA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iA {
		goto ai
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iB
	if iB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ai:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b1 == 0 {
		bo = aC
		goto i
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iC {
		bo = aC
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iD
	if iD != 0 {
		bo = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bo = aC
	goto i
b:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bY == 0 {
		goto w
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ic {
		goto w
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = id
	if id != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bZ == 0 {
		goto x
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ie {
		goto x
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ig
	if ig != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 == 0 {
		goto y
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ih {
		goto y
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ii
	if ii != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	if o == 0 {
		goto z
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ij {
		goto z
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ik
	if ik != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	il = m.G1
	Fn543(m, il+43747, v, il+1637)
	a = m.M
	bn = p
	aw = q
	ax = r
	ay = s
	az = t
	aA = u
	aB = w
	aC = 0
	aD = x
	goto o
aj:
	av = 0
	p = f
	q = av
	r = h9
	s = av
	t = av
	u = av
	v = ia
	o = ib
	w = av
	x = av
	goto b
a:
	h9 = k
	ia = l
	ib = 0
	goto aj
j:
	aK = 722
	ca = 0
	dD = m.Env.PyObject_Size(m, f)
	a = m.M
	if dD == -1 {
		k = ca
		l = aK
		goto a
	}
	y = m.Env.PyLong_FromSsize_t(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = y
	if y == 0 {
		k = ca
		l = aK
		goto a
	}
	dE = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	cb = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[2])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cb, i6)
	a = m.M
	if aL == 0 {
		goto br
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dF + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aL
	A = aL
bt:
	ja = m.G5
	if y == ja {
		goto ak
	}
	cd = 0
	if y == A {
		aP = cd
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jb = m.G28
	if dI != jb {
		goto bu
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aM != ce {
		goto bv
	}
	aN = int32(uint32(aM) >> 3)
bw:
	if aN == 0 {
		aP = cd
		goto k
	}
	if aN == 1 {
		goto bx
	}
	dO = aN<<2 + 8
	cg = y + dO
	ch = aN
	ci = A + dO
by:
	jc = *(*int32)(unsafe.Add(a, uint32(cg)))
	jd = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = jc - jd
	if uint32(ch) < 2 {
		aO = cj
		goto al
	}
	dP = -4
	if cj == 0 {
		cg = cg + dP
		ch = ch + -1
		ci = ci + dP
		goto by
	}
	aO = cj
al:
	if aO == 0 {
		aP = cd
		goto k
	}
	if aM&2 != 0 {
		goto bz
	}
	dR = aO
bA:
	bv = dR
A:
	aP = base.B2i32(0 < bv)
k:
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	if aP == ak {
		goto bB
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[3])))
	S = Fn530(m, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	bw = 723
	if S == dW {
		k = ak
		l = bw
		goto a
	}
	jm = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if dY == 0 {
		goto bC
	}
	jo = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, S, dX)
	a = m.M
	I = jo
bD:
	if I == 0 {
		k = ak
		l = bw
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jr = m.G21
	if jq == jr {
		goto bE
	}
	aQ = I
	d5 = 0
	d6 = b + 140
	d7 = -2147483648
bF:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	js = Fn539(m, aQ, d6, d7, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn513(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR != 0 {
		goto bG
	}
	k = 0
	l = bw
	goto a
B:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b7, iZ)
	a = m.M
	if aH == dl {
		goto bH
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	R = aH
bJ:
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i4 = m.G21
	if i3 == i4 {
		goto bK
	}
	aI = R
	aj = 0
	du = b + 140
	dv = -2147483648
bL:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	aJ = Fn539(m, aI, du, dv, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aj == b9 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if aJ != 0 {
		goto bM
	}
	k = dy
	l = 720
	goto a
ar:
	if 1073741823 < b6 {
		goto as
	}
	dk = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iW = m.G5
	if aG == iW {
		goto B
	}
	goto j
bN:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto at
	}
	iS = m.G16
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, di, iT)
	a = m.M
	if iU != 0 {
		goto bO
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	k = dj
	l = 719
	goto a
bP:
	dh = de + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dh
	b6 = dh
	aG = aF
	goto ar
bQ:
	if ab == 0 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
D:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dc + 1
bR:
	dd = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[6])))
	iN = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iM, b5, iN)
	a = m.M
	if aF == 0 {
		goto bN
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	if de < 1073741824 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iO = m.G5
	if aF == iO {
		goto B
	}
	goto j
ag:
	if l2 != 1 {
		goto bq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < db {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = db + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	f = bq
	goto D
ah:
	b4 = 0
	iH = m.G1
	iI = Fn672(m, l3, l1+l2<<2, b+136, b4, b+132, l2, b2, iH+43768, b4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iI < b4 {
		goto bQ
	}
	if l2 != 0 {
		f = ab
		goto D
	}
	if ab != 0 {
		f = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp + 43768
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp + 104833
	iJ = m.G12
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bp+104287, b+112)
	a = m.M
	goto d
bp:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < da {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = da + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	goto ah
at:
	bs = Fn546(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	if bs != 0 {
		goto bU
	}
	k = 0
	l = 719
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bU:
	iV = *(*int32)(unsafe.Add(a, uint32(bs)))
	b6 = iV
	aG = bs
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	iX = m.G5
	if aG != iX {
		goto j
	}
	goto B
bH:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto au
	}
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, do, i1)
	a = m.M
	if i2 != 0 {
		goto bV
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	k = dp
	l = 720
	goto a
au:
	b8 = Fn546(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	if b8 != 0 {
		R = b8
		goto bJ
	}
	k = 0
	l = 720
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bK:
	bt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dq + 1
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dr {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dr + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	aI = bu
	aj = bt
	du = b + 136
	dv = 1
	goto bL
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto j
br:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dG, i8)
	a = m.M
	if i9 != 0 {
		goto bY
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	k = dH
	l = aK
	goto a
ax:
	cc = Fn546(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	if cc == 0 {
		k = ca
		l = aK
		goto a
	}
	A = cc
	goto bt
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bx:
	ji = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aO = ji - jj
	goto al
ay:
	dQ = 0
	if ck < dQ {
		k = dQ
		l = aK
		goto a
	}
	aP = ck
	goto k
ak:
	jg = m.Env.PyObject_RichCompare(m, y, A, int32(4))
	a = m.M
	jh = Fn694(m, jg)
	a = m.M
	ck = jh
	goto ay
bu:
	je = m.G29
	if dI != je {
		goto ak
	}
	jf = Fn755(m, y, A)
	a = m.M
	ck = jf
	goto ay
bv:
	dJ = 3
	cf = aM & dJ
	dK = ce & dJ
	if !(uint32(cf) <= uint32(dK)) {
		bv = -1
		goto A
	}
	if !(uint32(dK) <= uint32(cf)) {
		bv = 1
		goto A
	}
	dL = 3
	dM = int32(uint32(aM) >> (uint(dL) % 32))
	dN = (dM - int32(uint32(ce)>>(uint(dL)%32))) * (1 - cf)
	if dN != 0 {
		bv = dN
		goto A
	}
	aN = dM
	goto bw
bz:
	dR = 0 - aO
	goto bA
bB:
	ec = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	cn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[7])))
	jv = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ju, cn, jv)
	a = m.M
	if aS == 0 {
		goto bZ
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ed + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	ac = aS
b1:
	jz = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[8])))
	jA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eh == 0 {
		goto b2
	}
	jB = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, ac, eg)
	a = m.M
	D = jB
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	ei = 725
	if D == 0 {
		k = ak
		l = ei
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jE = m.G21
	if jD == jE {
		goto b4
	}
	ep = b + 140
	al = 0
	aT = D
	eq = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	er = 0
	d = Fn539(m, aT, ep, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	if al == er {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if d != 0 {
		goto b6
	}
	h9 = 0
	ia = ei
	ib = ew
	goto aj
bC:
	jp = m.Env.PyObject_GetAttr(m, S, dX)
	a = m.M
	I = jp
	goto bD
bE:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	cl = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d1 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d1 + 1
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < d2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = d2 + 1
b8:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto aB
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	aQ = cl
	d5 = bx
	d6 = b + 136
	d7 = 1
	goto bF
bG:
	by = 0
	Fn578(m, aR, by, by, by)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto aC
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eb
	if eb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	k = by
	l = bw
	goto a
bZ:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aD
	}
	jw = m.G16
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_GivenExceptionMatches(m, ee, jx)
	a = m.M
	if jy != 0 {
		goto b9
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ef
	k = ef
	l = 725
	goto a
aD:
	co = Fn546(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	if co != 0 {
		ac = co
		goto b1
	}
	k = ak
	l = 725
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b2:
	jC = m.Env.PyObject_GetAttr(m, ac, eg)
	a = m.M
	D = jC
	goto b3
b4:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	el = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < el {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = el + 1
ca:
	em = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < em {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = em + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	en = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	ep = b + 136
	al = cp
	aT = bz
	eq = 2
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jF = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < ex {
		goto cc
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = ex + 1
cc:
	jH = m.G9
	if d == jH {
		goto aF
	}
	jI = m.G10
	if d == jI {
		goto aF
	}
	jJ = m.G5
	if d != jJ {
		goto cd
	}
aF:
	jK = m.G9
	eA = base.B2i32(d == jK)
ce:
	jM = m.G5
	if eA == 0 {
		g = f
		c = jM
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
cg:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	n = m.Env.PyObject_VectorcallMethod(m, jO, b+136, int32(-2147483647), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto aG
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	jP = m.G5
	T = 728
	if n == eE {
		X = f
		Y = aU
		Z = jP
		aa = T
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jQ = m.G31
	if eF == jQ {
		goto ch
	}
	jR = m.G32
	if eF != jR {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eG != 2 {
		aW = eG
		goto aH
	}
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eI {
		eJ = eH
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eI + 1
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eJ = jS
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eK <= 1073741823 {
		eQ = eK
		eR = aV
		ct = cq
		goto aI
	}
	aY = aV
	aZ = cq
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if eS <= 1073741823 {
		goto ck
	}
	a2 = b + 164
	a3 = aY
	a4 = aZ
l:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	ke = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < fa {
		goto aK
	}
	kf = m.G5
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = fb
	if fb != 0 {
		goto aK
	}
	kg = m.G5
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto aL
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	if fd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	g = a4
	c = a3
cf:
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fe + 1
cl:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	ff = m.Env.PyObject_VectorcallMethod(m, ki, b+136, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		e = ff
		goto cm
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e = kj
cm:
	if e != 0 {
		goto co
	}
	X = g
	Y = cw
	Z = c
	aa = 729
c:
	bm = 0
	p = X
	q = d
	r = Y
	s = bm
	t = bm
	u = Z
	v = aa
	o = bm
	w = bm
	x = bm
	goto b
cd:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	jL = m.G5
	if ey <= ez {
		eA = ez
		goto ce
	}
	X = f
	Y = ey
	Z = jL
	aa = 727
	goto c
aM:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	a2 = e6
	a3 = e8
	a4 = e9
	goto l
ck:
	e4 = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	e5 = b + 164
	if e4 != 0 {
		a2 = e5
		a3 = aY
		a4 = aZ
		goto l
	}
	e6 = e5
	e7 = n
	e8 = aY
	e9 = aZ
	goto aM
ci:
	z = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	j3 = m.G5
	if z == 0 {
		X = f
		Y = aU
		Z = j3
		aa = T
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eT {
		goto aN
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aN:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	j4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(j4)+112))
	am = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am == cu {
		eV = cu
		goto cp
	}
	a0 = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a0 != 0 {
		goto cq
	}
	eV = 1
cp:
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	j5 = m.G5
	j6 = Fn690(m)
	a = m.M
	if j6 == bA {
		goto cr
	}
	a1 = 0
	p = f
	q = d
	r = bA
	s = a1
	t = a1
	u = j5
	v = T
	o = a1
	w = a1
	x = a1
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eQ + 1
	aY = eR
	aZ = ct
	goto aJ
cs:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	eO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eO {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO + 1
ct:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741824 <= eP {
		aY = aX
		aZ = cs
		goto aJ
	}
	eQ = eP
	eR = aX
	ct = cs
	goto aI
aH:
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jT = m.G1
	jU = m.G22
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+104371, b+32)
	a = m.M
	jX = m.G5
	X = f
	Y = aU
	Z = jX
	aa = T
	goto c
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eL == 2 {
		goto cs
	}
	aW = eL
	goto aH
cu:
	cr = 0
	jY = m.G5
	if aW < cr {
		X = f
		Y = cr
		Z = jY
		aa = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	eM = m.G1
	if aW == 1 {
		goto cv
	}
	eN = 21920
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	jZ = m.G22
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eM+45284, b+48)
	a = m.M
	j2 = m.G5
	X = f
	Y = cr
	Z = j2
	aa = T
	goto c
cv:
	eN = 104833
	goto cw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	e2 = m.G1
	if am != 0 {
		goto cx
	}
	e3 = 21920
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2 + e3
	ka = m.G22
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e2+45284, b+64)
	a = m.M
	kd = m.G5
	X = f
	Y = bA
	Z = kd
	aa = T
	goto c
cq:
	eY = 0
	j7 = m.T0[cv].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	j8 = Fn693(m, j7, 2)
	a = m.M
	j9 = m.G5
	if !(eY <= j8) {
		bB = 0
		p = f
		q = d
		r = eY
		s = bB
		t = bB
		u = j9
		v = T
		o = a0
		w = bB
		x = bB
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eZ <= 1073741823) {
		a2 = b + 172
		a3 = am
		a4 = a0
		goto l
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e0
	e1 = b + 172
	if e0 == 0 {
		e6 = e1
		e7 = z
		e8 = am
		e9 = a0
		goto aM
	}
	a2 = e1
	a3 = am
	a4 = a0
	goto l
cx:
	e3 = 104833
	goto cy
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = kk
cz:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto cA
	}
	kl = m.G5
	if ae != kl {
		goto cB
	}
cA:
	fi = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fi != 0 {
		cx = fi
		goto cz
	}
	cy = 0
	an = cy
	J = cy
	K = cy
cC:
	fl = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	cA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[6])))
	ko = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cA, ko)
	a = m.M
	if a5 == 0 {
		goto cD
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fm + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	af = a5
cF:
	ks = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[11])))
	kt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fr == 0 {
		goto cG
	}
	ku = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, af, fq)
	a = m.M
	E = ku
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	if E != 0 {
		goto cI
	}
	V = 0
m:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gJ
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
F:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gM
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bK == gM {
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gN {
		goto G
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gO
	if gO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
G:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	if V == gP {
		goto H
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gQ {
		goto H
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gR
	if gR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	W = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	if W != 0 {
		goto cJ
	}
	gS = 0
	L = gS
	h = gS
I:
	gV = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[6])))
	li = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cT, li)
	a = m.M
	if bd == 0 {
		goto cK
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gW {
		N = bd
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gW + 1
	N = bd
aP:
	lm = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[12])))
	ln = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if g0 == 0 {
		goto cL
	}
	lo = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, N, gZ)
	a = m.M
	j = lo
cM:
	if j != 0 {
		goto cN
	}
	bV = 732
	bW = N
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = an
	if bX == 0 {
		goto K
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h2 {
		goto K
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h3
	if h3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h4 {
		goto L
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h5
	if h5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	h6 = 0
	if J == h6 {
		goto M
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	c8 = 0
	p = g
	q = d
	r = h6
	s = c8
	t = e
	u = c
	v = bV
	o = bW
	w = c8
	x = c8
	goto b
cB:
	fj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj + 1
cO:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fk {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fk + 1
cP:
	km = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	an = ae
	J = km
	K = cz
	goto cC
n:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bI == 0 {
		V = ai
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gH {
		V = ai
		goto m
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gI
	if gI != 0 {
		V = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	V = ai
	goto m
cD:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aQ
	}
	kp = m.G16
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, fn, kq)
	a = m.M
	if kr != 0 {
		goto cQ
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fo
	ai = fo
	goto n
aQ:
	cB = Fn546(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	fp = 0
	if cB == fp {
		ai = fp
		goto n
	}
	af = cB
	goto cF
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cG:
	kv = m.Env.PyObject_GetAttr(m, af, fq)
	a = m.M
	E = kv
	goto cH
cI:
	fs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fs {
		goto aR
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ft
	if ft != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	kw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kx = m.G21
	if kw == kx {
		goto cR
	}
	ag = 0
	a6 = E
	fy = b + 140
	fz = -2147483647
cS:
	ky = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	kz = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	if U == 0 {
		ai = ag
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
cT:
	fB = m.Env.PyObject_Vectorcall(m, a6, fy, fz, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fB
	if ag == 0 {
		goto N
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fC {
		goto N
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD
	if fD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fH {
		goto aT
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fI
	if fI != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aT:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fJ
	if fB == fJ {
		ai = fG
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	if K == fK {
		goto O
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto O
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if an == 0 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fN {
		goto P
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fO
	if fO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if J == 0 {
		goto Q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto Q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	a7 = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[14])))
	kC = m.Env.PyObject_HasAttrWithError(m, i, kB)
	a = m.M
	switch kC + 1 {
	case 0:
		p = g
		q = d
		r = a7
		s = a7
		t = e
		u = c
		v = 735
		o = a7
		w = i
		x = a7
		goto b
	case 1:
		goto cU
	default:
	}
	kD = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[14])))
	kE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if fS == 0 {
		goto cV
	}
	kF = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	F = kF
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	if F != 0 {
		goto cX
	}
	gD = a7
	gE = e
	gF = 737
cY:
	cO = gD
	cP = gE
	cQ = gF
	cR = 0
aU:
	gG = 0
	p = g
	q = d
	r = cO
	s = gG
	t = cP
	u = c
	v = cQ
	o = cR
	w = i
	x = gG
	goto b
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fu {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fu + 1
cZ:
	fv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fv {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fv + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	ag = cC
	a6 = bC
	fy = b + 136
	fz = 2
	goto cS
aW:
	cN = 0
	p = g
	q = d
	r = gB
	s = cN
	t = F
	u = c
	v = gC
	o = cN
	w = i
	x = cN
	goto b
aX:
	if gt == 0 {
		goto c1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gu + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	ao = c
c3:
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	if bc != 0 {
		goto c4
	}
	bG = 0
	p = g
	q = d
	r = bG
	s = bG
	t = F
	u = ao
	v = 740
	o = bG
	w = i
	x = bG
	goto b
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
c5:
	fZ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	cD = 0
	G = m.Env.PyObject_VectorcallMethod(m, kS, b+136, int32(-2147483646), cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if G != 0 {
		goto c6
	}
	cO = 0
	cP = e
	cQ = 743
	cR = cD
	goto aU
cV:
	kG = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	F = kG
	goto cW
cX:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto a0
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[17])))
	if kI == fV {
		goto c7
	}
	kJ = m.G5
	if F == kJ {
		bD = 0
		kK = m.G40
		kL = *(*int32)(unsafe.Add(a, uint32(kK)))
		Fn578(m, kL, bD, bD, bD)
		a = m.M
		kM = m.G5
		gD = bD
		gE = kM
		gF = 738
		goto cY
	}
c7:
	kN = m.G9
	if c == kN {
		goto a1
	}
	kO = m.G10
	if c == kO {
		goto a1
	}
	kP = m.G5
	if c != kP {
		goto c8
	}
a1:
	kQ = m.G9
	gt = base.B2i32(c == kQ)
	goto aX
c8:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fW <= fX {
		gt = fX
		goto aX
	}
	gB = fW
	gC = 739
	goto aW
c6:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if cE == 0 {
		goto a2
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if kT == 0 {
		goto a2
	}
	f3 = m.G5
	a8 = m.Env.PySlice_New(m, f3, G, f3)
	a = m.M
	if a8 == 0 {
		goto a3
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	B = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, e, a8)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f4 {
		goto a4
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f5
	if f5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	if B == 0 {
		gd = cD
		goto a5
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if cF == f6 {
		goto a6
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if kV == 0 {
		goto a6
	}
	f8 = m.G5
	a9 = m.Env.PySlice_New(m, G, f8, f8)
	a = m.M
	if a9 == 0 {
		goto a7
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	C = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, e, a9)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f9 {
		goto a8
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ga
	if ga != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	gb = 745
	if C != 0 {
		goto c9
	}
	cL = gb
	cM = 0
a9:
	p = g
	q = d
	r = G
	s = B
	t = e
	u = c
	v = cL
	o = cM
	w = i
	x = 0
	goto b
c9:
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gf {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gf + 1
da:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gg
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	ah = m.Env.PyObject_VectorcallMethod(m, k8, b+136, int32(-2147483647), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if gh < 1073741824 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
R:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	if ah == cH {
		cL = gb
		cM = cH
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	k9 = m.G9
	if c == k9 {
		goto ba
	}
	la = m.G10
	if c == la {
		goto ba
	}
	lb = m.G5
	if c != lb {
		goto dc
	}
ba:
	lc = m.G9
	gn = base.B2i32(c == lc)
dd:
	if gn == 0 {
		goto de
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)))
	if gp < 1073741824 {
		gr = gp
		cI = c
		goto bb
	}
	bE = c
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	bF = 0
	cJ = Fn682(m, B, ah, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	gs = 747
	if cJ == bF {
		p = g
		q = d
		r = G
		s = B
		t = e
		u = c
		v = gs
		o = bF
		w = i
		x = ah
		goto b
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	if ba == 0 {
		p = g
		q = d
		r = G
		s = B
		t = e
		u = c
		v = gs
		o = bF
		w = i
		x = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = bE
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cK
	bn = g
	aw = d
	ax = G
	ay = B
	az = e
	aA = c
	aB = i
	aC = ba
	aD = ah
	goto o
a7:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	cL = 745
	cM = ge
	goto a9
a6:
	k2 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k2
	k3 = m.G1
	k4 = m.G12
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+61493, b+16)
	a = m.M
	goto a7
a5:
	cO = G
	cP = e
	cQ = 744
	cR = gd
	goto aU
a3:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc
	gd = gc
	goto a5
a2:
	kX = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kX
	kY = m.G1
	kZ = m.G12
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+61493, b)
	a = m.M
	goto a3
db:
	cG = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG == 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gj = cG
dg:
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto R
df:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi
	goto dg
dc:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gl <= gm {
		gn = gm
		goto dd
	}
	p = g
	q = d
	r = G
	s = B
	t = e
	u = c
	v = 747
	o = gl
	w = i
	x = ah
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(cI))) = gr + 1
	bE = cI
	goto bc
de:
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gq {
		bE = B
		goto bc
	}
	gr = gq
	cI = B
	goto bb
c1:
	ld = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[19])))
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if gw == 0 {
		goto dh
	}
	lf = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, i, gv)
	a = m.M
	H = lf
di:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H != 0 {
		goto dj
	}
	gB = 0
	gC = 739
	goto aW
dh:
	lg = m.Env.PyObject_GetAttr(m, i, gv)
	a = m.M
	H = lg
	goto di
dj:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb < 1073741824 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
S:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ao = H
	goto c3
dk:
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	if bb == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto S
c4:
	gz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gz {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gz + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = ao
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gA + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = F
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	bn = g
	aw = d
	ax = bH
	ay = bH
	az = F
	aA = ao
	aB = i
	aC = bc
	aD = bH
	goto o
cJ:
	ap = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	gT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gT + 1
dn:
	aq = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		L = 0
		h = ap
		goto I
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		L = aq
		h = ap
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gU + 1
	L = aq
	h = ap
	goto I
bd:
	bV = 732
	bW = 0
	goto J
cK:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto do
	}
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, gX, lk)
	a = m.M
	if ll == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gY = Fn546(m, cT)
	a = m.M
	if gY == 0 {
		goto bd
	}
	N = gY
	goto aP
cL:
	lp = m.Env.PyObject_GetAttr(m, N, gZ)
	a = m.M
	j = lp
	goto cM
cN:
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g1 {
		goto be
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g2
	if g2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
be:
	if h == j {
		bM = 1
		goto T
	}
	lq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto U
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ls&64 == 0 {
		goto U
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(lt)+84))
	if -1 < g3 {
		goto bf
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if lu&64 == 0 {
		goto bf
	}
	g4 = 1
	if h == j {
		be = g4
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cU == 0 {
		goto dp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 1 <= g5 {
		goto dq
	}
	g9 = 0
dr:
	bM = g9
T:
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto bg
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	if W == 0 {
		goto bh
	}
	lD = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if lD == L {
		goto bh
	}
	lE = m.Env.PyException_SetTraceback(m, W, L)
	a = m.M
bh:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = W
	if bN == 0 {
		goto V
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hj {
		goto V
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hk
	if hk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
V:
	if h == 0 {
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hl {
		goto W
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hm
	if hm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if L == 0 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto X
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	if bM != 0 {
		goto ds
	}
	bV = 731
	bW = bO
	goto J
U:
	lC = m.Env.PyErr_GivenExceptionMatches(m, h, j)
	a = m.M
	bM = lC
	goto T
bf:
	if g3&67108864 == 0 {
		goto U
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= cY {
		goto dt
	}
	c4 = 0
bi:
	bM = c4
	goto T
e:
	g9 = be
	goto dr
dp:
	cX = h
du:
	if cX == 0 {
		goto dv
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if g8 != j {
		cX = g8
		goto du
	}
	be = g4
	goto e
dq:
	cV = cU + 16
	cW = g5 + -1
dw:
	g6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	g7 = base.B2i32(g6 == j)
	if g6 == j {
		be = g7
		goto e
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dw
	}
	be = g7
	goto e
dv:
	lv = m.G18
	be = base.B2i32(j == lv)
	goto e
dt:
	cZ = j + 16
	ha = cY
dx:
	lw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if h == lw {
		goto dy
	}
	hb = ha + -1
	if hb != 0 {
		cZ = cZ + 4
		ha = hb
		goto dx
	}
	c0 = 0
dz:
	ar = *(*int32)(unsafe.Add(a, uint32(j+16+c0<<2)))
	lx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto f
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if lz&64 == 0 {
		goto f
	}
	bL = 1
	if h == ar {
		bf = bL
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if c1 == 0 {
		goto dA
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if hc < 1 {
		goto f
	}
	c2 = c1 + 16
	hd = hc
dB:
	lA = *(*int32)(unsafe.Add(a, uint32(c2)))
	if lA == ar {
		bf = bL
		goto g
	}
	he = hd + -1
	if he == 0 {
		goto f
	}
	c2 = c2 + 4
	hd = he
	goto dB
dy:
	c4 = 1
	goto bi
g:
	c4 = bf
	goto bi
dC:
	bf = 0
	goto g
f:
	hg = c0 + 1
	if hg != cY {
		c0 = hg
		goto dz
	}
	goto dC
dA:
	c3 = h
dD:
	if c3 == 0 {
		goto dE
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if hf != ar {
		c3 = hf
		goto dD
	}
	bf = bL
	goto g
dE:
	lB = m.G18
	if ar == lB {
		bf = bL
		goto g
	}
	goto f
ds:
	hp = m.G1
	Fn543(m, hp+43747, 731, hp+1637)
	a = m.M
	Fn700(m, ad, b+168, b+172, b+164)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hq {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hq + 1
dF:
	hr = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[3])))
	lG = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lF, c5, lG)
	a = m.M
	if bg == 0 {
		goto dG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		O = bg
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hs + 1
	O = bg
bj:
	lK = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[4])))
	lL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if hw == 0 {
		goto dH
	}
	lM = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, O, hv)
	a = m.M
	at = lM
dI:
	if at == 0 {
		P = O
		goto h
	}
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hx {
		goto bk
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hy
	if hy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	bh = 0
	Fn578(m, at, bh, bh, as)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hz {
		P = bh
		goto h
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hA
	if hA != 0 {
		P = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	P = bh
h:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	if P == bP {
		goto Y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hB {
		goto Y
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hC
	if hC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	hD = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	if Q == hE {
		goto dJ
	}
	lO = m.G5
	if Q != lO {
		goto dK
	}
dJ:
	hF = 0
	if Q == hF {
		goto Z
	}
	hG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hG {
		goto Z
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hH
	if hH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	hK = 0
	bk = hK
	bl = hK
	hL = hF
dL:
	Fn700(m, bi, b+160, b+156, b+152)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hM {
		goto bl
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hN
	if hN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hL
	if bQ == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	if bl == 0 {
		goto ab
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hR {
		goto ab
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hS
	if hS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ab:
	if bk == 0 {
		goto ac
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hT {
		goto ac
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU
	if hU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ac:
	au = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bS == 0 {
		goto bm
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if lP == au {
		goto bm
	}
	lQ = m.Env.PyException_SetTraceback(m, bS, au)
	a = m.M
bm:
	bT = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = bS
	if bT == 0 {
		goto ad
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hV {
		goto ad
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hW
	if hW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ad:
	if bR == 0 {
		goto ae
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		goto ae
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ae:
	if au == 0 {
		goto af
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = 733
	bW = bU
	goto J
dG:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto bn
	}
	lH = m.G16
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, ht, lI)
	a = m.M
	if lJ != 0 {
		goto dM
	}
	P = 0
	goto h
bn:
	hu = Fn546(m, c5)
	a = m.M
	if hu != 0 {
		O = hu
		goto bj
	}
	P = 0
	goto h
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
dH:
	lN = m.Env.PyObject_GetAttr(m, O, hv)
	a = m.M
	at = lN
	goto dI
dK:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hI {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = hI + 1
dN:
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bj != 0 {
		goto dO
	}
	c7 = 0
bo:
	bk = c7
	bl = c6
	hL = Q
	goto dL
dO:
	hJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hJ {
		c7 = bj
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hJ + 1
	c7 = bj
	goto bo
}
func Fn1094(m *base.Module, l0 int32) int32 {
	a := m.M
	var in, b, io, cP, ip, iq, ir, cQ, cR, bS, b5, cS, cT, cU, cV, cW int32
	var cX, b6, is, it, iu, iv, b7, cY, b8, cZ, iw, c0, b9, ix, c1, iy int32
	var c2, c3, c4, c5, c6, c7, c8, ca, y, bo, c9, da, cb, iz, iA, aQ int32
	var bT, ap, iB, iC, db, dc, iD, dd, de, cc, bp, iE, iF, cd, bU, ce int32
	var cf, bV, bW, cg, bX, ch, ci, iG, iH, df, dg, bY, iI, bZ, dh, di int32
	var iJ, dj, dk, iK, aq, dl, iL, dm, dn, iM, do, iN, dp, iO, dq, iP int32
	var dr, iQ, ds, dt, du, cj, dv, dw, iR, iS, iT, dx, iU, dy, iV, iW int32
	var dz, bq, dA, dB, dC, dD, iX, iY, dE, iZ, i0, i1, i2, ck, i3, i4 int32
	var i5, i6, cl, i7, i8, dF, i9, ja, U, cm, jb, jc, jd, je, br, jf int32
	var jg, aR, dG, jh, ji, jj, dH, dI, dJ, jk, dK, jl, ar, dL, jm, dM int32
	var aS, dN, jn, jo, jp, dO, dP, dQ, dR, dS, jq, b0, jr, as, dT, js int32
	var dU, aT, dV, jt, ju, jv, dW, dX, dY, dZ, aU, jw, jx, jy, jz, aV int32
	var bs, jA, jB, jC, cn, d0, aW, jD, jE, jF, d1, d2, d3, d4, d5, co int32
	var jG, jH, z, cp, d6, d7, aX, d8, aY, d9, jI, jJ, jK, ea, eb, aZ int32
	var ec, jL, jM, jN, ed, ee, a0, ef, jO, jP, jQ, eg, eh, ei, ej, ek int32
	var jR, el, jS, at, em, jT, en, a1, eo, jU, jV, jW, ep, eq, er, es int32
	var et, jX, b1, jY, au, eu, jZ, ev, a2, ew, j0, j1, j2, ex, ey, ez int32
	var eA, cq, j3, j4, j5, j6, j7, j8, v, N, V, j9, ka, A, kb, kc int32
	var av, kd, ke, a3, eB, a4, eC, eD, eE, eF, a5, eG, eH, kf, a6, eI int32
	var eJ, a7, eK, eL, eM, eN, kg, a8, eO, eP, a9, eQ, eR, eS, eT, cr int32
	var eU, kh, ki, kj, eV, eW, B, kk, kl, O, km, kn, ko, kp, eX, eY int32
	var eZ, e0, e1, e2, e3, kq, kr, aw, e4, ks, e5, ba, e6, kt, ku, kv int32
	var e7, e8, e9, fa, C, fb, cs, fc, kw, kx, ky, ct, fd, kz, kA, kB int32
	var bt, kC, kD, kE, kF, af, kG, bu, fe, ff, kH, kI, kJ, fg, fh, kK int32
	var kL, bb, cu, fi, kM, ax, fj, ay, fk, fl, fm, fn, fo, fp, fq, W int32
	var fr, kN, kO, kP, kQ, D, fs, ft, kR, kS, kT, fu, fv, kU, kV, kW int32
	var cv, fw, kX, kY, kZ, bv, k0, k1, k2, k3, ag, k4, fx, fy, fz, fA int32
	var fB, fC, bc, fD, fE, fF, fG, fH, fI, k5, k6, k7, fJ, fK, fL, k8 int32
	var k9, bw, la, lb, bd, fM, fN, fO, fP, lc, ld, le, fQ, fR, p, cw int32
	var fS, lf, lg, lh, li, h, fT, bx, fU, lj, lk, ll, fV, fW, lm, ln int32
	var lo, fX, fY, lp, lq, lr, cx, fZ, ls, lt, lu, by, lv, lw, lx, ly int32
	var X, lz, f0, f1, f2, f3, f4, f5, f6, f7, lA, lB, lC, f8, f9, ga int32
	var f, gb, E, gc, lD, lE, lF, gd, ge, lG, lH, lI, gf, gg, lJ, lK int32
	var lL, gh, gi, lM, lN, lO, gj, gk, lP, lQ, lR, gl, gm, lS, lT, lU int32
	var gn, gp, lV, lW, lX, gq, gr, lY, lZ, l1, cy, gs, l2, l3, l4, bz int32
	var l5, l6, l7, l8, w, l9, bA, ma, mb, gt, gu, mc, md, ah, me, gv int32
	var mf, gw, mg, mh, cz, gx, gy, mi, mj, bB, gz, gA, mk, ml, mm, gB int32
	var gC, g, gD, P, gE, mn, mo, mp, gF, gG, mq, mr, ms, gH, gI, mt int32
	var mu, mv, gJ, gK, mw, mx, my, gL, gM, mz, mA, mB, gN, gO, mC, mD int32
	var mE, gP, gQ, mF, mG, mH, gR, gS, mI, mJ, mK, cA, gT, mL, mM, mN int32
	var bC, mO, mP, mQ, mR, x, mS, bD, mT, mU, gU, gV, mV, mW, ai, mX int32
	var gW, mY, gX, mZ, m0, cB, gY, gZ, m1, m2, bE, g0, g1, m3, m4, m5 int32
	var g2, g3, q, cC, az, m6, m7, m8, m9, i, g4, g5, na, nb, nc, g6 int32
	var g7, nd, ne, nf, g8, g9, ng, nh, ni, cD, ha, nj, nk, nl, bF, nm int32
	var nn, no, np, Y, nq, hb, hc, hd, he, hf, hg, hh, hi, nr, ns, nt int32
	var hj, hk, r, cE, hl, nu, nv, nw, nx, j, hm, bG, hn, ny, nz, nA int32
	var ho, hp, nB, nC, nD, hq, hr, nE, nF, nG, cF, hs, nH, nI, nJ, bH int32
	var nK, nL, nM, nN, Z, nO, ht, hu, hv, hw, hx, hy, hz, hA, nP, nQ int32
	var nR, hB, hC, hD, be, hE, hF, nS, nT, nU, hG, hH, F, G, H, cG int32
	var Q, R, S, T, hI, b2, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, k int32
	var l, n, o, bf, bg, bh, bi, bj, hS, aA, aB, cH, s, t, u, hT int32
	var hU, hV, hW, aC, aD, aE, aF, aG, hX, aj, aH, aI, aJ, aK, aL, aM int32
	var hY, hZ, bI, bJ, bK, bL, bM, bN, h0, h1, ak, al, am, an, ao, h2 int32
	var h3, bk, bl, bm, bn, aa, ab, ac, ad, h4, h5, bO, bP, bQ, bR, I int32
	var J, K, L, h6, h7, aN, aO, aP, b3, h8, h9, ia, cI, cJ, ib, ic int32
	var nV, nW, nX, cK, cL, id, ie, ig, ih, c, d, e, nY, ii, nZ, n0 int32
	var cM, ij, b4, n1, ik, il, n2, n3, n4, n5, ae, n6, n7, im, cN, cO int32
	var n8, n9, oa, ob, oc int64
	_, _, _, _, _, _, _, _ = iw, kG, k4, lz, l9, mS, nq, nO
	in = m.G0
	b = in - 256
	m.G0 = b
	io = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[20])))
	if cP == 0 {
		goto aL
	}
	if cP != l0 {
		goto aM
	}
	cN = 0
	cO = b
y:
	m.G0 = cO + 256
	return cN
aL:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aN:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[20]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[21]))) = bS
	b5 = 0
	if bS != 0 {
		goto aO
	}
	c = b
	d = b5
	e = 1
a:
	nY = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[20])))
	if ii == 0 {
		goto aP
	}
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[21])))
	if d^1|base.B2i32(n0 == 0) != 0 {
		b4 = ii
		goto aQ
	}
	cM = m.G1
	Fn1109(m, cM+16875, e, cM+1554)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[20])))
	if ij == 0 {
		ae = c
		goto h
	}
	b4 = ij
aQ:
	n1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[20]))) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ik {
		ae = c
		goto h
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = il
	if il != 0 {
		ae = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	ae = c
h:
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[20])))
	if n7 != 0 {
		goto aR
	}
	im = -1
aS:
	cN = im
	cO = ae
	goto y
aM:
	ip = m.G1
	iq = m.G6
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.Env.PyErr_SetString(m, ir, ip+100502)
	a = m.M
	cN = -1
	cO = b
	goto y
aO:
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + 1
aT:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[22]))) = cU
	if cU == 0 {
		c = b
		d = b5
		e = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[23]))) = cW
	if cW == 0 {
		c = b
		d = b5
		e = 1
		goto a
	}
	cX = 0
	b6 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[20])))
	it = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[22])))
	iu = m.Env.PyObject_SetAttrString(m, is, b6+84169, it)
	a = m.M
	if !(cX <= iu) {
		c = b
		d = cX
		e = 1
		goto a
	}
	iv = m.G7
	b7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if b7&-65536 == 51314688 {
		goto aU
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b7)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8 + 16880
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8 + 46433
	cZ = b + 48
	iw = m.Env.PyOS_snprintf(m, cZ, int32(200), b8+68343, b+cY)
	a = m.M
	c0 = 1
	b9 = 0
	ix = m.Env.PyErr_WarnEx(m, b9, cZ, c0)
	a = m.M
	if ix < b9 {
		c = b
		d = b9
		e = c0
		goto a
	}
aU:
	c1 = 0
	iy = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[24]))) = c2
	if c2 == 0 {
		c = b
		d = c1
		e = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+104833, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[25]))) = c5
	if c5 == 0 {
		c = b
		d = c3
		e = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+104833, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[26]))) = c8
	if c8 == 0 {
		c = b
		d = c6
		e = 1
		goto a
	}
	ca = 0
	y = m.Env.PyBytes_FromStringAndSize(m, ca, int32(1245))
	a = m.M
	if y == ca {
		c = b
		d = ca
		e = 1
		goto a
	}
	bo = y + 16
	c9 = 0
	da = c9
	cb = c9
aV:
	iz = m.G1
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+148496+cb))))
	aQ = da
	bT = iA | 65280
	ap = cb + 1
aW:
	if bT&1 == 0 {
		goto aX
	}
	iB = m.G1
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+148496+ap))))
	*(*uint8)(unsafe.Add(a, uint32(bo+aQ))) = uint8(iC)
	db = 1
	bV = aQ + db
	bW = ap + db
aY:
	if 1245 <= uint32(bV) {
		goto aZ
	}
	if bT&512 == 0 {
		da = bV
		cb = bW
		goto aV
	}
	aQ = bV
	bT = int32(uint32(bT) >> 1)
	ap = bW
	goto aW
aZ:
	if bW != 915 {
		goto a0
	}
	cg = 0
	bX = cg
	ch = cg
	ci = cg
a1:
	iG = m.G1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+148144+bX))))
	df = iH & 31
	dg = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, bo+ch, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	if bY == dg {
		bZ = bY
		goto z
	}
	if uint32(ci) < 14 {
		bZ = bY
		goto z
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bZ = iI
z:
	if bZ != 0 {
		goto a2
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	c = b
	d = 0
	e = 1
	goto a
aX:
	dc = ap + 2
	iD = m.G1
	dd = iD + 148496 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	cc = de & 255
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto a3
	}
	cd = dc
	bU = bp
	ce = cc
B:
	cf = bU + 3
	if cf == 0 {
		goto a4
	}
	base.MemoryCopy(m, bo+aQ, bo+(aQ-(ce+bU))+-3, cf)
a4:
	bV = cf + aQ
	bW = cd
	goto aY
a3:
	if !(base.I32_extend8_s(bp) < 0) {
		cd = dc
		bU = bp & 31
		ce = bp<<2&384 + cc
		goto B
	}
	iE = m.G1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(iE+148496+ap+2))))
	cd = ap + 3
	bU = iF
	ce = bp<<7&16256 + cc
	goto B
C:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = b
	d = ig
	e = ih
	goto a
a0:
	nV = m.G1
	nW = m.G6
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	m.Env.PyErr_SetString(m, nX, nV+67512)
	a = m.M
	cK = 0
	cL = 1
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		c = b
		d = cK
		e = cL
		goto a
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		c = b
		d = cK
		e = cL
		goto a
	}
	ig = cK
	ih = cL
	goto C
a5:
	iK = m.G1
	aq = bo + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[27]))) = dl
	if dl == 0 {
		goto i
	}
	iL = m.G1
	dm = 93
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+dm, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[28]))) = dn
	if dn == 0 {
		goto i
	}
	iM = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+186, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[29]))) = do
	if do == 0 {
		goto i
	}
	iN = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+258, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[30]))) = dp
	if dp == 0 {
		goto i
	}
	iO = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+291, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[31]))) = dq
	if dq == 0 {
		goto i
	}
	iP = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+333, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[32]))) = dr
	if dr == 0 {
		goto i
	}
	iQ = m.G1
	ds = m.Env.PyBytes_FromStringAndSize(m, aq+366, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[33]))) = ds
	if ds == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto D
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	cj = 140
a6:
	dv = 0
	dw = 1
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR+881028+cj)))
	iT = m.Env.PyObject_Hash(m, iS)
	a = m.M
	if iT == -1 {
		c = b
		d = dv
		e = dw
		goto a
	}
	dx = cj + 4
	if dx != 520 {
		cj = dx
		goto a6
	}
	iU = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[34]))) = dy
	if dy == 0 {
		c = b
		d = dv
		e = dw
		goto a
	}
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV != 0 {
		goto d
	}
	iW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iW
	dz = 1
	bq = m.Env.PyTuple_Pack(m, dz, b)
	a = m.M
	if bq == 0 {
		goto a7
	}
	dA = m.G1
	dB = Fn1095(m, 0, dA+690560, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[35]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		dE = dB
		goto a8
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dD
	if dD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[35])))
	dE = iY
a8:
	if dE != 0 {
		goto E
	}
a7:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ == 0 {
		goto E
	}
	c = b
	d = 1
	e = dz
	goto a
a2:
	iJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iJ+881028+bX+140))) = bZ
	dj = ch + df
	dk = ci + 1
	if dk != 88 {
		bX = bX + 4
		ch = dj
		ci = dk
		goto a1
	}
	goto a5
i:
	cI = 0
	cJ = 1
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ib {
		c = b
		d = cI
		e = cJ
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ic
	if ic == 0 {
		ig = cI
		ih = cJ
		goto C
	}
	c = b
	d = cI
	e = cJ
	goto a
d:
	ia = 1
	c = b
	d = ia
	e = ia
	goto a
E:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 != 0 {
		goto d
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[36])))
	if i2 == 0 {
		goto ba
	}
	ck = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[20])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[37])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[38])))
	i6 = m.Env.PyObject_SetAttr(m, i3, i4, i5)
	a = m.M
	if i6 < 0 {
		goto d
	}
ba:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	i7 = m.G1
	i8 = m.Env.PyDict_GetItemString(m, cl, i7+16880)
	a = m.M
	if i8 != 0 {
		goto bb
	}
	dF = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[20])))
	ja = m.Env.PyDict_SetItemString(m, cl, dF+16880, i9)
	a = m.M
	if ja < 0 {
		goto d
	}
bb:
	U = m.G1
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41]))) = cm
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42]))) = U + 881516
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43]))) = U + 881432
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44]))) = U + 881372
	jb = Fn1096(m)
	a = m.M
	if jb < 0 {
		goto d
	}
	jc = Fn1097(m)
	a = m.M
	if jc < 0 {
		goto d
	}
	jd = Fn1098(m)
	a = m.M
	if jd < 0 {
		goto d
	}
	je = Fn1099(m)
	a = m.M
	if je < 0 {
		goto d
	}
	br = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[45])))
	aR = Fn1100(m, jg, br, br)
	a = m.M
	if aR == br {
		goto d
	}
	dG = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[21])))
	ji = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[45])))
	jj = m.Env.PyDict_SetItem(m, jh, ji, aR)
	a = m.M
	if jj < 0 {
		hU = aR
		hV = br
		goto F
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	dJ = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jk
	dK = 1
	jl = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[47])))
	ar = Fn1100(m, jl, b+48, dK)
	a = m.M
	if ar != 0 {
		goto bc
	}
	c = b
	d = dK
	e = 2
	goto a
q:
	b3 = 1
	if aP == 0 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h8 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h9
	if h9 != 0 {
		c = aN
		d = b3
		e = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	c = aN
	d = b3
	e = aO
	goto a
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h6 {
		aN = I
		aO = J
		aP = K
		goto q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h7
	if h7 != 0 {
		aN = I
		aO = J
		aP = K
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aN = I
	aO = J
	aP = K
	goto q
r:
	if bR == 0 {
		aN = bO
		aO = bP
		aP = bQ
		goto q
	}
	I = bO
	J = bP
	K = bQ
	L = bR
	goto g
j:
	h4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h4 {
		bO = b
		bP = aa
		bQ = ab
		bR = ad
		goto r
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h5
	if h5 != 0 {
		bO = b
		bP = aa
		bQ = ab
		bR = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	bO = b
	bP = aa
	bQ = ab
	bR = ad
	goto r
o:
	if bm == 0 {
		bO = b
		bP = bk
		bQ = bl
		bR = bn
		goto r
	}
	aa = bk
	ab = bl
	ac = bm
	ad = bn
	goto j
p:
	if am == 0 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h2 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h3
	if h3 != 0 {
		bk = ak
		bl = al
		bm = an
		bn = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bk = ak
	bl = al
	bm = an
	bn = ao
	goto o
u:
	h0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h0 {
		ak = bI
		al = bJ
		am = bK
		an = bM
		ao = bN
		goto p
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h1
	if h1 != 0 {
		ak = bI
		al = bJ
		am = bK
		an = bM
		ao = bN
		goto p
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	ak = bI
	al = bJ
	am = bK
	an = bM
	ao = bN
	goto p
m:
	hY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hY {
		goto H
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hZ
	if hZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	if aK == 0 {
		ak = aH
		al = aI
		am = aJ
		an = aL
		ao = aM
		goto p
	}
	bI = aH
	bJ = aI
	bK = aJ
	bL = aK
	bM = aL
	bN = aM
	goto u
k:
	hX = 0
	aj = aC
	aH = aD
	aI = aE
	aJ = hX
	aK = hX
	aL = aF
	aM = aG
	goto m
F:
	hW = 0
	aC = hU
	aD = 1
	aE = hV
	aF = hW
	aG = hW
	goto k
bc:
	dL = 2
	jm = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[46])))
	aS = Fn1101(m, ar, dM)
	a = m.M
	if aS == 0 {
		s = ar
		t = dL
		u = br
		goto c
	}
	dN = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[21])))
	jp = m.Env.PyDict_SetItem(m, jo, dM, aS)
	a = m.M
	if jp < dN {
		k = ar
		l = dL
		n = dN
		o = aS
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dO {
		goto I
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dP
	if dP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dQ {
		goto J
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dR
	if dR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	dS = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	b0 = 1
	jr = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[49])))
	as = Fn1100(m, jr, b+48, b0)
	a = m.M
	if as != 0 {
		goto bd
	}
	c = b
	d = b0
	e = 3
	goto a
c:
	hT = 0
	aC = s
	aD = t
	aE = u
	aF = hT
	aG = hT
	goto k
l:
	cH = 0
	aC = aA
	aD = aB
	aE = cH
	aF = cH
	aG = cH
	goto k
n:
	hS = 0
	aj = bf
	aH = bg
	aI = bh
	aJ = hS
	aK = bi
	aL = hS
	aM = bj
	goto m
b:
	bf = k
	bg = l
	bh = n
	bi = o
	bj = 0
	goto n
bd:
	dT = 3
	js = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[48])))
	aT = Fn1101(m, as, dU)
	a = m.M
	if aT == 0 {
		aA = as
		aB = dT
		goto l
	}
	dV = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[21])))
	jv = m.Env.PyDict_SetItem(m, ju, dU, aT)
	a = m.M
	if jv < dV {
		k = as
		l = dT
		n = dV
		o = aT
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	dY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	aU = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jw
	n8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n8
	jx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy
	n9 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = n9
	jz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[55])))
	aV = Fn1100(m, jz, b+48, 7)
	a = m.M
	if aV == 0 {
		c = b
		d = b0
		e = 4
		goto a
	}
	bs = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jA
	oa = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = oa
	jB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jC
	ob = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ob
	cn = 0
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(b+48+cn)))
	aW = Fn1101(m, aV, d0)
	a = m.M
	if aW == 0 {
		goto M
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[21])))
	jF = m.Env.PyDict_SetItem(m, jE, d0, aW)
	a = m.M
	if jF < 0 {
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d1 {
		goto N
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d2
	if d2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	d3 = cn + 4
	if d3 != 28 {
		cn = d3
		goto be
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
O:
	co = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jG
	oc = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = oc
	jH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
	z = Fn1100(m, jH, b+48, 3)
	a = m.M
	if z != 0 {
		goto bf
	}
	c = b
	d = b0
	e = 6
	goto a
P:
	hR = 0
	aj = hM
	aH = hN
	aI = hO
	aJ = hR
	aK = hP
	aL = hQ
	aM = hR
	goto m
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if e0 == 0 {
		goto s
	}
	e3 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[60])))
	aw = Fn1100(m, kr, b+48, 1)
	a = m.M
	if aw != 0 {
		goto bg
	}
	c = b
	d = 1
	e = 15
	goto a
M:
	eZ = 0
	bf = aV
	bg = 4
	bh = eZ
	bi = aW
	bj = eZ
	goto n
bf:
	cp = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[61])))
	d7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[57])))
	aX = 6
	d8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	aY = Fn1101(m, z, d8)
	a = m.M
	if aY == 0 {
		aA = z
		aB = aX
		goto l
	}
	d9 = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[21])))
	jK = m.Env.PyDict_SetItem(m, jJ, d8, aY)
	a = m.M
	if jK < d9 {
		k = z
		l = aX
		n = d9
		o = aY
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
S:
	aZ = Fn1101(m, z, d7)
	a = m.M
	if aZ == 0 {
		aA = z
		aB = aX
		goto l
	}
	ec = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[21])))
	jN = m.Env.PyDict_SetItem(m, jM, d7, aZ)
	a = m.M
	if jN < ec {
		k = z
		l = aX
		n = ec
		o = aZ
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
T:
	a0 = Fn1101(m, z, d6)
	a = m.M
	if a0 == 0 {
		aA = z
		aB = aX
		goto l
	}
	ef = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[21])))
	jQ = m.Env.PyDict_SetItem(m, jP, d6, a0)
	a = m.M
	if jQ < ef {
		k = z
		l = aX
		n = ef
		o = a0
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ek = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jR
	el = 1
	jS = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[63])))
	at = Fn1100(m, jS, b+48, el)
	a = m.M
	if at == 0 {
		c = b
		d = el
		e = 7
		goto a
	}
	em = 7
	jT = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[62])))
	a1 = Fn1101(m, at, en)
	a = m.M
	if a1 == 0 {
		aA = at
		aB = em
		goto l
	}
	eo = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[21])))
	jW = m.Env.PyDict_SetItem(m, jV, en, a1)
	a = m.M
	if jW < eo {
		k = at
		l = em
		n = eo
		o = a1
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	et = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jX
	b1 = 1
	jY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[60])))
	au = Fn1100(m, jY, b+48, b1)
	a = m.M
	if au == 0 {
		c = b
		d = b1
		e = 8
		goto a
	}
	eu = 8
	jZ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[64])))
	a2 = Fn1101(m, au, ev)
	a = m.M
	if a2 == 0 {
		aA = au
		aB = eu
		goto l
	}
	ew = 0
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[21])))
	j2 = m.Env.PyDict_SetItem(m, j1, ev, a2)
	a = m.M
	if j2 < ew {
		k = au
		l = eu
		n = ew
		o = a2
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	cq = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[21])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[65])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[66])))
	j6 = m.Env.PyDict_SetItem(m, j3, j4, j5)
	a = m.M
	if !(0 <= j6) {
		c = b
		d = b1
		e = 10
		goto a
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[67])))
	v = Fn1102(m, j8)
	a = m.M
	if v == 0 {
		c = b
		d = b1
		e = 12
		goto a
	}
	N = 0
	V = 12
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[68])))
	A = Fn1102(m, ka)
	a = m.M
	if A == N {
		s = v
		t = V
		u = N
		goto c
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[53])))
	av = Fn1102(m, kc)
	a = m.M
	if av == 0 {
		k = v
		l = V
		n = N
		o = A
		goto b
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[51])))
	a3 = Fn1102(m, ke)
	a = m.M
	if a3 == 0 {
		eB = 0
		aj = v
		aH = V
		aI = N
		aJ = av
		aK = A
		aL = eB
		aM = eB
		goto m
	}
	a4 = Fn1103(m, av, a3)
	a = m.M
	if a4 == 0 {
		aj = v
		aH = V
		aI = N
		aJ = av
		aK = A
		aL = a3
		aM = 0
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aa:
	eE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = Fn1104(m, b+48, 1)
	a = m.M
	if a5 == 0 {
		bf = v
		bg = V
		bh = N
		bi = A
		bj = a4
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	kf = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a6 == 0 {
		hM = v
		hN = V
		hO = N
		hP = A
		hQ = a5
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eI {
		goto ad
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eJ
	if eJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ad:
	a7 = Fn1103(m, A, a6)
	a = m.M
	if a7 == 0 {
		bf = v
		bg = V
		bh = N
		bi = A
		bj = a6
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	kg = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kg
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		aC = v
		aD = V
		aE = N
		aF = a7
		aG = 0
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eO {
		goto ag
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eP
	if eP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	a9 = Fn1103(m, v, a8)
	a = m.M
	if a9 == 0 {
		aC = v
		aD = V
		aE = N
		aF = 0
		aG = a8
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ah
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eS {
		goto ai
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eT
	if eT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ai:
	cr = 0
	eU = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[21])))
	ki = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[69])))
	kj = m.Env.PyDict_SetItem(m, kh, ki, a9)
	a = m.M
	if !(cr <= kj) {
		aa = 12
		ab = 0
		ac = a9
		ad = cr
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eV {
		goto aj
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eW
	if eW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	B = 1
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[50])))
	O = Fn1102(m, kl)
	a = m.M
	if O == 0 {
		c = b
		d = B
		e = 14
		goto a
	}
	km = m.G9
	if O == km {
		goto ak
	}
	kn = m.G10
	if O == kn {
		goto ak
	}
	ko = m.G5
	if O != ko {
		goto bh
	}
ak:
	kp = m.G9
	e0 = base.B2i32(O == kp)
	goto Q
bh:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if eX <= eY {
		e0 = eY
		goto Q
	}
	bk = 14
	bl = eX
	bm = O
	bn = 0
	goto o
s:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bi
	}
	c = b
	d = B
	e = 18
	goto a
bg:
	e4 = 15
	ks = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[59])))
	ba = Fn1101(m, aw, e5)
	a = m.M
	if ba == 0 {
		aa = e4
		ab = 0
		ac = aw
		ad = cr
		goto j
	}
	e6 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[21])))
	kv = m.Env.PyDict_SetItem(m, ku, e5, ba)
	a = m.M
	if !(e6 <= kv) {
		aa = e4
		ab = e6
		ac = aw
		ad = ba
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e7 {
		goto al
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8
	if e8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	e9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e9 {
		goto s
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fa
	if fa != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto s
bi:
	fb = 0
	cs = 18
	fc = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[70])))
	kx = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[51])))
	ky = m.Env.PyDict_SetItem(m, C, kw, kx)
	a = m.M
	if !(fb <= ky) {
		aa = cs
		ab = 0
		ac = C
		ad = fb
		goto j
	}
	ct = 0
	fd = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[71])))
	kA = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[72])))
	kB = m.Env.PyDict_SetItem(m, C, kz, kA)
	a = m.M
	if !(ct <= kB) {
		aa = cs
		ab = ct
		ac = C
		ad = 0
		goto j
	}
	bt = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	kD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	kE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	kF = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[75])))
	af = Fn1105(m, bt+690448, kC, kD, kE, kF)
	a = m.M
	if af == 0 {
		aa = cs
		ab = ct
		ac = C
		ad = 0
		goto j
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = C
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	fe = 0
	ff = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[21])))
	kI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[73])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, af)
	a = m.M
	if !(fe <= kJ) {
		I = b
		J = 18
		K = fe
		L = af
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fg {
		goto am
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fh
	if fh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[46])))
	bb = Fn1102(m, kL)
	a = m.M
	if bb == 0 {
		c = b
		d = B
		e = 22
		goto a
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	fi = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	ax = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[76])))
	if ax == cu {
		fo = bb
		goto bj
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fj + 1
bk:
	ay = m.Env.PyObject_Vectorcall(m, bb, b+52, int32(-2147483648), ax)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
an:
	fm = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fm {
		goto ao
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fn
	if fn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	if ay != 0 {
		goto bl
	}
	fo = 0
bj:
	fp = 0
	ak = 22
	al = fp
	am = fo
	an = cu
	ao = fp
	goto p
bl:
	fq = 22
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		aA = ay
		aB = fq
		goto l
	}
	fr = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[77])))
	kP = m.G5
	kQ = m.Env.PyDict_SetItem(m, W, kO, kP)
	a = m.M
	if kQ < fr {
		goto ap
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		goto ap
	}
	fs = 0
	ft = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[70])))
	kS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[51])))
	kT = m.Env.PyDict_SetItem(m, D, kR, kS)
	a = m.M
	if kT < fs {
		b2 = fs
		goto t
	}
	fu = 0
	fv = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[77])))
	kV = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[78])))
	kW = m.Env.PyDict_SetItem(m, D, kU, kV)
	a = m.M
	if kW < fu {
		b2 = fu
		goto t
	}
	cv = 0
	fw = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[71])))
	kY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[51])))
	kZ = m.Env.PyDict_SetItem(m, D, kX, kY)
	a = m.M
	if kZ < cv {
		b2 = cv
		goto t
	}
	bv = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[74])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[21])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[80])))
	ag = Fn1105(m, bv+690464, k0, k1, k2, k3)
	a = m.M
	if ag == 0 {
		b2 = cv
		goto t
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = W
	fx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fx {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fx + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = D
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fy + 1
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		goto ar
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	if fC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	bc = Fn1106(m, ay, b+52, -2147483647)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
as:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if bc != 0 {
		goto bo
	}
	c = b
	d = B
	e = 22
	goto a
au:
	hL = 0
	aj = ay
	aH = fq
	aI = hJ
	aJ = W
	aK = hL
	aL = hL
	aM = hK
	goto m
ap:
	hJ = fr
	hK = 0
	goto au
t:
	hJ = D
	hK = b2
	goto au
bo:
	fH = 0
	fI = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[21])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[79])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, bc)
	a = m.M
	if !(fH <= k7) {
		I = b
		J = 22
		K = fH
		L = bc
		goto g
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fJ {
		goto av
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fK
	if fK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	fL = 33
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[54])))
	bw = Fn1102(m, k9)
	a = m.M
	if bw == 0 {
		c = b
		d = B
		e = fL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lb
	bd = Fn1106(m, bw, b+52, -2147483647)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aw:
	if bd == 0 {
		c = b
		d = B
		e = fL
		goto a
	}
	fO = 0
	fP = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[21])))
	ld = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[81])))
	le = m.Env.PyDict_SetItem(m, lc, ld, bd)
	a = m.M
	if !(fO <= le) {
		I = b
		J = 33
		K = fO
		L = bd
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fQ {
		goto ax
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fR
	if fR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ax:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		c = b
		d = B
		e = 36
		goto a
	}
	cw = 0
	fS = 36
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[77])))
	lh = m.G5
	li = m.Env.PyDict_SetItem(m, p, lg, lh)
	a = m.M
	if li < cw {
		I = b
		J = fS
		K = cw
		L = p
		goto g
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		I = b
		J = fS
		K = cw
		L = p
		goto g
	}
	fT = 0
	bx = 36
	fU = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[70])))
	lk = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[82])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fT {
		Q = bx
		R = fT
		S = h
		T = p
		goto e
	}
	fV = 0
	fW = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[83])))
	ln = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[51])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < fV {
		Q = bx
		R = fV
		S = h
		T = p
		goto e
	}
	fX = 0
	fY = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[77])))
	lq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[78])))
	lr = m.Env.PyDict_SetItem(m, h, lp, lq)
	a = m.M
	if lr < fX {
		Q = bx
		R = fX
		S = h
		T = p
		goto e
	}
	cx = 0
	fZ = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[71])))
	lt = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[81])))
	lu = m.Env.PyDict_SetItem(m, h, ls, lt)
	a = m.M
	if lu < cx {
		Q = bx
		R = cx
		S = h
		T = p
		goto e
	}
	by = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[84])))
	lw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[74])))
	lx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[21])))
	ly = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
	X = Fn1105(m, by+690480, lv, lw, lx, ly)
	a = m.M
	if X == 0 {
		Q = bx
		R = cx
		S = h
		T = p
		goto e
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = p
	f0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f0 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = h
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f1 + 1
bq:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f2 {
		goto ay
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f3
	if f3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f4 {
		goto az
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	f6 = 0
	f7 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[21])))
	lB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[84])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, X)
	a = m.M
	if f6 <= lC {
		goto br
	}
	f8 = 0
	aC = X
	aD = 36
	aE = f6
	aF = f8
	aG = f8
	goto k
e:
	hI = 0
	bI = Q
	bJ = hI
	bK = R
	bL = S
	bM = hI
	bN = T
	goto u
br:
	f9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f9 {
		goto aA
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ga
	if ga != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	f = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if f == 0 {
		c = b
		d = B
		e = 41
		goto a
	}
	gb = 0
	E = 41
	gc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[70])))
	lE = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[82])))
	lF = m.Env.PyDict_SetItem(m, f, lD, lE)
	a = m.M
	if lF < gb {
		s = f
		t = E
		u = gb
		goto c
	}
	gd = 0
	ge = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[86])))
	lH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[87])))
	lI = m.Env.PyDict_SetItem(m, f, lG, lH)
	a = m.M
	if lI < gd {
		s = f
		t = E
		u = gd
		goto c
	}
	gf = 0
	gg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[88])))
	lK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[72])))
	lL = m.Env.PyDict_SetItem(m, f, lJ, lK)
	a = m.M
	if lL < gf {
		s = f
		t = E
		u = gf
		goto c
	}
	gh = 0
	gi = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[89])))
	lN = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[72])))
	lO = m.Env.PyDict_SetItem(m, f, lM, lN)
	a = m.M
	if lO < gh {
		s = f
		t = E
		u = gh
		goto c
	}
	gj = 0
	gk = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[90])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[56])))
	lR = m.Env.PyDict_SetItem(m, f, lP, lQ)
	a = m.M
	if lR < gj {
		s = f
		t = E
		u = gj
		goto c
	}
	gl = 0
	gm = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[91])))
	lT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[92])))
	lU = m.Env.PyDict_SetItem(m, f, lS, lT)
	a = m.M
	if lU < gl {
		s = f
		t = E
		u = gl
		goto c
	}
	gn = 0
	gp = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[93])))
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[94])))
	lX = m.Env.PyDict_SetItem(m, f, lV, lW)
	a = m.M
	if lX < gn {
		s = f
		t = E
		u = gn
		goto c
	}
	gq = 0
	gr = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[77])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[78])))
	l1 = m.Env.PyDict_SetItem(m, f, lY, lZ)
	a = m.M
	if l1 < gq {
		s = f
		t = E
		u = gq
		goto c
	}
	cy = 0
	gs = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[71])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[81])))
	l4 = m.Env.PyDict_SetItem(m, f, l2, l3)
	a = m.M
	if l4 < cy {
		s = f
		t = E
		u = cy
		goto c
	}
	bz = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[74])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[21])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[96])))
	w = Fn1105(m, bz+690496, l5, l6, l7, l8)
	a = m.M
	if w == 0 {
		s = f
		t = E
		u = cy
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bA = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[97])))
	gt = m.Env.PyObject_CallObject(m, mb, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = gt
	if gt == bA {
		k = f
		l = E
		n = bA
		o = w
		goto b
	}
	gu = 49
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[45])))
	ah = Fn1102(m, md)
	a = m.M
	if ah == 0 {
		k = f
		l = gu
		n = bA
		o = w
		goto b
	}
	me = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[98])))
	mf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if gw == 0 {
		goto bs
	}
	mg = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ah, gv)
	a = m.M
	cz = mg
bt:
	if cz == 0 {
		bf = f
		bg = gu
		bh = bA
		bi = w
		bj = ah
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gx {
		goto aB
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gy
	if gy != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = f
	mi = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(mi)+8)) = cz
	mj = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = mj + 489
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB + 1
	if bB == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	gz = 0
	gA = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[21])))
	ml = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[95])))
	mm = m.Env.PyDict_SetItem(m, mk, ml, w)
	a = m.M
	if gz <= mm {
		goto bu
	}
	F = 41
	G = gz
	H = w
f:
	cG = 0
	bI = F
	bJ = cG
	bK = G
	bL = H
	bM = cG
	bN = cG
	goto u
bs:
	mh = m.Env.PyObject_GetAttr(m, ah, gv)
	a = m.M
	cz = mh
	goto bt
bu:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto aC
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	g = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if g == 0 {
		c = b
		d = B
		e = 63
		goto a
	}
	gD = 0
	P = 63
	gE = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[70])))
	mo = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[82])))
	mp = m.Env.PyDict_SetItem(m, g, mn, mo)
	a = m.M
	if mp < gD {
		F = P
		G = gD
		H = g
		goto f
	}
	gF = 0
	gG = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[99])))
	mr = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[62])))
	ms = m.Env.PyDict_SetItem(m, g, mq, mr)
	a = m.M
	if ms < gF {
		F = P
		G = gF
		H = g
		goto f
	}
	gH = 0
	gI = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[88])))
	mu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[72])))
	mv = m.Env.PyDict_SetItem(m, g, mt, mu)
	a = m.M
	if mv < gH {
		F = P
		G = gH
		H = g
		goto f
	}
	gJ = 0
	gK = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[89])))
	mx = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[72])))
	my = m.Env.PyDict_SetItem(m, g, mw, mx)
	a = m.M
	if my < gJ {
		F = P
		G = gJ
		H = g
		goto f
	}
	gL = 0
	gM = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[90])))
	mA = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[56])))
	mB = m.Env.PyDict_SetItem(m, g, mz, mA)
	a = m.M
	if mB < gL {
		F = P
		G = gL
		H = g
		goto f
	}
	gN = 0
	gO = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[91])))
	mD = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[92])))
	mE = m.Env.PyDict_SetItem(m, g, mC, mD)
	a = m.M
	if mE < gN {
		F = P
		G = gN
		H = g
		goto f
	}
	gP = 0
	gQ = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[93])))
	mG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[94])))
	mH = m.Env.PyDict_SetItem(m, g, mF, mG)
	a = m.M
	if mH < gP {
		F = P
		G = gP
		H = g
		goto f
	}
	gR = 0
	gS = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[77])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[78])))
	mK = m.Env.PyDict_SetItem(m, g, mI, mJ)
	a = m.M
	if mK < gR {
		F = P
		G = gR
		H = g
		goto f
	}
	cA = 0
	gT = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[71])))
	mM = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[81])))
	mN = m.Env.PyDict_SetItem(m, g, mL, mM)
	a = m.M
	if mN < cA {
		F = P
		G = cA
		H = g
		goto f
	}
	bC = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[100])))
	mP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[74])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	mR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[101])))
	x = Fn1105(m, bC+690512, mO, mP, mQ, mR)
	a = m.M
	if x == 0 {
		F = P
		G = cA
		H = g
		goto f
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bD = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[97])))
	gU = m.Env.PyObject_CallObject(m, mU, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = gU
	gV = 63
	if gU == bD {
		k = x
		l = gV
		n = bD
		o = g
		goto b
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[45])))
	ai = Fn1102(m, mW)
	a = m.M
	if ai == 0 {
		bf = x
		bg = 71
		bh = bD
		bi = g
		bj = 0
		goto n
	}
	mX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[98])))
	mY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if gX == 0 {
		goto bv
	}
	mZ = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ai, gW)
	a = m.M
	cB = mZ
bw:
	if cB != 0 {
		goto bx
	}
	hM = x
	hN = 71
	hO = bD
	hP = g
	hQ = ai
	goto P
bv:
	m0 = m.Env.PyObject_GetAttr(m, ai, gW)
	a = m.M
	cB = m0
	goto bw
bx:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aD
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = g
	m1 = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(m1)+8)) = cB
	m2 = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = m2 + 490
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
	if bE == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	g0 = 0
	g1 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[21])))
	m4 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[100])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, x)
	a = m.M
	if m5 < g0 {
		s = x
		t = gV
		u = g0
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = B
		e = 85
		goto a
	}
	cC = 0
	az = 85
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[102])))
	m8 = m.G5
	m9 = m.Env.PyDict_SetItem(m, q, m7, m8)
	a = m.M
	if m9 < cC {
		s = q
		t = az
		u = cC
		goto c
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		s = q
		t = az
		u = cC
		goto c
	}
	g4 = 0
	g5 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[70])))
	nb = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[51])))
	nc = m.Env.PyDict_SetItem(m, i, na, nb)
	a = m.M
	if nc < g4 {
		k = q
		l = az
		n = g4
		o = i
		goto b
	}
	g6 = 0
	g7 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[102])))
	ne = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[78])))
	nf = m.Env.PyDict_SetItem(m, i, nd, ne)
	a = m.M
	if nf < g6 {
		k = q
		l = az
		n = g6
		o = i
		goto b
	}
	g8 = 0
	g9 = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[103])))
	nh = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[51])))
	ni = m.Env.PyDict_SetItem(m, i, ng, nh)
	a = m.M
	if ni < g8 {
		k = q
		l = az
		n = g8
		o = i
		goto b
	}
	cD = 0
	ha = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[71])))
	nk = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[104])))
	nl = m.Env.PyDict_SetItem(m, i, nj, nk)
	a = m.M
	if nl < cD {
		k = q
		l = az
		n = cD
		o = i
		goto b
	}
	bF = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	nn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[74])))
	no = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[21])))
	np = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[106])))
	Y = Fn1105(m, bF+690528, nm, nn, no, np)
	a = m.M
	if Y == 0 {
		k = q
		l = az
		n = cD
		o = i
		goto b
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = q
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hb + 1
by:
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bz:
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		goto aF
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aG:
	hh = 0
	hi = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[21])))
	ns = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[105])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, Y)
	a = m.M
	if !(hh <= nt) {
		I = b
		J = 85
		K = hh
		L = Y
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aH
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = b
		d = B
		e = 90
		goto a
	}
	cE = 0
	hl = 90
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[102])))
	nw = m.G5
	nx = m.Env.PyDict_SetItem(m, r, nv, nw)
	a = m.M
	if nx < cE {
		I = b
		J = hl
		K = cE
		L = r
		goto g
	}
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		I = b
		J = hl
		K = cE
		L = r
		goto g
	}
	hm = 0
	bG = 90
	hn = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[70])))
	nz = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[51])))
	nA = m.Env.PyDict_SetItem(m, j, ny, nz)
	a = m.M
	if nA < hm {
		Q = bG
		R = hm
		S = j
		T = r
		goto e
	}
	ho = 0
	hp = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[102])))
	nC = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[78])))
	nD = m.Env.PyDict_SetItem(m, j, nB, nC)
	a = m.M
	if nD < ho {
		Q = bG
		R = ho
		S = j
		T = r
		goto e
	}
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[107])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[51])))
	nG = m.Env.PyDict_SetItem(m, j, nE, nF)
	a = m.M
	if nG < hq {
		Q = bG
		R = hq
		S = j
		T = r
		goto e
	}
	cF = 0
	hs = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[71])))
	nI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[72])))
	nJ = m.Env.PyDict_SetItem(m, j, nH, nI)
	a = m.M
	if nJ < cF {
		Q = bG
		R = cF
		S = j
		T = r
		goto e
	}
	bH = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[108])))
	nL = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[74])))
	nM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[21])))
	nN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[109])))
	Z = Fn1105(m, bH+690544, nK, nL, nM, nN)
	a = m.M
	if Z == 0 {
		Q = bG
		R = cF
		S = j
		T = r
		goto e
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = r
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ht {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ht + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = j
	hu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hu + 1
bB:
	hv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hv {
		goto aI
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hw
	if hw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hx {
		goto aJ
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hy
	if hy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aJ:
	hz = 0
	hA = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[21])))
	nQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[108])))
	nR = m.Env.PyDict_SetItem(m, nP, nQ, Z)
	a = m.M
	if !(hz <= nR) {
		hB = 0
		aC = Z
		aD = 90
		aE = hz
		aF = hB
		aG = hB
		goto k
	}
	hC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto d
	}
	hE = 0
	hF = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[21])))
	nT = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[110])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, be)
	a = m.M
	if nU < hE {
		hU = be
		hV = hE
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hG {
		ae = b
		goto h
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hH
	if hH != 0 {
		ae = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = b
	goto h
aP:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		ae = c
		goto h
	}
	n3 = m.G1
	n4 = m.G3
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	m.Env.PyErr_SetString(m, n5, n3+16875)
	a = m.M
	ae = c
	goto h
aR:
	im = 0
	goto aS
}
func Fn3349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i0, b, q, cd, dB, i1, i2, i3, i4, dC, i5, i6, i7, i8, i9, dD int32
	var ja, jb, J, dE, dF, jc, ce, jd, a6, dG, dH, je, jf, jg, dI, F int32
	var jh, ji, cf, cg, dJ, dK, dL, dM, a7, dN, dO, ax, dP, t, dQ, dR int32
	var dS, dT, dU, jj, jk, dV, dW, bB, dX, jl, dY, ch, dZ, d0, a8, jm int32
	var jn, jo, jp, ci, d1, d2, d3, jq, jr, js, bC, d4, cj, d5, ck, d6 int32
	var d7, a9, ba, d8, d9, v, ea, eb, jt, cl, W, bb, ec, ju, jv, ay int32
	var ed, ee, ef, eg, eh, c, f, ei, ej, jw, jx, ek, d, el, em, bD int32
	var en, eo, jy, jz, u, r, ep, eq, cm, jA, jB, jC, jD, B, jE, bE int32
	var jF, er, cn, jG, jH, jI, jJ, es, K, et, jK, jL, eu, jM, jN, bc int32
	var ev, ew, jO, jP, co, cp, ex, ey, ez, eA, eB, bd, eC, cq, be, eD int32
	var eE, eF, eG, jQ, bF, bf, eH, eI, jR, eJ, jS, jT, cr, eK, jU, jV int32
	var jW, jX, eL, jY, jZ, j0, j1, j2, eM, j3, j4, e, cs, eN, ct, j5 int32
	var eO, j6, j7, eP, eQ, eR, eS, eT, eU, eV, g, j8, G, eW, j9, ka int32
	var kb, kc, eX, kd, ke, az, cu, eY, eZ, e0, kf, kg, kh, ki, kj, kk int32
	var kl, km, e1, kn, cv, ko, bg, e2, e3, kp, kq, kr, e4, e5, e6, ks int32
	var w, kt, bG, ku, e7, kv, e8, kw, kx, X, ky, kz, cw, cx, e9, fa int32
	var fb, fc, Y, aA, fd, fe, kA, Z, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, cy, fp, fq, fr, bH, fs, ft, aB, kB, cz, bI, fu, fv, fw int32
	var fx, kC, kD, kE, kF, kG, fy, kH, kI, kJ, kK, x, kL, L, fz, fA int32
	var fB, kM, kN, kO, kP, cA, kQ, fC, kR, kS, kT, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, bh, k3, N, fD, k4, k5, fE, k6, k7, bi, fF, fG int32
	var fH, k8, k9, cB, cC, fI, fJ, fK, fL, cD, fM, fN, bj, bk, fO, fP int32
	var fQ, fR, la, bJ, bl, fS, fT, lb, fU, lc, fV, ld, fW, le, fX, bK int32
	var fY, fZ, f0, f1, lf, lg, lh, li, lj, f2, lk, ll, lm, ln, C, O int32
	var f3, lo, lp, lq, lr, cE, ls, f4, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, bm, lF, f5, f6, P, f7, lG, lH, f8, lI, lJ, bn int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, lK, lL, cF, cG, gj, gk int32
	var gl, gm, cH, gn, gp, bo, bp, gq, gr, gs, gt, lM, bL, bq, gu, gv int32
	var lN, gw, lO, gx, lP, cI, lQ, br, gy, gz, lR, lS, lT, lU, lV, gA int32
	var H, lW, lX, cJ, cK, gB, gC, gD, gE, aC, aa, gF, gG, lY, ab, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bM, gS, gT, cL, cM, cN int32
	var cO, cP, cQ, cR, bs, cS, cT, cU, cV, cW, cX, cY, cZ, gU, gV, c0 int32
	var gW, lZ, l2, l3, l4, gX, l5, l6, l7, gY, l8, l9, gZ, ma, y, bN int32
	var c1, mb, mc, s, g0, c2, g1, g2, g3, g4, md, me, g5, mf, mg, g6 int32
	var mh, mi, g7, g8, g9, mj, mk, ha, hb, hc, c3, hd, he, ml, mm, Q int32
	var mn, mo, c4, c5, hf, hg, hh, hi, hj, bt, c6, hk, mp, hl, hm, hn int32
	var mq, mr, ho, hp, ms, mt, R, mu, mv, c7, c8, hq, hr, hs, ht, hu int32
	var bu, c9, hv, mw, hw, hx, hy, bO, hz, mx, my, mz, mA, hA, mB, hB int32
	var mC, mD, z, hC, hD, hE, mE, mF, bP, hF, da, hG, hH, hI, hJ, hK int32
	var bQ, hL, mG, mH, mI, mJ, hM, mK, hN, mL, mM, I, hO, mN, mO, hP int32
	var mP, mQ, mR, A, hQ, hR, mS, mT, mU, mV, hS, hT, hU, hV, mW, mX int32
	var D, mY, hW, db, bR, mZ, m0, m1, hX, S, hY, m2, m3, m4, hZ, bv int32
	var h0, h1, m5, m6, dc, dd, h2, h3, h4, h5, h6, bw, de, h7, bx, h8 int32
	var h9, ia, ib, bS, ic, id, ie, E, df, ig, m7, by, bT, ih, ii, ij int32
	var ik, il, im, in, io, m8, T, U, V, ip, iq, bU, ir, is, it, m9 int32
	var iu, iv, na, nb, nc, ac, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, iw, ix, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, iy, iz, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, iA, iB, b5, b6, b7, b8, b9, ca, cb, cc int32
	var iC, dr, ds, a5, dt, bz, du, dv, dw, dx, dy, dz, dA, iD, iE, iF int32
	var ao, h, i, j, k, l, n, o, p, iG, ap, aq, ar, as, at, au int32
	var av, aw, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, bA int32
	var nd, ne, iY, iZ int64
	var nf float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i3, i7, jp, js, jW, j0, kb, kE, kP, lh, lq, l3, l7, mz, mI, nc
	i0 = m.G0
	b = i0 - 288
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if cd != 0 {
		goto a4
	}
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dB + 15187
	i1 = m.G13
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, dB+57119, b)
	a = m.M
O:
	iX = m.G1
	Fn3081(m, iX+67725, 2039, iX+843)
	a = m.M
	bA = 0
j:
	m.G0 = b + 288
	return bA
a4:
	i4 = m.G5
	if cd == i4 {
		dC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dC + 10089
		i5 = m.G4
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
		i7 = m.Env.PyErr_Format(m, i6, dC+104538, b+16)
		a = m.M
		goto O
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[111])))
	dD = m.Env.PyDict_GetItemWithError(m, cd, i9)
	a = m.M
	if dD != 0 {
		J = dD
		goto a5
	}
	ja = m.G5
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto O
	}
	J = ja
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dE + 1
a6:
	dF = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[112])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[113])))
	jd = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jc, ce, jd)
	a = m.M
	if a6 == 0 {
		goto a7
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dG {
		F = a6
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG + 1
	F = a6
P:
	jh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ji = m.G21
	if jh == ji {
		goto a8
	}
	a7 = F
	dN = b + 260
	dO = -2147483647
	ax = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ax
	dP = 0
	t = Fn3071(m, a7, dN, dO, dP)
	a = m.M
	if ax == dP {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Q:
	if t == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jj = m.G31
	if dU == jj {
		goto ba
	}
	jk = m.G32
	if dU != jk {
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dV != 2 {
		a8 = dV
		goto R
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dX {
		dY = dW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dX + 1
	jl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dY = jl
bc:
	ch = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dZ <= 1073741823 {
		ck = ch
		d6 = dZ
		d7 = bB
		goto S
	}
	a9 = ch
	ba = bB
T:
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		c = a9
		f = ba
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 == 0 {
		ef = a9
		eg = t
		eh = ba
		goto U
	}
	c = a9
	f = ba
k:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bd:
	ej = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	ek = 0
	d = m.Env.PyObject_VectorcallMethod(m, jx, b+256, int32(-2147483646), ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto V
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if d != 0 {
		goto be
	}
	bD = 0
	h = c
	i = 2043
	j = bD
	k = bD
	l = bD
	n = ek
	o = f
	p = bD
a:
	iG = m.G1
	Fn3081(m, iG+67725, i, iG+843)
	a = m.M
	ap = h
	aq = 0
	ar = j
	as = k
	at = l
	au = n
	av = o
	aw = p
q:
	iH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iH {
		goto W
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iI
	if iI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if av == 0 {
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iJ {
		goto r
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iK
	if iK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if ap == 0 {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		goto s
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iN {
		goto t
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iO
	if iO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if ar == 0 {
		goto v
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iR {
		goto v
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iS
	if iS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	if aw == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if au == 0 {
		bA = aq
		goto j
	}
	iV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iV {
		bA = aq
		goto j
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iW
	if iW != 0 {
		bA = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bA = aq
	goto j
p:
	ao = 0
	h = ao
	i = 2040
	j = ao
	k = ao
	l = ao
	n = ao
	o = ao
	p = ao
	goto a
a7:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bf
	}
	je = m.G16
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dH, jf)
	a = m.M
	if jg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dI = Fn3084(m, ce)
	a = m.M
	if dI == 0 {
		goto p
	}
	F = dI
	goto P
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dJ + 1
bg:
	dK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dK + 1
bh:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto X
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	a7 = cf
	dN = b + 256
	dO = 2
	ax = cg
	goto a9
x:
	iD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iD {
		goto Y
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iE
	if iE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Y:
	iF = m.G1
	Fn3081(m, iF+67725, dz, iF+843)
	a = m.M
	ap = dt
	aq = 0
	ar = du
	as = dv
	at = dw
	au = dx
	av = dy
	aw = dA
	goto q
y:
	a5 = 0
	dt = a5
	bz = t
	du = a5
	dv = a5
	dw = a5
	dx = a5
	dy = dr
	dz = ds
	dA = a5
	goto x
l:
	iC = m.G1
	Fn3081(m, iC+67725, b6, iC+843)
	a = m.M
	ap = b5
	aq = 0
	ar = b7
	as = b8
	at = b9
	au = ca
	av = cb
	aw = cc
	goto q
m:
	iA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iA {
		b5 = aW
		b6 = aX
		b7 = aY
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a2
		cc = a4
		goto l
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iB
	if iB != 0 {
		b5 = aW
		b6 = aX
		b7 = aY
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a2
		cc = a4
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	b5 = aW
	b6 = aX
	b7 = aY
	b8 = aZ
	b9 = a0
	ca = a1
	cb = a2
	cc = a4
	goto l
d:
	if aU == 0 {
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aV
		goto l
	}
	aW = aN
	aX = aO
	aY = aP
	aZ = aQ
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	goto m
Z:
	iy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iy {
		aN = bV
		aO = bW
		aP = bX
		aQ = bY
		aR = bZ
		aS = b0
		aT = b1
		aU = b3
		aV = b4
		goto d
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iz
	if iz != 0 {
		aN = bV
		aO = bW
		aP = bX
		aQ = bY
		aR = bZ
		aS = b0
		aT = b1
		aU = b3
		aV = b4
		goto d
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aN = bV
	aO = bW
	aP = bX
	aQ = bY
	aR = bZ
	aS = b0
	aT = b1
	aU = b3
	aV = b4
	goto d
e:
	if aK == 0 {
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		aS = aI
		aT = aJ
		aU = aL
		aV = aM
		goto d
	}
	bV = aD
	bW = aE
	bX = aF
	bY = aG
	bZ = aH
	b0 = aI
	b1 = aJ
	b2 = aK
	b3 = aL
	b4 = aM
	goto Z
f:
	iw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iw {
		aD = ad
		aE = ae
		aF = ag
		aG = ah
		aH = ai
		aI = aj
		aJ = ak
		aK = al
		aL = am
		aM = an
		goto e
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ix
	if ix != 0 {
		aD = ad
		aE = ae
		aF = ag
		aG = ah
		aH = ai
		aI = aj
		aJ = ak
		aK = al
		aL = am
		aM = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aD = ad
	aE = ae
	aF = ag
	aG = ah
	aH = ai
	aI = aj
	aJ = ak
	aK = al
	aL = am
	aM = an
	goto e
aa:
	dq = 0
	if di == dq {
		aD = dg
		aE = dh
		aF = dj
		aG = dk
		aH = dl
		aI = dq
		aJ = dm
		aK = dn
		aL = do
		aM = dp
		goto e
	}
	ad = dg
	ae = dh
	af = di
	ag = dj
	ah = dk
	ai = dl
	aj = dq
	ak = dm
	al = dn
	am = do
	an = dp
	goto f
ab:
	is = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	m9 = Fn3204(m)
	a = m.M
	if m9 != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ir
	iu = m.G1
	if W != 0 {
		goto bj
	}
	iv = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iu + iv
	na = m.G22
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, iu+45284, b+240)
	a = m.M
bi:
	ac = 0
	dg = ac
	dh = 2040
	di = W
	dj = ac
	dk = ac
	dl = ac
	dm = ac
	dn = ac
	do = 0
	dp = ac
	goto aa
ad:
	bU = 0
	ad = c
	ae = er
	af = B
	ag = cn
	ah = iq
	ai = r
	aj = bU
	ak = f
	al = bU
	am = bU
	an = bU
	goto f
c:
	ip = 0
	h = c
	i = T
	j = ip
	k = U
	l = r
	n = V
	o = f
	p = ip
	goto a
ae:
	m8 = m.G5
	h = c
	i = in
	j = e
	k = d
	l = m8
	n = io
	o = f
	p = g
	goto a
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if c0 != 0 {
		goto bl
	}
	gW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW + 15187
	lZ = m.G13
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = m.Env.PyErr_Format(m, l2, gW+57119, b+112)
	a = m.M
	h = c
	i = 2069
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
z:
	gU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gU {
		goto af
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gV
	if gV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	dg = cQ
	dh = cR
	di = cV
	dj = cS
	dk = cT
	dl = cU
	dm = cW
	dn = cX
	do = cY
	dp = cZ
	goto aa
U:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	c = ef
	f = eh
	goto k
bm:
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	jt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(jt)+112))
	W = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if W != 0 {
		goto bn
	}
	ir = 0
	goto ab
ah:
	dr = 0
	ds = 2040
	goto y
bb:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto bm
	}
	goto ah
S:
	*(*int32)(unsafe.Add(a, uint32(ck))) = d6 + 1
	a9 = ck
	ba = d7
	goto T
bo:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d4 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d4 + 1
bp:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= d5 {
		a9 = cj
		ba = bC
		goto T
	}
	ck = cj
	d6 = d5
	d7 = bC
	goto S
R:
	if a8 < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	jm = m.G1
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+104371, b+208)
	a = m.M
	goto ah
ba:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d0 == 2 {
		goto bo
	}
	a8 = d0
	goto R
bq:
	ci = 0
	d1 = 2040
	if a8 < ci {
		dr = ci
		ds = d1
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a8
	d2 = m.G1
	if a8 == 1 {
		goto br
	}
	d3 = 21920
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d2 + d3
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, d2+45284, b+224)
	a = m.M
	dr = ci
	ds = d1
	goto y
br:
	d3 = 104833
	goto bs
bn:
	bb = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bb == 0 {
		ir = 1
		goto ab
	}
	ec = 0
	ju = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	jv = Fn3202(m, ju, 2)
	a = m.M
	if !(ec <= jv) {
		ay = 0
		cQ = ay
		cR = 2040
		bs = bb
		cS = ay
		cT = ay
		cU = ay
		cV = W
		cW = ay
		cX = v
		cY = ec
		cZ = ay
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		c = bb
		f = W
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		c = bb
		f = W
		goto k
	}
	ef = bb
	eg = v
	eh = W
	goto U
be:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bt:
	eo = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	u = 0
	r = m.Env.PyObject_VectorcallMethod(m, jz, b+256, int32(-2147483646), u)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ai
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if r == 0 {
		cm = 0
		h = c
		i = 2044
		j = cm
		k = d
		l = cm
		n = u
		o = f
		p = cm
		goto a
	}
	jA = m.G5
	if d != jA {
		goto bu
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[117])))
	jD = m.G5
	B = Fn3063(m, jC)
	a = m.M
	if B != 0 {
		goto bv
	}
	T = 2047
	U = jD
	V = u
	goto c
aj:
	cP = 0
	if cM == cP {
		aD = c
		aE = cL
		aF = e
		aG = d
		aH = r
		aI = cP
		aJ = f
		aK = cN
		aL = cO
		aM = g
		goto e
	}
	cQ = c
	cR = cL
	bs = cM
	cS = e
	cT = d
	cU = r
	cV = cP
	cW = f
	cX = cN
	cY = cO
	cZ = g
	goto z
bw:
	gx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[112])))
	cI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[118])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cI, lQ)
	a = m.M
	if br == 0 {
		goto bx
	}
	gy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gy {
		H = br
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gy + 1
	H = br
ak:
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lX = m.G21
	if lW == lX {
		goto by
	}
	aC = H
	aa = 0
	gF = b + 260
	gG = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aa
	lY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[119])))
	if ab == 0 {
		gQ = aC
		gR = aa
		goto bA
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gH + 1
bB:
	gI = m.Env.PyObject_Vectorcall(m, aC, gF, gG, ab)
	a = m.M
	if aa == 0 {
		goto A
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gJ {
		goto A
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gK
	if gK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	gL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gL {
		goto al
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gM
	if gM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	gN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gN {
		goto am
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gO
	if gO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	if gI != 0 {
		goto bC
	}
	gP = 0
	gQ = gP
	gR = gP
bA:
	cL = 2059
	cM = gQ
	cN = gR
	cO = 0
	goto aj
bD:
	gh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gh {
		goto an
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gi
	if gi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	lK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lL = m.G21
	if lK == lL {
		goto bE
	}
	cH = 0
	gn = b + 284
	gp = -2147483647
	bo = C
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bp = Fn3071(m, bo, gn, gp, 0)
	a = m.M
	Fn3049(m, cH)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gq {
		goto ao
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gr
	if gr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gs {
		goto ap
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gt
	if gt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ap:
	lM = m.G5
	bL = 2058
	bq = 0
	if bp == bq {
		h = c
		i = bL
		j = e
		k = d
		l = lM
		n = bq
		o = f
		p = g
		goto a
	}
	gu = 0
	Fn3118(m, bp, gu, gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(bp)))
	lN = m.G5
	if 1073741823 < gv {
		h = c
		i = bL
		j = e
		k = d
		l = lN
		n = bq
		o = f
		p = g
		goto a
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gw
	lO = m.G5
	if gw != 0 {
		h = c
		i = bL
		j = e
		k = d
		l = lO
		n = bq
		o = f
		p = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	in = bL
	io = bq
	goto ae
aq:
	gg = 0
	ad = c
	ae = f9
	af = ga
	ag = gb
	ah = gc
	ai = gd
	aj = gg
	ak = f
	al = ge
	am = gg
	an = gf
	goto f
bu:
	cr = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if cr != 0 {
		goto bG
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eK + 15187
	jU = m.G13
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eK+57119, b+32)
	a = m.M
	T = 2050
	U = d
	V = u
	goto c
bv:
	jE = m.G1
	bE = m.Env.PyObject_Repr(m, J)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[120])))
	er = 2047
	cn = 0
	jG = m.G5
	if bE == cn {
		iq = jG
		goto ad
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jI = m.G27
	if jH == jI {
		K = bE
		goto bH
	}
	jJ = m.G5
	es = Fn3229(m, bE, jF)
	a = m.M
	if es == 0 {
		iq = jJ
		goto ad
	}
	K = es
bH:
	et = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
	eu = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jN = m.G5
	bc = Fn3230(m, b+256, 3, jM+47, eu<<25>>31+int32(uint32(eu)>>2)&7)
	a = m.M
	if bc == 0 {
		f9 = er
		ga = B
		gb = cn
		gc = jN
		gd = r
		ge = K
		gf = 0
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jP = m.G21
	if jO == jP {
		goto bI
	}
	eB = -2147483647
	bd = B
	eC = b + 284
	cq = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bc
	be = Fn3071(m, bd, eC, eB, 0)
	a = m.M
	Fn3049(m, cq)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		goto as
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE
	if eE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
as:
	eF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eF {
		goto at
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eG
	if eG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
at:
	jQ = m.G5
	bF = 2047
	bf = 0
	if be == bf {
		T = bF
		U = jQ
		V = bf
		goto c
	}
	eH = 0
	Fn3118(m, be, eH, eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	jR = m.G5
	if 1073741823 < eI {
		T = bF
		U = jR
		V = bf
		goto c
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	jS = m.G5
	if eJ != 0 {
		T = bF
		U = jS
		V = bf
		goto c
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	jT = m.G5
	T = bF
	U = jT
	V = bf
	goto c
bI:
	co = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ex {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ex + 1
bK:
	ey = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ey + 1
bL:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto au
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	eB = 2
	bd = co
	eC = b + 280
	cq = cp
	goto bJ
bG:
	jX = m.G5
	if cr == jX {
		eL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eL + 10089
		jY = m.G4
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
		j0 = m.Env.PyErr_Format(m, jZ, eL+104538, b+48)
		a = m.M
		T = 2050
		U = d
		V = u
		goto c
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[123])))
	eM = m.Env.PyDict_GetItemWithError(m, cr, j2)
	a = m.M
	if eM != 0 {
		e = eM
		goto av
	}
	j3 = m.G5
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		e = j3
		goto av
	}
	T = 2050
	U = d
	V = u
	goto c
av:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		ct = cs
		goto bM
	}
	eN = cs + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	ct = eN
bM:
	j5 = m.G5
	if e == j5 {
		goto bN
	}
	if 1073741823 < ct {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ct + 1
bO:
	eO = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	eP = m.Env.PyObject_VectorcallMethod(m, j7, b+256, int32(-2147483646), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if eP != 0 {
		g = eP
		goto B
	}
	eS = 0
	h = c
	i = 2051
	j = e
	k = d
	l = r
	n = eS
	o = f
	p = eS
	goto a
B:
	j8 = m.G5
	if r != j8 {
		goto bP
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G != 0 {
		goto bQ
	}
	eW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW + 7178
	j9 = m.G13
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, eW+57119, b+64)
	a = m.M
	kc = m.G5
	h = c
	i = 2053
	j = e
	k = d
	l = kc
	n = u
	o = f
	p = g
	goto a
bN:
	eT = m.G5
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < eU {
		g = eT
		goto B
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = eU + 1
	g = eV
	goto B
bR:
	fV = m.Env.PyObject_Size(m, d)
	a = m.M
	ld = m.G5
	fW = 2056
	if fV != -1 {
		goto bS
	}
	h = c
	i = fW
	j = e
	k = d
	l = ld
	n = 0
	o = f
	p = g
	goto a
bT:
	cA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kQ = m.G27
	if cA != kQ {
		goto bU
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		N = L
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fC + 1
	kR = *(*int32)(unsafe.Add(a, uint32(q)+52))
	bh = kR
C:
	k3 = m.G5
	if bh != 0 {
		N = bh
		goto ax
	}
	aW = c
	aX = 2055
	aY = e
	aZ = d
	a0 = k3
	a1 = 0
	a2 = f
	a3 = x
	a4 = g
	goto m
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	kM = m.G1
	kN = m.G13
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, kM+57119, b+192)
	a = m.M
	aW = c
	aX = fz
	aY = e
	aZ = d
	a0 = r
	a1 = 0
	a2 = f
	a3 = fB
	a4 = g
	goto m
D:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cz
	if bI == 0 {
		goto E
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	fw = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if fw != 0 {
		goto bV
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx + 20993
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, fx+57119, b+80)
	a = m.M
	kF = m.G5
	h = c
	i = 2054
	j = e
	k = d
	l = kF
	n = u
	o = f
	p = g
	goto a
h:
	kB = m.G5
	if aB != 0 {
		cz = aB
		goto D
	}
	h = c
	i = 2053
	j = e
	k = d
	l = kB
	n = u
	o = f
	p = g
	goto a
F:
	kt = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bG != 0 {
		goto bW
	}
	fz = 2061
	fA = kt + 47858
	fB = w
	goto ay
bX:
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eZ != 0 {
		goto bY
	}
	e6 = e5
bZ:
	ks = m.Env.PyLong_FromLong(m, e6+1)
	a = m.M
	aB = ks
	goto h
bP:
	e1 = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[112])))
	cv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[126])))
	ko = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cv, ko)
	a = m.M
	if bg == 0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e2 {
		w = bg
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e2 + 1
	w = bg
	goto F
bQ:
	eX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kd = m.G28
	ke = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[127])))
	if eX != kd {
		goto b1
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cu&1 == 0 {
		goto b2
	}
	eY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eY {
		cz = az
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eY + 1
	cz = az
	goto D
b1:
	kk = m.G29
	if eX != kk {
		goto b3
	}
	nf = *(*float64)(unsafe.Add(a, uint32(G)+8))
	kl = m.Env.PyFloat_FromDouble(m, base.F64_add(nf, float64(1)))
	a = m.M
	aB = kl
	goto h
b2:
	eZ = cu & 2
	e0 = int32(uint32(cu) >> 3)
	if e0 == 1 {
		goto bX
	}
	if e0 != 2 {
		goto b4
	}
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	iY = nd<<30 | ne
	if eZ != 0 {
		goto b5
	}
	iZ = iY
b6:
	kf = m.Env.PyLong_FromLongLong(m, iZ+1)
	a = m.M
	aB = kf
	goto h
b4:
	kg = m.G28
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+48))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, G, az)
	a = m.M
	aB = kj
	goto h
b5:
	iZ = 0 - iY
	goto b6
b3:
	km = m.Env.PyNumber_InPlaceAdd(m, G, az)
	a = m.M
	aB = km
	goto h
b0:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto az
	}
	kp = m.G16
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, e3, kq)
	a = m.M
	if kr != 0 {
		goto b7
	}
	h = c
	i = 2061
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
az:
	e4 = Fn3084(m, cv)
	a = m.M
	if e4 != 0 {
		w = e4
		goto F
	}
	h = c
	i = 2061
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bY:
	e6 = 0 - e5
	goto bZ
bW:
	ku = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[128])))
	kv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if e8 == 0 {
		goto b8
	}
	kw = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, bG, e7)
	a = m.M
	X = kw
b9:
	if X != 0 {
		goto ca
	}
	aW = c
	aX = 2061
	aY = e
	aZ = d
	a0 = r
	a1 = 0
	a2 = f
	a3 = w
	a4 = g
	goto m
b8:
	kx = m.Env.PyObject_GetAttr(m, bG, e7)
	a = m.M
	X = kx
	goto b9
ca:
	ky = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kz = m.G21
	if ky == kz {
		goto cb
	}
	Y = 0
	aA = w
	fd = b + 256 | 4
	fe = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Y
	kA = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[129])))
	if Z == 0 {
		fp = Y
		fq = X
		fr = aA
		goto cd
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff + 1
ce:
	fg = m.Env.PyObject_Vectorcall(m, aA, fd, fe, Z)
	a = m.M
	if Y == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aB
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	fn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	if fg != 0 {
		goto cf
	}
	cy = 0
	fp = cy
	fq = cy
	fr = cy
cd:
	cL = 2061
	cM = fp
	cN = fq
	cO = fr
	goto aj
cb:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e9 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e9 + 1
cg:
	fa = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fa {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fa + 1
ch:
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto aD
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	Y = cx
	aA = cw
	fd = b + 256
	fe = 3
	goto cc
cf:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fg
	if bH == 0 {
		goto H
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fs {
		goto H
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ft
	if ft != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 1
	goto g
bV:
	kG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fy = Fn3251(m, kG, fw)
	a = m.M
	kH = m.G5
	if !(0 <= fy) {
		h = c
		i = 2054
		j = e
		k = d
		l = kH
		n = 0
		o = f
		p = g
		goto a
	}
	if fy == 0 {
		goto bR
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[117])))
	kK = m.G5
	x = Fn3063(m, kJ)
	a = m.M
	if x == 0 {
		h = c
		i = 2055
		j = e
		k = d
		l = kK
		n = 0
		o = f
		p = g
		goto a
	}
	kL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if L != 0 {
		goto bT
	}
	fz = 2055
	fA = kL + 20993
	fB = x
	goto ay
ax:
	fD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	fE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	k7 = m.G5
	bi = Fn3230(m, b+256, 3, k6+46, fE<<25>>31+int32(uint32(fE)>>2)&7)
	a = m.M
	if bi != 0 {
		goto ci
	}
	fF = 0
	cQ = c
	cR = 2055
	bs = N
	cS = e
	cT = d
	cU = k7
	cV = fF
	cW = f
	cX = fF
	cY = x
	cZ = g
	goto z
bU:
	kS = m.G28
	if cA == kS {
		kT = m.G28
		kU = *(*int32)(unsafe.Add(a, uint32(kT)+44))
		kV = m.T0[kU].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kV
		goto C
	}
	kW = m.G29
	if cA == kW {
		kX = m.G29
		kY = *(*int32)(unsafe.Add(a, uint32(kX)+44))
		kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kZ
		goto C
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[120])))
	k2 = m.Env.PyObject_Format(m, L, k1)
	a = m.M
	bh = k2
	goto C
ci:
	fG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G21
	if k8 == k9 {
		goto cj
	}
	cD = 0
	fM = b + 284
	fN = -2147483647
	bj = x
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bi
	bk = Fn3071(m, bj, fM, fN, 0)
	a = m.M
	Fn3049(m, cD)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	la = m.G5
	bJ = 2055
	bl = 0
	if bk == bl {
		h = c
		i = bJ
		j = e
		k = d
		l = la
		n = bl
		o = f
		p = g
		goto a
	}
	fS = 0
	Fn3118(m, bk, fS, fS)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bk)))
	lb = m.G5
	if 1073741823 < fT {
		h = c
		i = bJ
		j = e
		k = d
		l = lb
		n = bl
		o = f
		p = g
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU
	lc = m.G5
	if fU != 0 {
		h = c
		i = bJ
		j = e
		k = d
		l = lc
		n = bl
		o = f
		p = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	in = bJ
	io = bl
	goto ae
cj:
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fI {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fI + 1
cl:
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fJ + 1
cm:
	fK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fK {
		goto aH
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fL
	if fL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	cD = cC
	fM = b + 280
	fN = 2
	bj = cB
	goto ck
bS:
	le = m.G5
	fX = m.Env.PyLong_FromSsize_t(m, fV)
	a = m.M
	if fX == 0 {
		h = c
		i = fW
		j = e
		k = d
		l = le
		n = 0
		o = f
		p = g
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fX
	if bK == 0 {
		goto I
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if f0 == 0 {
		f1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 48249
		lf = m.G13
		lg = *(*int32)(unsafe.Add(a, uint32(lf)))
		lh = m.Env.PyErr_Format(m, lg, f1+57119, b+96)
		a = m.M
		li = m.G5
		h = c
		i = 2057
		j = e
		k = d
		l = li
		n = 0
		o = f
		p = g
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	f2 = Fn3251(m, lj, f0)
	a = m.M
	lk = m.G5
	if !(0 <= f2) {
		h = c
		i = 2057
		j = e
		k = d
		l = lk
		n = 0
		o = f
		p = g
		goto a
	}
	if f2 == 0 {
		goto bw
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[117])))
	ln = m.G5
	C = Fn3063(m, lm)
	a = m.M
	if C == 0 {
		h = c
		i = 2058
		j = e
		k = d
		l = ln
		n = 0
		o = f
		p = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if O != 0 {
		goto cn
	}
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3 + 48249
	lo = m.G13
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_Format(m, lp, f3+57119, b+176)
	a = m.M
	lr = m.G5
	f5 = lr
co:
	f6 = 0
	bV = c
	bW = 2058
	bX = e
	bY = d
	bZ = f5
	b0 = f6
	b1 = f
	b2 = C
	b3 = f6
	b4 = g
	goto Z
aI:
	f7 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = P
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lJ = m.G5
	bn = Fn3230(m, b+256, 3, lI+38, f8<<25>>31+int32(uint32(f8)>>2)&7)
	a = m.M
	if bn != 0 {
		goto bD
	}
	f9 = 2058
	ga = P
	gb = e
	gc = d
	gd = lJ
	ge = C
	gf = g
	goto aq
cn:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ls = m.G27
	if cE != ls {
		goto cp
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f4 {
		P = O
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = f4 + 1
	lt = *(*int32)(unsafe.Add(a, uint32(q)+48))
	bm = lt
J:
	lF = m.G5
	if bm != 0 {
		P = bm
		goto aI
	}
	f5 = lF
	goto co
cp:
	lu = m.G28
	if cE == lu {
		lv = m.G28
		lw = *(*int32)(unsafe.Add(a, uint32(lv)+44))
		lx = m.T0[lw].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lx
		goto J
	}
	ly = m.G29
	if cE == ly {
		lz = m.G29
		lA = *(*int32)(unsafe.Add(a, uint32(lz)+44))
		lB = m.T0[lA].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lB
		goto J
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[120])))
	lE = m.Env.PyObject_Format(m, O, lD)
	a = m.M
	bm = lE
	goto J
bE:
	cF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gj + 1
cq:
	gk = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gk {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gk + 1
cr:
	gl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gl {
		goto aJ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gm
	if gm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	cH = cG
	gn = b + 280
	gp = 2
	bo = cF
	goto bF
bx:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto aK
	}
	lR = m.G16
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.G5
	lU = m.Env.PyErr_GivenExceptionMatches(m, gz, lS)
	a = m.M
	if lU != 0 {
		goto cs
	}
	h = c
	i = 2059
	j = e
	k = d
	l = lT
	n = 0
	o = f
	p = g
	goto a
aK:
	lV = m.G5
	gA = Fn3084(m, cI)
	a = m.M
	if gA != 0 {
		H = gA
		goto ak
	}
	h = c
	i = 2059
	j = e
	k = d
	l = lV
	n = 0
	o = f
	p = g
	goto a
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
by:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gB {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gB + 1
ct:
	gC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gC + 1
cu:
	gD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gD {
		goto aL
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gE
	if gE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	aC = cJ
	aa = cK
	gF = b + 256
	gG = 2
	goto bz
bC:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gI
	if bM == 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto g
bl:
	l4 = m.G5
	if c0 == l4 {
		gX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gX + 10089
		l5 = m.G4
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
		l7 = m.Env.PyErr_Format(m, l6, gX+104538, b+128)
		a = m.M
		h = c
		i = 2069
		j = e
		k = d
		l = r
		n = u
		o = f
		p = g
		goto a
	}
	gY = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[134])))
	l9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[135])))
	gZ = m.Env.PyDict_GetItemWithError(m, c0, l9)
	a = m.M
	if gZ != 0 {
		y = gZ
		goto aM
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		y = l8
		goto aM
	}
	h = c
	i = 2069
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 1
	if bN == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 2
aN:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c1
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = y
	s = m.Env.PyObject_VectorcallMethod(m, mc, b+256, int32(-2147483647), c1)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto K
	}
	c2 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		g2 = c2
		goto cv
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g1 {
		goto K
	}
	g2 = g1
cv:
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g3
	if g3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if s == 0 {
		h = c
		i = 2069
		j = e
		k = d
		l = r
		n = c1
		o = f
		p = g
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g4 + 1
cw:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[137])))
	g5 = Fn3350(m, s, me)
	a = m.M
	if g5 < 0 {
		goto L
	}
	if g5 != 0 {
		goto aO
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[138])))
	g6 = Fn3350(m, s, mg)
	a = m.M
	if g6 < 0 {
		goto L
	}
	if g6 != 0 {
		goto aO
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[134])))
	g7 = Fn3350(m, s, mi)
	a = m.M
	if g7 < 0 {
		goto L
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g8 {
		goto aP
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	if g9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aP:
	if g7 != 0 {
		goto n
	}
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[139])))
	ha = Fn3350(m, s, mk)
	a = m.M
	if 0 <= ha {
		goto cx
	}
	h = c
	i = 2074
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
L:
	dt = c
	bz = s
	du = e
	dv = d
	dw = r
	dx = s
	dy = f
	dz = 2071
	dA = g
	goto x
aQ:
	ad = c
	ae = hW
	af = D
	ag = e
	ah = d
	ai = r
	aj = s
	ak = f
	al = 0
	am = db
	an = g
	goto f
i:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = by
	if bT == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ih {
		goto M
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ii
	if ii != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
M:
	ij = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		im = ij
		goto cy
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	im = il
cy:
	ap = c
	aq = im
	ar = e
	as = d
	at = r
	au = s
	av = f
	aw = g
	goto q
aR:
	m7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = m7
	goto i
cx:
	if ha == 0 {
		goto cz
	}
	he = 2075
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[140])))
	Q = Fn3063(m, mm)
	a = m.M
	if Q == 0 {
		E = he
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mo = m.G21
	if mn == mo {
		goto cA
	}
	hj = b + 260
	bt = Q
	c6 = 0
	hk = -2147483647
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	mp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mp
	hl = Fn3071(m, bt, hj, hk, 0)
	a = m.M
	Fn3049(m, c6)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hm {
		goto aS
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hn
	if hn != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	if hl == 0 {
		E = he
		goto b
	}
	by = hl
	goto i
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hd {
		by = c3
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hd + 1
	goto aR
aO:
	hb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hb {
		goto n
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hc
	if hc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto n
cC:
	df = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ig {
		by = df
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ig + 1
	goto aR
b:
	h = c
	i = E
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cz:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[141])))
	ho = Fn3350(m, s, mr)
	a = m.M
	if 0 <= ho {
		goto cD
	}
	h = c
	i = 2077
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cA:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hf {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hf + 1
cE:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hg + 1
cF:
	hh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hh {
		goto aT
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hi
	if hi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aT:
	hj = b + 256
	bt = c4
	c6 = c5
	hk = 2
	goto cB
cD:
	if ho == 0 {
		goto cG
	}
	hp = 2078
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[142])))
	R = Fn3063(m, mt)
	a = m.M
	if R == 0 {
		E = hp
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mv = m.G21
	if mu == mv {
		goto cH
	}
	hu = b + 260
	bu = R
	c9 = 0
	hv = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	mw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mw
	hw = Fn3071(m, bu, hu, hv, 0)
	a = m.M
	Fn3049(m, c9)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hx {
		goto aU
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hy
	if hy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aU:
	if hw == 0 {
		E = hp
		goto b
	}
	by = hw
	goto i
cG:
	bO = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bO != 0 {
		goto cJ
	}
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hz + 47858
	mx = m.G13
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, hz+57119, b+144)
	a = m.M
	h = c
	i = 2081
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cH:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hq {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hq + 1
cK:
	hr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hr {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hr + 1
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hs {
		goto aV
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ht
	if ht != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	hu = b + 256
	bu = c7
	c9 = c8
	hv = 2
	goto cI
cJ:
	mA = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[143])))
	mB = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if hB == 0 {
		goto cM
	}
	mC = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, bO, hA)
	a = m.M
	z = mC
cN:
	hC = 2081
	if z == 0 {
		E = hC
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	hE = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	bP = m.Env.PyObject_VectorcallMethod(m, mF, b+256, int32(-2147483645), int32(0))
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		goto N
	}
	da = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		hH = da
		goto cP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hG {
		goto N
	}
	hH = hG
cP:
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hI
	if hI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if bP == 0 {
		E = hC
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hJ {
		goto aW
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hK
	if hK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bQ != 0 {
		goto cQ
	}
	hL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hL + 47858
	mG = m.G13
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, hL+57119, b+160)
	a = m.M
	h = c
	i = 2082
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cM:
	mD = m.Env.PyObject_GetAttr(m, bO, hA)
	a = m.M
	z = mD
	goto cN
cQ:
	mJ = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[128])))
	mK = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hN == 0 {
		goto cR
	}
	mL = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, bQ, hM)
	a = m.M
	I = mL
cS:
	if I != 0 {
		goto cT
	}
	h = c
	i = 2082
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cR:
	mM = m.Env.PyObject_GetAttr(m, bQ, hM)
	a = m.M
	I = mM
	goto cS
cT:
	hO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mN = m.G11
	mO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[146])))
	if hO == mN {
		goto cU
	}
	mP = m.G33
	if hO != mP {
		goto cV
	}
cU:
	mQ = Fn3334(m, I, hP)
	a = m.M
	A = mQ
cW:
	if A != 0 {
		goto cX
	}
	dt = c
	bz = I
	du = e
	dv = d
	dw = r
	dx = s
	dy = f
	dz = 2082
	dA = g
	goto x
cV:
	mR = m.Env.PyObject_GetItem(m, I, hP)
	a = m.M
	A = mR
	goto cW
cX:
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hQ {
		goto aX
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hR
	if hR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	mS = m.G9
	if A == mS {
		goto aY
	}
	mT = m.G10
	if A == mT {
		goto aY
	}
	mU = m.G5
	if A != mU {
		goto cY
	}
aY:
	mV = m.G9
	hT = base.B2i32(A == mV)
cZ:
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto aZ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	if hT == 0 {
		goto cC
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[117])))
	D = Fn3063(m, mX)
	a = m.M
	if D != 0 {
		goto c0
	}
	h = c
	i = 2083
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cY:
	hS = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= hS {
		hT = hS
		goto cZ
	}
	aN = c
	aO = 2082
	aP = e
	aQ = d
	aR = r
	aS = s
	aT = f
	aU = A
	aV = g
	goto d
c0:
	mY = m.G1
	hW = 2083
	db = 0
	bR = m.Env.PyObject_Repr(m, s)
	a = m.M
	if bR == db {
		goto aQ
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[120])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m1 = m.G27
	if m0 == m1 {
		S = bR
		goto c1
	}
	hX = Fn3229(m, bR, mZ)
	a = m.M
	if hX == 0 {
		goto aQ
	}
	S = hX
c1:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = S
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bv = Fn3230(m, b+256, 3, m4+36, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
	a = m.M
	if bv == 0 {
		ad = c
		ae = hW
		af = D
		ag = e
		ah = d
		ai = r
		aj = s
		ak = f
		al = S
		am = db
		an = g
		goto f
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a0:
	m5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m6 = m.G21
	if m5 == m6 {
		goto c2
	}
	h6 = b + 284
	bw = D
	de = 0
	h7 = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bv
	bx = Fn3071(m, bw, h6, h7, 0)
	a = m.M
	Fn3049(m, de)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h8 {
		goto a1
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h9
	if h9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a1:
	ia = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ia {
		goto a2
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ib
	if ib != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a2:
	bS = 2083
	if bx == 0 {
		E = bS
		goto b
	}
	ic = 0
	Fn3118(m, bx, ic, ic)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < id {
		E = bS
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ie
	if ie != 0 {
		E = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	E = bS
	goto b
c2:
	dc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h2 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h2 + 1
c4:
	h3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < h3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = h3 + 1
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h4 {
		goto a3
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h5
	if h5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	h6 = b + 280
	bw = dc
	de = dd
	h7 = 2
	goto c3
bj:
	iv = 104833
	goto bk
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hA, b, bV, hB, bW, bX, cQ, bY, cR, bZ, cS, b0, cT, hC, hD, cU int32
	var hE, a3, cV, a4, cW, hF, cX, hG, cY, a5, hH, b1, hI, b2, a6, cZ int32
	var c0, a7, c1, b3, b4, b5, c2, b6, c3, hJ, a8, c4, b7, hK, c5, hL int32
	var c6, aK, hM, c7, c8, hN, hO, hP, e, n, h, j, a9, c9, hQ, hR int32
	var aL, da, db, dc, hS, dd, de, df, b8, hT, hU, v, dg, dh, hV, di int32
	var hW, dj, dk, hX, hY, hZ, dl, h0, dm, h1, ba, dn, do, av, dp, dq int32
	var h2, h3, h4, aw, dr, h5, ds, dt, h6, h7, h8, h9, ia, ib, ic, du int32
	var dv, dw, dx, id, ie, dy, aM, dz, dA, ig, dB, dC, ih, ii, ij, dD int32
	var ik, il, dE, dF, dG, dH, im, b9, ax, in, dI, dJ, dK, dL, io, dM int32
	var dN, ip, dO, dP, ca, aN, dQ, y, aO, iq, cb, dR, ir, is, aP, it int32
	var cc, dS, iu, iv, bb, iw, dT, ix, dU, iy, iz, f, iA, bc, iB, dV int32
	var iC, dW, iD, iE, g, iF, cd, dX, aQ, iG, i, d, l, k, aR, aS int32
	var iH, dY, dZ, d0, p, iI, d1, iJ, aj, d2, d3, iK, d4, d5, ce, cf int32
	var d6, w, d7, d8, aT, d9, ea, eb, iL, ec, ed, q, ee, iM, iN, ay int32
	var az, ef, eg, cg, ch, eh, ei, ak, bd, I, be, aA, ej, ek, el, em int32
	var iO, en, x, iP, eo, ep, eq, er, es, iQ, iR, iS, iT, iU, et, eu int32
	var J, o, z, ev, ew, A, B, aB, iV, ci, al, iW, ex, cj, ey, ck int32
	var ez, iX, eA, eB, iY, iZ, aC, aD, eC, eD, cl, cm, eE, eF, bf, am int32
	var K, bg, c, eG, eH, eI, eJ, L, i0, N, eK, eL, r, i1, eM, eN int32
	var i2, cn, eO, aE, i3, i4, eP, eQ, eR, eS, eT, i5, i6, i7, eU, eV int32
	var eW, eX, i8, aU, co, eY, eZ, aF, i9, ja, bh, e0, e1, cp, jb, e2 int32
	var e3, e4, bi, e5, e6, e7, bj, e8, e9, fa, bk, fb, fc, cq, jc, fd int32
	var jd, fe, an, O, je, ff, jf, jg, jh, ji, jj, cr, jk, fg, fh, cs int32
	var jl, fi, ct, fj, jm, jn, cu, jo, cv, fk, fl, cw, fm, fn, fo, bl int32
	var fp, fq, fr, bm, jp, fs, bn, bo, ft, fu, fv, fw, fx, fy, fz, bp int32
	var jq, bq, br, fA, fB, fC, fD, fE, fF, fG, P, Q, R, S, fH, bs int32
	var jr, bt, bu, fI, fJ, fK, fL, fM, fN, T, U, fO, cx, fP, fQ, js int32
	var fR, fS, jt, ju, fT, fU, aG, jv, fV, fW, jw, jx, cy, aV, fX, fY int32
	var jy, fZ, f0, C, s, V, W, D, E, aH, bv, bw, f1, f2, f3, bx int32
	var f4, f5, f6, by, f7, f8, f9, F, cz, jz, ga, gb, gc, cA, gd, aW int32
	var ge, cB, gf, G, cC, H, gg, jA, jB, gh, jC, jD, jE, gi, gj, aI int32
	var gk, aX, jF, jG, gl, aY, gm, gn, gp, gq, gr, gs, gt, gu, bz, gv int32
	var gw, gx, gy, gz, gA, aJ, bA, bB, jH, jI, bC, gB, gC, gD, gE, gF int32
	var gG, gH, bD, gI, bE, gJ, gK, gL, gM, gN, gO, bF, gP, gQ, gR, bG int32
	var gS, gT, jJ, bH, jK, gU, gV, jL, jM, bI, cD, cE, cF, X, Y, Z int32
	var aa, aZ, cG, a0, cH, cI, cJ, cK, cL, cM, cN, cO, cP, gW, ab, ac int32
	var ad, t, ae, af, ag, ah, ai, bJ, gX, gY, bK, gZ, g0, bL, g1, g2 int32
	var g3, g4, jN, ao, ap, aq, u, ar, as, at, au, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, bM, hh, hi, bN, hj, hk, bO, hl, hm int32
	var bP, hn, ho, hp, bQ, jO, jP, jQ, bR, hq, hr, bS, hs, ht, bT, hu int32
	var hv, bU, hw, hx, hy, a1, a2 int32
	var hz, jR, jS int64
	var jT float64
	_, _, _, _ = hM, hP, jI, jQ
	hA = m.G0
	b = hA - 144
	m.G0 = b
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hz
	bV = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	jR = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	if l3 == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW < 0 {
		goto n
	}
	if bW == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 64707
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 21920
	hM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bg
	}
	c7 = aK + 5130
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	if l2 < 2 {
		goto bi
	}
	c8 = 4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	hN = m.G12
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, aK+104287, b)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS == 0 {
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hs {
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ht
	if ht != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT == 0 {
		goto p
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hu {
		goto p
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hv
	if hv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bU == 0 {
		goto q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hw {
		goto q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hx
	if hx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
q:
	hy = m.G1
	Fn4766(m, hy+64693, 434, hy+922)
	a = m.M
	a1 = 0
	a2 = b
g:
	m.G0 = a2 + 144
	return a1
n:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR == 0 {
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hq {
		goto f
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hr
	if hr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 64707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 21920
	jO = m.G12
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, bQ+104287, b+32)
	a = m.M
	goto n
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto aB
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	hS = m.G1
	if aL != 0 {
		goto bl
	}
	X = 0
	Y = dc
	Z = hS + 922
	aa = 435
b:
	aZ = 0
	ab = X
	ac = aZ
	ad = aZ
	t = Y
	ae = Z
	af = aa
	ag = aZ
	ah = aZ
	ai = aZ
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gX {
		goto r
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gY
	if gY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bK == 0 {
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gZ {
		goto s
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g0
	if g0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g1 {
		goto t
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g2
	if g2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g3 {
		goto u
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g4
	if g4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	jN = m.G1
	Fn4766(m, jN+64693, af, ae)
	a = m.M
	ao = ab
	ap = 0
	aq = ac
	u = b
	ar = ad
	as = ag
	at = ah
	au = ai
v:
	if at == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	if ar == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
x:
	if as == 0 {
		goto y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g9 {
		goto y
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ha
	if ha != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hb {
		goto z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hc
	if hc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hd {
		goto A
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = he
	if he != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if ao == 0 {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if bM == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if bN == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
D:
	bO = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if bO == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
E:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if bP == 0 {
		a1 = ap
		a2 = u
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		a1 = ap
		a2 = u
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		a1 = ap
		a2 = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a1 = ap
	a2 = u
	goto g
av:
	b2 = 0
	switch l2 + -2 {
	case 0:
		b3 = b2
		b4 = b2
		goto aC
	case 1:
		c0 = b2
		goto aD
	case 2:
		goto bm
	default:
		goto bf
	}
aw:
	hC = m.G1
	hD = Fn4845(m, l3, l1+l2<<2, b+64, b+96, l2, bW, hC+64707)
	a = m.M
	if hD < 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cU != 0 {
		a4 = cU
		goto bn
	}
	hE = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[152])))
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = a3
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cW != 0 {
		a5 = cW
		goto bp
	}
	hF = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < cX {
		goto bq
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = cX + 1
bq:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	a5 = cY
bp:
	if 1 < uint32(l2) {
		e = a5
		n = a4
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hH == 0 {
		hp = l2
		goto aA
	}
	b1 = l2 + 1
	if b1 == 2 {
		e = a5
		n = a4
		goto e
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+96+b1<<2)))
	if hI == 0 {
		hp = b1
		goto aA
	}
	e = a5
	n = a4
	goto e
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cT + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0
	goto aw
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	goto ax
az:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cR {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cR + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	goto ay
be:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cQ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	goto az
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < c3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = c3 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	if b4 != 0 {
		b7 = b4
		goto bx
	}
	hJ = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[152])))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	b7 = a8
bx:
	if b3 != 0 {
		e = b3
		n = b7
		goto e
	}
	hK = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < c5 {
		goto bz
	}
	hL = m.G5
	*(*int32)(unsafe.Add(a, uint32(hL))) = c5 + 1
bz:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6
	e = c6
	n = b7
	goto e
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c1 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	b3 = c0
	b4 = a7
	goto aC
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cZ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cZ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	c0 = a6
	goto aD
bg:
	c7 = aK + 5883
	goto bh
bi:
	c8 = 2
	goto bj
F:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = gW
	ab = cH
	ac = cJ
	ad = cK
	t = gW
	ae = cL
	af = cM
	ag = cN
	ah = cO
	ai = cP
	goto c
G:
	a0 = 0
	cH = dr
	cI = b + 140
	cJ = a0
	cK = a0
	cL = cG
	cM = 437
	cN = a0
	cO = a0
	cP = a0
	goto F
bl:
	dd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dd {
		goto aE
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = de
	if de != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = df + 1
bC:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	v = m.Env.PyObject_VectorcallMethod(m, hU, b+64, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto aF
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hV = m.G1
	di = 436
	if v == 0 {
		X = 0
		Y = b8
		Z = hV + 922
		aa = di
		goto b
	}
	hW = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[152])))
	if v != dj {
		goto bD
	}
	ba = 1
H:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto aG
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = do
	if do != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	if ba == av {
		goto bE
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	h3 = m.G22
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	aw = Fn4772(m, h4, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	if aw != 0 {
		goto bF
	}
	X = 0
	Y = av
	Z = dq + 922
	aa = 437
	goto b
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hX = m.G28
	if dk == hX {
		hY = *(*int32)(unsafe.Add(a, uint32(v)+8))
		ba = hY & 1
		goto H
	}
	hZ = m.G29
	if dk == hZ {
		jT = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ba = base.F64_eq(jT, float64(0))
		goto H
	}
	dl = 0
	h0 = m.Env.PyObject_RichCompare(m, v, dj, int32(2))
	a = m.M
	dm = Fn4855(m, h0)
	a = m.M
	h1 = m.G1
	if dl <= dm {
		ba = dm
		goto H
	}
	X = 0
	Y = dl
	Z = h1 + 922
	aa = di
	goto b
bE:
	h8 = m.G9
	if n == h8 {
		goto aH
	}
	h9 = m.G10
	if n == h9 {
		goto aH
	}
	ia = m.G5
	if n != ia {
		goto bG
	}
aH:
	ib = m.G9
	dw = base.B2i32(n == ib)
bH:
	if dw == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dx + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	dy = 0
	aM = m.Env.PyObject_VectorcallMethod(m, ie, b+64, int32(-2147483646), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ig = m.G1
	if aM != 0 {
		goto bJ
	}
	cD = dy
	cE = ig + 922
	cF = 439
aK:
	X = cD
	Y = 0
	Z = cE
	aa = cF
	goto b
bF:
	dr = 0
	Fn4865(m, aw, dr)
	a = m.M
	h5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if !(ds <= 1073741823) {
		cG = h5 + 922
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	h6 = m.G1
	if dt != 0 {
		cG = h6 + 922
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	h7 = m.G1
	cG = h7 + 922
	goto G
bG:
	ic = m.G1
	du = 0
	dv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if du <= dv {
		dw = dv
		goto bH
	}
	cD = du
	cE = ic + 922
	cF = 438
	goto aK
aI:
	ih = m.G5
	ii = m.G10
	ij = m.G9
	dD = base.B2i32(e == ij) | (base.B2i32(e == ii) | base.B2i32(e == ih))
	if dD != 1 {
		goto bK
	}
	ik = m.G9
	dG = base.B2i32(e == ik)
bL:
	if dG == 0 {
		goto bM
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	im = m.G1
	b9 = 440
	ax = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	if ax != 0 {
		goto bO
	}
	X = 0
	Y = av
	Z = im + 922
	aa = b9
	goto b
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto aI
bK:
	il = m.G1
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bL
	}
	cD = dE
	cE = il + 922
	cF = 440
	goto aK
I:
	it = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[152])))
	dS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dS {
		bb = cc
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dS + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[152])))
	bb = iv
bP:
	iw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[156])))
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dU == 0 {
		goto bQ
	}
	iy = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, h, dT)
	a = m.M
	f = iy
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	iA = m.G1
	if f != 0 {
		goto bS
	}
	bc = 0
	ab = bc
	ac = bc
	ad = bb
	t = av
	ae = iA + 922
	af = 443
	ag = bc
	ah = aP
	ai = bc
	goto c
bM:
	iq = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[157])))
	dR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dR {
		aP = cb
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dR + 1
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[157])))
	aP = is
	goto I
bO:
	in = m.G1
	dI = 0
	dJ = Fn4875(m, ax, e)
	a = m.M
	if !(dI <= dJ) {
		X = dI
		Y = ax
		Z = in + 922
		aa = b9
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		goto aM
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL
	if dL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if dJ == 0 {
		goto bT
	}
	io = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	if dM != 0 {
		goto bU
	}
	dN = 0
	X = dN
	Y = dN
	Z = io + 922
	aa = b9
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	if aO == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	aP = y
	goto I
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if 1073741823 < ca {
		y = aN
		goto h
	}
	dQ = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	if dQ != 0 {
		y = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = aN
	goto h
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO < 1073741824 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	y = e
	goto h
bU:
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = ip
	aN = dM
	goto aN
bV:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	ca = dP
	aN = e
	goto aN
bQ:
	iz = m.Env.PyObject_GetAttr(m, h, dT)
	a = m.M
	f = iz
	goto bR
bS:
	iB = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[158])))
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dW == 0 {
		goto bW
	}
	iD = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, j, dV)
	a = m.M
	g = iD
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	iF = m.G1
	if g != 0 {
		goto bY
	}
	cd = 0
	ab = cd
	ac = cd
	ad = bb
	t = av
	ae = iF + 922
	af = 444
	ag = f
	ah = aP
	ai = cd
	goto c
bW:
	iE = m.Env.PyObject_GetAttr(m, j, dV)
	a = m.M
	g = iE
	goto bX
bY:
	dX = b + 68
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	iG = m.G9
	i = aQ
	d = bb
	l = aP
	k = aQ
	aR = aQ
	aS = aQ
i:
	if dD != 0 {
		dZ = base.B2i32(e == iG)
		goto aO
	}
	iH = m.G1
	dY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto aO
	}
	C = i
	s = d
	V = iH + 922
	W = 447
	D = l
	E = k
d:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bw == bv {
		goto K
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f1 {
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f2
	if f2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f3
	bx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bx == f3 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by == f6 {
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f7 {
		goto M
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f8
	if f8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	F = *(*int32)(unsafe.Add(a, uint32(f9)))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if F == cz {
		goto bZ
	}
	jz = m.G5
	if F != jz {
		goto b0
	}
bZ:
	ga = 0
	if F == ga {
		goto N
	}
	gb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gb {
		goto N
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gc
	if gc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	gf = 0
	G = gf
	cC = ga
	H = gf
b1:
	Fn4767(m, aH, b+120, b+124, b+128)
	a = m.M
	gg = 467
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[152])))
	gh = Fn4881(m, s, jB)
	a = m.M
	if gh < 0 {
		bD = gg
		goto j
	}
	if gh == 0 {
		goto aP
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[155])))
	jE = m.Env.PyObject_HasAttrWithError(m, h, jD)
	a = m.M
	switch jE + 1 {
	case 0:
		bD = gg
		goto j
	case 1:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	gi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gi {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gi + 1
b2:
	gj = 0
	aI = Fn4880(m, n, s, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	gk = 468
	if aI == gj {
		bD = gk
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[155])))
	gl = 0
	aY = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483646), gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	if aX == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gr
	if aY == gr {
		bD = gk
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gs {
		goto aR
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gt
	if gt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
aP:
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cC
	if bz == 0 {
		goto P
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto P
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gw
	if gw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
P:
	if H == 0 {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if G == 0 {
		goto R
	}
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB == 0 {
		goto aS
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if jH == aJ {
		goto aS
	}
	jI = m.Env.PyException_SetTraceback(m, bB, aJ)
	a = m.M
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bB
	if bC == 0 {
		goto S
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gB {
		goto S
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gC
	if gC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
S:
	if bA == 0 {
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gD {
		goto T
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gE
	if gE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
T:
	if aJ == 0 {
		goto U
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		goto U
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gG
	if gG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gH
	cH = C
	cI = b + 128
	cJ = g
	cK = s
	cL = V
	cM = W
	cN = f
	cO = D
	cP = E
	goto F
aT:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fO + 1
b3:
	cx = 0
	fP = 467
	fQ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[152])))
	fR = Fn4881(m, d, js)
	a = m.M
	if cx <= fR {
		goto b4
	}
	ab = i
	ac = g
	ad = d
	t = cx
	ae = fQ + 922
	af = fP
	ag = f
	ah = T
	ai = U
	goto c
a:
	fH = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(fH)))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fH))) = jr
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == 0 {
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
V:
	if bu == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
W:
	if bt == 0 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
X:
	C = P
	s = S
	V = Q
	W = R
	D = q
	E = o
	goto d
aU:
	P = c
	Q = fG
	R = 462
	S = r
	goto a
b5:
	P = J
	Q = N
	R = L
	S = z
	goto a
aO:
	if dZ == 0 {
		q = l
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	p = Fn4876(m, e, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	iI = m.G1
	d1 = 448
	if p != 0 {
		goto b7
	}
	C = i
	s = d
	V = iI + 922
	W = d1
	D = l
	E = k
	goto d
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ee + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	iM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iN = m.G21
	if iM == iN {
		goto b9
	}
	ak = f
	bd = -2147483647
	I = 0
	be = dX
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	aA = Fn4772(m, ak, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if I == 0 {
		goto Z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ej {
		goto Z
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ek
	if ek != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto aW
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iO = m.G1
	en = 451
	if aA != 0 {
		goto ca
	}
	C = i
	s = d
	V = iO + 922
	W = en
	D = q
	E = k
	goto d
b7:
	iJ = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d2 = Fn4877(m, aj, p)
	a = m.M
	if !(0 <= d2) {
		C = i
		s = d
		V = iJ + 922
		W = d1
		D = l
		E = k
		goto d
	}
	if d2 == 0 {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3 + 1
cc:
	iK = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = aj
	cf = iK
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	if 1073741823 < cf {
		goto aX
	}
	d6 = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aX:
	w = ce
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d7 {
		goto aY
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d8
	if d8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	if aT == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto aZ
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	eb = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[152])))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ec
	ed = Fn4878(m, w, iL)
	a = m.M
	if ec <= ed {
		goto cf
	}
	C = i
	s = d
	V = eb + 922
	W = 449
	D = w
	E = k
	goto d
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(d4 < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
		w = p
		goto ce
	}
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	ce = p
	cf = d5
	goto cd
cf:
	if ed == 0 {
		q = w
		goto aV
	}
	T = w
	U = k
	goto aT
b9:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ef + 1
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eg + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	cg = 2
	ch = b + 64
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		ak = az
		bd = cg
		I = ay
		be = ch
		goto Y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		ak = az
		bd = cg
		I = ay
		be = ch
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = az
	bd = cg
	I = ay
	be = ch
	goto Y
ca:
	x = m.Env.PyMemoryView_FromObject(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	iP = m.G1
	if x == 0 {
		C = i
		s = d
		V = iP + 922
		W = en
		D = q
		E = k
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eo {
		goto a0
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ep
	if ep != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a0:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eq
	if k == eq {
		goto ab
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto ab
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = es
	if es != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iQ = m.G9
	if x == iQ {
		goto a1
	}
	iR = m.G10
	if x == iR {
		goto a1
	}
	iS = m.G5
	if x != iS {
		goto ci
	}
a1:
	iT = m.G9
	eu = base.B2i32(x == iT)
cj:
	if eu != 0 {
		goto ck
	}
	T = q
	U = x
	goto aT
ci:
	iU = m.G1
	et = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= et {
		eu = et
		goto cj
	}
	C = i
	s = d
	V = iU + 922
	W = 452
	D = q
	E = x
	goto d
ck:
	J = i
	o = x
	z = d
	ev = aR
	ew = aS
cl:
	A = ev
	B = ew
k:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ci = iV
cm:
	al = *(*int32)(unsafe.Add(a, uint32(ci)))
	if al == 0 {
		goto cn
	}
	iW = m.G5
	if al != iW {
		goto co
	}
cn:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if ex != 0 {
		ci = ex
		goto cm
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	eA = cj
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G21
	if iY == iZ {
		goto cr
	}
	bf = -2147483647
	am = g
	K = 0
	bg = dX
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	c = Fn4772(m, am, bg, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if K == 0 {
		goto ad
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eI {
		goto a2
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eJ
	if eJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if c != 0 {
		goto cs
	}
	L = 456
ct:
	i0 = m.G1
	if c != 0 {
		goto cu
	}
	N = i0 + 922
cv:
	if c == 0 {
		goto cw
	}
	if J == 0 {
		goto ae
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	r = Fn4880(m, z, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	i1 = m.G1
	if r != 0 {
		goto cx
	}
	P = c
	Q = i1 + 922
	R = 460
	S = z
	goto a
a3:
	goto b5
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fz)))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jq
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
af:
	if br == 0 {
		goto ag
	}
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fC {
		goto ag
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fD
	if fD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	if bq == 0 {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fE {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fF
	if fF != 0 {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	i = c
	d = r
	l = q
	k = o
	aR = A
	aS = B
	goto i
co:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ey + 1
cz:
	ck = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	ez = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ez + 1
cA:
	iX = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	eA = iX
	goto cp
cr:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC + 1
cB:
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	cl = 2
	cm = b + 64
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		bf = cl
		am = aD
		K = aC
		bg = cm
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		bf = cl
		am = aD
		K = aC
		bg = cm
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = cl
	am = aD
	K = aC
	bg = cm
	goto ac
cs:
	L = A
	goto ct
cu:
	N = B
	goto cv
cw:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	jc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	jd = m.G71
	fe = 456
	if fd != 0 {
		goto cD
	}
	P = J
	Q = jc + 922
	R = fe
	S = z
	goto a
cx:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto a4
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	i2 = m.G1
	cn = 461
	eO = m.Env.PyObject_Size(m, o)
	a = m.M
	if eO == -1 {
		P = c
		Q = i2 + 922
		R = cn
		S = r
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	i3 = m.G1
	if aE == 0 {
		P = c
		Q = i3 + 922
		R = cn
		S = r
		goto a
	}
	i4 = m.G1
	eP = Fn4871(m, c, aE)
	a = m.M
	if !(0 <= eP) {
		P = c
		Q = i4 + 922
		R = cn
		S = r
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eQ {
		goto a5
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eR
	if eR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	if eP == eS {
		goto cy
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eT + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	i5 = m.G5
	if c != i5 {
		goto cF
	}
	bh = 0
ah:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto a6
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cp = m.Env.PySequence_GetSlice(m, o, bh, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
	jb = m.G1
	if cp != 0 {
		goto cG
	}
	fG = jb + 922
	goto aU
cF:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+87)))
	if i7&1 == 0 {
		goto cH
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eV = int32(uint32(eU) >> 3)
	switch eV {
	case 0:
		bh = eV
		goto ah
	case 1:
		goto cI
	default:
	}
	i8 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	aF = i8
l:
	if aF != -1 {
		bh = aF
		goto ah
	}
cJ:
	i9 = m.G1
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto cK
	}
	fG = i9 + 922
	goto aU
cH:
	aU = m.Env.PyNumber_Index(m, c)
	a = m.M
	if aU == 0 {
		goto cJ
	}
	co = Fn4892(m, aU)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		aF = co
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		aF = co
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aF = co
	goto l
cI:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eU&2 != 0 {
		goto cL
	}
	eX = eW
cM:
	aF = eX
	goto l
cL:
	eX = 0 - eW
	goto cM
cK:
	bh = -1
	goto ah
cG:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto a7
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e4
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi == e4 {
		goto ai
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e5 {
		goto ai
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e7
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == e7 {
		goto aj
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e8 {
		goto aj
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e9
	if e9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == fa {
		goto ak
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fb {
		goto ak
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fc
	if fc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	J = c
	o = cp
	z = r
	ev = L
	ew = N
	goto cl
cD:
	an = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	O = *(*int32)(unsafe.Add(a, uint32(jd)))
	if an == O {
		goto al
	}
	je = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(je)+84))
	if ff&67108864 == 0 {
		goto cN
	}
	jf = Fn4788(m, an, O)
	a = m.M
	cu = jf
a8:
	if cu == 0 {
		goto a3
	}
al:
	jo = m.G1
	Fn4766(m, jo+64693, L, N)
	a = m.M
	Fn4767(m, aB, b+132, b+136, b+140)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fk {
		goto a9
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fl
	if fl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fm {
		goto ba
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fn
	if fn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ba:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fo
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == fo {
		goto am
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
am:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(fr)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fr))) = jp
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm == fs {
		goto an
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ft {
		goto an
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fu
	if fu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	if bo == 0 {
		goto ao
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ao:
	if bn == 0 {
		A = L
		B = N
		goto k
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		A = L
		B = N
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		A = L
		B = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	A = L
	B = N
	goto k
cN:
	jg = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+84))
	if -1 < jh {
		goto m
	}
	if -1 < ff {
		goto m
	}
	ji = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if ji&1073741824 == 0 {
		goto m
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if jj&64 == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if cr == 0 {
		goto cO
	}
	jk = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= fg {
		goto cP
	}
	P = J
	Q = jk + 922
	R = fe
	S = z
	goto a
m:
	jn = m.Env.PyErr_GivenExceptionMatches(m, an, O)
	a = m.M
	cu = jn
	goto a8
cO:
	ct = an
cQ:
	if ct == 0 {
		goto cR
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if fj != O {
		ct = fj
		goto cQ
	}
	goto al
cP:
	fh = fg
	cs = cr + 16
cS:
	jl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if jl == O {
		goto al
	}
	fi = fh + -1
	if fi != 0 {
		fh = fi
		cs = cs + 4
		goto cS
	}
	goto a3
cR:
	jm = m.G18
	cu = base.B2i32(O == jm)
	goto a8
b4:
	if fR == 0 {
		ao = i
		ap = d
		aq = g
		u = b
		ar = d
		as = f
		at = T
		au = U
		goto v
	}
	fS = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[155])))
	ju = m.Env.PyObject_HasAttrWithError(m, h, jt)
	a = m.M
	switch ju + 1 {
	case 0:
		ab = i
		ac = g
		ad = d
		t = cx
		ae = fS + 922
		af = fP
		ag = f
		ah = T
		ai = U
		goto c
	case 1:
		ao = i
		ap = d
		aq = g
		u = b
		ar = d
		as = f
		at = T
		au = U
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fT + 1
cT:
	fU = 0
	aG = Fn4880(m, n, d, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	jv = m.G1
	fV = 468
	if aG == 0 {
		ab = i
		ac = g
		ad = d
		t = fU
		ae = jv + 922
		af = fV
		ag = f
		ah = T
		ai = U
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fW
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	cy = 0
	aV = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483646), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	Fn4752(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fX {
		goto bb
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fY
	if fY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jy = m.G1
	if aV == 0 {
		ab = i
		ac = g
		ad = d
		t = cy
		ae = jy + 922
		af = fV
		ag = f
		ah = T
		ai = U
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fZ {
		goto bc
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f0
	if f0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ao = i
	ap = d
	aq = g
	u = b
	ar = d
	as = f
	at = T
	au = U
	goto v
b0:
	cA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = gd + 1
cU:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aW != 0 {
		goto cV
	}
	cB = 0
bd:
	G = cB
	cC = F
	H = cA
	goto b1
cV:
	ge = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ge {
		cB = aW
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge + 1
	cB = aW
	goto bd
j:
	gI = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = cC
	if bE == 0 {
		goto ap
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gJ {
		goto ap
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gK
	if gK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ap:
	if H == 0 {
		goto aq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gL {
		goto aq
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gM
	if gM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	if G == 0 {
		goto ar
	}
	gN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gN {
		goto ar
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gO
	if gO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == 0 {
		goto as
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gP {
		goto as
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gQ
	if gQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
as:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gR
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG == gR {
		goto at
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jJ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH != 0 {
		goto cW
	}
	bI = jJ + 922
au:
	cH = C
	cI = b + 128
	cJ = g
	cK = s
	cL = bI
	cM = bD
	cN = f
	cO = D
	cP = E
	goto F
cW:
	jK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(gU <= 1073741823) {
		bI = jK + 922
		goto au
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gV
	jL = m.G1
	if gV != 0 {
		bI = jL + 922
		goto au
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	jM = m.G1
	bI = jM + 922
	goto au
}
func Fn10678(m *base.Module) int32 {
	a := m.M
	var ch, b, aM, c, af, ci, cj, ck, cl, cm, aN, ag, cn, co, cp, cq int32
	var cr, aO, ah, cs, ct, cu, cv, cw, aP, t, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aQ, ai, cI, cJ, cK, cL, cM, aR, aj, cN, cO int32
	var cP, cQ, cR, aS, aT, aI, cS, cT, cU, cV, aU, ak, cW, cX, cY, cZ int32
	var c0, aV, L, c1, c2, c3, c4, c5, c6, c7, aW, E, c8, c9, da, aX int32
	var db, dc, dd, de, aY, N, df, dg, dh, di, dj, dk, dl, aZ, x, dm int32
	var dn, do, dp, a0, dq, dr, ds, dt, a1, y, du, dv, dw, dx, a2, dy int32
	var dz, dA, dB, a3, al, dC, dD, dE, dF, dG, a4, am, dH, dI, dJ, dK int32
	var dL, a5, F, dM, a6, dN, dO, dP, dQ, dR, dS, a7, an, dT, a8, dU int32
	var dV, dW, a9, n, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var ba, o, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bb, p int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, bc, q, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bd, O, eJ, eK, eL, eM int32
	var eN, eO, eP, be, P, eQ, eR, eS, eT, eU, eV, eW, bf, ao, eX, eY int32
	var eZ, e0, e1, bg, Z, e2, e3, e4, e5, e6, e7, bh, aa, e8, e9, fa int32
	var fb, fc, fd, bi, ap, fe, ff, fg, fh, fi, bj, aq, fj, fk, fl, fm int32
	var fn, bk, ar, fo, fp, fq, fr, fs, bl, Q, ft, fu, fv, fw, fx, fy int32
	var fz, bm, h, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, bn, u, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bo, R int32
	var fZ, f0, f1, f2, f3, f4, f5, bp, z, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, bq, A, gf, gg, gh, gi, gj, gk, gl, gm, gn, br, r, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bs, ab, gB, gC, gD int32
	var gE, gF, gG, bt, j, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, bu, k, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, bv, l, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var bw, s, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, bx, B int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, by, d, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bz int32
	var i, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, bA int32
	var as, id, ie, ig, ih, ii, bB, v, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, bC, S, iu, iv, iw, ix, iy, iz, iA, bD, f, iB, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bE, e, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, aJ, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, bF, T, i9, ja, jb, jc, jd, je, jf, bG, ac, jg, jh int32
	var ji, jj, jk, jl, bH, at, jm, jn, jo, jp, jq, bI, U, jr, js, jt int32
	var ju, jv, jw, jx, bJ, G, jy, jz, jA, jB, jC, jD, jE, jF, bK, C int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, bL, au, jP, jQ, jR, jS, jT int32
	var bM, w, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, bN, g, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, bO, av, kj int32
	var kk, kl, km, kn, bP, aw, ko, kp, kq, kr, ks, bQ, ax, kt, ku, kv int32
	var kw, kx, bR, ay, ky, kz, kA, kB, kC, bS, H, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, bT, az, kL, kM, kN, kO, kP, bU, I, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, bV, aA, kY, kZ, k0, k1, k2, bW, V, k3, k4, k5 int32
	var k6, k7, k8, k9, bX, aB, la, lb, lc, ld, le, bY, W, lf, lg, lh int32
	var li, lj, lk, ll, bZ, aC, lm, ln, lo, lp, lq, b0, X, lr, ls, lt int32
	var lu, lv, lw, lx, b1, ad, ly, lz, lA, lB, lC, lD, b2, D, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, b3, aD, lN, lO, lP, lQ, lR, b4, J int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, b5, aE, l0, l1, l2, l3, l4, b6 int32
	var K, l5, l6, l7, l8, l9, ma, mb, mc, b7, aF, md, me, mf, mg, mh int32
	var b8, ae, mi, mj, mk, ml, mm, mn, b9, aG, mo, mp, mq, mr, ms, ca int32
	var Y, mt, mu, mv, mw, mx, my, mz, cb, cc, cd, aK, ce, aL, cf, cg int32
	var aH int32
	var mA, mB int64
	ch = m.G0
	b = ch - 416
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aH = aM
		goto b
	}
	af = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[163])))
	aN = Fn10712(m, b+332, b+336, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164]))) = aN
	if aN == 0 {
		goto a
	}
	ag = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161])))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[162])))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	aO = Fn10712(m, b+328, b+336, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167]))) = aO
	if aO == 0 {
		goto a
	}
	ah = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[166])))
	aP = Fn10712(m, b+324, b+336, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[169]))) = aP
	if aP == 0 {
		goto a
	}
	t = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cH
	aQ = Fn10712(m, b+320, b+336, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = aQ
	if aQ == 0 {
		goto a
	}
	ai = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	cL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[183])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[184])))
	aR = Fn10712(m, b+316, b+336, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[185]))) = aR
	if aR == 0 {
		goto a
	}
	aj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[161])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[183])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[187])))
	aS = Fn10712(m, b+312, b+336, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[188]))) = aS
	if aS == 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aT
	aI = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[161])))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[190])))
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[191])))
	aU = Fn10712(m, b+308, b+336, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[192]))) = aU
	if aU == aT {
		goto a
	}
	ak = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[195])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[196])))
	aV = Fn10712(m, b+304, b+336, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[197]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	aW = Fn10712(m, b+300, b+336, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = da
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aX
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	aY = Fn10712(m, b+296, b+336, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206]))) = aY
	if aY == 0 {
		goto a
	}
	N = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
	dk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	dl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[211])))
	aZ = Fn10712(m, b+292, b+336, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[212]))) = aZ
	if aZ == 0 {
		goto a
	}
	x = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dp
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	a1 = Fn10712(m, b+288, b+336, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[218]))) = a1
	if a1 == 0 {
		goto a
	}
	y = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dx
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a2
	dy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	a3 = Fn10712(m, b+284, b+336, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[161])))
	dF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[223])))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[224])))
	a4 = Fn10712(m, b+280, b+336, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[225]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161])))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[227])))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[224])))
	a5 = Fn10712(m, b+276, b+336, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[228]))) = a5
	if a5 == 0 {
		goto a
	}
	F = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dM
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a6
	dN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234])))
	a7 = Fn10712(m, b+272, b+336, dR, a6, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[235]))) = a7
	if a7 == 0 {
		goto a
	}
	an = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dT
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a8
	dU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[238])))
	a9 = Fn10712(m, b+268, b+336, dV, a8, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[239]))) = a9
	if a9 == 0 {
		goto a
	}
	n = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d8
	ba = Fn10712(m, b+264, b+336, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248]))) = ba
	if ba == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	bb = Fn10712(m, b+260, b+336, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255]))) = bb
	if bb == 0 {
		goto a
	}
	p = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = el
	em = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = em
	en = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	ev = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	bc = Fn10712(m, b+256, b+336, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257]))) = bc
	if bc == 0 {
		goto a
	}
	q = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252])))
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eI
	bd = Fn10712(m, b+252, b+336, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259]))) = bd
	if bd == 0 {
		goto a
	}
	O = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[262])))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	be = Fn10712(m, b+248, b+336, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264]))) = be
	if be == 0 {
		goto a
	}
	P = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[161])))
	eV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[267])))
	bf = Fn10712(m, b+244, b+336, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[268]))) = bf
	if bf == 0 {
		goto a
	}
	ao = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[161])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[270])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[271])))
	bg = Fn10712(m, b+240, b+336, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[272]))) = bg
	if bg == 0 {
		goto a
	}
	Z = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[161])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[271])))
	bh = Fn10712(m, b+236, b+336, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276]))) = bh
	if bh == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	bi = Fn10712(m, b+232, b+336, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[281]))) = bi
	if bi == 0 {
		goto a
	}
	ap = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[161])))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[283])))
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[284])))
	bj = Fn10712(m, b+228, b+336, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[285]))) = bj
	if bj == 0 {
		goto a
	}
	aq = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[161])))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[283])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[287])))
	bk = Fn10712(m, b+224, b+336, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[288]))) = bk
	if bk == 0 {
		goto a
	}
	ar = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[161])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[283])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[287])))
	bl = Fn10712(m, b+220, b+336, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[290]))) = bl
	if bl == 0 {
		goto a
	}
	Q = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[296])))
	bm = Fn10712(m, b+216, b+336, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[297]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	bn = Fn10712(m, b+212, b+336, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309]))) = bn
	if bn == 0 {
		goto a
	}
	u = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	fW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[310])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[311])))
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fY
	bo = Fn10712(m, b+208, b+336, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[313]))) = bo
	if bo == 0 {
		goto a
	}
	R = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[316])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[317])))
	bp = Fn10712(m, b+204, b+336, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[318]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	gd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[323])))
	ge = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[324])))
	bq = Fn10712(m, b+200, b+336, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[325]))) = bq
	if bq == 0 {
		goto a
	}
	A = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	gm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[330])))
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[331])))
	br = Fn10712(m, b+196, b+336, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[332]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[335])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[336])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gA
	bs = Fn10712(m, b+192, b+336, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[338]))) = bs
	if bs == 0 {
		goto a
	}
	ab = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[341])))
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[342])))
	bt = Fn10712(m, b+188, b+336, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[343]))) = bt
	if bt == 0 {
		goto a
	}
	j = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	bu = Fn10712(m, b+184, b+336, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347]))) = bu
	if bu == 0 {
		goto a
	}
	k = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	bv = Fn10712(m, b+180, b+336, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352]))) = bv
	if bv == 0 {
		goto a
	}
	l = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	hi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	hj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357])))
	bw = Fn10712(m, b+176, b+336, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358]))) = bw
	if bw == 0 {
		goto a
	}
	s = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	ht = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[359])))
	hu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[360])))
	hv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hv
	bx = Fn10712(m, b+172, b+336, hs, ht, hu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[362]))) = bx
	if bx == 0 {
		goto a
	}
	B = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	hD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[364])))
	hE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[365])))
	by = Fn10712(m, b+168, b+336, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[366]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hK
	mA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mA
	hL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	hX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY
	bz = Fn10712(m, b+164, b+336, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380]))) = bz
	if bz == 0 {
		goto a
	}
	i = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	ib = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[386])))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[387])))
	bA = Fn10712(m, b+160, b+336, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[388]))) = bA
	if bA == 0 {
		goto a
	}
	as = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[161])))
	ih = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[390])))
	ii = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[391])))
	bB = Fn10712(m, b+156, b+336, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[392]))) = bB
	if bB == 0 {
		goto a
	}
	v = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = im
	in = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[398])))
	is = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[399])))
	it = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = it
	bC = Fn10712(m, b+152, b+336, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[401]))) = bC
	if bC == 0 {
		goto a
	}
	S = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161])))
	iz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[403])))
	iA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[404])))
	bD = Fn10712(m, b+148, b+336, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[405]))) = bD
	if bD == 0 {
		goto a
	}
	f = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	iO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[415])))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	bE = Fn10712(m, b+144, b+336, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[417]))) = bE
	if bE == 0 {
		goto a
	}
	e = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iY
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aJ
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[424])))
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[425])))
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i8
	bF = Fn10712(m, b+140, b+336, i5, i6, i7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427]))) = bF
	if bF == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[429])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[430])))
	bG = Fn10712(m, b+136, b+336, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[431]))) = bG
	if bG == 0 {
		goto a
	}
	ac = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	jk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[434])))
	jl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[435])))
	bH = Fn10712(m, b+132, b+336, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[436]))) = bH
	if bH == 0 {
		goto a
	}
	at = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[161])))
	jp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[438])))
	jq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[439])))
	bI = Fn10712(m, b+128, b+336, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[440]))) = bI
	if bI == 0 {
		goto a
	}
	U = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	jw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[442])))
	jx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[443])))
	bJ = Fn10712(m, b+124, b+336, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[444]))) = bJ
	if bJ == 0 {
		goto a
	}
	G = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161])))
	jE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[446])))
	jF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[447])))
	bK = Fn10712(m, b+120, b+336, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[448]))) = bK
	if bK == 0 {
		goto a
	}
	C = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[451])))
	jO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[452])))
	bL = Fn10712(m, b+116, b+336, jM, jN, jO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[453]))) = bL
	if bL == 0 {
		goto a
	}
	au = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[161])))
	jS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[455])))
	jT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[456])))
	bM = Fn10712(m, b+112, b+336, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[457]))) = bM
	if bM == 0 {
		goto a
	}
	w = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jW
	mB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = mB
	jX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[462])))
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[463])))
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j3
	bN = Fn10712(m, b+108, b+336, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[465]))) = bN
	if bN == 0 {
		goto a
	}
	g = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[474])))
	ki = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[475])))
	bO = Fn10712(m, b+104, b+336, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[476]))) = bO
	if bO == 0 {
		goto a
	}
	av = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[161])))
	km = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[478])))
	kn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[479])))
	bP = Fn10712(m, b+100, b+336, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[480]))) = bP
	if bP == 0 {
		goto a
	}
	aw = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[161])))
	kr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[482])))
	ks = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[483])))
	bQ = Fn10712(m, b+96, b+336, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[484]))) = bQ
	if bQ == 0 {
		goto a
	}
	ax = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[161])))
	kw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[486])))
	kx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[487])))
	bR = Fn10712(m, b+92, b+336, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[488]))) = bR
	if bR == 0 {
		goto a
	}
	ay = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[161])))
	kB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[490])))
	kC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[491])))
	bS = Fn10712(m, b+88, b+336, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[492]))) = bS
	if bS == 0 {
		goto a
	}
	H = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	kJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[496])))
	kK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[497])))
	bT = Fn10712(m, b+84, b+336, kI, kJ, kK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[498]))) = bT
	if bT == 0 {
		goto a
	}
	az = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[161])))
	kO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[500])))
	kP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[491])))
	bU = Fn10712(m, b+80, b+336, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[501]))) = bU
	if bU == 0 {
		goto a
	}
	I = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	kW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[504])))
	kX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[505])))
	bV = Fn10712(m, b+76, b+336, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[506]))) = bV
	if bV == 0 {
		goto a
	}
	aA = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[161])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[509])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[491])))
	bW = Fn10712(m, b+72, b+336, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[510]))) = bW
	if bW == 0 {
		goto a
	}
	V = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	k8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[513])))
	k9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[514])))
	bX = Fn10712(m, b+68, b+336, k7, k8, k9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[515]))) = bX
	if bX == 0 {
		goto a
	}
	aB = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[161])))
	ld = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[517])))
	le = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[518])))
	bY = Fn10712(m, b+64, b+336, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[519]))) = bY
	if bY == 0 {
		goto a
	}
	W = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	lk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[522])))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[523])))
	bZ = Fn10712(m, b+60, b+336, lj, lk, ll, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[524]))) = bZ
	if bZ == 0 {
		goto a
	}
	aC = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[161])))
	lp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[526])))
	lq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[491])))
	b0 = Fn10712(m, b+56, b+336, lo, lp, lq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[527]))) = b0
	if b0 == 0 {
		goto a
	}
	X = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161])))
	lw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[529])))
	lx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[530])))
	b1 = Fn10712(m, b+52, b+336, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[531]))) = b1
	if b1 == 0 {
		goto a
	}
	ad = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	lC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[534])))
	lD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[535])))
	b2 = Fn10712(m, b+48, b+336, lB, lC, lD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[536]))) = b2
	if b2 == 0 {
		goto a
	}
	D = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	lL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[539])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[540])))
	b3 = Fn10712(m, b+44, b+336, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[541]))) = b3
	if b3 == 0 {
		goto a
	}
	aD = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[161])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[543])))
	lR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[544])))
	b4 = Fn10712(m, b+40, b+336, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[545]))) = b4
	if b4 == 0 {
		goto a
	}
	J = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161])))
	lY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[547])))
	lZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[548])))
	b5 = Fn10712(m, b+36, b+336, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[549]))) = b5
	if b5 == 0 {
		goto a
	}
	aE = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[161])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[551])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[552])))
	b6 = Fn10712(m, b+32, b+336, l2, l3, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[553]))) = b6
	if b6 == 0 {
		goto a
	}
	K = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	mb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[556])))
	mc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[557])))
	b7 = Fn10712(m, b+28, b+336, ma, mb, mc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[558]))) = b7
	if b7 == 0 {
		goto a
	}
	aF = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[161])))
	mg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[560])))
	mh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[491])))
	b8 = Fn10712(m, b+24, b+336, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[561]))) = b8
	if b8 == 0 {
		goto a
	}
	ae = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	mm = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[564])))
	mn = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[565])))
	b9 = Fn10712(m, b+20, b+336, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[566]))) = b9
	if b9 == 0 {
		goto a
	}
	aG = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[161])))
	mr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[569])))
	ms = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[544])))
	ca = Fn10712(m, b+16, b+336, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[570]))) = ca
	if ca == 0 {
		goto a
	}
	Y = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	my = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[572])))
	mz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[573])))
	cb = Fn10712(m, b+12, b+336, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[574]))) = cb
	if cb == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		aH = 0
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	aK = 0
	if cd == aK {
		cg = aK
		goto c
	}
	aH = aK
b:
	m.G0 = b + 416
	return aH
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aH = cg
	goto b
a:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		aH = aM
		goto b
	}
	aL = -1
	cf = ce + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		aH = aL
		goto b
	}
	cg = aL
	goto c
}
func Fn11244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kg, b, eE, kh, cP, ki, a8, eF, eG, kj, kk, kl, eH, A, km, eI int32
	var kn, eJ, ko, kp, B, y, eK, eL, kq, kr, cQ, cR, eM, eN, eO, eP int32
	var a9, eQ, aD, eR, eS, e, eT, eU, eV, eW, ks, kt, ku, eX, cS, eY int32
	var eZ, e0, kv, kw, kx, ky, kz, kA, e1, e2, cT, e3, e4, kB, ba, d int32
	var e5, kC, cU, kD, bb, e6, kE, e7, e8, kF, kG, kH, cV, kI, bc, cW int32
	var e9, kJ, kK, fa, kL, cX, kM, bd, fb, fc, kN, kO, kP, fd, f, be int32
	var kQ, fe, kR, kS, kT, kU, ff, kV, bf, cY, fg, cZ, fh, fi, fj, fk int32
	var bg, c0, fl, c1, c2, c3, kW, kX, c4, fm, kY, c5, fn, kZ, fo, fp int32
	var C, k0, k1, k2, k3, k4, co, fq, fr, k5, k6, k7, fs, k8, k9, ft int32
	var la, lb, lc, ld, le, fu, lf, lg, lh, li, D, lj, lk, ll, lm, ln int32
	var cp, fv, fw, ak, fx, lo, lp, bh, fy, cq, s, fz, fA, fB, lq, c6 int32
	var lr, bi, fC, fD, ls, lt, lu, fE, ao, c7, fF, fG, fH, fI, lv, c8 int32
	var lw, bj, fJ, fK, lx, ly, lz, fL, t, fM, lA, lB, aE, c9, fN, fO int32
	var fP, lC, lD, lE, lF, lG, lH, lI, lJ, fQ, fR, lK, aF, bk, fS, fT int32
	var fU, fV, i, fW, lL, da, lM, bl, fX, fY, lN, lO, lP, fZ, u, f0 int32
	var lQ, lR, aG, db, f1, f2, f3, lS, lT, lU, lV, lW, lX, lY, lZ, f4 int32
	var f5, l2, aH, al, h, f6, f7, l3, ap, l4, f8, l5, l6, l7, bm, dc int32
	var f9, dd, ga, gb, gc, gd, bn, ge, de, df, dg, l8, l9, dh, gf, ma int32
	var mb, di, gg, mc, md, bo, gh, cr, gi, gj, me, mf, aI, dj, gk, gl int32
	var gm, mg, mh, mi, mj, mk, ml, mm, mn, gn, gp, mo, aJ, z, gq, gr int32
	var gs, mp, dk, mq, bp, gt, gu, mr, ms, mt, gv, E, mu, mv, dl, dm int32
	var gw, gx, gy, gz, aK, bq, gA, gB, gC, p, gD, gE, gF, gG, gH, mw int32
	var mx, gI, gJ, cs, gK, my, gL, dn, gM, gN, br, mz, mA, mB, mC, do int32
	var gO, gP, gQ, mD, mE, mF, ct, gR, dp, gS, gT, dq, gU, bs, bt, gV int32
	var gW, w, gX, gY, mG, dr, aq, bu, gZ, mH, mI, bv, g0, g1, g2, g3 int32
	var g4, ar, as, g5, g6, g7, g8, g9, ha, mJ, ds, dt, bw, mK, hb, mL int32
	var hc, mM, du, mN, bx, hd, he, mO, mP, mQ, mR, mS, hf, F, mT, hg int32
	var mU, hh, mV, mW, G, mX, hi, hj, hk, mY, mZ, dv, dw, hl, hm, hn int32
	var ho, hp, aL, hq, by, m0, m1, bz, hr, hs, ht, hu, m2, m3, m4, hv int32
	var hw, hx, m5, hy, m6, hz, hA, hB, dx, dy, dz, aM, hC, hD, m7, dA int32
	var m8, bA, hE, hF, m9, na, nb, hG, H, nc, nd, dB, dC, hH, hI, hJ int32
	var hK, hL, aN, bB, hM, hN, k, hO, hP, hQ, hR, hS, ne, nf, hT, hU int32
	var cu, hV, ng, hW, dD, hX, hY, bC, nh, ni, nj, nk, dE, hZ, h0, h1 int32
	var nl, nm, nn, cv, h2, dF, h3, h4, dG, h5, bD, bE, h6, h7, x, h8 int32
	var h9, no, dH, at, bF, ia, np, nq, aO, ib, ic, dI, dJ, dK, dL, v int32
	var g, c, au, nr, ns, j, nt, nu, nv, id, bG, ie, ig, ih, nw, nx int32
	var ny, nz, nA, ii, dM, nB, nC, I, ij, ik, nD, nE, nF, cw, am, il int32
	var im, in, nG, nH, nI, nJ, dN, dO, o, l, nK, nL, io, ip, iq, ir int32
	var nM, nN, nO, nP, dP, is, n, nQ, nR, q, it, iu, nS, nT, av, nU int32
	var nV, aP, aw, iv, iw, ix, iy, nW, nX, aQ, aR, iz, iA, iB, iC, iD int32
	var dQ, ax, iE, iF, iG, nY, dR, nZ, bH, iH, iI, n0, n1, n2, iJ, ay int32
	var an, iK, iL, iM, iN, iO, n3, dS, n4, bI, iP, iQ, n5, n6, n7, iR int32
	var J, n8, iS, n9, iT, oa, ob, K, iU, iV, oc, od, dT, dU, iW, iX int32
	var iY, iZ, bJ, i0, aS, i1, az, i2, i3, i4, i5, i6, oe, of, og, i7 int32
	var oh, oi, oj, i8, i9, ja, jb, dV, jc, jd, je, jf, dW, ok, jg, jh int32
	var ji, jj, dX, jk, jl, ol, om, on, cx, cy, cz, cA, r, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, aT, jm, jn, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, jo, jp, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, dY, dZ, aU, b7, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var jD, jE, jF, jG, d9, ea, eb, jH, ec, ed, ee, ef, eg, eh, ei, jI int32
	var cO, aA, aB, aC, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ej int32
	var jJ, jK, L, N, O, P, Q, R, S, T, U, V, W, X, b8, b9 int32
	var ek, el, em, en, eo, ep, eq, a6, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, jL, er, es, et, ca, eu, ev, ew, ex, ey, ez, eA int32
	var eB, jM, jN, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var cm, cn int32
	var oo, op, j6, eC, j7, j8, oq, or, j9, ka, os, ot, kb, kc, ou, ov int64
	var kd, ke, ow, ox, kf, eD int64
	var oy, oz, a7, oA, oB, oC float64
	_, _, _, _, _ = mC, mF, nk, nn, on
	kg = m.G0
	b = kg - 80
	m.G0 = b
	eE = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[575])))
	cP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[576])))
	ki = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cP, ki)
	a = m.M
	if a8 == 0 {
		goto bv
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		A = a8
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
	A = a8
ad:
	km = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[577])))
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if eJ == 0 {
		goto bw
	}
	ko = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, A, eI)
	a = m.M
	B = ko
bx:
	if B != 0 {
		goto by
	}
	y = 0
	cB = b
	cC = y
	cD = A
	cE = y
	cF = 866
	cG = y
	cH = y
	cI = y
	cJ = y
	cK = y
	cL = y
	cM = y
	cN = y
bz:
	jo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jo {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jp
	if jp != 0 {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bV = cB
	bW = cC
	bX = cE
	bY = cF
	bZ = cG
	b0 = cH
	b1 = cI
	b2 = cJ
	b3 = cK
	b4 = cL
	b5 = cM
	b6 = cN
w:
	if bX != 0 {
		goto bA
	}
	d9 = bV
	ea = bW
	eb = b1
	jH = bY
	ec = bZ
	ed = b0
	ee = b6
	ef = b3
	eg = b5
	eh = b4
	ei = b2
bB:
	jI = m.G1
	Fn11017(m, jI+96406, jH, jI+2551)
	a = m.M
	cO = 0
	if ec != 0 {
		er = d9
		es = ea
		et = eb
		ca = ec
		eu = ed
		ev = ee
		ew = cO
		ex = cO
		ey = ef
		ez = eg
		eA = eh
		eB = ei
		goto x
	}
	cb = d9
	cc = ea
	cd = cO
	ce = eb
	cf = ed
	cg = ee
	ch = cO
	ci = ef
	cj = eg
	ck = eh
	cl = ei
bC:
	if cf == 0 {
		goto y
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jO {
		goto y
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jP
	if jP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
y:
	if cc == 0 {
		goto z
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jQ {
		goto z
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jR
	if jR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
z:
	if ce == 0 {
		goto A
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jS {
		goto A
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jT
	if jT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
A:
	if cl == 0 {
		goto B
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jU {
		goto B
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jV
	if jV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
B:
	if ci == 0 {
		goto C
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jW {
		goto C
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jX
	if jX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
C:
	if ck == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	if cj == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
E:
	if cg == 0 {
		goto F
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j2 {
		goto F
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j3
	if j3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
F:
	if ch == 0 {
		cm = cb
		cn = cd
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j4 {
		cm = cb
		cn = cd
		goto m
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j5
	if j5 != 0 {
		cm = cb
		cn = cd
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	cm = cb
	cn = cd
m:
	m.G0 = cm + 80
	return cn
x:
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto ae
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	cb = er
	cc = es
	cd = ex
	ce = et
	cf = eu
	cg = ev
	ch = ew
	ci = ey
	cj = ez
	ck = eA
	cl = eB
	goto bC
b:
	jL = m.G1
	Fn11017(m, jL+96406, ab, jL+2551)
	a = m.M
	er = Y
	es = Z
	et = aa
	ca = ac
	eu = ad
	ev = ae
	ew = af
	ex = 0
	ey = ag
	ez = ah
	eA = ai
	eB = aj
	goto x
G:
	a6 = 0
	Y = b
	Z = en
	aa = eo
	ab = ep
	ac = e
	ad = eq
	ae = a6
	af = a6
	ag = a6
	ah = a6
	ai = a6
	aj = a6
	goto b
H:
	en = ek
	eo = 0
	ep = el
	eq = em
	goto G
i:
	ek = 0
	el = b8
	em = b9
	goto H
I:
	b8 = 870
	b9 = d
	goto i
c:
	Y = L
	Z = T
	aa = Q
	ab = N
	ac = O
	ad = P
	ae = R
	af = S
	ag = U
	ah = V
	ai = W
	aj = X
	goto b
n:
	ej = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jJ {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jK
	if jK != 0 {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	L = b
	N = aX
	O = e
	P = aY
	Q = aZ
	R = a0
	S = ej
	T = a1
	U = a2
	V = a3
	W = a4
	X = a5
	goto c
e:
	aV = 0
	aW = aA
	aX = aB
	aY = d
	aZ = aV
	a0 = aV
	a1 = aC
	a2 = aV
	a3 = aV
	a4 = aV
	a5 = aV
	goto n
J:
	jD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jD {
		goto af
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE
	if jE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
af:
	if aU == 0 {
		goto K
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jF {
		goto K
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jG
	if jG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	d9 = dY
	ea = dZ
	eb = d2
	jH = d0
	ec = d1
	ed = d4
	ee = d3
	ef = d5
	eg = d6
	eh = d7
	ei = d8
	goto bB
ag:
	dY = jq
	dZ = jr
	aU = js
	b7 = jt
	d0 = ju
	d1 = jv
	d2 = jx
	d3 = jy
	d4 = jw
	d5 = jz
	d6 = jA
	d7 = jB
	d8 = jC
	goto J
L:
	e5 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[575])))
	cU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[578])))
	kD = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cU, kD)
	a = m.M
	if bb == 0 {
		goto bD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if e6 < 1073741824 {
		goto bE
	}
	kE = m.G5
	if bb != kE {
		goto M
	}
N:
	hD = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[575])))
	dA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[579])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dA, m8)
	a = m.M
	if bA == 0 {
		goto bF
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hE {
		H = bA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE + 1
	H = bA
ah:
	nc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nd = m.G21
	if nc == nd {
		goto bG
	}
	hL = b + 76
	aN = 0
	bB = H
	hM = -2147483648
bH:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	k = Fn11007(m, bB, hL, hM)
	a = m.M
	if aN == hN {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	hQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hQ {
		goto ai
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hR
	if hR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ai:
	if k == 0 {
		goto I
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ne = m.G31
	if hS == ne {
		goto bI
	}
	nf = m.G32
	if hS != nf {
		goto bJ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hT != 2 {
		bC = hT
		goto aj
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hV {
		hW = hU
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hV + 1
	ng = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hW = ng
bK:
	dD = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hX <= 1073741823 {
		h4 = hX
		dG = dD
		h5 = cu
		goto ak
	}
	bD = dD
	bE = cu
al:
	h6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h6 {
		v = bD
		g = d
		c = bE
		goto f
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h7
	if h7 != 0 {
		v = bD
		g = d
		c = bE
		goto f
	}
	dI = k
	dJ = bD
	dK = d
	dL = bE
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	v = dJ
	g = dK
	c = dL
f:
	au = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[580])))
	j = Fn11204(m, g, ns, au)
	a = m.M
	if j != 0 {
		goto bL
	}
	ij = 884
	ik = 0
bM:
	i9 = ij
	ja = 0
	jb = ik
bN:
	dV = 0
	Y = b
	Z = c
	aa = v
	ab = i9
	ac = e
	ad = g
	ae = dV
	af = au
	ag = ja
	ah = dV
	ai = dV
	aj = jb
	goto b
o:
	if ba != 0 {
		d = ba
		goto L
	}
	b8 = 867
	b9 = 0
	goto i
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eZ != 0 {
		goto bP
	}
	cT = e2
bQ:
	e3 = 1000000
	e4 = base.I32_div_s(cT, e3)
	kB = m.Env.PyLong_FromLong(m, e4-base.B2i32(cT < e4*e3))
	a = m.M
	ba = kB
	goto o
P:
	e1 = m.G1
	Fn11017(m, e1+96406, 866, e1+2551)
	a = m.M
	cm = b
	cn = 0
	goto m
bv:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto bR
	}
	kj = m.G16
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, eG, kk)
	a = m.M
	if kl == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	eH = Fn11023(m, cP)
	a = m.M
	if eH == 0 {
		goto P
	}
	A = eH
	goto ad
bw:
	kp = m.Env.PyObject_GetAttr(m, A, eI)
	a = m.M
	B = kp
	goto bx
by:
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto an
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	kq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kr = m.G21
	if kq == kr {
		goto bS
	}
	a9 = B
	eQ = b + 76
	aD = 0
	eR = -2147483648
bT:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	e = Fn11007(m, a9, eQ, eR)
	a = m.M
	if aD == eS {
		goto Q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto Q
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ao:
	if e == 0 {
		goto P
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G28
	ku = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[581])))
	if ks != kt {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS&1 == 0 {
		goto bV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		d = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eY + 1
	d = e
	goto L
bS:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eN + 1
bX:
	eO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eO {
		goto ap
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eP
	if eP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	a9 = cQ
	eQ = b + 72
	aD = cR
	eR = 1
	goto bT
bU:
	kA = m.Env.PyNumber_FloorDivide(m, e, eX)
	a = m.M
	ba = kA
	goto o
bV:
	eZ = cS & 2
	e0 = int32(uint32(cS) >> 3)
	if e0 == 1 {
		goto bO
	}
	if e0 != 2 {
		goto bY
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	j6 = oo<<30 | op
	if eZ != 0 {
		goto bZ
	}
	eC = j6
b0:
	j7 = 1000000
	j8 = base.I64_div_s(eC, j7)
	kv = m.Env.PyLong_FromLongLong(m, j8-base.I64_extend_i32_u(base.B2i32(eC < j8*j7)))
	a = m.M
	ba = kv
	goto o
bY:
	kw = m.G28
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+116))
	kz = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, eX)
	a = m.M
	ba = kz
	goto o
bZ:
	eC = 0 - j6
	goto b0
bP:
	cT = 0 - e2
	goto bQ
p:
	jm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jm {
		goto aq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jn
	if jn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if bL == 0 {
		bV = b
		bW = bK
		bX = bM
		bY = bN
		bZ = e
		b0 = bO
		b1 = bP
		b2 = bQ
		b3 = bR
		b4 = bS
		b5 = bT
		b6 = bU
		goto w
	}
	cB = b
	cC = bK
	cD = bL
	cE = bM
	cF = bN
	cG = e
	cH = bO
	cI = bP
	cJ = bQ
	cK = bR
	cL = bS
	cM = bT
	cN = bU
	goto bz
R:
	r = 0
	if cA == r {
		Y = b
		Z = cx
		aa = r
		ab = cy
		ac = e
		ad = cz
		ae = r
		af = r
		ag = r
		ah = r
		ai = r
		aj = r
		goto b
	}
	bK = cx
	bL = r
	bM = r
	bN = cy
	bO = cz
	bP = r
	bQ = r
	bR = r
	bS = r
	bT = r
	bU = r
	aT = cA
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jh
	jk = m.G1
	if dX == 0 {
		goto b1
	}
	jl = 104833
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jk + jl
	ol = m.G22
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, jk+45284, b+32)
	a = m.M
	cx = jg
	cy = ji
	cz = jj
	cA = dX
	goto R
as:
	jd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jd {
		goto at
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = je
	if je != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	jf = 870
	dW = 0
	ok = Fn11127(m)
	a = m.M
	if ok == dW {
		jg = dW
		jh = jc
		ji = jf
		jj = d
		dX = at
		goto ar
	}
	cx = dW
	cy = jf
	cz = d
	cA = at
	goto R
q:
	b8 = 869
	b9 = d
	goto i
M:
	fa = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[575])))
	cX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[578])))
	kM = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cX, kM)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fb {
		f = bd
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb + 1
	f = bd
au:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kQ = m.G29
	if be != kQ {
		goto b4
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kR = m.G29
	if fe != kR {
		goto b5
	}
	oy = *(*float64)(unsafe.Add(a, uint32(d)+8))
	oz = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(oy, oz) == 0 {
		goto d
	}
	s = 1
a:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		goto av
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	if s != 0 {
		goto N
	}
	fB = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[575])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[578])))
	lr = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c6, lr)
	a = m.M
	if bi == 0 {
		goto b6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		ao = bi
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC + 1
	ao = bi
aw:
	c7 = 0
	fF = Fn11129(m, d, ao)
	a = m.M
	if c7 <= fF {
		goto b7
	}
	aA = ao
	aB = 872
	aC = c7
	goto e
ax:
	if 1073741823 < cW {
		goto ay
	}
	e9 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	kJ = m.G5
	if bc == kJ {
		goto N
	}
	goto M
bD:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto b8
	}
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, e8, kG)
	a = m.M
	if kH == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	cV = Fn11023(m, cU)
	a = m.M
	if cV == 0 {
		goto q
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = cV
	cW = kI
	goto ax
bE:
	e7 = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	bc = bb
	cW = e7
	goto ax
ay:
	kK = m.G5
	if bc == kK {
		goto N
	}
	goto M
b3:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto b9
	}
	kN = m.G16
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fc, kO)
	a = m.M
	if kP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fd = Fn11023(m, cX)
	a = m.M
	if fd == 0 {
		goto q
	}
	f = fd
	goto au
r:
	s = base.B2i32(0 < cq)
	goto a
S:
	if bh == 0 {
		s = c0
		goto a
	}
	if bf&2 != 0 {
		goto ca
	}
	fy = bh
cb:
	cq = fy
	goto r
d:
	s = 0
	goto a
T:
	aA = f
	aB = 869
	aC = 0
	goto e
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = lo - lp
	goto S
g:
	fx = 0
	if fx <= ak {
		s = ak
		goto a
	}
	aA = f
	aB = 869
	aC = fx
	goto e
h:
	D = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if D == 0 {
		goto T
	}
	lj = m.G9
	if D == lj {
		goto az
	}
	lk = m.G10
	if D == lk {
		goto az
	}
	ll = m.G5
	if D != ll {
		goto cd
	}
az:
	lm = m.G9
	cp = base.B2i32(D == lm)
ce:
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		ak = cp
		goto g
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fw
	if fw != 0 {
		ak = cp
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cp
	goto g
b4:
	kU = m.G28
	if be != kU {
		goto cf
	}
	if d == f {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G28
	if ff != kV {
		goto cg
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bf != cY {
		goto ch
	}
	bg = int32(uint32(bf) >> 3)
ci:
	c0 = 0
	if bg == c0 {
		s = c0
		goto a
	}
	if bg == 1 {
		goto cc
	}
	fl = bg<<2 + 8
	c1 = bg
	c2 = d + fl
	c3 = f + fl
cj:
	kW = *(*int32)(unsafe.Add(a, uint32(c2)))
	kX = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = kW - kX
	if uint32(c1) < 2 {
		bh = c4
		goto S
	}
	fm = -4
	if c4 == 0 {
		c1 = c1 + -1
		c2 = c2 + fm
		c3 = c3 + fm
		goto cj
	}
	bh = c4
	goto S
b5:
	kS = m.G28
	if fe != kS {
		goto h
	}
	kT = Fn11245(m, d, f)
	a = m.M
	ak = kT
	goto g
cf:
	k5 = m.G27
	if be != k5 {
		goto ck
	}
	if d == f {
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k7 = m.G27
	if k6 != k7 {
		goto h
	}
	fs = m.Env.PyUnicode_Compare(m, d, f)
	a = m.M
	if fs != -1 {
		goto cl
	}
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto T
	}
cl:
	s = base.B2i32(0 < fs)
	goto a
cg:
	kY = m.G29
	if ff != kY {
		goto h
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto cm
	}
	fn = 1
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(a7, base.F64_convert_i32_s(kZ*(fn-c5&3))) != 0 {
		s = fn
		goto a
	}
	goto d
ch:
	fg = 3
	cZ = bf & fg
	fh = cY & fg
	if !(uint32(cZ) <= uint32(fh)) {
		cq = -1
		goto r
	}
	if !(uint32(fh) <= uint32(cZ)) {
		cq = 1
		goto r
	}
	fi = 3
	fj = int32(uint32(bf) >> (uint(fi) % 32))
	fk = (fj - int32(uint32(cY)>>(uint(fi)%32))) * (1 - cZ)
	if fk != 0 {
		cq = fk
		goto r
	}
	bg = fj
	goto ci
cm:
	if uint64(base.I64_reinterpret_f64(a7)<<1) < 18437736874454810624 {
		goto cn
	}
	if base.F64_lt(a7, float64(0)) == 0 {
		goto d
	}
	s = 1
	goto a
cn:
	fo = c5 & 3
	if base.F64_ge(a7, float64(0)) == 0 {
		goto co
	}
	fp = 1
	if uint32(fp) < uint32(fo) {
		goto d
	}
	if base.F64_lt(a7, float64(1.073741824e+09)) != 0 {
		s = fp
		goto a
	}
cp:
	C = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if C == 0 {
		goto T
	}
	k0 = m.G9
	if C == k0 {
		goto aA
	}
	k1 = m.G10
	if C == k1 {
		goto aA
	}
	k2 = m.G5
	if C != k2 {
		goto cq
	}
aA:
	k3 = m.G9
	co = base.B2i32(C == k3)
cr:
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		ak = co
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		ak = co
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = co
	goto g
co:
	if fo == 0 {
		s = 1
		goto a
	}
	if base.F64_gt(a7, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto cp
cq:
	k4 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	co = k4
	goto cr
ck:
	k9 = m.G35
	if be != k9 {
		goto cs
	}
	if d == f {
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	la = m.G35
	if ft != la {
		goto ct
	}
	lb = Fn11246(m, d, f)
	a = m.M
	s = lb
	goto a
cs:
	le = m.G36
	if be != le {
		goto h
	}
	if d == f {
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lf = m.G36
	if fu != lf {
		goto cu
	}
	lg = Fn11248(m, d, f)
	a = m.M
	s = lg
	goto a
ct:
	lc = m.G36
	if ft != lc {
		goto h
	}
	ld = Fn11247(m, d, f)
	a = m.M
	s = ld
	goto a
cu:
	lh = m.G35
	if fu != lh {
		goto h
	}
	li = Fn11249(m, d, f)
	a = m.M
	s = li
	goto a
cd:
	ln = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	cp = ln
	goto ce
ca:
	fy = 0 - bh
	goto cb
aB:
	b8 = 872
	b9 = d
	goto i
b6:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cv
	}
	ls = m.G16
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fD, lt)
	a = m.M
	if lu == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fE = Fn11023(m, c6)
	a = m.M
	if fE == 0 {
		goto aB
	}
	ao = fE
	goto aw
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	if fF != 0 {
		goto cw
	}
	i = d
U:
	fW = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[575])))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[582])))
	lM = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lL, da, lM)
	a = m.M
	if bl == 0 {
		goto cx
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		u = bl
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX + 1
	u = bl
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lQ = m.G28
	lR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[583])))
	if f0 != lQ {
		goto cy
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if db&1 == 0 {
		goto cz
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f1 {
		h = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f1 + 1
	h = aG
aE:
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	l3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[584])))
	l4 = m.G5
	if ap == l4 {
		goto aG
	}
	if h == ap {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l5 = m.G29
	if f8 != l5 {
		goto cA
	}
	l6 = Fn11245(m, h, ap)
	a = m.M
	di = l6
cB:
	gg = 0
	if gg <= di {
		gi = di
		goto aH
	}
	en = h
	eo = gg
	ep = 876
	eq = i
	goto G
aI:
	b8 = 873
	b9 = d
	goto i
cw:
	fI = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[575])))
	c8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[578])))
	lw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lv, c8, lw)
	a = m.M
	if bj == 0 {
		goto cC
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		t = bj
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ + 1
	t = bj
aJ:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lA = m.G28
	lB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[583])))
	if fM != lA {
		goto cD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c9&1 == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fN {
		bk = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN + 1
	bk = aE
aK:
	fS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		i = bk
		goto U
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		i = bk
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = bk
	goto U
cC:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cF
	}
	lx = m.G16
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fK, ly)
	a = m.M
	if lz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fL = Fn11023(m, c8)
	a = m.M
	if fL == 0 {
		goto aI
	}
	t = fL
	goto aJ
j:
	if aF != 0 {
		bk = aF
		goto aK
	}
	aA = t
	aB = 873
	aC = c7
	goto e
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fO != 0 {
		goto cH
	}
	fR = fQ
cI:
	lK = m.Env.PyLong_FromLong(m, fR+1)
	a = m.M
	aF = lK
	goto j
cD:
	lH = m.G29
	if fM != lH {
		goto cJ
	}
	oA = *(*float64)(unsafe.Add(a, uint32(t)+8))
	lI = m.Env.PyFloat_FromDouble(m, base.F64_add(oA, float64(1)))
	a = m.M
	aF = lI
	goto j
cE:
	fO = c9 & 2
	fP = int32(uint32(c9) >> 3)
	if fP == 1 {
		goto cG
	}
	if fP != 2 {
		goto cK
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	j9 = oq<<30 | or
	if fO != 0 {
		goto cL
	}
	ka = j9
cM:
	lC = m.Env.PyLong_FromLongLong(m, ka+1)
	a = m.M
	aF = lC
	goto j
cK:
	lD = m.G28
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+48))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, t, aE)
	a = m.M
	aF = lG
	goto j
cL:
	ka = 0 - j9
	goto cM
cJ:
	lJ = m.Env.PyNumber_Add(m, t, aE)
	a = m.M
	aF = lJ
	goto j
cH:
	fR = 0 - fQ
	goto cI
aM:
	ek = 0
	el = 875
	em = i
	goto H
cx:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cN
	}
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fY, lO)
	a = m.M
	if lP == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fZ = Fn11023(m, da)
	a = m.M
	if fZ == 0 {
		goto aM
	}
	u = fZ
	goto aD
k:
	if aH != 0 {
		h = aH
		goto aE
	}
	al = 0
	dY = b
	dZ = al
	aU = al
	b7 = u
	d0 = 875
	d1 = e
	d2 = al
	d3 = al
	d4 = i
	d5 = al
	d6 = al
	d7 = al
	d8 = al
	goto J
cO:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if f2 != 0 {
		goto cP
	}
	f5 = f4
cQ:
	l2 = m.Env.PyLong_FromLong(m, f5+1)
	a = m.M
	aH = l2
	goto k
cy:
	lX = m.G29
	if f0 != lX {
		goto cR
	}
	oB = *(*float64)(unsafe.Add(a, uint32(u)+8))
	lY = m.Env.PyFloat_FromDouble(m, base.F64_add(oB, float64(1)))
	a = m.M
	aH = lY
	goto k
cz:
	f2 = db & 2
	f3 = int32(uint32(db) >> 3)
	if f3 == 1 {
		goto cO
	}
	if f3 != 2 {
		goto cS
	}
	os = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	kb = os<<30 | ot
	if f2 != 0 {
		goto cT
	}
	kc = kb
cU:
	lS = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aH = lS
	goto k
cS:
	lT = m.G28
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, u, aG)
	a = m.M
	aH = lW
	goto k
cT:
	kc = 0 - kb
	goto cU
cR:
	lZ = m.Env.PyNumber_Add(m, u, aG)
	a = m.M
	aH = lZ
	goto k
cP:
	f5 = 0 - f4
	goto cQ
aN:
	en = h
	eo = 0
	ep = hC
	eq = i
	goto G
s:
	mK = m.G28
	hb = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < hb {
		goto cV
	}
	mL = m.G28
	*(*int32)(unsafe.Add(a, uint32(mL))) = hb + 1
cV:
	hc = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[575])))
	du = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[585])))
	mN = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mM, du, mN)
	a = m.M
	if bx == 0 {
		goto cW
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		F = bx
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd + 1
	F = bx
aO:
	mT = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[586])))
	mU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if hh == 0 {
		goto cX
	}
	mV = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, F, hg)
	a = m.M
	G = mV
cY:
	mX = m.G28
	hi = 882
	if G == 0 {
		dx = F
		dy = mX
		dz = hi
		goto aP
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto aQ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	mY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mZ = m.G21
	if mY == mZ {
		goto cZ
	}
	hp = b + 76
	aL = 0
	hq = -2147483647
	by = G
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m1
	bz = Fn11007(m, by, hp, hq)
	a = m.M
	if aL == 0 {
		goto V
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto V
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	m2 = m.G28
	if bz != 0 {
		goto c1
	}
	dx = 0
	dy = m2
	dz = hi
aP:
	aM = 0
	dY = b
	dZ = h
	aU = dx
	b7 = dy
	d0 = dz
	d1 = e
	d2 = aM
	d3 = aM
	d4 = i
	d5 = aM
	d6 = aM
	d7 = aM
	d8 = aM
	goto J
aH:
	if gi == 0 {
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	me = m.G28
	mf = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[583])))
	if gj != me {
		goto c2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dj&1 == 0 {
		goto c3
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gk {
		z = aI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gk + 1
	z = aI
aS:
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	gs = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[575])))
	dk = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[579])))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dk, mq)
	a = m.M
	if bp == 0 {
		goto c4
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		E = bp
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gt + 1
	E = bp
aU:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mv = m.G21
	if mu == mv {
		goto c5
	}
	aK = 0
	bq = E
	gA = b + 76
	gB = -2147483648
c6:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	p = Fn11007(m, bq, gA, gB)
	a = m.M
	if aK == gC {
		goto W
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gD {
		goto W
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gE
	if gE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	gF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gF {
		goto aV
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gG
	if gG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aV:
	if p == 0 {
		goto X
	}
	gH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G31
	if gH == mw {
		goto c7
	}
	mx = m.G32
	if gH != mx {
		goto c8
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gI != 2 {
		br = gI
		goto aW
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		gL = gJ
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gK + 1
	my = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gL = my
c9:
	dn = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(dn)))
	if gM <= 1073741823 {
		gT = gM
		dq = dn
		gU = cs
		goto aX
	}
	bs = dn
	bt = cs
aY:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		ar = bs
		as = bt
		goto t
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW == 0 {
		g2 = bs
		g3 = p
		g4 = bt
		goto aZ
	}
	ar = bs
	as = bt
t:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		v = ar
		g = z
		c = as
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		v = ar
		g = z
		c = as
		goto f
	}
	dI = h
	dJ = ar
	dK = z
	dL = as
	goto am
u:
	gi = base.B2i32(0 < cr)
	goto aH
Y:
	if bo == 0 {
		goto s
	}
	if bm&2 != 0 {
		goto da
	}
	gh = bo
db:
	cr = gh
	goto u
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	md = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bo = mc - md
	goto Y
aG:
	ma = m.Env.PyObject_RichCompare(m, h, ap, int32(4))
	a = m.M
	mb = Fn11116(m, ma)
	a = m.M
	di = mb
	goto cB
cA:
	l7 = m.G28
	if f8 != l7 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bm != dc {
		goto dd
	}
	bn = int32(uint32(bm) >> 3)
de:
	if bn == 0 {
		goto s
	}
	if bn == 1 {
		goto dc
	}
	ge = bn<<2 + 8
	de = h + ge
	df = bn
	dg = ap + ge
df:
	l8 = *(*int32)(unsafe.Add(a, uint32(de)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l8 - l9
	if uint32(df) < 2 {
		bo = dh
		goto Y
	}
	gf = -4
	if dh == 0 {
		de = de + gf
		df = df + -1
		dg = dg + gf
		goto df
	}
	bo = dh
	goto Y
dd:
	f9 = 3
	dd = bm & f9
	ga = dc & f9
	if !(uint32(dd) <= uint32(ga)) {
		cr = -1
		goto u
	}
	if !(uint32(ga) <= uint32(dd)) {
		cr = 1
		goto u
	}
	gb = 3
	gc = int32(uint32(bm) >> (uint(gb) % 32))
	gd = (gc - int32(uint32(dc)>>(uint(gb)%32))) * (1 - dd)
	if gd != 0 {
		cr = gd
		goto u
	}
	bn = gc
	goto de
da:
	gh = 0 - bo
	goto db
l:
	if aJ != 0 {
		z = aJ
		goto aS
	}
	hC = 878
	goto aN
dg:
	gn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gl != 0 {
		goto dh
	}
	gp = gn
di:
	mo = m.Env.PyLong_FromLong(m, gp+1)
	a = m.M
	aJ = mo
	goto l
c2:
	ml = m.G29
	if gj != ml {
		goto dj
	}
	oC = *(*float64)(unsafe.Add(a, uint32(i)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(1)))
	a = m.M
	aJ = mm
	goto l
c3:
	gl = dj & 2
	gm = int32(uint32(dj) >> 3)
	if gm == 1 {
		goto dg
	}
	if gm != 2 {
		goto dk
	}
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	kd = ou<<30 | ov
	if gl != 0 {
		goto dl
	}
	ke = kd
dm:
	mg = m.Env.PyLong_FromLongLong(m, ke+1)
	a = m.M
	aJ = mg
	goto l
dk:
	mh = m.G28
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	aJ = mk
	goto l
dl:
	ke = 0 - kd
	goto dm
dj:
	mn = m.Env.PyNumber_InPlaceAdd(m, i, aI)
	a = m.M
	aJ = mn
	goto l
dh:
	gp = 0 - gn
	goto di
X:
	ek = h
	el = 879
	em = z
	goto H
c4:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dn
	}
	mr = m.G16
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gu, ms)
	a = m.M
	if mt == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	gv = Fn11023(m, dk)
	a = m.M
	if gv == 0 {
		goto X
	}
	E = gv
	goto aU
c5:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gw + 1
do:
	gx = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gx {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gx + 1
dp:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	aK = dm
	bq = dl
	gA = b + 72
	gB = 1
	goto c6
Z:
	bw = 0
	aW = p
	aX = ds
	aY = z
	aZ = dt
	a0 = bw
	a1 = h
	a2 = bw
	a3 = bw
	a4 = bw
	a5 = bw
	goto n
a1:
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		goto a2
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g9
	if g9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	ha = 879
	mJ = Fn11127(m)
	a = m.M
	if mJ == 0 {
		jg = h
		jh = g7
		ji = ha
		jj = z
		dX = aq
		goto ar
	}
	cx = h
	cy = ha
	cz = z
	cA = aq
	goto R
aZ:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	ar = g2
	as = g4
	goto t
dq:
	gX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	mG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aq = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aq != 0 {
		goto dr
	}
	g7 = 0
	goto a1
a4:
	ds = 879
	dt = 0
	goto Z
c8:
	w = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if w != 0 {
		goto dq
	}
	goto a4
aX:
	*(*int32)(unsafe.Add(a, uint32(dq))) = gT + 1
	bs = dq
	bt = gU
	goto aY
ds:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gR {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gR + 1
dt:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741824 <= gS {
		bs = dp
		bt = ct
		goto aY
	}
	gT = gS
	dq = dp
	gU = ct
	goto aX
aW:
	if br < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mz = m.G1
	mA = m.G22
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+104371, b+48)
	a = m.M
	goto a4
c7:
	gN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gN == 2 {
		goto ds
	}
	br = gN
	goto aW
du:
	do = 0
	gO = 879
	if br < do {
		ds = gO
		dt = do
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	gP = m.G1
	if br == 1 {
		goto dv
	}
	gQ = 21920
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP + gQ
	mD = m.G22
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gP+45284, b+64)
	a = m.M
	ds = gO
	dt = do
	goto Z
dv:
	gQ = 104833
	goto dw
dr:
	bu = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bu == 0 {
		g7 = 1
		goto a1
	}
	gZ = 0
	mH = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mI = Fn11126(m, mH, 2)
	a = m.M
	if !(gZ <= mI) {
		bv = 0
		bK = h
		bL = w
		bM = bu
		bN = 879
		bO = z
		bP = bv
		bQ = bv
		bR = bv
		bS = bv
		bT = bv
		bU = gZ
		aT = aq
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g0 {
		ar = bu
		as = aq
		goto t
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g1
	if g1 != 0 {
		ar = bu
		as = aq
		goto t
	}
	g2 = bu
	g3 = w
	g4 = aq
	goto aZ
a5:
	dx = 0
	dy = hB
	dz = 882
	goto aP
cW:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dx
	}
	mO = m.G16
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.G28
	mR = m.Env.PyErr_GivenExceptionMatches(m, he, mP)
	a = m.M
	if mR == 0 {
		hB = mQ
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	mS = m.G28
	hf = Fn11023(m, du)
	a = m.M
	if hf == 0 {
		hB = mS
		goto a5
	}
	F = hf
	goto aO
cX:
	mW = m.Env.PyObject_GetAttr(m, F, hg)
	a = m.M
	G = mW
	goto cY
cZ:
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
dy:
	hm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hm {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hm + 1
dz:
	hn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	hp = b + 72
	aL = dw
	hq = 2
	by = dv
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[588])))
	hv = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = m.Env.PyObject_VectorcallMethod(m, m4, b+72, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < hx {
		goto a7
	}
	m5 = m.G28
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = hy
	if hy != 0 {
		goto a7
	}
	m6 = m.G28
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
a7:
	hz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hz {
		goto a8
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hA
	if hA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a8:
	if hw != 0 {
		v = hw
		g = i
		c = h
		goto f
	}
	hC = 882
	goto aN
bF:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto dA
	}
	m9 = m.G16
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, hF, na)
	a = m.M
	if nb == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	hG = Fn11023(m, dA)
	a = m.M
	if hG == 0 {
		goto I
	}
	H = hG
	goto ah
bG:
	dB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hH {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hH + 1
dB:
	hI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hI {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hI + 1
dC:
	hJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	hL = b + 72
	aN = dC
	bB = dB
	hM = 1
	goto bH
dD:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	no = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(no)+112))
	at = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if at != 0 {
		goto dE
	}
	jc = 0
	goto as
bb:
	aA = k
	aB = 870
	aC = 0
	goto e
bJ:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x != 0 {
		goto dD
	}
	goto bb
ak:
	*(*int32)(unsafe.Add(a, uint32(dG))) = h4 + 1
	bD = dG
	bE = h5
	goto al
dF:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = h2 + 1
dG:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= h3 {
		bD = dF
		bE = cv
		goto al
	}
	h4 = h3
	dG = dF
	h5 = cv
	goto ak
aj:
	if bC < 3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nh = m.G1
	ni = m.G22
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+104371, b)
	a = m.M
	goto bb
bI:
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY == 2 {
		goto dF
	}
	bC = hY
	goto aj
dH:
	dE = 0
	hZ = 870
	if bC < dE {
		aA = k
		aB = hZ
		aC = dE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	h0 = m.G1
	if bC == 1 {
		goto dI
	}
	h1 = 21920
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h0 + h1
	nl = m.G22
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, h0+45284, b+16)
	a = m.M
	aA = k
	aB = hZ
	aC = dE
	goto e
dI:
	h1 = 104833
	goto dJ
dE:
	bF = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bF == 0 {
		jc = 1
		goto as
	}
	ia = 0
	np = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	nq = Fn11126(m, np, 2)
	a = m.M
	if !(ia <= nq) {
		aO = 0
		bK = aO
		bL = x
		bM = bF
		bN = 870
		bO = d
		bP = aO
		bQ = aO
		bR = aO
		bS = aO
		bT = aO
		bU = ia
		aT = at
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ib {
		v = bF
		g = d
		c = at
		goto f
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		v = bF
		g = d
		c = at
		goto f
	}
	dI = x
	dJ = bF
	dK = d
	dL = at
	goto am
bc:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G28
	if nK != nL {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if io&1 == 0 {
		goto dL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		n = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
	n = c
bd:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[589])))
	q = Fn11204(m, v, nR, 1)
	a = m.M
	if q != 0 {
		goto dM
	}
	Y = b
	Z = c
	aa = v
	ab = 893
	ac = e
	ad = g
	ae = 0
	af = au
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
be:
	if dO != 0 {
		o = dN
		l = dO
		goto bc
	}
	i9 = 887
	ja = dN
	jb = j
	goto bN
dN:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[590])))
	nJ = m.Env.PyNumber_And(m, I, nI)
	a = m.M
	dN = I
	dO = nJ
	goto be
aa:
	if cw&1 == 0 {
		goto dO
	}
	il = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < il {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = il + 1
dP:
	o = am
	l = am
	goto bc
dQ:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nE = m.G28
	if nD != nE {
		goto dN
	}
	nF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = nF
	am = I
	goto aa
bL:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nu = m.G28
	nv = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[591])))
	if nt != nu {
		goto ab
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto dR
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if ie <= 1073741823 {
		goto dS
	}
	cw = bG
	am = c
	goto aa
v:
	if I != 0 {
		goto dQ
	}
	ij = 885
	ik = j
	goto bM
dT:
	nC = m.Env.PyLong_FromLong(m, int32(uint32(dM)>>30))
	a = m.M
	I = nC
	goto v
ab:
	nB = m.Env.PyNumber_Rshift(m, c, id)
	a = m.M
	I = nB
	goto v
dR:
	ig = bG & 2
	ih = int32(uint32(bG) >> 3)
	if ih == 1 {
		goto dU
	}
	if ih != 2 {
		goto dV
	}
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kf = ow<<30 | ox
	if ig != 0 {
		goto dW
	}
	eD = kf
dX:
	if eD < 0 {
		goto ab
	}
	nw = m.Env.PyLong_FromLongLong(m, int64(uint64(eD)>>30))
	a = m.M
	I = nw
	goto v
dS:
	*(*int32)(unsafe.Add(a, uint32(c))) = ie + 1
	cw = bG
	am = c
	goto aa
dU:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ig != 0 {
		goto dY
	}
	dM = ii
dZ:
	if 0 <= dM {
		goto dT
	}
	goto ab
dV:
	nx = m.G28
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+48))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, c, id)
	a = m.M
	I = nA
	goto v
dW:
	eD = 0 - kf
	goto dX
dY:
	dM = 0 - ii
	goto dZ
dO:
	im = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cw&2 == 0 {
		in = im
		goto d0
	}
	in = 1073741824 - im
d0:
	nG = m.Env.PyLong_FromLong(m, in&4095)
	a = m.M
	dN = am
	dO = nG
	goto be
bf:
	if dP != 0 {
		n = dP
		goto bd
	}
	is = 0
	Y = b
	Z = c
	aa = v
	ab = 889
	ac = e
	ad = g
	ae = is
	af = au
	ag = o
	ah = is
	ai = l
	aj = j
	goto b
dK:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[592])))
	nP = m.Env.PyNumber_And(m, c, nO)
	a = m.M
	dP = nP
	goto bf
dL:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if io&2 == 0 {
		ir = iq
		goto d1
	}
	ir = 1073741824 - iq
d1:
	nM = m.Env.PyLong_FromLong(m, ir&1073741823)
	a = m.M
	dP = nM
	goto bf
dM:
	it = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < it {
		goto bg
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iu
	if iu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[593])))
	av = m.Env.PyNumber_Lshift(m, j, nT)
	a = m.M
	if av == 0 {
		Y = b
		Z = c
		aa = q
		ab = 895
		ac = e
		ad = g
		ae = 0
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[594])))
	aP = m.Env.PyNumber_Lshift(m, l, nV)
	a = m.M
	if aP == 0 {
		L = b
		N = 896
		O = e
		P = g
		Q = q
		R = av
		S = au
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	aw = Fn11132(m, av, aP, 1)
	a = m.M
	if aw == 0 {
		aW = aP
		aX = 896
		aY = g
		aZ = q
		a0 = av
		a1 = c
		a2 = o
		a3 = n
		a4 = l
		a5 = j
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bi:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[595])))
	aQ = Fn11131(m, n, nX, 32)
	a = m.M
	if aQ == 0 {
		Y = b
		Z = c
		aa = q
		ab = 897
		ac = e
		ad = g
		ae = aw
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	aR = Fn11132(m, aw, aQ, 1)
	a = m.M
	if aR == 0 {
		iz = 0
		bK = c
		bL = iz
		bM = iz
		bN = 897
		bO = g
		bP = q
		bQ = j
		bR = o
		bS = l
		bT = n
		bU = aw
		aT = aQ
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto bj
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	iC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iC {
		goto bk
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iD
	if iD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bk:
	dQ = 0
	ax = Fn11132(m, aR, q, 1)
	a = m.M
	if ax == 0 {
		L = b
		N = 898
		O = e
		P = g
		Q = q
		R = aR
		S = dQ
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	iG = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[575])))
	dR = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[596])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dR, nZ)
	a = m.M
	if bH == 0 {
		goto d2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iH {
		ay = bH
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iH + 1
	ay = bH
bm:
	an = Fn11132(m, ax, ay, 1)
	a = m.M
	if an != 0 {
		goto d3
	}
	aW = ay
	aX = 900
	aY = g
	aZ = q
	a0 = ax
	a1 = c
	a2 = o
	a3 = n
	a4 = l
	a5 = j
	goto n
bn:
	Y = b
	Z = c
	aa = q
	ab = 900
	ac = e
	ad = g
	ae = ax
	af = dQ
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
d2:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto d4
	}
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, iI, n1)
	a = m.M
	if n2 == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iJ = Fn11023(m, dR)
	a = m.M
	if iJ == 0 {
		goto bn
	}
	ay = iJ
	goto bm
d3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto bo
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto bp
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	iO = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[575])))
	dS = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[597])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dS, n4)
	a = m.M
	if bI == 0 {
		goto d5
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iP {
		J = bI
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iP + 1
	J = bI
bq:
	n8 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[598])))
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if iT == 0 {
		goto d6
	}
	oa = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, J, iS)
	a = m.M
	K = oa
d7:
	if K != 0 {
		goto d8
	}
	jq = b
	jr = c
	js = 0
	jt = J
	ju = 901
	jv = e
	jw = g
	jx = q
	jy = an
	jz = o
	jA = n
	jB = l
	jC = j
	goto ag
br:
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = dQ
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
d5:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto d9
	}
	n5 = m.G16
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, iQ, n6)
	a = m.M
	if n7 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	iR = Fn11023(m, dS)
	a = m.M
	if iR == 0 {
		goto br
	}
	J = iR
	goto bq
d6:
	ob = m.Env.PyObject_GetAttr(m, J, iS)
	a = m.M
	K = ob
	goto d7
d8:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		goto bs
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bs:
	oc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	od = m.G21
	if oc == od {
		goto ea
	}
	bJ = K
	i0 = b + 76
	aS = 0
	i1 = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	az = Fn11007(m, bJ, i0, i1)
	a = m.M
	if aS == 0 {
		goto ac
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i2 {
		goto ac
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i3
	if i3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	i4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i4 {
		goto bt
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i5
	if i5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	if az != 0 {
		goto ec
	}
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = 0
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
ea:
	dT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iW {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iW + 1
ed:
	iX = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iX {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iX + 1
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iY {
		goto bu
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iZ
	if iZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bu:
	bJ = dT
	i0 = b + 72
	aS = dU
	i1 = 2
	goto eb
ec:
	i6 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[575])))
	of = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[578])))
	og = m.Env.PyDict_SetItem(m, oe, of, g)
	a = m.M
	if !(0 <= og) {
		L = b
		N = 904
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i7 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[575])))
	oi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[582])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, c)
	a = m.M
	if !(0 <= oj) {
		L = b
		N = 905
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i8 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = i8 + 1
ef:
	er = b
	es = c
	et = q
	ca = e
	eu = g
	ev = an
	ew = az
	ex = az
	ey = o
	ez = n
	eA = l
	eB = j
	goto x
b1:
	jl = 21920
	goto b2
bA:
	jq = bV
	jr = bW
	js = 0
	jt = bX
	ju = bY
	jv = bZ
	jw = b0
	jx = b1
	jy = b6
	jz = b3
	jA = b5
	jB = b4
	jC = b2
	goto ag
}
