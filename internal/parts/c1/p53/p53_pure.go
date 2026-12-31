//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p52"
	"unsafe"
)

func Fn1260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, d, e, l, n, o, p, q, r, s, t, f, g int32
	var u int32
	var v, w, h, i int64
	var x float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G27
	if c != j {
		r = m.G25
		if c != r {
			t = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
			a = m.M
			return t
		}
		x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		s = m.Env.PyFloat_FromDouble(m, base.F64_add(x, float64(-12)))
		a = m.M
		return s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				g = 0 - f
			} else {
				g = f
			}
			u = m.Env.PyLong_FromLong(m, g+-12)
			a = m.M
			return u
		}
		if e != 2 {
			n = m.G27
			o = *(*int32)(unsafe.Add(a, uint32(n)+48))
			p = *(*int32)(unsafe.Add(a, uint32(o)+4))
			q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return q
		}
		v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		h = v<<30 | w
		if d != 0 {
			i = 0 - h
		} else {
			i = h
		}
		l = m.Env.PyLong_FromLongLong(m, i+-12)
		a = m.M
		return l
	}
	k = m.Env.PyLong_FromLong(m, int32(-12))
	a = m.M
	return k
}
func Fn3046(m *base.Module, l0 int32) int32 {
	a := m.M
	var fW, d, fX, bU, fY, fZ, f0, bV, bW, aS, a8, bX, bY, bZ, b0, b1 int32
	var b2, a9, f1, f2, f3, f4, ba, b3, bb, b4, f5, b5, bc, f6, b6, f7 int32
	var b7, b8, b9, ca, cb, cc, cd, bd, k, ar, ce, cf, be, f8, f9, W int32
	var aT, F, ga, gb, cg, ch, gc, ci, cj, bf, as, gd, ge, bg, aU, bh int32
	var bi, aV, aW, bj, bk, aX, bl, gf, gg, ck, cl, aY, gh, aZ, cm, cn int32
	var gi, co, cp, bm, a0, cq, gj, cr, cs, bn, bo, ct, cu, cv, cw, cx int32
	var bp, bq, gk, gl, gm, cy, q, gn, cz, gp, cA, at, gq, cB, gr, cC int32
	var gs, cD, gt, cE, gu, gv, cF, au, cG, cH, cI, cJ, gw, gx, cK, gy int32
	var gz, br, gA, cL, gB, gC, gD, bs, gE, gF, gG, gH, bt, gI, gJ, cM int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, n, gS, h, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, X, cN, cO, g6, g7, g8, cP, cQ int32
	var bu, g9, ha, Y, cR, hb, hc, hd, cS, cT, bv, he, hf, Z, cU, hg int32
	var hh, hi, cV, cW, bw, hj, hk, aa, cX, hl, hm, hn, cY, cZ, bx, ho int32
	var hp, ab, c0, hq, hr, hs, c1, c2, a1, ht, hu, ac, c3, hv, hw, hx int32
	var c4, c5, c6, hy, hz, G, c7, hA, c8, ad, hB, hC, hD, c9, da, db int32
	var dc, dd, hE, hF, H, de, hG, hH, ae, df, hI, hJ, hK, dg, dh, di int32
	var dj, dk, hL, hM, I, dl, hN, dm, af, hO, hP, hQ, dn, do, dp, dq int32
	var a2, hR, hS, hT, hU, l, by, dr, ds, ag, dt, ah, hV, hW, hX, du int32
	var dv, ai, hY, hZ, h0, dw, dx, aj, h1, h2, h3, dy, dz, dA, dB, bz int32
	var h4, h5, h6, h7, bA, h8, h9, ia, ib, bB, ic, id, ie, ig, bC, ih int32
	var ii, ij, ik, bD, il, im, in, io, ip, iq, r, ir, dC, is, dD, it int32
	var iu, ak, dE, dF, iv, iw, al, dG, dH, dI, dJ, ix, iy, iz, dK, dL int32
	var iA, iB, s, iC, dM, iD, dN, iE, iF, am, dO, dP, iG, iH, an, dQ int32
	var dR, dS, dT, iI, iJ, iK, dU, dV, av, iL, iM, iN, iO, J, iP, dW int32
	var dX, iQ, iR, iS, dY, dZ, aw, iT, iU, iV, iW, K, iX, d0, d1, iY int32
	var iZ, i0, d2, d3, ax, i1, i2, i3, i4, t, i5, i6, bE, d4, d5, d6 int32
	var i7, i8, i9, d7, d8, ay, ja, jb, jc, jd, L, je, d9, ea, jf, jg int32
	var jh, eb, ec, az, ji, jj, jk, jl, N, jm, ed, ee, jn, jo, jp, ef int32
	var eg, eh, jq, jr, js, jt, o, bF, ei, ju, jv, jw, jx, aA, jy, jz int32
	var jA, jB, u, jC, aB, ej, jD, jE, jF, ek, el, aC, jG, jH, jI, jJ int32
	var O, jK, em, jL, jM, jN, en, eo, aD, jO, jP, jQ, jR, P, jS, ep int32
	var jT, jU, jV, eq, er, aE, jW, jX, jY, jZ, Q, j0, es, j1, j2, j3 int32
	var et, eu, aF, j4, j5, j6, j7, R, j8, ev, j9, ka, kb, ew, ex, aG int32
	var kc, kd, ke, kf, v, kg, kh, bG, ey, ez, ki, kj, kk, eA, eB, aH int32
	var kl, km, kn, ko, w, kp, kq, bH, eC, eD, kr, ks, kt, eE, eF, aI int32
	var ku, kv, kw, kx, x, ky, kz, bI, eG, eH, kA, kB, kC, eI, eJ, aJ int32
	var kD, kE, kF, kG, S, kH, eK, kI, kJ, kK, eL, eM, p, eN, kL, kM int32
	var kN, kO, aK, kP, kQ, kR, kS, y, kT, aL, eO, eP, kU, kV, kW, eQ int32
	var eR, aM, kX, kY, kZ, k0, T, k1, eS, eT, k2, k3, k4, eU, eV, aN int32
	var k5, k6, k7, k8, U, k9, eW, eX, la, lb, lc, eY, eZ, aO, ld, le int32
	var lf, lg, z, lh, li, bJ, e0, e1, e2, lj, lk, ll, e3, e4, lm, ln int32
	var A, lo, e5, lp, e6, lq, lr, B, e7, e8, e9, ls, lt, C, lu, fa int32
	var lv, fb, lw, lx, ao, fc, fd, ly, lz, ap, fe, ff, fg, fh, fi, fj int32
	var lA, lB, lC, fk, fl, aP, lD, lE, lF, lG, V, lH, fm, fn, lI, lJ int32
	var lK, fo, fp, aQ, lL, lM, lN, lO, D, lP, lQ, bK, fq, fr, fs, lR int32
	var lS, lT, ft, fu, aR, lU, lV, lW, lX, E, lY, lZ, bL, fv, fw, fx int32
	var l1, l2, l3, fy, fz, aq, fA, fB, l4, l5, l6, fC, fD, i, j, fE int32
	var fF, a3, f, e, g, fG, fH, bM, bN, bO, bP, a4, fI, fJ, a5, a6 int32
	var fK, fL, fM, l7, l8, l9, bQ, bR, fN, fO, fP, fQ, b, c, ma, fR int32
	var mb, mc, bS, fS, a7, md, fT, fU, me, mf, mg, mh, mi, mj, fV, bT int32
	var mk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f5, iP, iX, i5, je, jm, jC, jK, jS, j0, j8, kg, kp, ky, kH, kT
	_, _, _, _, _, _ = k1, k9, lh, lH, lP, lY
	fW = m.G0
	d = fW - 256
	m.G0 = d
	fX = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[0])))
	if bU == 0 {
		goto as
	}
	if bU != l0 {
		goto at
	}
	bT = 0
j:
	m.G0 = d + 256
	return bT
as:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
au:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1]))) = aS
	a8 = 0
	if aS != 0 {
		goto av
	}
	b = a8
	c = 1
a:
	ma = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[0])))
	if fR == 0 {
		goto aw
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	if b^1|base.B2i32(mc == 0) != 0 {
		a7 = fR
		goto ax
	}
	bS = m.G1
	Fn3061(m, bS+22165, c, bS+1860)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	if fS == 0 {
		goto e
	}
	a7 = fS
ax:
	md = m.G1
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[0]))) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fT {
		goto e
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fU
	if fU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
e:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[0])))
	if mj != 0 {
		goto ay
	}
	fV = -1
az:
	bT = fV
	goto j
at:
	fY = m.G1
	fZ = m.G6
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+102661)
	a = m.M
	bT = -1
	goto j
av:
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
aA:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2]))) = bZ
	if bZ == 0 {
		b = a8
		c = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3]))) = b1
	if b1 == 0 {
		b = a8
		c = 1
		goto a
	}
	b2 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	f3 = m.Env.PyObject_SetAttrString(m, f1, a9+88690, f2)
	a = m.M
	if !(b2 <= f3) {
		b = b2
		c = 1
		goto a
	}
	f4 = m.G7
	ba = *(*int32)(unsafe.Add(a, uint32(f4)))
	if ba&-65536 == 51314688 {
		goto aB
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ba) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ba)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb + 22170
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bb + 58180
	b4 = d + 48
	f5 = m.Env.PyOS_snprintf(m, b4, int32(200), bb+79676, d+b3)
	a = m.M
	b5 = 1
	bc = 0
	f6 = m.Env.PyErr_WarnEx(m, bc, b4, b5)
	a = m.M
	if f6 < bc {
		b = bc
		c = b5
		goto a
	}
aB:
	b6 = 0
	f7 = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[4]))) = b7
	if b7 == 0 {
		b = b6
		c = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+107542, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[5]))) = ca
	if ca == 0 {
		b = b8
		c = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+107542, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[6]))) = cd
	if cd == 0 {
		b = cb
		c = 1
		goto a
	}
	bd = 0
	k = m.Env.PyBytes_FromStringAndSize(m, bd, int32(4058))
	a = m.M
	if k == bd {
		b = bd
		c = 1
		goto a
	}
	ar = k + 16
	ce = 0
	cf = ce
	be = ce
aC:
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+266496+be))))
	W = cf
	aT = f9 | 65280
	F = be + 1
aD:
	if aT&1 == 0 {
		goto aE
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+266496+F))))
	*(*uint8)(unsafe.Add(a, uint32(ar+W))) = uint8(gb)
	cg = 1
	aV = W + cg
	aW = F + cg
aF:
	if 4058 <= uint32(aV) {
		goto aG
	}
	if aT&512 == 0 {
		cf = aV
		be = aW
		goto aC
	}
	W = aV
	aT = int32(uint32(aT) >> 1)
	F = aW
	goto aD
aG:
	if aW != 3308 {
		goto aH
	}
	bj = 0
	bk = bj
	aX = bj
	bl = bj
aI:
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+265440+aX))))
	ck = gg & 63
	cl = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bk, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aY
	if aY == cl {
		aZ = aY
		goto k
	}
	if uint32(bl) < 42 {
		aZ = aY
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = gh
k:
	if aZ != 0 {
		goto aJ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	b = 0
	c = 1
	goto a
aE:
	ch = F + 2
	gc = m.G1
	ci = gc + 266496 + F
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bf = cj & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aK
	}
	bg = ch
	aU = as
	bh = bf
m:
	bi = aU + 3
	if bi == 0 {
		goto aL
	}
	base.MemoryCopy(m, ar+W, ar+(W-(bh+aU))+-3, bi)
aL:
	aV = bi + W
	aW = bg
	goto aF
aK:
	if !(base.I32_extend8_s(as) < 0) {
		bg = ch
		aU = as & 31
		bh = as<<2&384 + bf
		goto m
	}
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+266496+F+2))))
	bg = F + 3
	aU = ge
	bh = as<<7&16256 + bf
	goto m
n:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = fP
	c = fQ
	goto a
aH:
	l7 = m.G1
	l8 = m.G6
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+78180)
	a = m.M
	bQ = 0
	bR = 1
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fN {
		b = bQ
		c = bR
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fO
	if fO != 0 {
		b = bQ
		c = bR
		goto a
	}
	fP = bQ
	fQ = bR
	goto n
aM:
	bm = co
	a0 = -96
aN:
	cq = m.G1
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cq+266400+a0+96))))
	cr = gj & 511
	cs = m.Env.PyBytes_FromStringAndSize(m, ar+bm, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+933876+a0+1324))) = cs
	if cs != 0 {
		goto aO
	}
	bn = 0
	bo = 1
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		b = bn
		c = bo
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu == 0 {
		fP = bn
		fQ = bo
		goto n
	}
	b = bn
	c = bo
	goto a
aJ:
	gi = m.G1
	*(*int32)(unsafe.Add(a, uint32(gi+933876+aX+280))) = aZ
	co = bk + ck
	cp = bl + 1
	if cp != 237 {
		bk = co
		aX = aX + 4
		bl = cp
		goto aI
	}
	goto aM
aP:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	bp = 280
aQ:
	bq = 1
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk+933876+bp)))
	gm = m.Env.PyObject_Hash(m, gl)
	a = m.M
	if gm == -1 {
		goto aR
	}
	cy = bp + 4
	if cy != 1324 {
		bp = cy
		goto aQ
	}
	q = 0
	gn = m.G1
	cz = m.Env.PyLong_FromLong(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[7]))) = cz
	if cz == q {
		b = q
		c = bq
		goto a
	}
	gp = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[8]))) = cA
	if cA == 0 {
		b = q
		c = bq
		goto a
	}
	at = 1
	gq = m.G1
	cB = m.Env.PyLong_FromLong(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[9]))) = cB
	if cB == 0 {
		b = q
		c = at
		goto a
	}
	gr = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[10]))) = cC
	if cC == 0 {
		b = q
		c = at
		goto a
	}
	gs = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[11]))) = cD
	if cD == 0 {
		b = q
		c = at
		goto a
	}
	gt = m.G1
	cE = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[12]))) = cE
	if cE == 0 {
		b = q
		c = at
		goto a
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto c
	}
	gv = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	cF = 1
	au = m.Env.PyTuple_Pack(m, cF, d)
	a = m.M
	if au == 0 {
		goto aS
	}
	cG = m.G1
	cH = Fn3047(m, 0, cG+748080, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[13]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cI {
		cK = cH
		goto aT
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cJ
	if cJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[13])))
	cK = gx
aT:
	if cK != 0 {
		goto aV
	}
aS:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy != 0 {
		a3 = cF
		goto f
	}
aV:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto c
	}
	br = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[13])))
	cL = Fn3047(m, gA, br+748168, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14]))) = cL
	if cL != 0 {
		goto aW
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto c
	}
aW:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[15])))
	if gD == 0 {
		goto aX
	}
	bs = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0])))
	gF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16])))
	gG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[17])))
	gH = m.Env.PyObject_SetAttr(m, gE, gF, gG)
	a = m.M
	if gH < 0 {
		goto c
	}
aX:
	bt = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bt == 0 {
		goto c
	}
	gI = m.G1
	gJ = m.Env.PyDict_GetItemString(m, bt, gI+22170)
	a = m.M
	if gJ != 0 {
		goto aY
	}
	cM = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[0])))
	gL = m.Env.PyDict_SetItemString(m, bt, cM+22170, gK)
	a = m.M
	if gL < 0 {
		goto c
	}
aY:
	gM = Fn3048(m)
	a = m.M
	if gM < 0 {
		goto c
	}
	gN = Fn3049(m)
	a = m.M
	if gN < 0 {
		goto c
	}
	gO = Fn3050(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn3051(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn3052(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn3053(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	n = 1
	gS = Fn3054(m)
	a = m.M
	if 0 <= gS {
		goto aZ
	}
	b = n
	c = 1
	goto a
aO:
	cv = a0 + 4
	if cv != 0 {
		bm = bm + cr
		a0 = cv
		goto aN
	}
	goto aP
c:
	fM = 1
	b = fM
	c = fM
	goto a
p:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		b = n
		c = a5
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		b = n
		c = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	b = n
	c = a5
	goto a
q:
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		goto r
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if bP == 0 {
		b = n
		c = bO
		goto a
	}
	a5 = bO
	a6 = bP
	goto p
g:
	bO = bM
	bP = 0
	a4 = bN
	goto q
b:
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if g == 0 {
		b = n
		c = f
		goto a
	}
	bM = f
	bN = g
	goto g
t:
	b = 1
	c = 43
	goto a
f:
	b = 1
	c = a3
	goto a
d:
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		a3 = i
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		a3 = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a3 = i
	goto f
u:
	b = 1
	c = 44
	goto a
v:
	b = 1
	c = 395
	goto a
aR:
	b = 0
	c = bq
	goto a
aZ:
	h = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gW
	mk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mk
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g5
	X = Fn3055(m, d+48, 15)
	a = m.M
	if X == 0 {
		b = n
		c = 7
		goto a
	}
	cN = 0
	cO = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, X)
	a = m.M
	if !(cN <= g8) {
		f = 7
		e = X
		g = cN
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	bu = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[33])))
	Y = Fn3056(m, ha, bu, bu)
	a = m.M
	if Y == 0 {
		b = n
		c = 25
		goto a
	}
	cR = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	hc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[33])))
	hd = m.Env.PyDict_SetItem(m, hb, hc, Y)
	a = m.M
	if !(0 <= hd) {
		f = 25
		e = Y
		g = bu
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	bv = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[34])))
	Z = Fn3056(m, hf, bv, bv)
	a = m.M
	if Z == 0 {
		b = n
		c = 26
		goto a
	}
	cU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	hh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, Z)
	a = m.M
	if !(0 <= hi) {
		f = 26
		e = Z
		g = bv
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	bw = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[35])))
	aa = Fn3056(m, hk, bw, bw)
	a = m.M
	if aa == 0 {
		b = n
		c = 27
		goto a
	}
	cX = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	hn = m.Env.PyDict_SetItem(m, hl, hm, aa)
	a = m.M
	if !(0 <= hn) {
		f = 27
		e = aa
		g = bw
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	bx = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[36])))
	ab = Fn3056(m, hp, bx, bx)
	a = m.M
	if ab == 0 {
		b = n
		c = 28
		goto a
	}
	c0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	hr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, ab)
	a = m.M
	if !(0 <= hs) {
		f = 28
		e = ab
		g = bx
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	a1 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[37])))
	ac = Fn3056(m, hu, a1, a1)
	a = m.M
	if ac == 0 {
		b = n
		c = 29
		goto a
	}
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[38])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, ac)
	a = m.M
	if !(0 <= hx) {
		f = 29
		e = ac
		g = a1
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	c6 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[40])))
	G = Fn3056(m, hz, d+48, 1)
	a = m.M
	if G == 0 {
		b = 1
		c = 31
		goto a
	}
	c7 = 31
	hA = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[39])))
	ad = Fn3057(m, G, c8)
	a = m.M
	if ad == 0 {
		f = c7
		e = G
		g = a1
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[1])))
	hD = m.Env.PyDict_SetItem(m, hC, c8, ad)
	a = m.M
	if !(0 <= hD) {
		f = c7
		e = G
		g = ad
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dd = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	H = Fn3056(m, hF, d+48, 1)
	a = m.M
	if H == 0 {
		b = 1
		c = 32
		goto a
	}
	de = 32
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[41])))
	ae = Fn3057(m, H, hH)
	a = m.M
	if ae == 0 {
		f = de
		e = H
		g = 0
		goto b
	}
	df = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	hJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[42])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, ae)
	a = m.M
	if hK < 0 {
		f = de
		e = H
		g = ae
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	dk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	I = Fn3056(m, hM, d+48, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 33
		goto a
	}
	dl = 33
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[26])))
	af = Fn3057(m, I, dm)
	a = m.M
	if af == 0 {
		f = dl
		e = I
		g = 0
		goto b
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	hQ = m.Env.PyDict_SetItem(m, hP, dm, af)
	a = m.M
	if hQ < 0 {
		f = dl
		e = I
		g = af
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto H
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a2 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	l = Fn3056(m, hU, d+48, 3)
	a = m.M
	if l == 0 {
		b = 1
		c = 35
		goto a
	}
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
	ag = 35
	dt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	ah = Fn3057(m, l, dt)
	a = m.M
	if ah == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[1])))
	hX = m.Env.PyDict_SetItem(m, hW, dt, ah)
	a = m.M
	if hX < 0 {
		f = ag
		e = l
		g = ah
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	ai = Fn3057(m, l, ds)
	a = m.M
	if ai == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	h0 = m.Env.PyDict_SetItem(m, hZ, ds, ai)
	a = m.M
	if h0 < 0 {
		f = ag
		e = l
		g = ai
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn3057(m, l, dr)
	a = m.M
	if aj == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	h3 = m.Env.PyDict_SetItem(m, h2, dr, aj)
	a = m.M
	if h3 < 0 {
		f = ag
		e = l
		g = aj
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bz = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[44])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	h7 = m.Env.PyDict_SetItem(m, h4, h5, h6)
	a = m.M
	if !(0 <= h7) {
		b = 1
		c = 37
		goto a
	}
	bA = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	ia = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	ib = m.Env.PyDict_SetItem(m, h8, h9, ia)
	a = m.M
	if !(0 <= ib) {
		b = 1
		c = 38
		goto a
	}
	bB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	id = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	ie = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		b = 1
		c = 39
		goto a
	}
	bC = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	ii = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	ij = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[50])))
	ik = m.Env.PyDict_SetItem(m, ih, ii, ij)
	a = m.M
	if !(0 <= ik) {
		b = 1
		c = 40
		goto a
	}
	bD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	im = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	in = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[52])))
	io = m.Env.PyDict_SetItem(m, il, im, in)
	a = m.M
	if !(0 <= io) {
		b = 1
		c = 41
		goto a
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[34])))
	r = Fn3058(m, iq)
	a = m.M
	if r == 0 {
		goto t
	}
	ir = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[53])))
	is = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dD == 0 {
		goto a0
	}
	it = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, r, dC)
	a = m.M
	ak = it
a1:
	if ak != 0 {
		goto a2
	}
	i = 43
	j = r
	goto d
a0:
	iu = m.Env.PyObject_GetAttr(m, r, dC)
	a = m.M
	ak = iu
	goto a1
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iw
	al = Fn3059(m, ak, d+52, -2147483647)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto N
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	if al == 0 {
		goto t
	}
	dI = 0
	dJ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	iy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, al)
	a = m.M
	if !(dI <= iz) {
		f = 43
		e = al
		g = dI
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dK {
		goto O
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[34])))
	s = Fn3058(m, iB)
	a = m.M
	if s == 0 {
		goto u
	}
	iC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[53])))
	iD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dN == 0 {
		goto a3
	}
	iE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, s, dM)
	a = m.M
	am = iE
a4:
	if am != 0 {
		goto a5
	}
	bM = 44
	bN = s
	goto g
