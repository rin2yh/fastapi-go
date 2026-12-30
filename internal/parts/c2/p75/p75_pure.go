//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p74"
	"unsafe"
)

func Fn736(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, W, S, aR, aS, aT, aU, X, y, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, Y, z, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, Z, K, bf, bg, bh, bi, bj, aa, n, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, ab, J, bv, bw, bx, by, bz, ac, F, bA int32
	var bB, bC, bD, bE, bF, bG, bH, ad, L, bI, bJ, bK, bL, bM, ae, N int32
	var bN, bO, bP, bQ, bR, af, O, bS, bT, bU, bV, bW, ag, d, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ah, D, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ai, A, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, aj, B, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, ak int32
	var o, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, al, p, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, am, C, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, an, q, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, ao, r, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, ap int32
	var G, dw, dx, dy, dz, dA, dB, dC, dD, aq, H, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, ar, s, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var as, t, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, at, e, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, au, f, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, av, u, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, aw, g, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, ax, h, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, ay, v, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, az int32
	var w, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aA, x, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, aB, i, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, aC, j, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, aD, k, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, aE, l, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, aF, E, gp, gq, gr, gs, gt, gu, gv, gw, gx, aG, I, gy, gz int32
	var aH, gA, gB, gC, gD, gE, aI, P, gF, gG, gH, gI, gJ, aJ, Q, gK int32
	var gL, gM, gN, gO, aK, aL, aM, T, aN, U, aO, aP, R int32
	var gP int64
	aQ = m.G0
	b = aQ - 208
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		R = V
		goto b
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	S = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	X = Fn751(m, b+156, b+160, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = X
	if X == W {
		goto a
	}
	y = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	Y = Fn751(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	Z = Fn751(m, b+148, b+160, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = Z
	if Z == 0 {
		goto a
	}
	K = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	aa = Fn751(m, b+144, b+160, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21]))) = aa
	if aa == 0 {
		goto a
	}
	n = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	ab = Fn751(m, b+140, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = ab
	if ab == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	gP = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(gP, int64(32))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[1])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	ac = Fn751(m, b+136, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	ad = Fn751(m, b+132, b+160, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32]))) = ad
	if ad == 0 {
		goto a
	}
	L = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[6])))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	ae = Fn751(m, b+128, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))) = ae
	if ae == 0 {
		goto a
	}
	N = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	af = Fn751(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))) = af
	if af == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	ag = Fn751(m, b+120, b+160, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[41]))) = ag
	if ag == 0 {
		goto a
	}
	d = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	ah = Fn751(m, b+116, b+160, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = ah
	if ah == 0 {
		goto a
	}
	D = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[1])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	ai = Fn751(m, b+112, b+160, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))) = ai
	if ai == 0 {
		goto a
	}
	A = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[62])))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	aj = Fn751(m, b+108, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[64]))) = aj
	if aj == 0 {
		goto a
	}
	B = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[1])))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	ak = Fn751(m, b+104, b+160, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[67]))) = ak
	if ak == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	al = Fn751(m, b+100, b+160, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = al
	if al == 0 {
		goto a
	}
	p = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	am = Fn751(m, b+96, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))) = am
	if am == 0 {
		goto a
	}
	C = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	an = Fn751(m, b+92, b+160, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81]))) = an
	if an == 0 {
		goto a
	}
	q = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = de
	df = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	dj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[70])))
	dk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	ao = Fn751(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	ap = Fn751(m, b+84, b+160, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))) = ap
	if ap == 0 {
		goto a
	}
	G = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	dC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	aq = Fn751(m, b+80, b+160, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90]))) = aq
	if aq == 0 {
		goto a
	}
	H = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	ar = Fn751(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	dU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	dV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	dW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	as = Fn751(m, b+72, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = as
	if as == 0 {
		goto a
	}
	t = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d7
	at = Fn751(m, b+68, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = at
	if at == 0 {
		goto a
	}
	e = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	au = Fn751(m, b+64, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = au
	if au == 0 {
		goto a
	}
	f = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = em
	en = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	av = Fn751(m, b+60, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	aw = Fn751(m, b+56, b+160, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = aw
	if aw == 0 {
		goto a
	}
	g = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	ax = Fn751(m, b+52, b+160, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e4
	ay = Fn751(m, b+48, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	ff = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	az = Fn751(m, b+44, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = az
	if az == 0 {
		goto a
	}
	w = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	fo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	fp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	fq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	aA = Fn751(m, b+40, b+160, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124]))) = aA
	if aA == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	fz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	fA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fB
	aB = Fn751(m, b+36, b+160, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127]))) = aB
	if aB == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fN
	aC = Fn751(m, b+32, b+160, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	aD = Fn751(m, b+28, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = aD
	if aD == 0 {
		goto a
	}
	k = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	aE = Fn751(m, b+24, b+160, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))) = aE
	if aE == 0 {
		goto a
	}
	l = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gn
	aF = Fn751(m, b+20, b+160, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	gw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	gx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	aG = Fn751(m, b+16, b+160, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142]))) = aG
	if aG == 0 {
		goto a
	}
	I = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gz
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	gE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	aI = Fn751(m, b+12, b+160, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148]))) = aI
	if aI == 0 {
		goto a
	}
	P = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	gI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151])))
	aJ = Fn751(m, b+8, b+160, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[152]))) = aJ
	if aJ == 0 {
		goto a
	}
	Q = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	gN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	gO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	aK = Fn751(m, b+4, b+160, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		R = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	R = T
b:
	m.G0 = b + 208
	return R
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		R = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		R = U
		goto b
	}
	aP = U
	goto c
}
func Fn2906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f4, b, cV, f5, bp, cW, cd, cX, ce, cY, cf, f6, f7, cg, cZ, ch int32
	var c0, bq, f8, f9, ga, ci, gb, gc, c1, cj, ck, c2, gd, c3, c4, cl int32
	var W, X, ge, gf, gg, gh, c5, gi, c6, H, D, gj, c7, gk, gl, B int32
	var c8, k, br, c9, gm, gn, da, l, db, cm, dc, dd, de, cn, df, gp int32
	var gq, dg, dh, bs, di, gr, co, bt, dj, gs, dk, cp, dl, dm, aD, gt int32
	var gu, gv, gw, cq, dn, do, dp, gx, gy, gz, bu, dq, bv, dr, cr, ds int32
	var dt, du, dv, cs, aE, aF, aG, dw, dx, x, dy, dz, gA, gB, bw, Y int32
	var dA, gC, Z, gD, aH, dB, gE, gF, aI, dC, dD, dE, dF, dG, dH, c int32
	var d, j, gG, gH, gI, gJ, dI, dJ, dK, gK, gL, gM, gN, dL, dM, dN int32
	var bx, gO, gP, dO, gQ, gR, aJ, by, dP, dQ, dR, I, gS, dS, gT, dT int32
	var gU, gV, E, dU, dV, dW, dX, dY, gW, dZ, gX, d0, gY, gZ, i, d1 int32
	var d2, g0, d3, g1, d4, g2, g3, F, g4, d5, g5, d6, g6, g7, h, ct int32
	var d7, d8, g8, g9, ha, hb, d9, ea, eb, ec, hc, hd, ed, ee, ef, eg int32
	var eh, ei, f, g, ej, he, hf, bz, z, ek, el, cu, em, hg, hh, en int32
	var eo, ep, bA, hi, eq, hj, bB, cv, bC, bD, er, y, bE, aK, w, A int32
	var hk, hl, es, hm, cw, et, cx, eu, cy, ev, cz, ew, ex, hn, ho, hp int32
	var ey, ez, eA, eB, hq, eC, hr, hs, C, eD, eE, ht, hu, eF, eG, hv int32
	var hw, hx, hy, eH, eI, eJ, eK, eL, hz, hA, hB, eM, J, hC, eN, bF int32
	var hD, hE, hF, eO, aa, eP, eQ, hG, hH, aL, eR, eS, eT, eU, hI, hJ int32
	var aM, eV, eW, eX, cA, eY, eZ, e0, e, K, e1, e2, hK, hL, hM, hN int32
	var e3, e4, hO, e5, hP, hQ, hR, hS, aN, cB, e6, e7, hT, e8, hU, hV int32
	var hW, hX, hY, e9, hZ, fa, h0, aO, h1, fb, h2, cC, fc, h3, h4, bG int32
	var bH, fd, fe, bI, bJ, bK, bL, bM, ff, aP, aQ, aR, aS, aT, fg, cD int32
	var cE, cF, fh, fi, h5, h6, h7, h8, h9, ab, cG, cH, fj, fk, fl, fm int32
	var fn, fo, cI, fp, fq, fr, fs, ft, fu, fv, fw, fx, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, cJ, fy, fz, am, an, ao, ap, aq, ar, as int32
	var at, au, av, cK, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, fA int32
	var fB, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, fC, fD, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, fE, fF, L, N, O, P, Q int32
	var R, S, T, U, V, fG, fH, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, n, o, p, q, r, s, t, u, v, fI, G, aw, ax, ay, az int32
	var aA, aB, aC, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, b8 int32
	var fV, fW, b9, fX, fY, bm, ca, ia, ib, ic, cb, fZ, f0, cc, f1, f2 int32
	var f3, bn, bo int32
	var id int64
	_, _, _, _, _ = ga, gw, gz, h9, ic
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f5
	id = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = id
	if l3 == 0 {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto K
	}
	cW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto L
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 46659
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 27185
	f8 = m.G10
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, bq+122245, b+48)
	a = m.M
f:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cc == 0 {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f1 {
		goto q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = f2
	if f2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
q:
	f3 = m.G1
	Fn2709(m, f3+46642, 303, f3+4148)
	a = m.M
	bn = b
	bo = 0
g:
	m.G0 = bn + 128
	return bo
e:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cb == 0 {
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fZ {
		goto f
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = f0
	if f0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 46659
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 27185
	ia = m.G10
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, ca+122245, b+80)
	a = m.M
	goto e
aB:
	bm = W + 2
	goto c
aC:
	bm = W + 3
	goto c
h:
	gi = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[159])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if c7 == 0 {
		goto aD
	}
	gk = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, D, c6)
	a = m.M
	B = gk
aE:
	c8 = 313
	k = 0
	if B != 0 {
		goto aF
	}
	br = 0
	aP = c8
	aQ = br
	aR = br
	aS = br
	aT = br
i:
	fg = 0
	n = b
	o = fg
	p = aP
	q = k
	r = aQ
	s = aR
	t = aS
	u = aT
	v = fg
a:
	fI = m.G1
	Fn2709(m, fI+46642, p, fI+4148)
	a = m.M
	G = n
	aw = o
	ax = q
	ay = r
	az = s
	aA = t
	aB = u
	aC = v
M:
	if ay == 0 {
		goto r
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fJ {
		goto r
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fK
	if fK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fL {
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fM
	if fM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fN {
		goto t
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fO
	if fO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if aB == 0 {
		goto u
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto u
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		goto v
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aw == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if b8 == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if b9 == 0 {
		bn = G
		bo = ax
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fX {
		bn = G
		bo = ax
		goto g
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fY
	if fY != 0 {
		bn = G
		bo = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = G
	bo = ax
	goto g
N:
	c1 = (2 - l2) & 3
	if c1 == 0 {
		cl = l2
		goto aG
	}
	cj = l2
	ck = b + 104 + l2<<2
	c2 = c1
aH:
	gd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if gd == 0 {
		bm = cj
		goto c
	}
	c3 = cj + 1
	c4 = c2 + -1
	if c4 != 0 {
		cj = c3
		ck = ck + 4
		c2 = c4
		goto aH
	}
	cl = c3
aG:
	if uint32(l2+1) < 3 {
		goto h
	}
	W = cl
	X = b + 104 + cl<<2
aI:
	ge = *(*int32)(unsafe.Add(a, uint32(X)))
	if ge == 0 {
		bm = W
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if gf != 0 {
		goto aJ
	}
	bm = W + 1
	goto c
ay:
	ci = 0
	gb = m.G1
	gc = Fn2835(m, l3, cW, b+112, ci, b+104, l2, bp, gb+46659, ci)
	a = m.M
	if gc < ci {
		goto e
	}
	goto N
K:
	if l2 != 2 {
		goto aA
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cZ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = cZ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	goto h
L:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cY + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = 0
	f6 = m.G1
	f7 = Fn2835(m, l3, cW, b+112, cf, b+104, l2, bp, f6+46659, cf)
	a = m.M
	if f7 < cf {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto N
az:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cX + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	goto L
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if gg == 0 {
		goto aB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if gh == 0 {
		goto aC
	}
	c5 = W + 4
	if c5 != 2 {
		W = c5
		X = X + 16
		goto aI
	}
	goto h
aD:
	gl = m.Env.PyObject_GetAttr(m, D, c6)
	a = m.M
	B = gl
	goto aE
y:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	n = cL
	o = cM
	p = cN
	q = cP
	r = cQ
	s = cR
	t = cS
	u = cT
	v = cU
	goto a
j:
	if O != 0 {
		goto aO
	}
	n = L
	o = V
	p = N
	q = P
	r = Q
	s = R
	t = S
	u = T
	v = U
	goto a
z:
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		L = b
		N = be
		O = bf
		P = k
		Q = bg
		R = bh
		S = bi
		T = bj
		U = bk
		V = bl
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		L = b
		N = be
		O = bf
		P = k
		Q = bg
		R = bh
		S = bi
		T = bj
		U = bk
		V = bl
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = b
	N = be
	O = bf
	P = k
	Q = bg
	R = bh
	S = bi
	T = bj
	U = bk
	V = bl
	goto j
k:
	if a4 == 0 {
		L = b
		N = a5
		O = a6
		P = k
		Q = a7
		R = a8
		S = a9
		T = ba
		U = bb
		V = bc
		goto j
	}
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	goto z
O:
	fC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fC {
		a4 = bY
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		a9 = b3
		ba = b4
		bb = b5
		bc = b7
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD
	if fD != 0 {
		a4 = bY
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		a9 = b3
		ba = b4
		bb = b5
		bc = b7
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	a4 = bY
	a5 = bZ
	a6 = b0
	a7 = b1
	a8 = b2
	a9 = b3
	ba = b4
	bb = b5
	bc = b7
	goto k
l:
	if a2 == 0 {
		a4 = aU
		a5 = aV
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = aZ
		ba = a0
		bb = a1
		bc = a3
		goto k
	}
	bY = aU
	bZ = aV
	b0 = aW
	b1 = aX
	b2 = aY
	b3 = aZ
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	goto O
P:
	fA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fA {
		aU = bN
		aV = bP
		aW = bQ
		aX = bR
		aY = bS
		aZ = bT
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fB
	if fB != 0 {
		aU = bN
		aV = bP
		aW = bQ
		aX = bR
		aY = bS
		aZ = bT
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aU = bN
	aV = bP
	aW = bQ
	aX = bR
	aY = bS
	aZ = bT
	a0 = bU
	a1 = bV
	a2 = bW
	a3 = bX
	goto l
d:
	cK = 0
	if an == cK {
		aU = am
		aV = ao
		aW = cK
		aX = ap
		aY = aq
		aZ = ar
		a0 = as
		a1 = at
		a2 = au
		a3 = av
		goto l
	}
	bN = am
	bO = an
	bP = ao
	bQ = cK
	bR = ap
	bS = aq
	bT = ar
	bU = as
	bV = at
	bW = au
	bX = av
	goto P
m:
	cJ = 0
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		am = ac
		an = ad
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		au = cJ
		av = al
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		am = ac
		an = ad
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		au = cJ
		av = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	am = ac
	an = ad
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	au = cJ
	av = al
	goto d
Q:
	fx = 0
	ac = fx
	ad = fx
	ae = fp
	af = fq
	ag = fr
	ah = fs
	ai = ft
	aj = fu
	ak = fv
	al = fw
	goto m
R:
	cI = 0
	fp = fk
	fq = fl
	fr = fm
	fs = fn
	ft = fo
	fu = cI
	fv = cI
	fw = cI
	goto Q
A:
	fj = 0
	fk = l
	fl = cG
	fm = cH
	fn = fj
	fo = fj
	goto R
B:
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	h5 = Fn2904(m)
	a = m.M
	if h5 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	h6 = m.G1
	h7 = m.G17
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+52540, b+32)
	a = m.M
aP:
	ab = 0
	am = ab
	an = cE
	ao = 313
	ap = 0
	aq = ab
	ar = ab
	as = ab
	at = ab
	au = Y
	av = ab
	goto d
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c9 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	da = 0
	l = m.Env.PyObject_VectorcallMethod(m, gn, b+112, int32(-2147483646), da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto C
	}
	cm = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		dd = cm
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto C
	}
	dd = dc
aR:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if l != 0 {
		goto aS
	}
	cn = 0
	dU = c8
	dV = cn
	dW = cn
	dX = cn
aT:
	dY = 0
	n = b
	o = dY
	p = dU
	q = k
	r = dV
	s = dW
	t = dX
	u = dY
	v = da
	goto a
T:
	aP = 314
	aQ = c
	aR = d
	aS = j
	aT = ff
	goto i
aU:
	gW = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[161])))
	gX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if d0 == 0 {
		goto aV
	}
	gY = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, E, dZ)
	a = m.M
	i = gY
aW:
	if i != 0 {
		goto aX
	}
	fk = E
	fl = 316
	fm = c
	fn = d
	fo = j
	goto R
aS:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gp = m.G29
	if df == gp {
		goto aY
	}
	gq = m.G28
	if df != gq {
		goto aZ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dg != 3 {
		aD = dg
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < di {
		co = dh
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = di + 1
	gr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	co = gr
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(co)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dj {
		dk = co
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dj + 1
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = gs
a1:
	cp = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if dl <= 1073741823 {
		dt = dl
		du = bs
		dv = bt
		cs = cp
		goto V
	}
	aE = bs
	aF = bt
	aG = cp
W:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		c = aE
		d = aF
		j = aG
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx == 0 {
		dE = l
		dF = aE
		dG = aF
		dH = aG
		goto X
	}
	c = aE
	d = aF
	j = aG
n:
	gG = m.G22
	if d == gG {
		goto Y
	}
	gH = m.G21
	if d == gH {
		goto Y
	}
	gI = m.G5
	if d != gI {
		goto a2
	}
Y:
	gJ = m.G22
	dK = base.B2i32(d == gJ)
a3:
	if dK != 0 {
		goto a4
	}
	gK = m.G22
	if c == gK {
		goto Z
	}
	gL = m.G21
	if c == gL {
		goto Z
	}
	gM = m.G5
	if c != gM {
		goto a5
	}
Z:
	gN = m.G22
	dN = base.B2i32(c == gN)
a6:
	if dN == 0 {
		goto a7
	}
a4:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gP
	dO = 315
	gQ = m.G48
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = Fn2720(m, gR, b+116, -2147483647, bx)
	a = m.M
	if aJ == bx {
		aP = dO
		aQ = c
		aR = d
		aS = j
		aT = bx
		goto i
	}
	by = 0
	Fn2757(m, aJ, by, by, by)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		aP = dO
		aQ = c
		aR = d
		aS = j
		aT = by
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	dR = 315
	I = 0
	if dQ == I {
		cL = b
		cM = I
		cN = dR
		cO = aJ
		cP = k
		cQ = c
		cR = d
		cS = j
		cT = I
		cU = I
		goto y
	}
	n = b
	o = I
	p = dR
	q = k
	r = c
	s = d
	t = j
	u = I
	v = I
	goto a
X:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	c = dF
	d = dG
	j = dH
	goto n
a8:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(gB)+112))
	Y = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Y != 0 {
		goto a9
	}
	dA = 0
	cD = gA + 27185
	cE = dA
	cF = dA
	goto B
ab:
	cG = 313
	cH = 0
	goto A
aZ:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto a8
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(cs))) = dt + 1
	aE = du
	aF = dv
	aG = cs
	goto W
ba:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr + 1
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ds {
		aE = bu
		aF = bv
		aG = cr
		goto W
	}
	dt = ds
	du = bu
	dv = bv
	cs = cr
	goto V
U:
	if aD < 4 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gt = m.G1
	gu = m.G17
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, gt+122329, b)
	a = m.M
	goto ab
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dm == 3 {
		goto ba
	}
	aD = dm
	goto U
bd:
	cq = 0
	dn = 313
	if aD < cq {
		cG = dn
		cH = cq
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	do = m.G1
	if aD == 1 {
		goto be
	}
	dp = 27185
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do + dp
	gx = m.G17
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, do+52540, b+16)
	a = m.M
	cG = dn
	cH = cq
	goto A
be:
	dp = 122704
	goto bf
a9:
	gC = m.G1
	Z = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z == 0 {
		cD = gC + 122704
		cE = 0
		cF = 1
		goto B
	}
	gD = m.G1
	aH = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aH == 0 {
		cD = gD + 27185
		cE = Z
		cF = 2
		goto B
	}
	dB = 0
	gE = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	gF = Fn2903(m, gE, 3)
	a = m.M
	if !(dB <= gF) {
		aI = 0
		bN = aH
		bO = Z
		bP = 313
		bQ = x
		bR = aI
		bS = aI
		bT = aI
		bU = aI
		bV = aI
		bW = Y
		bX = dB
		goto P
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(dC <= 1073741823) {
		c = Y
		d = Z
		j = aH
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dD
	if dD != 0 {
		c = Y
		d = Z
		j = aH
		goto n
	}
	dE = x
	dF = Y
	dG = Z
	dH = aH
	goto X
a2:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dJ < dI {
		ff = dI
		goto T
	}
	dK = dJ
	goto a3
a7:
	gS = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[159])))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dT == 0 {
		goto bg
	}
	gU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, D, dS)
	a = m.M
	E = gU
bh:
	if E != 0 {
		goto aU
	}
	dU = 316
	dV = c
	dW = d
	dX = j
	goto aT
a5:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dM < dL {
		ff = dL
		goto T
	}
	dN = dM
	goto a6
bg:
	gV = m.Env.PyObject_GetAttr(m, D, dS)
	a = m.M
	E = gV
	goto bh
aV:
	gZ = m.Env.PyObject_GetAttr(m, E, dZ)
	a = m.M
	i = gZ
	goto aW
aX:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	g0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[159])))
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d4 == 0 {
		goto bi
	}
	g2 = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, D, d3)
	a = m.M
	F = g2
bj:
	if F != 0 {
		goto bk
	}
	aP = 317
	aQ = c
	aR = d
	aS = j
	aT = i
	goto i
bi:
	g3 = m.Env.PyObject_GetAttr(m, D, d3)
	a = m.M
	F = g3
	goto bj
bk:
	g4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[163])))
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if d6 == 0 {
		goto bl
	}
	g6 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, F, d5)
	a = m.M
	h = g6
bm:
	if h != 0 {
		goto bn
	}
	ct = 0
	bd = F
	be = 317
	bf = ct
	bg = c
	bh = d
	bi = j
	bj = i
	bk = ct
	bl = ct
	goto z
bl:
	g7 = m.Env.PyObject_GetAttr(m, F, d5)
	a = m.M
	h = g7
	goto bm
