//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p50"
	"unsafe"
)

func Fn602(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 42700
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 102944
	iP = m.G15
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, br+102398, b+80)
	a = m.M
d:
	iE = m.G1
	Fn632(m, iE+42679, 711, iE+1605)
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
	Fn632(m, il+42679, v, il+1605)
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
	jb = m.G25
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
	S = Fn619(m, jl)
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
	jr = m.G28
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
	js = Fn628(m, aQ, d6, d7, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn602(m, jt)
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
	i4 = m.G28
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
	aJ = Fn628(m, aI, du, dv, b9)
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
	iS = m.G17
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
	iI = Fn760(m, l3, l1+l2<<2, b+136, b4, b+132, l2, b2, iH+42700, b4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp + 42700
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp + 102944
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bp+102398, b+112)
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
	bs = Fn635(m, b5)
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
	i0 = m.G17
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
	b8 = Fn635(m, b7)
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
	i7 = m.G17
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
	cc = Fn635(m, cb)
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
	jh = Fn782(m, jg)
	a = m.M
	ck = jh
	goto ay
bu:
	je = m.G22
	if dI != je {
		goto ak
	}
	jf = Fn843(m, y, A)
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
	jE = m.G28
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
	d = Fn628(m, aT, ep, eq, er)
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
	Fn667(m, aR, by, by, by)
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
	jw = m.G17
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
	co = Fn635(m, cn)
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
	jH = m.G23
	if d == jH {
		goto aF
	}
	jI = m.G24
	if d == jI {
		goto aF
	}
	jJ = m.G5
	if d != jJ {
		goto cd
	}
aF:
	jK = m.G23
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
	jQ = m.G29
	if eF == jQ {
		goto ch
	}
	jR = m.G12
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
	j6 = Fn778(m)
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
	jU = m.G35
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+102482, b+32)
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
	eN = 21592
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM + eN
	jZ = m.G35
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eM+44210, b+48)
	a = m.M
	j2 = m.G5
	X = f
	Y = cr
	Z = j2
	aa = T
	goto c
cv:
	eN = 102944
	goto cw
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	e2 = m.G1
	if am != 0 {
		goto cx
	}
	e3 = 21592
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e2 + e3
	ka = m.G35
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e2+44210, b+64)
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
	j8 = Fn781(m, j7, 2)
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
	e3 = 102944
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
	kp = m.G17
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
	cB = Fn635(m, cA)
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
	kx = m.G28
	if kw == kx {
		goto cR
	}
	ag = 0
	a6 = E
	fy = b + 140
	fz = -2147483647
cS:
	ky = m.G24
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
		kK = m.G44
		kL = *(*int32)(unsafe.Add(a, uint32(kK)))
		Fn667(m, kL, bD, bD, bD)
		a = m.M
		kM = m.G5
		gD = bD
		gE = kM
		gF = 738
		goto cY
	}
c7:
	kN = m.G23
	if c == kN {
		goto a1
	}
	kO = m.G24
	if c == kO {
		goto a1
	}
	kP = m.G5
	if c != kP {
		goto c8
	}
a1:
	kQ = m.G23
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
	k9 = m.G23
	if c == k9 {
		goto ba
	}
	la = m.G24
	if c == la {
		goto ba
	}
	lb = m.G5
	if c != lb {
		goto dc
	}
ba:
	lc = m.G23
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
	cJ = Fn770(m, B, ah, bF)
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
	k4 = m.G15
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+60018, b+16)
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
	kZ = m.G15
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+60018, b)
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
	lj = m.G17
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, gX, lk)
	a = m.M
	if ll == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	gY = Fn635(m, cT)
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
	lv = m.G20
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
	lB = m.G20
	if ar == lB {
		bf = bL
		goto g
	}
	goto f
ds:
	hp = m.G1
	Fn632(m, hp+42679, 731, hp+1605)
	a = m.M
	Fn788(m, ad, b+168, b+172, b+164)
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
	Fn667(m, at, bh, bh, as)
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
	Fn788(m, bi, b+160, b+156, b+152)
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
	lH = m.G17
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, ht, lI)
	a = m.M
	if lJ != 0 {
		goto dM
	}
	P = 0
	goto h
bn:
	hu = Fn635(m, c5)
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
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dB + 14865
	i1 = m.G18
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, dB+55644, b)
	a = m.M
O:
	iX = m.G1
	Fn3161(m, iX+66250, 2039, iX+811)
	a = m.M
	bA = 0
j:
	m.G0 = b + 288
	return bA
a4:
	i4 = m.G5
	if cd == i4 {
		dC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dC + 9858
		i5 = m.G4
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
		i7 = m.Env.PyErr_Format(m, i6, dC+102649, b+16)
		a = m.M
		goto O
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[20])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[21])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[22])))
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
	ji = m.G28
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
	t = Fn3151(m, a7, dN, dO, dP)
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
	jj = m.G29
	if dU == jj {
		goto ba
	}
	jk = m.G12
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
	jw = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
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
	Fn3161(m, iG+66250, i, iG+811)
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
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dH, jf)
	a = m.M
	if jg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dI = Fn3164(m, ce)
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
	Fn3161(m, iF+66250, dz, iF+811)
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
	Fn3161(m, iC+66250, b6, iC+811)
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
	m9 = Fn3283(m)
	a = m.M
	if m9 != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ir
	iu = m.G1
	if W != 0 {
		goto bj
	}
	iv = 21592
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iu + iv
	na = m.G35
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, iu+44210, b+240)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW + 14865
	lZ = m.G18
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = m.Env.PyErr_Format(m, l2, gW+55644, b+112)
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
	jn = m.G35
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+102482, b+208)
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
	d3 = 21592
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d2 + d3
	jq = m.G35
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, d2+44210, b+224)
	a = m.M
	dr = ci
	ds = d1
	goto y
br:
	d3 = 102944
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
	jv = Fn3281(m, ju, 2)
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
	jy = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[24])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[26])))
	jD = m.G5
	B = Fn3143(m, jC)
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
	lP = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[21])))
	cI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[27])))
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
	lX = m.G28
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
	ab = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[28])))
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
	lL = m.G28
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
	bp = Fn3151(m, bo, gn, gp, 0)
	a = m.M
	Fn3129(m, cH)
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
	Fn3198(m, bp, gu, gu)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eK + 14865
	jU = m.G18
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eK+55644, b+32)
	a = m.M
	T = 2050
	U = d
	V = u
	goto c
bv:
	jE = m.G1
	bE = m.Env.PyObject_Repr(m, J)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[29])))
	er = 2047
	cn = 0
	jG = m.G5
	if bE == cn {
		iq = jG
		goto ad
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jI = m.G11
	if jH == jI {
		K = bE
		goto bH
	}
	jJ = m.G5
	es = Fn3308(m, bE, jF)
	a = m.M
	if es == 0 {
		iq = jJ
		goto ad
	}
	K = es
bH:
	et = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
	eu = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jN = m.G5
	bc = Fn3309(m, b+256, 3, jM+47, eu<<25>>31+int32(uint32(eu)>>2)&7)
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
	jP = m.G28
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
	be = Fn3151(m, bd, eC, eB, 0)
	a = m.M
	Fn3129(m, cq)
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
	Fn3198(m, be, eH, eH)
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eL + 9858
		jY = m.G4
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
		j0 = m.Env.PyErr_Format(m, jZ, eL+102649, b+48)
		a = m.M
		T = 2050
		U = d
		V = u
		goto c
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[32])))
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
	j6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW + 6961
	j9 = m.G18
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, eW+55644, b+64)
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
	kQ = m.G11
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
	kN = m.G18
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, kM+55644, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx + 20671
	kC = m.G18
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, fx+55644, b+80)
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
	fA = kt + 46674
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
	kn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
	cv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[35])))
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
	kd = m.G25
	ke = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[36])))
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
	kk = m.G22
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
	kg = m.G25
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
	kp = m.G17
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
	e4 = Fn3164(m, cv)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[37])))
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
	kz = m.G28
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
	Z = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[38])))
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
	fy = Fn3330(m, kG, fw)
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
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[26])))
	kK = m.G5
	x = Fn3143(m, kJ)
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
	fA = kL + 20671
	fB = x
	goto ay
ax:
	fD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	fE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	k7 = m.G5
	bi = Fn3309(m, b+256, 3, k6+46, fE<<25>>31+int32(uint32(fE)>>2)&7)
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
	kS = m.G25
	if cA == kS {
		kT = m.G25
		kU = *(*int32)(unsafe.Add(a, uint32(kT)+44))
		kV = m.T0[kU].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kV
		goto C
	}
	kW = m.G22
	if cA == kW {
		kX = m.G22
		kY = *(*int32)(unsafe.Add(a, uint32(kX)+44))
		kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kZ
		goto C
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[29])))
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
	k9 = m.G28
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
	bk = Fn3151(m, bj, fM, fN, 0)
	a = m.M
	Fn3129(m, cD)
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
	Fn3198(m, bk, fS, fS)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 47065
		lf = m.G18
		lg = *(*int32)(unsafe.Add(a, uint32(lf)))
		lh = m.Env.PyErr_Format(m, lg, f1+55644, b+96)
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
	f2 = Fn3330(m, lj, f0)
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[26])))
	ln = m.G5
	C = Fn3143(m, lm)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3 + 47065
	lo = m.G18
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_Format(m, lp, f3+55644, b+176)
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
	lG = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = P
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lJ = m.G5
	bn = Fn3309(m, b+256, 3, lI+38, f8<<25>>31+int32(uint32(f8)>>2)&7)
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
	ls = m.G11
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
	lu = m.G25
	if cE == lu {
		lv = m.G25
		lw = *(*int32)(unsafe.Add(a, uint32(lv)+44))
		lx = m.T0[lw].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lx
		goto J
	}
	ly = m.G22
	if cE == ly {
		lz = m.G22
		lA = *(*int32)(unsafe.Add(a, uint32(lz)+44))
		lB = m.T0[lA].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lB
		goto J
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[29])))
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
	lR = m.G17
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
	gA = Fn3164(m, cI)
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
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gX + 9858
		l5 = m.G4
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
		l7 = m.Env.PyErr_Format(m, l6, gX+102649, b+128)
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
	l8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[43])))
	l9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[44])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[45])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[46])))
	g5 = Fn3429(m, s, me)
	a = m.M
	if g5 < 0 {
		goto L
	}
	if g5 != 0 {
		goto aO
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[47])))
	g6 = Fn3429(m, s, mg)
	a = m.M
	if g6 < 0 {
		goto L
	}
	if g6 != 0 {
		goto aO
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[43])))
	g7 = Fn3429(m, s, mi)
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[48])))
	ha = Fn3429(m, s, mk)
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[49])))
	Q = Fn3143(m, mm)
	a = m.M
	if Q == 0 {
		E = he
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mo = m.G28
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
	hl = Fn3151(m, bt, hj, hk, 0)
	a = m.M
	Fn3129(m, c6)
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
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[50])))
	ho = Fn3429(m, s, mr)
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[51])))
	R = Fn3143(m, mt)
	a = m.M
	if R == 0 {
		E = hp
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mv = m.G28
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
	hw = Fn3151(m, bu, hu, hv, 0)
	a = m.M
	Fn3129(m, c9)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hz + 46674
	mx = m.G18
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, hz+55644, b+144)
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
	hA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[52])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hL + 46674
	mG = m.G18
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, hL+55644, b+160)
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
	hM = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[37])))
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
	mN = m.G9
	mO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[55])))
	if hO == mN {
		goto cU
	}
	mP = m.G33
	if hO != mP {
		goto cV
	}
cU:
	mQ = Fn3413(m, I, hP)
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
	mS = m.G23
	if A == mS {
		goto aY
	}
	mT = m.G24
	if A == mT {
		goto aY
	}
	mU = m.G5
	if A != mU {
		goto cY
	}
aY:
	mV = m.G23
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[26])))
	D = Fn3143(m, mX)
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
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[29])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m1 = m.G11
	if m0 == m1 {
		S = bR
		goto c1
	}
	hX = Fn3308(m, bR, mZ)
	a = m.M
	if hX == 0 {
		goto aQ
	}
	S = hX