a3:
	iF = m.Env.PyObject_GetAttr(m, s, dM)
	a = m.M
	am = iF
	goto a4
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iH
	an = Fn3059(m, am, d+52, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if an == 0 {
		goto u
	}
	dS = 0
	dT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[57])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, an)
	a = m.M
	if !(dS <= iK) {
		f = 44
		e = an
		g = dS
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	av = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	iM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	iN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	iO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[60])))
	J = Fn3060(m, av+747744, iL, iM, iN, iO)
	a = m.M
	if J == 0 {
		b = 1
		c = 47
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dW = 0
	dX = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	iR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[58])))
	iS = m.Env.PyDict_SetItem(m, iQ, iR, J)
	a = m.M
	if !(dW <= iS) {
		f = 47
		e = J
		g = dW
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	aw = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	iU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	iV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[62])))
	K = Fn3060(m, aw+747760, iT, iU, iV, iW)
	a = m.M
	if K == 0 {
		b = 1
		c = 60
		goto a
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	d0 = 0
	d1 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[61])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, K)
	a = m.M
	if !(d0 <= i0) {
		f = 60
		e = K
		g = d0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	ax = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	t = Fn3060(m, ax+747776, i1, i2, i3, i4)
	a = m.M
	if t == 0 {
		b = 1
		c = 72
		goto a
	}
	i5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bE
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
a6:
	d5 = 0
	d6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[22])))
	i9 = m.Env.PyDict_SetItem(m, i7, i8, t)
	a = m.M
	if !(d5 <= i9) {
		f = 72
		e = t
		g = d5
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	ay = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	L = Fn3060(m, ay+747792, ja, jb, jc, jd)
	a = m.M
	if L == 0 {
		b = 1
		c = 107
		goto a
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	d9 = 0
	ea = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	jg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[65])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, L)
	a = m.M
	if !(d9 <= jh) {
		f = 107
		e = L
		g = d9
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	az = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[67])))
	jj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[59])))
	jk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	jl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[68])))
	N = Fn3060(m, az+747808, ji, jj, jk, jl)
	a = m.M
	if N == 0 {
		b = 1
		c = 122
		goto a
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	ed = 0
	ee = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	jo = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[67])))
	jp = m.Env.PyDict_SetItem(m, jn, jo, N)
	a = m.M
	if !(ed <= jp) {
		f = 122
		e = N
		g = ed
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto W
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	eh = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	jr = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[69])))
	js = m.G26
	jt = m.Env.PyDict_SetItem(m, jq, jr, js)
	a = m.M
	if !(0 <= jt) {
		b = 1
		c = 147
		goto a
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 149
		goto a
	}
	bF = 0
	ei = 149
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[70])))
	jw = m.G26
	jx = m.Env.PyDict_SetItem(m, o, jv, jw)
	a = m.M
	if jx < bF {
		f = ei
		e = o
		g = bF
		goto b
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	jB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[71])))
	u = Fn3060(m, aA+747824, jy, jz, jA, jB)
	a = m.M
	if u == 0 {
		f = ei
		e = o
		g = bF
		goto b
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = o
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	if aB == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	ej = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	jE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, u)
	a = m.M
	if !(0 <= jF) {
		i = 149
		j = u
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	aC = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[72])))
	jH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	O = Fn3060(m, aC+747840, jG, jH, jI, jJ)
	a = m.M
	if O == 0 {
		b = 1
		c = 193
		goto a
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	em = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	jM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[72])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, O)
	a = m.M
	if !(0 <= jN) {
		i = 193
		j = O
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	aD = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[74])))
	jP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	P = Fn3060(m, aD+747856, jO, jP, jQ, jR)
	a = m.M
	if P == 0 {
		b = 1
		c = 208
		goto a
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ep = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	jU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, P)
	a = m.M
	if !(0 <= jV) {
		i = 208
		j = P
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	aE = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[76])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77])))
	Q = Fn3060(m, aE+747872, jW, jX, jY, jZ)
	a = m.M
	if Q == 0 {
		b = 1
		c = 218
		goto a
	}
	j0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	es = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	j2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[76])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, Q)
	a = m.M
	if !(0 <= j3) {
		i = 218
		j = Q
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	aF = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[79])))
	R = Fn3060(m, aF+747888, j4, j5, j6, j7)
	a = m.M
	if R == 0 {
		b = 1
		c = 230
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ev = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	ka = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	kb = m.Env.PyDict_SetItem(m, j9, ka, R)
	a = m.M
	if !(0 <= kb) {
		i = 230
		j = R
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	aG = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	kd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[59])))
	ke = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	kf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	v = Fn3060(m, aG+747904, kc, kd, ke, kf)
	a = m.M
	if v == 0 {
		b = 1
		c = 239
		goto a
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	kh = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bG
	ey = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ey {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ey + 1
a7:
	ez = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	kj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, v)
	a = m.M
	if !(0 <= kk) {
		i = 239
		j = v
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto ac
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	aH = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	km = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[83])))
	w = Fn3060(m, aH+747920, kl, km, kn, ko)
	a = m.M
	if w == 0 {
		b = 1
		c = 268
		goto a
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	kq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bH
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
a8:
	eD = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	ks = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[23])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, w)
	a = m.M
	if !(0 <= kt) {
		i = 268
		j = w
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	aI = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	kv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	kx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	x = Fn3060(m, aI+747936, ku, kv, kw, kx)
	a = m.M
	if x == 0 {
		b = 1
		c = 287
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	kz = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bI
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
a9:
	eH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	kB = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, x)
	a = m.M
	if !(0 <= kC) {
		i = 287
		j = x
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eI {
		goto ae
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eJ
	if eJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	aJ = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30])))
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	kF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	kG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	S = Fn3060(m, aJ+747952, kD, kE, kF, kG)
	a = m.M
	if S == 0 {
		b = 1
		c = 315
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eK = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, S)
	a = m.M
	if !(0 <= kK) {
		i = 315
		j = S
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 329
		goto a
	}
	eN = 329
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[70])))
	kN = m.G26
	kO = m.Env.PyDict_SetItem(m, p, kM, kN)
	a = m.M
	if kO < 0 {
		i = eN
		j = p
		goto d
	}
	aK = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	y = Fn3060(m, aK+747968, kP, kQ, kR, kS)
	a = m.M
	if y == 0 {
		i = eN
		j = p
		goto d
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = p
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	if aL == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	eO = 0
	eP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	kV = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[27])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, y)
	a = m.M
	if !(eO <= kW) {
		f = 329
		e = y
		g = eO
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	aM = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[59])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[89])))
	T = Fn3060(m, aM+747984, kX, kY, kZ, k0)
	a = m.M
	if T == 0 {
		b = 1
		c = 360
		goto a
	}
	k1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eS = 0
	eT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[31])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, T)
	a = m.M
	if !(eS <= k4) {
		f = 360
		e = T
		g = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	aN = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90])))
	U = Fn3060(m, aN+748000, k5, k6, k7, k8)
	a = m.M
	if U == 0 {
		b = 1
		c = 372
		goto a
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	eW = 0
	eX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	lb = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[20])))
	lc = m.Env.PyDict_SetItem(m, la, lb, U)
	a = m.M
	if !(eW <= lc) {
		f = 372
		e = U
		g = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eY {
		goto ai
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eZ
	if eZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	aO = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[21])))
	le = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	lf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	lg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[91])))
	z = Fn3060(m, aO+748016, ld, le, lf, lg)
	a = m.M
	if z == 0 {
		b = 1
		c = 380
		goto a
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	li = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bJ
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
ba:
	e1 = 0
	e2 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	lk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, z)
	a = m.M
	if !(e1 <= ll) {
		f = 380
		e = z
		g = e1
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e3 {
		goto aj
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[34])))
	A = Fn3058(m, ln)
	a = m.M
	if A == 0 {
		goto v
	}
	lo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[53])))
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if e6 == 0 {
		goto bb
	}
	lq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, A, e5)
	a = m.M
	B = lq
bc:
	if B != 0 {
		goto bd
	}
	a5 = 395
	a6 = A
	goto p
bb:
	lr = m.Env.PyObject_GetAttr(m, A, e5)
	a = m.M
	B = lr
	goto bc
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	e9 = 396
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[34])))
	C = Fn3058(m, lt)
	a = m.M
	if C == 0 {
		bM = e9
		bN = B
		goto g
	}
	lu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[92])))
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fb == 0 {
		goto be
	}
	lw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, C, fa)
	a = m.M
	ao = lw
bf:
	if ao == 0 {
		bO = e9
		bP = C
		a4 = B
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lz
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ao
	ap = Fn3059(m, B, d+52, -2147483646)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fe {
		goto am
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ff
	if ff != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto an
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if ap == 0 {
		goto v
	}
	fi = 0
	fj = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[94])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if fi <= lC {
		goto bg
	}
	f = 395
	e = ap
	g = fi
	goto b
be:
	lx = m.Env.PyObject_GetAttr(m, C, fa)
	a = m.M
	ao = lx
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		goto ao
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	aP = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	lE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	lF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	lG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	V = Fn3060(m, aP+748032, lD, lE, lF, lG)
	a = m.M
	if V == 0 {
		b = 1
		c = 398
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	fm = 0
	fn = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[19])))
	lK = m.Env.PyDict_SetItem(m, lI, lJ, V)
	a = m.M
	if !(fm <= lK) {
		f = 398
		e = V
		g = fm
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fo {
		goto ap
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fp
	if fp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	aQ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	lM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59])))
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[96])))
	D = Fn3060(m, aQ+748048, lL, lM, lN, lO)
	a = m.M
	if D == 0 {
		b = 1
		c = 452
		goto a
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	lQ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bK
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fq + 1
bh:
	fr = 0
	fs = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	lS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[18])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, D)
	a = m.M
	if !(fr <= lT) {
		f = 452
		e = D
		g = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ft {
		goto aq
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fu
	if fu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	aR = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[98])))
	lV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	lW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	lX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99])))
	E = Fn3060(m, aR+748064, lU, lV, lW, lX)
	a = m.M
	if E == 0 {
		b = 1
		c = 482
		goto a
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lZ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bL
	fv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fv + 1
bi:
	fw = 0
	fx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	l2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[98])))
	l3 = m.Env.PyDict_SetItem(m, l1, l2, E)
	a = m.M
	if !(fw <= l3) {
		f = 482
		e = E
		g = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		goto c
	}
	fA = 0
	fB = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[101])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aq)
	a = m.M
	if !(fA <= l6) {
		f = 1
		e = aq
		g = fA
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
aw:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me != 0 {
		goto e
	}
	mf = m.G1
	mg = m.G3
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	m.Env.PyErr_SetString(m, mh, mf+22165)
	a = m.M
	goto e
ay:
	fV = 0
	goto az
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, h1, b, h2, bp, bq, cz, h3, h4, ab, bh, h5, h6, h7, bi, cA int32
	var ay, h8, cB, h9, cC, ia, bj, ib, ic, id, cD, cE, ie, i, cF, ig int32
	var br, ih, az, cG, cH, ii, ij, ik, cI, I, il, cJ, im, cK, in, io int32
	var s, cL, cM, cN, ip, bs, iq, aA, cO, cP, ir, is, it, cQ, J, iu int32
	var iv, bt, bu, cR, cS, cT, cU, aB, al, cV, cW, aC, cX, cY, cZ, c0 int32
	var iw, ix, bv, bw, c1, c2, c3, c4, aD, c5, am, c6, t, c7, c8, c9 int32
	var da, db, dc, an, bx, iy, iz, iA, iB, dd, de, df, dg, dh, di, iC int32
	var by, iD, aE, dj, dk, iE, iF, iG, dl, j, dm, iH, bz, iI, aF, dn int32
	var do, iJ, iK, iL, dp, K, iM, iN, bA, bB, dq, dr, ds, dt, aG, ao int32
	var du, dv, aH, dw, dx, dy, dz, iO, iP, bC, bD, dA, dB, dC, dD, dE int32
	var aI, ap, dF, u, dG, dH, dI, dJ, dK, dL, iQ, iR, iS, iT, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, iU, bE, iV, aJ, dV, dW, iW, iX, iY int32
	var dX, L, iZ, dY, i0, dZ, i1, i2, v, d0, d1, d2, i3, bF, i4, aK int32
	var d3, d4, i5, i6, i7, d5, N, i8, i9, bG, bH, d6, d7, d8, d9, aL int32
	var aq, ea, eb, aM, ec, ed, ee, ef, ja, jb, bI, bJ, eg, eh, ei, ej int32
	var aN, ek, ar, el, w, em, en, eo, ep, eq, er, bk, jc, jd, je, jf int32
	var es, et, eu, ev, ew, jg, bK, jh, aO, ex, ey, ji, jj, jk, ez, x int32
	var eA, jl, bL, jm, aP, eB, eC, jn, jo, jp, eD, O, jq, jr, bM, bN int32
	var eE, eF, eG, eH, aQ, as, eI, eJ, aR, eK, eL, eM, eN, js, jt, bO int32
	var bP, eO, eP, eQ, eR, eS, aS, bQ, eT, y, eU, eV, eW, eX, ju, jv int32
	var jw, jx, eY, eZ, e0, e1, e2, e3, e4, e5, jy, jz, Q, jA, e6, jB int32
	var e7, jC, jD, z, e8, e9, jE, jF, R, jG, jH, bR, bS, fa, fb, fc int32
	var fd, aT, fe, bT, ff, aU, fg, fh, jI, jJ, bU, bV, fi, fj, fk, fl int32
	var aV, fm, bW, fn, A, fo, fp, fq, fr, bX, jK, jL, jM, jN, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, jO, jP, S, jQ, jR, bY, bZ, fB, fC int32
	var fD, fE, aW, fF, b0, fG, at, fH, fI, b1, jS, jT, c, fJ, fK, jU int32
	var fL, fM, fN, jV, fO, jW, jX, jY, B, fP, jZ, j0, T, j1, j2, b2 int32
	var b3, fQ, fR, fS, fT, aX, fU, b4, fV, aY, fW, fX, j3, j4, b5, b6 int32
	var fY, fZ, f0, f1, aZ, b7, f2, f3, C, f4, f5, f6, f7, f8, j5, j6 int32
	var j7, j8, f9, ga, gb, gc, j9, ka, D, gd, kb, kc, U, kd, ke, b8 int32
	var b9, ge, gf, gg, gh, a0, gi, ca, gj, a1, gk, gl, kf, kg, cb, cc int32
	var gm, gn, gp, gq, gr, cd, a2, gs, E, gt, gu, gv, gw, gx, kh, ki int32
	var kj, kk, gy, gz, gA, gB, gC, gD, gE, gF, gG, kl, km, V, kn, ko int32
	var ce, cf, gH, gI, gJ, gK, gL, cg, a3, gM, au, gN, gO, kp, kq, d int32
	var gP, gQ, kr, gR, gS, ks, gT, kt, gU, ku, kv, F, gV, kw, kx, W int32
	var ky, kz, ch, ci, gW, gX, gY, gZ, a4, g0, cj, g1, a5, g2, g3, kA int32
	var kB, ck, cl, g4, g5, g6, g7, g8, cm, a6, g9, h, ha, hb, hc, hd int32
	var kC, kD, kE, kF, he, hf, ac, hg, hh, kG, kH, k, kI, kJ, X, kK int32
	var kL, cn, co, hi, hj, hk, hl, a7, hm, cp, hn, a8, ho, hp, kM, kN int32
	var cq, cr, hq, hr, hs, ht, a9, hu, cs, hv, P, hw, hx, hy, hz, ba int32
	var hA, hB, hC, hD, av, aw, ax, hE, hF, ct, cu, bl, bm, Y, Z, hG int32
	var hH, hI, bb, cv, cw, cx, ad, ae, af, ag, hJ, hK, bn, hL, hM, hN int32
	var ah, ai, aj, ak, hO, hP, bc, bd, be, bf, l, n, o, hQ, G, H int32
	var p, q, r, hR, e, f, g, hS, hT, hU, hV, hW, hX, aa, bo, hY int32
	var hZ, h0, bg int32
	var kO int64
	_, _ = h7, id
	cy = 0
	h1 = m.G0
	b = h1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	h2 = m.G1
	kO = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	if l3 == cy {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 78918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 107542
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bj+106922, b)
	a = m.M
e:
	h0 = m.G1
	Fn4497(m, h0+78890, 202, h0+1938)
	a = m.M
	bg = 0
j:
	m.G0 = b + 64
	return bg
F:
	if i == 0 {
		goto bh
	}
	cF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[104])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[105])))
	ih = *(*int32)(unsafe.Add(a, uint32(br)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ig, br, ih)
	a = m.M
	if az == 0 {
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		I = az
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
	I = az
G:
	il = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[106])))
	im = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if cK == 0 {
		goto bj
	}
	in = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, I, cJ)
	a = m.M
	s = in
bk:
	if s == 0 {
		bn = I
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	cN = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[104])))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bs, iq)
	a = m.M
	if aA == 0 {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		J = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO + 1
	J = aA
I:
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iv = m.G32
	if iu == iv {
		goto bm
	}
	aB = J
	al = 0
	cV = b + 60
	cW = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	aC = Fn4495(m, aB, cV, cW)
	a = m.M
	if al == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aC == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G32
	if iw == ix {
		goto bo
	}
	aD = s
	c5 = b + 60
	am = 0
	c6 = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	t = Fn4495(m, aD, c5, c6)
	a = m.M
	if am == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	an = 0
	bx = 206
	if t == an {
		G = an
		H = bx
		goto d
	}
	iy = m.G26
	if t == iy {
		goto M
	}
	iz = m.G14
	if t == iz {
		goto M
	}
	iA = m.G5
	if t != iA {
		goto bq
	}
M:
	iB = m.G26
	df = base.B2i32(t == iB)
br:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if df == 0 {
		goto O
	}
	di = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104])))
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[108])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aE == 0 {
		goto bs
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		j = aE
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj + 1
	j = aE
P:
	dm = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[104])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[107])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if aF == 0 {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dn {
		K = aF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dn + 1
	K = aF
Q:
	iM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iN = m.G32
	if iM == iN {
		goto bu
	}
	aG = K
	ao = 0
	du = b + 60
	dv = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aH = Fn4495(m, aG, du, dv)
	a = m.M
	if ao == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto R
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if aH == 0 {
		bn = j
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = m.G32
	if iO == iP {
		goto bw
	}
	dE = b + 60
	aI = j
	ap = 0
	dF = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	u = Fn4495(m, aI, dE, dF)
	a = m.M
	if ap == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto T
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if u == 0 {
		goto r
	}
	iQ = m.G26
	if u == iQ {
		goto U
	}
	iR = m.G14
	if u == iR {
		goto U
	}
	iS = m.G5
	if u != iS {
		goto by
	}
U:
	iT = m.G26
	dN = base.B2i32(u == iT)
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto V
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if dN == 0 {
		goto O
	}
	dQ = 0
	dR = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		bl = dQ
		bm = dR
		goto s
	}
	dT = m.G26
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	bl = dQ
	bm = dT
s:
	e = bl
	f = bm
	g = 0
a:
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if e == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		aa = f
		goto l
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hW {
		aa = f
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	if hX != 0 {
		aa = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = f
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo == 0 {
		bg = aa
		goto j
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		bg = aa
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		bg = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bg = aa
	goto j
bA:
	ie = m.Env.PyObject_GetAttr(m, ay, cB)
	a = m.M
	i = ie
	goto F
bB:
	if ab == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
u:
	h8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[103])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if cC == 0 {
		goto bA
	}
	ia = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, ay, cB)
	a = m.M
	i = ia
	goto F
D:
	if l2 != 1 {
		goto bg
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ay = bi
	goto u
E:
	h3 = m.G1
	h4 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, bp, h3+78918)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h4 < 0 {
		goto bB
	}
	if l2 != 0 {
		ay = ab
		goto u
	}
	if ab != 0 {
		ay = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 78918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 107542
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bh+106922, b+32)
	a = m.M
	goto e
bf:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cz + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	goto E
b:
	hR = m.G1
	Fn4497(m, hR+78890, r, hR+1938)
	a = m.M
	e = p
	f = 0
	g = q
	goto a
d:
	p = 0
	q = G
	r = H
	goto b
r:
	G = 0
	H = 206
	goto d
c:
	hQ = m.G1
	Fn4497(m, hQ+78890, o, hQ+1938)
	a = m.M
	e = l
	f = 0
	g = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	l = bc
	n = be
	o = bf
	goto c
h:
	hO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hO {
		l = ah
		n = aj
		o = ak
		goto c
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hP
	if hP != 0 {
		l = ah
		n = aj
		o = ak
		goto c
	}
	bc = ah
	bd = ai
	be = aj
	bf = ak
	goto g
X:
	hN = 0
	ah = hN
	ai = hL
	aj = hN
	ak = hM
	goto h
k:
	hL = bn
	hM = 206
	goto X
i:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		l = ad
		n = af
		o = ag
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK == 0 {
		bc = ad
		bd = ae
		be = af
		bf = ag
		goto g
	}
	l = ad
	n = af
	o = ag
	goto c
v:
	ad = 0
	ae = cv
	af = cw
	ag = cx
	goto i
n:
	cv = s
	cw = 0
	cx = 206
	goto v
f:
	hG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hG <= 1073741823 {
		goto bE
	}
	hH = 0
	l = hH
	n = hH
	o = Z
	goto c
bh:
	de = m.G1
	Fn4497(m, de+78890, 204, de+1938)
	a = m.M
	aa = 0
	goto l
bi:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bF
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cH, ij)
	a = m.M
	if ik == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cI = Fn4500(m, br)
	a = m.M
	if cI == 0 {
		goto r
	}
	I = cI
	goto G
bj:
	io = m.Env.PyObject_GetAttr(m, I, cJ)
	a = m.M
	s = io
	goto bk
bl:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bG
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, cP, is)
	a = m.M
	if it == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cQ = Fn4500(m, bs)
	a = m.M
	if cQ == 0 {
		goto n
	}
	J = cQ
	goto I
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cR + 1
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cS + 1
bI:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aB = bt
	al = bu
	cV = b + 56
	cW = 2
	goto bn
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
bJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c2 + 1
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aD = bv
	c5 = b + 56
	am = bw
	c6 = 2
	goto bp
bq:
	dd = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dd {
		df = dd
		goto br
	}
	Y = t
	Z = 206
	goto f
O:
	dU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[104])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[105])))
	iV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bE, iV)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dV {
		L = aJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV + 1
	L = aJ
aa:
	iZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[106])))
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dZ == 0 {
		goto bM
	}
	i1 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	v = i1
bN:
	if v != 0 {
		goto bO
	}
	av = 0
	aw = L
	ax = 210
w:
	hE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hE <= 1073741823 {
		goto bP
	}
	l = av
	n = 0
	o = ax
	goto c
bs:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bQ
	}
	iE = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, dk, iF)
	a = m.M
	if iG == 0 {
		G = an
		H = bx
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dl = Fn4500(m, by)
	a = m.M
	if dl == 0 {
		G = an
		H = bx
		goto d
	}
	j = dl
	goto P
bt:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bR
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, do, iK)
	a = m.M
	if iL == 0 {
		bn = j
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dp = Fn4500(m, bz)
	a = m.M
	if dp == 0 {
		bn = j
		goto k
	}
	K = dp
	goto Q
bu:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq + 1
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dr + 1
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	aG = bA
	ao = bB
	du = b + 56
	dv = 2
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
bU:
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB + 1
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	dE = b + 56
	aI = bC
	ap = bD
	dF = 2
	goto bx
by:
	dM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bz
	}
	Y = u
	Z = 206
	goto f
x:
	G = cu
	H = 210
	goto d
bL:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	iW = m.G20
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dW, iX)
	a = m.M
	if iY == 0 {
		cu = an
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn4500(m, bE)
	a = m.M
	if dX == 0 {
		cu = an
		goto x
	}
	L = dX
	goto aa
bM:
	i2 = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	v = i2
	goto bN
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	d2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[104])))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[109])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bF, i4)
	a = m.M
	if aK == 0 {
		goto bX
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		N = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3 + 1
	N = aK
ae:
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i9 = m.G32
	if i8 == i9 {
		goto bY
	}
	aL = N
	aq = 0
	ea = b + 60
	eb = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	aM = Fn4495(m, aL, ea, eb)
	a = m.M
	if aq == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	if aM == 0 {
		goto z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jb = m.G32
	if ja == jb {
		goto b0
	}
	aN = v
	ek = b + 60
	ar = 0
	el = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	w = Fn4495(m, aN, ek, el)
	a = m.M
	if ar == 0 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto A
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto ag
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto ah
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	bk = 0
	if w == bk {
		cu = bk
		goto x
	}
	jc = m.G26
	if w == jc {
		goto ai
	}
	jd = m.G14
	if w == jd {
		goto ai
	}
	je = m.G5
	if w != je {
		goto b2
	}
ai:
	jf = m.G26
	et = base.B2i32(w == jf)
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aj
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if et == 0 {
		goto ak
	}
	ew = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[104])))
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	jh = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bK, jh)
	a = m.M
	if aO == 0 {
		goto b4
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		x = aO
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex + 1
	x = aO
al:
	eA = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[104])))
	bL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[109])))
	jm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jl, bL, jm)
	a = m.M
	if aP == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		O = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
	O = aP