bn:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d7 {
		goto ad
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d8
	if d8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	g8 = m.G22
	if h == g8 {
		goto ae
	}
	g9 = m.G21
	if h == g9 {
		goto ae
	}
	ha = m.G5
	if h != ha {
		goto bo
	}
ae:
	hb = m.G22
	eb = base.B2i32(h == hb)
bp:
	if eb == 0 {
		f = j
		goto af
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ed = 0
	ee = m.Env.PyObject_VectorcallMethod(m, hd, b+112, int32(-2147483645), ed)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if ee != 0 {
		goto br
	}
	n = b
	o = ed
	p = 319
	q = k
	r = c
	s = d
	t = j
	u = i
	v = h
	goto a
bo:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto bp
	}
	n = b
	o = d9
	p = 318
	q = k
	r = c
	s = d
	t = j
	u = i
	v = h
	goto a
af:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bs
	}
	n = b
	o = 0
	p = 320
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
br:
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto ah
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	f = ee
	goto af
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ej + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bz = 0
	z = m.Env.PyObject_VectorcallMethod(m, hf, b+112, int32(-2147483646), bz)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cu = 320
	if z == 0 {
		fp = g
		fq = cu
		fr = c
		fs = d
		ft = f
		fu = i
		fv = h
		fw = bz
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hg = m.G28
	if em == hg {
		goto bu
	}
	hh = m.G29
	if em != hh {
		goto bv
	}
bu:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if en <= 1073741823 {
		goto bw
	}
	y = z
	bE = 0
	aK = 0
D:
	w = 0
	A = bE
b:
	if aK != 0 {
		goto bx
	}
	hk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hl = m.G28
	es = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if hk != hl {
		goto by
	}
	if es <= A {
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(hm+A<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(cw)))
	if et < 1073741824 {
		cy = cw
		ev = et
		goto aj
	}
	cz = cw
ak:
	e = cz
	K = A + 1
bz:
	if w == 0 {
		goto E
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	hK = m.G22
	if e == hK {
		goto al
	}
	hL = m.G21
	if e == hL {
		goto al
	}
	hM = m.G5
	if e != hM {
		goto bA
	}
al:
	hN = m.G22
	e4 = base.B2i32(e == hN)
bB:
	if e4 == 0 {
		w = e
		A = K
		goto b
	}
	hO = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[166])))
	if e == e5 {
		w = e
		A = K
		goto b
	}
	hP = m.G5
	if e == hP {
		goto F
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hR = m.G26
	if hQ != hR {
		goto bC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hS != 1 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = aN & 32
	e6 = int32(uint32(aN)>>2) & 7
	if e6 == 1 {
		goto bD
	}
	if e6 != 2 {
		goto bE
	}
	if cB == 0 {
		goto bF
	}
	if aN&64 != 0 {
		goto bG
	}
	e7 = 28
bH:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(e+e7))))
	aO = hT
p:
	if aO == 46 {
		w = e
		A = K
		goto b
	}
F:
	h2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h2 <= cC {
		goto bI
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fc + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cC + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h3+cC<<2))) = e
	w = e
	A = K
	goto b
am:
	if 1073741823 < cv {
		y = bB
		bE = bC
		aK = bD
		goto D
	}
	er = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		y = bB
		bE = bC
		aK = bD
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	y = bB
	bE = bC
	aK = bD
	goto D
bv:
	bA = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bA != 0 {
		goto bK
	}
	ac = z
	ad = 0
	ae = g
	af = cu
	ag = c
	ah = d
	ai = f
	aj = i
	ak = h
	al = bz
	goto m
bw:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	ep = 0
	bB = z
	cv = eo
	bC = ep
	bD = ep
	goto am
bK:
	hi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	if eq == 0 {
		ac = z
		ad = bA
		ae = g
		af = cu
		ag = c
		ah = d
		ai = f
		aj = i
		ak = h
		al = bz
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	bB = bA
	cv = hj
	bC = -1
	bD = eq
	goto am
G:
	bM = 0
	if bJ == bM {
		am = bM
		an = bI
		ao = bK
		ap = c
		aq = d
		ar = f
		as = i
		at = h
		au = bM
		av = bL
		goto d
	}
	ac = bM
	ad = bI
	ae = bJ
	af = bK
	ag = c
	ah = d
	ai = f
	aj = i
	ak = h
	al = bL
	goto m
an:
	fd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ao:
	bI = y
	bJ = g
	bK = 320
	bL = 0
	goto G
H:
	if bG != 0 {
		bH = bG
		goto an
	}
	bI = y
	bJ = g
	bK = 320
	bL = 0
	goto G
o:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	if w == 0 {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	hq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hq == 0 {
		goto bL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	C = m.Env.PyObject_VectorcallMethod(m, hs, b+112, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		goto aq
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if C != 0 {
		goto bN
	}
	n = b
	o = g
	p = 323
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bx:
	ew = m.T0[aK].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ew != 0 {
		e = ew
		K = A
		goto bz
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto o
	}
	hn = m.G18
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn2747(m, ex, ho)
	a = m.M
	if hp != 0 {
		goto bO
	}
	bG = w
	goto H
aj:
	*(*int32)(unsafe.Add(a, uint32(cy))) = ev + 1
	cz = cy
	goto ak
by:
	if es <= A {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y+16+A<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eu {
		cz = cx
		goto ak
	}
	cy = cx
	ev = eu
	goto aj
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	hC = m.G1
	eN = 0
	bF = m.Env.PyObject_Repr(m, J)
	a = m.M
	if bF == eN {
		goto ar
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[168])))
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hF = m.G26
	if hE == hF {
		aa = bF
		goto bP
	}
	eO = Fn2859(m, bF, hD)
	a = m.M
	if eO == 0 {
		goto ar
	}
	aa = eO
bP:
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[169])))
	aL = m.Env.PyUnicode_Concat(m, hH, aa)
	a = m.M
	if aL != 0 {
		goto bQ
	}
	eR = 0
	bY = eR
	bZ = 322
	b0 = eR
	b1 = c
	b2 = d
	b3 = f
	b4 = i
	b5 = h
	b6 = aa
	b7 = g
	goto O
bN:
	hv = m.G22
	if C == hv {
		goto at
	}
	hw = m.G21
	if C == hw {
		goto at
	}
	hx = m.G5
	if C != hx {
		goto bR
	}
at:
	hy = m.G22
	eJ = base.B2i32(C == hy)
bS:
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
au:
	if eJ == 0 {
		goto av
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[170])))
	hB = Fn2860(m, g, hA)
	a = m.M
	if hB != -1 {
		goto av
	}
	n = b
	o = g
	p = 325
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bL:
	ht = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hu = m.G26
	if ht != hu {
		goto bT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		J = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eF + 1
	J = H
	goto J
bT:
	eG = m.Env.PyObject_Str(m, H)
	a = m.M
	if eG != 0 {
		J = eG
		goto J
	}
	n = b
	o = g
	p = 322
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bR:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bS
	}
	bI = eH
	bJ = C
	bK = 323
	bL = g
	goto G
av:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(eM <= 1073741823) {
		G = b
		aw = g
		ax = g
		ay = c
		az = d
		aA = f
		aB = i
		aC = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eM + 1
	G = b
	aw = g
	ax = g
	ay = c
	az = d
	aA = f
	aB = i
	aC = h
	goto M
ar:
	bd = J
	be = 322
	bf = eN
	bg = c
	bh = d
	bi = f
	bj = i
	bk = h
	bl = g
	goto z
bQ:
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto aw
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	hI = m.G17
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	aM = Fn2720(m, hJ, b+116, -2147483647, eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto ax
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	eX = 322
	if aM == 0 {
		n = b
		o = g
		p = eX
		q = k
		r = c
		s = d
		t = f
		u = i
		v = h
		goto a
	}
	cA = 0
	Fn2757(m, aM, cA, cA, cA)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		n = b
		o = g
		p = eX
		q = k
		r = c
		s = d
		t = f
		u = i
		v = h
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	e0 = 322
	if eZ == 0 {
		cL = b
		cM = g
		cN = e0
		cO = aM
		cP = k
		cQ = c
		cR = d
		cS = f
		cT = i
		cU = h
		goto y
	}
	n = b
	o = g
	p = e0
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bA:
	e3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if e3 < 0 {
		bG = e
		goto H
	}
	e4 = e3
	goto bB
bC:
	h1 = m.Env.PyObject_RichCompare(m, e, e5, int32(3))
	a = m.M
	fb = Fn2843(m, h1)
	a = m.M
	if fb < 0 {
		bG = e
		goto H
	}
	if fb == 0 {
		w = e
		A = K
		goto b
	}
	goto F
bE:
	if cB == 0 {
		goto bU
	}
	if aN&64 != 0 {
		goto bV
	}
	e9 = 28
bW:
	fa = e + e9
bX:
	h0 = *(*int32)(unsafe.Add(a, uint32(fa)))
	aO = h0
	goto p
bF:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
	aO = hY
	goto p
bD:
	if cB == 0 {
		goto bY
	}
	if aN&64 != 0 {
		goto bZ
	}
	e8 = 28
b0:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(e+e8))))
	aO = hU
	goto p
bG:
	e7 = 20
	goto bH
bY:
	hV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	aO = hW
	goto p
bZ:
	e8 = 20
	goto b0
bU:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fa = hZ
	goto bX
bV:
	e9 = 20
	goto bW
bI:
	h4 = m.Env.PyList_Append(m, g, e)
	a = m.M
	if h4 == 0 {
		w = e
		A = K
		goto b
	}
	bH = e
	goto an
aO:
	fG = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(fG <= 1073741823) {
		n = L
		o = V
		p = N
		q = P
		r = Q
		s = R
		t = S
		u = T
		v = U
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fH
	if fH != 0 {
		n = L
		o = V
		p = N
		q = P
		r = Q
		s = R
		t = S
		u = T
		v = U
		goto a
	}
	cL = L
	cM = V
	cN = N
	cO = O
	cP = P
	cQ = Q
	cR = R
	cS = S
	cT = T
	cU = U
	goto y
}
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fj, b, b3, bl, bm, b4, bn, b5, bo, fk, fl, b6, fm, b7, fn int32
	var b8, aC, fo, bp, fp, bq, b9, br, ca, fq, cb, fr, cc, aD, fs, ft int32
	var fu, B, cd, ce, f, fv, bs, fw, ab, cf, cg, fx, fy, fz, ch, q int32
	var fA, ci, fB, cj, fC, fD, z, ck, cl, fE, cm, fF, cn, fG, fH, N int32
	var ac, co, cp, fI, fJ, bt, bu, cq, cr, cs, ct, O, cu, ad, cv, cw int32
	var e, cx, cy, cz, cA, cB, cC, aE, cD, cE, fK, fL, cF, cG, aF, cH int32
	var fM, cI, bv, cJ, cK, ae, fN, fO, fP, fQ, bw, cL, cM, cN, fR, fS int32
	var fT, aG, cO, bx, cP, cQ, cR, by, af, ag, cS, cT, i, cU, cV, cW int32
	var fU, bz, F, ah, cX, fV, fW, bA, cY, cZ, c0, c1, c2, d, c, fX int32
	var fY, fZ, f0, c3, c4, c5, aH, f1, f2, c6, f3, f4, ai, bB, c7, c8 int32
	var c9, G, f5, f6, f7, f8, da, db, dc, f9, dd, aI, ga, gb, gc, de int32
	var P, gd, ge, aj, df, dg, dh, di, ak, dj, dk, bC, gf, gg, al, dl int32
	var dm, dn, bD, do, dp, dq, H, gh, gi, gj, gk, dr, ds, dt, aJ, gl int32
	var gm, du, gn, gp, am, bE, dv, dw, dx, I, gq, dy, gr, dz, gs, gt int32
	var r, dA, dB, dC, gu, gv, bF, s, dD, bG, dE, dF, dG, an, ao, dH int32
	var gw, ap, gx, gy, gz, bH, gA, gB, gC, gD, gE, gF, gG, gH, dI, dJ int32
	var aK, aL, aM, aN, bI, g, dK, dL, dM, gI, bJ, gJ, aq, dN, dO, gK int32
	var gL, gM, dP, t, gN, dQ, gO, dR, gP, gQ, A, dS, dT, gR, dU, gS int32
	var dV, gT, gU, C, dW, dX, gV, gW, bK, bL, dY, dZ, d0, d1, D, d2 int32
	var d3, J, gX, gY, K, d4, u, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var gZ, g0, ee, h, ef, eg, eh, ei, ej, g1, g2, ek, ar, el, em, g3 int32
	var g4, as, at, en, eo, bM, bN, ep, eq, E, aO, L, aP, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bO, aQ, bP, bQ, bR, bS int32
	var bT, eE, eF, Q, aR, aS, aT, aU, aV, aW, aX, R, eG, eH, eI, eJ int32
	var eK, g5, eL, eM, g6, g7, g8, aY, bU, bV, bW, bX, bY, bZ, b0, au int32
	var aZ, S, a0, a1, a2, a3, a4, a5, a6, eN, eO, T, U, V, W, X int32
	var Y, Z, aa, eP, eQ, eR, eS, a7, a8, a9, ba, bb, bc, bd, b1, v int32
	var w, x, y, eT, j, k, l, n, o, p, eU, av, aw, ax, ay, az int32
	var aA, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, be, e5, e6, bf, e7 int32
	var e8, bg, e9, fa, fb, bh, g9, ha, hb, bi, fc, fd, bj, fe, ff, bk int32
	var fg, fh, fi, aB int32
	var hc, hd int64
	_, _, _, _, _ = fu, fQ, fT, g8, hb
	b2 = 0
	fj = m.G0
	b = fj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	b3 = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hd
	if l3 == b2 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto l
	}
	if bl == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 72760
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 27185
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, aD+122245, b+48)
	a = m.M
e:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fg {
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fh
	if fh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	fi = m.G1
	Fn3186(m, fi+72714, 327, fi+2222)
	a = m.M
	aB = 0
f:
	m.G0 = b + 144
	return aB
l:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fc {
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fd
	if fd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh + 72760
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh + 27185
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bh+122245, b+80)
	a = m.M
	goto l
g:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[173])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	fw = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bs, fw)
	a = m.M
	if ab == 0 {
		goto au
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		q = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf + 1
	q = ab
H:
	fA = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[175])))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto av
	}
	fC = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, f, ci)
	a = m.M
	z = fC
aw:
	ck = 331
	cl = 0
	if z != 0 {
		goto ax
	}
	df = q
	dg = cl
	dh = ck
	di = 0
ay:
	ak = 0
	aZ = ak
	S = df
	a0 = ak
	a1 = dg
	a2 = ak
	a3 = ak
	a4 = dh
	a5 = di
	a6 = ak
o:
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		goto I
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	if eO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	T = aZ
	U = a2
	V = a0
	W = a1
	X = a3
	Y = a4
	Z = a5
	aa = a6
J:
	if T == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if X == 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eR {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		j = U
		k = V
		l = W
		n = Y
		o = Z
		p = aa
		goto a
	}
	a7 = U
	a8 = V
	a9 = W
	ba = X
	bb = Y
	bc = Z
	bd = aa
q:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	j = a7
	k = a8
	l = a9
	n = bb
	o = bc
	p = bd
a:
	eU = m.G1
	Fn3186(m, eU+72714, n, eU+2222)
	a = m.M
	av = j
	aw = 0
	ax = k
	ay = l
	az = o
	aA = p
az:
	if ay == 0 {
		goto r
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eW
	if eW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	eX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eZ {
		goto t
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e0
	if e0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	if av == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		aB = aw
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e9 {
		aB = aw
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fa
	if fa != 0 {
		aB = aw
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = aw
	goto f
D:
	if l2 != 2 {
		goto at
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	fq = m.G22
	cb = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < cb {
		goto aC
	}
	fr = m.G22
	*(*int32)(unsafe.Add(a, uint32(fr))) = cb + 1
aC:
	cc = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	B = cc
	goto g
E:
	bo = 0
	fk = m.G1
	fl = Fn3269(m, l3, l1+l2<<2, b+128, bo, b+112, l2, bl, fk+72760, bo)
	a = m.M
	if fl < bo {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 != 0 {
		aC = b6
		goto aD
	}
	fm = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < b7 {
		goto aE
	}
	fn = m.G22
	*(*int32)(unsafe.Add(a, uint32(fn))) = b7 + 1
aE:
	b8 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	aC = b8
aD:
	if 1 < uint32(l2) {
		B = aC
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fo == 0 {
		fb = l2
		goto G
	}
	bp = l2 + 1
	if bp == 2 {
		B = aC
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fp == 0 {
		fb = bp
		goto G
	}
	B = aC
	goto g
F:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto E
as:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto F
b:
	eT = 0
	j = eT
	k = eT
	l = v
	n = w
	o = x
	p = y
	goto a
K:
	b1 = 0
	v = b1
	w = 331
	x = b1
	y = b1
	goto b
au:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aH
	}
	fx = m.G13
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cg, fy)
	a = m.M
	if fz == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	ch = Fn3193(m, bs)
	a = m.M
	if ch == 0 {
		goto K
	}
	q = ch
	goto H
av:
	fD = m.Env.PyObject_GetAttr(m, f, ci)
	a = m.M
	z = fD
	goto aw
L:
	au = 0
	if bV == au {
		T = bU
		U = au
		V = au
		W = bW
		X = bX
		Y = bY
		Z = bZ
		aa = b0
		goto J
	}
	aZ = bU
	S = bV
	a0 = au
	a1 = bW
	a2 = au
	a3 = bX
	a4 = bY
	a5 = bZ
	a6 = b0
	goto o
M:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto N
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	g5 = Fn3272(m)
	a = m.M
	if g5 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	eL = m.G1
	if F != 0 {
		goto aJ
	}
	eM = 27185
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eL + eM
	g6 = m.G17
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eL+52540, b+32)
	a = m.M
aI:
	aY = 0
	bU = 0
	bV = F
	bW = aY
	bX = aY
	bY = 331
	bZ = aY
	b0 = aY
	goto L
h:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	bU = aR
	bV = aS
	bW = aU
	bX = aT
	bY = aV
	bZ = aW
	b0 = aX
	goto L
P:
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	Q = 0
	if bT == Q {
		T = bO
		U = Q
		V = Q
		W = bP
		X = Q
		Y = bQ
		Z = bR
		aa = bS
		goto J
	}
	aR = bO
	aS = Q
	aT = Q
	aU = bP
	aV = bQ
	aW = bR
	aX = bS
	R = bT
	goto h
c:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	dM = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[173])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[177])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bJ, gJ)
	a = m.M
	if aq == 0 {
		goto aL
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		t = aq
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dN + 1
	t = aq
S:
	gN = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[175])))
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dR == 0 {
		goto aM
	}
	gP = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, dQ)
	a = m.M
	A = gP
aN:
	dS = 339
	dT = 0
	if A != 0 {
		goto aO
	}
	eA = 0
	eB = dT
	eC = dS
	eD = t
aP:
	aR = eA
	aS = 0
	aT = eB
	aU = d
	aV = eC
	aW = c
	aX = g
	R = eD
	goto h
i:
	bI = 0
	bO = bI
	aQ = aK
	bP = aL
	bQ = aM
	bR = aN
	bS = bI
	bT = bI
	goto P
aQ:
	gw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[178])))
	gx = m.G5
	if ap != gx {
		goto aR
	}
	gy = m.G5
	gz = m.G22
	if s != gy {
		goto j
	}
	g = gz
	goto c
d:
	dH = 0
	j = dH
	k = an
	l = d
	n = ao
	o = c
	p = dH
	goto a
aS:
	gh = m.G22
	if B == gh {
		goto T
	}
	gi = m.G21
	if B == gi {
		goto T
	}
	gj = m.G5
	if B != gj {
		goto aT
	}
T:
	gk = m.G22
	dt = base.B2i32(B == gk)
aU:
	if dt != 0 {
		goto aV
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	du = 337
	gn = m.G48
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	am = Fn3185(m, gp, b+132, -2147483647, aJ)
	a = m.M
	if am == aJ {
		v = d
		w = du
		x = c
		y = aJ
		goto b
	}
	bE = 0
	Fn3219(m, am, bE, bE)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		v = d
		w = du
		x = c
		y = bE
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	dx = 337
	I = 0
	if dw == I {
		a7 = I
		a8 = I
		a9 = d
		ba = am
		bb = dx
		bc = c
		bd = I
		goto q
	}
	j = I
	k = I
	l = d
	n = dx
	o = c
	p = I
	goto a
aW:
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	gf = m.G17
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	al = Fn3185(m, gg, b+132, -2147483647, bC)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto V
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	dn = 335
	if al == 0 {
		v = d
		w = dn
		x = c
		y = bC
		goto b
	}
	bD = 0
	Fn3219(m, al, bD, bD)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		an = bD
		ao = dn
		goto d
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	dq = 335
	H = 0
	if dp == H {
		a7 = H
		a8 = H
		a9 = d
		ba = al
		bb = dq
		bc = c
		bd = H
		goto q
	}
	j = H
	k = H
	l = d
	n = dq
	o = c
	p = H
	goto a
ax:
	fE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[176])))
	fF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cn == 0 {
		goto aX
	}
	fG = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	N = fG
aY:
	if N != 0 {
		goto aZ
	}
	ac = 0
	aZ = z
	S = q
	a0 = ac
	a1 = cl
	a2 = ac
	a3 = ac
	a4 = ck
	a5 = ac
	a6 = ac
	goto o
aX:
	fH = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	N = fH
	goto aY
aZ:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G27
	if fI == fJ {
		goto a0
	}
	O = 0
	cu = b + 132
	ad = q
	cv = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	cw = 0
	e = Fn3185(m, ad, cu, cv, cw)
	a = m.M
	if O == cw {
		goto y
	}
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	aE = 0
	if e != 0 {
		goto a2
	}
	cD = 0
	v = cD
	w = 331
	x = cD
	y = aE
	goto b
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cr + 1
a4:
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	O = bu
	cu = b + 128
	ad = bt
	cv = 3
	goto a1
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G29
	if cE == fK {
		goto a5
	}
	fL = m.G28
	if cE != fL {
		goto a6
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ae = cF
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		cI = cG
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cH + 1
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = fM
a7:
	bv = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cJ <= 1073741823 {
		cQ = cJ
		cR = aF
		by = bv
		goto ab
	}
	af = aF
	ag = bv
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		d = af
		c = ag
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT == 0 {
		c0 = e
		c1 = af
		c2 = ag
		goto ad
	}
	d = af
	c = ag
k:
	fX = m.G22
	if d == fX {
		goto ae
	}
	fY = m.G21
	if d == fY {
		goto ae
	}
	fZ = m.G5
	if d != fZ {
		goto a8
	}
ae:
	f0 = m.G22
	c5 = base.B2i32(d == f0)
a9:
	if c5 == 0 {
		goto ba
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f2
	c6 = 333
	f3 = m.G48
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	ai = Fn3185(m, f4, b+132, -2147483647, aH)
	a = m.M
	if ai == aH {
		v = d
		w = c6
		x = c
		y = aH
		goto b
	}
	bB = 0
	Fn3219(m, ai, bB, bB)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c7 {
		v = d
		w = c6
		x = c
		y = bB
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c8
	c9 = 333
	G = 0
	if c8 == G {
		a7 = G
		a8 = G
		a9 = d
		ba = ai
		bb = c9
		bc = c
		bd = G
		goto q
	}
	j = G
	k = G
	l = d
	n = c9
	o = c
	p = G
	goto a
ad:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = c1
	c = c2
	goto k
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	fU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	F = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if F != 0 {
		goto bc
	}
	eI = 0
	goto M
ag:
	cU = 0
	aK = e
	aL = cU
	aM = 331
	aN = cU
	goto i
a6:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bb
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(by))) = cQ + 1
	af = cR
	ag = by
	goto ac
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cO + 1
be:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741824 <= cP {
		af = aG
		ag = bx
		goto ac
	}
	cQ = cP
	cR = aG
	by = bx
	goto ab
aa:
	if ae < 3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fN = m.G1
	fO = m.G17
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+122329, b)
	a = m.M
	goto ag
a5:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto bd
	}
	ae = cK
	goto aa
bf:
	bw = 0
	cL = 331
	if !(bw <= ae) {
		aK = e
		aL = bw
		aM = cL
		aN = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	cM = m.G1
	if ae != 0 {
		goto bg
	}
	cN = 27185
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cM + cN
	fR = m.G17
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cM+52540, b+16)
	a = m.M
	aK = e
	aL = bw
	aM = cL
	aN = 0
	goto i
bg:
	cN = 122704
	goto bh
bc:
	ah = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		eI = 1
		goto M
	}
	cX = 0
	fV = m.T0[bz].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fW = Fn3270(m, fV)
	a = m.M
	if !(cX <= fW) {
		bA = 0
		aR = cX
		aS = F
		aT = ah
		aU = bA
		aV = 331
		aW = bA
		aX = bA
		R = i
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		d = F
		c = ah
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		d = F
		c = ah
		goto k
	}
	c0 = i
	c1 = F
	c2 = ah
	goto ad
a8:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto a9
	}
	an = c3
	ao = 332
	goto d
ba:
	f5 = m.G22
	if c == f5 {
		goto ah
	}
	f6 = m.G21
	if c == f6 {
		goto ah
	}
	f7 = m.G5
	if c != f7 {
		goto bi
	}