c1:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = S
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bv = Fn3309(m, b+256, 3, m4+36, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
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
	m6 = m.G28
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
	bx = Fn3151(m, bw, h6, h7, 0)
	a = m.M
	Fn3129(m, de)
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
	Fn3198(m, bx, ic, ic)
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
	iv = 102944
	goto bk
}
func Fn4044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dK, i3, b, dL, bj, dM, cq, dN, cr, dO, cs, dP, i4, i5, ct, dQ int32
	var cu, dR, cv, dS, bk, i6, i7, i8, i9, ja, dT, dU, cw, cx, jb, cy int32
	var cz, az, aA, jc, jd, je, jf, dV, q, v, aR, aS, jg, cA, ae, jh int32
	var dW, cB, dX, cC, dY, ji, af, r, s, dZ, d0, jj, cD, jk, aT, d1 int32
	var d2, jl, jm, jn, d3, P, jo, d4, jp, d5, jq, jr, G, d6, d7, js int32
	var jt, bl, bm, d8, d9, ea, eb, aB, aU, ec, ed, i, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, bn, cE, eq, aV, bo, er, es, H int32
	var et, bp, eu, ev, ew, ex, ey, bq, ez, eA, br, eB, ju, eC, ag, Y int32
	var jv, eD, jw, jx, jy, jz, jA, cF, eE, cG, eF, jB, eG, cH, eH, jC int32
	var jD, cI, bs, eI, t, cJ, eJ, cK, jE, jF, jG, jH, eK, aC, jI, eL int32
	var jJ, eM, jK, jL, ah, eN, eO, eP, eQ, eR, eS, eT, jM, eU, jN, eV int32
	var jO, jP, k, aD, bt, eW, jQ, jR, eX, cL, jS, eY, eZ, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, e0, e1, j1, c, e2, e3, j2, j3, j4, e4, cM int32
	var cN, e5, e6, e7, e8, j5, j6, j7, j8, j9, ka, e9, cO, fa, kb, aE int32
	var kc, cP, fb, fc, bu, cQ, fd, fe, cR, ff, fg, cS, aW, cT, fh, fi int32
	var fj, bv, fk, kd, cU, cV, I, fl, aX, fm, ke, fn, kf, fo, kg, kh int32
	var l, bw, fp, ki, kj, fq, cW, kk, fr, fs, kl, km, kn, ko, kp, kq int32
	var kr, ks, ft, fu, kt, C, fv, fw, J, fx, fy, bx, aF, fz, fA, fB int32
	var fC, cX, cY, fD, fE, fF, by, ku, cZ, n, fG, aY, fH, fI, c0, kv int32
	var fJ, aZ, kw, aG, fK, fL, Q, bz, kx, fM, ky, fN, kz, kA, kB, kC int32
	var kD, kE, fO, kF, ai, aH, fP, fQ, aI, fR, fS, fT, g, kG, kH, kI int32
	var fU, fV, kJ, fW, fX, kK, kL, kM, fY, kN, fZ, f0, kO, kP, kQ, kR int32
	var u, f1, f2, f3, c1, kS, f4, a0, kT, aJ, f5, f6, f7, f8, c2, f9 int32
	var ga, gb, gc, gd, ge, c3, c4, aK, gf, kU, kV, kW, kX, kY, gg, gh int32
	var bA, K, L, c5, aL, c6, Z, kZ, gi, gj, gk, c7, gl, gm, gn, gp int32
	var k0, k1, gq, c8, k2, k3, d, c9, da, bB, bC, k4, k5, f, aj, gr int32
	var k6, k7, k8, gs, k9, la, db, aM, lb, lc, D, gt, gu, gv, gw, dc int32
	var dd, ld, le, gx, gy, gz, de, lf, bD, df, gA, j, gB, lg, lh, aN int32
	var dg, gC, gD, gE, li, lj, lk, ll, lm, ln, lo, lp, gF, gG, lq, aO int32
	var dh, di, dj, dk, e, gH, gI, gJ, a1, lr, ls, h, gK, gL, a2, lt int32
	var gM, lu, gN, lv, lw, R, dl, lx, gO, ly, gP, lz, lA, o, gQ, gR int32
	var dm, lB, gS, gT, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, bE int32
	var gU, dn, lN, bF, do, gV, p, dp, lO, gW, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, bG, w, dq, l4, gX, l5, l6, l7, l8, l9, ma int32
	var mb, mc, md, me, mf, bH, E, mg, mh, dr, aP, mi, mj, aa, gY, gZ int32
	var a3, mk, ml, mm, mn, mo, g0, mp, mq, mr, ms, g1, bI, bJ, bK, bL int32
	var g2, g3, a4, g4, g5, g6, g7, g8, g9, ha, hb, ds, hc, hd, dt, he int32
	var hf, du, hg, hh, hi, hj, hk, bM, hl, hm, hn, ho, bN, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, bO, S, x, y, T, U, V, W, z, A, B, a5, bP, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, X, dv, mt, hU, hV, dw, hW int32
	var a6, hX, dx, hY, a7, a8, hZ, h0, h1, h2, bQ, h3, h4, h5, h6, h7 int32
	var h8, aQ, bR, bS, mu, mv, bT, h9, ia, ib, ic, id, ie, dy, dz, bU int32
	var bV, bW, bX, bY, ig, bZ, ih, ii, ij, ik, dA, il, im, N, O, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dB, dC, dD, b8, dE, in, dF, dG, b9 int32
	var io, ip, ca, iq, ir, cb, is, it, iu, mw, cc, cd, ce, cf, cg, dH int32
	var dI, ch, ci, iv, a9, ba, bb, bc, bd, be, bf, ak, al, am, an, ao int32
	var ap, aq, ar, iw, ix, as, at, au, av, aw, ax, ay, iy, iz, iA, iB int32
	var iC, iD, ab, ac, F, ad, iE, iF, iG, iH, cj, iI, iJ, ck, iK, iL int32
	var cl, iM, iN, bg, cm, mx, my, mz, cn, iO, iP, co, iQ, iR, cp, iS int32
	var iT, iU, bh, bi int32
	var mA, mB, mC, mD, iV, iW, mE, mF, iX, dJ, iY, mG, mH, iZ, i0, mI int64
	var mJ, i1, i2 int64
	var mK, mL, mM float64
	_, _, _, _, _ = i8, kE, kY, mv, mz
	dK = 0
	i3 = m.G0
	b = i3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	dL = m.G1
	mA = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mB
	if l3 == dK {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto k
	}
	if bj == 0 {
		goto ap
	}
	dM = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 7067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 21592
	i6 = m.G15
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bk+102398, b+32)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if co == 0 {
		goto t
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iQ {
		goto t
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iR
	if iR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iS {
		goto u
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iT
	if iT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
u:
	iU = m.G1
	Fn3936(m, iU+7054, 183, iU+2554)
	a = m.M
	bh = b
	bi = 0
m:
	m.G0 = bh + 176
	return bi
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cn == 0 {
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iO {
		goto l
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iP
	if iP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 7067
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 21592
	mx = m.G15
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, cm+102398, b+64)
	a = m.M
	goto k
bx:
	bg = aA + 2
	goto g
by:
	bg = aA + 3
	goto g
bz:
	bg = l2 + cx
	goto g
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cA = jg
bA:
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	if ae == 0 {
		goto bB
	}
	jh = m.G5
	if ae != jh {
		goto bC
	}
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if dW != 0 {
		cA = dW
		goto bA
	}
	cB = 0
	af = cB
	r = cB
	s = cB
bD:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[59])))
	cD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[60])))
	jk = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jj, cD, jk)
	a = m.M
	if aT == dZ {
		goto bE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		P = aT
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1 + 1
	P = aT
as:
	jo = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[61])))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d5 == 0 {
		goto bF
	}
	jq = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, P, d4)
	a = m.M
	G = jq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	if G == 0 {
		H = P
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G28
	if js == jt {
		goto bH
	}
	aB = 0
	aU = G
	ec = b + 116
	ed = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	i = Fn3935(m, aU, ec, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	if aB == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
au:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ei
	if i == ei {
		goto bJ
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ej
	if r == ej {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto w
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bn = 200
	cE = 0
	eq = m.Env.PyObject_Size(m, i)
	a = m.M
	if eq != -1 {
		goto bK
	}
	N = cE
	O = bn
b:
	b0 = 0
	b1 = N
	b2 = b0
	b3 = i
	b4 = b0
	b5 = O
	b6 = b0
	b7 = b0
z:
	dB = b1
	dC = 0
	dD = b2
	b8 = b3
	dE = b4
	in = b5
	dF = b6
	dG = b7
bL:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == 0 {
		goto A
	}
	io = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < io {
		goto A
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ip
	if ip != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca == 0 {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iq {
		goto B
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ir
	if ir != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
B:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cb == 0 {
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < is {
		goto C
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = it
	if it != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
C:
	iu = m.G1
	Fn3936(m, iu+7054, in, iu+2554)
	a = m.M
	if b8 != 0 {
		goto bM
	}
	a9 = dB
	ba = dC
	bb = dD
	bc = dE
	bd = 0
	be = dF
	bf = dG
D:
	if a9 == 0 {
		as = ba
		at = bb
		au = b
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto E
	}
	ak = a9
	al = ba
	am = bb
	an = b
	ao = bc
	ap = bd
	aq = be
	ar = bf
o:
	iw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iw {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ix
	if ix != 0 {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	as = al
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
E:
	if av == 0 {
		goto F
	}
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto F
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iz
	if iz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto G
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iB
	if iB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if ax == 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = as
	ac = at
	F = au
	ad = aw
p:
	if ac == 0 {
		goto H
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto H
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	if ab == 0 {
		goto I
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto I
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cj == 0 {
		goto J
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iI {
		goto J
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iJ
	if iJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
J:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if ck == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
K:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if cl == 0 {
		bh = F
		bi = ad
		goto m
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iM {
		bh = F
		bi = ad
		goto m
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iN
	if iN != 0 {
		bh = F
		bi = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bh = F
	bi = ad
	goto m
av:
	dT = 3
	dU = l2 & dT
	if dU == dT {
		cz = l2
		goto bN
	}
	cw = b + 88 + l2<<2
	cx = 0
bO:
	jb = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jb == 0 {
		goto bz
	}
	cy = cx + 1
	if dU^cy != 3 {
		cw = cw + 4
		cx = cy
		goto bO
	}
	cz = l2 + cy
bN:
	if uint32(l2) < 3 {
		goto n
	}
	az = b + 88 + cz<<2
	aA = cz
bP:
	jc = *(*int32)(unsafe.Add(a, uint32(az)))
	if jc == 0 {
		bg = aA
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if jd != 0 {
		goto bQ
	}
	bg = aA + 1
	goto g
bu:
	i9 = m.G1
	ja = Fn3991(m, l3, dM, b+112, b+88, l2, bj, i9+7067)
	a = m.M
	if ja < 0 {
		goto k
	}
	goto av
ap:
	if l2 != 3 {
		goto bw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dQ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dQ + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dR + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dS + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto n
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	i4 = m.G1
	i5 = Fn3991(m, l3, dM, b+112, b+88, l2, bj, i4+7067)
	a = m.M
	if i5 < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto av
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dO + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	goto aq
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	goto ar
bQ:
	je = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if je == 0 {
		goto bx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if jf == 0 {
		goto by
	}
	dV = aA + 4
	if dV != 3 {
		az = az + 16
		aA = dV
		goto bP
	}
	goto n
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX + 1
bX:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bY:
	ji = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	r = cC
	s = ji
	goto bD
aw:
	if 1073741823 < dI {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	iv = dI + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iv
	if iv != 0 {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	a9 = cc
	ba = cd
	bb = ce
	bc = cf
	bd = cg
	be = ch
	bf = ci
	goto D
L:
	ig = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = af
	if bZ == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ih {
		goto M
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ii
	if ii != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ij {
		goto N
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ik
	if ik != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	dA = 0
	if s == dA {
		goto O
	}
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto O
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = im
	if im != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
P:
	dz = 0
	bU = dz
	bV = dz
	bW = eC
	bX = br
	bY = dz
	goto L
c:
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	if z == bP {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if x == 0 {
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hL {
		goto R
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hM
	if hM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if A == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto S
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if B == 0 {
		goto T
	}
	hP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hP {
		goto T
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hQ
	if hQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto U
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	hT = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	X = *(*int32)(unsafe.Add(a, uint32(hT)))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(hT))) = dv
	if X == dv {
		goto bZ
	}
	mt = m.G5
	if X != mt {
		goto b0
	}
bZ:
	if X == 0 {
		goto V
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto V
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	hY = 0
	a7 = hY
	a8 = hY
	hZ = dv
b1:
	Fn4000(m, a5, b+160, b+108, b+104)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h0 {
		goto ax
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h1
	if h1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = hZ
	if bQ == 0 {
		goto W
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h3 {
		goto W
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h4
	if h4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
W:
	if a8 == 0 {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	if a7 == 0 {
		goto Y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h7 {
		goto Y
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8
	if h8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == 0 {
		goto ay
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mu == aQ {
		goto ay
	}
	mv = m.Env.PyException_SetTraceback(m, bS, aQ)
	a = m.M
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = bS
	if bT == 0 {
		goto Z
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h9 {
		goto Z
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ia
	if ia != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Z:
	if bR == 0 {
		goto aa
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aa
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if aQ == 0 {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto ab
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ie
	if ie != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	bU = S
	bV = T
	bW = U
	bX = V
	bY = W
	goto L
az:
	bO = 0
	S = bO
	x = hD
	y = hE
	T = bO
	U = hF
	V = bO
	W = bO
	z = hG
	A = hH
	B = hI
	goto c
b2:
	bC = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[62])))
	f = Fn3929(m, k5, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	if f != 0 {
		goto b3
	}
	aj = 0
	S = d
	x = bC
	y = aj
	T = aj
	U = gq
	V = aj
	W = aj
	z = aj
	A = aj
	B = aj
	goto c
ac:
	bB = 0
	hD = bB
	hE = bB
	hF = c9
	hG = da
	hH = bB
	hI = bB
	goto az
aA:
	gq = 190
	c8 = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[63])))
	d = Fn3929(m, k3, c8, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	c9 = gq
	da = c8
	goto ac
ad:
	kZ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[64])))
	if gi != Z {
		goto b4
	}
	gl = 0
b5:
	gm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	if gl == 0 {
		goto aA
	}
	gp = 0
	k0 = m.G44
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	Fn4020(m, k1, gp)
	a = m.M
	c9 = 187
	da = gp
	goto ac
bK:
	aC = m.Env.PyLong_FromSsize_t(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	if aC == 0 {
		N = cE
		O = bn
		goto b
	}
	jI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[65])))
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eM == 0 {
		goto b6
	}
	jK = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	ah = jK
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if ah == 0 {
		N = cE
		O = bn
		goto b
	}
	eN = 0
	eO = Fn4031(m, aC, ah)
	a = m.M
	if eO < eN {
		N = eN
		O = bn
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eS {
		goto aD
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if eO != 0 {
		goto b8
	}
	c3 = 0
	c4 = eR
	aK = i
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if gf <= 1073741823 {
		goto ca
	}
	ab = c3
	ac = c4
	F = b
	ad = aK
	goto p
d:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	bp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bp == et {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if H == ew {
		goto af
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bq == 0 {
		goto ag
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ag:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	eB = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ju = m.G35
	eC = 185
	if eB == br {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(ju)))
	if ag == Y {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if eD&67108864 == 0 {
		goto cb
	}
	jw = Fn4025(m, ag, Y)
	a = m.M
	cI = jw
aE:
	bs = 0
	if cI == bs {
		bU = bs
		bV = bs
		bW = eC
		bX = br
		bY = bs
		goto L
	}
ah:
	eI = m.G1
	Fn3936(m, eI+7054, 185, eI+2554)
	a = m.M
	Fn4000(m, aS, b+172, b+164, b+168)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		cK = cJ
		goto cc
	}
	eJ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eJ
	cK = eJ
cc:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[66])))
	if jF == 0 {
		goto aA
	}
	jG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jH = m.G11
	if jG != jH {
		goto cd
	}
	if 1073741823 < cK {
		Z = t
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cK + 1
	Z = t
	goto ad
bE:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aF
	}
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d2, jm)
	a = m.M
	if jn != 0 {
		goto ce
	}
	H = 0
	goto d
aF:
	d3 = Fn3943(m, cD)
	a = m.M
	if d3 != 0 {
		P = d3
		goto as
	}
	H = 0
	goto d
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bF:
	jr = m.Env.PyObject_GetAttr(m, P, d4)
	a = m.M
	G = jr
	goto bG
bH:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8 + 1
cf:
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d9 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	aB = bl
	aU = bm
	ec = b + 112
	ed = 2
	goto bI
bJ:
	aV = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bo == aV {
		H = aV
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < er {
		H = aV
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = es
	if es != 0 {
		H = aV
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	H = aV
	goto d
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	if -1 < jy {
		goto q
	}
	if -1 < eD {
		goto q
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if jz&1073741824 == 0 {
		goto q
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if jA&64 == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cF == 0 {
		goto ch
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if eE < 1 {
		goto P
	}
	cG = cF + 16
	eF = eE
ci:
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jB == Y {
		goto ah
	}
	eG = eF + -1
	if eG == 0 {
		goto P
	}
	cG = cG + 4
	eF = eG
	goto ci
q:
	jD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cI = jD
	goto aE
ch:
	cH = ag
cj:
	if cH == 0 {
		goto ck
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if eH != Y {
		cH = eH
		goto cj
	}
	goto ah
ck:
	jC = m.G20
	cI = base.B2i32(Y == jC)
	goto aE
cd:
	eK = m.Env.PyObject_Str(m, t)
	a = m.M
	if eK != 0 {
		Z = eK
		goto ad
	}
	c9 = 187
	da = 0
	goto ac
b6:
	jL = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	ah = jL
	goto b7
f:
	c6 = 0
	b1 = aL
	b2 = I
	b3 = i
	b4 = c6
	b5 = 202
	b6 = c6
	b7 = c6
	goto z
a:
	c5 = 0
	dB = K
	dC = n
	dD = I
	b8 = i
	dE = c5
	in = L
	dF = c5
	dG = c5
	goto bL
ca:
	gh = gf + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh
	bA = 0
	cc = bA
	cd = c3
	ce = c4
	cf = bA
	cg = aK
	dH = aK
	dI = gh
	ch = bA
	ci = bA
	goto aw
aH:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gg
	K = gg
	L = Q
	goto a
aI:
	kU = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kU
	kV = m.G1
	kW = m.G15
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+60018, b+16)
	a = m.M
	goto aH
b8:
	jM = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[65])))
	jN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eV == 0 {
		goto cl
	}
	jO = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, v, eU)
	a = m.M
	k = jO
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	aD = 201
	bt = 0
	if k == bt {
		N = bt
		O = aD
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jQ = m.G25
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[67])))
	if eW != jQ {
		goto cn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cL&1 == 0 {
		goto co
	}
	jS = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = jS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c == 0 {
		N = bt
		O = aD
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = m.G25
	j4 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[68])))
	if j2 != j3 {
		goto cp
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM&1 == 0 {
		goto cq
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		e6 = cN
		goto cr
	}
	e5 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	e6 = e5
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	cP = e6
	fb = c
cs:
	if 1073741823 < cP {
		goto aK
	}
	fc = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	cQ = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cQ
	if cQ == bu {
		N = bu
		O = aD
		goto b
	}
	fd = 0
	fe = Fn4043(m, fb, cQ)
	a = m.M
	if fe < fd {
		N = fd
		O = aD
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ff = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	if fe == cS {
		goto ct
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cT {
		fi = cT
		goto cu
	}
	fh = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh
	fi = fh
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	cU = fi
	cV = aW
	I = aW
cv:
	if 1073741823 < cU {
		goto aM
	}
	fl = cU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	if aX == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	ke = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[65])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fo == fm {
		goto cw
	}
	kg = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, v, fn)
	a = m.M
	l = kg
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	bw = 0
	if l == bw {
		aL = bw
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ki = m.G25
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[67])))
	if fp != ki {
		goto cy
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cW&1 == 0 {
		goto cz
	}
	kk = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	C = kk
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	if C == 0 {
		aL = bw
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	J = Fn4021(m, C, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	if J == 0 {
		aL = bw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	aF = m.Env.PyLong_FromLong(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	if aF == bx {
		aL = bx
		goto f
	}
	fz = 0
	fA = Fn4043(m, J, aF)
	a = m.M
	if fA < fz {
		aL = fz
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	if fA == cX {
		goto cA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		fE = cY
		goto cB
	}
	fD = cY + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	fE = fD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cZ = fE
	n = J
cC:
	if 1073741823 < cZ {
		goto aQ
	}
	fG = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	if aY == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+56))
	if c0 == fH {
		goto aR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if kv == 0 {
		goto aR
	}
	fJ = m.G5
	aZ = m.Env.PySlice_New(m, fJ, I, fJ)
	a = m.M
	if aZ == 0 {
		goto aS
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aG = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	Q = 203
	bz = 0
	if aG == bz {
		K = bz
		L = Q
		goto a
	}
	kx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[69])))
	ky = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if fN == 0 {
		goto cD
	}
	kz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, v, fM)
	a = m.M
	ai = kz
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	if ai == 0 {
		K = bz
		L = Q
		goto a
	}
	aH = Fn4032(m, aG, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	if aH == 0 {
		K = bz
		L = Q
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aI
	fR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fR {
		goto aV
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fS
	if fS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = m.Env.PyObject_Size(m, i)
	a = m.M
	if fT == -1 {
		K = aI
		L = Q
		goto a
	}
	g = m.Env.PyLong_FromSsize_t(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	if g == 0 {
		K = aI
		L = Q
		goto a
	}
	kG = m.G5
	if g == kG {
		goto cF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kI = m.G25
	if kH != kI {
		goto ak
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fU) {
		goto cG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(fV) {
		goto aW
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fW = kJ * (1 - fV&3)
	if fW != 0 {
		goto cH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fX + 1
	u = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	if u == 0 {
		K = aI
		L = Q
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f3)+56))
	if c1 == 0 {
		goto aI
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if kS == 0 {
		goto aI
	}
	f4 = m.G5
	a0 = m.Env.PySlice_New(m, u, f4, f4)
	a = m.M
	if a0 == 0 {
		goto aH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f5 {
		goto aY
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f6
	if f6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	if aJ == 0 {
		K = aI
		L = Q
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto aZ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	c2 = Fn4032(m, aH, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	if c2 == 0 {
		K = aI
		L = Q
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f9 {
		goto a0
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ga
	if ga != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gb {
		goto a1
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gc
	if gc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gd {
		goto a2
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ge
	if ge != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	c3 = n
	c4 = I
	aK = c2
	goto b9
cl:
	jP = m.Env.PyObject_GetAttr(m, v, eU)
	a = m.M
	k = jP
	goto cm
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eY != 0 {
		goto cJ
	}
	e1 = e0
cK:
	j1 = m.Env.PyLong_FromLong(m, e1+-3)
	a = m.M
	c = j1
	goto h
cn:
	jY = m.G22
	if eW != jY {
		goto cL
	}
	mK = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mK, float64(-3)))
	a = m.M
	c = jZ
	goto h
co:
	eY = cL & 2
	eZ = int32(uint32(cL) >> 3)
	if eZ == 1 {
		goto cI
	}
	if eZ != 2 {
		goto cM
	}
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	iV = mC<<30 | mD
	if eY != 0 {
		goto cN
	}
	iW = iV
cO:
	jT = m.Env.PyLong_FromLongLong(m, iW+-3)
	a = m.M
	c = jT
	goto h
cM:
	jU = m.G25
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, k, eX)
	a = m.M
	c = jX
	goto h
cN:
	iW = 0 - iV
	goto cO
cL:
	j0 = m.Env.PyNumber_Subtract(m, k, eX)
	a = m.M
	c = j0
	goto h
cJ:
	e1 = 0 - e0
	goto cK
r:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		N = bt
		O = aD
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = kc
	fb = aE
	goto cs
cP:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e7 != 0 {
		goto cQ
	}
	cO = e9
cR:
	fa = base.I32_div_s(cO, int32(2))
	kb = m.Env.PyLong_FromLong(m, fa-base.B2i32(cO < fa<<1))
	a = m.M
	aE = kb
	goto r
cp:
	ka = m.Env.PyNumber_FloorDivide(m, c, e4)
	a = m.M
	aE = ka
	goto r
cq:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto cP
	}
	if e8 != 2 {
		goto cS
	}
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	iX = mE<<30 | mF
	if e7 != 0 {
		goto cT
	}
	dJ = iX
cU:
	iY = base.I64_div_s(dJ, int64(2))
	j5 = m.Env.PyLong_FromLongLong(m, iY-base.I64_extend_i32_u(base.B2i32(dJ < iY<<1)))
	a = m.M
	aE = j5
	goto r
cS:
	j6 = m.G25
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+48))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+116))
	j9 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	aE = j9
	goto r
cT:
	dJ = 0 - iX
	goto cU
cQ:
	cO = 0 - e9
	goto cR
ct:
	fj = 0
	bv = m.Env.PyLong_FromLong(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if bv == fj {
		N = cS
		O = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	fk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kd = *(*int32)(unsafe.Add(a, uint32(fk)))
	cU = kd
	cV = fk
	I = bv
	goto cv
cw:
	kh = m.Env.PyObject_GetAttr(m, v, fn)
	a = m.M
	l = kh
	goto cx
cV:
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fr != 0 {
		goto cW
	}
	fu = ft
cX:
	kt = m.Env.PyLong_FromLong(m, fu+-3)
	a = m.M
	C = kt
	goto i
cy:
	kq = m.G22
	if fp != kq {
		goto cY
	}
	mL = *(*float64)(unsafe.Add(a, uint32(l)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_add(mL, float64(-3)))
	a = m.M
	C = kr
	goto i
cz:
	fr = cW & 2
	fs = int32(uint32(cW) >> 3)
	if fs == 1 {
		goto cV
	}
	if fs != 2 {
		goto cZ
	}
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iZ = mG<<30 | mH
	if fr != 0 {
		goto c0
	}
	i0 = iZ
c1:
	kl = m.Env.PyLong_FromLongLong(m, i0+-3)
	a = m.M
	C = kl
	goto i
cZ:
	km = m.G25
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, l, fq)
	a = m.M
	C = kp
	goto i
c0:
	i0 = 0 - iZ
	goto c1
cY:
	ks = m.Env.PyNumber_Subtract(m, l, fq)
	a = m.M
	C = ks
	goto i
cW:
	fu = 0 - ft
	goto cX
cA:
	fF = 0
	by = m.Env.PyLong_FromLong(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	if by == fF {
		aL = cX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	cZ = ku
	n = by
	goto cC
cD:
	kF = m.Env.PyObject_GetAttr(m, v, fM)
	a = m.M
	ai = kF
	goto cE
aS:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	K = fO
	L = 203
	goto a
aR:
	kA = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kA
	kB = m.G1
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+60018, b)
	a = m.M
	goto aS
cF:
	kQ = m.G5
	kR = m.Env.PyNumber_Subtract(m, kQ, n)
	a = m.M
	u = kR
	goto e
ak:
	kP = Fn4024(m, g, n)
	a = m.M
	u = kP
	goto e
aW:
	kN = m.G25
	fZ = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	if fZ == 0 {
		goto ak
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	if f0 == 0 {
		goto ak
	}
	kO = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	u = kO
	goto e
cG:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if kM&1 == 0 {
		goto aW
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fY {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fY + 1
	u = g
	goto e
cH:
	kK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kL = m.Env.PyLong_FromSsize_t(m, kK*(1-fU&3)-fW)
	a = m.M
	u = kL
	goto e
b4:
	gj = 0
	gk = m.Env.PyUnicode_Contains(m, Z, gi)
	a = m.M
	if !(gk < gj) {
		gl = base.B2i32(gk != 1)
		goto b5
	}
	c7 = 0
	hD = c7
	hE = Z
	hF = 187
	hG = gj
	hH = c7
	hI = c7
	goto az
b3:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gr + 1
c2:
	k6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k7 = m.G25
	if k6 != k7 {
		goto c3
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if k8&2 != 0 {
		goto c4
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		aM = q
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gs + 1
	aM = q
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	D = m.Env.PyObject_VectorcallMethod(m, lc, b+112, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gv {
		goto a5
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gw
	if gw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	dc = 194
	dd = 0
	if D != 0 {
		goto c5
	}
	dh = 0
	di = dc
	dj = dd
a6:
	dk = 0
	hw = dh
	hx = dk
	hy = di
	hz = dj
	hA = dk
	hB = dk
c6:
	hC = 0
	S = d
	x = hw
	y = hx
	T = f
	U = hy
	V = hC
	W = hC
	z = hz
	A = hA
	B = hB
	goto c
al:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ + 1
c7:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, ls, b+112, int32(-2147483647), a1)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gK {
		goto a8
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gL
	if gL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if h != 0 {
		goto c8
	}
	a2 = 0
	S = d
	x = a2
	y = a2
	T = f
	U = 197
	V = a2
	W = e
	z = a1
	A = a2
	B = a2
	goto c
a9:
	if db != 0 {
		aM = db
		goto a3
	}
	dh = bC
	di = 194
	dj = d
	goto a6
c3:
	la = m.Env.PyNumber_Absolute(m, q)
	a = m.M
	db = la
	goto a9
c4:
	k9 = Fn4045(m, q)
	a = m.M
	db = k9
	goto a9
c5:
	ld = *(*int32)(unsafe.Add(a, uint32(D)+4))
	le = m.G25
	if ld != le {
		goto c9
	}
	gx = *(*int32)(unsafe.Add(a, uint32(D)))
	if gx <= 1073741823 {
		goto da
	}
	j = D
am:
	gB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lg = m.G25
	lh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[72])))
	if gB != lg {
		goto db
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dg&1 == 0 {
		goto dc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gC {
		e = aN
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gC + 1
	e = aN
	goto al
ba:
	if 1073741823 < df {
		j = bD
		goto am
	}
	gA = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		j = bD
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = bD
	goto am
c9:
	gz = m.Env.PyNumber_Long(m, D)
	a = m.M
	if gz != 0 {
		goto dd
	}
	de = 0
	hw = de
	hx = D
	hy = dc
	hz = dd
	hA = de
	hB = de
	goto c6
da:
	gy = gx + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gy
	bD = D
	df = gy
	goto ba
dd:
	lf = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = gz
	df = lf
	goto ba
j:
	if aO != 0 {
		e = aO
		goto al
	}
	dh = j
	di = dc
	dj = dd
	goto a6
de:
	gF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gD != 0 {
		goto df
	}
	gG = gF
dg:
	lq = m.Env.PyLong_FromLong(m, gG+1)
	a = m.M
	aO = lq
	goto j
db:
	ln = m.G22
	if gB != ln {
		goto dh
	}
	mM = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lo = m.Env.PyFloat_FromDouble(m, base.F64_add(mM, float64(1)))
	a = m.M
	aO = lo
	goto j
dc:
	gD = dg & 2
	gE = int32(uint32(dg) >> 3)
	if gE == 1 {
		goto de
	}
	if gE != 2 {
		goto di
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	i1 = mI<<30 | mJ
	if gD != 0 {
		goto dj
	}
	i2 = i1
dk:
	li = m.Env.PyLong_FromLongLong(m, i2+1)
	a = m.M
	aO = li
	goto j
di:
	lj = m.G25
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+48))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, aN, j)
	a = m.M
	aO = lm
	goto j
dj:
	i2 = 0 - i1
	goto dk
dh:
	lp = m.Env.PyNumber_Add(m, aN, j)
	a = m.M
	aO = lp
	goto j
df:
	gG = 0 - gF
	goto dg
c8:
	lt = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[73])))
	lu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gN == 0 {
		goto dl
	}
	lv = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, q, gM)
	a = m.M
	R = lv
dm:
	dl = 198
	if R != 0 {
		goto dn
	}
	gU = 0
do:
	dn = 0
	S = d
	x = gU
	y = dn
	T = f
	U = dl
	V = h
	W = e
	z = a1
	A = dn
	B = dn
	goto c
dl:
	lw = m.Env.PyObject_GetAttr(m, q, gM)
	a = m.M
	R = lw
	goto dm
bb:
	hv = 0
	S = d
	x = hs
	y = ht
	T = f
	U = hu
	V = h
	W = e
	z = a1
	A = hv
	B = hv
	goto c
bc:
	hs = 0
	ht = hr
	hu = dl
	goto bb
s:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lO = m.G11
	if dp != lO {
		goto dp
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		w = e
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	w = e
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l4 = m.G11
	if dq != l4 {
		goto dq
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		E = h
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gX + 1
	E = h
be:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dr
	aP = Fn3935(m, mh, b+116, -2147483647)
	a = m.M
	if aP != 0 {
		goto dr
	}
	S = d
	x = w
	y = p
	T = f
	U = 199
	V = h
	W = e
	z = E
	A = 0
	B = dr
	goto c
bf:
	if 1073741823 < do {
		p = bF
		goto s
	}
	gV = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		p = bF
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = bF
	goto s
ds:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = bE
	do = lN
	goto bf
dn:
	lx = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[75])))
	ly = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gP == 0 {
		goto dt
	}
	lz = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, R, gO)
	a = m.M
	o = lz
du:
	if o == 0 {
		hr = R
		goto bc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G11
	if dm != lB {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(o)))
	if gS <= 1073741823 {
		goto dw
	}
	p = o
	goto s
dt:
	lA = m.Env.PyObject_GetAttr(m, R, gO)
	a = m.M
	o = lA
	goto du
dv:
	lC = m.G25
	if dm != lC {
		goto dx
	}
	lD = m.G25
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bE = lF
bh:
	if bE != 0 {
		goto ds
	}
	gU = o
	goto do
dw:
	gT = gS + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gT
	bF = o
	do = gT
	goto bf
dx:
	lG = m.G22
	if dm == lG {
		lH = m.G22
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bE = lJ
		goto bh
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[76])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	bE = lM
	goto bh
dp:
	lP = m.G25
	if dp != lP {
		goto dy
	}
	lQ = m.G25
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+44))
	lS = m.T0[lR].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bG = lS
bi:
	if bG == 0 {
		hr = p
		goto bc
	}
	w = bG
	goto bd
dy:
	lT = m.G22
	if dp == lT {
		lU = m.G22
		lV = *(*int32)(unsafe.Add(a, uint32(lU)+44))
		lW = m.T0[lV].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bG = lW
		goto bi
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[76])))
	lZ = m.Env.PyObject_Format(m, e, lY)
	a = m.M
	bG = lZ
	goto bi
dq:
	l5 = m.G25
	if dq != l5 {
		goto dz
	}
	l6 = m.G25
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	l8 = m.T0[l7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bH = l8
bj:
	if bH != 0 {
		E = bH
		goto be
	}
	hs = w
	ht = p
	hu = 199
	goto bb
dz:
	l9 = m.G22
	if dq == l9 {
		ma = m.G22
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+44))
		mc = m.T0[mb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bH = mc
		goto bj
	}
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[76])))
	mf = m.Env.PyObject_Format(m, h, me)
	a = m.M
	bH = mf
	goto bj
dr:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[77])))
	aa = m.Env.PyObject_Format(m, aP, mj)
	a = m.M
	if aa == 0 {
		S = d
		x = w
		y = p
		T = f
		U = 199
		V = h
		W = e
		z = E
		A = aP
		B = dr
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto bk
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	a3 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mo
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	mp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bI = 25
	bJ = 31
	bK = 2
	bL = 7
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a4 = Fn4019(m, b+112, 9, mp+mq+mr+ms+50, g1<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g1)>>(uint(bK)%32))&bL|(g0<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g0)>>(uint(bK)%32))&bL)|(g2<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g2)>>(uint(bK)%32))&bL)|(g3<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g3)>>(uint(bK)%32))&bL))
	a = m.M
	if a4 == 0 {
		S = d
		x = w
		y = p
		T = f
		U = dl
		V = h
		W = e
		z = E
		A = 0
		B = aa
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bl:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		goto bm
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bm:
	g8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g8 {
		goto bn
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g9
	if g9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto bo
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hc {
		goto bp
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hd
	if hd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	he = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < he {
		goto bq
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hf
	if hf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hg {
		goto br
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hh
	if hh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		goto bs
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bs:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = af
	if bM == 0 {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
an:
	if r == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bN = 0
	if s == 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(hp <= 1073741823) {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ak = d
	al = 0
	am = bN
	an = b
	ao = f
	ap = a4
	aq = h
	ar = e
	goto o
b0:
	dw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hW + 1
dA:
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a6 != 0 {
		goto dB
	}
	dx = 0
bt:
	a7 = dx
	a8 = dw
	hZ = X
	goto b1
dB:
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		dx = a6
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hX + 1
	dx = a6
	goto bt
O:
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
bM:
	mw = *(*int32)(unsafe.Add(a, uint32(b8)))
	cc = dB
	cd = dC
	ce = dD
	cf = dE
	cg = 0
	dH = b8
	dI = mw
	ch = dF
	ci = dG
	goto aw
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, jU, b, c, jV, dd, de, eb, jW, jX, ay, cm, jY, jZ, j0, cn int32
	var ec, j, h, df, j1, j2, ed, ee, co, j3, j4, j5, ef, eg, eh, j6 int32
	var j7, ei, ej, j8, j9, ek, T, ka, kb, el, az, kc, kd, ke, kf, em int32
	var kg, kh, en, eo, g, ki, ep, kj, eq, kk, kl, U, km, kn, ko, er int32
	var es, et, d, eu, ev, kp, ew, kq, ex, kr, ks, V, kt, ku, kv, ey int32
	var ez, as, e, eA, eB, kw, eC, kx, eD, ky, kz, W, kA, kB, kC, eE int32
	var eF, eG, eH, eI, eJ, cp, f, eK, eL, kD, kE, eM, kF, eN, kG, kH int32
	var k, kI, eO, eP, kJ, kK, dg, p, eQ, eR, kL, eS, eT, kM, kN, eU int32
	var eV, cq, eW, kO, dh, cr, eX, kP, eY, di, eZ, e0, bl, kQ, kR, kS int32
	var kT, kU, dj, kV, e1, e2, e3, kW, kX, kY, kZ, cs, e4, ct, e5, dk int32
	var e6, e7, e8, e9, dl, bm, bn, bo, fa, fb, k0, t, fc, fd, fe, k1 int32
	var k2, cu, aA, ff, k3, aP, k4, bp, fg, k5, k6, k7, fh, fi, fj, fk int32
	var fl, fm, fn, aB, s, l, fo, fp, k8, fq, k9, fr, la, lb, lc, ld int32
	var le, fs, ft, fu, fv, lf, lg, fw, fx, fy, lh, li, fz, K, fA, fB int32
	var lj, lk, ll, lm, fC, fD, fE, fF, fG, aC, ln, dm, aD, lo, fH, dn int32
	var fI, do, fJ, lp, aE, u, v, fK, lq, dp, lr, bq, fL, fM, ls, lt int32
	var lu, fN, L, lv, fO, lw, fP, lx, ly, X, cv, fQ, lz, lA, br, bs int32
	var fR, fS, dq, dr, fT, fU, at, aF, cw, cx, fV, cy, fW, fX, fY, fZ int32
	var f0, f1, ds, lB, f2, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var cz, f3, bt, lN, bu, cA, aG, au, lO, f4, lP, lQ, lR, lS, lT, dt int32
	var f5, du, f6, lU, f7, dv, f8, lV, lW, dw, lX, cB, f9, cC, ga, gb int32
	var gc, cD, gd, ge, gf, gg, dx, gh, gi, bv, Y, gj, lY, lZ, l4, gk int32
	var gl, bw, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, av, aw, gx, cE int32
	var gy, gz, gA, gB, gC, gD, gE, gF, w, gG, cF, dy, dz, dA, gH, dB int32
	var gI, q, gJ, l5, gK, l6, l7, l8, l9, bx, dC, gL, gM, ma, gN, mb int32
	var mc, md, me, mf, gO, mg, gP, mh, by, gQ, mi, gR, gS, gT, gU, gV int32
	var gW, gX, dD, cG, gY, gZ, mj, g0, mk, g1, ml, mm, Z, mn, g2, mo int32
	var g3, dE, mp, mq, dF, g4, mr, ms, mt, mu, g5, g6, aQ, g7, g8, dG int32
	var cH, g9, ha, hb, hc, hd, dH, dI, dJ, dK, x, o, i, he, hf, hg int32
	var mv, dL, mw, hh, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, N int32
	var mI, mJ, aR, hi, hj, cI, cJ, hk, hl, hm, hn, n, mK, ho, mL, dM int32
	var mM, hp, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, O, mY, mZ int32
	var aS, hq, hr, cK, dN, hs, ht, hu, hv, r, dO, m0, hw, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, cL, P, dP, nc, hx, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, cM, aa, no, np, hy, nq, nr, hz int32
	var hA, hB, hC, hD, cN, hE, hF, hG, hH, hI, hJ, aT, bz, ns, nt, nu int32
	var aH, aI, aJ, aK, aL, aM, aN, nv, hK, nw, hL, nx, ny, ab, nz, hM int32
	var nA, hN, nB, nC, ac, hO, hP, hQ, Q, nD, hR, nE, hS, nF, nG, hT int32
	var nH, nI, nJ, nK, hU, R, hV, hW, hX, hY, hZ, h0, dQ, nL, nM, bA int32
	var h1, h2, nN, nO, h3, h4, h5, h6, h7, bB, cO, cP, dR, h8, h9, cQ int32
	var dS, dT, ia, ib, nP, nQ, nR, nS, nT, ic, id, S, dU, dV, dW, cR int32
	var ie, ig, ih, ii, ij, ik, il, im, in, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, ja, jb, ax, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, jc, jd, ea, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, je, jf, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, aO, c3, jg, jh, ji, b7, b8, b9, jj, jk, jl, jm, jn, c4 int32
	var c5, c6, c7, c8, c9, jo, jp, jq, jr, js, jt, ju, jv, y, z, A int32
	var B, C, D, E, F, G, H, I, J, jw, ca, da, db, cb, cc, cd int32
	var ce, cf, cg, ch, ci, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, dc, jN, jO, jP, jQ, jR, jS, jT, cj, ck int32
	var nU int64
	_, _, _, _, _ = j0, j5, kT, kY, nT
	cl = 0
	jU = m.G0
	b = jU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == cl {
		cj = b
		ck = cl
		goto j
	}
	jV = m.G1
	nU = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nU
	if l3 == 0 {
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd < 0 {
		goto d
	}
	if dd == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 62261
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 102944
	j3 = m.G15
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, co+102398, b+48)
	a = m.M
d:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto ae
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jS
	if jS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	jT = m.G1
	Fn5790(m, jT+62232, 120, jT+1713)
	a = m.M
	cj = b
	ck = cl
j:
	m.G0 = cj + 128
	return ck
af:
	if cc == 0 {
		goto x
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jx {
		goto x
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jy
	if jy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
x:
	if cd == 0 {
		goto y
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jz {
		goto y
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jA
	if jA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	if ce == 0 {
		goto z
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jB {
		goto z
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jC
	if jC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	if cf == 0 {
		goto A
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jD {
		goto A
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jE
	if jE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jF {
		goto B
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jG
	if jG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	if cg == 0 {
		goto C
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		goto C
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
C:
	if ch == 0 {
		goto D
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jJ {
		goto D
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jK
	if jK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jL {
		goto E
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jM
	if jM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	dc = *(*int32)(unsafe.Add(a, uint32(ca)+100))
	if dc == 0 {
		goto F
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jN {
		goto F
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jO
	if jO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
F:
	jP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jP {
		cj = ca
		ck = da
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jQ
	if jQ != 0 {
		cj = ca
		ck = da
		goto j
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cj = ca
	ck = da
	goto j
a:
	jw = m.G1
	Fn5790(m, jw+62232, D, jw+1713)
	a = m.M
	ca = y
	da = z
	db = A
	cb = B
	cc = C
	cd = E
	ce = F
	cf = G
	cg = H
	ch = I
	ci = J
	goto af
ag:
	jv = 0
	y = b
	z = h
	A = c
	B = jo
	C = jp
	D = jq
	E = jr
	F = js
	G = jt
	H = ju
	I = jv
	J = jv
	goto a
k:
	jo = c4
	jp = c5
	jq = c6
	jr = c7
	js = c8
	jt = c9
	ju = 0
	goto ag
ah:
	jn = 0
	c4 = jn
	c5 = jj
	c6 = jk
	c7 = jl
	c8 = jm
	c9 = jn
	goto k
f:
	jj = b7
	jk = b8
	jl = b9
	jm = 0
	goto ah
bk:
	if ed == 1 {
		goto G
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[84])))
	ei = m.Env.PyDict_Contains(m, c, j7)
	a = m.M
	if ei < eh {
		ji = eh
		goto ai
	}
	if ei == 1 {
		goto G
	}
	ej = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[85])))
	ek = m.Env.PyDict_Contains(m, c, j9)
	a = m.M
	if ek < ej {
		ji = ej
		goto ai
	}
	if ek == 1 {
		goto G
	}
	T = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[86])))
	el = m.Env.PyDict_Contains(m, c, kb)
	a = m.M
	if el < T {
		y = b
		z = h
		A = c
		B = T
		C = T
		D = df
		E = T
		F = T
		G = T
		H = T
		I = T
		J = T
		goto a
	}
	az = 0
	if el != 1 {
		aH = az
		aI = az
		aJ = az
		aK = az
		aL = az
		aM = az
		aN = az
		goto aj
	}
G:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[85])))
	ke = m.Env.PyDict_Pop(m, c, kd, b+112)
	a = m.M
	if ke != 0 {
		goto bl
	}
	kf = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < em {
		goto bm
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = em + 1
bm:
	kh = m.G5
	g = kh
bn:
	ki = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[86])))
	kj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eq == 0 {
		goto bo
	}
	kk = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, j, ep)
	a = m.M
	U = kk
bp:
	if U != 0 {
		goto bq
	}
	b7 = g
	b8 = 123
	b9 = 0
	goto f
br:
	if ay == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
H:
	h = 0
	df = 121
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[87])))
	ed = m.Env.PyDict_Contains(m, c, j2)
	a = m.M
	if h <= ed {
		goto bk
	}
	ee = 0
	b7 = ee
	b8 = df
	b9 = ee
	goto f
ac:
	if l2 != 1 {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ec {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ec + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	j = cn
	goto H
ad:
	jW = m.G1
	jX = Fn5908(m, l3, l1+l2<<2, b+112, c, b+100, l2, dd, jW+62261, 1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if jX < 0 {
		goto br
	}
	if l2 != 0 {
		j = ay
		goto H
	}
	if ay != 0 {
		j = ay
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 62261
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 102944
	jY = m.G15
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, cm+102398, b+80)
	a = m.M
	goto d
bi:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eb {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eb + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	goto ad
ai:
	b7 = ji
	b8 = df
	b9 = 0
	goto f
l:
	if aO == 0 {
		goto I
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jg {
		goto I
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jh
	if jh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	y = cS
	z = cT
	A = cU
	B = cV
	C = cW
	D = cX
	E = cY
	F = cZ
	G = c0
	H = c1
	I = c3
	J = c2
	goto a
m:
	je = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < je {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jf
	if jf != 0 {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	cS = a7
	cT = a8
	cU = a9
	cV = ba
	cW = bb
	cX = bd
	cY = be
	cZ = bf
	c0 = bg
	c1 = bh
	c2 = bi
	aO = bj
	c3 = bk
	goto l
g:
	if ax == 0 {
		goto J
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jc {
		goto J
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jd
	if jd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ea = 0
	if aZ == ea {
		cS = aU
		cT = aV
		cU = aW
		cV = aX
		cW = aY
		cX = a0
		cY = a1
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = ea
		aO = a5
		c3 = a6
		goto l
	}
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = ea
	bj = a5
	bk = a6
	goto m
c:
	ja = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ja {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jb
	if jb != 0 {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ax = ad
	aU = af
	aV = ag
	aW = ah
	aX = ai
	aY = aj
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	goto g
n:
	if bT == 0 {
		ax = bS
		aU = bU
		aV = bV
		aW = bW
		aX = bX
		aY = bY
		aZ = bZ
		a0 = b0
		a1 = b1
		a2 = b2
		a3 = b3
		a4 = b4
		a5 = b5
		a6 = b6
		goto g
	}
	ad = bS
	ae = bT
	af = bU
	ag = bV
	ah = bW
	ai = bX
	aj = bY
	ak = bZ
	al = b0
	am = b1
	an = b2
	ao = b3
	ap = b4
	aq = b5
	ar = b6
	goto c
ak:
	bS = iV
	bT = iW
	bU = iX
	bV = iY
	bW = iZ
	bX = i0
	bY = i1
	bZ = i9
	b0 = i2
	b1 = i3
	b2 = i4
	b3 = i5
	b4 = i6
	b5 = i7
	b6 = i8
	goto n
al:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	iV = iU
	iW = iF
	iX = iG
	iY = iH
	iZ = iI
	i0 = iJ
	i1 = iK
	i2 = iL
	i3 = iM
	i4 = iN
	i5 = iO
	i6 = iT
	i7 = iQ
	i8 = iP
	i9 = iS
	goto ak
K:
	iD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if iD <= 1073741823 {
		goto bu
	}
	iV = bC
	iW = bE
	iX = bF
	iY = bG
	iZ = bH
	i0 = bI
	i1 = bJ
	i2 = bL
	i3 = bM
	i4 = bN
	i5 = bO
	i6 = bK
	i7 = bQ
	i8 = bP
	i9 = bR
	goto ak
am:
	iC = 0
	bC = io
	bD = ip
	bE = iq
	bF = ir
	bG = is
	bH = it
	bI = iu
	bJ = iv
	bK = iw
	bL = ix
	bM = iy
	bN = iz
	bO = iA
	bP = iB
	bQ = iC
	bR = iC
	goto K
L:
	io = 0
	ip = dX
	iq = dY
	ir = dZ
	is = d0
	it = d1
	iu = d2
	iv = d3
	iw = d4
	ix = d5
	iy = d6
	iz = d7
	iA = d8
	iB = d9
	goto am
an:
	dX = ie
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = ig
	d3 = ih
	d4 = ii
	d5 = ij
	d6 = ik
	d7 = il
	d8 = im
	d9 = in
	goto L
M:
	cR = 0
	ad = cR
	ae = p
	af = b
	ag = h
	ah = c
	ai = k
	aj = dU
	ak = dV
	al = dW
	am = d
	an = e
	ao = f
	ap = cR
	aq = cR
	ar = cR
	goto c
N:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto ao
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	nP = Fn5917(m)
	a = m.M
	if nP != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	nQ = m.G1
	nR = m.G35
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+44210, b+32)
	a = m.M
bv:
	ic = m.G5
	id = 129
	S = 0
	if aA == S {
		ax = cQ
		aU = b
		aV = h
		aW = c
		aX = k
		aY = ic
		aZ = S
		a0 = id
		a1 = d
		a2 = e
		a3 = f
		a4 = S
		a5 = S
		a6 = S
		goto g
	}
	bC = cQ
	bD = aA
	bE = S
	bF = b
	bG = h
	bH = c
	bI = k
	bJ = ic
	bK = S
	bL = id
	bM = d
	bN = e
	bO = f
	bP = S
	bQ = S
	bR = S
	goto K
ap:
	y = b
	z = h
	A = c
	B = k
	C = l
	D = h8
	E = d
	F = e
	G = f
	H = s
	I = h9
	J = 0
	goto a
o:
	dR = 0
	ad = dR
	ae = Z
	af = b
	ag = h
	ah = c
	ai = k
	aj = l
	ak = cO
	al = cP
	am = d
	an = e
	ao = f
	ap = s
	aq = dR
	ar = dR
	goto c
h:
	ad = 0
	ae = ac
	af = b
	ag = h
	ah = c
	ai = aH
	aj = aI
	ak = bB
	al = 152
	am = aJ
	an = aK
	ao = aL
	ap = aM
	aq = 0
	ar = aN
	goto c
bw:
	y = b
	z = h
	A = c
	B = aT
	C = i
	D = 150
	E = d
	F = e
	G = f
	H = o
	I = bz
	J = 0
	goto a
aj:
	nv = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[88])))
	nw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hL == 0 {
		goto bx
	}
	nx = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, j, hK)
	a = m.M
	ab = nx
by:
	if ab != 0 {
		goto bz
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 152
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = 0
	goto a
bl:
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if en != 0 {
		g = en
		goto bn
	}
	eo = 0
	b7 = eo
	b8 = 122
	b9 = eo
	goto f
bo:
	kl = m.Env.PyObject_GetAttr(m, j, ep)
	a = m.M
	U = kl
	goto bp
bq:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[86])))
	ko = m.Env.PyDict_Pop(m, c, kn, b+112)
	a = m.M
	if ko != 0 {
		goto bA
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = er + 1
bB:
	d = U
bC:
	eu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	kp = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[87])))
	kq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ex == 0 {
		goto bD
	}
	kr = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, j, ew)
	a = m.M
	V = kr
bE:
	if V != 0 {
		goto bF
	}
	b7 = g
	b8 = 124
	b9 = d
	goto f
ar:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	kD = m.G5
	if g != kD {
		goto bG
	}
	kE = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[89])))
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if eN == 0 {
		goto bH
	}
	kG = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, j, eM)
	a = m.M
	k = kG
bI:
	kI = m.G5
	if k != 0 {
		goto bJ
	}
	c4 = 0
	c5 = kI
	c6 = 128
	c7 = d
	c8 = e
	c9 = f
	goto k
at:
	cp = 0
	ie = eG
	ig = cp
	ih = g
	ii = cp
	ij = eH
	ik = eI
	il = eJ
	im = cp
	in = cp
	goto an
bA:
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es != 0 {
		d = es
		goto bC
	}
	et = 0
	eG = U
	eH = 123
	eI = et
	eJ = et
	goto at
bD:
	ks = m.Env.PyObject_GetAttr(m, j, ew)
	a = m.M
	V = ks
	goto bE
bF:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[87])))
	kv = m.Env.PyDict_Pop(m, c, ku, b+112)
	a = m.M
	if kv != 0 {
		goto bK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
bL:
	e = V
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	kw = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[84])))
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eD == 0 {
		goto bN
	}
	ky = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, j, eC)
	a = m.M
	W = ky
bO:
	if W != 0 {
		goto bP
	}
	jj = g
	jk = 125
	jl = d
	jm = e
	goto ah
bK:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ez != 0 {
		e = ez
		goto bM
	}
	as = 0
	ad = as
	ae = V
	af = b
	ag = h
	ah = c
	ai = as
	aj = g
	ak = as
	al = 124
	am = d
	an = as
	ao = as
	ap = as
	aq = as
	ar = as
	goto c
bN:
	kz = m.Env.PyObject_GetAttr(m, j, eC)
	a = m.M
	W = kz
	goto bO
bP:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[84])))
	kC = m.Env.PyDict_Pop(m, c, kB, b+112)
	a = m.M
	if kC != 0 {
		goto bQ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eE + 1
bR:
	f = W
	goto ar
bQ:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		f = eF
		goto ar
	}
	eG = W
	eH = 125
	eI = d
	eJ = e
	goto at
b:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
bS:
	if x == 0 {
		goto O
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto O
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	mv = m.G5
	if d == mv {
		n = i
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G11
	if dL != mw {
		goto bT
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		N = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
	N = d
q:
	if N != 0 {
		goto bU
	}
	jo = i
	jp = i
	jq = 143
	jr = d
	js = e
	jt = f
	ju = o
	goto ag
P:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	x = dH
	o = dI
	i = dK
	goto b
r:
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto av
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if cG != 0 {
		goto bV
	}
	x = k
	o = s
	i = l
	goto b
aw:
	dD = 0
	bS = dD
	bT = gS
	bU = b
	bV = h
	bW = c
	bX = gT
	bY = gU
	bZ = dD
	b0 = gV
	b1 = d
	b2 = e
	b3 = f
	b4 = gW
	b5 = dD
	b6 = gX
	goto n
ax:
	if gI != 0 {
		goto bW
	}
	x = k
	o = s
	i = l
	goto b
bG:
	fu = 0
	fv = 133
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[90])))
	fw = m.Env.PySequence_Contains(m, g, lg)
	a = m.M
	if fw < fu {
		c4 = fu
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	if fw != 1 {
		goto ay
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
bX:
	fy = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fz = 0
	K = m.Env.PyObject_VectorcallMethod(m, li, b+112, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto az
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if K == 0 {
		c4 = fz
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	lj = m.G23
	if K == lj {
		goto aA
	}
	lk = m.G24
	if K == lk {
		goto aA
	}
	ll = m.G5
	if K != ll {
		goto bY
	}
aA:
	lm = m.G23
	fE = base.B2i32(K == lm)
bZ:
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	if fE != 0 {
		goto ay
	}
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	dm = ln
b0:
	aD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aD == 0 {
		goto b1
	}
	lo = m.G5
	if aD != lo {
		goto b2
	}
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if fH != 0 {
		dm = fH
		goto b0
	}
	dn = 0
	aE = dn
	u = dn
	v = dn
b3:
	fK = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[93])))
	dp = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	lr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lq, dp, lr)
	a = m.M
	if bq == 0 {
		goto b4
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fL {
		L = bq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL + 1
	L = bq
aC:
	lv = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[95])))
	lw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fP == 0 {
		goto b5
	}
	lx = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, L, fO)
	a = m.M
	X = lx
b6:
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if X == 0 {
		goto b7
	}
	if 1073741823 < cv {
		goto aD
	}
	fQ = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	lz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lA = m.G28
	if lz == lA {
		goto b8
	}
	at = 0
	aF = X
	cw = b + 116
	cx = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fV = 0
	cy = Fn5785(m, aF, cw, cx, fV)
	a = m.M
	if at == fV {
		goto R
	}
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fW {
		goto R
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fX
	if fX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aE:
	if cy == 0 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lB = m.G11
	if ds != lB {
		goto b9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		Y = g
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
	Y = g
aG:
	gj = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	l4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gk = 2
	gl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bw = Fn5915(m, b+112, 3, l4+gk, gl<<25>>31+int32(uint32(gl)>>(uint(gk)%32))&7)
	a = m.M
	if bw == 0 {
		gw = Y
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	if u == 0 {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aE == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	gv = 0
	if v != 0 {
		goto ca
	}
	x = 0
	o = gv
	i = bw
	goto b
bH:
	kH = m.Env.PyObject_GetAttr(m, j, eM)
	a = m.M
	k = kH
	goto bI
bJ:
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eO + 1
cb:
	eP = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	dg = 0
	p = m.Env.PyObject_VectorcallMethod(m, kK, b+112, int32(-2147483646), dg)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aK
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	kL = m.G5
	if p == 0 {
		eS = 0
		y = b
		z = h
		A = c
		B = k
		C = kL
		D = 129
		E = d
		F = e
		G = f
		H = eS
		I = dg
		J = eS
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kM = m.G29
	if eT == kM {
		goto cc
	}
	kN = m.G12
	if eT != kN {
		goto cd
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eU != 3 {
		bl = eU
		goto aL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eW {
		dh = eV
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eW + 1
	kO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = kO
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		eY = dh
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
	kP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eY = kP
cf:
	di = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if eZ <= 1073741823 {
		e7 = cq
		e8 = eZ
		e9 = cr
		dl = di
		goto aM
	}
	bm = cq
	bn = cr
	bo = di
aN:
	fa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fa {
		aB = bm
		s = bn
		l = bo
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fb
	if fb == 0 {
		fk = bm
		fl = p
		fm = bn
		fn = bo
		goto aO
	}
	aB = bm
	s = bn
	l = bo
s:
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	k8 = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fq {
		goto aQ
	}
	k9 = m.G5
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fr
	if fr != 0 {
		goto aQ
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aQ:
	lb = m.G23
	if l == lb {
		goto aR
	}
	lc = m.G24
	if l == lc {
		goto aR
	}
	ld = m.G5
	if l != ld {
		goto cg
	}
aR:
	le = m.G23
	gI = base.B2i32(l == le)
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	aB = fk
	s = fm
	l = fn
	goto s
ch:
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	aA = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aA != 0 {
		goto ci
	}
	ff = 0
	cQ = ff
	dS = k1 + 21592
	dT = ff
	goto N
aT:
	dU = fc
	dV = 0
	dW = 129
	goto M
cd:
	k0 = m.G5
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto ch
	}
	fc = k0
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(dl))) = e8 + 1
	bm = e7
	bn = e9
	bo = dl
	goto aN
cj:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = e4 + 1
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = e5 + 1
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(p)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741824 <= e6 {
		bm = cs
		bn = ct
		bo = dk
		goto aN
	}
	e7 = cs
	e8 = e6
	e9 = ct
	dl = dk
	goto aM
aL:
	if bl < 4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kQ = m.G1
	kR = m.G35
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+102482, b)
	a = m.M
	kU = m.G5
	fc = kU
	goto aT
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e0 == 3 {
		goto cj
	}
	bl = e0
	goto aL
cm:
	dj = 0
	kV = m.G5
	e1 = 129
	if bl < dj {
		dU = kV
		dV = dj
		dW = e1
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	e2 = m.G1
	if bl == 1 {
		goto cn
	}
	e3 = 21592
co:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2 + e3
	kW = m.G35
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, e2+44210, b+16)
	a = m.M
	kZ = m.G5
	dU = kZ
	dV = dj
	dW = e1
	goto M
cn:
	e3 = 102944
	goto co
ci:
	k3 = m.G1
	aP = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aP == 0 {
		cQ = 0
		dS = k3 + 102944
		dT = 1
		goto N
	}
	k4 = m.G1
	bp = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bp == 0 {
		cQ = aP
		dS = k4 + 21592
		dT = 2
		goto N
	}
	fg = 0
	k5 = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k6 = Fn5914(m, k5, 3)
	a = m.M
	k7 = m.G5
	if !(fg <= k6) {
		fh = 0
		bC = aP
		bD = aA
		bE = fh
		bF = b
		bG = h
		bH = c
		bI = k
		bJ = k7
		bK = fg
		bL = 129
		bM = d
		bN = e
		bO = f
		bP = fh
		bQ = t
		bR = bp
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fi {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fj
	if fj != 0 {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fk = aA
	fl = t
	fm = aP
	fn = bp
	goto aO
cg:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fs <= ft {
		gI = ft
		goto ax
	}
	y = b
	z = h
	A = c
	B = k
	C = l
	D = 131
	E = d
	F = e
	G = f
	H = s
	I = 0
	J = fs
	goto a
U:
	x = 0
	o = dB
	i = g
	goto b
ay:
	dB = 0
	goto U
V:
	gH = 0
	gS = dy
	gT = dz
	gU = g
	gV = dA
	gW = gH
	gX = gH
	goto aw
bY:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fC <= fD {
		fE = fD
		goto bZ
	}
	dy = K
	dz = fC
	dA = 133
	goto V
b2:
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fI + 1
cp:
	do = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fJ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fJ + 1
cq:
	lp = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	u = do
	v = lp
	goto b3
cr:
	gG = gD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	cF = 0
	if gG != 0 {
		x = cF
		o = cF
		i = bw
		goto b
	}
	dH = cF
	dI = cF
	dJ = v
	dK = bw
	goto P
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		dy = av
		dz = gC
		dA = aw
		goto V
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	w = 0
	if gF == w {
		iF = av
		iG = b
		iH = h
		iI = c
		iJ = w
		iK = g
		iL = aw
		iM = d
		iN = e
		iO = f
		iP = w
		iQ = w
		iR = v
		iS = w
		iT = w
		iU = w
		goto al
	}
	bS = w
	bT = av
	bU = b
	bV = h
	bW = c
	bX = w
	bY = g
	bZ = w
	b0 = aw
	b1 = d
	b2 = e
	b3 = f
	b4 = w
	b5 = w
	b6 = w
	goto n
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(v)))
	if gD <= 1073741823 {
		goto cr
	}
	x = 0
	o = gv
	i = bw
	goto b
i:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aE
	if cE == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gC = 0
	if v != 0 {
		goto cs
	}
	dy = av
	dz = gC
	dA = aw
	goto V
aH:
	av = gw
	aw = 139
	goto i
e:
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	lN = m.G35
	bu = 0
	cA = 135
	if bt == bu {
		av = bu
		aw = cA
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	au = *(*int32)(unsafe.Add(a, uint32(lN)))
	if aG != au {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = 0
	cC = bt
cu:
	ga = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ga {
		goto Y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gb
	if gb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Y:
	gc = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cD = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aE
	if cD == 0 {
		goto Z
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gd {
		goto Z
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ge
	if ge != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
Z:
	if u == 0 {
		goto aa
	}
	gf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	dx = 0
	if v == dx {
		dB = dx
		goto U
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		dB = dx
		goto U
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	bv = 0
	if gi == bv {
		dH = bv
		dI = bv
		dJ = v
		dK = g
		goto P
	}
	x = bv
	o = bv
	i = g
	goto b
b4:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cv
	}
	ls = m.G17
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fM, lt)
	a = m.M
	if lu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fN = Fn5793(m, dp)
	a = m.M
	if fN == 0 {
		goto e
	}
	L = fN
	goto aC
b5:
	ly = m.Env.PyObject_GetAttr(m, L, fO)
	a = m.M
	X = ly
	goto b6
b7:
	if 1073741823 < cv {
		goto e
	}
	f3 = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b8:
	br = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fR + 1
cw:
	fS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fS {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fS + 1
cx:
	dq = 2
	dr = b + 112
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	at = bs
	aF = br
	cw = dr
	cx = dq
	goto Q
b9:
	lC = m.G25
	if ds != lC {
		goto cy
	}
	lD = m.G25
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cz = lF
aU:
	if cz != 0 {
		Y = cz
		goto aG
	}
	gw = 0
	goto aH
cy:
	lG = m.G22
	if ds == lG {
		lH = m.G22
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cz = lJ
		goto aU
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[99])))
	lM = m.Env.PyObject_Format(m, g, lL)
	a = m.M
	cz = lM
	goto aU
ct:
	lO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(lO)+84))
	if f4&67108864 == 0 {
		goto cz
	}
	lP = Fn5938(m, aG, au)
	a = m.M
	dw = lP
aV:
	if dw == 0 {
		av = bu
		aw = cA
		goto i
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	cB = lX
aW:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = f9
	if cB == f9 {
		goto Y
	}
	cC = cB
	goto cu
cz:
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+84))
	if -1 < lR {
		goto t
	}
	if -1 < f4 {
		goto t
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lS&1073741824 == 0 {
		goto t
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if lT&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dt == 0 {
		goto cA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if f5 < 1 {
		av = bu
		aw = cA
		goto i
	}
	du = dt + 16
	f6 = f5
cB:
	lU = *(*int32)(unsafe.Add(a, uint32(du)))
	if lU == au {
		cB = bt
		goto aW
	}
	f7 = f6 + -1
	if f7 == 0 {
		av = bu
		aw = cA
		goto i
	}
	du = du + 4
	f6 = f7
	goto cB
t:
	lW = m.Env.PyErr_GivenExceptionMatches(m, aG, au)
	a = m.M
	dw = lW
	goto aV
cA:
	dv = aG
cC:
	if dv == 0 {
		goto cD
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if f8 != au {
		dv = f8
		goto cC
	}
	cB = bt
	goto aW
cD:
	lV = m.G20
	dw = base.B2i32(au == lV)
	goto aV
bW:
	q = Fn5939(m, l, -1, 1)
	a = m.M
	if q == 0 {
		h8 = 131
		h9 = dg
		goto ap
	}
	gJ = 0
	l5 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[96])))
	if q == gK {
		cG = gJ
		goto r
	}
	l6 = m.G5
	if q == l6 {
		goto aX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l8 = m.G11
	if l7 != l8 {
		goto cE
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l9 != 1 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dC = bx & 32
	gL = int32(uint32(bx)>>2) & 7
	if gL == 1 {
		goto cF
	}
	if gL != 2 {
		goto cG
	}
	if dC == 0 {
		goto cH
	}
	if bx&64 != 0 {
		goto cI
	}
	gM = 28
cJ:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(q+gM))))
	by = ma
u:
	if by == 93 {
		cG = gJ
		goto r
	}
aX:
	cG = 1
	goto r
cE:
	gQ = 0
	mi = m.Env.PyObject_RichCompare(m, q, gK, int32(3))
	a = m.M
	gR = Fn5924(m, mi)
	a = m.M
	if gQ <= gR {
		cG = gR
		goto r
	}
	gS = q
	gT = k
	gU = l
	gV = 131
	gW = s
	gX = gQ
	goto aw
cG:
	if dC == 0 {
		goto cK
	}
	if bx&64 != 0 {
		goto cL
	}
	gO = 28
cM:
	gP = q + gO
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(gP)))
	by = mh
	goto u
cH:
	me = *(*int32)(unsafe.Add(a, uint32(q)+28))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(me))))
	by = mf
	goto u
cF:
	if dC == 0 {
		goto cO
	}
	if bx&64 != 0 {
		goto cP
	}
	gN = 28
cQ:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(q+gN))))
	by = mb
	goto u
cI:
	gM = 20
	goto cJ
cO:
	mc = *(*int32)(unsafe.Add(a, uint32(q)+28))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	by = md
	goto u
cP:
	gN = 20
	goto cQ
cK:
	mg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	gP = mg
	goto cN
cL:
	gO = 20
	goto cM
bV:
	mj = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[100])))
	mk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g1 == 0 {
		goto cR
	}
	ml = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l, g0)
	a = m.M
	Z = ml
cS:
	if Z != 0 {
		goto cT
	}
	h8 = 132
	h9 = 0
	goto ap
cR:
	mm = m.Env.PyObject_GetAttr(m, l, g0)
	a = m.M
	Z = mm
	goto cS
cT:
	mn = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[101])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if g3 == 0 {
		goto cU
	}
	dE = 132
	mp = m.G1
	mq = m.Env.Py_EnterRecursiveCall(m, mp+10679)
	a = m.M
	if mq == 0 {
		goto cV
	}
	cO = 0
	cP = dE
	goto o
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	dG = 0
	cH = Fn5939(m, aQ, dG, dG)
	a = m.M
	if cH != 0 {
		goto cW
	}
	g9 = 0
	a7 = b
	a8 = h
	a9 = c
	ba = k
	bb = l
	bc = aQ
	bd = 132
	be = d
	bf = e
	bg = f
	bh = s
	bi = g9
	bj = dG
	bk = g9
	goto m
cU:
	g5 = 0
	g6 = m.Env.PyObject_Call(m, Z, g2, g5)
	a = m.M
	if g6 != 0 {
		aQ = g6
		goto aY
	}
	cO = g5
	cP = 132
	goto o
cV:
	dF = 0
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, Z, g2, dF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aQ = g4
		goto aY
	}
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr != 0 {
		cO = dF
		cP = dE
		goto o
	}
	ms = m.G1
	mt = m.G16
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	m.Env.PyErr_SetString(m, mu, ms+42561)
	a = m.M
	cO = dF
	cP = dE
	goto o
cW:
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a0:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hc {
		x = k
		o = s
		i = cH
		goto b
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hd
	if hd != 0 {
		x = k
		o = s
		i = cH
		goto b
	}
	dH = k
	dI = s
	dJ = l
	dK = cH
	goto P
p:
	mK = m.G5
	if e != mK {
		goto cX
	}
	aT = n
	bz = 0
ab:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[89])))
	nu = m.Env.PyDict_SetItem(m, c, nt, aT)
	a = m.M
	if nu < 0 {
		goto bw
	}
	aH = aT
	aI = i
	aJ = d
	aK = e
	aL = f
	aM = o
	aN = bz
	goto aj
bT:
	mx = m.G25
	if dL == mx {
		my = m.G25
		mz = *(*int32)(unsafe.Add(a, uint32(my)+44))
		mA = m.T0[mz].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mA
		goto q
	}
	mB = m.G22
	if dL == mB {
		mC = m.G22
		mD = *(*int32)(unsafe.Add(a, uint32(mC)+44))
		mE = m.T0[mD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mE
		goto q
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[99])))
	mH = m.Env.PyObject_Format(m, d, mG)
	a = m.M
	N = mH
	goto q
bU:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[90])))
	aR = m.Env.PyUnicode_Concat(m, mJ, N)
	a = m.M
	if aR == 0 {
		ie = N
		ig = i
		ih = i
		ii = o
		ij = 143
		ik = d
		il = e
		im = f
		in = 0
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto a1
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hj
	if hj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a1:
	cI = m.Env.PyNumber_InPlaceAdd(m, i, aR)
	a = m.M
	if cI == 0 {
		cJ = 0
		ad = cJ
		ae = aR
		af = b
		ag = h
		ah = c
		ai = i
		aj = i
		ak = cJ
		al = 143
		am = d
		an = e
		ao = f
		ap = o
		aq = cJ
		ar = cJ
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hk {
		goto a2
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hl
	if hl != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		n = cI
		goto p
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		n = cI
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = cI
	goto p
cX:
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
cY:
	mL = m.G5
	if f == mL {
		r = e
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G11
	if dM != mM {
		goto cZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hp {
		O = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hp + 1
	O = f
w:
	if O != 0 {
		goto c0
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 147
	E = d
	F = e
	G = f
	H = o
	I = e
	J = 0
	goto a
v:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m0 = m.G11
	if dO != m0 {
		goto c1
	}
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		P = r
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hw + 1
	P = r
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nc = m.G11
	if dP != nc {
		goto c2
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		aa = n
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hx + 1
	aa = n
a4:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	hy = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	nq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hA = 25
	hB = 31
	hC = 2
	hD = 7
	cN = Fn5915(m, b+112, 3, nq+nr+1, hz<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hz)>>(uint(hC)%32))&hD|(hy<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hy)>>(uint(hC)%32))&hD))
	a = m.M
	if cN != 0 {
		goto c3
	}
	io = 0
	ip = P
	iq = aa
	ir = b
	is = h
	it = c
	iu = n
	iv = i
	iw = o
	ix = 148
	iy = d
	iz = e
	iA = f
	iB = r
	goto am
cZ:
	mN = m.G25
	if dM == mN {
		mO = m.G25
		mP = *(*int32)(unsafe.Add(a, uint32(mO)+44))
		mQ = m.T0[mP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mQ
		goto w
	}
	mR = m.G22
	if dM == mR {
		mS = m.G22
		mT = *(*int32)(unsafe.Add(a, uint32(mS)+44))
		mU = m.T0[mT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mU
		goto w
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[99])))
	mX = m.Env.PyObject_Format(m, f, mW)
	a = m.M
	O = mX
	goto w
c0:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[90])))
	aS = m.Env.PyUnicode_Concat(m, mZ, O)
	a = m.M
	if aS == 0 {
		dX = O
		dY = 0
		dZ = b
		d0 = h
		d1 = c
		d2 = n
		d3 = i
		d4 = o
		d5 = 147
		d6 = d
		d7 = e
		d8 = f
		d9 = e
		goto L
	}
	hq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hq {
		goto a5
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hr
	if hr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	cK = m.Env.PyNumber_InPlaceAdd(m, e, aS)
	a = m.M
	if cK == 0 {
		dN = 0
		ad = dN
		ae = aS
		af = b
		ag = h
		ah = c
		ai = n
		aj = i
		ak = dN
		al = 147
		am = d
		an = e
		ao = f
		ap = o
		aq = dN
		ar = e
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hs {
		goto a6
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ht
	if ht != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a6:
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hu {
		r = cK
		goto v
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hv
	if hv != 0 {
		r = cK
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = cK
	goto v
c1:
	m1 = m.G25
	if dO != m1 {
		goto c4
	}
	m2 = m.G25
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+44))
	m4 = m.T0[m3].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	cL = m4
a7:
	if cL != 0 {
		P = cL
		goto a3
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 148
	E = d
	F = e
	G = f
	H = o
	I = r
	J = 0
	goto a
c4:
	m5 = m.G22
	if dO == m5 {
		m6 = m.G22
		m7 = *(*int32)(unsafe.Add(a, uint32(m6)+44))
		m8 = m.T0[m7].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		cL = m8
		goto a7
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[99])))
	nb = m.Env.PyObject_Format(m, r, na)
	a = m.M
	cL = nb
	goto a7
c2:
	nd = m.G25
	if dP != nd {
		goto c5
	}
	ne = m.G25
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
	ng = m.T0[nf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cM = ng
a8:
	if cM != 0 {
		aa = cM
		goto a4
	}
	dX = P
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = n
	d3 = i
	d4 = o
	d5 = 148
	d6 = d
	d7 = e
	d8 = f
	d9 = r
	goto L
c5:
	nh = m.G22
	if dP == nh {
		ni = m.G22
		nj = *(*int32)(unsafe.Add(a, uint32(ni)+44))
		nk = m.T0[nj].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cM = nk
		goto a8
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[99])))
	nn = m.Env.PyObject_Format(m, n, nm)
	a = m.M
	cM = nn
	goto a8
c3:
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hG {
		goto ba
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hH
	if hH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ba:
	hI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hI {
		aT = cN
		bz = r
		goto ab
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hJ
	if hJ != 0 {
		aT = cN
		bz = r
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aT = cN
	bz = r
	goto ab
bx:
	ny = m.Env.PyObject_GetAttr(m, j, hK)
	a = m.M
	ab = ny
	goto by
bz:
	nz = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[102])))
	nA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hN == 0 {
		goto c6
	}
	nB = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, ab, hM)
	a = m.M
	ac = nB
c7:
	if ac != 0 {
		goto c8
	}
	hO = 0
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = ab
	bd = 152
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = hO
	bj = hO
	bk = aN
	goto m
c6:
	nC = m.Env.PyObject_GetAttr(m, ab, hM)
	a = m.M
	ac = nC
	goto c7
c8:
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		goto bb
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hQ
	if hQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	Q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if Q == 0 {
		bB = 0
		goto h
	}
	nD = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[103])))
	nE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(nE)+64))
	if hS == 0 {
		goto c9
	}
	nF = m.G1
	nG = m.Env.Py_EnterRecursiveCall(m, nF+10679)
	a = m.M
	if nG != 0 {
		bB = Q
		goto h
	}
	hT = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, ac, hR, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hT != 0 {
		R = hT
		goto bc
	}
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		bB = Q
		goto h
	}
	nI = m.G1
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+42561)
	a = m.M
	bB = Q
	goto h