am:
	jq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jr = m.G32
	if jq == jr {
		goto b6
	}
	aQ = O
	as = 0
	eI = b + 60
	eJ = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aR = Fn4495(m, aQ, eI, eJ)
	a = m.M
	if as == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto an
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	if aR == 0 {
		goto C
	}
	js = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jt = m.G32
	if js == jt {
		goto b8
	}
	eS = b + 60
	aS = x
	bQ = 0
	eT = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	y = Fn4495(m, aS, eS, eT)
	a = m.M
	Fn4479(m, bQ)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto ao
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	if y != 0 {
		goto ca
	}
	G = 0
	H = 211
	goto d
z:
	cv = v
	cw = 0
	cx = 210
	goto v
bX:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cb
	}
	i5 = m.G20
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, d4, i6)
	a = m.M
	if i7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	d5 = Fn4500(m, bF)
	a = m.M
	if d5 == 0 {
		goto z
	}
	N = d5
	goto ae
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d6 + 1
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d7 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d7 + 1
cd:
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aL = bG
	aq = bH
	ea = b + 56
	eb = 2
	goto bZ
b0:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
ce:
	eh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eh {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eh + 1
cf:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	aN = bI
	ek = b + 56
	ar = bJ
	el = 2
	goto b1
b2:
	es = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= es {
		et = es
		goto b3
	}
	Y = w
	Z = 210
	goto f
ak:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[105])))
	Q = Fn4490(m, jz)
	a = m.M
	if Q == 0 {
		hD = bk
		goto as
	}
	jA = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[110])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if e7 == 0 {
		goto cg
	}
	jC = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, Q, e6)
	a = m.M
	z = jC
ch:
	if z != 0 {
		goto ci
	}
	hL = Q
	hM = 214
	goto X
at:
	G = bk
	H = 211
	goto d
b4:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cj
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, ey, jj)
	a = m.M
	if jk == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	ez = Fn4500(m, bK)
	a = m.M
	if ez == 0 {
		goto at
	}
	x = ez
	goto al
C:
	av = 0
	aw = x
	ax = 211
	goto w
b5:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ck
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eC, jo)
	a = m.M
	if jp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eD = Fn4500(m, bL)
	a = m.M
	if eD == 0 {
		goto C
	}
	O = eD
	goto am
b6:
	bM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eE {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eE + 1
cl:
	eF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eF {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eF + 1
cm:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	aQ = bM
	as = bN
	eI = b + 56
	eJ = 2
	goto b7
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eO {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eO + 1
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eP + 1
co:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eS = b + 56
	aS = bO
	bQ = bP
	eT = 2
	goto b9
ca:
	ju = m.G26
	if y == ju {
		goto aw
	}
	jv = m.G14
	if y == jv {
		goto aw
	}
	jw = m.G5
	if y != jw {
		goto cp
	}
aw:
	jx = m.G26
	eZ = base.B2i32(y == jx)
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if eZ == 0 {
		goto ak
	}
	e2 = 0
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		bl = e2
		bm = e3
		goto s
	}
	e5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e = e2
	f = e5
	g = 0
	goto a
cp:
	eY = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto cq
	}
	Y = y
	Z = 211
	goto f
as:
	G = hD
	H = 214
	goto d
cg:
	jD = m.Env.PyObject_GetAttr(m, Q, e6)
	a = m.M
	z = jD
	goto ch
ci:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[109])))
	R = Fn4490(m, jF)
	a = m.M
	if R == 0 {
		goto az
	}
	jG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jH = m.G32
	if jG == jH {
		goto cr
	}
	aT = R
	fe = b + 60
	bT = 0
	ff = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	aU = Fn4495(m, aT, fe, ff)
	a = m.M
	Fn4479(m, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if aU == 0 {
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jJ = m.G32
	if jI == jJ {
		goto ct
	}
	aV = z
	fm = b + 60
	bW = 0
	fn = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	A = Fn4495(m, aV, fm, fn)
	a = m.M
	Fn4479(m, bW)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	fq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fq {
		goto aC
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fr
	if fr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aC:
	bX = 0
	if A == bX {
		hD = bX
		goto as
	}
	jK = m.G26
	if A == jK {
		goto aD
	}
	jL = m.G14
	if A == jL {
		goto aD
	}
	jM = m.G5
	if A != jM {
		goto cv
	}
aD:
	jN = m.G26
	ft = base.B2i32(A == jN)
cw:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	if ft == 0 {
		goto cx
	}
	fw = 0
	fx = m.G14
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < fy {
		bl = fw
		bm = fx
		goto s
	}
	fz = m.G14
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	e = fw
	f = fz
	g = 0
	goto a
az:
	cv = z
	cw = 0
	cx = 214
	goto v
cr:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fb + 1
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	aT = bR
	fe = b + 56
	bT = bS
	ff = 2
	goto cs
ct:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi + 1
cA:
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cB:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	aV = bU
	fm = b + 56
	bW = bV
	fn = 2
	goto cu
cv:
	fs = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto cw
	}
	Y = A
	Z = 214
	goto f
cx:
	fA = 216
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	S = Fn4490(m, jP)
	a = m.M
	if S == 0 {
		G = bX
		H = fA
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jR = m.G32
	if jQ == jR {
		goto cC
	}
	aW = S
	fF = b + 60
	b0 = 0
	fG = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	at = Fn4495(m, aW, fF, fG)
	a = m.M
	Fn4479(m, b0)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	b1 = 0
	if at == b1 {
		G = b1
		H = fA
		goto d
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[111])))
	c = Fn4607(m, at, jT)
	a = m.M
	if c != 0 {
		goto cE
	}
	Y = at
	Z = 216
	goto f
cC:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fB + 1
cF:
	fC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fC + 1
cG:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	aW = bY
	fF = b + 56
	b0 = bZ
	fG = 2
	goto cD
cE:
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	jU = m.G5
	if c != jU {
		goto cH
	}
	fL = m.G14
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 0
	jV = m.G5
	if 1073741823 < fM {
		e = jV
		f = fL
		g = fN
		goto a
	}
	fO = m.G14
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM + 1
	jW = m.G5
	e = jW
	f = fO
	g = fN
	goto a
cH:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[108])))
	B = Fn4490(m, jY)
	a = m.M
	if B == 0 {
		p = c
		q = b1
		r = 220
		goto b
	}
	fP = 220
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[107])))
	T = Fn4490(m, j0)
	a = m.M
	if T == 0 {
		ad = c
		ae = B
		af = 0
		ag = fP
		goto i
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cI
	}
	aX = T
	fU = b + 60
	b4 = 0
	fV = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	aY = Fn4495(m, aX, fU, fV)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if aY != 0 {
		goto cK
	}
	ad = c
	ae = B
	af = 0
	ag = fP
	goto i
cI:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fQ + 1
cL:
	fR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fR + 1
cM:
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	aX = b2
	fU = b + 56
	b4 = b3
	fV = 2
	goto cJ
cK:
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j4 = m.G32
	if j3 == j4 {
		goto cN
	}
	aZ = B
	b7 = 0
	f2 = b + 60
	f3 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	C = Fn4495(m, aZ, f2, f3)
	a = m.M
	Fn4479(m, b7)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	f8 = 0
	if C != 0 {
		goto cP
	}
	p = c
	q = f8
	r = 220
	goto b
cN:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fY {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fY + 1
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	aZ = b5
	b7 = b6
	f2 = b + 56
	f3 = 2
	goto cO
cP:
	j5 = m.G26
	if C == j5 {
		goto aP
	}
	j6 = m.G14
	if C == j6 {
		goto aP
	}
	j7 = m.G5
	if C != j7 {
		goto cS
	}
aP:
	j8 = m.G26
	ga = base.B2i32(C == j8)
cT:
	gb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	if ga != 0 {
		goto aR
	}
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[108])))
	D = Fn4490(m, ka)
	a = m.M
	if D != 0 {
		goto cU
	}
	p = c
	q = f8
	r = 221
	goto b
cS:
	f9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= f9 {
		ga = f9
		goto cT
	}
	ah = c
	ai = C
	aj = 0
	ak = 220
	goto h
cV:
	gG = 224
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[109])))
	V = Fn4490(m, km)
	a = m.M
	if V == 0 {
		p = c
		q = gx
		r = gG
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ko = m.G32
	if kn == ko {
		goto cW
	}
	gL = b + 60
	cg = 0
	a3 = V
	gM = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	au = Fn4495(m, a3, gL, gM)
	a = m.M
	Fn4479(m, cg)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aS:
	if au != 0 {
		goto cY
	}
	p = c
	q = 0
	r = gG
	goto b
aR:
	gC = 0
	gD = m.G26
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		e = c
		f = gD
		g = gC
		goto a
	}
	gF = m.G26
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE + 1
	e = c
	f = gF
	g = gC
	goto a
cU:
	gd = 221
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[109])))
	U = Fn4490(m, kc)
	a = m.M
	if U == 0 {
		av = c
		aw = D
		ax = gd
		goto w
	}
	kd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ke = m.G32
	if kd == ke {
		goto cZ
	}
	a0 = U
	gi = b + 60
	ca = 0
	gj = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	a1 = Fn4495(m, a0, gi, gj)
	a = m.M
	Fn4479(m, ca)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if a1 != 0 {
		goto c1
	}
	av = c
	aw = D
	ax = gd
	goto w
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ge {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
c2:
	gf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gf + 1
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	a0 = b8
	gi = b + 56
	ca = b9
	gj = 2
	goto c0
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kg = m.G32
	if kf == kg {
		goto c4
	}
	gr = b + 60
	cd = 0
	a2 = D
	gs = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	E = Fn4495(m, a2, gr, gs)
	a = m.M
	Fn4479(m, cd)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	gx = 0
	if E != 0 {
		goto c6
	}
	p = c
	q = gx
	r = 221
	goto b
c4:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gm + 1
c7:
	gn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gn {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gn + 1
c8:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	gr = b + 56
	cd = cc
	a2 = cb
	gs = 2
	goto c5
c6:
	kh = m.G26
	if E == kh {
		goto aY
	}
	ki = m.G14
	if E == ki {
		goto aY
	}
	kj = m.G5
	if E != kj {
		goto c9
	}
aY:
	kk = m.G26
	gz = base.B2i32(E == kk)
da:
	gA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gA {
		goto aZ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gB
	if gB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aZ:
	if gz == 0 {
		goto cV
	}
	goto aR
c9:
	gy = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto da
	}
	ah = c
	ai = E
	aj = 0
	ak = 221
	goto h
cW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gH {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gH + 1
db:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gI {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gI + 1
dc:
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	gL = b + 56
	cg = cf
	a3 = ce
	gM = 2
	goto cX
cY:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[111])))
	d = Fn4607(m, au, kq)
	a = m.M
	if d == 0 {
		ah = c
		ai = au
		aj = 0
		ak = 224
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gP {
		goto a1
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gQ
	if gQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a1:
	kr = m.G5
	if d != kr {
		goto dd
	}
	gR = m.G14
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ks = m.G5
	if 1073741823 < gS {
		e = c
		f = gR
		g = ks
		goto a
	}
	gT = m.G14
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	kt = m.G5
	e = c
	f = gT
	g = kt
	goto a
dd:
	gU = 227
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[108])))
	F = Fn4490(m, kv)
	a = m.M
	if F == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	gV = 228
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[107])))
	W = Fn4490(m, kx)
	a = m.M
	if W == 0 {
		ad = c
		ae = F
		af = d
		ag = gV
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kz = m.G32
	if ky == kz {
		goto de
	}
	a4 = W
	g0 = b + 60
	cj = 0
	g1 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	a5 = Fn4495(m, a4, g0, g1)
	a = m.M
	Fn4479(m, cj)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a2:
	if a5 != 0 {
		goto dg
	}
	ad = c
	ae = F
	af = d
	ag = gV
	goto i
de:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gW {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gW + 1
dh:
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
di:
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gY {
		goto a3
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gZ
	if gZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	a4 = ch
	g0 = b + 56
	cj = ci
	g1 = 2
	goto df
dg:
	kA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kB = m.G32
	if kA == kB {
		goto dj
	}
	g8 = b + 60
	cm = 0
	a6 = F
	g9 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	h = Fn4495(m, a6, g8, g9)
	a = m.M
	Fn4479(m, cm)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto a4
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	if h == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	kC = m.G26
	if h == kC {
		goto a6
	}
	kD = m.G14
	if h == kD {
		goto a6
	}
	kE = m.G5
	if h != kE {
		goto dl
	}
a6:
	kF = m.G26
	hf = base.B2i32(h == kF)
dm:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if hf != 0 {
		goto dn
	}
	if 1073741823 < ac {
		goto a7
	}
	hg = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a7:
	hh = 229
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[108])))
	k = Fn4490(m, kH)
	a = m.M
	if k == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[109])))
	X = Fn4490(m, kJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G32
	if kK == kL {
		goto do
	}
	a7 = X
	hm = b + 60
	cp = 0
	hn = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	a8 = Fn4495(m, a7, hm, hn)
	a = m.M
	Fn4479(m, cp)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ho {
		goto a9
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hp
	if hp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	if a8 == 0 {
		goto a8
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kN = m.G32
	if kM == kN {
		goto dq
	}
	a9 = k
	hu = b + 60
	cs = 0
	hv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	P = Fn4495(m, a9, hu, hv)
	a = m.M
	Fn4479(m, cs)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ba:
	hy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bb:
	if P == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba <= 1073741823 {
		goto ds
	}
	e = c
	f = P
	g = d
	goto a
dj:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g4 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g4 + 1
dt:
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < g5 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = g5 + 1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g8 = b + 56
	cm = cl
	a6 = ck
	g9 = 2
	goto dk
dl:
	he = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= he {
		hf = he
		goto dm
	}
	ah = c
	ai = h
	aj = d
	ak = 227
	goto h
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if hA <= 1073741823 {
		goto dv
	}
	l = c
	n = d
	o = 230
	goto c
do:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
dw:
	hj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hj {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hj + 1
dx:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bd:
	a7 = cn
	hm = b + 56
	cp = co
	hn = 2
	goto dp
dn:
	if 1073741823 < ac {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	if ac == 1073741823 {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		e = c
		f = h
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = h
	g = d
	goto a
dq:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hq + 1
dy:
	hr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hr + 1
dz:
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto be
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	a9 = cq
	hu = b + 56
	cs = cr
	hv = 2
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(P))) = ba + 1
	if ba == 1073741823 {
		e = c
		f = P
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		e = c
		f = P
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = c
	f = P
	g = d
	goto a
dv:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	hC = 230
	if hB != 0 {
		l = c
		n = d
		o = hC
		goto c
	}
	bc = c
	bd = k
	be = d
	bf = hC
	goto g
bP:
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hF
	ct = 0
	if hF == ct {
		bc = av
		bd = aw
		be = ct
		bf = ax
		goto g
	}
	l = av
	n = ct
	o = ax
	goto c
bE:
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	bb = 0
	if hI == bb {
		bc = bb
		bd = Y
		be = bb
		bf = Z
		goto g
	}
	l = bb
	n = bb
	o = Z
	goto c
}
func Fn7611(m *base.Module, l0 int32) int32 {
	a := m.M
	var h0, e, h1, cP, h2, h3, h4, cQ, cR, bu, bU, cS, cT, cU, cV, cW int32
	var cX, bV, h5, h6, h7, h8, bW, cY, bX, cZ, h9, c0, bY, ia, c1, ib int32
	var c2, c3, c4, c5, c6, c7, c8, bZ, v, aZ, c9, da, b0, ic, id, aD int32
	var bv, ap, ie, ig, db, dc, ih, dd, de, b1, a0, ii, ij, b2, bw, b3 int32
	var b4, bx, by, b5, bz, b6, b7, ik, il, df, dg, bA, im, bB, dh, di int32
	var in, dj, dk, io, aq, dl, ip, dm, iq, dn, ir, do, is, dp, it, dq int32
	var iu, dr, ds, dt, b8, du, b9, iv, iw, ix, dv, iy, dw, ca, iz, dx int32
	var iA, dy, a1, dz, dA, dB, dC, iB, iC, dD, iD, iE, iF, iG, cb, iH int32
	var iI, iJ, iK, cc, iL, iM, dE, iN, iO, V, cd, iP, iQ, iR, dF, iS int32
	var T, dG, dH, bC, dI, aE, dJ, iT, iU, iV, dK, dL, aF, dM, iW, iX int32
	var iY, dN, dO, dP, dQ, dR, iZ, ce, i0, ar, dS, i1, dT, aG, dU, i2 int32
	var i3, i4, dV, dW, dX, dY, a2, i5, i6, i7, i8, dZ, i9, r, bD, d0 int32
	var d1, d2, aa, d3, aH, d4, ja, jb, jc, d5, d6, aI, d7, jd, je, jf int32
	var d8, d9, aJ, ea, jg, jh, ji, eb, ec, aK, ed, jj, jk, jl, ee, ef int32
	var eg, eh, ei, jm, bE, jn, as, ej, jo, ek, aL, el, jp, jq, jr, em int32
	var en, eo, ep, j, bF, eq, js, jt, ju, o, ab, er, es, jv, jw, jx int32
	var et, jy, jz, jA, eu, ev, ew, ac, ex, ey, jB, jC, jD, ez, jE, jF int32
	var jG, eA, eB, eC, ad, eD, eE, jH, jI, jJ, eF, jK, jL, jM, eG, eH int32
	var cf, U, eI, eJ, jN, jO, jP, eK, eL, jQ, jR, jS, eM, jT, jU, jV int32
	var eN, eO, eP, jW, jX, jY, eQ, eR, bG, eS, jZ, j0, j1, eT, eU, j2 int32
	var j3, aM, eV, p, eW, eX, eY, s, cg, eZ, e0, K, bH, ch, e1, j4 int32
	var j5, w, e2, j6, j7, e3, e4, j8, j9, e5, e6, e7, ka, kb, e8, ci int32
	var kc, kd, at, ke, e9, fa, kf, kg, kh, fb, fc, fd, fe, ff, fg, fh int32
	var fi, bI, x, fj, bJ, fk, ki, kj, kk, fl, fm, kl, km, kn, cj, fn int32
	var ko, kp, kq, a3, kr, ks, kt, ku, ae, kv, a4, fo, fp, kw, kx, ky int32
	var fq, fr, L, fs, ck, ft, kz, kA, kB, cl, fu, kC, kD, kE, a5, kF int32
	var kG, kH, kI, af, kJ, a6, fv, fw, kK, kL, kM, fx, fy, N, fz, cm int32
	var fA, kN, kO, kP, cn, fB, kQ, kR, kS, a7, kT, kU, kV, kW, ag, kX int32
	var a8, bK, fC, kY, kZ, k0, fD, fE, k1, k2, aN, fF, q, fG, fH, fI int32
	var f, co, fJ, fK, g, fL, cp, fM, k3, k4, b, fN, k5, k6, fO, fP int32
	var h, fQ, fR, k7, k8, k9, fS, fT, la, lb, lc, fU, fV, ld, le, lf int32
	var fW, fX, lg, lh, li, fY, fZ, lj, lk, ll, f0, f1, lm, ln, lo, lp int32
	var lq, lr, f2, ls, lt, f3, f4, f5, f6, lu, lv, lw, f7, lx, ly, lz int32
	var lA, f8, f9, lB, lC, lD, ga, lE, lF, lG, lH, gb, gc, lI, lJ, lK int32
	var gd, lL, lM, lN, lO, ge, gf, lP, lQ, lR, gg, lS, lT, lU, lV, gh int32
	var gi, lW, lX, lY, gj, lZ, l1, l2, l3, gk, gl, l4, l5, l6, gm, l7 int32
	var l8, l9, ma, gn, cq, ah, mb, mc, aO, cr, gp, md, au, gq, ai, gr int32
	var gs, gt, gu, W, cs, gv, me, mf, mg, a9, mh, mi, mj, mk, av, ml int32
	var ba, aw, gw, gx, gy, gz, gA, mm, mn, mo, gB, mp, mq, gC, gD, gE int32
	var gF, mr, ms, ax, mt, gG, gH, mu, mv, mw, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, bL, O, gQ, ct, gR, mx, my, mz, cu, gS, mA, mB, mC, bb int32
	var mD, mE, mF, mG, aj, mH, bc, gT, gU, mI, mJ, mK, gV, gW, i, gX int32
	var ay, mL, mM, mN, mO, gY, mP, mQ, mR, mS, gZ, mT, mU, mV, mW, g0 int32
	var mX, mY, mZ, m0, cv, m1, m2, m3, m4, t, g1, g2, m5, m6, m7, g3 int32
	var g4, m8, m9, na, g5, g6, nb, nc, nd, g7, g8, ne, nf, ng, g9, ha int32
	var nh, ni, nj, cw, hb, nk, nl, nm, bd, nn, no, np, nq, X, nr, hc int32
	var hd, he, hf, hg, hh, hi, hj, ns, nt, nu, hk, hl, cx, nv, nw, nx int32
	var ny, cy, nz, nA, nB, nC, aP, hm, hn, nD, nE, nF, ho, hp, az, hq int32
	var Y, Z, ak, al, am, hr, cz, cA, cB, cC, cD, hs, cE, cF, cG, cH int32
	var cI, be, bf, aQ, aR, aS, aT, aU, ht, P, Q, R, S, hu, y, z int32
	var A, B, C, D, an, ao, k, l, n, hv, hw, hx, hy, hz, hA, hB int32
	var E, F, G, H, u, I, J, hC, hD, bM, bN, bO, bP, bQ, bR, hE int32
	var hF, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, hG, hH, bq, br, bs int32
	var bt, aV, aW, aX, aY, hI, hJ, aA, aB, aC, hK, hL, bS, hM, hN, hO int32
	var cJ, cK, hP, hQ, nG, nH, nI, cL, cM, hR, hS, hT, hU, c, d, nJ int32
	var hV, nK, nL, cN, hW, bT, nM, hX, hY, nN, nO, nP, nQ, nR, nS, hZ int32
	var cO int32
	var nT int64
	_, _, _, _, _, _, _, _, _ = h9, ke, kv, kJ, kX, ml, mt, mH, nr
	h0 = m.G0
	e = h0 - 256
	m.G0 = e
	h1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[112])))
	if cP == 0 {
		goto aG
	}
	if cP != l0 {
		goto aH
	}
	cO = 0
A:
	m.G0 = e + 256
	return cO
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aI:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[113]))) = bu
	bU = 0
	if bu != 0 {
		goto aJ
	}
	c = bU
	d = 1
a:
	nJ = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[112])))
	if hV == 0 {
		goto aK
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[113])))
	if c^1|base.B2i32(nL == 0) != 0 {
		bT = hV
		goto aL
	}
	cN = m.G1
	Fn7625(m, cN+64135, d, cN+2777)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[112])))
	if hW == 0 {
		goto h
	}
	bT = hW
aL:
	nM = m.G1
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[112]))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto h
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hY
	if hY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[112])))
	if nS != 0 {
		goto aM
	}
	hZ = -1
aN:
	cO = hZ
	goto A
aH:
	h2 = m.G1
	h3 = m.G6
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+105327)
	a = m.M
	cO = -1
	goto A
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cS + 1
aO:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[114]))) = cU
	if cU == 0 {
		c = bU
		d = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[115]))) = cW
	if cW == 0 {
		c = bU
		d = 1
		goto a
	}
	cX = 0
	bV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[112])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[114])))
	h7 = m.Env.PyObject_SetAttrString(m, h5, bV+88690, h6)
	a = m.M
	if !(cX <= h7) {
		c = cX
		d = 1
		goto a
	}
	h8 = m.G7
	bW = *(*int32)(unsafe.Add(a, uint32(h8)))
	if bW&-65536 == 51314688 {
		goto aP
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bW)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bX + 64140
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX + 58180
	cZ = e + 48
	h9 = m.Env.PyOS_snprintf(m, cZ, int32(200), bX+79676, e+cY)
	a = m.M
	c0 = 1
	bY = 0
	ia = m.Env.PyErr_WarnEx(m, bY, cZ, c0)
	a = m.M
	if ia < bY {
		c = bY
		d = c0
		goto a
	}