ah:
	f8 = m.G22
	dc = base.B2i32(c == f8)
bj:
	if dc != 0 {
		goto aS
	}
	f9 = m.G1
	dd = 335
	aI = m.Env.PyObject_Repr(m, ce)
	a = m.M
	if aI == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[181])))
	gb = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gc = m.G26
	if gb == gc {
		P = aI
		goto bk
	}
	de = Fn3313(m, aI, ga)
	a = m.M
	if de == 0 {
		v = d
		w = dd
		x = c
		y = aE
		goto b
	}
	P = de
bk:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[182])))
	aj = m.Env.PyUnicode_Concat(m, ge, P)
	a = m.M
	if aj != 0 {
		goto aW
	}
	df = P
	dg = d
	dh = 335
	di = c
	goto ay
bi:
	da = 0
	db = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if da <= db {
		dc = db
		goto bj
	}
	an = da
	ao = 334
	goto d
aT:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dr <= ds {
		dt = ds
		goto aU
	}
	an = dr
	ao = 336
	goto d
aV:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[175])))
	gr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto bl
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, f, dy)
	a = m.M
	r = gs
bm:
	dA = 338
	if r == 0 {
		v = d
		w = dA
		x = c
		y = aE
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dB + 1
bn:
	dC = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bF = 0
	s = m.Env.PyObject_VectorcallMethod(m, gv, b+128, int32(-2147483646), bF)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto z
	}
	bG = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		dF = bG
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE
bo:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto aQ
	}
	an = bF
	ao = dA
	goto d
bl:
	gt = m.Env.PyObject_GetAttr(m, f, dy)
	a = m.M
	r = gt
	goto bm
j:
	dJ = m.Env.PyObject_RichCompare(m, s, ap, int32(2))
	a = m.M
	if dJ != 0 {
		g = dJ
		goto c
	}
	aK = s
	aL = d
	aM = 338
	aN = c
	goto i
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gA = m.G25
	if bH == gA {
		goto j
	}
	gB = m.G24
	if bH != gB {
		goto bp
	}
	gC = m.G22
	if s == ap {
		g = gC
		goto c
	}
	goto j
bp:
	gD = m.G26
	if bH != gD {
		goto j
	}
	gE = m.G22
	if s == ap {
		g = gE
		goto c
	}
	gF = m.G21
	gG = m.G22
	gH = m.Env.PyUnicode_Equal(m, s, ap)
	a = m.M
	if gH != 0 {
		goto bq
	}
	dI = gF
br:
	g = dI
	goto c
bq:
	dI = gG
	goto br
ai:
	j = 0
	k = bF
	l = d
	n = 339
	o = c
	p = g
	goto a
aL:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bs
	}
	gK = m.G13
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dO, gL)
	a = m.M
	if gM == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dP = Fn3193(m, bJ)
	a = m.M
	if dP == 0 {
		goto ai
	}
	t = dP
	goto S
aM:
	gQ = m.Env.PyObject_GetAttr(m, f, dQ)
	a = m.M
	A = gQ
	goto aN
aO:
	gR = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[184])))
	gS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dV == 0 {
		goto bt
	}
	gT = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, A, dU)
	a = m.M
	C = gT
bu:
	if C != 0 {
		goto bv
	}
	aR = 0
	aS = A
	aT = dT
	aU = d
	aV = dS
	aW = c
	aX = g
	R = t
	goto h
bt:
	gU = m.Env.PyObject_GetAttr(m, A, dU)
	a = m.M
	C = gU
	goto bu
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	gV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gW = m.G27
	if gV == gW {
		goto bw
	}
	D = 0
	d2 = b + 128 | 4
	d3 = -2147483646
	J = t
bx:
	gX = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	gY = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[185])))
	if K == 0 {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d4 + 1
bz:
	u = m.Env.PyObject_Vectorcall(m, J, d2, d3, K)
	a = m.M
	if D == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto al
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if u != 0 {
		goto bA
	}
	v = d
	w = 339
	x = c
	y = g
	goto b
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dY + 1
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dZ + 1
bC:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	D = bL
	d2 = b + 128
	d3 = 3
	J = bK
	goto bx
by:
	ez = 339
	if D != 0 {
		bO = C
		aQ = D
		bP = d
		bQ = ez
		bR = c
		bS = g
		bT = J
		goto P
	}
	eA = C
	eB = 0
	eC = ez
	eD = J
	goto aP
bA:
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ed + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	ee = 0
	h = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483646), ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto ao
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	if h == 0 {
		j = ee
		k = u
		l = d
		n = 340
		o = c
		p = g
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eh + 1
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ei + 1
bF:
	ej = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	ek = 0
	ar = m.Env.PyObject_VectorcallMethod(m, g2, b+128, int32(-2147483646), ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto ap
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if ar == 0 {
		aZ = 0
		S = h
		a0 = u
		a1 = d
		a2 = h
		a3 = ek
		a4 = 341
		a5 = c
		a6 = g
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G27
	if g3 == g4 {
		goto bG
	}
	E = 0
	aO = b + 132
	L = h
	aP = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	er = 0
	es = Fn3185(m, L, aO, aP, er)
	a = m.M
	if E == er {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	ev = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto ar
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if es == 0 {
		goto bH
	}
	av = h
	aw = es
	ax = u
	ay = d
	az = c
	aA = g
	goto az
bG:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = en + 1
bI:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eo + 1
bJ:
	bM = 2
	bN = b + 128
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		E = at
		aO = bN
		L = as
		aP = bM
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = at
	aO = bN
	L = as
	aP = bM
	goto B
bH:
	j = h
	k = u
	l = d
	n = 341
	o = c
	p = g
	goto a
aJ:
	eM = 122704
	goto aK
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, d0, b, aw, d1, Z, ax, a4, a5, ay, d2, d3, a6, az, aA, aB int32
	var a7, aC, a8, aD, d4, a9, ba, bb, bc, aE, bd, d5, aF, be, bf, d6 int32
	var bg, d7, bh, d8, bi, aG, bj, d9, bk, ea, bl, aH, bm, eb, bn, ec int32
	var bo, aI, bp, ed, bq, ee, br, aJ, bs, ef, E, eg, bt, bu, eh, bv int32
	var ei, ej, bw, aK, ek, el, N, aa, em, en, eo, r, u, l, v, s int32
	var bx, aL, ep, eq, er, F, by, es, et, n, bz, O, bA, bB, bC, eu int32
	var aM, ev, P, bD, bE, ew, ex, ey, bF, k, bG, ez, aN, eA, Q, bH int32
	var bI, eB, eC, eD, bJ, G, eE, eF, aO, aP, bK, bL, bM, bN, R, bO int32
	var H, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, eG, eH, eI, eJ int32
	var bZ, b0, aQ, aR, b1, b2, b3, b4, S, T, b5, eK, eL, o, b6, b7 int32
	var b8, b9, ca, cb, eM, eN, cc, ab, cd, aS, ce, cf, cg, ch, ci, eO int32
	var eP, eQ, eR, cj, ck, aT, cl, cm, ac, ad, cn, co, cp, U, cq, eS int32
	var eT, p, cr, cs, ct, cu, cv, cw, eU, eV, cx, ae, cy, aU, cz, cA int32
	var cB, cC, cD, eW, eX, eY, eZ, cE, cF, cG, cH, cI, cJ, cK, aV, cL int32
	var cM, e0, e1, aW, d, cN, cO, V, e2, e3, e4, e5, e6, cP, aX, e7 int32
	var cQ, q, e8, e9, fa, fb, fc, aY, cR, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, cS, fm, fn, fo, cT, cU, cV, fp, fq, fr, cW, i, fs, cX int32
	var cY, ft, fu, cZ, j, c0, c1, fv, fw, fx, fy, fz, c2, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, c3, aZ, fJ, c4, w, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, c5, c6, fX, fY, c7, fZ, f0, x int32
	var f1, f2, a0, a1, c8, c9, da, db, W, a2, dc, dd, f3, f4, af, de int32
	var df, dg, dh, f5, f6, f7, f8, f9, ag, di, dj, dk, t, y, B, z int32
	var A, dl, dm, dn, do, dp, dq, ah, ai, e, f, g, h, dr, ds, dt int32
	var du, I, J, K, L, dv, dw, aj, ak, C, D, dx, dy, dz, dA, X int32
	var al, dB, dC, am, dD, dE, an, dF, dG, ao, dH, dI, ap, dJ, dK, aq int32
	var dL, dM, dN, ga, gb, gc, ar, dO, dP, as, dQ, dR, at, dS, dT, au int32
	var dU, dV, av, dW, dX, dY, Y int32
	var dZ, gd, ge int64
	_, _, _, _ = eo, fl, fT, gc
	a3 = 0
	d0 = m.G0
	b = d0 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	aw = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d1
	gd = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ge
	if l3 == a3 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto F
	}
	if l2 != 1 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	a5 = 4
	ay = b + 112 | a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+87)))
	if d3&a5 == 0 {
		goto ao
	}
	a6 = l1 + l2<<2
	az = 0
ap:
	aA = az << 2
	aB = *(*int32)(unsafe.Add(a, uint32(l3+16+aA)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto aq
	}
	aC = ay
	a8 = a7
	aD = b + 80 | 4
ar:
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if d4 == aB {
		goto as
	}
	a9 = 4
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ba != 0 {
		aC = aC + a9
		a8 = ba
		aD = aD + a9
		goto ar
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bb = b + 80
	bc = Fn4039(m, aB, bb, bb, b+140)
	a = m.M
	if bc != 1 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	bd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bd {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bd + 1
au:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ay+d5<<2))) = aE
av:
	bf = az + 1
	if bf != Z {
		az = bf
		goto ap
	}
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg != 0 {
		aG = bg
		goto ax
	}
	d7 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bh {
		goto ay
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bh + 1
ay:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	aG = bi
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj != 0 {
		aH = bj
		goto az
	}
	d9 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bk {
		goto aA
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = bk + 1
aA:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	aH = bl
az:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm != 0 {
		aI = bm
		goto aB
	}
	eb = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bn {
		goto aC
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn + 1
aC:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	aI = bo
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp != 0 {
		r = bp
		u = aG
		l = aI
		v = aH
		goto H
	}
	ed = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bq {
		goto aD
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bq + 1
aD:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	r = br
	u = aG
	l = aI
	v = aH
H:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bx + 1
aE:
	aL = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[193])))
	er = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[194])))
	F = Fn3991(m, eq, b+80, 1, er, 2)
	a = m.M
	if F != 0 {
		goto aF
	}
	by = m.G1
	Fn3999(m, by+73321, 56, by+3449)
	a = m.M
	X = 0
	al = s
aG:
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aq == 0 {
		Y = X
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		Y = X
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		Y = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = X
g:
	m.G0 = b + 144
	return Y
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto r
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	dY = m.G1
	Fn3999(m, dY+73321, 47, dY+3449)
	a = m.M
	Y = 0
	goto g
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto c
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto c
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN + 73355
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, dN+122660, b+64)
	a = m.M
	goto f
at:
	if bc != -1 {
		goto aH
	}
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 73355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 122704
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aa+122245, b+32)
	a = m.M
	goto c
F:
	if l2 != 1 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	ef = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	if E < 1073741824 {
		goto aJ
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
aK:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	eh = *(*int32)(unsafe.Add(a, uint32(bu)))
	aK = eh
aL:
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	if 1073741823 < aK {
		goto J
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = aK + 1
J:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	r = N
	u = N
	l = N
	v = N
	goto H
ao:
	d6 = Fn4040(m, l3, b+80, ay, Z)
	a = m.M
	if d6 < 0 {
		goto f
	}
	goto aw
as:
	aF = *(*int32)(unsafe.Add(a, uint32(a6+aA)))
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < be {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = be + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
	goto av
aN:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	if E < 1073741822 {
		goto aO
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	goto J
aJ:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto aK
aO:
	ej = m.G5
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(ej))) = bw
	aK = bw
	goto aL
aF:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[192])))
	n = Fn3992(m, F, et)
	a = m.M
	if n != 0 {
		goto aP
	}
	bz = 0
	t = F
	y = s
	B = 56
	z = bz
	A = bz
b:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dn = m.G1
	Fn3999(m, dn+73321, B, dn+3449)
	a = m.M
	do = 0
	if n != 0 {
		I = do
		J = y
		K = z
		L = A
		goto h
	}
	aj = do
	ak = y
	C = z
	D = A
u:
	if D == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = aj
	al = ak
	goto aG
h:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aj = I
		ak = J
		C = K
		D = L
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aj = I
	ak = J
	C = K
	D = L
	goto u
L:
	I = 0
	J = ds
	K = dt
	L = du
	goto h
a:
	dr = m.G1
	Fn3999(m, dr+73321, h, dr+3449)
	a = m.M
	ds = e
	dt = f
	du = g
	goto L
i:
	e = s
	f = ah
	g = 0
	h = ai
	goto a
x:
	ah = 0
	ai = 67
	goto i
M:
	dq = 0
	e = c
	f = dq
	g = dq
	h = dp
	goto a
aP:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	if O == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[195])))
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[196])))
	ev = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aM, ev)
	a = m.M
	if P == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		k = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	k = P
O:
	bG = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[195])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[197])))
	eA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aN, eA)
	a = m.M
	if Q == 0 {
		goto aR
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bH {
		G = Q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH + 1
	G = Q
P:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eF = m.G27
	if eE == eF {
		goto aS
	}
	R = k
	bO = b + 84
	H = 0
	bP = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	bQ = 0
	c = Fn4001(m, R, bO, bP, bQ)
	a = m.M
	if H == bQ {
		goto z
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if c == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	eG = m.G22
	if u == eG {
		goto T
	}
	eH = m.G21
	if u == eH {
		goto T
	}
	eI = m.G5
	if u != eI {
		goto aU
	}
T:
	eJ = m.G22
	b3 = base.B2i32(u == eJ)
aV:
	if b3 == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aW:
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T == S {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	o = m.Env.PyObject_VectorcallMethod(m, eL, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	ca = 70
	if o == 0 {
		dp = ca
		goto M
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	cc = 0
	ab = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483646), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		cf = aS
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if ab == 0 {
		ac = cc
		ad = ca
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	eO = m.G22
	if v == eO {
		goto W
	}
	eP = m.G21
	if v == eP {
		goto W
	}
	eQ = m.G5
	if v != eQ {
		goto a0
	}
W:
	eR = m.G22
	cn = base.B2i32(v == eR)
a1:
	if cn == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
a2:
	cp = 0
	U = m.Env.PyList_New(m, cp)
	a = m.M
	if U == cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eT, b+80, int32(-2147483645), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	cv = 73
	if p == 0 {
		dp = cv
		goto M
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	cx = 0
	ae = m.Env.PyObject_VectorcallMethod(m, eV, b+80, int32(-2147483646), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto C
	}
	aU = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		cA = aU
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz
a5:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if ae != 0 {
		goto a6
	}
	e = c
	f = 0
	g = cx
	h = cv
	goto a
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto a7
	}
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bE, ex)
	a = m.M
	if ey == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bF = Fn4000(m, aM)
	a = m.M
	if bF == 0 {
		goto x
	}
	k = bF
	goto O
Z:
	aQ = 0
	aR = 67
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		ah = aQ
		ai = aR
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		ah = aQ
		ai = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ah = aQ
	ai = aR
	goto i
aR:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a8
	}
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bI, eC)
	a = m.M
	if eD == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bJ = Fn4000(m, aN)
	a = m.M
	if bJ == 0 {
		goto Z
	}
	G = bJ
	goto P
aS:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
a9:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
ba:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto aa
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	R = aO
	bO = b + 80
	H = aP
	bP = 3
	goto aT
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bZ <= b0 {
		b3 = b0
		goto aV
	}
	e = c
	f = bZ
	g = 0
	h = 69
	goto a
j:
	e = c
	f = ac
	g = 0
	h = ad
	goto a
aX:
	aT = 70
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		ac = S
		ad = aT
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		ac = S
		ad = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = S
	ad = aT
	goto j
a0:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cj <= ck {
		cn = ck
		goto a1
	}
	e = c
	f = cj
	g = 0
	h = 72
	goto a
ab:
	aV = 0
	if cK == aV {
		i = aV
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bb:
	cM = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aW = 0
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+80, int32(-2147483646), aW)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if d != 0 {
		goto bc
	}
	e = c
	f = 0
	g = aW
	h = 76
	goto a
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	cI = m.G1
	Fn3999(m, cI+73321, 73, cI+3449)
	a = m.M
	cJ = 0
	ds = c
	dt = cJ
	du = cJ
	goto L
k:
	eW = m.G22
	if l == eW {
		goto ae
	}
	eX = m.G21
	if l == eX {
		goto ae
	}
	eY = m.G5
	if l != eY {
		goto bd
	}
ae:
	eZ = m.G22
	cK = base.B2i32(l == eZ)
	goto ab
a6:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
bd:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cE <= cF {
		cK = cF
		goto ab
	}
	e = c
	f = cE
	g = 0
	h = 75
	goto a
d:
	fs = m.G5
	if r == fs {
		ag = aV
		goto D
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
be:
	cY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cZ = 0
	j = m.Env.PyObject_VectorcallMethod(m, fu, b+80, int32(-2147483646), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if j != 0 {
		goto bf
	}
	e = c
	f = i
	g = cZ
	h = 82
	goto a
bc:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 1073741824 {
		goto bg
	}
	e2 = m.G5
	if d != e2 {
		goto E
	}
ag:
	cV = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[202])))
	fr = m.Env.PyObject_SetItem(m, c, fq, l)
	a = m.M
	cW = m.G5
	if cV <= fr {
		i = cW
		goto d
	}
	e = c
	f = cW
	g = cV
	h = 79
	goto a
E:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G9
	if e5 != e6 {
		goto bh
	}
	cP = m.Env.PyDict_Copy(m, d)
	a = m.M
	if cP != 0 {
		q = cP
		goto ah
	}
	e = c
	f = d
	g = aW
	h = 77
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	if V == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e3 = m.G5
	if d == e3 {
		goto ag
	}
	goto E
ai:
	e4 = m.G5
	if d == e4 {
		goto ag
	}
	goto E
ah:
	e8 = m.G5
	if l != e8 {
		goto bi
	}
	e9 = m.G1
	fa = m.G10
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+61584)
	a = m.M
	t = q
	y = c
	B = 77
	z = d
	A = 0
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	e7 = m.G9
	cQ = Fn4001(m, e7, b+84, -2147483647, aX)
	a = m.M
	if cQ != 0 {
		q = cQ
		goto ah
	}
	e = c
	f = d
	g = aX
	h = 77
	goto a
bi:
	fc = m.Env.PyDict_Update(m, q, l)
	a = m.M
	if -1 < fc {
		goto bj
	}
	aY = 0
	cR = 77
	fd = m.G4
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_ExceptionMatches(m, fe)
	a = m.M
	if ff == aY {
		t = q
		y = c
		B = cR
		z = d
		A = aY
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = m.G1
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, fi+54983, b+16)
	a = m.M
	t = q
	y = c
	B = cR
	z = d
	A = aY
	goto b
bj:
	cS = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[202])))
	fo = m.Env.PyObject_SetItem(m, c, fn, q)
	a = m.M
	if !(cS <= fo) {
		t = q
		y = c
		B = 77
		z = d
		A = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		i = d
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
aj:
	e = c
	f = i
	g = j
	h = 87
	goto a
D:
	di = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj <= 1073741823 {
		goto bk
	}
	I = di
	J = c
	K = i
	L = ag
	goto h
bf:
	fv = m.G5
	if j != fv {
		goto bl
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[204])))
	fy = m.Env.PyObject_SetItem(m, c, fx, r)
	a = m.M
	fz = m.G5
	if !(0 <= fy) {
		e = c
		f = i
		g = fz
		h = 84
		goto a
	}
bl:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+87)))
	if fA&32 == 0 {
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+87)))
	if fC&32 == 0 {
		goto l
	}
	fD = m.G5
	if j != fD {
		goto bm
	}
	fE = m.G1
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+61584)
	a = m.M
	fH = m.G5
	e = c
	f = i
	g = fH
	h = 87
	goto a
e:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+64))
	if f6 == 0 {
		ag = j
		goto D
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[204])))
	f9 = m.Env.PyObject_SetItem(m, c, f8, r)
	a = m.M
	if 0 <= f9 {
		ag = j
		goto D
	}
	e = c
	f = i
	g = j
	h = 97
	goto a
l:
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if fY == 0 {
		goto e
	}
	c7 = 89
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[205])))
	x = Fn3993(m, f0)
	a = m.M
	if x != 0 {
		goto bn
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
bm:
	fI = m.G9
	if c2 != fI {
		goto bo
	}
	c3 = m.Env.PyDict_Copy(m, j)
	a = m.M
	if c3 != 0 {
		w = c3
		goto ak
	}
	goto aj
ak:
	fK = m.Env.PyDict_Update(m, w, r)
	a = m.M
	if -1 < fK {
		goto bp
	}
	fL = m.G4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_ExceptionMatches(m, fM)
	a = m.M
	if fN == 0 {
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = m.G1
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+54983, b)
	a = m.M
bq:
	t = w
	y = c
	B = 87
	z = i
	A = j
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	fJ = m.G9
	c4 = Fn4001(m, fJ, b+84, -2147483647, aZ)
	a = m.M
	if c4 == aZ {
		goto aj
	}
	w = c4
	goto ak
bp:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[204])))
	fW = m.Env.PyObject_SetItem(m, c, fV, w)
	a = m.M
	if !(0 <= fW) {
		t = w
		y = c
		B = 87
		z = i
		A = j
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto l
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto l
bn:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f2 = m.G27
	if f1 == f2 {
		goto br
	}
	W = x
	a2 = 0
	dc = b + 84
	dd = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f4
	af = Fn4001(m, W, dc, dd, 0)
	a = m.M
	Fn3986(m, a2)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if af != 0 {
		goto bt
	}
	e = c
	f = i
	g = j
	h = c7
	goto a
br:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	W = a0
	a2 = a1
	dc = b + 80
	dd = 3
	goto bs
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
bk:
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = dj + 1
	I = dk
	J = c
	K = i
	L = ag
	goto h
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bI, eT, aI, bJ, bi, bK, bj, bL, eU, eV, bk, bM, bl, bN int32
	var aJ, eW, eX, eY, eZ, e0, bO, bm, bn, bP, e1, bQ, bR, bo, aa, ab int32
	var e2, e3, e4, e5, bS, aK, f, bT, e6, e7, ar, bU, bV, e8, bW, e9 int32
	var fa, bX, fb, bY, fc, fd, l, fe, ff, bZ, fg, b0, fh, fi, j, fj int32
	var fk, fl, fm, fn, b1, b2, b3, b4, b5, b6, fo, as, b7, fp, bp, fq int32
	var at, b8, b9, fr, fs, ft, fu, fv, ca, n, fw, cb, fx, cc, fy, fz int32
	var o, fA, ac, cd, ce, fB, fC, bq, br, cf, cg, ch, ci, ad, cj, au int32
	var ck, c, cl, cm, cn, co, cp, fD, fE, cq, fF, cr, fG, fH, d, fI int32
	var cs, ct, cu, fJ, cv, fK, cw, fL, fM, ae, fN, cx, cy, fO, bs, fP int32
	var cz, fQ, cA, fR, fS, e, cB, fT, cC, cD, fU, fV, cE, cF, aL, cG int32
	var fW, cH, bt, cI, cJ, av, fX, fY, fZ, f0, cK, cL, cM, f1, f2, f3 int32
	var aM, cN, bu, cO, cP, bv, cQ, aw, ax, cR, cS, i, cT, cU, f4, bw int32
	var x, ay, cV, f5, f6, cW, cX, cY, cZ, c0, g, h, c1, f7, bx, f8 int32
	var az, c2, c3, f9, ga, gb, gc, gd, c4, p, ge, c5, gf, c6, gg, gh int32
	var k, gi, c7, c8, c9, gj, da, db, q, dc, gk, gl, gm, gn, gp, gq int32
	var by, bz, dd, de, df, dg, y, dh, u, di, gr, z, dj, A, dk, dl int32
	var dm, dn, do, dp, dq, dr, gs, ds, dt, gt, gu, du, gv, gw, gx, af int32
	var gy, gz, gA, dv, dw, dx, dy, dz, gB, gC, dA, gD, dB, gE, v, B int32
	var C, D, E, F, dC, gF, bA, gG, aA, dD, dE, gH, gI, gJ, dF, gK int32
	var dG, dH, dI, aN, dJ, dK, dL, dM, gL, dN, gM, gN, bB, r, gO, dO int32
	var gP, dP, gQ, gR, s, dQ, dR, gS, gT, bC, bD, dS, dT, dU, dV, dW int32
	var ag, dX, G, gU, H, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var I, t, J, K, L, N, O, P, Q, d9, ea, eb, ec, ed, ee, gV int32
	var gW, ef, eg, gX, gY, gZ, g0, eh, bE, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ei, ej, a6, a7, a8 int32
	var a9, ba, bb, bc, R, ek, el, em, ah, S, ai, aj, en, g1, eo, g2 int32
	var g3, ep, eq, bF, bG, bH, aB, aC, aD, aE, aF, er, T, U, V, W int32
	var X, Y, Z, es, ak, al, am, an, ao, ap, aq, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, w, bd, eJ, eK, be int32
	var eL, eM, aG, bf, g4, g5, g6, bg, eN, eO, bh, eP, eQ, eR, aH int32
	var g7 int64
	_, _, _, _, _ = eY, f0, f3, gZ, g6
	eS = m.G0
	b = eS - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bI = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eT
	g7 = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto e
	}
	if aI == 0 {
		goto y
	}
	bJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto z
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 79494
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 27185
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aJ+122245, b+48)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eP {
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eQ
	if eQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
l:
	eR = m.G1
	Fn4944(m, eR+79443, 2087, eR+3579)
	a = m.M
	aH = 0
g:
	m.G0 = b + 144
	return aH
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf + 79494
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf + 27185
	g4 = m.G10
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, bf+122245, b+80)
	a = m.M
	goto e