bc:
	hV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bd:
	hX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hX {
		goto be
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hY
	if hY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
be:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hZ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ + 1
da:
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h0 + 1
db:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	bA = m.Env.PyObject_VectorcallMethod(m, nM, b+104, int32(-2147483647), dQ)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bf
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	if bA != 0 {
		goto dc
	}
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = j
	bd = 153
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = R
	bj = dQ
	bk = aN
	goto m
c9:
	hU = m.Env.PyObject_Call(m, ac, hR, Q)
	a = m.M
	if hU == 0 {
		bB = Q
		goto h
	}
	R = hU
	goto bc
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	h3 = m.Env.PyObject_VectorcallMethod(m, nO, b+104, int32(-2147483646), int32(0))
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h4 {
		goto bg
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h5
	if h5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h6 {
		goto bh
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h7
	if h7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bh:
	if h3 != 0 {
		ca = b
		da = h3
		db = c
		cb = aH
		cc = aI
		cd = aJ
		ce = aK
		cf = aL
		cg = aM
		ch = aN
		ci = R
		goto af
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 153
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = R
	goto a
bu:
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iE
	if iE != 0 {
		bS = bC
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		bY = bJ
		bZ = bR
		b0 = bL
		b1 = bM
		b2 = bN
		b3 = bO
		b4 = bK
		b5 = bQ
		b6 = bP
		goto n
	}
	iF = bE
	iG = bF
	iH = bG
	iI = bH
	iJ = bI
	iK = bJ
	iL = bL
	iM = bM
	iN = bN
	iO = bO
	iP = bP
	iQ = bQ
	iR = bD
	iS = bR
	iT = bK
	iU = bC
	goto al
}
func Fn9247(m *base.Module, l0 int32) int32 {
	a := m.M
	var be, iI, b, da, iJ, b0, iK, aG, db, dc, iL, iM, iN, bf, b1, b2 int32
	var z, iO, iP, iQ, iR, dd, de, df, dg, dh, di, iS, dj, iT, b3, iU int32
	var aH, dk, dl, iV, iW, iX, dm, b4, iY, b5, iZ, aI, dn, do, i0, i1 int32
	var i2, dp, b6, D, i3, dq, dr, P, i4, ds, dt, i5, i6, du, g, dv int32
	var i7, dw, dx, Q, dy, dz, dA, bg, i8, R, dB, i9, bh, bi, dC, dD int32
	var dE, dF, aJ, dG, dH, ap, dI, aK, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bj, ja, b7, S, jb, dS, b8, dT, b9, dU, jc, T, w, x, dV int32
	var jd, ca, je, aL, cb, dW, dX, jf, jg, jh, bk, ji, aM, bl, dY, jj int32
	var dZ, d0, jk, cc, jl, aN, d1, d2, jm, jn, jo, cd, jp, jq, ce, cf int32
	var d3, d4, E, jr, js, aq, ar, d5, d6, cg, ch, d7, d8, U, F, bm int32
	var bn, d9, aO, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, jt int32
	var em, ju, en, jv, jw, jx, eo, jy, jz, jA, jB, as, ep, eq, ci, er int32
	var es, et, eu, bo, bp, ev, ew, bq, ex, ey, br, ez, eA, eB, cj, ck int32
	var cl, V, jC, eC, jD, jE, jF, eD, jG, jH, jI, jJ, u, eE, eF, eG int32
	var eH, eI, jK, jL, jM, jN, jO, cm, eJ, eK, jP, cn, eL, bs, eM, eN int32
	var eO, eP, aP, bt, eQ, eR, co, bu, W, jQ, eS, jR, eT, jS, jT, q int32
	var bv, aQ, eU, eV, eW, eX, jU, cp, jV, aR, eY, eZ, jW, jX, jY, e0 int32
	var cq, X, jZ, e1, j0, e2, j1, j2, at, e3, e4, e5, j3, j4, c, e6 int32
	var e7, e8, e9, fa, fb, Y, fc, fd, j5, cr, j6, aS, fe, ff, j7, j8 int32
	var j9, fg, A, ka, fh, kb, fi, kc, kd, r, cs, bw, fj, fk, fl, fm int32
	var ke, ct, kf, aT, fn, fo, kg, kh, ki, fp, B, kj, fq, kk, fr, kl int32
	var km, Z, fs, ft, kn, ko, d, fu, fv, fw, fx, cu, fy, fz, fA, kp int32
	var cv, kq, aU, fB, fC, kr, ks, kt, fD, cw, aa, fE, ku, kv, fF, kw int32
	var kx, ky, ab, fG, fH, cx, fI, fJ, fK, fL, fM, kz, cy, kA, aV, fN int32
	var fO, kB, kC, kD, fP, cz, ac, fQ, kE, kF, fR, kG, kH, kI, ad, fS int32
	var fT, cA, fU, fV, fW, fX, fY, kJ, cB, kK, aW, fZ, f0, kL, kM, kN int32
	var f1, cC, G, kO, f2, f3, ae, kP, f4, f5, kQ, kR, f6, h, f7, kS int32
	var f8, f9, af, ga, gb, gc, bx, kT, ag, gd, kU, by, bz, ge, gf, gg int32
	var gh, aX, gi, au, gj, gk, aY, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var bA, kV, cD, ah, kW, gv, cE, gw, cF, gx, kX, ai, s, t, gy, kY int32
	var kZ, k0, k1, gz, gA, k2, cG, k3, aZ, gB, gC, k4, k5, k6, cH, k7 int32
	var k8, cI, cJ, gD, gE, H, k9, la, av, aw, gF, gG, cK, cL, gH, gI int32
	var I, aj, bB, bC, gJ, a0, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, gV, gW, gX, lb, gY, lc, gZ, ld, bD, bE, g0, g1, ak, bF, g2 int32
	var g3, g4, ax, ay, az, al, le, g5, lf, lg, lh, g6, li, lj, lk, ll int32
	var v, g7, g8, g9, ha, hb, lm, ln, lo, lp, lq, cM, hc, hd, lr, cN int32
	var he, bG, hf, hg, hh, hi, bH, bI, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, bJ, hs, ht, hu, hv, hw, hx, hy, hz, hA, ls, lt, hB, lu, lv int32
	var lw, lx, aA, hC, hD, hE, hF, e, f, ly, hG, i, cO, hH, hI, lz int32
	var hJ, hK, a1, cP, hL, y, hM, hN, hO, cQ, hP, lA, cR, lB, a2, hQ int32
	var hR, lC, lD, lE, hS, cS, am, lF, hT, lG, hU, lH, lI, C, cT, hV int32
	var hW, hX, lJ, lK, aB, a3, hY, hZ, cU, cV, h0, h1, an, bK, bL, bM int32
	var lL, bN, h2, h3, h4, h5, cW, J, h6, bO, h7, lM, lN, h8, h9, ia int32
	var bP, lO, lP, cX, cY, ib, ic, id, ie, lQ, cZ, lR, a4, ig, ih, lS int32
	var lT, lU, ii, c0, c1, c2, K, L, N, O, ij, ik, l, n, o, p int32
	var il, im, in, a5, a6, a7, io, a8, a9, ba, bb, bc, bd, j, k, bQ int32
	var c3, c4, c5, c6, c7, c8, bR, ip, iq, ao, bS, bT, bU, bV, bW, bX int32
	var ir, is, bY, it, iu, bZ, iv, iw, ix, iy, iz, c9, aC, aD, aE, aF int32
	var iA, iB, iC, iD, iE, iF, iG, iH int32
	be = 0
	iI = m.G0
	b = iI - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	da = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
	b0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[107])))
	iK = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, b0, iK)
	a = m.M
	if aG == be {
		goto bs
	}
	db = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < db {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = db + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	z = aG
bu:
	iO = m.G23
	if z == iO {
		goto ac
	}
	iP = m.G24
	if z == iP {
		goto ac
	}
	iQ = m.G5
	if z != iQ {
		goto bv
	}
ac:
	iR = m.G23
	df = base.B2i32(z == iR)
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = di
	iS = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[106])))
	if df == di {
		goto bx
	}
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[108])))
	iU = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b3, iU)
	a = m.M
	if aH == 0 {
		goto by
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	W = aH
bA:
	jQ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[109])))
	jR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if eT == 0 {
		goto bB
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, W, eS)
	a = m.M
	q = jS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	bv = 0
	aQ = 608
	if q == bv {
		j = bv
		k = aQ
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eW + 1
bD:
	eX = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[106])))
	cp = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[110])))
	jV = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jU, cp, jV)
	a = m.M
	if aR == 0 {
		goto bE
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	X = aR
bG:
	jZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[111])))
	j0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e2 == 0 {
		goto bH
	}
	j1 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, X, e1)
	a = m.M
	at = j1