aP:
	c1 = 0
	ib = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[116]))) = c2
	if c2 == 0 {
		c = c1
		d = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+107542, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[117]))) = c5
	if c5 == 0 {
		c = c3
		d = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+107542, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[118]))) = c8
	if c8 == 0 {
		c = c6
		d = 1
		goto a
	}
	bZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bZ, int32(5012))
	a = m.M
	if v == bZ {
		c = bZ
		d = 1
		goto a
	}
	aZ = v + 16
	c9 = 0
	da = c9
	b0 = c9
aQ:
	ic = m.G1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic+434080+b0))))
	aD = da
	bv = id | 65280
	ap = b0 + 1
aR:
	if bv&1 == 0 {
		goto aS
	}
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+434080+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aD))) = uint8(ig)
	db = 1
	bx = aD + db
	by = ap + db
aT:
	if 5012 <= uint32(bx) {
		goto aU
	}
	if bv&512 == 0 {
		da = bx
		b0 = by
		goto aQ
	}
	aD = bx
	bv = int32(uint32(bv) >> 1)
	ap = by
	goto aR
aU:
	if by != 2956 {
		goto aV
	}
	b5 = 0
	bz = b5
	b6 = b5
	b7 = b5
aW:
	ik = m.G1
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+433648+bz))))
	df = il & 1023
	dg = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aZ+b6, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bA
	if bA == dg {
		bB = bA
		goto B
	}
	if uint32(b7) < 34 {
		bB = bA
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bB = im
B:
	if bB != 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	c = 0
	d = 1
	goto a
aS:
	dc = ap + 2
	ih = m.G1
	dd = ih + 434080 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	b1 = de & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto aY
	}
	b2 = dc
	bw = a0
	b3 = b1
D:
	b4 = bw + 3
	if b4 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, aZ+aD, aZ+(aD-(b3+bw))+-3, b4)
aZ:
	bx = b4 + aD
	by = b2
	goto aT
aY:
	if !(base.I32_extend8_s(a0) < 0) {
		b2 = dc
		bw = a0 & 31
		b3 = a0<<2&384 + b1
		goto D
	}
	ii = m.G1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+434080+ap+2))))
	b2 = ap + 3
	bw = ij
	b3 = a0<<7&16256 + b1
	goto D
E:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = hT
	d = hU
	goto a
aV:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+78180)
	a = m.M
	cL = 0
	cM = 1
	hR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hR {
		c = cL
		d = cM
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hS
	if hS != 0 {
		c = cL
		d = cM
		goto a
	}
	hT = cL
	hU = cM
	goto E
a0:
	io = m.G1
	aq = aZ + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[119]))) = dl
	if dl == 0 {
		goto k
	}
	ip = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, aq+8, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[120]))) = dm
	if dm == 0 {
		goto k
	}
	iq = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+224, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[121]))) = dn
	if dn == 0 {
		goto k
	}
	ir = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+267, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[122]))) = do
	if do == 0 {
		goto k
	}
	is = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+312, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[123]))) = dp
	if dp == 0 {
		goto k
	}
	it = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+365, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[124]))) = dq
	if dq == 0 {
		goto k
	}
	iu = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+401, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[125]))) = dr
	if dr == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	b8 = 120
a1:
	du = 0
	b9 = 1
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv+975348+b8)))
	ix = m.Env.PyObject_Hash(m, iw)
	a = m.M
	if ix == -1 {
		c = du
		d = b9
		goto a
	}
	dv = b8 + 4
	if dv != 572 {
		b8 = dv
		goto a1
	}
	iy = m.G1
	dw = m.Env.PyFloat_FromDouble(m, float64(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[126]))) = dw
	if dw == 0 {
		c = du
		d = b9
		goto a
	}
	ca = 0
	iz = m.G1
	dx = m.Env.PyLong_FromLong(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[127]))) = dx
	if dx == ca {
		c = ca
		d = b9
		goto a
	}
	iA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	dy = 1
	a1 = m.Env.PyTuple_Pack(m, dy, e)
	a = m.M
	if a1 == 0 {
		goto a2
	}
	dz = m.G1
	dA = Fn7612(m, 0, dz+830912, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[128]))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dB {
		dD = dA
		goto a3
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC
	if dC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[128])))
	dD = iC
a3:
	if dD != 0 {
		goto G
	}
a2:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto G
	}
	c = 1
	d = dy
	goto a
aX:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+975348+bz+120))) = bB
	dj = b6 + df
	dk = b7 + 1
	if dk != 106 {
		bz = bz + 4
		b6 = dj
		b7 = dk
		goto aW
	}
	goto a0
k:
	cJ = 0
	cK = 1
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		c = cJ
		d = cK
		goto a
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ == 0 {
		hT = cJ
		hU = cK
		goto E
	}
	c = cJ
	d = cK
	goto a
G:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto f
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[129])))
	if iG == 0 {
		goto a5
	}
	cb = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[112])))
	iI = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[130])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[131])))
	iK = m.Env.PyObject_SetAttr(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		goto f
	}
a5:
	cc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cc == 0 {
		goto f
	}
	iL = m.G1
	iM = m.Env.PyDict_GetItemString(m, cc, iL+64140)
	a = m.M
	if iM != 0 {
		goto a6
	}
	dE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[112])))
	iO = m.Env.PyDict_SetItemString(m, cc, dE+64140, iN)
	a = m.M
	if iO < 0 {
		goto f
	}
a6:
	V = m.G1
	cd = m.G9
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[132]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135]))) = V + 975888
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136]))) = V + 975820
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137]))) = V + 975788
	iP = Fn7613(m)
	a = m.M
	if iP < 0 {
		goto f
	}
	iQ = Fn7614(m)
	a = m.M
	if iQ < 0 {
		goto f
	}
	iR = Fn7615(m)
	a = m.M
	if iR < 0 {
		goto f
	}
	dF = m.G1
	nT = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = nT
	iS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[139])))
	T = Fn7616(m, iS, e+48, 2)
	a = m.M
	if T == 0 {
		goto f
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[140])))
	bC = 1
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[138])))
	aE = Fn7617(m, T, dI)
	a = m.M
	if aE == 0 {
		an = bC
		ao = T
		goto i
	}
	dJ = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[113])))
	iV = m.Env.PyDict_SetItem(m, iU, dI, aE)
	a = m.M
	if iV < dJ {
		P = aE
		Q = bC
		R = dJ
		S = T
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = Fn7617(m, T, dH)
	a = m.M
	if aF == 0 {
		an = bC
		ao = T
		goto i
	}
	dM = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[113])))
	iY = m.Env.PyDict_SetItem(m, iX, dH, aF)
	a = m.M
	if iY < dM {
		P = aF
		Q = bC
		R = dM
		S = T
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dR = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iZ
	ce = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[142])))
	ar = Fn7616(m, i0, e+48, ce)
	a = m.M
	if ar != 0 {
		goto a7
	}
	c = ce
	d = 3
	goto a
f:
	hO = 1
	c = hO
	d = hO
	goto a
o:
	if aC == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	bS = 1
	if aB == 0 {
		c = bS
		d = aA
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hM {
		c = bS
		d = aA
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hN
	if hN != 0 {
		c = bS
		d = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bS
	d = aA
	goto a
p:
	hI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hI {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hJ
	if hJ != 0 {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aA = aV
	aB = aW
	aC = aX
	goto o
q:
	if bt == 0 {
		aA = bq
		aB = br
		aC = bs
		goto o
	}
	aV = bq
	aW = br
	aX = bs
	aY = bt
	goto p
t:
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bl
	br = bm
	bs = bn
	bt = bp
	goto q
r:
	if bj == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto q
	}
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	goto t
K:
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hE {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	if hF != 0 {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bg = bN
	bh = bO
	bi = bP
	bj = bQ
	bk = bR
	goto r
d:
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto L
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if E == 0 {
		bg = F
		bh = G
		bi = H
		bj = I
		bk = J
		goto r
	}
	bM = E
	bN = F
	bO = G
	bP = H
	bQ = I
	bR = J
	goto K
M:
	hB = 0
	E = hB
	F = hw
	G = hx
	H = hy
	u = hz
	I = hB
	J = hA
	goto d
b:
	hv = 0
	hw = k
	hx = l
	hy = hv
	hz = n
	hA = hv
	goto M
i:
	k = an
	l = 0
	n = ao
	goto b
c:
	E = y
	F = z
	G = A
	H = B
	u = C
	I = 0
	J = D
	goto d
e:
	hu = 0
	y = P
	z = Q
	A = R
	B = hu
	C = S
	D = hu
	goto c
a7:
	dS = 3
	i1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[141])))
	aG = Fn7617(m, ar, dT)
	a = m.M
	if aG == 0 {
		an = dS
		ao = ar
		goto i
	}
	dU = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[113])))
	i4 = m.Env.PyDict_SetItem(m, i3, dT, aG)
	a = m.M
	if i4 < dU {
		P = aG
		Q = dS
		R = dU
		S = ar
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	a2 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i8
	dZ = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[147])))
	r = Fn7616(m, i9, e+48, dZ)
	a = m.M
	if r == 0 {
		c = ce
		d = dZ
		goto a
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[146])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[145])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[144])))
	aa = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[143])))
	aH = Fn7617(m, r, d3)
	a = m.M
	if aH == 0 {
		an = aa
		ao = r
		goto i
	}
	d4 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[113])))
	jc = m.Env.PyDict_SetItem(m, jb, d3, aH)
	a = m.M
	if jc < d4 {
		P = aH
		Q = aa
		R = d4
		S = r
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	aI = Fn7617(m, r, d2)
	a = m.M
	if aI == 0 {
		an = aa
		ao = r
		goto i
	}
	d7 = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[113])))
	jf = m.Env.PyDict_SetItem(m, je, d2, aI)
	a = m.M
	if jf < d7 {
		P = aI
		Q = aa
		R = d7
		S = r
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	aJ = Fn7617(m, r, d1)
	a = m.M
	if aJ == 0 {
		an = aa
		ao = r
		goto i
	}
	ea = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[113])))
	ji = m.Env.PyDict_SetItem(m, jh, d1, aJ)
	a = m.M
	if ji < ea {
		P = aJ
		Q = aa
		R = ea
		S = r
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	aK = Fn7617(m, r, d0)
	a = m.M
	if aK == 0 {
		an = aa
		ao = r
		goto i
	}
	ed = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[113])))
	jl = m.Env.PyDict_SetItem(m, jk, d0, aK)
	a = m.M
	if jl < ed {
		P = aK
		Q = aa
		R = ed
		S = r
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ei = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jm
	bE = 1
	jn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[149])))
	as = Fn7616(m, jn, e+48, bE)
	a = m.M
	if as == 0 {
		c = bE
		d = 5
		goto a
	}
	ej = 5
	jo = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[148])))
	aL = Fn7617(m, as, ek)
	a = m.M
	if aL == 0 {
		an = ej
		ao = as
		goto i
	}
	el = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[113])))
	jr = m.Env.PyDict_SetItem(m, jq, ek, aL)
	a = m.M
	if jr < el {
		P = aL
		Q = ej
		R = el
		S = as
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto U
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = bE
		d = 10
		goto a
	}
	bF = 0
	eq = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[150])))
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[151])))
	ju = m.Env.PyDict_SetItem(m, j, js, jt)
	a = m.M
	if !(bF <= ju) {
		k = 10
		l = bF
		n = j
		goto b
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		k = 12
		l = bF
		n = j
		goto b
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		P = o
		Q = 12
		R = bF
		S = j
		goto e
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[150])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[152])))
	jx = m.Env.PyDict_SetItem(m, ab, jv, jw)
	a = m.M
	if jx < er {
		be = er
		bf = ab
		goto n
	}
	et = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[153])))
	jA = m.Env.PyDict_SetItem(m, o, jz, ab)
	a = m.M
	if jA < et {
		be = et
		bf = ab
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	ew = 13
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		cI = ew
		goto u
	}
	ex = 0
	ey = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[150])))
	jC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[152])))
	jD = m.Env.PyDict_SetItem(m, ac, jB, jC)
	a = m.M
	if jD < ex {
		aQ = o
		aR = ew
		aS = ex
		aT = j
		aU = ac
		goto m
	}
	ez = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[154])))
	jG = m.Env.PyDict_SetItem(m, o, jF, ac)
	a = m.M
	if jG < ez {
		be = ez
		bf = ac
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	eC = 14
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		cI = eC
		goto u
	}
	eD = 0
	eE = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[150])))
	jI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[152])))
	jJ = m.Env.PyDict_SetItem(m, ad, jH, jI)
	a = m.M
	if jJ < eD {
		aQ = o
		aR = eC
		aS = eD
		aT = j
		aU = ad
		goto m
	}
	eF = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[155])))
	jM = m.Env.PyDict_SetItem(m, o, jL, ad)
	a = m.M
	if jM < eF {
		be = eF
		bf = ad
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	cf = 15
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cI = cf
		goto u
	}
	eI = 0
	eJ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[150])))
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[156])))
	jP = m.Env.PyDict_SetItem(m, U, jN, jO)
	a = m.M
	if jP < eI {
		aQ = o
		aR = cf
		aS = eI
		aT = j
		aU = U
		goto m
	}
	eK = 0
	eL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[157])))
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[127])))
	jS = m.Env.PyDict_SetItem(m, U, jQ, jR)
	a = m.M
	if jS < eK {
		aQ = o
		aR = cf
		aS = eK
		aT = j
		aU = U
		goto m
	}
	eM = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[158])))
	jV = m.Env.PyDict_SetItem(m, o, jU, U)
	a = m.M
	if jV < eM {
		be = eM
		bf = U
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	eP = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[159])))
	jY = m.Env.PyDict_SetItem(m, j, jX, o)
	a = m.M
	if eP <= jY {
		goto a8
	}
	P = o
	Q = 10
	R = eP
	S = j
	goto e
m:
	ht = 0
	E = aQ
	F = aR
	G = aS
	H = ht
	u = aT
	I = aU
	J = ht
	goto d
n:
	aQ = o
	aR = 12
	aS = be
	aT = j
	aU = bf
	goto m
u:
	P = o
	Q = cI
	R = 0
	S = j
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	bG = 0
	eS = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[113])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[160])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, j)
	a = m.M
	if !(bG <= j1) {
		k = 9
		l = bG
		n = j
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto ab
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[148])))
	aM = Fn7618(m, j3)
	a = m.M
	if aM == 0 {
		c = bE
		d = 20
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	eV = 20
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p == 0 {
		k = eV
		l = bG
		n = aM
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eY + 1
a9:
	s = Fn7619(m, p)
	a = m.M
	if s == 0 {
		cg = 0
		E = p
		F = eV
		G = bG
		H = cg
		u = p
		I = cg
		J = cg
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	K = Fn7620(m, s)
	a = m.M
	if K != 0 {
		goto ba
	}
	cE = p
	cF = 20
	cG = s
ae:
	cH = 0
	bM = cE
	bN = cF
	bO = cH
	bP = cH
	bQ = cG
	bR = cH
	goto K
ba:
	bH = 20
	ch = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[161])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[162])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[163])))
	w = Fn7621(m, K, s, e1, e1, j4, j5)
	a = m.M
	if w == 0 {
		aQ = p
		aR = bH
		aS = 0
		aT = K
		aU = s
		goto m
	}
	if s == p {
		goto bb
	}
	e2 = 0
	j6 = m.G1
	j7 = m.Env.PyDict_SetItemString(m, w, j6+89022, p)
	a = m.M
	if !(e2 <= j7) {
		E = p
		F = bH
		G = e2
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j9 = m.G9
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[164])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[165])))
	if j8 != j9 {
		goto bc
	}
	ka = m.Env.PyDict_SetItem(m, w, e7, e6)
	a = m.M
	e8 = ka
bd:
	ci = 0
	if ci <= e8 {
		goto be
	}
	cz = 33
	cA = ci
	cB = K
	cC = s
	cD = w
ag:
	hs = 0
	E = hs
	F = cz
	G = cA
	H = hs
	u = cB
	I = cC
	J = cD
	goto d
bc:
	kb = m.Env.PyObject_SetItem(m, w, e7, e6)
	a = m.M
	e8 = kb
	goto bd
be:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[161])))
	at = Fn7622(m, K, kd, s, w)
	a = m.M
	if at == 0 {
		cz = bH
		cA = ci
		cB = K
		cC = s
		cD = w
		goto ag
	}
	ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	e9 = 0
	fa = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[113])))
	kg = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[161])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, at)
	a = m.M
	if !(e9 <= kh) {
		E = at
		F = bH
		G = e9
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fb {
		goto ah
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fc
	if fc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		goto ai
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto ak
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bI = 1
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bI
		d = 36
		goto a
	}
	fj = 0
	bJ = 36
	fk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[166])))
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[167])))
	kk = m.Env.PyDict_SetItem(m, x, ki, kj)
	a = m.M
	if kk < fj {
		ak = bJ
		al = fj
		am = x
		goto j
	}
	fl = 0
	fm = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[168])))
	km = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[169])))
	kn = m.Env.PyDict_SetItem(m, x, kl, km)
	a = m.M
	if kn < fl {
		ak = bJ
		al = fl
		am = x
		goto j
	}
	cj = 0
	fn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[170])))
	kp = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[167])))
	kq = m.Env.PyDict_SetItem(m, x, ko, kp)
	a = m.M
	if kq < cj {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	a3 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[171])))
	ks = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	kt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[113])))
	ku = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[172])))
	ae = Fn7623(m, a3+830816, kr, ks, kt, ku)
	a = m.M
	if ae == 0 {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	if a4 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	fo = 0
	fp = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[113])))
	kx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[171])))
	ky = m.Env.PyDict_SetItem(m, kw, kx, ae)
	a = m.M
	if fo <= ky {
		goto bf
	}
	k = 36
	l = fo
	n = ae
	goto b
j:
	hr = 0
	bl = ak
	bm = al
	bn = hr
	bo = am
	bp = hr
	goto t
bf:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto al
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fr
	if fr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = bI
		d = 42
		goto a
	}
	fs = 0
	ck = 42
	ft = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[166])))
	kA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[167])))
	kB = m.Env.PyDict_SetItem(m, L, kz, kA)
	a = m.M
	if kB < fs {
		k = ck
		l = fs
		n = L
		goto b
	}
	cl = 0
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[170])))
	kD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[167])))
	kE = m.Env.PyDict_SetItem(m, L, kC, kD)
	a = m.M
	if kE < cl {
		k = ck
		l = cl
		n = L
		goto b
	}
	a5 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[173])))
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[174])))
	af = Fn7623(m, a5+830832, kF, kG, kH, kI)
	a = m.M
	if af == 0 {
		k = ck
		l = cl
		n = L
		goto b
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	if a6 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	fv = 0
	fw = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[113])))
	kL = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[173])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, af)
	a = m.M
	if !(fv <= kM) {
		ak = 42
		al = fv
		am = af
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = bI
		d = 46
		goto a
	}
	fz = 0
	cm = 46
	fA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[166])))
	kO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[167])))
	kP = m.Env.PyDict_SetItem(m, N, kN, kO)
	a = m.M
	if kP < fz {
		ak = cm
		al = fz
		am = N
		goto j
	}
	cn = 0
	fB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[170])))
	kR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[167])))
	kS = m.Env.PyDict_SetItem(m, N, kQ, kR)
	a = m.M
	if kS < cn {
		ak = cm
		al = cn
		am = N
		goto j
	}
	a7 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[175])))
	kU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[162])))
	kV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[113])))
	kW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[176])))
	ag = Fn7623(m, a7+830848, kT, kU, kV, kW)
	a = m.M
	if ag == 0 {
		ak = cm
		al = cn
		am = N
		goto j
	}
	kX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
	if a8 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	fC = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[113])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[175])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ag)
	a = m.M
	if !(bK <= k0) {
		k = 46
		l = bK
		n = ag
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[144])))
	aN = Fn7618(m, k2)
	a = m.M
	if aN == 0 {
		c = bI
		d = 52
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aN
	fF = 52
	q = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if q == 0 {
		k = fF
		l = bK
		n = aN
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fI + 1
bg:
	f = Fn7619(m, q)
	a = m.M
	if f == 0 {
		co = 0
		E = co
		F = fF
		G = bK
		H = co
		u = q
		I = q
		J = co
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	g = Fn7620(m, f)
	a = m.M
	if g == 0 {
		fL = 0
		bl = 52
		bm = fL
		bn = fL
		bo = q
		bp = f
		goto t
	}
	cp = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[177])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[162])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[178])))
	b = Fn7621(m, g, f, fM, fM, k3, k4)
	a = m.M
	if b == 0 {
		cz = 52
		cA = 0
		cB = g
		cC = q
		cD = f
		goto ag
	}
	if f == q {
		goto bh
	}
	fN = 0
	k5 = m.G1
	k6 = m.Env.PyDict_SetItemString(m, b, k5+89022, q)
	a = m.M
	if k6 < fN {
		Y = fN
		Z = q
		goto g
	}
bh:
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto ar
	}
	fQ = 0
	fR = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[153])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[179])))
	k9 = m.Env.PyDict_SetItem(m, h, k7, k8)
	a = m.M
	if k9 < fQ {
		Y = fQ
		Z = h
		goto g
	}
	fS = 0
	fT = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[180])))
	lb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[181])))
	lc = m.Env.PyDict_SetItem(m, h, la, lb)
	a = m.M
	if lc < fS {
		Y = fS
		Z = h
		goto g
	}
	fU = 0
	fV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[154])))
	le = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[182])))
	lf = m.Env.PyDict_SetItem(m, h, ld, le)
	a = m.M
	if lf < fU {
		Y = fU
		Z = h
		goto g
	}
	fW = 0
	fX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[155])))
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[183])))
	li = m.Env.PyDict_SetItem(m, h, lg, lh)
	a = m.M
	if li < fW {
		Y = fW
		Z = h
		goto g
	}
	fY = 0
	fZ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[158])))
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[184])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fY {
		Y = fY
		Z = h
		goto g
	}
	f0 = 0
	f1 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[185])))
	ln = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[186])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < f0 {
		Y = f0
		Z = h
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lq = m.G9
	lr = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[187])))
	if lp != lq {
		goto bi
	}
	ls = m.Env.PyDict_SetItem(m, b, f2, h)
	a = m.M
	f3 = ls
bj:
	f4 = 0
	if f3 < f4 {
		Y = f4
		Z = h
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto as
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lv = m.G9
	lw = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[153])))
	if lu != lv {
		goto bk
	}
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, b, f7, lx)
	a = m.M
	f8 = ly
bl:
	f9 = 0
	if f9 <= f8 {
		goto bm
	}
	y = b
	z = 69
	A = f9
	B = 0
	C = g
	D = f
	goto c
g:
	E = b
	F = 52
	G = Y
	H = 0
	u = g
	I = Z
	J = f
	goto d
ar:
	hq = 0
	y = b
	z = 52
	A = hq
	B = hq
	C = g
	D = f
	goto c
bi:
	lt = m.Env.PyObject_SetItem(m, b, f2, h)
	a = m.M
	f3 = lt
	goto bj
bk:
	lz = m.G5
	lA = m.Env.PyObject_SetItem(m, b, f7, lz)
	a = m.M
	f8 = lA
	goto bl
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[180])))
	if lB != lC {
		goto bn
	}
	lE = m.G5
	lF = m.Env.PyDict_SetItem(m, b, ga, lE)
	a = m.M
	gb = lF
bo:
	gc = 0
	if gc <= gb {
		goto bp
	}
	y = b
	z = 83
	A = gc
	B = 0
	C = g
	D = f
	goto c