au:
	aG = aa + 2
	goto c
av:
	aG = aa + 3
	goto c
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	ar = m.Env.PyObject_VectorcallMethod(m, e7, b+112, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if ar == 0 {
		goto ax
	}
	e8 = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bW {
		goto ay
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bW + 1
ay:
	fa = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[210])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bY == 0 {
		goto az
	}
	fc = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	l = fc
aA:
	fe = m.G5
	if l != 0 {
		goto aB
	}
	bF = fe
	bG = 2095
B:
	bH = 0
	aB = bF
	aC = bG
	aD = bH
	aE = bH
	aF = bH
i:
	er = 0
	T = aB
	U = aC
	V = aD
	W = aE
	X = er
	Y = er
	Z = aF
a:
	es = m.G1
	Fn4944(m, es+79443, U, es+3579)
	a = m.M
	ak = T
	al = V
	am = 0
	an = W
	ao = X
	ap = Y
	aq = Z
C:
	et = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < et {
		goto D
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eu
	if eu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if ak == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ev {
		goto m
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ew
	if ew != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto n
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if al == 0 {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ez {
		goto o
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eA
	if eA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto p
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		w = am
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		w = am
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI
	if eI != 0 {
		w = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	w = am
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eJ {
		goto s
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK
	if eK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		aH = w
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eL {
		aH = w
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eM
	if eM != 0 {
		aH = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aH = w
	goto g
E:
	bO = (2 - l2) & 3
	if bO == 0 {
		bo = l2
		goto aC
	}
	bm = l2
	bn = b + 104 + l2<<2
	bP = bO
aD:
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if e1 == 0 {
		aG = bm
		goto c
	}
	bQ = bm + 1
	bR = bP + -1
	if bR != 0 {
		bm = bQ
		bn = bn + 4
		bP = bR
		goto aD
	}
	bo = bQ
aC:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bo
	ab = b + 104 + bo<<2
aE:
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e2 == 0 {
		aG = aa
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if e3 != 0 {
		goto aF
	}
	aG = aa + 1
	goto c
ar:
	eZ = m.G1
	e0 = Fn5146(m, l3, bJ, b+112, b+104, l2, aI, eZ+79494)
	a = m.M
	if e0 < 0 {
		goto e
	}
	goto E
y:
	if l2 != 2 {
		goto at
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	goto h
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	eU = m.G1
	eV = Fn5146(m, l3, bJ, b+112, b+104, l2, aI, eU+79494)
	a = m.M
	if eV < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto z
aF:
	e4 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if e4 == 0 {
		goto au
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if e5 == 0 {
		goto av
	}
	bS = aa + 4
	if bS != 2 {
		aa = bS
		ab = ab + 16
		goto aE
	}
	goto h
F:
	bF = eq
	bG = 2097
	goto B
d:
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	g1 = m.G5
	if 1073741823 < en {
		ep = g1
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	g2 = m.G5
	if eo != 0 {
		ep = g2
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	g3 = m.G5
	aB = g3
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
H:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	fo = m.G5
	if b4 != 0 {
		goto aK
	}
	as = 0
	v = fo
	B = as
	C = as
	D = as
	E = as
	F = as
J:
	dC = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[211])))
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[212])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bA, gG)
	a = m.M
	if aA == 0 {
		goto aL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		r = aA
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD + 1
	r = aA
K:
	gO = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[213])))
	gP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dP == 0 {
		goto aM
	}
	gQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, r, dO)
	a = m.M
	s = gQ
aN:
	if s != 0 {
		goto aO
	}
	I = v
	t = r
	J = 0
	K = B
	L = C
	N = D
	O = E
	P = 2106
	Q = F
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	aO = I
	aP = J
	aQ = K
	aR = L
	aS = N
	aT = O
	aU = Q
	aV = P
	aW = 0
M:
	if aP == 0 {
		a6 = aO
		a7 = aQ
		a8 = aR
		a9 = aS
		ba = aT
		bb = aU
		bc = aV
		R = aW
		goto t
	}
	aX = aO
	aY = aP
	aZ = aQ
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
aP:
	ei = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ei {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	if ej != 0 {
		a6 = aX
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		bc = a4
		R = a5
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a6 = aX
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
	R = a5
t:
	if R == 0 {
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ek {
		goto u
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	if el != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	em = m.G1
	Fn4944(m, em+79443, bc, em+3579)
	a = m.M
	ak = a6
	al = a7
	am = 0
	an = a8
	ao = a9
	ap = ba
	aq = bb
	goto C
ax:
	b3 = m.G1
	Fn4944(m, b3+79443, 2092, b3+3579)
	a = m.M
	w = 0
	goto j
az:
	fd = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	l = fd
	goto aA
aB:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[214])))
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aQ
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, l, bZ)
	a = m.M
	j = fh
aR:
	fj = m.G5
	if j != 0 {
		goto aS
	}
	bF = fj
	bG = 2096
	goto B
aQ:
	fi = m.Env.PyObject_GetAttr(m, l, bZ)
	a = m.M
	j = fi
	goto aR
aS:
	fk = m.G22
	if j == fk {
		goto N
	}
	fl = m.G21
	if j == fl {
		goto N
	}
	fm = m.G5
	if j != fm {
		goto aT
	}
N:
	fn = m.G22
	b4 = base.B2i32(j == fn)
	goto H
aT:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto H
	}
	ah = 2096
	S = j
	ai = b1
	aj = 0
	goto d
O:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	gV = m.G5
	gW = Fn5162(m)
	a = m.M
	if gW != 0 {
		eh = gV
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ef = m.G1
	if x != 0 {
		goto aV
	}
	eg = 27185
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef + eg
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ef+52540, b+32)
	a = m.M
	g0 = m.G5
	eh = g0
aU:
	bE = 0
	aO = eh
	aP = x
	aQ = c
	aR = d
	aS = bE
	aT = bE
	aU = 0
	aV = 2100
	aW = bE
	goto M
Q:
	T = eb
	U = 2101
	V = c
	W = d
	X = cB
	Y = g
	Z = h
	goto a
aX:
	I = gK
	t = y
	J = q
	K = c
	L = d
	N = 0
	O = g
	P = dG
	Q = h
	goto b
R:
	dM = *(*int32)(unsafe.Add(a, uint32(aN)))
	gL = m.G5
	if 1073741823 < dM {
		bB = gL
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN
	gM = m.G5
	if dN != 0 {
		bB = gM
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	gN = m.G5
	bB = gN
S:
	I = bB
	t = dH
	J = dI
	K = c
	L = d
	N = 0
	O = dL
	P = dJ
	Q = dK
	goto b
aY:
	gK = m.G5
	dG = 2101
	if u == 0 {
		goto aX
	}
	dH = y
	dI = q
	aN = u
	dJ = dG
	dK = h
	dL = g
	goto R
aK:
	b7 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[211])))
	bp = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[215])))
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bp, fq)
	a = m.M
	if at == 0 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b8 {
		n = at
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b8 + 1
	n = at
T:
	fw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[216])))
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cc == 0 {
		goto a0
	}
	fy = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, n, cb)
	a = m.M
	o = fy
a1:
	fA = m.G5
	if o != 0 {
		goto a2
	}
	ac = 0
	I = fA
	t = n
	J = ac
	K = ac
	L = ac
	N = ac
	O = ac
	P = 2097
	Q = ac
	goto b
aZ:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	fr = m.G13
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.G5
	fu = m.Env.PyErr_GivenExceptionMatches(m, b9, fs)
	a = m.M
	if fu == 0 {
		eq = ft
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	fv = m.G5
	ca = Fn4947(m, bp)
	a = m.M
	if ca == 0 {
		eq = fv
		goto F
	}
	n = ca
	goto T
a0:
	fz = m.Env.PyObject_GetAttr(m, n, cb)
	a = m.M
	o = fz
	goto a1
a2:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fC = m.G27
	if fB == fC {
		goto a4
	}
	ad = 0
	cj = b + 116
	au = o
	ck = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	c = Fn4931(m, au, cj, ck)
	a = m.M
	if ad == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	cp = 0
	fD = m.G5
	if c != 0 {
		goto a6
	}
	cs = fD
	ct = 2097
	cu = 0
a7:
	aB = cs
	aC = ct
	aD = cu
	aE = 0
	aF = cp
	goto i
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cf + 1
a8:
	cg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cg + 1
a9:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ad = br
	cj = b + 112
	au = bq
	ck = 2
	goto a5
ba:
	fJ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[217])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cw == 0 {
		goto bb
	}
	fL = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	ae = fL
bc:
	fN = m.G5
	if ae != 0 {
		goto bd
	}
	aB = fN
	aC = 2099
	aD = c
	aE = d
	aF = cp
	goto i
a6:
	fE = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[218])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cr == 0 {
		goto be
	}
	fG = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	d = fG
bf:
	fI = m.G5
	if d != 0 {
		goto ba
	}
	cs = fI
	ct = 2098
	cu = c
	goto a7
be:
	fH = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	d = fH
	goto bf
bb:
	fM = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	ae = fM
	goto bc
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	fO = m.G5
	if d == ae {
		bs = 0
		v = fO
		B = c
		C = d
		D = bs
		E = bs
		F = bs
		goto J
	}
	fP = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[219])))
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cA == 0 {
		goto bg
	}
	fR = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, f, cz)
	a = m.M
	e = fR
bh:
	cB = 0
	fT = m.G5
	if e != 0 {
		goto bi
	}
	cC = 0
	T = fT
	U = 2100
	V = c
	W = d
	X = cB
	Y = cC
	Z = cC
	goto a
bg:
	fS = m.Env.PyObject_GetAttr(m, f, cz)
	a = m.M
	e = fS
	goto bh
bi:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G29
	if cD == fU {
		goto bj
	}
	fV = m.G28
	if cD != fV {
		goto bk
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cE != 2 {
		av = cE
		goto Y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		cH = cF
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
	fW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cH = fW
bl:
	bt = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cI <= 1073741823 {
		cP = cI
		bv = bt
		cQ = aL
		goto Z
	}
	aw = bt
	ax = aL
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		g = aw
		h = ax
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cY = e
		cZ = aw
		c0 = ax
		goto ab
	}
	g = aw
	h = ax
k:
	c1 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[211])))
	bx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[215])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bx, f8)
	a = m.M
	if az == 0 {
		goto bm
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		p = az
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
	p = az
ac:
	ge = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[220])))
	gf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c6 == 0 {
		goto bn
	}
	gg = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, p, c5)
	a = m.M
	k = gg
bo:
	gi = m.G5
	if k != 0 {
		goto bp
	}
	c7 = 0
	aX = gi
	aY = p
	aZ = c
	a0 = d
	a1 = c7
	a2 = g
	a3 = h
	a4 = 2101
	a5 = c7
	goto aP
ab:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	g = cZ
	h = c0
	goto k
bk:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto bq
	}
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cP + 1
	aw = bv
	ax = cQ
	goto aa
br:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cN {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cN + 1
bs:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cO {
		aw = bu
		ax = aM
		goto aa
	}
	cP = cO
	bv = bu
	cQ = aM
	goto Z
Y:
	if av < 3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fX = m.G1
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, fX+122329, b)
	a = m.M
	ah = 2100
	S = e
	ai = c
	aj = d
	goto d
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cJ == 2 {
		goto br
	}
	av = cJ
	goto Y
bt:
	cK = 2100
	if av < 0 {
		ah = cK
		S = e
		ai = c
		aj = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cL = m.G1
	if av == 1 {
		goto bu
	}
	cM = 27185
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + cM
	f1 = m.G17
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, cL+52540, b+16)
	a = m.M
	ah = cK
	S = e
	ai = c
	aj = d
	goto d
bu:
	cM = 122704
	goto bv
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	x = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if x == 0 {
		ec = 0
		goto O
	}
	ay = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		ec = 1
		goto O
	}
	cV = 0
	f5 = m.T0[bw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	f6 = Fn5165(m, f5, 2)
	a = m.M
	if !(cV <= f6) {
		dH = i
		dI = x
		aN = ay
		dJ = 2100
		dK = 0
		dL = cV
		goto R
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		g = ay
		h = x
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		g = ay
		h = x
		goto k
	}
	cY = i
	cZ = ay
	c0 = x
	goto ab
bm:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bw
	}
	f9 = m.G13
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.G5
	gc = m.Env.PyErr_GivenExceptionMatches(m, c3, ga)
	a = m.M
	if gc == 0 {
		eb = gb
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	gd = m.G5
	c4 = Fn4947(m, bx)
	a = m.M
	if c4 == 0 {
		eb = gd
		goto Q
	}
	p = c4
	goto ac
bn:
	gh = m.Env.PyObject_GetAttr(m, p, c5)
	a = m.M
	k = gh
	goto bo
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	gj = m.G5
	da = 2102
	db = 0
	q = m.Env.PySet_New(m, db)
	a = m.M
	if q == 0 {
		I = gj
		t = k
		J = 0
		K = c
		L = d
		N = db
		O = g
		P = da
		Q = h
		goto b
	}
	dc = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[221])))
	gm = m.Env.PySet_Add(m, q, gl)
	a = m.M
	gn = m.G5
	if gm < dc {
		I = gn
		t = k
		J = q
		K = c
		L = d
		N = dc
		O = g
		P = da
		Q = h
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gq = m.G27
	if gp == gq {
		goto bx
	}
	y = k
	dh = b + 112 | 4
	u = 0
	di = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	gr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[222])))
	if z == 0 {
		goto aY
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dj + 1
bz:
	A = m.Env.PyObject_Vectorcall(m, y, dh, di, z)
	a = m.M
	if u == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	gs = m.G5
	if A != 0 {
		goto bA
	}
	T = gs
	U = 2101
	V = c
	W = d
	X = 0
	Y = g
	Z = h
	goto a
bx:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dd {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dd + 1
bB:
	de = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < de {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = de + 1
bC:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	y = by
	dh = b + 112
	u = bz
	di = 2
	goto by
bA:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bD:
	dt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gt = m.G9
	gu = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[221])))
	if dt == gt {
		goto bE
	}
	gv = m.G33
	if dt != gv {
		goto bF
	}
bE:
	gw = Fn4930(m, A, du)
	a = m.M
	af = gw
bG:
	gy = m.G5
	if af != 0 {
		goto bH
	}
	I = gy
	t = f
	J = 0
	K = c
	L = d
	N = A
	O = g
	P = 2104
	Q = h
	goto b
bF:
	gx = m.Env.PyObject_GetItem(m, A, du)
	a = m.M
	af = gx
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dv = m.Env.PyObject_VectorcallMethod(m, gA, b+112, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	gB = m.G5
	if dv == 0 {
		T = gB
		U = 2104
		V = c
		W = d
		X = A
		Y = g
		Z = h
		goto a
	}
	gC = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dA {
		goto al
	}
	gD = m.G5
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dB
	if dB != 0 {
		goto al
	}
	gE = m.G5
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
al:
	v = dv
	B = c
	C = d
	D = A
	E = g
	F = h
	goto J
aL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto am
	}
	gH = m.G13
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dE, gI)
	a = m.M
	if gJ != 0 {
		goto bI
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
am:
	dF = Fn4947(m, bA)
	a = m.M
	if dF != 0 {
		r = dF
		goto K
	}
	T = v
	U = 2106
	V = B
	W = C
	X = D
	Y = E
	Z = F
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aM:
	gR = m.Env.PyObject_GetAttr(m, r, dO)
	a = m.M
	s = gR
	goto aN
aO:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gT = m.G27
	if gS == gT {
		goto bJ
	}
	dW = b + 112 | 4
	ag = s
	dX = -2147483646
	G = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	gU = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[224])))
	if H == 0 {
		d7 = ag
		d8 = G
		goto bL
	}
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dY + 1
bM:
	dZ = m.Env.PyObject_Vectorcall(m, ag, dW, dX, H)
	a = m.M
	if G == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if dZ != 0 {
		ak = v
		al = B
		am = dZ
		an = C
		ao = D
		ap = E
		aq = F
		goto C
	}
	d6 = 0
	d7 = d6
	d8 = d6
bL:
	aO = v
	aP = d7
	aQ = B
	aR = C
	aS = D
	aT = E
	aU = F
	aV = 2106
	aW = d8
	goto M
bJ:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dS + 1
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dT + 1
bO:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dW = b + 112
	ag = bC
	dX = 3
	G = bD
	goto bK
aV:
	eg = 122704
	goto aW
G:
	aB = ep
	aC = ah
	aD = ai
	aE = aj
	aF = 0
	goto i
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, cl, fr, bt, bu, cm, bv, cn, fs, ft, co, fu, cp, fv, cq int32
	var bw, fw, a2, fx, fy, fz, a3, cr, cs, a4, ct, bx, by, cu, fA, cv int32
	var fB, cw, g, cx, a5, bz, cy, fC, cz, cA, ar, fD, D, fE, cB, cC int32
	var cD, fF, fG, fH, a6, cE, cF, cG, fI, cH, cI, cJ, cK, cL, o, cM int32
	var bA, cN, bB, fJ, cO, fK, bC, cP, fL, fM, cQ, fN, fO, bD, a7, cR int32
	var h, fP, cS, bE, fQ, cT, fR, fS, e, bF, fT, cU, cV, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, a8, bG, f5, bH, a9, cW, i, bI int32
	var f6, cX, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, ba, as, j int32
	var gi, cY, bJ, gj, cZ, gk, gl, f, c0, bK, c1, c2, c3, c4, c5, bL int32
	var bM, gm, c6, c7, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, bb int32
	var gz, bc, bN, c8, p, bd, gA, gB, gC, gD, c9, be, gE, gF, gG, da int32
	var bO, bP, bQ, db, d, bR, dc, dd, de, df, dg, dh, q, di, dj, dk int32
	var gH, gI, gJ, dl, dm, dn, gK, gL, gM, at, gN, gO, gP, gQ, c, au int32
	var do, gR, bS, gS, av, dp, dq, gT, gU, gV, dr, k, ds, bT, aw, gW int32
	var gX, gY, gZ, E, F, bU, bV, bW, bX, bY, bZ, dt, du, dv, g0, g1 int32
	var b0, b1, dw, dx, dy, dz, r, G, dA, dB, dC, g2, s, dD, t, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, b2, dM, dN, dO, g3, dP, b3, g4, dQ int32
	var g5, g6, dR, dS, dT, dU, dV, g7, b4, g8, ax, dW, dX, g9, ha, hb int32
	var dY, l, dZ, b5, ay, hc, hd, he, hf, H, d0, I, d1, d2, hg, hh int32
	var b6, b7, d3, d4, d5, d6, u, J, d7, d8, b8, hi, hj, v, d9, w int32
	var ea, eb, ec, ed, ee, ef, eg, eh, b9, ei, ej, ek, hk, el, ca, hl int32
	var em, hm, hn, en, eo, ep, eq, er, ho, cb, hp, az, es, et, hq, hr int32
	var hs, eu, n, ev, aA, ht, hu, hv, hw, K, L, ew, ex, hx, hy, cc int32
	var cd, ey, ez, eA, eB, eC, x, N, eD, ce, hz, hA, y, eE, z, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, cf, eN, eO, eP, bf, bg, bh, bi, bj int32
	var cg, O, P, Q, R, S, T, U, V, eQ, eR, aB, aC, aD, aE, aF int32
	var aG, aH, W, X, Y, Z, aa, ab, ac, eS, eT, aI, aJ, aK, aL, aM int32
	var aN, hB, eU, ch, hC, eV, hD, hE, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var ad, ae, af, ag, ah, ai, e4, e5, aO, aP, aQ, aR, aS, aj, ak, al int32
	var am, an, e6, e7, aT, aU, aV, aW, bk, bl, bm, bn, e8, e9, bo, aX int32
	var aY, fa, fb, A, B, fc, ao, ap, aq, fd, fe, bp, C, ff, fg, ci int32
	var cj, ck, fh, aZ, bq, a0, fi, fj, fk, fl, br, fm, fn, bs, fo, fp int32
	var a1 int32
	var hF int64
	_, _, _, _ = fz, fD, fE, fH
	fq = m.G0
	b = fq - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cl = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	hF = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	if l3 == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto f
	}
	if bt == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 21088
	fE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	cB = D + 6388
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	if l2 < 1 {
		goto az
	}
	cC = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	if l2 < 1 {
		goto aB
	}
	cD = D + 27185
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, D+122245, b)
	a = m.M
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
g:
	cG = m.G1
	Fn5641(m, cG+21055, 160, cG+2561)
	a = m.M
	a1 = 0
c:
	m.G0 = b + 128
	return a1
G:
	if aZ == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fi {
		goto h
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fj
	if fj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
h:
	fk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	br = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if br == 0 {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bs == 0 {
		a1 = a0
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fo {
		a1 = a0
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp
	if fp != 0 {
		a1 = a0
		goto c
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	a1 = a0
	goto c
j:
	fh = m.G1
	Fn5641(m, fh+21055, ci, fh+2561)
	a = m.M
	aZ = cj
	bq = ck
	a0 = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bz
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		bB = bA
		goto aE
	}
	cN = bA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	bB = cN
aE:
	fJ = m.G5
	if g == fJ {
		goto aF
	}
	if bB <= 1073741823 {
		goto aG
	}
	h = g
k:
	fP = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[230])))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cT == 0 {
		goto aH
	}
	fR = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, bE, cS)
	a = m.M
	e = fR
aI:
	if e != 0 {
		goto aJ
	}
	ci = 170
	cj = h
	ck = o
	goto j
J:
	fI = *(*int32)(unsafe.Add(a, uint32(a5)+152))
	cH = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, a5, 0)
	a = m.M
	if cH != 0 {
		o = cH
		goto I
	}
	cI = 160
	cJ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		ci = cI
		cj = g
		ck = cJ
		goto j
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	ci = cI
	cj = g
	ck = cL
	goto j
d:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[227])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[228])))
	if cy < 1 {
		goto J
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if fC != 12 {
		goto J
	}
	cz = m.G1
	cA = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[228]))) = cA
	ar = *(*int32)(unsafe.Add(a, uint32(cz+950052+cA<<2)+1124))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	fD = m.Env.PyObject_Init(m, ar, a5)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	o = ar
	goto I