bI:
	if at == 0 {
		j = bv
		k = aQ
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	c = m.Env.PyObject_VectorcallMethod(m, j4, b+4, int32(-2147483646), e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto ag
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e7
	if e7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e8 {
		goto ah
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e9
	if e9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fa {
		goto ai
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fb
	if fb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	if c == Y {
		c3 = Y
		c4 = Y
		c5 = aQ
		c6 = Y
		c7 = Y
		c8 = Y
		goto aj
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[106])))
	cr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[108])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cr, j6)
	a = m.M
	if aS == fc {
		goto bJ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fe {
		A = aS
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fe + 1
	A = aS
ak:
	ka = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[109])))
	kb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if fi == 0 {
		goto bK
	}
	kc = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, A, fh)
	a = m.M
	r = kc
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	cs = 0
	bw = 609
	if r == cs {
		a5 = A
		a6 = bw
		a7 = cs
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto al
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fl + 1
bM:
	fm = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[106])))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[110])))
	kf = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ke, ct, kf)
	a = m.M
	if aT == 0 {
		goto bN
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		B = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn + 1
	B = aT
am:
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[113])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fr == 0 {
		goto bO
	}
	kl = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, B, fq)
	a = m.M
	Z = kl
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if Z == 0 {
		a5 = B
		a6 = bw
		a7 = cs
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	d = m.Env.PyObject_VectorcallMethod(m, ko, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fu {
		goto ao
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	if fv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		goto aq
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if d != 0 {
		goto bQ
	}
	a5 = cu
	a6 = bw
	a7 = 0
f:
	io = 0
	a8 = a5
	a9 = io
	ba = c
	bb = a6
	bc = io
	bd = a7
g:
	c3 = a8
	c4 = a9
	c5 = bb
	c6 = bc
	c7 = bd
	c8 = ba
aj:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bR == 0 {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
j:
	ao = c3
	bS = c4
	bT = c8
	bU = c5
	bV = c6
	bW = c7
k:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX == 0 {
		goto l
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ir {
		goto l
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = is
	if is != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
l:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto m
	}
	it = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < it {
		goto m
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iu
	if iu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bZ == 0 {
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iv {
		goto n
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iw
	if iw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ix {
		goto o
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iy
	if iy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	iz = m.G1
	Fn9135(m, iz+14923, bU, iz+2760)
	a = m.M
	c9 = 0
	aC = bS
	aD = bT
	aE = bV
	aF = bW
ar:
	if aD == 0 {
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iA {
		goto p
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iB
	if iB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	if aE == 0 {
		goto q
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iC {
		goto q
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iD
	if iD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	if aC == 0 {
		goto r
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iE {
		goto r
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iF
	if iF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	if aF == 0 {
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iG {
		goto s
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iH
	if iH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	m.G0 = b + 32
	return c9
a:
	bQ = 0
	c3 = j
	c4 = bQ
	c5 = k
	c6 = bQ
	c7 = bQ
	c8 = bQ
	goto aj
as:
	in = 0
	a5 = in
	a6 = 609
	a7 = in
	goto f
at:
	im = 0
	a5 = im
	a6 = bw
	a7 = im
	goto f
b:
	il = 0
	a8 = l
	a9 = il
	ba = n
	bb = o
	bc = p
	bd = il
	goto g
au:
	l = ik
	n = c
	o = 610
	p = d
	goto b
d:
	ij = 0
	ao = ij
	bS = K
	bT = L
	bU = N
	bV = O
	bW = ij
	goto k
bs:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto av
	}
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dc, iM)
	a = m.M
	if iN != 0 {
		goto bR
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	K = bf
	L = bf
	N = 606
	O = bf
	goto d
av:
	b1 = Fn9137(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	if b1 != 0 {
		z = b1
		goto bu
	}
	b2 = 0
	K = b2
	L = b2
	N = 606
	O = b2
	goto d
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bv:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dd <= de {
		df = de
		goto bw
	}
	j = dd
	k = 606
	goto a
t:
	l = 0
	n = c
	o = 611
	p = d
	goto b
c:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ly == 0 {
		goto bS
	}
	hG = 0
	i = m.Env.PyList_New(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto bT
	}
	l = hG
	n = e
	o = 625
	p = f
	goto b
bx:
	iY = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[114])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, dj, b5, iZ)
	a = m.M
	if aI == 0 {
		goto bU
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	D = aI
bW:
	i3 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[115])))
	P = m.Env.X_PyType_Lookup(m, dq, dr)
	a = m.M
	if P == 0 {
		goto bX
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(i4)+136))
	if ds != 0 {
		goto bY
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		g = P
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dt + 1
	g = P
aw:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dv
	i7 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[116])))
	Q = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if Q == dv {
		goto bZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = Q
	dB = dy
b2:
	i9 = m.G28
	if dB == i9 {
		goto b3
	}
	aJ = R
	dG = b + 8
	dH = -2147483648
	ap = 0
b4:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aK = Fn9127(m, aJ, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	if ap == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto ax
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	if aK == dN {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dO {
		goto ay
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dP
	if dP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto az
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	b7 = ja
b5:
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	if S == 0 {
		goto b6
	}
	jb = m.G5
	if S != jb {
		goto b7
	}
b6:
	dS = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dS != 0 {
		b7 = dS
		goto b5
	}
	b8 = 0
	T = b8
	w = b8
	x = b8
b8:
	dV = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[106])))
	ca = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[117])))
	je = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jd, ca, je)
	a = m.M
	if aL == 0 {
		goto b9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cb {
		aM = aL
		bl = cb
		goto aA
	}
	dW = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dW
	aM = aL
	bl = dW
aA:
	if 1073741823 < bl {
		goto aB
	}
	dY = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	jj = m.G5
	if aM != jj {
		goto aC
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	d0 = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
	cc = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[118])))
	jl = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cc, jl)
	a = m.M
	if aN == dZ {
		goto ca
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d1 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	E = aN
cc:
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	js = m.G28
	if jr == js {
		goto cd
	}
	U = E
	F = 0
	bm = b + 8
	bn = -2147483648
w:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	aO = Fn9127(m, U, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	if F == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if aO != 0 {
		goto ce
	}
	bo = 622
y:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bp == 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bq == 0 {
		goto A
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ex {
		goto A
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ey
	if ey != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if br == 0 {
		goto B
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto B
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eA
	if eA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
B:
	eB = m.G1
	Fn9135(m, eB+14923, bo, eB+2760)
	a = m.M
	Fn9207(m, bj, b+24, b+20, b+16)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	V = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if V == 0 {
		goto C
	}
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jC)+64))
	if eC != 0 {
		goto cf
	}
	jD = m.Env.PyObject_Call(m, g, V, int32(0))
	a = m.M
	u = jD
aE:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if u == eI {
		goto C
	}
	jK = m.G23
	if u == jK {
		goto aH
	}
	jL = m.G24
	if u == jL {
		goto aH
	}
	jM = m.G5
	if u != jM {
		goto cg
	}
aH:
	jN = m.G23
	cm = base.B2i32(u == jN)
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	if cm < 0 {
		goto C
	}
	if cm != 0 {
		goto ci
	}
	jP = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9200(m, jP, cj, ck, cl)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cn
C:
	eL = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = T
	if bs == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aP = 0
	bt = 616
	if w == aP {
		j = aP
		k = bt
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eQ {
		j = aP
		k = bt
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eR
	if eR != 0 {
		j = aP
		k = bt
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = aP
	k = bt
	goto a
by:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto aJ
	}
	iV = m.G17
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dl, iW)
	a = m.M
	if iX != 0 {
		goto cj
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dm
	j = dm
	k = 608
	goto a
aJ:
	b4 = Fn9137(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	if b4 != 0 {
		W = b4
		goto bA
	}
	j = 0
	k = 608
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
h:
	j = 0
	k = 616
	goto a
bU:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto aK
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, do, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dp
	j = dp
	k = 616
	goto a
aK:
	b6 = Fn9137(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	if b6 == 0 {
		goto h
	}
	D = b6
	goto bW
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
bY:
	du = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, P, D, dq)
	a = m.M
	if du == 0 {
		goto h
	}
	g = du
	goto aw
bX:
	i5 = m.G4
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetObject(m, i6, dr)
	a = m.M
	goto h
i:
	e = 0
	f = bu
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	bo = eu
	goto y
aC:
	if x == 0 {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	jt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[119])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ju)+64))
	if en != 0 {
		goto cl
	}
	jv = m.Env.PyObject_Call(m, g, em, int32(0))
	a = m.M
	as = jv
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto aN
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	if as == 0 {
		goto h
	}
	ci = 0
	er = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < er {
		bu = ci
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = es
	if es != 0 {
		bu = ci
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bu = ci
	goto i
v:
	ce = 0
	cf = 616
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		j = ce
		k = cf
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		j = ce
		k = cf
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = ce
	k = cf
	goto a
bZ:
	jp = m.G4
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	m.Env.PyErr_SetObject(m, jq, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto v
b0:
	bg = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, Q, D, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg
	if bg == 0 {
		goto v
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	R = bg
	dB = i8
	goto b2
b3:
	bh = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dC + 1
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dD + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bi
	dE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aO:
	aJ = bi
	dG = b + 4
	dH = 1
	ap = bh
	goto b4
b7:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dT + 1
co:
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dU {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dU + 1
cp:
	jc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	w = jc
	x = b9
	goto b8
b9:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aP
	}
	jf = m.G17
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dX, jg)
	a = m.M
	if jh != 0 {
		goto cq
	}
	et = b + 24
	eu = 621
	goto aL
aP:
	bk = Fn9137(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	if bk != 0 {
		goto cr
	}
	bo = 621
	goto y
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cr:
	ji = *(*int32)(unsafe.Add(a, uint32(bk)))
	aM = bk
	bl = ji
	goto aA
ca:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aQ
	}
	jm = m.G17
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, d2, jn)
	a = m.M
	if jo != 0 {
		goto cs
	}
	et = b + 20
	eu = 622
	goto aL
aQ:
	cd = Fn9137(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	if cd != 0 {
		E = cd
		goto cc
	}
	bo = 622
	goto y
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cd:
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d5 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5 + 1
ct:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	cg = 1
	ch = b + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		U = ar
		F = aq
		bm = ch
		bn = cg
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	U = ar
	F = aq
	bm = ch
	bn = cg
	goto w
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto aR
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aC
cl:
	jw = m.G1
	jx = m.Env.Py_EnterRecursiveCall(m, jw+10679)
	a = m.M
	if jx != 0 {
		goto aS
	}
	eo = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, g, em, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eo != 0 {
		as = eo
		goto aM
	}
	jy = m.Env.PyErr_Occurred(m)
	a = m.M
	if jy != 0 {
		goto aS
	}
	jz = m.G1
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+42561)
	a = m.M
aS:
	as = 0
	goto aM
ci:
	Fn9112(m, cj)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	Fn9112(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	Fn9112(m, cl)
	a = m.M
	Fn9201(m, bj, x, T, w)
	a = m.M
	bu = co
	goto i
cf:
	jE = m.G1
	jF = m.Env.Py_EnterRecursiveCall(m, jE+10679)
	a = m.M
	if jF != 0 {
		goto aT
	}
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, g, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eD != 0 {
		u = eD
		goto aE
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG != 0 {
		goto aT
	}
	jH = m.G1
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	m.Env.PyErr_SetString(m, jJ, jH+42561)
	a = m.M
aT:
	u = 0
	goto aE
cg:
	jO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cm = jO
	goto ch
bB:
	jT = m.Env.PyObject_GetAttr(m, W, eS)
	a = m.M
	q = jT
	goto bC
bE:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aU
	}
	jW = m.G17
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, eZ, jX)
	a = m.M
	if jY != 0 {
		goto cv
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	j = e0
	k = aQ
	goto a
aU:
	cq = Fn9137(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	if cq == 0 {
		j = bv
		k = aQ
		goto a
	}
	X = cq
	goto bG
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
bH:
	j2 = m.Env.PyObject_GetAttr(m, X, e1)
	a = m.M
	at = j2
	goto bI
bJ:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cw
	}
	j7 = m.G17
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ff, j8)
	a = m.M
	if j9 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fg = Fn9137(m, cr)
	a = m.M
	if fg == 0 {
		goto as
	}
	A = fg
	goto ak
bK:
	kd = m.Env.PyObject_GetAttr(m, A, fh)
	a = m.M
	r = kd
	goto bL
bN:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto cx
	}
	kg = m.G17
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, fo, kh)
	a = m.M
	if ki == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fp = Fn9137(m, ct)
	a = m.M
	if fp == 0 {
		goto at
	}
	B = fp
	goto am
bO:
	km = m.Env.PyObject_GetAttr(m, B, fq)
	a = m.M
	Z = km
	goto bP
bQ:
	fA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
	cv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[117])))
	kq = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cv, kq)
	a = m.M
	if aU == 0 {
		goto cy
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fB {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fB + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	aa = aU
cA:
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ku = m.G9
	kv = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[111])))
	if fE == ku {
		goto cB
	}
	kw = m.G33
	if fE != kw {
		goto cC
	}
cB:
	kx = Fn9125(m, aa, fF)
	a = m.M
	ab = kx
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if ab == 0 {
		ik = cu
		goto au
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cx
	fI = 610
	fJ = Fn9219(m, ab, c)
	a = m.M
	if fJ < cx {
		K = cx
		L = c
		N = fI
		O = d
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aW
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if fJ != 0 {
		goto aX
	}
	fM = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[106])))
	cy = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[117])))
	kA = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cy, kA)
	a = m.M
	if aV == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fN {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ac = aV
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kE = m.G9
	kF = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[113])))
	if fQ == kE {
		goto cH
	}
	kG = m.G33
	if fQ != kG {
		goto cI
	}