bn:
	lG = m.G5
	lH = m.Env.PyObject_SetItem(m, b, ga, lG)
	a = m.M
	gb = lH
	goto bo
bp:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lJ = m.G9
	lK = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[154])))
	if lI != lJ {
		goto bq
	}
	lL = m.G5
	lM = m.Env.PyDict_SetItem(m, b, gd, lL)
	a = m.M
	ge = lM
br:
	gf = 0
	if gf <= ge {
		goto bs
	}
	y = b
	z = 97
	A = gf
	B = 0
	C = g
	D = f
	goto c
bq:
	lN = m.G5
	lO = m.Env.PyObject_SetItem(m, b, gd, lN)
	a = m.M
	ge = lO
	goto br
bs:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G9
	lR = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[155])))
	if lP != lQ {
		goto bt
	}
	lS = m.G5
	lT = m.Env.PyDict_SetItem(m, b, gg, lS)
	a = m.M
	gh = lT
bu:
	gi = 0
	if gi <= gh {
		goto bv
	}
	y = b
	z = 110
	A = gi
	B = 0
	C = g
	D = f
	goto c
bt:
	lU = m.G5
	lV = m.Env.PyObject_SetItem(m, b, gg, lU)
	a = m.M
	gh = lV
	goto bu
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[158])))
	if lW != lX {
		goto bw
	}
	lZ = m.G5
	l1 = m.Env.PyDict_SetItem(m, b, gj, lZ)
	a = m.M
	gk = l1
bx:
	gl = 0
	if gl <= gk {
		goto by
	}
	y = b
	z = 123
	A = gl
	B = 0
	C = g
	D = f
	goto c
bw:
	l2 = m.G5
	l3 = m.Env.PyObject_SetItem(m, b, gj, l2)
	a = m.M
	gk = l3
	goto bx
by:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G9
	l6 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[185])))
	if l4 != l5 {
		goto bz
	}
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, b, gm, l7)
	a = m.M
	gn = l8
bA:
	cq = 0
	if cq <= gn {
		goto bB
	}
	y = b
	z = 135
	A = cq
	B = 0
	C = g
	D = f
	goto c
bz:
	l9 = m.G5
	ma = m.Env.PyObject_SetItem(m, b, gm, l9)
	a = m.M
	gn = ma
	goto bA
bB:
	ah = 148
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[146])))
	aO = Fn7618(m, mc)
	a = m.M
	if aO == 0 {
		y = b
		z = ah
		A = cq
		B = 0
		C = g
		D = f
		goto c
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cr
	gp = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = md
	au = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[189])))
	if au == 0 {
		y = b
		z = ah
		A = aO
		B = cr
		C = g
		D = f
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gq + 1
bC:
	ai = m.Env.PyObject_Vectorcall(m, aO, e+52, int32(-2147483648), au)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
au:
	if ai == 0 {
		y = b
		z = ah
		A = 0
		B = cr
		C = g
		D = f
		goto c
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		y = b
		z = ah
		A = 0
		B = ai
		C = g
		D = f
		goto c
	}
	cs = 0
	gv = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[170])))
	mf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[190])))
	mg = m.Env.PyDict_SetItem(m, W, me, mf)
	a = m.M
	if !(cs <= mg) {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	a9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[191])))
	mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[113])))
	mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[192])))
	av = Fn7623(m, a9+830864, mh, mi, mj, mk)
	a = m.M
	if av == 0 {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
	if ba == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aw = Fn7624(m, ai, e+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	gy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gy {
		goto aw
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aw == 0 {
		gA = 0
		y = b
		z = ah
		A = gA
		B = gA
		C = g
		D = f
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mn = m.G9
	mo = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[193])))
	if mm != mn {
		goto bD
	}
	mp = m.Env.PyDict_SetItem(m, b, gB, aw)
	a = m.M
	gC = mp
bE:
	gD = 0
	if gD <= gC {
		goto bF
	}
	E = b
	F = ah
	G = gD
	H = 0
	u = g
	I = aw
	J = f
	goto d
bD:
	mq = m.Env.PyObject_SetItem(m, b, gB, aw)
	a = m.M
	gC = mq
	goto bE
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[177])))
	ax = Fn7622(m, g, ms, f, b)
	a = m.M
	if ax == 0 {
		goto ar
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gG = 0
	gH = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[113])))
	mv = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[177])))
	mw = m.Env.PyDict_SetItem(m, mu, mv, ax)
	a = m.M
	if mw < gG {
		Y = gG
		Z = ax
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto ay
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gJ
	if gJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto aA
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	bL = 1
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		c = bL
		d = 159
		goto a
	}
	gQ = 0
	ct = 159
	gR = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[194])))
	my = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[169])))
	mz = m.Env.PyDict_SetItem(m, O, mx, my)
	a = m.M
	if !(gQ <= mz) {
		aV = ct
		aW = 0
		aX = gQ
		aY = O
		goto p
	}
	cu = 0
	gS = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[170])))
	mB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[195])))
	mC = m.Env.PyDict_SetItem(m, O, mA, mB)
	a = m.M
	if !(cu <= mC) {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	bb = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[196])))
	mE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[162])))
	mF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[113])))
	mG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[197])))
	aj = Fn7623(m, bb+830880, mD, mE, mF, mG)
	a = m.M
	if aj == 0 {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = O
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	if bc == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gT = 0
	gU = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[113])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[196])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aj)
	a = m.M
	if !(gT <= mK) {
		k = 159
		l = gT
		n = aj
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gV {
		goto aC
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	if gW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = bL
		d = 165
		goto a
	}
	gX = 0
	ay = 165
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[198])))
	mN = m.G5
	mO = m.Env.PyDict_SetItem(m, i, mM, mN)
	a = m.M
	if mO < gX {
		k = ay
		l = gX
		n = i
		goto b
	}
	gY = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[154])))
	mR = m.G5
	mS = m.Env.PyDict_SetItem(m, i, mQ, mR)
	a = m.M
	if mS < gY {
		k = ay
		l = gY
		n = i
		goto b
	}
	gZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[155])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, i, mU, mV)
	a = m.M
	if mW < gZ {
		k = ay
		l = gZ
		n = i
		goto b
	}
	g0 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[158])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, i, mY, mZ)
	a = m.M
	if m0 < g0 {
		k = ay
		l = g0
		n = i
		goto b
	}
	cv = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[185])))
	m3 = m.G5
	m4 = m.Env.PyDict_SetItem(m, i, m2, m3)
	a = m.M
	if m4 < cv {
		k = ay
		l = cv
		n = i
		goto b
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		k = ay
		l = cv
		n = i
		goto b
	}
	g1 = 0
	g2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[198])))
	m6 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[199])))
	m7 = m.Env.PyDict_SetItem(m, t, m5, m6)
	a = m.M
	if m7 < g1 {
		az = g1
		goto l
	}
	g3 = 0
	g4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[154])))
	m9 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[200])))
	na = m.Env.PyDict_SetItem(m, t, m8, m9)
	a = m.M
	if na < g3 {
		az = g3
		goto l
	}
	g5 = 0
	g6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[155])))
	nc = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[201])))
	nd = m.Env.PyDict_SetItem(m, t, nb, nc)
	a = m.M
	if nd < g5 {
		az = g5
		goto l
	}
	g7 = 0
	g8 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[158])))
	nf = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[202])))
	ng = m.Env.PyDict_SetItem(m, t, ne, nf)
	a = m.M
	if ng < g7 {
		az = g7
		goto l
	}
	g9 = 0
	ha = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[185])))
	ni = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[203])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if nj < g9 {
		az = g9
		goto l
	}
	cw = 0
	hb = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[170])))
	nl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[204])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if nm < cw {
		az = cw
		goto l
	}
	bd = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[205])))
	no = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[162])))
	np = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	nq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[206])))
	X = Fn7623(m, bd+830896, nn, no, np, nq)
	a = m.M
	if X == 0 {
		az = cw
		goto l
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
bH:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	hg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hg {
		goto aE
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hh
	if hh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	hi = 0
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[113])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[205])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, X)
	a = m.M
	if hi <= nu {
		goto bI
	}
	cE = X
	cF = 165
	cG = hi
	goto ae
l:
	hw = ay
	hx = az
	hy = 0
	hz = i
	hA = t
	goto M
bI:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	cx = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[113])))
	nw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[207])))
	nx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[119])))
	ny = m.Env.PyDict_SetItem(m, nv, nw, nx)
	a = m.M
	if !(0 <= ny) {
		c = bL
		d = 237
		goto a
	}
	cy = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[113])))
	nA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[208])))
	nB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[126])))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = bL
		d = 241
		goto a
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto f
	}
	hm = 0
	hn = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[113])))
	nE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[209])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, aP)
	a = m.M
	if !(hm <= nF) {
		cE = aP
		cF = 1
		cG = hm
		goto ae
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ho {
		goto h
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hp
	if hp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
aK:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto h
	}
	nO = m.G1
	nP = m.G3
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	m.Env.PyErr_SetString(m, nQ, nO+64135)
	a = m.M
	goto h
aM:
	hZ = 0
	goto aN
}
func Fn8858(m *base.Module) int32 {
	a := m.M
	var cA, b, aP, c, Y, cB, cC, cD, cE, cF, aQ, Z, cG, cH, cI, cJ int32
	var cK, aR, aa, cL, cM, cN, cO, cP, aS, ab, cQ, cR, cS, cT, cU, aT int32
	var ac, cV, cW, cX, cY, cZ, aU, ad, c0, c1, c2, c3, c4, aV, ae, c5 int32
	var c6, c7, c8, c9, aW, w, da, db, dc, dd, de, df, dg, dh, aX, aY int32
	var aH, di, dj, dk, aZ, a0, aI, dl, dm, dn, a1, af, do, dp, dq, dr int32
	var ds, a2, D, dt, du, dv, dw, dx, dy, a3, B, dz, dA, dB, dC, dD int32
	var dE, dF, a4, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, a5, a6, aJ, dT, dU, dV, a7, a8, aK, dW, dX, dY, a9, as, dZ int32
	var d0, d1, d2, ba, at, d3, d4, d5, d6, bb, ag, d7, d8, d9, ea, eb int32
	var bc, au, ec, ed, ee, ef, bd, av, eg, eh, ei, ej, be, E, ek, el int32
	var em, en, eo, ep, bf, ah, eq, bg, er, es, et, bh, o, eu, ev, ew int32
	var ex, ey, ez, eA, bi, ai, eB, eC, eD, eE, eF, bj, C, eG, eH, eI int32
	var eJ, eK, eL, eM, bk, p, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bl int32
	var F, eW, eX, eY, eZ, e0, e1, bm, G, e2, e3, e4, e5, e6, e7, bn int32
	var H, e8, e9, fa, fb, fc, fd, bo, I, fe, ff, fg, fh, fi, fj, bp int32
	var J, fk, fl, fm, fn, fo, fp, bq, K, fq, fr, fs, ft, fu, fv, br int32
	var L, fw, fx, fy, fz, fA, fB, bs, N, fC, fD, fE, fF, fG, fH, bt int32
	var O, fI, fJ, fK, fL, fM, fN, bu, P, fO, fP, fQ, fR, fS, fT, bv int32
	var Q, fU, fV, fW, fX, fY, fZ, bw, R, f0, f1, f2, f3, f4, f5, bx int32
	var S, f6, f7, f8, f9, ga, gb, by, q, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bz, aj, gl, gm, gn, gp, gq, bA, r, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, bB, T, gA, gB, gC, gD, gE, gF, bC, aw, gG, gH int32
	var gI, gJ, bD, ax, gK, gL, gM, gN, bE, ay, gO, gP, gQ, gR, bF, k int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bG, e, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bH, s, hi, hj int32
	var hk, hl, hm, bI, hn, ho, hp, bJ, x, hq, hr, hs, ht, hu, hv, hw int32
	var hx, bK, U, hy, hz, hA, hB, hC, hD, bL, az, hE, hF, hG, hH, bM int32
	var l, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bN, ak, hT, bO int32
	var hU, hV, hW, bP, t, hX, hY, hZ, h0, h1, h2, h3, h4, h5, bQ, aA int32
	var h6, h7, h8, h9, bR, aB, ia, ib, ic, id, bS, al, ie, ig, ih, ii int32
	var ij, bT, i, ik, il, im, in, io, ip, iq, ir, is, it, bU, iu, iv int32
	var iw, bV, y, ix, iy, iz, iA, bW, iB, iC, iD, bX, d, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, aL int32
	var bY, bZ, iW, iX, iY, b0, aC, iZ, i0, i1, i2, b1, n, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, b2, f, jd, je, jf, aM, jg, jh, ji int32
	var jj, jk, jl, jm, b3, jn, jo, jp, b4, g, jq, jr, js, b5, b6, jt int32
	var ju, jv, jw, b7, jx, jy, jz, jA, b8, z, jB, jC, jD, jE, jF, jG int32
	var jH, jI, b9, j, jJ, jK, jL, jM, jN, ca, cb, cc, cd, jO, jP, jQ int32
	var jR, ce, am, jS, jT, jU, jV, jW, cf, V, jX, jY, jZ, j0, j1, j2 int32
	var cg, W, j3, j4, j5, j6, j7, j8, ch, aD, j9, ka, kb, kc, ci, an int32
	var kd, ke, kf, kg, kh, cj, A, ki, kj, kk, kl, km, kn, ko, kp, ck int32
	var ao, kq, kr, ks, kt, ku, cl, u, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, cm, ap, kE, kF, kG, kH, kI, cn, aE, kJ, kK, kL, kM, co, aF int32
	var kN, kO, kP, kQ, cp, aq, kR, kS, kT, kU, kV, cq, X, kW, kX, kY int32
	var kZ, k0, k1, cr, v, k2, k3, k4, k5, k6, k7, k8, k9, la, cs, ar int32
	var lb, ct, lc, ld, le, cu, cv, cw, aN, cx, aO, cy, cz, aG int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int64
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD int64
	cA = m.G0
	b = cA - 784
	m.G0 = b
	aP = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aG = aP
		goto b
	}
	Y = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cC
	lf = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[214])))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	aQ = Fn8895(m, b+664, b+672, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[216]))) = aQ
	if aQ == 0 {
		goto a
	}
	Z = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cH
	lg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lg
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[213])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[219])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[220])))
	aR = Fn8895(m, b+656, b+672, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[221]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cM
	lh = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lh
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[223])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[220])))
	aS = Fn8895(m, b+648, b+672, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[224]))) = aS
	if aS == 0 {
		goto a
	}
	ab = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cR
	li = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = li
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[213])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[227])))
	aT = Fn8895(m, b+640, b+672, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[228]))) = aT
	if aT == 0 {
		goto a
	}
	ac = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cW
	lj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lj
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[213])))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[230])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[227])))
	aU = Fn8895(m, b+632, b+672, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[231]))) = aU
	if aU == 0 {
		goto a
	}
	ad = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c1
	lk = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lk
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[213])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[233])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[227])))
	aV = Fn8895(m, b+624, b+672, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[234]))) = aV
	if aV == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c6
	ll = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ll
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[213])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[238])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[239])))
	aW = Fn8895(m, b+616, b+672, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[240]))) = aW
	if aW == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lm
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	aX = Fn8895(m, b+608, b+672, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aY
	aH = m.G1
	ln = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ln
	di = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[213])))
	dj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[251])))
	dk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[252])))
	aZ = Fn8895(m, b+600, b+672, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[253]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a0
	aI = m.G1
	lo = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lo
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[213])))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[251])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[252])))
	a1 = Fn8895(m, b+592, b+672, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[255]))) = a1
	if a1 == a0 {
		goto a
	}
	af = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dp
	lp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lp
	dq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[213])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[259])))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[260])))
	a2 = Fn8895(m, b+584, b+672, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[261]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dv
	lq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lq
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[213])))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[265])))
	a3 = Fn8895(m, b+576, b+672, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[266]))) = a3
	if a3 == 0 {
		goto a
	}
	B = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dC
	lr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lr
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269])))
	a4 = Fn8895(m, b+568, b+672, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270]))) = a4
	if a4 == 0 {
		goto a
	}
	h = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dP
	ls = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lt
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	a5 = Fn8895(m, b+560, b+672, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a6
	aJ = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[213])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[282])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[283])))
	a7 = Fn8895(m, b+552, b+672, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[284]))) = a7
	if a7 == a6 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a8
	aK = m.G1
	lv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lv
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[213])))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[286])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[287])))
	a9 = Fn8895(m, b+544, b+672, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[288]))) = a9
	if a9 == a8 {
		goto a
	}
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dZ
	lw = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lw
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213])))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[238])))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[291])))
	ba = Fn8895(m, b+536, b+672, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[292]))) = ba
	if ba == 0 {
		goto a
	}
	at = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d3
	lx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lx
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[295])))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	bb = Fn8895(m, b+528, b+672, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[297]))) = bb
	if bb == 0 {
		goto a
	}
	ag = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d8
	ly = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ly
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[213])))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[299])))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[300])))
	bc = Fn8895(m, b+520, b+672, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[301]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ec
	lz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lz
	ed = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[213])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[238])))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[304])))
	bd = Fn8895(m, b+512, b+672, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[305]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eg
	lA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lA
	eh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[251])))
	ej = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[308])))
	be = Fn8895(m, b+504, b+672, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[309]))) = be
	if be == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = em
	lB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lB
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[314])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[315])))
	bf = Fn8895(m, b+496, b+672, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[316]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bg
	lC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lC
	er = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[213])))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[318])))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[319])))
	bh = Fn8895(m, b+488, b+672, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[320]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ex
	lD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_rotl(lF, int64(32))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[326])))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[327])))
	bi = Fn8895(m, b+480, b+672, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328]))) = bi
	if bi == 0 {
		goto a
	}
	ai = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eC
	lG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lG
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[213])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[257])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[331])))
	bj = Fn8895(m, b+472, b+672, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[332]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eJ
	lH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lH
	eK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	bk = Fn8895(m, b+464, b+672, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[338]))) = bk
	if bk == 0 {
		goto a
	}
	p = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	lI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lI
	eT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[345])))
	eV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346])))
	bl = Fn8895(m, b+456, b+672, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[347]))) = bl
	if bl == 0 {
		goto a
	}
	F = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eY
	lJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[349])))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[350])))
	bm = Fn8895(m, b+448, b+672, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[351]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lK
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[213])))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[354])))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[355])))
	bn = Fn8895(m, b+440, b+672, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[356]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fa
	lL = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[358])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[359])))
	bo = Fn8895(m, b+432, b+672, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[360]))) = bo
	if bo == 0 {
		goto a
	}
	I = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fg
	lM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[213])))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[362])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[363])))
	bp = Fn8895(m, b+424, b+672, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[364]))) = bp
	if bp == 0 {
		goto a
	}
	J = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fm
	lN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lN
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[366])))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[367])))
	bq = Fn8895(m, b+416, b+672, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[368]))) = bq
	if bq == 0 {
		goto a
	}
	K = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fs
	lO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	ft = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213])))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	br = Fn8895(m, b+408, b+672, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372]))) = br
	if br == 0 {
		goto a
	}
	L = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fy
	lP = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	fz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[213])))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[374])))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[363])))
	bs = Fn8895(m, b+400, b+672, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[375]))) = bs
	if bs == 0 {
		goto a
	}
	N = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fE
	lQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[213])))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[377])))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[355])))
	bt = Fn8895(m, b+392, b+672, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[378]))) = bt
	if bt == 0 {
		goto a
	}
	O = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fK
	lR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	fL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[213])))
	fM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[380])))
	fN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[359])))
	bu = Fn8895(m, b+384, b+672, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[381]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fQ
	lS = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lS
	fR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[383])))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[363])))
	bv = Fn8895(m, b+376, b+672, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[384]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fW
	lT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[213])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[386])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[367])))
	bw = Fn8895(m, b+368, b+672, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f2
	lU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[213])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[389])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[371])))
	bx = Fn8895(m, b+360, b+672, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[390]))) = bx
	if bx == 0 {
		goto a
	}
	S = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	lV = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[392])))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[363])))
	by = Fn8895(m, b+352, b+672, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[393]))) = by
	if by == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gh
	lW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lW
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[400])))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[401])))
	bz = Fn8895(m, b+344, b+672, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[402]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	lX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[213])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[406])))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[407])))
	bA = Fn8895(m, b+336, b+672, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[408]))) = bA
	if bA == 0 {
		goto a
	}
	r = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gw
	lY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lY
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[415])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[416])))
	bB = Fn8895(m, b+328, b+672, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[417]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gC
	lZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lZ
	gD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	gE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[419])))
	gF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[420])))
	bC = Fn8895(m, b+320, b+672, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[421]))) = bC
	if bC == 0 {
		goto a
	}
	aw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gG
	l0 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l0
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[213])))
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[423])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[424])))
	bD = Fn8895(m, b+312, b+672, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[425]))) = bD
	if bD == 0 {
		goto a
	}
	ax = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gK
	l1 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l1
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[213])))
	gM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[427])))
	gN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[428])))
	bE = Fn8895(m, b+304, b+672, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[429]))) = bE
	if bE == 0 {
		goto a
	}
	ay = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gO
	l2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l2
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[213])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[431])))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[428])))
	bF = Fn8895(m, b+296, b+672, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[432]))) = bF
	if bF == 0 {
		goto a
	}
	k = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[439])))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[440])))
	l3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l3
	bG = Fn8895(m, b+288, b+672, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[442]))) = bG
	if bG == 0 {
		goto a
	}
	e = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = he
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l4
	hf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[447])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448])))
	bH = Fn8895(m, b+280, b+672, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[449]))) = bH
	if bH == 0 {
		goto a
	}
	s = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hm
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bI
	l5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[453])))
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[454])))
	bJ = Fn8895(m, b+272, b+672, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[455]))) = bJ
	if bJ == 0 {
		goto a
	}
	x = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hu
	l6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	hv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[457])))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[458])))
	bK = Fn8895(m, b+264, b+672, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[459]))) = bK
	if bK == 0 {
		goto a
	}
	U = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hA
	l7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	hB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[462])))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[463])))
	bL = Fn8895(m, b+256, b+672, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[464]))) = bL
	if bL == 0 {
		goto a
	}
	az = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hE
	l8 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	hF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[213])))
	hG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[431])))
	hH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[466])))
	bM = Fn8895(m, b+248, b+672, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[467]))) = bM
	if bM == 0 {
		goto a
	}
	l = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	hR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[470])))
	hS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[471])))
	l9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	bN = Fn8895(m, b+240, b+672, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[473]))) = bN
	if bN == 0 {
		goto a
	}
	ak = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hT
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bO
	ma = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ma
	hU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[475])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[476])))
	bP = Fn8895(m, b+232, b+672, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[477]))) = bP
	if bP == 0 {
		goto a
	}
	t = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h2
	mb = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mb
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[462])))
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[481])))
	bQ = Fn8895(m, b+224, b+672, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[482]))) = bQ
	if bQ == 0 {
		goto a
	}
	aA = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h6
	mc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[213])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[484])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[485])))
	bR = Fn8895(m, b+216, b+672, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[486]))) = bR
	if bR == 0 {
		goto a
	}
	aB = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ia
	md = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = md
	ib = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
	ic = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[488])))
	id = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[489])))
	bS = Fn8895(m, b+208, b+672, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[490]))) = bS
	if bS == 0 {
		goto a
	}
	al = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ig
	me = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = me
	ih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[213])))
	ii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[493])))
	ij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[494])))
	bT = Fn8895(m, b+200, b+672, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[495]))) = bT
	if bT == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = it
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bU
	mf = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	iu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[504])))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[505])))
	bV = Fn8895(m, b+192, b+672, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[506]))) = bV
	if bV == 0 {
		goto a
	}
	y = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iA
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bW
	mg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	iB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[213])))
	iC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[509])))
	iD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[510])))
	bX = Fn8895(m, b+184, b+672, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[511]))) = bX
	if bX == 0 {
		goto a
	}
	d = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = iV
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aL
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = bZ
	iW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[526])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[527])))
	mh = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mh
	b0 = Fn8895(m, b+176, b+672, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[529]))) = b0
	if b0 == 0 {
		goto a
	}
	aC = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iZ
	mi = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[530])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mi
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[519])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[531])))
	b1 = Fn8895(m, b+168, b+672, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[532]))) = b1
	if b1 == 0 {
		goto a
	}
	n = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	jb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[539])))
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[540])))
	mj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mj
	b2 = Fn8895(m, b+160, b+672, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[542]))) = b2
	if b2 == 0 {
		goto a
	}
	f = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jf
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	jg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aM
	jl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jm
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b3
	mk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mk
	jn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	jo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[553])))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[554])))
	b4 = Fn8895(m, b+152, b+672, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[555]))) = b4
	if b4 == 0 {
		goto a
	}
	g = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = js
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jw
	ml = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ml
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b7
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jx
	mm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mm
	jy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[564])))
	jA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[565])))
	b8 = Fn8895(m, b+144, b+672, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[566]))) = b8
	if b8 == 0 {
		goto a
	}
	z = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jF
	mn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	jG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[571])))
	jI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[572])))
	b9 = Fn8895(m, b+136, b+672, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[573]))) = b9
	if b9 == 0 {
		goto a
	}
	j = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jN
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = cd
	jO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jO
	mo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[578])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mo
	jP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[579])))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[580])))
	ce = Fn8895(m, b+128, b+672, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[581]))) = ce
	if ce == 0 {
		goto a
	}
	am = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jT
	mp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	jU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[213])))
	jV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[214])))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[583])))
	cf = Fn8895(m, b+120, b+672, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[584]))) = cf
	if cf == 0 {
		goto a
	}
	V = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jZ
	mq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mq
	j0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[213])))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[326])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[587])))
	cg = Fn8895(m, b+112, b+672, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[588]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = j5
	mr = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	j6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[213])))
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[462])))
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[590])))
	ch = Fn8895(m, b+104, b+672, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[591]))) = ch
	if ch == 0 {
		goto a
	}
	aD = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j9
	ms = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[592])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ms
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[213])))
	kb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[484])))
	kc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[485])))
	ci = Fn8895(m, b+96, b+672, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[593]))) = ci
	if ci == 0 {
		goto a
	}
	an = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ke
	mt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mt
	kf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[213])))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[427])))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[596])))
	cj = Fn8895(m, b+88, b+672, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[597]))) = cj
	if cj == 0 {
		goto a
	}
	A = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = km
	mu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	kn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[600])))
	ck = Fn8895(m, b+80, b+672, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[601]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kr
	mv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mv
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[427])))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[603])))
	cl = Fn8895(m, b+72, b+672, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[604]))) = cl
	if cl == 0 {
		goto a
	}
	u = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kA
	mw = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[606])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mw
	kB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213])))
	kC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[457])))
	kD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[607])))
	cm = Fn8895(m, b+64, b+672, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[608]))) = cm
	if cm == 0 {
		goto a
	}
	ap = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kF
	mx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[609])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mx
	kG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	kH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[610])))
	kI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[611])))
	cn = Fn8895(m, b+56, b+672, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[612]))) = cn
	if cn == 0 {
		goto a
	}
	aE = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kJ
	my = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[213])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[614])))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[615])))
	co = Fn8895(m, b+48, b+672, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[616]))) = co
	if co == 0 {
		goto a
	}
	aF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kN
	mz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[617])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mz
	kO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[213])))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[326])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[615])))
	cp = Fn8895(m, b+40, b+672, kO, kP, kQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[618]))) = cp
	if cp == 0 {
		goto a
	}
	aq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kS
	mA = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	kT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[213])))
	kU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[214])))
	kV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[620])))
	cq = Fn8895(m, b+32, b+672, kT, kU, kV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[621]))) = cq
	if cq == 0 {
		goto a
	}
	X = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kY
	mB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mB
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[213])))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[624])))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[625])))
	cr = Fn8895(m, b+24, b+672, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[626]))) = cr
	if cr == 0 {
		goto a
	}
	v = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	mC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	k9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[462])))
	la = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[631])))
	cs = Fn8895(m, b+16, b+672, k8, k9, la, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[632]))) = cs
	if cs == 0 {
		goto a
	}
	ar = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lb
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	mD = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	ld = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[635])))
	le = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[636])))
	cu = Fn8895(m, b+8, b+672, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[637]))) = cu
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		aG = 0
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	aN = 0
	if cw == aN {
		cz = aN
		goto c
	}
	aG = aN