D:
	switch l2 + -1 {
	case 0:
		bx = 0
		goto K
	case 1:
		goto aK
	default:
		goto aw
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3 == 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cs
	if cs != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto b
E:
	fs = m.G1
	ft = Fn5725(m, l3, l1+l2<<2, b+96, b+56, l2, bt, fs+21088)
	a = m.M
	if ft < 0 {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		bw = co
		goto aL
	}
	fu = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < cp {
		goto aM
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = cp + 1
aM:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	bw = cq
aL:
	if l2 != 0 {
		g = bw
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fw != 0 {
		g = bw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2 + 21088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2 + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2 + 122704
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, a2+122245, b+32)
	a = m.M
	goto f
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	goto E
av:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto F
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	if bx != 0 {
		g = bx
		goto d
	}
	fA = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < cv {
		goto aQ
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv + 1
aQ:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	g = cw
	goto d
aK:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ct {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	bx = a4
	goto K
ax:
	cB = D + 6849
	goto ay
az:
	cC = 1
	goto aA
aB:
	cD = D + 122704
	goto aC
L:
	if 1073741823 < bD {
		h = a7
		goto k
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		h = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = a7
	goto k
aF:
	fK = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[229])))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		cQ = bC
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[229])))
	cQ = fM
aS:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bD = fO
	a7 = cQ
	goto L
aG:
	cO = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	bD = cO
	a7 = g
	goto L
aH:
	fS = m.Env.PyObject_GetAttr(m, bE, cS)
	a = m.M
	e = fS
	goto aI
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G26
	if bF != fT {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if cU <= 1073741823 {
		goto aU
	}
	i = e
l:
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = m.G26
	if bI != f6 {
		goto aV
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		j = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cX + 1
	j = h
M:
	gi = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[230])))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cZ == 0 {
		goto aW
	}
	gk = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, bJ, cY)
	a = m.M
	f = gk
aX:
	c0 = 171
	bK = 0
	if f != 0 {
		goto aY
	}
	c1 = j
	c2 = i
	c3 = c0
	c4 = 0
	c5 = bK
aZ:
	bL = 0
	O = bL
	P = bL
	Q = c1
	R = c2
	S = bL
	T = c3
	U = c4
	V = c5
m:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		aB = O
		aC = P
		aD = R
		aE = S
		aF = T
		aG = U
		aH = V
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = O
	aC = P
	aD = R
	aE = S
	aF = T
	aG = U
	aH = V
n:
	if aD == 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto o
	}
	W = aB
	X = aC
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
p:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		aI = W
		aJ = X
		aK = Z
		aL = aa
		aM = ab
		aN = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aI = W
	aJ = X
	aK = Z
	aL = aa
	aM = ab
	aN = ac
o:
	if aJ == 0 {
		aO = aI
		aP = aK
		aQ = aL
		aR = aM
		aS = aN
		goto q
	}
	ad = aI
	ae = aJ
	af = aK
	ag = aL
	ah = aM
	ai = aN
r:
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 != 0 {
		aO = ad
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = ad
	aP = af
	aQ = ag
	aR = ah
	aS = ai
q:
	if aO == 0 {
		aT = aP
		aU = aQ
		aV = aR
		aW = aS
		goto s
	}
	aj = aO
	ak = aP
	al = aQ
	am = aR
	an = aS
t:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		aT = ak
		aU = al
		aV = am
		aW = an
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aT = ak
	aU = al
	aV = am
	aW = an
s:
	if aT == 0 {
		bo = aU
		aX = aV
		aY = aW
		goto u
	}
	bk = aT
	bl = aU
	bm = aV
	bn = aW
a0:
	e8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e8 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e9
	if e9 != 0 {
		bo = bl
		aX = bm
		aY = bn
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bo = bl
	aX = bm
	aY = bn
u:
	fa = m.G1
	Fn5641(m, fa+21055, bo, fa+2561)
	a = m.M
	fb = 0
	if aX != 0 {
		ao = fb
		ap = aX
		aq = aY
		goto e
	}
	bp = fb
	C = aY
v:
	if C == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	aZ = h
	bq = o
	a0 = bp
	goto G
e:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		bp = ao
		C = aq
		goto v
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		bp = ao
		C = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bp = ao
	C = aq
	goto v
a:
	fc = m.G1
	Fn5641(m, fc+21055, A, fc+2561)
	a = m.M
	ao = 0
	ap = d
	aq = B
	goto e
N:
	e3 = 0
	ad = e3
	ae = q
	af = dm
	ag = dj
	ah = d
	ai = e3
	goto r
a1:
	hB = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[231])))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hC)+76))
	if eV == 0 {
		goto a2
	}
	hD = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, ch, eU, z)
	a = m.M
	eW = hD
a3:
	eX = 0
	if eX <= eW {
		goto a4
	}
	aj = z
	ak = eX
	al = 193
	am = d
	an = c
	goto t
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G26
	if bM != gm {
		goto a5
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c6 <= 1073741823 {
		goto a6
	}
	p = f
x:
	bd = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	be = 7
	gE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	da = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bO = 25
	bP = 31
	bQ = 2
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = Fn5741(m, b+96, be, gE+gF+gG+74, da<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(da)>>(uint(bQ)%32))&be|(c9<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(c9)>>(uint(bQ)%32))&be)|(db<<(uint(bO)%32)>>(uint(bP)%32)+int32(uint32(db)>>(uint(bQ)%32))&be))
	a = m.M
	if d != 0 {
		goto a7
	}
	bR = 0
	O = p
	P = bR
	Q = j
	R = i
	S = bR
	T = 170
	U = bR
	V = bK
	goto m
O:
	if 1073741823 < bH {
		i = a9
		goto l
	}
	cW = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cW
	if cW != 0 {
		i = a9
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = a9
	goto l
aT:
	fU = m.G24
	if bF != fU {
		goto a8
	}
	fV = m.G24
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+44))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a8 = fX
P:
	if a8 != 0 {
		goto a9
	}
	bG = 0
	c1 = e
	c2 = bG
	c3 = 170
	c4 = bG
	c5 = bG
	goto aZ
aU:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	bH = cV
	a9 = e
	goto O
a8:
	fY = m.G25
	if bF == fY {
		fZ = m.G25
		f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
		f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		a8 = f1
		goto P
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[236])))
	f4 = m.Env.PyObject_Format(m, e, f3)
	a = m.M
	a8 = f4
	goto P
a9:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = f5
	a9 = a8
	goto O
aV:
	f7 = m.G24
	if bI != f7 {
		goto ba
	}
	f8 = m.G24
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+44))
	ga = m.T0[f9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ba = ga
Q:
	if ba != 0 {
		j = ba
		goto M
	}
	as = 0
	W = as
	X = as
	Y = i
	Z = as
	aa = 170
	ab = as
	ac = as
	goto p
ba:
	gb = m.G25
	if bI == gb {
		gc = m.G25
		gd = *(*int32)(unsafe.Add(a, uint32(gc)+44))
		ge = m.T0[gd].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ba = ge
		goto Q
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[236])))
	gh = m.Env.PyObject_Format(m, h, gg)
	a = m.M
	ba = gh
	goto Q
aW:
	gl = m.Env.PyObject_GetAttr(m, bJ, cY)
	a = m.M
	f = gl
	goto aX
bb:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g1 = m.G27
	if g0 == g1 {
		goto bc
	}
	r = 0
	G = k
	dA = b + 64 | 4
	dB = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	dC = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g2
	s = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[238])))
	if s == 0 {
		dM = r
		dN = G
		dO = F
		goto be
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dD + 1
bf:
	t = m.Env.PyObject_Vectorcall(m, G, dA, dB, s)
	a = m.M
	if r == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto S
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto T
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto U
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if t != 0 {
		goto bg
	}
	b2 = 0
	dM = b2
	dN = b2
	dO = b2
be:
	bf = dM
	bg = dN
	bh = 0
	bi = dO
	bj = 182
V:
	cg = 0
	if bg == cg {
		aB = cg
		aC = bf
		aD = bh
		aE = bi
		aF = bj
		aG = d
		aH = c
		goto n
	}
	O = cg
	P = bf
	Q = bg
	R = bh
	S = bi
	T = bj
	U = d
	V = c
	goto m
z:
	dt = 0
	O = dt
	P = bU
	Q = bV
	R = bW
	S = dt
	T = bX
	U = bY
	V = bZ
	goto m
W:
	if 1073741823 < bN {
		p = bc
		goto x
	}
	c8 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		p = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = bc
	goto x
a5:
	gn = m.G24
	if bM != gn {
		goto bh
	}
	gp = m.G24
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bb = gr
X:
	if bb != 0 {
		goto bi
	}
	bU = f
	bV = j
	bW = i
	bX = c0
	bY = 0
	bZ = bK
	goto z
a6:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	bc = f
	bN = c7
	goto W
bh:
	gs = m.G25
	if bM == gs {
		gt = m.G25
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bb = gv
		goto X
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[236])))
	gy = m.Env.PyObject_Format(m, f, gx)
	a = m.M
	bb = gy
	goto X
bi:
	gz = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = bb
	bN = gz
	goto W
a7:
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dc {
		goto Y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto Z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		A = 174
		B = 0
		goto a
	}
	di = 0
	dj = 174
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[239])))
	gI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[240])))
	gJ = m.Env.PyDict_SetItem(m, q, gH, gI)
	a = m.M
	if !(di <= gJ) {
		dl = 0
		ad = dl
		ae = q
		af = dl
		ag = dj
		ah = d
		ai = di
		goto r
	}
	dm = 0
	dn = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[241])))
	gL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[242])))
	gM = m.Env.PyDict_SetItem(m, q, gK, gL)
	a = m.M
	if gM < dm {
		goto N
	}
	at = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[243])))
	gO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[244])))
	gP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[245])))
	gQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[246])))
	c = Fn5639(m, at+814592, gN, o, gO, gP, gQ)
	a = m.M
	if c == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	if au == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	do = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[245])))
	bS = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[247])))
	gS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bS, gS)
	a = m.M
	if av == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		k = av
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dp + 1
	k = av
ab:
	ds = 185
	bT = 0
	aw = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[248])))
	gX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[244])))
	gY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[245])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[249])))
	E = Fn5639(m, aw+814608, gW, bT, gX, gY, gZ)
	a = m.M
	if E != 0 {
		goto bk
	}
	bU = bT
	bV = k
	bW = 0
	bX = ds
	bY = d
	bZ = c
	goto z
bj:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ac
	}
	gT = m.G13
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dq, gU)
	a = m.M
	if gV != 0 {
		goto bl
	}
	A = 182
	B = c
	goto a
ac:
	dr = Fn5644(m, bS)
	a = m.M
	if dr != 0 {
		k = dr
		goto ab
	}
	A = 182
	B = c
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bk:
	F = Fn5749(m, c, E)
	a = m.M
	if F != 0 {
		goto bb
	}
	bU = bT
	bV = k
	bW = E
	bX = ds
	bY = d
	bZ = c
	goto z
bc:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dw + 1
bm:
	dx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dx + 1
bn:
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	r = b1
	G = b0
	dA = b + 64
	dB = 2
	goto bd
bg:
	g3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[250])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dQ == 0 {
		goto bo
	}
	g5 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, b3, dP, t)
	a = m.M
	dR = g5
bp:
	dS = 0
	if dS <= dR {
		goto bq
	}
	aj = t
	ak = dS
	al = 182
	am = d
	an = c
	goto t
bo:
	g6 = m.Env.PyObject_SetAttr(m, b3, dP, t)
	a = m.M
	dR = g6
	goto bp
bq:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dV = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[245])))
	b4 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[251])))
	g8 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g7, b4, g8)
	a = m.M
	if ax == 0 {
		goto br
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		l = ax
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW + 1
	l = ax
af:
	dZ = 191
	b5 = 0
	ay = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[248])))
	hd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[244])))
	he = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[245])))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[252])))
	H = Fn5639(m, ay+814624, hc, b5, hd, he, hf)
	a = m.M
	if H != 0 {
		goto bs
	}
	d0 = 0
	W = b5
	X = d0
	Y = l
	Z = d0
	aa = dZ
	ab = d
	ac = c
	goto p
br:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto ag
	}
	g9 = m.G13
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dX, ha)
	a = m.M
	if hb != 0 {
		goto bt
	}
	A = 187
	B = c
	goto a
ag:
	dY = Fn5644(m, b4)
	a = m.M
	if dY != 0 {
		l = dY
		goto af
	}
	A = 187
	B = c
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bs:
	I = Fn5749(m, c, H)
	a = m.M
	if I == 0 {
		W = b5
		X = 0
		Y = l
		Z = H
		aa = dZ
		ab = d
		ac = c
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto ah
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	hg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hh = m.G27
	if hg == hh {
		goto bu
	}
	u = 0
	J = l
	d7 = b + 64 | 4
	d8 = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	b8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hj
	v = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[254])))
	if v == 0 {
		ei = I
		ej = u
		ek = J
		goto bw
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = d9 + 1
bx:
	w = m.Env.PyObject_Vectorcall(m, J, d7, d8, v)
	a = m.M
	if u == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto ai
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	if w != 0 {
		goto by
	}
	b9 = 0
	ei = b9
	ej = b9
	ek = b9
bw:
	bf = ei
	bg = ej
	bh = ek
	bi = 0
	bj = 187
	goto V
bu:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < d3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3 + 1
bz:
	d4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < d4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = d4 + 1
bA:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto al
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	u = b7
	J = b6
	d7 = b + 64
	d8 = 2
	goto bv
by:
	hk = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[255])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hl)+76))
	if em == 0 {
		goto bB
	}
	hm = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, ca, el, w)
	a = m.M
	en = hm
bC:
	eo = 0
	if eo <= en {
		goto bD
	}
	aj = w
	ak = eo
	al = 187
	am = d
	an = c
	goto t
bB:
	hn = m.Env.PyObject_SetAttr(m, ca, el, w)
	a = m.M
	en = hn
	goto bC
bD:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	er = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[245])))
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[251])))
	hp = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ho, cb, hp)
	a = m.M
	if az == 0 {
		goto bE
	}
	es = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < es {
		n = az
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = es + 1
	n = az
an:
	ev = 0
	aA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[248])))
	hu = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[244])))
	hv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[245])))
	hw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[256])))
	K = Fn5639(m, aA+814640, ht, ev, hu, hv, hw)
	a = m.M
	if K != 0 {
		goto bF
	}
	bk = n
	bl = 197
	bm = d
	bn = c
	goto a0
bE:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ao
	}
	hq = m.G13
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, et, hr)
	a = m.M
	if hs != 0 {
		goto bG
	}
	A = 193
	B = c
	goto a
ao:
	eu = Fn5644(m, cb)
	a = m.M
	if eu != 0 {
		n = eu
		goto an
	}
	A = 193
	B = c
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bF:
	L = Fn5749(m, c, K)
	a = m.M
	if L == 0 {
		ad = ev
		ae = K
		af = n
		ag = 197
		ah = d
		ai = c
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ap
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	hx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hy = m.G27
	if hx == hy {
		goto bH
	}
	eC = b + 64 | 4
	x = 0
	N = n
	eD = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ce = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hA
	y = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[254])))
	if y == 0 {
		eN = L
		eO = x
		eP = N
		goto bJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eE + 1
bK:
	z = m.Env.PyObject_Vectorcall(m, N, eC, eD, y)
	a = m.M
	if x == 0 {
		goto C
	}
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto C
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	if z != 0 {
		goto a1
	}
	cf = 0
	eN = cf
	eO = cf
	eP = cf
bJ:
	bf = 0
	bg = eN
	bh = eO
	bi = eP
	bj = 193
	goto V
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ey + 1
bL:
	ez = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ez {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ez + 1
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	eC = b + 64
	x = cd
	N = cc
	eD = 2
	goto bI
a2:
	hE = m.Env.PyObject_SetAttr(m, ch, eU, z)
	a = m.M
	eW = hE
	goto a3
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		ao = e0
		ap = d
		aq = c
		goto e
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ao = e2
	ap = d
	aq = c
	goto e
}
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, b, al, bT, z, am, P, an, Q, ao, bU, bV, R, ap, S, aq int32
	var A, bW, bX, bY, bZ, b0, ar, T, U, as, b1, at, au, V, k, l int32
	var b2, b3, b4, b5, av, b6, j, b7, c, d, aw, b8, b9, ca, s, W int32
	var ax, X, ay, az, aA, aB, t, aC, Y, Z, aa, cb, cc, ab, aD, cd int32
	var ce, ac, cf, cg, u, aE, B, aF, aG, ch, C, ci, aH, cj, aI, ck int32
	var aJ, aK, cl, aL, cm, cn, aM, aN, aO, aP, aQ, co, aR, cp, aS, cq int32
	var aT, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ad, cB, aU, cC, aV int32
	var aW, aX, cD, aY, aZ, a0, cE, a1, cF, a2, a3, a4, cG, a5, cH, a6 int32
	var a7, v, n, cI, a8, a9, ba, cJ, bb, cK, bc, cL, bd, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, D, cW, cX, cY, be, bf, cZ, c0, E int32
	var c1, ae, F, e, bg, bh, bi, c2, bj, bk, af, G, bl, g, bm, bn int32
	var o, bo, bp, bq, br, bs, bt, bu, ag, bv, f, H, ah, p, I, bw int32
	var bx, by, bz, bA, c3, ai, bB, c4, c5, bC, bD, q, r, bE, bF, bG int32
	var i, h, J, bH, bI, K, bJ, bK, w, L, c6, c7, c8, N, bL, bM int32
	var O, bN, bO, bP, x, y int32
	var c9 int64
	var da, db, bQ, aj, dc, bR, ak, dd float64
	_, _, _, _ = bY, cz, cU, c8
	bS = m.G0
	b = bS - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	al = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	c9 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c9
	if l3 == 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto x
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto y
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 15868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, A+122245, b+32)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	bP = m.G1
	Fn6726(m, bP+15837, 335, bP+1482)
	a = m.M
	x = 0
	y = b
h:
	m.G0 = y + 112
	return x
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L + 15868
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L + 27185
	c6 = m.G10
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, L+122245, b+64)
	a = m.M
	goto f
P:
	w = k + 2
	goto c
Q:
	w = k + 3
	goto c
i:
	b6 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[260])))
	b7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == b7 {
		goto z
	}
	if c == j {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G25
	if aw != b8 {
		goto R
	}
	b9 = Fn6858(m, c, j)
	a = m.M
	ac = b9
S:
	if 0 <= ac {
		aF = ac
		goto A
	}
	ag = 336
B:
	bv = m.G1
	Fn6726(m, bv+15837, ag, bv+1482)
	a = m.M
	i = 0
	h = b
d:
	J = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if J == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if K == 0 {
		x = i
		y = h
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		x = i
		y = h
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		x = i
		y = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = i
	y = h
	goto h
C:
	ar = (2 - l2) & 3
	if ar == 0 {
		V = l2
		goto T
	}
	T = l2
	U = b + 104 + l2<<2
	as = ar
U:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b1 == 0 {
		w = T
		goto c
	}
	at = T + 1
	au = as + -1
	if au != 0 {
		T = at
		U = U + 4
		as = au
		goto U
	}
	V = at
T:
	if uint32(l2+1) < 3 {
		goto i
	}
	k = V
	l = b + 104 + V<<2
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b2 == 0 {
		w = k
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b3 != 0 {
		goto W
	}
	w = k + 1
	goto c
M:
	bZ = m.G1
	b0 = Fn6817(m, l3, am, b+88, b+104, l2, z, bZ+15868)
	a = m.M
	if b0 < 0 {
		goto f
	}
	goto C
x:
	if l2 != 2 {
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto i
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	bU = m.G1
	bV = Fn6817(m, l3, am, b+88, b+104, l2, z, bU+15868)
	a = m.M
	if bV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto C
N:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto y
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b4 == 0 {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b5 == 0 {
		goto Q
	}
	av = k + 4
	if av != 2 {
		k = av
		l = l + 16
		goto V
	}
	goto i
ab:
	bG = m.G1
	Fn6726(m, bG+15837, ah, bG+1482)
	a = m.M
	i = 0
	h = b
	goto d
k:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		i = q
		h = b
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		i = q
		h = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = q
	h = b
	goto d
D:
	q = 0
	r = bD
	goto k
ac:
	c3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[260])))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		bC = ai
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[260])))
	bC = c5
ad:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bC
	i = H
	h = b
	goto d
E:
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if p == 0 {
		goto ab
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bA = m.G1
	Fn6726(m, bA+15837, ah, bA+1482)
	a = m.M
	bD = p
	goto D
a:
	H = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto ac
	}
	ah = 339
	p = 0
	I = f
	goto E
b:
	ag = 339
	goto B