cH:
	kH = Fn9125(m, ac, fR)
	a = m.M
	ad = kH
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	if ad != 0 {
		goto cK
	}
	K = 0
	L = c
	N = fI
	O = d
	goto d
cy:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aY
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, fC, ks)
	a = m.M
	if kt != 0 {
		goto cL
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fD
	K = fD
	L = c
	N = 610
	O = d
	goto d
aY:
	cw = Fn9137(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	if cw != 0 {
		aa = cw
		goto cA
	}
	K = 0
	L = c
	N = 610
	O = d
	goto d
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	ky = m.Env.PyObject_GetItem(m, aa, fF)
	a = m.M
	ab = ky
	goto cD
aX:
	fY = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[106])))
	cB = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[114])))
	kK = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cB, kK)
	a = m.M
	if aW == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fZ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fZ + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	G = aW
cO:
	kO = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[115])))
	ae = m.Env.X_PyType_Lookup(m, f2, f3)
	a = m.M
	if ae == 0 {
		goto cP
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kP)+136))
	if f4 != 0 {
		goto cQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		h = ae
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = f5 + 1
	h = ae
aZ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f7
	kS = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[116])))
	af = m.Env.X_PyType_Lookup(m, f8, f9)
	a = m.M
	if af == f7 {
		goto cR
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+136))
	if gb != 0 {
		goto cS
	}
	gc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gc {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gc + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ag = af
	gd = ga
cU:
	kU = m.G28
	if gd == kU {
		goto cV
	}
	aX = ag
	gi = b + 8
	au = 0
	gj = -2147483648
cW:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	aY = Fn9127(m, aX, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	if au == gk {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gl {
		goto I
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gm
	if gm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gn {
		goto a0
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gp
	if gp != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a0:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	if aY == gq {
		goto J
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gt {
		goto a2
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gu
	if gu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	cD = kV
cX:
	ah = *(*int32)(unsafe.Add(a, uint32(cD)))
	if ah == 0 {
		goto cY
	}
	kW = m.G5
	if ah != kW {
		goto cZ
	}
cY:
	gv = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if gv != 0 {
		cD = gv
		goto cX
	}
	cE = 0
	ai = cE
	s = cE
	t = cE
c0:
	gy = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[106])))
	kZ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[107])))
	k0 = m.G24
	k1 = m.Env.PyDict_SetItem(m, kY, kZ, k0)
	a = m.M
	if 0 <= k1 {
		goto c1
	}
	ak = 612
e:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF == 0 {
		goto K
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g2 {
		goto K
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g3
	if g3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
K:
	g4 = m.G1
	Fn9135(m, g4+14923, ak, g4+2760)
	a = m.M
	Fn9207(m, bA, b+28, b+16, b+24)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	al = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if al == 0 {
		goto L
	}
	le = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(le)+64))
	if g5 != 0 {
		goto c2
	}
	lf = m.Env.PyObject_Call(m, h, al, int32(0))
	a = m.M
	v = lf
a3:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g7 {
		goto a4
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g8
	if g8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto a5
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	if v == hb {
		goto L
	}
	lm = m.G23
	if v == lm {
		goto a6
	}
	ln = m.G24
	if v == ln {
		goto a6
	}
	lo = m.G5
	if v != lo {
		goto c3
	}
a6:
	lp = m.G23
	cM = base.B2i32(v == lp)
c4:
	hc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hc {
		goto a7
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hd
	if hd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	if cM < 0 {
		goto L
	}
	if cM != 0 {
		goto c5
	}
	lr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9200(m, lr, ax, ay, az)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
L:
	he = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(he))) = ai
	if bG == 0 {
		goto M
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hf {
		goto M
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hg
	if hg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	if s == 0 {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		goto N
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hi
	if hi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bH = 0
	bI = 611
	if t != 0 {
		goto c6
	}
	l = bH
	n = c
	o = bI
	p = d
	goto b
cE:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto a8
	}
	kB = m.G17
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, fO, kC)
	a = m.M
	if kD != 0 {
		goto c7
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fP
	l = fP
	n = c
	o = 610
	p = d
	goto b
a8:
	cz = Fn9137(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cz
	if cz != 0 {
		ac = cz
		goto cG
	}
	l = 0
	n = c
	o = 610
	p = d
	goto b
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cI:
	kI = m.Env.PyObject_GetItem(m, ac, fR)
	a = m.M
	ad = kI
	goto cJ
cK:
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto a9
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cA
	fU = Fn9219(m, ad, d)
	a = m.M
	if fU < cA {
		ik = cA
		goto au
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto ba
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fX
	if fU == fX {
		e = c
		f = d
		goto c
	}
	goto aX
cM:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bb
	}
	kL = m.G17
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, f0, kM)
	a = m.M
	if kN != 0 {
		goto c8
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	K = f1
	L = c
	N = 611
	O = d
	goto d
bb:
	cC = Fn9137(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	if cC != 0 {
		G = cC
		goto cO
	}
	K = 0
	L = c
	N = 611
	O = d
	goto d
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cQ:
	f6 = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, ae, G, f2)
	a = m.M
	if f6 == 0 {
		goto t
	}
	h = f6
	goto aZ
cP:
	kQ = m.G4
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	m.Env.PyErr_SetObject(m, kR, f3)
	a = m.M
	goto t
O:
	hC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	if aA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hE {
		e = c
		f = d
		goto c
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hF
	if hF != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = c
	f = d
	goto c
c9:
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+10679)
	a = m.M
	if lt != 0 {
		goto bd
	}
	hB = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, h, gY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		aA = hB
		goto O
	}
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto bd
	}
	lv = m.G1
	lw = m.G16
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+42561)
	a = m.M
bd:
	aA = 0
	goto O
be:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G28
	if k9 == la {
		goto da
	}
	I = 0
	aj = H
	bB = b + 8
	bC = -2147483648
P:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	a0 = Fn9127(m, aj, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if I == gJ {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gM {
		goto bf
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN
	if gN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bf:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gO
	if a0 == gO {
		goto db
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gP {
		goto bg
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gQ
	if gQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gR
	if s == gR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto R
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if ai == 0 {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	if t == 0 {
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gW {
		goto T
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gX
	if gX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	lb = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[119])))
	lc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if gZ != 0 {
		goto c9
	}
	ld = m.Env.PyObject_Call(m, h, gY, int32(0))
	a = m.M
	aA = ld
	goto O
J:
	cI = 0
	cJ = 611
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		l = cI
		n = c
		o = cJ
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = cI
	n = c
	o = cJ
	p = d
	goto b
cR:
	k7 = m.G4
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetObject(m, k8, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto J
cS:
	bx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, af, G, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	if bx == 0 {
		goto J
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ag = bx
	gd = kT
	goto cU
cV:
	by = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ge + 1
dc:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gf + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	gg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gg {
		goto bh
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gh
	if gh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	aX = bz
	gi = b + 4
	au = by
	gj = 1
	goto cW
cZ:
	gw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gw {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gw + 1
de:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gx {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gx + 1
df:
	kX = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	s = cF
	t = kX
	goto c0
c1:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[106])))
	cG = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[118])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cG, k3)
	a = m.M
	if aZ == gz {
		goto dg
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gB {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gB + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	H = aZ
	goto be
dg:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto bi
	}
	k4 = m.G17
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, gC, k5)
	a = m.M
	if k6 != 0 {
		goto di
	}
	ak = 613
	goto e
bi:
	cH = Fn9137(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	if cH != 0 {
		H = cH
		goto be
	}
	ak = 613
	goto e
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
da:
	av = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gF + 1
dj:
	gG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gG {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gG + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	cK = 1
	cL = b + 4
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		I = av
		aj = aw
		bB = cL
		bC = cK
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = av
	aj = aw
	bB = cL
	bC = cK
	goto P
db:
	bD = 613
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 0 {
		ak = bD
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		ak = bD
		goto e
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g1
	if g1 != 0 {
		ak = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	ak = bD
	goto e
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hz {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hA
	if hA != 0 {
		l = bH
		n = c
		o = bI
		p = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = bH
	n = c
	o = bI
	p = d
	goto b
c5:
	if ax == 0 {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto U
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hk
	if hk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	if ay == hl {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
V:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ho
	if az == ho {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(bA)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ai
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	if bJ == hs {
		goto X
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ht {
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hu
	if hu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		e = c
		f = d
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		e = c
		f = d
		goto c
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		e = c
		f = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = c
	f = d
	goto c
c2:
	lg = m.G1
	lh = m.Env.Py_EnterRecursiveCall(m, lg+10679)
	a = m.M
	if lh != 0 {
		goto bj
	}
	g6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, h, al, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g6 != 0 {
		v = g6
		goto a3
	}
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li != 0 {
		goto bj
	}
	lj = m.G1
	lk = m.G16
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	m.Env.PyErr_SetString(m, ll, lj+42561)
	a = m.M
bj:
	v = 0
	goto a3
c3:
	lq = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cM = lq
	goto c4
bS:
	ie = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[106])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[117])))
	lR = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, cZ, lR)
	a = m.M
	if a4 == 0 {
		goto dl
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ig {
		c1 = a4
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ig + 1
	c1 = a4
bk:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c9 = c1
	aC = c2
	aD = e
	aE = f
	aF = c2
	goto ar
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cO {
		hI = cO
		goto dm
	}
	hH = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	hI = hH
dm:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= lz {
		goto dn
	}
	cX = l0
	cY = hI
	ib = 0
do:
	if 1073741823 < cY {
		goto bl
	}
	ic = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ic
	if ic != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < id {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = id + 1
dp:
	c9 = i
	aC = i
	aD = e
	aE = f
	aF = ib
	goto ar
dn:
	hJ = 0
	hK = l0
	a1 = hJ
	cP = 16
	hL = hJ
dq:
	y = *(*int32)(unsafe.Add(a, uint32(hK+cP)))
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hM + 1
dr:
	if a1 == 0 {
		goto Z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto Z
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	hP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[106])))
	cR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[117])))
	lB = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cR, lB)
	a = m.M
	if a2 == cQ {
		goto ds
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hQ {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hQ + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	am = a2
du:
	lF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[120])))
	lG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hU == 0 {
		goto dv
	}
	lH = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, am, hT)
	a = m.M
	C = lH
dw:
	cT = 627
	if C != 0 {
		goto dx
	}
	a8 = 0
	a9 = i
	ba = e
	bb = cT
	bc = f
	bd = y
	goto g
dy:
	lP = *(*int32)(unsafe.Add(a, uint32(bP)))
	cX = bP
	cY = lP
	ib = y
	goto do
ds:
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto bm
	}
	lC = m.G17
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, hR, lD)
	a = m.M
	if lE != 0 {
		goto dz
	}
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hS
	ao = hS
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
bm:
	cS = Fn9137(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	if cS != 0 {
		am = cS
		goto du
	}
	ao = 0
	bS = i
	bT = e
	bU = 627
	bV = f
	bW = y
	goto k
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dv:
	lI = m.Env.PyObject_GetAttr(m, am, hT)
	a = m.M
	C = lI
	goto dw
dx:
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hV {
		goto bn
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hW
	if hW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX
	lJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lK = m.G28
	if lJ == lK {
		goto dA
	}
	an = C
	bK = hX
	bL = -2147483647
	bM = b + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	lL = Fn9127(m, an, bM, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lL
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bN == 0 {
		goto ab
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto ab
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h3
	if h3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h4 {
		goto bo
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h5
	if h5 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bo:
	cW = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == cW {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h6 <= bO {
		goto bp
	}
	if bO <= h6>>1 {
		goto bp
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = h7 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bO + 1
	lM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(lM+bO<<2))) = J
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h8 {
		goto bq
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h9
	if h9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ia = hL + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if ia < lO {
		hK = bP
		a1 = y
		cP = cP + 4
		hL = ia
		goto dq
	}
	goto dy
dA:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hY {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hY + 1
dD:
	hZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hZ + 1
dE:
	cU = 2
	cV = b + 4
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h1
	if h1 != 0 {
		an = a3
		bK = aB
		bL = cU
		bM = cV
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	an = a3
	bK = aB
	bL = cU
	bM = cV
	goto aa
bp:
	lN = m.Env.PyList_Append(m, i, J)
	a = m.M
	if lN == -1 {
		a8 = cW
		a9 = i
		ba = e
		bb = cT
		bc = f
		bd = y
		goto g
	}
	goto dC
dl:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto br
	}
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, ih, lT)
	a = m.M
	if lU != 0 {
		goto dF
	}
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ii
	l = ii
	n = e
	o = 630
	p = f
	goto b
br:
	c0 = Fn9137(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c0
	if c0 != 0 {
		c1 = c0
		goto bk
	}
	l = 0
	n = e
	o = 630
	p = f
	goto b
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
}
func Fn9975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, jl, b, dB, jm, cy, jn, a3, dC, dD, jo, jp, jq, dE, cz, H int32
	var jr, js, bC, bD, dF, dG, dH, dI, a4, ay, dJ, dK, dL, az, dM, dN int32
	var dO, dP, dQ, dR, cA, cB, bE, aA, dS, jt, ju, jv, dT, dU, e, dV int32
	var I, a5, jw, cC, ac, jx, dW, cD, dX, cE, dY, jy, ad, h, i, dZ int32
	var jz, cF, jA, a6, d0, d1, jB, jC, jD, cG, r, d2, d3, jE, cH, jF int32
	var a7, d4, d5, jG, jH, jI, cI, J, jJ, jK, aB, aC, d6, d7, cJ, cK int32
	var d8, d9, K, ae, bF, bG, ea, L, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, jL, jM, jN, jO, N, ek, el, em, en, cL, eo, ep, eq, er, es int32
	var et, eu, ev, ew, bH, ex, ey, ez, bI, eA, eB, eC, bJ, eD, eE, eF int32
	var eG, jP, bK, af, O, jQ, eH, jR, jS, jT, jU, jV, cM, eI, cN, eJ int32
	var jW, eK, cO, eL, jX, jY, cP, bL, jZ, cQ, j0, a8, eM, eN, j1, j2 int32
	var j3, eO, A, j4, j5, a9, ba, eP, eQ, cR, cS, eR, eS, ag, P, bM int32
	var bN, eT, j6, eU, eV, eW, eX, bb, eY, bO, eZ, e0, e1, bP, e2, e3 int32
	var e4, bQ, e5, e6, e7, bR, e8, e9, fa, fb, fc, fd, fe, bc, ff, bS int32
	var fg, fh, fi, fj, fk, fl, fm, cT, fn, d, bT, fo, j7, j8, j9, fp int32
	var ka, cU, kb, bd, fq, fr, kc, kd, ke, fs, cV, ft, fu, fv, fw, fx int32
	var fy, fz, fA, Q, kf, fB, fC, ah, kg, fD, fE, kh, ki, fF, g, fG int32
	var kj, fH, fI, ai, fJ, fK, fL, bU, kk, aj, fM, kl, bV, bW, fN, fO int32
	var fP, fQ, be, aD, fR, fS, fT, bf, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, bX, km, cW, ak, kn, f3, cX, f4, cY, f5, ko, bY, u, v, f6 int32
	var f7, kp, cZ, kq, bg, f8, f9, kr, ks, kt, ga, c0, ku, kv, c1, c2 int32
	var gb, gc, aE, aF, gd, R, kw, kx, aG, aH, ge, gf, c3, c4, gg, gh int32
	var S, bZ, al, b0, gi, aI, gj, gk, c5, gl, gm, gn, c6, c7, gp, f int32
	var c8, gq, gr, gs, gt, ky, c9, kz, bh, gu, gv, kA, kB, kC, gw, da int32
	var gx, w, kD, b1, kE, b2, kF, kG, kH, kI, kJ, kK, kL, kM, kN, db int32
	var am, gy, gz, gA, kO, kP, kQ, b3, gB, gC, gD, b4, gE, dc, kR, kS int32
	var kT, gF, gG, kU, kV, kW, j, gH, gI, gJ, gK, gL, bi, dd, de, gM int32
	var gN, bj, df, s, dg, c, dh, gO, gP, gQ, gR, kX, di, kY, bk, gS int32
	var gT, kZ, k0, k1, dj, gU, gV, k2, k3, bl, gW, gX, gY, gZ, T, k4 int32
	var k5, b5, b6, g0, g1, g2, g3, g4, bm, aJ, g5, g6, an, g7, g8, g9 int32
	var ha, hb, hc, hd, he, k6, U, hf, k7, k8, bn, hg, hh, hi, hj, hk int32
	var hl, hm, k9, bo, hn, dk, B, C, b7, la, ho, hp, dl, lb, lc, V int32
	var dm, ld, hq, le, hr, lf, lg, x, hs, ht, lh, li, aK, aL, hu, hv int32
	var dn, do, hw, hx, ao, b8, b9, bp, hy, bq, hz, hA, hB, hC, hD, dp int32
	var lj, lk, W, dq, ll, hE, lm, hF, ln, lo, y, hG, hH, lp, lq, aM int32
	var aN, hI, hJ, dr, ds, hK, hL, ap, ca, cb, br, hM, bs, hN, hO, hP int32
	var hQ, hR, dt, lr, ls, X, du, lt, hS, lu, hT, lv, lw, z, hU, hV int32
	var lx, ly, aO, aP, hW, hX, dv, dw, hY, hZ, aq, cc, cd, bt, bu, h0 int32
	var h1, h2, h3, h4, h5, lz, lA, lB, lC, aQ, h6, h7, h8, lD, lE, lF int32
	var lG, ce, h9, ia, ib, ic, D, Y, Z, aa, cf, cg, ch, ci, id, cj int32
	var ck, cl, cm, cn, ie, ig, aR, aS, aT, aU, co, ih, ii, E, F, ij int32
	var G, cp, ik, il, cq, im, in, io, aV, aW, aX, ar, lH, ip, lI, lJ int32
	var lK, iq, lL, lM, lN, lO, t, ir, is, it, iu, iv, lP, lQ, lR, lS int32
	var lT, dx, iw, ix, lU, dy, iy, cr, iz, iA, iB, iC, cs, iD, iE, k int32
	var l, n, o, p, q, ct, iF, iG, ab, bv, bw, bx, by, bz, bA, cu int32
	var iH, iI, cv, iJ, iK, cw, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, cx, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, as, at int32
	var au, av, aw, ax, i8, i9, ja, dz, aY, aZ, dA, a0, a1, a2, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk int32
	bB = 0
	jl = m.G0
	b = jl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	dB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[121])))
	cy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[122])))
	jn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cy, jn)
	a = m.M
	if a3 == bB {
		goto bp
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	H = a3
br:
	jr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	js = m.G28
	if jr == js {
		goto bs
	}
	a4 = H
	ay = 0
	dJ = -2147483648
	dK = b + 24
bt:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = Fn9722(m, a4, dK, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	if ay == dL {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	dR = 1741
	if az != 0 {
		goto bu
	}
	cA = dO
	cB = dR
aq:
	bE = 0
	k = bE
	l = cA
	n = cB
	o = bE
	p = bE
	q = bE
b:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ct == 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iF {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iG
	if iG != 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	ab = b
	bv = k
	bw = l
	bx = n
	by = o
	bz = p
	bA = q
k:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cu == 0 {
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iH {
		goto p
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iI
	if iI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
p:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cv == 0 {
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iJ {
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iK
	if iK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cw == 0 {
		goto r
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iL {
		goto r
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iM
	if iM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
r:
	iN = m.G1
	Fn9710(m, iN+43318, bx, iN+2355)
	a = m.M
	dz = ab
	aY = bv
	aZ = bw
	dA = 0
	a0 = by
	a1 = bz
	a2 = bA
ar:
	if a1 == 0 {
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto s
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	if a0 == 0 {
		goto t
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jd {
		goto t
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = je
	if je != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jf {
		goto u
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jg
	if jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if aY == 0 {
		goto v
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jh {
		goto v
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ji
	if ji != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	if aZ == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		goto w
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jk
	if jk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	m.G0 = dz + 32
	return dA
e:
	i8 = m.G5
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < i9 {
		dz = as
		aY = at
		aZ = au
		dA = i8
		a0 = av
		a1 = aw
		a2 = ax
		goto ar
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = i9 + 1
	dz = as
	aY = at
	aZ = au
	dA = ja
	a0 = av
	a1 = aw
	a2 = ax
	goto ar
as:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	as = b
	at = i4
	au = i5
	av = d
	aw = e
	ax = i6
	goto e
bv:
	if aV == 0 {
		goto x
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto x
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	if aW == iQ {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iT
	if aX == iT {
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = bY
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iX
	if cx == iX {
		goto A
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iY {
		goto A
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iZ
	if iZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i0 {
		goto B
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i1
	if i1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if u == 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i2 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i3
	if i3 != 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i4 = E
	i5 = F
	i6 = G
	i7 = u
	goto as
bu:
	aA = 0
	dS = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[121])))
	ju = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[123])))
	jv = m.Env.PyDict_SetItem(m, jt, ju, az)
	a = m.M
	if jv < aA {
		k = aA
		l = aA
		n = dR
		o = aA
		p = aA
		q = aA
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto bw
	}
	dV = 0
	ft = 1744
	fu = dV
	fv = dV
bx:
	fw = ft
	fx = fu
	fy = fv
	fz = 0
by:
	fA = 0
	ab = b
	bv = fA
	bw = fA
	bx = fw
	by = fx
	bz = fy
	bA = fz
	goto k
bp:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto au
	}
	jo = m.G17
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dD, jp)
	a = m.M
	if jq != 0 {
		goto bz
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	cA = dE
	cB = 1741
	goto aq
au:
	cz = Fn9729(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if cz != 0 {
		H = cz
		goto br
	}
	cA = 0
	cB = 1741
	goto aq
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bs:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dF {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dF + 1
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dG + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	a4 = bD
	ay = bC
	dJ = 1
	dK = b + 20
	goto bt
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cp == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ik {
		goto C
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = il
	if il != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq == 0 {
		goto D
	}
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto D
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = in
	if in != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
D:
	io = m.G1
	Fn9710(m, io+43318, ij, io+2355)
	a = m.M
	Fn9711(m, bX, b+12, b+8, b+4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	ar = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if ip != 0 {
		goto bC
	}
	lI = m.Env.PyObject_Call(m, g, ar, int32(0))
	a = m.M
	t = lI
ax:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto ay
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	it = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < it {
		goto az
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iu
	if iu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	if t == iv {
		goto E
	}
	lP = m.G23
	if t == lP {
		goto aA
	}
	lQ = m.G24
	if t == lQ {
		goto aA
	}
	lR = m.G5
	if t != lR {
		goto bD
	}
aA:
	lS = m.G23
	dx = base.B2i32(t == lS)
bE:
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto aB
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	if dx < 0 {
		goto E
	}
	if dx != 0 {
		goto bv
	}
	lU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, lU, aV, aW, aX)
	a = m.M
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
E:
	iy = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bY
	if cr == 0 {
		goto F
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iz {
		goto F
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iA
	if iA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	if v == 0 {
		goto G
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iB {
		goto G
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iC
	if iC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	cs = 1756
	if u == 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iD {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	if iE != 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = E
	l = F
	n = cs
	o = d
	p = e
	q = G
	goto b
f:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co == 0 {
		goto H
	}
	ih = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ih {
		goto H
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ii
	if ii != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	E = aR
	F = aS
	ij = aT
	G = aU
	goto aw
aC:
	ie = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ie {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ig
	if ig != 0 {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	aR = cj
	aS = ck
	aT = cl
	aU = cn
	goto f
I:
	id = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if id == 0 {
		aR = cf
		aS = cg
		aT = ch
		aU = ci
		goto f
	}
	cj = cf
	ck = cg
	cl = ch
	cm = id
	cn = ci
	goto aC
bF:
	f = m.Env.PySet_New(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c8 = 0
	if f == c8 {
		cf = c8
		cg = c5
		ch = gn
		ci = c8
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gq {
		goto aD
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gs
	gt = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[121])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[124])))
	kz = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, ky, c9, kz)
	a = m.M
	if bh == gs {
		goto bG
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	w = bh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	kD = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[125])))
	if b1 == 0 {
		goto bJ
	}
	kE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[126])))
	switch b2 + -128 {
	case 0:
		goto bK
	case 1:
		db = b2
		goto J
	case 2:
		goto bL
	default:
	}
	if b2 != 8 {
		db = b2
		goto J
	}
	kF = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	j = kF
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j != 0 {
		goto bM
	}
aE:
	gH = 0
	aR = gH
	aS = gH
	aT = 1760
	aU = f
	goto f
K:
	gp = 0
	cf = gp
	cg = c6
	ch = c7
	ci = gp
	goto I
aF:
	kw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kx = m.G28
	if kw == kx {
		goto bN
	}
	S = 0
	bZ = -2147483648
	al = R
	b0 = I
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	aI = Fn9722(m, al, b0, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	if S == gi {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	gl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gl {
		goto aG
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gm
	if gm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gn = 1759
	if aI != 0 {
		goto bF
	}
	c6 = c5
	c7 = gn
	goto K
g:
	gd = 0
	k = gd
	l = aE
	n = aF
	o = d
	p = e
	q = gd
	goto b
aH:
	kf = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[127])))
	ah = m.Env.X_PyType_Lookup(m, fB, fC)
	a = m.M
	if ah == 0 {
		goto bO
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(kg)+136))
	if fD != 0 {
		goto bP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fE {
		g = ah
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fE + 1
	g = ah
aI:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	kj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[128])))
	ai = m.Env.X_PyType_Lookup(m, fH, fI)
	a = m.M
	if ai == fG {
		goto bQ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+136))
	if fK != 0 {
		goto bR
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = ai
	fM = fJ
bT:
	kl = m.G28
	if fM == kl {
		goto bU
	}
	be = aj
	aD = 0
	fR = -2147483648
	fS = I
bV:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	bf = Fn9722(m, be, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if aD == fT {
		goto N
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto N
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aJ:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	if bf == fY {
		goto O
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fZ {
		goto aK
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f0
	if f0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cW = km
bW:
	ak = *(*int32)(unsafe.Add(a, uint32(cW)))
	if ak == 0 {
		goto bX
	}
	kn = m.G5
	if ak != kn {
		goto bY
	}
bX:
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if f3 != 0 {
		cW = f3
		goto bW
	}
	cX = 0
	bY = cX
	u = cX
	v = cX
bZ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	f7 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[121])))
	cZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[129])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cZ, kq)
	a = m.M
	if bg == f6 {
		goto b0
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	R = bg
	goto aF
bw:
	I = b + 24
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cC = jw
b2:
	ac = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ac == 0 {
		goto b3
	}
	jx = m.G5
	if ac != jx {
		goto b4
	}
b3:
	dW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if dW != 0 {
		cC = dW
		goto b2
	}
	cD = 0
	ad = cD
	h = cD
	i = cD
b5:
	dZ = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[121])))
	cF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[130])))
	jA = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cF, jA)
	a = m.M
	if a6 == 0 {
		goto b6
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = d0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	r = a6
b8:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	cH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[131])))
	jF = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cH, jF)
	a = m.M
	if a7 == d2 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	J = a7
cb:
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jK = m.G28
	if jJ == jK {
		goto cc
	}
	K = 0
	ae = J
	bF = I
	bG = -2147483648
P:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = Fn9722(m, ae, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if K == ea {
		goto Q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	if L == ef {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	if ei == 0 {
		goto aN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aN
	}
	jL = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, r, L)
	a = m.M
	N = jL
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto aP
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aQ:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if h == cL {
		goto R
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto R
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if ad == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	if i == 0 {
		d = N
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		d = N
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		d = N
		goto h
	}
	fn = N
cd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = fn
h:
	bT = 0
	fo = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[121])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[132])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, d)
	a = m.M
	if bT <= j9 {
		goto ce
	}
	aE = bT
	aF = 1754
	goto g
b4:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX + 1
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dY {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dY + 1
cg:
	jy = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	h = cE
	i = jy
	goto b5
i:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH == ew {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bI == ez {
		goto U
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eA {
		goto U
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eB
	if eB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ == eC {
		goto V
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eD {
		goto V
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
V:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	jP = m.G31
	bK = 1747
	if eG == eF {
		bc = bK
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	O = *(*int32)(unsafe.Add(a, uint32(jP)))
	if af == O {
		goto W
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if eH&67108864 == 0 {
		goto ch
	}
	jR = Fn9727(m, af, O)
	a = m.M
	cP = jR
aR:
	if cP == 0 {
		bc = bK
		goto j
	}
W:
	bL = m.G1
	Fn9710(m, bL+43318, 1747, bL+2355)
	a = m.M
	Fn9711(m, a5, b, b+4, b+12)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[121])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[133])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cQ, j0)
	a = m.M
	if a8 == 0 {
		goto ci
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		A = a8
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eM + 1
	A = a8
aS:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j5 = m.G28
	if j4 == j5 {
		goto cj
	}
	ag = A
	P = 0
	bM = -2147483648
	bN = I
X:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	j6 = Fn9722(m, ag, bN, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	if P == eT {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb == 0 {
		goto Z
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if bO == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bP == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e4
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ == e4 {
		goto ac
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ad
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	if bR == e8 {
		goto ad
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ad:
	if h == 0 {
		goto ae
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if i == 0 {
		d = bb
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fd {
		d = bb
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	if fe == 0 {
		fn = bb
		goto cd
	}
	d = bb
	goto h
b6:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ck
	}
	jB = m.G17
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, d1, jC)
	a = m.M
	if jD == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	cG = Fn9729(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	if cG == 0 {
		goto i
	}
	r = cG
	goto b8
l:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto i
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
b9:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto aU
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, d5, jH)
	a = m.M
	if jI != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto l
aU:
	cI = Fn9729(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI == 0 {
		goto l
	}
	J = cI
	goto cb
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cc:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6 + 1
cm:
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7 + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	cJ = 1
	cK = b + 20
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = aB
	ae = aC
	bF = cK
	bG = cJ
	goto P
aN:
	if eh == 0 {
		goto co
	}
	jM = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if jM != 0 {
		jN = Fn9816(m, r, L)
		a = m.M
		N = jN
		goto aO
	}
co:
	jO = Fn9817(m, r, L)
	a = m.M
	N = jO
	goto aO
j:
	ff = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ad
	if bS == 0 {
		goto af
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if h == 0 {
		goto ag
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fk = 0
	if i == fk {
		goto ah
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	cT = 0
	k = cT
	l = fk
	n = bc
	o = cT
	p = e
	q = cT
	goto b
ch:
	jS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+84))
	if -1 < jT {
		goto m
	}
	if -1 < eH {
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jU&1073741824 == 0 {
		goto m
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if jV&64 == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if cM == 0 {
		goto cp
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if eI < 1 {
		bc = bK
		goto j
	}
	cN = cM + 16
	eJ = eI
cq:
	jW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if jW == O {
		goto W
	}
	eK = eJ + -1
	if eK == 0 {
		bc = bK
		goto j
	}
	cN = cN + 4
	eJ = eK
	goto cq
m:
	jY = m.Env.PyErr_GivenExceptionMatches(m, af, O)
	a = m.M
	cP = jY
	goto aR
cp:
	cO = af
cr:
	if cO == 0 {
		goto cs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if eL != O {
		cO = eL
		goto cr
	}
	goto W
cs:
	jX = m.G20
	cP = base.B2i32(O == jX)
	goto aR
Z:
	bc = 1752
	goto j
ci:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	j1 = m.G17
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, eN, j2)
	a = m.M
	if j3 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn9729(m, cQ)
	a = m.M
	if eO == 0 {
		goto Z
	}
	A = eO
	goto aS
cj:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eP + 1
cu:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ + 1
cv:
	cR = 1
	cS = b + 20
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ag = a9
	P = ba
	bM = cR
	bN = cS
	goto X
ce:
	fp = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[121])))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[123])))
	kb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cU, kb)
	a = m.M
	if bd == 0 {
		goto cw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fq {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fq + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	Q = bd
	goto aH
cw:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto aV
	}
	kc = m.G17
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fr, kd)
	a = m.M
	if ke != 0 {
		goto cy
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs
	fw = 1756
	fx = d
	fy = e
	fz = fs
	goto by
aV:
	cV = Fn9729(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	if cV != 0 {
		Q = cV
		goto aH
	}
	ft = 1756
	fu = d
	fv = e
	goto bx
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
bP:
	fF = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, ah, Q, fB)
	a = m.M
	if fF != 0 {
		g = fF
		goto aI
	}
	aE = bT
	aF = 1756
	goto g
bO:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, fC)
	a = m.M
	aE = bT
	aF = 1756
	goto g
O:
	c1 = 0
	c2 = 1756
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		aE = c1
		aF = c2
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		aE = c1
		aF = c2
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = c1
	aF = c2
	goto g
bQ:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto O
bR:
	bU = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, ai, Q, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	if bU == 0 {
		goto O
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aj = bU
	fM = kk
	goto bT
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fN {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fN + 1
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fO + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	fP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fP {
		goto aW
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fQ
	if fQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	be = bW
	aD = bV
	fR = 1
	fS = b + 20
	goto bV
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4 + 1
cB:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cC:
	ko = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bY = ak
	u = ko
	v = cY
	goto bZ
b0:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aX
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, f9, ks)
	a = m.M
	if kt != 0 {
		goto cD
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	c6 = ga
	c7 = 1759
	goto K
aX:
	c0 = Fn9729(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	if c0 != 0 {
		R = c0
		goto aF
	}
	c6 = 0
	c7 = 1759
	goto K
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bN:
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge + 1
cE:
	gf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	c3 = 1
	c4 = b + 20
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = aG
	bZ = c3
	al = aH
	b0 = c4
	goto L
c:
	cf = Y
	cg = Z
	ch = aa
	ci = f
	goto I
bG:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto aY
	}
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, gv, kB)
	a = m.M
	if kC != 0 {
		goto cG
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = gw
cH:
	Y = 0
	Z = gx
	aa = 1760
	goto c
aY:
	da = Fn9729(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	if da != 0 {
		w = da
		goto bI
	}
	gx = 0
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
bM:
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	bi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if bi != 0 {
		goto cI
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	E = dd
	F = dd
	ij = 1761
	G = f
	goto aw
bK:
	kW = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, f, b+16, 1)
	a = m.M
	j = kW
	goto d
ai:
	gD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gE = b + 24
	dc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[135])))
	if dc != kR {
		goto cJ
	}
	gF = 24
cK:
	gG = *(*int32)(unsafe.Add(a, uint32(b4+gF)))
	if gG == 0 {
		goto a1
	}
	kU = m.T0[gG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b4, gE, -2147483646, 0)
	a = m.M
	j = kU
	goto d
J:
	if db&1 == 0 {
		goto ai
	}
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am == 0 {
		goto aE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gy + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = w
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[125])))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[126]))))
	if kO&2 == 0 {
		goto cM
	}
	kP = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, f, am, 0)
	a = m.M
	b3 = kP
cN:
	gB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gB {
		j = b3
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gC
	if gC != 0 {
		j = b3
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	j = b3
	goto d
bJ:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[134])))
	if kI != 0 {
		goto ai
	}
	kJ = Fn9976(m)
	a = m.M
	if kJ < 0 {
		goto aE
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[125])))
	if kL == 0 {
		goto ai
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[126])))
	db = kN
	goto J
bL:
	kG = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+16, 1, 0)
	a = m.M
	j = kG
	goto d
cM:
	kQ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	b3 = kQ
	goto cN
a1:
	kV = m.Env.PyObject_VectorcallDict(m, b4, gE, int32(-2147483646), int32(0))
	a = m.M
	j = kV
	goto d
cJ:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+85)))
	if kS&8 == 0 {
		goto a1
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	gF = kT
	goto cK
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	de = m.Env.PyIter_Next(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	if de != 0 {
		goto cO
	}
	gM = 0
	B = gM
	C = gM
	b7 = bi
cP:
	la = Fn9845(m)
	a = m.M
	if la == 0 {
		goto cQ
	}
	Y = B
	Z = C
	aa = 1761
	goto c
cO:
	gN = 0
	df = gN
	dg = gN
	dh = de
	bj = df
	s = dg
	c = dh
cR:
	if bj == 0 {
		goto aj
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto aj
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if c != d {
		goto cS
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[121])))
	di = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[131])))
	kY = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kX, di, kY)
	a = m.M
	if bk == gQ {
		goto cT
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gS + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	T = bk
cV:
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k5 = m.G28
	if k4 == k5 {
		goto cW
	}
	g4 = -2147483648
	bm = T
	aJ = 0
	g5 = I
cX:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	an = Fn9722(m, bm, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if aJ == g6 {
		goto ak
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g7 {
		goto ak
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g8
	if g8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a2:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hb
	if an == hb {
		goto a3
	}
	if s == 0 {
		goto al
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto al
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k6 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if U == 0 {
		goto cZ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hf + 1
c0:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[137])))
	bn = m.Env.PyObject_VectorcallMethod(m, k8, b+20, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hg {
		goto a4
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hh
	if hh != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bn != 0 {
		goto c1
	}
cZ:
	Y = c
	Z = an
	aa = 1767
	goto c
a3:
	Y = c
	Z = s
	aa = 1766
	goto c
c2:
	Y = c
	Z = an
	aa = 1768
	goto c
n:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dk = m.Env.PyIter_Next(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if dk == 0 {
		B = c
		C = bo
		b7 = hn
		goto cP
	}
	df = c
	dg = bo
	dh = dk
	bj = df
	s = dg
	c = dh
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gU + 1
c3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gV
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, k3, b+20, int32(-2147483647), gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto a6
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bl != 0 {
		goto c4
	}
	Y = c
	Z = s
	aa = 1771
	goto c
cT:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a7
	}
	kZ = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, gT, k0)
	a = m.M
	if k1 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Y = c
	Z = s
	aa = 1766
	goto c
a7:
	dj = Fn9729(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		T = dj
		goto cV
	}
	goto a3
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c4:
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		bo = s
		goto n
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		bo = s
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	bo = s
	goto n
cW:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = g0 + 1
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	g2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g2 {
		goto a8
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g3
	if g3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a8:
	g4 = 1
	bm = b6
	aJ = b5
	g5 = b + 20
	goto cX
c1:
	hk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hk {
		goto a9
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl
	if hl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a9:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	k9 = m.Env.PyDict_SetItem(m, e, an, c)
	a = m.M
	if k9 < hm {
		goto c2
	}
	bo = an
	goto n
cQ:
	ho = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ba:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[138])))
	V = Fn9714(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	dm = 1773
	if V == dl {
		D = dm
		goto a
	}
	ld = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[139])))
	le = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if hr == 0 {
		goto c8
	}
	lf = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, V, hq)
	a = m.M
	x = lf
c9:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		D = dm
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	li = m.G28
	if lh == li {
		goto da
	}
	ao = x
	b8 = -2147483648
	b9 = I
	bp = 0
am:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = Fn9722(m, ao, b9, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	Fn9694(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hz {
		goto bc
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hA
	if hA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bc:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hB
	if bq == hB {
		D = dm
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hC {
		goto bd
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hD
	if hD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bd:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[130])))
	W = Fn9714(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	dq = 1774
	if W == dp {
		D = dq
		goto a
	}
	ll = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[139])))
	lm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if hF == 0 {
		goto db
	}
	ln = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, W, hE)
	a = m.M
	y = ln
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		D = dq
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto be
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lq = m.G28
	if lp == lq {
		goto dd
	}
	ap = y
	ca = -2147483648
	cb = I
	br = 0
an:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = Fn9722(m, ap, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	Fn9694(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	if bs == hP {
		D = dq
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hQ {
		goto bg
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hR
	if hR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bg:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[130])))
	X = Fn9714(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	du = 1775
	if X == dt {
		D = du
		goto a
	}
	lt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[140])))
	lu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if hT == 0 {
		goto de
	}
	lv = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, X, hS)
	a = m.M
	z = lv
df:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if z == 0 {
		D = du
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto bh
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ly = m.G28
	if lx == ly {
		goto dg
	}
	aq = z
	cc = -2147483647
	cd = I
	bt = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bu = Fn9722(m, aq, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	Fn9694(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h0 {
		goto bi
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h1
	if h1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h2
	if bu == h2 {
		D = du
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bj:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h5
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[141])))
	if lA == h5 {
		goto bk
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[130])))
	aQ = Fn9714(m, lC)
	a = m.M
	if aQ == 0 {
		goto bl
	}
	h6 = m.Env.PyObject_Size(m, aQ)
	a = m.M
	if h6 != -1 {
		goto dh
	}
	cj = B
	ck = C
	cl = 1776
	cm = aQ
	cn = f
	goto aC
a:
	Y = B
	Z = C
	aa = D
	goto c
c8:
	lg = m.Env.PyObject_GetAttr(m, V, hq)
	a = m.M
	x = lg
	goto c9
da:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hu + 1
di:
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hv + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	dn = 1
	do = b + 20
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hw {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hx
	if hx != 0 {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = aL
	b8 = dn
	b9 = do
	bp = aK
	goto am
db:
	lo = m.Env.PyObject_GetAttr(m, W, hE)
	a = m.M
	y = lo
	goto dc
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hI {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hI + 1
dk:
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	dr = 1
	ds = b + 20
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ap = aN
	ca = dr
	cb = ds
	br = aM
	goto an
de:
	lw = m.Env.PyObject_GetAttr(m, X, hS)
	a = m.M
	z = lw
	goto df
dg:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hW + 1
dm:
	hX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	dv = 2
	dw = b + 20
	hY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hY {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hZ
	if hZ != 0 {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aq = aP
	cc = dv
	cd = dw
	bt = aO
	goto ao
bl:
	aR = B
	aS = C
	aT = 1776
	aU = f
	goto f
bk:
	Fn9694(m, v)
	a = m.M
	Fn9694(m, bY)
	a = m.M
	Fn9694(m, u)
	a = m.M
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[142])))
	ce = Fn9723(m, g, lG, 0)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h9 {
		goto bm
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ia
	if ia != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bm:
	if ce != 0 {
		goto do
	}
	k = B
	l = C
	n = 1756
	o = d
	p = e
	q = f
	goto b
dh:
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		goto bn
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if h6 == 1 {
		goto bk
	}
	lD = m.G44
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	Fn9836(m, lE, 0)
	a = m.M
	goto bl
do:
	ib = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ib {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic
	if ic != 0 {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	i4 = B
	i5 = C
	i6 = f
	i7 = ce
	goto as
bC:
	lJ = m.G1
	lK = m.Env.Py_EnterRecursiveCall(m, lJ+10679)
	a = m.M
	if lK != 0 {
		goto bo
	}
	iq = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, g, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iq != 0 {
		t = iq
		goto ax
	}
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL != 0 {
		goto bo
	}
	lM = m.G1
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+42561)
	a = m.M
bo:
	t = 0
	goto ax
bD:
	lT = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	dx = lT
	goto bE
}