b:
	m.G0 = b + 784
	return aG
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = cz
	goto b
a:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aG = aP
		goto b
	}
	aO = -1
	cy = cx + aO
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		aG = aO
		goto b
	}
	cz = aO
	goto c
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, jf, b, c, jg, jh, dh, ji, jj, jk, di, jl, b4, jm, aJ, dj int32
	var dk, jn, jo, jp, dl, dm, dn, jq, jr, js, jt, A, ju, do, jv, dp int32
	var jw, jx, n, dq, dr, ds, jy, jz, jA, i, dt, b5, du, dv, dw, dx int32
	var jB, jC, dy, dz, bp, dA, jD, dB, b6, dC, dD, aK, jE, jF, jG, jH int32
	var b7, dE, dF, dG, jI, jJ, jK, bq, dH, b8, dI, dJ, b9, dK, aL, aM int32
	var dL, dM, j, dN, dO, jL, ca, Q, aN, dP, jM, jN, dQ, dR, dS, dT int32
	var dU, aO, al, dV, jO, cb, jP, aP, dW, dX, jQ, jR, jS, dY, B, jT int32
	var jU, cc, cd, dZ, d0, d1, d2, am, aQ, d3, d4, jV, r, d5, d6, d7 int32
	var d8, jW, jX, jY, jZ, d9, ea, eb, ec, ed, j0, j1, aR, j2, j3, j4 int32
	var j5, ee, aS, j6, j7, j8, j9, ef, eg, aT, ka, kb, kc, kd, eh, ce int32
	var ke, kf, ei, kg, kh, R, ki, kj, cf, cg, ej, ek, el, em, ch, aU int32
	var en, eo, kk, s, ep, eq, kl, km, kn, ko, er, es, et, eu, ev, kp int32
	var kq, S, kr, ks, ci, cj, ew, ex, ey, ez, an, aV, eA, eB, kt, ku int32
	var kv, kw, kx, ky, kz, af, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ck int32
	var cl, eL, kA, eM, kB, eN, eO, eP, kC, kD, T, kE, kF, cm, cn, eQ int32
	var eR, eS, eT, co, aW, eU, eV, kG, t, eW, eX, kH, kI, kJ, kK, eY int32
	var eZ, e0, e1, e2, aX, kL, kM, kN, kO, e3, kP, kQ, e4, e5, e6, kR int32
	var kS, U, kT, kU, cp, cq, e7, e8, e9, fa, cr, aY, fb, fc, kV, u int32
	var fd, fe, kW, kX, kY, kZ, ff, fg, fh, fi, fj, k0, k1, fk, k2, k3 int32
	var fl, cs, aZ, fm, k4, k5, fn, fo, br, k6, fp, fq, fr, fs, ft, fu int32
	var h, fv, fw, bs, fx, ct, V, bt, ao, k, k7, k8, fy, k9, cu, fz int32
	var cv, fA, cw, fB, cx, fC, fD, cy, cz, fE, fF, cA, fG, la, o, fH int32
	var lb, cB, lc, a0, fI, fJ, ld, le, lf, fK, lg, lh, li, fL, C, lj int32
	var lk, a1, a2, fM, fN, cC, cD, fO, fP, bu, W, ag, bv, ll, lm, ap int32
	var fQ, fR, fS, fT, a3, ln, lo, a4, a5, fU, fV, cE, cF, fW, fX, bw int32
	var D, X, bx, lp, lq, lr, ls, lt, ah, fY, l, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, lu, lv, f8, f9, ga, gb, by, gc, lw, gd, lx, cG int32
	var ge, gf, gg, gh, Y, Z, bz, ly, lz, gi, lA, cH, gj, cI, gk, cJ int32
	var gl, cK, gm, gn, lB, lC, lD, ai, bA, bB, gp, gq, gr, gs, gt, gu int32
	var lE, gv, aq, gw, gx, gy, bC, gz, gA, gB, lF, cL, lG, a6, gC, gD int32
	var lH, lI, lJ, gE, E, lK, gF, lL, gG, lM, lN, p, gH, gI, gJ, gK int32
	var lO, lP, lQ, lR, gL, gM, gN, cM, gO, gP, gQ, bD, gR, gS, cN, cO int32
	var cP, gT, gU, lS, lT, aa, lU, lV, cQ, cR, gV, gW, gX, gY, gZ, cS int32
	var a7, g0, lW, v, g1, g2, lX, lY, lZ, l3, g3, g4, g5, g6, g7, g8 int32
	var l4, l5, ab, l6, l7, cT, cU, g9, ha, hb, hc, bE, ar, hd, he, l8 int32
	var l9, ma, mb, mc, md, aj, hf, a8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, cV, hq, hr, hs, me, mf, ac, mg, mh, cW, cX, ht, hu, hv int32
	var hw, as, bF, hx, hy, mi, mj, mk, ml, mm, mn, ak, hz, a9, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, cY, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, mo, hT, mp, mq, hU, ba, mr, ms, mt, mu, hV, hW, mv, mw int32
	var F, mx, my, ad, mz, mA, cZ, c0, hX, hY, hZ, h0, h1, bb, c1, h2 int32
	var mB, mC, bc, h3, h4, mD, mE, c2, c3, h5, h6, h7, h8, bd, c4, h9 int32
	var ia, mF, w, ib, ic, id, ie, mG, mH, mI, mJ, ig, ih, mK, mL, x int32
	var ii, mM, mN, ae, mO, mP, c5, c6, ij, ik, il, im, c7, in, be, io int32
	var mQ, mR, bf, ip, iq, mS, mT, c8, c9, ir, is, it, iu, iv, da, bg int32
	var iw, mU, y, ix, iy, iz, iA, mV, mW, mX, mY, iB, iC, G, H, I int32
	var at, au, av, aw, iD, iE, iF, iG, iH, bG, bH, bI, bJ, bK, bL, iI int32
	var iJ, iK, db, iL, mZ, iM, dc, dd, iN, iO, iP, iQ, de, iR, m0, iS int32
	var bM, iT, iU, m1, iV, iW, df, iX, iY, iZ, i0, i1, m2, i2, i3, m3 int32
	var m4, m5, bN, bO, bP, dg, bQ, bR, bS, bT, bU, bV, i4, i5, ax, ay int32
	var az, aA, aB, bh, bi, bj, bk, bl, i6, i7, aC, aD, aE, aF, aG, aH int32
	var aI, bW, bX, bY, bZ, b0, b1, b2, i8, i9, J, K, L, N, O, P int32
	var ja, jb, jc, jd, d, f, e, g, m6, je, q, z, b3, m7, bm, bn int32
	_, _, _ = jH, jK, m5
	bo = 0
	jf = m.G0
	b = jf - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jg {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	default:
		bm = b
		bn = bo
	}
i:
	m.G0 = bm + 80
	return bn
o:
	m7 = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	bm = b3
	bn = m7
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn9249(m, q)
	a = m.M
	b3 = z
	goto o
a:
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if m6 == 0 {
		q = d
		z = e
		goto b
	}
	je = m.G1
	Fn9406(m)
	a = m.M
	Fn9238(m, je+80559, g, je+3054)
	a = m.M
	q = d
	z = e
	goto b
e:
	if P == 0 {
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ja {
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jb
	if jb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if L == 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jc {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = J
	f = K
	e = N
	g = O
	goto a
H:
	i8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i8 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i9
	if i9 != 0 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	J = bW
	K = bX
	L = bY
	N = bZ
	O = b0
	P = b1
	goto e
g:
	if aI == 0 {
		J = aC
		K = aD
		L = aE
		N = aF
		O = aG
		P = aH
		goto e
	}
	bW = aC
	bX = aD
	bY = aE
	bZ = aF
	b0 = aG
	b1 = aH
	b2 = aI
	goto H
q:
	i6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i6 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i7
	if i7 != 0 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aC = l0
	aD = l1
	aE = bh
	aF = b
	aG = bj
	aH = bk
	aI = bl
	goto g
h:
	if ay == 0 {
		aC = l0
		aD = l1
		aE = ax
		aF = b
		aG = az
		aH = aA
		aI = aB
		goto g
	}
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto q
I:
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ax = bQ
	ay = bR
	az = bS
	aA = bT
	aB = bU
	goto h
j:
	dg = 0
	bQ = dg
	bR = bN
	bS = bO
	bT = dg
	bU = dg
	bV = bP
	goto I
J:
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iY {
		goto K
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iZ
	if iZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	i0 = 92
	i1 = 0
	m2 = Fn9405(m)
	a = m.M
	if m2 != 0 {
		J = l0
		K = l1
		L = i1
		N = b
		O = i0
		P = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iX
	i2 = m.G1
	if Q != 0 {
		goto bt
	}
	i3 = 29282
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, i2+55781, b+32)
	a = m.M
	J = l0
	K = l1
	L = i1
	N = b
	O = i0
	P = Q
	goto e
L:
	df = 0
	bh = df
	bi = F
	bj = 96
	bk = df
	bl = df
	goto q
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < iU {
		goto bv
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = iU + 1
bv:
	if bM == 0 {
		q = l0
		z = b
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iV {
		q = l0
		z = b
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iW
	if iW != 0 {
		q = l0
		z = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = l0
	z = b
	goto b
M:
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iP {
		goto N
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iQ
	if iQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if iO == 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iR {
		iS = de
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = iR + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iS = m0
bw:
	Fn9260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bm = b
	bn = iS
	goto i
r:
	iN = 0
	bW = l0
	bX = l1
	bY = iN
	bZ = b
	b0 = dc
	b1 = iN
	b2 = dd
	goto H
O:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		goto P
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if iI == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iL {
		iM = db
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iL + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iM = mZ
bx:
	Fn9260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bm = b
	bn = iM
	goto i
s:
	if bL == 0 {
		ax = bG
		ay = bH
		az = bI
		aA = bJ
		aB = bK
		goto h
	}
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	goto I
Q:
	bG = iD
	bH = 0
	bI = iE
	bJ = iF
	bK = iG
	bL = iH
	goto s
f:
	iD = at
	iE = au
	iF = av
	iG = 0
	iH = aw
	goto Q
c:
	at = G
	au = H
	av = 0
	aw = I
	goto f
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = m.G26
	if ba == mr {
		goto S
	}
	ms = m.G14
	if ba == ms {
		goto S
	}
	mt = m.G5
	if ba != mt {
		goto by
	}
S:
	mu = m.G26
	hW = base.B2i32(ba == mu)
bz:
	if hW == 0 {
		goto bA
	}
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[638])))
	F = Fn9230(m, mw)
	a = m.M
	if F != 0 {
		goto bB
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
T:
	if hT == 0 {
		goto R
	}
	mp = m.G12
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hU = 0
	Fn9273(m, mq, hU, hU)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 94
	goto a
d:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		q = l0
		z = b
		goto b
	}
	mo = m.G5
	*(*int32)(unsafe.Add(a, uint32(mo))) = hS + 1
	q = l0
	z = b
	goto b
U:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
V:
	ax = 0
	ay = hM
	az = hN
	aA = hO
	aB = hP
	goto h
W:
	if gT == 0 {
		goto X
	}
	gU = 104
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[639])))
	aa = Fn9230(m, lT)
	a = m.M
	if aa == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lV = m.G32
	if lU == lV {
		goto bC
	}
	gZ = b + 52
	cS = 0
	a7 = aa
	g0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	v = Fn9231(m, a7, gZ, g0)
	a = m.M
	Fn9206(m, cS)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	if v == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lX = m.G26
	if v == lX {
		goto Z
	}
	lY = m.G14
	if v == lY {
		goto Z
	}
	lZ = m.G5
	if v != lZ {
		goto bE
	}
Z:
	l3 = m.G26
	g5 = base.B2i32(v == l3)
bF:
	g6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g6 {
		goto aa
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g7
	if g7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if g5 == 0 {
		goto X
	}
	g8 = 105
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[640])))
	ab = Fn9230(m, l5)
	a = m.M
	if ab == 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l7 = m.G32
	if l6 == l7 {
		goto bG
	}
	bE = 0
	ar = ab
	hd = b + 48 | 4
	he = -2147483644
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l9
	md = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[641])))
	if aj == 0 {
		hl = bE
		hm = ar
		goto bI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hf {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf + 1
bJ:
	a8 = m.Env.PyObject_Vectorcall(m, ar, hd, he, aj)
	a = m.M
	Fn9206(m, bE)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hg {
		goto ab
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh
	if hh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	if a8 != 0 {
		goto bK
	}
	hk = 0
	hl = hk
	hm = hk
bI:
	aC = l0
	aD = l1
	aE = 0
	aF = b
	aG = 105
	aH = hl
	aI = hm
	goto g
t:
	at = 0
	au = 127
	av = cP
	aw = h
	goto f
u:
	at = 0
	au = 129
	av = cN
	aw = cO
	goto f
ad:
	ct = ft
	V = fu
	bt = fv
	ao = fw
	k = fx
ae:
	switch ct {
	case 0:
		goto bL
	default:
	}
	if bt != 0 {
		goto bM
	}
	Y = V
	Z = ao
	bz = k
bN:
	ly = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lz = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ly != lz {
		goto bO
	}
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	lA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(lA+Z<<2)))
	gj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if gj < 1073741824 {
		cJ = cH
		gl = gj
		goto af
	}
	cK = cH
ag:
	gv = cK
	aq = Y
	gw = 0
	gx = Z + 1
	gy = bz
bP:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv
	if bC == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	gB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[642])))
	cL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[643])))
	lG = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lF, cL, lG)
	a = m.M
	if a6 == 0 {
		goto bQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		E = a6
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	E = a6
ah:
	lK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[644])))
	lL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gG == 0 {
		goto bR
	}
	lM = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, E, gF)
	a = m.M
	p = lM
bS:
	gH = 129
	if p == 0 {
		at = E
		au = gH
		av = aq
		aw = h
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gK + 1
bT:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	gL = 0
	gM = m.Env.PyObject_VectorcallMethod(m, lR, b+48, int32(-2147483645), gL)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gN {
		goto w
	}
	cM = gN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		gP = cM
		goto bU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO
bU:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if gM == 0 {
		at = gL
		au = gH
		av = aq
		aw = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gy
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bm = b
	bn = gM
	goto i
y:
	ju = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[644])))
	jv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dp == 0 {
		goto bV
	}
	jw = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, A, do)
	a = m.M
	n = jw
bW:
	if n != 0 {
		goto bX
	}
	dc = 92
	dd = A
	goto r
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		cN = dm
		cO = dn
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	js = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ft = 1
	fu = dm
	h = dn
	fv = jq
	fw = jr
	bs = js
	fx = jt
	goto ad
br:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 108
	goto a
bq:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 105
	goto a
bp:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 101
	goto a
bo:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 97
	goto a
bn:
	jh = m.G5
	if l2 == jh {
		goto bY
	}
	dh = 90
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = dh
		goto a
	}
	ji = m.G1
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+38944)
	a = m.M
	d = l0
	f = l1
	e = b
	g = dh
	goto a
bY:
	di = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[642])))
	b4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[643])))
	jm = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b4, jm)
	a = m.M
	if aJ == 0 {
		goto bZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		A = aJ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
	A = aJ
	goto y
bZ:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aj
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dk, jo)
	a = m.M
	if jp != 0 {
		goto b0
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
aj:
	dl = Fn9245(m, b4)
	a = m.M
	if dl != 0 {
		A = dl
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bV:
	jx = m.Env.PyObject_GetAttr(m, A, do)
	a = m.M
	n = jx
	goto bW
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ds + 1
b1:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	i = m.Env.PyObject_VectorcallMethod(m, jA, b+48, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto z
	}
	b5 = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		dv = b5
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto z
	}
	dv = du
b2:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if i == 0 {
		d = l0
		f = l1
		e = b
		g = 92
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jB = m.G13
	if dx == jB {
		goto b3
	}
	jC = m.G11
	if dx != jC {
		goto b4
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dy != 2 {
		aK = dy
		goto al
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dA {
		dB = dz
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA + 1
	jD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = jD
b5:
	b6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dC <= 1073741823 {
		dJ = dC
		b9 = b6
		dK = bp
		goto am
	}
	aL = b6
	aM = bp
an:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		aO = aL
		al = aM
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM == 0 {
		dS = aL
		dT = aM
		dU = i
		goto ao
	}
	aO = aL
	al = aM
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	dV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[642])))
	cb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[647])))
	jP = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cb, jP)
	a = m.M
	if aP == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		B = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW + 1
	B = aP
ap:
	jT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jU = m.G32
	if jT == jU {
		goto b7
	}
	am = 0
	aQ = B
	d3 = b + 52
	d4 = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	jV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	r = Fn9231(m, aQ, d3, d4)
	a = m.M
	if am == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	if r != 0 {
		goto b9
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ao:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	aO = dS
	al = dT
	goto m
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	jL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q != 0 {
		goto cb
	}
	iX = 0
	goto J
as:
	bN = 0
	bO = 92
	bP = i
	goto j
b4:
	j = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if j != 0 {
		goto ca
	}
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dJ + 1
	aL = b9
	aM = dK
	goto an
cc:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
cd:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= dI {
		aL = b8
		aM = bq
		goto an
	}
	dJ = dI
	b9 = b8
	dK = bq
	goto am
al:
	if aK < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+107006, b)
	a = m.M
	goto as
b3:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dD == 2 {
		goto cc
	}
	aK = dD
	goto al
ce:
	b7 = 0
	dE = 92
	if aK < b7 {
		bN = b7
		bO = dE
		bP = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dF = m.G1
	if aK == 1 {
		goto cf
	}
	dG = 29282
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + dG
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, dF+55781, b+16)
	a = m.M
	bN = b7
	bO = dE
	bP = i
	goto j
cf:
	dG = 107542
	goto cg
cb:
	aN = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aN == 0 {
		iX = 1
		goto J
	}
	dP = 0
	jM = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	jN = Fn9402(m, jM, 2)
	a = m.M
	if !(dP <= jN) {
		bh = dP
		bi = aN
		bj = 92
		bk = Q
		bl = j
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		aO = aN
		al = Q
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		aO = aN
		al = Q
		goto m
	}
	dS = aN
	dT = Q
	dU = j
	goto ao
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, dX, jR)
	a = m.M
	if jS != 0 {
		goto ch
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
at:
	dY = Fn9245(m, cb)
	a = m.M
	if dY != 0 {
		B = dY
		goto ap
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dZ + 1
ci:
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d0 + 1
cj:
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	am = cd
	aQ = cc
	d3 = b + 48
	d4 = 2
	goto b8
b9:
	jW = m.G26
	if r == jW {
		goto av
	}
	jX = m.G14
	if r == jX {
		goto av
	}
	jY = m.G5
	if r != jY {
		goto ck
	}
av:
	jZ = m.G26
	eb = base.B2i32(r == jZ)
cl:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	if eb != 0 {
		goto cm
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[648])))
	if j1 == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j2 = m.G26
	if aR == j2 {
		goto ax
	}
	j3 = m.G14
	if aR == j3 {
		goto ax
	}
	j4 = m.G5
	if aR != j4 {
		goto cn
	}
ax:
	j5 = m.G26
	hT = base.B2i32(aR == j5)
	goto T
ck:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto cl
	}
	G = d9
	H = 93
	I = r
	goto c
cm:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j6 = m.G26
	if aS == j6 {
		goto ay
	}
	j7 = m.G14
	if aS == j7 {
		goto ay
	}
	j8 = m.G5
	if aS != j8 {
		goto co
	}
ay:
	j9 = m.G26
	eg = base.B2i32(aS == j9)