ae:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G24
	if cW != cX {
		goto af
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cY&2 != 0 {
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		e = c
		goto H
	}
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	ae = bf
	F = c
ah:
	if 1073741823 < ae {
		e = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	e = F
H:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
ai:
	bh = Fn6851(m, e, d)
	a = m.M
	if 0 <= bh {
		goto aj
	}
	ah = 348
	p = e
	I = d
	goto E
j:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G25
	if aG != ch {
		goto ak
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G25
	if C != ci {
		goto al
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_add(da, db))
	a = m.M
	if aH != 0 {
		f = aH
		goto a
	}
	goto b
A:
	if aF == 0 {
		goto ae
	}
	goto j
l:
	aF = int32(uint32(B^-1) >> 31)
	goto A
q:
	if u == 0 {
		goto j
	}
	if s&2 != 0 {
		goto am
	}
	aE = u
an:
	B = aE
	goto l
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = cf - cg
	goto q
z:
	cd = m.Env.PyObject_RichCompare(m, c, j, int32(5))
	a = m.M
	ce = Fn6724(m, cd)
	a = m.M
	ac = ce
	goto S
R:
	ca = m.G24
	if aw != ca {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s != W {
		goto ap
	}
	t = int32(uint32(s) >> 3)
aq:
	if t == 0 {
		goto j
	}
	if t == 1 {
		goto ao
	}
	aC = t<<2 + 8
	Y = t
	Z = j + aC
	aa = c + aC
ar:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = cb - cc
	if uint32(Y) < 2 {
		u = ab
		goto q
	}
	aD = -4
	if ab == 0 {
		Y = Y + -1
		Z = Z + aD
		aa = aa + aD
		goto ar
	}
	u = ab
	goto q
ap:
	ax = 3
	X = s & ax
	ay = W & ax
	if !(uint32(X) <= uint32(ay)) {
		B = -1
		goto l
	}
	if !(uint32(ay) <= uint32(X)) {
		B = 1
		goto l
	}
	az = 3
	aA = int32(uint32(s) >> (uint(az) % 32))
	aB = (aA - int32(uint32(W)>>(uint(az)%32))) * (1 - X)
	if aB != 0 {
		B = aB
		goto l
	}
	t = aA
	goto aq
am:
	aE = 0 - u
	goto an
r:
	if D != 0 {
		f = D
		goto a
	}
	goto b
as:
	cV = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	D = cV
	goto r
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	if a9 == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 0 {
		goto m
	}
	cJ = m.G32
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if cJ != bb {
		D = bb
		goto r
	}
	cK = m.G32
	bc = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < bc {
		goto m
	}
	cL = m.G32
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = bd
	if bd != 0 {
		goto m
	}
	cM = m.G32
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	cS = m.G10
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, cR+122549, b+16)
	a = m.M
	goto b
t:
	dd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a8 = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, dd))
	a = m.M
	if a8 != 0 {
		f = a8
		goto a
	}
	goto b
at:
	ak = base.F64_convert_i32_s(a6)
	goto t
au:
	bR = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bR, float64(-1)) != 0 {
		ak = bR
		goto t
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		ak = float64(-1)
		goto t
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	f = n
	goto a
ak:
	cA = m.G24
	if aG != cA {
		goto as
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G24
	if ad != cB {
		goto av
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aU) {
		goto aw
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cC * (1 - aU&3)
	if aV != 0 {
		goto ax
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aW {
		f = c
		goto a
	}
	v = aW
	n = c
	goto e
al:
	cj = m.G24
	if C != cj {
		goto ay
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aI) {
		goto az
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = ck * (1 - aI&3)
	if aJ != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aK {
		f = d
		goto a
	}
	v = aK
	n = d
	goto e
ay:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if cm&1 == 0 {
		goto u
	}
	cn = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if aM == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto u
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if aO != 0 {
		f = aO
		goto a
	}
	goto b
v:
	dc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aL = m.Env.PyFloat_FromDouble(m, base.F64_add(aj, dc))
	a = m.M
	if aL != 0 {
		f = aL
		goto a
	}
	goto b
aA:
	aj = base.F64_convert_i32_s(aJ)
	goto v
az:
	bQ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(bQ, float64(-1)) != 0 {
		aj = bQ
		goto v
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		aj = float64(-1)
		goto v
	}
	goto b
u:
	aP = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if aP == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto n
	}
	co = m.G32
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if co != aR {
		D = aR
		goto r
	}
	cp = m.G32
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aS {
		goto n
	}
	cq = m.G32
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = aT
	if aT != 0 {
		goto n
	}
	cr = m.G32
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	cw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, cw+122549, b)
	a = m.M
	goto b
av:
	cG = m.G25
	if ad != cG {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a5) {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = cH * (1 - a5&3)
	if a6 != 0 {
		goto at
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a7 {
		f = c
		goto a
	}
	v = a7
	n = c
	goto e
I:
	cF = m.G24
	a2 = *(*int32)(unsafe.Add(a, uint32(cF)+48))
	if a2 == 0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto s
	}
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if a4 != 0 {
		f = a4
		goto a
	}
	goto b
aw:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cE&1 == 0 {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a1 {
		f = d
		goto a
	}
	v = a1
	n = d
	goto e
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aX) {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = cD * (1 - aX&3)
	if aY != 0 {
		goto aB
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ < 1073741824 {
		v = aZ
		n = d
		goto e
	}
	f = d
	goto a
aB:
	a0 = m.Env.PyLong_FromSsize_t(m, aY+aV)
	a = m.M
	if a0 != 0 {
		f = a0
		goto a
	}
	goto b
J:
	if E != 0 {
		goto aC
	}
	ag = 347
	goto B
af:
	c0 = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	E = c0
	goto J
ag:
	cZ = Fn6876(m, c)
	a = m.M
	E = cZ
	goto J
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = c1
	F = E
	goto ah
aj:
	if bh == 0 {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bi + 1
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = c2
	G = e
aF:
	if 1073741823 < af {
		g = G
		goto w
	}
	bl = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		g = G
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = G
w:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto aG
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		q = o
		r = e
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		q = o
		r = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = o
	r = e
	goto k
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bj <= 1073741823) {
		g = d
		goto w
	}
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	af = bk
	G = d
	goto aF
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bu = m.G1
	Fn6726(m, bu+15837, 348, bu+1482)
	a = m.M
	bD = e
	goto D
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bf, eh, am, bg, aL, bh, aM, bi, ei, ej, aN, bj, aO, bk int32
	var an, ek, el, em, en, eo, bl, aP, aQ, bm, ep, bn, bo, aR, C, D int32
	var eq, er, es, et, bp, c, E, bq, br, O, eu, aS, t, ev, bs, aT int32
	var bt, aU, bu, ew, aV, h, i, bv, ex, aW, ey, P, bw, bx, ez, eA int32
	var eB, by, j, eC, bz, eD, bA, eE, eF, u, bB, bC, bD, eG, eH, k int32
	var eI, eJ, eK, eL, eM, aX, bE, bF, bG, bH, bI, bJ, bK, eN, aY, eO int32
	var Q, bL, bM, eP, eQ, eR, aZ, bN, bO, eS, a0, eT, R, bP, bQ, eU int32
	var eV, eW, bR, l, eX, bS, eY, bT, eZ, e0, f, bU, bV, e1, e2, ao int32
	var ap, bW, bX, bY, bZ, S, b0, F, b1, a1, b2, b3, b4, b5, b6, T int32
	var e3, e4, G, b7, b8, b9, ca, cb, cc, a2, cd, e5, a3, e6, U, ce int32
	var cf, e7, e8, e9, cg, n, fa, ch, fb, ci, fc, fd, g, cj, ck, fe int32
	var ff, aq, ar, cl, cm, cn, co, V, H, cp, cq, fg, fh, v, cr, cs int32
	var ct, cu, cv, cw, cx, cy, fi, W, X, cz, as, cA, cB, cC, cD, cE int32
	var cF, cG, I, J, K, cH, cI, Y, Z, aa, o, at, cJ, cK, cL, au int32
	var cM, cN, cO, av, cP, cQ, cR, cS, fj, w, q, fk, cT, fl, fm, fn int32
	var fo, fp, a4, cU, a5, cV, fq, cW, a6, cX, fr, fs, a7, cY, e, cZ int32
	var c0, ft, a8, fu, ab, c1, c2, fv, fw, fx, c3, d, c4, r, fy, fz int32
	var c5, c6, x, fA, fB, fC, c7, c8, fD, fE, a9, ba, c9, da, db, dc int32
	var ac, dd, L, de, df, fF, fG, ad, dg, dh, di, dj, dk, dl, ae, dm int32
	var dn, aw, do, y, z, A, af, ax, dp, dq, dr, ds, dt, du, dv, p int32
	var bb, fH, dw, dx, bc, dy, ag, dz, bd, dA, ah, dB, ai, dC, dD, dE int32
	var ay, dF, dG, dH, dI, dJ, dK, N, az, aA, fI, fJ, aB, dL, dM, dN int32
	var dO, dP, dQ, be, aj, dR, aC, dS, dT, dU, dV, dW, dX, aD, dY, dZ int32
	var aE, d0, d1, aF, d2, d3, d4, B, s, d5, d6, aG, d7, d8, aH, d9 int32
	var ea, ak, aI, fK, fL, fM, aJ, eb, ec, aK, ed, ee, ef, al int32
	var fN int64
	_, _, _ = em, fJ, fM
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eh
	fN = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fN
	if l3 == 0 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto R
	}
	bg = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto S
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 66096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27185
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, an+122245, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aK == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	ef = m.G1
	Fn8890(m, ef+65990, 2485, ef+2197)
	a = m.M
	al = 0
d:
	m.G0 = b + 112
	return al
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 66096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27185
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aI+122245, b+32)
	a = m.M
	goto b
aC:
	ak = C + 2
	goto a
aD:
	ak = C + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aE:
	br = b + 68
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aS = eu
aF:
	t = *(*int32)(unsafe.Add(a, uint32(aS)))
	if t == 0 {
		goto aG
	}
	ev = m.G5
	if t != ev {
		goto aH
	}
aG:
	bs = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bs != 0 {
		aS = bs
		goto aF
	}
	aT = 0
	aV = aT
	h = aT
	i = aT
aI:
	bv = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[263])))
	aW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[264])))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aW, ey)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		j = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bw + 1
	j = P
T:
	eC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[265])))
	eD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bA == 0 {
		goto aK
	}
	eE = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	u = eE
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto aM
	}
	I = j
	J = c
	K = 2496
n:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cH {
		Y = J
		Z = K
		goto f
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	if cI != 0 {
		Y = J
		Z = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	Y = J
	Z = K
f:
	aa = Y
	o = Z
g:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto o
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == cL {
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto p
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == cO {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+88))
	fj = m.G17
	if cS == cR {
		aj = o
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	q = *(*int32)(unsafe.Add(a, uint32(fj)))
	if w == q {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if cT&67108864 == 0 {
		goto aN
	}
	fl = Fn9088(m, w, q)
	a = m.M
	a7 = fl
U:
	if a7 == 0 {
		aj = o
		goto h
	}
r:
	cY = m.G1
	Fn8890(m, cY+65990, o, cY+2197)
	a = m.M
	Fn9006(m, O, b+108, b+104, b+100)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ + 1
aO:
	c0 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[263])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[266])))
	fu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a8, fu)
	a = m.M
	if ab == 0 {
		goto aP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		d = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1 + 1
	d = ab
V:
	c4 = 0
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aQ
	}
	y = d
	z = 0
	A = c4
s:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	if y == ax {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	dv = *(*int32)(unsafe.Add(a, uint32(af)+92))
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = bb
	if p == bb {
		goto aR
	}
	fH = m.G5
	if p != fH {
		goto aS
	}
aR:
	if p == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	dA = 0
	ah = dA
	dB = bb
	ai = dA
aT:
	Fn9006(m, af, b+96, b+92, b+88)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(af)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dB
	if ay == 0 {
		goto x
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dF {
		goto x
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG
	if dG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if fI == N {
		goto X
	}
	fJ = m.Env.PyException_SetTraceback(m, aA, N)
	a = m.M
X:
	aB = *(*int32)(unsafe.Add(a, uint32(af)+88))
	*(*int32)(unsafe.Add(a, uint32(af)+88)) = aA
	if aB == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	aj = 2506
h:
	dR = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aV
	if aC == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	d4 = m.G1
	Fn8890(m, d4+65990, aj, d4+2197)
	a = m.M
	B = aa
	s = 0
i:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto Y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
J:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		al = s
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		al = s
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		al = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	al = s
	goto d
Z:
	bl = (2 - l2) & 3
	if bl == 0 {
		aR = l2
		goto aU
	}
	aP = l2
	aQ = b + 56 + l2<<2
	bm = bl
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if ep == 0 {
		ak = aP
		goto a
	}
	bn = aP + 1
	bo = bm + -1
	if bo != 0 {
		aP = bn
		aQ = aQ + 4
		bm = bo
		goto aV
	}
	aR = bn
aU:
	if uint32(l2+1) < 3 {
		goto e
	}
	C = aR
	D = b + 56 + aR<<2
aW:
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if eq == 0 {
		ak = C
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if er != 0 {
		goto aX
	}
	ak = C + 1
	goto a
az:
	en = m.G1
	eo = Fn8994(m, l3, bg, b+64, b+56, l2, am, en+66096)
	a = m.M
	if eo < 0 {
		goto b
	}
	goto Z
R:
	if l2 != 2 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	goto e
S:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bi + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	ei = m.G1
	ej = Fn8994(m, l3, bg, b+64, b+56, l2, am, ei+66096)
	a = m.M
	if ej < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto Z
aA:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto S
aX:
	es = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if et == 0 {
		goto aD
	}
	bp = C + 4
	if bp != 2 {
		C = bp
		D = D + 16
		goto aW
	}
	goto e
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bt + 1
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bu + 1
a3:
	ew = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	aV = t
	h = aU
	i = ew
	goto aI
aa:
	aa = c
	o = 2496
	goto g
aJ:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto a4
	}
	ez = m.G13
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bx, eA)
	a = m.M
	if eB == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	by = Fn8893(m, aW)
	a = m.M
	if by == 0 {
		goto aa
	}
	j = by
	goto T
aK:
	eF = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	u = eF
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	bD = 2496
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[267])))
	k = m.Env.PyObject_RichCompare(m, u, eH, int32(5))
	a = m.M
	if k == 0 {
		Y = c
		Z = bD
		goto f
	}
	eI = m.G22
	if k == eI {
		goto ac
	}
	eJ = m.G21
	if k == eJ {
		goto ac
	}
	eK = m.G5
	if k != eK {
		goto a5
	}
ac:
	eL = m.G22
	aX = base.B2i32(k == eL)
a6:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if aX < 0 {
		Y = c
		Z = bD
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	if aX == bI {
		goto a7
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
a8:
	bK = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[263])))
	aY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[268])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aY, eO)
	a = m.M
	if Q == 0 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	T = Q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, e4, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto af
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if G != 0 {
		goto bc
	}
	aa = c
	o = 2501
	goto g
a5:
	eM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aX = eM
	goto a6
ah:
	cz = *(*int32)(unsafe.Add(a, uint32(O)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aV
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if as == cA {
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cB {
		goto K
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cC
	if cC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto L
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if i == 0 {
		B = W
		s = X
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		B = W
		s = X
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		B = W
		s = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	B = W
	s = X
	goto i
a7:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[263])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[270])))
	eT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a0, eT)
	a = m.M
	if R == bN {
		goto bd
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		l = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
	l = R
ai:
	eX = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[271])))
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bT == 0 {
		goto be
	}
	eZ = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, l, bS)
	a = m.M
	f = eZ
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f != 0 {
		goto bg
	}
	I = l
	J = c
	K = 2504
	goto n
a9:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aj
	}
	eP = m.G13
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bM, eQ)
	a = m.M
	if eR != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
bi:
	I = c
	J = c
	K = 2501
	goto n
aj:
	aZ = Fn8893(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		T = aZ
		goto bb
	}
	goto bi
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
M:
	aa = c
	o = 2504
	goto g
bd:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto bj
	}
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bQ, eV)
	a = m.M
	if eW == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bR = Fn8893(m, a0)
	a = m.M
	if bR == 0 {
		goto M
	}
	l = bR
	goto ai
be:
	e0 = m.Env.PyObject_GetAttr(m, l, bS)
	a = m.M
	f = e0
	goto bf
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto ak
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G27
	if e1 == e2 {
		goto bk
	}
	S = f
	b0 = -2147483647
	F = 0
	b1 = br
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a1 = Fn8876(m, S, b1, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	if F == 0 {
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if a1 == b6 {
		goto M
	}
	W = c
	X = a1
	goto ah
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bW {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW + 1
bm:
	bX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto am
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	S = ap
	b0 = 2
	F = ao
	b1 = b + 64
	goto bl
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[263])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[270])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a3, e6)
	a = m.M
	if U == a2 {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		n = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ce + 1
	n = U
ao:
	fa = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[271])))
	fb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if ci == 0 {
		goto bp
	}
	fc = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, n, ch)
	a = m.M
	g = fc
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if g != 0 {
		goto br
	}
	I = n
	J = G
	K = 2502
	goto n
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = G
	X = fi
	goto ah
j:
	aa = G
	o = 2502
	goto g
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bt
	}
	e7 = m.G13
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cf, e8)
	a = m.M
	if e9 == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cg = Fn8893(m, a3)
	a = m.M
	if cg == 0 {
		goto j
	}
	n = cg
	goto ao
bp:
	fd = m.Env.PyObject_GetAttr(m, n, ch)
	a = m.M
	g = fd
	goto bq
br:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ap
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ff = m.G27
	if fe == ff {
		goto bu
	}
	V = g
	H = 0
	cp = br
	cq = -2147483647
bv:
	fg = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	fh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[272])))
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
bw:
	cs = m.Env.PyObject_Vectorcall(m, V, cp, cq, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cs
	if H == 0 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto O
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto aq
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cs != 0 {
		goto bs
	}
	goto j
bu:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto as
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	V = ar
	H = aq
	cp = b + 64
	cq = 2
	goto bv
aN:
	fm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto k
	}
	if -1 < cT {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if fo&1073741824 == 0 {
		goto k
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fp&64 == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+172))
	if a4 == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if cU < 1 {
		aj = o
		goto h
	}
	a5 = a4 + 16
	cV = cU
bA:
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fq == q {
		goto r
	}
	cW = cV + -1
	if cW == 0 {
		aj = o
		goto h
	}
	a5 = a5 + 4
	cV = cW
	goto bA
k:
	fs = m.Env.PyErr_GivenExceptionMatches(m, w, q)
	a = m.M
	a7 = fs
	goto U
bz:
	a6 = w
bB:
	if a6 == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cX != q {
		a6 = cX
		goto bB
	}
	goto r
bC:
	fr = m.G15
	a7 = base.B2i32(q == fr)
	goto U
l:
	do = 0
	y = do
	z = do
	A = aw
	goto s
P:
	aw = 0
	goto l
aP:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bD
	}
	fv = m.G13
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, c2, fw)
	a = m.M
	if fx == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn8893(m, a8)
	a = m.M
	if c3 == 0 {
		goto P
	}
	d = c3
	goto V
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fz = m.G26
	if fy != fz {
		goto bE
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		x = e
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
	x = e
at:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[273])))
	fC = m.Env.PyDict_SetItem(m, r, fB, x)
	a = m.M
	if 0 <= fC {
		goto bF
	}
	y = d
	z = r
	A = x
	goto s
bE:
	c6 = m.Env.PyObject_Str(m, e)
	a = m.M
	if c6 == 0 {
		y = d
		z = r
		A = c4
		goto s
	}
	x = c6
	goto at
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto au
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = m.G27
	if fD == fE {
		goto bG
	}
	ac = d
	dd = b + 64 | 4
	L = 0
	de = -2147483645
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	df = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	ad = Fn8876(m, ac, dd, de)
	a = m.M
	if L == 0 {
		goto Q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	dk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dk {
		goto aw
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dl
	if dl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if ad == 0 {
		goto P
	}
	ae = 0
	Fn8931(m, ad, ae, ae)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dm {
		aw = ae
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dn
	if dn != 0 {
		aw = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aw = ae
	goto l
bG:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9 + 1
bI:
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bJ:
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto ax
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ac = a9
	dd = b + 64
	L = ba
	de = 4
	goto bH
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dy {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dy + 1
bK:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ag != 0 {
		goto bL
	}
	bd = 0
ay:
	ah = bd
	dB = p
	ai = bc
	goto aT
bL:
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		bd = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dz + 1
	bd = ag
	goto ay
}
func Fn9683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, ff, b, fg, a8, a9, b4, fh, fi, t, aE, fj, fk, fl, aF, b5 int32
	var i, fm, aG, fn, fo, fp, b6, b7, b8, aH, b9, fq, ca, cb, u, fr int32
	var fs, cc, cd, ce, cf, cg, ch, ci, cj, ft, fu, fv, fw, fx, fy, fz int32
	var j, ck, aI, cl, fA, cm, cn, v, fB, fC, co, cp, cq, cr, aJ, fD int32
	var fE, r, fF, fG, ba, bb, cs, ct, cu, cv, cw, F, aK, cx, cy, fH int32
	var w, cz, Y, cA, cB, cC, cD, cE, cF, cG, bc, cH, cI, x, cJ, fI int32
	var Z, fJ, fK, fL, fM, fN, d, cK, cL, cM, cN, cO, fO, fP, cP, cQ int32
	var aL, cR, fQ, bd, aM, cS, fR, cT, be, cU, aa, aN, cV, bf, cW, cX int32
	var cY, ab, fS, fT, fU, fV, bg, cZ, c0, c1, fW, fX, fY, aO, c2, aP int32
	var c3, bh, c4, c5, c6, bi, c7, ac, ad, ae, c8, c9, e, da, db, fZ int32
	var f0, aQ, G, dc, f1, H, f2, af, f3, f4, dd, de, df, dg, dh, di int32
	var l, n, o, dj, f5, bj, f6, ag, dk, dl, f7, f8, f9, dm, g, dn int32
	var ga, bk, gb, ah, do, dp, gc, gd, ge, dq, k, dr, ds, ai, gf, gg int32
	var bl, bm, dt, du, dv, dw, I, aj, dx, dy, ak, dz, dA, dB, dC, dD int32
	var dE, gh, gi, bn, bo, dF, dG, dH, dI, J, dJ, al, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, bp, bq, br, dU, dV, gj, gk, gl, gm, gn int32
	var bs, bt, bu, aR, bv, bw, y, dW, gp, am, gq, gr, gs, gt, gu, c int32
	var dX, dY, dZ, gv, gw, d0, d1, aS, d2, gx, bx, aT, d3, gy, d4, by int32
	var d5, an, aU, d6, d7, d8, h, d9, ea, ao, gz, gA, gB, gC, bz, eb int32
	var ec, ed, gD, gE, gF, aV, ee, aW, ef, bA, eg, eh, ei, bB, ej, ap int32
	var aq, ar, ek, el, f, em, en, gG, eo, gH, aX, K, gI, L, gJ, as int32
	var gK, gL, ep, eq, er, es, et, eu, z, A, B, ev, gM, bC, gN, at int32
	var ew, ex, gO, gP, gQ, ey, p, gR, gS, bD, bE, ez, eA, eB, eC, au int32
	var eD, N, eE, gT, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bF, bG int32
	var bH, eP, eQ, gU, gV, gW, gX, gY, O, P, Q, eR, av, bI, bJ, bK int32
	var bL, eS, eT, bM, bN, bO, bP, bQ, aY, aZ, a0, a1, a2, eU, eV, aw int32
	var ax, ay, az, a3, a4, a5, a6, eW, eX, R, S, T, q, bR, aA, bS int32
	var bT, bU, bV, bW, eY, eZ, bX, bY, aB, bZ, aC, e0, e1, e2, e3, e4 int32
	var e5, b0, U, V, W, X, e6, e7, C, D, E, e8, e9, fa, fb, s int32
	var a7, fc, fd, fe, aD int32
	var gZ, b1, b2 int64
	_, _, _, _, _, _, _, _, _, _, _ = fl, fp, fr, fx, fB, fV, fY, gn, gC, gF, gY
	b3 = 0
	ff = m.G0
	b = ff - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b3
	fg = m.G1
	gZ = *(*int64)(unsafe.Add(a, uint32(fg)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gZ
	if l3 == b3 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG + 64073
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG + 122704
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aG+122245, b+112)
	a = m.M
b:
	fe = m.G1
	Fn9512(m, fe+64055, 208, fe+2533)
	a = m.M
	aD = 0
h:
	m.G0 = b + 208
	return aD
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a7 == 0 {
		aD = s
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fc {
		aD = s
		goto h
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fd
	if fd != 0 {
		aD = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aD = s
	goto h
i:
	if C == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if E == 0 {
		s = D
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		s = D
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		s = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = D
	goto d
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		C = V
		D = W
		E = X
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		C = V
		D = W
		E = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = V
	D = W
	E = X
	goto i
F:
	if aC == 0 {
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e2
	if e2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if aB == 0 {
		goto n
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	if e4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	e5 = m.G1
	Fn9512(m, e5+64055, e0, e5+2533)
	a = m.M
	b0 = 0
	if bX == b0 {
		C = bY
		D = b0
		E = bZ
		goto i
	}
	U = bX
	V = bY
	W = b0
	X = bZ
	goto j
o:
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	bX = bR
	bY = bV
	aB = bS
	bZ = bW
	aC = bT
	e0 = bU
	goto F
e:
	q = 0
	if R == q {
		bX = q
		bY = q
		aB = q
		bZ = q
		aC = S
		e0 = T
		goto F
	}
	bR = q
	aA = R
	bS = q
	bT = S
	bU = T
	bV = q
	bW = q
	goto o
H:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		R = a4
		S = a5
		T = a6
		goto e
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eX
	if eX != 0 {
		R = a4
		S = a5
		T = a6
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	R = a4
	S = a5
	T = a6
	goto e
k:
	if aw == 0 {
		R = ax
		S = ay
		T = az
		goto e
	}
	a3 = aw
	a4 = ax
	a5 = ay
	a6 = az
	goto H
I:
	eU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eU {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eV
	if eV != 0 {
		aw = aZ
		ax = a0
		ay = a1
		az = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aw = aZ
	ax = a0
	ay = a1
	az = a2
	goto k
J:
	if bM == 0 {
		aw = bN
		ax = bO
		ay = bP
		az = bQ
		goto k
	}
	aY = bM
	aZ = bN
	a0 = bO
	a1 = bP
	a2 = bQ
	goto I
p:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto K
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	bM = bK
	bN = 0
	bO = bI
	bP = bJ
	bQ = bL
	goto J
c:
	eR = 0
	av = O
	bI = eR
	bJ = eR
	bK = P
	bL = Q
	goto p
q:
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	gU = Fn9522(m)
	a = m.M
	if gU != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	gV = m.G1
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, gV+52540, b+96)
	a = m.M
ax:
	bM = K
	bN = bF
	bO = 0
	bP = 0
	bQ = 213
	goto J
M:
	eO = m.G1
	Fn9512(m, eO+64055, eM, eO+2533)
	a = m.M
	U = eK
	V = eL
	W = 0
	X = eN
	goto j
f:
	ev = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[277])))
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[278])))
	gN = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bC, gN)
	a = m.M
	if at == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		p = at
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ew + 1
	p = at
N:
	gR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gS = m.G27
	if gR == gS {
		goto az
	}
	au = p
	eD = b + 176 | 4
	N = 0
	eE = -2147483644
aA:
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	eF = Fn9505(m, au, eD, eE)
	a = m.M
	if N == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if eF == 0 {
		goto s
	}
	U = z
	V = A
	W = eF
	X = B
	goto j
P:
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	z = er
	A = es
	B = eu
	goto f
aB:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto Q
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	gG = m.G1
	eo = 0
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if K != 0 {
		goto aC
	}
	bF = eo
	bG = gG + 27185
	bH = 0
	goto q
R:
	O = c
	P = 0
	Q = 213
	goto c
aD:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aB
	}
	goto R
t:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		z = ap
		A = aq
		B = ar
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el == 0 {
		er = ap
		es = aq
		et = c
		eu = ar
		goto P
	}
	z = ap
	A = aq
	B = ar
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(bB))) = ej + 1
	ap = eh
	aq = ei
	ar = bB
	goto t
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ee {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee + 1
aF:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ef {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ef + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= eg {
		ap = aV
		aq = aW
		ar = bA
		goto t
	}
	eh = aV
	ei = aW
	bB = bA
	ej = eg
	goto S
T:
	if ao < 4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	gz = m.G1
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+122329, b+64)
	a = m.M
	goto R
aI:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ea == 3 {
		goto aE
	}
	ao = ea
	goto T
a:
	d9 = m.G1
	Fn9512(m, d9+64055, h, d9+2533)
	a = m.M
	s = 0
	goto d
u:
	aU = 213
	d6 = m.G1
	Fn9512(m, d6+33833, aU, d6+2533)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		h = aU
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	h = aU
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dW + 1
aJ:
	gp = m.G2
	am = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[279])))
	gr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[280])))
	gs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[281])))
	gt = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[282])))
	gu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[283])))
	c = Fn9662(m, gq, gp+5279, gr, y, gs, gt, gu)
	a = m.M
	if c == 0 {
		an = y
		goto u
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = m.G29
	if dZ == gv {
		goto aI
	}
	gw = m.G28
	if dZ != gw {
		goto aD
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 != 3 {
		ao = d0
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d2 {
		bx = d1
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2 + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = gx
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d3 {
		d4 = bx
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d3 + 1
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d4 = gy
aL:
	by = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if d5 <= 1073741823 {
		eh = aS
		ei = aT
		bB = by
		ej = d5
		goto S
	}
	ap = aS
	aq = aT
	ar = by
	goto t
aM:
	cg = m.Env.PyObject_Size(m, i)
	a = m.M
	if cg == 4 {
		goto aN
	}
	if cg != -1 {
		goto aO
	}
	h = 215
	goto a
aP:
	b8 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[284])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[285])))
	if b9 < 1 {
		goto W
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fq != 28 {
		goto W
	}
	ca = m.G1
	cb = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[285]))) = cb
	u = *(*int32)(unsafe.Add(a, uint32(ca+991332+cb<<2)+3208))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = b1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(u))) = b1
	fr = m.Env.PyObject_Init(m, u, aH)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	y = u
	goto U