cp:
	if eg != 0 {
		goto cq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = m.G26
	if aT == ka {
		goto az
	}
	kb = m.G14
	if aT == kb {
		goto az
	}
	kc = m.G5
	if aT != kc {
		goto cr
	}
az:
	kd = m.G26
	gT = base.B2i32(aT == kd)
	goto W
cn:
	ee = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if 0 <= ee {
		hT = ee
		goto T
	}
	d = l0
	f = l1
	e = b
	g = 94
	goto a
co:
	ef = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if 0 <= ef {
		eg = ef
		goto cp
	}
	d = l0
	f = l1
	e = b
	g = 103
	goto a
cq:
	ce = 114
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ei = Fn9403(m, ke, kf)
	a = m.M
	if ei < 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	if ei == 0 {
		goto aA
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[647])))
	R = Fn9230(m, kh)
	a = m.M
	if R == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G32
	if ki == kj {
		goto cs
	}
	ch = 0
	aU = R
	en = b + 52
	eo = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	s = Fn9231(m, aU, en, eo)
	a = m.M
	Fn9206(m, ch)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	if s == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	kl = m.G26
	if s == kl {
		goto aC
	}
	km = m.G14
	if s == km {
		goto aC
	}
	kn = m.G5
	if s != kn {
		goto cu
	}
aC:
	ko = m.G26
	et = base.B2i32(s == ko)
cv:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	if et == 0 {
		goto aA
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[649])))
	S = Fn9230(m, kq)
	a = m.M
	if S != 0 {
		goto cw
	}
	d = l0
	f = l1
	e = b
	g = 115
	goto a
cr:
	eh = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if 0 <= eh {
		gT = eh
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 104
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eN
	eP = 119
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[647])))
	T = Fn9230(m, kD)
	a = m.M
	if T == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kF = m.G32
	if kE == kF {
		goto cx
	}
	co = 0
	aW = T
	eU = b + 52
	eV = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	t = Fn9231(m, aW, eU, eV)
	a = m.M
	Fn9206(m, co)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto aF
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	if t == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kH = m.G26
	if t == kH {
		goto aG
	}
	kI = m.G14
	if t == kI {
		goto aG
	}
	kJ = m.G5
	if t != kJ {
		goto cz
	}
aG:
	kK = m.G26
	e0 = base.B2i32(t == kK)
cA:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto aH
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	if e0 == 0 {
		goto cB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kL = m.G26
	if aX == kL {
		goto aI
	}
	kM = m.G14
	if aX == kM {
		goto aI
	}
	kN = m.G5
	if aX != kN {
		goto cC
	}
aI:
	kO = m.G26
	e5 = base.B2i32(aX == kO)
cD:
	if e5 == 0 {
		goto aJ
	}
	e6 = 120
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[639])))
	U = Fn9230(m, kS)
	a = m.M
	if U == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kU = m.G32
	if kT == kU {
		goto cE
	}
	cr = 0
	aY = U
	fb = b + 52
	fc = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	u = Fn9231(m, aY, fb, fc)
	a = m.M
	Fn9206(m, cr)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kW = m.G26
	if u == kW {
		goto aL
	}
	kX = m.G14
	if u == kX {
		goto aL
	}
	kY = m.G5
	if u != kY {
		goto cG
	}
aL:
	kZ = m.G26
	fh = base.B2i32(u == kZ)
cH:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	if fh == 0 {
		goto aJ
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[640])))
	fk = Fn9230(m, k1)
	a = m.M
	if fk != 0 {
		cs = fk
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 121
	goto a
aA:
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ck != 0 {
		goto cI
	}
	d = l0
	f = l1
	e = b
	g = 118
	goto a
cs:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ej {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ej + 1
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
cK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aN
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	ch = cg
	aU = cf
	en = b + 48
	eo = 2
	goto ct
cu:
	er = 0
	es = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if er <= es {
		et = es
		goto cv
	}
	G = er
	H = 114
	I = s
	goto c
cw:
	kr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ks = m.G32
	if kr == ks {
		goto cL
	}
	an = S
	aV = 0
	eA = b + 48 | 4
	eB = -2147483643
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	kt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	ky = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kt
	kz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[641])))
	if af == 0 {
		eJ = an
		eK = aV
		goto cN
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eC + 1
cO:
	eD = m.Env.PyObject_Vectorcall(m, an, eA, eB, af)
	a = m.M
	Fn9206(m, aV)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	if eD != 0 {
		eN = eD
		eO = aV
		goto aE
	}
	eI = 0
	eJ = eI
	eK = eI
cN:
	hM = eJ
	hN = 115
	hO = eK
	hP = 0
	goto V
cL:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ex {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ex + 1
cQ:
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aQ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	an = ci
	aV = cj
	eA = b + 48
	eB = 6
	goto cM
cI:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eL {
		eM = cl
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eL + 1
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = kA
cR:
	kB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eM
	eN = ck
	eO = al
	goto aE
cx:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eQ + 1
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eR + 1
cT:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	co = cn
	aW = cm
	eU = b + 48
	eV = 2
	goto cy
cz:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto cA
	}
	G = eY
	H = 119
	I = t
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cs
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	k4 = m.G11
	if fm == k4 {
		goto cU
	}
	k5 = m.G13
	if fm != k5 {
		goto cV
	}
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		fo = 0
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn + 1
	fo = 0
cW:
	fq = aZ
	fr = fo
	fs = 0
cX:
	ft = 0
	fu = eO
	h = fq
	fv = bo
	fw = bo
	bs = fr
	fx = fs
	goto ad
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[650])))
	e4 = Fn9230(m, kQ)
	a = m.M
	if e4 != 0 {
		cs = e4
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 125
	goto a
cC:
	e3 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if 0 <= e3 {
		e5 = e3
		goto cD
	}
	d = l0
	f = l1
	e = b
	g = 120
	goto a
aJ:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[651])))
	fl = Fn9230(m, k3)
	a = m.M
	if fl != 0 {
		cs = fl
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 123
	goto a
cE:
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e7 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e7 + 1
cY:
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e8 + 1
cZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	cr = cq
	aY = cp
	fb = b + 48
	fc = 2
	goto cF
cG:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cH
	}
	G = ff
	H = 120
	I = u
	goto c
cV:
	br = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if br == 0 {
		d = l0
		f = l1
		e = b
		g = 126
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fp != 0 {
		fq = br
		fr = fp
		fs = -1
		goto cX
	}
	bN = 0
	bO = 126
	bP = br
	goto j
C:
	ct = 0
	V = ai
	ao = bA
	k = bB
	goto ae
n:
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gr {
		goto aT
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < gu {
		q = l0
		z = b
		goto b
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = gu + 1
	q = l0
	z = b
	goto b
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
l:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto C
bM:
	gm = m.T0[bt].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if gm != 0 {
		gv = gm
		aq = V
		gw = bt
		gx = ao
		gy = k
		goto bP
	}
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		ai = V
		bA = ao
		bB = k
		goto l
	}
	lB = m.G15
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = Fn9262(m, gn, lC)
	a = m.M
	if lD == 0 {
		cP = V
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = V
	bA = ao
	bB = k
	goto l
bL:
	if bs != 0 {
		goto c1
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k8 = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k7 != k8 {
		goto c2
	}
	if fy <= k {
		goto n
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k9+k<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fz < 1073741824 {
		cw = cu
		fB = fz
		goto aU
	}
	cx = cu
aV:
	fD = cx
	cy = k + 1
c3:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fG {
		o = cA
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fG + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = la
c4:
	fH = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[642])))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[652])))
	lc = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cB, lc)
	a = m.M
	if a0 == 0 {
		goto c5
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fI {
		C = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fI + 1
	C = a0
aX:
	lj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lk = m.G32
	if lj == lk {
		goto c6
	}
	bu = -2147483646
	W = 0
	ag = C
	bv = b + 52
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	ll = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lm
	ap = Fn9231(m, ag, bv, bu)
	a = m.M
	if W == 0 {
		goto E
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	a3 = 127
	if ap != 0 {
		goto c7
	}
	at = 0
	au = a3
	av = o
	aw = h
	goto f
c5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c8
	}
	lg = m.G20
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fK, lh)
	a = m.M
	if li == 0 {
		cP = o
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fL = Fn9245(m, cB)
	a = m.M
	if fL == 0 {
		cP = o
		goto t
	}
	C = fL
	goto aX
c9:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto n
	}
	ld = m.G15
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn9262(m, fJ, le)
	a = m.M
	if lf != 0 {
		goto c0
	}
	G = 0
	H = 126
	I = h
	goto c
c1:
	fC = m.T0[bs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if fC == 0 {
		goto c9
	}
	fD = fC
	cy = k
	goto c3
aU:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fB + 1
	cx = cw
	goto aV
c2:
	if fy <= k {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fA {
		cx = cv
		goto aV
	}
	cw = cv
	fB = fA
	goto aU
c6:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fM + 1
da:
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fN + 1
db:
	cC = 3
	cD = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cC
	W = a2
	ag = a1
	bv = cD
	goto D
c7:
	ln = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G32
	if ln == lo {
		goto dc
	}
	bw = -2147483644
	D = 0
	X = o
	bx = b + 48 | 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	lp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	lt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[641])))
	if ah != 0 {
		goto dd
	}
	iD = ap
	iE = a3
	iF = X
	iG = D
	iH = h
	goto Q
dc:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU + 1
de:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
df:
	cE = 5
	cF = b + 48
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fX
	if fX != 0 {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bw = cE
	D = a5
	X = a4
	bx = cF
	goto F
dd:
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, X, bx, bw, ah)
	a = m.M
	if D == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto a1
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	if l == 0 {
		G = 0
		H = a3
		I = h
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lu = m.G11
	if f7 == lu {
		goto dh
	}
	lv = m.G13
	if f7 != lv {
		goto di
	}
dh:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f8 <= 1073741823 {
		goto dj
	}
	Y = l
	Z = 0
	bz = cy
	goto bN
a2:
	if 1073741823 < cG {
		goto a3
	}
	gh = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ct = 1
	V = ge
	bt = gf
	ao = gg
	k = cy
	goto ae
di:
	gb = 0
	by = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if by != 0 {
		goto dk
	}
	gc = 0
	bG = gb
	bH = l
	bI = a3
	bJ = gc
	bK = gc
	bL = h
	goto s
dj:
	f9 = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	ga = 0
	cG = f9
	ge = l
	gf = ga
	gg = ga
	goto a2
dk:
	lw = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if gd == 0 {
		bG = gb
		bH = l
		bI = a3
		bJ = by
		bK = 0
		bL = h
		goto s
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = lx
	ge = by
	gf = gd
	gg = -1
	goto a2
af:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gl + 1
	cK = cJ
	goto ag
bO:
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2+16)))
	gk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gk {
		cK = cI
		goto ag
	}
	cJ = cI
	gl = gk
	goto af
bQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto dl
	}
	lH = m.G20
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gD, lI)
	a = m.M
	if lJ == 0 {
		cN = aq
		cO = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gE = Fn9245(m, cL)
	a = m.M
	if gE == 0 {
		cN = aq
		cO = h
		goto u
	}
	E = gE
	goto ah
bR:
	lN = m.Env.PyObject_GetAttr(m, E, gF)
	a = m.M
	p = lN
	goto bS
X:
	hs = 108
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[651])))
	ac = Fn9230(m, mf)
	a = m.M
	if ac == 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G32
	if mg == mh {
		goto dm
	}
	as = ac
	bF = 0
	hx = b + 48 | 4
	hy = -2147483644
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	mi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	mn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[641])))
	if ak == 0 {
		hF = as
		hG = bF
		goto do
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz + 1
dp:
	a9 = m.Env.PyObject_Vectorcall(m, as, hx, hy, ak)
	a = m.M
	Fn9206(m, bF)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto a5
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	if a9 != 0 {
		goto dq
	}
	hE = 0
	hF = hE
	hG = hE
do:
	hM = hF
	hN = 108
	hO = 0
	hP = hG
	goto V
bC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gV + 1
dr:
	gW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gW {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gW + 1
ds:
	gX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	gZ = b + 48
	cS = cR
	a7 = cQ
	g0 = 2
	goto bD
bE:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto bF
	}
	G = g3
	H = 104
	I = v
	goto c
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = g9 + 1
dt:
	ha = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ha {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ha + 1
du:
	hb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	bE = cU
	ar = cT
	hd = b + 48
	he = 5
	goto bH
bK:
	hn = Fn9404(m, l0, a8, b+76)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ho {
		goto a8
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hp
	if hp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	if hn == 1 {
		goto dv
	}
	if hn != 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hr
	if hr != 0 {
		goto d
	}
	hQ = cV
	goto U
dv:
	Fn9260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b3 = b
	goto o
dm:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dw:
	hu = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hu {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hu + 1
dx:
	hv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	as = cW
	bF = cX
	hx = b + 48
	hy = 5
	goto dn
dq:
	hH = Fn9404(m, l0, a9, b+76)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	if hH == 1 {
		goto dy
	}
	if hH != 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hK {
		goto d
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hL
	if hL == 0 {
		hQ = cY
		goto U
	}
	goto d
dy:
	Fn9260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b3 = b
	goto o
by:
	hV = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto bz
	}
	d = l0
	f = l1
	e = b
	g = 95
	goto a
bA:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[653])))
	x = Fn9230(m, mL)
	a = m.M
	if x != 0 {
		goto dz
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
bB:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[652])))
	ad = Fn9230(m, my)
	a = m.M
	if ad == 0 {
		goto L
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mA = m.G32
	if mz == mA {
		goto dA
	}
	h1 = b + 52
	bb = ad
	c1 = 0
	h2 = -2147483646
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	bc = Fn9231(m, bb, h1, h2)
	a = m.M
	Fn9206(m, c1)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h3 {
		goto bb
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4
	if h4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if bc == 0 {
		goto L
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mE = m.G32
	if mD == mE {
		goto dC
	}
	bd = F
	c4 = 0
	h9 = b + 52
	ia = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	mF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	w = Fn9231(m, bd, h9, ia)
	a = m.M
	Fn9206(m, c4)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ib {
		goto bc
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ic
	if ic != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	id = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	if w != 0 {
		goto dE
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
dA:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hX {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX + 1
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hY {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hY + 1
dG:
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	h1 = b + 48
	bb = cZ
	c1 = c0
	h2 = 3
	goto dB
dC:
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h5 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5 + 1
dH:
	h6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = h6 + 1
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h7 {
		goto bf
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h8
	if h8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	bd = c2
	c4 = c3
	h9 = b + 48
	ia = 3
	goto dD
dE:
	mG = m.G26
	if w == mG {
		goto bg
	}
	mH = m.G14
	if w == mH {
		goto bg
	}
	mI = m.G5
	if w != mI {
		goto dJ
	}
bg:
	mJ = m.G26
	iO = base.B2i32(w == mJ)
	goto M
dJ:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ig <= ih {
		iO = ih
		goto M
	}
	G = ig
	H = 96
	I = w
	goto c
dz:
	ii = 100
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[652])))
	ae = Fn9230(m, mN)
	a = m.M
	if ae == 0 {
		dc = ii
		dd = x
		goto r
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mP = m.G32
	if mO == mP {
		goto dK
	}
	c7 = 0
	in = b + 52
	be = ae
	io = -2147483646
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	bf = Fn9231(m, be, in, io)
	a = m.M
	Fn9206(m, c7)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ip {
		goto bh
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iq
	if iq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	if bf == 0 {
		dc = ii
		dd = x
		goto r
	}
	mS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mT = m.G32
	if mS == mT {
		goto dM
	}
	iv = b + 52
	da = 0
	bg = x
	iw = -2147483646
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	mU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	y = Fn9231(m, bg, iv, iw)
	a = m.M
	Fn9206(m, da)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	iz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	if y != 0 {
		goto dO
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
dK:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ij {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ij + 1
dP:
	ik = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ik {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ik + 1
dQ:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto bk
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	c7 = c6
	in = b + 48
	be = c5
	io = 3
	goto dL
dM:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
dR:
	is = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < is {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = is + 1
dS:
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bl:
	iv = b + 48
	da = c9
	bg = c8
	iw = 3
	goto dN
dO:
	mV = m.G26
	if y == mV {
		goto bm
	}
	mW = m.G14
	if y == mW {
		goto bm
	}
	mX = m.G5
	if y != mX {
		goto dT
	}
bm:
	mY = m.G26
	iI = base.B2i32(y == mY)
	goto O
dT:
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if iB <= iC {
		iI = iC
		goto O
	}
	G = iB
	H = 100
	I = y
	goto c
bt:
	i3 = 107542
	goto bu
}
func Fn10191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, iF, b, iG, b1, b2, dc, b3, iH, iI, Y, bo, iJ, iK, iL, bp int32
	var dd, j, b4, iM, de, iN, df, iO, bq, iP, iQ, iR, dg, dh, iS, k int32
	var b5, di, dj, dk, dl, iT, b6, iU, aM, dm, dn, iV, iW, iX, do, l int32
	var dp, iY, iZ, ao, b7, dq, dr, ds, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var dt, du, i8, ap, aq, dv, dw, i9, ja, ar, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, jb, dG, jc, jd, b8, je, jf, dH, jg, dI, jh, ji, jj int32
	var jk, f, dJ, dK, P, br, aN, dL, as, dM, jl, b9, jm, aO, dN, dO int32
	var jn, jo, jp, dP, ca, aP, dQ, dR, dS, dT, dU, dV, dW, cb, aQ, jq int32
	var jr, Q, js, jt, cc, cd, dX, dY, dZ, d0, d1, aR, ce, d2, ju, jv int32
	var d3, at, d4, d5, au, d6, d7, jw, d8, jx, d9, jy, jz, Z, ea, eb int32
	var jA, jB, ec, ed, ee, cf, av, ef, cg, jC, eg, bs, ch, jD, jE, jF int32
	var eh, ei, jG, jH, aw, ej, ek, el, ci, em, en, jI, cj, aS, jJ, jK int32
	var R, jL, jM, ck, cl, eo, ep, eq, er, es, aT, cm, et, jN, jO, eu int32
	var ax, ev, ew, ay, ex, ey, cn, aU, jP, co, aa, jQ, ez, cp, eA, cq int32
	var eB, jR, ab, o, s, eC, t, eD, jS, eE, jT, jU, jV, jW, aV, jX int32
	var jY, jZ, j0, eF, eG, j1, j2, j3, eH, v, eI, j4, cr, F, eJ, j5 int32
	var eK, w, eL, eM, eN, eO, j6, j7, eP, j8, j9, cs, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, ka, kb, kc, kd, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, ke, bt, ac, S, kf, e8, kg, kh, ki, kj, kk, ct, e9, cu int32
	var fa, kl, fb, cv, fc, km, kn, cw, fd, ad, ko, cx, ae, kp, fe, cy int32
	var ff, cz, fg, kq, af, p, u, fh, x, fi, kr, fj, ks, kt, ku, kv int32
	var aW, kw, kx, ky, kz, fk, fl, kA, kB, kC, fm, y, fn, kD, fo, G int32
	var fp, fq, fr, fs, kE, kF, kG, cA, ft, kH, kI, aX, fu, fv, fw, fx int32
	var fy, fz, fA, kJ, kK, kL, kM, fB, fC, fD, fE, fF, fG, fH, aY, kN int32
	var ag, T, kO, fI, kP, kQ, kR, kS, kT, cB, fJ, cC, fK, kU, fL, cD int32
	var fM, kV, kW, cE, kX, bu, fN, bv, fO, fP, kY, cF, fQ, kZ, k0, aZ int32
	var fR, bw, fS, fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, by, f3 int32
	var f4, z, f5, bz, f6, f7, f8, f9, a0, ga, gb, gc, bA, gd, ge, gf int32
	var B, C, D, bB, gg, gh, gi, bC, gj, gk, gl, bD, gm, gn, gp, bE int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, c, d, n, e, q, k1 int32
	var gA, k2, k3, k4, k5, k6, cG, k7, k8, k9, la, gB, gC, gD, cH, lb int32
	var lc, a1, gE, gF, gG, gH, bF, ld, le, H, cI, lf, lg, az, a2, gI int32
	var gJ, cJ, cK, gK, gL, a3, ah, bG, bH, gM, aA, gN, gO, cL, bI, gP int32
	var gQ, bJ, lh, cM, ai, li, gR, cN, gS, cO, gT, lj, aB, I, J, gU int32
	var lk, ll, lm, ln, lo, gV, cP, i, gW, gX, lp, lq, gY, gZ, g0, lr int32
	var ls, g1, g2, g3, g4, g5, g6, g7, g8, lt, lu, lv, cQ, g9, ha, lw int32
	var cR, lx, a4, hb, hc, ly, lz, lA, cS, cT, hd, lB, cU, he, lC, cV int32
	var hf, lD, cW, U, lE, lF, aC, aD, hg, hh, cX, cY, hi, hj, V, aj int32
	var bK, bL, hk, aE, hl, hm, hn, ho, hp, cZ, hq, hr, hs, ak, al, bM int32
	var ht, hu, hv, hw, hx, A, E, hy, bN, hz, hA, hB, bO, hC, hD, hE int32
	var hF, lG, am, W, lH, hG, lI, lJ, lK, lL, lM, c0, hH, hI, c1, lN int32
	var hJ, c2, hK, lO, lP, c3, bP, lQ, c4, lR, a5, hL, hM, lS, lT, lU int32
	var hN, K, lV, lW, a6, a7, hO, hP, c5, c6, hQ, hR, X, an, bQ, bR int32
	var hS, a8, hT, hU, hV, hW, bS, c7, hX, hY, r, hZ, bT, h0, h1, h2 int32
	var h3, a9, h4, h5, ba, bb, bc, h6, h7, h8, h9, ia, bd, be, bf, aF int32
	var bg, c8, g, h, c9, ib, ic, id, ie, ig, bU, bV, bW, da, L, N int32
	var O, aG, aH, aI, aJ, aK, bX, ih, ii, bY, ij, ik, il, im, bZ, in int32
	var io, ip, iq, ir, bh, aL, bi, bj, bk, bl, is, it, iu, iv, iw, ix int32
	var iy, iz, b0, iA, iB, iC, bm, bn int32
	var lX, lY, lZ, iD, iE int64
	var l4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iR, jW, j0, j3, kd, kv, kz, kC, kM, k4, lm, lv
	db = 0
	iF = m.G0
	b = iF - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = db
	iG = m.G1
	lX = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lX
	if l3 == db {
		goto ao
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto d
	}
	if b1 == 0 {
		goto ao
	}
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq + 15258
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq + 107542
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bq+106922, b+176)
	a = m.M
d:
	iC = m.G1
	Fn10062(m, iC+15233, 305, iC+1036)
	a = m.M
	bm = 0
	bn = b
k:
	m.G0 = bn + 256
	return bm
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	b5 = 0
	di = 306
	if k != 0 {
		goto bb
	}
	dj = 0
	bU = dj
	bV = dj
	bW = b5
s:
	da = 0
	L = bU
	N = bV
	O = b
	aG = da
	aH = bW
	aI = da
	aJ = di
	aK = da
h:
	bX = *(*int32)(unsafe.Add(a, uint32(O)+252))
	if bX == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)+248))
	if bY == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	if L == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+244))
	if bZ == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	ir = m.G1
	Fn10062(m, ir+15233, aJ, ir+1036)
	a = m.M
	bh = 0
	aL = O
	bi = aG
	bj = aH
	bk = aI
	bl = aK
bc:
	if bl == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iw {
		goto A
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ix
	if ix != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bj == 0 {
		goto B
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iy {
		goto B
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iz
	if iz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)+228))
	if b0 == 0 {
		bm = bh
		bn = aL
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		bm = bh
		bn = aL
		goto k
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		bm = bh
		bn = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bm = bh
	bn = aL
	goto k
bd:
	iS = m.Env.PyObject_GetAttr(m, j, de)
	a = m.M
	k = iS
	goto aq
be:
	if Y == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
C:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	iM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[655])))
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if df == b4 {
		goto bd
	}
	iO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, j, de)
	a = m.M
	k = iO
	goto aq
ao:
	if l2 != 1 {
		goto ba
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bp
	j = bp
	goto C
ap:
	b3 = 0
	iH = m.G1
	iI = Fn10163(m, l3, l1+l2<<2, b+232, b3, b+228, l2, b1, iH+15258, b3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if iI < b3 {
		goto be
	}
	if l2 != 0 {
		j = Y
		goto C
	}
	if Y != 0 {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bo + 15258
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo + 107542
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bo+106922, b+208)
	a = m.M
	goto d
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	goto ap
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dk + 1
bh:
	dl = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[656])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[657])))
	iU = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iT, b6, iU)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		l = aM
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm + 1
	l = aM
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iY = m.G27
	iZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[658])))
	if dp != iY {
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b7&1 == 0 {
		goto bk
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		aq = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	aq = ao
as:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	ar = m.Env.PyObject_VectorcallMethod(m, ja, b+232, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto au
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dD
	if ar != 0 {
		goto bl
	}
	dE = 0
	bU = dE
	bV = dD
	bW = dE
	goto s
ax:
	bU = k
	bV = 0
	bW = b5
	goto s
bi:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bm
	}
	iV = m.G20
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dn, iW)
	a = m.M
	if iX == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	do = Fn10065(m, b6)
	a = m.M
	if do == 0 {
		goto ax
	}
	l = do
	goto ar
i:
	if ap == 0 {
		bU = k
		bV = l
		bW = b5
		goto s
	}
	aq = ap
	goto as
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dr != 0 {
		goto bo
	}
	du = dt
bp:
	i8 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	ap = i8
	goto i
bj:
	i5 = m.G25
	if dp != i5 {
		goto bq
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	i6 = m.Env.PyFloat_FromDouble(m, base.F64_add(l4, float64(1)))
	a = m.M
	ap = i6
	goto i
bk:
	dr = b7 & 2
	ds = int32(uint32(b7) >> 3)
	if ds == 1 {
		goto bn
	}
	if ds != 2 {
		goto br
	}
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iD = lY<<30 | lZ
	if dr != 0 {
		goto bs
	}
	iE = iD
bt:
	i0 = m.Env.PyLong_FromLongLong(m, iE+1)
	a = m.M
	ap = i0
	goto i
br:
	i1 = m.G27
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	ap = i4
	goto i
bs:
	iE = 0 - iD
	goto bt
bq:
	i7 = m.Env.PyNumber_Add(m, l, ao)
	a = m.M
	ap = i7
	goto i
bo:
	du = 0 - dt
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dF = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jb
	dG = b + 236
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[661])))
	jd = m.G33
	b8 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if jc != b8 {
		goto bu
	}
	dH = 24