aQ:
	if t == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
v:
	fm = m.Env.PyObject_Size(m, i)
	a = m.M
	switch fm + 1 {
	case 0:
		h = 212
		goto a
	default:
		goto aM
	case 4:
		goto aP
	}
D:
	if l2 != 1 {
		goto aw
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	i = aF
	goto v
E:
	fh = m.G1
	fi = Fn9645(m, l3, l1+l2<<2, b+176, b+172, l2, a8, fh+64073)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fi < 0 {
		goto aQ
	}
	if l2 != 0 {
		i = t
		goto v
	}
	if t != 0 {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE + 64073
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE + 122704
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aE+122245, b+144)
	a = m.M
	goto b
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	goto E
W:
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+152))
	cc = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, aH, 0)
	a = m.M
	if cc != 0 {
		y = cc
		goto U
	}
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		an = cd
		goto u
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	an = cf
	goto u
w:
	a3 = d
	a4 = bv
	a5 = 0
	a6 = bw
	goto H
X:
	aR = 0
	if bs == aR {
		R = bt
		S = aR
		T = bu
		goto e
	}
	av = bs
	bI = bt
	bJ = aR
	bK = aR
	bL = bu
	goto p
x:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto Y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	gj = Fn9522(m)
	a = m.M
	if gj != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	gk = m.G1
	gl = m.G17
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, gk+52540, b+48)
	a = m.M
aT:
	bs = G
	bt = br
	bu = 216
	goto X
g:
	dj = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[277])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[278])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bj, f6)
	a = m.M
	if ag == 0 {
		goto aU
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		g = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	g = ag
Z:
	dn = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[277])))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[286])))
	gb = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bk, gb)
	a = m.M
	if ah == 0 {
		goto aV
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		k = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = do + 1
	k = ah
aa:
	dr = 0
	ds = 217
	ai = Fn9640(m, i, 3, dr)
	a = m.M
	if ai != 0 {
		goto aW
	}
	bR = l
	aA = g
	bS = k
	bT = dr
	bU = ds
	bV = o
	bW = n
	goto o
ab:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	l = dg
	n = dh
	o = di
	goto g
aX:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	G = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if G != 0 {
		goto aY
	}
	dc = 0
	bp = fZ + 27185
	bq = dc
	br = dc
	goto x
ad:
	bv = 0
	bw = 216
	goto w
aZ:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto aX
	}
	goto ad
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		l = ac
		n = ad
		o = ae
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 == 0 {
		df = d
		dg = ac
		dh = ad
		di = ae
		goto ab
	}
	l = ac
	n = ad
	o = ae
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
	ac = c5
	ad = bi
	ae = c7
	goto y
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c2 + 1
a1:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3 + 1
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= c4 {
		ac = aO
		ad = bh
		ae = aP
		goto y
	}
	c5 = aO
	c6 = c4
	bi = bh
	c7 = aP
	goto ae
af:
	if ab < 4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	fS = m.G1
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, fS+122329, b+16)
	a = m.M
	goto ad
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cY == 3 {
		goto a0
	}
	ab = cY
	goto af
z:
	aN = 216
	cV = m.G1
	Fn9512(m, cV+33833, aN, cV+2533)
	a = m.M
	bf = 0
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		O = j
		P = bf
		Q = aN
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX != 0 {
		O = j
		P = bf
		Q = aN
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = j
	P = bf
	Q = aN
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ + 1
a5:
	fI = m.G2
	Z = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[279])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[287])))
	fL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[281])))
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[282])))
	fN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[283])))
	d = Fn9662(m, fJ, fI+5278, fK, x, fL, fM, fN)
	a = m.M
	if d == 0 {
		aa = x
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G29
	if cO == fO {
		goto a4
	}
	fP = m.G28
	if cO != fP {
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cP != 3 {
		ab = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cR {
		bd = cQ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = fQ
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cS {
		cT = bd
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cS + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = fR
a7:
	be = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(be)))
	if cU <= 1073741823 {
		c5 = aL
		c6 = cU
		bi = be
		c7 = aM
		goto ae
	}
	ac = aL
	ad = be
	ae = aM
	goto y
aO:
	aJ = 219
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[288])))
	r = Fn9498(m, fE)
	a = m.M
	if r == 0 {
		h = aJ
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fG = m.G27
	if fF == fG {
		goto a8
	}
	cw = b + 180
	F = r
	aK = 0
	cx = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	cy = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	w = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[290])))
	if w == 0 {
		cF = F
		cG = aK
		goto ba
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cz + 1
bb:
	Y = m.Env.PyObject_Vectorcall(m, F, cw, cx, w)
	a = m.M
	Fn9478(m, aK)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	if Y != 0 {
		goto bc
	}
	cE = 0
	cF = cE
	cG = cE
ba:
	bs = cF
	bt = cG
	bu = 219
	goto X
aN:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+56))
	if ci == 0 {
		goto bd
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj != 0 {
		goto be
	}
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = m.G1
	fv = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, fu+64768, b)
	a = m.M
	h = 216
	goto a
be:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[291])))
	j = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, i, fz)
	a = m.M
	if j == 0 {
		h = 216
		goto a
	}
	ck = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[292])))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[293])))
	if cl < 1 {
		goto bf
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fA == 28 {
		cm = m.G1
		cn = cl + -1
		*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[293]))) = cn
		v = *(*int32)(unsafe.Add(a, uint32(cm+991332+cn<<2)+3244))
		*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
		b2 = 0
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = b2
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = b2
		*(*int64)(unsafe.Add(a, uint32(v))) = b2
		fB = m.Env.PyObject_Init(m, v, aI)
		a = m.M
		m.Env.PyObject_GC_Track(m, v)
		a = m.M
		x = v
		goto ag
	}
bf:
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+152))
	co = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, aI, 0)
	a = m.M
	if co != 0 {
		x = co
		goto ag
	}
	cp = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		aa = cp
		goto z
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = cq + 1
	aa = cr
	goto z
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cs + 1
bg:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bh:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cw = b + 176
	F = ba
	aK = bb
	cx = 1
	goto a9
bc:
	bc = 0
	Fn9550(m, Y, bc, bc, bc)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		h = aJ
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		h = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	h = aJ
	goto a
a3:
	bg = 0
	cZ = 216
	if ab < bg {
		bv = bg
		bw = cZ
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	c0 = m.G1
	if ab == 1 {
		goto bi
	}
	c1 = 27185
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0 + c1
	fW = m.G17
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, c0+52540, b+32)
	a = m.M
	bv = bg
	bw = cZ
	goto w
bi:
	c1 = 122704
	goto bj
aY:
	f1 = m.G1
	H = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if H == 0 {
		bp = f1 + 122704
		bq = 1
		br = 0
		goto x
	}
	f2 = m.G1
	af = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if af == 0 {
		bp = f2 + 27185
		bq = 2
		br = H
		goto x
	}
	f3 = m.T0[aQ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	f4 = Fn9669(m, f3, 3)
	a = m.M
	if !(0 <= f4) {
		av = G
		bI = H
		bJ = e
		bK = af
		bL = 216
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		l = G
		n = af
		o = H
		goto g
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		l = G
		n = af
		o = H
		goto g
	}
	df = e
	dg = G
	dh = af
	di = H
	goto ab
A:
	eK = l
	eL = o
	eM = 217
	eN = n
	goto M
aU:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bk
	}
	f7 = m.G13
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dl, f8)
	a = m.M
	if f9 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	dm = Fn9515(m, bj)
	a = m.M
	if dm == 0 {
		goto A
	}
	g = dm
	goto Z
am:
	bR = l
	aA = g
	bS = dS
	bT = 0
	bU = dT
	bV = o
	bW = n
	goto o
an:
	dS = 0
	dT = 217
	goto am
aV:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bl
	}
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, dp, gd)
	a = m.M
	if ge == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dq = Fn9515(m, bk)
	a = m.M
	if dq == 0 {
		goto an
	}
	k = dq
	goto aa
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gg = m.G27
	if gf == gg {
		goto bm
	}
	I = 0
	aj = k
	dx = b + 180
	dy = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = I
	ak = Fn9505(m, aj, dx, dy)
	a = m.M
	if I == 0 {
		goto B
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		goto B
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dB {
		goto ao
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC
	if dC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	if ak != 0 {
		goto bo
	}
	dS = 0
	dT = ds
	goto am
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dt + 1
bp:
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < du {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = du + 1
bq:
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	I = bm
	aj = bl
	dx = b + 176
	dy = 2
	goto bn
bo:
	gh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = m.G27
	if gh == gi {
		goto br
	}
	J = 0
	dJ = b + 176 | 4
	al = g
	dK = -2147483644
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	dL = Fn9505(m, al, dJ, dK)
	a = m.M
	if J == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if dL == 0 {
		goto A
	}
	U = l
	V = o
	W = dL
	X = n
	goto j
br:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dF {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dF + 1
bt:
	dG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dG + 1
bu:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	J = bo
	dJ = b + 176
	al = bn
	dK = 5
	goto bs
aH:
	bz = 0
	eb = 213
	if ao < bz {
		O = c
		P = bz
		Q = eb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ec = m.G1
	if ao == 1 {
		goto bv
	}
	ed = 27185
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ec + ed
	gD = m.G17
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, ec+52540, b+80)
	a = m.M
	O = c
	P = bz
	Q = eb
	goto c
bv:
	ed = 122704
	goto bw
aC:
	gI = m.G1
	L = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if L == 0 {
		bF = eo
		bG = gI + 122704
		bH = 1
		goto q
	}
	gJ = m.G1
	as = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if as == 0 {
		bF = L
		bG = gJ + 27185
		bH = 2
		goto q
	}
	gK = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	gL = Fn9669(m, gK, 3)
	a = m.M
	if !(0 <= gL) {
		aY = K
		aZ = L
		a0 = as
		a1 = f
		a2 = 213
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ep {
		z = K
		A = L
		B = as
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	if eq != 0 {
		z = K
		A = L
		B = as
		goto f
	}
	er = K
	es = L
	et = f
	eu = as
	goto P
s:
	eK = z
	eL = A
	eM = 214
	eN = B
	goto M
ay:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto bx
	}
	gO = m.G13
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, ex, gP)
	a = m.M
	if gQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	ey = Fn9515(m, bC)
	a = m.M
	if ey == 0 {
		goto s
	}
	p = ey
	goto N
az:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ez {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ez + 1
by:
	eA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eA + 1
bz:
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto au
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	if eC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	au = bD
	eD = b + 176
	N = bE
	eE = 5
	goto aA
}
func Fn10592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bG, eG, b, c, eH, eI, bH, eJ, eK, eL, aa, bI, eM, eN, bJ, bK int32
	var at, eO, bL, ab, bM, bN, bO, bP, bQ, bR, aS, eP, eQ, aT, d, v int32
	var aU, t, eR, eS, bS, eT, aV, bT, aW, bU, bV, aX, aY, bW, bX, eU int32
	var eV, eW, bY, bZ, b0, b1, eX, T, b2, au, b3, b4, b5, eY, aZ, eZ int32
	var ac, b6, b7, e0, e1, e2, b8, w, e3, b9, ca, cb, ad, e4, e5, e6 int32
	var e7, cc, cd, x, av, e8, ce, e9, a0, fa, ae, cf, cg, fb, fc, fd int32
	var ch, n, fe, ff, a1, a2, ci, cj, ck, cl, U, cm, cn, y, fg, fh int32
	var z, co, af, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var a3, cC, cD, aw, cE, cF, fi, cG, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, ag, V, ah, fv, fw, ai, a4, cH, cI, a5, fx, fy int32
	var aj, cJ, cK, ak, cL, cM, cN, j, ax, cO, fz, fA, e, cP, cQ, A int32
	var W, f, cR, fB, ay, fC, fD, fE, cS, fF, cT, cU, fG, fH, fI, fJ int32
	var cV, cW, fK, cX, cY, fL, cZ, c0, a6, a7, fM, c1, fN, c2, fO, c3 int32
	var az, aA, fP, fQ, fR, fS, fT, fU, fV, fW, fX, a8, fY, c4, fZ, c5 int32
	var c6, c7, f0, c8, c9, f1, f2, da, f3, db, dc, f4, f5, dd, f6, de int32
	var df, f7, f8, dg, dh, f9, di, dj, a9, ba, ga, dk, gb, dl, gc, dm int32
	var aB, aC, gd, ge, gf, gg, gh, gi, gj, gk, gl, l, dn, gm, gn, do int32
	var dp, dq, aD, dr, ds, bb, dt, gp, bc, aE, bd, du, al, aF, dv, dw int32
	var dx, gq, dy, be, gr, dz, gs, gt, u, B, bf, dA, gu, bg, gv, am int32
	var dB, dC, gw, gx, gy, dD, C, dE, bh, dF, dG, dH, dI, dJ, gz, bi int32
	var gA, an, dK, dL, gB, gC, gD, dM, k, gE, dN, bj, gF, dO, gG, gH int32
	var o, aG, bk, gI, dP, gJ, dQ, gK, gL, X, dR, dS, dT, gM, gN, bl int32
	var bm, dU, dV, dW, dX, dY, ao, dZ, Y, gO, gP, d0, ap, d1, d2, d3 int32
	var d4, d5, d6, bn, d7, d8, d9, bo, ea, eb, ec, aH, ed, ee, bp, gQ int32
	var gR, p, gS, ef, bq, gT, eg, gU, gV, Z, gW, gX, aq, ar, eh, ei int32
	var br, bs, ej, ek, aI, D, as, aJ, gY, gZ, el, em, en, eo, ep, bt int32
	var eq, q, r, s, bu, g, h, i, bv, bw, bx, by, bz, bA, bB, E int32
	var F, G, H, I, J, K, aK, aL, aM, aN, aO, aP, aQ, er, es, L int32
	var N, O, P, Q, R, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, S int32
	var g0, eD, aR, g1, bC, bD int32
	var g2 int64
	var g3, g4, eE, bE, g5, eF, bF, g6 float64
	_, _ = fW, gk
	bG = 0
	eG = m.G0
	b = eG - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eH {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	default:
		bC = b
		bD = bG
	}
J:
	m.G0 = bC + 64
	return bD
m:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	bC = aR
	bD = g1
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10476(m, l0)
	a = m.M
	aR = b
	goto m
d:
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		goto g
	}
	eD = m.G1
	Fn10584(m)
	a = m.M
	Fn10462(m, eD+17775, S, eD+1578)
	a = m.M
	goto g
h:
	if L == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if O == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if Q == 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if R == 0 {
		S = N
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		S = N
		goto d
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		S = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = N
	goto d
K:
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		L = aK
		N = aL
		O = aN
		P = aO
		Q = aP
		R = aQ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aK
	N = aL
	O = aN
	P = aO
	Q = aP
	R = aQ
	goto h
e:
	if G == 0 {
		L = E
		N = F
		O = H
		P = I
		Q = J
		R = K
		goto h
	}
	aK = E
	aL = F
	aM = G
	aN = H
	aO = I
	aP = J
	aQ = K
	goto K
r:
	E = 0
	F = bw
	G = bx
	H = by
	I = bz
	J = bA
	K = bB
	goto e
a:
	bv = 0
	bw = g
	bx = h
	by = bv
	bz = bv
	bA = bv
	bB = i
	goto r
s:
	aU = b + 32 | 4
	t = aT
L:
	if v != 0 {
		goto aA
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G28
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eR != eS {
		goto aB
	}
	if bS <= t {
		goto i
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eT+t<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bT < 1073741824 {
		bV = bT
		aX = aV
		goto M
	}
	aY = aV
N:
	T = t + 1
	b2 = aY
aC:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	if au == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	b5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[294])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[295])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aZ, eZ)
	a = m.M
	if ac == 0 {
		goto aD
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		w = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6 + 1
	w = ac
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = m.Env.PyObject_IsInstance(m, e3, w)
	a = m.M
	if b9 != -1 {
		goto aE
	}
	q = w
	r = 103
	s = 0
b:
	bu = 0
	E = q
	F = r
	G = d
	H = bu
	I = bu
	J = bu
	K = s
	goto e
u:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aT = eQ
	d = aS
	v = eP
	goto s
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bR
	if l2 != 0 {
		aS = bQ
		goto u
	}
	g = 114
	h = bQ
	i = bR
	goto a
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bP
	if l2 != 0 {
		aS = bO
		goto u
	}
	g = 112
	h = bO
	i = bP
	goto a
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	if l2 != 0 {
		aS = bM
		goto u
	}
	g = 110
	h = bM
	i = bN
	goto a
aw:
	eI = m.G5
	if l2 == eI {
		goto aF
	}
	bH = 99
	if l2 == 0 {
		S = bH
		goto d
	}
	eJ = m.G1
	eK = m.G10
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+36199)
	a = m.M
	S = bH
	goto d
aF:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eM = m.G28
	if bI == eM {
		goto aG
	}
	eN = m.G29
	if bI != eN {
		goto aH
	}
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		bK = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
	bK = 0
aI:
	aT = 0
	d = aa
	v = bK
	goto s
aH:
	at = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if at == 0 {
		S = 102
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eO)+112))
	if bL != 0 {
		aT = -1
		d = at
		v = bL
		goto s
	}
	ab = 0
	aK = ab
	aL = 102
	aM = at
	aN = ab
	aO = ab
	aP = ab
	aQ = ab
	goto K
P:
	g = 103
	h = d
	i = 0
	goto a
Q:
	q = B
	r = eq
	s = 0
	goto b
R:
	bt = 0
	E = B
	F = bf
	G = d
	H = u
	I = bt
	J = bt
	K = bt
	goto e
aJ:
	q = B
	r = 110
	s = 0
	goto b
i:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		goto g
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = b1 + 1
	goto g
aA:
	bW = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bW != 0 {
		T = t
		b2 = bW
		goto aC
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto i
	}
	eU = m.G18
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = Fn10489(m, bX, eV)
	a = m.M
	if eW != 0 {
		goto aK
	}
	g = 102
	h = d
	i = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(aX))) = bV + 1
	aY = aX
	goto N
aB:
	if bS <= t {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16+t<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bU {
		aY = aW
		goto N
	}
	bV = bU
	aX = aW
	goto M
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aD:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aL
	}
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b7, e1)
	a = m.M
	if e2 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	b8 = Fn10465(m, aZ)
	a = m.M
	if b8 == 0 {
		goto P
	}
	w = b8
	goto O
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if b9 == 0 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e4 = m.G22
	if ad == e4 {
		goto U
	}
	e5 = m.G21
	if ad == e5 {
		goto U
	}
	e6 = m.G5
	if ad != e6 {
		goto aN
	}
U:
	e7 = m.G22
	cN = base.B2i32(ad == e7)
aO:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN == 0 {
		goto aP
	}
	if 1073741823 < ax {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
aQ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = m.Env.PyObject_VectorcallMethod(m, fA, b+32, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	A = 0
	W = 105
	if e == A {
		g = W
		h = d
		i = A
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = m.G25
	if cR != fB {
		goto aR
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = m.G25
	if ay != fC {
		goto aS
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g4 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fD = m.Env.PyFloat_FromDouble(m, base.F64_add(g3, g4))
	a = m.M
	l = fD
c:
	if l == 0 {
		q = e
		r = W
		s = A
		goto b
	}
	dt = l
aT:
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = dt
	bd = gp
aU:
	if 1073741823 < bd {
		al = aE
		goto j
	}
	du = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		al = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	al = aE
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	if aF == 0 {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dv {
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dw
	if dw != 0 {
		goto f
	}
	dx = aF
aV:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
f:
	gq = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[297])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dz == 0 {
		goto aW
	}
	gs = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, be, dy)
	a = m.M
	u = gs
aX:
	B = 0
	bf = 109
	if u == B {
		eq = bf
		goto Q
	}
	dA = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[294])))
	bg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[298])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bg, gv)
	a = m.M
	if am == 0 {
		goto aY
	}
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		C = am
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	C = am
W:
	dE = m.Env.PyObject_IsInstance(m, u, C)
	a = m.M
	if dE != -1 {
		goto aZ
	}
	bh = 0
	E = C
	F = bf
	G = d
	H = u
	I = bh
	J = bh
	K = bh
	goto e
X:
	goto aJ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
a0:
	bp = 112
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[299])))
	p = Fn10454(m, gR)
	a = m.M
	if p == 0 {
		eq = bp
		goto Q
	}
	gS = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[297])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if eg == 0 {
		goto a1
	}
	gU = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bq, ef)
	a = m.M
	Z = gU
a2:
	if Z == 0 {
		q = B
		r = bp
		s = p
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gX = m.G27
	if gW == gX {
		goto a3
	}
	aI = -2147483645
	D = p
	as = 0
	aJ = aU
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	gY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	el = Fn10468(m, D, aJ, aI, 0)
	a = m.M
	Fn10442(m, as)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = en
	if en != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eo {
		goto Z
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ep
	if ep != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if el != 0 {
		goto a4
	}
	g = bp
	h = d
	i = 0
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aR = b
	goto m
aa:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = T
	goto L
aM:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if e8&2 == 0 {
		goto a6
	}
	ce = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[294])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[300])))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a0, fa)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		n = ae
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	n = ae
ab:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G27
	if fe == ff {
		goto a8
	}
	U = n
	cm = -2147483646
	cn = aU
	y = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotl(g2, int64(32))
	fh = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[301])))
	if z == 0 {
		cw = U
		cx = y
		goto ba
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = co + 1
bb:
	af = m.Env.PyObject_Vectorcall(m, U, cn, cm, z)
	a = m.M
	if y == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cp {
		goto x
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto ac
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	if af != 0 {
		goto bc
	}
	cv = 0
	cw = cv
	cx = cv
ba:
	cy = 0
	bw = 114
	bx = d
	by = cw
	bz = cy
	bA = cy
	bB = cx
	goto r
aN:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if cc <= cd {
		cN = cd
		goto aO
	}
	g = 104
	h = d
	i = cc
	goto a
y:
	g = 114
	h = d
	i = 0
	goto a
a6:
	fi = m.G26
	if av != fi {
		goto bd
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		V = x
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = fj
z:
	if ag != 0 {
		V = ag
		goto ae
	}
	g = 116
	h = d
	i = 0
	goto a
a7:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto be
	}
	fb = m.G13
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cg, fc)
	a = m.M
	if fd == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ch = Fn10465(m, a0)
	a = m.M
	if ch == 0 {
		goto y
	}
	n = ch
	goto ab
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
bf:
	cj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cj {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cj + 1
bg:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	U = a1
	cm = 3
	cn = b + 32
	y = a2
	goto a9
bc:
	cz = Fn10593(m, l0, af, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if cz == 1 {
		goto bh
	}
	if cz != 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD
	if cD == 0 {
		ec = a3
		goto aa
	}
	goto k
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cE {
		goto A
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF
	if cF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aR = b
	goto m
ae:
	ah = 116
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[302])))
	ai = m.Env.PyUnicode_Concat(m, fw, V)
	a = m.M
	if ai != 0 {
		goto bi
	}
	a4 = 0
	bw = ah
	bx = d
	by = a4
	bz = V
	bA = a4
	bB = a4
	goto r
bd:
	fk = m.G24
	if av == fk {
		fl = m.G24
		fm = *(*int32)(unsafe.Add(a, uint32(fl)+44))
		fn = m.T0[fm].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fn
		goto z
	}
	fo = m.G25
	if av == fo {
		fp = m.G25
		fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
		fr = m.T0[fq].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ag = fr
		goto z
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[303])))
	fu = m.Env.PyObject_Format(m, x, ft)
	a = m.M
	ag = fu
	goto z
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	fx = m.G6
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aj = Fn10468(m, fy, b+36, -2147483647, a5)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	if aj == 0 {
		g = ah
		h = d
		i = a5
		goto a
	}
	ak = 0
	Fn10500(m, aj, ak, ak)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cL {
		g = ah
		h = d
		i = ak
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM
	if cM != 0 {
		g = ah
		h = d
		i = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	g = ah
	h = d
	i = ak
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	aE = e
	bd = bc
	goto aU
l:
	dt = f
	goto aT
B:
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
	goto l
aP:
	if 1073741823 < ax {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
bj:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	do = m.Env.PyObject_VectorcallMethod(m, gn, b+32, int32(-2147483647), dn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if do != 0 {
		goto bk
	}
	g = 107
	h = d
	i = 0
	goto a
aR:
	fX = m.G24
	if cR != fX {
		goto bl
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = m.G24
	if a8 != fY {
		goto bm
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(c4) {
		goto bn
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = fZ * (1 - c4&3)
	if c5 != 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c6 <= 1073741823 {
		goto bp
	}
	al = e
	goto j
aS:
	fE = m.G24
	if ay != fE {
		goto bq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cS) {
		goto br
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = fF * (1 - cS&3)
	if cT != 0 {
		goto bs
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU < 1073741824 {
		bb = cU
		goto B
	}
	goto l
bq:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if fI&1 == 0 {
		goto C
	}
	fJ = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+48))
	if cV == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == 0 {
		goto C
	}
	fK = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = fK
	goto c
D:
	g5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fH = m.Env.PyFloat_FromDouble(m, base.F64_add(bE, g5))
	a = m.M
	l = fH
	goto c
bs:
	bE = base.F64_convert_i32_s(cT)
	goto D
br:
	eE = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto D
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		bE = float64(-1)
		goto D
	}
	q = e
	r = W
	s = A
	goto b
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if cX == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto al
	}
	fL = m.G32
	cZ = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fL != cZ {
		l = cZ
		goto c
	}
	c0 = 4
	a6 = e + c0
	a7 = f + c0
	fM = m.G32
	c1 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < c1 {
		az = a7
		aA = a6
		goto E
	}
	fN = m.G32
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = c2
	if c2 != 0 {
		az = a7
		aA = a6
		goto E
	}
	fO = m.G32
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
	az = a7
	aA = a6
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+122549, b)
	a = m.M
	q = e
	r = W
	s = A
	goto b
al:
	c3 = 4
	az = f + c3
	aA = e + c3
	goto E
bl:
	gl = m.Env.PyNumber_Add(m, f, e)
	a = m.M
	l = gl
	goto c
F:
	dg = *(*int32)(unsafe.Add(a, uint32(a8)+48))
	if dg == 0 {
		goto am
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto am
	}
	f9 = m.G32
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if f9 != di {
		l = di
		goto c
	}
	dj = 4
	a9 = e + dj
	ba = f + dj
	ga = m.G32
	dk = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < dk {
		aB = ba
		aC = a9
		goto G
	}
	gb = m.G32
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = dl
	if dl != 0 {
		aB = ba
		aC = a9
		goto G
	}
	gc = m.G32
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	aB = ba
	aC = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(aB)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ge
	gh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+122549, b+16)
	a = m.M
	q = e
	r = W
	s = A
	goto b
bm:
	f5 = m.G25
	if a8 != f5 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dd) {
		goto bt
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	de = f6 * (1 - dd&3)
	if de != 0 {
		goto bu
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if df <= 1073741823 {
		goto bv
	}
	al = e
	goto j
an:
	f3 = m.G24
	db = *(*int32)(unsafe.Add(a, uint32(f3)+48))
	if db == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc == 0 {
		goto F
	}
	f4 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	l = f4
	goto c
bn:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if f2&1 == 0 {
		goto an
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if da < 1073741824 {
		bb = da
		goto B
	}
	goto l
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(c7) {
		goto an
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c8 = f0 * (1 - c7&3)
	if c8 != 0 {
		goto bw
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= c9 {
		goto l
	}
	bb = c9
	goto B
bp:
	bc = c6 + 1
	goto aj
bw:
	f1 = m.Env.PyLong_FromSsize_t(m, c8+c5)
	a = m.M
	l = f1
	goto c
H:
	g6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f8 = m.Env.PyFloat_FromDouble(m, base.F64_add(bF, g6))
	a = m.M
	l = f8
	goto c
bu:
	bF = base.F64_convert_i32_s(de)
	goto H
bt:
	eF = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(eF, float64(-1)) != 0 {
		bF = eF
		goto H
	}
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		bF = float64(-1)
		goto H
	}
	q = e
	r = W
	s = A
	goto b
bv:
	bc = df + 1
	goto aj
am:
	dm = 4
	aB = f + dm
	aC = e + dm
	goto G
bk:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = do
	if aD == 0 {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dr {
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ds
	if ds != 0 {
		goto f
	}
	dx = aD
	goto aV
aW:
	gt = m.Env.PyObject_GetAttr(m, be, dy)
	a = m.M
	u = gt
	goto aX
aY:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto bx
	}
	gw = m.G13
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dC, gx)
	a = m.M
	if gy == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dD = Fn10465(m, bg)
	a = m.M
	if dD == 0 {
		goto R
	}
	C = dD
	goto W
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ao
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if dE == 0 {
		goto a0
	}
	dJ = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[294])))
	bi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[300])))
	gA = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bi, gA)
	a = m.M
	if an == 0 {
		goto by
	}
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		k = an
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dK + 1
	k = an
aq:
	gE = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[297])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dO == 0 {
		goto bz
	}
	gG = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, bj, dN)
	a = m.M
	o = gG
bA:
	aG = 110
	if o != 0 {
		goto bB
	}
	bk = 0
	E = B
	F = aG
	G = d
	H = bk
	I = k
	J = bk
	K = bk
	goto e
by:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bC
	}
	gB = m.G13
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dL, gC)
	a = m.M
	if gD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dM = Fn10465(m, bi)
	a = m.M
	if dM == 0 {
		goto X
	}
	k = dM
	goto aq
bz:
	gH = m.Env.PyObject_GetAttr(m, bj, dN)
	a = m.M
	o = gH
	goto bA
bB:
	gI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[304])))
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dQ == 0 {
		goto bD
	}
	gK = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, o, dP)
	a = m.M
	X = gK
bE:
	if X != 0 {
		goto bF
	}
	dR = 0
	E = B
	F = aG
	G = d
	H = dR
	I = k
	J = o
	K = dR
	goto e
bD:
	gL = m.Env.PyObject_GetAttr(m, o, dP)
	a = m.M
	X = gL
	goto bE
bF:
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G27
	if gM == gN {
		goto bG
	}
	dY = -2147483645
	ao = k
	dZ = aU
	Y = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gP
	d0 = 0
	ap = Fn10468(m, ao, dZ, dY, d0)
	a = m.M
	if Y == d0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	bn = 0
	if ap == bn {
		g = aG
		h = d
		i = bn
		goto a
	}
	d7 = Fn10593(m, l0, ap, b+60)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto au
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d9
	if d9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if d7 == 1 {
		goto a5
	}
	if d7 != 0 {
		g = aG
		h = d
		i = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ea {
		goto k
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eb
	if eb != 0 {
		goto k
	}
	ec = bo
	goto aa
bG:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
bI:
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	dY = 4
	ao = bl
	dZ = b + 32
	Y = bm
	goto bH
a1:
	gV = m.Env.PyObject_GetAttr(m, bq, ef)
	a = m.M
	Z = gV
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei + 1
bL:
	br = 4
	bs = b + 32
	ej = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ej {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ek
	if ek != 0 {
		aI = br
		D = aq
		as = ar
		aJ = bs
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aI = br
	D = aq
	as = ar
	aJ = bs
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	Fn10487(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bC = b
	bD = el
	goto J
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ex, b, l, ey, aX, aY, by, ez, eA, v, aw, eB, eC, eD, ax int32
	var bz, e, w, bA, eE, aZ, eF, Z, bB, ay, eG, eH, eI, bC, bD, bE int32
	var eJ, eK, eL, bF, i, eM, bG, eN, bH, eO, eP, az, eQ, eR, aA, a0 int32
	var bI, bJ, bK, bL, aa, bM, bN, bO, bP, eS, aB, bQ, bR, a1, bS, bT int32
	var bU, bV, c, a2, bW, eT, eU, bX, bY, a3, bZ, eV, a4, aC, b0, eW int32
	var b1, aD, b2, b3, ab, eX, eY, eZ, e0, a5, b4, b5, b6, e1, e2, e3 int32
	var aE, b7, ac, b8, ad, b9, a6, a7, a8, ca, cb, cc, f, cd, ce, cf int32
	var cg, e4, e5, aF, ae, af, e6, ag, e7, e8, e9, ch, ci, d, g, h int32
	var cj, fa, fb, fc, fd, ck, cl, cm, ah, cn, aG, fe, a9, x, ff, co int32
	var ba, cp, bb, cq, fg, L, n, o, cr, cs, fh, bc, fi, ai, ct, cu int32
	var fj, fk, fl, bd, q, fm, fn, N, O, cv, cw, be, bf, cx, cy, r int32
	var y, aH, aI, fo, fp, cz, aj, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, fq, bg, fr, ak, cQ, aJ, cR, cS, cT int32
	var aK, cU, cV, bh, cW, fs, aL, z, s, ft, cX, fu, fv, fw, fx, fy int32
	var bi, cY, cZ, bj, fz, c0, bk, c1, fA, fB, bl, c2, P, c3, bm, fC int32
	var fD, fE, fF, al, c4, c5, c6, am, c7, p, c8, fG, c9, da, db, bn int32
	var dc, an, dd, bo, de, fH, fI, fJ, df, bp, dg, dh, di, dj, dk, dl int32
	var ao, ap, dm, dn, do, dp, aM, dq, dr, ds, dt, du, dv, Q, aN, aO int32
	var fK, fL, aP, dw, dx, dy, dz, dA, dB, bq, aq, dC, aQ, dD, dE, dF int32
	var dG, dH, dI, dJ, t, fM, fN, R, S, dK, dL, br, bs, dM, dN, u int32
	var A, aR, aS, fO, fP, dO, ar, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bt, fQ, fR, as, dY, dZ, d0, d1, d2, d3, d4, bu, bv, d5, d6, d7 int32
	var fS, fT, fU, fV, fW, bw, d8, T, U, V, bx, B, C, D, E, F int32
	var G, aT, d9, ea, j, k, H, I, J, K, aU, eb, ec, ed, ee, aV int32
	var ef, eg, eh, ei, ej, at, W, X, Y, ek, el, em, en, eo, ep, aW int32
	var eq, er, es, et, eu, ev, ew, au int32
	var fX int64
	_, _, _, _, _, _ = eD, eI, e0, e3, fL, fW
	av = 0
	ex = m.G0
	b = ex - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == av {
		au = av
		goto e
	}
	ey = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(ey)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fX
	if l3 == 0 {
		goto T
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto b
	}
	if aX == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay + 122704
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ay+122245, b+48)
	a = m.M
b:
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	ew = m.G1
	Fn11121(m, ew+90866, 355, ew+2982)
	a = m.M
	au = av
e:
	m.G0 = b + 160
	return au
i:
	if Y == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	if X == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	if W == 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		au = at
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		au = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	au = at
	goto e
a:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		goto n
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec
	if ec != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aV == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ej = m.G1
	Fn11121(m, ej+90866, K, ej+2982)
	a = m.M
	at = 0
	W = H
	X = I
	Y = J
	goto i
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d9 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ea
	if ea != 0 {
		j = B
		k = C
		H = D
		I = E
		J = F
		K = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = B
	k = C
	H = D
	I = E
	J = F
	K = G
	goto a
c:
	bx = 0
	B = T
	C = U
	D = bx
	E = bx
	F = bx
	G = V
	goto f
r:
	d8 = 0
	T = d8
	U = d8
	V = 362
	goto c
s:
	eM = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[306])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if bH == 0 {
		goto av
	}
	eO = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	az = eO
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	if az != 0 {
		goto ax
	}
	T = 0
	U = i
	V = 362
	goto c
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto az
	}
	eJ = m.G13
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bE, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bF = Fn11124(m, aZ)
	a = m.M
	if bF == 0 {
		goto r
	}
	i = bF
	goto s
aA:
	if v == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
t:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[307])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[308])))
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aZ, eF)
	a = m.M
	if Z == w {
		goto ay
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		i = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB + 1
	i = Z
	goto s
T:
	if l2 != 1 {
		goto au
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bz + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	e = ax
	goto t
U:
	ez = m.G1
	eA = Fn11252(m, l3, l1+l2<<2, b+112, l, b+108, l2, aX, ez+92332, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eA < 0 {
		goto aA
	}
	if l2 != 0 {
		e = v
		goto t
	}
	if v != 0 {
		e = v
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw + 122704
	eB = m.G10
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aw+122245, b+80)
	a = m.M
	goto b
at:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	goto U
av:
	eP = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	az = eP
	goto aw
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eR = m.G27
	if eQ == eR {
		goto aD
	}
	aa = i
	bM = 0
	bN = b + 116
	bO = -2147483646
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	bP = 0
	eS = Fn11107(m, aa, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == bP {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto X
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV
	if bV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c != 0 {
		goto aF
	}
	a2 = 0
	dg = a2
	dh = a2
	di = a2
	dj = 362
aG:
	dk = 0
	j = dk
	k = dk
	H = dg
	I = dh
	J = di
	K = dj
	goto a
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI + 1
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bJ + 1
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto Y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	aa = a0
	bM = aA
	bN = b + 112
	bO = 3
	goto aE
v:
	T = bw
	U = ae
	V = cc
	goto c
w:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	d7 = 0
	fS = Fn11275(m)
	a = m.M
	if fS != 0 {
		bw = d7
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	fT = m.G1
	fU = m.G17
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, fT+52540, b+32)
	a = m.M
	bw = d7
	goto v
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
aK:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	as = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483647), bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if as != 0 {
		goto aL
	}
	j = 0
	k = bt
	H = d
	I = g
	J = h
	K = 372
	goto a
ac:
	j = 0
	k = dU
	H = d
	I = g
	J = h
	K = 371
	goto a
ad:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G27
	if fM == fN {
		goto aM
	}
	u = 0
	A = t
	aR = -2147483645
	aS = cn
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	dO = 0
	ar = Fn11107(m, A, aS, aR, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	if u == dO {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto ae
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dT
	if dT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto aJ
	}
	dU = dR
	goto ac
d:
	dC = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = L
	if aQ == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto A
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	dH = 0
	if o == dH {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	B = dH
	C = 0
	D = d
	E = g
	F = h
	G = aq
	goto f
af:
	Fn11293(m, am, b+144, b+140, b+136)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dm
	if aM == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if ao == 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aO == 0 {
		goto ah
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if fK == Q {
		goto ah
	}
	fL = m.Env.PyException_SetTraceback(m, aO, Q)
	a = m.M
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = aO
	if aP == 0 {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dx
	if dx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if aN == 0 {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dz
	if dz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	aq = 368
	goto d
g:
	dl = 0
	ao = dl
	ap = dl
	dm = c9
	goto af
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G29
	if bW == eT {
		goto aN
	}
	eU = m.G28
	if bW != eU {
		goto aO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX != 3 {
		ab = bX
		goto ai
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bZ {
		a4 = bY
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bZ + 1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = eV
aP:
	aC = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b0 {
		b1 = a4
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b0 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b1 = eW
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	a6 = aD
	a7 = aC
	a8 = a3
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto ak
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = a6
	g = a7
	h = a8
I:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	fa = m.G22
	if d == fa {
		goto al
	}
	fb = m.G21
	if d == fb {
		goto al
	}
	fc = m.G5
	if d != fc {
		goto aS
	}
al:
	fd = m.G22
	cm = base.B2i32(d == fd)
aT:
	if cm == 0 {
		goto aU
	}
	ah = 0
	Fn11156(m, d, ah, ah, ah)
	a = m.M
	B = ah
	C = ah
	D = d
	E = g
	F = h
	G = 364
	goto f
aO:
	cc = 362
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto aV
	}
	cd = 0
	T = cd
	U = cd
	V = cc
	goto c
aW:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
aX:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b8 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
aY:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b9 {
		a6 = ad
		a7 = ac
		a8 = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9 + 1
	a6 = ad
	a7 = ac
	a8 = aE
	goto aj
ai:
	if ab < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eX = m.G1
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+122329, b)
	a = m.M
	goto r
aN:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b3 == 3 {
		goto aW
	}
	ab = b3
	goto ai
aZ:
	a5 = 0
	b4 = 362
	if !(a5 <= ab) {
		T = a5
		U = 0
		V = b4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	b5 = m.G1
	if ab == 1 {
		goto a0
	}
	b6 = 27185
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 + b6
	e1 = m.G17
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, b5+52540, b+16)
	a = m.M
	T = a5
	U = 0
	V = b4
	goto c
a0:
	b6 = 122704
	goto a1
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto am
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	ae = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ae == 0 {
		bu = e4 + 27185
		bv = cg
		goto w
	}
	af = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	e6 = m.G1
	if af == 0 {
		bu = e6 + 122704
		bv = 1
		goto w
	}
	ag = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	e7 = m.G1
	if ag == 0 {
		bu = e7 + 27185
		bv = 2
		goto w
	}
	e8 = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	e9 = Fn11276(m, e8, 3)
	a = m.M
	if e9 < 0 {
		bw = f
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		d = ag
		g = af
		h = ae
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		d = ag
		g = af
		h = ae
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ag
	g = af
	h = ae
	goto I
aS:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ck <= cl {
		cm = cl
		goto aT
	}
	B = ck
	C = 0
	D = d
	E = g
	F = h
	G = 363
	goto f
aU:
	cn = b + 112 | 4
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a9 = fe
a2:
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	if x == 0 {
		goto a3
	}
	ff = m.G5
	if x != ff {
		goto a4
	}
a3:
	co = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if co != 0 {
		a9 = co
		goto a2
	}
	ba = 0
	L = ba
	n = ba
	o = ba
a5:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	cs = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[307])))
	bc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[311])))
	fi = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bc, fi)
	a = m.M
	if ai == cr {
		goto a6
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	q = ai
a8:
	fm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fn = m.G27
	if fm == fn {
		goto a9
	}
	r = 0
	y = q
	aH = cn
	aI = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	cz = 0
	aj = Fn11107(m, y, aH, aI, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	if r == cz {
		goto K
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto K
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto an
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	if aj == cE {
		goto L
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH
	if n == cH {
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto M
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	cP = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[307])))
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[311])))
	fr = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bg, fr)
	a = m.M
	if ak == cO {
		goto ba
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	t = ak
	goto ad
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
bc:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
bd:
	fg = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	L = x
	n = bb
	o = fg
	goto a5
ba:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ap
	}
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, de, fI)
	a = m.M
	if fJ != 0 {
		goto be
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	dU = df
	goto ac
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	aK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aK == cT {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	cW = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	fs = m.G10
	aL = 366
	if cW == bh {
		aq = aL
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fs)))
	if z == s {
		goto R
	}
	ft = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if cX&67108864 == 0 {
		goto bf
	}
	fu = Fn11303(m, z, s)
	a = m.M
	bl = fu
aq:
	if bl == 0 {
		aq = aL
		goto d
	}
R:
	c2 = m.G1
	Fn11121(m, c2+90866, 366, c2+2982)
	a = m.M
	Fn11293(m, aG, b+156, b+148, b+152)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c3 + 1
bg:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fD
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	al = Fn11107(m, fF, b+116, -2147483647, bm)
	a = m.M
	if al == bm {
		goto S
	}
	c4 = 0
	Fn11156(m, al, c4, c4, P)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto S
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	p = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if p == c8 {
		goto bh
	}
	fG = m.G5
	if p != fG {
		goto bi
	}
bh:
	c9 = 0
	if p == c9 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
a6:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bj
	}
	fj = m.G13
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cu, fk)
	a = m.M
	if fl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bd = Fn11124(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	if bd == 0 {
		goto L
	}
	q = bd
	goto a8
a9:
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cv + 1
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	be = 4
	bf = b + 112
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		r = N
		y = O
		aH = bf
		aI = be
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = N
	y = O
	aH = bf
	aI = be
	goto J
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto h
	}
	if -1 < cX {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fx&1073741824 == 0 {
		goto h
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fy&64 == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bi == 0 {
		goto bm
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if cY < 1 {
		aq = aL
		goto d
	}
	cZ = cY
	bj = bi + 16
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fz == s {
		goto R
	}
	c0 = cZ + -1
	if c0 == 0 {
		aq = aL
		goto d
	}
	cZ = c0
	bj = bj + 4
	goto bn
h:
	fB = m.Env.PyErr_GivenExceptionMatches(m, z, s)
	a = m.M
	bl = fB
	goto aq
bm:
	bk = z
bo:
	if bk == 0 {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if c1 != s {
		bk = c1
		goto bo
	}
	goto R
bp:
	fA = m.G15
	bl = base.B2i32(s == fA)
	goto aq
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dc + 1
bq:
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an != 0 {
		goto br
	}
	bo = 0
ar:
	ao = bo
	ap = bn
	dm = p
	goto af
br:
	dd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dd {
		bo = an
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dd + 1
	bo = an
	goto ar
ap:
	bp = Fn11124(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	if bp != 0 {
		t = bp
		goto ad
	}
	dg = d
	dh = g
	di = h
	dj = 371
	goto aG
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
aM:
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dK + 1
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dL + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	br = 4
	bs = b + 112
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		u = R
		A = S
		aR = br
		aS = bs
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = R
	A = S
	aR = br
	aS = bs
	goto x
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < d3 {
		at = d2
		W = d
		X = g
		Y = h
		goto i
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	at = d4
	W = d
	X = g
	Y = h
	goto i
}