bv:
	jg = m.G33
	dI = *(*int32)(unsafe.Add(a, uint32(jg+dH)))
	if dI == 0 {
		goto ay
	}
	jh = m.G33
	ji = m.T0[dI].(func(*base.Module, int32, int32, int32, int32) int32)(m, jh, dG, -2147483646, 0)
	a = m.M
	f = ji
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if f == P {
		L = P
		N = P
		O = b
		aG = P
		aH = P
		aI = P
		aJ = di
		aK = P
		goto h
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	aN = 307
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dL == -1 {
		g = br
		h = aN
		goto a
	}
	as = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as == 0 {
		g = br
		h = aN
		goto a
	}
	dM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[656])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[657])))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b9, jm)
	a = m.M
	if aO == 0 {
		goto bx
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = aO
bz:
	dQ = 0
	dR = Fn10184(m, as, aP)
	a = m.M
	if dR < dQ {
		g = dQ
		h = aN
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dW
	if dR == dW {
		goto bA
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cb
	aQ = 308
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[662])))
	Q = Fn10043(m, jr)
	a = m.M
	if Q == cb {
		g = cb
		h = aQ
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jt = m.G32
	if js == jt {
		goto bB
	}
	d1 = b + 236
	aR = Q
	ce = 0
	d2 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	d3 = 0
	at = Fn10046(m, aR, d1, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10029(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	if at == 0 {
		c8 = aQ
		goto D
	}
	au = 0
	Fn10099(m, at, au, au, au)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d6 {
		aF = au
		bg = aQ
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d7
	if d7 != 0 {
		aF = au
		bg = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aF = au
	bg = aQ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	g = aF
	h = bg
a:
	c9 = 0
	ib = c9
	ic = g
	id = c9
	ie = c9
	ig = h
bD:
	L = ib
	N = ic
	O = b
	aG = id
	aH = ie
	aI = 0
	aJ = ig
	aK = f
	goto h
ay:
	jj = m.G33
	jk = m.Env.PyObject_VectorcallDict(m, jj, dG, int32(-2147483646), int32(0))
	a = m.M
	f = jk
	goto bw
bu:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if je&8 == 0 {
		goto ay
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	dH = jf
	goto bv
bx:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aD
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dO, jo)
	a = m.M
	if jp != 0 {
		goto bE
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dP
	g = dP
	h = aN
	goto a
aD:
	ca = Fn10065(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	if ca == 0 {
		g = br
		h = aN
		goto a
	}
	aP = ca
	goto bz
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
D:
	g = 0
	h = c8
	goto a
bA:
	jw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[664])))
	jx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d9 == 0 {
		goto bF
	}
	jy = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, j, d8)
	a = m.M
	Z = jy
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	ea = 309
	if Z == 0 {
		c8 = ea
		goto D
	}
	eb = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[665])))
	ec = Fn10192(m, Z, jB)
	a = m.M
	if ec < eb {
		g = eb
		h = ea
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	if ec == cf {
		goto aF
	}
	av = m.Env.PyObject_Repr(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = av
	ef = 310
	if av == 0 {
		g = cf
		h = ef
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	cg = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jC
	eg = b + 236
	bs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[667])))
	ch = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[661])))
	if ch != jD {
		goto bH
	}
	eh = 24
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(bs+eh)))
	if ei == 0 {
		goto aG
	}
	jG = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, eg, -2147483646, 0)
	a = m.M
	aw = jG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	if aw != 0 {
		goto bK
	}
	ci = 0
	ib = ci
	ic = ci
	id = el
	ie = ci
	ig = ef
	goto bD
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dX + 1
bL:
	dY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dY + 1
bM:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	d1 = b + 232
	aR = cc
	ce = cd
	d2 = 2
	goto bC
bF:
	jz = m.Env.PyObject_GetAttr(m, j, d8)
	a = m.M
	Z = jz
	goto bG
aF:
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jI != 0 {
		goto bN
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cj
	aS = 314
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[668])))
	R = Fn10043(m, jK)
	a = m.M
	if R == cj {
		g = cj
		h = aS
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jM = m.G32
	if jL == jM {
		goto bO
	}
	es = b + 236
	aT = R
	cm = 0
	et = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jO
	eu = 0
	ax = Fn10046(m, aT, es, et, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn10029(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	if ax == 0 {
		c8 = aS
		goto D
	}
	ay = 0
	Fn10099(m, ax, ay, ay, ay)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		aF = ay
		bg = aS
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	if ey != 0 {
		aF = ay
		bg = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = ay
	h = aS
	goto a
aG:
	jH = m.Env.PyObject_VectorcallDict(m, bs, eg, int32(-2147483646), int32(0))
	a = m.M
	aw = jH
	goto bJ
bH:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+85)))
	if jE&8 == 0 {
		goto aG
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	eh = jF
	goto bI
bK:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aF
bN:
	cn = b + 236
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	co = jP
bQ:
	aa = *(*int32)(unsafe.Add(a, uint32(co)))
	if aa == 0 {
		goto bR
	}
	jQ = m.G5
	if aa != jQ {
		goto bS
	}
bR:
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ez != 0 {
		co = ez
		goto bQ
	}
	cp = 0
	ab = cp
	o = cp
	s = cp
bT:
	eC = 0
	t = m.Env.PyUnicode_Split(m, f, eC, int32(2))
	a = m.M
	if t == eC {
		goto bU
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jS = m.G11
	if eD == jS {
		goto bV
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jT
	jU = m.G16
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eE+29047, b+160)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
G:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	ke = m.G34
	bt = 317
	if e7 == e6 {
		z = bt
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ac == S {
		goto H
	}
	kf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kf)+84))
	if e8&67108864 == 0 {
		goto bW
	}
	kg = Fn10073(m, ac, S)
	a = m.M
	cw = kg
aL:
	if cw == 0 {
		z = bt
		goto c
	}
H:
	fd = m.G1
	Fn10062(m, fd+15233, 317, fd+1036)
	a = m.M
	Fn10164(m, aU, b+248, b+244, b+252)
	a = m.M
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = ko
bX:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto bY
	}
	kp = m.G5
	if ae != kp {
		goto bZ
	}
bY:
	fe = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fe != 0 {
		cx = fe
		goto bX
	}
	cy = 0
	af = cy
	p = cy
	u = cy
b0:
	fh = 0
	x = m.Env.PyUnicode_Split(m, f, fh, int32(1))
	a = m.M
	if x == fh {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = m.G11
	if fi == kr {
		goto b1
	}
	fj = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ks
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, fj+29047, b+96)
	a = m.M
I:
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto j
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto j
	}
	fH = x
b2:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	kN = m.G34
	if aY == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = *(*int32)(unsafe.Add(a, uint32(kN)))
	if ag != T {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = 0
	bv = aY
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fO {
		goto J
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fP
	if fP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	kY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[670])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fQ {
		aZ = cF
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fQ + 1
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[670])))
	aZ = k0
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = af
	if bw == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fS {
		goto K
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fT
	if fT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fW = 0
	if u != 0 {
		goto b6
	}
	B = 0
	C = fW
	D = aZ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bB == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bC == gi {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
N:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gl
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bD == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	gp = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = ab
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if bE == gq {
		goto P
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto Q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gu
	if gu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if s == 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gx = B
	gy = C
	gz = D
b7:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = gx
	n = gy
	e = gz
	q = f
f:
	k1 = m.G5
	if e != k1 {
		goto b8
	}
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA + 56363
	k2 = m.G4
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gA+107182, c)
	a = m.M
	k5 = m.G5
	bd = 0
	be = k5
	bf = 325
n:
	L = 0
	N = bd
	O = c
	aG = d
	aH = n
	aI = be
	aJ = bf
	aK = q
	goto h
bO:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo + 1
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep + 1
ca:
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	es = b + 232
	aT = ck
	cm = cl
	et = 2
	goto bP
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eB + 1
cc:
	jR = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	o = cq
	s = jR
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto F
bV:
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aV == 3 {
		goto cd
	}
	if aV < 4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	jX = m.G1
	jY = m.G34
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+107006, b+128)
	a = m.M
	goto E
cd:
	eH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		cr = eH
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eI + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = j4
cf:
	F = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		eK = cr
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = j5
cg:
	w = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G33
	if eO == j6 {
		goto ci
	}
	j7 = m.G5
	if v != j7 {
		eW = eO
		goto aO
	}
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j8 = m.G33
	if eP == j8 {
		goto cj
	}
	j9 = m.G5
	if w != j9 {
		eW = eP
		goto aO
	}
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cs
	if o == cs {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if ab == 0 {
		goto S
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	if s == 0 {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV == 0 {
		gx = F
		gy = w
		gz = v
		goto b7
	}
	c = b
	d = F
	n = w
	e = v
	q = f
	goto f
ce:
	if aV < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	eF = m.G1
	if aV == 1 {
		goto ck
	}
	eG = 29282
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF + eG
	j1 = m.G34
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, eF+55781, b+144)
	a = m.M
	goto E
ck:
	eG = 107542
	goto cl
aO:
	eX = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ka
	kb = m.G16
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+29047, b+112)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aQ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto G
aR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = gd
	C = ge
	D = gf
	goto e
cm:
	gc = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gc
	bA = 0
	if gc != 0 {
		B = bA
		C = bA
		D = aZ
		goto e
	}
	gd = bA
	ge = bA
	gf = aZ
	goto aR
c:
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ab
	if bz == 0 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f8 {
		goto U
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	a0 = 0
	if s == a0 {
		g = a0
		h = z
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ga {
		g = a0
		h = z
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gb
	if gb != 0 {
		g = a0
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = a0
	h = z
	goto a
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto o
	}
	if -1 < e8 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if kj&1073741824 == 0 {
		goto o
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if kk&64 == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if e9 < 1 {
		z = bt
		goto c
	}
	cu = ct + 16
	fa = e9
co:
	kl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if kl == S {
		goto H
	}
	fb = fa + -1
	if fb == 0 {
		z = bt
		goto c
	}
	cu = cu + 4
	fa = fb
	goto co
o:
	kn = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	cw = kn
	goto aL
cn:
	cv = ac
cp:
	if cv == 0 {
		goto cq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fc != S {
		cv = fc
		goto cp
	}
	goto H
cq:
	km = m.G23
	cw = base.B2i32(S == km)
	goto aL
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ff + 1
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cs:
	kq = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	p = cz
	u = kq
	goto b0
b1:
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aW == 2 {
		goto ct
	}
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kw = m.G1
	kx = m.G34
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+107006, b+64)
	a = m.M
	goto I
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		fo = fm
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
	kD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = kD
cv:
	G = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fp + 1
cw:
	fq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kE = m.G33
	if fs == kE {
		goto cx
	}
	kF = m.G5
	if y != kF {
		goto cy
	}
cx:
	kG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[670])))
	ft = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ft {
		aX = cA
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ft + 1
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[670])))
	aX = kI
cz:
	if p == 0 {
		goto V
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		goto V
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if af == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if u == 0 {
		B = G
		C = aX
		D = y
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		B = G
		C = aX
		D = y
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz == 0 {
		gd = G
		ge = aX
		gf = y
		goto aR
	}
	B = G
	C = aX
	D = y
	goto e
cu:
	if aW < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	fk = m.G1
	if aW == 1 {
		goto cA
	}
	fl = 29282
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk + fl
	kA = m.G34
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, fk+55781, b+80)
	a = m.M
	goto I
cA:
	fl = 107542
	goto cB
cy:
	fA = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	kK = m.G16
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, fA+29047, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fB {
		goto aT
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fC
	if fC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto j
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto j
	}
	fH = y
	goto b2
m:
	fY = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = af
	if bx == 0 {
		goto X
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto X
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	by = 320
	if u == 0 {
		z = by
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		z = by
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		z = by
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = by
	goto c
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if fI&67108864 == 0 {
		goto cC
	}
	kP = Fn10073(m, ag, T)
	a = m.M
	cE = kP
aU:
	if cE == 0 {
		goto m
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	bu = kX
aV:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = fN
	if bu == fN {
		goto J
	}
	bv = bu
	goto b4
cC:
	kQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+84))
	if -1 < kR {
		goto p
	}
	if -1 < fI {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if kS&1073741824 == 0 {
		goto p
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if kT&64 == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cB == 0 {
		goto cD
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if fJ < 1 {
		goto m
	}
	cC = cB + 16
	fK = fJ
cE:
	kU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if kU == T {
		bu = aY
		goto aV
	}
	fL = fK + -1
	if fL == 0 {
		goto m
	}
	cC = cC + 4
	fK = fL
	goto cE
p:
	kW = m.Env.PyErr_GivenExceptionMatches(m, ag, T)
	a = m.M
	cE = kW
	goto aU
cD:
	cD = ag
cF:
	if cD == 0 {
		goto cG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if fM != T {
		cD = fM
		goto cF
	}
	bu = aY
	goto aV
cG:
	kV = m.G23
	cE = base.B2i32(T == kV)
	goto aU
b6:
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if fX <= 1073741823 {
		goto cm
	}
	B = 0
	C = fW
	D = aZ
	goto e
b8:
	k6 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[671])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+87)))
	if k8&4 == 0 {
		goto cH
	}
	k9 = Fn10193(m, e, cG)
	a = m.M
	gB = k9
cI:
	gC = 0
	switch gB + 1 {
	case 0:
		L = gC
		N = gC
		O = c
		aG = d
		aH = n
		aI = e
		aJ = 325
		aK = q
		goto h
	case 1:
		goto cJ
	default:
	}
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cM = lh
cK:
	ai = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ai == 0 {
		goto cL
	}
	li = m.G5
	if ai != li {
		goto cM
	}
cL:
	gR = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gR != 0 {
		cM = gR
		goto cK
	}
	cN = 0
	aB = cN
	I = cN
	J = cN
cN:
	if d != 0 {
		goto cO
	}
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU + 15264
	lk = m.G43
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, gU+10711, c+16)
	a = m.M
	ak = 331
	al = 0
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if bM == 0 {
		A = ak
		E = al
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ht {
		A = ak
		E = al
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hu
	if hu != 0 {
		A = ak
		E = al
		goto g
	}
	hv = bM
	hw = ak
	hx = al
cP:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	A = hw
	E = hx
g:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bN == hy {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = hB
	bO = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if bO == hB {
		goto ab
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lG = m.G34
	if hF == hE {
		r = A
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	W = *(*int32)(unsafe.Add(a, uint32(lG)))
	if am == W {
		goto ac
	}
	lH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if hG&67108864 == 0 {
		goto cQ
	}
	lI = Fn10073(m, am, W)
	a = m.M
	c3 = lI
aW:
	if c3 == 0 {
		r = A
		goto b
	}
ac:
	bP = m.G1
	Fn10062(m, bP+15233, A, bP+1036)
	a = m.M
	Fn10164(m, bJ, c+252, c+244, c+248)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[656])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[672])))
	lR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c4, lR)
	a = m.M
	if a5 == 0 {
		goto cR
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hL {
		K = a5
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hL + 1
	K = a5
aX:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cS
	}
	X = 0
	an = K
	bQ = -2147483647
	bR = cn
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = X
	hS = 0
	a8 = Fn10046(m, an, bR, bQ, hS)
	a = m.M
	if X == hS {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	hV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hV {
		goto aY
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hW
	if hW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bS = 335
	if a8 == 0 {
		r = bS
		goto b
	}
	c7 = 0
	Fn10099(m, a8, c7, c7, c7)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hX {
		r = bS
		goto b
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hY
	if hY != 0 {
		r = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	r = bS
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aB
	if bT == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
af:
	if J == 0 {
		goto ag
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto ag
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	a9 = 0
	if I == a9 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h4 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h5
	if h5 != 0 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ba = a9
	bb = r
	bc = E
q:
	h6 = 0
	h7 = ba
	h8 = n
	h9 = bb
	ia = bc
cT:
	L = h6
	N = h7
	O = c
	aG = ia
	aH = h8
	aI = e
	aJ = h9
	aK = q
	goto h
cH:
	la = m.Env.PyUnicode_Tailmatch(m, e, cG, int32(0), int32(2147483647), int32(-1))
	a = m.M
	gB = la
	goto cI
cJ:
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + 1
cU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cH
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	a1 = m.Env.PyObject_VectorcallMethod(m, lc, c+232, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = a1
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	if a1 == 0 {
		bd = cH
		be = e
		bf = 326
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bF
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[672])))
	H = Fn10043(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = H
	cI = 327
	if H == bF {
		bd = bF
		be = e
		bf = cI
		goto n
	}
	lf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lg = m.G32
	if lf == lg {
		goto cV
	}
	a3 = 0
	ah = H
	bG = -2147483647
	bH = cn
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = a3
	gM = 0
	aA = Fn10046(m, ah, bH, bG, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aA
	Fn10029(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cL
	if aA == cL {
		bd = cL
		be = e
		bf = cI
		goto n
	}
	bI = 0
	Fn10099(m, aA, bI, bI, bI)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	bd = bI
	be = e
	bf = cI
	goto n
cV:
	az = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gI {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gI + 1
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = az
	cJ = 2
	cK = c + 232
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a3 = a2
	ah = az
	bG = cJ
	bH = cK
	goto ah
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS + 1
cY:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
cZ:
	lj = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aB = ai
	I = lj
	J = cO
	goto cN
cO:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lo = m.G27
	if ln != lo {
		goto c0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gV + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	i = d
c2:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[674])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = gY
	gZ = 332
	g0 = Fn10194(m, i, lq)
	a = m.M
	if g0 < gY {
		ak = gZ
		al = i
		goto Z
	}
	if g0 != 0 {
		goto a4
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[675])))
	g1 = Fn10192(m, i, ls)
	a = m.M
	if g1 < 0 {
		ak = gZ
		al = i
		goto Z
	}
	if g1 != 0 {
		goto a4
	}
	if J == 0 {
		goto ai
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aB == 0 {
		goto aj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if I == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if n != 0 {
		goto c3
	}
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g8 + 47876
	lt = m.G43
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, g8+10711, c+32)
	a = m.M
	cQ = 0
	h6 = cQ
	h7 = cQ
	h8 = cQ
	h9 = 336
	ia = i
	goto cT
c0:
	cP = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cP
	if cP != 0 {
		i = cP
		goto c2
	}
	A = 331
	E = d
	goto g
al:
	ak = 333
	al = i
	goto Z
a5:
	lE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lF = m.G32
	if lE == lF {
		goto c4
	}
	V = 0
	aj = U
	bK = -2147483647
	bL = cn
am:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = V
	hk = 0
	aE = Fn10046(m, aj, bL, bK, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aE
	if V == hk {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hp
	if aE == hp {
		goto al
	}
	cZ = 0
	Fn10099(m, aE, cZ, cZ, cZ)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hq <= 1073741823 {
		goto c5
	}
	A = 333
	E = i
	goto g
c3:
	cT = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cT
	if cT != 0 {
		goto c6
	}
	ba = 0
	bb = 336
	bc = i
	goto q
a4:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g9
	ha = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[656])))
	cR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[672])))
	lx = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cR, lx)
	a = m.M
	if a4 == g9 {
		goto c7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = a4
	U = a4
	goto a5
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a7
	}
	ly = m.G20
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, hc, lz)
	a = m.M
	if lA != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	goto al
a7:
	cS = Fn10065(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cS
	if cS != 0 {
		U = cS
		goto a5
	}
	goto al
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		cU = cT
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hd + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cU = lB
da:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = e
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		cV = cU
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
	lC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cV = lC
db:
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = i
	hf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hf {
		cW = cV
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hf + 1
	lD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cW = lD
dc:
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	bh = cW
	aL = c
	bi = i
	bj = n
	bk = e
	bl = q
	goto bc
c4:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg + 1
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hh + 1
de:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = aD
	cX = 2
	cY = c + 232
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	aj = aD
	bK = cX
	bL = cY
	goto am
c5:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hr
	hs = 333
	if hr != 0 {
		A = hs
		E = i
		goto g
	}
	hv = aE
	hw = hs
	hx = i
	goto cP
cQ:
	lJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+84))
	if -1 < lK {
		goto r
	}
	if -1 < hG {
		goto r
	}
	lL = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lL&1073741824 == 0 {
		goto r
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if lM&64 == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if c0 == 0 {
		goto df
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if hH < 1 {
		r = A
		goto b
	}
	hI = hH
	c1 = c0 + 16
dg:
	lN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if lN == W {
		goto ac
	}
	hJ = hI + -1
	if hJ == 0 {
		r = A
		goto b
	}
	hI = hJ
	c1 = c1 + 4
	goto dg
r:
	lP = m.Env.PyErr_GivenExceptionMatches(m, am, W)
	a = m.M
	c3 = lP
	goto aW
df:
	c2 = am
dh:
	if c2 == 0 {
		goto di
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if hK != W {
		c2 = hK
		goto dh
	}
	goto ac
di:
	lO = m.G23
	c3 = base.B2i32(W == lO)
	goto aW
cR:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto a8
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hM, lT)
	a = m.M
	if lU != 0 {
		goto dj
	}
	r = 335
	goto b
a8:
	hN = Fn10065(m, c4)
	a = m.M
	if hN != 0 {
		K = hN
		goto aX
	}
	r = 335
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cS:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hO {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hO + 1
dk:
	hP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hP {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hP + 1
dl:
	c5 = 2
	c6 = c + 232
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	X = a7
	an = a6
	bQ = c5
	bR = c6
	goto ad
}
